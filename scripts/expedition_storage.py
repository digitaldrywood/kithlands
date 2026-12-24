"""Retain a rollback export and protect active or modified build folders."""

import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import time


ROOT = Path(__file__).resolve().parents[1] / "client/tmp"
STAMP = ".expedition-build"
RESERVE = 2 * 1024**3


def fingerprint(folder):
    digest = hashlib.sha256()
    for path in sorted(folder.rglob("*")):
        if path.is_symlink():
            return None
        if path == folder / STAMP or path.is_dir():
            continue
        if not path.is_file():
            return None
        stat = path.stat()
        digest.update(os.fsencode(path.relative_to(folder)))
        digest.update(f"\0{stat.st_size}:{stat.st_mtime_ns}\0".encode())
    return digest.hexdigest()


def stamp(folder, app=False):
    if app:
        contents = folder / "Kithlands.app/Contents"
        if {p.name for p in folder.iterdir()} != {"Kithlands.app", "compile.log"}:
            raise ValueError("Expected only a temporary app and compile log")
        for name in ("MacOS/Kithlands", "MacOS/KithlandsRenderer", "_CodeSignature/CodeResources"):
            if not (contents / name).is_file():
                raise ValueError("Expected a signed local app")
    elif not (folder / "web/index.pck").is_file() or not (folder / "field").is_file():
        raise ValueError("Expected a completed browser build")
    value = fingerprint(folder)
    if value:
        with (folder / STAMP).open("x") as marker:
            marker.write(value)


def prune_captures(root, processes, now):
    markers = []
    for subdir in ("returning/coast", "coast", "returning"):
        markers.extend(root.glob(f"expedition-benchmark-??????/{subdir}/.expedition-captures"))
    markers.extend(root.glob("*/.expedition-captures"))
    for marker in markers:
        folder = marker.parent
        run = root / marker.relative_to(root).parts[0]
        if run.is_symlink() or folder.is_symlink() or folder.parent.is_symlink() or marker.is_symlink():
            continue
        if run.name in processes or not re.fullmatch(r"[\w-]+-[a-zA-Z0-9]{6}", run.name):
            continue
        try:
            if not marker.is_file() or now - marker.stat().st_mtime < 86400:
                continue
            records = json.loads(marker.read_text())
            if not isinstance(records, dict):
                continue
            for name, signature in records.items():
                if not re.fullmatch(r"[\w.-]+\.(png|jpe?g|webp)", name, re.I):
                    continue
                capture = folder / name
                if capture.is_symlink() or not capture.is_file():
                    continue
                stat = capture.stat()
                if stat.st_nlink == 1 and signature == [stat.st_size, str(stat.st_mtime_ns)]:
                    capture.unlink()
            marker.unlink()
            folder.rmdir()
        except (OSError, ValueError):
            continue


def prune(root, current, processes, now):
    prune_captures(root, processes, now)
    candidates = {True: [], False: []}
    for path in root.glob("expedition-*/" + STAMP):
        folder = path.parent
        if folder.is_symlink() or path.is_symlink() or not path.is_file():
            continue
        if not re.fullmatch(r"expedition-[0-9]{4,5}", folder.name):
            continue
        if folder == current or folder.name in processes:
            continue
        app = (folder / "Kithlands.app").is_dir()
        candidates[app].append((path.stat().st_mtime, path))
    for app, builds in candidates.items():
        keep = 2 if app else 1
        for modified, path in sorted(builds, reverse=True):
            if path.read_text() != fingerprint(path.parent):
                continue
            if keep:
                keep -= 1
                continue
            if now - modified >= 3600:
                shutil.rmtree(path.parent)
                print("Retired temporary build", path.parent.name)


def process_snapshot():
    try:
        listing = subprocess.Popen(["ps", "-axo", "command="], stdout=subprocess.PIPE)
    except OSError:
        return None
    try:
        output, _ = listing.communicate(timeout=5)
    except subprocess.TimeoutExpired:
        listing.kill()
        listing.stdout.close()
        listing.poll()
        return None
    return os.fsdecode(output) if listing.returncode == 0 and output.strip() else None


def main():
    action, port = sys.argv[1:]
    if not re.fullmatch(r"[0-9]{4,5}", port) or ROOT.resolve() != ROOT:
        raise SystemExit("Invalid expedition build location")
    ROOT.mkdir(exist_ok=True)
    folder = ROOT / ("expedition-" + port)
    if folder.is_symlink():
        raise SystemExit("Expected a local expedition directory")
    if action in ("stamp", "stamp-app"):
        stamp(folder, app=action == "stamp-app")
        return
    if action != "prepare":
        raise SystemExit("Expected prepare, stamp or stamp-app")
    directory = os.open(ROOT, os.O_RDONLY)
    try:
        fcntl.flock(directory, fcntl.LOCK_EX)
        prepare(folder)
    finally:
        os.close(directory)


def prepare(folder):
    processes = process_snapshot()
    if processes is None:
        if folder.exists():
            raise SystemExit("Cannot verify active builds. Use a new FIELD_PORT.")
        print("Skipping cleanup because active builds could not be verified.", file=sys.stderr)
    else:
        prune(ROOT, folder, processes, time.time())
    if shutil.disk_usage(ROOT).free < RESERVE:
        raise SystemExit("Expedition export needs at least 2 GiB free")
    marker = folder / STAMP
    if marker.is_symlink():
        raise SystemExit("Invalid expedition build marker")
    if marker.exists():
        if marker.read_text() != fingerprint(folder):
            raise SystemExit("Build folder changed. Use a different FIELD_PORT.")
        if processes is None or folder.name in processes:
            raise SystemExit("This build is running. Use a different FIELD_PORT.")
        marker.unlink()


if __name__ == "__main__":
    main()

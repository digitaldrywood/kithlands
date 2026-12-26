"""Rebuild the expedition GLBs off-tree. Use the Blender versions in docs/EXPEDITION_ART.md."""

import argparse
import json
import os
from pathlib import Path
import shutil
import struct
import subprocess
import tempfile
import zlib

ROOT = Path(__file__).resolve().parents[1]
ASSETS = Path("godot/assets")
# The 2D client's art and the historic mill's dps/healer stand-ins are separate.
LEGACY = {"dps.glb", "healer.glb"}
RECIPES = {
    "forge_heroes": "hero rook",
    "forge_kin": "brin fenn kest mira oren sol vara",
    "mounts": "mount_bay mount_ram",
    "mount_stag": "mount_stag",
    "mount_boar": "mount_boar",
    "mount_drake": "mount_drake",
    "mount_lynx": "mount_lynx",
    "mount_groveback": "mount_groveback",
    "mount_moonclaw": "mount_moonclaw",
    "mount_nightfin": "mount_nightfin",
    "nocturnes": "wolf bat",
    "reliquary": "goblin slime boss archivist",
    "home_predators": "reef_mantis kiln_newt",
    "river_guardians": "lockjaw tollkeeper sentinels river_crowns",
    "camp": "camp plot crop herbs",
    "region": "region region_ground region_vault",
}
for stem in (
    "wardrobe career_mantles relics menagerie sovereigns specimens hedgerow "
    "mill region_origins artisan civic council_halls heritage_houses sunwash "
    "crownwater buried verge frontier_salvage"
).split():
    RECIPES[stem] = stem


def png_scanlines(png):
    start = 8
    stream = bytearray()
    while start < len(png):
        length, tag = struct.unpack_from(">I4s", png, start)
        if tag == b"IDAT":
            stream.extend(png[start + 8 : start + 8 + length])
        start += length + 12
    return png[:33], zlib.decompress(stream)


def reuse_wardrobe_textures(path):
    raw = path.read_bytes()
    length = struct.unpack_from("<I", raw, 12)[0]
    doc = json.loads(raw[20 : 20 + length])
    data = bytearray(raw[28 + length :])
    changed = False
    for image in doc["images"]:
        source = ROOT / ASSETS / ("wardrobe_" + image["name"] + ".png")
        if not source.is_file():
            continue
        original = source.read_bytes()
        view = doc["bufferViews"][image["bufferView"]]
        start = view.get("byteOffset", 0)
        size = view["byteLength"]
        generated = data[start : start + size]
        if original == generated or len(original) > size:
            continue
        if png_scanlines(original) == png_scanlines(generated):
            data[start : start + size] = original.ljust(size, b"\0")
            view["byteLength"] = len(original)
            changed = True
    if changed:
        meta = json.dumps(doc, separators=(",", ":")).encode()
        meta += b" " * (-len(meta) % 4)
        header = struct.pack("<4sIII4s", b"glTF", 2, 28 + len(meta) + len(data), len(meta), b"JSON")
        path.write_bytes(header + meta + raw[20 + length : 28 + length] + data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--blender",
        default=shutil.which("blender")
        or "/Applications/Blender.app/Contents/MacOS/Blender",
    )
    parser.add_argument("--only", choices=sorted(RECIPES), action="append")
    parser.add_argument(
        "--keep", action="store_true", help="Keep logs and files after a matching rebuild"
    )
    args = parser.parse_args()
    expected = {stem + ".glb" for group in RECIPES.values() for stem in group.split()}
    tracked = {f.name for f in (ROOT / ASSETS).glob("*.glb")} - LEGACY
    if tracked != expected:
        parser.error(f"update the art catalog for {sorted(tracked ^ expected)}")
    (ROOT / "client/tmp").mkdir(parents=True, exist_ok=True)
    work = Path(tempfile.mkdtemp(prefix="field-art-", dir=ROOT / "client/tmp"))
    print(f"Rebuild and logs in {work}", flush=True)
    shutil.copytree(
        ROOT / "art", work / "art", ignore=shutil.ignore_patterns("__pycache__")
    )
    (work / "shared").mkdir()
    for source in (ROOT / "shared").glob("field_*.json"):
        shutil.copy2(source, work / "shared" / source.name)
    (work / ASSETS).mkdir(parents=True)
    env = os.environ.copy()
    for name in ("REGION_ROOT", "REGION_OUT", "FORGE_OUT", "PREDATOR_DIR", "KIN_ONLY"):
        env.pop(name, None)
    changed = []
    total = 0
    for recipe in dict.fromkeys(args.only or RECIPES):
        log = work / (recipe + ".log")
        with log.open("wb") as out:
            subprocess.run(
                [
                    args.blender,
                    "-b",
                    "-t",
                    "2",
                    "--factory-startup",
                    "--python-exit-code",
                    "1",
                    "-P",
                    f"art/{recipe}.py",
                ],
                env=env,
                cwd=work,
                stdout=out,
                stderr=subprocess.STDOUT,
                check=True,
            )
        for stem in RECIPES[recipe].split():
            path = ASSETS / (stem + ".glb")
            if stem == "wardrobe":
                reuse_wardrobe_textures(work / path)
            if (work / path).read_bytes() != (ROOT / path).read_bytes():
                changed.append(stem)
            total += 1
        print(recipe, flush=True)
    if changed:
        raise SystemExit(f"Inspect changed GLBs before replacing originals: {changed}")
    if not args.keep:
        shutil.rmtree(work)
        print("Removed matching temporary rebuild")
    print(f"{total} identical GLBs")


if __name__ == "__main__":
    main()

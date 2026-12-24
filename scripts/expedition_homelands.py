"""Repack staged Web landscapes as directly seekable Godot scene blocks."""

import hashlib
import json
import sys
from io import BytesIO
from pathlib import Path
from zipfile import ZIP_STORED, ZipFile, ZipInfo

import expedition_scenes as scenes


def repack(data: bytes) -> bytes:
    output = BytesIO()
    with ZipFile(BytesIO(data)) as source, ZipFile(output, "w") as target:
        for entry in source.infolist():
            body = source.read(entry)
            if entry.filename.endswith(".scn"):
                if scenes.HEADER.unpack_from(body)[:3] != (scenes.MAGIC, scenes.ZSTD, 4096):
                    return data  # Already compacted or a different Godot format.
                raw = scenes.decode(body)
                body = scenes.encode(raw)
                if scenes.decode(body) != raw:
                    raise ValueError(f"Lossless check failed for {entry.filename}")
            # Keep directory entries, permissions and file order. Never use wall time.
            info = ZipInfo(entry.filename, (2000, 1, 1, 0, 0, 0))
            info.create_system = 3
            info.external_attr = entry.external_attr
            target.writestr(info, body, compress_type=ZIP_STORED)
    candidate = output.getvalue()
    return candidate if len(candidate) < len(data) else data


def main(game: Path) -> None:
    if game.name != "game" or not game.parent.name.startswith("expedition-"):
        raise SystemExit("Expected a disposable expedition export directory")
    if scenes.zstd is None:
        print("Keeping native landscape archives. Python 3.14 enables smaller exports.")
    else:
        scenes.compact(game / "assets" / "origin_base.scn")
    raw = game.parent / "mesh_cache" / "raw"
    packs = game.parent / "web" / "packs"
    packs.mkdir(parents=True, exist_ok=True)
    manifest = game / "world_index.json"
    index = json.loads(manifest.read_bytes())
    saved = 0
    for name, entry in index.items():
        data = (raw / (entry["hash"] + ".zip")).read_bytes()
        if len(data) != entry["bytes"] or hashlib.sha256(data).hexdigest() != entry["hash"]:
            raise ValueError(f"Invalid landscape archive for {name}")
        compact = data if name == "score" or scenes.zstd is None else repack(data)
        saved += len(data) - len(compact)
        digest = hashlib.sha256(compact).hexdigest()
        # Publish new content-addressed files before switching the staged index.
        archive = packs / (digest + ".zip")
        temp = archive.with_suffix(".zip.tmp")
        temp.write_bytes(compact)
        temp.replace(archive)
        entry.update(hash=digest, bytes=len(compact))
    if saved:
        temp = manifest.with_suffix(".json.tmp")
        temp.write_text(json.dumps(index, sort_keys=True, separators=(",", ":")))
        temp.replace(manifest)
    print(f"Repacked landscapes, {saved:,} bytes saved in downloads")


if __name__ == "__main__":
    main(Path(sys.argv[1]).resolve())

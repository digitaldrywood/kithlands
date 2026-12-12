"""Move non-default hero imports from the disposable Web export to verified packs."""

from hashlib import sha256
from io import BytesIO
import json
from pathlib import Path
import re
import sys
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo


def bundle(game: Path, name: str) -> bytes:
    # Keep Godot’s importer remap and the byte-exact scene. The textures are
    # shared with other rigs, and remain in the core PCK for immediate reuse.
    source = game / "assets" / f"{name}.glb.import"
    remap, params = source.read_text().split("[deps]", maxsplit=1)
    path = re.search(r'^path="res://(.+\.scn)"$', remap, re.MULTILINE)
    if not path or not path[1].startswith(".godot/imported/") or "source_file=" not in params:
        raise ValueError(f"Missing scene import for {name}")
    data = BytesIO()
    with ZipFile(data, "w") as archive:
        for file, body in (
            (source.relative_to(game).as_posix(), remap.encode()),
            (path[1], (game / path[1]).read_bytes()),
        ):
            entry = ZipInfo(file, (2000, 1, 1, 0, 0, 0))
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, body, compress_type=ZIP_DEFLATED)
    return data.getvalue()


def export(root: Path, origins: Path) -> None:
    game = root / "game"
    output = root / "web" / "packs"
    manifest = {}
    # The first hero, also used by the Vale townsfolk, always ships in core.
    stories = json.loads(origins.read_text())["stories"]
    for story in stories[1:]:
        name = story["id"]
        body = bundle(game, name)
        digest = sha256(body).hexdigest()
        (output / (digest + ".zip")).write_bytes(body)
        manifest[name] = {"hash": digest, "bytes": len(body)}
        print("Pack", name, "hero", len(body), "bytes")
    (game / "hero_index.json").write_text(json.dumps(manifest, sort_keys=True))
    exclude = ",".join(f"assets/{name}.glb" for name in manifest)
    preset = game / "export_presets.cfg"
    cfg = preset.read_text()
    if 'include_filter="world_index.json"' not in cfg or 'exclude_filter="' not in cfg:
        raise ValueError("Expected a staged Web world export")
    cfg = cfg.replace(
        'include_filter="world_index.json"', 'include_filter="world_index.json,hero_index.json"'
    )
    preset.write_text(cfg.replace('exclude_filter="', f'exclude_filter="{exclude},'))


if __name__ == "__main__":
    export(Path(sys.argv[1]), Path(sys.argv[2]))

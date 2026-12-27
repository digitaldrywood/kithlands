"""Move field-only scenery, enemies and heroes from the disposable Web export to verified packs."""

import json
import re
import sys
from hashlib import sha256
from io import BytesIO
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZIP_STORED, ZipFile, ZipInfo

GODOT = Path(__file__).resolve().parents[1] / "godot"
MENU_SOUNDS = {"tap", "detent", "page"}

# Loaded together by region.gd, frontier.gd and wilderness.gd. Every
# expedition needs these, but character creation and the gallery do not.
FIELD = [
    *(f"assets/{name}.glb" for name in (
        "region", "specimens", "hedgerow", "artisan",
        "menagerie",
        "buried", "region_vault", "verge", "crop", "plot",
    )),
    *(f"surfaces/{name}.png" for name in ("pelt", "fleece", "oak", "cleft", "moraine", "millrace", "swell")),
    *(path.relative_to(GODOT).as_posix() for path in sorted((GODOT / "audio/sfx").glob("*.wav"))
      if path.stem not in MENU_SOUNDS),
    "portraits/patrols.webp",
    "portraits/quarry.webp",
    "portraits/regalia.webp",
    "surfaces/lithic.png",
    "surfaces/sward.png",
    "surfaces/strandline.png",
    "surfaces/leaflets.png",
    "assets/origin_base.scn",
    "assets/tailor_civic.scn",
]
VALE = [
    "assets/mill.glb",
    "assets/camp.glb",
    "assets/herbs.glb",
    "assets/valley_tiles.scn",
]


def resources(game: Path, name: str):
    if name.endswith(".scn") or (name.startswith(("gallery/", "portraits/")) and name.endswith(".webp")):
        yield name, (game / name).read_bytes()
        return
    source = game / (name + ".import")
    remap, params = source.read_text().split("[deps]", maxsplit=1)
    path = re.search(r'^path="res://(.+\.(?:scn|ctex|oggvorbisstr|sample))"$', remap, re.MULTILINE)
    if not path or not path[1].startswith(".godot/imported/") or "source_file=" not in params:
        raise ValueError(f"Missing asset import for {name}")
    yield source.relative_to(game).as_posix(), remap.encode()
    yield path[1], (game / path[1]).read_bytes()


def bundle(game: Path, names: list[str]) -> bytes:
    data = BytesIO()
    with ZipFile(data, "w") as archive:
        for name in names:
            for file, body in resources(game, name):
                entry = ZipInfo(file, (2000, 1, 1, 0, 0, 0))
                entry.external_attr = 0o100644 << 16
                # The field scenes already have compressed seek blocks.
                stored = names in (FIELD, VALE) and file.endswith(".scn")
                archive.writestr(entry, body, compress_type=ZIP_STORED if stored else ZIP_DEFLATED)
    return data.getvalue()


def pack_sources(origins: Path) -> dict[str, list[str]]:
    stories = json.loads(origins.read_text())["stories"]
    packs = {
        story["id"]: ["assets/hero.glb"] if story["id"] == "alden" else [
            f"assets/{story['id']}.glb",
            f"assets/tailor_{story['id']}.scn",
            f"assets/tailor_civic_{story['id']}.scn",
        ]
        for story in stories
    }
    mounts = json.loads(origins.with_name("field_economy.json").read_text())["mounts"]
    for offer in mounts.values():
        model = "mount_" + offer["model"]
        packs[model] = [f"assets/{model}.glb"]
    packs["oren"].append("surfaces/bark.png")
    packs["mount_drake"].append("surfaces/plumage.png")
    packs["talent_art"] = ["gallery/talents.webp", "gallery/talent_icons.webp"]
    specimens = GODOT / "specimens"
    packs["specimen_art"] = [f"specimens/{file.name}" for file in sorted(specimens.glob("*.webp"))]
    for model in (
        "archivist", "bat", "boss", "goblin", "kiln_newt", "reef_mantis", "slime", "wolf",
        "sovereigns", "sentinels", "river_crowns",
    ):
        packs[model] = [f"assets/{model}.glb"]
    packs["region"] = FIELD
    packs["ambience"] = [f"audio/{name}.ogg" for name in (
        "river", "grove", "reef", "cavern", "caldera", "drizzle", "wind", "night",
    )]
    packs["vale"] = VALE
    return packs


def check_startup_preloads(game: Path, packs: dict[str, list[str]]) -> None:
    deferred = {path for paths in packs.values() for path in paths}
    references = re.compile(r'''\b(?:preload\s*\(\s*|extends\s+)['"]res://([^'"]+)['"]''')
    pending = [("expedition.gd",)]
    seen = set()
    while pending:
        chain = pending.pop()
        script = chain[-1]
        if script in seen:
            continue
        seen.add(script)
        source = (game / script).read_text()
        for asset in references.findall(re.sub(r"(?m)^\s*#.*$", "", source)):
            if asset in deferred:
                route = " -> ".join((*chain, asset))
                raise ValueError(f"Startup preloads a deferred asset: {route}")
            if asset.endswith(".gd"):
                pending.append((*chain, asset))


def export(root: Path, origins: Path) -> None:
    game = root / "game"
    loader = GODOT / "world_packs.gd"
    if (game / loader.name).read_bytes() != loader.read_bytes():
        raise ValueError("The landscape loader changed during staging. Restart the Web build.")
    output = root / "web" / "packs"
    manifest = {}
    packs = pack_sources(origins)
    check_startup_preloads(game, packs)
    for name, names in packs.items():
        body = bundle(game, names)
        digest = sha256(body).hexdigest()
        (output / (digest + ".zip")).write_bytes(body)
        manifest[name] = {"hash": digest, "bytes": len(body)}
        print("Pack", name, len(body), "bytes")
    (game / "hero_index.json").write_text(json.dumps(manifest, sort_keys=True))
    shell = game / "expedition.html"
    template = shell.read_text()
    for key, pack in (("regionHash", "region"), ("founderHash", "alden")):
        marker = f"const {key} = '';"
        if template.count(marker) != 1:
            raise ValueError(f"Expected {key} in the Web shell")
        template = template.replace(marker, f"const {key} = '{manifest[pack]['hash']}';")
    shell.write_text(template)
    exclude = ",".join(path for paths in packs.values() for path in paths)
    preset = game / "export_presets.cfg"
    cfg = preset.read_text()
    if 'include_filter="world_index.json"' not in cfg or 'exclude_filter="' not in cfg:
        raise ValueError("Expected a staged Web world export")
    cfg = cfg.replace(
        'include_filter="world_index.json"', 'include_filter="world_index.json,hero_index.json,gallery/*.preview"'
    )
    preset.write_text(cfg.replace('exclude_filter="', f'exclude_filter="{exclude},'))


if __name__ == "__main__":
    export(Path(sys.argv[1]), Path(sys.argv[2]))

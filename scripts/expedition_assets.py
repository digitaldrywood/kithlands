"""Audit Godot source media and print a per-file inventory with --json."""

import argparse
import collections
import hashlib
import json
import struct
import xml.etree.ElementTree as ET
from pathlib import Path

from rebuild_field_art import LEGACY, RECIPES

ROOT = Path(__file__).resolve().parents[1]
GAME = ROOT / "godot"
FONT = "f4d83d34d1f6c741193e4acf4b3dff9531e5a67b6aa65228d00a7db72a4e0f34"
OFL = "f5a242cf68ad6ebd0603b3359a74c593ca080318a681035be5296ba2c6b04ae6"
LOCAL = "Project source, no separate license asserted"
EXTERNAL = "SIL OFL 1.1, The Cinzel Project Authors"
HOMES = "alden brin fenn kest mira oren rook sol vara"
# Enumerate expected names deliberately. A new download needs its own review.
GROUPS = [
    ("gallery", "webp", "godot/expedition_tour.gd", HOMES),
    ("gallery", "webp", None, "talents talent_icons"),
    ("portraits", "webp", "art/studio.gd", "regalia"),
    ("portraits", "webp", "art/creature_studies.gd", "homelands patrols quarry"),
    (
        "portraits",
        "png",
        "art/studio.gd",
        HOMES
        + " Briarhook Cloth Craghammer Icebrand Leather Linden Longbow Mail Nightfall Plate Smolder Springtide Starfall Stonecut Sunrise Tideflask",
    ),
    (
        "specimens",
        "webp",
        "scripts/field_specimens.gd",
        "apiary apple barrow blossom crossing crystal fern iron jetty marsh millrace mint moss redcap silver well",
    ),
    ("surfaces", "png", "art/weathered_stone.py", "cleft"),
    ("surfaces", "png", "art/finish_maps.py", "bark fleece forged hide links pelt plumage pores strands twill"),
    ("surfaces", "png", "art/strandline.py", "strandline"),
    ("surfaces", "png", "art/geology.py", "geology"),
    ("surfaces", "png", "art/mill_reflections.gd", "millrace"),
    ("surfaces", "png", "art/lithic.py", "lithic"),
    ("surfaces", "png", "art/surface_maps.py", "moraine oak"),
    ("surfaces", "png", "art/riparian_maps.py", "leaflets sward swell"),
    ("audio", "ogg", "art/soundscapes.py", "caldera cavern grove reef river"),
    (
        "audio",
        "ogg",
        "art/score.py",
        "basalt crown drizzle lamplighter longland night pursuit reeds saltglass watchfires wind",
    ),
    (
        "audio/sfx",
        "wav",
        "art/field_foley.py",
        "anvil breaker clack crackle detent fin fracture glaze hiss hoof hooves lames loam pad pads rings scoria shoal sleeve sprig strap vent vial",
    ),
    (
        "audio/sfx",
        "wav",
        "art/score.py",
        "anchor bark boot bow briar bubbles cart chime coins craft embers equip forge frog gather guard hawk hit ice level mend notice oath owl page pass_choir quarry rime sand snow song spark splash spring stir stone strike sunder tap tide timber tuning_fork warbler wings",
    ),
    (
        "compass",
        "svg",
        None,
        "ally chest claw defender ferry folk heritage house leader leaf lens mender portal quest rose route striker tune",
    ),
    (
        "items",
        "svg",
        None,
        "armor beacon belfry blade breakwater charm coffer crop fish food gem herb ingredients keepsake_alden keepsake_brin keepsake_fenn keepsake_kest keepsake_mira keepsake_oren keepsake_rook keepsake_sol keepsake_vara ore pearl_return potion robe slots staff sunken_star timber",
    ),
    (
        "icons",
        "svg",
        None,
        "alden_land anchor hourglass slayer resolve eye bow swords dagger blood impact bag barrier bedrock bezel bloom brin brin_land caldera chain compass confluence_land disc ember fenn fenn_land folio frost gale guard interrupt kest kest_land leech mend mira_land moonwell oath oren oren_land potion quake rally retreat rime rook_land roots rush sage scroll slash sol sol_land song spark tide vanguard vara vara_land vault_land ward",
    ),
    ("", "gdshaderinc", None, "sightline regional_materials stream_bed millrace refracted_light rock_seam field_wind footprint creature_surface mount_bend"),
    (
        "",
        "gdshader",
        None,
        "ancestry_hall basic_shot briar buried caldera caldera_air caldera_smoke cameo camp_surface contact danger field_hide field_wing field_motes field_release glass halo horizon mist quarry_mist patina portrait_studio reckoning reef_current reef_light region ribbon_kelp river river_crest rupture selection shoal signature_aura surge turntable wild_falls span_glow harvest_contact reef_shelf garden_soil heartwood cast_impact predator_contact sole support_bloom bell_inlay buoy_signal court_mirror vale_woods tide_lamp tide_pool vent_signal vent_preview shell_font choir_chart acid_surge amber_lamp cavern_face opening_trace field_trail levy mount_coat outpost_fire pounce rockfall snow_tracks toll undertow",
    ),
]


def embedded(path):
    """Compare extracted images with embedded PNG bytes, including names."""
    with path.open("rb") as stream:
        magic, version, total, length, tag = struct.unpack("<4sIII4s", stream.read(20))
        if (magic, version, total, tag) != (b"glTF", 2, path.stat().st_size, b"JSON"):
            raise ValueError(f"Invalid GLB header in {path}")
        doc = json.loads(stream.read(length))
        if "Blender" not in doc["asset"].get("generator", ""):
            raise ValueError(f"Review GLB origin in {path}")
        if any("uri" in buffer for buffer in doc["buffers"]):
            raise ValueError(f"External buffer in {path}")
        start = stream.tell() + 8
        for image in doc.get("images", []):
            if "uri" in image or image["mimeType"] != "image/png":
                raise ValueError(f"Review image source in {path}")
            view = doc["bufferViews"][image["bufferView"]]
            stream.seek(start + view.get("byteOffset", 0))
            png = path.with_name(f"{path.stem}_{image['name']}.png")
            if png.read_bytes() != stream.read(view["byteLength"]):
                raise ValueError(f"Embedded texture differs from {png}")
            yield png


def inventory():
    records = {}

    def add(path, source=None, license_name=LOCAL, expected_hash=None):
        key = str(path.relative_to(ROOT))
        if key in records:
            raise ValueError(f"Duplicate record for {key}")
        if source and not (ROOT / source).is_file():
            raise ValueError(f"Missing source {source}")
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        if expected_hash and digest != expected_hash:
            raise ValueError(f"Review upstream license and checksum for {key}")
        if (
            GAME in path.parents
            and path.suffix not in {".gdshader", ".gdshaderinc", ".txt"}
            and not Path(str(path) + ".import").is_file()
        ):
            raise ValueError(f"Missing import settings for {key}")
        if path.suffix == ".svg":
            for node in ET.parse(path).iter():
                if node.tag.endswith("}image") or any(
                    k.endswith("href") and not v.startswith("#")
                    for k, v in node.attrib.items()
                ):
                    raise ValueError(f"Review external or embedded media in {key}")
        records[key] = {
            "source": source or key,
            "license": license_name,
            "sha256": digest,
            "bytes": path.stat().st_size,
        }

    # Retain the original Kingfisher study in the art provenance inventory.
    add(ROOT / "art/web/kingfisher.webp", "godot/expedition_tour.gd")
    for folder, ext, source, names in GROUPS:
        for stem in names.split():
            add(GAME / folder / f"{stem}.{ext}", source)
    models = {
        name + ".glb": f"art/{recipe}.py"
        for recipe, names in RECIPES.items()
        for name in names.split()
    }
    models.update({name: "art/companions.py" for name in LEGACY})
    for name, source in models.items():
        path = GAME / "assets" / name
        add(path, source)
        for image in embedded(path):
            add(image, str(path.relative_to(ROOT)))
    add(GAME / "type/KithlandsSymbols.ttf", "scripts/field_symbols.py")
    add(GAME / "type/Cinzel.ttf", license_name=EXTERNAL, expected_hash=FONT)
    add(GAME / "type/OFL.txt", license_name=EXTERNAL, expected_hash=OFL)
    if (GAME / "type/OFL.txt").read_text() not in (
        GAME / "type/cinzel_notice.gd"
    ).read_text():
        raise ValueError("Cinzel credits drifted from the bundled notice")
    excluded = {".gd", ".godot", ".uid", ".import", ".md", ".cfg", ".tscn", ".tres"}
    for path in GAME.rglob("*"):
        if ".godot" in path.parts or not path.is_file() or path.suffix in excluded:
            continue
        if path.name != ".gitignore" and str(path.relative_to(ROOT)) not in records:
            raise ValueError(f"Uncatalogued media {path}")
    return records


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    results = inventory()
    if args.json:
        print(json.dumps(results, indent=2, sort_keys=True))
    else:
        counts = collections.Counter(Path(key).suffix for key in results)
        print(
            f"{len(results)} files, {sum(entry['bytes'] for entry in results.values())} bytes"
        )
        print(", ".join(f"{n} {kind}" for kind, n in sorted(counts.items())))

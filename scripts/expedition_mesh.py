"""Trim the isolated expedition export and share identical character textures.

The mill remains in the Vale. The region renderer replaces Earth, Basalt and
Grove. Preserve the hidden nodes as transforms so the same scene script also
works with the untouched source GLB. Only process flat, indexed Blender meshes.
"""

import json
import struct
import sys
from pathlib import Path

HIDDEN = {"Earth", "Basalt", "Grove"}


def trim(source: bytes) -> bytes:
    magic, version, size, count, tag = struct.unpack_from("<4sIII4s", source)
    assert (magic, version, size, tag) == (b"glTF", 2, len(source), b"JSON")
    doc = json.loads(source[20 : 20 + count])
    length, tag = struct.unpack_from("<I4s", source, 20 + count)
    payload = source[28 + count :]
    assert tag == b"BIN\x00" and len(payload) == length
    assert len(doc["buffers"]) == 1 and not any(
        key in doc for key in ("skins", "animations", "images", "extensionsRequired")
    )
    consumed = set()
    for node in doc["nodes"]:
        if node["name"] in HIDDEN:
            node.pop("mesh")
            consumed.add(node["name"])
    assert consumed == HIDDEN

    def compact(table, links):
        original = doc[table]
        chosen = sorted({record[key] for record, key in links})
        doc[table] = [original[i] for i in chosen]
        indices = {old: new for new, old in enumerate(chosen)}
        for record, key in links:
            record[key] = indices[record[key]]

    compact("meshes", [(n, "mesh") for n in doc["nodes"] if "mesh" in n])
    links = []
    for mesh in doc["meshes"]:
        for prim in mesh["primitives"]:
            assert "targets" not in prim and "extensions" not in prim
            links.append((prim, "indices"))
            links.extend((prim["attributes"], key) for key in prim["attributes"])
    compact("accessors", links)
    assert all("sparse" not in acc for acc in doc["accessors"])
    compact("bufferViews", [(acc, "bufferView") for acc in doc["accessors"]])
    data = bytearray()
    for view in doc["bufferViews"]:
        start = view.get("byteOffset", 0)
        view["byteOffset"] = len(data)
        data.extend(payload[start : start + view["byteLength"]])
        data.extend(bytes(-len(data) % 4))
    doc["buffers"][0]["byteLength"] = len(data)
    meta = json.dumps(doc, separators=(",", ":")).encode()
    meta += b" " * (-len(meta) % 4)
    head = struct.pack(
        "<4sIII4s", magic, version, 28 + len(meta) + len(data), len(meta), b"JSON"
    )
    return head + meta + struct.pack("<I4s", len(data), tag) + data


PORTRAIT_MATERIALS = {
    "skin", "steel", "cloth", "leather", "Kingfisher", "Stormblue", "Obsidian", "locks"
}


def portrait_meshes():
    origins = Path(__file__).resolve().parents[1] / "shared/field_origins.json"
    stories = json.loads(origins.read_text())["stories"]
    return ["hero", "wardrobe", "career_mantles", *(story["id"] for story in stories[1:])]


def grade_civic_cloth(source: bytes) -> bytes:
    def selected(doc, node, prim):
        return node["name"].endswith(("Jacket", "Sleeve", "Wrap", "Coat", "Hat", "Breeches"))

    return grade_colors(source, selected, 0.74)


def grade_portrait(source: bytes) -> bytes:
    def selected(doc, node, prim):
        return doc["materials"][prim["material"]]["name"] in PORTRAIT_MATERIALS

    return grade_colors(source, selected, 0.76)


def grade_colors(source: bytes, selected, exponent: float) -> bytes:
    magic, version, size, count, tag = struct.unpack_from("<4sIII4s", source)
    assert (magic, version, size, tag) == (b"glTF", 2, len(source), b"JSON")
    doc = json.loads(source[20 : 20 + count])
    length, tag = struct.unpack_from("<I4s", source, 20 + count)
    assert tag == b"BIN\x00" and length == size - count - 28
    result = bytearray(source)
    colors = {
        prim["attributes"]["COLOR_0"]
        for node in doc["nodes"]
        if "mesh" in node
        for prim in doc["meshes"][node["mesh"]]["primitives"]
        if "COLOR_0" in prim["attributes"] and selected(doc, node, prim)
    }
    for index in colors:
        attr = doc["accessors"][index]
        view = doc["bufferViews"][attr["bufferView"]]
        assert attr["type"] in ("VEC3", "VEC4") and attr["componentType"] in (5123, 5126)
        assert view["buffer"] == 0 and "sparse" not in attr
        packed = attr["componentType"] == 5123
        assert not packed or attr.get("normalized")
        fmt = "<3H" if packed else "<3f"
        width = 2 if packed else 4
        stride = view.get("byteStride", width * (3 if attr["type"] == "VEC3" else 4))
        start = 28 + count + view.get("byteOffset", 0) + attr.get("byteOffset", 0)
        for i in range(attr["count"]):
            offset = start + stride * i
            rgb = struct.unpack_from(fmt, source, offset)
            if packed:
                graded = [round(65535 * (c / 65535) ** exponent) for c in rgb]
            else:
                graded = [max(0.0, c) ** exponent for c in rgb]
            struct.pack_into(fmt, result, offset, *graded)
    return bytes(result)


def embedded(doc, data):
    """Yield only Blender texture bytes stored inside this GLB."""
    prefix = "Handworked "
    for image in doc.get("images", []):
        name = image.get("name", "")
        if not name.startswith(prefix) or not name.removeprefix(prefix).isalpha():
            continue
        if "bufferView" not in image or image.get("mimeType") != "image/png":
            continue
        view = doc["bufferViews"][image["bufferView"]]
        start = view.get("byteOffset", 0)
        yield image, data[start : start + view["byteLength"]]


def share(assets: Path):
    """Link byte-identical wardrobe textures to the human model's imports.

    Staging only. Keep unmatched textures, and deliberately different import
    presets. Unused GLB buffer views are harmless and never reach the PCK.
    """
    shared = {}
    exclude = set()
    reference = assets / "hero.glb"
    for path in [reference, *sorted(set(assets.glob("*.glb")) - {reference})]:
        raw = path.read_bytes()
        magic, version, size, length, tag = struct.unpack_from("<4sIII4s", raw)
        if (magic, version, size, tag) != (b"glTF", 2, len(raw), b"JSON"):
            raise ValueError(f"Unsupported GLB: {path}")
        doc = json.loads(raw[20 : 20 + length])
        tail = raw[20 + length :]
        changed = False
        for image, pixels in embedded(doc, tail[8:]):
            name = image["name"]
            png = assets / f"{path.stem}_{name}.png"
            preset = png.with_suffix(".png.import")
            if not png.is_file() or not preset.is_file():
                continue
            params = preset.read_text().partition("[params]")[2]
            if path == reference:
                shared[name] = pixels, params, png.name
            elif name in shared and shared[name][:2] == (pixels, params):
                image.pop("bufferView")
                image["uri"] = shared[name][2].replace(" ", "%20")
                exclude.add(f"assets/{png.name}")
                changed = True
        if changed:
            meta = json.dumps(doc, separators=(",", ":")).encode()
            meta += b" " * (-len(meta) % 4)
            size = 20 + len(meta) + len(tail)
            path.write_bytes(
                struct.pack("<4sIII4s", magic, version, size, len(meta), tag)
                + meta
                + tail
            )
    # Retain the original PNGs and UIDs for incremental editor imports.
    # Only the web pack omits the redundant, now unreferenced textures.
    print(f"Shared {len(exclude)} matching texture imports")
    return sorted(exclude)


if __name__ == "__main__":
    path = Path(sys.argv[1]).resolve() / "assets/mill.glb"
    if path.parent.parent.name != "game" or not path.parents[2].name.startswith(
        "expedition-"
    ):
        raise SystemExit("Expected a disposable expedition export directory")
    if sys.argv[2:] in (["web"], ["build"]):
        civic = path.with_name("civic.glb")
        civic.write_bytes(grade_civic_cloth(civic.read_bytes()))
        for name in portrait_meshes():
            mesh = path.with_name(f"{name}.glb")
            mesh.write_bytes(grade_portrait(mesh.read_bytes()))
    source = path.read_bytes()
    result = trim(source)
    print(f"Expedition mill {len(source):,} → {len(result):,} bytes")
    path.write_bytes(result)
    # The preserved Old Mill prototype has its own companion rigs.
    # Expedition uses the chosen hero for every role, including healers.
    omitted = [
        "assets/region_ground.glb",
        "mill.tscn",
        "mill.gd",
        "assets/dps.glb",
        "assets/healer.glb",
        *share(path.parent),
    ]
    preset = path.parent.parent / "export_presets.cfg"
    source = preset.read_text()
    if 'exclude_filter=""' not in source:
        raise SystemExit("Expected the unmodified Web export preset")
    preset.write_text(
        source.replace('exclude_filter=""', f'exclude_filter="{",".join(omitted)}"')
    )

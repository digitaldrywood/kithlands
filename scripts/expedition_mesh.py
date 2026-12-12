"""Remove the old demo landscape from the isolated expedition export only.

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
    head = struct.pack("<4sIII4s", magic, version, 28 + len(meta) + len(data), len(meta), b"JSON")
    return head + meta + struct.pack("<I4s", len(data), tag) + data


if __name__ == "__main__":
    path = Path(sys.argv[1]).resolve() / "assets/mill.glb"
    if path.parent.parent.name != "game" or not path.parents[2].name.startswith("expedition-"):
        raise SystemExit("Expected a disposable expedition export directory")
    source = path.read_bytes()
    result = trim(source)
    print(f"Expedition mill {len(source):,} → {len(result):,} bytes")
    path.write_bytes(result)

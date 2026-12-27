"""Recompress staged Godot scenes without reserializing any resources."""

import shutil
import struct
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

try:
    from compression import zstd
except ImportError:
    zstd = None

# Godot core/io/file_access_compressed.cpp. Every frame is independently
# seekable. A multiple of the block size has a final empty frame.
HEADER = struct.Struct("<4sIII")
MAGIC = b"RSCC"
ZSTD = 2
BLOCK = 1024 * 1024


def decode(data: bytes) -> bytes:
    magic, codec, block, length = HEADER.unpack_from(data)
    if magic != MAGIC or codec != ZSTD or not block:
        raise ValueError("Expected a Zstandard-compressed Godot resource")
    count = length // block + 1
    offset = HEADER.size + 4 * count
    if offset > len(data) - 4:
        raise ValueError("Truncated scene block table")
    sizes = struct.unpack_from(f"<{count}I", data, HEADER.size)
    if offset + sum(sizes) + 4 != len(data) or data[-4:] != MAGIC:
        raise ValueError("Invalid scene block sizes or trailer")
    result = bytearray()
    for size in sizes:
        chunk = zstd.decompress(data[offset : offset + size])
        if len(chunk) != min(block, length - len(result)):
            raise ValueError("Invalid scene block length")
        result.extend(chunk)
        offset += size
    return bytes(result)


def encode(body: bytes) -> bytes:
    block = min(BLOCK, 1 << max(16, len(body).bit_length()))
    chunks = [
        zstd.compress(body[i : i + block], level=19)
        for i in range(0, len(body) + 1, block)
    ]
    header = HEADER.pack(MAGIC, ZSTD, block, len(body))
    sizes = struct.pack(f"<{len(chunks)}I", *map(len, chunks))
    return header + sizes + b"".join(chunks) + MAGIC


def field(name: str, kind: int, value: int) -> bytes:
    key = name.encode() + b"\0"
    return struct.pack("<II", 5, len(key)) + key + struct.pack("<II", kind, value)


SCENE_HEADER = struct.Struct("<5I")
EMPTY_REFERENCES = (
    field("conn_count", 3, 0)
    + field("conns", 32, 0)
    + field("node_paths", 30, 0)
    + field("id_paths", 30, 0)
    + field("editable_instances", 30, 0)
    + field("version", 3, 3)
)
SCENE_LAYOUTS = {
    SCENE_HEADER.pack(0, 0, 4, minor, 6): tuple(
        EMPTY_REFERENCES + struct.pack("<II", index, 1) + b"RSRC" for index in (8, last)
    )
    for minor, last in ((7, 124), (8, 128))
}


def stable_node_ids(body: bytes) -> bytes:
    trailers = SCENE_LAYOUTS.get(body[:SCENE_HEADER.size])
    if not trailers or not body.endswith(trailers):
        return body
    marker = field("node_count", 3, 0)[:-4]
    if body.count(marker) != 1:
        return body
    start = body.index(marker) + len(marker)
    if start + 4 > len(body):
        return body
    (count,) = struct.unpack_from("<I", body, start)
    if not 0 < count <= 65535:
        return body
    start += 4
    nodes = field("nodes", 32, 0)[:-4]
    if not body.startswith(nodes, start) or start + len(nodes) + 4 > len(body):
        return body
    (length,) = struct.unpack_from("<I", body, start + len(nodes))
    ids = start + len(nodes) + 4 + 4 * length
    header = field("node_ids", 32, count)
    if not body.startswith(header, ids):
        return body
    ids += len(header)
    end = len(body) - len(trailers[0])
    if end != ids + 4 * count:
        return body
    return body[:ids] + struct.pack(f"<{count}I", *range(1, count + 1)) + body[end:]


def compact(path: Path, streamed: bool = False) -> int:
    data = path.read_bytes()
    if len(data) < 32768 or HEADER.unpack_from(data)[:3] != (MAGIC, ZSTD, 4096):
        return 0
    original = decode(data)
    if streamed:
        original = stable_node_ids(original)
    candidate = encode(original)
    if len(candidate) >= len(data):
        return 0
    if decode(candidate) != original:
        raise ValueError(f"Lossless check failed for {path}")
    temp = path.with_suffix(".scn.tmp")
    temp.write_bytes(candidate)
    temp.replace(path)
    return len(data) - len(candidate)


def texture_levels(data: bytes) -> list[bytes]:
    if len(data) < 52 or data[:8] != b"GST2\x01\x00\x00\x00":
        return []
    codec, width, height, mips = struct.unpack_from("<IHHI", data, 36)
    if codec != 2 or not width or not height or mips >= max(width, height).bit_length():
        return []
    offset = 52
    levels = []
    for _ in range(mips + 1):
        if offset + 4 > len(data):
            return []
        size = struct.unpack_from("<I", data, offset)[0]
        offset += 4
        level = data[offset:offset + size]
        if len(level) != size or level[:4] != b"RIFF" or level[8:16] != b"WEBPVP8L":
            return []
        if struct.unpack_from("<I", level, 4)[0] + 8 != size:
            return []
        levels.append(level)
        offset += size
    return levels if offset == len(data) else []


def webp_pixels(data: bytes) -> bytes:
    return subprocess.check_output(["dwebp", "-quiet", "-pam", "-o", "-", "--", "-"], input=data)


def compact_texture(path: Path) -> int:
    data = path.read_bytes()
    levels = texture_levels(data)
    if not levels:
        return 0
    result = bytearray(data[:52])
    for level in levels:
        if len(level) >= 4096:
            candidate = subprocess.check_output(
                ["cwebp", "-quiet", "-lossless", "-exact", "-m", "4", "-q", "85", "-o", "-", "--", "-"],
                input=level,
            )
            if len(candidate) < len(level):
                if webp_pixels(candidate) != webp_pixels(level):
                    raise ValueError(f"Lossless texture check failed for {path}")
                level = candidate
        result.extend(struct.pack("<I", len(level)))
        result.extend(level)
    if len(result) == len(data):
        return 0
    temp = path.with_suffix(".ctex.tmp")
    temp.write_bytes(result)
    temp.replace(path)
    return len(data) - len(result)


def main(game: Path, origins: Path | None = None) -> None:
    if game.name != "game" or not game.parent.name.startswith("expedition-"):
        raise SystemExit("Expected a disposable expedition export directory")
    imports = game / ".godot" / "imported"
    if origins and shutil.which("cwebp") and shutil.which("dwebp"):
        with ThreadPoolExecutor(max_workers=2) as workers:
            saved = list(workers.map(compact_texture, sorted(imports.glob("*.ctex"))))
        print(f"Repacked {sum(bool(n) for n in saved)} textures, {sum(saved):,} bytes saved in staging")
    if zstd is None:
        print("Keeping native scene compression. Python 3.14 enables smaller exports.")
        return
    paths = [
        game / "assets" / "valley_tiles.scn",
        *sorted((game / "assets").glob("tailor_*.scn")),
        *sorted(imports.glob("*.glb-*.scn")),
        *sorted((game / "homelands").glob("*.scn")),
    ]
    streamed = set()
    if origins:
        from expedition_heroes import pack_sources

        streamed = {
            Path(name).name for group in pack_sources(origins).values() for name in group
        }
    savings = []
    for path in paths:
        if path.name.startswith("region_ground.glb-"):
            continue  # Replaced by the tiled valley on every platform.
        source = path.name.split("-", 1)[0] if path.parent == imports else path.name
        savings.append(compact(path, source in streamed))
    print(f"Repacked {sum(bool(n) for n in savings)} scenes, {sum(savings):,} bytes saved in staging")


if __name__ == "__main__":
    main(Path(sys.argv[1]).resolve(), Path(sys.argv[2]) if len(sys.argv) > 2 else None)

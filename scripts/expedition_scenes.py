"""Recompress staged Godot 4.7 scenes without reserializing any resources."""

import struct
import sys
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
BLOCK = 256 * 1024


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
    chunks = [
        zstd.compress(body[i : i + BLOCK], level=15)
        for i in range(0, len(body) + 1, BLOCK)
    ]
    header = HEADER.pack(MAGIC, ZSTD, BLOCK, len(body))
    sizes = struct.pack(f"<{len(chunks)}I", *map(len, chunks))
    return header + sizes + b"".join(chunks) + MAGIC


def compact(path: Path) -> int:
    data = path.read_bytes()
    if len(data) < 32768 or HEADER.unpack_from(data)[:3] != (MAGIC, ZSTD, 4096):
        return 0
    original = decode(data)
    candidate = encode(original)
    if len(candidate) >= len(data):
        return 0
    if decode(candidate) != original:
        raise ValueError(f"Lossless check failed for {path}")
    temp = path.with_suffix(".scn.tmp")
    temp.write_bytes(candidate)
    temp.replace(path)
    return len(data) - len(candidate)


def main(game: Path) -> None:
    if game.name != "game" or not game.parent.name.startswith("expedition-"):
        raise SystemExit("Expected a disposable expedition export directory")
    if zstd is None:
        print("Keeping native scene compression. Python 3.14 enables smaller exports.")
        return
    imports = game / ".godot" / "imported"
    paths = [
        game / "assets" / "valley_tiles.scn",
        *sorted(imports.glob("*.glb-*.scn")),
        *sorted((game / "homelands").glob("*.scn")),
    ]
    savings = []
    for path in paths:
        if path.name.startswith("region_ground.glb-"):
            continue  # Replaced by the tiled valley on every platform.
        savings.append(compact(path))
    print(f"Repacked {sum(bool(n) for n in savings)} scenes, {sum(savings):,} bytes saved in staging")


if __name__ == "__main__":
    main(Path(sys.argv[1]).resolve())

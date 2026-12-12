"""Assemble an offline split view of four 1280x720 benchmark series."""

from argparse import ArgumentParser
from pathlib import Path
from shutil import copyfile
from struct import unpack
from tempfile import mkdtemp


def build():
    parser = ArgumentParser(description=__doc__)
    for platform in ["mac", "web"]:
        for stage in ["before", "after"]:
            parser.add_argument(
                f"--{platform}-{stage}", required=True, type=Path,
                help="Path prefix before -fenn.png or a folder containing fenn.png",
            )
    sources = {}
    for group, path in vars(parser.parse_args()).items():
        for region in ["fenn", "rook"]:
            for suffix in ["", "-clean"]:
                view = f"{region}{suffix}.png"
                src = path / view if path.is_dir() else Path(f"{path}-{view}")
                with src.open("rb") as f:
                    header = f.read(24)
                if header[:8] != b"\x89PNG\r\n\x1a\n" or unpack(">II", header[16:]) != (1280, 720):
                    parser.error(f"{src} needs a native 1280x720 PNG")
                sources[f"{group}-{view}"] = src

    scratch = Path(__file__).resolve().parents[1] / "client" / "tmp"
    scratch.mkdir(exist_ok=True)
    dest = Path(mkdtemp(prefix="field-comparison-", dir=scratch))
    for name, src in sources.items():
        copyfile(src, dest / name)
    copyfile(Path(__file__).with_suffix(".html"), dest / "index.html")
    print(dest / "index.html")


if __name__ == "__main__":
    build()

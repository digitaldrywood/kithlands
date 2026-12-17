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
    parser.add_argument("--geology", action="store_true", help="Include FIELD_GEOLOGY formation views")
    parser.add_argument("--orbit", action="store_true", help="Include four FIELD_ORBIT views per scene")
    parser.add_argument("--air", action="store_true", help="Include FIELD_AIR shaft and vent views")
    parser.add_argument("--exposures", action="store_true", help="Include FIELD_EXPOSURES light and weather views")
    paths = vars(parser.parse_args())
    formations = {}
    if paths.pop("geology"):
        formations = {"fenn": ["-atoll"], "rook": ["-basalt", "-caldera"]}
    exposures = paths.pop("exposures")
    air = paths.pop("air")
    orbit = paths.pop("orbit")
    suffixes = ["", "-clean"]
    if orbit:
        suffixes.extend(f"-orbit{yaw}" for yaw in (-80, 120, 180, 0))
    if air:
        suffixes.extend(["-axis", "-side"])
    if exposures:
        suffixes.extend(["-noon", "-night", "-weather"])
    sources = {}
    for group, path in paths.items():
        for region in ["fenn", "rook"]:
            for suffix in suffixes + formations.get(region, []):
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
    page = Path(__file__).with_suffix(".html").read_text()
    if formations:
        options = "".join(
            f'<option data-land="{region}" value="{suffix}">{suffix[1:].title()}</option>'
            for region, views in formations.items()
            for suffix in views
        )
        arrival = '<option value="">Arrival</option>'
        page = page.replace(arrival, arrival + options)
    if air or orbit or exposures or formations:
        page = page.replace('id="angle" hidden', 'id="angle"')
    for group, enabled in [("orbit", orbit), ("air", air), ("exposures", exposures)]:
        if not enabled:
            start = page.index(f"<!-- {group} -->")
            end = f"<!-- /{group} -->"
            page = page[:start] + page[page.index(end, start) + len(end):]
    (dest / "index.html").write_text(page)
    print(dest / "index.html")


if __name__ == "__main__":
    build()

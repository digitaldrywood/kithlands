"""Review browser captures or compare before and after series at 1280x720."""

from argparse import ArgumentParser
from os import link
from pathlib import Path
from shutil import copyfile
from struct import unpack
from tempfile import mkdtemp


def build():
    parser = ArgumentParser(description=__doc__)
    for platform in ["mac", "web"]:
        for stage in ["before", "after"]:
            parser.add_argument(
                f"--{platform}-{stage}", required=platform == "web" and stage == "after", type=Path,
                help="Path prefix before -fenn.png or a folder containing fenn.png",
            )
    parser.add_argument("--geology", action="store_true", help="Include FIELD_GEOLOGY formation views")
    parser.add_argument("--glass", action="store_true", help="Include nine FIELD_GLASS architecture views")
    parser.add_argument("--doorways", action="store_true", help="Include --glass and FIELD_DOORWAYS lighting pairs")
    parser.add_argument("--crowns", action="store_true", help="Include --glass and FIELD_CROWNS roof silhouettes")
    parser.add_argument("--coast", action="store_true", help="Include FIELD_COAST_MOTION samples and geology")
    parser.add_argument("--recording", action="store_true", help="Play all 145 JPEGs per camera sweep instead of nine samples")
    parser.add_argument("--orbit", action="store_true", help="Include four FIELD_ORBIT views per scene")
    parser.add_argument("--air", action="store_true", help="Include FIELD_AIR shaft and vent views")
    parser.add_argument("--exposures", action="store_true", help="Include FIELD_EXPOSURES light and weather views")
    paths = vars(parser.parse_args())
    metal = bool(paths["mac_before"] or paths["mac_after"])
    paired = bool(paths["mac_after"] and not paths["mac_before"] and not paths["web_before"])
    split = paired or bool(paths["web_before"])
    if metal and not paired and not (paths["mac_before"] and paths["mac_after"] and split):
        parser.error("Supply both after captures for a renderer comparison or all four for before and after")
    coast = paths.pop("coast")
    recording = paths.pop("recording")
    views = {"fenn": [], "rook": []}
    if paths.pop("geology") or coast:
        views["fenn"].append("-atoll")
        views["rook"].extend(["-basalt", "-caldera"])
    doorways = paths.pop("doorways")
    crowns = paths.pop("crowns")
    if paths.pop("glass") or doorways or crowns:
        angles = ["entry", "roof", "threshold"]
        if crowns:
            angles.append("crown")
        if doorways:
            angles.extend(["unlit", "lit"])
        for region, building in [("fenn", "glasshouse"), ("fenn", "dispensary"), ("rook", "kiln")]:
            views[region].extend(f"-{building}-{angle}" for angle in angles)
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
    paths = {key: path for key, path in paths.items() if path is not None}
    for group, path in paths.items():
        for region, scenes in views.items():
            shots = suffixes + scenes
            arcs = ["coast", "vent"] if region == "rook" else ["coast"]
            if recording:
                folder = path / "coast" if group.startswith("web_") else Path(f"{path}-coast")
                for arc in arcs:
                    for frame in range(145):
                        name = f"{region}-{arc}-{frame:03d}.jpg"
                        src = folder / name
                        if not src.is_file() or src.stat().st_size < 4:
                            parser.error(f"Missing recording frame {src}")
                        with src.open("rb") as f:
                            start = f.read(2)
                            f.seek(-2, 2)
                            if start != b"\xff\xd8" or f.read(2) != b"\xff\xd9":
                                parser.error(f"Invalid JPEG recording frame {src}")
                        sources[f"{group}-{name}"] = src
            elif coast:
                for arc in arcs:
                    shots.extend(f"-{arc}{frame:02d}" for frame in range(9))
            for suffix in shots:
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
        if src.suffix == ".jpg":
            try:
                link(src, dest / name)
                continue
            except OSError:
                pass
        copyfile(src, dest / name)
    page = Path(__file__).with_suffix(".html").read_text()
    page = "".join(
        line for line in page.splitlines(keepends=True)
        if ((metal and not paired) or "data-metal" not in line) and (split or "data-split" not in line)
    )
    if paired:
        page = page.replace("Terrain studies", "Metal and WebGL")
        page = page.replace('id="before"', 'id="before" data-source="mac_after"')
        page = page.replace("Before ↗", "Left · Mac Metal ↗").replace("After ↗", "Right · Browser WebGL ↗")
        page = page.replace("Original terrain", "Mac Metal capture").replace("Revised terrain", "Browser WebGL capture")
        page = page.replace("Percentage of original view", "Percentage of Mac Metal view")
    elif not metal:
        title = "Browser comparison" if split else "Browser review only"
        page = page.replace("Terrain studies", title + " · Chrome WebGL")
    if not split:
        page = page.replace("Revised terrain", "Browser capture")
        page = page.replace('<a id="after">After ↗</a>', '<a id="after" download>Download PNG</a>')
    options = "".join(
        f'<option data-land="{region}" value="{suffix}">{suffix[1:].replace("-", " · ").title()}</option>'
        for region, scenes in views.items()
        for suffix in scenes
    )
    if coast or recording:
        frames = 145 if recording else 9
        options += f'<option value="-coast" data-motion="{frames}">Coast · Camera sweep</option>'
        options += f'<option value="-vent" data-land="rook" data-motion="{frames}">Caldera vent · Camera sweep</option>'
    if recording:
        page = page.replace("Original PNGs", "JPEG sweeps and PNG stills")
    arrival = '<option value="">Arrival</option>'
    page = page.replace(arrival, arrival + options)
    if air or orbit or exposures or options:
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

"""Detect a hard water horizon in 1280x720 FIELD_AIR Fenn side captures.

Run python3 scripts/field_horizon_test.py path/to/*fenn-side.png
Requires ImageMagick 7. Tests a fixed camera, not arbitrary gameplay views.
"""

from argparse import ArgumentParser
from pathlib import Path
from statistics import median
from struct import unpack
from subprocess import CalledProcessError, check_output

# Open water between the last tall kelp and the dome's crystal. Stop above
# the roof. Scan from the top so moving the far plane won't hide the seam.
LEFT, TOP, WIDTH, HEIGHT = 860, 0, 280, 180


def water_rows(path):
    with path.open("rb") as f:
        header = f.read(24)
    if (
        len(header) != 24
        or header[:8] != b"\x89PNG\r\n\x1a\n"
        or unpack(">II", header[16:]) != (1280, 720)
    ):
        raise ValueError(f"{path} needs a native 1280x720 PNG")
    crop = f"{WIDTH}x{HEIGHT}+{LEFT}+{TOP}"
    pixels = check_output(
        ["magick", str(path), "-crop", crop, "+repage", "-depth", "8", "rgb:-"]
    )
    if len(pixels) != WIDTH * HEIGHT * 3:
        raise ValueError(f"Unexpected crop size for {path}")
    # Approximate Rec. 709 luma in display code values, on a 0–255 scale.
    rgb = zip(pixels[::3], pixels[1::3], pixels[2::3])
    luma = [(54 * r + 183 * g + 19 * b) / 256 for r, g, b in rgb]
    if max(luma) - min(luma) < 1 or median(pixels[2::3]) <= median(pixels[::3]):
        raise ValueError(f"Missing blue water or blank capture in {path}")
    return [luma[i : i + WIDTH] for i in range(0, len(luma), WIDTH)]


def strongest_step(rows, gap):
    # Take the median of signed differences before the absolute value. A
    # bubble, moving fish or ripple affects too few columns in one direction.
    return max(
        (abs(median(b - a for a, b in zip(rows[y - gap], rows[y]))), TOP + y)
        for y in range(gap, len(rows))
    )


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("captures", nargs="+", type=Path)
    failed = False
    for path in parser.parse_args().captures:
        try:
            rows = water_rows(path)
        except (OSError, ValueError, CalledProcessError) as exc:
            parser.error(str(exc))
        # Allow normal caustics. Flag a coherent 5% display step, or an
        # 8% step over three pixels if antialiasing softens the boundary.
        for gap, limit in [(1, 12), (3, 20)]:
            delta, y = strongest_step(rows, gap)
            failed |= delta >= limit
            verdict = "FAIL" if delta >= limit else "PASS"
            print(
                f"{verdict} {path} {gap}px median luma step {delta:.2f} "
                f"at y={y} (limit {limit})"
            )
    return int(failed)


if __name__ == "__main__":
    raise SystemExit(main())

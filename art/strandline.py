"""Seamless shell and scree bed. Rebuild with uv run art/strandline.py.

Two metres square. RG encodes the horizontal normal components, B is
ambient visibility, A is antialiased solid coverage. Treat all four channels
as linear data, including the normals and contact shadows outside the mask.
"""

# /// script
# dependencies = ["numpy", "Pillow", "scipy"]
# ///
from pathlib import Path

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter


def shard(rng, x, y):
    """Clip the tilted cleavage plane against chipped, unequal side planes."""
    d = 1 - np.abs(x)
    count = rng.integers(5, 10)
    for i in range(count):
        a = (i + rng.uniform(-0.27, 0.27)) * np.pi * 2 / count
        d = np.minimum(d, rng.uniform(0.58, 1.03) - x * np.cos(a) - y * np.sin(a))
    d += 0.033 * np.sin(x * 18 + y * 7) * np.cos(y * 11)
    plane = 0.29 + rng.uniform(-0.14, 0.14) * x + rng.uniform(-0.1, 0.1) * y
    joint = y + rng.uniform(-0.7, 0.7) * x + rng.uniform(-0.45, 0.45)
    plane -= 0.12 * np.abs(joint) + 0.045 * np.tanh(28 * joint)
    return np.minimum(plane, d * 1.65)


def shell(rng, x, y):
    """Fluted fan, or a broken whorl around a raised central boss."""
    if rng.random() < 0.35:
        r = np.hypot(x, y)
        a = np.arctan2(y, x)
        lip = 1 - r + 0.13 * np.sin(a) - 0.06 * np.cos(3 * a)
        turn = 0.5 + 0.5 * np.cos(a - 15 * r)
        height = 0.21 + 0.37 * (1 - r) - 0.21 * turn**4
        return np.minimum(height, lip * 2)
    hinge = x + 0.86
    a = np.arctan2(y, hinge)
    flute = 0.5 + 0.5 * np.cos(a * rng.uniform(28, 40))
    r = np.hypot(hinge, y * 1.12)
    lip = np.minimum(1.77 - r + 0.085 * flute, 0.73 * hinge - np.abs(y))
    dome = 0.12 + 0.29 * (1 - x**2 - y**2 * 0.74)
    grooves = 0.096 * flute + 0.024 * np.sin(35 * r)
    return np.minimum(dome + grooves, lip * 2.6)


def bake():
    size = 512
    n = 2 * size
    rng = np.random.default_rng(60373)
    bed = np.zeros((n, n))
    y, x = np.mgrid[:n, :n]
    # Fold the placement probabilities into broad, winding deposits.
    bands = np.sin((x + 2 * y) * (2 * np.pi / n) + 1.56 * np.cos(x * (6 * np.pi / n)))
    density = 0.27 + 0.55 * (0.5 + 0.5 * bands) ** 2
    sizes = 0.035 + 0.195 * rng.power(0.44, 860)
    area = 0
    for length in sizes:
        for _ in range(18):
            j, i = rng.integers(0, n, 2)
            if bed[j, i] == 0 and rng.random() < density[j, i]:
                break
        else:
            continue
        radius = length * n / 4
        extent = int(np.ceil(1.7 * radius))
        v, u = np.mgrid[-extent : extent + 1, -extent : extent + 1]
        angle = rng.uniform(0, np.pi * 2)
        c, s = np.cos(angle), np.sin(angle)
        a = (u * c + v * s) / radius
        b = (v * c - u * s) / radius
        if length > 0.105 and rng.random() < 0.068:
            shape = shell(rng, a, b * 1.16)
        else:
            shape = shard(rng, a, b / rng.uniform(0.31, 0.87))
        # Heights in texels. Wrap individual deposits before differentiation.
        idx = (j + v) % n, (i + u) % n
        old = bed[idx]
        area += np.count_nonzero((shape > 0) & (old == 0))
        bed[idx] = np.maximum(old, shape * radius)
        if area > 0.37 * n**2:
            break
    coverage = bed > 0
    height = gaussian_filter(bed, 0.95, mode="wrap")
    slopes = np.stack(
        [(np.roll(height, 1, k) - np.roll(height, -1, k)) * 0.5 for k in (1, 0)],
        axis=-1,
    )
    # Sample horizons at three scales on the sand and between overlapping lips.
    shade = np.zeros_like(bed)
    for d in (2, 7, 17):
        for k in (0, 1):
            for sign in (-1, 1):
                rise = (np.roll(height, d * sign, k) - height) / d
                shade += np.clip(rise, 0, 1) / 12
    # Integrate over the footprint first, then normalize the resulting slope.
    def down(field):
        return field.reshape(size, 2, size, 2, -1).mean(axis=(1, 3))

    normal = down(slopes)
    normal /= np.sqrt(1 + np.sum(normal**2, axis=2, keepdims=True))
    # Quantize shallow gradients before the lossless WebP mip chain.
    # Preserve a neutral normal and all five supersampled coverage levels.
    encoded = 0.5 + np.rint(24 * normal) / 48
    visibility = 1 - np.rint(24 * down(shade)) / 24
    data = np.dstack((encoded, visibility, down(coverage)))
    print(f"Fragment coverage {coverage.mean():.1%}")
    return Image.fromarray(np.uint8(np.rint(255 * data)))


if __name__ == "__main__":
    bake().save(Path(__file__).resolve().parents[1] / "godot/surfaces/strandline.png")

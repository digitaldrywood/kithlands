"""Tileable turf and wave-response maps. Run uv run art/riparian_maps.py."""

# /// script
# dependencies = ["numpy", "Pillow", "scipy"]
# ///
from pathlib import Path
import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter, map_coordinates

out = Path(__file__).resolve().parents[1] / "godot" / "surfaces"
rng = np.random.default_rng(35739)
size = 384
y, x = np.mgrid[0:size, 0:size].astype(np.float32)


def field(radius):
    a = gaussian_filter(rng.normal(size=x.shape), radius, mode="wrap")
    return a / a.std()


def packed(name, h, tone, mask):
    # Central differences use wrapped neighbours at the texture seam.
    slopes = np.dstack([(np.roll(h, 1, i) - np.roll(h, -1, i)) * 0.5 for i in (1, 0)])
    slopes /= np.sqrt(1 + (slopes**2).sum(axis=2, keepdims=True))
    maps = np.dstack((slopes * 0.5 + 0.5, tone, mask))
    Image.fromarray(np.uint8(np.clip(maps, 0, 1) * 255)).save(out / (name + ".png"))


# Layer overlapping blades and bent seed stalks over moss. Each blade casts
# a shallow shadow on its neighbour and has a curved midrib.
tufts = np.zeros_like(x)
wind = field(31)
for _ in range(4400):
    i, j = rng.integers(0, size, 2)
    length = rng.uniform(3, 15)
    span = rng.uniform(0.9, 2.9)
    a = wind[j, i] + rng.normal() * 0.83
    c, s = np.cos(a), np.sin(a)
    r = int(length + span)
    v, u = np.mgrid[-r : r + 1, -r : r + 1]
    t = (u * c + v * s) / length
    side = (u * s - v * c) / span + t * t * rng.uniform(-1, 1)
    shape = np.clip(4 * t * (1 - t) - side * side, 0, 1)
    idx = (j + v) % size, (i + u) % size
    tufts[idx] = np.maximum(tufts[idx], shape**0.48 * rng.uniform(0.38, 1))
dust = field(0.65)
patch = field(11)
packed(
    "sward",
    tufts * 1.25 + dust * 0.12 + patch * 0.4,
    0.38 + 0.39 * tufts + patch * 0.085 + dust * 0.046,
    0.6 + 0.26 * tufts + patch * 0.15,
)

# Directional capillary ripples ride on slower rolling waves. Warp the
# coordinate field to avoid mechanically parallel crests.
warp = field(17) * 4.6 + field(4) * 0.42
waves = map_coordinates(
    field((2.5, 12)) * 0.75 + field((0.8, 5)) * 0.21 + field((6, 19)) * 0.64,
    [y + warp, x],
    order=1,
    mode="grid-wrap",
)
packed(
    "swell",
    waves * 1.46,
    0.48 + 0.17 * waves,
    0.5 + 0.19 * field(1.35) + 0.11 * field(6),
)

# A seamless understory of individual serrated leaves to break the broad
# silhouette of the crown. RGB stores normals and value, alpha is coverage.
height = np.zeros_like(x)
tone = np.zeros_like(x)
for _ in range(320):
    i, j = rng.integers(0, size, 2)
    length = rng.uniform(12, 27)
    width = length * rng.uniform(0.33, 0.62)
    phase = rng.uniform(-np.pi, np.pi)
    u, v = np.mgrid[-30:31, -30:31]
    t = (np.cos(phase) * u + np.sin(phase) * v) / length
    f = (np.cos(phase) * v - np.sin(phase) * u) / width
    side = abs(f)
    shape = 1 - t * t - side**1.19 + 0.057 * np.cos(36 * t - 4 * side)
    keep = shape > 0
    idx = (j + v[keep]) % size, (i + u[keep]) % size
    rib = np.exp(-side * side * 190)
    vein = np.maximum(0, np.cos(25 * t - side * 11)) ** 8
    height[idx] = (shape * 1.6 + 0.43 * rib + 0.18 * vein)[keep]
    tone[idx] = (rng.uniform(0.25, 0.67) + 0.16 * shape + 0.22 * rib + 0.13 * vein)[
        keep
    ]
packed("leaflets", height, tone, np.clip(height * 9, 0, 1))

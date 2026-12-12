"""Bake seamless cleaved stone. Run uv run art/weathered_stone.py."""

# /// script
# dependencies = ["numpy", "Pillow", "scipy"]
# ///
from pathlib import Path

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter
from scipy.spatial import cKDTree

rng = np.random.default_rng(8812)
size = 320
y, x = np.mgrid[:size, :size]


def field(radius):
    noise = gaussian_filter(rng.normal(size=x.shape), radius, mode="wrap")
    return noise / noise.std()


# Weathered joints between plates. Periodic neighbours prevent edge seams
# where UVs wrap on a long wall. Slightly chipped lips catch sliding light.
sites = rng.random((29, 2)) * size
warp = np.dstack([field(11), field(9)]) * 4.6
warp += np.dstack([field(2.2), field(2.5)]) * 1.2
d, ids = cKDTree(sites, boxsize=size).query(np.dstack((x, y)) + warp, k=2)
gap = d[:, :, 1] - d[:, :, 0]
grit = field(0.59)
ridge = field((2, 9))
rind = field(6)
grain = field(1.72)
edge = np.exp(-gap / 3.8)
vein = np.sin(2 * np.pi * (8 * y + x) / size + 1.33 * field(12) + 0.24 * ridge)
step = rng.normal(size=len(sites))[ids[:, :, 0]]
height = step * 0.37 + 0.52 * rind + 0.24 * grain + 0.13 * grit
height += 0.35 * vein + 0.19 * ridge - 1.75 * edge
slopes = np.dstack(
    [(np.roll(height, 1, i) - np.roll(height, -1, i)) * 0.5 for i in (1, 0)]
)
slopes /= np.sqrt(1.0 + (slopes**2).sum(axis=2, keepdims=True))
# Blue stores occlusion. Alpha is microsurface roughness, including the
# softer pores inside bedding planes and polished edges of hard inclusions.
ao = 1.0 - 0.37 * edge + 0.19 * (height - gaussian_filter(height, 4, mode="wrap"))
rough = 0.73 + 0.13 * edge + 0.06 * grit + 0.039 * step - 0.081 * vein
tile = np.dstack((slopes * 0.5 + 0.5, ao, rough))
out = Path(__file__).resolve().parents[1] / "godot" / "surfaces"
Image.fromarray(np.uint8(np.clip(tile, 0, 1) * 255)).save(out / "cleft.png")

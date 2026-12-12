"""Bake a repeatable worn surface shared by paving, inlays and trails.

uv run art/lithic.py
RG = tangent normal xy, B = cavity occlusion, A = linear mineral roughness.
All neighbourhood operations wrap, including the last step of differentiation.
"""

# /// script
# dependencies = ["numpy", "Pillow", "scipy"]
# ///

from pathlib import Path

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter


def bake(size=256):
    rng = np.random.default_rng(1742)
    shape = (size, size)

    def blur(data, radius):
        return gaussian_filter(data, radius, mode="wrap")

    def noise(radius):
        field = blur(rng.standard_normal(shape), radius)
        return field / field.std()

    def sat(data):
        return np.clip(data, 0, 1)

    # Tilted compression bands thread through a bed of contrasting grains.
    y, x = np.indices(shape, dtype=float) / size
    seam = noise(7) + 0.32 * noise(2) + 0.08 * noise(0.68)
    phase = 2 * np.pi * (x * 2 - y * 3) + seam * 1.37
    vein = sat(1 - np.abs(np.sin(phase)) * 5.4)
    planes = noise(3.1) + noise(11.0) * 0.7
    flakes = sat(planes * 1.52) - sat(-planes * 1.06)
    pores = sat((noise(0.76) - 1.56) * 1.68)
    grains = noise(0.54)
    mica = sat(grains - 1.19)
    # Chisel marks cut the beds. Worn high spots catch narrow highlights.
    score = sat((noise((0.47, 3.8)) - 1.43) * 1.31)
    height = 0.41 * planes + 0.23 * flakes + 0.22 * vein
    height += 0.085 * grains + 0.19 * mica - 0.8 * pores - 0.41 * score
    slopes = np.stack(
        [np.roll(height, 1, i) - np.roll(height, -1, i) for i in (1, 0)], axis=-1
    )
    normal = slopes / np.sqrt(1 + np.sum(slopes**2, axis=-1, keepdims=True))
    cavity = sat(1 + 0.45 * (height - blur(height, 2)) - 0.18 * pores)
    rough = 0.68 - 0.12 * flakes - 0.15 * vein - 0.14 * mica + 0.21 * pores
    channels = np.dstack((normal * 0.5 + 0.5, cavity, sat(rough)))
    return Image.fromarray(np.rint(channels * 255).astype(np.uint8))


if __name__ == "__main__":
    bake().save(Path(__file__).resolve().parents[1] / "godot/surfaces/lithic.png")

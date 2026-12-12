"""Tileable mask for the nine homelands. Run uv run art/geology.py."""

# /// script
# dependencies = ["numpy", "Pillow", "scipy"]
# ///
from pathlib import Path

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter
from scipy.spatial import cKDTree

rng = np.random.default_rng(8354)
size = 768
y, x = np.mgrid[0:size, 0:size].astype(float)


def dust(scale):
    field = gaussian_filter(rng.normal(size=x.shape), scale, mode="wrap")
    return field / field.std()


def cracks(n, warp):
    sites = rng.random((n, 2)) * size
    tree = cKDTree(sites, boxsize=size)

    def bend(field):
        return field + warp * (dust(32) * 5.5 + dust(8) * 1.3 + dust(2) * 0.68)

    dist, _ = tree.query(np.stack([bend(y), bend(x)], axis=2), k=2)
    return dist[:, :, 1] - dist[:, :, 0]


# Wide plates and weathered hairline fractures.
large = cracks(62, 0.82)
small = cracks(290, 1.6)
grain = dust(0.52)
fissure = np.exp(-large * 0.39) + 0.27 * np.exp(-small * 0.9)
stone = 0.38 + 0.29 * (1 - np.exp(-large * 0.118)) + dust(12) * 0.083 + grain * 0.036
# Flow lines in sand and a mesh of underwater highlights.
ripple = 0.5 + 0.5 * np.sin(
    (x * 3 + y * 37) * np.pi * 2 / size
    + dust(22) * 1.15
    + dust(87) * 2.8
    + dust(5) * 0.14
)
caustic = np.exp(-cracks(112, 2.7) * 0.265)
weather = np.dstack((fissure, stone, ripple, caustic))
out = Path(__file__).resolve().parents[1] / "godot" / "surfaces"
Image.fromarray(np.uint8(np.clip(weather, 0, 1) * 255)).save(out / "geology.png")

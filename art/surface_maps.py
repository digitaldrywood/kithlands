"""Original seamless ground and timber relief. Run with uv run art/surface_maps.py."""

# /// script
# dependencies = ["numpy", "Pillow","scipy"]
# ///
from pathlib import Path

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter, map_coordinates

out = Path(__file__).resolve().parents[1] / "godot" / "surfaces"
out.mkdir(exist_ok=True)
rng = np.random.default_rng(2274)
n = 768
y, x = np.mgrid[0:n, 0:n].astype(np.float32)


def field(s):
    a = gaussian_filter(rng.normal(size=x.shape).astype(np.float32), s, mode="wrap")
    return a / a.std()


def bake(name, height, value, depth):
    a, b = np.gradient(height)
    v = np.dstack((-b * depth, -a * depth, np.ones_like(a)))
    v /= np.linalg.norm(v, axis=2, keepdims=True)
    # X,Y slopes, recessed ambient occlusion, diffuse response.
    ao = np.clip(1 + (height - gaussian_filter(height, 6, mode="wrap")) * 0.33, 0.34, 1)
    packed = np.dstack((v[:, :, 0] * 0.5 + 0.5, v[:, :, 1] * 0.5 + 0.5, ao, value))
    Image.fromarray((np.clip(packed, 0, 1) * 255).astype(np.uint8)).save(
        out / (name + ".png")
    )


coarse = field(19)
dust = field(0.45)
grit = field(1.6)
crust = field(4)
gravel = np.zeros_like(x)
# Inclined pebbles with a compressed seam of dirt around their bases.
for _ in range(4500):
    u, v = rng.integers(0, n, 2)
    r = int(2 + rng.power(0.39) * 19)
    b, a = np.mgrid[-r : r + 1, -r : r + 1]
    angle = rng.random() * np.pi
    c, s = np.cos(angle), np.sin(angle)
    d = np.sqrt((a * c + b * s) ** 2 + ((a * s - b * c) * rng.uniform(1, 2.5)) ** 2) / r
    d += 0.038 * grit[(v + b) % n, (u + a) % n]
    h = np.clip((0.86 - d) * 4, 0, 1) * (1.15 - 0.55 * d + 0.2 * a / r) * r**0.46 * 0.48
    idx = (v + b) % n, (u + a) % n
    gravel[idx] = np.maximum(gravel[idx], h)
height = gravel + coarse * 0.45 + crust * 0.21 + grit * 0.12 + dust * 0.062
bake(
    "moraine",
    height,
    0.46 + gravel * 0.16 + coarse * 0.06 + grit * 0.062 + dust * 0.062,
    1.65,
)

warp = field(31) * 4 + field(9) * 0.67
for _ in range(9):
    u, v = rng.integers(0, n, 2)
    a = (x - u + n / 2) % n - n / 2
    b = (y - v + n / 2) % n - n / 2
    warp += 25 * np.tanh(a / 6) * np.exp(-(a * a + 0.25 * b * b) / 870)
fibres = map_coordinates(field((14, 1.3)), [y, x + warp], mode="grid-wrap", order=1)
grain = map_coordinates(field((26, 4)), [y, x + warp], mode="grid-wrap", order=1)
splits = np.clip(-fibres - 1.25, 0, 1)
bake(
    "oak",
    0.14 * grain + 0.12 * fibres - 0.37 * splits + 0.025 * dust,
    0.57 + 0.08 * grain + 0.065 * fibres - 0.17 * splits + 0.026 * dust,
    1.1,
)

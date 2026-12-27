"""Bake original seamless equipment relief. Run with uv run art/finish_maps.py."""

# /// script
# dependencies = ["numpy", "Pillow", "scipy"]
# ///
from pathlib import Path

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter

OUT = Path(__file__).resolve().parents[1] / "godot" / "surfaces"
N = 160
RNG = np.random.default_rng(19011)
Y, X = np.mgrid[:N, :N] / N


def noise(radius):
    layer = gaussian_filter(RNG.normal(size=X.shape), radius, mode="wrap")
    return (layer - layer.mean()) / layer.std()


def bake(name, height, roughness, occlusion, strength):
    # Central differences wrap across tile edges. Green points up in Godot.
    u, v = [
        (np.roll(height, 1, axis=a) - np.roll(height, -1, axis=a)) * strength
        for a in (1, 0)
    ]
    normal = np.dstack([u, -v, np.ones_like(u)])
    normal /= np.linalg.norm(normal, axis=2, keepdims=True)
    # XY tangent normal, cavity visibility and perceptual roughness, all linear.
    packed = np.dstack((normal[:, :, :2] * 0.5 + 0.5, occlusion, roughness))
    image = Image.fromarray(np.rint(np.clip(packed, 0.02, 1) * 255).astype(np.uint8))
    image.save(OUT / f"{name}.png", optimize=True)


def twill():
    # Yarn travels over two threads, then under two. The next row is offset.
    warp = (X + 0.0017 * noise(7)) * 32
    weft = (Y + 0.0015 * noise(8)) * 32
    top = np.sin((warp + weft) * np.pi * 0.5)
    u, v = [np.abs(np.sin(np.pi * t)) ** 0.65 for t in (warp, weft)]
    pile = 0.62 * np.maximum(u, v) + 0.38 * np.where(top > 0, u, v)
    lint = gaussian_filter(noise(0.32), (0.2, 1.2), mode="wrap")
    fold = noise(11)
    bake(
        "twill",
        pile + 0.09 * lint + 0.08 * fold,
        0.83 + 0.04 * fold + 0.02 * lint,
        0.72 + 0.28 * pile,
        0.31,
    )


def hide():
    # Neighbouring grain cells meet along compressed and darkened furrows.
    span = 17
    offset = RNG.uniform(-0.46, 0.46, (span, span, 2))
    u, v = [(p + noise(4) * 0.005) * span for p in (X, Y)]
    first = second = np.full_like(u, 10.0)
    for i in (-1, 0, 1):
        for j in (-1, 0, 1):
            x, y = np.floor(u).astype(int) + i, np.floor(v).astype(int) + j
            d = offset[y % span, x % span]
            r = np.hypot(u - x - 0.5 - d[:, :, 0], v - y - 0.5 - d[:, :, 1])
            second = np.minimum(second, np.maximum(first, r))
            first = np.minimum(first, r)
    pebbles = 1 - np.exp(-5 * (second - first))
    grain = noise(0.63)
    fat = noise(8)
    gloss = 0.63 + 0.065 * fat - 0.091 * pebbles + 0.025 * grain
    bake(
        "hide",
        pebbles + 0.16 * grain + 0.18 * fat,
        gloss,
        0.81 + 0.17 * pebbles + 0.024 * fat,
        0.245,
    )


def steel():
    # Broad hammer marks and interrupted file strokes. Polished highs catch light.
    divots = noise(7)
    patina = noise(2.8)
    marks = np.zeros_like(X)
    for _ in range(52):
        dx, dy = [(p - RNG.random() + 0.5) % 1 - 0.5 for p in (X, Y)]
        angle = RNG.normal(0.37, 0.49)
        along = dx * np.cos(angle) + dy * np.sin(angle)
        across = dy * np.cos(angle) - dx * np.sin(angle)
        groove = (along / RNG.uniform(0.018, 0.141)) ** 2 + (across / 0.0039) ** 2
        marks += np.exp(-groove) * RNG.uniform(0.23, 1.0)
    fleck = noise(0.62)
    h = 0.26 * divots + 0.075 * patina + 0.032 * fleck - 0.44 * marks
    rough = 0.395 + 0.034 * patina - 0.047 * divots + 0.015 * fleck + 0.24 * marks
    bake("forged", h, rough, 0.963 + 0.025 * patina - 0.25 * marks, 0.42)


def complexion():
    oil = noise(9)
    dots = noise(0.48)
    pores = np.minimum(0, dots + 0.93)
    h = 0.075 * noise(1.7) + 0.043 * pores + 0.019 * dots
    bake("pores", h, 0.578 + 0.04 * oil - 0.061 * pores, 0.992 + 0.041 * pores, 0.38)


def links():
    # Match the four-in-one row pitch in wardrobe.py on add-on panels.
    height = np.zeros_like(X)
    for row in range(-1, 6):
        v = ((1 - Y) * 4 - row) / 1.03
        u = ((X * 4 + row % 2 * 0.5 + 0.5) % 1 - 0.5) / 0.391
        leaning = 1 if row % 2 else -1
        u += 0.30 * v * leaning
        d = (np.hypot(u, v) - 0.87) / 0.24
        wire = np.sqrt(np.maximum(0, 1 - d * d))
        height = np.maximum(
            height, np.where(abs(d) < 1, 0.57 + 0.48 * wire + 0.25 * u * leaning, 0)
        )
    high = np.minimum(height, 1)
    bake("links", height, 0.68 - 0.25 * high, 0.44 + 0.55 * high, 0.48)


def strands():
    with Image.open(OUT.parent / "assets" / "hero_Handworked locks.png") as image:
        grain = np.asarray(image.getchannel("R")) / 255.0
    fibers = gaussian_filter(grain, (1.6, 0.42), mode="wrap")
    ridge = np.clip((fibers - 0.48) / 0.5, 0, 1)
    bake("strands", fibers, 0.82 - 0.38 * ridge, 0.78 + 0.22 * ridge, 1.55)


def pelt():
    rng = np.random.default_rng(7513)
    size = 320
    drift = gaussian_filter(rng.normal(size=(size, size)), 14, mode="wrap")
    drift *= 3.8 / drift.std()
    coat = np.zeros_like(drift)
    for width, count, height in [(7, 290, 0.47), (2.4, 1450, 0.36), (1.05, 5100, 0.58)]:
        layer = np.zeros_like(coat)
        for x, y, length, turn in rng.uniform(
            [0, 0, 13, -5], [size, size, 51, 5], (count, 4)
        ):
            rows = np.arange(int(y - length), int(y + length) + 1)[:, None]
            t = (rows - y) / length
            center = x + turn * np.sin(t * 2.6)
            col = center.astype(int) + np.arange(-int(width) - 3, int(width) + 4)
            col += np.rint(drift[rows % size, int(x)]).astype(int)
            pixels = rows % size, col % size
            distance = (col - center - drift[pixels]) / width
            strand = np.maximum(0, 1 - t * t - distance * distance)
            layer[pixels] = np.maximum(layer[pixels], strand ** 0.66 * rng.uniform(0.52, 1))
        coat += height * layer
    coat = gaussian_filter(coat, 0.31, mode="wrap")
    bake("pelt", coat, 0.93 - 0.26 * coat, 0.56 + 0.43 * coat, 0.65)


def fleece():
    rng = np.random.default_rng(41608)
    size = 224
    y, x = np.mgrid[:size, :size] / size
    wool = np.zeros_like(x)
    for span, level in [(10, 0.72), (21, 0.28)]:
        offsets = rng.uniform(-0.36, 0.36, (span, span, 2))
        turns = rng.uniform(-np.pi, np.pi, (span, span))
        spin = rng.choice([-1, 1], (span, span))
        curl = np.zeros_like(x)
        u, v = [
            (axis + 0.06 * gaussian_filter(rng.normal(size=x.shape), 3, mode="wrap"))
            * span
            for axis in (x, y)
        ]
        for i in (-1, 0, 1):
            for j in (-1, 0, 1):
                a = np.floor(u).astype(int) + i
                b = np.floor(v).astype(int) + j
                cell = b % span, a % span
                dx, dy = offsets[cell].transpose(2, 0, 1)
                du, dv = u - a - 0.5 - dx, v - b - 0.5 - dy
                r = np.hypot(du, dv)
                angle = turns[cell] + spin[cell] * np.arctan2(dv, du)
                crimp = np.cos(26 * r + angle + 0.45 * np.sin(3 * angle))
                lock = np.exp(-2.9 * r**2) * (0.76 + 0.24 * crimp)
                curl = np.maximum(curl, lock)
        wool += level * curl
    fuzz = gaussian_filter(rng.normal(size=x.shape), 0.58, mode="wrap")
    pile = wool + 0.1 * fuzz
    bake("fleece", pile, 0.96 - 0.14 * pile, 0.57 + 0.49 * pile, 1.32)


def plumage():
    rng = np.random.default_rng(63210)
    size = 224
    y, x = np.mgrid[:size, :size] / size
    offsets = rng.uniform(-0.09, 0.09, (6, 8, 2))
    warp = gaussian_filter(rng.normal(size=x.shape), 6, mode="wrap")
    warp *= 0.065 / warp.std()
    surface = np.zeros_like(x)
    for row in range(-2, 7):
        u = x * 8 + (row % 2) * 0.5 + warp
        column = np.floor(u).astype(int)
        shift, length = offsets[row % 6, column % 8].transpose(2, 0, 1)
        v = y * 6 - row + length
        axis = u - column - 0.5 - shift * np.cos(2.7 * v)
        width = np.abs(axis) * (1 + length)
        shaft = np.exp(-520 * axis**2)
        barbs = np.sin(2 * np.pi * (11 * (v + 0.71 * width) + 1.7 * axis**2))
        tip = v - 2.2 * width**1.65 - 0.021 * barbs
        vane = 0.56 - 0.51 * width + 0.17 * shaft + 0.053 * barbs
        feather = vane + 0.15 * np.exp(-7 * tip.clip(min=0))
        shadow = 0.43 * np.exp(13 * tip.clip(max=0))
        surface = np.where(tip >= 0, feather, surface - shadow)
    relief = gaussian_filter(surface, 0.53, mode="wrap")
    bake("plumage", relief, 0.78 - 0.46 * relief, 0.55 + 0.65 * relief, 0.82)


def bark():
    warp = X + noise((14, 7)) * 0.021 + noise((4, 2)) * 0.008
    fissures = np.sin(np.pi * (8 * warp + noise((23, 12)) * 0.20)) ** 2
    open_cracks = np.clip(0.65 + 0.50 * noise((8, 3)), 0.1, 1)
    cracks = np.exp(-12 * fissures) * open_cracks
    fiber = noise((3, 0.76))
    plates = noise((6, 3.1))
    grain = noise(0.58)
    ridges = 0.17 * plates + 0.073 * fiber + 0.028 * grain - 0.42 * cracks
    bake(
        "bark",
        ridges,
        0.78 + 0.11 * cracks - 0.041 * plates + 0.026 * grain,
        0.94 - 0.43 * cracks + 0.056 * fiber + 0.06 * plates,
        1.05,
    )

if __name__ == "__main__":
    twill()
    hide()
    steel()
    complexion()
    links()
    strands()
    pelt()
    fleece()
    plumage()
    bark()

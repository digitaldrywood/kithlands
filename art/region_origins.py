"""Growable farm plots and nine prologue landscapes.

Run blender -b --factory-startup --python-exit-code 1 -P art/region_origins.py.
"""

import sys
from math import tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import itertools

from region import (
    V,
    bake,
    bark,
    blade,
    box,
    brass,
    export,
    flower,
    gem,
    leaf,
    leaves,
    maple,
    oak,
    oval,
    pick,
    radial,
    reset,
    rng,
    shaft,
    slate,
    steel,
    u,
    up,
    warm,
)


def garden():
    for wet in [False, True]:
        for sign in [-1, 1]:
            box((0, 0.079, sign * 0.649), (2, 0.14, 0.097), pick(oak))
            box((sign * 0.99, 0.079, 0), (0.105, 0.14, 1.38), pick(oak))
        for i in range(8):
            soil = pick(["392832", "292532"] if wet else ["79402d", "66392b", "613128"])
            box(((i - 3.5) * 0.234, 0.057, 0), (0.229, 0.113, 1.23), soil)
        for x in [-0.992, 0.992]:
            for z in [-0.641, 0.641]:
                shaft((x, 0, z), (x, 0.217, z), 0.105, steel, 5)
                shaft((x, 0.195, z), (x, 0.219, z), 0.108, brass, 5)
        bake("Irrigated" if wet else "Seedbed")
    for j in range(4):
        base = V((j * 0.427 - 0.64, 0.24, u(-0.18, 0.18)))
        for i in range(7):
            d = radial(tau * i / 7)
            oval(
                base + d * 0.096,
                0.128,
                0.19,
                0.124,
                pick(["d38119", "ef9333", "e28d1a"]),
            )
            blade(
                base - up * 0.14, d * 0.344 + up * 0.19, up.cross(d) * 0.115, pick(leaf)
            )
        shaft(base, base + up * 0.268, 0.053, bark[0], 6, 0.032)
    bake("Squash")
    shaft((0, 0, 0), (0, 1.31, 0), 0.097, pick(bark), 8, 0.054)
    for j in range(8):
        d = radial(j * 2.4)
        joint = up * (0.34 + j * 0.11)
        tip = joint + d * 0.47 + up * 0.24
        shaft(joint, tip, 0.04, pick(bark), 6, 0.015)
        for i in range(10):
            a = radial(i * 2.4)
            blade(
                tip,
                a * u(0.15, 0.41) + up * u(-0.14, 0.26),
                a.cross(up) * 0.096,
                pick(leaf),
            )
        oval(
            tip + d * 0.04 - up * 0.072,
            0.109,
            0.105,
            0.107,
            pick(["c5312a", "ab1e1b", "dc4829"]),
        )
    bake("Sapling")
    for name, c in [
        ("Moon", "8cfbea"),
        ("Flax", "6494e6"),
        ("Sunroot", "eca936"),
        ("Sage", "bd72d4"),
    ]:
        flower(c)
        for i in range(14):
            d = radial(i * 2.4)
            v = V((u(-0.82, 0.82), 0, u(-0.45, 0.45)))
            t = v + up * u(0.31, 0.81) + d * 0.087
            shaft(v, t, 0.014, pick(leaf), 4)
            blade(v, d * 0.236 + up * 0.292, d.cross(up) * 0.09, pick(leaf))
            for k in range(4):
                gem(t + radial(k * 1.57) * 0.041, 0.051, 0.045, c, 5)
        bake(name)


def grove():
    maple(["6f87a1", "99c1b7", "77bea9", "788fbc"])
    bake("Silverleaf")
    maple(["8c3156", "b6505b", "d59285", "e79b91"])
    bake("Rosewood")
    for j in range(8):
        base = V((u(-0.5, 0.5), 0, u(-0.58, 0.58)))
        top = base + up * u(0.59, 1.39) + radial(j * 2.4) * 0.167
        shaft(base - up * 0.4, top, 0.021, "747d36", 4)
        shaft(top, top + up * 0.24, 0.046, "be903e", 6)
        blade(
            base,
            radial(j * 2.4) * 0.2 + up * u(0.51, 0.96),
            radial(j * 2.4).cross(up) * 0.045,
            pick(leaf),
        )
    bake("Reeds")
    for j in range(9):
        p = radial(j * 2.4) * u(0.19, 1.11)
        shaft(p, p + up * 0.015, 0.34, pick(["477a58", "4e8063", "2f684b"]), 8)
        if j % 3 == 0:
            for k in range(9):
                d = radial(k * 2.4)
                blade(
                    p + up * 0.031,
                    d * 0.214 + up * 0.131,
                    d.cross(up) * 0.055,
                    "eb97b4",
                )
            gem(p + up * 0.077, 0.066, 0.092, "f9e480")
    bake("Lilies")
    for i in range(7):
        d = radial(i * 2.4)
        p = d * u(0.28, 1.22)
        q = p + up * u(0.37, 2.71) + d * u(0.08, 0.44)
        shaft(p - up * 0.18, q, 0.184, pick(["4575a2", "4779ac", "419ea9"]), 6, 0.223)
        shaft(q, q + (q - p).normalized() * 0.42, 0.225, "72e2f8", 6, 0.012)
    bake("Azurite")
    for i in range(4):
        d = radial(i * 2.4)
        p = d * u(0.26, 1.11)
        q = p + up * u(0.75, 2.15) + d * 0.33
        shaft(p - up * 0.2, q, 0.091, "cf9b6c", 7, 0.153)
        shaft(q - up * 0.115, q + up * 0.25, 0.811, "692854", 10, 0.406)
        shaft(q + up * 0.25, q + up * 0.36, 0.406, "a9325a", 10, 0.183)
        for j in range(10):
            t = radial(j * tau / 10)
            gem(q + t * 0.691, 0.071, 0.082, "f1c08d")
            gem(q - up * 0.127 + t * 0.726, 0.053, 0.096, "8ef3e6")
    bake("Glowcaps")


def landmarks():
    # Watchtower with a copper lantern and an eight-sided timber balcony.
    shaft((0, -0.5, 0), (0, 4.1, 0), 2.05, "b6a080", 12, 1.56)
    for h in [0.3, 1.91, 3.31, 3.91, 4.27]:
        shaft((0, h, 0), (0, h + 0.12, 0), 2.14 - h * 0.11, pick(oak), 12)
    shaft((0, 4.21, 0), (0, 4.31, 0), 2.13, pick(oak), 12)
    for i in range(12):
        d = radial(i * tau / 12)
        shaft(d * 2.036, d * 1.55 + up * 4.19, 0.101, pick(oak), 5)
        shaft(d * 1.45 + up * 4.27, d * 1.45 + up * 5.91, 0.088, pick(oak), 6)
        shaft(d * 2.07 + up * 4.27, d * 2.07 + up * 4.95, 0.054, pick(oak), 6)
        shaft(
            d * 2.07 + up * 4.95,
            radial((i + 1) * tau / 12) * 2.07 + up * 4.95,
            0.061,
            brass,
            5,
        )
        if i % 2 == 0:
            shaft(d * 1.84 + up * 2.23, d * 1.748 + up * 3.04, 0.219, warm, 7)
    shaft((0, 4.39, 0), (0, 5.77, 0), 0.82, warm, 12)
    for i in range(6):
        r = 2.25 - 0.36 * i
        shaft(
            (0, 5.76 + i * 0.37, 0),
            (0, 6.19 + i * 0.37, 0),
            r,
            pick(slate),
            12,
            r - 0.435,
        )
    gem((0, 8.19, 0), 0.171, 0.47, brass)
    bake("Watch")
    # Stained glass conservatory, often reclaimed by the forest.
    shaft((0, -0.4, 0), (0, 0.67, 0), 2.55, steel, 14)
    profile = [(2.4, 0.67), (2.36, 2.4), (2.06, 3.4), (1.5, 4.1), (0.6, 4.7), (0.27, 5)]
    for j in range(14):
        d = radial(j * tau / 14)
        for (r, h), (rr, hh) in itertools.pairwise(profile):
            shaft(d * r + up * h, d * rr + up * hh, 0.091, brass, 5)
            if j == 0:
                shaft(
                    up * (h + 0.002),
                    up * hh,
                    r,
                    ["247c76", "257671", "325d6e"][int(h * 4) % 3],
                    14,
                    rr,
                )
                shaft(up * h, up * (h + 0.093), r + 0.075, steel, 14)
        if j % 3 == 1:
            leaves(d * 2.16 + up * 3.07, pick(leaf))
    gem((0, 5.44, 0), 0.31, 0.55, "81eedc")
    bake("Glasshouse")
    for k in range(5):
        shaft((0, k * 0.22, 0), (0, k * 0.22 + 0.2, 0), 3 - k * 0.23, pick(slate), 12)
    for j in range(8):
        p = radial(j * tau / 8) * 1.52
        shaft(p + up, p + up * 4.16, 0.214, "abaa9d", 9)
        for h in [1, 1.43, 3.71, 4]:
            shaft(p + up * h, p + up * (h + 0.144), 0.29, brass, 9)
    shaft(up * 4.12, up * 4.48, 2.17, steel, 8)
    shaft(up * 4.47, up * 5.76, 2.31, "456376", 8, 0.55)
    shaft(up * 5.73, up * 7.36, 0.73, brass, 8, 0.027)
    gem(up * 2.52, 0.66, 1.21, "68e6dc")
    bake("Sanctuary")


def homes():
    # The orchard is ringed by clay bread ovens with terracotta shingles.
    shaft(up * -0.3, up * 2.23, 2.013, "ac5a43", 12, 1.86)
    for i in range(7):
        r = 2.48 - i * 0.29
        shaft(
            up * (2.2 + i * 0.27),
            up * (2.55 + i * 0.27),
            r,
            pick(["8e3020", "be4821", "d37c3c"]),
            12,
            r - 0.379,
        )
    shaft(up * 3.91, up * 4.81, 0.51, steel, 12)
    shaft(up * 4.65, up * 4.82, 0.62, brass, 12)
    for j in range(12):
        d = radial(j * tau / 12)
        shaft(d * 2.016, d * 1.859 + up * 2.41, 0.098, pick(oak))
        gem(d * 2.07 + up * 1.43, 0.19, 0.53, warm)
    box((0, 0.84, 2), (1.26, 1.75, 0.31), "472637")
    for j in [-1, 1]:
        box((0.62 * j, 0.88, 2), (0.112, 1.82, 0.39), brass)
    bake("Kiln")
    # The gardeners raise their roofs like upturned petals.
    shaft(up * -0.5, up * 2.36, 1.89, "d1af8a", 14)
    for i in range(16):
        d = radial(i * tau / 16)
        a = d.cross(up)
        blade(
            up * 4.52,
            d * 2.64 - up * 2.35,
            a * 0.824,
            pick(["4a896a", "337a65", "40745c"]),
        )
        shaft(up * 4.53, d * 2.53 + up * 2.29, 0.049, brass)
        if i % 2:
            shaft(d * 2.33, d * 2.33 + up * 2.37, 0.066, pick(oak))
            gem(d * 2.26 + up * 1.91, 0.141, 0.31, warm)
        if i % 3 == 0:
            leaves(d * 1.94 + up * 0.21, pick(leaf))
    shaft(up * 2.3, up * 4.51, 2.19, "36725a", 16, 0.039)
    box((0, 0.96, 1.87), (1.11, 1.92, 0.16), "6d493d")
    gem(up * 4.66, 0.198, 0.371, "eea091")
    bake("Bower")
    # Deep stonework and twin furnace stacks dominate the quarry.
    box((0, 1.47, 0), (4.9, 3.14, 3.86), "465066")
    for y in [0.22, 2.35, 3.18]:
        box((0, y, 0), (5.18, 0.28, 4.19), steel)
        box((0, y + 0.13, 0), (5.22, 0.07, 4.21), brass)
    for side in [-1, 1]:
        for i in range(11):
            box((side * 2.18, 0.17 + i * 0.339, 1.89), (0.69, 0.324, 0.72), pick(slate))
        for j in range(3):
            box((side * (0.94 + j * 0.33), 1.44, 1.94), (0.179, 1.1, 0.09), warm)
        for j in range(9):
            shaft(
                (side * 1.68, 3.27 + j * 0.32, -1),
                (side * 1.68, 3.57 + j * 0.32, -1),
                0.627 - j * 0.036,
                pick(slate),
                8,
            )
        shaft((side * 1.68, 6.03, -1), (side * 1.68, 6.23, -1), 0.39, brass, 8)
    box((0, 1, 1.94), (1.36, 2, 0.22), "292636")
    gem((0, 2.46, 2.27), 0.183, 0.456, "80e5ee")
    bake("Foundry")
    # A folded timber A-frame stretches along the hunting trail.
    for i in range(12):
        z = (i - 5.5) * 0.37
        for side in [-1, 1]:
            shaft((side * 2.34, 0, z), (0, 4.73, z), 0.226, pick(bark), 7)
            if i in (0, 11):
                shaft(
                    (side * 2.51, 0, z + 0.18),
                    (-side * 0.51, 5.63, z + 0.18),
                    0.149,
                    pick(oak),
                    7,
                )
    for j in range(11):
        box((0, j * 0.39 + 0.192, 2), (4.59 - j * 0.39, 0.38, 0.091), pick(oak))
    shaft((0, 4.71, -2.37), (0, 4.71, 2.37), 0.18, "c18b56", 8)
    box((0, 1, 2.14), (1.29, 2, 0.137), "38322d")
    for side in [-1, 1]:
        gem((side * 0.89, 1.85, 2.37), 0.19, 0.426, warm)
    bake("Ranger")
    # Fen homes stand on high stilts under deep thatched eaves.
    for i in range(12):
        d = radial(i * tau / 12)
        shaft(d * 2.11 - up * 0.9, d * 2.11 + up * 2.94, 0.107, pick(oak), 8)
        gem(d * 1.98 + up * 2.35, 0.168, 0.23, "72e0fa")
    shaft(up * 0.58, up * 0.78, 2.38, pick(oak), 12)
    shaft(up * 0.79, up * 2.97, 1.82, "665479", 12)
    for j in range(5):
        r = 2.74 - j * 0.48
        shaft(
            up * (2.71 + j * 0.47),
            up * (3.28 + j * 0.47),
            r,
            pick(["524068", "83618c", "493e63"]),
            12,
            r - 0.62,
        )
    box((0, 1.59, 1.84), (0.98, 1.61, 0.27), "46313c")
    for j in range(4):
        box((0, 0.71 - j * 0.2, 2.52 + j * 0.22), (1.32, 0.16, 0.29), pick(oak))
    bake("Stilthouse")


rng.seed(2473)
reset()
garden()
grove()
landmarks()
homes()
export("region_origins")

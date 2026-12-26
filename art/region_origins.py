"""Growable farm plots and nine prologue landscapes.

Run blender -b --factory-startup --python-exit-code 1 -P art/region_origins.py.
"""

import sys
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))
import itertools

import kelp
import origin_cinder
import origin_courts
import origin_evidence
import origin_habitats
import origin_masons as craft
import origin_rooms
import origin_spires as spires
import origin_trades
import origin_vistas
import origin_yards
import reef_colonies
import road_props
from region import (
    V,
    bake,
    bark,
    blade,
    box,
    brass,
    export,
    face,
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


def cattail(base, top, height, tint, index):
    direction = (top - base).normalized()
    side = direction.orthogonal().normalized()
    across = direction.cross(side)
    shaft(base - up * 0.4, top, 0.014, "697340", 4, 0.009)
    length = 0.21 + 0.042 * sin(index * 3.6)
    coat = ("955126", "793e26", "aa6835")[index % 3]
    previous = []
    for t, radius, color in [
        (0, 0.009, "493526"),
        (0.13, 0.032, "67391f"),
        (0.81, 0.029, coat),
        (1, 0.008, "d99d52"),
    ]:
        center = top + direction * (length * t)
        ring = [
            center + (side * cos(a) + across * sin(a)) * radius
            for a in (k * tau / 6 for k in range(6))
        ]
        if previous:
            for k in range(6):
                face((lower, lower, color, color), previous[k-1], previous[k], ring[k], ring[k-1])
        previous, lower = ring, color
    shaft(center, center + direction * (0.035 + 0.051 * height), 0.008, "d4aa65", 4, 0.002)
    for j in range(4):
        d = radial(index * 2.4 + j * 2.32)
        width = d.cross(up) * (0.025 + 0.008 * sin(index + j))
        rise = height * (1.25 - j * 0.1)
        reach = 0.18 + 0.086 * j
        root = base - up * 0.18
        left, right, shade = root - width * 0.4, root + width * 0.4, "314829"
        for t, scale, color in [(0.38, 1, tint), (0.75, 0.74, "889542"), (1, 0.025, "b2ab59")]:
            mid = root + up * (rise * (1.65 * t - 0.65 * t**3)) + d * reach * t**2
            edge = width * scale + up * 0.011 * scale * t
            face((shade, shade, color, color), left, right, mid + edge, mid - edge)
            left, right, shade = mid - edge, mid + edge, color


def grove():
    maple(["6f87a1", "99c1b7", "77bea9", "788fbc"])
    bake("Silverleaf")
    maple(["8c3156", "b6505b", "d59285", "e79b91"])
    bake("Rosewood")
    for j in range(8):
        base = V((u(-0.5, 0.5), 0, u(-0.58, 0.58)))
        top = base + up * u(0.59, 1.39) + radial(j * 2.4) * 0.167
        cattail(base, top, u(0.51, 0.96), pick(leaf), j)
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
    craft.watch()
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
    spires.reef()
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
    spires.cloister()
    bake("Sanctuary")


def homes():
    # The orchard is ringed by clay bread ovens with terracotta shingles.
    shaft(up * -0.3, up * 2.23, 2.013, "ac5a43", 12, 1.86)
    for i in range(7):
        r = 2.398 - i * 0.29
        shaft(
            up * (2.2 + i * 0.27),
            up * (2.55 + i * 0.27),
            r,
            pick(["42222a", "58292a", "633331"]),
            24,
            r - 0.379,
        )
    shaft(up * 3.91, up * 4.81, 0.51, steel, 12)
    shaft(up * 4.65, up * 4.82, 0.62, brass, 12)
    for j in range(12):
        d = radial(j * tau / 12)
        shaft(d * 2.016, d * 1.859 + up * 2.41, 0.098, pick(oak))
        if d.z < 0.9:
            for height in (1.24, 1.95):
                center = d * (2.016 - 0.157 * height / 2.41) + up * height
                shaft(center - up * 0.066, center + up * 0.066, 0.123, steel, 8)
                gem(center + d * 0.12, 0.044, 0.054, brass)
    craft.kiln()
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
    craft.bower()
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
    spires.foundry()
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
    spires.ranger()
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


def culture():
    # A family watch wheel turns on a horizontal axle.
    shaft((0, 0, -0.52), (0, 0, 0.52), 0.253, steel, 10)
    shaft((0, 0, 0.49), (0, 0, 0.58), 0.214, brass, 8)
    for i in range(16):
        a = tau * i / 16
        dx, dy = radial(a).x, radial(a).z
        d = V((dx, dy, 0))
        e = V((-dy, dx, 0))
        for side in [-1, 1]:
            offset = V((0, 0, 0.286 * side))
            t = d * 1.66 + offset
            shaft(offset, t, 0.077, pick(oak), 5)
            shaft(t - e * 0.337, t + e * 0.337, 0.112, pick(oak), 5)
            gem(t + offset * 0.39, 0.071, 0.086, brass)
        box(d * 1.74, (0.424, 0.115, 0.81), pick(oak), 0, a + tau / 4)
    craft.paddle()
    bake("FamilyWheel")
    origin_cinder.build()
    bake("Cinder", face_uv=origin_cinder.blade_uv)
    coal_pan()
    bake("Coal")
    for side in [-1, 1]:
        shaft((side * 0.97, 0, 0), (side * 0.97, 1.83, 0), 0.105, pick(oak), 6)
    for j in range(3):
        h = 0.19 + j * 0.48
        box((0, h, 0), (2.18, 0.11, 0.66), pick(oak))
        for x in [-0.66, -0.22, 0.22, 0.66]:
            p = V((x, h, 0))
            shaft(p, p + up * 0.24, 0.127, "a24c39", 8, 0.181)
            shaft(p + up * 0.207, p + up * 0.25, 0.194, brass, 8)
            for k in range(6):
                d = radial(k * 2.4)
                blade(
                    p + up * 0.23,
                    d * 0.289 + up * u(0.08, 0.19),
                    d.cross(up) * 0.086,
                    pick(leaf),
                )
            gem(
                p + up * 0.431,
                0.119,
                0.142,
                pick(["ce4f78", "efc31f", "c59edd", "dce3a8"]),
            )
    bake("Botanist")
    shaft(up * 0.02, up * 0.7, 0.541, steel, 8, 0.424)
    shaft(up * 0.6, up * 0.789, 1.41, "485067", 12)
    shaft(up * 0.79, up * 0.851, 1.34, "9ca4b0", 12)
    for j in range(7):
        d = radial(j * tau / 7)
        p = d * 1.75
        shaft(p, p + up * 0.43, 0.313, pick(slate), 7)
        shaft(p + up * 0.404, p + up * 0.48, 0.347, brass, 7)
        gem(d * 1.071 + up * 0.88, 0.108, 0.084, "65d8ed")
    bake("Council")
    shaft(up * -0.17, up * 2.039, 0.206, pick(bark), 7, 0.169)
    for j in range(23):
        d = radial(j * 2.4)
        e = up.cross(d)
        p = d * u(0.5, 0.71) + up * u(1.95, 2.24)
        shaft(p - e * 0.493, p + e * 0.493, 0.061, pick(oak), 5)
    shaft(up * 1.897, up * 2.117, 0.513, "926139", 12, 0.662)
    for i in range(3):
        oval(up * 2.264 + radial(i * 2.095) * 0.26, 0.171, 0.258, 0.174, "e5deb9")
    bake("Roost")
    for i in range(5):
        d = radial(i * 2.4)
        p = d * u(0.16, 0.58)
        v = p + up * u(0.87, 1.626)
        shaft(p - up * 0.31, v, 0.165, "7b99c1", 5, 0.244)
        shaft(v, v + up * 0.402, 0.245, "b7d7f3", 5, 0.01)
    bake("Frost")
    for side in [-1, 1]:
        for i in range(14):
            x = (i - 6.5) * 0.24
            z = side * (0.62 - 0.22 * x * x)
            y = 0.19 + 0.098 * x * x
            box(
                (x, y, z), (0.295, 0.56, 0.115), pick(oak), side * (-0.44) * x, 0.13 * x
            )
            box(
                (x, y + 0.27, z),
                (0.295, 0.071, 0.119),
                brass,
                side * (-0.44) * x,
                0.13 * x,
            )
    for j in range(12):
        x = (j - 5.5) * 0.236
        box((x, 0.056, 0), (0.24, 0.11, 1.18 - 0.442 * x * x), pick(bark))
    for x in [-0.7, 0.53]:
        box((x, 0.413, 0), (0.284, 0.081, 1.04), pick(oak))
    shaft((-1.47, 0.41, 0), (-1.59, 1.71, 0), 0.046, pick(oak), 6)
    gem((-1.58, 1.54, 0), 0.149, 0.269, "73e4f1")
    bake("Skiff")
    for x in [-1, 1]:
        box((0, 0.036, x * 0.52), (2.09, 0.073, 0.122), pick(oak))
    for i in range(7):
        box((0, 0.074, (i - 3) * 0.19), (1.95, 0.09, 0.17), pick(oak))
    bake("Planks")
    for j in range(8):
        p = radial(j * 2.4) * u(0.361, 0.972)
        shaft(p, p + up * u(0.28, 0.871), 0.087, "f3dba9", 7)
    bake("Candles")


def kiln_torch():
    iron = "302731"
    edge = "874329"
    origin_evidence.turned(
        up * 0,
        [
            (0, 0.267, iron),
            (0.056, 0.267, steel),
            (0.109, 0.251, brass),
            (0.139, 0.214, edge),
            (0.19, 0.183, iron),
            (0.232, 0.172, brass),
            (0.92, 0.129, steel),
            (1.04, 0.138, iron),
            (1.076, 0.172, brass),
            (1.146, 0.172, edge),
            (1.209, 0.206, iron),
            (1.325, 0.306, steel),
            (1.352, 0.338, edge),
            (1.371, 0.338, brass),
            (1.535, 0.394, iron),
            (1.559, 0.439, edge),
            (1.612, 0.439, steel),
            (1.635, 0.418, brass),
            (1.635, 0.377, edge),
            (1.531, 0.348, iron),
        ],
        20,
    )
    for i in range(10):
        d = radial(i * tau / 10)
        shaft(d * 0.169 + up * 0.218, d * 0.132 + up * 1.063, 0.017, edge, 5)
        heel = d * 0.16 + up * 1.128
        lip = d * 0.42 + up * 1.58
        elbow = d * 0.35 + up * 1.348
        shaft(heel, elbow, 0.034, iron, 5, 0.046)
        shaft(elbow, lip, 0.046, steel, 5, 0.03)
        shaft(elbow, elbow + d * 0.053, 0.029, brass, 6, 0.021)
        tip = d * 0.395 + up * 1.82
        shaft(lip, tip, 0.029, iron, 5, 0.021)
        shaft(tip, tip - d * 0.054 + up * 0.049, 0.023, edge, 5, 0.012)
    for y, radius, color in [(1.675, 0.414, steel), (1.809, 0.397, edge)]:
        for i in range(20):
            a = radial(i * tau / 20) * radius + up * y
            b = radial((i + 1) * tau / 20) * radius + up * y
            shaft(a, b, 0.015, color, 4)
    shaft(up * 1.532, up * 1.601, 0.349, "ed5417", 20, 0.364)
    scatter = Random(643)
    for ring, (count, radius) in enumerate([(10, 0.253), (4, 0.104)]):
        for i in range(count):
            p = radial(i * tau / count + ring * 0.39) * radius
            heat = scatter.choice(["dc4319", "ec7322", "ff8a27"])
            furnace_coal(p + up * 1.587, heat, ring, scatter)
    bake("KilnTorch")


def coal_pan():
    iron = "352e33"
    origin_evidence.turned(
        V((0, 0, 0)),
        [
            (0.106, 0.255, iron),
            (0.141, 0.325, steel),
            (0.185, 0.344, "ad6934"),
            (0.322, 0.511, iron),
            (0.352, 0.532, "563936"),
            (0.377, 0.532, steel),
            (0.389, 0.562, brass),
            (0.414, 0.562, "935232"),
            (0.426, 0.534, brass),
            (0.426, 0.495, "ba7345"),
            (0.354, 0.459, iron),
        ],
        24,
    )
    heat = []
    for i in range(6):
        d = radial(i * tau / 6)
        tint = pick(oak)
        heat.append(pick(["d43a18", "e66a24", warm]))
        foot = d * 0.405
        joint = d * 0.319 + up * 0.158
        shaft(foot, joint, 0.062, iron, 6, 0.042)
        shaft(foot - up * 0.023, foot + up * 0.035, 0.078, tint, 6, 0.064)
        shaft(joint, d * 0.515 + up * 0.348, 0.044, steel, 6, 0.03)
        shaft(d * 0.521 + up * 0.348, d * 0.556 + up * 0.348, 0.026, brass, 6, 0.019)
    shaft(up * 0.355, up * 0.409, 0.458, "f45113", 24, 0.486)
    scatter = Random(932)
    for ring, (count, radius) in enumerate([(13, 0.371), (7, 0.207), (3, 0.071)]):
        for i in range(count):
            angle = i * tau / count + ring * 0.41
            p = radial(angle) * (radius + 0.012 * sin(i * 4.3))
            p += up * 0.398
            furnace_coal(p, heat[i % 6], ring, scatter)


def furnace_coal(p, heat, ring, scatter):
    vary = scatter.uniform
    size = vary(0.084, 0.121)
    turn = vary(0, tau)
    height = vary(0.062, 0.125) + 0.023 * ring
    peak = p + radial(turn) * size * 0.31 + up * height
    base, seam, crust = [], [], []
    sides = scatter.randint(5, 8)
    split = scatter.randrange(sides)
    for i in range(sides):
        angle = turn + (i + vary(-0.21, 0.21)) * tau / sides
        offset = radial(angle) * size * vary(0.79, 1.12)
        high = height * vary(0.35, 0.93)
        base.append(p + offset)
        seam.append(p + offset * 0.97 + up * high)
        crust.append(p + offset * vary(0.6, 0.94) + up * (high + vary(0.003, 0.014)))
    for i in range(sides):
        face(("bf4118", "973112", "422930", "29212a"), base[i], base[i - 1], seam[i - 1], seam[i])
        lip = heat if (i - split) % 3 else "592d23"
        face(lip, seam[i], seam[i - 1], crust[i - 1], crust[i])
        ash = scatter.choice(["443b3c", "84756a", "534c53", "332933"])
        a, b = crust[i], crust[i - 1]
        if i == split:
            edge = a.lerp(b, 0.13)
            face(heat, a, edge, peak)
            a = edge
        face(ash, a, b, peak)


def clinker(p, j):
    axis = radial(j * 1.74)
    side = axis.cross(up)
    radius = 0.07 + 0.015 * (j % 4)
    heat = warm if j % 4 == 0 else "cd4625"
    base, seam, crust = [], [], []
    for i, (x, z) in enumerate(((-1, -0.3), (-0.42, -0.72), (0.74, -0.6), (1, 0.21), (0.2, 0.69), (-0.69, 0.51))):
        v = radius * (axis * x + side * z)
        h = radius * (0.26 + 0.07 * ((i + j) % 3))
        base.append(p + v - up * 0.018)
        seam.append(p + v * 0.94 + up * h)
        crust.append(p + v * 0.78 + up * (h + 0.012))
    face("281e25", *base)
    peak = p + axis * radius * 0.18 + up * radius * 0.61
    for i in range(6):
        face(("38222a", "38222a", "96321c", "96321c"), base[i], base[i - 1], seam[i - 1], seam[i])
        face(heat if i != j % 6 else "602d2a", seam[i], seam[i - 1], crust[i - 1], crust[i])
        face(("49313a", "603535", "322730")[i % 3], crust[i], crust[i - 1], peak)


def scallop():
    hinge = V((0, 0.17, -0.58))
    pigments = [
        (pick(["ba736b", "985876", "c58c75"]), pick(["905969", "794567", "984c53"]))
        for _ in range(13)
    ]
    for lid, angle in enumerate((1.06, 0.19)):
        forward = V((0, sin(angle), cos(angle)))
        inside = V((0, cos(angle), -sin(angle))) * (1 if lid else -1)
        rings = []
        for t, depth, tint in [
            (0, 0, "714358"),
            (0.42, -0.055, ""),
            (0.81, -0.045, ""),
            (0.98, -0.032, "dcab94"),
            (1, 0, "e2c8b0"),
            (0.93, 0.02, "d29b91"),
            (0.74, 0.022, "e2caba"),
            (0.44, 0.028, "b08091"),
            (0, 0.046, "7d5062"),
        ]:
            row = []
            for j in range(53):
                a = (j / 52 - 0.5) * 2.44
                flute = (1 - cos(j * pi / 2)) * 0.5
                length = t * (1.164 + 0.038 * flute - 0.108 * a * a)
                cup = (0.18 + 0.034 * flute) * sin(t * pi) + 0.035 * flute * t
                p = hinge + V(((0.084 + 0.94 * length) * sin(a), 0, 0))
                p += forward * (length * cos(a)) + inside * (depth - cup)
                color = tint or pigments[min(j // 4, 12)][lid]
                row.append((p, color))
            rings.append(row)
        for left, right in itertools.pairwise(rings + rings[:1]):
            for j in range(52):
                quad = [left[j], left[j + 1], right[j + 1], right[j]]
                if not lid:
                    quad.reverse()
                points, colors = zip(*quad)
                face(colors, *points)
        for side in (0, -1):
            edge = [row[side][0] for row in rings]
            face("955e6b", *(edge if bool(side) != bool(lid) else reversed(edge)))
    center = V((0, 0.413, 0.25))
    rows = []
    for j in range(1, 10):
        a = pi * j / 10
        rows.append(
            [
                center + (radial(i * tau / 20) * sin(a) + up * cos(a)) * 0.22
                for i in range(20)
            ]
        )
    for i in range(20):
        face("75f4fe", center + up * 0.22, rows[0][i], rows[0][i - 1])
        for upper, lower in itertools.pairwise(rows):
            face("75f4fe", upper[i - 1], upper[i], lower[i], lower[i - 1])
        face("75f4fe", center - up * 0.22, rows[-1][i - 1], rows[-1][i])


def reef():
    kelp.bed()
    reef_colonies.build()
    scallop()
    bake("Scallop")
    for i in range(5):
        d = radial(i * tau / 5)
        gem(d * 0.044 + up * 0.042, 0.069, 0.043, "b45045")
        blade(up * 0.037, d * 0.291, d.cross(up) * 0.072, "ea754b")
    bake("Starfish")
    for i in range(10):
        p = radial(i * 2.4) * u(0.27, 1.26)
        h = u(0.5, 2.56)
        origin_habitats.basalt_column(
            p - up * 0.7,
            p + up * h,
            0.419,
            0.391,
            pick(["312736", "2a2633", "392939"]),
            warm if i % 3 == 0 else "a34029",
            i,
        )
    bake("Basalt")
    for j in range(9):
        d = radial(j * 2.4)
        p = d * u(0.25, 0.51)
        clinker(p, j)
    bake("Embers")


def tree_village():
    moss = ["335632", "55863d", "729a42", "4a6a35", "84984a"]
    for name, scale in [("Heartwood", 1.42), ("Nesthouse", 0.88)]:
        point = up * -0.79
        for i in range(6):
            rise = (i + 1) * 1.26 if i < 5 else 6.67
            tip = radial(i * 1.14) * 0.38 + up * rise * scale
            shaft(
                point,
                tip,
                (1.7 - i * 0.18) * scale,
                pick(bark),
                11,
                (1.56 - i * 0.18) * scale,
            )
            point = tip
        for i in range(11):
            d = radial(i * 2.4)
            root = d * 2.3 * scale
            shaft(up * 2.04 * scale, root, 0.59 * scale, pick(bark), 7, 0.19 * scale)
            branch = up * u(3.2, 5.2) * scale
            joint = branch + d * u(1.07, 1.91) * scale + up * 0.79
            tip = joint + d * 1.01 * scale + up * u(1.17, 1.92)
            shaft(branch, joint, 0.46 * scale, pick(bark), 7, 0.321 * scale)
            shaft(joint, tip, 0.319 * scale, pick(bark), 6, 0.139)
            for k in range(3):
                cap = tip + radial(k * 2.095) * 0.79
                # Broad sprays break the outline into individual drooping fronds.
                for j in range(6):
                    d2 = radial(j * 2.4)
                    q = cap + d2 * scale * 0.67 + up * u(-0.299, 0.584)
                    shaft(cap, q, 0.079, pick(bark), 4, 0.026)
                    c = pick(moss)
                    for n in range(10):
                        e = radial(n * 2.4)
                        blade(
                            q,
                            e * scale * u(0.421, 0.951) + up * u(-0.592, 0.417),
                            e.cross(up) * 0.239,
                            c,
                        )
                    if j == 1:
                        craft.vine(q, u(0.67, 1.796))
            if i % 2:
                end = tip - up * u(1.25, 2.54)
                shaft(tip, end, 0.017, pick(leaf), 4)
                gem(end, 0.133, 0.242, warm)
        for i in range(31):
            d = radial(i * 0.31)
            h = i * 0.158 + 0.047
            box(d * 1.85 + up * h, (1.16, 0.114, 0.641), pick(oak), i * 0.31)
            if i % 2:
                shaft(
                    d * 2.32 + up * h, d * 2.32 + up * (h + 0.71), 0.042, pick(oak), 5
                )
                gem(d * 2.32 + up * (h + 0.74), 0.081, 0.12, warm)
        for i in range(2 if name == "Heartwood" else 1):
            p = V((1.42 * i, 1.96 + i * 2.44, 1.34 - 1.1 * i))
            shaft(p - up * 0.15, p, 1.61, pick(oak), 12)
            shaft(p, p + up * 1.39, 1.11, "bc8754", 12)
            for j in range(10):
                d = radial(j * tau / 10)
                shaft(p + d * 1.115 + up * 0.44, p + d * 1.115 + up, 0.108, warm, 6)
            for j in range(3):
                shaft(
                    p + up * (1.31 + j * 0.38),
                    p + up * (1.79 + j * 0.38),
                    1.61 - j * 0.47,
                    pick(moss),
                    12,
                    1.05 - j * 0.47,
                )
            gem(p + up * 2.78, 0.172, 0.33, brass)
        spires.willow(name == "Heartwood")
        # New growth reaches up from the lightning scar at the crown.
        for j in range(21):
            d = radial(j * 2.4)
            q = point + d * u(0.17, 1.739) + up * u(0.083, 1.246)
            shaft(point - up * 0.223, q, 0.083, pick(bark), 5, 0.026)
            for k in range(18):
                v = radial(k * 2.4)
                blade(
                    q,
                    v * u(0.291, 0.867) + up * u(-0.486, 0.336),
                    v.cross(up) * 0.186,
                    pick(moss),
                )
        bake(name)


rng.seed(2473)
reset()
garden()
grove()
landmarks()
homes()
culture()
reef()
tree_village()
craft.weirhouse()
bake("Weirhouse")
craft.mothertree()
bake("MotherTree")
craft.springhouse()
bake("Springhouse")
spires.lift()
bake("Lift")
spires.eyrie()
bake("Eyrie")
spires.reef(dispensary=True)
bake("Dispensary")
spires.frost()
bake("IceCourt")
spires.frost(clock=True)
bake("Clocktower")
spires.cloister(bell=True)
bake("Belltower")
origin_courts.courts()
origin_habitats.build()
origin_trades.build()
origin_rooms.build()
origin_evidence.build()
road_props.build()
origin_vistas.build()
origin_yards.build()
kiln_torch()
export("region_origins")

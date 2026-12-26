"""Sunwash Delta, measured in Godot metres, with the river to the south (+Z).

blender -b --factory-startup --python-exit-code 1 -P art/sunwash.py
"""

import sys
from itertools import pairwise
from math import cos, pi, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from region import (
    V,
    bake,
    blade,
    box,
    brass,
    export,
    face,
    gem,
    oak,
    pick,
    radial,
    reset,
    shaft,
    u,
    umber,
    up,
)

sand = ["c28e62", "c89871", "d7a879", "edc090", "d2a382"]
ceramic = ["1b8484", "155b72", "122e56", "24878b", "478e8e"]
glaze = "389db3"
ivory = "f7e1ae"
dark = "252838"
frond = ["296949", "418b58", "678c36", "657934", "36553d"]


def ring(p, sizes, colors, n=12):
    p = V(p)
    for j, ((height, rad), (y, r)) in enumerate(pairwise(sizes)):
        shaft(p + up * height, p + up * y, rad, colors[j % len(colors)], n, r)


def dome(p, r):
    p = V(p)
    for i in range(16):
        a = i * tau / 16
        b = a + tau / 16

        def point(theta, k):
            h = [0, 0.22, 0.46, 0.7, 0.91, 1.09, 1.22][k]
            w = [0.94, 1, 0.95, 0.83, 0.61, 0.29, 0.01][k]
            return p + (radial(theta) * w + up * h) * r

        for k in range(6):
            face(
                ceramic[(k + i) % 5],
                point(a, k),
                point(a, k + 1),
                point(b, k + 1),
                point(b, k),
            )
            if i % 2 == 0:
                shaft(point(a, k), point(a, k + 1), 0.021 * r, brass, 5)
    shaft(p + up * 1.12 * r, p + up * 1.52 * r, r * 0.045, brass)
    gem(p + up * r * 1.39, 0.11 * r, 0.158 * r, ivory)


def arc(p, r, thickness, d, steps=13):
    p = V(p)
    for i in range(steps):
        a = pi * (i + 0.5) / steps
        c = p + V((cos(a) * r, sin(a) * r, 0))
        box(
            c,
            (r * pi / steps * 0.994, thickness, d),
            ivory if i % 2 else pick(sand),
            0,
            a - pi * 0.5,
        )
        box(
            c + V((0, 0, d * 0.505)),
            (r * pi / steps * 0.76, thickness * 0.56, 0.04),
            ceramic[i % 5],
            0,
            a - pi * 0.5,
        )


def window(x, y, z, r):
    box((x, y, z), (2 * r, 0.99, 0.09), dark)
    shaft((x, y + 0.5, z), (x, y + 0.5, z + 0.065), r, dark, 14)
    for i in range(-2, 3):
        box((x + i * r / 3, y + 0.09, z + 0.08), (0.055, 1.14, 0.046), brass)
    box((x, y - 0.53, z), (r * 2.54, 0.15, 0.26), pick(sand))
    arc((x, y + 0.5, z + 0.08), r, 0.145, 0.21, 7)


def house():
    for i in range(3):
        box(
            (0, 0.14 + i * 0.21, 0),
            (6.27 - 0.14 * i, 0.24, 5.47 - 0.14 * i),
            pick(sand),
        )
    box((0, 1.88, 0), (5.8, 2.88, 5.12), sand[3])
    for i in range(3):
        box(
            (0, 3.15 + i * 0.16, 0),
            (5.97 + i * 0.13, 0.17, 5.22 + i * 0.14),
            [sand[0], glaze, ivory][i],
        )
    for side in [-1, 1]:
        for i in range(9):
            box((side * 2.82, 0.78 + i * 0.28, 2.46), (0.43, 0.26, 0.42), pick(sand))
        window(side * 1.86, 1.74, 2.59, 0.44)
        for i in range(-1, 2):
            box((side * 2.93, 1.94, i * 1.27), (0.16, 1.27, 0.76), dark)
            for dz in [-0.27, 0, 0.27]:
                box((side * 3.02, 1.94, i * 1.27 + dz), (0.08, 1.28, 0.074), pick(oak))
            for z in [-2.39, 2.39]:
                x = side * (2.64 + i * 0.21)
                box((x, 3.82, z), (0.19, 0.5, 0.26), pick(sand))
        shaft((side * 0.88, 0.1, 3.31), (side * 0.88, 2.68, 3.31), 0.063, umber)
        ring(
            (side * 2.55, 3.49, 1.9),
            [(0, 0.22), (0.43, 0.22), (0.61, 0.12), (0.73, 0.04)],
            [sand[0], glaze, brass],
        )
    box((0, 1.46, 2.61), (1.41, 1.97, 0.12), dark)
    for i in range(8):
        box((i * 0.164 - 0.574, 1.39, 2.71), (0.154, 1.87, 0.1), pick(oak))
        box(
            (i * 0.251 - 0.879, 2.74, 3.09),
            (0.254, 0.055, 1.04),
            ivory if i % 2 else "a53e26",
            pi / 2,
            -0.21,
        )
        gem((i * 0.25 - 0.87, 2.49, 3.59), 0.068, 0.152, "b25828" if i % 2 else brass)
    for y in [0.6, 1.9]:
        box((0, y, 2.813), (1.25, 0.087, 0.057), brass)
    for i in range(3):
        box((0, 0.063 + i * 0.15, 3.32 - i * 0.225), (2.39, 0.145, 0.43), pick(sand))
    box((-0.7, 3.97, -0.43), (3.68, 0.96, 3.24), sand[2])
    ring(
        (-0.7, 4.4, -0.43),
        [(0, 1.6), (0.19, 1.6), (0.27, 1.48)],
        [ceramic[1], ivory],
        16,
    )
    dome((-0.7, 4.64, -0.43), 1.57)
    bake("SunHouse")


def tower():
    ring(
        (0, 0, 0),
        [
            (-0.4, 2.51),
            (0.4, 2.42),
            (0.7, 2.16),
            (1, 2.16),
            (1.18, 1.87),
            (4.51, 1.53),
            (4.8, 1.85),
            (4.97, 1.94),
            (5.22, 1.94),
            (5.42, 1.71),
        ],
        [
            sand[0],
            sand[2],
            ceramic[2],
            sand[0],
            sand[3],
            ivory,
            ceramic[0],
            ceramic[2],
            ivory,
        ],
        12,
    )
    for i in range(12):
        a = i * tau / 12
        q = radial(a)
        shaft(q * 1.88 + up, q * 1.58 + up * 4.61, 0.092, sand[0])
        for y in [2.7, 3.53]:
            box(
                (radial(a + pi / 12) * (1.86 - y * 0.072) + up * y),
                (0.16, 0.63, 0.32),
                dark,
                a + pi / 12,
            )
        shaft(q * 1.42 + up * 5.3, q * 1.42 + up * 6.69, 0.106, pick(oak))
        gem(q * 1.9 + up * 4.87, 0.13, 0.19, brass)
    shaft((0, 6.6, 0), (0, 6.82, 0), 1.8, ivory, 16)
    dome((0, 6.8, 0), 1.78)
    bake("SunTower")


def arch_footing(x):
    corners = [
        (-1, -0.86), (-1, 0.86), (-0.86, 1), (0.86, 1),
        (1, 0.86), (1, -0.86), (0.86, -1), (-0.86, -1),
    ]
    stain = [0.02, -0.015, -0.04, 0.035, 0.025, -0.01, 0.015, 0.045]
    if x < 0:
        stain.reverse()
    courses = [
        (-1.26, 0.62, 0.65, "453f37"),
        (-0.67, 0.62, 0.65, "675848"),
        (-0.61, 0.56, 0.59, "82715c"),
        (-0.61, 0.48, 0.51, "484441"),
        (-0.42, 0.48, 0.51, "5a5444"),
        (-0.28, 0.48, 0.51, "67684b"),
        (-0.21, 0.48, 0.51, "ad8862"),
        (-0.095, 0.48, 0.51, "997758"),
    ]
    rings = []
    for y, width, depth, tint in courses:
        points = [
            (x + a * width, y + (wear if -0.43 < y < -0.2 else 0), b * depth)
            for (a, b), wear in zip(corners, stain, strict=True)
        ]
        rings.append((points, tint))
    face(rings[0][1], *reversed(rings[0][0]))
    for (lo, bottom), (hi, top) in pairwise(rings):
        colors = (bottom, bottom, top, top)
        for i in range(len(corners)):
            face(colors, lo[i - 1], lo[i], hi[i], hi[i - 1])


def arcade():
    for x in [-2.4, 2.4]:
        for i in range(9):
            box((x, i * 0.35 + 0.134, 0), (0.75, 0.343, 0.82), pick(sand))
        for i in [0, 2.88, 3.04]:
            box((x, i, 0), (0.99, 0.19, 1.04), glaze if i == 2.88 else ivory)
    arc((0, 3.05, 0), 2.4, 0.66, 0.93, 19)
    for i in range(12):
        box((i * 0.47 - 2.59, 5.82, 0), (0.466, 0.23, 1.27), pick(sand))
    for z in [-0.55, 0.55]:
        box((0, 6.09, z), (5.64, 0.34, 0.18), glaze)
        box((0, 6.31, z), (5.66, 0.12, 0.29), ivory)
    for x in [-2.4, 2.4]:
        arch_footing(x)
    bake("SunArch")


def tree():
    def petiole(i):
        return V((0.043 * i, i * 0.307, 0.22 * sin(i * 0.42)))

    for i in range(16):
        shaft(
            petiole(i) - up * 0.11,
            petiole(i + 1),
            0.196 - i * 0.005,
            pick(oak),
            8,
            0.23 - i * 0.005,
        )
    for j in range(46):
        direction = radial(j * 2.4)
        side = direction.cross(up)
        height = 12.2 + j * 0.078
        base = petiole(height) + direction * 0.1
        ridge = base + direction * 0.125 + up * 0.19
        end = ridge + direction * 0.078 + up * 0.09
        face(("553222", "99613b", "bc8950", "70442b"), base, ridge - side * 0.094, end, ridge + side * 0.094)
    p = petiole(16)
    for i in range(15):
        dir = radial(i * 2.4)
        normal = dir.cross(up)
        span = u(1.54, 2.38) if i < 11 else 1.2
        c = pick(frond)

        def stem(t, dir=dir, span=span, i=i):
            return (
                p + dir * span * t + up * (sin(t * 2.8) * 0.77 + t * (-0.89 + 0.13 * i))
            )

        for j in range(6):
            t = j / 6
            shaft(stem(t), stem(t + 1 / 6), 0.029 - t * 0.018, c, 4, 0.026 - t * 0.018)
            for side in [-1, 1]:
                tint = pick(frond)
                for k in range(3):
                    f = 0.06 + (3 * j + k + (0.35 if side > 0 else 0)) * 0.052
                    root = stem(f)
                    spread = sin(f * pi) ** 0.72
                    curl = sin(i * 37 + j * 11 + side * k * 4)
                    reach = normal * side * (0.08 + 0.41 * spread)
                    sweep = dir * (0.19 + 0.27 * f + 0.045 * curl)
                    fall = up * (0.13 + 0.29 * spread + 0.07 * curl)
                    tip = root + reach + sweep - fall
                    fold = root + reach * 0.57 + sweep * 0.48 - fall * 0.18
                    width = (stem(f + 0.01) - root).normalized() * (0.028 + 0.036 * spread)
                    face((c, tint, tint, c), root, fold - width, tip, fold + width)
        if i % 4 == 0:
            for j in range(6):
                gem(
                    p + dir * 0.245 + normal * u(-0.1, 0.1) - up * u(0.12, 0.49),
                    0.086,
                    0.14,
                    "bc5326",
                )
    bake("DatePalm")


def basin():
    ring(
        (0, 0, 0),
        [
            (-0.07, 0.87),
            (0.12, 0.86),
            (0.19, 0.73),
            (0.27, 0.78),
            (0.41, 0.58),
            (0.97, 0.54),
            (1.11, 0.81),
            (1.28, 0.81),
            (1.34, 0.76),
        ],
        [sand[1], ivory, glaze, sand[3], sand[2], brass, ceramic[1], ivory],
        12,
    )
    for i in range(12):
        gem(radial(tau * i / 12) * 0.798 + up * 1.2, 0.064, 0.11, glaze)
    bake("Gauge")
    for i in range(12):
        a = i * tau / 12
        v = V((cos(a), sin(a), 0))
        w = V((cos(a + tau / 12), sin(a + tau / 12), 0))
        for z in [-0.23, 0.23]:
            off = V((0, 0, z))
            shaft(v * 0.84 + off, w * 0.84 + off, 0.055, brass, 6)
            if i % 2 == 0:
                shaft(off, v * 0.9 + off, 0.042, umber, 6)
        box(v * 0.89, (0.27, 0.096, 0.67), pick(oak), 0, a)
    shaft((0, 0, -0.55), (0, 0, 0.57), 0.18, glaze, 12)
    gem((0, 0, 0.62), 0.142, 0.186, brass)
    bake("Wheel")
    for i in range(3):
        x = i * 0.41 - 0.4
        h = u(0.62, 0.9)
        ring(
            (x, 0, 0.12 if i == 1 else -0.13),
            [
                (0, 0.154),
                (0.33 * h, 0.255),
                (0.7 * h, 0.24),
                (0.79 * h, 0.134),
                (0.91 * h, 0.118),
                (h, 0.14),
            ],
            ["8b3827", "d46e38", ivory, glaze, brass],
            10,
        )
    bake("SunJars")
    for i in range(9):
        p = radial(i * 2.4) * u(0.08, 0.55)
        blade(
            p,
            radial(i * 2.4) * u(0.34, 0.71) + up * u(0.43, 0.93),
            radial(i * 2.4 + 1.571) * 0.11,
            pick(frond),
        )
        for j in range(3):
            gem(
                p + up * (0.33 + 0.1 * j), 0.065, 0.13, "ff956e" if j == 0 else "eee0ae"
            )
    bake("SunFan")
    box((0, 0.25, 0), (2.2, 0.52, 0.78), sand[1])
    box((0, 0.51, 0), (2.31, 0.16, 0.88), glaze)
    box((0, 0.6, 0), (2.08, 0.05, 0.73), umber)
    for i in range(27):
        p = V((u(-1.0, 1.0), 0.6, u(-0.31, 0.31)))
        blade(
            p,
            radial(u(0, tau)) * 0.16 + up * u(0.25, 0.51),
            radial(u(0, tau)) * 0.121,
            pick(frond),
        )
        if i % 4 == 0:
            gem(p + up * 0.39, 0.095, 0.146, pick(["fe7641", "fdad41"]))
    bake("Planter")


def masonry():
    # Edge-worn tesserae and darker grout between hand-laid rings.
    clay = ["705648", "7a5544", "7c6050", "8e725b", "866654"]
    ring((0, 0, 0), [(-0.09, 4.66), (0.005, 4.66)], ["322e2c"], 48)
    for row, (r, w, n, cols) in enumerate(
        [
            (0.07, 0.78, 8, clay),
            (0.88, 0.65, 16, clay),
            (1.56, 0.17, 32, ceramic),
            (1.75, 0.66, 32, clay),
            (2.44, 0.65, 32, clay),
            (3.12, 0.66, 36, clay),
            (3.81, 0.17, 48, ceramic),
            (4.01, 0.58, 48, clay),
        ]
    ):
        for i in range(n):
            a = (i + row * 0.5) * tau / n
            k = (tau * 0.5 - 0.061) / n
            l = radial(a - k)
            h = radial(a + k)
            y = up * u(0.009, 0.014)
            c = pick(cols)
            face(c, y + l * r, y + h * r, y + h * (r + w), y + l * (r + w))
            if row in (2, 6) and i % 3 == 0:
                p = radial(a) * (r + w * 0.5) + y + up * 0.004
                side = radial(a + pi / 2)
                face(
                    brass,
                    p - radial(a) * 0.075,
                    p + side * 0.13,
                    p + radial(a) * 0.075,
                    p - side * 0.13,
                )
    for i in range(12):
        d = radial(i * tau / 12)
        cross = d.cross(up)
        a = d * 0.3 + up * 0.019
        b = d * 1.43 + up * 0.019
        p = d * 0.92 + up * 0.019
        face(ceramic[i % 3], a, p + cross * 0.19, b, p - cross * 0.19)
    bake("SunFloor")
    for i in range(-2, 3):
        for j in range(-2, 3):
            p = (i * 0.82, -0.052 + u(-0.004, 0.004), j * 0.84)
            box(p, (0.799, 0.118, 0.813), pick(clay))
    for s in [-1, 1]:
        x = s * 2.22
        for j in range(7):
            box((x, -0.035, j * 0.6 - 1.8), (0.28, 0.108, 0.58), ceramic[j % 2])
            box((x + s * 0.21, -0.036, j * 0.6 - 1.8), (0.118, 0.108, 0.58), pick(sand))
    bake("SunPath")
    # Appliqued market cloth hanging slack between pegged poles.
    for s in [-1, 1]:
        for side in [-1, 1]:
            x = s * 1.67
            z = side * 1.03
            shaft((x, -0.12, z), (x, 2.94, z), 0.068, umber, 7)
            gem((x, 2.98, z), 0.124, 0.21, brass)
        shaft((x, 2.7, -1.16), (x, 2.7, 1.16), 0.055, pick(oak))
    for j in range(12):
        x = j * 0.29 - 1.74
        a = 2.74 - 0.39 * cos(x * 0.89)
        b = 2.74 - 0.39 * cos((x + 0.29) * 0.89)
        for s in [-1, 1]:
            face(
                ivory if j % 2 == 0 else "a6322a",
                (x, a + 0.12, 0),
                (x + 0.29, b + 0.12, 0),
                (x + 0.29, b, s * 1.18),
                (x, a, s * 1.18),
            )
            face(
                "ad5926",
                (x, a, s * 1.18),
                (x + 0.29, b, s * 1.18),
                (x + 0.145, (a + b) * 0.5 - 0.24, s * 1.17),
            )
        box((x + 0.145, 0.781, 0), (0.281, 0.11, 1.26), pick(oak))
    box((0, 0.35, 0), (3.35, 0.71, 1.15), umber)
    for i in range(4):
        x = i * 0.784 - 1.18
        box((x, 0.87, 0), (0.75, 0.14, 0.92), pick(oak))
        for j in range(11):
            gem(
                (x + u(-0.26, 0.26), u(0.89, 1.07), u(-0.32, 0.32)),
                0.126,
                0.138,
                ["fc9d25", "9ca933", "8b2132", "facc50"][i],
            )
    bake("SunMarket")


reset()
masonry()
house()
tower()
arcade()
tree()
basin()
export("sunwash")

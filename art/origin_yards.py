"""Regional workstations in metres, +Z towards the visitor.

Sills and control pivots are paired with homeland_apparatus.gd. Each region
streams its own kit. Geometry is shared between stops, with no atlas textures.
"""

import itertools
from math import cos, pi, sin, tau

from origin_masons import (
    aqua,
    band,
    bloom,
    bronze,
    clay,
    front,
    gold,
    ice,
    lantern,
    light,
    night,
    petals,
    right,
    smooth,
    verdigris,
)
from region import (
    V,
    bake,
    bark,
    blade,
    box,
    brass,
    face,
    gem,
    leaf,
    oak,
    oval,
    pick,
    radial,
    shaft,
    steel,
    up,
)


def post(x, z, bottom, top, radius, color, edge=None, n=8):
    shaft((x, bottom, z), (x, top, z), radius, color, n, edge)


def ring(y, radius, thickness, color, n=12):
    post(0, 0, y, y + thickness, radius, color, n=n)


def disc(p, normal, radius, thickness, color, n=12):
    shaft(p - normal * thickness, p, radius, color, n)


def awning(key, colors, size, lift):
    # Dyed sailcloth cut in narrow strips with hanging tabs and a bowed ridge.
    h = 2.42
    for side in (-1, 1):
        x = side * size
        post(x, 0, -0.22, h + 0.16, 0.089, bark[1], 0.071)
        for y in (0.08, h - 0.17, h + 0.09):
            post(x, 0, y, y + 0.068, 0.105, brass)
        for z in (-0.81, 0.81):
            shaft((x, h - 0.58, 0), (x, h - 0.12, z), 0.046, oak[0], 5)
        shaft((x, h + 0.05, -1), (x, h + 0.05, 1), 0.057, oak[2], 6)
        gem((x, h + 0.2, 0), 0.093, 0.17, gold)
    shaft((-size, h, 0), (size, h, 0), 0.062, oak[1], 6)

    def corner(i, j):
        x = i / 8 - 1
        return V(
            (
                x * (size + 0.13),
                h + 0.14 + lift * (1 - abs(x)) - 0.32 * abs(j),
                1.12 * j,
            )
        )

    for i in range(16):
        c = colors[i % len(colors)]
        for j in (-1, 1):
            a, b = corner(i, j), corner(i + 1, j)
            face(c, a, b, corner(i + 1, 0), corner(i, 0))
            face(c, b, a, (a + b) / 2 - up * (0.19 + (i % 2) * 0.095))
            face(gold, a, b, b - up * 0.027, a - up * 0.027)
    lantern((size, h - 0.45, 0.73))
    bake(key + "Booth")


def oven():
    # The brick throat surrounds a blackened opening and a projecting peel.
    for x in (-0.62, 0.62):
        box((x, 0.24, 0), (0.38, 0.97, 1.25), pick(smooth))
    for i in range(7):
        x = 0.13 * (i % 4 - 1.5)
        a = V((x, 0.12 + i // 4 * 0.15, 0.42 - (i % 3) * 0.073))
        shaft(a - front * 0.9, a, 0.086, pick(bark), 6)
        disc(a + front * 0.011, front, 0.059, 0.018, "d4a772", 6)
    box((0, 0.74, 0), (1.97, 0.18, 1.61), "84766b")
    for i in range(5):
        r = (0.88, 0.81, 0.72, 0.57, 0.38)[i]
        post(0, -0.15, 0.81 + i * 0.2, 1.02 + i * 0.2, r, pick(clay), r * 0.87, 12)
    for i in range(9):
        a = (i + 0.5) * pi / 9
        box(
            (cos(a) * 0.586, 0.85 + sin(a) * 0.586, 0.71),
            (0.246, 0.202, 0.34),
            pick(clay),
            0,
            a,
        )
    disc(V((0, 0.91, 0.808)), front, 0.46, 0.12, night, 18)
    box((0, 0.686, 0.8), (1.09, 0.31, 0.178), oak[2])
    for i in range(7):
        box(
            ((i - 3) * 0.116, 0.89, 0.835),
            (0.11, 0.12 + (i % 3) * 0.041, 0.05),
            pick(["ff8835", "ffd85b", "e4431f"]),
        )
    for j in range(4):
        box((0.34, 1.49 + j * 0.22, -0.36), (0.36, 0.22, 0.38), pick(clay))
    box((0.34, 2.26, -0.36), (0.51, 0.12, 0.53), steel)
    bake("aldenYard")
    box((0, 0, 0), (0.89, 0.052, 0.52), oak[2])
    box((0, 0, 0.54), (0.081, 0.084, 0.65), oak[3])
    for x in (-0.237, 0.218):
        oval((x, 0.124, 0), 0.19, 0.11, 0.189, "eaa750")
        for z in (-0.08, 0, 0.08):
            box((x, 0.22 - abs(z) * 0.21, z), (0.18, 0.019, 0.022), "f5d697", 0.33)
    bake("aldenSignal")


def blower():
    post(0, 0, -0.24, 0.32, 1.14, steel, 0.91, 12)
    for y, r, c in [(0.27, 0.94, bronze), (0.41, 0.73, night), (0.66, 0.68, bronze)]:
        ring(y, r, 0.25, c)
    post(0, 0, 0.85, 1.08, 0.5, "fe5b22", 0.36)
    for i in range(10):
        d = radial(i * tau / 10)
        shaft(d * 0.83 + up * 0.54, d * 0.83 + up * 0.21, 0.068, gold, 6)
        shaft(d * 0.58 + up * 0.58, d * 0.54 + up * 1.73, 0.047, steel, 5)
        shaft(
            d * 0.33 + up, d * 0.27 + up * (1.3 + i % 3 * 0.093), 0.077, light, 4, 0.006
        )
    bake("rookYard")
    post(0, 0, 0, 0.56, 0.644, night, 0.55, 10)
    for j in range(3):
        ring(j * 0.21, 0.682 - j * 0.028, 0.082, bronze)
    post(0, 0, 0.5, 0.72, 0.61, steel, 0.14, 10)
    ring(0.72, 0.12, 0.21, brass, 8)
    for i in range(5):
        shaft(up * 0.906, up * 0.906 + radial(i * tau / 5) * 0.39, 0.033, bronze, 5)
    ring(0.892, 0.421, 0.054, "af3920")
    bake("rookSignal")


def garden(suffix, petal):
    # A trumpet lily with a hovering long-tailed moth.
    for j in range(11):
        d = radial(j * 2.4)
        blade(
            d * 0.09,
            d * (0.76 + j % 3 * 0.16) + up * (0.41 + j % 4 * 0.22),
            d.cross(up) * 0.26,
            pick(leaf),
        )
    post(0, 0, -0.09, 1.14, 0.12, leaf[3], 0.07)
    for i in range(18):
        d = radial(i * tau / 9 + (0.36 if i >= 9 else 0))
        w = d.cross(up)
        a = up * 0.93
        b = up * 1.32 + d * 0.43
        tip = up * (1.52 if i < 9 else 1.86) + d * (1.12 if i < 9 else 0.68)
        c = petal[i % 4]
        face(c, a, b - w * 0.24, tip, b + w * 0.24)
        face(petal[4], b + up * 0.053, b - w * 0.24, tip)
        face(light, b + up * 0.053, b + w * 0.03, tip)
    for i in range(8):
        a = up * (1.48 + i % 2 * 0.09) + radial(i * 0.785) * 0.18
        shaft(up, a, 0.021, gold, 4)
        gem(a, 0.064, 0.087, light)
    bake("mira" + suffix)
    if suffix != "Yard":
        return
    shaft(-front * 0.23, front * 0.19, 0.058, night, 6, 0.082)
    for s in (-1, 1):
        d = right * s
        for j in (0, 1):
            p = (
                d * (0.51 - j * 0.12)
                + up * (0.24 + j * 0.05)
                + front * (0.15 - j * 0.59)
            )
            blade(-front * j * 0.13, p, front * 0.19, verdigris if j else "7655bc")
            blade(up * 0.011 - front * j * 0.13, p * 0.93, front * 0.115, aqua)
        shaft(front * 0.17, d * 0.1 + up * 0.16 + front * 0.32, 0.015, night, 4)
    bake("miraSignal")


def mine():
    for i in range(7):
        box(((i - 3) * 0.54, 0.048, 0), (0.29, 0.118, 1.43), pick(oak))
    for s in (-1, 1):
        box((0, 0.16, s * 0.491), (3.72, 0.124, 0.104), steel)
        box((1.84 * s, 0.31, 0), (0.18, 0.58, 1.51), bronze)
    bake("brinYard")
    for s in (-1, 1):
        for x in (-0.62, 0.62):
            p = V((x, 0.47, s * 0.49))
            disc(p + front * s * 0.1, front * s, 0.271, 0.15, steel)
            disc(p + front * s * 0.145, front * s, 0.104, 0.062, gold, 8)
        box((s * 0.86, 1.09, 0), (0.13, 0.89, 1.08), bronze, 0, -s * 0.22)
    box((0, 1.06, 0), (1.69, 0.87, 0.92), steel)
    for y in (0.71, 1.46):
        box((0, y, 0), (1.91, 0.107, 1.09), bronze)
    for i in range(12):
        gem(
            ((i % 4 - 1.5) * 0.39, 1.55, i // 4 * 0.27 - 0.27),
            0.278,
            0.22 + 0.079 * (i % 3),
            pick(["3e7780", "66708a", "279780"]),
        )
    bake("brinSignal")
    for s in (-1, 1):
        box((s, 1.54, 0), (0.206, 3.19, 0.414), oak[2])
        box((s, 0.2, 0), (0.41, 0.57, 0.59), steel)
        shaft((s, 2.21, 0), (s * 0.38, 3.14, 0), 0.089, oak[3], 5)
        shaft((s * 0.41, 1.88, 0), (s * 0.41, 3.11, 0), 0.044, brass, 5)
    box((0, 3.11, 0), (2.52, 0.19, 0.388), oak[0])
    bake("brinHoist")
    for y in (0.12, 1.5):
        box((0, y, 0), (1.27, 0.17, 1.17), bronze)
    for x in (-0.53, -0.27, 0, 0.27, 0.53):
        for z in (-0.5, 0.5):
            post(x, z, 0.17, 1.48, 0.042, steel, n=5)
    for i in range(7):
        gem((sin(i) * 0.33, 0.47, cos(i) * 0.34), 0.26, 0.29, pick(smooth))
    bake("brinCage")
    box((0, 0.26, 0), (1.5, 0.72, 1.11), steel)
    for s in (-1, 1):
        box((0, 0.64, s * 0.35), (1.76, 0.19, 0.209), bronze)
        shaft((0, 0.77, s * 0.27), (0, 0.77, s * 0.55), 0.37, steel, 12)
    bake("brinBrake")
    shaft((0, 0, 0), (0, 1.4, 0), 0.09, bronze, 6)
    shaft((-0.38, 1.4, 0), (0.38, 1.4, 0), 0.124, "ad3630", 8)
    bake("brinLever")


def peaks():
    for j in range(3):
        v = radial(j * tau / 3 + 0.38)
        shaft(v * 0.88 - up * 0.09, up * 1.63, 0.072, oak[2], 7, 0.12)
        shaft(v * 0.63 + up * 0.47, up * 0.47, 0.058, brass, 5)
    ring(1.48, 0.41, 0.12, verdigris)
    ring(1.58, 0.31, 0.14, gold)
    for z in (-0.26, 0.26):
        post(0, z, 1.61, 1.97, 0.062, bronze)
    bake("kestYard")
    for i in range(4):
        a = -0.93 + i * 0.46
        r = 0.12 + i * 0.052
        shaft((a, 0, 0), (a + 0.49, 0, 0), r, verdigris if i % 2 else oak[3], 12)
        shaft((a + 0.4, 0, 0), (a + 0.48, 0, 0), r + 0.027, brass, 12)
    disc(right * 0.96, right, 0.223, 0.028, aqua)
    for s in (-1, 1):
        disc(front * s * 0.341, front * s, 0.104, 0.227, gold, 8)
    bake("kestSignal")


def floats():
    post(0, 0, -0.12, 0.37, 0.846, verdigris, 0.49)
    ring(0.33, 0.52, 0.093, gold)
    for j in range(6):
        d = radial(j * tau / 6)
        tip = d * 0.67 + up * 0.77
        blade(
            d * 0.6,
            d * 0.54 + up * 0.82,
            d.cross(up) * 0.213,
            pick(["a83d4c", "da655c", "e98f68"]),
        )
        shaft(d * 0.37 + up * 0.38, tip, 0.032, brass, 5)
    post(0, 0, 0.3, 1.39, 0.058, bronze)
    bake("fennYard")
    # Pearl bulb suspended inside a cage of individually bent ribs.
    oval((0, 0, 0), 0.487, 0.694, 0.487, "5ebdae")
    for i in range(7):
        d = radial(i * tau / 7)
        ends = [-up * 0.75, d * 0.486 - up * 0.342, d * 0.579 + up * 0.16, up * 0.743]
        for a, b in itertools.pairwise(ends):
            shaft(a, b, 0.044, bronze, 5)
        gem(d * 0.488 - up * 0.33, 0.098, 0.189, light)
    ring(-0.08, 0.591, 0.164, verdigris, 14)
    for y in (-0.76, 0.64):
        ring(y, 0.242, 0.124, gold, 10)
    post(0, 0, 0.756, 1.03, 0.101, brass)
    gem((0, 1.12, 0), 0.128, 0.239, aqua)
    bake("fennSignal")


def mirrors():
    post(0, 0, -0.21, 0.32, 0.902, pick(ice), 0.75, 8)
    ring(0.32, 0.76, 0.085, bronze, 8)
    for side in (-1, 1):
        post(0.937 * side, 0, 0.16, 1.87, 0.171, steel, 0.078)
        shaft((0.5 * side, 0.31, 0), (0.931 * side, 0.83, 0), 0.109, bronze, 7)
        gem((0.937 * side, 2.02, 0), 0.131, 0.318, pick(ice))
    post(0, 0, 0.32, 0.728, 0.227, gold, 0.092)
    bake("varaYard")
    disc(front * 0.057, front, 0.83, 0.16, steel, 16)
    for j in range(16):
        inner = V((0, 0, 0.155))
        a, b = j * tau / 16, (j + 1) * tau / 16
        u, v = right * cos(a) + up * sin(a), right * cos(b) + up * sin(b)
        face(
            pick(["a8dfea", "d0f4fc", "82acd9", "e0edff"]),
            inner,
            u * 0.78 + front * 0.076,
            v * 0.78 + front * 0.076,
        )
        gem(u * 0.816 + front * 0.097, 0.069, 0.089, light, 4)
    band((0, 0, 0.099), 0.866, 0.124, bronze)
    band((0, 0, -0.112), 0.72, 0.064, brass)
    for s in (-1, 1):
        shaft(right * 0.738 * s, right * s, 0.054, gold, 6)
    bake("varaSignal")


def orchard():
    # A sleeping water tree. Its carved stone eyes and lip surround a cistern.
    for i in range(7):
        d = radial(i * tau / 7)
        shaft(d * 1.3 - up * 0.1, d * 0.398 + up * 0.78, 0.096, pick(bark), 6, 0.281)
        shaft(d * 0.393 + up * 0.44, d * 0.439 + up * 1.71, 0.246, pick(bark), 6, 0.187)
        q = d * 1.04 + up * (1.99 + (i % 3) * 0.145)
        shaft(d * 0.44 + up * 1.29, q, 0.189, pick(bark), 6, 0.063)
        for j in range(3):
            b = radial(i * 2.4 + j * 1.91)
            blade(q, b * 0.593 + up * 0.12, b.cross(up) * 0.191, pick(leaf))
    for s in (-1, 1):
        eye = V((0.273 * s, 1.36, 0.516))
        shaft(eye - right * 0.109, eye + right * 0.109, 0.041, night, 5)
        shaft(
            eye - right * 0.167 + up * 0.067,
            eye + right * 0.172 + up * 0.067,
            0.053,
            gold,
            6,
        )
    post(0, 0.67, 0.289, 0.779, 0.27, verdigris, 0.505, 10)
    post(0, 0.67, 0.74, 0.81, 0.518, bronze, n=10)
    bake("orenYard")
    post(0, 0.67, 0.789, 0.828, 0.46, aqua, n=10)
    for s in (-1, 1):
        gem((0.273 * s, 1.36, 0.579), 0.105, 0.094, light)
    for i in range(12):
        d = radial(i * 2.4)
        blade(
            up * 1.53,
            d * 1.08 + up * (0.86 + 0.26 * (i % 3)),
            d.cross(up) * 0.325,
            pick(["83bd4b", "b8c947", "a6d374"]),
        )
    bake("orenSignal")


def shrine():
    for side in (-1, 1):
        x = 1.19 * side
        box((x, 1.12, 0), (0.426, 2.46, 0.688), pick(smooth))
        for y in (0.08, 0.31, 2.07, 2.28):
            box(
                (x, y, 0),
                (0.59, 0.146, 0.81),
                bronze if y in [0.31, 2.07] else pick(smooth),
            )
        post(x, 0.35, 0.41, 2.021, 0.09, verdigris)
    for i in range(13):
        a = (i + 0.5) * pi / 13
        box(
            (1.193 * cos(a), 2.37 + 1.193 * sin(a), 0),
            (0.446, 0.28, 0.691),
            pick(smooth),
            0,
            a,
        )
    band((0, 2.37, 0.37), 1.21, 0.097, brass, 16, end=pi)
    shaft((0, 3.62, 0), (0, 2.64, 0), 0.037, bronze, 5)
    bake("solYard")
    for i in range(5):
        d = radial(i * tau / 5)
        shaft(d * 0.35 - up * 0.31, d * 0.241 + up * 0.299, 0.036, steel, 5)
    post(0, 0, -0.31, 0.304, 0.292, light, 0.21)
    post(0, 0, 0.281, 0.51, 0.388, verdigris, 0.079)
    post(0, 0, -0.443, -0.317, 0.113, bronze, 0.377)
    gem((0, -0.51, 0), 0.111, 0.186, gold)
    bake("solSignal")


def counter():
    for x in (-0.96, 0.96):
        box((x, 0.401, 0), (0.151, 0.931, 0.694), oak[2])
    box((0, 0.204, 0), (2.24, 0.139, 0.186), oak[1])
    for j in (-1, 0, 1):
        box((0, 0.906, j * 0.286), (2.54, 0.119, 0.276), pick(oak))


def stalls():
    # A bread consignment, a tracing table with scroll weights and
    # an oil stand with nested clay cups under the three sailcloth shelters.
    counter()
    for x in (-0.87, -0.39, 0.13, 0.63):
        oval((x, 1.089, 0), 0.211, 0.152, 0.315, "e6a153")
        for z in (-0.13, 0, 0.13):
            box((x, 1.22 - abs(z) * 0.18, z), (0.209, 0.02, 0.041), "fee0a1", -0.3)
    awning("alden", ("a03420", "f0d699", "ab4024"), 1.598, 0.5)
    counter()
    box((0, 0.982, 0), (1.93, 0.03, 0.722), "caa062")
    for x in (-0.961, 0.945):
        shaft((x, 1.064, -0.41), (x, 1.064, 0.41), 0.112, "f9dfa4", 8)
    for i in range(5):
        box(
            ((i - 2) * 0.281, 1.01, 0.123 * sin(i)),
            (0.323, 0.013, 0.03),
            verdigris,
            -0.42 * cos(i),
        )
    awning("kest", ("946339", "274d4c", "325039"), 1.931, 1.148)
    counter()
    for i in range(5):
        x = (i - 2) * 0.423
        y = 1.128 + 0.071 * (i % 3)
        post(x, 0, 0.95, y, 0.123, pick(clay), 0.193)
        post(x, 0, y, y + 0.093, 0.193, bronze, 0.087)
        post(x, 0, y + 0.09, y + 0.161, 0.093, light)
    awning("sol", ("ac682a", "b38437", "862b22"), 1.598, 0.63)

    # Rook. A clinker rack beneath a soot-blackened extraction hood.
    for x in (-1.0, 1.0):
        box((x, 1.016, 0), (0.187, 2.286, 0.531), steel)
        for y in (0.14, 1.58, 1.92):
            box((x, y, 0), (0.237, 0.162, 0.612), bronze)
    box((0, 0.625, 0), (2.28, 0.275, 1.264), night)
    for i in range(9):
        box(((i - 4) * 0.215, 0.79, 0), (0.126, 0.088, 1.083), steel)
        gem(
            ((i - 4) * 0.21, 0.922, sin(i) * 0.258),
            0.154,
            0.19,
            pick(["ff862a", "c83422", "732824"]),
        )
    box((0, 2.14, 0), (2.64, 0.211, 1.494), bronze)
    for i in range(4):
        box(
            (0, 2.32 + i * 0.149, 0), (2.37 - 0.48 * i, 0.153, 1.436 - 0.241 * i), steel
        )
    post(0, 0, 2.88, 3.64, 0.314, bronze)
    ring(3.47, 0.359, 0.11, night)
    bake("rookBooth")

    # Brin. Tilted balance beam and hanging copper pans.
    counter()
    post(0, 0, 0.97, 2.811, 0.137, steel, 0.072)
    box((0, 2.48, 0), (2.56, 0.128, 0.151), gold, 0, 0.122)
    disc(V((0, 2.48, 0.13)), front, 0.178, 0.23, bronze)
    for side in (-1, 1):
        x = side * 1.054
        y = 1.428 + 0.129 * side
        post(x, 0, y, y + 0.18, 0.169, bronze, 0.414)
        post(x, 0, y + 0.18, y + 0.221, 0.41, gold)
        for j in range(3):
            shaft(
                (x, y + 1.05, 0),
                V((x, y + 0.18, 0)) + radial(j * tau / 3) * 0.389,
                0.023,
                brass,
                4,
            )
        for i in range(3):
            if side < 0:
                gem(
                    (x + 0.121 * cos(i * 2), y + 0.31, 0.146 * sin(i * 2)),
                    0.136,
                    0.17,
                    "88aabc",
                )
            else:
                box(
                    (x, y + 0.266 + i * 0.092, 0),
                    (0.389, 0.082, 0.169),
                    brass,
                    i * 0.284,
                )
    bake("brinBooth")

    # Mothveil. A woven back wall with cuttings at different stages.
    counter()
    for i in range(9):
        x = (i - 4) * 0.279
        post(x, -0.342, 0.86, 2.281 + 0.37 * cos(x * 2), 0.052, bark[1], n=5)
        if i % 2 == 0:
            post(x, 0.04, 0.95, 1.291, 0.111, pick(clay), 0.209)
            for j in range(5):
                d = radial(j * 1.24)
                blade(
                    V((x, 1.287, 0.04)),
                    d * 0.33 + up * (0.31 + i * 0.04),
                    d.cross(up) * 0.144,
                    pick(leaf),
                )
            bloom(V((x, 1.512 + i * 0.069, 0.167)), 0.191, pick(petals))
    for j in range(4):
        box((0, 1.345 + 0.258 * j, -0.388), (2.61, 0.09, 0.06), oak[3])
    bake("miraBooth")

    # Fenn. A fan of fluted nacre and a cradle of pale pearls.
    base = V((0, 0.284, -0.33))
    for i in range(13):
        a = 0.528 + i * 0.173
        b = base + V((cos(a) * 1.88, sin(a) * 2.54, -0.273))
        shaft(base, b, 0.024, pick(["8bd5ce", "679aaf", "b3eee1"]), 6, 0.188)
        gem(b, 0.169, 0.183, light)
    post(0, 0, -0.12, 0.57, 0.714, verdigris, 0.528)
    post(0, 0, 0.57, 0.86, 0.531, bronze, 1.058)
    for j in range(6):
        d = radial(j * tau / 6)
        gem(d * 0.69 + up * 0.968, 0.23, 0.223, pick([light, "88edda", aqua]))
    bake("fennBooth")

    # Vara. A refraction screen with a central reading desk.
    counter()
    for i in range(7):
        x = (i - 3) * 0.446
        y = 2.321 + 0.952 * cos(i * 1.048)
        post(x, -0.54, -0.12, y, 0.201, pick(ice), 0.191, 6)
        gem((x, y, -0.54), 0.191, 0.386, ice[1])
        post(x, -0.54, y - 0.246, y - 0.19, 0.214, brass)
    for x in (-0.884, 0.884):
        lantern((x, 1.29, 0))
    box((0, 1.012, 0), (1.108, 0.087, 0.56), "e7dbbb")
    bake("varaBooth")

    # Oren. Spring water overflows down three nested bark cups.
    for i in range(3):
        x = (i - 1) * 0.683
        y = 0.631 + 0.451 * i
        post(x, 0, -0.133, y, 0.383, pick(bark), 0.249, 7)
        post(x, 0, y, y + 0.251, 0.226, pick(oak), 0.533, 9)
        post(x, 0, y + 0.25, y + 0.282, 0.481, aqua, n=9)
        if i:
            shaft((x - 0.413, y + 0.25, 0), (x - 0.52, y - 0.243, 0), 0.076, aqua, 6)
        for j in range(7):
            d = radial(j * 2.4)
            blade(
                V((x, 0, 0)) + d * 0.21,
                d * 0.687 + up * (0.32 + 0.114 * j),
                d.cross(up) * 0.238,
                pick(leaf),
            )
    bake("orenBooth")


def build():
    stalls()
    oven()
    blower()
    garden("Yard", petals)
    garden("Midnight", ["544992", "5c389b", "6150b7", "53387f", "a48be3"])
    garden("Dawn", ["fc9f32", "fbbc34", "f89f57", "ed9446", "fcd79d"])
    mine()
    peaks()
    floats()
    mirrors()
    orchard()
    shrine()

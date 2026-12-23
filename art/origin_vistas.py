"""Waterside infrastructure and hill silhouettes for the nine homelands.

The large form and its local road marker are each a single static mesh.
No texture dependencies. Build through region_origins.py, after the courts.
"""

import itertools
from math import cos, pi, sin, tau

from origin_masons import (
    arched,
    band,
    bloom,
    bronze,
    clay,
    front,
    gold,
    ice,
    lantern,
    light,
    medallion,
    night,
    petals,
    pine,
    right,
    smooth,
    tiles,
    tone,
    verdigris,
    vine,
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
    pick,
    radial,
    shaft,
    slate,
    steel,
    u,
    up,
    warm,
)

pale = "f2daba"
turquoise = "83ebd0"
cochineal = "a63437"
ember = "f66019"
azure = "35688f"
amber = "ffcf58"


def rod(a, b, r, c, tip=None):
    shaft(a, b, r, c, 6, tip)


def turn(p, rows, colors, n=12):
    for i, ((a, r), (b, t)) in enumerate(itertools.pairwise(rows)):
        shaft(p + up * a, p + up * b, r, colors[i % len(colors)], n, t)


def braces(p, r, h, n=8):
    for i in range(n):
        d = radial(tau * i / n)
        t = radial(tau * (i + 1) / n)
        rod(p + d * r, p + d * r + up * h, 0.068, pick(oak))
        for y in [h * 0.45, h]:
            rod(p + d * r + up * y, p + t * r + up * y, 0.043, pick(oak))


def wings(p, d, k):
    for j in range(6):
        q = p + d * k * 0.21 * j
        a = d * k * (1.31 - j * 0.118) + up * k * (0.84 - j * 0.164) - front * 0.117
        blade(q, a, up * k * 0.118, [pale, "ddd6cd", "e0ae66"][j % 3])


def towers():
    """Kest's cliff roost. Trestles carry the eagles' nest above the pines."""
    for i in range(4):
        a = i * pi / 2 + pi * 0.25
        p = radial(a) * 1.74
        q = radial(a) * 1.25 + up * 4.49
        rod(p - up * 2.3, q, 0.189, pick(bark), 0.13)
        for j in range(4):
            t = p.lerp(q, j * 0.25)
            rod(t, t + up * 0.146, 0.214, bronze)
            t2 = radial(a + pi * 0.5) * (1.74 - 0.12 * j)
            rod(t, t2 + up * (t.y + 1.09), 0.08, pick(oak))
    shaft(up * 4.29, up * 4.57, 1.91, pick(oak), 10, 1.98)
    braces(up * 4.56, 1.85, 0.76, 10)
    for i in range(3):
        rod(
            (-1.11, 3.69 + i * 0.25, 1.27),
            (1.11, 3.69 + i * 0.25, 1.27),
            0.051,
            pick(oak),
        )
    rod((0, 3.61, 1.30), (0, 4.46, 1.30), 0.16, pine[1])
    for s in (-1, 1):
        wings(V((0, 3.96, 1.47)), right * s, 0.86)
    turn(up * 4.52, [(0, 1.08), (1.25, 1.04), (1.31, 1.28)], pine, 10)
    arched((0, 4.67, 1.046), 0.267, 0.59, light, oak[1])
    tiles(up * 5.82, 1.56, 1.51, 4, pine)
    rod(up * 6.91, up * 8.67, 0.081, brass)
    for i in range(4):
        a = V((0.42 * i, 8.56 - 0.04 * i, 0.11 * sin(2 * i)))
        b = a + V((0.42, -0.04, 0.11 * sin(i * 2 + 2) - a.z))
        face(
            amber if i == 1 else azure,
            a,
            b,
            b - up * (0.42 - 0.07 * i),
            a - up * (0.49 - 0.07 * i),
        )
    for i in range(12):
        rod((-0.33, i * 0.293, 1.35), (0.33, i * 0.293, 1.35), 0.037, oak[2])
    for s in [-1, 1]:
        rod((s * 0.33, -0.52, 1.35), (s * 0.33, 3.6, 1.35), 0.056, oak[1])


def heart():
    """Oren's nursery glows in a wound in an ancient, living tree."""
    turn(
        up * 0,
        [(-2.4, 1.76), (0.65, 1.45), (2.4, 1.17), (4.1, 1.31), (5.7, 0.94)],
        bark,
        13,
    )
    for i in range(13):
        d = radial(i * tau / 13)
        p = d * 1.08
        rod(p + up * 2.1, p * 1.72 + up * 0.61, 0.31, pick(bark), 0.46)
        rod(p * 1.72 + up * 0.61, p * 2.13 - up * 1.5, 0.46, pick(bark), 0.18)
        q = d * 2.16 + up * u(5.28, 6.57)
        rod(p * 0.72 + up * 3.52, q, 0.37, pick(bark), 0.23)
        for j in range(4):
            tip = q + radial(i + j * 2.32) * 0.79 + up * u(-0.3, 0.36)
            gem(tip, u(0.86, 1.36), 0.57, pick(leaf), 8)
            for k in range(6):
                a = radial(j + k * 1.71)
                blade(
                    tip + a * 0.45, a * 0.92 - up * 0.5, a.cross(up) * 0.39, pick(leaf)
                )
        if i % 2 == 0:
            vine(q, u(0.71, 2.2), ["b8e175", "eecf71"], 0.29)
    o = V((0, 2.54, 1.47))
    for i in range(18):
        d = right * cos(i * tau / 18) + up * sin(i * tau / 18)
        p = o + V((d.x * 0.811, d.y * 1.27, 0))
        rod(p, p + front * 0.1, 0.198, pick(bark), 0.15)
        if i % 2 == 0:
            gem(p + front * 0.18, 0.097, 0.129, amber, 6)
        blade(p, d * 0.65 + front * 0.28, d.cross(front) * 0.27, pick(leaf))
    gem(o, 0.68, 1.14, "174d42", 10)
    gem(o + front * 0.499, 0.39, 0.82, turquoise, 8)
    for s in [-1, 1]:
        rod((s * 0.16, 1.32, 1.52), (s * 0.84, 2.49, 1.55), 0.086, bronze)
    for i in range(6):
        p = V((u(-1.6, 1.6), u(0.81, 2.85), 1.28))
        rod(p, p + front * 0.48, 0.195, "af6551", 0.054)


def cloister():
    """Tide-stained broken arcade and hanging votive lamps."""
    for i in [-1, 0, 1]:
        p = right * i * 1.68
        turn(
            p,
            [
                (-2.3, 0.49),
                (0.44, 0.49),
                (0.64, 0.58),
                (0.78, 0.45),
                (0.91, 0.36),
                (2.94, 0.297),
                (3.28, 0.46),
                (3.45, 0.49),
            ],
            [slate[0], verdigris, smooth[1], gold, pale, brass, smooth[2]],
            11,
        )
        for j in range(9):
            d = radial(j * tau / 9)
            rod(p + d * 0.34 + up * 0.91, p + d * 0.296 + up * 2.96, 0.031, smooth[2])
        for j in range(1 if i == 1 else 3):
            gem(p + V((0.291 * j - 0.32, 0.53, 0.48)), 0.13, 0.28, verdigris)
    for i in [-1, 1]:
        c = right * 0.84 * i + up * 3.47
        for j in range(14 if i == -1 else 9):
            v = right * cos(pi * j / 14) + up * sin(pi * j / 14)
            w = right * cos(pi * (j + 1) / 14) + up * sin(pi * (j + 1) / 14)
            for z in [-1, 1]:
                o = c + front * z * 0.32
                face(
                    pick(smooth),
                    o + v * 0.531,
                    o + w * 0.531,
                    o + w * 1.136,
                    o + v * 1.136,
                )
                face(pale, o + v * 0.528, o + w * 0.528, o + w * 0.622, o + v * 0.622)
            for r in [0.53, 1.136]:
                a, b = c + v * r, c + w * r
                face(
                    pick(smooth),
                    a - front * 0.32,
                    a + front * 0.32,
                    b + front * 0.32,
                    b - front * 0.32,
                )
        p = c + front * 0.38
        rod(p + up * 0.79, p - up * 0.86, 0.027, bronze)
        lantern(p - up * 1.047, amber)
    for i in range(6):
        box(
            (-0.91, 0.45 * i + 4.48, -0.091),
            (1.54 - i * 0.2, 0.451, 0.52),
            pick(smooth),
        )
    medallion(V((-0.91, 5.08, 0.18)), 0.541, gold, 9)
    vine(V((-1.56, 4.74, 0.331)), 2.0, None, 0.68)


def granary():
    """Raised flour mill and patched canvas sails."""
    turn(
        up * 0,
        [
            (-2.7, 1.53),
            (0.32, 1.49),
            (0.46, 1.43),
            (2.98, 1.15),
            (3.07, 1.21),
            (4.83, 0.98),
            (5.0, 1.18),
        ],
        [smooth[1], oak[0], pale, oak[1], pale, oak[1]],
    )
    tiles(up * 4.94, 1.59, 1.63, 4, clay)
    for i in range(12):
        d = radial(tau * i / 12)
        rod(d * 1.41 + up * 0.52, d * 1.01 + up * 4.84, 0.068, pick(oak))
    arched((0, 0.42, 1.42), 0.39, 1.23, night, oak[2], True)
    for s in [-1, 1]:
        arched((s * 0.711, 2.23, 1.039), 0.18, 0.32, warm, oak[2])
    rod((0, 4.26, 0.7), (0, 4.26, 1.57), 0.203, bronze)
    for i in range(4):
        a = tau * i / 4 + 0.45
        d = right * cos(a) + up * sin(a)
        o = front * 1.54 + up * 4.26
        t = d.cross(front) * 0.47
        rod(o, o + d * 2.66, 0.066, pick(oak))
        rod(o + d * 0.71 + t, o + d * 2.63 + t, 0.043, oak[0])
        for j in range(7):
            p = o + d * (0.74 + j * 0.262)
            rod(p, p + t, 0.022, oak[3])
            face(
                pale if j != 2 else cochineal, p, p + t, p + t + d * 0.25, p + d * 0.25
            )
    medallion(V((0, 4.26, 1.63)), 0.241, brass, 8)


def quarry():
    """Angled derrick with ratchet wheel and a hanging ore tub."""
    for i in range(6):
        d = radial(i * tau / 6)
        rod(d * 1.43 - up * 1.7, d * 0.86 + up * 3.15, 0.197, pick(slate))
        rod(d * 1.27, d * 0.86 + up * 3.15, 0.082, bronze)
    turn(up * 0, [(2.67, 1.26), (2.92, 1.41), (3.08, 1.31), (3.23, 1.04)], slate)
    rod(up * 2.97, up * 5.92, 0.27, steel)
    rod((-0.21, 3.68, 0.18), (2.04, 5.0, 0.18), 0.16, bronze)
    rod((-1.96, 5.22, 0.18), (2.22, 5.22, 0.18), 0.212, steel)
    rod((-1.9, 5.31, 0.18), (0, 6.4, 0.18), 0.056, brass)
    rod((0, 6.4, 0.18), (2.17, 5.32, 0.18), 0.056, brass)
    for i in range(4):
        box((-1.55, 4.87 - 0.194 * i, 0.18), (0.74, 0.17, 0.85), pick(smooth))
    medallion(V((0, 4.36, 0.44)), 0.651, bronze, 11)
    rod((1.96, 5.23, 0.18), (1.96, 2.41, 0.18), 0.042, steel)
    p = V((1.96, 1.52, 0.18))
    turn(
        p,
        [(0, 0.35), (0.08, 0.39), (0.61, 0.458), (0.74, 0.487)],
        [bronze, steel, bronze],
    )
    for s in [-1, 1]:
        rod(p + right * s * 0.46 + up * 0.69, p + up * 0.91, 0.034, brass)
    for j in range(7):
        gem(p + radial(j * 1.3) * 0.24 + up * 0.71, 0.153, 0.30, azure)


def kiln():
    """Triplet stack, pressure hoops, ash bells and ceramic ducts."""
    turn(
        up * 0,
        [(-2.45, 2.1), (0.3, 1.94), (0.48, 2), (0.56, 1.8), (1.34, 1.66)],
        [night, bronze, steel, cochineal],
    )
    for j in range(3):
        p = radial(tau * j / 3 - pi / 2) * 0.97 + up * 1.3
        h = [5.8, 3.54, 2.81][j]
        turn(
            p,
            [
                (0, 0.83),
                (0.35, 0.74),
                (0.41, 0.82),
                (0.56, 0.79),
                (h - 0.63, 0.45),
                (h - 0.54, 0.58),
                (h - 0.29, 0.62),
                (h - 0.17, 0.52),
                (h, 0.61),
                (h, 0.47),
                (h - 0.18, 0.46),
            ],
            [
                night,
                brass,
                bronze,
                pick(clay),
                bronze,
                steel,
                bronze,
                night,
                light,
                ember,
            ],
        )
        for k in range(8):
            d = radial(tau * k / 8)
            rod(p + d * 0.82 + up * 0.42, p + d * 0.47 + up * (h - 0.53), 0.046, bronze)
            rod(
                p + d * 0.62 + up * (h - 0.52),
                p + d * 0.64 + up * (h - 0.34),
                0.067,
                ember,
            )
        for k in range(3):
            d = front * 0.85 + right * (k - 1) * 0.2
            q = p + d + up * 0.19
            rod(p + up * 0.23, q, 0.093, brass)
            rod(q, q - up * 1.25, 0.09, verdigris)
    arched(front * 1.86, 0.35, 0.6, ember, bronze)


def honey():
    """Tiered skep apiary under a woven rose trellis."""
    for x in [-1.43, 1.43]:
        for z in [-0.84, 0.84]:
            p = right * x + front * z
            rod(p - up * 2, p + up * 3.18, 0.13, pick(oak))
            vine(p + up * 2.99, 2.87, petals, 0.05)
    for z in [-0.84, 0, 0.84]:
        p = up * 3.12 + front * z
        for i in range(11):
            a = pi * i / 10
            q = p + right * 1.44 * cos(a) + up * 1.55 * sin(a)
            rod(q - front * 0.56, q + front * 0.56, 0.061, pick(bark))
            for j in range(3):
                gem(q + front * (j * 0.31 - 0.31), 0.29, 0.32, pick(pine))
                bloom(q + front * (j * 0.31 - 0.31) + up * 0.17, 0.13, pick(petals))
    for j in range(2):
        p = up * (0.38 + j * 1.21)
        box(p, (3.51, 0.16, 1.86), pick(oak))
        for i in [-1, 0, 1]:
            q = p + right * i + up * 0.08
            turn(
                q,
                [
                    (0, 0.39),
                    (0.19, 0.46),
                    (0.36, 0.44),
                    (0.57, 0.38),
                    (0.82, 0.32),
                    (0.95, 0.17),
                    (1, 0.01),
                ],
                [bronze, gold, "c98542"],
            )
            for k in range(4):
                turn(
                    q + up * (k * 0.18 + 0.1),
                    [(0, 0.49 - 0.009 * k * k), (0.04, 0.49 - 0.009 * k * k)],
                    [pale],
                )
            box(q + front * 0.46 + up * 0.15, (0.16, 0.17, 0.03), night)
    medallion(up * 3.59 + front * 1.23, 0.42, amber, 6)


def loft(rings, color):
    face(color, *reversed(rings[0]))
    for a, b in itertools.pairwise(rings):
        for i in range(len(a)):
            face(color, a[i - 1], a[i], b[i], b[i - 1])
    face(color, *rings[-1])


def whale_rib(p, d):
    rings = []
    for i in range(15):
        t = i / 14
        reach = 4.6 * t - 4.7 * t**2 + 1.4 * t**3
        center = p + d * reach - up * (5.42 * t**2)
        axis = d * (4.6 - 9.4 * t + 4.2 * t**2) - up * (10.84 * t)
        normal = axis.normalized().cross(right)
        radius = 0.17 - 0.129 * t
        rings.append([
            center + (right * (0.82 * cos(a)) + normal * sin(a)) * radius
            for a in (tau * k / 8 for k in range(8))
        ])
    loft(rings, pale)


def nursery_pearl(p, drop):
    q = p - up * max(drop, 0.67)
    rod(p, q + up * 0.42, 0.026, brass)
    turn(q, [(0.32, 0.12), (0.36, 0.13), (0.4, 0.07), (0.45, 0.05)], [brass, bronze, brass])
    turn(q, [(-0.46, 0.03), (-0.4, 0.09), (-0.35, 0.115)], [brass, bronze])
    rows = [
        (-0.39, 0.055), (-0.36, 0.128), (-0.29, 0.194), (-0.19, 0.234),
        (-0.08, 0.246), (0.05, 0.228), (0.17, 0.184), (0.28, 0.132), (0.36, 0.076),
    ]
    loft([[q + up * y + radial(-tau * k / 16) * r for k in range(16)] for y, r in rows], turquoise)
    for k in range(4):
        rings = []
        for y, r in rows:
            a = k * pi / 2 + y * 1.7
            center = q + up * y + radial(a) * (r + 0.006)
            rings.append([
                center + radial(a + pi / 2) * 0.022,
                center + radial(a) * 0.015,
                center - radial(a + pi / 2) * 0.022,
                center - radial(a) * 0.015,
            ])
        loft(rings, brass)


def nursery_frond(p, length, width, color):
    normal = width.cross(length).normalized()
    previous = None
    for i in range(7):
        t = i / 6
        bow = sin(pi * t)
        center = p + length * t + normal * (width.length * bow * (0.9 - t))
        edge = (width + normal * (width.length * (t - 0.5))) * (0.025 + bow**0.73)
        row = (center - edge, center + normal * edge.length * 0.31, center + edge)
        shades = tuple(tone(color, factor * (0.46 + 0.57 * t)) for factor in (0.88, 1.25, 0.78))
        if previous:
            for k in range(2):
                face(
                    (colors[k], shades[k], shades[k + 1], colors[k + 1]),
                    previous[k], row[k], row[k + 1], previous[k + 1],
                )
        previous, colors = row, shades


def reef_cup(p, phase):
    profile = (
        (-2.0, 0.35, "153241"), (-0.12, 0.31, "234653"), (0.14, 0.21, "386e74"),
        (0.33, 0.17, "458489"), (0.44, 0.21, "70b9a8"), (0.47, 0.22, "a6dfbc"),
        (0.46, 0.17, "8ed8bf"), (0.39, 0.14, "245366"), (0.23, 0.09, "101e31"),
    )
    previous = None
    for height, radius, tint in profile:
        rim = max(0, height) / 0.47
        center = p + up * height + radial(phase) * (0.085 * rim)
        row = []
        for k in range(14):
            a = -tau * k / 14
            wave = sin(3 * a + phase) + 0.4 * cos(5 * a)
            row.append(center + radial(a) * radius * (1 + 0.09 * wave) + up * (0.026 * rim * wave))
        if previous:
            for k in range(len(row)):
                face((color, color, tint, tint), previous[k - 1], previous[k], row[k], row[k - 1])
        previous, color = row, tint
    face(color, *previous)


def whale():
    """Rib nursery. Each hanging pearl anchors a separate strand of kelp."""
    for j in range(-4, 5):
        p = right * j * 0.57 + up * (3.96 - j * j * 0.071)
        rod(p - right * 0.37, p + right * 0.32, 0.16, pale)
        for s in [-1, 1]:
            whale_rib(p, front * s)
        drop = 0.95 + 0.77 * cos(j * 1.74)
        if j % 2 == 0:
            vine(p, drop, drift=0.33, colors=[verdigris, "65aa86", "78c497", "37786d", "5baa97"], frond=nursery_frond)
        nursery_pearl(p, drop)
    for i in range(11):
        p = radial(i * 2.41) * 1.76
        reef_cup(p, i * 2.41)
        for j in range(4):
            angle = j * pi / 2 + i * 2.41
            nursery_frond(
                p + radial(angle) * 0.16,
                up * (0.83 + 0.47 * sin(j + i)) + radial(angle) * 0.45,
                radial(angle + pi / 2) * 0.16,
                pick([azure, turquoise, verdigris]),
            )


def meridian():
    """Astronomers' armillary poised between the two winter needles."""
    turn(
        up * 0,
        [
            (-2.5, 1.75),
            (0.3, 1.56),
            (0.47, 1.69),
            (0.7, 1.43),
            (1.2, 0.91),
            (1.34, 0.95),
        ],
        [ice[2], ice[0], steel, ice[1], brass],
    )
    p = up * 3.37
    for s in [-1, 1]:
        q = right * s * 1.89
        turn(
            q,
            [(-2.34, 0.47), (2.9, 0.18), (3.09, 0.27), (3.66, 0.23), (5.4, 0.01)],
            [ice[2], steel, brass, ice[1]],
            6,
        )
        rod(q + up * 3.37, p, 0.073, brass)
        for j in range(5):
            blade(
                q + up * 1.03,
                up * (1.34 + j * 0.16) + right * s * 0.9 + front * (j - 2) * 0.32,
                right * 0.23,
                pick(ice),
            )
    for j, normal in enumerate(
        [front, (right + front).normalized(), (front - right - up * 0.5).normalized()]
    ):
        band(p, 1.8 - 0.27 * j, 0.085, pick([brass, bronze]), 24, normal)
    for i in range(16):
        q = right * cos(tau * i / 16) + up * sin(tau * i / 16)
        rod(p + q * 1.62, p + q * 1.93, 0.062, ice[1])
        if i % 4 == 0:
            gem(p + q * 1.81, 0.175, 0.36, azure)
    gem(p, 0.51, 1.2, light)
    medallion(p, 0.74, brass, 12)


def marker(name):
    """Way-furniture along the ramps."""
    if name == "kest":
        rod(-up * 2, up * 1.82, 0.12, pick(oak), 0.085)
        for s in [-1, 1]:
            wings(up * 1.48, right * s, 0.36)
        gem(up * 1.72, 0.145, 0.29, amber)
        box(up * 1.07 + front * 0.11, (0.31, 0.61, 0.056), cochineal)
    elif name == "oren":
        for j in range(3):
            d = radial(tau * j / 3)
            rod(d * 0.18 - up * 2, d * 0.31 + up * 1.14, 0.09, pick(bark), 0.055)
            blade(
                up * 0.83,
                up * 0.43 + d * 0.47,
                radial(tau * j / 3 + pi / 2) * 0.19,
                pick(leaf),
            )
        gem(up * 1.36, 0.17, 0.63, turquoise)
    elif name == "sol":
        turn(
            up * 0,
            [(-2, 0.35), (0.17, 0.31), (0.92, 0.17), (1.1, 0.34), (1.22, 0.32)],
            [smooth[0], pale, brass, bronze],
        )
        medallion(up * 1.54 + front * 0.06, 0.36, brass, 9)
        medallion(up * 1.54 - front * 0.06, 0.35, gold, 9, -front)
        gem(up * 1.54, 0.125, 0.26, light)
    elif name == "alden":
        rod(-up * 2, up * 1.4, 0.1, pick(oak))
        for j in range(2):
            box(
                up * (1.26 - j * 0.27) + right * (0.26 - 0.51 * j),
                (1.14, 0.224, 0.11),
                pick(oak),
            )
        lantern(up * 1.64)
    elif name == "brin":
        turn(
            up * 0,
            [(-2, 0.37), (0.8, 0.31), (0.93, 0.42), (1.07, 0.41)],
            [steel, bronze, slate[2]],
            6,
        )
        for j in range(6):
            gem(
                up * 1.07 + radial(j * 2.42) * 0.17,
                0.14,
                0.65 + sin(j) * 0.32,
                ice[j % 4],
            )
    elif name == "mira":
        rod(-up * 2, up * 1.54, 0.1, pick(oak))
        rod(right * 0.43 + up * 1.46, -right * 0.43 + up * 1.46, 0.054, pick(oak))
        for s in [-1, 1]:
            vine(right * 0.39 * s + up * 1.46, 1.03, petals, 0.06)
        bloom(up * 1.58, 0.24, amber)
    elif name == "rook":
        turn(
            up * 0,
            [(-2, 0.22), (0.95, 0.14), (1.14, 0.41), (1.26, 0.38)],
            [steel, bronze, brass],
        )
        for j in range(5):
            gem(
                up * 1.27 + radial(j * 2.42) * 0.17,
                0.173,
                0.53 + sin(j) * 0.24,
                ember if j % 2 else light,
            )
    elif name == "fenn":
        for i in range(5):
            d = radial(i * 2.4)
            p = up * (1.06 + 0.49 * cos(i)) + d * 0.24
            rod(-up * 2, p, 0.052, verdigris)
            gem(p, 0.113, 0.237, turquoise)
            band(p, 0.154, 0.025, gold, 8)
    else:
        turn(
            up * 0,
            [(-2, 0.24), (0.84, 0.16), (1.03, 0.26), (1.13, 0.26), (1.98, 0.01)],
            [ice[2], steel, brass, ice[0]],
            5,
        )
        band(up * 1.49, 0.32, 0.044, brass)


def build():
    for name, fn in {
        "kest": towers,
        "oren": heart,
        "sol": cloister,
        "alden": granary,
        "brin": quarry,
        "rook": kiln,
        "mira": honey,
        "fenn": whale,
        "vara": meridian,
    }.items():
        fn()
        bake(name + "Vista")
        marker(name)
        bake(name + "Post")

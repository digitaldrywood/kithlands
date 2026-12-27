"""Local facial anatomy. Preserve brow sockets, chin level and neck attachment.

All coordinates are in metres above the chin, before lineage deformation.
The same depth function places the skin, eyelids, lip line and ornament.
"""

from math import exp, pi, sin, cos
from mathutils import Vector as V


def depth(kind, x, y):
    z = _profile(kind, x, y)
    if kind in ("kest", "oren") or not 0.018 < y < 0.122:
        return z
    u = abs(x)
    # Project the lower lateral cartilage before rolling the wing back
    # into the cheek. Keep the outer fold above the smile line.
    wing = 0.017 if kind in ("brin", "sol") else 0.015
    z += 0.0027 * exp(-((u - wing) / 0.007) ** 2 - ((y - 0.088) / 0.008) ** 2)
    groove = wing + 0.0065 - 0.21 * (y - 0.087)
    z -= 0.0026 * exp(-((u - groove) / 0.0046) ** 2 - ((y - 0.087) / 0.008) ** 2)
    z -= 0.0021 * exp(-((u - 0.0105) / 0.005) ** 2 - ((y - 0.081) / 0.004) ** 2)
    # The labiomental fold separates the lower lip from the chin pad.
    return z - 0.0022 * exp(-(x / 0.020) ** 2 - ((y - 0.042) / 0.0055) ** 2)


def _profile(kind, x, y):
    u = abs(x)

    def mass(a, b, r, s):
        return exp(-(((u - a) / r) ** 2) - ((y - b) / s) ** 2)

    if kind == "mira":
        # Softer nasal root, small upturned tip, gently rounded midface.
        return (
            -0.0034 * mass(0, 0.112, 0.013, 0.022)
            + 0.0037 * mass(0, 0.094, 0.011, 0.009)
            + 0.0058 * mass(0.039, 0.081, 0.023, 0.024)
            + 0.003 * mass(0.015, 0.055, 0.025, 0.011)
            - 0.0044 * mass(0.003, 0.018, 0.027, 0.014)
            - 0.002 * mass(0.044, 0.132, 0.031, 0.013)
        )
    if kind == "vara":
        # High narrow vault and hooked nose, long hollow below the zygoma.
        return (
            0.0072 * mass(0, 0.111, 0.012, 0.027)
            + 0.0045 * mass(0.001, 0.084, 0.009, 0.012)
            + 0.006 * mass(0.054, 0.098, 0.025, 0.015)
            - 0.0052 * mass(0.049, 0.067, 0.022, 0.019)
            + 0.0031 * mass(0.021, 0.141, 0.023, 0.012)
            + 0.0033 * mass(0.009, 0.026, 0.023, 0.017)
        )
    if kind == "brin":
        # Strong bulb and flared alae, weathered cheekbones, close-set brow.
        return (
            0.009 * mass(0.006, 0.092, 0.017, 0.014)
            + 0.008 * mass(0.019, 0.085, 0.012, 0.009)
            + 0.0051 * mass(0.041, 0.137, 0.027, 0.016)
            + 0.0042 * mass(0.042, 0.092, 0.023, 0.014)
            - 0.003 * mass(0.031, 0.106, 0.02, 0.004)
            - 0.003 * mass(0.053, 0.069, 0.019, 0.012)
        )
    if kind == "sol":
        # A broad flat nasal bridge and an underbite between the two tusks.
        return (
            -0.014 * mass(0, 0.099, 0.013, 0.029)
            + 0.0102 * mass(0.019, 0.089, 0.012, 0.012)
            + 0.0074 * mass(0.033, 0.14, 0.03, 0.014)
            + 0.007 * mass(0.043, 0.041, 0.024, 0.023)
            + 0.006 * mass(0, 0.029, 0.034, 0.017)
            - 0.004 * mass(0.039, 0.068, 0.021, 0.013)
        )
    if kind == "rook":
        # Deep orbital ledge, wide alae, heavy mouth and square mental pad.
        return (
            0.009 * mass(0.039, 0.142, 0.032, 0.013)
            + 0.006 * mass(0.056, 0.096, 0.02, 0.016)
            + 0.0075 * mass(0.013, 0.09, 0.014, 0.015)
            - 0.005 * mass(0, 0.09, 0.009, 0.009)
            + 0.005 * mass(0.044, 0.038, 0.027, 0.03)
            + 0.006 * mass(0.017, 0.022, 0.029, 0.016)
            - 0.0041 * mass(0.049, 0.074, 0.02, 0.014)
        )
    if kind == "fenn":
        # Short bridge, swept high cheek, full lower lip and softer chin.
        return (
            -0.009 * mass(0, 0.103, 0.016, 0.021)
            + 0.0037 * mass(0.016, 0.091, 0.008, 0.008)
            + 0.006 * mass(0.054, 0.1, 0.019, 0.015)
            - 0.004 * mass(0.051, 0.075, 0.018, 0.014)
            + 0.004 * mass(0.011, 0.053, 0.019, 0.01)
            - 0.005 * mass(0, 0.018, 0.024, 0.019)
        )
    if kind == "alden":
        # A slight dorsal hump, offset tip and low-set cheek hollow.
        return (
            0.0037 * mass(0.003, 0.113, 0.009, 0.012)
            + 0.0025 * mass(0.014, 0.087, 0.007, 0.009)
            + 0.0045 * mass(0.033, 0.138, 0.029, 0.014)
            + 0.0032 * mass(0.010, 0.138, 0.009, 0.017)
            - 0.0019 * mass(0.006, 0.147, 0.003, 0.013)
            + 0.0020 * mass(0.056, 0.095, 0.019, 0.015)
            - 0.0012 * mass(0.038, 0.107, 0.022, 0.005)
            - 0.0018 * mass(0.026 + 0.45 * (0.080 - y), 0.074, 0.005, 0.015)
            - 0.0036 * mass(0.052, 0.064, 0.024, 0.018)
            + 0.0018 * mass(0.015, 0.088, 0.016, 0.012) * sin(x * 115)
        )
    return 0.0


def undertone(h, first, floor, kind, dx=1.0, dy=1.0):
    """Paint across the continuous face; no texture or extra material pass."""
    for i in range(first, len(h.vertices)):
        x, back, height = h.vertices[i] + h.pivot
        if back > 0:
            continue
        u, v = abs(x / dx), (height - floor) / dy

        def wash(a, b, w, s):
            return exp(-(((u - a) / w) ** 2) - ((v - b) / s) ** 2)

        high = wash(0.047, 0.096, 0.021, 0.018)
        side = wash(0.063, 0.07, 0.016, 0.028)
        brow = wash(0.034, 0.145, 0.03, 0.015)
        rim = wash(0.021, 0.114, 0.015, 0.01)
        lip = wash(0.024, 0.054, 0.013, 0.016)
        r, g, b, a = h.colors[i]
        if kind == "fenn":
            water = wash(0.074, 0.116, 0.027, 0.057) + 0.49 * wash(
                0.031, 0.039, 0.051, 0.019
            )
            r *= 1 + 0.74 * high + 0.51 * lip - 0.66 * water
            g *= 1 + 0.16 * high + 0.13 * brow - 0.39 * water - 0.12 * rim
            b *= 1 + 0.08 * high + 0.31 * water + 0.28 * side
        elif kind == "rook":
            facet = (
                0.95
                + 0.09 * cos(x * 341 + v * 229) * sin(v * 388)
                + 0.07 * sin(x * 617 + v * 458)
            )
            r *= facet + 0.87 * high + 0.44 * brow + 0.84 * lip
            g *= facet + 0.29 * brow + 0.34 * high - 0.26 * side
            b *= facet + 0.36 * brow + 0.22 * high - 0.21 * side
        elif kind == "mira":
            flower = high + 0.53 * wash(0.018, 0.088, 0.021, 0.012)
            r *= 1 + 0.075 * flower + 0.066 * brow
            g *= 1 - 0.16 * flower - 0.14 * rim
            b *= 1 - 0.1 * flower + 0.14 * side
        elif kind == "vara":
            moon = wash(0.054, 0.107, 0.03, 0.01)
            r *= 1 + 0.23 * moon - 0.31 * side
            g *= 1 + 0.05 * high - 0.22 * side - 0.14 * rim
            b *= 1 + 0.13 * high + 0.09 * brow - 0.08 * side
        elif kind == "brin":
            weather = high + 0.94 * wash(0.014, 0.094, 0.022, 0.014)
            r *= 1 + 0.072 * weather
            g *= 1 - 0.14 * weather - 0.22 * rim
            b *= 1 - 0.11 * weather + 0.21 * side
        elif kind == "sol":
            chin = wash(0.027, 0.037, 0.041, 0.025)
            r *= 1 + 0.36 * high + 0.22 * brow - 0.18 * side - 0.22 * chin
            g *= 1 - 0.13 * high - 0.24 * side - 0.15 * chin
            b *= 1 - 0.14 * high - 0.21 * side
        else:
            beard = wash(0.068, 0.046, 0.027, 0.027) + 0.41 * wash(
                0.031, 0.047, 0.023, 0.018
            )
            socket = wash(0.032, 0.116, 0.024, 0.015)
            ridge = wash(0.008, 0.139, 0.005, 0.019)
            brow_shadow = wash(0.034, 0.129, 0.031, 0.008)
            r *= 1 - 0.28 * beard - 0.09 * high - 0.16 * socket - 0.24 * brow_shadow
            g *= 1 - 0.18 * beard - 0.12 * rim - 0.13 * side - 0.23 * brow_shadow - 0.12 * ridge
            b *= 1 + 0.21 * beard + 0.13 * side + 0.12 * rim - 0.18 * brow_shadow - 0.12 * ridge
        h.colors[i] = r, g, b, a


def ear(h, side, y, skin):
    def pinna(across, height, depth):
        return (
            side * (0.093 + 0.58 * across + 0.815 * depth + 0.115 * height),
            y + 0.097 + height,
            0.003 - 0.815 * across + 0.58 * depth - 0.155 * height,
        )

    section = (
        (0.13, 0.000, 0.42),
        (0.33, 0.001, 0.60),
        (0.49, 0.005, 0.90),
        (0.64, 0.004, 0.80),
        (0.73, 0.003, 0.69),
        (0.82, 0.008, 1.05),
        (0.94, 0.007, 1.10),
        (1.00, 0.002, 0.92),
        (0.91, -0.005, 0.77),
        (0.58, -0.011, 0.68),
    )
    previous = []
    for radius, depth, light in section:
        ring = []
        for i in range(25):
            angle = side * 2 * pi * i / 25
            u, v = cos(angle), sin(angle)
            across = 0.018 * radius * u * (1 + 0.28 * v)
            height = 0.033 * radius * v
            lobe = max(0, -v) ** 5
            root = max(0, -u) ** 3
            ridge = depth * (1 - 0.6 * lobe) + 0.003 * lobe - 0.005 * root
            ring.append(pinna(across, height, ridge))
        if previous:
            for i in range(25):
                h.face(skin, previous[i - 1], ring[i - 1], ring[i], previous[i])
        else:
            h.face(skin, *ring)
        for p in ring:
            index = h.lookup[p, skin]
            r, g, b, a = h.colors[index]
            h.colors[index] = r * light, g * light**1.34, b * light**1.22, a
        previous = ring
    h.face(skin, *reversed(previous))


def ear_folds(h, side, y, skin):
    def ridge(points, widths):
        h.thread(
            skin,
            [(side * x, y + height, z) for x, height, z in points],
            widths,
            5,
        )

    ridge(
        [
            (0.093, 0.081, 0.000),
            (0.098, 0.087, 0.001),
            (0.103, 0.097, -0.001),
            (0.105, 0.105, -0.002),
            (0.105, 0.110, -0.005),
            (0.103, 0.116, -0.007),
            (0.100, 0.120, -0.006),
        ],
        [0.0008, 0.0024, 0.0032, 0.0030, 0.0026, 0.0018, 0.0006],
    )
    ridge(
        [
            (0.104, 0.104, -0.003),
            (0.102, 0.106, 0.001),
            (0.099, 0.108, 0.005),
            (0.095, 0.109, 0.010),
        ],
        [0.0014, 0.0023, 0.0021, 0.0004],
    )


def orbit(h, point, s, kind):
    """Lower lid margin and tapered, unequal crow's feet at the outer canthus."""
    if kind == "alden":
        for i in range(3):
            v = 0.118 - i * 0.004
            path = [
                point(
                    s * (0.044 + 0.021 * t),
                    v + (0.004 - 0.006 * i) * t * t - 0.001 * sin(pi * t),
                    0.00038,
                )
                for t in (0.0, 0.22, 0.54, 0.77, 1.0)
            ]
            h.thread("824334", path, [0.00006, 0.00026, 0.00032, 0.00021, 0.00004], 4)
    if kind == "rook":
        # Layered cooled rock, with a burnished edge and deep vitreous core.
        for i in range(3):
            u = 0.021 + i * 0.014
            v = 0.139 + i * 0.002
            plates = [
                (u, v),
                (u + 0.019, v + 0.004),
                (u + 0.024, v + 0.024),
                (u + 0.014, v + 0.016),
                (u + 0.004, v + 0.021),
            ]
            ridge = point(s * (u + 0.013), v + 0.009, 0.0051)
            for j, (x, y) in enumerate(plates):
                x2, y2 = plates[j - 1]
                h.face(
                    ["4a3342", "372538", "603d40", "4d3f52", "674550"][j],
                    point(s * x, y, -0.0017),
                    point(s * x2, y2, -0.0017),
                    ridge,
                )
        for i in range(3):
            u = 0.055 + i * 0.006
            v = 0.092 + 0.008 * i
            h.thread(
                "603748",
                [
                    point(s * (u - 0.005), v - 0.013, 0.0002),
                    point(s * u, v, 0.003),
                    point(s * (u + 0.007), v + 0.011, 0.0004),
                ],
                [0.0007, 0.0034, 0.0006],
                5,
            )
        for i in range(7):
            u = 0.024 + i * 0.0065
            h.ball(
                "ff4c08",
                *point(s * u, 0.101 + 0.0018 * sin(i * 2.56), 0.001),
                0.00086,
                0.00065,
                0.00068,
                5
            )
    if kind == "fenn":
        # Softly overlapping cheek scales, grading into a row of sensory pores.
        for row in range(4):
            for i in range(6 - row):
                u = 0.043 + i * 0.0054 + 0.0028 * (row % 2) + row * 0.002
                v = 0.106 - row * 0.005 + 0.002 * sin(i * 0.77)
                h.face(
                    ["2f8f9b", "268999", "4298a9", "53b8bd"][(i + row) % 4],
                    point(s * (u - 0.0032), v, 0.00035),
                    point(s * u, v + 0.0028, 0.001),
                    point(s * (u + 0.003), v, 0.0019),
                    point(s * u, v - 0.004, 0.0012),
                )
        for i in range(6):
            u = 0.025 + i * 0.006
            h.ball(
                "96f8db",
                *point(s * u, 0.104 - 0.0015 * sin(i * 1.32), 0.0016),
                0.00086,
                0.00081,
                0.00054,
                5
            )


def fin(h, s, y):
    """A curved web with scalloped edges and finer veins between the rays."""
    k = h.k

    def web(t, f):
        root = V((s * (0.071 + 0.009 * t), y + 0.071 + 0.04 * t, 0.022))
        tip = V(
            (
                s * (0.141 + 0.046 * sin(pi * t) + 0.035 * t),
                y + 0.065 + 0.148 * t,
                -0.077 + 0.061 * t,
            )
        )
        r = f * (1 - 0.11 * (sin(5 * pi * t) ** 2) * f**3)
        p = root.lerp(tip, r)
        p.y += 0.016 * sin(pi * r)
        p.z += 0.023 * sin(pi * r) + 0.005 * sin(5 * pi * t) * r
        return p

    last = None
    for j in range(26):
        t = j / 25
        row = [web(t, i / 7) for i in range(8)]
        if j:
            for i in range(7):
                start = len(h.vertices)
                h.face(k.trim, last[i], last[i + 1], row[i + 1], row[i])
                for vertex in range(start, len(h.vertices)):
                    r, g, b, a = h.colors[vertex]
                    f = abs((h.vertices[vertex] + h.pivot).x)
                    stripe = 0.76 + 0.2 * sin(91 * f) + 0.14 * cos(j * 0.8)
                    h.colors[vertex] = (
                        r * (0.56 + 2.3 * f),
                        g * stripe,
                        b * (0.68 + f),
                        a,
                    )
        last = row
        if j % 5 == 0:
            h.thread(
                k.dark,
                row,
                [0.006, 0.006, 0.0054, 0.0047, 0.003, 0.0022, 0.0012, 0.00019],
                6,
            )
            h.thread(
                "ed8962",
                [p + V((0, 0.0007, 0.002)) for p in row],
                [0.001, 0.0012, 0.0014, 0.0015, 0.0011, 0.0008, 0.0005, 0.00015],
                5,
            )
        elif j % 5 == 2:
            h.thread(
                "4dc2bd",
                [
                    web(t - 0.04 * (1 - f), f) + V((0, 0, 0.001))
                    for f in (0.43, 0.58, 0.74, 0.88, 0.98)
                ],
                [0.00015, 0.00046, 0.00058, 0.0003, 0.00005],
                4,
            )
    # Layer swept hair locks over the temporal join and under the head jewel.
    for i in range(8):
        f = i / 7
        h.sweep(
            [k.hair, k.main, k.strand, k.hair][i % 4],
            [
                (s * (0.04 + 0.031 * f), y + 0.165 - 0.036 * f, 0.081 - 0.023 * f),
                (s * (0.074 + 0.016 * f), y + 0.196 - 0.041 * f, 0.063 - 0.024 * f),
                (s * (0.087 + 0.011 * f), y + 0.212 - 0.046 * f, -0.019),
                (s * (0.101 + 0.007 * f), y + 0.209 - 0.061 * f, -0.097),
                (s * 0.127, y + 0.192 - 0.079 * f, -0.162),
            ],
            [0.003, 0.012, 0.013, 0.009, 0.0002],
            6,
            2,
        )


def diadem(h):
    """Ribbed lamellae follow the vault, joining the crest over both temples."""
    k = h.k
    y = k.head
    for j in range(-4, 5):
        u = j / 4
        rows = []
        for i in range(11):
            f = i / 10
            angle = f * 1.36
            # The first row lies just below the surface of the hair.
            p = V(
                (
                    u * (0.064 + 0.034 * f) + 0.013 * f * f,
                    y + 0.155 + 0.119 * sin(angle) - 0.017 * abs(u),
                    (0.105 - 0.031 * u * u) * cos(angle) + 0.007 * sin(pi * f),
                )
            )
            w = 0.001 + 0.01 * sin(pi * f) ** 0.71
            row = [p + V((w * t, 0, 0.004 * (1 - abs(t)))) for t in (-1, 0, 1)]
            if i:
                for side in (0, 1):
                    h.face(
                        [k.trim, k.main, k.hair][(j + side) % 3],
                        rows[-1][side],
                        rows[-1][side + 1],
                        row[side + 1],
                        row[side],
                    )
            rows.append(row)
        h.thread(
            k.strand,
            [r[1] for r in rows],
            [0.0002 + 0.0016 * sin(pi * i / 10) for i in range(11)],
            4,
        )
    for side in (-1, 1):
        h.thread(
            "efbb66",
            [
                (side * x, y + v, z)
                for x, v, z in [
                    (0, 0.16, 0.108),
                    (0.028, 0.163, 0.102),
                    (0.055, 0.164, 0.086),
                    (0.079, 0.157, 0.062),
                    (0.085, 0.15, 0.034),
                ]
            ],
            [0.003, 0.0024, 0.002, 0.0016, 0.001],
            5,
        )


def basalt(h, first, low, high):
    """Iron-rich red undercuts and ridges on naturally fractured crown spires."""
    for i in range(first, len(h.vertices)):
        x, back, z = h.vertices[i] + h.pivot
        t = (z - low) / (high - low)
        fracture = 0.42 * cos(317 * x + 133 * z) * sin(264 * back + 83 * z)
        r, g, b, a = h.colors[i]
        h.colors[i] = (
            r * (0.49 + 1.12 * t + fracture),
            g * (0.63 + 0.54 * t + 0.44 * fracture),
            b * (0.77 + 0.53 * t + 0.59 * fracture),
            a,
        )

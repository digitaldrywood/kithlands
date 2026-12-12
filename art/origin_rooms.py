"""Homeland interior furnishings. Local +Z faces into the room.

Each bay fits within the perimeter strip outside Go's navigable rectangle.
The movable symbol is built around its actual pivot for animation in Godot.
"""

from math import cos, pi, sin, tau

from origin_habitats import shell, sides, tube
from origin_masons import (
    arched,
    bloom,
    bronze,
    front,
    gold,
    ice,
    medallion,
    night,
    right,
    vine,
)
from origin_trades import bell, birch, feather, flax, plum, red, wax
from region import (
    V,
    bake,
    bark,
    blade,
    box,
    face,
    gem,
    leaf,
    oak,
    oval,
    pick,
    radial,
    shaft,
    slate,
    steel,
    u,
    up,
)

# Upholstery, frame, edging and lamp.
dyes = {
    "alden": ("344d7a", "814a2f", "d89c58", "ffe5a4"),
    "rook": ("752d24", "27212a", "ce6849", "ff9826"),
    "mira": ("32715f", "735442", "f1cc97", "e1ff90"),
    "brin": ("134876", "293347", "bd8747", "79e9ff"),
    "kest": ("963526", "523b2c", "cc9951", "ffd677"),
    "fenn": ("247780", "2f4a53", "ebccb1", "74ffff"),
    "vara": ("533566", "3d3857", "cee5e6", "e0aeff"),
    "oren": ("415e30", "574339", "cbba65", "b8ef6e"),
    "sol": ("8a3e30", "553931", "e3bc6a", "ffdd78"),
}


def taper(q, h, c):
    shaft(q, q + up * h, 0.053, birch, 6)
    gem(q + up * (h + 0.053), 0.041, 0.107, c, 5)


def cots(key):
    c, base, trim, glow = dyes[key]
    if key in ["oren", "kest", "fenn"]:
        # Curved slings with individual lashings to a driftwood frame.
        for s in sides:
            p = right * 1.009 * s
            box(p + up * 0.086, (0.168, 0.176, 0.881), base)
            shaft(p, p + up * 1.291, 0.093, base, 7, 0.065)
            for j in range(5):
                shaft(
                    p + up * 1.166,
                    right * 0.819 * s + up * 0.744 + front * (j - 2) * 0.183,
                    0.021,
                    trim,
                    4,
                )
            gem(p + up * 1.372, 0.095, 0.154, glow)
        for i in range(16):

            def sling(j):
                return V(((j - 8) * 0.104, 0.344 + 0.412 * ((j - 8) / 8) ** 2, 0))

            a, b = sling(i), sling(i + 1)
            face(
                trim if i % 5 == 0 else c,
                a - front * 0.363,
                b - front * 0.363,
                b + front * 0.363,
                a + front * 0.363,
            )
            for side in sides:
                shaft(
                    a + front * 0.369 * side, b + front * 0.369 * side, 0.045, base, 5
                )
        oval((-0.524, 0.592, 0), 0.231, 0.11, 0.288, birch)
        if key == "fenn":
            shell(V((0, 0.589, -0.447)), 0.88, 0.24)
        elif key == "oren":
            for i in range(9):
                blade(
                    V((0, 0.247, -0.386)),
                    up * u(0.664, 1.351) + right * u(-0.921, 0.921),
                    right * 0.188,
                    pick(leaf),
                )
        else:
            for s in sides:
                feather(
                    V((1.006 * s, 1.243, 0)), up * 0.537 - right * 0.176 * s, 0.126, red
                )
    else:
        box((0, 0.217, 0), (2.178, 0.398, 0.888), base)
        box((0, 0.464, 0), (2.126, 0.186, 0.871), birch)
        oval((-0.822, 0.586, 0), 0.271, 0.119, 0.382, "ede4cd")
        for i in range(14):
            x = -0.529 + i * 0.116
            color = c if i % 6 else trim
            box((x, 0.589, 0), (0.117, 0.071, 0.909), color)
            box((x, 0.432, 0.451), (0.117, 0.328, 0.047), color)
        for s in sides:
            for j in sides:
                p = V((s * 1.079, 0.08, j * 0.435))
                shaft(p, p + up * 0.742, 0.063, trim, 6)
                gem(p + up * 0.784, 0.087, 0.117, glow)
        if key in ["mira", "vara", "alden"]:
            for s in sides:
                x = s * 1.108
                shaft((x, 0, -0.327), (x, 2.077, -0.327), 0.069, base)
                for i in range(4):
                    box(
                        (x - s * (0.045 + 0.079 * i), 1.413, -0.419 + i * 0.046),
                        (0.089, 1.281 - 0.196 * i, 0.087),
                        trim if i == 0 else c,
                    )
                if key == "mira":
                    vine((x, 2.038, -0.166), 1.186, ["ecc380", "ec9391"])
            box((0, 2.087, -0.137), (2.424, 0.106, 0.717), base)
            for j in range(8):
                gem(((j - 3.5) * 0.289, 1.987, 0.187), 0.141, 0.175, trim, 4)
        else:
            for s in sides:
                box((s * 1.059, 0.502, 0), (0.131, 0.915, 0.801), base)
                box((s * 1.059, 0.985, 0), (0.198, 0.084, 0.899), trim)
            if key == "rook":
                for i in range(9):
                    box(((i - 4) * 0.188, 0.218, 0.456), (0.107, 0.059, 0.017), glow)
    bake(key + "Cot")


def nacre(p, r):
    # The display specimens are much smaller than the shell over the bed.
    # Fold a single fluted strip, reserving the sculpted ribs for the canopy.
    old_mid = old_top = p
    for j in range(13):
        a = 0.312 + (pi - 0.624) * j / 12
        ray = (right * cos(a) + up * sin(a)) * r
        fold = front * r * (0.16 if j % 2 else 0.04)
        inner = p + ray * 0.56 + fold + front * r * 0.12
        outer = p + ray + fold
        if j:
            face("d88b81", p, old_mid, inner)
            face("ebb4a2" if j % 2 else "ffe4ca", old_mid, old_top, outer, inner)
        old_mid, old_top = inner, outer
    gem(p, r * 0.168, r * 0.142, "91d7d7", 5)


def ware(key, p, i):
    c, base, trim, glow = dyes[key]
    if key == "alden":
        oval(p + up * 0.124, 0.187, 0.122, 0.124, "d08538" if i % 3 else "bb743c")
        for j in [-1, 0, 1]:
            box(p + V((j * 0.077, 0.229, 0.013)), (0.027, 0.013, 0.146), flax, 0.327)
    elif key == "brin":
        bell(p + up * 0.293, 0.147)
        shaft(p + up * 0.071, p + up * 0.169, 0.087, base)
    elif key == "rook":
        shaft(p, p + up * 0.297, 0.158, pick(slate), 7, 0.133)
        for h in [0.071, 0.238]:
            shaft(p + up * h, p + up * (h + 0.029), 0.166, trim, 7)
        gem(p + up * 0.316, 0.129, 0.091, glow)
    elif key == "mira":
        shaft(p, p + up * 0.172, 0.097, pick(oak), 7, 0.132)
        for j in range(6):
            blade(
                p + up * 0.132,
                radial(j * 2.4) * 0.198 + up * u(0.147, 0.304),
                radial(j * 2.4 + pi / 2) * 0.072,
                pick(leaf),
            )
        bloom(p + up * 0.352, 0.12, pick(["ffa58e", "9ec8ee", "fdf1d6"]))
    elif key == "kest":
        shaft(p, p + up * 0.173, 0.11, base, 7, 0.128)
        for j in range(3):
            feather(
                p + up * 0.127,
                V(((j - 1) * 0.155, 0.323, j * 0.025)),
                0.059,
                [trim, c, birch][j],
            )
    elif key == "fenn":
        nacre(p + up * 0.063, 0.181)
        oval(p + up * 0.071 + front * 0.086, 0.071, 0.082, 0.07, glow)
    elif key == "vara":
        shaft(p, p + up * 0.377, 0.078, base)
        shaft(
            p + up * 0.062,
            p + up * 0.328,
            0.144,
            [plum, "7f68ac", "809bbb", ice[1]][i % 4],
            10,
        )
        for h in [0.094, 0.224]:
            shaft(p + up * h, p + up * (h + 0.017), 0.151, trim, 10)
    elif key == "oren":
        shaft(p, p + up * 0.261, 0.101, pick(oak), 9, 0.171)
        for j in range(5):
            y = 0.033 + 0.046 * j
            shaft(
                p + up * y,
                p + up * (y + 0.035),
                0.116 + 0.011 * j,
                trim if j % 2 else c,
                9,
            )
        tube(
            [
                p + right * 0.151 + up * 0.226,
                p + up * 0.419,
                p - right * 0.151 + up * 0.226,
            ],
            0.017,
            base,
            n=4,
        )
    else:
        shaft(p, p + up * 0.066, 0.166, bronze, 9, 0.198)
        for j in range(3):
            taper(p + up * 0.063 + radial(j * tau / 3) * 0.087, 0.224 + j * 0.051, glow)


def counter(key):
    _c, base, trim, glow = dyes[key]
    if key in ["rook", "brin", "sol"]:
        for j in range(3):
            for i in range(5):
                box(
                    ((i - 2) * 0.459, 0.13 + 0.264 * j, 0),
                    (0.447, 0.256, 0.729),
                    pick(slate)
                    if key != "sol"
                    else pick(["ac9576", "d1bc94", "8b7862"]),
                )
    else:
        for s in sides:
            box((s * 0.914, 0.412, 0), (0.128, 0.814, 0.722), base)
        for i in range(10):
            box(((i - 4.5) * 0.215, 0.382, 0.347), (0.209, 0.751, 0.091), pick(oak))
    box((0, 0.821, 0), (2.331, 0.144, 0.873), base)
    box((0, 0.777, 0.437), (2.34, 0.051, 0.046), trim)
    for i in range(4):
        ware(key, V(((i - 1.5) * 0.479, 0.893, 0.165)), i)
    # A tall bay on one end and a brass bracket for the working sign.
    for s in sides:
        x = 0.446 + s * 0.678
        shaft((x, 0.877, -0.322), (x, 2.413, -0.322), 0.057, base, 7)
        gem((x, 2.47, -0.322), 0.081, 0.151, glow)
    for j in range(2):
        box((0.446, 1.359 + 0.529 * j, -0.175), (1.426, 0.081, 0.493), base)
        for i in range(3):
            ware(key, V((0.44 + (i - 1) * 0.423, 1.404 + 0.529 * j, -0.136)), i + j)
    box((0, 2.436, -0.254), (2.306, 0.096, 0.334), base)
    box((-0.714, 2.247, -0.292), (0.078, 0.392, 0.091), trim)
    shaft((-0.714, 2.048, -0.30), (-0.714, 2.048, 0.047), 0.052, trim)
    bake(key + "Counter")


def weaving(key, index):
    c, base, trim, glow = dyes[key]
    # Different weaving and paving methods instead of one tinted square rug.
    if key in ["brin", "rook", "vara"]:
        for i in range(-3, 4):
            for j in range(-3, 4):
                x, z = i * 0.628, j * 0.628
                if key != "brin" and abs(i) + abs(j) > 4:
                    continue
                box((x, 0.023, z), (0.606, 0.008, 0.608), c if (i + j) % 2 else base)
                if key == "vara":
                    box(
                        (x, 0.029, z),
                        (0.278, 0.005, 0.074),
                        trim,
                        pi * 0.25 * (1 if i % 2 else -1),
                    )
                elif key == "brin":
                    gem((x + 0.242, 0.028, z + 0.241), 0.04, 0.005, trim)
                elif i == 0 or j == 0:
                    box((x, 0.029, z), (0.418, 0.004, 0.041), glow, 0.74)
    elif key in ["fenn", "sol", "mira"]:
        n = 18 if key == "fenn" else 12 if key == "sol" else 8
        shaft((0, 0.022, 0), (0, 0.026, 0), 2.06, base, 2 * n)
        for i in range(n):
            a = i * tau / n
            for s in sides:
                p = up * 0.029
                face(
                    trim if s < 0 else c,
                    p + radial(a) * 0.381,
                    p + radial(a + s * pi / n) * 1.165,
                    p + radial(a) * 1.955,
                )
                box(
                    p + radial(a + s * pi / (n * 2)) * 1.89,
                    (0.187, 0.004, 0.136),
                    glow,
                    a,
                )
        shaft((0, 0.027, 0), (0, 0.033, 0), 0.339, trim, n)
    else:
        for i in range(-3, 4):
            if key == "alden" and abs(i) > 1:
                continue
            if key == "kest" and abs(i) == 2:
                continue
            x = i * 0.668
            z = 0.626 if key == "alden" else 0.0
            length = 5.473 if key == "alden" else 3.83 - 0.22 * abs(i)
            box((x, 0.022, z), (0.658, 0.008, length), c if i % 2 else base)
            for j in range(-4, 5):
                box(
                    (x, 0.029, z + j * 0.325),
                    (0.403, 0.005, 0.097),
                    trim,
                    (-1) ** (i + index) * 0.453,
                )
    bake(key + "Inlay")


def assembly(key):
    """Flank the dais with two culturally specific suites of working tools."""
    c, base, trim, glow = dyes[key]
    for s in sides:
        x = s * 2.483
        if key in ["alden", "brin", "vara"]:
            # Family records, miners' tallies and sealed ice labels.
            for side in sides:
                box((x + 1.208 * side, 1.333, -3.279), (0.139, 2.675, 0.623), base)
            for i in range(5):
                y = 0.261 + i * 0.588
                box((x, y, -3.279), (2.51, 0.085, 0.621), base)
                if i == 4:
                    continue
                for j in range(8):
                    a = x + (j - 3.5) * 0.284
                    if key == "alden":
                        tube(
                            [
                                (a - 0.067, y + 0.51, -3.138),
                                (a - 0.067, y + 0.174, -3.09),
                                (a, y + 0.118, -3.07),
                                (a + 0.067, y + 0.174, -3.09),
                                (a + 0.067, y + 0.51, -3.138),
                            ],
                            0.033,
                            flax,
                            n=4,
                        )
                        gem((a, y + 0.164, -3.04), 0.061, 0.089, red)
                    elif key == "brin":
                        box((a, y + 0.251, -3.234), (0.237, 0.401, 0.381), pick(slate))
                        box((a, y + 0.329, -3.037), (0.19, 0.033, 0.019), trim)
                        gem((a, y + 0.189, -3.035), 0.047, 0.069, glow, 4)
                    else:
                        h = u(0.29, 0.49)
                        box(
                            (a, y + 0.044 + h * 0.5, -3.241),
                            (0.254, h, 0.437),
                            pick(ice),
                        )
                        box((a, y + 0.213, -3.019), (0.226, 0.063, 0.032), c, 0, 0.32)
        elif key in ["rook", "sol"]:
            # Tidal bells and a bank of cinder jars on stepped masonry.
            for j in sides:
                a = x + 1.146 * j
                shaft((a, 0.037, -3.181), (a, 2.671, -3.181), 0.183, base, 8, 0.132)
                for h in [0.228, 2.443]:
                    shaft((a, h, -3.181), (a, h + 0.162, -3.181), 0.216, trim, 8)
            box((x, 2.662, -3.181), (2.627, 0.256, 0.551), trim)
            for j in [-1, 0, 1]:
                a = x + 0.617 * j
                shaft((a, 2.604, -3.17), (a, 2.151, -3.17), 0.038, gold)
                if key == "sol":
                    bell(
                        V((a, 2.218 + abs(j) * 0.139, -3.17)), 0.473 if not j else 0.268
                    )
                else:
                    shaft((a, 2.25, -3.17), (a, 1.394, -3.17), 0.192, steel, 7, 0.285)
                    for h in [1.498, 1.77, 2.144]:
                        shaft((a, h, -3.17), (a, h + 0.062, -3.17), 0.273, glow)
                box((a, 0.384, -3.16), (0.61, 0.752, 0.872), base)
                ware(key, V((a, 0.761, -3.14)), j)
        elif key == "kest":
            # Rookery boxes with straw, open arches and newly laid clutches.
            for i in range(2):
                for j in range(3):
                    a = x + 0.789 * (j - 1)
                    y = 0.183 + i * 1.198
                    box((a, y + 0.494, -3.209), (0.748, 1.058, 0.498), pick(oak))
                    arched((a, y + 0.164, -2.942), 0.287, 0.481, night, trim)
                    box((a, y + 0.084, -2.999), (0.76, 0.114, 0.676), base)
                    for k in range(5):
                        shaft(
                            (a - 0.267, y + 0.156 + k * 0.023, -2.847),
                            (a + 0.267, y + 0.152 + k * 0.025, -2.902),
                            0.024,
                            flax,
                            4,
                        )
                    if (i + j + s) % 3 == 1:
                        oval((a, y + 0.301, -2.839), 0.12, 0.142, 0.108, birch)
                    else:
                        feather(
                            V((a, y + 0.178, -2.842)),
                            V((s * 0.196, 0.361, 0)),
                            0.087,
                            red,
                        )
        else:
            # Living walls, fed by rain or a cistern of seawater.
            box((x, 0.357, -3.189), (2.481, 0.71, 0.884), base)
            box((x, 0.718, -3.189), (2.36, 0.084, 0.828), glow)
            for i in range(5):
                q = V((x + (i - 2) * 0.459, 0.742, -3.247))
                if key == "fenn":
                    nacre(q, 0.477)
                    for j in range(6):
                        blade(
                            q - front * 0.137,
                            up * u(0.785, 1.886) + right * u(-0.278, 0.278),
                            radial(j * 2.4) * 0.105,
                            pick(["538475", "4776a5", "b8687c"]),
                        )
                else:
                    disp = right * u(-0.316, 0.316)
                    tube(
                        [q, q + up * 0.873 + disp, q + up * 1.73],
                        0.082,
                        pick(bark),
                        0.036,
                    )
                    for j in range(11):
                        p = q + disp * 0.45 + up * u(0.366, 1.811)
                        blade(
                            p,
                            radial(j * 2.4) * 0.322 + up * 0.237,
                            radial(j * 2.4 + pi / 2) * 0.145,
                            pick(leaf),
                        )
                        if j % 4 == 0:
                            bloom(p + front * 0.294, 0.13, glow)
    # Perimeter benches with rolled maps, local goods and candles. The
    # central dance floor remains free of visible obstacles and raised steps.
    for s in sides:
        x = 3.656 * s
        if key in ["kest", "alden", "sol"]:
            for z in [-1.626, 0, 1.626]:
                box((x, 0.259, z), (0.592, 0.496, 0.173), base)
            box((x, 0.509, 0), (0.818, 0.133, 3.882), base)
            for z in [-1.338, 0, 1.338]:
                box((x, 0.65, z), (0.717, 0.191, 1.194), c)
                box((x + s * 0.342, 1.026, z), (0.111, 0.866, 1.259), base)
                box((x + s * 0.339, 1.426, z), (0.158, 0.092, 1.257), trim)
        elif key in ["mira", "oren", "fenn"]:
            for i in range(4):
                p = V((x, 0.01, (i - 1.5) * 1.123))
                shaft(p, p + up * 0.626, 0.319, base, 8, 0.402)
                shaft(p + up * 0.591, p + up * 0.683, 0.421, trim, 8)
                for j in range(9):
                    blade(
                        p + up * 0.686,
                        radial(j * 2.4) * 0.358 + up * u(0.266, 0.86),
                        radial(j * 2.4 + pi / 2) * 0.142,
                        pick(leaf),
                    )
                ware(key, p + up * 0.708, i)
        else:
            box((x, 0.414, 0), (0.72, 0.828, 3.612), base)
            box((x, 0.833, 0), (0.826, 0.139, 3.721), trim)
            for i in range(6):
                ware(key, V((x, 0.904, (i - 2.5) * 0.604)), i)
        # Stand for kinetic centerpiece, one at each front corner.
        q = V((s * 2.546, 0.028, 3.13))
        shaft(q, q + up * 0.211, 0.462, base, 8)
        shaft(q + up * 0.211, q + up * 1.013, 0.261, base, 9, 0.192)
        shaft(q + up * 1.013, q + up * 1.142, 0.396, trim, 9)
        if s == 1:
            for i in range(6):
                taper(q + up * 1.143 + radial(i * 2.4) * 0.215, u(0.211, 0.66), glow)
        else:
            shaft(
                q + up * 1.115 + front * 0.169,
                q + up * 2.154 + front * 0.169,
                0.082,
                base,
            )
            shaft(
                q + up * 2.111 + front * 0.169,
                q + up * 2.111 - front * 0.176,
                0.09,
                trim,
            )
    bake(key + "Assembly")


def kinetic(key):
    c, base, trim, glow = dyes[key]
    p = V((0, 0, 0))
    if key in ["alden", "brin"]:
        medallion(p, 0.387, trim, 8)
        for i in range(12):
            a = tau * i / 12
            box((0.406 * cos(a), 0.406 * sin(a), 0), (0.157, 0.127, 0.177), base, 0, a)
    elif key == "vara":
        shaft(p - up * 0.35, p + up * 0.35, 0.077, base)
        for h in [-0.326, 0.281]:
            shaft(p + up * h, p + up * (h + 0.069), 0.283, trim, 10)
        for i in range(12):
            a = -0.263 + i * 0.045
            shaft(p + up * a, p + up * (a + 0.046), 0.219, c if i % 4 else glow, 10)
        shaft((0.046, -0.276, 0.226), (0.147, 0.266, 0.184), 0.021, trim)
    elif key == "kest":
        for s in sides:
            feather(p, V((s * 0.317, -0.48, 0)), 0.112, red if s == 1 else trim)
        for i in range(4):
            gem((0, -0.114 * i, 0), 0.053, 0.067, glow)
    elif key == "sol":
        bell(p, 0.447)
        shaft(p, p - up * 0.57, 0.033, base)
        gem(p - up * 0.577, 0.084, 0.092, trim)
    elif key == "rook":
        shaft(p - up * 0.273, p + up * 0.029, 0.277, steel, 9, 0.311)
        shaft(p, p + up * 0.07, 0.319, glow, 9)
        for j in range(8):
            q = radial(j * 2.4) * 0.18
            shaft(
                q,
                q + up * u(0.14, 0.479) + right * 0.068,
                0.104,
                pick([wax, red, glow]),
                5,
                0.006,
            )
    elif key == "mira":
        for j in range(8):
            a = j * tau / 8
            v = right * cos(a) + up * sin(a)
            blade(p, v * 0.473, front.cross(v) * 0.184, c if j % 2 else glow)
        gem(p + front * 0.014, 0.132, 0.125, trim)
    elif key == "oren":
        for j in range(6):
            q = radial(j * tau / 6) * 0.269
            shaft(q, q - up * (0.238 + 0.048 * j), 0.044, pick(oak), 5)
            shaft(p, q, 0.033, trim, 5)
            gem(q - up * (0.242 + 0.048 * j), 0.062, 0.086, glow)
    else:
        for i in range(4):
            a = radial(i * pi / 2) * 0.194
            nacre(a, 0.201)
            shaft(p, a, 0.026, trim, 5)
        oval((0, 0.137, 0), 0.144, 0.137, 0.144, glow)
    bake(key + "Motion")


def build():
    for index, key in enumerate(dyes):
        cots(key)
        counter(key)
        assembly(key)
        weaving(key, index)
        kinetic(key)

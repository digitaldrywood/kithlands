"""Shop houses facing +Z. Interiors keep a six by five metre path clear.

Blender -b --factory-startup --python-exit-code 1 -P art/artisan.py
"""

import sys
from math import cos, pi, sin
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from region import (
    V,
    bake,
    box,
    brass,
    export,
    face,
    gem,
    oak,
    oval,
    pick,
    radial,
    reset,
    shaft,
    slate,
    steel,
    u,
    up,
    warm,
)

reset()
dark, wall, pale, red, blue, gold = (
    "423028",
    "c69e74",
    "f1dfb5",
    "ad5031",
    "2f716c",
    "dfb76f",
)
sides = [-1, 1]


def pot(point, k, color, lid=False):
    base = V(point)
    for h, height, r, end in [
        (0, 0.17, 0.104, 0.183),
        (0.17, 0.10, 0.183, 0.088),
        (0.27, 0.053, 0.088, 0.088),
    ]:
        shaft(
            base + up * h * k, base + up * (h + height) * k, k * r, color, 10, k * end
        )
    shaft(
        base + up * 0.32 * k, base + up * 0.356 * k, 0.113 * k, gold if lid else pale, 9
    )
    if lid:
        gem(base + up * 0.366 * k, 0.051 * k, 0.064 * k, gold)
    else:
        shaft(base + up * 0.353 * k, base + up * 0.36 * k, 0.085 * k, dark, 9)


def beam(a, b, r=0.041, c=dark):
    shaft(a, b, r, c, 6)


def facade():
    box((0, -0.52, 0), (8.42, 1.02, 7.7), dark)
    for i in range(19):
        box((0, -0.044, -3.594 + i * 0.399), (8.31, 0.114, 0.393), pick(oak))
    for i in range(6):
        box((0, -0.034, 3.96 + i * 0.252), (2.21, 0.103, 0.246), pick(oak))
    for i in range(2):
        box((0, 0.012, -2.11 + i * 4.22), (4.85, 0.018, 0.068), gold)
    # Foundation feet read against both steep banks and tidal water.
    for side in sides:
        for x, z in (
            [(4.27 * side, a) for a in [-3.75, -1.25, 1.25, 3.75]]
            + [(a, 3.905 * side) for a in [-2.145, 2.145]]
            + [(1.079 * side, 5.185)]
        ):
            shaft((x, -2.55, z), (x, 0.117, z), 0.168, "694730", 10)
            for y in [-0.228, 0.034]:
                shaft((x, y, z), (x, y + 0.059, z), 0.183, steel, 10)
            shaft((x, 0.116, z), (x, 0.129, z), 0.14, "b48356", 10)
    bake("Planks")
    for s, side in [(-1, "Left"), (1, "Right")]:
        x = 4.16 * s
        box((x, 1.59, 0), (0.156, 3.18, 7.594), wall)
        for i in range(6):
            box((x, 1.604, -3.69 + i * 1.476), (0.258, 3.206, 0.147), dark)
        for h in [0.288, 1.09, 2.756, 3.12]:
            box((x, h, 0), (0.324, 0.113, 7.615), pick(oak))
        for z in [-2.96, -1.48, 0, 1.48, 2.96]:
            box((x, 1.788, z), (0.188, 1.16, 0.946), dark)
            for t in sides:
                box((x, 1.788, z + 0.209 * t), (0.236, 0.976, 0.343), warm)
                box(
                    (x + s * 0.159, 1.788, z + 0.55 * t),
                    (0.07, 1.196, 0.192),
                    pick(oak),
                )
            box((x, 1.74, z), (0.27, 0.079, 1.002), dark)
        bake(side)
    z = -3.772
    box((0, 1.56, z), (8.478, 3.12, 0.185), wall)
    for j in range(7):
        box((-4.08 + j * 1.36, 1.56, z), (0.139, 3.12, 0.297), dark)
    for h in [0.333, 1.14, 3.056]:
        box((0, h, z), (8.337, 0.128, 0.313), dark)
    for j in range(6):
        x = -3.4 + j * 1.36
        for i in [-1, 0, 1]:
            box((x + 0.237 * i, 2.009, z), (0.156, 1.04, 0.235), warm)
        box((x, 2.009, z), (0.941, 0.081, 0.278), dark)
    bake("Rear")
    for s in sides:
        x = 2.73 * s
        box((x, 1.551, 3.746), (2.875, 3.102, 0.209), wall)
        for z in [3.641, 3.852]:
            box((x, 1.744, z), (1.812, 1.186, 0.098), dark)
            for i in range(4):
                box((x - 0.602 + i * 0.402, 1.742, z), (0.331, 1.024, 0.126), warm)
        for t in sides:
            box((x + t * 1.372, 1.553, 3.746), (0.197, 3.11, 0.44), dark)
        for h in [0.247, 1.129, 2.44]:
            box((x, h, 3.746), (2.878, 0.139, 0.49), dark)
        beam((s * 1.372, 2.08, 3.779), (s * 0.665, 2.908, 3.779), 0.125)
        beam((s * 1.48, 2.352, 3.74), (s * 1.48, 2.352, 4.315), 0.054)
        gem((s * 1.48, 2.135, 4.231), 0.164, 0.288, warm)
    box((0, 2.974, 3.748), (8.583, 0.458, 0.418), dark)
    bake("Door")


def sign():
    # Silk stripes and a stitched scallop alternating with each culture's dye.
    for i in range(16):
        x = -3.75 + i * 0.5
        c = "fff4ca" if i % 2 else "7d5a46"
        box((x, 2.924, 4.185), (1.079, 0.081, 0.498), c, pi / 2, -0.292)
        box((x, 2.661, 4.695), (0.497, 0.244, 0.06), c)
        gem((x, 2.539, 4.695), 0.239, 0.131, c, 8)
    bake("Silk")


def roof(name, colors, rise, arch):
    # Continuous shallow vault, broken gable or alpine ridge.
    for s in sides:
        old = V((0, 3.16 + rise, 0))
        for j in range(1, 9):
            t = j / 8
            end = V((s * t * 4.67, 3.16 + rise * (1 - t**arch), 0))
            for i in range(12):
                z = -4.2 + 0.7 * i
                a = V((0, 0, z))
                b = V((0, 0, z + 0.7))
                face(pick(colors), old + a, end + a, end + b, old + b)
            for z in [-4.182, 4.182]:
                shift = V((0, 0, z))
                face(wall, old + shift, end + shift, V((0, 3.02, z)))
                beam(old + shift, end + shift, 0.094, dark)
            beam(end + V((0, 0, -4.2)), end + V((0, 0, 4.2)), 0.042, colors[-1])
            old = end
    beam((0, 3.16 + rise, -4.428), (0, 3.16 + rise, 4.428), 0.14, dark)
    for s in sides:
        gem((0, 3.16 + rise, s * 4.375), 0.189, 0.487, brass)
    bake(name)
    return [pick(slate) for _ in range(8)]


facade()
sign()
copper_stones = roof("Copper", ["624238", "885539", "a46741"], 1.61, 1.0)
jade_stones = roof("Jade", ["346760", "3d796f", "498277"], 1.24, 2.3)
ash_stones = roof("Ash", slate, 2.26, 0.77)


flue = V((2.99, 4.46, -0.611))
across = radial(0.94)
front = across.cross(up)
copper = "b2603d"
patina = "458b83"


def collar(stones, trim, radius):
    ring = [radial(i * pi / 4) for i in range(8)]
    lower = [flue + v * (radius + 0.09) - up * 1.09 for v in ring]
    upper = [flue + v * radius for v in ring]
    for i, tint in enumerate(stones):
        face(tint, lower[i - 1], upper[i - 1], upper[i], lower[i])
    shaft(flue - up * 0.144, flue - up * 0.065, radius + 0.073, trim, 8)
    shaft(flue - up * 0.065, flue, radius + 0.046, dark, 8)


def plume(start, end, span, color, edge):
    center = start.lerp(end, 0.46)
    keel = (end - start).cross(span).normalized() * span.length * 0.37
    rim = [start, center + span, end, center - span]
    for i in range(4):
        face(color if i < 2 else edge, rim[i - 1], rim[i], center + keel)
        face(edge if i < 2 else color, rim[i], rim[i - 1], center - keel)


def mill_cowls():
    collar(copper_stones, brass, 0.48)
    for side in sides:
        p = flue + across * (side * 0.25)
        lip = p + up * (0.88 + side * 0.17)
        shaft(p, lip, 0.21, "a24c2c", 10, 0.158)
        for band in [p + up * 0.1, lip - up * 0.064]:
            shaft(band, band + up * 0.06, 0.223, gold, 10)
        shaft(lip, lip + up * 0.015, 0.152, dark, 10)
        for i in range(3):
            pin = lip + radial(i * 2 * pi / 3) * 0.187
            beam(pin, pin + up * 0.16, 0.021, brass)
        hood = lip + up * 0.15
        shaft(hood, hood + up * 0.056, 0.313, patina, 10, 0.287)
        shaft(hood + up * 0.056, hood + up * 0.31, 0.287, copper, 10, 0.047)
        gem(hood + up * 0.319, 0.074, 0.121, gold)


def blast_tower():
    collar(ash_stones, copper, 0.61)
    throat = flue + up * 0.74
    shaft(flue, throat, 0.54, "422f36", 8, 0.362)
    shaft(throat, throat + up * 0.47, 0.35, "f15a18", 8, 0.31)
    for i in range(8):
        spoke = radial(i * pi / 4)
        top = throat + spoke * 0.427
        shaft(flue + spoke * 0.535, top, 0.081, steel, 5, 0.055)
        shaft(top, top + up * 0.81 + spoke * 0.102, 0.127, "2e2631", 5, 0.029)
    for height in [0.658, 1.16]:
        p = flue + up * height
        shaft(p, p + up * 0.092, 0.566, "bd6035", 8)
    shaft(flue + up * 1.24, flue + up * 1.266, 0.364, "ffbf56", 8)


def blossom():
    collar(jade_stones, patina, 0.388)
    cup = flue + up * 0.43
    shaft(flue, cup, 0.29, blue, 9, 0.145)
    shaft(cup, cup + up * 0.22, 0.145, brass, 9, 0.34)
    for i in range(9):
        d = radial(i * 2 * pi / 9)
        span = d.cross(up)
        plume(cup, cup + d * 0.973 + up * 0.506, span * 0.207, "779b5d", blue)
        plume(cup, cup + d * 0.737 + up * 0.958, span * 0.235, "fac2aa", "bb4865")
        plume(cup, cup + d * 0.397 + up * 1.167, span * 0.153, pale, "f48591")
    gem(cup + up * 0.755, 0.322, 0.464, warm, 9)


def organ():
    collar(ash_stones, brass, 0.563)
    for index, height in enumerate([0.89, 1.56, 1.165]):
        p = flue + across * ((index - 1) * 0.345)
        rim = p + up * height
        shaft(p, rim - up * 0.27, 0.137, copper, 8)
        shaft(rim - up * 0.27, rim, 0.137, brass, 8, 0.223)
        shaft(rim, rim + up * 0.051, 0.237, gold, 8)
        shaft(rim + up * 0.051, rim + up * 0.057, 0.192, dark, 8)
        shaft(p + up * 0.26, p + up * 0.38, 0.164, patina, 8)
    beam(flue - across * 0.487 + up * 0.135, flue + across * 0.487 + up * 0.135, 0.102, brass)


def wind_hawk():
    collar(copper_stones, dark, 0.352)
    perch = flue + up * 0.492
    shaft(flue, perch, 0.24, oak[0], 8, 0.116)
    beam(perch - across * 0.53, perch + across * 0.53, 0.088, brass)
    chest = perch + up * 0.332
    oval(chest, 0.253, 0.387, 0.261, "994924")
    head = chest + up * 0.327 + front * 0.109
    oval(head, 0.199, 0.208, 0.196, pale)
    shaft(head + front * 0.132, head + front * 0.399 - up * 0.092, 0.112, gold, 6, 0.023)
    for side in sides:
        wing = across * side
        gem(head + front * 0.098 + wing * 0.147, 0.048, 0.044, steel)
        for i in range(6):
            base = chest + wing * 0.116 + up * (0.184 - 0.054 * i)
            tip = chest + wing * (1.035 - 0.076 * i) + up * (0.792 - 0.17 * i)
            plume(base, tip, up * 0.142, "b77741", "643526")
        plume(chest, chest + wing * 0.856 + up * 0.57, up * 0.146, gold, brass)


def shell_fan():
    collar(jade_stones, "86cbbd", 0.464)
    hinge = flue + up * 0.106
    shaft(flue, hinge + up * 0.211, 0.37, patina, 10, 0.22)
    shaft(hinge + up * 0.192, hinge + up * 0.768, 0.146, "d58b78", 8, 0.106)
    for side in sides:
        prior = None
        for i in range(17):
            angle = (i - 8) * 0.107
            crease = i % 2
            ray = across * sin(angle) + up * cos(angle)
            arc = [
                hinge + ray * length + front * (depth * side)
                for length, depth in [
                    (0.095, 0.066),
                    (0.713, 0.357 - 0.116 * crease),
                    (1.24, 0.409 - 0.093 * crease),
                    (1.46 - 0.116 * crease, 0.466 - 0.128 * crease),
                ]
            ]
            if prior:
                for j, tint in enumerate(["2a666a", "5ca8a6", "f5b99c"]):
                    face(tint, prior[j], arc[j], arc[j + 1], prior[j + 1])
            if not crease:
                beam(arc[1], arc[2], 0.023, pale)
            prior = arc
    oval(hinge + up * 1.053, 0.315, 0.341, 0.317, "fbebd7")


def moon_dial():
    collar(ash_stones, steel, 0.422)
    center = flue + up * 0.948
    shaft(flue, flue + up * 0.398, 0.316, "5a5882", 8, 0.109)
    for i in range(16):
        a = i * pi / 8
        b = a + pi / 8
        ray = across * cos(a) + up * sin(a)
        tip = center + ray * 0.643
        beam(tip, center + (across * cos(b) + up * sin(b)) * 0.643, 0.049, brass)
        if i % 2 == 0:
            plume(tip, center + ray * 0.132, front * 0.078, pale, "6d9af3")
            gem(tip, 0.069, 0.069, gold)
    gem(center, 0.182, 0.238, "8cddff", 8)


def heartwood():
    collar(jade_stones, "795239", 0.396)
    fork = flue + up * 0.482
    shaft(flue, fork, 0.35, oak[1], 8, 0.207)
    for i in range(5):
        d = radial(i * 2 * pi / 5)
        bend = fork + d * 0.526 + up * 0.312
        tip = bend + up * (0.52 + 0.116 * sin(i * 2.4)) - d * 0.074
        shaft(fork, bend, 0.166, "88563c", 6, 0.103)
        shaft(bend, tip, 0.103, oak[3], 6, 0.056)
        plume(bend, tip + d * 0.444, d.cross(up) * 0.179, "95bc5b", "385943")
        plume(bend, tip + up * 0.161, d.cross(up) * 0.157, "cad270", "70934a")
    gem(fork + up * 0.507, 0.366, 0.604, "eb9d37", 8)


def sun_bells():
    collar(copper_stones, brass, 0.446)
    crown = flue + up * 1.12
    shaft(flue, crown, 0.207, "a15037", 8, 0.08)
    for sign in sides:
        end = crown + across * (sign * 0.901)
        beam(crown, end, 0.075, dark)
        beam(crown - up * 0.409, crown + across * (sign * 0.495), 0.042, gold)
        gem(end, 0.11, 0.131, brass)
        cap = crown + across * (sign * 0.579) - up * 0.182
        beam(cap, cap + up * 0.182, 0.037, dark)
        shaft(cap, cap - up * 0.351, 0.109, brass, 10, 0.196)
        shaft(cap - up * 0.351, cap - up * 0.453, 0.196, gold, 10, 0.298)
        gem(cap - up * 0.506, 0.088, 0.109, steel)
    gem(crown + up * 0.174, 0.24, 0.274, warm, 8)


for name, fixture in [
    ("alden", mill_cowls),
    ("rook", blast_tower),
    ("mira", blossom),
    ("brin", organ),
    ("kest", wind_hawk),
    ("fenn", shell_fan),
    ("vara", moon_dial),
    ("oren", heartwood),
    ("sol", sun_bells),
]:
    fixture()
    bake(name + "Vent")


def counter():
    for s in sides:
        box((3.53, 0.355, -0.25 + s * 1.056), (0.827, 0.71, 0.153), dark)
    for i in range(5):
        box((3.137 + i * 0.196, 0.775, -0.25), (0.194, 0.147, 2.63), pick(oak))
    for y in [0.86, 1.38, 1.96]:
        box((3.879, y, -0.25), (0.292, 0.087, 2.64), pick(oak))
    for s in sides:
        box((3.9, 1.447, -0.25 + s * 1.302), (0.147, 1.405, 0.11), dark)


def still():
    counter()
    for j in range(2):
        for i in range(8):
            pot(
                (3.876, 1.434 + j * 0.58, -1.297 + i * 0.313),
                u(0.47, 0.84),
                pick([red, blue, "688d53", "885778"]),
                True,
            )
    p = V((3.424, 0.875, -0.64))
    pot(p, 2.07, "358f97")
    origin = p + V((0, 0.727, 0.354))

    def arc(a):
        return origin + V((0, 0.398 * sin(a), -0.354 * cos(a)))

    for j in range(11):
        a = j * pi / 19
        b = (j + 1) * pi / 19
        beam(arc(a), arc(b), 0.053, brass)
    beam(arc(b), (3.424, 1.431, 0.093), 0.047, brass)
    pot((3.424, 0.874, 0.104), 1.063, "398187")
    pot((3.472, 0.873, 0.668), 0.822, red, True)
    bake("alchemy")


def hearth(forge):
    for i in range(5):
        box((3.584, 0.094 + i * 0.183, -0.261), (0.894, 0.175, 2.345), pick(slate))
    box((3.583, 0.916, -0.246), (1.066, 0.076, 2.458), dark)
    for s in sides:
        box((3.897, 1.543, -0.747 + s * 0.513), (0.337, 1.436, 0.19), pick(oak))
    beam((3.811, 2.148, -1.327), (3.811, 2.148, -0.218), 0.072)
    for i in range(14):
        gem(
            (3.558 + u(-0.209, 0.186), 0.995, u(-1.146, -0.438)),
            u(0.081, 0.152),
            u(0.061, 0.331),
            pick([warm, "bb4124", "ffdc87"]),
            6,
        )
    if forge:
        box((3.553, 1.033, 0.385), (0.443, 0.193, 0.582), steel)
        box((3.553, 1.209, 0.385), (0.336, 0.232, 0.404), steel)
        box((3.553, 1.344, 0.385), (0.495, 0.189, 0.71), "575b67")
        shaft((3.553, 1.333, 0.702), (3.553, 1.394, 0.968), 0.136, steel, 7, 0.016)
        beam((3.576, 1, 0.155), (3.737, 1.127, -0.482), 0.037, brass)
        for i in range(3):
            beam(
                (3.62, 1.072 + i * 0.071, -0.937),
                (3.517, 1.089 + i * 0.071, -0.162),
                0.038,
                "de6025",
            )
        bake("forge")
    else:
        p = V((3.545, 1.157, -0.74))
        shaft(p, p + up * 0.322, 0.271, steel, 14, 0.378)
        shaft(p + up * 0.32, p + up * 0.353, 0.349, "c38736", 14)
        beam(p + up * 0.317, p + V((-0.27, 0.706, 0.218)), 0.026, pick(oak))
        for i in range(5):
            oval(
                (
                    3.338 + 0.125 * (i % 3),
                    1.011 + 0.111 * (i // 3),
                    0.167 + 0.216 * (i % 3),
                ),
                0.154,
                0.073,
                0.147,
                pick(["cca054", "a06435", "e2ac61"]),
            )
        pot((3.798, 0.953, 0.677), 0.937, blue, True)
        bake("cook")


def loom():
    for i in range(11):
        p = V((3.877, 1.437, -1.374 + i * 0.218))
        beam(p, p + up * 0.312, 0.092, pick([blue, red, pale, gold]))
        for h in [0, 0.325]:
            beam(p + up * h, p + up * (h + 0.027), 0.118, dark)
    for s in sides:
        beam(
            (3.311, 0.837, s * 0.511 - 0.497),
            (3.311, 1.92, s * 0.511 - 0.497),
            0.068,
            pick(oak),
        )
    for y in [1.039, 1.879]:
        beam((3.311, y, -1.146), (3.311, y, 0.148), 0.071, pick(oak))
    for i in range(18):
        z = -0.948 + i * 0.054
        beam((3.311, 1.032, z), (3.311, 1.885, z), 0.023, red if i % 3 else gold)
    for i in range(7):
        beam(
            (3.279, 1.037 + i * 0.057, -0.939),
            (3.279, 1.037 + i * 0.057, 0.013),
            0.023,
            blue if i % 3 else gold,
        )
    for i in range(3):
        box(
            (3.481, 0.904 + i * 0.114, 0.582),
            (0.572, 0.106, 0.657),
            [red, gold, blue][i],
            u(-0.04, 0.04),
        )
    bake("varaTrade")


def bows():
    for j in range(5):
        z = -1.23 + j * 0.18
        low = V((3.43, 0.857, z))
        high = low + up * 1.26
        beam(low, high, 0.007, pale)
        old = low
        for i in range(1, 10):
            t = i / 9
            pt = low + V((-0.16 * sin(t * pi), t * 1.26, 0))
            beam(old, pt, 0.023 if i != 5 else 0.044, pick(oak) if i != 5 else blue)
            old = pt
    pot((3.5, 0.856, 0.463), 1.18, red)
    for j in range(8):
        base = V((3.5, 1.043, 0.463))
        tip = base + radial(j * 2.4) * u(0.04, 0.17) + up * u(0.664, 0.97)
        beam(base, tip, 0.012, brass)
        gem(tip, 0.045, 0.111, pale, 4)
    bake("kestTrade")


def basket():
    for j in range(3):
        q = V((3.51, 0.857, -1.08 + j * 0.789))
        shaft(q, q + up * 0.471, 0.194, "8b582d", 14, 0.319)
        for i in range(6):
            a = q + up * i * 0.081
            shaft(a, a + up * 0.041, 0.216 + i * 0.021, pale if i % 2 else gold, 14)
        old = q + V((0, 0.461, -0.29))
        for i in range(1, 10):
            t = i * pi / 9
            top = q + V((0, 0.461 + 0.283 * sin(t), -0.29 * cos(t)))
            beam(old, top, 0.025, gold)
            old = top
    bake("orenTrade")


bows()
basket()
counter()
bake("craft")
still()
hearth(True)
hearth(False)
loom()


def display(name):
    # Hanging samples on the side of each bench, clear of the door and bed.
    box((3.74, 2.35, 0.47), (0.38, 0.116, 1.13), dark)
    for i in range(3):
        p = V((3.615, 2.32, 0.11 + 0.36 * i))
        q = p - up * (0.21 if i != 1 else 0.34)
        beam(p, q, 0.022, brass)
        if name == "brin":
            shaft(q, q - up * 0.32, 0.085, brass, 10, 0.204)
            shaft(q - up * 0.32, q - up * 0.36, 0.211, gold, 10)
            gem(q - up * 0.39, 0.067, 0.098, steel)
        elif name == "rook":
            shaft(q, q - up * 0.42, 0.144, steel, 8, 0.112)
            for h in [0.08, 0.19, 0.29]:
                shaft(q - up * h, q - up * (h + 0.041), 0.154, warm, 8)
            gem(q - up * 0.401, 0.145, 0.173, "ed4319")
        elif name == "alden":
            for j in range(6):
                top = q - up * 0.49 + radial(j * 1.047) * 0.116
                beam(q, top, 0.017, gold)
                for k in range(3):
                    gem(top + up * 0.063 * k, 0.059, 0.102, pale if j % 2 else gold)
        elif name == "sol":
            oval(q - up * 0.28, 0.091, 0.251, 0.14, ["709fbc", "a6bfbc", "c08b67"][i])
            gem(q, 0.137, 0.13, "63847f")
            gem(q - up * 0.398 + V((-0.075, 0, 0)), 0.029, 0.031, dark)
        elif name == "mira":
            for j in range(5):
                end = q + radial(j * 1.257) * 0.147 - up * u(0.23, 0.41)
                beam(q, end, 0.021, "75a14b")
                gem(end, 0.098, 0.159, pick(["497d45", "739f48"]))
                gem(end - up * 0.122, 0.085, 0.106, pick(["c5648d", "b083c6", pale]))
        else:
            for j in range(7):
                gem(q - up * 0.05 * j, 0.048, 0.061, pale)
            gem(q - up * 0.427, 0.154, 0.188, "3db3b9")
            gem(q - up * 0.431 + V((-0.119, 0, 0)), 0.064, 0.081, pale)
    bake(name + "Trade")


for name in ["brin", "rook", "alden", "sol", "mira", "fenn"]:
    display(name)
export("artisan")

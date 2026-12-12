"""Salvaged masonry, fractured flagstones and the buried cistern.
Blender -b --factory-startup --python-exit-code 1 -P art/buried.py
Axes are Godot's. The decorated faces of all walls look along +Z.
"""

import sys
from pathlib import Path
from math import sin, cos, pi, tau

sys.path.insert(0, str(Path(__file__).resolve().parent))
from region import V, bake, box, pick, u, reset, export, shaft, face, up, radial, gem

reset()
bronze = "91613a"
gold = "cf9a50"
umber = "3b241e"
deep = "181a22"
salt = ["576374", "5e6974", "696e79", "566272", "4b5261"]
silt = ["795544", "6b4941", "785446", "805e4d", "70554c"]


def slab(x, z, w, d, color):
    a = w * 0.5 - 0.012
    b = d * 0.5 - 0.012
    c = [u(0.035, 0.108) for _ in range(4)]
    ring = [
        (-a + c[0], -b),
        (-a, -b + c[0]),
        (-a, b - c[1]),
        (-a + c[1], b),
        (a - c[2], b),
        (a, b - c[2]),
        (a, -b + c[3]),
        (a - c[3], -b),
    ]
    top = [V((x + i * 0.96, -0.006, z + j * 0.96)) for i, j in ring]
    sides = [V((x + i, -0.036, z + j)) for i, j in ring]
    face(color, *top)
    for k in range(8):
        face(color, top[k - 1], sides[k - 1], sides[k], top[k])


def pavement(name, stone):
    # Each 2 m bay uses one mortar quad and two courses of chipped tiles.
    face(deep, (-1, -0.038, -1), (-1, -0.038, 1), (1, -0.038, 1), (1, -0.038, -1))
    for j, cut in enumerate([0.18, -0.338]):
        slab((cut - 1) / 2, j - 0.5, 1 + cut, 1, pick(stone))
        slab((cut + 1) / 2, j - 0.5, 1 - cut, 1, pick(stone))
    bake(name + "Setts")
    face(deep, (-1, -0.038, -1), (-1, -0.038, 1), (1, -0.038, 1), (1, -0.038, -1))
    for i in [-1, 1]:
        slab(i * 0.73, 0, 0.54, 2, pick(stone))
        box((i * 0.414, -0.021, 0), (0.074, 0.036, 2), bronze)
        for j in [-0.75, -0.25, 0.25, 0.75]:
            box((i * 0.414, -0.007, j), (0.079, 0.012, 0.079), gold, pi / 4)
    for j in range(3):
        slab(0, (j - 1) * 0.667, 0.75, 0.667, pick(stone))
    bake(name + "Trim")


def course(name, stone, tall):
    # Recess the dark backing so the vertical and horizontal joints cast shade.
    height = 3.82 if tall else 0.515
    box((0, (height - 2.62) * 0.5, 0), (1, height + 2.56, 0.715), deep)
    for i in range(-2, 8 if tall else 1):
        count = 2 if i % 3 == 0 else 1
        for j in range(count):
            box(
                ((j + 0.5) / count - 0.5, i * 0.451 + 0.196, 0),
                (0.982 / count, 0.43, u(0.754, 0.864)),
                pick(stone),
            )
    box((0, -0.087, 0), (1, 0.234, 0.985), stone[2])
    box((0, height - 0.085, 0), (0.992, 0.17, 0.959), pick(stone))
    box((0, height - 0.222, 0), (1, 0.067, 0.916), bronze)
    if not tall:
        box((0, height + 0.009, 0.004), (0.968, 0.019, 0.107), bronze)
        box((0, height + 0.019, 0), (0.158, 0.026, 0.158), gold, pi / 4)
    else:
        for y in [0.477, 3.478]:
            box((0, y, 0), (1, 0.093, 0.929), stone[0])
        box((0, 3.941, 0), (0.99, 0.095, 0.784), stone[1])
    bake(name + ("Wall" if tall else "Coping"))


def niche(name, stone):
    box((0, 1.397, 0.447), (1.613, 1.88, 0.108), deep)
    for i in range(13):
        a = pi * (i + 0.5) / 13
        h = 0.456 if i == 6 else 0.268
        box(
            (0.939 * cos(a), 2.244 + 0.939 * sin(a), 0.543),
            (0.222, h, 0.277),
            pick(stone),
            0,
            a + pi / 2,
        )
        face(
            deep,
            (0, 2.232, 0.483),
            (0.878 * cos(pi * i / 13), 2.234 + 0.878 * sin(pi * i / 13), 0.483),
            (
                0.878 * cos(pi * (i + 1) / 13),
                2.234 + 0.878 * sin(pi * (i + 1) / 13),
                0.483,
            ),
        )
    for i in [-1, 1]:
        x = i * 0.911
        shaft((x, 0.408, 0.526), (x, 2.26, 0.526), 0.141, stone[1], 8)
        for y in [0.494, 2.183]:
            box((x, y, 0.543), (0.385, 0.147, 0.397), bronze)
    box((0, 0.302, 0.563), (2.062, 0.292, 0.458), stone[2])
    gem((0, 3.217, 0.732), 0.157, 0.287, gold)
    if name == "Flood":
        shaft((0, 2.039, 0.538), (0, 2.886, 0.538), 0.036, bronze)
        for y, end, w, v, c in [
            (2.2, 2.081, 0.144, 0.291, gold),
            (2.081, 1.85, 0.291, 0.413, bronze),
            (1.85, 1.441, 0.413, 0.466, bronze),
            (1.441, 1.258, 0.466, 0.614, bronze),
            (1.258, 1.165, 0.614, 0.593, gold),
        ]:
            shaft((0, y, 0.638), (0, end, 0.638), w, c, 12, v)
        gem((0, 1.049, 0.659), 0.149, 0.237, "5ee9ed")
        for y, r in [(1.821, 0.44), (1.525, 0.473)]:
            shaft((0, y, 0.638), (0, y + 0.053, 0.638), r, gold, 12)
    else:
        for s in [-1, 1]:
            p = V((0.072 * s, 0.466, 0.734))
            for i, (x, y) in enumerate(
                [
                    (0.431, 0.816),
                    (0.601, 1.28),
                    (0.49, 1.817),
                    (0.67, 2.279),
                    (0.283, 2.671),
                    (0, 2.875),
                ]
            ):
                q = V((x * s, y, 0.714))
                shaft(
                    p, q, 0.129 - 0.013 * i, pick([umber, bronze]), 7, 0.106 - 0.014 * i
                )
                if i in [2, 3]:
                    shaft(q, q + V((-0.29 * s, 0.278, 0.174)), 0.071, umber, 6, 0.011)
                p = q
        gem((0, 1.63, 0.658), 0.448, 0.914, bronze)
        gem((0, 1.66, 0.86), 0.335, 0.723, "ff972c")
    bake(name + "Niche")


def needle():
    for i in range(8):
        base = radial(tau * i / 8) * 0.37
        dest = base * 1.53 + up * u(0.632, 1.36)
        shaft(base, dest, 0.147, pick(["763925", "8f452b", "c06525"]), 5, 0.11)
        shaft(dest, dest + up * 0.215, 0.11, "ffad48", 5, 0.003)
    bake("Honeycomb")


def ridge():
    for i in range(6):
        p = radial(tau * i / 6) * u(0.23, 0.553)
        h = u(0.58, 1.65)
        w = u(0.416, 0.686)
        ring = []
        for j in range(6):
            ring.append(radial(tau * j / 6) * w * u(0.749, 1.15))
        a = [p + v for v in ring]
        b = [p + v * 0.821 + up * h * u(0.622, 0.953) for v in ring]
        c = p + up * h
        for j in range(6):
            face(pick(["1b2029", "232633", "2c2932"]), a[j - 1], a[j], b[j], b[j - 1])
            face(pick(["35313b", "393540", "393c46"]), c, b[j], b[j - 1])
    bake("Karst")


def trunk():
    # A charred pollard, with branched roots reaching into the resin stream.
    for i in range(7):
        direction = radial(tau * i / 7)
        p = V((0, 1.19, 0))
        for j in range(5):
            q = direction * (0.283 + j * 0.39) + V(
                (u(-0.126, 0.126), 0.576 - 0.128 * j, u(-0.143, 0.143))
            )
            shaft(p, q, 0.235 - j * 0.043, umber, 6, 0.189 - j * 0.042)
            p = q
        p = direction * 0.194
        for j in range(5):
            q = direction * (0.206 + j * j * 0.062) + V(
                (u(-0.172, 0.172), 0.683 + j * 0.659, u(-0.182, 0.182))
            )
            shaft(
                p,
                q,
                0.23 - j * 0.042,
                pick([umber, "4c3029", "291e21"]),
                7,
                0.2 - j * 0.041,
            )
            if j == 3:
                shaft(p, p + direction * 0.827 + up * 0.432, 0.077, umber, 6, 0.013)
            if j == 2:
                gem(q + direction * 0.11, 0.104, 0.26, "ffa73d")
            p = q
    bake("Pollard")


for name, stone in [("Flood", salt), ("Resin", silt)]:
    pavement(
        name,
        (
            stone
            if name == "Flood"
            else ["866657", "806150", "7d5643", "804c42", "745544"]
        ),
    )
    for tall in [True, False]:
        course(
            name,
            (
                stone
                if name == "Flood"
                else ["45444e", "4c4454", "494658", "55444b", "443f4f"]
            ),
            tall,
        )
    niche(name, stone)
needle()
ridge()
trunk()


def sluice():
    # Twin risers and an old handwheel for the flooded side rooms.
    for x in [-0.57, 0.57]:
        shaft((x, 0.107, 0.69), (x, 3.726, 0.69), 0.199, "426462", 10)
        for y in [0.524, 1.303, 2.733, 3.594]:
            shaft((x, y, 0.69), (x, y + 0.108, 0.69), 0.232, bronze, 10)
    shaft((-0.698, 1.73, 0.679), (0.698, 1.73, 0.679), 0.165, "466664", 10)
    shaft((0, 1.73, 0.658), (0, 1.73, 1.06), 0.153, bronze, 8)
    p = V((0, 1.73, 1.019))
    points = [
        p + V((0.577 * cos(i * pi / 8), 0.577 * sin(i * pi / 8), 0)) for i in range(16)
    ]
    for i, q in enumerate(points):
        shaft(points[i - 1], q, 0.056, gold, 6)
        if i % 2 == 0:
            shaft(p, q, 0.037, bronze, 5)
    bake("Stopcock")


sluice()


def lamp_buttress(name, color):
    # Cutaway corners have short bronze crowns to signal the wall thickness.
    stone = "414254"
    box((0, -0.769, 0), (1.044, 2.891, 1.044), stone)
    for y, w, c in [
        (-1.116, 1.077, bronze),
        (-0.231, 1.16, stone),
        (0.166, 1.068, bronze),
        (0.586, 1.174, bronze),
        (0.704, 1.126, stone),
    ]:
        box((0, y, 0), (w, 0.118, w), c)
    for j in range(4):
        d = radial(j * pi * 0.5)
        shaft(d * 0.534 - up * 1.478, d * 0.534 + up * 0.339, 0.081, bronze, 6)
        gem(d * 0.552 + up * 0.323, 0.089, 0.177, color)
    shaft((0, 0.754, 0), (0, 0.894, 0), 0.504, bronze, 8, 0.361)
    gem((0, 0.954, 0), 0.289, 0.222, color, 8)
    bake(name + "Cap")


def buttress():
    for sign in [-1, 1]:
        p = V((sign * 0.144, -0.09, 0.481))
        for i, (x, y) in enumerate(
            [
                (0.143, 0.661),
                (0.258, 1.487),
                (0.067, 2.107),
                (0.269, 2.668),
                (0.482, 3.198),
                (1.392, 3.473),
                (1.84, 3.767),
            ]
        ):
            q = V((sign * x, y, 0.64))
            shaft(p, q, 0.226 - 0.025 * i, "52322a", 8, 0.197 - 0.025 * i)
            if i in [2, 4]:
                shaft(p, p + V((sign * 0.667, 0.698, 0.08)), 0.089, bronze, 6, 0.022)
            if i == 4:
                gem(p + V((-0.082 * sign, 0.047, 0.154)), 0.121, 0.327, "ffb448")
            p = q
    gem((0, 1.671, 0.755), 0.249, 0.788, bronze)
    gem((0, 1.677, 0.861), 0.167, 0.496, "ffc46d")
    bake("Taproot")


lamp_buttress("Flood", "75deeb")
lamp_buttress("Resin", "ffb14d")
buttress()
import lockworks

lockworks.build()
export("buried")

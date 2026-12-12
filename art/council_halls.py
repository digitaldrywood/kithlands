"""Cross thresholds in nine cultures. Blender 4.2 -b --factory-startup -P art/council_halls.py.

Rest space faces +Z. Walkable centres span six by five metres, with a
two-metre opening to the square. Everything tall sits outside that envelope.
Separate wall and roof batches let the renderer lift only near-side masonry.
"""

import sys
from pathlib import Path
from math import tau, pi, sin, cos, atan2

sys.path.insert(0, str(Path(__file__).resolve().parent))
from region import (
    reset,
    export,
    bake,
    box,
    gem,
    shaft,
    face,
    radial,
    up,
    V,
    oak,
    brass,
    umber,
    steel,
    slate,
    warm,
    pick,
    u,
)

# plaster, structure, roof tile, rug, trim, stained glass
styles = {
    "alden": ("c7a36f", "53352b", "804131", "365574", "daaf60", warm),
    "rook": ("46343b", "271f2b", "55333a", "8c3222", "c5672e", "ffaf38"),
    "mira": ("e7d2ba", "6c5045", "4b8168", "9e4560", "efb880", "8bfffc"),
    "brin": ("79747b", "343845", "47516c", "394e7e", "ce9752", "65f7ff"),
    "kest": ("92643e", "372c24", "3d5944", "436d54", "dfb15e", warm),
    "fenn": ("a5c7c4", "16646a", "247c89", "294e68", "eb8d67", "72ffff"),
    "vara": ("b8c7dc", "46526c", "4c537f", "693877", "f1c481", "77faff"),
    "oren": ("937251", "4b3025", "6d792e", "575a35", "cab071", warm),
    "sol": ("d8c7ac", "544356", "384765", "943334", "ecb961", warm),
}


def rib(a, b, r, c):
    shaft(a, b, r, c, 6)


def panel(sign, end):
    z = sign * 3.76
    if end:
        box((0, 1.58, z), (8.38, 3.16, 0.22), fill)
        for i in range(7):
            box(((i - 3) * 1.33, 1.6, z), (0.13, 3.2, 0.32), frame)
        for side in [-1, 1]:
            window(side * 2, z)
    else:
        for side in [-1, 1]:
            box((side * 2.875, 1.6, z), (2.62, 3.2, 0.22), fill)
            for x in [1.56, 4.13]:
                box((side * x, 1.62, z), (0.25, 3.24, 0.42), frame)
                box((side * x, 0.49, z), (0.32, 0.13, 0.48), gold)
            window(side * 2.825, z)
            rib((side * 1.6, 2.23, z), (side * 0.77, 3.1, z), 0.145, frame)
            box((side * 1.77, 2.21, z + 0.28), (0.13, 0.12, 0.48), frame)
            gem((side * 1.77, 2, z + 0.48), 0.142, 0.27, glow)
        box((0, 3, z), (8.6, 0.36, 0.39), frame)
        box((0, 2.77, z), (3.28, 0.095, 0.38), gold)
        gem((0, 3, z + 0.23), 0.207, 0.346, gold)


def window(x, z):
    box((x, 1.78, z), (0.86, 1.37, 0.254), frame)
    for i in [-1, 1]:
        box((x + i * 0.191, 1.84, z), (0.28, 1.09, 0.277), glow)
    for y in [1.14, 1.93, 2.42]:
        box((x, y, z), (1.12, 0.104, 0.377), frame)
    for s in [-1, 1]:
        box((x + s * 0.22, 2.59, z), (0.697, 0.093, 0.35), gold, pitch=-s * 0.59)


def wall(s):
    x = 4.24 * s
    box((x, 1.57, 0), (0.25, 3.14, 7.58), fill)
    for z in [-3.7, -1.25, 1.25, 3.7]:
        box((x, 1.63, z), (0.38, 3.26, 0.21), frame)
    for y in [0.49, 2.97]:
        box((x, y, 0), (0.357, 0.143, 7.6), frame)
    for z in [-2.45, 0, 2.45]:
        box((x, 1.92, z), (0.29, 1.12, 0.96), rug)
        for h in [-0.49, 0.49]:
            box((x, 1.92 + h, z), (0.31, 0.077, 1.02), gold)
        for side in [-1, 1]:
            gem((x + side * 0.16, 1.94, z), 0.171, 0.37, gold, 4)


def carpet():
    box((0, 0.016, 0.53), (2.54, 0.021, 6.86), rug)
    for s in [-1, 1]:
        for x in [1.07, 1.18]:
            box((s * x, 0.03, 0.53), (0.039, 0.006, 6.83), gold)
    for i in range(-2, 4):
        box((0, 0.034, i), (0.69, 0.006, 0.69), gold, pi / 4)
        box((0, 0.039, i), (0.52, 0.006, 0.52), rug, pi / 4)
        for s in [-1, 1]:
            box((s * 0.87, 0.034, i), (0.15, 0.006, 0.15), gold, pi / 4)
    box((0, 0.024, 4.23), (2.92, 0.035, 0.85), frame)
    for s in [-1, 1]:
        box((s * 1.75, 0.21, 4.13), (0.3, 0.39, 1.13), frame)


def roof(id):
    if id in ["alden", "kest", "oren"]:
        rise = {"alden": 2.54, "kest": 3.48, "oren": 1.98}[id]
        for s in [-1, 1]:
            z = s * 3.76
            face(fill, (-4.42, 3.12, z), (4.42, 3.12, z), (0, 3.12 + rise, z))
            for side in [-1, 1]:
                rib((0, 3.12 + rise, z), (side * 4.52, 3.07, z), 0.132, frame)
                rib((0, 3.12, z), (side * 2, 3.01 + rise * 0.54, z), 0.111, frame)
            rib((0, 3, z), (0, 3.23 + rise, z), 0.148, frame)
            gem((0, 3.41 + rise * 0.46, z + 0.04 * s), 0.263, 0.52, glow)
            for i in range(8):
                t = (i + 0.5) / 8
                box(
                    (s * 4.88 * t, 3.19 + rise * (1 - t), 0),
                    (0.81, 0.149, 8.76),
                    tile,
                    pitch=-s * atan2(rise, 4.88),
                )
                box(
                    (s * 4.88 * (t + 0.062), 3.23 + rise * (1 - t - 0.062), 0),
                    (0.087, 0.153, 8.77),
                    frame,
                )
        rib((0, 3.27 + rise, -4.53), (0, 3.27 + rise, 4.53), 0.21, gold)
    elif id in ["brin", "rook", "sol"]:
        for level in range(3):
            size = 9.68 - level * 2.28
            h = 3.24 + level * 0.82
            box((0, h, 0), (size, 0.29, size - 1), tile)
            box((0, h - 0.173, 0), (size - 0.25, 0.085, size - 1.25), gold)
            box((0, h + 0.475, 0), (size - 2.77, 0.72, size - 3.77), frame)
            for s in [-1, 1]:
                for t in [-1, 1]:
                    gem(
                        (s * (size - 0.57) * 0.5, h + 0.17, t * (size - 1.57) * 0.5),
                        0.203,
                        0.595,
                        gold,
                        4,
                    )
        if id == "rook":
            for s in [-1, 1]:
                shaft((s * 1.39, 4.79, 0), (s * 1.39, 6.76, 0), 0.54, frame, 9, 0.397)
                shaft((s * 1.39, 6.59, 0), (s * 1.39, 6.83, 0), 0.477, gold, 9)
        elif id == "sol":
            for i in range(4):
                shaft(
                    (0, 5.64 + i * 0.34, 0),
                    (0, 5.92 + i * 0.34, 0),
                    1.42 - i * 0.33,
                    gold,
                    8,
                    0.81 - i * 0.247,
                )
        else:
            gem((0, 6.06, 0), 0.801, 1.52, glow)
    else:
        # A shell vault with scalloped eaves and copper ribs.
        box((0, 3.24, 0), (8.82, 0.18, 7.91), frame)
        for i in range(20):

            def edge(j, k):
                a = j * tau / 20
                t = k / 6
                r = 5.5 * (1 - t) ** 0.71
                return V(
                    (
                        cos(a) * r,
                        3.16 + sin(t * pi / 2) * 2.34 + (0.34 * (j % 2)) * (1 - t),
                        sin(a) * r * 0.87,
                    )
                )

            for k in range(6):
                face(
                    tile, edge(i, k), edge(i + 1, k), edge(i + 1, k + 1), edge(i, k + 1)
                )
                if i % 2 == 0:
                    rib(edge(i, k), edge(i, k + 1), 0.077, gold)
        gem((0, 5.61, 0), 0.36, 0.94, glow)
        if id == "vara":
            for i in range(7):
                gem(radial(i * tau / 7) * 1.46 + up * 5.28, 0.237, 0.927, gold)
    bake(id + "Roof")


def heraldry(id):
    # The council's craft sign hangs above its seat.
    p = V((0, 2.11, -3.325))
    box((0, 1.66, -3.52), (1.85, 2.96, 0.094), rug)
    for s in [-1, 1]:
        box((s * 0.838, 1.66, -3.45), (0.058, 2.96, 0.054), gold)
    if id in ["alden", "brin", "sol"]:
        n = {"alden": 8, "brin": 6, "sol": 12}[id]
        shaft(p, p + V((0, 0, 0.19)), 0.19, gold, 10)
        for i in range(n):

            def spoke(k):
                a = k * tau / n
                return V((cos(a), sin(a), 0))

            rib(p, p + spoke(i) * 0.683, 0.047, gold)
            rib(p + spoke(i) * 0.67, p + spoke(i + 1) * 0.67, 0.068, frame)
            gem(p + spoke(i) * 0.715, 0.083, 0.145, glow)
        if id == "sol":
            for i in range(-2, 3):
                x = 0.246 * i
                rib((x, 1.58, -3.39), (x, 0.86 + 0.11 * abs(i), -3.39), 0.017, gold)
                shaft(
                    (x, 0.87 + 0.11 * abs(i), -3.39),
                    (x, 0.65 + 0.11 * abs(i), -3.39),
                    0.056,
                    gold,
                    7,
                    0.111,
                )
    elif id in ["rook", "fenn", "vara"]:
        for i in range(-2, 3):
            tint = glow if i == 0 else gold
            gem(
                p + V((i * 0.284, -0.15 * abs(i), 0)),
                0.144,
                0.89 - 0.176 * abs(i),
                tint,
            )
        for s in [-1, 1]:
            rib(p + V((0, -1.26, 0)), p + V((s * 0.735, -0.446, 0)), 0.048, gold)
    else:
        for s in [-1, 1]:
            for i in range(5):
                tip = V((s * (0.73 - 0.055 * i), 0.636 - 0.244 * i, 0))
                base = V((0, 0.017 - 0.151 * i, 0))
                face(
                    gold,
                    p + base,
                    p + tip,
                    p + tip + V((0, 0.146, 0)),
                    p + base + V((0, 0.116, 0)),
                )
        gem(p, 0.128, 0.872, glow)
    for i in [-1, 1]:
        x = i * 0.938
        shaft((x, 0, -3.14), (x, 1.465, -3.14), 0.161, frame, 8, 0.104)
        shaft((x, 1.399, -3.14), (x, 1.55, -3.14), 0.108, gold, 8, 0.221)
        gem((x, 1.688, -3.14), 0.133, 0.26, glow)


def furnishings():
    # Recessed reference shelves and a worktop outside the nav rectangle.
    for s in [-1, 1]:
        x = s * 2.66
        for y in [0.36, 1.09, 1.82, 2.55]:
            box((x, y, -3.32), (2.27, 0.093, 0.619), pick(oak))
        for edge in [-1, 1]:
            box((x + edge * 1.06, 1.32, -3.32), (0.114, 2.6, 0.61), umber)
        for j in range(3):
            for i in range(7):
                h = u(0.28, 0.56)
                pos = x + s * (i * 0.176 - 0.26)
                box(
                    (pos, 0.418 + j * 0.73 + h * 0.5, -3.286),
                    (0.153, h, 0.352),
                    pick(["405468", "a9703f", "684034", "455343", "9f4c36"]),
                )
                box(
                    (pos, 0.412 + j * 0.73 + h * 0.74, -3.1),
                    (0.15, 0.042, 0.022),
                    brass,
                )
            shaft(
                (x - s * 0.721, 0.412 + j * 0.73, -3.295),
                (x - s * 0.721, 0.712 + j * 0.73, -3.295),
                0.168,
                pick(slate),
                7,
                0.092,
            )
        box((s * 3.74, 0.799, 0), (0.734, 0.127, 3.82), pick(oak))
        for end in [-1, 1]:
            box((s * 3.743, 0.39, end * 1.62), (0.592, 0.809, 0.18), umber)
            for i in range(3):
                pos = V((s * 3.707 + u(-0.13, 0.13), 0.862, end * (1.25 + 0.182 * i)))
                tip = pos + up * u(0.22, 0.58)
                shaft(pos, tip, 0.059, "edcf9b")
                gem(tip + up * 0.073, 0.049, 0.12, warm)
    bake("Shelves")


reset()
box((0, -0.506, 0), (8.71, 1, 7.77), umber)
for i in range(22):
    box((0, -0.062, i * 0.35 - 3.683), (8.61, 0.136, 0.337), pick(oak))
bake("Floor")
furnishings()
for id, (fill, frame, tile, rug, gold, glow) in styles.items():
    carpet()
    bake(id + "Carpet")
    panel(1, False)
    bake(id + "Door")
    panel(-1, True)
    heraldry(id)
    bake(id + "Rear")
    for s, label in [(-1, "Left"), (1, "Right")]:
        wall(s)
        bake(id + label)
    roof(id)
export("council_halls")

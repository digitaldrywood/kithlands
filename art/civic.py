"""Working clothes for the council, the Vale and runners on the causeways.
Blender -b --factory-startup --python-exit-code 1 -P art/civic.py

Torso and sleeve meshes inherit the field rig's landmarks. Carry pieces
pivot at the left grip. Each cultural head sits above its own neckline.
"""

import sys
from itertools import pairwise
from math import cos, pi, sin, tau
from pathlib import Path

import bpy

sys.path.insert(0, str(Path(__file__).resolve().parent))
from civic_drapes import shoulder_cloth
from forge_heroes import OUT, Part, brass, gold, hide, parts, rng, russet
from streetwear import additional_pieces, tablet

canvas = "ebd5a3"
ink = "292532"
wine = "832d36"
pine = "285245"
copper = "bd7743"
sage = "8c9c6b"
dye = {
    "Miner": ("49322a", "b48750", "91432a"),
    "Trader": ("1b4653", "cf9d51", "842f39"),
    "Weaver": ("702f46", "d4ab69", "254649"),
    "Hermit": ("44533d", "b88548", "523443"),
    "Courier": ("803920", "b7a47d", "29374b"),
    "Warden": ("293e63", "97b6ad", "63303f"),
}


def box(o, p, size, c):
    x, y, z = p
    w, h, d = size
    ring = [
        (x + t * w, y - h, z + v * d) for t, v in [(-1, -1), (-1, 1), (1, 1), (1, -1)]
    ]
    top = [(a, b + 2 * h, k) for a, b, k in ring]
    o.face(c, *reversed(ring))
    o.face(c, *top)
    for j in range(4):
        o.face(c, ring[j - 1], ring[j], top[j], top[j - 1])


def rucksack(o):
    # A pinched leather sack, with creases running from the tied mouth
    # into the softer belly. Thread and rivets have their own silhouettes
    # so the fittings read under the flat midday light on the quay.
    dark, welt, oak = "35201d", "b97743", "73432e"

    def grain(p, a, j):
        x, y, z = p
        fold = 1 + 0.042 * cos(7 * a + j * 0.26) + 0.018 * sin(13 * a - j * 0.8)
        return (
            x * fold,
            y + 0.011 * cos(3 * a + j * 0.72),
            -0.24 + (z + 0.24) * fold,
        )

    o.loft(
        [dark, oak, hide, hide, oak, hide, dark],
        [
            (0, y, -0.24, w, d)
            for y, w, d in [
                (0.935, 0.105, 0.068),
                (0.95, 0.163, 0.104),
                (0.984, 0.188, 0.118),
                (1.083, 0.199, 0.126),
                (1.185, 0.19, 0.119),
                (1.291, 0.183, 0.099),
                (1.35, 0.149, 0.081),
                (1.38, 0.101, 0.064),
            ]
        ],
        24,
        grain,
    )
    o.trim(dark, 0, 0.981, -0.24, 0.19, 0.122, 0.008, 28)

    # Dipped flap with a raised turned edge, topstitched facing and wax seal.
    rows = []
    for y, w, depth, sag in [
        (1.371, 0.149, 0.233, 0.018),
        (1.344, 0.181, 0.333, 0.011),
        (1.289, 0.183, 0.365, 0.018),
        (1.238, 0.173, 0.381, 0.055),
        (1.225, 0.16, 0.383, 0.061),
    ]:
        row = []
        for i in range(-8, 9):
            t = i / 8
            row.append(
                (
                    w * t,
                    y - sag * (1 - t * t),
                    -depth + 0.071 * t * t + 0.005 * cos(8 * t),
                )
            )
        if rows:
            for j in range(16):
                o.face(
                    welt if len(rows) == 4 else russet,
                    rows[-1][j],
                    row[j],
                    row[j + 1],
                    rows[-1][j + 1],
                )
        rows.append(row)
    o.thread(
        dark,
        [r[0] for r in rows[:-1]] + rows[-1] + [r[-1] for r in rows[-2::-1]],
        0.006,
        5,
    )
    o.ball(brass, 0, 1.228, -0.384, 0.042, 0.045, 0.01, 10)
    o.ball(wine, 0, 1.228, -0.395, 0.031, 0.033, 0.007, 10)
    o.thread(
        canvas,
        [(-0.021, 1.235, -0.402), (0.0, 1.218, -0.403), (0.021, 1.235, -0.402)],
        0.004,
        4,
    )

    # Outboard map cases have a folded lip and a tongue on the outward side.
    for s in [-1, 1]:
        x = s * 0.186
        o.loft(
            [dark, oak, hide, dark, russet, welt],
            [
                (x, h, -0.246, w, d)
                for h, w, d in [
                    (0.986, 0.026, 0.046),
                    (1.003, 0.058, 0.072),
                    (1.122, 0.06, 0.072),
                    (1.154, 0.053, 0.068),
                    (1.16, 0.066, 0.08),
                    (1.21, 0.062, 0.077),
                    (1.226, 0.044, 0.062),
                ]
            ],
            12,
        )
        o.thread(
            dark,
            [(x, 1.225, -0.246), (s * 0.25, 1.201, -0.246), (s * 0.251, 1.113, -0.246)],
            0.016,
            6,
        )
        o.ball(brass, s * 0.267, 1.136, -0.246, 0.008, 0.011, 0.012, 6)
        o.trim(welt, x, 1.014, -0.246, 0.058, 0.074, 0.005, 14)

    # Rear pocket, narrower at the bottom and tucked behind the pair of belts.
    o.loft(
        [dark, oak, hide, russet, oak],
        [
            (0, h, -0.349, w, d)
            for h, w, d in [
                (0.961, 0.088, 0.011),
                (0.984, 0.129, 0.043),
                (1.069, 0.143, 0.052),
                (1.112, 0.139, 0.047),
                (1.12, 0.14, 0.056),
                (1.153, 0.118, 0.04),
            ]
        ],
        16,
    )
    for s in [-1, 1]:
        o.thread(
            canvas, [(s * 0.059, 1.092, -0.402), (-s * 0.054, 1.015, -0.401)], 0.005, 4
        )
        for h in [1.017, 1.09]:
            o.ball(brass, s * 0.055, h, -0.401, 0.009, 0.009, 0.006, 6)

    bedroll(o)
    for s in [-1, 1]:
        # Broad sling over the bedroll, with a peened brass frame and tongue.
        path = [
            (1.003, -0.374),
            (1.118, -0.386),
            (1.236, -0.364),
            (1.322, -0.35),
            (1.395, -0.341),
            (1.466, -0.312),
            (1.501, -0.253),
            (1.49, -0.193),
            (1.458, -0.149),
            (1.477, -0.062),
            (1.491, 0.052),
            (1.292, 0.159),
            (1.091, 0.158),
        ]
        x = s * 0.107
        for (y, z), (h, d) in pairwise(path):
            o.face(
                dark,
                (x - 0.019, y, z),
                (x + 0.019, y, z),
                (x + 0.019, h, d),
                (x - 0.019, h, d),
            )
        for offset in [-0.018, 0.018]:
            o.thread(oak, [(x + offset, y, z) for y, z in path], 0.004, 4)
        o.thread(
            brass,
            [
                (x + a, 1.186 + b, -0.383 + b * 0.18)
                for a, b in [
                    (-0.028, -0.028),
                    (0.028, -0.028),
                    (0.028, 0.028),
                    (-0.028, 0.028),
                    (-0.028, -0.028),
                ]
            ],
            0.006,
            5,
        )
        o.thread(brass, [(x, 1.215, -0.381), (x, 1.184, -0.389)], 0.005, 5)
        o.ball(brass, x, 1.042, -0.385, 0.01, 0.011, 0.006, 6)


def bedroll(o):
    # Model the canvas end grain as a true winding on each end. Compressed
    # under both bindings, the rolled fabric flares at its exposed edges.
    stations = [
        (-0.271, 0.068),
        (-0.264, 0.079),
        (-0.245, 0.087),
        (-0.221, 0.084),
        (-0.14, 0.09),
        (-0.107, 0.078),
        (-0.068, 0.087),
        (0, 0.094),
    ]
    stations += [(-x, r) for x, r in reversed(stations[:-1])]

    def roll(x, r, a):
        fold = r * (1 + 0.043 * cos(6 * a + x * 4) + 0.023 * sin(a * 3 - x * 12))
        return x, 1.411 + cos(a) * fold - 0.019 * x, -0.241 + sin(a) * fold

    rows = []
    for x, r in stations:
        row = [roll(x, r, tau * i / 16) for i in range(16)]
        if rows:
            for i in range(16):
                c = (
                    "ab8858"
                    if abs(x) in (0.245, 0.221)
                    else "c9af7e"
                    if i % 5
                    else "dfc99c"
                )
                o.face(c, rows[-1][i - 1], rows[-1][i], row[i], row[i - 1])
        rows.append(row)
    for s, row in [(-1, rows[0]), (1, rows[-1])]:
        o.face("a88761", *row)
        spiral = []
        for j in range(32):
            a = j * tau / 12
            spiral.append(roll(s * 0.274, 0.006 + 0.002 * j, a))
        o.thread("d6bc85", spiral, 0.006, 5)


def courier_sleeve(o):
    # Bound sleeve cap with a pleated edge and a small guild rondel.
    def shape(p, a, j):
        x, y, z = p
        return (
            x + 0.005 * cos(6 * a) * sin(a),
            y + 0.013 * cos(3 * a) - 0.019 * sin(a),
            z + 0.005 * cos(6 * a) * cos(a),
        )

    o.loft(
        [ink, copper, hide, russet, "764127"],
        [
            (x, y, 0, r, r)
            for x, y, r in [
                (0.013, -0.132, 0.102),
                (0.013, -0.122, 0.109),
                (0.013, -0.108, 0.108),
                (0.011, -0.065, 0.111),
                (0.002, -0.005, 0.108),
                (-0.039, 0.043, 0.065),
            ]
        ],
        18,
        shape,
    )
    o.ball(ink, 0.124, -0.081, 0, 0.013, 0.042, 0.041, 9)
    o.ball(brass, 0.135, -0.081, 0, 0.009, 0.034, 0.034, 9)
    o.ball(wine, 0.142, -0.081, 0, 0.006, 0.025, 0.025, 8)
    o.thread(
        canvas,
        [(0.149, -0.076, -0.016), (0.15, -0.091, 0), (0.149, -0.076, 0.016)],
        0.0035,
        4,
    )
    # Follow the same bias cut and puff as the cuff, even at the
    # elbow, where a horizontal circle would float off the sleeve.
    for j, (x, y, z, w) in [
        (1, (0.041, -0.296, -0.015, 0.077)),
        (3, (0.033, -0.238, -0.01, 0.073)),
    ]:
        seam = []
        for i in range(23):
            a = tau * i / 22
            radius = w + 0.001 + 0.005 * cos(9 * a + 0.17 * j)
            h = y + 0.008 * cos(a * 3 - 0.3 * j) - 0.012 * sin(a)
            seam.append((x + radius * sin(a), h, z + radius * cos(a)))
        o.thread(copper, seam, 0.005, 4)


def woven_hem(o, rows, sash, trim):
    state = rng.getstate()
    for i in (1, 11):
        o.thread(sash, [row[i] for row in rows], 0.008, 5)
    hem = rows[-1]

    def edge(i, rise):
        x, y, z = hem[i]
        return x, y + rise, z + 0.007 - rise * 0.16

    for rise in (0.012, 0.082):
        o.thread(sash, [edge(i, rise) for i in range(13)], 0.009, 5)
    for i in range(1, 11, 2):
        o.face(
            sash,
            edge(i, 0.047),
            edge(i + 1, 0.084),
            edge(i + 2, 0.047),
            edge(i + 1, 0.010),
        )
        x, y, z = edge(i + 1, 0.047)
        o.ball(trim, x, y, z, 0.012, 0.014, 0.007, 6)
    rng.setstate(state)


def coat(role, trainer="", palette=None):
    outer, trim, sash = palette or dye[role]
    o = Part((trainer or role) + "Jacket", (0, 0, 0))
    artisan = role in ("Weaver", "Miner")
    length = {
        "Courier": 0.799,
        "Miner": 0.731,
        "Weaver": 0.499,
        "Hermit": 0.366,
        "Trader": 0.649,
        "Warden": 0.61,
    }[role]

    if trainer == "Pella":
        length = 0.665

    def folds(p, a, j):
        x, y, z = p
        r = max(0, 1 - j / 5)
        f = 1 + r * (0.051 * cos(a * 10 + 0.41 * j) + 0.023 * sin(6 * a - 0.35 * j))
        f += 0.011 * sin(5 * a + 2 * j) if j < 8 else 0
        if trainer == "Pella":
            y += r * (0.078 * sin(a) - 0.033 * cos(5 * a))
        return (
            x * f,
            y + r * (0.018 * cos(7 * a) - 0.051 * (1 - cos(a)) + 0.017 * sin(a * 3)),
            z * f,
        )

    o.loft(
        [sash, trim, outer, outer, outer, outer, outer, outer, canvas],
        [
            (
                0,
                length,
                0,
                0.275 if role == "Courier" else 0.304,
                0.212 if role == "Courier" else 0.232,
            ),
            (
                0,
                length + 0.029,
                0,
                0.274 if role == "Courier" else 0.303,
                0.212 if role == "Courier" else 0.232,
            ),
            (
                0,
                length + 0.042,
                0,
                0.272 if role == "Courier" else 0.301,
                0.211 if role == "Courier" else 0.23,
            ),
            (0, 0.89, 0, 0.232, 0.172),
            (0, 1.014, 0, 0.206, 0.158),
            (0, 1.116, 0, 0.179, 0.154),
            (0, 1.296, 0, 0.222, 0.173),
            (0, 1.43, 0, 0.253, 0.144),
            (0, 1.493, 0, 0.185, 0.105),
            (0, 1.538, 0, 0.08, 0.078),
        ],
        32,
        folds,
    )
    if artisan:
        apron = hide if role == "Miner" else canvas
        woven = role == "Weaver" and not trainer
        rows = []
        last = []
        for j, (y, z, w) in enumerate(
            [
                (1.305, 0.194, 0.128),
                (1.15, 0.193, 0.159),
                (0.952, 0.209, 0.189),
                (0.787, 0.247, 0.191),
                (0.673 if trainer else 0.594, 0.279, 0.219),
            ]
        ):
            row = [
                (
                    i * w / 6,
                    y + 0.014 * sin(i * 1.4),
                    z - 0.038 * (i / 6) ** 2 + 0.009 * sin(i * 3),
                )
                for i in range(-6, 7)
            ]
            if woven:
                row = [
                    (x, h, depth + (0.004 + j * 0.003) * cos(i * pi * 0.67))
                    for i, (x, h, depth) in enumerate(row)
                ]
                rows.append(row)
            if j:
                for i in range(12):
                    cloth = "ad855c" if woven else apron
                    if trainer == "varaInstructor":
                        cloth = ("365274", "659098", "769ca6", "83a6a6", "7194a3", "8caaab")[min(i, 11-i)]
                    o.face(cloth, last[i], last[i + 1], row[i + 1], row[i])
                if trainer == "varaInstructor":
                    for i in (1, 11):
                        o.thread("c59b63", [last[i], row[i]], 0.006, 5)
                    if j == 4:
                        o.thread("30455e", row, 0.012, 5)
                        o.thread("c59b63", [(x, y + .026, z - .004) for x, y, z in row], .006, 5)
            last = row
        if woven:
            woven_hem(o, rows, sash, trim)
        for s in (-1, 1):
            o.thread(
                trim,
                [
                    (s * 0.117, 1.29, 0.173),
                    (s * 0.14, 1.375, 0.139),
                    (s * 0.127, 1.49, -0.055),
                ],
                0.012,
            )
            o.ball(brass, s * 0.113, 1.282, 0.173, 0.013, 0.014, 0.012, 6)
        box(o, (0, 0.879, 0.239), (0.137, 0.081, 0.024), sash)
        for i in range(-2, 3):
            o.thread(
                trim, [(i * 0.05, 0.826, 0.267), (i * 0.05, 0.93, 0.268)], 0.003, 4
            )
            o.thread(
                ink,
                [
                    (i * 0.05 + 0.006, 0.938, 0.233),
                    (i * 0.05 + 0.009, 0.984 + 0.04 * cos(i), 0.246),
                ],
                0.008,
                5,
            )
    elif role == "Hermit":
        for i in range(21):
            a = tau * i / 21
            o.thread(
                pine if i % 2 else sage,
                [
                    (sin(a) * 0.154, 1.49, cos(a) * 0.15),
                    (sin(a) * 0.249, 1.442, cos(a) * 0.196),
                    (sin(a) * 0.282, 1.273 + 0.05 * sin(i * 5), cos(a) * 0.224),
                ],
                [0.032, 0.048, 0.001],
                6,
            )
    else:
        for j in range(6):
            y = 1.086 + j * 0.045
            o.thread(trim, [(-0.051, y, 0.176), (0.043, y + 0.018, 0.176)], 0.005, 5)
            o.ball(gold, 0.045, y + 0.018, 0.179, 0.009, 0.009, 0.008, 7)
        if role == "Courier" and not trainer:
            rucksack(o)
    o.loft(
        [hide, sash, hide],
        [(0, y, 0, 0.212, 0.194) for y in [1.012, 1.025, 1.067, 1.079]],
        22,
    )
    box(o, (0, 1.047, 0.197), (0.05, 0.037, 0.009), gold)
    box(o, (0, 1.047, 0.207), (0.031, 0.019, 0.006), sash)
    if role == "Trader":
        for s in [-1, 1]:
            x = 0.194 * s
            o.ball(hide, x, 0.94, 0.122, 0.087, 0.108, 0.084, 10)
            o.trim(gold, x, 1.012, 0.122, 0.071, 0.071)
            o.thread(
                trim, [(x, 1.026, 0.159), (x + 0.04 * s, 0.924, 0.22)], [0.003, 0.013]
            )
    return o


def guild_trainers():
    styles = {
        "rook": ("Miner", "372b3b", "fa9146", "992618"),
        "brin": ("Miner", "254661", "f1c977", "186467"),
        "mira": ("Courier", "283f34", "efd585", "a55749"),
        "oren": ("Courier", "533045", "c4d679", "845035"),
        "kest": ("Weaver", "724422", "efaa54", "99362f"),
        "vara": ("Weaver", "374675", "d8ecf4", "599799"),
        "fenn": ("Courier", "1a4758", "7ce1bf", "644269"),
        "sol": ("Courier", "633d37", "ffbd69", "a33722"),
    }
    for origin, (cut, cloth, braid, accent) in styles.items():
        name = origin + "Instructor"
        jacket = coat(cut, name, (cloth, braid, accent))
        tool = Part(name + "Work", (0, 0, 0))
        tool.thread(hide, [(0, -.14, 0), (0, .145, 0)], .023, 9)
        for y in (-.135, .104):
            tool.trim(brass, 0, y, 0, .023, .023, .007, 9)
        if cut == "Miner":
            steel = "565462" if origin == "rook" else "8291a5"
            box(tool, (0, .158, 0), (.052, .048, .064), steel)
            for side in [-1, 1]:
                if origin == "rook" or side < 0:
                    box(tool, (0, .158, side * .093), (.059, .056, .028), brass)
                    box(tool, (0, .158, side * .124), (.055, .053, .011), steel)
                else:
                    tool.thread(steel, [(0, .158, .06), (0, .14, .146), (0, .087, .224)], [.049, .03, .004], 8)
            for i in range(3):
                y = 1.02 + .097 * i
                box(jacket, (0, y, -.192), (.163 - .018 * i, .048, .035), steel)
                for side in (-1, 1):
                    jacket.ball(braid, side * (.134 - .018 * i), y, -.226, .012, .012, .007, 6)
        elif cut == "Weaver":
            for y in (-.086, .106):
                tool.thread(brass, [(0, y, 0), (0, y + .012, 0)], .065, 12)
            tool.thread(accent, [(0, .024, 0), (0, .105, 0)], .05, 12)
            for y in (.033, .065, .088):
                tool.trim(braid, 0, y, 0, .05, .05, .004, 12)
            for i, color in enumerate([cloth, braid, accent]):
                x = (i - 1) * .112
                low, high = .842 + i * .052, 1.361 + .047 * (i % 2)
                jacket.thread(color, [(x, low, -.214), (x, high, -.202)], .059, 10)
                jacket.thread(hide, [(x, high, -.202), (x, high + .036, -.202)], .019)
            for y in (1.02, 1.225):
                jacket.thread(hide, [(-.19, y, -.157), (-.145, y, -.266), (.145, y, -.266), (.19, y, -.157)], .019)
        elif origin in ("mira", "oren"):
            flower = "de6742" if origin == "mira" else "b5c9f2"
            for i in range(7):
                a = i * tau / 7
                tip = (.085 * sin(a), .185 + .061 * cos(i * 4), .085 * cos(a))
                tool.thread(sage, [(0, .03, 0), (tip[0], .128, tip[2]), tip], [.011, .023, .005])
                tool.ball(flower, *tip, .026, .037, .026, 7)
            jacket.loft([hide, copper, hide, copper, hide], [(0, y, -.22, r, r * .68) for y, r in [(.91, .102), (.945, .116), (1.024, .133), (1.047, .14), (1.214, .164), (1.244, .17)]], 16)
            for i in range(13):
                a = i * tau / 13
                tip = (.202 * sin(a), 1.34 + .12 * cos(i * 5), -.24 + .119 * cos(a))
                jacket.thread(pine if i % 2 else sage, [(0, 1.187, -.226), (tip[0] * .72, 1.29, tip[2]), tip], [.012, .041, .003])
                if i % 3 == 0:
                    jacket.ball(flower, *tip, .035, .046, .035, 7)
        else:
            net = "97c6be" if origin == "fenn" else "d7ab74"
            for i in range(12):
                a = i * tau / 12
                edge = (.133 * cos(a), .161, .133 * sin(a))
                end = (.133 * cos(a + tau / 12), .161, .133 * sin(a + tau / 12))
                tool.thread(brass, [edge, end], .009)
                tool.thread(net, [edge, (.079 * cos(a), .082, .079 * sin(a)), (0, .024, 0)], .004, 4)
                x, y = .132 * cos(a), 1.16 + .132 * sin(a)
                jacket.ball(accent if i % 3 else braid, x, y, -.215, .04, .04, .039, 8)
                jacket.thread(net, [(x, y, -.214), (x * .74, .935, -.233), (0, .876, -.245)], .006, 4)
        for side in (-1, 1):
            jacket.thread(hide, [(side * .118, 1.476, -.084), (side * .102, 1.265, -.195), (side * .109, 1.008, -.19)], .016)


def trainers():
    pip = coat("Miner", "Pip", (pine, "e1a652", "982f25"))
    for side in (-1, 1):
        pip.thread(
            hide,
            [(side * 0.16, 1.44, -0.084), (-side * 0.136, 0.978, -0.156)],
            0.024,
        )
    for i in range(3):
        y = 1.057 + i * 0.111
        pip.thread(
            ("95492f", "bc6837", "cb8952")[i],
            [(-0.19, y, -0.198), (0, y + 0.011, -0.224), (0.19, y, -0.198)],
            0.066,
            9,
        )
        for side in (-1, 1):
            pip.thread(
                ink,
                [(side * 0.095, y, -0.217), (side * 0.134, y, -0.212)],
                0.072,
                9,
            )
    for side in (-1, 1):
        pip.thread(
            hide,
            [(side * 0.05, 1.216, 0.202), (side * 0.008, 1.158, 0.205)],
            0.011,
        )
        pip.ball(gold, side * 0.055, 1.222, 0.20, 0.016, 0.016, 0.008, 6)
    hammer = Part("PipWork", (0, 0, 0))
    hammer.thread(russet, [(0, -0.114, 0), (0, 0.186, 0)], [0.03, 0.022], 9)
    hammer.thread(hide, [(0, -0.089, 0), (0, 0.062, 0)], 0.034, 10)
    hammer.trim(brass, 0, 0.074, 0, 0.028, 0.028, 0.009, 10)
    hammer.thread(
        "41404a",
        [(0, 0.146, z) for z in (-0.079, -0.024, 0.043, 0.075, 0.099)],
        [0.021, 0.053, 0.053, 0.039, 0.046],
        8,
    )
    hammer.thread("b2bcbe", [(0, 0.146, 0.098), (0, 0.146, 0.117)], 0.047, 8)
    box(hammer, (0, 0.148, 0), (0.054, 0.019, 0.015), brass)

    lagoon, flax, madder = "155867", "ffe4a6", "bc492e"
    pella = coat("Courier", "Pella", (lagoon, flax, madder))
    for front in (-1, 1):
        rows = []
        for j, (y, d, w) in enumerate(
            [(1.427, 0.154, 0.214), (1.29, 0.197, 0.194), (1.138, 0.172, 0.154),
             (1.098, 0.174, 0.143), (1.072, 0.177, 0.137)]
        ):
            row = []
            for i in range(-7, 8):
                t = i / 7
                point = (
                    w * t,
                    y + abs(t) * 0.094 * (j / 4),
                    front * (d - 0.063 * t * t + 0.004 * cos(4 * i)),
                )
                row.append(point)
                if rows and i > -7:
                    tint = (flax, "369694", madder, flax)[j - 1]
                    if j == 2 and i % 3 == 0:
                        tint = lagoon
                    pella.face(tint, rows[-1][i + 6], row[-2], point, rows[-1][i + 7])
            rows.append(row)
        for x, y, z in rows[-1][::2]:
            pella.thread(flax, [(x, y, z), (x * 1.14, y - 0.057, z * 1.18)], [0.009, 0.004], 5)
    box(pella, (0, 0.999, -0.184), (0.144, 0.016, 0.051), hide)
    for i, tint in enumerate((madder, flax, "52b9ae")):
        x = 0.095 * (i - 1)
        pella.thread(
            hide, [(x, 0.81, -0.217), (x, 1.014, -0.217)], 0.019, 7
        )
        pella.thread(
            tint, [(x, 0.834, -0.217), (x, 0.978, -0.217)], 0.045, 10
        )
    shuttle = Part("PellaWork", (0, 0, 0))
    shuttle.thread(flax, [(0, -0.081, 0), (0, 0.085, 0)], 0.029, 10)
    for side in (-1, 1):
        shuttle.thread(
            "984427",
            [(0, y, side * z) for y, z in (
                (-0.132, 0), (-0.084, 0.046), (0.083, 0.046),
                (0.147, 0.031), (0.183, 0)
            )],
            [0.005, 0.013, 0.013, 0.014, 0.005],
            7,
        )
    for y in (-0.068, 0.064, 0.079):
        shuttle.trim(madder, 0, y, 0, 0.021, 0.058, 0.006, 12)


def sleeve(role):
    outer, trim, sash = dye[role]
    o = Part(role + "Sleeve", (0, 0, 0))
    puff = 0.1 if role in ("Weaver", "Trader") else 0.089
    o.loft(
        [trim, sash, sash, trim] + [outer] * 9,
        [
            (0.047, -0.324, -0.014, 0.064, 0.063),
            (0.041, -0.296, -0.015, 0.077, 0.076),
            (0.04, -0.263, -0.015, 0.079, 0.078),
            (0.033, -0.238, -0.01, 0.073, 0.071),
            (0.032, -0.222, -0.01, 0.074, 0.072),
            (0.03, -0.203, -0.009, 0.092, 0.088),
            (0.027, -0.189, -0.008, 0.086, 0.084),
            (0.024, -0.164, -0.008, puff, puff),
            (0.019, -0.139, -0.006, puff * 0.91, puff * 0.91),
            (0.015, -0.092, -0.004, puff, puff * 1.03),
            (0.008, -0.032, 0, 0.096, 0.101),
            (-0.016, 0.016, 0, 0.094, 0.093),
            (-0.036, 0.052, 0, 0.064, 0.059),
            (-0.058, 0.064, 0, 0.033, 0.028),
        ],
        22,
        lambda p, a, j: (
            p[0] + 0.005 * sin(a) * cos(9 * a + 0.17 * j),
            p[1] + 0.008 * cos(a * 3 - 0.3 * j) - 0.012 * sin(a),
            p[2] + 0.006 * cos(a) * cos(9 * a + 0.17 * j),
        ),
    )
    for i in range(3):
        o.ball(
            brass, 0.108 - 0.002 * i, -0.286 + 0.021 * i, -0.008, 0.008, 0.007, 0.007, 6
        )

    if role == "Courier":
        courier_sleeve(o)


def headgear(role):
    outer, trim, sash = dye[role]
    o = Part(role + "Hat", (0, 0, 0))
    if role in ("Trader", "Courier", "Warden"):
        brim = 0.219 if role == "Trader" else 0.16
        o.loft(
            [sash, outer, outer, outer, outer],
            [
                (0, 0.048, 0, 0.145, 0.155),
                (0, 0.051, 0, brim, brim * 1.08),
                (0, 0.068, 0, 0.15, 0.15),
                (-0.038, 0.153, -0.024, 0.155, 0.15),
                (-0.018, 0.194, -0.036, 0.104, 0.101),
                (-0.006, 0.205, -0.022, 0.047, 0.053),
            ],
            22,
        )
        o.trim(trim, 0, 0.071, 0, 0.154, 0.154, 0.011)
        o.jewel(0.103, 0.096, 0.106, 0.022, gold)
        for i in range(3):
            o.thread(
                trim if i == 1 else sash,
                [
                    (0.09, 0.09, 0.095),
                    (0.158, 0.181, 0.028),
                    (0.15 + i * 0.026, 0.275 - 0.033 * i, -0.104),
                ],
                [0.007, 0.024, 0.001],
                5,
            )
    elif role == "Miner":
        o.loft(
            [hide, trim, outer],
            [
                (0, 0.03, 0, 0.153, 0.17),
                (0, 0.068, 0, 0.159, 0.163),
                (0, 0.149, 0, 0.124, 0.11),
                (0, 0.189, -0.01, 0.033, 0.041),
            ],
            20,
        )
        o.thread(brass, [(0, 0.102, 0.105), (0, 0.102, 0.185)], 0.058, 12)
        o.ball("fff1c7", 0, 0.102, 0.182, 0.048, 0.048, 0.023, 12)
    else:
        for i in range(4):
            o.trim(
                outer if i % 2 else sash,
                0,
                0.049 + i * 0.022,
                -0.028,
                0.137 - i * 0.004,
                0.145,
                0.023,
                22,
                0.023,
            )
        o.ball(sash, -0.123, 0.066, -0.092, 0.069, 0.064, 0.066, 10)
        for i in range(7):
            a = tau * i / 7
            o.ball(
                trim,
                0.124 + cos(a) * 0.039,
                0.094 + sin(a) * 0.039,
                0.075,
                0.024,
                0.022,
                0.029,
                7,
            )
        o.jewel(0.124, 0.094, 0.101, 0.019, gold)


def work(role):
    _outer, trim, sash = dye[role]
    # The lantern hangs from the bale, sharing the scroll grip so the
    # night watch can swap tools without breaking hand contact.
    if role == "Trader":
        tablet()
        return
    o = Part(role + "Work", (0, 0.18 if role == "Warden" else 0, 0))
    if role == "Miner":
        for i in range(7):
            a = tau * i / 7
            o.thread(
                "57bdd4" if i % 2 else "96e2cc",
                [
                    (0, -0.073, 0),
                    (0.065 * cos(a), 0.059, 0.065 * sin(a)),
                    (0.101 * cos(a), 0.121 + 0.069 * sin(i), 0.101 * sin(a)),
                ],
                [0.034, 0.036, 0.001],
                5,
            )
        o.ball(ink, 0, -0.068, 0, 0.099, 0.064, 0.088)
    elif role == "Weaver":
        for i in range(18):
            a = i * pi / 18
            o.thread(
                trim if i % 3 else wine,
                [(0.09 * cos(a), 0.088 * t, 0.09 * sin(a) * t) for t in [-1.0, 1.0]],
                0.013,
            )
        for s in [-1, 1]:
            o.thread(hide, [(0, s * 0.088, 0), (0, s * 0.108, 0)], 0.105, 12)
        o.thread(sash, [(0, -0.204, 0), (0, 0.179, 0)], 0.017)
    elif role == "Courier":
        o.thread(canvas, [(0, -0.11, 0), (0, 0.176, 0)], 0.042, 14)
        o.trim(wine, 0, 0.052, 0, 0.045, 0.044, 0.013)
        o.ball(wine, 0, 0.051, 0.045, 0.023, 0.022, 0.011)
    elif role == "Hermit":
        for i in range(8):
            a = i * tau / 8
            x = 0.118 * sin(a)
            z = 0.107 * cos(a)
            o.thread(
                pine,
                [
                    (0, -0.113, 0),
                    (x * 0.4, 0.061, z * 0.4),
                    (x, 0.147 + 0.044 * sin(i), z),
                ],
                [0.006, 0.016, 0.001],
            )
            o.ball(
                trim, x * 0.75, 0.134 + 0.054 * cos(i), z * 0.78, 0.024, 0.029, 0.023, 7
            )
        o.trim(hide, 0, 0, 0, 0.024, 0.025)
    else:
        for s in [-1, 1]:
            o.thread(
                brass,
                [(s * 0.083, -0.06, 0), (s * 0.081, 0.109, 0), (0, 0.18, 0)],
                0.011,
            )
        o.loft(
            [hide, "ffe28d", brass],
            [
                (0, -0.22, 0, 0.082, 0.078),
                (0, -0.195, 0, 0.092, 0.09),
                (0, -0.071, 0, 0.09, 0.088),
                (0, -0.035, 0, 0.043, 0.044),
            ],
            8,
        )
        for i in range(8):
            a = tau * i / 8
            o.thread(
                hide,
                [(0.089 * cos(a), y, 0.089 * sin(a)) for y in [-0.208, -0.054]],
                0.008,
            )


def footwear():
    # Local origins at the hip and knee. Match the ankle reach in Godot
    # so all six occupations can use the same two meshes on each leg.
    wool, wick, cord = "453a37", "392420", "bd935b"
    hose = Part("Breeches", (0, 0, 0))
    hose.loft(
        [wick, wool, wool, wool, wool, wool, wool, wool],
        [
            (0, -0.459, 0.023, 0.068, 0.072),
            (0, -0.429, 0.023, 0.077, 0.079),
            (0, -0.389, 0.022, 0.096, 0.095),
            (0, -0.371, 0.019, 0.089, 0.087),
            (0, -0.341, 0.019, 0.104, 0.103),
            (0, -0.309, 0.019, 0.099, 0.097),
            (0, -0.202, 0.009, 0.111, 0.119),
            (0, -0.106, 0.005, 0.113, 0.127),
            (0, 0.015, 0, 0.101, 0.115),
        ],
        16,
        lambda p, a, j: (
            p[0] + 0.004 * cos(7 * a + j * 0.16),
            p[1] + 0.007 * sin(3 * a + j),
            p[2],
        ),
    )
    b = Part("StreetShoe", (0, 0, 0))
    b.loft(
        [wick, wick, hide, hide, hide, hide, russet, hide, hide, hide, wool, wool],
        [
            (0, -0.47, 0.049, 0.081, 0.157),
            (0, -0.445, 0.049, 0.086, 0.159),
            (0, -0.439, 0.05, 0.087, 0.157),
            (0, -0.408, 0.049, 0.084, 0.154),
            (0, -0.384, 0.019, 0.075, 0.12),
            (0, -0.352, -0.012, 0.068, 0.088),
            (0, -0.314, -0.023, 0.061, 0.069),
            (0, -0.297, -0.021, 0.063, 0.075),
            (0, -0.243, -0.019, 0.067, 0.081),
            (0, -0.185, -0.012, 0.083, 0.089),
            (0, -0.142, -0.006, 0.082, 0.092),
            (0, -0.079, -0.006, 0.079, 0.084),
            (0, 0.032, 0, 0.081, 0.08),
        ],
        18,
    )
    b.loft(
        [wick, russet, hide],
        [
            (0, y, -0.007, w, w + 0.01)
            for y, w in [
                (-0.205, 0.086),
                (-0.195, 0.094),
                (-0.129, 0.09),
                (-0.121, 0.077),
            ]
        ],
        16,
    )
    for j in range(4):
        y = -0.36 + j * 0.033
        z = [0.082, 0.051, 0.049, 0.057][j]
        b.thread(
            cord,
            [
                (-0.037, y - 0.009, z - 0.015),
                (0, y + 0.004, z),
                (0.037, y + 0.016, z - 0.013),
            ],
            0.004,
            4,
        )
        b.thread(
            wick,
            [
                (0.037, y - 0.009, z - 0.015),
                (0, y + 0.004, z + 0.002),
                (-0.037, y + 0.016, z - 0.013),
            ],
            0.004,
            4,
        )
    box(b, (0.078, -0.16, 0.042), (0.013, 0.021, 0.014), brass)


# Fasteners sit over a shoulder scarf with a lined collar. Tail length,
# pleating and ornaments reflect a local craft instead of a uniform badge.
drapes = {
    "hero": ("28576a", "86c3bb", 0.24),
    "brin": ("722d1c", "de8543", 0.17),
    "rook": ("382d38", "ec5f24", 0.23),
    "mira": ("245944", "bdd57c", 0.39),
    "vara": ("405370", "bcdfee", 0.44),
    "fenn": ("1f6873", "fa9876", 0.28),
    "kest": ("596333", "ddca61", 0.23),
    "sol": ("5b3257", "cb9179", 0.18),
    "oren": ("654329", "9cc551", 0.32),
}


bpy.ops.wm.read_factory_settings(use_empty=True)
footwear()
for name, spec in drapes.items():
    shoulder_cloth(name, *spec)

for role in dye:
    coat(role)
    sleeve(role)
    headgear(role)
    work(role)
trainers()
guild_trainers()
additional_pieces()
for part in parts:
    part.build()
# Reuse the existing hero weave at runtime. Keep the original UVs and bake
# a single material surface per moving component instead of duplicating maps.
cloth = bpy.data.materials.new("Homespun")
cloth.use_nodes = True
cloth.use_backface_culling = False
paint = cloth.node_tree.nodes.new("ShaderNodeVertexColor")
paint.layer_name = "Tint"
cloth.node_tree.links.new(
    paint.outputs["Color"],
    cloth.node_tree.nodes["Principled BSDF"].inputs["Base Color"],
)
for part in parts:
    mesh = part.obj.data
    mesh.materials.clear()
    mesh.materials.append(cloth)
bpy.ops.export_scene.gltf(
    filepath=str(OUT / "civic.glb"),
    export_format="GLB",
    export_animations=False,
    export_yup=True,
    export_vertex_color="ACTIVE",
)

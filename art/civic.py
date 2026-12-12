"""Working clothes for the council, the Vale and runners on the causeways.
Blender -b --factory-startup --python-exit-code 1 -P art/civic.py

Torso and sleeve meshes inherit the field rig's landmarks. Carry pieces
pivot at the left grip. Each cultural head sits above its own neckline.
"""

import sys
from pathlib import Path
from math import cos, sin, pi, tau

import bpy

sys.path.insert(0, str(Path(__file__).resolve().parent))
from forge_heroes import OUT, Part, brass, gold, hide, russet, parts

canvas = "ebd5a3"
ink = "292532"
wine = "832d36"
pine = "285245"
copper = "bd7743"
sage = "8c9c6b"
dye = {
    "Miner": ("49322a", "b48750", "91432a"),
    "Trader": ("1b4653", "cf9d51", "842f39"),
    "Weaver": ("ad6875", "edefce", "3b6267"),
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


def coat(role):
    outer, trim, sash = dye[role]
    o = Part(role + "Jacket", (0, 0, 0))
    artisan = role in ("Weaver", "Miner")
    length = {
        "Courier": 0.799,
        "Miner": 0.731,
        "Weaver": 0.499,
        "Hermit": 0.366,
        "Trader": 0.649,
        "Warden": 0.61,
    }[role]

    def folds(p, a, j):
        x, y, z = p
        r = max(0, 1 - j / 5)
        f = 1 + r * (0.051 * cos(a * 10 + 0.41 * j) + 0.023 * sin(6 * a - 0.35 * j))
        f += 0.011 * sin(5 * a + 2 * j) if j < 8 else 0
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
    # Dense linen yoke and a gathered roll at the neck.
    o.loft(
        [sash, sash, trim, canvas, canvas],
        [
            (0, 1.319, 0, 0.244, 0.186),
            (0, 1.366, 0, 0.246, 0.181),
            (0, 1.455, -0.013, 0.265, 0.164),
            (0, 1.471, -0.011, 0.255, 0.155),
            (0, 1.528, 0, 0.133, 0.122),
            (0, 1.573, 0, 0.101, 0.101),
        ],
        24,
        lambda p, a, j: (p[0], p[1] - 0.122 * max(0, cos(a)) ** 5 * (1 - j / 5), p[2]),
    )
    if artisan:
        apron = hide if role == "Miner" else canvas
        for j, (y, z, w) in enumerate(
            [
                (1.352, 0.196, 0.128),
                (1.15, 0.171, 0.159),
                (0.952, 0.194, 0.189),
                (0.787, 0.235, 0.191),
                (0.594, 0.27, 0.219),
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
            if j:
                for i in range(12):
                    o.face(apron, last[i], last[i + 1], row[i + 1], row[i])
            last = row
        for s in (-1, 1):
            o.thread(
                trim,
                [
                    (s * 0.121, 1.34, 0.207),
                    (s * 0.157, 1.456, 0.123),
                    (s * 0.127, 1.49, -0.055),
                ],
                0.012,
            )
            o.ball(brass, s * 0.113, 1.333, 0.201, 0.013, 0.014, 0.012, 6)
        box(o, (0, 0.879, 0.225), (0.137, 0.081, 0.024), sash)
        for i in range(-2, 3):
            o.thread(
                trim, [(i * 0.05, 0.826, 0.253), (i * 0.05, 0.93, 0.254)], 0.003, 4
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
        if role == "Courier":
            box(o, (0, 1.182, -0.201), (0.189, 0.236, 0.111), hide)
            box(o, (0, 1.306, -0.308), (0.195, 0.108, 0.029), russet)
            for s in (-1, 1):
                o.thread(
                    hide,
                    [
                        (s * 0.139, 1.059, -0.336),
                        (s * 0.134, 1.423, -0.316),
                        (s * 0.131, 1.475, -0.145),
                        (s * 0.142, 1.483, 0.075),
                        (s * 0.135, 1.109, 0.166),
                    ],
                    0.022,
                )
            o.thread(
                canvas, [(-0.265, 1.427, -0.228), (0.265, 1.427, -0.228)], 0.077, 12
            )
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


def sleeve(role):
    outer, trim, sash = dye[role]
    o = Part(role + "Sleeve", (0, 0, 0))
    puff = 0.133 if role in ("Weaver", "Trader") else 0.092
    o.loft(
        [trim, sash, sash, outer, outer, outer, outer],
        [
            (0.047, -0.324, -0.014, 0.064, 0.063),
            (0.041, -0.296, -0.015, 0.077, 0.076),
            (0.04, -0.263, -0.015, 0.079, 0.078),
            (0.033, -0.238, -0.01, 0.073, 0.071),
            (0.027, -0.171, -0.006, puff * 0.85, puff),
            (0.017, -0.081, 0, puff, puff * 1.04),
            (0.006, 0.019, 0, 0.093, 0.106),
            (0, 0.082, 0, 0.032, 0.044),
        ],
        18,
        lambda p, a, j: (p[0] + 0.006 * cos(a * 8), p[1], p[2] + 0.011 * sin(a * 8)),
    )
    o.trim(trim, 0.029, -0.195, -0.009, puff * 0.83, puff, 0.008)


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
    outer, trim, sash = dye[role]
    # The lantern hangs from the bale, sharing the scroll grip so the
    # night watch can swap tools without breaking hand contact.
    o = Part(role + "Work", (0, 0.18 if role == "Warden" else 0, 0))
    if role == "Trader":
        for y in [-0.072, 0.069]:
            box(o, (0, y, 0), (0.16, 0.01, 0.109), wine)
        box(o, (0, 0, 0), (0.157, 0.064, 0.102), canvas)
        for x in [-0.12, 0.12]:
            box(o, (x, 0, 0), (0.013, 0.083, 0.112), hide)
        box(o, (0, 0.083, 0), (0.05, 0.006, 0.038), gold)
    elif role == "Miner":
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


def shawl(name):
    ink, edge, drop = drapes[name]
    o = Part(name + "Wrap", (0, 0, 0))

    def pleats(p, a, j):
        x, y, z = p
        return (
            x + 0.007 * sin(7 * a),
            y - 0.025 * sin(a) + 0.004 * cos(9 * a),
            z + 0.006 * cos(9 * a),
        )

    o.loft(
        [edge, ink, ink, ink, edge, ink],
        [
            (0, 1.384, 0, 0.266, 0.192),
            (0, 1.395, 0, 0.266, 0.193),
            (0, 1.422, 0, 0.276, 0.189),
            (0, 1.469, 0, 0.269, 0.179),
            (0, 1.496, 0, 0.205, 0.148),
            (0, 1.515, 0, 0.188, 0.143),
            (0, 1.539, 0, 0.137, 0.125),
        ],
        32,
        pleats,
    )
    if name in ("kest", "mira", "oren", "vara", "fenn"):
        # Folded plumes, leaves and fluted shells.
        for j in range(7):
            t = j / 6
            x = 0.028 + 0.195 * t
            a = 1.435 - 0.031 * t
            z = 0.216 - 0.088 * t * t
            left = (x - 0.023, a - 0.036, z + 0.008)
            mid = (x + 0.006, a - 0.055, z + 0.024)
            right = (x + 0.029, a - 0.032, z + 0.009)
            base = (x, a + 0.018, z - 0.026)
            tip = (
                x + 0.012 + 0.038 * t,
                a - 0.058 - drop * (0.43 - 0.29 * t),
                z + 0.003,
            )
            c = edge if j % 3 == 0 else ink
            o.face(c, base, left, mid)
            o.face(c, base, mid, right)
            o.face(c, mid, left, tip)
            o.face(c, right, mid, tip)
            o.thread(
                brass if name == "vara" else edge,
                [base, mid, tip],
                [0.001, 0.003, 0.0004],
                4,
            )
    else:
        for j in range(5):
            # Heavy looped cord draped between metal toggles.
            path = []
            for i in range(10):
                t = i / 9
                path.append(
                    (
                        0.05 + 0.174 * t,
                        1.416 - 0.014 * j - (0.061 + 0.016 * j) * sin(pi * t),
                        0.214 - 0.079 * t * t + 0.003 * j,
                    )
                )
            o.thread(edge if j % 2 == 0 else ink, path, 0.006, 5)
    for x in (0.044, 0.213):
        z = 0.213 - 0.07 * (x / 0.219) ** 2
        o.ball(brass, x, 1.416, z, 0.025, 0.025, 0.015, 8)
        o.ball(edge, x, 1.416, z + 0.013, 0.015, 0.016, 0.009, 7)


bpy.ops.wm.read_factory_settings(use_empty=True)
footwear()
for name in drapes:
    shawl(name)

for role in dye:
    coat(role)
    sleeve(role)
    headgear(role)
    work(role)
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

"""Carried heirlooms and belt charms in the Expedition rig's local space.

Run in Blender after forge_heroes. Each named mesh is one reusable prop.
"""

import sys
from math import cos, pi, sin, tau
from pathlib import Path

import bpy

sys.path.insert(0, str(Path(__file__).resolve().parent))
from forge_heroes import (
    OUT,
    Part,
    brass,
    edge,
    gold,
    hide,
    parts,
    russet,
    shade,
    silver,
    steel,
)

bpy.ops.wm.read_factory_settings(use_empty=True)


def arc(obj, c, x, y, z, rx, ry, width, start=0, end=tau):
    obj.thread(
        c,
        [
            (x + rx * cos(t), y + ry * sin(t), z)
            for t in [start + (end - start) * i / 32 for i in range(33)]
        ],
        width,
    )


def turned(obj, c, profile):
    obj.loft(c, [(0, y, 0, w, w) for y, w in profile], 12)


def wound(o):
    # Pigmented cord winding around a dark leather grip.
    turned(o, hide, [(-0.148, 0.026), (-0.124, 0.023), (0.137, 0.023), (0.158, 0.026)])
    for j in range(14):
        y = -0.132 + j * 0.019
        turned(
            o,
            russet if j % 4 else brass,
            [(y, 0.025), (y + 0.011, 0.026), (y + 0.014, 0.024)],
        )
    for s in [-1, 1]:
        y = 0.144 * s
        turned(
            o,
            [brass, gold, brass],
            [
                (y - 0.015, 0.023),
                (y - 0.009, 0.032),
                (y + 0.007, 0.032),
                (y + 0.015, 0.024),
            ],
        )


def stonecut():
    o = Part("Stonecut", (0, 0, 0))
    wound(o)
    o.ball(steel, 0, -0.193, 0, 0.043, 0.055, 0.043)
    o.jewel(0, -0.19, 0.032, 0.023, "325471")
    # A stepped, blue-steel fantasy silhouette and inset gold mosaic.
    for s in [-1, 1]:
        o.thread(
            brass,
            [
                (0, 0.188, 0),
                (0.074 * s, 0.181, 0),
                (0.155 * s, 0.198, 0),
                (0.208 * s, 0.246, 0),
            ],
            [0.041, 0.033, 0.024, 0.007],
            9,
        )
        o.thread(
            gold,
            [
                (0, 0.188, 0.036),
                (0.074 * s, 0.181, 0.03),
                (0.155 * s, 0.198, 0.021),
                (0.208 * s, 0.246, 0.006),
            ],
            0.004,
        )
        o.ball(gold, 0.161 * s, 0.201, 0, 0.019, 0.023, 0.023)
        for z in [-1, 1]:
            prev = None
            for y, w, d in [
                (0.18, 0.05, 0.024),
                (0.284, 0.062, 0.023),
                (0.4, 0.048, 0.018),
                (0.92, 0.04, 0.014),
                (1.04, 0.012, 0.006),
                (1.09, 0.001, 0.0005),
            ]:
                row = [
                    (s * w * a, y, z * d * b)
                    for a, b in [(0, 1), (0.26, 0.76), (0.73, 0.78), (1, 0)]
                ]
                if prev:
                    for j, c in enumerate([shade, steel, silver]):
                        o.face(c, prev[j], prev[j + 1], row[j + 1], row[j])
                prev = row
            o.thread(
                gold,
                [
                    (0, 0.24, 0.026 * z),
                    (0.014 * s, 0.31, 0.021 * z),
                    (0, 0.42, 0.019 * z),
                ],
                [0.007, 0.004, 0.001],
            )
    o.jewel(0, 0.2, 0.027, 0.046, "366c89")
    o.jewel(0, 0.2, -0.038, 0.032, "366c89")


def dawnsteel():
    o = Part("Dawnsteel", (0, 0, 0))
    wound(o)
    o.ball(brass, 0, -0.187, 0, 0.052, 0.052, 0.029)
    for side in (-1, 1):
        o.thread(
            brass,
            [(0, 0.20, 0), (0.094 * side, 0.218, 0), (0.17 * side, 0.18, 0)],
            [0.046, 0.037, 0.013],
            10,
        )
        for i in range(3):
            x = 0.066 + i * 0.036
            y = 0.223 - i * 0.013
            o.thread(
                gold if i != 1 else brass,
                [
                    (x * side, y - 0.028, 0),
                    ((x + 0.030) * side, y + 0.043, 0),
                    ((x + 0.034) * side, y + 0.136 - i * 0.024, 0),
                ],
                [0.021, 0.026, 0.002],
                7,
            )
        for face in (-1, 1):
            prev = None
            for y, w, d in [
                (0.19, 0.052, 0.027),
                (0.321, 0.080, 0.026),
                (0.375, 0.055, 0.024),
                (0.72, 0.048, 0.019),
                (0.835, 0.058, 0.016),
                (1.065, 0.001, 0.001),
            ]:
                row = [
                    (side * w * a, y, face * d * b)
                    for a, b in [(0, 0.76), (0.17, 1), (0.29, 1), (0.75, 0.62), (1, 0)]
                ]
                if prev:
                    for j, c in enumerate([brass, gold, silver, edge]):
                        o.face(c, prev[j], prev[j + 1], row[j + 1], row[j])
                prev = row
        arc(o, gold, 0, 0.218, 0.039 * side, 0.073, 0.073, 0.009)
        o.jewel(0, 0.218, 0.043 * side, 0.044, "ce753a")
        o.jewel(0, -0.187, 0.022 * side, 0.027, "ce753a")


def frostblades():
    for name, tone, guard, profile in [
        ("RimeQuill", "a6d8ff", silver, [
            (0.17, 0, 0.045), (0.26, 0, 0.072), (0.38, 0, 0.043),
            (0.75, 0, 0.068), (0.80, 0, 0.048), (1.02, 0, 0.002),
        ]),
        ("ReefGlass", "4ec6b8", brass, [
            (0.17, 0, 0.052), (0.31, 0.029, 0.081), (0.48, 0.008, 0.048),
            (0.69, -0.044, 0.065), (0.82, -0.041, 0.049), (0.96, 0.045, 0.002),
        ]),
        ("RookTalon", "75aed0", gold, [
            (0.17, 0, 0.046), (0.29, -0.014, 0.067), (0.52, -0.016, 0.044),
            (0.68, 0.009, 0.084), (0.8, 0.061, 0.064), (0.9, 0.203, 0.002),
        ]),
    ]:
        o = Part(name, (0, 0, 0))
        wound(o)
        o.ball(guard, 0, -0.184, 0, 0.042, 0.049, 0.036)
        for s in (-1, 1):
            for z in (-1, 1):
                prev = None
                for y, x, w in profile:
                    d = min(0.027, w * 0.52)
                    row = [
                        (x + s * w * a, y, z * d * b)
                        for a, b in [(0, 1), (0.16, 0.8), (0.68, 0.63), (1, 0)]
                    ]
                    if prev:
                        for j, color in enumerate([shade, tone, "d6f5ff"]):
                            o.face(color, prev[j], prev[j + 1], row[j + 1], row[j])
                    prev = row
            o.thread(
                guard,
                [(0, 0.18, 0), (0.087 * s, 0.19, 0), (0.161 * s, 0.16, 0)],
                [0.036, 0.03, 0.013],
            )
            if name == "ReefGlass":
                for i in range(3):
                    x = s * (0.066 + i * 0.034)
                    o.thread(
                        "31888b",
                        [(x, 0.181, 0), (x * 1.17, 0.233, 0), (x * 1.46, 0.32 - i * 0.032, 0)],
                        [0.023, 0.026, 0.003],
                    )
                    o.ball("ddebe5", x * 1.46, 0.32 - i * 0.032, 0, 0.014, 0.014, 0.014)
            elif name == "RimeQuill":
                for i in range(2):
                    x = s * (0.079 + i * 0.053)
                    o.thread(
                        tone,
                        [(x, 0.18, 0), (x, 0.245, 0), (x * 1.24, 0.39 - i * 0.09, 0)],
                        [0.019, 0.031, 0.001], 5,
                    )
            else:
                o.thread(
                    guard,
                    [(0.084 * s, 0.19, 0), (0.151 * s, 0.24, 0), (0.173 * s, 0.35, 0)],
                    [0.031, 0.023, 0.002],
                )
            o.jewel(0, 0.19, 0.032 * s, 0.041, tone)


def branches(crook):
    o = Part("Linden" if crook else "Starfall", (0, 0, 0))
    wound(o)
    turned(
        o,
        hide,
        [
            (-0.625, 0.018),
            (-0.57, 0.026),
            (-0.142, 0.024),
            (0.14, 0.023),
            (0.52, 0.029),
            (0.721, 0.037),
        ],
    )
    for i in range(3):
        o.thread(
            russet,
            [
                (
                    0.026 * sin(t + i * tau / 3),
                    0.15 + t * 0.05,
                    0.026 * cos(t + i * tau / 3),
                )
                for t in [j * 0.35 for j in range(32)]
            ],
            0.005,
        )
    for y in [-0.59, -0.51, 0.39, 0.43, 0.595, 0.642]:
        turned(
            o,
            [brass, gold, brass],
            [(y - 0.025, 0.025), (y - 0.01, 0.036), (y, 0.036), (y + 0.007, 0.025)],
        )
    if crook:
        arc(o, hide, 0.155, 0.716, 0, 0.155, 0.168, 0.031, -0.44, pi)
        arc(o, gold, 0.155, 0.716, 0.028, 0.155, 0.168, 0.004, -0.44, pi)
        for j in range(7):
            a = j * 0.44
            x = 0.155 + 0.155 * cos(a)
            y = 0.716 + 0.168 * sin(a)
            o.thread(
                "4b764f",
                [
                    (x, y, 0),
                    (x + 0.072 * cos(a - 0.2), y + 0.07 * sin(a - 0.2), 0.02),
                    (x + 0.14 * cos(a), y + 0.155 * sin(a), 0),
                ],
                [0.009, 0.041, 0.001],
                5,
            )
        o.thread(brass, [(0.155, 0.856, 0), (0.155, 0.738, 0)], 0.006)
        o.jewel(0.155, 0.716, 0, 0.051, "57c3a5")
    else:
        for s in [-1, 1]:
            o.thread(
                edge,
                [
                    (0, 0.644, 0),
                    (s * 0.111, 0.753, 0),
                    (s * 0.133, 0.88, 0),
                    (s * 0.074, 0.974, 0),
                ],
                [0.039, 0.026, 0.019, 0.003],
                9,
            )
            o.thread(
                gold,
                [
                    (0, 0.652, 0.037),
                    (s * 0.111, 0.753, 0.025),
                    (s * 0.133, 0.88, 0.019),
                    (s * 0.074, 0.974, 0.001),
                ],
                0.004,
            )
        o.loft(
            ["423160", "8456b5", "bb94cc"],
            [
                (0, 0.671, 0, 0.012, 0.012),
                (0, 0.787, 0, 0.075, 0.075),
                (0, 0.867, 0, 0.066, 0.066),
                (0, 1.017, 0, 0.001, 0.001),
            ],
            7,
        )
        for j in range(3):
            arc(
                o,
                gold,
                0,
                0.801,
                0,
                0.142,
                0.094,
                0.006,
                pi * (1 + j * 0.21),
                pi * (1.58 + j * 0.21),
            )
        o.jewel(0, 0.719, 0.063, 0.026, "eea94c")


def medallion(name, tint, n):
    o = Part(name, (0, 0, 0))
    # The attachment point sits on the belt, above the pendant.
    o.thread(hide, [(0, 0.035, -0.055), (0, 0.035, 0.021), (0, -0.031, 0.028)], 0.014)
    arc(o, gold, 0, -0.044, 0.024, 0.018, 0.024, 0.006)
    o.ball(shade, 0, -0.133, 0.013, 0.078, 0.078, 0.024, 20)
    arc(o, brass, 0, -0.133, 0.025, 0.078, 0.078, 0.009)
    arc(o, silver, 0, -0.133, 0.03, 0.063, 0.063, 0.004)
    for j in range(n):
        a = j * tau / n
        d, e = sin(a), cos(a)
        o.thread(
            edge,
            [
                (0.025 * d, -0.133 + 0.025 * e, 0.036),
                (0.051 * d, -0.133 + 0.051 * e, 0.039),
                (0.1 * d, -0.133 + 0.1 * e, 0.027),
            ],
            [0.006, 0.018, 0.001],
            5,
        )
        o.ball(gold, 0.075 * d, -0.133 + 0.075 * e, 0.035, 0.007, 0.007, 0.007, 6)
    o.jewel(0, -0.133, 0.036, 0.041, tint)
    if name == "Springtide":
        for i in [-1, 0, 1]:
            o.thread(
                "519683",
                [
                    (i * 0.033, -0.196, 0.025),
                    (i * 0.036, -0.22, 0.032),
                    (i * 0.04, -0.275 + abs(i) * 0.022, 0.026),
                ],
                [0.003, 0.014, 0.002],
            )
    if name == "Smolder":
        o.ball("241625", 0, -0.133, 0.067, 0.009, 0.027, 0.004)


def songbow():
    bow = Part("Songbow", (0, 0, 0))
    wound(bow)
    for s in (-1, 1):
        limb = [
            (0, 0.125 * s, 0),
            (-0.045, 0.245 * s, 0),
            (-0.053, 0.38 * s, 0),
            (-0.022, 0.493 * s, 0),
            (0.065, 0.577 * s, 0),
            (0.181, 0.619 * s, 0),
            (0.221, 0.687 * s, 0),
            (0.20, 0.76 * s, 0),
        ]
        bow.thread(
            "29374d", limb, [0.029, 0.042, 0.038, 0.033, 0.027, 0.02, 0.015, 0.008], 10
        )
        for side in (-1, 1):
            bow.thread(
                gold,
                [
                    (x, y, side * z)
                    for (x, y, _), z in zip(
                        limb, [0.026, 0.04, 0.036, 0.03, 0.024, 0.017, 0.012, 0.006]
                    )
                ],
                0.007,
            )
        bow.thread(
            brass,
            [
                (0, s * 0.16, 0),
                (0.073, s * 0.24, 0),
                (0.114, s * 0.34, 0),
                (0.123, s * 0.46, 0),
                (0.095, s * 0.54, 0),
                (0.05, s * 0.565, 0),
            ],
            [0.017, 0.019, 0.016, 0.014, 0.02, 0.024],
            8,
        )
        for i, x in enumerate([-0.024, 0.005, 0.034, 0.063, 0.092]):
            bow.thread(
                gold,
                [
                    (x, s * [0.2, 0.17, 0.2, 0.23, 0.29][i], 0),
                    (x, s * [0.49, 0.52, 0.55, 0.56, 0.54][i], 0),
                ],
                0.004,
            )
        bow.ball(gold, 0.2, 0.76 * s, 0, 0.016, 0.026, 0.016)
        bow.ball(brass, 0.081, 0.566 * s, 0, 0.049, 0.052, 0.029)
        bow.jewel(0.081, 0.566 * s, 0.026, 0.033, "45bfda")


def ward_pick():
    hammer = Part("Wardpick", (0, 0, 0))
    wound(hammer)
    turned(hammer, shade, [(0.14, 0.031), (0.54, 0.032), (0.65, 0.037)])
    for y in [0.19, 0.37, 0.42, 0.67]:
        turned(hammer, brass, [(y - 0.015, 0.036), (y, 0.048), (y + 0.015, 0.036)])
    hammer.thread(
        steel,
        [
            (-0.324, 0.389, 0),
            (-0.276, 0.498, 0),
            (-0.18, 0.567, 0),
            (-0.078, 0.584, 0),
            (0.06, 0.574, 0),
            (0.16, 0.568, 0),
            (0.225, 0.568, 0),
        ],
        [0.003, 0.032, 0.048, 0.083, 0.085, 0.058, 0.098],
        8,
    )
    hammer.thread(brass, [(0.18, 0.568, 0), (0.209, 0.568, 0)], 0.099, 8)
    hammer.thread(silver, [(0.21, 0.568, 0), (0.25, 0.568, 0)], 0.108, 8)
    hammer.loft(
        shade,
        [
            (0, 0.425, 0, 0.039, 0.039),
            (0, 0.52, 0, 0.096, 0.094),
            (0, 0.64, 0, 0.088, 0.092),
            (0, 0.68, 0, 0.049, 0.049),
        ],
        8,
    )
    hammer.jewel(0, 0.564, 0.091, 0.061, "ef9140")
    turned(hammer, silver, [(0.68, 0.045), (0.71, 0.052), (0.789, 0.003)])


def starter_props():
    """Original class silhouettes, all in the same animated grip space."""
    bow = Part("Longbow", (0, 0, 0))
    wound(bow)
    for s in [-1, 1]:
        curve = [
            (0, 0.12 * s, 0),
            (0.04, 0.31 * s, 0),
            (0.16, 0.52 * s, 0),
            (0.23, 0.64 * s, 0),
            (0.20, 0.76 * s, 0),
        ]
        bow.thread("71402a", curve, [0.033, 0.041, 0.03, 0.019, 0.008], 10)
        bow.thread(
            "bd8745",
            [(x, y, 0.021) for x, y, z in curve],
            [0.016, 0.019, 0.013, 0.006, 0.003],
        )
        bow.thread(brass, curve[2:4], [0.032, 0.019])
        bow.ball(gold, 0.2, 0.76 * s, 0, 0.016, 0.026, 0.016)
        bow.jewel(0.04, 0.31 * s, 0.031, 0.032, "63d095")
    # The field_volley rig draws the two shifting luminous segments at runtime.
    for key, metal, gem in [
        ("Icebrand", "7adaff", "ddfcff"),
        ("Nightfall", "34234d", "c87eff"),
    ]:
        ice = key == "Icebrand"
        o = Part(key, (0, 0, 0))
        wound(o)
        o.ball(brass, 0, -0.18, 0, 0.04, 0.043, 0.04)
        o.loft(
            metal,
            [
                (0, 0.16, 0, 0.05, 0.034),
                (0, 0.31, 0, 0.084, 0.038),
                (0.028, 0.72, 0, 0.053, 0.026),
                (0.11 if ice else 0, 0.94, 0, 0.001, 0.001),
            ],
            6,
        )
        for s in [-1, 1]:
            o.thread(
                silver if ice else brass,
                [(0, 0.18, 0), (0.13 * s, 0.19, 0), (0.19 * s, 0.31, 0)],
                [0.043, 0.026, 0.002],
            )
            o.thread(
                gem,
                [(0, 0.19, 0.034 * s), (0, 0.32, 0.04 * s), (0.028, 0.72, 0.026 * s)],
                [0.015, 0.012, 0.002],
            )
        o.jewel(0, 0.19, 0.031, 0.055, gem)
    o = Part("Craghammer", (0, 0, 0))
    wound(o)
    turned(o, russet, [(0.14, 0.034), (0.65, 0.035)])
    o.loft(
        steel,
        [
            (0, 0.45, 0, 0.21, 0.08),
            (0, 0.48, 0, 0.25, 0.115),
            (0, 0.67, 0, 0.25, 0.115),
            (0, 0.7, 0, 0.21, 0.08),
        ],
        8,
    )
    for s in [-1, 1]:
        o.thread(brass, [(s * 0.13, 0.45, 0), (s * 0.13, 0.7, 0)], 0.105, 8)
    o.jewel(0, 0.58, 0.112, 0.081, "69d3c3")
    o = Part("Tideflask", (0, 0, 0))
    wound(o)
    turned(
        o,
        "198b93",
        [(0.15, 0.05), (0.22, 0.109), (0.34, 0.112), (0.42, 0.04), (0.49, 0.04)],
    )
    for y, r in [(0.23, 0.115), (0.46, 0.05)]:
        turned(o, gold, [(y - 0.012, r), (y + 0.012, r)])
    o.ball("acf6e5", 0, 0.5, 0, 0.045, 0.06, 0.045)
    o.jewel(0, 0.32, 0.11, 0.052, "85fff2")
    o = Part("Briarhook", (0, 0, 0))
    wound(o)
    turned(o, russet, [(-0.55, 0.019), (-0.14, 0.029), (0.15, 0.032), (0.61, 0.045)])
    o.thread(
        "755430",
        [
            (0, 0.55, 0),
            (0.04, 0.77, 0),
            (0.17, 0.87, 0),
            (0.29, 0.77, 0),
            (0.23, 0.67, 0),
        ],
        [0.048, 0.059, 0.051, 0.032, 0.003],
    )
    for i in range(6):
        s = (-1) ** i
        y = 0.43 + 0.055 * i
        o.thread(
            "629442",
            [(0, y, 0), (0.085 * s, y + 0.04, 0), (0.14 * s, y + 0.14, 0)],
            [0.012, 0.047, 0.001],
        )
    o.jewel(0.16, 0.74, 0, 0.068, "bbef69")


starter_props()
stonecut()
branches(True)
branches(False)
medallion("Sunrise", "e59c31", 12)
medallion("Springtide", "69d2be", 5)
medallion("Smolder", "d85e35", 8)
songbow()
ward_pick()
dawnsteel()
frostblades()
for part in parts:
    part.build()
bpy.ops.export_scene.gltf(
    filepath=str(OUT / "relics.glb"),
    export_format="GLB",
    export_animations=False,
    export_yup=True,
    export_vertex_color="ACTIVE",
)

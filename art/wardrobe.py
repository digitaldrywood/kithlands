"""Four replaceable costumes. The rig supplies arm, hip and neck landmarks."""

import sys
from math import cos, pi, sin
from pathlib import Path

import bpy

sys.path.insert(0, str(Path(__file__).resolve().parent))
from forge_heroes import (
    OUT,
    Part,
    brass,
    gold,
    hide,
    parts,
    russet,
    shade,
    silver,
    steel,
)

linen = "eee5c4"
teal = "167271"
umber = "40201b"


def tunic(kind):
    o = Part(kind + "Coat", (0, 0, 0))
    cloth = kind == "Cloth"
    leather = kind == "Leather"
    mail = kind == "Mail"
    base = {"Cloth": linen, "Leather": hide, "Mail": steel, "Plate": shade}[kind]

    # Gathered skirts and split coat tails, with a shorter hem over a swimming tail.
    def folds(p, a, j):
        x, y, z = p
        f = 1 + (0.049 if cloth else 0.012) * cos(14 * a)
        return (
            x * f,
            y + (0.026 * cos(7 * a) if cloth else 0.06 * cos(a)) * (1 - j / 4),
            z * f,
        )

    hem = 0.19 if cloth else 0.76 if leather else 0.605
    w = 0.33 if cloth else 0.244
    o.loft(
        [teal if cloth else umber, gold if cloth else brass, base, base],
        [
            (0, hem, 0, w, 0.213),
            (0, hem + 0.061, 0, w, 0.211),
            (0, hem + 0.074, 0, w, 0.21),
            (0, 0.885, 0, 0.218, 0.163),
            (0, 1.07, 0, 0.172, 0.138),
        ],
        56,
        folds,
    )
    o.loft(
        base,
        [
            (0, 0.98, 0, 0.188, 0.149),
            (0, 1.13, 0, 0.175, 0.138),
            (0, 1.34, 0, 0.234, 0.174),
            (0, 1.47, 0, 0.243, 0.14),
            (0, 1.538, 0, 0.124, 0.112),
            (0, 1.628, 0, 0.083, 0.081),
        ],
        32,
    )
    if cloth:
        # Layered stole and radiating embroidered panels.
        for s in [-1, 1]:
            for j in range(3):
                t = s * (0.28 + j * 0.43)
                o.thread(
                    teal if j == 0 else "c3a362",
                    [
                        (0.34 * sin(t), 0.283, 0.221 * cos(t)),
                        (0.224 * sin(t), 0.884, 0.176 * cos(t)),
                        (0.189 * sin(t), 1.03, 0.15 * cos(t)),
                    ],
                    [0.024 if j == 0 else 0.005, 0.017 if j == 0 else 0.004, 0.004],
                )
            o.thread(
                teal,
                [
                    (s * 0.121, 1.513, 0.074),
                    (s * 0.148, 1.443, 0.129),
                    (s * 0.106, 1.339, 0.166),
                    (s * 0.044, 1.114, 0.143),
                ],
                [0.052, 0.06, 0.055, 0.032],
                12,
            )
            o.thread(
                "f4c657",
                [
                    (s * 0.146, 1.45, 0.186),
                    (s * 0.105, 1.34, 0.22),
                    (s * 0.04, 1.114, 0.176),
                ],
                0.007,
            )
        for j in range(4):
            o.trim(
                teal if j < 3 else linen,
                0,
                1.456 + 0.022 * j,
                0,
                0.223 - 0.016 * j,
                0.174 - 0.008 * j,
                0.031,
                32,
                0.075,
            )
        o.jewel(0, 1.353, 0.18, 0.038, "5aeab4")
    elif leather:
        # Fitted jerkin, corset lacing, raised yoke, cross-body strap and pouch.
        for s in [-1, 1]:
            for j in range(5):
                y = 1.12 + j * 0.049
                z = 0.151 + j * 0.009
                o.thread(
                    "d7a25d",
                    [(s * 0.044, y, z), (-s * 0.044, y + 0.05, z + 0.009)],
                    0.005,
                )
                o.ball(brass, s * 0.044, y, z, 0.011, 0.011, 0.006)
        o.loft(
            [umber, russet, hide],
            [
                (0, 1.38, 0, 0.254, 0.181),
                (0, 1.402, 0, 0.254, 0.182),
                (0, 1.495, 0, 0.232, 0.145),
                (0, 1.565, 0, 0.133, 0.124),
            ],
            30,
        )
        o.thread(
            umber,
            [
                (-0.203, 1.479, 0.115),
                (-0.12, 1.392, 0.17),
                (0, 1.248, 0.19),
                (0.174, 1.049, 0.089),
            ],
            0.032,
            10,
        )
        o.ball(russet, 0.162, 0.947, 0.127, 0.087, 0.098, 0.054)
        o.ball(umber, 0.161, 0.99, 0.155, 0.088, 0.039, 0.036)
        o.jewel(0.16, 0.975, 0.193, 0.014, gold)
        for j in range(3):
            o.trim(
                "284336",
                0,
                1.505 + j * 0.03,
                0,
                0.182 - 0.012 * j,
                0.157,
                0.024,
                28,
                0.038,
            )
    elif mail:
        # Stagger rows of individually curved links across the hauberk.
        for j in range(20):
            y = 0.742 + j * 0.036
            if abs(y - 1.037) < 0.068:
                continue
            w, d = (
                (0.24, 0.18)
                if y < 0.94
                else (0.186 + 0.24 * (y - 1.12), 0.15 + 0.132 * (y - 1.12))
            )
            n = 32
            for k in range(n):
                a = (k + 0.5 * (j % 2)) * 2 * pi / n
                o.thread(
                    silver if (k + j) % 3 else shade,
                    [
                        (
                            w * sin(a + t * 0.076),
                            y + 0.016 * t * t,
                            d * cos(a + t * 0.076),
                        )
                        for t in (-1, 0, 1)
                    ],
                    0.0055,
                    4,
                )
        for i in range(4):
            o.trim(
                shade if i < 3 else brass,
                0,
                1.475 + i * 0.027,
                0,
                0.246 - i * 0.031,
                0.177 - i * 0.014,
                0.025,
                28,
                0.078,
            )
        o.loft(
            "203c69",
            [
                (0, 0.55, 0.195, 0.097, 0.014),
                (0, 0.63, 0.196, 0.107, 0.014),
                (0, 1.046, 0.15, 0.093, 0.012),
            ],
            8,
        )
        o.jewel(0, 0.739, 0.22, 0.044, gold)
    else:
        o.loft(
            [shade, steel, silver, steel, shade],
            [
                (0, 1.05, 0, 0.183, 0.151),
                (0, 1.19, 0, 0.224, 0.18),
                (0, 1.374, 0, 0.261, 0.225),
                (0, 1.393, 0, 0.266, 0.228),
                (0, 1.493, 0, 0.244, 0.157),
                (0, 1.548, 0, 0.149, 0.139),
            ],
            12,
        )
        for j in range(4):
            y = 0.73 + j * 0.075
            o.loft(
                [brass, steel],
                [
                    (0, y, 0, 0.288, 0.205),
                    (0, y + 0.015, 0, 0.29, 0.209),
                    (0, y + 0.09, 0, 0.23, 0.169),
                ],
                14,
            )
        for s in [-1, 1]:
            o.thread(
                gold,
                [(0, 1.156, 0.19), (s * 0.1, 1.365, 0.218), (s * 0.208, 1.462, 0.135)],
                0.011,
            )
        o.jewel(0, 1.36, 0.225, 0.052, "a4312d")
    o.loft(
        [brass, teal if cloth else umber, brass],
        [(0, y, 0, 0.209, 0.167) for y in [0.975, 0.988, 1.059, 1.073]],
        28,
    )
    o.jewel(0, 1.026, 0.168, 0.038, "32a894" if cloth else brass)


def sleeve(kind, side, s):
    o = Part(kind + side, (0, 0, 0))
    if kind == "Cloth":
        o.loft(
            [teal, linen, linen, linen, teal],
            [
                (s * 0.055, -0.33, 0, 0.143, 0.148),
                (s * 0.055, -0.294, 0, 0.146, 0.15),
                (s * 0.046, -0.16, 0, 0.097, 0.098),
                (s * 0.03, -0.068, 0, 0.114, 0.112),
                (0, 0.052, 0, 0.099, 0.096),
                (0, 0.101, 0, 0.026, 0.038),
            ],
            28,
            lambda p, a, j: (p[0] + 0.01 * sin(8 * a), p[1], p[2] + 0.012 * cos(8 * a)),
        )
        o.trim("f1bd55", s * 0.054, -0.29, 0, 0.15, 0.154, 0.007)
        return
    o.loft(
        "343528" if kind == "Leather" else shade,
        [
            (s * 0.061, -0.346, 0, 0.077, 0.074),
            (s * 0.052, -0.22, 0, 0.084, 0.085),
            (0, 0, 0, 0.111, 0.114),
            (0, 0.08, 0, 0.071, 0.081),
        ],
        16,
    )
    if kind == "Leather":
        for j in range(2 if s > 0 else 1):
            y = 0.038 - j * 0.097
            o.loft(
                [umber, russet, hide],
                [
                    (s * 0.03, y - 0.105, 0, 0.123, 0.134),
                    (s * 0.03, y - 0.091, 0, 0.127, 0.138),
                    (s * 0.017, y + 0.017, 0, 0.119, 0.122),
                    (0, y + 0.079, 0, 0.031, 0.053),
                ],
                14,
            )
            for i in [-1, 0, 1]:
                o.ball(
                    brass,
                    s * 0.03 + i * 0.066,
                    y - 0.068,
                    0.139 - 0.021 * abs(i),
                    0.009,
                    0.009,
                    0.009,
                )
    else:
        plate = kind == "Plate"
        for j in reversed(range(4 if plate else 2)):
            y = 0.082 - j * 0.069
            w = (0.196 if plate else 0.147) - j * 0.013
            x = s * (0.039 + 0.01 * j)
            o.loft(
                [brass if plate else silver, steel, shade],
                [
                    (x, y - 0.106, 0, w, w),
                    (x, y - 0.089, 0, w, w),
                    (x, y - 0.023, 0, w * 0.88, w * 0.88),
                    (x, y + 0.064, 0, 0.04, 0.048),
                ],
                16,
            )
        o.jewel(s * 0.04, 0.01, w, 0.03, brass)


for kind in ("Cloth", "Leather", "Mail", "Plate"):
    tunic(kind)
    sleeve(kind, "Left", -1)
    sleeve(kind, "Right", 1)
for part in parts:
    part.build()
bpy.ops.export_scene.gltf(
    filepath=str(OUT / "wardrobe.glb"),
    export_format="GLB",
    export_animations=False,
    export_yup=True,
    export_vertex_color="ACTIVE",
)

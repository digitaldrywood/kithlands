"""Apprentice shoulder fittings. Mount at the shoulder pivot, mirrored left."""

import sys
from math import pi, sin, cos
from pathlib import Path
import bpy

sys.path.insert(0, str(Path(__file__).resolve().parent))
from forge_heroes import (
    OUT,
    Part,
    parts,
    hide,
    russet,
    shade,
    steel,
    silver,
    brass,
    gold,
    midnight,
)

bpy.ops.wm.read_factory_settings(use_empty=True)


def cap(name, base, edge, size=1.0):
    """Cut the yoke to the armhole, then lay the binding along the same surface."""
    p = Part(name, (0, 0, 0))
    metal = name in ("DuskKnight", "MillWarden", "Ironbound", "Oathkeeper", "GladeWatch")
    hidework = name in (
        "PineHunter", "FenDruid", "FieldAlchemist", "Frostblade", "RootWatch",
        "RimePinion", "ReefIce", "LedgerIce",
    )
    rows = [
        (0.059, -0.083, 0.145, 0.157),
        (0.059, -0.069, 0.146, 0.158),
        (0.055, -0.018, 0.144, 0.158),
        (0.044, 0.047, 0.123, 0.135),
        (0.033, 0.097, 0.089, 0.094),
        (0.018, 0.12, 0.03, 0.038),
    ]

    def pattern(a, j, outset=0):
        x, y, w, d = rows[j]
        f = j / 5
        if metal:
            # Fluted steel with a long outside point and short inner roll.
            fold = 0.006 * max(0, cos(a * 8)) ** 3
            drop = 0.043 * max(0, sin(a)) + 0.013 * cos(4 * a)
        elif hidework:
            # A raised triangular gusset where the leather is seamed.
            fold = 0.004 * cos(6 * a)
            drop = 0.026 * sin(a) + 0.014 * sin(3 * a - 0.4)
        else:
            # Bias folds twist as they run down from the pinned top.
            fold = (0.013 - 0.010 * f) * cos(10 * a + 1.9 * f)
            drop = 0.041 + 0.028 * sin(5 * a) + 0.012 * cos(10 * a)
        fold += outset
        return (
            (x * size + (w * size + fold) * sin(a) + 0.035 * min(0, sin(a))),
            y * size - (1 - f) * drop + max(0, j - 2) * 0.005,
            (d * size + fold) * cos(a),
        )

    def strip(start, end, j, c, thickness, offset=0.002, count=32):
        p.thread(
            c,
            [
                pattern(start + (end - start) * i / count, j, offset)
                for i in range(count + 1)
            ],
            thickness,
            4,
        )

    p.loft(
        [edge, base, base, base, base],
        [(x, y, 0, w, d) for x, y, w, d in rows],
        48 if hidework else 64,
        lambda q, a, j: pattern(a, j),
    )
    if metal:
        strip(-0.73, 3.87, 0, edge, 0.006, 0.004, 48)
        strip(-0.73, 3.87, 1, shade, 0.004, 0.004, 48)
        strip(-0.73, 3.87, 3, edge, 0.004, 0.005, 48)
        for i in range(7):
            a = (i - 1) * pi / 4
            p.thread(
                silver if name == "MillWarden" else steel,
                [pattern(a, j, 0.003) for j in (1, 2, 3, 4, 5)],
                [0.003, 0.006, 0.005, 0.003, 0.001],
                5,
            )
    elif hidework:
        strip(-0.56, 3.7, 1, russet, 0.006, 0.003, 40)
        for i in range(21):
            a = (i - 2) * 0.185
            strip(a, a + 0.095, 1, "c89a65", 0.0022, 0.009, 1)
        for a in (-0.52, 0.54, 1.57, 2.62, 3.66):
            p.thread(hide, [pattern(a, j, 0.004) for j in range(1, 6)], 0.005, 5)
    else:
        strip(-0.6, 3.7, 0, edge, 0.004, 0.004, 48)
        for i in range(10):
            a = i * pi / 5
            p.thread(
                edge,
                [pattern(a - 0.19 * j / 5, j, 0.003) for j in range(5)],
                [0.003, 0.003, 0.002, 0.001, 0.001],
                4,
            )
    return p


def plume(p, angle, top, bottom, color, detail, width=0.048):
    # Swept blade with a raised midrib. The tip bends away from the sleeve.
    x, z = sin(angle), cos(angle)

    def path(t, offset=0):
        r = 0.09 + 0.115 * sin(pi * 0.53 * t) + 0.013 * t + offset
        return (0.047 + x * r, top + (bottom - top) * t, z * r)

    def deform(q, a, j):
        u, h, v = q
        X, Y, Z = path(1 - j / 4)
        return (X + z * u + x * v, h, Z - x * u + z * v)

    p.loft(
        color,
        [
            (0, top + (bottom - top) * t, 0, width * k, 0.012 * k)
            for t, k in [(1, 0.04), (0.75, 0.61), (0.53, 1), (0.23, 0.75), (0, 0.24)]
        ],
        10,
        deform,
    )
    p.thread(
        detail,
        [path(t, 0.011) for t in [0, 0.23, 0.47, 0.73, 0.96]],
        [0.005, 0.005, 0.004, 0.003, 0.001],
    )


def studs(p, metal, r=0.165):
    for i in range(6):
        a = (i + 0.5) * pi / 6
        p.ball(metal, 0.048 + r * sin(a), -0.05, r * cos(a), 0.009, 0.009, 0.009, 6)


def crown(p, metal, enamel):
    for j in range(3):
        x = 0.09 + 0.042 * j
        y = 0.093 - 0.012 * j
        p.loft(
            [metal, enamel, metal],
            [
                (x, y - 0.062, 0, 0.025, 0.054),
                (x + 0.013, y + 0.009, 0, 0.029, 0.043),
                (x + 0.061, y + 0.107 - 0.022 * j, -0.021, 0.013, 0.017),
                (x + 0.079, y + 0.133 - 0.024 * j, -0.032, 0.001, 0.001),
            ],
            7,
        )


def roundel(p, x, y, z, c):
    p.ball(brass, x, y, z, 0.053, 0.053, 0.018, 14)
    p.ball(c, x, y, z + 0.012, 0.042, 0.042, 0.019, 14)
    p.ball(gold, x, y, z + 0.032, 0.012, 0.012, 0.007, 8)


p = cap("PineHunter", "364534", hide)
for i in range(7):
    plume(
        p,
        0.18 + i * 0.46,
        0.067,
        -0.166 - 0.018 * (i % 3),
        ["6e693e", "584228", "444933"][i % 3],
        "bc985b",
        0.045,
    )
# Bound fan of barred pinions folds back when drawing the bow.
for j in range(3):
    p.thread(
        "d4b078",
        [
            (0.115, 0.07, -0.03),
            (0.134 + j * 0.019, 0.117, -0.075),
            (0.168 + 0.038 * j, 0.145 - j * 0.028, -0.175),
        ],
        [0.023, 0.016, 0.001],
    )
roundel(p, 0.067, -0.015, 0.19, hide)
p = cap("FenDruid", "27483a", "92ad59")
for i in range(6):
    plume(
        p,
        0.2 + i * 0.54,
        0.092,
        -0.146 - 0.096 * (i % 2),
        ["43673b", "8aa54b", "356551"][i % 3],
        "d5c872",
        0.062,
    )
for i in range(5):
    a = 2 * pi * i / 5
    p.ball(
        "f4debe",
        0.126 + 0.034 * sin(a),
        0.085 + 0.034 * cos(a),
        0.104,
        0.025,
        0.026,
        0.012,
        8,
    )
p.ball("f6aa4b", 0.126, 0.085, 0.116, 0.024, 0.024, 0.019)
p = cap("Frostblade", midnight, silver)
crown(p, silver, "5fbbcb")
for i in range(5):
    plume(p, 0.35 + i * 0.6, 0.061, -0.154 + 0.023 * (i % 2), "355778", silver, 0.049)
roundel(p, 0.062, -0.014, 0.188, "67d6e3")
p = cap("FieldAlchemist", hide, brass)
studs(p, brass)
for i, c in enumerate(["55aaa4", "d59e49", "64899b"]):
    a = 0.17 + i * 0.58
    x = 0.054 + 0.178 * sin(a)
    z = 0.178 * cos(a)
    p.loft(
        [brass, c, c, brass, "ae7346"],
        [
            (x, y, z, r, r)
            for y, r in [
                (-0.136, 0.026),
                (-0.124, 0.038),
                (-0.034, 0.038),
                (-0.018, 0.019),
                (-0.003, 0.023),
                (0.013, 0.019),
            ]
        ],
        12,
    )
    p.trim(hide, x, -0.082, z, 0.038, 0.038, 0.009)
p = cap("EmberMage", "6e2c28", gold)
for i in range(5):
    plume(p, 0.28 + i * 0.62, 0.08, -0.27 + 0.046 * (i % 2), "91351f", brass, 0.064)
crown(p, brass, "df6b21")
p = cap("Springkeeper", "4d8685", "d4bd8c")
for i in range(6):
    plume(
        p, 0.21 + i * 0.55, 0.082, -0.171 - 0.052 * (i % 2), "98c2ba", "f0e0c2", 0.055
    )
roundel(p, 0.06, 0.004, 0.17, "529a97")
p = cap("MillWarden", steel, brass)
studs(p, gold)
roundel(p, 0.087, 0.012, 0.155, midnight)
for i in range(8):
    a = i * pi / 4
    p.thread(
        brass,
        [(0.087, 0.012, 0.19), (0.087 + 0.047 * cos(a), 0.012 + 0.047 * sin(a), 0.177)],
        0.004,
    )
p = cap("DuskKnight", shade, silver, 1.16)
crown(p, steel, "76608f")
roundel(p, 0.084, 0.012, 0.179, "846ba8")
# The overlapping shells form the entire shoulder. A second dome inside
# would poke through the top plate and interrupt the forged facets.
p = Part("Stonebreaker", (0, 0, 0))
for j in range(3):
    y = 0.087 - j * 0.068
    r = 0.226 - 0.014 * j
    p.loft(
        [brass, steel, shade, steel, brass, shade],
        [
            (0.045, y + h, 0, w, w * 0.94)
            for h, w in [
                (-0.098, r),
                (-0.084, r),
                (-0.047, r - 0.014),
                (-0.014, r - 0.042),
                (0.037, r - 0.098),
                (0.045, r - 0.105),
                (0.068, 0.048),
            ]
        ],
        16,
    )
    for i in range(1, 8, 2):
        a = i * pi / 8
        p.ball(
            gold,
            0.045 + (r - 0.005) * sin(a),
            y - 0.068,
            (r - 0.005) * cos(a) * 0.94,
            0.009,
            0.009,
            0.009,
            6,
        )
# The oath crest echoes the four rays on the moving shield seal.
p = cap("Oathkeeper", silver, gold, 1.1)
for j in range(5):
    plume(p, 0.46 + j * 0.56, 0.092, -0.16 - 0.041 * (2 - abs(j - 2)), silver, brass)
roundel(p, 0.065, 0.02, 0.183, "813a2b")
for j in range(8):
    a = j * pi / 4
    length = 0.042 if j % 2 else 0.072
    p.thread(
        gold,
        [(0.065, 0.02, 0.221), (0.065 + length * cos(a), 0.02 + length * sin(a), 0.206)],
        [0.009, 0.001],
        5,
    )

# Overlapping bars and a raised bridge across the shoulder.
p = cap("Ironbound", shade, brass, 1.13)
for z in (-0.068, 0, 0.068):
    p.thread(
        steel,
        [(0.012, 0.111, z), (0.113, 0.155, z), (0.201, 0.077, z),
         (0.233, -0.084, z), (0.216, -0.172, z)],
        [0.024, 0.034, 0.037, 0.034, 0.009],
        6,
    )
    p.ball(brass, 0.254, -0.062, z, 0.017, 0.018, 0.017, 7)
studs(p, brass, 0.184)

# Three strings held by a bent brass yoke over a short red pleated cape.
p = cap("Skald", "773a39", brass, 1.05)
for i in range(5):
    plume(p, 0.55 + 0.54 * i, 0.058, -0.158 - i * 0.025, "733435", "c1975b")
p.thread(brass, [(0.018, 0.078, 0.158), (0.038, -0.042, 0.181),
                 (0.092, -0.076, 0.181), (0.15, -0.012, 0.179),
                 (0.174, 0.117, 0.146)], 0.012, 7)
p.thread(gold, [(0.021, 0.049, 0.166), (0.164, 0.078, 0.16)], 0.009, 6)
for j in range(3):
    x = 0.056 + j * 0.032
    p.thread(gold, [(x, -0.061 + abs(j - 1) * 0.017, 0.186),
                    (x, 0.056 + j * 0.007, 0.165)], 0.0035, 5)

def segmented_guard(name, bands, facets, face, edge, lining):
    p = Part(name, (0, 0, 0))
    for j in range(bands):
        height = -0.123 + 0.163 * j / bands
        width = 0.192 - 0.023 * j / bands
        rise = 0.163 / bands
        p.loft(
            [shade, edge, face, face, shade],
            [
                (0.046, height + dy, 0, width * w, width * d)
                for dy, w, d in [
                    (0, 1, 0.99),
                    (0.008, 1.03, 1.01),
                    (0.018, 1.02, 1),
                    (rise, 0.94, 0.94),
                    (rise + 0.025, 0.87, 0.87),
                    (rise + 0.032, 0.71, 0.76),
                ]
            ],
            facets,
            lambda v, a, k: (
                v[0] + 0.063 * max(0, -sin(a)),
                v[1] - 0.048 * max(0, sin(a)) * (1 - k / 5),
                v[2],
            ),
        )
    p.loft(
        [face, edge, lining, face, edge],
        [
            (0.039, -0.005, 0, 0.168, 0.166),
            (0.043, 0.046, 0, 0.157, 0.155),
            (0.048, 0.057, 0, 0.16, 0.157),
            (0.054, 0.086, 0, 0.144, 0.146),
            (0.049, 0.139, 0, 0.086, 0.092),
            (0.048, 0.15, 0, 0.061, 0.072),
        ],
        facets,
    )
    for side in (-1, 1):
        for i in range(3):
            a = (i + 1) * pi / 5
            p.ball(edge, 0.046 + 0.163 * cos(a), 0.018, side * 0.162 * sin(a),
                   0.009, 0.011, 0.01, 6)
    return p


p = segmented_guard("FoundryOath", 3, 8, steel, gold, shade)
for z in (-0.059, 0.059):
    p.thread(
        brass,
        [(-0.034, 0.11, z), (0.003, 0.169, z), (0.131, 0.169, z),
         (0.198, 0.102, z), (0.21, 0.03, z)],
        [0.009, 0.017, 0.021, 0.02, 0.01], 4,
    )
p.ball(brass, 0.046, -0.011, 0.18, 0.071, 0.069, 0.029, 4)
p.ball(silver, 0.046, -0.011, 0.201, 0.045, 0.045, 0.024, 4)

p = segmented_guard("HearthOath", 2, 12, shade, brass, "a53c20")
for index in range(5):
    a = (index - 2) * 0.53
    x, z = cos(a), sin(a)
    height = 0.254 - 0.037 * abs(index - 2)
    p.loft(
        [shade, gold, shade, steel],
        [
            (0.045 + x * r, h, z * r, w, w)
            for h, r, w in [
                (0.016, 0.104, 0.034), (0.102, 0.138, 0.05),
                (0.116, 0.143, 0.05), (height - 0.038, 0.16, 0.035),
                (height, 0.183, 0.012),
            ]
        ],
        6,
    )
roundel(p, 0.049, -0.002, 0.183, "b23719")

p = segmented_guard("CloisterOath", 1, 24, brass, gold, "462646")
for i in range(7):
    plume(p, 0.19 + 0.46 * i, 0.079, -0.18 - 0.092 * sin(pi * i / 6),
          shade if i % 2 else steel, gold, 0.055)
for side in (-1, 1):
    p.thread(
        gold,
        [(0.13, -0.021, side * 0.152), (0.144, 0.08, side * 0.132),
         (0.118, 0.157, side * 0.082), (0.061, 0.194, 0.0)],
        [0.009, 0.024, 0.019, 0.008], 7,
    )
roundel(p, 0.03, 0.005, 0.175, "603b70")

p = cap("GladeWatch", "31635b", brass, 1.02)
for i in range(6):
    a = 0.09 + i * 0.52
    plume(p, a, 0.108, -0.119 - 0.077 * sin(a), "437464", gold, 0.068)
roundel(p, 0.043, 0.042, 0.151, "318886")

p = cap("RootWatch", hide, brass)
for i in range(5):
    a = 0.14 + 0.68 * i
    p.thread(
        russet if i % 2 else hide,
        [
            (0.059 + r * sin(a + turn), y, r * cos(a + turn))
            for r, turn, y in [
                (0.186, -0.1, -0.195), (0.174, 0.025, -0.076),
                (0.164, 0.075, 0.01), (0.129, 0.16, 0.08),
                (0.061, 0.34, 0.129), (0.014, 0.52, 0.135),
            ]
        ],
        [0.004, 0.037, 0.039, 0.034, 0.031, 0.014], 7,
    )
    plume(p, a + 0.245, 0.137, -0.087 - 0.063 * (i % 2), "405631", brass, 0.053)
roundel(p, 0.04, 0.01, 0.18, "80963b")

p = segmented_guard("QuarryWatch", 2, 12, steel, silver, shade)
for height in (-0.052, 0.012):
    p.thread(
        brass,
        [(-0.026, height + 0.051, 0.167), (0.045, height, 0.198),
         (0.127, height + 0.051, 0.167)],
        0.011, 4,
    )

p = cap("RimePinion", "283d51", silver)
for i in range(8):
    a = 0.13 + i * 0.41
    length = 0.116 + 0.126 * sin(a) + 0.026 * (i % 2)
    plume(p, a, 0.073, -length, ("435776", "77959d")[i % 2], silver, 0.051)
for i in range(5):
    plume(p, 0.39 + i * 0.6, 0.112, -0.079 - 0.023 * (i % 2),
          "c4dfe0" if i % 2 == 0 else "9cbccd", steel, 0.062)
p.thread(
    brass, [(0.006, 0.019, 0.16), (0.061, 0.036, 0.18),
            (0.152, 0.031, 0.14), (0.206, 0.018, 0.031)],
    0.009, 6,
)
roundel(p, 0.062, 0.002, 0.193, "368397")

p = cap("ReefIce", "195565", silver)
for tier in range(2):
    y = -0.103 + tier * 0.064
    radius = 0.191 - tier * 0.014
    p.loft(
        [silver, "6fb5ba" if tier else "277987", "3a879a", midnight],
        [
            (0.052, y + rise, 0., radius * w, radius * w)
            for rise, w in [(0., 1.), (0.01, 1.01), (0.061, 0.94),
                            (0.106, 0.77), (0.124, 0.44)]
        ],
        48,
        lambda v, a, j: (
            v[0] + 0.064 * max(0., -sin(a)),
            v[1] + (0.019 * cos(8 * a) - 0.027 * sin(a)) * (1. - j / 4),
            v[2],
        ),
    )
for i in range(5):
    a = 0.28 + i * 0.64
    p.thread(
        silver,
        [(0.052 + r * sin(a), h, r * cos(a))
         for h, r in [(0.008, 0.18), (0.073, 0.136), (0.115, 0.069),
                      (0.121, 0.022)]],
        [0.003, 0.009, 0.008, 0.003], 5,
    )
p.ball(brass, 0.053, -0.029, 0.174, 0.048, 0.048, 0.017, 12)
p.ball("f6dda4", 0.053, -0.029, 0.19, 0.036, 0.036, 0.034, 12)

p = cap("LedgerIce", midnight, silver)
for i in range(3):
    x = 0.099 + i * 0.038
    z = 0.063 - i * 0.062
    peak = 0.288 - i * 0.047
    p.loft(
        [steel, silver, "778bb6", "afcdea", "e1f9fb"],
        [(x, -0.005, z, 0.032, 0.041),
         (x + 0.012, 0.071, z, 0.037, 0.048),
         (x + 0.016, 0.085, z, 0.037, 0.048),
         (x + 0.029, peak - 0.066, z - 0.018, 0.028, 0.04),
         (x + 0.036, peak - 0.04, z - 0.025, 0.024, 0.033),
         (x + 0.049, peak, z - 0.053, 0.002, 0.003)],
        5,
    )
for i in range(3):
    x = 0.045 + i * 0.061
    z = 0.166 - i * 0.017
    y = -0.195 + i * 0.028
    p.loft(
        [silver, "464b75", silver],
        [(x, y, z, 0.003, 0.003), (x, y + 0.035, z, 0.034, 0.014),
         (x, 0.004, z - 0.009, 0.032, 0.012), (x, 0.031, z - 0.021, 0.015, 0.009)],
        4,
    )
    p.thread(silver, [(x, y + 0.041, z + 0.014), (x, -0.026, z + 0.005)],
             [0.002, 0.005], 4)

for p in parts:
    # Keep the arm socket and the sleeve clearance fixed. Draw in the
    # outer edge and let it follow the slope of the upper arm.
    for v in p.vertices:
        outward = max(0, v.x - 0.075)
        v.x -= outward * (0.23 if p.name == "Stonebreaker" else 0.18)
        v.z -= outward * (0.32 if p.name == "Stonebreaker" else 0.23)
    p.build()
bpy.ops.export_scene.gltf(
    filepath=str(OUT / "career_mantles.glb"),
    export_format="GLB",
    export_animations=False,
    export_yup=True,
    export_vertex_color="ACTIVE",
)

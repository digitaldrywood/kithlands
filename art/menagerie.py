"""Anatomical variations for the nine contract elites.

Blender -b --factory-startup --python-exit-code 1 -P art/menagerie.py
Only additional geometry ships. Author in rest space, export in bone space.
Regenerate after any change to contract livery keys.
"""

import json
import sys
from math import cos, sin, tau, pi
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import Piece, X, Y, Z, V, blend, emit, parts
from reliquary import band, finish, studs, fit_cowl, NECK

data = Path(__file__).resolve().parents[1] / "shared/field_contracts.json"
livery = {
    c["id"]: s["livery"]
    for c in json.loads(data.read_text())
    for s in c["stages"]
    if s.get("livery")
}
finish("Chased bronze", "ffd06b", 0.35, 0.46)
gold, iron, bone, sable = "e8bf76", "3e4053", "fff3cc", "201623"


def part(region, name, pivot, bone="Beast"):
    return Piece(f"E{livery[region]}_{bone}_{name}", pivot)


def taper(p, rows, root, tip, m=0, n=9):
    p.sweep(
        [(pos, w, d) for pos, w, d in rows],
        lambda j, a, v: blend(
            root, tip, (j / (len(rows) - 1)) ** 1.5 + 0.09 * cos(4 * a)
        ),
        n,
        m,
    )


def frond(p, base, reach, normal, w, dark, light):
    # Folded vanes with a projecting midrib.
    v = V(reach)
    out = V(normal).normalized()
    side = v.cross(out).normalized()
    center = V(base)
    prev = None
    for i in range(8):
        u = i / 7
        bow = sin(u * pi)
        pt = center + v * u + out * (0.9 * w * bow)
        row = []
        for j in range(-2, 3):
            t = j * 0.5
            r = (
                pt
                + side * w * t * (0.06 + bow**0.72)
                - out * w * (abs(t) * 0.6 + 0.19 * int(j != 0))
            )
            row.append(
                p.vert(
                    r,
                    blend(
                        dark,
                        light,
                        0.18 + 0.66 * u + 0.19 * int(j == 0) - 0.14 * abs(t),
                    ),
                )
            )
        if prev:
            for j in range(4):
                p.face(0, prev[j], prev[j + 1], row[j + 1], row[j])
        prev = row


def duchess():
    head = part("alden", "Comb", (0, 1.2, 0.1), "Flitter")
    for s in [-1, 1]:
        for i in range(5):
            frond(
                head,
                (s * 0.092, 1.13 - i * 0.027, 0.115),
                (s * (0.245 - 0.023 * i), 0.07 - 0.057 * i, -0.128),
                (s * 0.27, 0, 1),
                0.049,
                "45152f",
                "e6b6a9",
            )
        fan = part("alden", "Twitch" + str(s + 1), (s * 0.066, 1.25, 0.13), "Flitter")
        for j in range(4):
            frond(
                fan,
                fan.pivot,
                (s * (0.072 + j * 0.052), 0.37 - j * 0.035, -0.18),
                (0, 0.2, 1),
                0.032,
                "542035",
                "ea9b99",
            )
        taper(
            head,
            [
                ((s * 0.041, 1.25, 0.2), 0.035, 0.022),
                ((s * 0.084, 1.36, 0.185), 0.024, 0.021),
                ((s * 0.146, 1.44, 0.104), 0.011, 0.012),
                ((s * 0.163, 1.455, 0.031), 0.002, 0.002),
            ],
            "602a23",
            gold,
            1,
        )
    head.oval(gold, (0, 1.29, 0.204), 0.04, 0.07, 0.023, 10, 1)
    head.oval(bone, (0, 1.292, 0.222), 0.021, 0.032, 0.013, 8, 2)


def collectors():
    # Furnace chimney, copper bellows hood and heat vents.
    hood = part("rook", "Furnace", (0, 1, 0.04), "Cowl")
    taper(
        hood,
        [
            ((0, 1.25, 0.015), 0.325, 0.324),
            ((0, 1.39, 0.001), 0.33, 0.314),
            ((0, 1.59, -0.083), 0.24, 0.303),
            ((0, 1.638, -0.12), 0.168, 0.29),
            ((0, 1.65, -0.12), 0.012, 0.012),
        ],
        sable,
        "a45737",
        1,
        24,
    )
    for y in [1.27, 1.39]:
        band(hood, "be7142", (0, y, 0.012), 0.33, 0.324, 0.016)
    for i in range(13):
        a = tau * i / 13
        hood.oval(
            gold,
            (0.33 * cos(a), 1.33, 0.012 + 0.325 * sin(a)),
            0.009,
            0.042,
            0.011,
            6,
            2,
        )
    flues = part("rook", "Flues", (0, 0.71, -0.31))
    for s in [-1, 1]:
        x = s * 0.26
        flues.line(iron, (x, 0.68, -0.31), (x, 1.41, -0.39), 0.145, 0.106, 14, 1)
        for k in range(3):
            band(
                flues, "be7142", (x, 1.36 - k * 0.105, -0.39), 0.11, 0.109, 0.017, n=16
            )
        flues.oval(gold, (x, 1.41, -0.39), 0.086, 0.016, 0.086, 10, 2)
        taper(
            hood,
            [
                ((s * 0.21, 1.43, -0.1), 0.107, 0.137),
                ((s * 0.375, 1.5, -0.107), 0.099, 0.112),
                ((s * 0.445, 1.66, -0.16), 0.074, 0.076),
                ((s * 0.423, 1.781, -0.22), 0.031, 0.033),
                ((s * 0.367, 1.87, -0.206), 0.003, 0.003),
            ],
            "381c16",
            "ef9a4e",
            1,
        )
    # Quarry lamp with ribbed guard and flared safety helmet.
    hat = part("brin", "Lamp", (0, 1.29, 0), "Cowl")
    taper(
        hat,
        [
            ((0, 1.281, -0.015), 0.363, 0.399),
            ((0, 1.32, -0.038), 0.45, 0.458),
            ((0, 1.359, -0.029), 0.341, 0.366),
            ((0, 1.55, -0.094), 0.291, 0.363),
            ((0, 1.648, -0.119), 0.186, 0.206),
            ((0, 1.67, -0.121), 0.026, 0.026),
        ],
        "865026",
        gold,
        1,
        30,
    )
    studs(hat, (0, 1.395, -0.035), 0.341, 0.367, 0.018, 18)
    for z, r, col in [(0.324, 0.163, sable), (0.392, 0.125, gold), (0.45, 0.094, iron)]:
        hat.line(col, (0, 1.485, z - 0.089), (0, 1.485, z), r, r, 24, 1)
        band(hat, gold, (0, 1.485, z), r, r, 0.011, vertical=True)
    hat.oval(bone, (0, 1.485, 0.45), 0.082, 0.082, 0.04, 16, 2)
    for i in [-1, 0, 1]:
        hat.line(iron, (i * 0.047, 1.403, 0.488), (i * 0.047, 1.567, 0.488), 0.006, m=1)
    # Feathered half-mask.
    mask = part("vara", "Visor", (0, 1.18, 0.21), "Cowl")
    for s in [-1, 1]:
        pt = V((s * 0.121, 1.177, 0.34))
        mask.line(
            sable,
            (s * 0.008, 1.208, 0.368),
            (s * 0.052, 1.198, 0.359),
            0.015,
            0.02,
            7,
            1,
        )
        mask.line(
            sable, (s * 0.19, 1.177, 0.327), (s * 0.266, 1.229, 0.14), 0.023, 0.016, 6
        )
        mask.line(
            gold, (s * 0.21, 1.183, 0.332), (s * 0.276, 1.231, 0.14), 0.009, 0.009, 6, 1
        )
        band(mask, sable, pt, 0.099, 0.068, 0.029, vertical=True)
        band(mask, gold, pt + Z * 0.025, 0.097, 0.064, 0.007, vertical=True)
        for i in range(4):
            frond(
                mask,
                pt + X * s * 0.08,
                (s * (0.18 + i * 0.018), 0.223 - i * 0.076, -0.125),
                (s * 0.44, 0, 1),
                0.058,
                "2a1437",
                "d184a3",
            )
        mask.oval(gold, pt + V((s * 0.106, 0, 0.022)), 0.026, 0.033, 0.017, 8, 1)
    plume = part("vara", "Plume", (0.16, 1.38, 0.185), "Cowl")
    for j in range(6):
        frond(
            plume,
            plume.pivot,
            (-0.131 + j * 0.115, 0.597 - j * 0.047, -0.325),
            (0, 0.2, 1),
            0.08,
            "4d1a45",
            "c292de" if j % 2 else gold,
        )


def blooms():
    for j in range(2):
        petals = part("mira", "Flower" + str(j), (0, 0.617, -0.06))
        for i in range(9):
            a = tau * (i + 0.5 * j) / 9
            v = X * cos(a) + Z * sin(a)
            frond(
                petals,
                petals.pivot + v * 0.157,
                v * (0.427 - 0.22 * j) + Y * (0.184 + 0.29 * j + 0.073 * sin(a * 4)),
                Y - v * (0.77 + j),
                0.151 - 0.045 * j,
                "7c162e",
                "ffa491" if j else "f17392",
            )
    seeds = part("mira", "Seeds", (0, 0.71, -0.061))
    for i in range(14):
        a = i * 2.4
        v = X * cos(a) + Z * sin(a)
        tip = seeds.pivot + v * (0.037 * i**0.63) + Y * (0.32 - 0.012 * i)
        seeds.line("be4c21", seeds.pivot, tip, 0.017, 0.008)
        seeds.oval(gold, tip, 0.026, 0.052, 0.03, 7, 1)
    # Reflective droplets rising between fluid tendrils.
    for s in [-1, 1]:
        spill = part("fenn", "Liquid" + str(s + 1), (s * 0.23, 0.52, 0))
        for i in range(4):
            z = -0.279 + i * 0.149
            h = 0.83 + 0.216 * cos(i * 2 + s)
            taper(
                spill,
                [
                    ((s * 0.24, 0.35, z), 0.164, 0.14),
                    ((s * 0.403, 0.502, z), 0.124, 0.11),
                    ((s * 0.532, 0.57, z), 0.074, 0.068),
                    ((s * 0.635, h, z), 0.028, 0.029),
                    ((s * 0.616, h + 0.063, z), 0.009, 0.009),
                ],
                "235675",
                "c1edff",
                1,
            )
            spill.oval("c9f4ff", (s * 0.596, h + 0.126, z), 0.059, 0.071, 0.059, 10, 1)
        for i in range(5):
            spill.oval(
                "bde8ff",
                (s * (0.19 + 0.096 * i), 0.84 + 0.227 * sin(pi * i / 6), -0.145),
                0.035,
                0.044,
                0.034,
                8,
                1,
            )
    moon = part("oren", "Crescent", (0, 0.588, -0.027))
    for s in [-1, 1]:
        rows = []
        for k in range(22):
            a = k * 0.129
            w = 0.149 * (1 - (k / 21) ** 1.8) + 0.002
            rows.append(
                ((s * 0.404 * sin(a), 0.96 - 0.37 * cos(a), -0.056), w, w * 0.91)
            )
        taper(moon, rows, "583565", "f0dfff", 1, 14)
        for j in range(5):
            frond(
                moon,
                (s * 0.24, 0.438, -0.187),
                (s * (0.197 + 0.062 * j), 0.498 - 0.12 * j, -0.06),
                (0, 0, 1),
                0.08,
                "372657",
                "9876c2",
            )
    pearl = part("oren", "Pearl", (0, 1, -0.04))
    pearl.oval("e2c2ff", pearl.pivot, 0.137, 0.137, 0.137, 20, 1)
    band(pearl, gold, pearl.pivot, 0.177, 0.177, 0.012, vertical=True)


def guardians():
    for s in [-1, 1]:
        head = part("kest", "Rack" + str(s + 1), (0, 1.15, 0.741), "Snout")
        for i in range(6):
            head.lock(
                (s * 0.13, 1.08 - i * 0.045, 0.706),
                (s * 0.232, -0.141, -0.282),
                (s * 0.9, -0.1, 0.8),
                0.082,
                bone,
                "637689",
            )
        points = [
            (0.082, 1.168, 0.791),
            (0.152, 1.339, 0.81),
            (0.341, 1.467, 0.711),
            (0.446, 1.554, 0.537),
            (0.55, 1.586, 0.272),
            (0.501, 1.702, 0.115),
        ]
        trunk = [
            (V((s * x, y, z)), 0.058 - 0.011 * j, 0.052 - 0.01 * j)
            for j, (x, y, z) in enumerate(points)
        ]
        taper(head, trunk, "755445", bone, 1)
        for j in [1, 2, 3, 4]:
            p, w, d = trunk[j]
            taper(
                head,
                [
                    (p, w, d),
                    (p + V((s * 0.033, 0.127, 0.044)), 0.022, 0.019),
                    (
                        p + V((s * 0.012, 0.24 + 0.049 * sin(j * 5), -0.024)),
                        0.002,
                        0.002,
                    ),
                ],
                "937764",
                bone,
                1,
            )
        # Bronze votive face guard and layered night feathers.
        visor = part("sol", "Mask" + str(s + 1), (0, 1.154, 0.831), "Snout")
        for j in range(6):
            frond(
                visor,
                (s * 0.178, 1.086 - 0.034 * j, 0.728),
                (s * (0.29 - 0.026 * j), 0.405 - 0.167 * j, -0.388),
                (s, 0, 1),
                0.095,
                "19213a",
                "638bb2",
            )
        taper(
            visor,
            [
                ((s * 0.036, 1.088, 1.037), 0.033, 0.041),
                ((s * 0.056, 1.18, 0.9), 0.078, 0.066),
                ((s * 0.091, 1.29, 0.748), 0.082, 0.064),
                ((s * 0.081, 1.317, 0.553), 0.059, 0.042),
            ],
            "745339",
            gold,
            1,
        )
        for i in range(3):
            visor.oval(
                gold,
                (s * 0.131, 1.214 + i * 0.034, 0.886 - i * 0.052),
                0.018,
                0.019,
                0.018,
                7,
                1,
            )
        skirt = part("sol", "Vane" + str(s + 1), (s * 0.212, 1, 0.294))
        for i in range(9):
            frond(
                skirt,
                (s * 0.156, 0.94, 0.35 - 0.109 * i),
                (s * 0.203, 0.43 - 0.038 * i, -0.412),
                (s, 1, 0),
                0.096,
                "19213a",
                gold if i % 3 == 0 else "497aa1",
            )


duchess()
collectors()
blooms()
guardians()
for p in parts:
    if p.name.split("_")[1] == "Cowl":
        fit_cowl(p)
    pivot = {
        "Cowl": NECK,
        "Snout": (0, 0.97, 0.47),
        "Flitter": (0, 0, 0),
        "Beast": (
            (0, 0.6, 0)
            if p.name.split("_")[0][1:] in [livery[k] for k in ["rook", "brin", "vara"]]
            else (0, 0.68, 0) if p.name.startswith("E" + livery["sol"]) else (0, 0, 0)
        ),
    }
    p.pivot -= V(pivot[p.name.split("_")[1]])
emit("menagerie")

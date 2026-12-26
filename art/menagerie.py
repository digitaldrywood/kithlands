"""Anatomical variations for contract elites, chronicle guards, hunts and locks.

Blender -b --factory-startup --python-exit-code 1 -P art/menagerie.py
Only additional geometry ships. Author in rest space, export in bone space.
Regenerate after any change to contract, patrol, hunt, chronicle, Far Roads or Ninth Lock livery.
"""

import json
import sys
from math import cos, pi, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import Piece, V, X, Y, Z, blend, emit, parts
from reliquary import NECK, band, finish, fit_cowl, profile, studs
from starter_hounds import hounds, rare_hounds
from starter_marsh import marsh, rare_marsh
from starter_raiders import raiders, rare_raiders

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


def drowned_wax():
    foes = json.loads(data.with_name("field_ninth_lock.json").read_text())["foes"]
    color = foes["lock_ink"]["livery"]
    wax = Piece(f"E{color}_Beast_Seal", (0, 0, 0))
    for x, z, top, radius in (
        (-0.402, -0.063, 0.712, 0.144),
        (-0.324, -0.292, 0.591, 0.117),
        (0.419, -0.157, 0.681, 0.132),
        (0.493, 0.046, 0.506, 0.096),
        (0.119, -0.442, 0.612, 0.123),
    ):
        base = V((x, top, z))
        taper(
            wax,
            [
                (base * 0.81 - Y * 0.34, radius * 1.5, radius * 1.3),
                (base - Y * 0.15, radius, radius),
                (base - Y * 0.032, radius * 1.05, radius),
                (base, radius * 0.84, radius * 0.87),
            ],
            "8f461e",
            "fff0ab",
            0,
            12,
        )
        wax.oval("a46029", base, radius * 0.57, 0.007, radius * 0.57, 10)
        tip = base + V((x * 0.057, 0.049, -0.008))
        wax.line("332322", base, tip, 0.012, 0.009)
        wax.line("492e22", tip, tip + V((x * 0.041, 0.005, 0.008)), 0.009, 0.006)
        for j in range(5):
            angle = tau * j / 5 + z
            out = X * cos(angle) + Z * sin(angle)
            start = base + out * radius * 0.78
            end = start + out * radius * 0.21 - Y * (0.142 + 0.08 * sin(j * 4 + x * 7))
            taper(
                wax,
                [
                    (end - Y * 0.026, 0.007, 0.007),
                    (end, 0.033, 0.031),
                    (end.lerp(start, 0.46) + out * 0.018, 0.024, 0.022),
                    (start - Y * 0.027, 0.047, 0.046),
                    (start, 0.028, 0.021),
                ],
                "d99238",
                "fff4b9",
                0,
                6,
            )
    for side in (-1, 1):
        center = V((side * 0.43, 0.362, 0.276))
        normal = V((side * 0.51, 0.12, 0.85)).normalized()
        wax.line("7a2220", center - normal * 0.089, center, 0.119, 0.149, 12)
        wax.line("cf3922", center, center + normal * 0.028, 0.149, 0.14, 12, 1)
        face = center + normal * 0.04
        wax.line("821c1d", center, face, 0.12, 0.105, 12)
        bow = face + Y * 0.029
        wax.line(gold, bow, bow + normal * 0.013, 0.04, 0.041, 9, 1)
        wax.line(gold, face - Y * 0.07, face + Y * 0.024, 0.033, 0.012, 7, 1)


def wild_marks():
    """Nine coats keyed by the same shared data used by field_hide.gd."""

    def read(name):
        return json.loads(data.with_name("field_" + name + ".json").read_text())

    chronicles = read("chronicles")
    hunts = {h["id"]: h for h in read("hunts")["targets"]}
    locks = read("ninth_lock")["foes"]
    records = {**chronicles, **hunts, **locks}
    anchors = {
        "Flitter": (0, 0, 0),
        "WingL": (-0.087, 1.09, 0),
        "WingR": (0.087, 1.09, 0),
        "Beast": (0, 0.68, 0),
        "Snout": (0, 0.97, 0.47),
    }

    def mount(key, joint):
        color = records[key]["livery"]
        if color in livery.values():
            raise ValueError("Duplicate contract marking " + color)
        return Piece(f"E{color}_{joint}_Still", anchors[joint])

    def shard(mesh, at, direction, width, shadow, tip):
        p, v = V(at), V(direction)
        mesh.sweep(
            [
                (p, width * 0.63, width * 0.6),
                (p + v * 0.27, width, width * 0.79),
                (p + v * 0.77, width * 0.69, width * 0.51),
                (p + v, 0.002, 0.002),
            ],
            lambda i, a, x: blend(shadow, tip, i * 0.24 + 0.16 * cos(a * 2)),
            5,
            1,
        )

    def petal(mesh, p, v, width, rim, root):
        # Cup a rounded edge around the central fold.
        edge = v.cross(Z).normalized() * width
        prev = None
        for t, w in [(0, 0.24), (0.45, 0.92), (0.83, 0.75), (1, 0.18)]:
            q = p + v * t + Z * (width * (0.86 * t * t - 0.42 * t))
            row = [
                mesh.vert(
                    q + edge * j * w + Z * (width * 0.38 * w * abs(j)),
                    blend(root, rim, 0.1 + 0.51 * t + 0.25 * abs(j)),
                )
                for j in (-1, 0, 1)
            ]
            if prev:
                for j in range(2):
                    mesh.face(0, prev[j], prev[j + 1], row[j + 1], row[j])
            prev = row

    first = len(parts)
    echo = mount("mira", "Flitter")
    hush = mount("oren", "Flitter")
    mother = mount("tomb", "Flitter")
    crown = mount("rime_pack2", "Flitter")
    ink = mount("lock_moth", "Flitter")
    quarry = mount("brin", "Beast")
    thicket = mount("kest", "Beast")
    widow = mount("brine_pack2", "Snout")
    keel = mount("lock_biter", "Beast")
    for s, side in [(-1, "L"), (1, "R")]:
        # The listening blossom opens around the ear, clear of the eyes.
        for i in range(6):
            a = 0.61 * i - 1.26
            p = V((s * 0.104, 1.126 + 0.033 * i, 0.083))
            v = V((s * 0.29 * cos(a), 0.34 * sin(a), -0.08 + 0.032 * i))
            petal(echo, p, v, 0.092, "ece5c4", "263c31")
            echo.lock(p + Z * 0.021, v * 0.68, Z, 0.023, "bc8558", "684133")
        # Paired trailing moon reeds. The tassels follow the flying torso.
        for i in range(4):
            p = V((s * 0.042, 0.925, -0.074))
            v = V((s * (0.14 + 0.083 * i), -0.79 + 0.128 * i, -0.394 + 0.04 * i))
            hush.lock(p, v, Z, 0.083, "716396", "271d46")
            hush.lock(p + Z * 0.019, v * 0.87, Z, 0.046, "b6d6de", "524586")
        for i in range(4):
            hush.lock(
                (s * 0.09, 1.12 - 0.043 * i, 0.09),
                (s * 0.146, -0.178, -0.079),
                Z,
                0.055,
                "c2c7eb",
            )
        # Mother of Echoes. Broad folded listening cups and a split,
        # scalloped second membrane hinged directly to each wing.
        for i in range(5):
            a = 0.4 * i
            petal(
                mother,
                V((s * 0.084, 1.21, 0.079)),
                V((s * (0.04 + 0.29 * sin(a)), 0.395 * cos(a), -0.21)),
                0.104,
                "ab7691",
                "391729",
            )
        wing = mount("tomb", "Wing" + side)
        for j, (x, y, z) in enumerate(
            [
                (0.246, 0.804, -0.281),
                (0.4, 1.04, -0.15),
                (0.55, 0.853, -0.357),
                (0.69, 1.12, -0.11),
                (0.834, 1.002, -0.344),
            ]
        ):
            v = V((s * (0.095 + j * 0.033), -0.342 if j in (0, 3) else -0.247, -0.28))
            p = V((s * x, y, z))
            # Continue the veins into the wing rather than touching only
            # the moving membrane's free edge.
            rib = V((s * 0.498, 1.441, 0.161)).lerp(p, 0.65)
            wing.lock(rib, p + v - rib, Z, 0.149, "954564", "301531")
            wing.lock(rib + Z * 0.062, p + v * 0.89 - rib, Z, 0.026, "cd8975", "783657")
        # Cloudbreak frost accretes in branching facets.
        for i in range(3):
            p = V((s * (0.03 + 0.041 * i), 1.242, 0.1))
            v = V((s * (0.113 + 0.096 * i), 0.511 - 0.131 * i, -0.129))
            shard(crown, p, v, 0.059, "244376", "eaffff")
            shard(
                crown,
                p + v * 0.47,
                v * 0.31 + V((s * 0.099, 0, 0)),
                0.038,
                "589aca",
                "efffff",
            )
        crown.lock(
            (s * 0.11, 1.1, 0.133), (s * 0.205, -0.111, -0.062), Z, 0.063, "83cad8"
        )
        # Ink moths trail two pools of dark pigment, edged in parchment.
        stem = V((s * 0.086, 1.237, 0.135))
        for j in range(6):
            a = j * 0.275
            dest = stem + V((s * 0.069 * sin(a), 0.082 * cos(a), -0.018))
            ink.line("eabc7b", stem, dest, 0.014, 0.012, 5)
            ink.lock(stem, (s * 0.098, -0.053, 0.014), Z, 0.032, "b990c4")
            stem = dest
        wing = mount("lock_moth", "Wing" + side)
        for i in range(6):
            p = V((s * (0.27 + 0.101 * i), 1.04 + 0.028 * i, -0.12))
            v = V((s * (i - 2) * 0.082, -0.514 + 0.033 * (i - 2) ** 2, -0.192))
            petal(wing, p, v, 0.121, "583668", "241829")
            wing.lock(p + Z * 0.04, v * 0.88, Z, 0.075, "18172d", "3a2548")
        # Fractured iron seam above a russet hunch.
        for i in range(6):
            z = 0.41 - i * 0.129
            h = 1.058 - 0.035 * i
            p = V((s * 0.114, h, z))
            v = V(
                (
                    s * (0.073 + 0.03 * (i % 2)),
                    0.47 - 0.05 * i + 0.087 * sin(i * 2.8 + s),
                    -0.197,
                )
            )
            shard(quarry, p, v, 0.162 - 0.014 * i, "422a24", "a5704f")
            if s < 0:
                shard(quarry, p - X * s * 0.112, v * 1.08, 0.16, "49352d", "886658")
            quarry.lock(
                p - X * s * 0.01,
                (s * 0.25, -0.21, -0.19),
                V((s, 1, 0)),
                0.147,
                "a8613b",
                "3e261d",
            )
        # Pressed fern fronds sweep back from the runner's shoulders.
        for i in range(3):
            p = V((s * 0.165, 1.002 - i * 0.074, 0.362 - 0.233 * i))
            v = V((s * (0.172 + 0.035 * i), 0.419 - 0.194 * i, -0.737))
            thicket.line("a19950", p, p + v, 0.021, 0.008, 5)
            for j in range(7):
                q = p + v * (j / 7)
                for sign in (-1, 1):
                    thicket.lock(
                        q,
                        v * 0.234 + Y * sign * (0.201 - 0.019 * j),
                        V((s, 0.32, 0.26)),
                        0.067,
                        "a68f47" if j > 4 else "66844b",
                        "2d4028",
                    )
        # Salt-encrusted brows curve out around the cheek veils.
        for j in range(4):
            p = V((s * 0.12, 1.263 - j * 0.031, 0.707 - j * 0.017))
            v = V((s * (0.292 + 0.046 * j), 0.308 - 0.094 * j, -0.299))
            widow.lock(p, v, V((s, 0.08, 0.9)), 0.079, "b6dbde", "466c8c")
            widow.lock(
                p + Z * 0.032, v * 0.812, V((s, 0.09, 0.9)), 0.036, "eee1c1", "98c1c6"
            )
        # Brine fang and long salt-white cheek veils.
        taper(
            widow,
            [
                ((s * 0.104, 1.0, 0.958), 0.046, 0.043),
                ((s * 0.145, 0.9, 1.027), 0.046, 0.04),
                ((s * 0.16, 0.762, 1.071), 0.028, 0.022),
                ((s * 0.127, 0.648, 1.126), 0.002, 0.002),
            ],
            "918276",
            "fff8cb",
            1,
            7,
        )
        for j in range(8):
            p = V((s * 0.16, 1.207 - j * 0.043, 0.71))
            v = V((s * (0.316 - 0.027 * j), -0.53 - 0.025 * j, -0.273 + 0.047 * j))
            widow.lock(p, v, V((s, 0.2, 0.59)), 0.089, "adc5c6", "4c7e97")
            widow.lock(
                p + X * s * 0.036,
                v * 0.85,
                V((s, 0.2, 0.59)),
                0.035,
                "dbdfcd",
                "b8e9f0",
            )
        # A swept dark keel with weathered copper strakes.
        for i in range(6):
            p = V((s * 0.054, 1.064 - 0.021 * i, 0.32 - 0.138 * i))
            v = V((s * 0.028, 0.481 - 0.061 * i, -0.605))
            keel.lock(p, v, X * s, 0.145, "365b63", "122b38")
            keel.lock(p + X * s * 0.072, v * 0.95, X * s, 0.031, "c79854", "643929")
            keel.lock(
                p + X * s * 0.076,
                (s * 0.215, -0.24, -0.325),
                V((s, 1, 0)),
                0.097,
                "3d737f",
                "1c2b39",
            )
    # Piece.vert already subtracts the animated joint's bind position.
    for mesh in parts[first:]:
        mesh.pivot = V((0, 0, 0))


def road_coats():
    regions = json.loads(data.with_name("field_wilderness.json").read_text())["regions"]
    colors = {
        (region["id"], target["kind"]): target["livery"]
        for region in regions
        for target in region["hunt"]["targets"]
    }
    patrols = json.loads(data.with_name("field_world.json").read_text())["patrols"]
    for patrol in patrols:
        if patrol["id"] in ("slate", "mine", "archer", "watch"):
            colors[patrol["id"], patrol["kind"]] = patrol["livery"]
    existing = {p.name.split("_")[0] for p in parts}
    if len(set(colors.values())) != len(colors) or any(
        "E" + color in existing for color in colors.values()
    ):
        raise ValueError("Duplicate patrol livery")

    first = len(parts)

    def joint(region, family, name, origin):
        return Piece(f"E{colors[region, family]}_{name}_Still", origin)

    road_wolves(joint)
    road_bats(joint)
    road_goblins(joint)
    road_oozes(joint)
    quarry_goblins(joint)
    brokenwatch(joint)
    for mesh in parts[first:]:
        mesh.pivot = V((0, 0, 0))


def horn(p, rows, shade, rim, sides=6):
    taper(p, [(v, r, r * 0.82) for v, r in rows], shade, rim, n=sides)


def road_wolves(joint):
    shore = joint("brine", "wolf", "Snout", (0, 0.97, 0.47))
    fin = joint("brine", "wolf", "Beast", (0, 0.68, 0))
    burr = joint("rowan", "wolf", "Snout", (0, 0.97, 0.47))
    mane = joint("rowan", "wolf", "Beast", (0, 0.68, 0))
    for s in (-1, 1):
        across = X * s
        for i in range(5):
            gill = V((s * 0.18, 1.21 - 0.053 * i, 0.70))
            fan = V((s * (0.28 + 0.046 * sin(i)), 0.22 - 0.12 * i, -0.35))
            shore.lock(gill, fan, Z, 0.109, "508779", "1e3b45")
            shore.lock(gill + Z * 0.035, fan, Z, 0.028, "bfb394", "486859")
            spine = V((s * 0.05, 1.08 - 0.038 * i, 0.32 - 0.17 * i))
            keel = V((s * 0.14, 0.53 - 0.065 * i, -0.41))
            fin.lock(spine, keel, across, 0.13, "408385", "163444")
            fin.lock(spine + across * 0.065, keel * 0.98, across, 0.023, "b8c98c")
        horn(
            burr,
            [
                ((s * 0.12, 1.22, 0.75), 0.08),
                ((s * 0.21, 1.42, 0.72), 0.064),
                ((s * 0.40, 1.53, 0.54), 0.046),
                ((s * 0.45, 1.66, 0.28), 0.027),
                ((s * 0.40, 1.76, 0.18), 0.003),
            ],
            "512c24",
            "d9b384",
        )
        for i in range(2):
            base = V((s * (0.21 + 0.19 * i), 1.42 + 0.11 * i, 0.72 - 0.18 * i))
            burr.line("c49362", base, base + Y * 0.23 + Z * 0.07, 0.039, 0.002)
        for i in range(6):
            root = V((s * 0.15, 1.12 - 0.064 * i, 0.38))
            for j in range(3):
                flow = V((s * (0.13 + 0.097 * j), 0.26 - 0.11 * i, -0.48 + 0.11 * j))
                mane.lock(
                    root,
                    flow,
                    across + Y,
                    0.118,
                    ["97532f", "a26536", "ab6934"][j],
                    "47241a",
                )


def road_bats(joint):
    tide = joint("brine", "bat", "Flitter", (0, 0, 0))
    winter = joint("rime", "bat", "Flitter", (0, 0, 0))
    for s, side in [(-1, "L"), (1, "R")]:
        wing_origin = (s * 0.087, 1.09, 0)
        ray = joint("brine", "bat", "Wing" + side, wing_origin)
        flight = joint("rime", "bat", "Wing" + side, wing_origin)
        for i in range(8):
            u = i / 7
            at = V((s * (0.50 + 0.48 * u), 1.43 - 0.07 * u, 0.158 - 0.27 * u))
            flow = V((s * (0.13 + 0.14 * u), -0.44 + 0.29 * u, -0.66 + 0.33 * u))
            flight.lock(
                at, flow, Z + Y, 0.071, "89a5b8" if i % 2 else "7190ad", "253951"
            )
            flight.lock(at + Y * 0.025, flow * 0.47, Z + Y, 0.061, "9cb0b2", "537090")
        for i in range(4):
            base = V((s * 0.093, 1.15 - 0.064 * i, 0.113))
            winter.lock(base, (s * 0.145, -0.09, -0.11), Z, 0.085, "99adb1", "829baa")
            winter.lock(
                (s * 0.09, 1.24, 0.105),
                (s * (0.25 - i * 0.055), 0.17 + 0.053 * i, -0.13),
                Z,
                0.065,
                "759bb3",
                "44617e",
            )
            ray.lock(
                (s * 0.51, 1.42, 0.167),
                (s * (0.312 + 0.13 * i), 0.28 - 0.11 * i, -0.21),
                Z,
                0.081,
                "4c9ea7",
                "19384b",
            )
        horn(
            tide,
            [
                ((s * 0.041, 0.90, -0.02), 0.066),
                ((s * 0.108, 0.78, -0.23), 0.054),
                ((s * 0.154, 0.77, -0.48), 0.037),
                ((s * 0.28, 0.66, -0.79), 0.005),
            ],
            "184053",
            "8dc6bd",
        )
        tide.lock((s * 0.14, 0.77, -0.46), (s * 0.24, -0.14, -0.46), Y, 0.094, "49a4ae")
        for i in range(3):
            tide.lock(
                (s * 0.12, 1.22 - 0.04 * i, 0.14),
                (s * 0.21, 0.13 - 0.083 * i, -0.16),
                Z,
                0.052,
                "a2be96",
                "215568",
            )


def road_goblins(joint):
    beekeeper = joint("rowan", "goblin", "Cowl", (0, 0.938, 0.046))
    flue = joint("clinker", "goblin", "Cowl", (0, 0.938, 0.046))
    for s in (-1, 1):
        across = X * s
        feeler = V((s * 0.108, 1.37, 0.13))
        bend = V((s * 0.15, 1.55, 0.195))
        tip = V((s * 0.285, 1.63, 0.23))
        horn(
            beekeeper, [(feeler, 0.028), (bend, 0.018), (tip, 0.01)], "39251f", "e8b34a"
        )
        beekeeper.oval("9c7135", tip, 0.022, 0.037, 0.025, 6)
        for i in range(4):
            at = V((s * 0.185, 1.30 - i * 0.047, 0.09))
            beekeeper.lock(
                at,
                (s * 0.143, 0.18 - 0.11 * i, -0.35),
                across,
                0.117,
                "85964d",
                "263c21",
            )
        curl = [
            (
                V(
                    (
                        s * (0.16 + i * 0.042),
                        1.31 + 0.19 * sin(i * 0.78),
                        0.145 * cos(i * 0.78),
                    )
                ),
                0.10 - i * 0.012,
            )
            for i in range(9)
        ]
        horn(flue, curl, "2f2121", "b5633d", 8)
        for i in [2, 4, 6]:
            at, r = curl[i]
            flue.line(
                "be773d", at, at.lerp(curl[i + 1][0], 0.24), r + 0.009, r + 0.007, 8
            )
    for i in range(16):
        a = tau * i / 16
        radial = X * cos(a) + Z * sin(a)
        beekeeper.lock(
            Y * 1.36 + radial * 0.12,
            radial * 0.263 - Y * 0.067,
            Y,
            0.098,
            "705228" if i % 2 else "886c3c",
            "473725",
        )


def toll_quiver(joint):
    case = joint("archer", "goblin", "Beast", (0, 0.60, 0))
    heel = V((-0.203, 0.436, -0.365))
    rim = V((0.166, 1.114, -0.462))
    axis = (rim - heel).normalized()
    across = axis.cross(Z).normalized()
    case.line("774128", heel, rim, 0.074, 0.117, 14)
    case.line("44251d", heel - axis * 0.012, heel + axis * 0.067, 0.069, 0.084, 14)
    case.line("c68b43", heel + axis * 0.05, heel + axis * 0.065, 0.086, n=14, m=1)
    for t in (0.32, 0.72):
        at = heel.lerp(rim, t)
        case.line("36232a", at - axis * 0.026, at + axis * 0.026, 0.094 + t * 0.032, n=14)
        case.line("533328", at, at + Z * 0.17, 0.051, n=8)
        case.oval("d69d53", at - Z * (0.091 + t * 0.032), 0.017, 0.017, 0.012, 6, 1)
    case.line("214659", rim - axis * 0.09, rim, 0.115, 0.124, 14)
    case.line("d59a53", rim - axis * 0.025, rim, 0.127, n=14, m=1)
    case.line("251720", rim, rim + axis * 0.003, 0.106, n=14)
    for i, nock in enumerate(
        [V((0.171, 1.562, -0.458)), V((0.316, 1.529, -0.446)), V((0.468, 1.411, -0.406))]
    ):
        start = rim + across * (0.069 * (i - 1)) - axis * 0.038
        shaft = (nock - start).normalized()
        side = shaft.cross(Z).normalized()
        case.line("bf8241", start, nock, 0.013, n=6)
        case.line("235575", nock - shaft * 0.061, nock - shaft * 0.017, 0.016, n=6)
        for vane in range(3):
            angle = tau * vane / 3
            feather = side * cos(angle) + shaft.cross(side) * sin(angle)
            case.face(
                0,
                case.vert(nock - shaft * 0.218, "9b6239"),
                case.vert(nock - shaft * 0.144 + feather * 0.045, bone),
                case.vert(nock - shaft * 0.026 + feather * 0.054, bone),
                case.vert(nock - shaft * 0.068, "dac59c"),
            )


def toll_crossbow(joint):
    def fitting(style):
        mesh = joint("archer", "goblin", "ElbowL", (0, 0, 0))
        mesh.name = mesh.name.replace("Still", style)
        return mesh

    stock = fitting("Arbalest")
    string = fitting("Bowstring")
    bolt = fitting("Quarrel")
    rail = Y * 0.119
    stock.line("57291c", -Y * 0.124 - Z * 0.035, rail, 0.039, 0.047, 9)
    stock.line("c68b42", -Y * 0.132 - Z * 0.036, -Y * 0.106 - Z * 0.03, 0.05, 0.044, 9, 1)
    stock.line("9e532c", rail - Z * 0.147, rail + Z * 0.451, 0.054, 0.037, 10)
    stock.line("34202a", rail + Y * 0.039 - Z * 0.025, rail + Y * 0.039 + Z * 0.446, 0.02, n=6)
    for z in (-0.134, -0.042, 0.341, 0.43):
        start = rail + Z * z
        stock.line("c88c46", start, start + Z * 0.023, 0.058 if z < 0 else 0.046, n=10, m=1)
    stock.line("235575", rail + Z * 0.368, rail + Z * 0.421, 0.051, n=10)
    for side in (-1, 1):
        edge = X * side
        hub = rail + Z * 0.395
        stock.oval("f7c776", hub + edge * 0.049, 0.014, 0.022, 0.022, 8, 1)
        bow = [
            (hub, 0.045),
            (hub + edge * 0.142 - Z * 0.029, 0.034),
            (hub + edge * 0.29 - Z * 0.129, 0.022),
            (hub + edge * 0.34 - Z * 0.146, 0.015),
            (hub + edge * 0.374 - Z * 0.132, 0.008),
        ]
        for i, ((a, thick), (b, thin)) in enumerate(zip(bow, bow[1:])):
            stock.line("d9a852" if i == 3 else "423342", a, b, thick, thin, 8, 1)
            stock.line("c7863e", a + Y * thick, b + Y * thin, 0.006, n=5, m=1)
        end = bow[3][0] + Y * 0.059
        stock.line("d4a554", bow[3][0], end, 0.018, 0.011, 7, 1)
        string.line("ebd59b", end, Y * 0.18 + Z * 0.016, 0.005, n=5)
        bolt.line("e2ddc4", Y * 0.18 + Z * 0.128, Y * 0.19 + Z * 0.032 + edge * 0.029, 0.006, 0.017, 5)
    shaft = Y * 0.18
    bolt.line("dba663", shaft + Z * 0.016, shaft + Z * 0.46, 0.012, n=7)
    bolt.line("bfdde4", shaft + Z * 0.454, shaft + Z * 0.547, 0.036, 0.002, 5, 1)


def brokenwatch(joint):
    toll_quiver(joint)
    toll_crossbow(joint)
    archer = joint("archer", "goblin", "Cowl", NECK)
    profile(
        archer,
        [
            (1.252, 0.040, 0.337, 0.338, "13212a"),
            (1.278, 0.040, 0.349, 0.345, "9db5ba"),
            (1.319, 0.040, 0.345, 0.352, "275071"),
            (1.363, 0.052, 0.363, 0.390, "4389a3"),
            (1.389, 0.037, 0.357, 0.370, "64b0c7"),
            (1.461, 0.0, 0.314, 0.340, "276786"),
            (1.536, -0.084, 0.236, 0.306, "235978"),
            (1.593, -0.193, 0.142, 0.24, "2c7392"),
            (1.641, -0.381, 0.009, 0.074, "66a6b9"),
        ],
        24,
    )
    for side in (-1, 1):
        pin = V((side * 0.269, 1.327, 0.267))
        archer.oval("dac495", pin, 0.041, 0.045, 0.033, 8, 1)
        for i in range(3):
            archer.lock(
                (side * 0.233, 1.39 - i * 0.055, -0.145),
                (side * 0.065, -0.14 - 0.05 * i, -0.31),
                X * side,
                0.098,
                "478698",
                "172d42",
            )
    fit_cowl(archer)

    guard = joint("watch", "goblin", "Cowl", NECK)
    profile(
        guard,
        [
            (1.255, 0.034, 0.326, 0.337, "311f1b"),
            (1.276, 0.040, 0.359, 0.353, "d9a35f"),
            (1.352, 0.038, 0.350, 0.351, "693e24"),
            (1.370, 0.038, 0.351, 0.355, "ecb969"),
            (1.428, 0.033, 0.324, 0.319, "424353"),
            (1.518, 0.021, 0.266, 0.265, "565668"),
            (1.581, 0.009, 0.173, 0.165, "81725f"),
            (1.610, 0.0, 0.012, 0.012, "dfaa57"),
        ],
        24,
        1,
        0.09,
    )
    studs(guard, (0, 1.311, 0.04), 0.354, 0.354, 0.019, 12)
    for i in range(13):
        angle = (i - 6) * 0.177
        axis = Y * cos(angle) + Z * sin(angle)
        root = V((0, 1.29, 0.035)) + axis * 0.323
        guard.oval("c7853c", root, 0.071, 0.043, 0.044, 8, 1)
        guard.lock(root, axis * (0.18 + 0.071 * cos(angle)), X, 0.060, "d76c32", "5c1918")
    fit_cowl(guard)


def quarry_goblins(joint):
    scout = joint("slate", "goblin", "Cowl", NECK)
    profile(
        scout,
        [
            (1.268, 0.03, 0.318, 0.322, "39211b"),
            (1.279, 0.03, 0.336, 0.337, "ae6237"),
            (1.335, 0.03, 0.336, 0.338, "74341e"),
            (1.363, 0.03, 0.321, 0.323, "c38048"),
        ],
        24,
    )
    studs(scout, (0, 1.306, 0.03), 0.335, 0.337, 0.012, 14, "c59a62")
    socket = V((0.279, 1.308, 0.221))
    for offset, tip, shade in [
        ((0.054, 0.29, -0.048), (0.356, 1.874, -0.226), "eb713c"),
        ((0.148, 0.18, -0.117), (0.568, 1.633, -0.307), "ae3c24"),
    ]:
        bend = socket + V(offset)
        end = V(tip)
        taper(
            scout,
            [
                (socket, 0.018, 0.009),
                (socket.lerp(bend, 0.56), 0.053, 0.021),
                (bend, 0.084, 0.026),
                (bend.lerp(end, 0.58), 0.056, 0.016),
                (end, 0.004, 0.003),
            ],
            "842119",
            shade,
            n=6,
        )
        horn(
            scout,
            [(socket, 0.013), (bend + Z * 0.023, 0.009), (end, 0.002)],
            "6b3220",
            "ffd08a",
        )
    scout.oval("583422", socket, 0.069, 0.083, 0.061, 9)
    scout.line("e2a655", socket, socket + V((0.051, 0, 0.051)), 0.039, 0.029, 6, 1)
    fit_cowl(scout)

    miner = joint("mine", "goblin", "Cowl", NECK)
    profile(
        miner,
        [
            (1.266, 0.035, 0.323, 0.334, "453321"),
            (1.282, 0.044, 0.379, 0.389, "81512a"),
            (1.303, 0.044, 0.379, 0.389, "edbc67"),
            (1.319, 0.032, 0.343, 0.345, "99602b"),
            (1.367, 0.028, 0.334, 0.336, "ac722e"),
            (1.451, 0.012, 0.301, 0.309, "c28b3a"),
            (1.54, -0.014, 0.219, 0.225, "d9a550"),
            (1.596, -0.019, 0.105, 0.114, "a77839"),
            (1.61, -0.019, 0.014, 0.014, "e7b960"),
        ],
        24,
        1,
    )
    band(miner, "47321e", (0, 1.357, 0.03), 0.335, 0.337, 0.022)
    studs(miner, (0, 1.357, 0.03), 0.352, 0.354, 0.014, 12)
    lamp = V((0, 1.434, 0.391))
    miner.line("433826", lamp - Z * 0.153, lamp, 0.109, 0.118, 12, 1)
    band(miner, "e1ad5c", lamp, 0.102, 0.102, 0.017, n=16, vertical=True)
    miner.oval("ffe596", lamp, 0.087, 0.087, 0.052, 12, 2)
    for side in (-1, 1):
        guard = lamp + X * side * 0.033
        miner.sweep(
            [
                (guard - Y * 0.102, 0.011, 0.011),
                (guard - Y * 0.051 + Z * 0.054, 0.009, 0.009),
                (guard + Y * 0.051 + Z * 0.054, 0.009, 0.009),
                (guard + Y * 0.102, 0.011, 0.011),
            ],
            "5b412a",
            6,
            1,
        )
    fit_cowl(miner)


def road_oozes(joint):
    cinder = joint("clinker", "slime", "Beast", (0, 0, 0))
    floe = joint("rime", "slime", "Beast", (0, 0, 0))
    for i in range(11):
        a = tau * i / 11
        radial = X * cos(a) + Z * sin(a)
        offset = 0.043 * sin(5 * i)
        if radial.z < 0.74:
            vent = radial * 0.31 + Y * (0.585 + offset)
            shell = radial * 0.238 - Y * (0.164 - offset)
            taper(
                cinder,
                [
                    (vent, 0.17, 0.119),
                    (vent + shell * 0.85, 0.159, 0.125),
                    (vent + shell, 0.133, 0.076),
                ],
                "6e3329",
                "392e31",
                n=6,
            )
            if i % 2 == 0:
                cinder.line(
                    "f69337",
                    vent + shell * 0.75,
                    vent + shell * 1.12,
                    0.028,
                    0.018,
                    5,
                    2,
                )
            crest = radial * 0.16 + Y * (0.59 + offset)
            reach = radial * 0.49 + Y * (0.12 + offset * 2) - Z * 0.115
            taper(
                floe,
                [
                    (crest, 0.13, 0.095),
                    (crest + reach * 0.75, 0.124, 0.101),
                    (crest + reach, 0.009, 0.01),
                ],
                "183d62",
                "8cc4cf",
                n=5,
            )
        base = radial * 0.257 + Y * 0.687 - Z * 0.064
        peak = base + radial * 0.1 + Y * (0.19 + 2.3 * offset)
        taper(
            cinder,
            [
                (base, 0.161, 0.145),
                (peak, 0.115, 0.115),
                (peak + Y * 0.058, 0.072, 0.052),
            ],
            "a84a2e",
            "453d42",
            n=5,
        )
        cinder.lock(peak, radial * 0.074 + Y * 0.14, radial, 0.076, "5a4644", "28252b")
    cinder.oval("dc6233", (0, 0.838, -0.072), 0.176, 0.051, 0.176, 9)
    for i in range(7):
        radial = X * cos(i * 2.4) + Z * sin(i * 2.4)
        root = radial * (0.044 * i) + Y * 0.67
        facet = root + radial * 0.093 - Z * 0.19 + Y * (0.26 + 0.18 * cos(i * 4.4))
        taper(
            floe,
            [
                (root, 0.17, 0.14),
                (facet, 0.129, 0.122),
                (facet + Y * 0.09 - Z * 0.057, 0.11, 0.064),
            ],
            "255079",
            "8fc2ce",
            n=5,
        )
    for mesh in (cinder, floe):
        for i, color in enumerate(mesh.shades):
            color *= 0.73 + 0.27 * cos(4.79 * i)


def aurik():
    targets = json.loads(data.with_name("field_hunts.json").read_text())["targets"]
    color = next(t["livery"] for t in targets if t["id"] == "mine")
    if any(p.name.startswith(f"E{color}_") for p in parts):
        raise ValueError("Duplicate mint livery " + color)
    crown = Piece(f"E{color}_Cowl_Still", (0, 0.938, 0.046))
    pack = Piece(f"E{color}_Beast_Still", (0, 0.60, 0))
    brass, copper, patina, leather = "e2a449", "95502c", "25605a", "552c20"

    def coin(piece, center, normal, radius):
        def face(depth):
            return center + normal * (radius * depth)

        piece.sweep(
            [
                (face(-0.22), radius * 0.89, radius * 0.89),
                (face(-0.13), radius, radius),
                (face(0.12), radius, radius),
                (face(0.21), radius * 0.88, radius * 0.88),
            ],
            lambda j, a, p: [copper, brass, "ffdf8b", gold][j],
            12,
            1,
        )
        piece.line(patina, face(0.20), face(0.24), radius * 0.72, n=12, m=1)
        piece.line(brass, face(0.23), face(0.30), radius * 0.51, n=4, m=1)

    seat = V((0, 1.304, 0.031))
    crown.sweep(
        [
            (seat - Y * 0.034, 0.253, 0.264),
            (seat - Y * 0.015, 0.268, 0.276),
            (seat + Y * 0.045, 0.256, 0.264),
        ],
        patina,
        24,
        1,
    )
    for h, w in [(-0.024, 0.265), (0.046, 0.256)]:
        band(crown, brass, seat + Y * h, w, w + 0.01, 0.014)
    for i in range(10):
        a = tau * i / 10
        out = X * sin(a) + Z * cos(a)
        root = seat + out * 0.255
        radius = 0.092 if i == 0 else 0.061 if i % 2 == 0 else 0.043
        top = root + Y * (0.075 + radius * 1.74) + out * (radius * 0.78)
        crown.sweep(
            [
                (root, 0.048, 0.048),
                (root.lerp(top, 0.44), 0.026, 0.026),
                (top, radius * 0.53, radius * 0.53),
            ],
            copper if i % 2 else brass,
            6,
            1,
        )
        coin(crown, top + out * 0.014, out, radius)
        crown.line(gold, root, root + out * 0.037, 0.019, 0.012, 6, 1)

    pack.sweep(
        [
            ((0, 0.502, -0.358), 0.28, 0.135),
            ((0, 0.562, -0.358), 0.363, 0.202),
            ((0, 0.853, -0.358), 0.389, 0.213),
            ((0, 0.894, -0.358), 0.382, 0.209),
        ],
        lambda j, a, p: blend("321f20", leather, 0.59 + 0.28 * sin(a * 6)),
        16,
    )
    for h, width in [(0.56, 0.36), (0.88, 0.39)]:
        band(pack, copper, (0, h, -0.358), width, 0.212, 0.019, n=18)
    for side, count in [(-1, 8), (1, 6)]:
        base = V((side * 0.229, 0.833, -0.43))
        for i in range(count):
            at = base + Y * (i * 0.056) + X * (0.009 * sin(i * 2.1))
            pack.line(copper, at, at + Y * 0.056, 0.144, n=12, m=1)
            pack.line(
                brass if i % 3 else gold,
                at + Y * 0.006,
                at + Y * 0.048,
                0.152,
                n=12,
                m=1,
            )
        lip = base + Y * (count * 0.056)
        band(pack, brass, lip, 0.144, 0.144, 0.013, n=12)
        buckle = V((side * 0.206, 0.787, -0.554))
        pack.sweep(
            [
                ((side * 0.16, 0.546, -0.51), 0.041, 0.018),
                (buckle, 0.044, 0.024),
                (base - Z * 0.164, 0.044, 0.019),
                (lip - Z * 0.164, 0.044, 0.018),
                (lip - Z * 0.13 + Y * 0.026, 0.044, 0.018),
                (lip + Z * 0.128 + Y * 0.026, 0.044, 0.018),
                ((side * 0.18, 0.932, -0.25), 0.043, 0.022),
                ((side * 0.175, 0.87, -0.14), 0.043, 0.022),
            ],
            "754031",
            8,
        )
        coin(pack, buckle - Z * 0.016, -Z, 0.057)
        pack.line(leather, buckle, (0, 0.631, -0.586), 0.024, n=6)
    coin(pack, V((0, 0.662, -0.582)), -Z, 0.103)
    crown.pivot = V((0, 0, 0))
    pack.pivot = V((0, 0, 0))


def walking_kiln():
    targets = json.loads(data.with_name("field_hunts.json").read_text())["targets"]
    mark = next(t["livery"] for t in targets if t["id"] == "clinker_pack2")
    if any(p.name.startswith(f"E{mark}_") for p in parts):
        raise ValueError("Duplicate quarry marking " + mark)
    kiln = Piece(f"E{mark}_Beast_Kiln", (0, 0, 0))
    hearth = V((0.035, 0, -0.085))
    clay = ("873e2d", "b65c39", "a54b30", "c47948", "904331")
    basalt = ("312a2b", "41383b", "53474a", "352f34")

    def course(count, offset, foot, cap, lo, hi, colors):
        for i in range(count):
            angle = tau * (i + offset) / count
            if lo < 0.59 and sin(angle) > 0.62:
                continue
            hue = colors[(i * 3 + int(lo * 50)) % len(colors)]
            span = pi / count - 0.014
            drift = 0.013 * sin(i * 3.7 + lo * 15)
            rows = []
            for y, radius, bevel, tone in [
                (lo, foot, 0.019, "251a1d"),
                (lo + 0.026, foot, 0, hue),
                (hi - 0.018, cap, 0, hue),
                (hi, cap, 0.018, blend(hue, "d19968", 0.18)),
            ]:
                row = []
                for side, depth in [(-1, 0), (1, 0), (1, 0.118), (-1, 0.118)]:
                    a = angle + side * (span - bevel)
                    radial = X * cos(a) + Z * sin(a)
                    point = hearth + radial * (radius + drift - bevel - depth)
                    row.append(kiln.vert(point + Y * (y + drift * side * 0.5), tone))
                if rows:
                    last = rows[-1]
                    for k in range(4):
                        kiln.face(0, last[k - 1], row[k - 1], row[k], last[k])
                rows.append(row)
            kiln.face(0, *rows[0])
            kiln.face(0, *reversed(rows[-1]))
            if (i + count) % 3 == 0:
                rim = X * cos(angle + span) + Z * sin(angle + span)
                a = hearth + rim * (foot + drift - 0.033) + Y * (lo + 0.014)
                b = hearth + rim * (cap + drift - 0.033) + Y * (hi - 0.019)
                kiln.line("ff8723", a, b, 0.011, 0.006, 5, 2)

    course(13, 0.05, 0.595, 0.534, 0.274, 0.446, basalt)
    course(12, 0.57, 0.551, 0.484, 0.44, 0.607, clay)
    course(12, 0.08, 0.502, 0.421, 0.604, 0.763, clay)
    course(10, 0.46, 0.44, 0.34, 0.758, 0.872, basalt)
    band(kiln, "59443b", hearth + Y * 0.609, 0.486, 0.486, 0.019, n=20)
    kiln.oval("422e29", hearth + Y * 0.792, 0.393, 0.104, 0.393, 14)

    def flue(x, z, radius, height, lean):
        axis = V((lean, 1, -0.12)).normalized()
        left = axis.cross(Z).normalized()
        out = left.cross(axis)
        base = hearth + V((x, 0.757, z))
        rows = []
        for t, width, tone in [
            (0, 1.27, "4f2921"),
            (0.39, 0.97, "744635"),
            (0.75, 0.83, "332c32"),
            (0.8, 1.05, "59464a"),
            (0.97, 1.05, "413b41"),
            (1, 0.95, "75615b"),
            (0.985, 0.68, "403234"),
            (0.85, 0.63, "271618"),
            (0.75, 0.56, "d04113"),
        ]:
            row = []
            for i in range(9):
                a = tau * i / 9
                radial = left * cos(a) + out * sin(a)
                p = base + axis * (height * t + 0.021 * sin(a * 4) * t)
                row.append(kiln.vert(p + radial * (radius * width), tone))
            if rows:
                last = rows[-1]
                for i in range(9):
                    kiln.face(0, last[i - 1], row[i - 1], row[i], last[i])
            rows.append(row)
        kiln.face(2, *reversed(rows[-1]))

    flue(-0.116, -0.078, 0.16, 0.584, -0.174)
    flue(0.176, -0.032, 0.124, 0.404, 0.316)


def rare_coast():
    jaw = homeland_joint("rare_rook", "Chin", "Still")
    crest = homeland_joint("rare_rook", "Crown", "Still")
    foam = homeland_joint("rare_fenn", "Crown", "Still")
    lance = homeland_joint("rare_fenn", "HammerR", "Still")
    for side in (-1, 1):
        for i in range(3):
            root = V((side * (0.23 - i * 0.046), -0.049, 0.32 + i * 0.05))
            reach = V((side * 0.16, 0.24, 0.18)) * (1 - i * 0.27)
            jaw.sweep(
                [
                    (root, 0.076, 0.061),
                    (root + reach * 0.41 - Y * 0.036, 0.065, 0.055),
                    (root + reach * 0.8, 0.036, 0.029),
                    (root + reach + Y * 0.053, 0.002, 0.002),
                ],
                lambda j, a, _: blend(
                    ["372538", "156172", "24cabc", "d5fff9"][j],
                    "ccffff",
                    0.26 * cos(3 * a),
                ),
                6,
                1,
            )
            base = V((side * (0.046 + i * 0.071), -0.003, 0.061 - i * 0.036))
            shard = V((side * (0.081 + i * 0.105), 0.49 - i * 0.097, -0.16))
            taper(
                crest,
                [
                    (base, 0.069, 0.063),
                    (base + shard * 0.65, 0.081, 0.055),
                    (base + shard, 0.006, 0.006),
                ],
                "19374b",
                "8bfff0",
                1,
                5,
            )
        for i in range(4):
            base = V((side * (0.035 + i * 0.048), 0.025, -0.02))
            stem = V((side * (0.044 + i * 0.1), 0.414 - i * 0.074, -0.122))
            tip = base + stem
            taper(
                foam,
                [
                    (base, 0.052, 0.046),
                    (base + stem * 0.7, 0.046, 0.041),
                    (tip, 0.025, 0.025),
                ],
                "176180",
                "d28ad9",
                1,
                7,
            )
            r = 0.078 - i * 0.008
            foam.oval("ffe7ed", tip, r, r, r, 8, 1)
            foam.oval("baffff", tip + V((0, 0.42, 0.82)) * r, 0.021, 0.021, 0.017, 6, 2)
    base = V((-0.01, 0.31, 0.253))
    axis = V((0.125, 0.435, 0.382))
    lance.sweep(
        [
            (base + axis * t, r, r)
            for t, r in [(0, 0.136), (0.31, 0.125), (0.62, 0.074), (1, 0.004)]
        ],
        lambda j, a, _: blend("6759a9", "fff4d5", 0.25 * j + 0.24 * cos(4 * a)),
        10,
        1,
    )
    rim = axis.cross(X).normalized()
    spiral = []
    for i in range(32):
        t = i / 36
        radius = 0.15 * (1 - t)
        point = base + axis * t + (X * cos(18 * t) + rim * sin(18 * t)) * radius
        spiral.append((point, 0.024 - t * 0.016, 0.024 - t * 0.016))
    lance.sweep(spiral, "acffed", 5, 1)


def homeland_joint(actor_id, bone, style):
    if actor_id.startswith("chronicle_"):
        actor_id = f"origin_{actor_id.removeprefix('chronicle_')}_7"
    return Piece(f"{actor_id.replace('_', '-')}_{bone}_{style}", (0, 0, 0))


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
            else (0, 0.68, 0)
            if p.name.startswith("E" + livery["sol"])
            else (0, 0, 0)
        ),
    }
    p.pivot -= V(pivot[p.name.split("_")[1]])
wild_marks()
road_coats()
aurik()
walking_kiln()
hounds(homeland_joint, taper, horn)
marsh(homeland_joint, taper, horn, frond)
raiders(homeland_joint, taper, horn)
rare_coast()
rare_hounds(homeland_joint, taper, horn)
rare_marsh(homeland_joint, taper, horn, frond)
rare_raiders(homeland_joint, taper, horn)
drowned_wax()
emit("menagerie")

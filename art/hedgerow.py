"""Ambient creatures in Godot metres +Z forward. Blender -b -P art/hedgerow.py."""

import sys
from math import cos, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import Piece, V, Y, blend, emit

ink, cloud, amber, bark = "171422", "f4e6c8", "c48948", "805443"


def eyes(p, pt, r, s):
    c = V(pt)
    v = V((s * 0.71, 0.09, 0.7))
    p.oval(amber, c, r, r, r, 9, 1)
    p.oval(ink, c + v * r * 0.28, r * 0.83, r * 0.93, r * 0.81, 9, 1)
    p.oval("ffffea", c + v * r + Y * r * 0.4, r * 0.2, r * 0.18, r * 0.21, 6, 1)


def limb(part, points, color):
    part.sweep([(p, r, r * 0.94) for p, r in points], color, 8)


def toes(part, x, z, color, fur=False):
    # The two middle toes carry most of the weight.
    for i in [-1, 0, 1]:
        y = 0.016 + abs(i) * 0.001
        start = (x + 0.021 * i, y, z - 0.011 * abs(i))
        end = (x + 0.026 * i, y - 0.004, start[2] + 0.032)
        part.sweep(
            [
                (start, 0.017, 0.016),
                ((start[0], y + 0.002, start[2] + 0.016), 0.016, 0.017),
                (end, 0.009, 0.009),
            ],
            color,
            6,
        )
        if not fur:
            part.line("74594b", end, (end[0], 0.006, end[2] + 0.009), 0.006, 0.0004, 4)


def hare():
    body = Piece("Hare", (0, 0.22, 0))
    body.sweep(
        [
            ((0, y, z), w, h)
            for y, z, w, h in [
                (0.217, -0.334, 0.026, 0.037),
                (0.231, -0.219, 0.158, 0.182),
                (0.214, -0.086, 0.177, 0.173),
                (0.196, 0.091, 0.143, 0.136),
                (0.221, 0.19, 0.129, 0.159),
                (0.311, 0.216, 0.11, 0.107),
            ]
        ],
        lambda j, a, p: blend(bark, cloud, 0.12 - 0.69 * sin(a) + 0.09 * cos(a * 7)),
        16,
    )
    # Short guard hairs sweep down from the shoulders to the haunches.
    for s in (-1, 1):
        for i in range(13):
            t = i / 12
            body.lock(
                (
                    s * (0.096 + 0.034 * sin(3 * t)),
                    0.321 + 0.027 * sin(9 * t),
                    0.188 - 0.309 * t,
                ),
                (s * 0.012, -0.053, -0.069 + 0.017 * cos(i)),
                (s, 0.39, 0),
                0.026,
                "a97e60",
                bark,
            )
    body.oval(cloud, (0, 0.268, -0.35), 0.084, 0.074, 0.083)
    head = Piece("HareHead", (0, 0.318, 0.196), body)
    head.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (0.39, 0.166, 0.079, 0.072),
                (0.429, 0.215, 0.116, 0.132),
                (0.392, 0.309, 0.133, 0.131),
                (0.37, 0.396, 0.082, 0.068),
                (0.37, 0.433, 0.027, 0.024),
            ]
        ],
        lambda j, a, p: blend(
            "82584a", cloud, 0.16 - 0.52 * sin(a) + 0.13 * cos(a * 5)
        ),
        16,
    )
    head.oval("82504a", (0, 0.384, 0.452), 0.024, 0.018, 0.016, 8)
    for s, k in [(-1, "L"), (1, "R")]:
        head.oval(cloud, (s * 0.039, 0.355, 0.405), 0.052, 0.041, 0.044, 9)
        eyes(head, (s * 0.106, 0.435, 0.345), 0.024, s)
        limb(
            head,
            [
                ((s * 0.077, 0.441, 0.381), 0.003),
                ((s * 0.094, 0.461, 0.354), 0.011),
                ((s * 0.127, 0.455, 0.308), 0.004),
            ],
            "d0a882",
        )
        for j in range(5):
            head.lock(
                (s * (0.061 + j * 0.012), 0.393, 0.38 - 0.018 * j),
                (s * 0.044, -0.042, -0.064),
                (s, 0.14, 0.41),
                0.021,
                "cb9d74",
                bark,
            )
            ear_tuft = 0.02 * sin(j * 1.8)
            body.lock(
                (s * (0.009 + 0.022 * j), 0.273, 0.33 - 0.012 * j),
                (s * 0.019, -0.111 + ear_tuft, -0.011),
                (s * 0.34, 0, 1),
                0.023,
                cloud,
                "aa8368",
            )
        for i in range(3):
            head.line(
                cloud,
                (s * 0.051, 0.354, 0.43),
                (s * 0.205, 0.386 - i * 0.025, 0.432 - i * 0.032),
                0.002,
                0.0004,
                4,
            )
        ear = Piece("Ear" + k, (0.049 * s, 0.49, 0.213), head)
        ear.sweep(
            [
                ((x * s, y, z), w, d)
                for x, y, z, w, d in [
                    (0.049, 0.481, 0.21, 0.038, 0.029),
                    (0.079, 0.628, 0.15, 0.051, 0.042),
                    (0.102, 0.749, 0.055, 0.053, 0.036),
                    (0.117, 0.824, 0.007, 0.032, 0.023),
                    (0.114, 0.858, -0.011, 0.005, 0.007),
                ]
            ],
            lambda j, a, p: blend(cloud, ink, 0.06 if j < 3 else 0.76),
            11,
        )
        ear.sweep(
            [
                ((x * s, y, z), w, 0.009)
                for x, y, z, w in [
                    (0.066, 0.56, 0.224, 0.01),
                    (0.082, 0.655, 0.181, 0.031),
                    (0.104, 0.759, 0.095, 0.037),
                    (0.112, 0.806, 0.058, 0.006),
                ]
            ],
            "bd7e75",
            8,
        )
        haunch = Piece("HareBack" + k, (s * 0.104, 0.248, -0.154), body)
        haunch.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.141, 0.07, -0.114, 0.041, 0.075),
                    (0.145, 0.108, -0.142, 0.061, 0.126),
                    (0.145, 0.197, -0.161, 0.08, 0.149),
                    (0.133, 0.276, -0.18, 0.079, 0.143),
                    (0.114, 0.346, -0.19, 0.057, 0.084),
                    (0.109, 0.376, -0.189, 0.02, 0.022),
                ]
            ],
            lambda j, a, p: blend("905e47", "bd9972", 0.26 - 0.23 * cos(3 * a)),
            13,
            0,
            Y,
        )
        for i in range(7):
            haunch.lock(
                (s * 0.204, 0.24 + 0.038 * sin(i * 1.7), -0.078 - 0.022 * i),
                (s * 0.006, -0.067, -0.053),
                (s, 0.2, 0),
                0.024,
                "9b7453",
                bark,
            )
        haunch.oval("ac8064", (s * 0.154, 0.079, -0.139), 0.065, 0.059, 0.153)
        haunch.oval(cloud, (s * 0.146, 0.044, -0.039), 0.059, 0.044, 0.096)
        fore = Piece("HareFront" + k, (s * 0.086, 0.212, 0.135), body)
        limb(
            fore,
            [
                ((s * 0.086, 0.209, 0.135), 0.059),
                ((s * 0.093, 0.077, 0.166), 0.045),
                ((s * 0.088, 0.044, 0.226), 0.032),
            ],
            "b98c6c",
        )
        fore.oval(cloud, (s * 0.088, 0.04, 0.227), 0.043, 0.038, 0.077, 8)
        toes(fore, s * 0.088, 0.28, cloud, True)
        toes(haunch, s * 0.146, 0.024, cloud, True)


def tidepool():
    red = "813634"
    coral = "c45e3e"
    body = Piece("Crab", (0, 0.163, 0))
    body.oval(red, (0, 0.144, 0.006), 0.244, 0.129, 0.199, 16)
    # The carapace has a flared, serrated margin and two raised gill chambers.
    body.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (0.133, 0, 0.198, 0.152),
                (0.19, 0, 0.245, 0.204),
                (0.213, 0.004, 0.259, 0.203),
                (0.228, 0.011, 0.24, 0.19),
                (0.275, 0.016, 0.193, 0.155),
                (0.305, 0, 0.11, 0.109),
                (0.313, 0.012, 0.026, 0.035),
            ]
        ],
        lambda i, a, p: blend(
            red,
            "e08e54",
            (0.55 + 0.23 * cos(a * 12) + 0.2 * sin(a * 7))
            if i > 2
            else [0.13, 0.1, 0.84][i],
        ),
        32,
    )
    for s, k in [(-1, "L"), (1, "R")]:
        for i in range(6):
            a = 0.75 + i * 0.29
            p = V((s * 0.231 * sin(a), 0.207, 0.18 * cos(a)))
            body.line(
                red,
                p,
                p + V((s * (0.048 + 0.02 * sin(a)), 0.023, 0.055 * cos(a))),
                0.028,
                0.002,
                8,
            )
        for i in range(3):
            body.oval(
                coral,
                (s * (0.124 - 0.011 * i), 0.267, 0.071 - 0.064 * i),
                0.079,
                0.034,
                0.052,
                12,
            )
            for j in range(4):
                body.oval(
                    "e49760",
                    (
                        s * (0.123 - 0.011 * i + 0.016 * j),
                        0.297 - 0.0019 * j * j,
                        0.069 - 0.064 * i + 0.011 * sin(j * 2),
                    ),
                    0.009,
                    0.008,
                    0.007,
                    6,
                )
        for i in range(2):
            body.line(
                "7f3926",
                (s * 0.028, 0.199, 0.191),
                (s * (0.031 + i * 0.057), 0.265 + i * 0.04, 0.31 - i * 0.046),
                0.008,
                0.001,
                6,
            )
        body.line(
            red, (s * 0.089, 0.216, 0.119), (s * 0.097, 0.305, 0.176), 0.03, 0.028
        )
        eyes(body, (s * 0.095, 0.31, 0.176), 0.041, s)
        for i in range(2):
            legs = Piece("Crab" + k + str(i), (s * 0.16, 0.132, 0), body)
            for j in range(i, 4, 2):
                z = 0.103 - 0.081 * j
                elbow = (s * (0.354 + 0.041 * sin(j)), 0.153, z * 1.88)
                limb(
                    legs,
                    [
                        ((s * 0.15, 0.143, z), 0.038),
                        ((s * 0.257, 0.135, z * 1.48), 0.032),
                        (elbow, 0.027),
                    ],
                    red,
                )
                legs.oval("ad4a36", elbow, 0.035, 0.035, 0.034, 9)
                legs.oval("da9462", (s * 0.442, 0.067, z * 2.11), 0.019, 0.02, 0.019, 7)
                limb(
                    legs,
                    [
                        (elbow, 0.031),
                        ((s * 0.442, 0.067, z * 2.11), 0.018),
                        ((s * 0.444, 0.004, z * 2.43), 0.002),
                    ],
                    coral,
                )
        claw = Piece("Pinch" + k, (s * 0.19, 0.144, 0.1), body)
        claw.line(
            red, (s * 0.166, 0.147, 0.094), (s * 0.292, 0.193, 0.281), 0.045, 0.062
        )
        claw.sweep(
            [
                ((s * x, y, z), w, h)
                for x, y, z, w, h in [
                    (0.29, 0.19, 0.25, 0.049, 0.054),
                    (0.31, 0.212, 0.296, 0.085, 0.094),
                    (0.307, 0.214, 0.354, 0.082, 0.098),
                    (0.29, 0.203, 0.385, 0.065, 0.083),
                    (0.28, 0.189, 0.407, 0.048, 0.054),
                ]
            ],
            lambda i, a, p: blend(coral, "f1bc83", -sin(a) * 0.75),
            16,
        )
        for v in [-1, 1]:
            claw.sweep(
                [
                    ((s * x, y + v * d, z), w, h)
                    for x, y, z, d, w, h in [
                        (0.301, 0.218, 0.338, 0.051, 0.052, 0.051),
                        (0.283, 0.224, 0.385, 0.064, 0.043, 0.043),
                        (0.27, 0.231, 0.426, 0.066, 0.034, 0.035),
                        (0.238, 0.242, 0.476, 0.05, 0.021, 0.024),
                        (0.215, 0.246, 0.497, 0.025, 0.003, 0.004),
                    ]
                ],
                lambda i, a, p: blend(red, "40232b", (i - 1) * 0.42),
                12,
            )
            for j in range(3):
                x = s * (0.28 - j * 0.015)
                z = 0.401 + j * 0.025
                claw.line(
                    "e5b888",
                    (x, 0.225 + v * 0.044, z),
                    (x, 0.225 + v * 0.017, z + 0.012),
                    0.014 - j * 0.002,
                    0.003,
                    6,
                )


def newt():
    teal = "396263"
    fire = "d27337"
    body = Piece("Newt", (0, 0.127, 0))

    def skin(i, a, p):
        saddle = 0.5 + 0.32 * cos(p.z * 44 + sin(a * 6)) + 0.16 * sin(a * 14)
        back = blend("213c42", "648269", saddle)
        return blend(back, "d6ab70", -sin(a) * 1.45 - 0.34)

    body.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (0.107, -0.318, 0.036, 0.032),
                (0.112, -0.276, 0.095, 0.077),
                (0.127, -0.228, 0.111, 0.093),
                (0.131, -0.12, 0.139, 0.105),
                (0.128, 0, 0.156, 0.124),
                (0.121, 0.096, 0.144, 0.108),
                (0.119, 0.174, 0.124, 0.096),
                (0.153, 0.277, 0.085, 0.082),
            ]
        ],
        skin,
        24,
    )
    head = Piece("NewtHead", (0, 0.156, 0.223), body)
    # Broad parotoid glands taper down to the nostrils. Both jaw profiles
    # share the same lip curve, with a darker and slightly proud seam.
    muzzle = [
        (0.194, 0.094, 0.110, 0.098),
        (0.253, 0.146, 0.105, 0.121),
        (0.312, 0.167, 0.114, 0.130),
        (0.381, 0.154, 0.122, 0.133),
        (0.452, 0.133, 0.126, 0.100),
        (0.506, 0.098, 0.132, 0.066),
        (0.543, 0.054, 0.134, 0.043),
        (0.551, 0.012, 0.135, 0.014),
    ]
    for lift, depth, tint in [
        (-0.018, 0.036, "bb8e57"),
        (0, 0.012, "362625"),
        (0.027, 0, skin),
    ]:
        head.sweep(
            [
                (
                    (0, y + lift, z),
                    w * (1 if lift == 0 else 0.98),
                    min(depth or (h - 0.035) * 0.74, w * 0.63) if h > 0.038 else 0.009,
                )
                for z, w, y, h in muzzle
            ],
            tint,
            24,
            straight=V((0, 0, 1)),
        )
    tail = Piece("NewtTail", (0, 0.12, -0.252), body)
    spine = [
        (0, 0.123, -0.215, 0.079, 0.069),
        (0, 0.091, -0.392, 0.073, 0.068),
        (0.034, 0.076, -0.514, 0.05, 0.062),
        (0.067, 0.048, -0.704, 0.027, 0.045),
        (0.116, 0.038, -0.8, 0.017, 0.029),
        (0.156, 0.022, -0.864, 0.004, 0.005),
    ]
    tail.sweep(
        [((x, y, z), w, h) for x, y, z, w, h in spine],
        lambda i, a, p: skin(i, -a, p),
        16,
    )
    # The continuous crest flexes on the tail hinge.
    for piece, crest in [
        (
            body,
            [
                (0, y, z)
                for y, z in [
                    (0.212, 0.216),
                    (0.240, 0.127),
                    (0.253, 0.01),
                    (0.236, -0.112),
                    (0.206, -0.216),
                    (0.177, -0.311),
                ]
            ],
        ),
        (tail, [(x, y + h, z) for x, y, z, w, h in spine]),
    ]:
        rings = []
        for i, (x, y, z) in enumerate(crest):
            for j in range(4 if i < len(crest) - 1 else 1):
                f = j / 4
                q = V((x, y, z)).lerp(V(crest[min(i + 1, len(crest) - 1)]), f)
                height = (
                    0.014 + 0.046 * sin(tau * 0.5 * (i + f) / (len(crest) - 1))
                ) * (0.88 + 0.12 * cos(j * 3))
                rings.append((q + Y * (height * 0.43 - 0.008), 0.009, height * 0.61))
        piece.sweep(rings, lambda i, a, p: blend("71352a", "e99742", -sin(a)), 10)
    for s, k in [(-1, "L"), (1, "R")]:
        head.oval(teal, (s * 0.101, 0.187, 0.385), 0.058, 0.060, 0.083)
        eyes(head, (s * 0.134, 0.207, 0.418), 0.030, s)
        limb(
            head,
            [
                ((s * x, y, z), r)
                for x, y, z, r in [
                    (0.140, 0.197, 0.324, 0.018),
                    (0.137, 0.219, 0.378, 0.022),
                    (0.124, 0.235, 0.416, 0.014),
                    (0.108, 0.208, 0.457, 0.008),
                ]
            ],
            "819264",
        )
        head.oval("263632", (s * 0.065, 0.177, 0.506), 0.011, 0.006, 0.015, 8)
        for i in range(3):
            start = V((s * 0.131, 0.179 - 0.02 * i, 0.314))
            ray = V((s * (0.093 - 0.01 * i), 0.097 - 0.054 * i, -0.145))
            limb(
                head,
                [(start, 0.021), (start + ray * 0.6, 0.013), (start + ray, 0.002)],
                "b55235",
            )
            for j in range(6):
                pt = start + ray * (0.34 + j * 0.095)
                head.line(
                    fire,
                    pt,
                    pt + V((s * 0.018, 0.034 - j * 0.003, -0.011)),
                    0.006,
                    0.001,
                    5,
                )
        for i in range(14):
            z = 0.19 - 0.031 * i
            w = 0.137 + 0.017 * cos(z * 11) - 0.017 * abs(z) * 5
            r = 0.011 + 0.006 * cos(i * 2.2)
            body.oval(
                fire if i % 3 else "e7b560",
                (s * w, 0.153 + 0.024 * sin(i * 3.7), z),
                r * 0.7,
                r,
                r * 1.15,
                7,
            )
        for name, z in [("Fore", 0.191), ("Rear", -0.192)]:
            joint = name + k
            elbow = V((s * 0.204, 0.09, z - 0.052))
            ankle = V((s * 0.218, 0.024, z + 0.055))
            upper = Piece("Newt" + joint, (s * 0.086, 0.122, z), body)
            lower = Piece("NewtShin" + joint, elbow, upper)
            foot = Piece("NewtPad" + joint, ankle, lower)
            limb(
                upper,
                [
                    ((s * 0.086, 0.133, z), 0.046),
                    ((s * 0.17, 0.112, z - 0.046), 0.044),
                    (elbow, 0.038),
                ],
                teal,
            )
            lower.oval(teal, elbow, 0.039, 0.038, 0.038, 9)
            limb(
                lower,
                [
                    (elbow, 0.038),
                    ((s * 0.215, 0.06, z - 0.012), 0.034),
                    (ankle, 0.022),
                ],
                teal,
            )
            foot.oval("698269", ankle, 0.037, 0.017, 0.036, 9)
            for j in range(4 if z > 0 else 5):
                angle = -0.46 + 0.55 * j
                length = 0.094 - 0.012 * abs(j - 1.6)
                step = V((s * sin(angle) * length, 0, cos(angle) * length))
                tip = ankle + step - Y * 0.016
                limb(
                    foot,
                    [
                        (ankle, 0.013),
                        (ankle + step * 0.52 - Y * 0.01, 0.009),
                        (tip, 0.005),
                    ],
                    "ba8750",
                )
                foot.oval("d4aa69", tip, 0.009, 0.006, 0.009, 6)


def fox():
    copper = "bf5225"
    soot = "32252a"
    body = Piece("Fox", (0, 0.396, 0))

    def pelt(j, a, p):
        return blend(copper, cloud, 0.13 - 1.07 * sin(a) + 0.1 * cos(a * 7))

    def contour(part, points, shade):
        part.sweep([((0, y, z), w, h) for y, z, w, h in points], shade, 14)

    contour(
        body,
        [
            (0.397, -0.33, 0.042, 0.04),
            (0.392, -0.25, 0.142, 0.145),
            (0.4, -0.137, 0.129, 0.131),
            (0.393, 0.057, 0.139, 0.148),
            (0.394, 0.186, 0.148, 0.176),
            (0.43, 0.254, 0.114, 0.143),
            (0.517, 0.307, 0.094, 0.111),
        ],
        pelt,
    )
    for i in range(19):
        t = i / 18
        body.lock(
            (
                0.022 * sin(i * 2),
                0.547 - 0.027 * t + 0.011 * cos(4 * t),
                0.243 - 0.446 * t,
            ),
            (0.013 * cos(i), -0.015 + 0.013 * cos(9 * t), -0.071),
            (0, 1, 0.15),
            0.037,
            "ba5828",
            "8c4025",
        )
    head = Piece("FoxHead", (0, 0.5, 0.284), body)
    contour(
        head,
        [
            (0.516, 0.209, 0.067, 0.095),
            (0.565, 0.277, 0.134, 0.138),
            (0.574, 0.373, 0.128, 0.127),
            (0.55, 0.435, 0.085, 0.073),
            (0.535, 0.528, 0.047, 0.045),
            (0.542, 0.555, 0.023, 0.026),
        ],
        pelt,
    )
    head.oval(ink, (0, 0.554, 0.556), 0.037, 0.026, 0.027, 9)
    head.oval(cloud, (0, 0.488, 0.449), 0.06, 0.026, 0.082, 9)
    for s, k in [(-1, "L"), (1, "R")]:
        eyes(head, (s * 0.083, 0.592, 0.429), 0.021, s)
        # Tear line, whisker pads and lip split.
        limb(
            head,
            [
                ((s * 0.058, 0.569, 0.465), 0.001),
                ((s * 0.074, 0.579, 0.443), 0.008),
                ((s * 0.099, 0.591, 0.422), 0.003),
            ],
            soot,
        )
        limb(
            head,
            [
                ((s * 0.028, 0.507, 0.532), 0.002),
                ((s * 0.056, 0.503, 0.46), 0.006),
                ((s * 0.075, 0.506, 0.423), 0.001),
            ],
            soot,
        )
        head.oval("f1d7ac", (s * 0.031, 0.524, 0.497), 0.029, 0.019, 0.041, 7)
        for j in range(3):
            head.line(
                cloud,
                (s * 0.049, 0.524 + 0.005 * j, 0.51),
                (s * (0.111 + 0.008 * j), 0.522 + 0.012 * j, 0.417 + 0.021 * j),
                0.0018,
                0.0003,
                4,
            )
        for i in range(9):
            t = i / 8
            head.lock(
                (s * (0.096 + 0.034 * t), 0.573 - 0.054 * t, 0.401 - 0.078 * t),
                (s * (0.049 + 0.019 * sin(i)), -0.04, -0.09 + 0.017 * cos(3 * i)),
                (s, 0.31, 0.4),
                0.023,
                "d96d35" if i < 4 else cloud,
                "a4654d",
            )
        ear = Piece("BrushEar" + k, (s * 0.075, 0.638, 0.306), head)
        limb(
            ear,
            [
                ((s * 0.074, 0.624, 0.31), 0.078),
                ((s * 0.106, 0.745, 0.298), 0.044),
                ((s * 0.13, 0.807, 0.302), 0.007),
            ],
            soot,
        )
        limb(
            ear,
            [
                ((s * 0.077, 0.641, 0.345), 0.058),
                ((s * 0.104, 0.719, 0.334), 0.03),
                ((s * 0.121, 0.777, 0.326), 0.004),
            ],
            "cc8969",
        )
        limb(
            head,
            [
                ((s * 0.053, 0.619, 0.439), 0.013),
                ((s * 0.105, 0.636, 0.404), 0.018),
                ((s * 0.12, 0.64, 0.371), 0.004),
            ],
            cloud,
        )
        limb(
            head,
            [
                ((s * 0.056, 0.514, 0.414), 0.046),
                ((s * 0.119, 0.52, 0.35), 0.06),
                ((s * 0.182, 0.509, 0.273), 0.008),
            ],
            cloud,
        )
        for i in range(11):
            v = i / 10
            body.lock(
                (s * (0.026 + 0.082 * v), 0.467 + 0.015 * cos(i), 0.346 - 0.068 * v),
                (s * (0.013 + 0.041 * v), -0.116 - 0.026 * cos(i), -0.066),
                (s * 0.71, 0.0, 1.0),
                0.033,
                cloud,
                "bda486",
            )
            body.lock(
                (s * 0.132, 0.428 + 0.031 * sin(i * 2), 0.243 - 0.037 * i),
                (s * 0.017, -0.036, -0.081),
                (s, 0.35, 0.16),
                0.033,
                "c25e2b",
                "9c4725",
            )
        for i in range(4):
            limb(
                body,
                [
                    ((s * 0.062, 0.529, 0.295), 0.072),
                    ((s * (0.062 + i * 0.016), 0.347, 0.288 - i * 0.016), 0.049),
                    (
                        (s * (0.051 + i * 0.02), 0.246 + i * 0.014, 0.261 - i * 0.014),
                        0.006,
                    ),
                ],
                cloud,
            )
        for end, z, bend in [("Front", 0.172, -0.09), ("Hind", -0.227, 0.104)]:
            x = s * 0.095
            leg = Piece("Fox" + end + k, (x, 0.404, z), body)
            elbow = (x, 0.232, z + bend)
            upper = 0.086 if end == "Front" else 0.102
            limb(
                leg,
                [
                    ((x, 0.474, z), 0.034),
                    ((x, 0.411, z), upper * 0.86),
                    ((x, 0.362, z + 0.25 * bend), upper),
                    ((x, 0.291, z + 0.73 * bend), 0.061),
                    (elbow, 0.043),
                    ((x, 0.211, z + bend), 0.024),
                ],
                lambda j, a, p: blend(copper, soot, 0.22 * max(0, j - 2)),
            )
            shin = Piece(end + "Shin" + k, elbow, leg)
            limb(
                shin,
                [
                    ((x, 0.257, z + bend), 0.024),
                    (elbow, 0.041),
                    ((x, 0.16, z + 0.51 * bend), 0.032),
                    ((x, 0.093, z + 0.03 * bend), 0.023),
                    ((x, 0.046, z), 0.029),
                ],
                lambda j, a, p: blend(copper, soot, 0.56 + 0.18 * j),
            )
            paw = Piece(end + "Paw" + k, (x, 0.058, z), shin)
            paw.oval(soot, (x, 0.032, z + 0.018), 0.041, 0.031, 0.056, 8)
            toes(paw, x, z + 0.05, soot)
    tail = Piece("Brush", (0, 0.411, -0.266), body)
    contour(
        tail,
        [
            (0.411, -0.266, 0.057, 0.058),
            (0.369, -0.362, 0.074, 0.085),
            (0.259, -0.495, 0.106, 0.113),
            (0.207, -0.658, 0.119, 0.123),
            (0.192, -0.773, 0.108, 0.111),
            (0.237, -0.892, 0.058, 0.069),
            (0.295, -0.971, 0.004, 0.006),
        ],
        lambda j, a, p: (
            cloud if j >= 5 else blend(copper, bark, 0.2 + 0.2 * sin(a * 7))
        ),
    )
    for i in range(8):
        t = i / 7
        for j in range(7):
            a = tau * j / 7 + i * 0.65
            w = 0.062 + 0.045 * sin(t * 2.62)
            y = 0.347 - 0.162 * sin(t * 1.88)
            tail.lock(
                (w * cos(a), y + w * sin(a), -0.38 - 0.422 * t),
                (
                    0.010 * cos(a),
                    0.014 * sin(a) - 0.056 * cos(2.3 * t),
                    -0.119 + 0.018 * sin(i + j),
                ),
                (cos(a), sin(a), 0),
                0.027,
                "f4d9b2" if i >= 6 else "b94c26",
                "b98a5e" if i >= 6 else bark,
            )


fox()
hare()
tidepool()
newt()
emit("hedgerow")

"""Ambient creatures in Godot metres +Z forward. Blender -b -P art/hedgerow.py."""

from pathlib import Path
from math import sin, cos, tau
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import V, Y, Piece, emit, blend

ink, cloud, amber, bark = "171422", "f4e6c8", "c48948", "805443"


def eyes(p, pt, r, s):
    c = V(pt)
    v = V((s * 0.71, 0.09, 0.7))
    p.oval(amber, c, r, r, r, 9, 1)
    p.oval(ink, c + v * r * 0.28, r * 0.83, r * 0.93, r * 0.81, 9, 1)
    p.oval("ffffea", c + v * r + Y * r * 0.4, r * 0.2, r * 0.18, r * 0.21, 6, 1)


def limb(part, points, color):
    part.sweep([(p, r, r * 0.94) for p, r in points], color, 8)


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
        eyes(head, (s * 0.106, 0.435, 0.345), 0.026, s)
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
        haunch.oval("936550", (s * 0.137, 0.211, -0.162), 0.091, 0.152, 0.157)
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
        fore.oval(cloud, (s * 0.088, 0.04, 0.237), 0.047, 0.038, 0.083, 8)


def tidepool():
    red = "a44237"
    coral = "ed825b"
    body = Piece("Crab", (0, 0.163, 0))
    body.oval(red, (0, 0.144, 0.006), 0.244, 0.129, 0.199, 16)
    body.oval(coral, (0, 0.197, 0.002), 0.234, 0.106, 0.193, 16)
    for i in range(20):
        a = tau * i / 20
        p = V((0.219 * sin(a), 0.213, 0.187 * cos(a)))
        body.line(red, p, p * 1.22, 0.029, 0.003, 6)
    for s, k in [(-1, "L"), (1, "R")]:
        for i in range(4):
            a = i * 0.539
            body.oval(
                cloud,
                (s * (0.139 + 0.03 * cos(a)), 0.263 - 0.006 * i, 0.102 - i * 0.059),
                0.026,
                0.013,
                0.027,
                7,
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
                limb(legs, [((s * 0.15, 0.143, z), 0.038), (elbow, 0.031)], red)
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
        claw.oval(coral, (s * 0.291, 0.211, 0.314), 0.087, 0.101, 0.091)
        for v in [-1, 1]:
            limb(
                claw,
                [
                    ((s * 0.291, 0.219 + v * 0.049, 0.341), 0.051),
                    ((s * 0.269, 0.231 + v * 0.052, 0.425), 0.032),
                    ((s * 0.217, 0.246 + v * 0.025, 0.497), 0.003),
                ],
                red,
            )


def newt():
    teal = "345563"
    fire = "ff9549"
    body = Piece("Newt", (0, 0.127, 0))
    body.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (0.101, -0.35, 0.062, 0.045),
                (0.127, -0.228, 0.111, 0.093),
                (0.128, 0, 0.156, 0.124),
                (0.119, 0.174, 0.124, 0.096),
                (0.153, 0.277, 0.085, 0.082),
            ]
        ],
        lambda i, a, p: blend(teal, "b5a06c", 0.76 * sin(a)),
        15,
    )
    head = Piece("NewtHead", (0, 0.156, 0.223), body)
    head.oval(teal, (0, 0.164, 0.341), 0.163, 0.104, 0.192, 16)
    head.oval("dec48d", (0, 0.117, 0.393), 0.137, 0.048, 0.145)
    tail = Piece("NewtTail", (0, 0.12, -0.252), body)
    limb(
        tail,
        [
            ((0, 0.113, -0.221), 0.09),
            ((0, 0.091, -0.392), 0.073),
            ((0.034, 0.076, -0.514), 0.05),
            ((0.067, 0.048, -0.704), 0.027),
            ((0.156, 0.022, -0.864), 0.004),
        ],
        teal,
    )
    for i in range(10):
        z = 0.214 - 0.061 * i
        h = 0.209 + 0.043 * cos(z * 6.62)
        body.line(fire, (0, h - 0.021, z), (0, h + 0.053, z - 0.056), 0.031, 0.003, 7)
    for s, k in [(-1, "L"), (1, "R")]:
        eyes(head, (s * 0.118, 0.221, 0.404), 0.041, s)
        for i in range(3):
            head.line(
                fire,
                (s * 0.111, 0.154, 0.31),
                (s * (0.227 - 0.014 * i), 0.266 - 0.053 * i, 0.188),
                0.024,
                0.005,
            )
        for i in range(8):
            z = 0.204 - 0.062 * i
            body.oval(
                fire,
                (s * (0.104 + 0.027 * cos(z * 9)), 0.181, z),
                0.024,
                0.021,
                0.019,
                6,
            )
        for name, z in [("Fore", 0.191), ("Rear", -0.192)]:
            foot = Piece("Newt" + name + k, (s * 0.086, 0.122, z), body)
            limb(
                foot,
                [
                    ((s * 0.086, 0.133, z), 0.046),
                    ((s * 0.205, 0.086, z - 0.052), 0.037),
                    ((s * 0.218, 0.029, z + 0.055), 0.027),
                ],
                teal,
            )
            for j in range(3):
                foot.line(
                    fire,
                    (s * 0.218, 0.029, z + 0.055),
                    (s * (0.225 + 0.038 * j), 0.014, z + 0.117 - 0.021 * j),
                    0.012,
                    0.003,
                    5,
                )


hare()
tidepool()
newt()
emit("hedgerow")

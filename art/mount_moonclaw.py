import itertools
import sys
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))


from mounts import Piece, bead, brass, cord, leather, ring, sides
from nocturnes import V, Y, Z, blend, emit, palette

rng = Random(509)
ash, charcoal, smoke = "655c60", "272436", "94807a"
gold, moon, indigo, ink = "ffc670", "f6e4bb", "54489e", "211d44"
iron, steel = "373558", "72709c"


def hide(j, a, p):
    hue = blend(charcoal, ash, 0.48 + 0.27 * cos(3 * a + p.z * 5) + 0.48 * (p.y - 1))
    return blend(hue, smoke, 0.17 * max(0.0, p.y - 1.2)) * rng.uniform(0.88, 1.1)


def bell(part, x, y, z, size):
    part.sweep(
        [
            ((x, y + h * size, z), size * r, size * r)
            for h, r in [
                (0, 1),
                (0.23, 1),
                (0.32, 0.82),
                (1.2, 0.65),
                (1.5, 0.35),
                (1.55, 0.2),
            ]
        ],
        lambda j, a, p: gold if j in (0, 1, 4) else indigo,
        10,
        1,
        Y,
    )
    bead(part, brass, (x, y - 0.1 * size, z), 0.38 * size)


def crescent(part, x, y, z, r, s):
    rows = []
    for i in range(13):
        a = i * 4.7 / 12 - 2.35
        w = r * (0.025 + 0.175 * cos(a * 0.66))
        rows.append(((x, y + r * sin(a), z + s * r * cos(a)), w, w))
    part.sweep(rows, gold, 7, 1)


def carapace(j, a, p):
    return blend("181635", "6365ad", 0.18 + 0.22 * cos(3 * a) + 0.095 * j)


def spine(part, path):
    part.sweep([(p, r, r * 0.75) for p, r in path], carapace, 9, 1)


def sting(body):
    joints = [
        V(p)
        for p in [
            (0, 1.124, -0.839),
            (0.184, 1.06, -1.233),
            (0.338, 1.165, -1.574),
            (0.464, 1.454, -1.848),
            (0.569, 1.807, -1.979),
            (0.691, 2.15, -1.954),
            (0.786, 2.39, -1.786),
            (0.857, 2.483, -1.534),
        ]
    ]
    parent = body
    for i, (a, b) in enumerate(itertools.pairwise(joints)):
        if i in (0, 2, 4, 6):
            parent = Piece(("Dock", "Switch", "Arch", "Sickle")[i // 2], a, parent)
        w = 0.193 - i * 0.012
        axis = (b - a).normalized()
        parent.sweep(
            [
                (a.lerp(b, t), r * w, r * w)
                for t, r in [
                    (-0.16, 0.57),
                    (0.05, 0.78),
                    (0.35, 1.04),
                    (0.68, 1.02),
                    (0.76, 1.1),
                    (0.8, 1.05),
                    (0.92, 0.736),
                    (1.16, 0.6),
                ]
            ],
            lambda j, u, p: brass if j == 4 else carapace(j, u, p),
            12,
            1,
            axis,
        )
        parent.sweep(
            [(a.lerp(b, t), w * r, w * r) for t, r in [(0.9, 0.784), (0.967, 0.744)]],
            moon,
            10,
            2,
            axis,
        )
        dorsal = V((0, axis.z, -axis.y))
        mid = a.lerp(b, 0.55)
        spine(
            parent,
            [
                (mid + dorsal * w * 0.53, 0.08),
                (mid + dorsal * w * 1.13, 0.055),
                (mid + dorsal * w * 1.59 + axis * 0.114, 0.002),
            ],
        )
    center = joints[-1] + V((0.141, 0, 0.205))
    offset = V((0.557, 0, 0.831))
    parent.oval(iron, joints[-1], 0.13, 0.165, 0.135, 12, 1)
    shell = []
    rim = []
    for i in range(19):
        a = 2.1 * (i / 9 - 1)
        radial = Y * sin(a) - offset * cos(a)
        w = 0.003 + 0.106 * cos(a * 0.743)
        shell.append((center + radial * 0.245, w * 0.75, w))
        rim.append((center + radial * (0.244 + w * 0.76), w * 0.57, w * 0.39))
    parent.sweep(shell, lambda j, a, p: blend(indigo, moon, abs(j - 9) / 9), 10, 1)
    parent.sweep(rim, moon, 9, 2)
    parent.oval(moon, center, 0.069, 0.069, 0.069, 10, 2)
    for s, _ in sides:
        cord(
            parent,
            brass,
            [
                center - offset * 0.192,
                center - offset * 0.075 + Y * 0.067 * s,
                center + Y * 0.075 * s,
                center + offset * 0.06,
            ],
            0.016,
            1,
        )


def mandibles(head, s):
    path = [
        ((s * x, y, z), r, r * 0.82)
        for x, y, z, r in [
            (0.148, 1.125, 1.436, 0.068),
            (0.235, 1.061, 1.484, 0.083),
            (0.284, 0.985, 1.551, 0.075),
            (0.297, 0.962, 1.679, 0.054),
            (0.254, 1.004, 1.798, 0.036),
            (0.185, 1.095, 1.851, 0.002),
        ]
    ]
    head.sweep(path, lambda j, a, p: blend(iron, moon, j * 0.176), 11, 1)
    head.sweep(
        [
            ((s * 0.294, 0.943, 1.604), 0.026, 0.023),
            ((s * 0.303, 0.927, 1.683), 0.019, 0.016),
            ((s * 0.271, 0.991, 1.797), 0.005, 0.005),
        ],
        moon,
        7,
        2,
    )
    for x, y, z, r in [
        (0.26, 1.376, 1.372, 0.047),
        (0.192, 1.326, 1.424, 0.035),
        (0.119, 1.306, 1.483, 0.028),
    ]:
        head.oval(ink, (s * x, y, z), r * 1.39, r * 1.32, r * 1.25, 9, 1)
        head.oval(
            moon,
            (s * (x + r * 0.33), y, z + 0.75 * r),
            r * 1.13,
            r * 0.86,
            r * 0.85,
            10,
            2,
        )
    for i in range(3):
        v = V((s * (0.372 + 0.069 * i), 1.544 - i * 0.109, 0.576 - i * 0.036))
        spine(
            head.parent,
            [
                (v, 0.118),
                (v + V((s * 0.104, 0.143, -0.075)), 0.072),
                (v + V((s * 0.19, 0.282, -0.209)), 0.003),
            ],
        )


def barrel():
    body = Piece("Barrel", (0, 1.16, 0))
    body.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-1.03, 1.18, 0.1, 0.18),
                (-0.95, 1.15, 0.28, 0.32),
                (-0.77, 1.14, 0.415, 0.412),
                (-0.51, 1.1, 0.44, 0.455),
                (-0.29, 1.08, 0.415, 0.43),
                (-0.08, 1.07, 0.428, 0.44),
                (0.16, 1.09, 0.46, 0.475),
                (0.37, 1.15, 0.49, 0.536),
                (0.58, 1.19, 0.455, 0.53),
                (0.73, 1.2, 0.414, 0.451),
                (0.888, 1.2, 0.286, 0.32),
                (0.95, 1.23, 0.14, 0.21),
            ]
        ],
        hide,
        20,
        0,
        Z,
    )
    sting(body)
    return body


def legs(body, s, side, front):
    x = s * 0.27
    if front:
        upper = Piece("Shoulder" + side, (x, 1.16, 0.6), body)
        rows = [
            (0.398, 0.563, 0.084, 0.098),
            (0.475, 0.561, 0.102, 0.113),
            (0.667, 0.525, 0.124, 0.144),
            (0.823, 0.496, 0.184, 0.2),
            (1.053, 0.536, 0.212, 0.274),
            (1.25, 0.519, 0.216, 0.261),
            (1.433, 0.44, 0.142, 0.18),
            (1.48, 0.428, 0.06, 0.09),
        ]
        pivot = (x, 0.474, 0.56)
        z = 0.6
    else:
        thigh = Piece("Haunch" + side, (x, 1.185, -0.719), body)
        thigh.sweep(
            [
                ((x, y, z), w, d)
                for y, z, w, d in [
                    (0.61, -0.545, 0.116, 0.14),
                    (0.78, -0.59, 0.161, 0.219),
                    (0.968, -0.681, 0.204, 0.271),
                    (1.215, -0.7, 0.19, 0.279),
                    (1.4, -0.677, 0.13, 0.22),
                    (1.478, -0.673, 0.061, 0.094),
                ]
            ],
            hide,
            12,
            0,
            Y,
        )
        upper = Piece("Stifle" + side, (x, 0.765, -0.538), thigh)
        rows = [
            (0.394, -0.763, 0.071, 0.091),
            (0.486, -0.793, 0.092, 0.108),
            (0.57, -0.728, 0.107, 0.118),
            (0.714, -0.598, 0.139, 0.174),
            (0.815, -0.556, 0.15, 0.172),
            (0.858, -0.545, 0.117, 0.131),
        ]
        pivot = (x, 0.475, -0.79)
        z = -0.714
    upper.sweep([((x, y, p), w, d) for y, p, w, d in rows], hide, 12, 0, Y)
    shin = Piece(("Knee" if front else "Hock") + side, pivot, upper)
    shin.sweep(
        [
            ((x, y, p), r, r * 1.09)
            for y, p, r in [
                (0.106, z, 0.084),
                (0.19, z - 0.025, 0.09),
                (0.294, z - 0.046, 0.077),
                (0.45, pivot[2], 0.087),
                (0.509, pivot[2], 0.064),
            ]
        ],
        lambda j, a, p: blend(smoke, charcoal, j * 0.34),
        10,
        0,
        Y,
    )
    shin.sweep(
        [
            ((x, y, z - 0.047), r, r * 1.08)
            for y, r in [
                (0.218, 0.099),
                (0.235, 0.101),
                (0.24, 0.098),
                (0.34, 0.091),
                (0.35, 0.096),
                (0.373, 0.096),
            ]
        ],
        lambda j, a, p: brass if j in (0, 1, 4, 5) else iron,
        10,
        1,
        Y,
    )
    hoof = Piece(("Front" if front else "Hind") + side, (x, 0.15, z), shin)
    for sign in (-1, 1):
        hoof.sweep(
            [
                ((x + sign * w, y, z + offset), r, d)
                for y, w, offset, r, d in [
                    (0.007, 0.064, 0.047, 0.056, 0.136),
                    (0.038, 0.06, 0.049, 0.062, 0.138),
                    (0.114, 0.047, 0.015, 0.05, 0.102),
                    (0.16, 0.036, 0.002, 0.042, 0.071),
                ]
            ],
            lambda j, a, p: blend("161522", ash, j * 0.17),
            9,
            3,
            Y,
        )


def crown(body):
    neck = Piece("Crest", (0, 1.28, 0.54), body)
    neck.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (0.39, 1.27, 0.325, 0.35),
                (0.6, 1.29, 0.41, 0.442),
                (0.749, 1.32, 0.41, 0.393),
                (0.92, 1.308, 0.336, 0.328),
                (1.074, 1.323, 0.273, 0.283),
                (1.152, 1.329, 0.18, 0.21),
            ]
        ],
        hide,
        16,
        0,
        Z,
    )
    head = Piece("Poll", (0, 1.35, 1.055), neck)
    head.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (0.96, 1.333, 0.154, 0.21),
                (1.067, 1.351, 0.267, 0.307),
                (1.185, 1.343, 0.301, 0.318),
                (1.296, 1.309, 0.267, 0.278),
                (1.398, 1.213, 0.212, 0.201),
                (1.525, 1.125, 0.185, 0.137),
                (1.609, 1.085, 0.155, 0.108),
            ]
        ],
        hide,
        16,
        0,
        Z,
    )
    head.oval("41313a", (0, 1.122, 1.555), 0.211, 0.13, 0.138, 16, 3)
    cord(
        head,
        charcoal,
        [
            (
                0.178 * cos(i * pi / 12),
                1.067 - 0.007 * sin(i * pi / 12),
                1.58 + 0.099 * sin(i * pi / 12),
            )
            for i in range(13)
        ],
        0.012,
    )
    cord(
        head,
        gold,
        [
            (
                0.072 * cos(i * tau / 20),
                1.005 + 0.072 * sin(i * tau / 20),
                1.692 - 0.023 * sin(i * tau / 20),
            )
            for i in range(21)
        ],
        0.013,
        1,
    )
    for s, side in sides:
        head.oval("161524", (s * 0.109, 1.16, 1.663), 0.05, 0.032, 0.017, 9, 3)
        mandibles(head, s)
        head.sweep(
            [
                ((s * x, y, z), r, r * 0.63)
                for x, y, z, r in [
                    (0.139, 1.404, 1.414, 0.028),
                    (0.214, 1.42, 1.38, 0.052),
                    (0.284, 1.456, 1.304, 0.046),
                    (0.267, 1.459, 1.215, 0.032),
                ]
            ],
            ash,
        )
        ear = Piece("Ear" + side, (s * 0.233, 1.43, 1.11), head)
        ear.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.226, 1.43, 1.11, 0.03, 0.036),
                    (0.352, 1.382, 1.084, 0.058, 0.09),
                    (0.483, 1.322, 1.051, 0.048, 0.08),
                    (0.56, 1.288, 1.067, 0.017, 0.021),
                ]
            ],
            lambda j, a, p: blend(charcoal, "976b6a", (p.z - 1.063) * 11),
            10,
        )
        ring(ear, (s * 0.48, 1.285, 1.07), 0.053, 0.008)
        bell(ear, s * 0.48, 1.18, 1.07, 0.035)
        horns(head, s)
        cord(
            head,
            leather,
            [
                (s * 0.255, 1.54, 1.125),
                (s * 0.311, 1.371, 1.207),
                (s * 0.269, 1.273, 1.306),
                (s * 0.211, 1.19, 1.433),
            ],
            0.024,
        )
        ring(head, (s * 0.221, 1.189, 1.439), 0.049, 0.01)
        cord(
            head,
            leather,
            [
                (0, 1.373, 1.447),
                (s * 0.129, 1.332, 1.45),
                (s * 0.212, 1.223, 1.444),
                (s * 0.193, 1.112, 1.426),
                (0, 1.007, 1.413),
            ],
            0.02,
        )
    head.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (1.34, 1.463, 0.018, 0.017),
                (1.465, 1.401, 0.139, 0.053),
                (1.571, 1.334, 0.19, 0.066),
                (1.643, 1.228, 0.205, 0.084),
                (1.679, 1.177, 0.132, 0.047),
            ]
        ],
        iron,
        10,
        1,
    )
    for s, _ in sides:
        cord(
            head,
            gold,
            [
                (0, 1.349, 1.47),
                (s * 0.144, 1.465, 1.413),
                (s * 0.196, 1.571, 1.334),
                (s * 0.205, 1.643, 1.228),
                (s * 0.135, 1.68, 1.177),
            ],
            0.011,
            1,
        )
    head.oval(brass, (0, 1.515, 1.432), 0.065, 0.069, 0.026, 10, 1)
    head.oval(indigo, (0, 1.516, 1.456), 0.045, 0.05, 0.016, 10, 1)


def horns(head, s):
    path = [
        (0.139, 1.549, 1.164, 0.139),
        (0.258, 1.551, 1.168, 0.15),
        (0.385, 1.495, 1.162, 0.123),
        (0.525, 1.467, 1.139, 0.098),
        (0.652, 1.469, 1.097, 0.083),
        (0.787, 1.529, 1.015, 0.071),
        (0.889, 1.648, 0.865, 0.057),
        (0.928, 1.784, 0.692, 0.043),
        (0.895, 1.92, 0.539, 0.029),
        (0.819, 2.028, 0.464, 0.015),
        (0.76, 2.085, 0.44, 0.001),
    ]
    head.sweep(
        [((s * x, y, z), r, r) for x, y, z, r in path],
        lambda j, a, p: blend("70574c", moon, 0.105 * j + 0.055 * cos(5 * a)),
        13,
        3,
    )
    for i in [2, 3, 6]:
        x, y, z, r = path[i]
        v = V((s * x, y, z))
        t = (V(path[i + 1][:3]) - V(path[i - 1][:3])).normalized()
        t.x *= s
        head.sweep(
            [
                (v + t * w, r * f, r * f)
                for w, f in [
                    (-0.036, 1.2),
                    (-0.024, 1.2),
                    (-0.021, 1.15),
                    (0.018, 1.11),
                    (0.021, 1.15),
                    (0.032, 1.15),
                ]
            ],
            lambda j, a, p: indigo if j in (2, 3) else brass,
            14,
            1,
        )


def saddle(body):
    seat = Piece("Saddle", (0, 1.583, -0.145), body)
    seat.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-0.747, 1.292, 0.44, 0.286),
                (-0.674, 1.283, 0.459, 0.307),
                (-0.462, 1.265, 0.465, 0.299),
                (-0.217, 1.244, 0.446, 0.299),
                (0.109, 1.242, 0.452, 0.319),
                (0.233, 1.253, 0.443, 0.336),
            ]
        ],
        lambda j, a, p: blend(ink, indigo, 0.58 + 0.37 * cos(a * 7)),
        18,
        3,
        Z,
    )
    seat.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-0.5, 1.586, 0.228, 0.127),
                (-0.439, 1.589, 0.287, 0.135),
                (-0.363, 1.543, 0.312, 0.077),
                (-0.179, 1.491, 0.328, 0.089),
                (0.028, 1.506, 0.281, 0.096),
                (0.118, 1.568, 0.239, 0.117),
                (0.168, 1.585, 0.195, 0.062),
            ]
        ],
        leather,
        14,
        3,
        Z,
    )
    for s, _ in sides:
        cord(
            seat,
            brass,
            [
                (s * 0.455, 1.353, -0.711),
                (s * 0.469, 1.177, -0.571),
                (s * 0.453, 1.082, -0.28),
                (s * 0.458, 1.135, 0.149),
                (s * 0.424, 1.366, 0.209),
            ],
            0.012,
            1,
        )
        cord(
            seat,
            leather,
            [
                (s * 0.309, 1.543, -0.149),
                (s * 0.446, 1.389, -0.089),
                (s * 0.524, 1.267, 0.037),
                (s * 0.639, 1.128, 0.094),
            ],
            0.032,
        )
        cord(
            seat,
            brass,
            [
                (s * x, y, 0.094)
                for x, y in [
                    (0.639, 1.128),
                    (0.739, 1.06),
                    (0.754, 0.918),
                    (0.533, 0.918),
                    (0.54, 1.06),
                    (0.639, 1.128),
                ]
            ],
            0.018,
            1,
        )
        crescent(seat, s * 0.478, 1.309, -0.539, 0.103, 1)
        for i in range(3):
            seat.oval(
                steel if i % 2 else iron,
                (s * (0.43 - 0.017 * i), 1.063 + 0.165 * i, 0.585 - 0.023 * i),
                0.106,
                0.174,
                0.253 + 0.016 * i,
                14,
                1,
            )
            cord(
                seat,
                brass,
                [
                    (
                        s * (0.452 - 0.016 * i + 0.085 * sin(a)),
                        1.072 + 0.165 * i - 0.164 * sin(a),
                        0.584 - 0.023 * i + 0.252 * cos(a),
                    )
                    for a in [pi * j / 12 for j in range(13)]
                ],
                0.013,
                1,
            )
        crescent(seat, s * 0.517, 1.389, 0.535, 0.108, -1)
        for i in range(3):
            x = s * (0.394 - 0.134 * i)
            z = 0.795 + 0.107 * i - 0.017 * i * i
            cord(seat, leather, [(x, 1.15, z), (x, 0.872, z)], 0.026)
            bell(seat, x, 0.819, z, 0.069)
        cord(
            seat,
            brass,
            [
                (s * 0.52, 1.195, 0.631),
                (s * 0.411, 1.081, 0.821),
                (s * 0.27, 1.036, 0.92),
                (0, 0.981, 0.984),
            ],
            0.024,
            1,
        )
        cord(
            seat,
            leather,
            [
                (s * 0.22, 1.19, 1.438),
                (s * 0.392, 1.212, 0.963),
                (s * 0.549, 1.401, 0.569),
                (s * 0.42, 1.682, 0.534),
                (s * 0.284, 1.938, 0.552),
                (s * 0.236, 2.16, 0.426),
            ],
            0.014,
        )
    bell(seat, 0, 0.764, 0.992, 0.119)


def moonclaw():
    palette[0].name = "Ash hide"
    palette[1].name = "Cloister bronze"
    palette[3].name = "Indigo regalia"
    metal = palette[1].node_tree.nodes["Principled BSDF"]
    metal.inputs["Roughness"].default_value = 0.69
    metal.inputs["Metallic"].default_value = 0.22
    palette[2].name = "Moonfire"
    light = palette[2].node_tree.nodes["Principled BSDF"]
    light.inputs["Base Color"].default_value = (0.15, 0.54, 0.94, 1)
    light.inputs["Emission Color"].default_value = (0.09, 0.65, 1.0, 1)
    light.inputs["Emission Strength"].default_value = 2.2
    body = barrel()
    for s, side in sides:
        legs(body, s, side, True)
        legs(body, s, side, False)
    crown(body)
    saddle(body)
    emit("mount_moonclaw")


if __name__ == "__main__":
    moonclaw()

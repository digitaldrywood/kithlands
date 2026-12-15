import sys
from itertools import pairwise
from math import cos, pi, sin
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mounts import bead, brass, cord, leather, ring, sides
from nocturnes import Piece, V, Y, Z, blend, emit, palette

rng = Random(102)
navy, sea, sky, reef = "101c35", "12577a", "4cbcc1", "1a7c92"
ivory, amber, copper = "f5e9c6", "ffbe49", "c55828"
ink, slate = "151725", "39415a"


def scales(j, a, p):
    color = blend(sea, reef, 0.38 + 0.33 * sin(p.z * 7 + a * 4))
    color = blend(color, navy, 0.82 * sin(a) + 0.11 * cos(p.z * 13))
    return blend(color, ivory, (-sin(a) - 0.43) * 2) * rng.uniform(0.86, 1.08)


def vane(part, start, end, out, width, shade, tip, bend=0.03):
    base = V(start)
    span = V(end) - base
    side = span.cross(V(out)).normalized()
    normal = side.cross(span).normalized()
    rows = []
    for t, w in [
        (0, 0.21),
        (0.22, 0.82),
        (0.47, 1),
        (0.72, 0.85),
        (0.88, 0.59),
        (1, 0.017),
    ]:
        point = base + t * span + normal * (sin(t * pi) * bend)
        tone = blend(shade, tip, max(0, (t - 0.62) * 2.63))
        rows.append(
            [
                part.vert(
                    point + side * x * width * w + normal * (1 - abs(x)) * width * 0.29,
                    blend(navy, tone, (1.0 - abs(x) * 0.37) * (0.75 + 0.25 * t)),
                )
                for x in [-1, 0, 1]
            ]
        )
    for a, b in pairwise(rows):
        for i in (0, 1):
            part.face(0, a[i], a[i + 1], b[i + 1], b[i])


def wing(body, s, side):
    arm = Piece("Wing" + side, (s * 0.23, 1.35, 0.423), body)
    arm.sweep(
        [
            ((s * x, y, z), w, d)
            for x, y, z, w, d in [
                (0.21, 1.343, 0.425, 0.114, 0.142),
                (0.401, 1.458, 0.452, 0.117, 0.129),
                (0.574, 1.543, 0.281, 0.108, 0.127),
                (0.674, 1.566, 0.046, 0.096, 0.122),
                (0.714, 1.541, -0.146, 0.078, 0.074),
                (0.792, 1.501, -0.474, 0.036, 0.05),
            ]
        ],
        sea,
        11,
    )
    outside = (s * 0.83, -0.55, 0.05)
    for i in range(13):
        t = i / 12
        root = (s * (0.751 - 0.23 * t), 1.541 - 0.113 * t, -0.245 + 0.537 * t)
        end = (
            s * (1.237 - 0.648 * t),
            1.711 - 1.172 * t + 0.501 * t * t,
            -1.671 + 1.35 * t,
        )
        vane(
            arm,
            root,
            end,
            outside,
            0.154 - 0.032 * t,
            blend(sea, navy, t * 0.75),
            ivory if i in (0, 1, 2, 6, 9) else sky,
            0.052,
        )
    for tier in range(2):
        for i in range(10):
            t = i / 9
            root = (s * (0.704 - 0.293 * t), 1.57 - 0.11 * t, -0.144 + 0.546 * t)
            end = (
                s * (1.02 - 0.469 * t - 0.08 * tier),
                1.692 - 0.428 * t + 0.032 * tier,
                -0.934 + 0.771 * t + 0.231 * tier,
            )
            vane(
                arm,
                root,
                end,
                (-s * 0.81, 0.55, 0),
                0.14 - 0.028 * tier,
                reef if tier else copper,
                sky if tier else ivory,
                0.075 + 0.038 * tier,
            )
    for row in range(3):
        for i in range(10):
            t = i / 9
            root = (
                s * (0.728 - 0.319 * t + 0.02 * row),
                1.576 - 0.098 * t,
                -0.176 + 0.586 * t,
            )
            end = (
                s * (1.154 - 0.465 * t - 0.035 * row),
                1.53 - 0.45 * t + 0.076 * row,
                -1.013 + 0.79 * t + 0.16 * row,
            )
            shade = [ivory, reef, copper][row]
            vane(
                arm,
                root,
                end,
                outside,
                0.126 - 0.015 * row,
                shade,
                [amber, sky, amber][row],
                0.116 + 0.03 * row,
            )
    for i in range(6):
        t = i / 5
        vane(
            arm,
            (s * (0.294 + 0.274 * t), 1.391 + 0.184 * t, 0.481 - 0.198 * t),
            (s * (0.566 + 0.248 * t), 1.528 + 0.176 * t, 0.208 - 0.528 * t),
            outside,
            0.091,
            sea,
            sky,
            0.099,
        )
    arm.sweep(
        [
            ((s * x, y, z), w, w)
            for x, y, z, w in [
                (0.371, 1.473, 0.403, 0.062),
                (0.458, 1.596, 0.395, 0.057),
                (0.529, 1.697, 0.321, 0.032),
                (0.544, 1.721, 0.223, 0.002),
            ]
        ],
        ivory,
        8,
        3,
    )


def barrel():
    body = Piece("Barrel", (0, 1.116, 0))
    body.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-1.011, 1.192, 0.126, 0.159),
                (-0.882, 1.178, 0.201, 0.221),
                (-0.728, 1.149, 0.308, 0.311),
                (-0.51, 1.143, 0.312, 0.323),
                (-0.319, 1.113, 0.263, 0.272),
                (-0.099, 1.092, 0.298, 0.318),
                (0.162, 1.117, 0.358, 0.378),
                (0.328, 1.168, 0.364, 0.422),
                (0.512, 1.196, 0.308, 0.381),
                (0.67, 1.215, 0.251, 0.28),
                (0.74, 1.257, 0.177, 0.183),
            ]
        ],
        scales,
        18,
        0,
        Z,
    )
    dock = Piece("Dock", (0, 1.185, -0.824), body)
    dock.sweep(
        [
            ((0, y, z), r, r * 1.1)
            for z, y, r in [
                (-1.643, 0.738, 0.081),
                (-1.514, 0.802, 0.093),
                (-1.336, 0.917, 0.124),
                (-1.139, 1.066, 0.156),
                (-0.955, 1.153, 0.189),
                (-0.827, 1.185, 0.212),
                (-0.713, 1.174, 0.216),
            ]
        ],
        scales,
        13,
        0,
        Z,
    )
    switch = Piece("Switch", (0, 0.782, -1.561), dock)
    switch.sweep(
        [
            ((0, y, z), r, r)
            for z, y, r in [
                (-2.482, 0.618, 0.018),
                (-2.3, 0.566, 0.039),
                (-2.093, 0.56, 0.051),
                (-1.853, 0.633, 0.066),
                (-1.628, 0.744, 0.085),
                (-1.492, 0.806, 0.083),
            ]
        ],
        scales,
        11,
        0,
        Z,
    )
    for i in range(7):
        t = i / 6
        part = dock if i < 4 else switch
        y = [1.235, 1.121, 0.984, 0.852, 0.72, 0.606, 0.553][i]
        z = -0.85 - 1.27 * t
        vane(
            part,
            (0, y, z),
            (0, y + 0.247 - 0.078 * t, z - 0.246),
            (1, 0, 0),
            0.104,
            copper,
            amber,
        )
    for s, _ in sides:
        for i in range(5):
            t = i / 4
            vane(
                switch,
                (0, 0.57, -2.12 + 0.204 * t),
                (s * (0.13 + 0.15 * t), 0.863 - 0.253 * t, -2.862 + 0.593 * t),
                (0, 1, 0),
                0.081,
                sea,
                ivory if i % 2 else sky,
                0.067,
            )
        vane(
            switch,
            (0, 0.599, -2.328),
            (s * 0.068, 1.019, -2.963),
            (s * 0.6, 0.8, 0),
            0.089,
            copper,
            amber,
        )
    return body


def legs(body, s, side, front):
    x = 0.205 * s
    if front:
        upper = Piece("Shoulder" + side, (x, 1.158, 0.457), body)
        rows = [
            (0.47, 0.526, 0.069, 0.084),
            (0.567, 0.543, 0.093, 0.097),
            (0.692, 0.472, 0.087, 0.108),
            (0.81, 0.369, 0.104, 0.152),
            (0.938, 0.349, 0.147, 0.174),
            (1.153, 0.416, 0.171, 0.224),
            (1.36, 0.39, 0.117, 0.169),
            (1.438, 0.368, 0.054, 0.088),
        ]
        axis = (x, 0.548, 0.536)
        z = 0.497
    else:
        hip = Piece("Haunch" + side, (x, 1.176, -0.647), body)
        hip.sweep(
            [
                ((x, y, z), w, d)
                for y, z, w, d in [
                    (0.644, -0.438, 0.082, 0.093),
                    (0.761, -0.442, 0.118, 0.142),
                    (0.954, -0.549, 0.154, 0.217),
                    (1.126, -0.621, 0.162, 0.236),
                    (1.274, -0.659, 0.136, 0.194),
                    (1.405, -0.656, 0.073, 0.127),
                ]
            ],
            sea,
            12,
            0,
            Y,
        )
        upper = Piece("Stifle" + side, (x, 0.771, -0.446), hip)
        rows = [
            (0.411, -0.771, 0.053, 0.078),
            (0.506, -0.756, 0.071, 0.099),
            (0.633, -0.659, 0.083, 0.108),
            (0.768, -0.488, 0.115, 0.154),
            (0.865, -0.48, 0.084, 0.115),
        ]
        axis = (x, 0.489, -0.758)
        z = -0.63
    upper.sweep(
        [((x, y, p), w, d) for y, p, w, d in rows],
        lambda j, a, p: blend(navy, reef, (p.y - 0.58) * 1.45 + 0.14 * cos(a * 3)),
        12,
        0,
        Y,
    )
    shin = Piece(("Knee" if front else "Hock") + side, axis, upper)
    shin.sweep(
        [
            ((x, y, p), r, r * 1.16)
            for y, p, r in [
                (0.113, z, 0.07),
                (0.179, z - 0.024, 0.068),
                (0.279, z - 0.044, 0.054),
                (axis[1] - 0.067, axis[2], 0.069),
                (axis[1] + 0.053, axis[2], 0.062),
            ]
        ],
        lambda j, a, p: blend(copper, navy, j * 0.246),
        10,
        0,
        Y,
    )
    shin.line(brass, (x, 0.256, z - 0.041), (x, 0.302, z - 0.05), 0.069, m=1, n=11)
    for i in range(3):
        vane(
            shin,
            (x + s * 0.044, axis[1] - 0.066 * i, axis[2]),
            (x + s * 0.072, axis[1] + 0.103 - 0.113 * i, axis[2] - 0.229 + 0.035 * i),
            (s, 0, 0),
            0.052,
            sea,
            ivory,
        )
    foot = Piece(("Front" if front else "Hind") + side, (x, 0.145, z), shin)
    foot.oval(copper, (x, 0.103, z), 0.091, 0.078, 0.115, 10)
    for toe in [-1, 0, 1]:
        foot.sweep(
            [
                ((x + toe * w, y, z + d - 0.026 * abs(toe)), r, r)
                for w, y, d, r in [
                    (0.033, 0.091, 0.013, 0.049),
                    (0.056, 0.075, 0.116, 0.045),
                    (0.081, 0.057, 0.183, 0.035),
                    (0.091, 0.043, 0.226, 0.023),
                    (0.102, 0.006, 0.27, 0.002),
                ]
            ],
            lambda j, a, p: amber if j < 2 else slate,
            8,
            3,
        )


def crest(body):
    neck = Piece("Crest", (0, 1.234, 0.51), body)
    neck.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (1.083, 0.51, 0.205, 0.242),
                (1.285, 0.555, 0.285, 0.282),
                (1.476, 0.586, 0.264, 0.275),
                (1.67, 0.629, 0.203, 0.225),
                (1.798, 0.734, 0.177, 0.211),
                (1.904, 0.844, 0.168, 0.208),
                (1.981, 0.942, 0.133, 0.137),
            ]
        ],
        lambda j, a, p: blend(
            blend(navy, sea, 0.8 + 0.28 * cos(a * 6)), ivory, (-sin(a) - 0.524) * 3
        ),
        15,
        0,
        Y,
    )
    for i in range(6):
        t = i / 5
        vane(
            neck,
            (0, 1.528 + t * 0.386, 0.388 + t * 0.276),
            (0, 1.599 + t * 0.474, 0.107 + t * 0.173),
            (1, 0, 0),
            0.071,
            sea,
            amber,
        )
    head = Piece("Poll", (0, 1.906, 0.864), neck)
    head.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (0.735, 1.974, 0.101, 0.104),
                (0.817, 1.978, 0.188, 0.169),
                (0.946, 1.98, 0.231, 0.214),
                (1.077, 1.972, 0.201, 0.188),
                (1.203, 1.925, 0.148, 0.118),
                (1.362, 1.876, 0.127, 0.089),
                (1.456, 1.859, 0.101, 0.061),
            ]
        ],
        scales,
        16,
        0,
        Z,
    )
    head.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (1.302, 1.891, 0.119, 0.089),
                (1.43, 1.865, 0.114, 0.08),
                (1.515, 1.821, 0.079, 0.066),
                (1.54, 1.76, 0.036, 0.047),
                (1.511, 1.713, 0.012, 0.013),
            ]
        ],
        lambda j, a, p: blend(amber, ink, (j - 1) * 0.38),
        12,
        3,
        Z,
    )
    head.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (0.933, 1.836, 0.192, 0.091),
                (1.139, 1.804, 0.153, 0.067),
                (1.34, 1.782, 0.123, 0.049),
                (1.465, 1.766, 0.058, 0.026),
            ]
        ],
        ivory,
        11,
        0,
        Z,
    )
    for s, side in sides:
        cord(
            head,
            ink,
            [
                (s * 0.17, 1.865, 1.106),
                (s * 0.149, 1.857, 1.203),
                (s * 0.124, 1.818, 1.351),
                (s * 0.084, 1.804, 1.469),
            ],
            0.012,
        )
        head.oval(ink, (s * 0.094, 1.893, 1.454), 0.021, 0.015, 0.035, 8, 3)
        head.oval(ink, (s * 0.181, 2.007, 1.079), 0.055, 0.061, 0.074, 12, 3)
        head.oval(amber, (s * 0.206, 2.007, 1.105), 0.042, 0.044, 0.052, 11, 3)
        head.oval(ink, (s * 0.231, 2.007, 1.131), 0.021, 0.032, 0.021, 9, 3)
        bead(head, ivory, (s * 0.245, 2.028, 1.144), 0.011)
        head.sweep(
            [
                ((s * x, y, z), r, r * 0.69)
                for x, y, z, r in [
                    (0.125, 2.033, 1.182, 0.022),
                    (0.194, 2.072, 1.094, 0.054),
                    (0.211, 2.115, 0.947, 0.06),
                    (0.226, 2.137, 0.808, 0.016),
                ]
            ],
            sky,
            9,
        )
        head.sweep(
            [
                ((s * x, y, z), r, r)
                for x, y, z, r in [
                    (0.129, 2.108, 0.962, 0.087),
                    (0.169, 2.197, 0.881, 0.074),
                    (0.204, 2.251, 0.762, 0.054),
                    (0.233, 2.31, 0.607, 0.039),
                    (0.218, 2.386, 0.481, 0.019),
                    (0.179, 2.469, 0.412, 0.001),
                ]
            ],
            lambda j, a, p: blend(copper, ivory, j * 0.29),
            10,
            3,
        )
        ear = Piece("Ear" + side, (s * 0.187, 2.016, 0.909), head)
        ear.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.164, 1.99, 0.96, 0.046, 0.06),
                    (0.255, 2.012, 0.843, 0.073, 0.097),
                    (0.342, 2.086, 0.708, 0.063, 0.061),
                    (0.405, 2.119, 0.612, 0.007, 0.009),
                ]
            ],
            sea,
            10,
        )
        for i in range(5):
            vane(
                head,
                (s * 0.202, 2.008 - 0.036 * i, 1.003),
                (s * (0.391 - 0.024 * i), 2.05 - 0.105 * i, 0.586 + 0.026 * i),
                (s, 0, 0),
                0.069,
                sky if i < 3 else sea,
                ivory,
            )
        for i in range(3):
            head.line(
                ivory,
                (s * (0.146 - 0.009 * i), 1.856 - 0.015 * i, 1.219 + 0.055 * i),
                (s * (0.153 - 0.008 * i), 1.796 - 0.011 * i, 1.198 + 0.055 * i),
                0.018,
                0.002,
            )
        cord(
            head,
            leather,
            [
                (s * 0.122, 2.149, 0.864),
                (s * 0.226, 2.035, 0.942),
                (s * 0.237, 1.928, 1.013),
                (s * 0.161, 1.878, 1.252),
            ],
            0.023,
        )
        ring(head, (s * 0.163, 1.873, 1.25), 0.043, 0.009)
        cord(
            head,
            leather,
            [
                (0, 2.028, 1.247),
                (s * 0.111, 1.992, 1.247),
                (s * 0.154, 1.911, 1.247),
                (s * 0.137, 1.787, 1.247),
                (0, 1.737, 1.247),
            ],
            0.017,
        )
    for i in range(6):
        vane(
            head,
            (0, 2.116, 0.82 + 0.056 * i),
            (0, 2.368 - 0.047 * i, 0.291 + 0.137 * i),
            (1, 0, 0),
            0.089,
            copper,
            amber,
        )


def saddle(body):
    seat = Piece("Saddle", (0, 1.498, -0.148), body)
    seat.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-0.651, 1.284, 0.303, 0.219),
                (-0.537, 1.264, 0.342, 0.243),
                (-0.31, 1.242, 0.322, 0.232),
                (-0.099, 1.198, 0.34, 0.256),
                (0.113, 1.237, 0.368, 0.274),
                (0.222, 1.265, 0.356, 0.259),
            ]
        ],
        copper,
        15,
        3,
        Z,
    )
    seat.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-0.46, 1.522, 0.241, 0.127),
                (-0.381, 1.524, 0.258, 0.111),
                (-0.283, 1.469, 0.249, 0.058),
                (-0.098, 1.446, 0.253, 0.055),
                (0.017, 1.479, 0.225, 0.064),
                (0.086, 1.529, 0.198, 0.101),
                (0.132, 1.537, 0.177, 0.081),
            ]
        ],
        leather,
        15,
        3,
        Z,
    )
    for s, _ in sides:
        cord(
            seat,
            brass,
            [
                (s * 0.339, 1.292, -0.539),
                (s * 0.329, 1.156, -0.356),
                (s * 0.339, 1.131, -0.084),
                (s * 0.372, 1.227, 0.103),
            ],
            0.013,
            1,
        )
        cord(
            seat,
            leather,
            [
                (s * 0.17, 1.883, 1.25),
                (s * 0.291, 1.712, 0.819),
                (s * 0.254, 1.694, 0.552),
                (s * 0.176, 1.946, 0.238),
            ],
            0.011,
        )
        cord(
            seat,
            leather,
            [
                (s * 0.209, 1.519, -0.179),
                (s * 0.36, 1.286, -0.101),
                (s * 0.413, 1.135, 0.049),
            ],
            0.024,
        )
        cord(
            seat,
            brass,
            [
                (s * x, y, 0.049)
                for x, y in [
                    (0.413, 1.135),
                    (0.495, 1.071),
                    (0.505, 0.967),
                    (0.323, 0.967),
                    (0.323, 1.071),
                    (0.413, 1.135),
                ]
            ],
            0.013,
            1,
        )
        cord(
            seat,
            leather,
            [
                (s * 0.295, 1.369, 0.233),
                (s * 0.363, 1.14, 0.376),
                (s * 0.253, 1.019, 0.605),
                (0, 1.009, 0.739),
            ],
            0.036,
        )
    seat.oval(brass, (0, 1.022, 0.732), 0.091, 0.123, 0.039, 12, 1)
    seat.oval(sky, (0, 1.028, 0.764), 0.057, 0.082, 0.024, 8, 1)


def drake():
    palette[0].name = "Kingfisher plumage"
    palette[1].name = "High Roost gold"
    palette[3].name = "Ochre hide"
    body = barrel()
    for s, side in sides:
        legs(body, s, side, True)
        legs(body, s, side, False)
        wing(body, s, side)
    crest(body)
    saddle(body)
    emit("mount_drake")


if __name__ == "__main__":
    drake()

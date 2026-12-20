import sys
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))
from mounts import (
    Piece,
    V,
    Y,
    Z,
    bead,
    black,
    blend,
    brass,
    cord,
    emit,
    palette,
    ring,
    sides,
)

coal, iron, shale, glass = "181522", "242333", "302d3a", "585060"
umber, ember, heat = "45201e", "bc4821", "ffc870"
tarnish, bronze, brass_edge = "413039", "945036", "e09346"
indigo, marine, turquoise = "142631", "145061", "46b0ac"
soot, ivory = "211c23", "f1dcab"
rng = Random(1783)


def hide(j, a, p):
    warmth = 0.38 + 0.32 * cos(4 * a + 0.4 * j) + 0.07 * sin(18 * a + j)
    base = blend(coal, "523137", warmth)
    return blend(base, shale, max(0.0, p.y - 0.98) * 0.41) * rng.uniform(0.88, 1.08)


def basalt(part, origin, normal, width, height, relief, tilt=0.0, glow=False):
    center = V(origin)
    n = V(normal).normalized()
    u = n.cross(Y if abs(n.y) < 0.9 else Z).normalized()
    v = n.cross(u)
    rim = []
    for i in range(7):
        angle = i * tau / 7 + tilt
        arc = u * (cos(angle) * width) + v * (sin(angle) * height)
        rim.append(arc * rng.uniform(0.89, 1.12))
    rings = []
    for layer, (scale, depth) in enumerate(
        [(1.0, -0.36), (0.985, 0.17), (0.897, 0.74), (0.79, 0.826)]
    ):
        row = []
        for k, d in enumerate(rim):
            point = (
                center + d * scale + n * relief * (depth + rng.uniform(-0.074, 0.074))
            )
            color = blend(
                [umber, coal, iron, shale][layer],
                glass,
                max(0.0, 0.13 + d.y * 1.5) * rng.uniform(0.49, 1.21),
            )
            row.append(part.vert(point, color))
        if layer:
            lower = rings[-1]
            for i in range(7):
                part.face(3, lower[i - 1], lower[i], row[i], row[i - 1])
        rings.append(row)
    part.face(3, *rings[-1])
    if glow:
        start = rng.randrange(7)
        hot = [
            center + rim[k % 7] * 0.916 + n * (relief * 0.71)
            for k in range(start, start + 3)
        ]
        cord(part, ember, hot, 0.016, 0, 5)
        cord(part, heat, [p + n * 0.012 for p in hot], 0.008, 2, 5)


def razor(part, p, high, back, width):
    at = V(p)
    part.sweep(
        [
            (at + V((0.0, high * t, -back * t)), width * w, width * w * 1.21)
            for t, w in [(0.0, 0.95), (0.35, 1.0), (0.71, 0.62), (1.0, 0.041)]
        ],
        lambda j, a, o: blend(
            [coal, iron, shale, "75626a"][j], umber, 0.24 + 0.17 * cos(a * 3)
        ),
        7,
        3,
    )
    for s, _ in sides:
        part.lock(
            at + V((s * width * 0.46, 0.0, 0.02)),
            (s * width * 0.43, high * 0.84, -back * 1.29),
            (s, 0.39, 0.0),
            width * 0.45,
            shale,
            coal,
        )


def barrel():
    body = Piece("Barrel", (0, 0.944, 0))
    body.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (-0.941, 0.944, 0.069, 0.109),
                (-0.897, 0.948, 0.176, 0.217),
                (-0.788, 0.944, 0.305, 0.305),
                (-0.631, 0.967, 0.375, 0.367),
                (-0.501, 0.96, 0.366, 0.368),
                (-0.354, 0.937, 0.341, 0.342),
                (-0.218, 0.917, 0.344, 0.335),
                (-0.059, 0.901, 0.36, 0.346),
                (0.101, 0.892, 0.385, 0.386),
                (0.224, 0.923, 0.406, 0.439),
                (0.398, 0.977, 0.439, 0.504),
                (0.523, 0.997, 0.408, 0.51),
                (0.656, 1.016, 0.369, 0.399),
                (0.821, 1.039, 0.312, 0.277),
                (0.907, 1.04, 0.183, 0.178),
            ]
        ],
        hide,
        26,
        0,
        Z,
    )
    for j in range(3):
        theta = 0.13 * j
        z = -0.545 - theta
        for k in range(8):
            a = (k - 3.5) * 0.53 + theta * 0.54
            n = V((sin(a), cos(a), -0.18 - j * 0.21))
            point = V(
                (sin(a) * (0.364 - 0.026 * j), 0.973 + cos(a) * (0.337 - 0.025 * j), z)
            )
            basalt(body, point, n, 0.135, 0.131, 0.083, -0.24 * k, (k + j) % 3 == 1)
    tail = Piece("Dock", (0, 1.109, -0.826), body)
    tail.sweep(
        [
            ((0, y, z), w, w)
            for y, z, w in [
                (1.112, -0.792, 0.074),
                (1.108, -0.961, 0.062),
                (1.145, -1.041, 0.043),
                (1.207, -1.087, 0.036),
            ]
        ],
        shale,
        10,
    )
    curl = Piece("Switch", (0, 1.192, -1.077), tail)
    path = []
    for k in range(23):
        a = k * 5.56 / 22
        r = 0.113 - 0.042 * k / 22
        p = V((0.106 * k / 22, 1.195 + r * sin(a), -1.189 + r * cos(a)))
        path.append((p, 0.038 - 0.019 * k / 22, 0.038 - 0.019 * k / 22))
    curl.sweep(path, lambda j, a, p: blend(shale, coal, j / 22), 8)
    for i in range(7):
        a = tau * i / 7
        curl.lock(
            path[-1][0],
            (0.036 * cos(a), -0.104, 0.048 * sin(a)),
            (cos(a), 0.0, sin(a)),
            0.027,
            iron,
            black,
        )
    return body


def shoulders(body):
    neck = Piece("Crest", (0, 1.106, 0.521), body)
    neck.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (0.25, 1.21, 0.256, 0.195),
                (0.358, 1.191, 0.367, 0.275),
                (0.493, 1.145, 0.431, 0.391),
                (0.639, 1.135, 0.43, 0.441),
                (0.756, 1.117, 0.39, 0.414),
                (0.858, 1.118, 0.36, 0.362),
                (0.993, 1.138, 0.275, 0.241),
            ]
        ],
        hide,
        21,
        0,
        Z,
    )
    for i in range(3):
        for k in range(10):
            a = (k - 4.5) * 0.455 + i * 0.054
            at = (
                0.413 * sin(a),
                1.142 + (0.386 - 0.026 * abs(1 - i)) * cos(a),
                0.404 + i * 0.175,
            )
            basalt(
                neck,
                at,
                (sin(a), cos(a), 0.016 + i * 0.19),
                0.159,
                0.147,
                0.103,
                0.39 * i - 0.21 * k,
                (k + 2 * i) % 3 != 0,
            )
    for k in range(7):
        a = pi * k / 7
        razor(
            neck,
            (0, 1.406 + 0.093 * sin(a), 0.319 + k * 0.094),
            0.16 + 0.151 * sin(a),
            0.098 + 0.082 * sin(a),
            0.071 + 0.02 * sin(a),
        )
    for s, _ in sides:
        for j in range(11):
            angle = j * 0.12
            neck.lock(
                (
                    s * (0.391 - 0.038 * j / 11),
                    1.077 + 0.271 * sin(angle),
                    0.791 - 0.077 * j / 11,
                ),
                (s * 0.106, 0.039 * sin(angle), -0.231),
                (s, 0.16, 0.0),
                0.069,
                shale,
                black,
            )
        cord(
            neck,
            indigo,
            [
                (s * 0.204, 1.435, 0.842),
                (s * 0.344, 1.337, 0.894),
                (s * 0.376, 1.112, 0.899),
                (s * 0.312, 0.888, 0.837),
                (s * 0.173, 0.737, 0.784),
                (0, 0.719, 0.769),
            ],
            0.049,
        )
        cord(
            neck,
            brass_edge,
            [
                (s * 0.244, 1.447, 0.828),
                (s * 0.38, 1.337, 0.873),
                (s * 0.419, 1.111, 0.883),
                (s * 0.348, 0.875, 0.825),
                (s * 0.182, 0.702, 0.782),
                (0, 0.684, 0.769),
            ],
            0.012,
            1,
        )
    return neck


def ivory_hook(head, s):
    path = [
        (0.163, 0.812, 1.301, 0.072),
        (0.212, 0.832, 1.352, 0.083),
        (0.259, 0.86, 1.398, 0.081),
        (0.323, 0.902, 1.436, 0.071),
        (0.377, 0.969, 1.457, 0.057),
        (0.402, 1.041, 1.454, 0.046),
        (0.414, 1.116, 1.416, 0.032),
        (0.406, 1.181, 1.356, 0.018),
        (0.382, 1.225, 1.281, 0.002),
    ]
    head.sweep(
        [((s * x, y, z), w, w * 0.9) for x, y, z, w in path],
        lambda j, a, p: blend("916240", ivory, 0.37 + 0.117 * j + 0.052 * cos(4 * a)),
        14,
    )
    head.sweep(
        [
            ((s * x, y, z), w, w * 0.93)
            for x, y, z, w in [
                (0.228, 0.838, 1.363, 0.087),
                (0.238, 0.846, 1.373, 0.091),
                (0.255, 0.858, 1.397, 0.086),
                (0.268, 0.868, 1.406, 0.081),
            ]
        ],
        lambda j, a, p: [brass, bronze, tarnish, brass][j],
        14,
        1,
    )
    bead(head, brass, (s * 0.307, 0.814, 1.362), 0.017)
    head.sweep(
        [
            ((s * x, y, z), w, w * 0.85)
            for x, y, z, w in [
                (0.211, 0.932, 1.236, 0.06),
                (0.273, 0.926, 1.258, 0.058),
                (0.311, 0.954, 1.286, 0.041),
                (0.346, 1.009, 1.278, 0.022),
                (0.362, 1.065, 1.246, 0.003),
            ]
        ],
        ivory,
        10,
    )


def boar_head(neck):
    head = Piece("Poll", (0, 1.087, 0.872), neck)
    head.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (0.756, 1.136, 0.226, 0.222),
                (0.877, 1.148, 0.339, 0.345),
                (0.987, 1.147, 0.351, 0.353),
                (1.087, 1.107, 0.329, 0.312),
                (1.195, 1.035, 0.271, 0.257),
                (1.32, 0.984, 0.224, 0.193),
                (1.437, 0.936, 0.189, 0.132),
                (1.548, 0.921, 0.16, 0.111),
                (1.629, 0.936, 0.132, 0.097),
            ]
        ],
        hide,
        24,
        0,
        Z,
    )
    head.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (0.903, 0.933, 0.274, 0.192),
                (1.056, 0.871, 0.281, 0.177),
                (1.213, 0.825, 0.237, 0.128),
                (1.368, 0.817, 0.182, 0.095),
                (1.539, 0.828, 0.132, 0.052),
            ]
        ],
        lambda j, a, p: blend(coal, "5f3633", 0.47 + 0.25 * sin(a)),
        18,
        0,
        Z,
    )
    head.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (1.533, 0.935, 0.139, 0.107),
                (1.59, 0.948, 0.191, 0.127),
                (1.653, 0.952, 0.187, 0.117),
                (1.669, 0.951, 0.171, 0.108),
            ]
        ],
        lambda j, a, p: [coal, "6a4341", "946052", "653f40"][j],
        20,
        3,
        Z,
    )
    for s, label in sides:
        head.oval(black, (s * 0.084, 0.956, 1.671), 0.046, 0.049, 0.017, 10)
        cord(
            head,
            "ad7562",
            [
                (s * 0.041, 0.989, 1.681),
                (s * 0.073, 1.013, 1.678),
                (s * 0.121, 0.992, 1.676),
            ],
            0.009,
            0,
        )
        cord(
            head,
            black,
            [
                (s * 0.286, 0.945, 1.069),
                (s * 0.233, 0.877, 1.27),
                (s * 0.176, 0.862, 1.408),
                (s * 0.131, 0.861, 1.552),
                (0, 0.85, 1.569),
            ],
            0.012,
            0,
        )
        ivory_hook(head, s)
        head.oval(black, (s * 0.267, 1.178, 1.168), 0.071, 0.062, 0.091, 11)
        head.oval(ember, (s * 0.303, 1.188, 1.204), 0.044, 0.035, 0.057, 10)
        head.oval(heat, (s * 0.321, 1.191, 1.213), 0.025, 0.025, 0.043, 9, 2)
        head.oval(black, (s * 0.342, 1.19, 1.223), 0.012, 0.02, 0.019, 9)
        cord(
            head,
            iron,
            [
                (s * 0.319, 1.223, 1.101),
                (s * 0.331, 1.238, 1.159),
                (s * 0.292, 1.216, 1.23),
                (s * 0.242, 1.203, 1.258),
            ],
            0.029,
        )
        for j in range(4):
            basalt(
                head,
                (s * (0.316 - 0.022 * j), 1.085 - 0.047 * j, 1.023 + 0.048 * j),
                (s, 0.15, 0.46),
                0.144,
                0.103,
                0.073,
                0.23 * j,
                j == 1,
            )
        for j in range(11):
            head.lock(
                (s * (0.191 + 0.009 * j), 0.843 + 0.022 * j, 1.169 - 0.013 * j),
                (s * 0.049, -0.139, -rng.uniform(0.11, 0.249)),
                (s, 0.0, 0.12),
                0.049,
                iron,
                black,
            )
        ear = Piece("Ear" + label, (s * 0.241, 1.343, 1.057), head)
        ear.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.22, 1.258, 1.037, 0.098, 0.082),
                    (0.281, 1.368, 1.068, 0.103, 0.074),
                    (0.349, 1.467, 1.048, 0.093, 0.049),
                    (0.392, 1.54, 1.008, 0.052, 0.032),
                    (0.438, 1.601, 0.947, 0.006, 0.005),
                ]
            ],
            iron,
            11,
            0,
            Y,
        )
        ear.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.292, 1.356, 1.132, 0.019, 0.016),
                    (0.325, 1.445, 1.103, 0.057, 0.012),
                    (0.376, 1.514, 1.056, 0.039, 0.011),
                    (0.418, 1.572, 0.986, 0.006, 0.005),
                ]
            ],
            umber,
            9,
            0,
            Y,
        )
        cord(
            head,
            tarnish,
            [
                (s * 0.213, 1.291, 1.185),
                (s * 0.229, 1.128, 1.333),
                (s * 0.218, 0.994, 1.378),
                (s * 0.176, 0.867, 1.4),
            ],
            0.025,
        )
        ring(head, (s * 0.23, 1.034, 1.344), 0.049, 0.009)
        cord(
            neck,
            tarnish,
            [
                (s * 0.245, 1.03, 1.34),
                (s * 0.379, 1.081, 1.125),
                (s * 0.492, 1.192, 0.824),
                (s * 0.512, 1.32, 0.629),
                (s * 0.341, 1.522, 0.468),
                (s * 0.28, 1.703, 0.389),
                (s * 0.15, 1.598, 0.371),
                (s * 0.075, 1.566, 0.36),
                (0, 1.556, 0.356),
            ],
            0.015,
        )
    for j in range(4):
        basalt(
            head,
            (0, 1.459 - 0.057 * j, 0.983 + 0.098 * j),
            (0, 0.84, 0.56),
            0.218 - 0.026 * j,
            0.149,
            0.061,
            0.11 * j,
            j in [1, 2],
        )


def boar_leg(body, s, label, front):
    x = s * (0.253 if front else 0.229)
    if front:
        hip = Piece("Shoulder" + label, (x, 1.018, 0.498), body)
        upper = hip
        rows = [
            (0.391, 0.536, 0.057, 0.067),
            (0.471, 0.542, 0.101, 0.119),
            (0.605, 0.486, 0.114, 0.138),
            (0.72, 0.447, 0.154, 0.189),
            (0.864, 0.448, 0.193, 0.246),
            (1.012, 0.483, 0.194, 0.242),
            (1.193, 0.466, 0.127, 0.171),
        ]
        pivot = (x, 0.447, 0.532)
        ankle = 0.492
    else:
        hip = Piece("Haunch" + label, (x, 0.986, -0.604), body)
        rows = [
            (0.56, -0.439, 0.081, 0.117),
            (0.643, -0.449, 0.134, 0.171),
            (0.725, -0.497, 0.158, 0.202),
            (0.867, -0.565, 0.18, 0.248),
            (0.996, -0.618, 0.184, 0.243),
            (1.136, -0.632, 0.145, 0.191),
        ]
        upper = Piece("Stifle" + label, (x, 0.661, -0.442), hip)
        upper.sweep(
            [
                ((x, y, z), w, d)
                for y, z, w, d in [
                    (0.337, -0.687, 0.052, 0.064),
                    (0.414, -0.667, 0.08, 0.087),
                    (0.528, -0.584, 0.123, 0.154),
                    (0.638, -0.481, 0.141, 0.151),
                    (0.729, -0.434, 0.111, 0.144),
                ]
            ],
            hide,
            13,
            0,
            Y,
        )
        pivot = (x, 0.404, -0.661)
        ankle = -0.61
    hip.sweep([((x, y, z), w, d) for y, z, w, d in rows], hide, 15, 0, Y)
    for i in range(3):
        px = abs(x) + [0.18, 0.169, 0.123][i]
        py = (0.996 if front else 0.927) - 0.124 * i
        pz = (0.501 if front else -0.607) - (0.025 * i if front else -0.061 * i)
        basalt(
            hip,
            (s * px, py, pz),
            (s, -0.02 * i, 0.02),
            0.22 - 0.032 * i,
            0.172 - 0.018 * i,
            0.084,
            0.17 + i * 0.14,
            i != 1,
        )
    for k in range(8):
        hip.lock(
            (x + s * 0.13, 0.781, pz + 0.153 - 0.041 * k),
            (s * 0.031, -0.116, -0.117),
            (s, 0.23, 0.0),
            0.049,
            shale,
            black,
        )
    shin = Piece(("Knee" if front else "Hock") + label, pivot, upper)
    shin.sweep(
        [
            ((x, y, ankle + t * (pivot[2] - ankle)), w, d)
            for y, t, w, d in [
                (0.106, 0, 0.049, 0.062),
                (0.152, 0.0, 0.064, 0.076),
                (0.248, 0.361, 0.062, 0.061),
                (0.299, 0.57, 0.066, 0.078),
                (pivot[1] - 0.028, 0.953, 0.077, 0.089),
                (pivot[1] + 0.05, 1.0, 0.068, 0.077),
            ]
        ],
        hide,
        13,
        0,
        Y,
    )
    shin.sweep(
        [
            ((x, y, ankle + (pivot[2] - ankle) * 0.57), w, w + 0.014)
            for y, w in [(0.241, 0.069), (0.252, 0.073), (0.299, 0.077), (0.311, 0.074)]
        ],
        lambda j, a, p: [brass_edge, bronze, iron, brass_edge][j],
        12,
        1,
        Y,
    )
    foot = Piece(("Front" if front else "Hind") + label, (x, 0.143, ankle), shin)
    foot.oval(coal, (x, 0.124, ankle + 0.012), 0.061, 0.046, 0.069, 10)
    for spur in [-1, 1]:
        foot.sweep(
            [
                ((x + spur * r, y, ankle + z), w, d)
                for y, z, r, w, d in [
                    (0, 0.068, 0.048, 0.046, 0.098),
                    (0.019, 0.071, 0.049, 0.048, 0.106),
                    (0.071, 0.057, 0.043, 0.042, 0.085),
                    (0.102, 0.031, 0.036, 0.034, 0.065),
                    (0.135, 0.009, 0.022, 0.032, 0.042),
                ]
            ],
            lambda j, a, p: [black, glass, shale, iron, coal][j],
            10,
            3,
            Y,
        )
        foot.line(
            iron,
            (x + spur * 0.044, 0.142, ankle - 0.034),
            (x + spur * 0.057, 0.068, ankle - 0.093),
            0.026,
            0.004,
            8,
        )


def panelling(seat, s):
    def blanket(u, t):
        a = t * 1.884
        z = -0.514 + 0.731 * u
        return V(
            (
                s * (0.394 + 0.031 * u) * sin(a),
                0.927
                + (0.397 + 0.065 * abs(2 * u - 1)) * cos(a)
                - 0.067 * t * t * sin(2 * pi * u) ** 2,
                z,
            )
        )

    last = []
    for j in range(16):
        t = j / 15
        row = []
        for i in range(23):
            color = blend(indigo, marine, 0.51 + 0.43 * sin((j - i) * 1.45))
            if i in (1, 21) or j in (11, 14):
                color = turquoise
            row.append(seat.vert(blanket(i / 22, t), color))
        if j:
            for i in range(1, len(row)):
                quad = (last[i - 1], last[i], row[i], row[i - 1])
                seat.face(0, *(quad if s > 0 else reversed(quad)))
        last = row
    cord(
        seat,
        brass_edge,
        [blanket(0.0, i / 15) for i in range(16)]
        + [blanket(i / 22, 1.0) for i in range(1, 23)]
        + [blanket(1.0, i / 15) for i in reversed(range(15))],
        0.012,
        1,
    )
    for u in [0.12, 0.38, 0.62, 0.88]:
        bead(seat, brass, blanket(u, 0.845) + V((s * 0.017, 0.0, 0.0)), 0.015)
    cord(
        seat,
        umber,
        [
            (s * 0.137, 1.369, -0.119),
            (s * 0.28, 1.246, -0.033),
            (s * 0.411, 1.063, 0.076),
            (s * 0.366, 0.82, 0.093),
            (s * 0.215, 0.604, 0.091),
            (0, 0.494, 0.08),
        ],
        0.038,
    )
    cord(
        seat,
        bronze,
        [
            (s * 0.188, 1.345, -0.172),
            (s * 0.352, 1.224, -0.125),
            (s * 0.439, 1.102, 0.012),
            (s * 0.438, 0.973, 0.109),
        ],
        0.022,
    )
    ring(seat, (s * 0.434, 0.967, 0.116), 0.031, 0.009)
    cord(
        seat,
        brass_edge,
        [
            (s * 0.439, 0.949, 0.121),
            (s * 0.319, 0.9, 0.121),
            (s * 0.313, 0.768, 0.121),
            (s * 0.551, 0.768, 0.121),
            (s * 0.55, 0.9, 0.121),
            (s * 0.439, 0.949, 0.121),
        ],
        0.013,
        1,
    )
    seat.oval(tarnish, (s * 0.432, 0.763, 0.121), 0.128, 0.016, 0.05, 10, 1)
    seat.sweep(
        [
            ((s * x, 0.998, -0.349), w, d)
            for x, w, d in [
                (0.322, 0.141, 0.129),
                (0.422, 0.156, 0.141),
                (0.482, 0.161, 0.144),
                (0.506, 0.14, 0.118),
                (0.515, 0.118, 0.099),
            ]
        ],
        lambda j, a, p: [umber, iron, bronze, brass_edge, coal][j],
        8,
        1,
    )
    for k in range(2):
        h = 0.071 if k == 0 else 0.044
        cord(
            seat,
            bronze if k == 0 else turquoise,
            [
                (s * 0.518, 0.998 + h * cos(i * pi / 2), -0.349 + h * sin(i * pi / 2))
                for i in range(5)
            ],
            0.012,
            1 if k == 0 else 3,
        )
    seat.oval(ember, (s * 0.52, 0.998, -0.349), 0.008, 0.02, 0.02, 8, 2)
    for z in [-0.421, -0.281]:
        cord(
            seat,
            tarnish,
            [(s * 0.299, 1.289, z), (s * 0.398, 1.175, z), (s * 0.451, 1.149, z)],
            0.019,
        )


def boar_tack(body):
    seat = Piece("Saddle", (0, 1.36, -0.12), body)
    for s, _ in sides:
        panelling(seat, s)
    seat.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-0.412, 1.335, 0.211, 0.063),
                (-0.341, 1.347, 0.246, 0.094),
                (-0.234, 1.304, 0.219, 0.071),
                (-0.127, 1.289, 0.205, 0.072),
                (0.027, 1.32, 0.192, 0.077),
                (0.099, 1.361, 0.193, 0.082),
            ]
        ],
        lambda j, a, p: blend(coal, umber, 0.46 + 0.33 * sin(a)),
        15,
        3,
        Z,
    )
    for z, y, w in [(-0.379, 1.438, 0.251), (0.096, 1.432, 0.194)]:
        cord(
            seat,
            bronze,
            [
                (w * sin(i * 0.121), y - 0.1 * (1.0 - cos(i * 0.121)), z)
                for i in range(-13, 14)
            ],
            0.023,
            1,
        )
    for j in range(4):
        razor(seat, ((j - 1.5) * 0.092, 1.369, -0.396), 0.095, -0.004, 0.034)


def boar():
    palette[0].name = "Cinder bristles"
    palette[1].name = "Hammered copper"
    palette[2].name = "Furnace veins"
    palette[3].name = "Basalt"
    fire = palette[2].node_tree.nodes["Principled BSDF"]
    fire.inputs["Base Color"].default_value = (0.89, 0.061, 0.002, 1.0)
    fire.inputs["Emission Color"].default_value = (1.0, 0.119, 0.004, 1.0)
    fire.inputs["Emission Strength"].default_value = 2.14
    body = barrel()
    boar_head(shoulders(body))
    for side, label in sides:
        boar_leg(body, side, label, True)
        boar_leg(body, side, label, False)
    boar_tack(body)
    emit("mount_boar")


if __name__ == "__main__":
    boar()

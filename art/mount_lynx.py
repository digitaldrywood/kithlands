import sys
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))
from mounts import Piece, V, Y, Z, blend, cord, emit, palette, sides

pearl, snow, ash, cloud = "b9c5d3", "d7dce0", "576480", "8d9bb1"
smoke, dusk, ink = "515a70", "343a51", "191e2b"
frost, midnight, plum, silver, blue = "a3f0fd", "1b2c4a", "54334c", "bcd9ee", "39698c"
rng = Random(1243)


def coat(j, a, p):
    grey = 0.36 + 0.17 * sin(p.z * 16 + a * 2) + 0.24 * sin(a * 4 + j * 0.97)
    return blend(blend(cloud, ash, grey), pearl, (1.03 - p.y) * 2.6) * rng.uniform(
        0.9, 1.05
    )


def layers(part, rows, base=coat, n=20):
    part.sweep([((0, y, z), w, h) for z, y, w, h in rows], base, n, 0, Z)
    for j, (z, y, w, h) in enumerate(rows[1:-1], 1):
        for k in range(n):
            a = (k + 0.48 * (j % 2)) * tau / n
            normal = V((cos(a), sin(a), 0))
            origin = V((w * cos(a), y + h * sin(a), z))
            flow = V(
                (0.036 * cos(a), 0.035 * sin(a) - 0.032, -rng.uniform(0.125, 0.207))
            )
            color = base(j, a, origin)
            if rng.random() < 0.24 and sin(a) > -0.44:
                color = blend(smoke, dusk, rng.random())
            part.lock(origin - normal * 0.013, flow, normal, 0.045, color, color * 0.69)


def body():
    torso = Piece("Barrel", (0, 0.98, 0))
    layers(
        torso,
        [
            (-1.05, 1.04, 0.086, 0.101),
            (-0.98, 1.023, 0.214, 0.247),
            (-0.85, 1.014, 0.318, 0.322),
            (-0.703, 1.008, 0.341, 0.353),
            (-0.546, 0.997, 0.309, 0.32),
            (-0.39, 0.975, 0.282, 0.305),
            (-0.208, 0.94, 0.29, 0.301),
            (-0.03, 0.92, 0.326, 0.33),
            (0.165, 0.926, 0.345, 0.37),
            (0.32, 0.934, 0.38, 0.403),
            (0.482, 0.946, 0.398, 0.424),
            (0.64, 0.961, 0.364, 0.408),
            (0.792, 0.973, 0.275, 0.334),
            (0.913, 0.989, 0.126, 0.187),
        ],
    )
    for s, label in [(0, ""), *sides]:
        train(torso, s, label)
    return torso


def train(torso, s, label):
    def spine(t):
        if s:
            return V(
                (
                    s * (0.118 + 0.604 * t + 0.094 * sin(pi * t)),
                    1.09
                    - (0.35 - 0.09 * s) * sin(pi * t * 0.94)
                    + (0.107 + 0.216 * s) * t * t,
                    -0.88 - 1.03 * t + 0.108 * s * t,
                )
            )
        return V(
            (
                0.082 * sin(t * tau),
                1.1 + 0.73 * t + 0.101 * sin(t * tau),
                -0.883 - 1.276 * t,
            )
        )

    def radius(t):
        return (0.087 + 0.056 * sin(pi * t)) * (1.0 - 0.985 * t**5)

    def tint(t, a):
        tone = blend("2d2765", "247194", 0.5 + 0.48 * cos(a * 3 + t * 4))
        sky = blend("5becd4", "ac78ff", 0.5 + 0.46 * sin(a * 2 + 5 * t + s))
        return blend(blend(ash, tone, t * 4), sky, 0.04 + 0.91 * t)

    parent = torso
    for i, name in enumerate(["Dock", "Switch", "Veil"]):
        start, end = i / 3.0, (i + 1) / 3.0
        joint = Piece(name + label, spine(start), parent)
        times = [start - 0.035 + (end - start + 0.035) * j / 6.0 for j in range(7)]
        joint.sweep(
            [(spine(t), radius(t), radius(t)) for t in times],
            lambda j, a, p, times=times: tint(times[j], a),
            14,
        )
        for j in [1, 3, 5]:
            t = times[j]
            tangent = (spine(t + 0.01) - spine(t - 0.01)).normalized()
            across = tangent.cross(Y).normalized()
            rise = tangent.cross(across)
            for k in range(10):
                a = tau * (k + 0.19 * j) / 10.0
                normal = across * cos(a) + rise * sin(a)
                length = min(1.04 - t, rng.uniform(0.085, 0.17))
                joint.lock(
                    spine(t) + normal * radius(t) * 0.87,
                    spine(t + length)
                    - spine(t)
                    + normal * (radius(t + length) - radius(t) + 0.028),
                    normal,
                    radius(t) * 0.36,
                    tint(t + 0.12, a),
                    tint(t, a) * 0.68,
                )
        for k in range(3):
            ribbon = []
            for j, t in enumerate(times):
                tangent = (spine(t + 0.01) - spine(t - 0.01)).normalized()
                across = tangent.cross(Y).normalized()
                rise = tangent.cross(across)
                a = k * tau / 3.0 + 3 * t + 0.37 * s
                point = spine(t) + (across * cos(a) + rise * sin(a)) * (
                    radius(t) + 0.004
                )
                width = 0.002 + (0.008 if k == 1 else 0.005) * sin(t * pi)
                ribbon.append((point, width, width))
            joint.sweep(ribbon, frost, 5, 2)
        parent = joint


def prism(head, a, b, r):
    start, tip = V(a), V(b)
    edge = (tip - start).normalized()
    cross = edge.cross(Z).normalized()
    side = edge.cross(cross)

    def ring(t, scale):
        return [
            start.lerp(tip, t)
            + (cross * cos(i * tau / 5) + side * sin(i * tau / 5)) * r * scale
            for i in range(5)
        ]

    root = ring(0, 0.44)
    middle = ring(0.45, 1.0)
    end = ring(0.79, 0.58)
    for i in range(5):
        tint = ["44bdd5", "754fa6", "2a658c", "789cf9", "52d9df"][i]
        for p, q in [(root, middle), (middle, end)]:
            head.face(
                1,
                head.vert(p[i - 1], tint),
                head.vert(p[i], midnight),
                head.vert(q[i], tint),
                head.vert(q[i - 1], frost),
            )
        head.face(
            1,
            head.vert(end[i - 1], tint),
            head.vert(end[i], silver),
            head.vert(tip, frost),
        )
    cord(head, frost, [root[1], middle[1], end[1], tip], 0.006, 2, 5)
    cord(head, frost, [middle[3], end[3], tip], 0.004, 2, 5)


def crown(head):
    for s, _ in sides:

        def branch(a, b, r, s=s):
            prism(head, (s * a[0], a[1], a[2]), (s * b[0], b[1], b[2]), r)

        base = (0.165, 1.56, 1.216)
        knee = (0.491, 1.789, 1.026)
        hook = (0.565, 2.059, 0.89)
        branch(base, (0.56, 1.84, 0.98), 0.07)
        branch(knee, (0.61, 2.15, 0.82), 0.066)
        branch((0.391, 1.71, 1.09), (0.54, 2.044, 1.213), 0.044)
        branch((0.512, 1.875, 0.977), (0.815, 2.086, 0.805), 0.044)
        branch(hook, (0.39, 2.315, 0.775), 0.039)
        branch((0.663, 2.043, 0.846), (0.73, 2.255, 0.81), 0.03)
        branch((0.422, 2.355, 0.78), (0.387, 2.44, 0.76), 0.019)
        cord(
            head,
            silver,
            [
                (s * 0.04, 1.525, 1.347),
                (s * 0.154, 1.57, 1.27),
                (s * 0.256, 1.6, 1.159),
            ],
            0.019,
            1,
        )
        branch((0.264, 2.249, 0.921), (0.162, 2.478, 0.806), 0.046)
        for r in [0.392, 0.426]:
            path = [
                (s * r * sin(t), 1.997 + r * cos(t), 1.011 - 0.406 * r * cos(t))
                for t in [i * pi / 36 for i in range(5, 32)]
            ]
            cord(head, frost, path, 0.008 if r < 0.4 else 0.004, 2, 5)
    prism(head, (0, 1.475, 1.355), (0, 1.837, 1.224), 0.072)
    head.oval(frost, (0, 1.64, 1.361), 0.023, 0.034, 0.014, 8, 2)


def ear(head, s, label):
    part = Piece("Ear" + label, (s * 0.192, 1.611, 1.031), head)
    part.sweep(
        [
            ((s * x, y, z), w, d)
            for x, y, z, w, d in [
                (0.188, 1.548, 1.055, 0.104, 0.088),
                (0.217, 1.658, 1.056, 0.119, 0.065),
                (0.253, 1.77, 1.018, 0.076, 0.042),
                (0.282, 1.853, 0.994, 0.032, 0.024),
                (0.29, 1.898, 0.98, 0.008, 0.01),
            ]
        ],
        lambda j, a, p: [ash, dusk, ink, dusk, ink][j],
        14,
        0,
        Y,
    )
    part.sweep(
        [
            ((s * x, y, z), w, d)
            for x, y, z, w, d in [
                (0.193, 1.604, 1.119, 0.079, 0.025),
                (0.218, 1.661, 1.114, 0.094, 0.025),
                (0.253, 1.743, 1.076, 0.053, 0.017),
                (0.279, 1.819, 1.037, 0.011, 0.006),
            ]
        ],
        lambda j, a, p: [pearl, "d8bfd1", "997487", smoke][j],
        10,
        0,
        Y,
    )
    part.oval(snow, (s * 0.21, 1.691, 0.995), 0.054, 0.013, 0.015)
    for i in range(11):
        t = i / 10
        part.lock(
            (s * (0.14 + t * 0.156), 1.601, 1.113),
            (s * (0.076 - 0.083 * t), rng.uniform(0.04, 0.097), 0.039),
            Z,
            0.028,
            pearl,
            cloud,
        )
    for i in range(9):
        t = i / 8
        part.lock(
            (s * (0.262 + t * 0.036), 1.811, 0.998),
            (s * (0.015 + 0.08 * t), 0.156 + sin(t * pi) * 0.106, -0.052 - t * 0.085),
            Z,
            0.016,
            dusk,
            ink,
        )


def face(torso):
    neck = Piece("Crest", (0, 1.127, 0.526), torso)
    layers(
        neck,
        [
            (0.415, 1.128, 0.205, 0.203),
            (0.554, 1.147, 0.296, 0.282),
            (0.688, 1.161, 0.342, 0.359),
            (0.809, 1.187, 0.335, 0.363),
            (0.925, 1.215, 0.304, 0.332),
            (1.013, 1.249, 0.247, 0.262),
            (1.086, 1.287, 0.161, 0.175),
        ],
    )
    head = Piece("Poll", (0, 1.331, 0.981), neck)
    head.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (0.837, 1.359, 0.16, 0.171),
                (0.96, 1.365, 0.29, 0.275),
                (1.054, 1.369, 0.32, 0.301),
                (1.156, 1.375, 0.328, 0.296),
                (1.233, 1.366, 0.301, 0.274),
                (1.31, 1.352, 0.232, 0.229),
                (1.363, 1.341, 0.167, 0.179),
                (1.4, 1.319, 0.106, 0.136),
                (1.427, 1.306, 0.073, 0.074),
            ]
        ],
        lambda j, a, p: blend(coat(j, a, p), pearl, (1.37 - p.y) * 5),
        28,
        0,
        Z,
    )
    head.oval(pearl, (0, 1.136, 1.333), 0.145, 0.089, 0.128)
    head.oval(ink, (0, 1.181, 1.359), 0.15, 0.054, 0.112)
    for s, label in sides:
        ear(head, s, label)
        for i in range(3):
            for j in range(8):
                t = j / 7
                root = (
                    s * (0.23 + 0.045 * sin(t * pi)),
                    1.447 - 0.266 * t,
                    1.203 - 0.113 * i,
                )
                flow = (
                    s * (0.141 + 0.031 * sin(t * pi) + 0.019 * i),
                    -0.064 - 0.219 * t,
                    -0.119 - 0.071 * i,
                )
                high = [snow, cloud, ash][i]
                if j in [1, 6] and i > 0:
                    high = smoke
                head.lock(
                    root,
                    flow,
                    (s * 0.54, -t * 0.33, 1),
                    0.074,
                    high,
                    blend(high, smoke, 0.44),
                )
        head.oval(pearl, (s * 0.236, 1.271, 1.242), 0.093, 0.1, 0.068)
        for j in range(5):
            head.lock(
                (s * (0.167 + j * 0.022), 1.31, 1.308),
                (s * 0.117, -0.133 - j * 0.014, -0.046),
                Z,
                0.043,
                snow,
                cloud,
            )
        for j in range(3):
            x = 0.03 + j * 0.059
            head.lock(
                (s * x, 1.618 - 0.017 * j, 1.258),
                (s * (0.019 + j * 0.022), -0.139, 0.115 - 0.034 * j),
                Z,
                0.026,
                ash,
                dusk,
            )
        head.oval(ink, (s * 0.141, 1.399, 1.35), 0.084, 0.052, 0.041)
        head.oval("54b4be", (s * 0.139, 1.394, 1.367), 0.051, 0.039, 0.033, 16)
        head.oval(ink, (s * 0.134, 1.394, 1.396), 0.021, 0.033, 0.011)
        head.oval(snow, (s * 0.15, 1.411, 1.404), 0.011, 0.011, 0.007, 7)
        head.lock(
            (s * 0.068, 1.422, 1.387), (s * 0.173, 0.073, -0.065), Z, 0.038, dusk, ink
        )
        head.lock(
            (s * 0.062, 1.45, 1.39), (s * 0.181, 0.064, -0.087), Z, 0.035, pearl, cloud
        )
        head.lock(
            (s * 0.094, 1.366, 1.392), (s * 0.102, -0.125, -0.044), Z, 0.027, smoke, ink
        )
        head.oval(snow, (s * 0.078, 1.228, 1.403), 0.104, 0.087, 0.104)
        for i in range(3):
            p = (s * (0.112 + i * 0.012), 1.266 - i * 0.023, 1.493 - i * 0.007)
            head.oval(smoke, p, 0.008, 0.008, 0.005, 6)
            head.sweep(
                [
                    (p, 0.004, 0.004),
                    ((s * 0.26, 1.247 - i * 0.037, 1.503), 0.003, 0.003),
                    ((s * 0.397, 1.199 - i * 0.058, 1.44), 0.001, 0.001),
                ],
                pearl,
                5,
            )
    head.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (1.237, 1.497, 0.011, 0.012),
                (1.286, 1.491, 0.068, 0.029),
                (1.316, 1.48, 0.081, 0.031),
                (1.329, 1.463, 0.047, 0.017),
            ]
        ],
        lambda j, a, p: [ink, ink, "604854", smoke][j],
        12,
        0,
        Y,
    )
    crown(head)
    return neck


def limb(torso, s, label, front):
    x = s * (0.231 if front else 0.213)

    def muscle(part, rows):
        def speckled(j, a, p):
            if sin(j * 2.7 + 3 * a) > 0.77 and p.y > 0.48:
                return smoke
            return blend(coat(j, a, p), snow, (0.56 - p.y) * 2.4)

        part.sweep([((x, y, z), w, d) for y, z, w, d in rows], speckled, 16, 0, Y)

    if front:
        hip = Piece("Shoulder" + label, (x, 1.044, 0.523), torso)
        muscle(
            hip,
            [
                (0.34, 0.591, 0.073, 0.08),
                (0.416, 0.588, 0.102, 0.111),
                (0.54, 0.54, 0.112, 0.125),
                (0.669, 0.457, 0.131, 0.171),
                (0.774, 0.466, 0.17, 0.206),
                (0.93, 0.515, 0.183, 0.213),
                (1.09, 0.543, 0.172, 0.191),
                (1.267, 0.518, 0.111, 0.14),
            ],
        )
        upper = hip
        pivot = (x, 0.42, 0.587)
        ankle = 0.554
    else:
        hip = Piece("Haunch" + label, (x, 1.039, -0.717), torso)
        muscle(
            hip,
            [
                (0.539, -0.494, 0.091, 0.096),
                (0.66, -0.549, 0.143, 0.166),
                (0.782, -0.62, 0.168, 0.228),
                (0.947, -0.718, 0.184, 0.251),
                (1.084, -0.742, 0.167, 0.229),
                (1.233, -0.732, 0.125, 0.173),
                (1.307, -0.693, 0.071, 0.115),
            ],
        )
        upper = Piece("Stifle" + label, (x, 0.667, -0.532), hip)
        muscle(
            upper,
            [
                (0.313, -0.804, 0.062, 0.076),
                (0.397, -0.784, 0.097, 0.117),
                (0.519, -0.715, 0.124, 0.156),
                (0.594, -0.596, 0.143, 0.178),
                (0.667, -0.541, 0.142, 0.143),
                (0.746, -0.546, 0.111, 0.105),
            ],
        )
        pivot = (x, 0.396, -0.781)
        ankle = -0.635
    for i in range(18):
        a = i * tau / 18
        hip.lock(
            (x + 0.147 * cos(a), 0.969, (0.503 if front else -0.704) - 0.203 * sin(a)),
            (
                0.079 * cos(a),
                -0.162 - rng.random() * 0.092,
                -0.068 * sin(a) + (-0.063 if front else 0.057),
            ),
            (cos(a), 0.04, -sin(a)),
            0.052,
            smoke if i % 4 == 0 else cloud,
            ash,
        )
    shin = Piece(("Knee" if front else "Hock") + label, pivot, upper)
    muscle(
        shin,
        [
            (0.094, ankle, 0.071, 0.072),
            (0.151, ankle - 0.012, 0.088, 0.098),
            (0.232, ankle * 0.54 + pivot[2] * 0.46, 0.071, 0.082),
            (0.358, pivot[2], 0.084, 0.09),
            (0.418, pivot[2], 0.092, 0.092),
            (0.476, pivot[2], 0.067, 0.069),
        ],
    )
    foot = Piece(("Front" if front else "Hind") + label, (x, 0.132, ankle), shin)
    foot.oval(cloud, (x, 0.107, ankle + 0.037), 0.142, 0.105, 0.154, 14)
    foot.oval(dusk, (x, 0.029, ankle + 0.029), 0.107, 0.027, 0.103, 10)
    for i in range(4):
        dx = (i - 1.5) * 0.071
        dz = 0.171 - 0.386 * abs(dx)
        foot.oval(pearl, (x + dx, 0.073, ankle + dz), 0.055, 0.071, 0.081, 9)
        foot.oval(smoke, (x + dx, 0.022, ankle + dz), 0.038, 0.019, 0.053, 7)


def tack(torso, neck):
    seat = Piece("Saddle", (0, 1.36, -0.12), torso)
    seat.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-0.416, 1.34, 0.194, 0.064),
                (-0.321, 1.326, 0.238, 0.103),
                (-0.164, 1.293, 0.208, 0.071),
                (0.003, 1.306, 0.202, 0.074),
                (0.125, 1.355, 0.176, 0.081),
            ]
        ],
        plum,
        14,
        3,
        Z,
    )
    for s, _ in sides:

        def sheet(u, t, s=s):
            a = t * (1.912 - 0.24 * cos(u * 4 * pi))
            return V(
                (
                    s * (0.38 + u * 0.047) * sin(a),
                    0.933 + (0.37 + 0.081 * abs(2 * u - 1)) * cos(a),
                    -0.486 + 0.719 * u,
                )
            )

        prev = []
        for j in range(19):
            row = []
            for i in range(33):
                color = blend(midnight, blue, 0.52 + 0.39 * cos(i * 0.4 + j * 0.74))
                if i in (1, 31) or j in (16, 18):
                    color = silver
                if j == 17:
                    color = plum
                row.append(seat.vert(sheet(i / 32, j / 18), color))
            if prev:
                for k in range(1, 33):
                    face = (prev[k - 1], prev[k], row[k], row[k - 1])
                    seat.face(3, *(face if s > 0 else face[::-1]))
            prev = row
        for t in [0.88, 0.99]:
            cord(seat, frost, [sheet(i / 32, t) for i in range(33)], 0.009, 1)
        for u in [0.215, 0.347]:
            cord(
                seat,
                plum,
                [sheet(u, i / 18) + V((s * 0.013, 0, 0)) for i in range(19)],
                0.023,
                3,
            )

        def gem(part, x, y, z, r, s=s):
            part.sweep(
                [
                    ((s * w, y, z), a * r, a * r * 0.71)
                    for w, a in [
                        (x - 0.046, 0.76),
                        (x, 1.0),
                        (x + 0.026, 0.78),
                        (x + 0.036, 0.52),
                        (x + 0.052, 0.08),
                    ]
                ],
                lambda layer, a, p: [midnight, silver, plum, blue, frost][layer],
                4,
                1,
            )

        gem(seat, 0.414, 1.0, -0.29, 0.11)
        gem(neck, 0.399, 1.19, 0.724, 0.083)
        cord(
            seat,
            plum,
            [
                (s * 0.213, 1.33, 0.056),
                (s * 0.379, 1.098, 0.086),
                (s * 0.43, 0.934, 0.119),
            ],
            0.027,
        )
        cord(
            seat,
            silver,
            [
                (s * x, y, 0.119)
                for x, y in [
                    (0.43, 0.934),
                    (0.311, 0.879),
                    (0.314, 0.767),
                    (0.548, 0.767),
                    (0.552, 0.879),
                    (0.43, 0.934),
                ]
            ],
            0.014,
            1,
        )
        seat.oval(blue, (s * 0.43, 0.766, 0.119), 0.121, 0.014, 0.057, 10, 3)
        line = [
            (s * x, y, z)
            for x, y, z in [
                (0.407, 1.213, 0.727),
                (0.353, 1.378, 0.642),
                (0.291, 1.473, 0.524),
                (0.234, 1.644, 0.428),
                (0.214, 1.707, 0.382),
            ]
        ]
        cord(neck, midnight, line, 0.016)
        cord(neck, silver, [V(p) + V((s * 0.011, 0.005, 0)) for p in line], 0.006, 1)
        cord(
            neck,
            plum,
            [
                (s * 0.163, 1.464, 0.678),
                (s * 0.296, 1.367, 0.71),
                (s * 0.38, 1.19, 0.724),
                (s * 0.342, 0.981, 0.803),
                (s * 0.22, 0.873, 0.887),
                (0, 0.848, 0.938),
            ],
            0.039,
            3,
        )
    for z in [-0.372, 0.089]:
        cord(
            seat,
            silver,
            [
                (0.207 * sin(i * 0.121), 1.43 - 0.117 * (1 - cos(i * 0.121)), z)
                for i in range(-13, 14)
            ],
            0.017,
            1,
        )


def lynx():
    palette[0].name = "Winter pelt"
    palette[1].name = "Frosted silver"
    palette[3].name = "Glacier leather"
    palette[2].name = "Polar light"
    glow = palette[2].node_tree.nodes["Principled BSDF"]
    glow.inputs["Base Color"].default_value = (0.04, 0.44, 0.64, 1.0)
    glow.inputs["Emission Color"].default_value = (0.047, 0.833, 1.0, 1.0)
    glow.inputs["Emission Strength"].default_value = 1.45
    torso = body()
    neck = face(torso)
    for s, label in sides:
        limb(torso, s, label, True)
        limb(torso, s, label, False)
    tack(torso, neck)
    emit("mount_lynx")


if __name__ == "__main__":
    lynx()

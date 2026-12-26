"""Field guardians. Godot rest axes, +Z forward. Blender -b -P art/river_guardians.py."""

import sys
from math import cos, pi, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import Piece, V, X, Y, Z, blend, emit, parts
from reliquary import NECK, band, fit_cowl

ink = "141725"
jade = "106766"
aqua = "38b1b5"
cream = "eedcae"
bone = "cbaa6c"
gold = "efb64c"
brass = "985533"
mud = "443830"
reed = "38472d"
eye = "ffb13d"
sides = [(-1, "L"), (1, "R")]


def tube(p, pts, c, mat=0, n=9):
    p.sweep([(V(q), r, r) for q, r in pts], c, n, mat)


def ridge(p, rows, c, n=16):
    p.sweep([((0, y, z), w, h) for z, y, w, h in rows], c, n, 0, Z)


def pupil(p, o, s, d=1, slit=True):
    axis = V((s * 0.6, 0, 0.8))
    rim = "b8701e" if slit else "13898d"
    light = "ffd565" if slit else "80f6da"
    width, height = (0.012, 0.041) if slit else (0.026, 0.029)
    rings = [
        (-0.081, 0.01, 0.01, ink),
        (-0.057, 0.06, 0.06, ink),
        (0, 0.082, 0.082, "202527"),
        (0.046, 0.069, 0.069, "24241e"),
        (0.061, 0.056, 0.056, "0b1016"),
        (0.065, 0.052, 0.052, rim),
        (0.076, 0.039, 0.046, light),
        (0.084, width + 0.003, height + 0.002, light),
        (0.085, width, height, "110e12"),
        (0.089, width * 0.55, height * 0.55, "060810"),
        (0.09, 0.003, 0.003, "060810"),
    ]

    def pigment(j, a, point):
        shade = rings[j][3]
        if 5 <= j <= 7:
            streak = 0.18 * cos(11 * a + s) + 0.09 * cos(7 * a)
            return blend(shade, "321b0d" if slit else "0b263a", 0.34 + streak + 0.2 * sin(a))
        return shade

    profile = [(o + axis * z * d, w * d, h * d) for z, w, h, _ in rings]
    p.sweep(profile, pigment, 24, 1, axis)


def thorn(p, o, dir, r, c):
    tube(
        p,
        [(o, r), (o + dir * 0.58, r * 0.65), (o + dir, 0.003)],
        lambda j, a, v: blend(c, cream, 0.23 * j + 0.1 * sin(a * 3)),
        1,
        7,
    )


def hide(j, a, p):
    return (
        blend(ink, reed, 0.81 + 0.18 * cos(5 * a))
        if p.y > 0.35
        else blend("786438", cream, 0.52 - 2 * p.y)
    )


def scale(p, o, factor):
    p.sweep(
        [
            (o - Z * 0.15 * factor, 0.018, 0.013),
            (o - Z * 0.056 * factor, 0.089 * factor, 0.069 * factor),
            (o + Z * 0.086 * factor, 0.075 * factor, 0.04 * factor),
        ],
        lambda j, a, v: blend("203831", "9bb068", 0.37 * j + 0.12 * cos(3 * a)),
        7,
        0,
        Z,
    )


def lockjaw():
    b = Piece("Beast", (0, 0.423, 0))
    ridge(
        b,
        [
            (-0.86, 0.406, 0.21, 0.175),
            (-0.64, 0.419, 0.34, 0.254),
            (-0.42, 0.417, 0.419, 0.304),
            (-0.17, 0.404, 0.456, 0.319),
            (0.15, 0.409, 0.463, 0.326),
            (0.388, 0.456, 0.416, 0.31),
            (0.59, 0.497, 0.351, 0.27),
            (0.7, 0.54, 0.274, 0.216),
        ],
        hide,
        20,
    )
    for j in range(8):
        z = -0.623 + j * 0.165
        height = 0.69 + 0.032 * cos(z * 3) + 0.059 * z
        for i in range(-2, 3):
            o = V((0.148 * i, height - 0.022 * i * i, z + 0.031 * (i % 2)))
            scale(b, o, 0.86 if abs(i) == 2 else 1.0)
            if abs(i) == 1:
                thorn(b, o, V((i * 0.053, 0.14 + 0.14 * j / 8, -0.174)), 0.08, "406454")
        for s, _ in sides:
            o = V((s * (0.391 + 0.051 * cos(z * 4)), 0.449, z))
            scale(b, o, 0.69)
            b.line("b98a48", o - Y * 0.07, o - Y * 0.125, 0.032, 0.019, 5)
    # A broken bronze wheel is wedged in the nape. Separate vanes flare at low health.
    for s, side in sides:
        crown = Piece("Crest" + side, (s * 0.236, 0.673, 0.412), b)
        for i in range(4):
            o = V((s * 0.204, 0.67, 0.49 - i * 0.153))
            direction = V((s * (0.287 - 0.033 * i), 0.515 - 0.064 * i, -0.214))
            thorn(crown, o, direction, 0.118, jade)
            crown.line(
                gold, o + direction * 0.44, o + direction * 0.56, 0.089, 0.084, 9, 1
            )
        for j in range(6):
            a = j * 0.316
            o = V((s * (0.432 * cos(a) + 0.026), 0.464 + 0.351 * sin(a), 0.371))
            b.oval(brass, o, 0.076, 0.08, 0.096, 7, 1)
            b.oval(
                gold, o + V((s * cos(a), sin(a), 0)) * 0.066, 0.032, 0.034, 0.031, 6, 1
            )
    for j in range(3):
        origin = [-0.646, -1.108, -1.51][j]
        y = [0.387, 0.25, 0.162][j]
        seg = Piece("Scull" + str(j), (0, y, origin), b)
        w = [0.279, 0.198, 0.116][j]
        length = [0.51, 0.47, 0.58][j]
        end = [0.231, 0.147, 0.117][j]
        tip = [0.19, 0.104, 0.018][j]
        ridge(
            seg,
            [
                (origin - length, end, tip, tip * 0.78),
                (origin - length * 0.45, (end + y) * 0.5, w * 0.86, w * 0.86),
                (origin, y, w, w * 0.87),
                (origin + 0.062, y, w * 0.73, w * 0.56),
            ],
            hide,
            12,
        )
        for i in range(4):
            t = i / 4
            o = V(
                (
                    0,
                    y * (1 - t) + end * t + (w * (1 - t) + tip * t) * 0.76,
                    origin - length * t,
                )
            )
            thorn(
                seg, o, V((0, 0.115 - 0.023 * j, -0.157)), 0.071 - j * 0.015, "607841"
            )
        b = seg
    b = parts[0]
    # The upper snout and lower jaw articulate around separate pivots.
    head = Piece("Snout", (0, 0.515, 0.511), b)
    ridge(
        head,
        [
            (0.445, 0.548, 0.252, 0.18),
            (0.608, 0.59, 0.355, 0.257),
            (0.755, 0.629, 0.39, 0.227),
            (0.864, 0.605, 0.327, 0.176),
            (0.988, 0.59, 0.292, 0.136),
            (1.21, 0.54, 0.237, 0.098),
            (1.392, 0.531, 0.242, 0.126),
            (1.475, 0.523, 0.165, 0.077),
        ],
        lambda j, a, p: blend(
            "273b28", "718350", 0.57 + 0.32 * sin(4 * a) + 0.12 * cos(j * 4)
        ),
        18,
    )
    jaw = Piece("Jaw", (0, 0.413, 0.657), head)
    ridge(
        jaw,
        [
            (0.565, 0.425, 0.229, 0.104),
            (0.733, 0.375, 0.321, 0.117),
            (0.861, 0.354, 0.299, 0.091),
            (1.028, 0.352, 0.275, 0.073),
            (1.256, 0.366, 0.217, 0.068),
            (1.427, 0.375, 0.192, 0.046),
        ],
        "a98e54",
        14,
    )
    jaw.oval("7f3740", (0, 0.421, 1.045), 0.245, 0.043, 0.389, 12)
    for s, side in sides:
        eye_pos = V((s * 0.294, 0.776, 0.848))
        head.oval("3e5030", eye_pos - Y * 0.02, 0.113, 0.133, 0.165, 10)
        pupil(head, eye_pos + V((s * 0.038, 0.014, 0.088)), s)
        thorn(head, eye_pos - Y * 0.036, V((s * 0.116, 0.18, -0.236)), 0.119, "76774a")
        tube(
            head,
            [
                (eye_pos + V((s * x, h, z)), r)
                for x, h, z, r in [
                    (-0.063, 0.033, 0.142, 0.02),
                    (-0.011, 0.1, 0.128, 0.043),
                    (0.067, 0.119, 0.067, 0.051),
                    (0.11, 0.068, -0.057, 0.021),
                    (0.13, 0.041, -0.12, 0.002),
                ]
            ],
            "687444",
            0,
            8,
        )
        for j in range(8):
            t = j / 7
            head.lock(
                V((s * (0.262 - 0.117 * t), 0.591 - 0.057 * t, 0.898 + 0.415 * t)),
                V((-s * 0.061, 0.048, -0.081)),
                Y,
                0.039,
                blend("485233", "abb475", 0.32 + 0.17 * cos(j * 4)),
            )
        head.oval("52683f", (s * 0.131, 0.639, 1.367), 0.072, 0.063, 0.089, 8)
        head.oval(ink, (s * 0.129, 0.692, 1.39), 0.039, 0.013, 0.053, 8)
        for i in range(9):
            a = V(
                (
                    s * (0.304 - i * 0.0123),
                    0.491 - 0.046 * sin(i * 0.38),
                    0.86 + 0.071 * i,
                )
            )
            head.line(
                cream,
                a,
                a - Y * (0.117 if i in [1, 5] else 0.068) + X * s * 0.005,
                0.031,
                0.004,
                6,
                1,
            )
            j = a + V((-0.029 * s, -0.104, 0.033))
            jaw.line(cream, j, j + Y * (0.123 if i == 3 else 0.074), 0.028, 0.003, 6, 1)
        for i in range(4):
            scale(head, V((s * 0.146, 0.794 - 0.059 * i, 0.85 + 0.114 * i)), 0.61)
        for name, z, d in [("Fore", 0.383, 1), ("Hind", -0.45, -1)]:
            hip = V((s * 0.319, 0.421, z))
            knee = hip + V((s * 0.325, -0.14, d * -0.161))
            heel = hip + V((s * 0.323, -0.35, d * 0.094))
            leg = Piece(name + side, hip, b)
            tube(
                leg,
                [
                    (hip, 0.157),
                    ((hip + knee) * 0.5, 0.133),
                    (knee, 0.101),
                    ((knee + heel) * 0.5, 0.097),
                    (heel, 0.061),
                ],
                "53643d",
                0,
                10,
            )
            leg.oval("736544", heel, 0.107, 0.064, 0.118, 8)
            for i in range(-1, 2):
                o = heel + V((i * 0.074, -0.022, 0.036))
                toe = o + V((i * 0.032, 0, 0.146 - 0.026 * abs(i)))
                leg.line("576344", o, toe, 0.044, 0.027)
                leg.line(cream, toe, toe + Z * 0.053 - Y * 0.024, 0.026, 0.002, 6, 1)
    emit("lockjaw")


def collector():
    b = Piece("Beast", (0, 0.615, 0))
    # The crab has a broad, flattened carapace, lighter ridges along
    # the branchial chambers and a narrow folded abdomen under its chin.
    b.sweep(
        [
            ((0, 0.24, -0.113), 0.27, 0.16),
            ((0, 0.32, -0.074), 0.47, 0.352),
            ((0, 0.443, -0.038), 0.624, 0.504),
            ((0, 0.588, -0.021), 0.736, 0.575),
            ((0, 0.69, -0.038), 0.759, 0.56),
            ((0, 0.765, -0.068), 0.68, 0.535),
            ((0, 0.842, -0.085), 0.52, 0.432),
            ((0, 0.892, -0.132), 0.33, 0.264),
        ],
        lambda j, a, p: blend(
            "0e3237",
            "53746a",
            0.16 + 0.64 * abs(cos(3 * a)) ** 3 + 0.14 * sin(8 * a + j),
        ),
        28,
        0,
        Y,
    )
    for j in range(4):
        w = 0.31 - 0.032 * j
        tube(
            b,
            [
                (
                    (
                        w * t,
                        0.48 - 0.052 * j + 0.076 * t * t,
                        0.47 - 0.056 * j - 0.075 * t * t,
                    ),
                    0.034,
                )
                for t in (-1, -0.65, 0, 0.65, 1)
            ],
            blend("43746c", "ccc993", j * 0.21),
            0,
            7,
        )
    for s, side in sides:
        for j in range(3):
            # Broad teeth turn out past the shell rather than repeating
            # a circular chain of identical cones.
            port = V((s * (0.604 + 0.058 * sin(j * 1.76)), 0.641, 0.192 - 0.234 * j))
            edge = port + V(
                (s * (0.25 + 0.066 * sin(2 * j)), 0.15 + 0.061 * cos(j * 3), -0.157)
            )
            tube(
                b,
                [
                    (port - Y * 0.085, 0.085),
                    (port, 0.149),
                    (port.lerp(edge, 0.6), 0.082),
                    (edge, 0.003),
                ],
                lambda n, a, p: blend(
                    "155857", "afc49b", n * n * 0.095 + 0.09 * cos(a * 4)
                ),
                0,
                10,
            )
        lip = Piece("Mandible" + side, (s * 0.133, 0.606, 0.472), b)
        tube(
            lip,
            [
                ((s * 0.228, 0.705, 0.46), 0.051),
                ((s * 0.131, 0.635, 0.544), 0.099),
                ((s * 0.088, 0.551, 0.587), 0.074),
                ((s * 0.038, 0.468, 0.55), 0.008),
            ],
            lambda j, a, p: blend("562f24", "cb8958", 0.32 + 0.2 * cos(a) + 0.091 * j),
            0,
            9,
        )
        tube(
            lip,
            [
                ((s * 0.109, 0.67, 0.56), 0.027),
                ((s * 0.058, 0.715, 0.707), 0.016),
                ((s * 0.182, 0.78, 0.89), 0.009),
                ((s * 0.295, 0.794, 1.013), 0.002),
            ],
            bone,
            0,
            5,
        )
        for i in range(6):
            v = i / 5
            b.lock(
                V((s * (0.24 + 0.32 * v), 0.44 + 0.071 * v, 0.334 - 0.086 * v)),
                V((s * 0.091, -0.146 + 0.033 * sin(i * 3), 0.13)),
                Z,
                0.062,
                blend("106766", "d4a66e", v),
            )
    # Scalloped nacre shell, old ferry coins embedded in the rim.
    for j in range(18):
        a = tau * j / 18
        v = V((cos(a), 0, sin(a)))
        if v.z > 0.8:
            continue
        o = V((v.x * 0.579, 0.728, v.z * 0.47 - 0.05))
        tube(
            b,
            [
                (o, 0.127),
                (o + v * 0.125 + Y * 0.16, 0.071),
                (
                    o
                    + v * (0.174 + 0.03 * sin(j * 2.94))
                    + Y * (0.138 + 0.062 * cos(j * 3)),
                    0.005,
                ),
            ],
            lambda k, angle, pt: blend(jade, aqua, 0.42 * k + 0.21 * cos(angle)),
            1,
        )
        b.oval(gold, o + v * 0.112, 0.058, 0.067, 0.059, 7, 1)
    shell = Piece("Escrow", (0, 0.908, -0.184), b)
    shell.oval("234064", (0, 0.981, -0.188), 0.508, 0.331, 0.436, 17, 1)
    for j in range(14):
        a = tau * j / 14
        v = V((cos(a), 0, sin(a)))
        o = V((v.x * 0.438, 1.025, v.z * 0.356 - 0.186))
        shell.line(brass, o, o + Y * 0.067, 0.143, 0.149, 10, 1)
        shell.line(gold, o + Y * 0.067, o + Y * 0.101, 0.128, 0.115, 10, 1)
        shell.line(ink, o + Y * 0.101, o + Y * 0.112, 0.049, 0.047, 4, 1)
    # Bell-shaped lantern under a brass arch; it tips with each sideways step.
    for i in range(12):
        a = i * pi / 12

        def curve(t):
            return V((0.448 * cos(t), 1.165 + 0.638 * sin(t), -0.191))

        shell.line(brass, curve(a), curve(a + pi / 12), 0.036, n=7, m=1)
    shell.line(gold, (0, 1.77, -0.191), (0, 1.611, -0.191), 0.037)
    shell.line(eye, (0, 1.607, -0.191), (0, 1.347, -0.191), 0.122, 0.175, 8, 2)
    for y, r in [(1.349, 0.224), (1.608, 0.152)]:
        shell.line(gold, (0, y, -0.191), (0, y + 0.067, -0.191), r, r * 0.9, 10, 1)
    for s, side in sides:
        stalk = Piece("Eye" + side, (s * 0.199, 0.735, 0.363), b)
        tube(
            stalk,
            [
                ((s * 0.179, 0.686, 0.311), 0.104),
                ((s * 0.244, 0.841, 0.429), 0.066),
                ((s * 0.268, 1.04, 0.498), 0.071),
            ],
            "30757b",
        )
        pupil(stalk, V((s * 0.268, 1.047, 0.498)), s, 1.24, slit=False)
        tube(
            stalk,
            [
                ((s * 0.173, 0.991, 0.479), 0.019),
                ((s * 0.201, 1.123, 0.49), 0.039),
                ((s * 0.29, 1.159, 0.496), 0.043),
                ((s * 0.395, 1.164, 0.443), 0.005),
            ],
            "426a59",
            0,
            8,
        )
        for j in range(3):
            hip = V((s * 0.411, 0.542, 0.241 - j * 0.298))
            knee = hip + V((s * (0.465 - 0.036 * j), 0.132, 0.268 - j * 0.303))
            foot = knee + V((s * 0.227, -0.65, 0.123 - j * 0.143))
            leg = Piece("Stilt" + str(j) + side, hip, b)
            tube(
                leg,
                [(hip, 0.123), (knee * 0.62 + hip * 0.38, 0.092), (knee, 0.086)],
                "1b6772",
            )
            leg.oval(brass, knee, 0.112, 0.116, 0.117, 9, 1)
            tube(
                leg,
                [
                    (knee, 0.082),
                    (knee * 0.74 + foot * 0.26 + X * s * 0.097, 0.085),
                    (foot + Y * 0.079, 0.036),
                    (foot, 0.007),
                ],
                lambda i, a, p: blend(jade, cream, i * 0.27 + 0.21 * sin(a)),
                1,
            )
        root = V((s * 0.421, 0.578, 0.369))
        o = V((s * 0.861, 0.689, 0.722))
        arm = Piece("Pincer" + side, root, b)
        tube(
            arm,
            [(root, 0.144), ((s * 0.657, 0.439, 0.496), 0.128), (o, 0.136)],
            "1a6471",
            1,
        )
        arm.sweep(
            [
                (o + V((s * -0.118, -0.078, -0.214)), 0.095, 0.094),
                (o + V((s * -0.05, -0.062, -0.135)), 0.167, 0.178),
                (o, 0.213, 0.242),
                (o + V((s * 0.041, 0.005, 0.142)), 0.196, 0.199),
                (o + V((s * 0.044, -0.027, 0.247)), 0.113, 0.146),
                (o + V((s * 0.024, -0.049, 0.314)), 0.048, 0.093),
            ],
            lambda j, a, p: blend(
                "6c2720", "db844e", 0.45 + 0.16 * cos(5 * a + j * 0.52) + 0.22 * sin(a)
            ),
            14,
            0,
            Z,
        )
        for k in range(3):
            tube(
                arm,
                [
                    (
                        o
                        + V(
                            (
                                s * (0.132 + 0.067 * sin(i * pi / 4)),
                                0.059 * (k - 1) + 0.056 * sin(i * pi / 4),
                                -0.098 + i * 0.083,
                            )
                        ),
                        0.014 + 0.008 * sin(i * pi / 4),
                    )
                    for i in range(5)
                ],
                "d88755",
                0,
                5,
            )
        for j in range(4):
            a = j * 0.52
            p = o + V((s * 0.206 * cos(a), 0.219 * sin(a), -0.037))
            thorn(arm, p, V((s * 0.154 * cos(a), 0.178 * sin(a), -0.042)), 0.056, brass)
        tube(
            arm,
            [
                (o - Y * 0.105, 0.136),
                (o + V((s * 0.036, -0.146, 0.238)), 0.103),
                (o + V((-s * 0.091, -0.123, 0.451)), 0.057),
                (o + V((-s * 0.168, -0.011, 0.496)), 0.006),
            ],
            lambda i, a, p: blend("b64a2c", cream, i * 0.312),
            1,
        )
        q = o + Y * 0.101 + Z * 0.086
        claw = Piece("Claw" + side, q, arm)
        tube(
            claw,
            [
                (q, 0.124),
                (q + Z * 0.122 + Y * 0.056, 0.101),
                (q + Z * 0.281 - X * s * 0.087, 0.072),
                (q + Z * 0.369 - Y * 0.126 - X * s * 0.143, 0.004),
            ],
            lambda i, a, p: blend("c55430", cream, i * 0.28),
            1,
        )
    emit("tollkeeper")


lockjaw()
collector()


def guard(id, bone, pivot, style="Still"):
    item = Piece(id + "__" + bone + "__" + style, pivot)
    item.anchor = V(pivot)
    return item


def steward():
    """The balance arms are yoked to the shoulders. A brass dial behind
    the hood fills with two warning bells as Scrip calls in the debt."""
    body = guard("lock_captain", "Beast", (0, 0.60, 0))
    head = guard("lock_captain", "Cowl", NECK)
    hub = V((0, 1.153, -0.384))
    body.line(ink, hub - Y * 0.504, hub, 0.072, 0.059, 7)
    for radius, color in [(0.489, brass), (0.445, gold), (0.364, jade)]:
        band(body, color, hub, radius, radius, 0.024, vertical=True)
    for i in range(12):
        a = tau * i / 12
        normal = X * cos(a) + Y * sin(a)
        body.line(brass, hub + normal * 0.391, hub + normal * 0.542, 0.036, 0.061, 5, 1)
        if i % 2 == 0:
            body.line(gold, hub, hub + normal * 0.371, 0.026, 0.021, 6, 1)
    head.oval(jade, (0, 1.319, -0.019), 0.274, 0.208, 0.235, 14, 1)
    band(head, gold, (0, 1.338, -0.01), 0.276, 0.247, 0.023)
    head.oval(gold, (0, 1.524, -0.035), 0.063, 0.081, 0.061, 8, 1)
    head.oval(gold, (0, 1.307, 0.226), 0.079, 0.101, 0.021, 8, 1)
    for side, stage in sides:
        p = V((side * 0.338, 0.852, 0))
        for j in range(3):
            body.oval(
                [ink, brass, jade][j],
                p + Y * j * 0.053,
                0.188 - 0.014 * j,
                0.073,
                0.219 - 0.011 * j,
                10,
                1,
            )
        arm = V((side * 0.83, 1.234, -0.239))
        body.line(brass, hub, arm, 0.038, 0.027, 8, 1)
        body.line(gold, (side * 0.244, 0.955, -0.144), arm, 0.035, 0.011, 6, 1)
        bowl = arm - Y * 0.426
        for sign in (-1, 1):
            body.line(gold, arm, bowl + X * sign * 0.149, 0.008, 0.012, 4, 1)
        body.oval(brass, bowl, 0.174, 0.084, 0.159, 9, 1)
        band(body, gold, bowl + Y * 0.038, 0.17, 0.157, 0.014, n=12)
        signal = guard(
            "lock_captain", "Beast", (0, 0.60, 0), "Phase2" if side < 0 else "Phase3"
        )
        signal.oval("ff8732", bowl + Y * 0.143, 0.072, 0.128, 0.069, 8, 2)


def broken_bell(helm):
    rings = [
        (1.246, 0.321, 0.36, 0.126, ink),
        (1.238, 0.434, 0.36, 0.126, brass),
        (1.265, 0.451, 0.40, 0.117, gold),
        (1.294, 0.448, 0.43, 0.107, cream),
        (1.312, 0.413, 0.48, 0.090, brass),
        (1.353, 0.369, 0.56, 0.086, jade),
        (1.408, 0.325, 0.36, 0.069, aqua),
        (1.502, 0.288, 0.62, 0.050, jade),
        (1.561, 0.279, 0.53, 0.035, "235154"),
        (1.575, 0.292, 0.55, 0.029, brass),
        (1.598, 0.291, 0.58, 0.019, gold),
        (1.610, 0.268, 0.61, 0.010, brass),
        (1.658, 0.221, 0.68, 0., aqua),
        (1.693, 0.115, 0.68, 0., jade),
        (1.710, 0.025, 0.68, 0., brass),
    ]
    previous = []
    split = []
    for y, radius, angle, gap, shade in rings:
        ring = []
        for i in range(29):
            a = angle + gap + (tau - 2 * gap) * i / 28
            point = V((radius * sin(a), y, 0.04 + radius * cos(a)))
            ring.append(helm.vert(point, shade))
            if previous and i:
                helm.face(1, previous[i - 1], previous[i], ring[i], ring[i - 1])
        if gap:
            edge = [
                helm.vert(V((radius * sin(a), y, 0.04 + radius * cos(a))), "0e1019")
                for a in (angle - gap, angle + gap)
            ]
            if split:
                helm.face(0, split[0], split[1], edge[1], edge[0])
            split = edge
        previous = ring
    helm.line(gold, (0, 1.67, 0.04), (0, 1.73, 0.04), 0.138, 0.082, 12, 1)
    handle = [(V((0.122 * cos(i * tau / 16), 1.806 + 0.122 * sin(i * tau / 16), 0.04)), 0.036) for i in range(17)]
    tube(helm, handle, gold, 1)


def sentinels():
    steward()
    # Daybreak lion and the garden's old ram. The paws, head and tail
    # retain the same joint hierarchy used by the existing hunter rigs.
    for id in ["vault_dawn", "vault_yew", "vault_choir"]:
        body = guard(id, "Beast", (0, 0.68, 0))
        head = guard(id, "Snout", (0, 0.97, 0.47))
        for j in range(23):
            a = j * tau / 23
            normal = X * cos(a) + Y * sin(a)
            reach = 0.227 + 0.081 * cos(a * 7)
            p = V((0, 0.907, 0.421)) + normal * 0.251
            if id == "vault_dawn":
                body.lock(p, normal * reach - Z * 0.344, normal, 0.123, gold, "843b21")
                head.lock(
                    p + Z * 0.117,
                    normal * (reach * 0.75) - Z * 0.073,
                    normal,
                    0.081,
                    cream,
                    "ba6129",
                )
            else:
                body.lock(
                    p,
                    normal * reach - Z * 0.276,
                    normal,
                    0.09,
                    "92b955" if id == "vault_yew" else "b3c6d7",
                    reed,
                )
        for s, _ in sides:
            p = V((s * 0.149, 1.154, 0.63))
            if id == "vault_yew":
                tube(
                    head,
                    [
                        (p, 0.118),
                        (p + V((s * 0.129, 0.207, -0.174)), 0.112),
                        (p + V((s * 0.246, 0.163, -0.269)), 0.102),
                        (p + V((s * 0.283, -0.091, -0.21)), 0.076),
                        (p + V((s * 0.231, -0.153, -0.046)), 0.053),
                        (p + V((s * 0.21, -0.058, 0.036)), 0.01),
                    ],
                    lambda j, a, v: blend("56372b", cream, 0.17 * j),
                    1,
                )
                for i in range(5):
                    head.lock(
                        p + X * 0.031 * i * s,
                        V((s * 0.146, 0.189, -0.12 * i)),
                        X * s,
                        0.058,
                        "edb351",
                        reed,
                    )
            elif id == "vault_dawn":
                thorn(head, p, V((s * 0.108, 0.306, -0.176)), 0.083, brass)
                head.line(gold, p + Y * 0.127, p + Y * 0.187, 0.081, 0.068, 10, 1)
                thorn(
                    head,
                    V((s * 0.085, 1.0, 0.972)),
                    V((s * 0.041, -0.207, 0.034)),
                    0.052,
                    cream,
                )
            else:
                for i in range(5):
                    q = p + V((s * 0.035 * i, -0.024 * i, -0.066 * i))
                    head.lock(
                        q, V((s * 0.147, 0.21, -0.317)), X * s, 0.077, "81b9f0", ink
                    )
    # Scale, feathers and membrane are attached to the actual flying pivot.
    for id in ["vault_dusk", "vault_ash", "vault_nave"]:
        for s, side in sides:
            wing = guard(id, "Wing" + side, (s * 0.087, 1.09, 0))
            for i in range(8):
                q = V(
                    (
                        s * (0.115 + i * 0.081),
                        1.09 + 0.12 * sin(i * 0.39),
                        -0.067 + 0.01 * i,
                    )
                )
                if id == "vault_dusk":
                    wing.lock(
                        q,
                        V((s * 0.13, -0.136, -0.52 + 0.033 * i)),
                        Y,
                        0.092,
                        "daccf8",
                        "374075",
                    )
                elif id == "vault_ash":
                    thorn(
                        wing,
                        q,
                        V((s * 0.11, 0.097, -0.456 + 0.024 * i)),
                        0.065,
                        "95342c",
                    )
                    wing.lock(
                        q,
                        V((s * 0.062, -0.08, -0.526 + 0.019 * i)),
                        Y,
                        0.055,
                        "f69f44",
                        "bd3516",
                    )
                else:
                    thorn(wing, q, V((s * 0.083, 0.09, 0.152)), 0.04, "416d7a")
            root = V((s * 0.064, 0.887, -0.066))
            tail = guard(id, "Flitter", root, "Vane" + str(s + 1))
            # Flitter is at the model origin. Keep the vane's own sway
            # pivot at its root without subtracting that offset twice.
            tail.anchor = V((0, 0, 0))
            for i in range(3):
                tail.lock(
                    root,
                    V((s * (0.082 + 0.114 * i), -0.54 + 0.122 * i, -0.243)),
                    Z,
                    0.067,
                    "dd8150" if id == "vault_ash" else "82cbe3",
                    ink,
                )
    for id in ["vault_elm", "vault_loom", "vault_toll", "drowned"]:
        body = guard(id, "Beast", (0, 0.60, 0))
        helm = guard(id, "Cowl", NECK)
        for s, _ in sides:
            p = V((s * 0.119, 1.253, 0.004))
            for j in range(5):
                q = V((s * (0.17 + 0.018 * j), 0.878 - 0.055 * j, -0.146))
                if id == "vault_elm":
                    body.lock(
                        q, V((s * 0.314, 0.156, -0.239)), Y, 0.106, "e0b23d", reed
                    )
                    helm.lock(
                        p + X * s * 0.032 * j,
                        V((s * 0.124, 0.347 - 0.044 * j, -0.24)),
                        Z,
                        0.074,
                        "a3cc53",
                        jade,
                    )
                else:
                    body.lock(
                        q,
                        V((s * 0.266, -0.321, -0.116)),
                        Z,
                        0.093,
                        "ad6b48" if id == "vault_toll" else "478b91",
                        ink,
                    )
            if id == "vault_elm":
                thorn(helm, p, V((s * 0.232, 0.451, -0.123)), 0.089, "78482e")
            elif id == "drowned":
                helm.oval(brass, p + X * s * 0.17, 0.06, 0.06, 0.06, 9, 1)
            else:
                h = 0.47 if id == "vault_loom" else 0.27
                helm.line(brass, p, p + Y * h, 0.077, 0.067, 9, 1)
                helm.line(gold, p + Y * (h - 0.08), p + Y * h, 0.092, 0.104, 9, 1)
                helm.line(ink, p + Y * h, p + Y * (h + 0.01), 0.077, 0.077, 9)
            for j in range(3):
                body.oval(
                    gold,
                    (s * 0.135, 0.814 - 0.09 * j, 0.165),
                    0.044,
                    0.045,
                    0.021,
                    8,
                    1,
                )
        if id == "drowned":
            broken_bell(helm)
        if id == "vault_toll":
            helm.oval("822b33", (0, 1.376, 0), 0.157, 0.171, 0.182, 11)
    for p in parts:
        if "__Cowl__" in p.name:
            fit_cowl(p)
        p.pivot -= p.anchor
    emit("sentinels")


sentinels()


def river_crowns():
    for stage in (2, 3):
        final = stage == 3
        style = f"Phase{stage}"
        shell = guard("relay_keeper", "Escrow", (0, 0.908, -0.184), style)
        for s, side in sides:
            crest = guard("sun_lockjaw", "Crest" + side, (s * 0.236, 0.673, 0.412), style)
            for i in range(5 if final else 3):
                source = V((s * 0.245, 0.755, 0.471 - i * 0.133))
                height = (0.925 if final else 0.694) - i * 0.098
                reach = (0.894 if final else 0.568) - i * 0.035
                stream = []
                for k in range(9):
                    t = k / 8
                    point = source + V((s * reach * t, height * t * (2 - 1.18 * t), -0.53 * t))
                    stream.append((point, 0.009 + 0.08 * (1 - t) ** 0.65))
                tube(crest, stream, lambda k, a, p: blend("087c8c", "bdffff", k ** 2), 1, 7)
                lip = [((p + Y * r * 0.86), r * 0.27) for p, r in stream]
                tube(crest, lip, "dffffa", 1, 5)
                tip = stream[-1][0] + V((s * 0.06, -0.045, -0.035))
                crest.oval("baffff", tip, 0.033, 0.046, 0.036, 6, 1)
                if final:
                    crest.oval("72d6ed", tip + V((s * 0.089, -0.131, 0)), 0.025, 0.036, 0.025, 5, 1)
            hub = V((s * 0.218, 1.042, -0.19))
            for i in range(3):
                angle = 0.46 + 0.48 * i
                axis = V((s * sin(angle), cos(angle), 0))
                rim = hub + axis * 0.741
                shell.line(brass, hub, rim, 0.084, 0.052, 7, 1)
                if final:
                    tip = rim + axis * (0.38 + i * 0.039)
                    shell.sweep([(rim, 0.14, 0.051), (rim.lerp(tip, 0.37), 0.105, 0.032), (tip, 0.005, 0.004)], "d6e2ee", 6, 1)
                    shell.line("a82121", rim + Z * 0.052, tip, 0.058, 0.002, 5)
                shell.line(brass, rim - Z * 0.047, rim + Z * 0.047, 0.191, 0.191, 12, 1)
                shell.line("9a241b" if final else gold, rim - Z * 0.056, rim + Z * 0.056, 0.164, 0.164, 12, 1)
                shell.line(eye if final else ink, rim - Z * 0.061, rim + Z * 0.061, 0.084, 0.084, 4, 2 if final else 0)
    for p in parts:
        p.pivot -= p.anchor
    emit("river_crowns")


river_crowns()

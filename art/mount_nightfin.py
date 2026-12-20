import sys
from math import cos, pi, sin
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from mounts import Piece, V, Y, Z, blend, cord, emit, palette, sides

ink, depths, indigo, wine = "0e1022", "17203c", "373768", "623766"
jade, lagoon, aqua, foam = "19445c", "21849a", "5cdcd8", "b6f9ed"
black, coral, peach, gold = "080b18", "883047", "f58369", "eabe79"


def skin(j, a, p):
    bloom = 0.37 + 0.24 * sin(4 * a + 2 * p.z) + 0.19 * cos(13 * p.z - 3 * a)
    return blend(
        blend(ink, indigo, bloom), jade, 0.65 * (1.2 - p.y) + 0.17 * cos(a * 2)
    )


def spine(part, rows, shade=skin):
    part.sweep([((0, y, z), w, h) for z, y, w, h in rows], shade, 24, 0, Z)


def light(part, p, r):
    part.oval(aqua, p, r, r, r, 6, 2)


def plume(part, root, outer, span, height, tilt):
    start = V(root)
    d = V(outer)
    up = V(tilt)
    prev = []
    for j in range(8):
        t = j / 7
        row = []
        ridge = start + d * t
        w = 0.16 * (1 - t) + sin(t * pi) * 0.93
        for k in range(6):
            u = k / 5
            p = (
                ridge
                + up * w * height * (u - 0.38)
                + Y * (span * sin(t * pi) * (0.53 + u * 0.26))
            )
            color = blend(depths, jade, 0.22 + 0.7 * u) if k < 5 else aqua
            row.append(part.vert(p, color))
        if j:
            for k in range(1, 6):
                part.face(0, prev[k - 1], row[k - 1], row[k], prev[k])
        prev = row
    line = [
        start
        + d * t
        + up * (0.16 * (1 - t) + sin(t * pi) * 0.93) * height * 0.62
        + Y * span * sin(t * pi) * 0.79
        for t in [i / 7 for i in range(8)]
    ]
    part.sweep(
        [
            (p, r, r)
            for p, r in zip(
                line,
                [0.012, 0.014, 0.014, 0.012, 0.01, 0.009, 0.006, 0.002],
                strict=True,
            )
        ],
        aqua,
        5,
        2,
    )


def arm(body, idx):
    s = 1 if idx % 2 else -1
    lane = idx // 2
    length = [1.73, 1.515, 1.34][lane]

    def point(t):
        x = (
            0.13
            + 0.036 * lane
            + t * (0.146 + 0.157 * lane)
            + 0.156 * sin(6 * t + 0.4 * idx) * min(1.0, t * 5.0)
        )
        y = (
            1.186
            - lane * 0.064
            + (0.272 - 0.197 * lane) * t
            + 0.161 * sin(t * 7.91 + 0.37 * idx + 0.23) * min(1.0, t * 5.0)
            - 0.067 * sin(t * 3 * pi)
        )
        z = -0.802 - length * t + 0.115 * sin(t * 5.2) + 0.064 * lane
        return V((s * x, y, z))

    def radius(t):
        return 0.024 + (0.091 - 0.008 * lane) * (1 - t) ** 1.34

    parent = body
    for j, name in enumerate(
        ["Tendril" + str(idx), "Wave" + str(idx), "Tip" + str(idx)]
    ):
        part = Piece(name, point(j / 3), parent)
        parent = part
        rows = []
        trace = []
        for i in range(8):
            t = (j + i / 7) / 3
            c = point(t)
            r = radius(t)
            if (i == 0 and j > 0) or (i == 7 and j < 2):
                c.z += 0.014 if i == 0 else -0.014
            rows.append((c, r, r * 0.83))
            trace.append(c + V((s * r * 0.69, r * 0.57, 0)))
            if i in (1, 3, 5):
                q = c + V((s * r * 0.48, -r * 0.696, 0))
                part.oval(lagoon, q, r * 0.386, r * 0.218, r * 0.395, 6)
                light(part, q + V((s * 0.17, -0.17, 0)) * r, r * 0.17)
        part.sweep(
            rows,
            lambda k, a, p, j=j: blend(
                indigo if j == 0 else jade,
                wine if j == 0 else lagoon,
                0.42 + 0.5 * cos(a * 2),
            ),
            10,
        )
        cord(part, aqua, trace, 0.011 if j < 2 else 0.008, 2, 5)
        if j == 2:
            plume(
                part,
                point(0.824),
                (s * 0.092, 0.145, -0.345),
                0.037,
                0.113,
                (s * 0.72, 0.7, 0.11),
            )
            light(part, point(1), 0.032)


def torso():
    body = Piece("Barrel", (0, 0.961, 0))
    spine(
        body,
        [
            (-1.128, 1.027, 0.117, 0.138),
            (-1.037, 1.026, 0.254, 0.253),
            (-0.895, 1.031, 0.335, 0.325),
            (-0.753, 1.037, 0.341, 0.327),
            (-0.61, 1.018, 0.319, 0.31),
            (-0.42, 0.986, 0.279, 0.263),
            (-0.214, 0.935, 0.281, 0.267),
            (-0.012, 0.884, 0.308, 0.315),
            (0.23, 0.881, 0.361, 0.38),
            (0.457, 0.948, 0.39, 0.43),
            (0.637, 0.974, 0.372, 0.439),
            (0.822, 0.993, 0.298, 0.317),
            (0.973, 1.027, 0.143, 0.193),
        ],
    )
    for s, _ in sides:
        for i in range(3):
            pts = [
                (s * x, y + i * 0.056, z)
                for x, y, z in [
                    (0.299, 0.911, -0.543),
                    (0.332, 0.903, -0.644),
                    (0.343, 0.936, -0.784),
                    (0.327, 0.992, -0.898),
                    (0.298, 1.04, -0.958),
                ]
            ]
            cord(body, lagoon, pts, 0.017, 0)
            light(body, pts[2], 0.017)
    dock = Piece("Dock", (0, 1.067, -0.986), body)
    spine(
        dock,
        [
            (-1.429, 0.944, 0.061, 0.054),
            (-1.289, 0.952, 0.072, 0.087),
            (-1.111, 1.023, 0.117, 0.116),
            (-0.979, 1.072, 0.152, 0.142),
        ],
    )
    end = Piece("Switch", (0, 0.956, -1.366), dock)
    spine(
        end,
        [
            (-1.927, 0.781, 0.011, 0.012),
            (-1.771, 0.776, 0.036, 0.041),
            (-1.594, 0.832, 0.056, 0.059),
            (-1.411, 0.941, 0.066, 0.071),
            (-1.326, 0.954, 0.048, 0.042),
        ],
    )
    for s, _ in sides:
        plume(
            end,
            (0, 0.921, -1.46),
            (s * 0.219, -0.19, -0.646),
            0.102,
            0.227,
            (s * 0.89, 0.317, 0.35),
        )
    for idx in range(6):
        arm(body, idx)
    return body


def head(body):
    neck = Piece("Crest", (0, 1.038, 0.531), body)
    spine(
        neck,
        [
            (0.399, 1.18, 0.169, 0.146),
            (0.547, 1.154, 0.271, 0.272),
            (0.703, 1.131, 0.319, 0.343),
            (0.839, 1.133, 0.335, 0.36),
            (0.992, 1.143, 0.288, 0.285),
            (1.122, 1.177, 0.189, 0.198),
        ],
    )
    skull = Piece("Poll", (0, 1.247, 1.063), neck)
    spine(
        skull,
        [
            (0.909, 1.249, 0.163, 0.16),
            (1.017, 1.278, 0.258, 0.238),
            (1.114, 1.291, 0.311, 0.273),
            (1.241, 1.286, 0.323, 0.264),
            (1.348, 1.247, 0.289, 0.24),
            (1.423, 1.219, 0.193, 0.196),
            (1.489, 1.189, 0.152, 0.145),
            (1.544, 1.184, 0.078, 0.087),
        ],
    )
    skull.oval(jade, (0, 1.022, 1.397), 0.172, 0.085, 0.163)
    skull.oval(black, (0, 1.056, 1.421), 0.184, 0.052, 0.165)
    for s, side in sides:
        ear = Piece("Ear" + side, (s * 0.218, 1.43, 1.092), skull)
        ear.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.195, 1.367, 1.131, 0.098, 0.084),
                    (0.245, 1.458, 1.094, 0.112, 0.061),
                    (0.31, 1.536, 1.016, 0.086, 0.051),
                    (0.37, 1.583, 0.899, 0.049, 0.034),
                    (0.399, 1.611, 0.793, 0.008, 0.01),
                ]
            ],
            skin,
            14,
        )
        cord(
            ear,
            lagoon,
            [
                (s * 0.16, 1.449, 1.145),
                (s * 0.249, 1.538, 1.056),
                (s * 0.337, 1.576, 0.968),
                (s * 0.395, 1.61, 0.805),
            ],
            0.014,
            2,
        )
        for i in range(3):
            plume(
                skull,
                (s * 0.274, 1.337 - i * 0.083, 1.203),
                (s * (0.147 + 0.045 * i), 0.184 - i * 0.157, -0.516 + 0.055 * i),
                0.057,
                0.188,
                (s * 0.42, 0.89, 0.08),
            )
            line = [
                (s * x, y - 0.014 * i, z - 0.077 * i)
                for x, y, z in [
                    (0.319, 1.243, 1.208),
                    (0.322, 1.174, 1.165),
                    (0.292, 1.101, 1.136),
                    (0.26, 1.042, 1.107),
                ]
            ]
            cord(skull, ink, line, 0.026)
            cord(skull, aqua, [(x + s * 0.021, y, z) for x, y, z in line], 0.009, 2)
        skull.oval(black, (s * 0.159, 1.259, 1.419), 0.087, 0.052, 0.044)
        skull.oval(aqua, (s * 0.164, 1.257, 1.449), 0.066, 0.037, 0.039, 14, 2)
        skull.oval(black, (s * 0.164, 1.256, 1.486), 0.013, 0.034, 0.009, 8)
        skull.lock(
            (s * 0.079, 1.292, 1.467), (s * 0.192, 0.079, -0.105), Z, 0.041, indigo, ink
        )
        skull.lock(
            (s * 0.117, 1.213, 1.432),
            (s * 0.139, -0.121, -0.092),
            Z,
            0.037,
            lagoon,
            depths,
        )
        skull.oval(jade, (s * 0.086, 1.117, 1.493), 0.111, 0.078, 0.123)
        for i in range(3):
            light(
                skull,
                (s * (0.124 + 0.023 * i), 1.132 - 0.019 * i, 1.602 - 0.017 * i),
                0.007,
            )
        for i in range(5):
            light(
                skull,
                (s * (0.186 + 0.024 * i), 1.314 + 0.014 * i, 1.417 - 0.035 * i),
                0.013 - 0.001 * i,
            )
        for i in range(2):
            cord(
                skull,
                lagoon,
                [
                    (s * (0.048 + 0.052 * i), 1.395, 1.404),
                    (s * (0.08 + 0.052 * i), 1.485, 1.327),
                    (s * (0.128 + 0.052 * i), 1.499, 1.203),
                ],
                0.011,
            )
    skull.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (1.131, 1.59, 0.014, 0.013),
                (1.175, 1.579, 0.081, 0.028),
                (1.208, 1.561, 0.086, 0.029),
                (1.223, 1.54, 0.048, 0.022),
            ]
        ],
        ink,
        13,
        0,
        Y,
    )
    return neck


def limb(body, s, label, front):
    x = s * (0.217 if front else 0.231)

    def muscle(part, rows):
        part.sweep([((x, y, z), w, d) for y, z, w, d in rows], skin, 16, 0, Y)

    if front:
        hip = Piece("Shoulder" + label, (x, 1.009, 0.557), body)
        muscle(
            hip,
            [
                (0.35, 0.633, 0.061, 0.072),
                (0.427, 0.628, 0.094, 0.093),
                (0.546, 0.563, 0.116, 0.124),
                (0.655, 0.465, 0.135, 0.166),
                (0.801, 0.483, 0.179, 0.202),
                (0.933, 0.537, 0.197, 0.243),
                (1.127, 0.587, 0.154, 0.21),
                (1.266, 0.543, 0.097, 0.135),
            ],
        )
        upper = hip
        pivot = (x, 0.427, 0.628)
        ankle = 0.599
        z = 0.54
    else:
        hip = Piece("Haunch" + label, (x, 1.01, -0.793), body)
        muscle(
            hip,
            [
                (0.538, -0.546, 0.093, 0.105),
                (0.648, -0.589, 0.149, 0.166),
                (0.795, -0.697, 0.184, 0.236),
                (0.963, -0.773, 0.202, 0.267),
                (1.114, -0.81, 0.169, 0.221),
                (1.241, -0.785, 0.119, 0.174),
                (1.292, -0.749, 0.086, 0.114),
            ],
        )
        upper = Piece("Stifle" + label, (x, 0.648, -0.589), hip)
        muscle(
            upper,
            [
                (0.297, -0.86, 0.071, 0.083),
                (0.362, -0.85, 0.092, 0.127),
                (0.512, -0.754, 0.115, 0.162),
                (0.633, -0.634, 0.142, 0.168),
                (0.72, -0.583, 0.113, 0.123),
            ],
        )
        pivot = (x, 0.373, -0.844)
        ankle = -0.704
        z = -0.77
    for i in range(3):
        line = [
            (x + s * w, y, z + dz + 0.099 * i)
            for w, y, dz in [
                (0.148, 1.114, -0.049),
                (0.187, 1.008, -0.085),
                (0.195, 0.933, -0.135),
                (0.184, 0.842, -0.189),
            ]
        ]
        cord(hip, jade, line, 0.021)
        cord(hip, aqua, [(xx + s * 0.017, yy, zz) for xx, yy, zz in line], 0.008, 2)
    shin = Piece(("Knee" if front else "Hock") + label, pivot, upper)
    muscle(
        shin,
        [
            (0.091, ankle, 0.062, 0.073),
            (0.154, ankle - 0.014, 0.086, 0.091),
            (0.239, ankle * 0.57 + pivot[2] * 0.43, 0.067, 0.081),
            (0.332, pivot[2], 0.077, 0.084),
            (0.404, pivot[2], 0.089, 0.089),
            (0.459, pivot[2], 0.049, 0.062),
        ],
    )
    foot = Piece(("Front" if front else "Hind") + label, (x, 0.13, ankle), shin)
    foot.oval(depths, (x, 0.095, ankle + 0.033), 0.139, 0.094, 0.154, 13)
    for i in range(4):
        dx = (i - 1.5) * 0.067
        dz = 0.169 - 0.39 * abs(dx)
        foot.oval(jade, (x + dx, 0.068, ankle + dz), 0.051, 0.067, 0.084, 9)
        foot.oval(ink, (x + dx, 0.024, ankle + dz), 0.037, 0.021, 0.054, 7)
        foot.lock(
            (x + dx, 0.095, ankle + dz + 0.043),
            (0, -0.065, 0.086),
            Y,
            0.024,
            aqua,
            lagoon,
        )


def saddle(body, neck):
    seat = Piece("Saddle", (0, 1.36, -0.12), body)
    spine(
        seat,
        [
            (-0.46, 1.307, 0.194, 0.061),
            (-0.345, 1.28, 0.249, 0.119),
            (-0.203, 1.263, 0.246, 0.107),
            (-0.024, 1.26, 0.237, 0.099),
            (0.123, 1.264, 0.219, 0.115),
            (0.172, 1.324, 0.176, 0.078),
        ],
        wine,
    )
    for s, _ in sides:
        for i in range(7):
            z = -0.443 + 0.098 * i
            a = 0.142 * sin(pi * i / 6)
            line = [
                (s * 0.142, 1.334, z),
                (s * 0.273, 1.214, z - 0.006),
                (s * 0.336, 1.095, z - 0.039),
                (s * 0.36, 0.943 - a * 0.35, z - 0.103),
                (s * 0.33, 0.85 - a * 0.35, z - 0.175),
            ]
            seat.sweep(
                [
                    (p, r, r * 1.38)
                    for p, r in zip(
                        line, [0.058, 0.073, 0.066, 0.051, 0.009], strict=True
                    )
                ],
                lambda j, u, p: blend(coral, peach, 0.15 + 0.37 * cos(u) + 0.04 * j),
                9,
                3,
            )
            cord(
                seat,
                gold,
                [
                    (x + s * offset, y, z)
                    for (x, y, z), offset in zip(
                        line, [0.042, 0.071, 0.064, 0.049, 0.009], strict=True
                    )
                ],
                0.009,
                1,
            )
            seat.oval(
                foam,
                (s * 0.413, 0.953 - a * 0.35, z - 0.102),
                0.027,
                0.037,
                0.027,
                8,
                1,
            )
        cord(
            neck,
            coral,
            [
                (s * 0.129, 1.404, 0.643),
                (s * 0.273, 1.326, 0.644),
                (s * 0.382, 1.136, 0.748),
                (s * 0.326, 0.976, 0.842),
                (s * 0.208, 0.873, 0.925),
                (0, 0.853, 0.999),
            ],
            0.042,
            3,
        )
        neck.oval(gold, (s * 0.393, 1.137, 0.749), 0.035, 0.082, 0.071, 9, 1)
        light(neck, (s * 0.428, 1.137, 0.749), 0.034)
        cord(
            neck,
            gold,
            [
                (s * 0.409, 1.146, 0.749),
                (s * 0.376, 1.304, 0.628),
                (s * 0.321, 1.418, 0.568),
                (s * 0.234, 1.665, 0.48),
                (s * 0.196, 1.768, 0.409),
                (s * 0.191, 1.834, 0.314),
            ],
            0.013,
            1,
        )
        for k in range(1 if s < 0 else 0, 4):
            x = 0.071 * k
            seat.sweep(
                [
                    ((s * x, y, z), r, r)
                    for y, z, r in [
                        (1.312, -0.361, 0.05),
                        (1.425, -0.421, 0.052),
                        (1.499 - 0.027 * k, -0.443, 0.035),
                        (1.523 - 0.027 * k, -0.44, 0.011),
                    ]
                ],
                peach,
                8,
                3,
            )
    light(neck, (0, 0.847, 1.039), 0.042)


def nightfin():
    palette[0].name = "Abyssal velvet"
    palette[1].name = "Brushed shell"
    palette[2].name = "Sea lantern"
    palette[3].name = "Strawberry coral"
    fire = palette[2].node_tree.nodes["Principled BSDF"]
    fire.inputs["Base Color"].default_value = (0.006, 0.64, 0.89, 1.0)
    fire.inputs["Emission Color"].default_value = (0.01, 0.86, 0.73, 1.0)
    fire.inputs["Emission Strength"].default_value = 1.51
    body = torso()
    neck = head(body)
    for s, label in sides:
        limb(body, s, label, True)
        limb(body, s, label, False)
    saddle(body, neck)
    emit("mount_nightfin")


if __name__ == "__main__":
    nightfin()

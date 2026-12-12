"""Nine ways to cut, fold and fasten a shoulder cloth in Traveler space."""

from math import cos, sin, tau

from forge_heroes import Part, brass


def shoulder_cloth(name, ink, edge, drop):
    o = Part(name + "Wrap", (0, 0, 0))

    def cut(p, a, j):
        x, y, z = p
        front = max(cos(a), 0)
        fall = 1 - j / 8
        # The low edge falls between the arms. Keep its sides tall enough
        # to bridge the moving sleeve seam even with a raised hand.
        bias = {
            "hero": 0.051 * sin(a + 0.4),
            "brin": 0.026 * sin(a) - 0.017 * cos(4 * a),
            "rook": 0.055 * abs(sin(a * 3)),
            "mira": 0.038 * sin(3 * a) - 0.026 * cos(5 * a),
            "vara": 0.058 * sin(a - 0.53),
            "fenn": -0.021 * cos(8 * a),
            "kest": 0.036 * sin(a) + 0.026 * sin(a * 4),
            "sol": -0.041 * abs(cos(3 * a)),
            "oren": 0.048 * sin(a * 5),
        }[name]
        rad = 1 + 0.022 * sin(10 * a + j * 0.12) + 0.014 * cos(7 * a - 0.35 * j)
        return (
            x * rad,
            y
            - fall * (front**4 * drop * 0.23 + bias)
            + 0.008 * sin(6 * a + j * 0.2)
            - 0.014 * sin(2 * a + j * 0.31),
            z * rad,
        )

    # Woven selvage and two folds over the shoulder. One continuous surface
    # keeps the neckline closed during the independent head turn.
    o.loft(
        [edge, ink, edge, ink, ink, edge, ink, ink],
        [
            (0, 1.409, 0, 0.303, 0.218),
            (0, 1.417, 0, 0.302, 0.217),
            (0, 1.428, 0, 0.300, 0.217),
            (0, 1.434, 0, 0.297, 0.216),
            (0, 1.486, 0, 0.280, 0.195),
            (0, 1.501, 0, 0.225, 0.166),
            (0, 1.507, 0, 0.233, 0.171),
            (0, 1.545, 0, 0.145, 0.13),
            (0, 1.571, 0, 0.113, 0.105),
        ],
        32,
        cut,
    )
    if name == "hero":
        # Knotted river braid, doubled back and caught in a brass ring.
        for i in range(3):
            pts = []
            for j in range(19):
                a = tau * i / 3 + j * 0.97
                t = j / 18
                pts.append(
                    (
                        0.159 - 0.318 * t + 0.008 * cos(a),
                        1.421 - 0.095 * sin(t * tau * 0.5) + 0.008 * sin(a),
                        0.198 + 0.043 * sin(t * tau * 0.5) + 0.008 * cos(a),
                    )
                )
            o.thread([edge, ink, brass][i], pts, 0.006, 5)
        for i in range(4):
            x = -0.159 + (i - 1.5) * 0.009
            o.thread(
                edge if i % 2 else ink,
                [
                    (x, 1.42, 0.199),
                    (x - 0.007, 1.34, 0.206),
                    (x - 0.03, 1.26 + 0.012 * sin(i), 0.194),
                ],
                [0.004, 0.006, 0.002],
                5,
            )
    elif name in ("mira", "fenn", "kest", "oren", "vara"):
        # Each shape includes a folded midrib. Split bird vanes, paired
        # leaves, glacial drops and an arced fluted shell use different cuts.
        for i in range(7):
            t = i / 6
            x = (t - 0.5) * 0.307
            z = 0.237 - 0.031 * ((t - 0.5) * 2) ** 2
            length = drop * (0.27 + 0.21 * sin(t * tau * 0.5))
            y = 1.435 + 0.023 * abs(t - 0.5)
            tilt = x * 0.13
            if name == "kest":
                x *= 0.84
                tilt = 0.108
                length += 0.088 * (1 - t)
            elif name == "mira":
                tilt = 0.041 * sin(2 * i)
                length *= 0.87 if i % 2 else 1.2
            elif name == "fenn":
                tilt = -0.72 * x
                y += 0.025 * sin(t * tau * 0.5)
                length += 0.04 * sin(t * tau * 0.5)
            elif name == "vara":
                length *= 0.61 if i % 2 else 1.0
            else:
                tilt = x * 0.57
                length += 0.07 * (i % 2)
            start = (x, y, 0.87 * z)
            tip = (x + tilt, y - length, z + 0.012)
            rim = []
            for j in range(5):
                f = j / 4
                w = {
                    "fenn": 0.039 * (1 - f),
                    "vara": 0.019 * (1 - f),
                    "kest": 0.023,
                    "mira": 0.033,
                    "oren": 0.041,
                }[name]
                w *= 0.55 + 0.45 * sin(f * tau * 0.5)
                if j == 4:
                    w = 0
                p = x + tilt * f
                h = y - f * length
                d = z + 0.012 * f
                row = [(p - w, h, d - 0.012), (p, h, d + 0.004), (p + w, h, d - 0.012)]
                if j:
                    tint = ink if i % 2 else edge
                    for k in range(2):
                        pts = [rim[k], rim[k + 1], row[k + 1]]
                        if j < 4:
                            pts.append(row[k])
                        o.face(tint, *pts)
                rim = row
            o.thread(
                brass if name == "vara" else edge,
                [
                    start,
                    (x, y, z + 0.006),
                    (x + 0.5 * tilt, y - 0.5 * length, z + 0.011),
                    tip,
                ],
                [0.003, 0.004, 0.003, 0.001],
                4,
            )
    elif name == "brin":
        # A mason's articulated chain of folded lozenges.
        for i in range(9):
            t = (i - 4) / 4
            x = t * 0.155
            y = 1.32 + 0.10 * t * t
            z = 0.236 - 0.032 * t * t
            o.thread(
                brass,
                [
                    (x - 0.024, y, z),
                    (x, y + 0.028, z + 0.006),
                    (x + 0.024, y, z),
                    (x, y - 0.028, z - 0.006),
                    (x - 0.024, y, z),
                ],
                0.006,
                5,
            )
    elif name == "rook":
        # Cooling obsidian scales, hot along the lower fissure.
        for j in range(3):
            for i in range(5 - j):
                t = i - 2 + j * 0.5
                x = t * 0.055
                y = 1.43 - 0.042 * j + 0.01 * abs(t)
                z = 0.228 - 0.007 * t * t + 0.006 * j
                o.loft(
                    [edge, "302c3d", ink],
                    [
                        (x, y - 0.074, z, 0.005, 0.004),
                        (x, y - 0.057, z, 0.026, 0.011),
                        (x, y - 0.016, z, 0.033, 0.012),
                        (x, y, z - 0.018, 0.032, 0.007),
                    ],
                    6,
                )
    else:
        # The cloister mantles carry curved ceremonial ivory.
        for i in range(9):
            t = (i - 4) / 4
            x = t * 0.156
            y = 1.432 + 0.021 * t * t
            z = 0.225 - 0.029 * t * t
            o.thread(
                "e8c998",
                [
                    (x, y, z - 0.03),
                    (x, y - 0.036, z),
                    (x * 1.09, y - 0.08, z + 0.025),
                    (x * 1.13, y - 0.16 + 0.07 * abs(t), z + 0.01),
                ],
                [0.014, 0.019, 0.014, 0.001],
                7,
            )
    for sign in [-1, 1]:
        x = sign * 0.159
        o.ball(brass, x, 1.428, 0.192, 0.024, 0.026, 0.017, 8)
        o.ball(edge, x, 1.428, 0.206, 0.015, 0.015, 0.008, 7)

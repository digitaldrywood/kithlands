"""Extra wear for residents. Geometry follows the local civic hand and brow."""

from math import cos, sin, tau

from forge_heroes import Part, brass, gold, hide, russet

linen = "dfc89f"
sedge = "bd8e55"
dark = "3c2b26"


def pannier():
    # Reed basket under one forearm. Stagger the over and under on odd courses.
    p = Part("ProduceWork", (0, 0, 0))
    p.loft(
        "9b6239",
        [
            (0, y, 0, s, s * 0.74)
            for y, s in [(-0.088, 0.115), (0.05, 0.184), (0.052, 0.169), (-0.058, 0.11)]
        ],
        20,
    )
    for j in range(5):
        u = j / 5
        p.trim(
            sedge if j % 2 else "d7ab6b",
            0,
            -0.073 + u * 0.132,
            0,
            0.124 + u * 0.068,
            0.093 + u * 0.049,
            0.008,
            20,
        )
    for j in range(12):
        a = tau * j / 12
        p.thread(
            sedge,
            [
                (cos(a) * r, y, sin(a) * r * 0.74)
                for y, r in [(-0.08, 0.115), (0.021, 0.176), (0.057, 0.181)]
            ],
            0.007,
            4,
        )
    p.trim(russet, 0, 0.053, 0, 0.183, 0.135, 0.014, 20)
    for side in [-1, 1]:
        p.thread(
            hide,
            [
                (side * 0.144, 0.052, -0.079),
                (side * 0.19, 0.101, 0),
                (side * 0.144, 0.052, 0.079),
            ],
            0.012,
            5,
        )
    for i in range(7):
        a = tau * i / 6
        x, z = (cos(a) * 0.106, sin(a) * 0.076) if i < 6 else (0, 0)
        y = 0.046 + 0.016 * cos(3 * a) if i < 6 else 0.103
        p.ball(["a12f24", "db8c27", "839142"][i % 3], x, y, z, 0.053, 0.051, 0.051, 8)
        p.thread(dark, [(x, y + 0.041, z), (x + 0.015, y + 0.074, z)], 0.004, 4)
        p.face(
            "508242",
            (x, y + 0.057, z),
            (x - 0.035, y + 0.083, z - 0.009),
            (x - 0.064, y + 0.067, z),
            (x - 0.03, y + 0.061, z + 0.012),
        )


def millinery():
    # Plaited reed shade. A lower rear edge covers the nape.
    o = Part("ReedHat", (0, 0, 0))
    o.loft(
        [dark, "dcb775", sedge, "c59c64", "d8b476", "ddc18d", hide],
        [
            (0, y, z, r, r * 1.04)
            for y, r, z in [
                (0.067, 0.131, 0),
                (0.021, 0.29, -0.025),
                (0.031, 0.294, -0.025),
                (0.076, 0.186, -0.012),
                (0.105, 0.151, -0.017),
                (0.159, 0.124, -0.024),
                (0.204, 0.059, -0.033),
                (0.21, 0.022, -0.033),
            ]
        ],
        26,
        lambda p, a, j: (
            p[0],
            p[1] + (0.04 * cos(a) + 0.012 * sin(a * 4) if j in (1, 2) else 0),
            p[2],
        ),
    )
    for j in range(4):
        o.trim(
            hide if j == 0 else "975637",
            0,
            0.082 + 0.007 * j,
            -0.013,
            0.178 - j * 0.007,
            0.184 - j * 0.007,
            0.006,
            18,
        )
    for i in range(4):
        o.thread(
            "6f6932" if i % 2 else "7c8c54",
            [
                (0.127, 0.098, 0.105),
                (0.148 + 0.012 * i, 0.147, 0.074),
                (0.155 + 0.024 * i, 0.207 - i * 0.023, 0.037),
            ],
            [0.008, 0.017, 0.001],
            5,
        )
    o.jewel(0.14, 0.115, 0.098, 0.019, brass)

    o = Part("DrapedHat", (0, 0, 0))
    # Pleated linen with a knotted tail behind the ear.
    o.loft(
        ["49312c", "765040", "cebea0", "e8d9c3", "d7c9b2", "b5a184"],
        [
            (x, y, z, w, d)
            for x, y, z, w, d in [
                (0, 0.021, -0.008, 0.139, 0.15),
                (0, 0.042, -0.007, 0.156, 0.161),
                (0, 0.073, -0.018, 0.156, 0.164),
                (0.012, 0.118, -0.032, 0.182, 0.171),
                (0.025, 0.161, -0.058, 0.184, 0.143),
                (0.034, 0.209, -0.054, 0.123, 0.094),
                (0.056, 0.224, -0.079, 0.036, 0.043),
            ]
        ],
        24,
        lambda p, a, j: (
            p[0] * (1.0 + 0.053 * sin(12 * a)),
            p[1] + 0.023 * cos(a),
            p[2] * (1.0 + 0.042 * cos(a * 9)),
        ),
    )
    for s in [-1, 1]:
        o.thread(
            "c6b79a",
            [
                (s * 0.117, 0.112, -0.098),
                (s * 0.121, -0.008, -0.151),
                (s * 0.112, -0.101, -0.155),
                (s * 0.122, -0.16, -0.179),
            ],
            [0.051, 0.054, 0.044, 0.016],
            7,
        )
        o.ball(brass, s * 0.129, 0.02, 0.086, 0.013, 0.014, 0.011, 6)


def tablet():
    # Instead of a rectangular block, stitched folios with a rolled spine,
    # laid paper, leather flyleaf corners, brass clasps and wax tally.
    o = Part("TraderWork", (0, 0, 0))
    for i in range(7):
        z = 0.006 * cos(i * 0.8)
        y = i * 0.014 - 0.037
        o.loft(
            linen if i % 2 else "ad8757",
            [(0, y, z, 0.166, 0.098), (0, y + 0.013, z, 0.166, 0.098)],
            14,
            lambda p, a, j: (
                0.161 * (1 if sin(a) > 0 else -1) * abs(sin(a)) ** 0.42,
                p[1] + 0.021 * abs(cos(a)) ** 3,
                p[2],
            ),
        )
    o.thread("6f3130", [(-0.149, 0.018, -0.098), (0.147, 0.018, -0.098)], 0.052, 10)
    for s in [-1, 1]:
        y = 0.018 + s * 0.066
        for i in range(6):
            u = i / 6
            x0, x1 = -0.168 + 0.336 * u, -0.168 + 0.336 * (u + 1 / 6)

            def edge(x, z, y=y):
                return (x, y + 0.018 * cos(x * 12), z)

            o.face(
                "742b2a",
                edge(x0, -0.113),
                edge(x0, 0.109),
                edge(x1, 0.109),
                edge(x1, -0.113),
            )
        for x in [-0.137, 0.137]:
            o.face(
                brass,
                (x, y + s * 0.008, 0.066),
                (x * 0.6, y + s * 0.016, 0.106),
                (x * 1.21, y, 0.106),
            )
    for x in [-0.113, -0.08, 0.085, 0.117]:
        o.thread(
            hide,
            [
                (x, 0.069, -0.087),
                (x, 0.065, -0.135),
                (x, 0.017, -0.156),
                (x, -0.02, -0.142),
                (x, -0.035, -0.106),
            ],
            0.006,
            5,
        )
    for x in [-0.069, 0.065]:
        o.thread(
            russet,
            [
                (x, 0.093, -0.11),
                (x, 0.103, 0.096),
                (x, 0.08, 0.113),
                (x, -0.012, 0.116),
                (x, -0.037, 0.097),
            ],
            0.012,
            6,
        )
        o.ball(gold, x, 0.075, 0.114, 0.015, 0.014, 0.007, 7)
    o.ball(brass, 0, 0.108, 0.026, 0.04, 0.008, 0.038, 10)
    o.ball("a52b1e", 0, 0.118, 0.026, 0.032, 0.007, 0.029, 10)
    o.thread(
        "8d2735",
        [(0.135, 0.012, 0.079), (0.136, -0.006, 0.132), (0.136, -0.081, 0.154)],
        [0.013, 0.011, 0.006],
        4,
    )


def overdress():
    # Open tabard worn over an older jacket, with a slit and a contrasting lining.
    o = Part("TownCoat", (0, 0, 0))
    for side in [-1, 1]:
        last = []
        for j, (height, r, d) in enumerate(
            [
                (0.487, 0.323, 0.26),
                (0.519, 0.322, 0.259),
                (0.557, 0.319, 0.255),
                (0.79, 0.303, 0.224),
                (0.914, 0.256, 0.202),
                (1.009, 0.223, 0.188),
            ]
        ):
            row = []
            for i in range(11):
                a = 0.33 + i * 0.251
                gather = 0.011 * cos(a * 12 + 0.3 * j)
                row.append(
                    (
                        side * sin(a) * (r + gather),
                        height
                        + 0.015 * sin(a * 4)
                        + (0.126 if i == 0 and j <= 2 else 0.0),
                        cos(a) * (d + gather),
                    )
                )
                if j and i:
                    color = (
                        "bd8243"
                        if i == 1 or j == 2
                        else "4a343b"
                        if j == 1
                        else "372f3f"
                    )
                    o.face(color, last[i - 1], row[i - 1], row[i], last[i])
            last = row
        o.thread(
            hide,
            [
                (side * 0.113, 1.477, 0.065),
                (side * 0.157, 1.301, 0.158),
                (side * 0.146, 1.094, 0.169),
            ],
            0.022,
            7,
        )
        o.ball(brass, side * 0.152, 1.282, 0.177, 0.018, 0.018, 0.008, 7)


def additional_pieces():
    millinery()
    pannier()
    overdress()

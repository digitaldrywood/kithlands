"""Slot-aware tailoring for starter coats, in the same rig space as wardrobe.py."""

from math import cos, pi, sin, tau

from forge_heroes import brass, hide, russet, shade, silver, steel


def stole(o):
    # Soft wool wraps, high behind the neck and open below the chin.
    for j, color in enumerate(["244845", "426761", "285855"]):
        o.trim(
            color,
            0,
            1.538 + 0.023 * j,
            0,
            0.153 - 0.014 * j,
            0.143 - 0.007 * j,
            0.024,
            28,
            0.065 - 0.012 * j,
        )
    # An embroidered, scalloped edge bunched beneath the clasp.
    for side in (-1, 1):
        for j in range(3):
            y = 1.359 - j * 0.037
            line = []
            for i in range(11):
                t = i / 10
                x = side * (t * 0.163)
                line.append((x, y + 0.122 * t * t, 0.195 - 0.061 * t * t))
            o.thread("426761" if j % 2 else "285855", line, 0.019, 6)
            o.thread(
                "c9aa72", [(x, h - 0.012, z + 0.015) for x, h, z in line], 0.004, 4
            )


def cinch(o):
    # Tapered, hand-stitched hip panels with a raised rolled edge. Each
    # swinging panel overlaps its neighbour but leaves the front split free.
    for side in (-1, 1):
        for j in range(3):
            rows = []
            for t in (0, 0.16, 0.7, 1.0):
                line = []
                for u in (-1, -0.7, 0, 0.7, 1):
                    angle = side * (0.55 + 0.47 * j + u * 0.263 + 0.064 * t)
                    y = 0.995 - t * (0.226 + 0.043 * (1 - u * u) + j * 0.025)
                    swell = (1 - u * u) * 0.012
                    x = (0.22 + 0.059 * t + swell) * sin(angle)
                    z = (0.166 + 0.046 * t + swell) * cos(angle)
                    line.append((x, y, z))
                rows.append(line)
            for a, b in zip(rows, rows[1:]):
                for k in range(4):
                    o.face(hide if j % 2 else "40201b", a[k], b[k], b[k + 1], a[k + 1])
            edge = [r[0] for r in rows] + rows[-1][1:] + [r[-1] for r in rows[-2::-1]]
            o.thread(russet, edge, 0.006, 5)
            x, y, z = rows[2][2]
            o.ball(brass, x, y, z, 0.012, 0.012, 0.011, 6)


def stand(o):
    # Stand-up back collar cut away below the jaw.
    o.loft(
        [hide, "40201b", russet, hide],
        [
            (0, h, 0, w, d)
            for h, w, d in [
                (1.538, 0.157, 0.124),
                (1.597, 0.139, 0.127),
                (1.609, 0.144, 0.129),
                (1.615, 0.138, 0.124),
                (1.546, 0.104, 0.094),
            ]
        ],
        24,
        lambda p, a, j: (p[0], p[1] - 0.083 * max(0, cos(a)) ** 3, p[2]),
    )


def cases(o):
    # Worn cases strapped into the opposite side from the large map pouch.
    for x, z in [(-0.099, 0.173), (-0.161, 0.131)]:
        o.loft(
            [hide, russet, "40201b", hide, russet],
            [
                (x, h, z, w, w * 0.92)
                for h, w in [
                    (0.865, 0.025),
                    (0.88, 0.04),
                    (0.981, 0.038),
                    (0.988, 0.045),
                    (1.022, 0.044),
                    (1.031, 0.035),
                ]
            ],
            10,
        )
        o.thread("40201b", [(x, 1.022, z + 0.037), (x, 0.946, z + 0.039)], 0.012)
        o.ball(brass, x, 0.953, z + 0.05, 0.009, 0.009, 0.006, 6)


def links(o):
    # Thread real overlapping rings across the mail bib. Alternate their
    # planes, so a moving key light picks up neighbouring rings in turn.
    for j in range(-7, 8):
        x = j * 0.019
        y = 1.284 + 3.34 * x * x
        z = 0.195 - 1.28 * x * x
        tilt = 0.81 if j % 2 else -0.81
        ring = []
        for k in range(11):
            a = k * tau / 10
            ring.append(
                (
                    x + 0.023 * cos(a) * cos(tilt),
                    y + 0.025 * sin(a) + x * cos(a) * 0.071,
                    z + 0.02 * cos(a) * sin(tilt),
                )
            )
        o.thread(silver if j % 2 else steel, ring, 0.0048, 4)
    for side in (-1, 1):
        o.ball(brass, side * 0.135, 1.346, 0.177, 0.018, 0.017, 0.012, 8)


def bevor(o):
    # Rolled collar flares out from the neck. Reinforced plates below the
    # throat bridge the gap between the tassets and the domed breastplate.
    o.loft(
        [shade, steel, silver, brass, shade, "40201b"],
        [
            (0, h, 0, w, d)
            for h, w, d in [
                (1.515, 0.179, 0.151),
                (1.541, 0.161, 0.142),
                (1.604, 0.139, 0.126),
                (1.614, 0.147, 0.136),
                (1.621, 0.145, 0.131),
                (1.621, 0.132, 0.119),
                (1.567, 0.107, 0.098),
            ]
        ],
        28,
        lambda p, a, j: (p[0], p[1] - 0.042 * max(0, cos(a)) ** 4, p[2]),
    )
    for side in (-1, 1):
        o.ball(brass, 0.092 * side, 1.556, 0.111, 0.011, 0.011, 0.01, 6)
    for n in range(3):
        sections = []
        for v in [0, 0.11, 0.32, 1]:
            row = []
            for j in range(-12, 13):
                a = j * pi / 22
                y = 1.059 + n * 0.052 + v * 0.074 + 0.062 * abs(sin(a))
                reach = 0.011 * (1 - v)
                x = (0.214 + 0.016 * n + reach) * sin(a)
                z = (0.184 + 0.016 * n + reach + 0.012 * cos(a) ** 8) * cos(a)
                row.append((x, y, z))
            sections.append(row)
        for c, a, b in zip([silver, shade, steel], sections, sections[1:]):
            for j in range(24):
                o.face(c, a[j], a[j + 1], b[j + 1], b[j])
        for j in (4, 20):
            o.ball(brass, *sections[2][j], 0.011, 0.011, 0.011, 6)

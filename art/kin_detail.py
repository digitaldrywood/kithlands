"""Small lineage-specific details for forge_kin.py in rest space, +Z forward.

All finish variation lives on existing surfaces. Restrict work to the head,
outside the expression mesh, so equipment and existing poses keep their fit.
"""

from math import sin, cos, pi, tau
from mathutils import Vector as V

gold = "efbb66"
silver = "adc5d7"


def features(h, point):
    k = h.k
    y = k.head
    for s in [-1, 1]:
        if k.elf:
            snow = k.name == "vara"
            # The twisted brass and silver wire climbs the helix above the plait.
            for i in range(3):
                x = 0.129 + 0.007 * i
                v = 0.119 + 0.01 * i
                if snow:
                    x -= 0.13 * (x - 0.101)
                    v += 0.28 * (x - 0.101)
                z = 0.007 - 0.005 * i - (0.008 if snow else 0)
                h.thread(
                    silver if snow else gold,
                    [
                        (s * (x - 0.006), y + v - 0.005, z - 0.01),
                        (s * x, y + v, z + 0.001),
                        (s * (x + 0.007), y + v + 0.003, z - 0.008),
                        (s * (x + 0.01), y + v + 0.004, z - 0.021),
                    ],
                    [0.0008, 0.0018, 0.0018, 0.0008],
                    5,
                )
            # A broken contour of soft flyaways between the temple and the braid.
            h.strands = {k.hair, k.strand}
            for j in range(5):
                delta = 0.0032 * j
                h.thread(
                    k.strand if j == 1 else k.hair,
                    [
                        (s * (0.049 + delta), y + 0.216, 0.064),
                        (s * (0.066 + delta), y + 0.172, 0.084 - delta),
                        (s * (0.072 + delta), y + 0.123, 0.069 - delta * 0.54),
                        (
                            s * (0.062 + delta),
                            y + 0.071 + 0.006 * sin(j),
                            0.073 + 0.006 * cos(2 * j),
                        ),
                        (
                            s * (0.071 + delta),
                            y + 0.032 + 0.014 * sin(3 * j + s),
                            0.076,
                        ),
                    ],
                    [0.001, 0.0039, 0.0022, 0.001, 0.00008],
                    5,
                )
            h.strands = set()
            if snow:
                # A frosted branch follows each cheek plane. Thin lateral twigs
                # leave clear space around the outer edge of the blinking eye.
                for i in range(5):
                    u = 0.04 + 0.0056 * i
                    h.thread(
                        "9dccd8",
                        [
                            point(s * u, 0.091 - 0.002 * i, 0.0012),
                            point(s * (u + 0.005), 0.089 - 0.002 * i, 0.0021),
                            point(s * (u + 0.009), 0.091 - 0.002 * i, 0.0013),
                        ],
                        [0.00017, 0.00081, 0.00011],
                        4,
                    )
            else:
                for j in range(5):
                    h.ball(
                        "a56345",
                        *point(
                            s * (0.009 + 0.003 * j),
                            0.093 + 0.004 * cos(j * 4 + s),
                            0.00067,
                        ),
                        0.00081,
                        0.0007,
                        0.00044,
                        5
                    )
        if k.name == "brin":
            # Small folds radiate out beyond the eyelids. Preserve the brow's
            # motion by stopping before the dynamic patch.
            for i in range(3):
                u = 0.047 + i * 0.0008
                v = 0.122 - 0.003 * i
                h.thread(
                    "914231",
                    [
                        point(
                            s * (u + t * 0.023),
                            v + t * (0.007 - 0.005 * i) - 0.002 * sin(pi * t),
                            0.00065,
                        )
                        for t in (0, 0.22, 0.56, 0.79, 1)
                    ],
                    [0.00007, 0.00044, 0.00063, 0.00024, 0.00006],
                    4,
                )
            h.thread(
                "86352a",
                [
                    point(s * 0.014, 0.084, 0.001),
                    point(s * 0.02, 0.085, 0.0018),
                    point(s * 0.022, 0.091, 0.0012),
                ],
                [0.0008, 0.001, 0.00016],
                4,
            )
        if k.name == "sol":
            # Groove where ivory pushes through the lower lip; a chipped darker
            # base leads into the brighter tips.
            h.ball("4d3749", s * 0.037, y + 0.043, 0.138, 0.018, 0.015, 0.013, 9)
            h.ball("807080", s * 0.024, y + 0.095, 0.142, 0.011, 0.008, 0.007, 9)
            h.thread(
                "361f32",
                [
                    (s * 0.013, y + 0.089, 0.141),
                    (s * 0.022, y + 0.091, 0.148),
                    (s * 0.03, y + 0.095, 0.142),
                ],
                [0.0007, 0.0027, 0.0006],
                6,
            )
            h.strands = {k.hair, k.strand}
            for i in range(6):
                x = 0.028 + 0.005 * i
                h.thread(
                    k.strand if i % 3 == 0 else k.hair,
                    [
                        point(s * x, 0.033, 0.002),
                        (s * (x + 0.008), y + 0.016, 0.128),
                        (s * (x + 0.014), y - 0.012, 0.125),
                        (s * (x + 0.005), y - 0.029 + 0.015 * cos(i), 0.119),
                    ],
                    [0.0007, 0.004, 0.003, 0.0001],
                    5,
                )
            h.strands = set()


def whiskers(h):
    """Swept silver hairs and curled ends over the copper plaits."""
    y = h.k.head
    for s in (-1, 1):
        for i in range(15):
            t = i / 14
            offset = 0.004 * sin(t * 23 + s)
            points = [
                (s * (0.008 + 0.006 * t), y + 0.068, 0.133),
                (s * 0.032, y + 0.077 - t * 0.018, 0.15 + offset),
                (s * 0.066, y + 0.061 - t * 0.032, 0.143 + offset),
                (s * 0.083, y + 0.031 - t * 0.04, 0.142 + offset),
                (s * (0.099 - 0.012 * t), y + 0.011 - t * 0.038, 0.133 + offset),
                (s * 0.104, y + 0.024 - t * 0.031, 0.116),
            ]
            h.thread(
                ["c47343", "90371e", "d29457", h.k.strand, h.k.hair][i % 5],
                points,
                [0.00016, 0.0017, 0.0022, 0.0018, 0.0011, 0.00006],
                5,
                whisker=True,
            )
    # An uneven curl slips out from under the left side of the wave.
    for i in range(8):
        t = i / 7
        lift = 0.007 * sin(i * 4.1)
        h.sweep(
            h.k.strand if i in (1, 4) else h.k.hair,
            [
                (-0.008 + 0.044 * t, y + 0.268, 0.083),
                (-0.013 + 0.045 * t, y + 0.233 + lift, 0.114),
                (-0.035 + 0.036 * t, y + 0.208 + lift, 0.127),
                (-0.052 + 0.031 * t, y + 0.186 + lift, 0.122),
                (-0.045 + 0.035 * t, y + 0.164 + 0.022 * t + lift, 0.117),
            ],
            [0.002, 0.0065, 0.006, 0.0042, 0.0002],
            5,
            2,
        )


def horn(h, s):
    """Model growth lines directly on the horn to avoid detached rings."""
    y = h.k.head
    start = len(h.vertices)
    axis = [V((s * 0.079, y + 0.202, -0.003)), V((s * 0.132, y + 0.211, 0.008))]
    widths = [0.043, 0.038]
    for i in range(29):
        t = i / 28
        axis.append(
            V(
                (
                    s * (0.145 + 0.055 * sin(1.49 * t)),
                    y + 0.215 + 0.023 * t + 0.078 * t * t,
                    0.014 + 0.012 * sin(t * pi) - 0.019 * t * t,
                )
            )
        )
        base = 0.034 * (1 - t) ** 0.82 + 0.00078
        widths.append(base * (1 + 0.064 * sin(14 * pi * t)))
    h.thread("332131", axis, widths, 11)
    for i in range(start, len(h.vertices)):
        x, _, z = h.vertices[i] + h.pivot
        p = max(0.0, (z - y - 0.197) / 0.118)
        grain = 1 + 0.18 * sin(549 * x + z * 124)
        r, g, b, a = h.colors[i]
        h.colors[i] = (
            r * grain * (1 + 1.75 * p),
            g * grain * (1 + 2.18 * p),
            b * grain * (1 + 0.74 * p),
            a,
        )


def frost(h, base, s, i):
    """Cut the silver circlet into six-sided crystals that frame the temples."""
    length = (0.077, 0.042, 0.057, 0.03, 0.021)[i]
    a = base + V((0, -0.005, 0.001))
    b = a + V((s * (0.013 + i * 0.008), length, -0.024))
    facet = a.lerp(b, 0.31)
    left = facet + V((-s * 0.009, 0, 0.005))
    right = facet + V((s * 0.009, 0, 0.005))
    edge = facet + V((0, 0.006, 0.012))
    for j, tri in enumerate(
        [(left, a, edge), (a, right, edge), (b, left, edge), (right, b, edge)]
    ):
        h.face([h.k.main, silver, h.k.trim, "8fbcd5"][j], *tri)
    h.thread(silver, [a, edge, b], [0.0018, 0.0014, 0.00031], 5)


def moon(h):
    y = h.k.head
    center = V((0, y + 0.186, 0.118))
    for side in [-1, 1]:
        pts = [
            center + V((side * 0.025 * sin(t), -0.026 * cos(t), -0.005 * t))
            for t in [i * 0.245 for i in range(12)]
        ]
        h.thread(
            silver, pts, [0.0048 * (1 - i / 11) ** 0.61 + 0.00021 for i in range(12)], 7
        )
    h.jewel(0, y + 0.175, 0.12, 0.011, h.k.gem)
    h.thread(silver, [(0, y + 0.174, 0.12), (0, y + 0.15, 0.114)], 0.001)
    h.ball(h.k.gem, 0, y + 0.151, 0.114, 0.0028, 0.0048, 0.003, 7)


def cere(h, s):
    """Cut the nostril into a waxy cere, outline the tomium and layer throat down."""
    k = h.k
    y = k.head
    # Rolled, leathery nostril with an asymmetric angled opening.
    p = V((s * 0.028, y + 0.094, 0.166))
    side = V((s * 0.006, 0.001, -0.005))
    rim = []
    for i in range(13):
        theta = i * tau / 12
        rim.append(p + side * cos(theta) + V((0, 0.0034, -0.002)) * sin(theta))
    h.thread("d19845", rim, 0.0013, 4)
    h.ball("261925", *p, 0.0044, 0.0025, 0.0039, 7)
    h.sweep(
        "4d2e2b",
        [
            (s * 0.043, y + 0.082, 0.108),
            (s * 0.041, y + 0.074, 0.126),
            (s * 0.035, y + 0.064, 0.151),
            (s * 0.025, y + 0.057, 0.165),
            (s * 0.01, y + 0.049, 0.17),
        ],
        [0.0007, 0.0025, 0.0021, 0.0015, 0.00029],
        5,
        2,
    )
    for j in range(8):
        t = j / 7
        a = 0.24 + t * 1.23
        for row in range(2):
            w = (0.078 - row * 0.012) * sin(a)
            d = 0.111 * cos(a) + 0.006
            start = V((s * w, y + 0.056 - 0.034 * row, d))
            tip = start + V(
                (
                    s * (0.009 + 0.01 * t),
                    -0.05 - 0.016 * sin(a * 5 + j),
                    -0.018 * t + 0.009 * cos(a * 3),
                )
            )
            h.petal(
                start,
                tip,
                0.015,
                ["dfcca0", "b58557", "cba57e", "d2ae84"][(j + row) % 4],
                "866647" if j % 3 == 0 else None,
                V((s * sin(a), 0, cos(a))),
                0.014,
            )
    # Cream flecks at the cheek transition follow the line of the orbital fringe.
    for i in range(6):
        h.petal(
            (s * (0.052 + 0.005 * i), y + 0.117 - 0.001 * i, 0.112 - 0.0022 * i),
            (s * (0.064 + 0.007 * i), y + 0.086 - 0.005 * i, 0.099 - 0.004 * i),
            0.006,
            "dcc191",
            normal=V((s * 0.54, 0, 1)),
            curve=0.005,
        )


def heartwood(h, first):
    """Burl, lichen, tapered whisker roots and longitudinal grooves in living bark."""
    y = h.k.head
    for i in range(first, len(h.vertices)):
        x, back, z = h.vertices[i] + h.pivot
        r, g, b, a = h.colors[i]
        # Limit the grain to wood. Leave foliage, sap and the iris intact.
        if g >= r * 0.68 or (-back > 0.146 and abs(z - y - 0.151) < 0.024):
            continue
        t = z - y
        stripe = sin(
            x * 280 + back * 116 + 1.7 * sin(t * 28) + 0.3 * sin(x * 45 + t * 116)
        )
        grain = 0.83 + 0.23 * stripe + 0.1 * sin(x * 481 + t * 74)
        moss = 0.43 * max(0.0, sin(x * 73 + t * 52 + back * 81)) ** 2
        h.colors[i] = (r * grain, g * (grain + moss), b * (grain + 0.11), a)
    for s in (-1, 1):
        # Runnels follow the projecting cheek roots and turn toward the mouth.
        for i in range(7):
            t = i / 6
            x = 0.037 + 0.079 * t
            d = 0.161 - 0.067 * t * t
            h.thread(
                ["3d251e", "97502b", "4a2e23"][i % 3],
                [
                    (s * x, y + 0.12 - 0.01 * t, d - 0.012),
                    (s * (x + 0.009), y + 0.092, d),
                    (s * (x + 0.003), y + 0.059, d + 0.001),
                    (s * (x - 0.004), y + 0.012, d - 0.01),
                    (s * x * 0.89, y - 0.051 + 0.009 * sin(i), d + 0.017),
                ],
                [0.001, 0.0032, 0.0026, 0.0031, 0.0002],
                5,
            )
        for i in range(4):
            c = V((s * (0.082 + 0.011 * i), y + 0.14 + 0.009 * i, 0.146 - 0.013 * i))
            h.petal(
                c,
                c + V((s * 0.031, 0.021 + 0.013 * sin(i), 0.012)),
                0.011,
                ["536327", "a0a73c", "778a31", "aab843"][i],
                "cfa64a",
                curve=0.006,
            )
        # A cluster of forked roots joins the two long hanging cheek fronds.
        for i in range(5):
            x = 0.008 + i * 0.007
            h.sweep(
                "744020" if i % 2 else "a76537",
                [
                    (s * x, y + 0.044, 0.138),
                    (s * (x + 0.007), y + 0.008, 0.137),
                    (s * x * 0.76, y - 0.027, 0.153),
                    (s * (x * 0.54 + 0.007), y - 0.077 + 0.023 * sin(i * 4), 0.172),
                ],
                [0.006, 0.009, 0.007, 0.00046],
                6,
                2,
            )
        for i in range(4):
            root = V(
                (s * (0.073 + 0.012 * i), y + 0.226 + 0.013 * i, 0.115 - 0.012 * i)
            )
            h.petal(
                root,
                root + V((s * 0.035, 0.054 + 0.02 * cos(i), 0.013)),
                0.018,
                "778c3d" if i % 2 else "9f872e",
                "b3a454",
                curve=0.011,
            )

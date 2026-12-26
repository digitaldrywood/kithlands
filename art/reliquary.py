"""Copper Thief, Moss Jelly, Belfry Queen and Undertow Archivist.
Run Blender 4.2 -b --factory-startup --python-exit-code 1 -P art/reliquary.py.
Run after fauna.py and archivist.py. PREDATOR_DIR redirects just these four GLBs.
"""

import sys
from math import cos, pi, sin, sqrt, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import (
    Piece,
    V,
    X,
    Y,
    Z,
    blend,
    emit,
    eyes,
    ink,
    palette,
    pigment,
    rgb,
    rng,
    xyz,
)

copper = "cf753a"
brass = "e7a552"
gold = "ffd486"
shadow = "27192c"
umber = "482432"
sienna = "863f2c"
hide = "5f2e26"
pine = "153c3e"
sage = "82905b"
jade = "4a684c"
pearl = "fff2c1"
teal = "30c6b8"
cobalt = "303868"
lilac = "8652a0"
berry = "a63257"
tide = "126272"
violet = "492d66"
plum = "351e47"
gleam = "ffffff"


def finish(name, glow, rough=0.39, metal=0.31):
    palette[1] = pigment(name, rough)
    palette[1].node_tree.nodes["Principled BSDF"].inputs[
        "Metallic"
    ].default_value = metal
    palette[2] = pigment(name + " light", 0.25, True)
    shader = palette[2].node_tree.nodes["Principled BSDF"].inputs
    for field in ("Emission Color", "Base Color"):
        shader[field].default_value = (*rgb(glow), 1)
    shader["Emission Strength"].default_value = 1.68


def band(part, color, p, w, d, r, m=1, n=24, vertical=False):
    """Oval piping or narrow raised trim."""
    last = []
    for j in range(n + 1):
        a = tau * j / n
        row = []
        for k in range(5):
            b = tau * k / 5
            x = (w + r * cos(b)) * cos(a)
            z = (d + r * cos(b)) * sin(a)
            y = r * sin(b)
            pt = V(p) + V((x, z, -y) if vertical else (x, y, z))
            row.append(part.vert(pt, rgb(color) * (0.88 + 0.11 * sin(3 * a))))
        if last:
            for k in range(5):
                part.face(m, last[k], row[k], row[k - 1], last[k - 1])
        last = row


def profile(part, rows, n=16, m=0, fluting=0.0):
    """Lathe along the vertical axis with a painterly tint at each course."""

    def shade(j, a, p):
        return rgb(rows[j][4]) * (0.95 + 0.06 * cos(a * 3) + fluting * cos(a * 10))

    part.sweep([((0, y, z), w, d) for y, z, w, d, _ in rows], shade, n, m, Y)


def studs(part, center, width, depth, size, n, col=gold):
    for i in range(n):
        a = tau * (i + 0.5) / n
        p = V(center) + V((width * cos(a), 0, depth * sin(a)))
        part.line(col, p, p + V((cos(a), 0, sin(a))) * size, size, size * 0.65, 6, 1)


NECK = V((0, 0.903, 0.046))


def fit_cowl(part):
    # Author against one shared set of landmarks. Coordinates in vertices
    # are Blender XYZ, pivots are still in Godot's Y-up rest frame.
    part.vertices = [(x * 0.76, y * 0.81, z * 0.82) for x, y, z in part.vertices]
    offset = part.pivot - NECK
    part.pivot = NECK + V((offset.x * 0.76, offset.y * 0.82 + 0.035, offset.z * 0.81))


def throwing_glove(elbow):
    elbow.pose_name = "Release"

    def digit(closed, opened, width):
        start = len(elbow.vertices)
        for j, (center, target) in enumerate(zip(closed, opened)):
            radius = width * (1.0, 1.04, 0.94, 0.87, 0.54)[j]
            axes = []
            for path in (closed, opened):
                tangent = V(path[min(j + 1, 4)]) - V(path[max(j - 1, 0)])
                axes.append(tangent.cross(X).normalized())
            for k in range(8):
                angle = tau * k / 8
                radial = X * (radius * cos(angle))
                old = V(center) + radial + axes[0] * (radius * sin(angle))
                new = V(target) + radial + axes[1] * (radius * sin(angle))
                index = elbow.vert(old, hide if j in (0, 2) else sienna)
                elbow.pose_delta[index] = V(xyz(new - old))
                if j:
                    prior = index - 1 if k else index + 7
                    elbow.face(0, prior - 8, index - 8, index, prior)
        elbow.face(0, *reversed(range(start, start + 8)))
        elbow.face(0, *range(start + 32, start + 40))

    for i, length in enumerate((0.95, 1.0, 0.93, 0.79)):
        x = 0.36 + i * 0.042
        reach = (i - 1.5) * 0.022
        closed = [
            (x, 0.51, 0.29),
            (x, 0.495, 0.344),
            (x, 0.528, 0.397),
            (x, 0.576, 0.423),
            (x, 0.54 + 0.071 * length, 0.414),
        ]
        opened = [
            closed[0],
            (x, 0.493, 0.344),
            (x + reach * 0.36, 0.481, 0.344 + 0.059 * length),
            (x + reach * 0.75, 0.483, 0.344 + 0.109 * length),
            (x + reach, 0.497, 0.344 + 0.144 * length),
        ]
        digit(closed, opened, 0.022 * sqrt(length))
    digit(
        [(0.36, 0.546, 0.24), (0.337, 0.569, 0.27), (0.321, 0.605, 0.295),
         (0.323, 0.637, 0.327), (0.341, 0.65, 0.348)],
        [(0.36, 0.546, 0.24), (0.325, 0.561, 0.264), (0.292, 0.579, 0.288),
         (0.269, 0.588, 0.319), (0.259, 0.59, 0.347)],
        0.03,
    )


def thief():
    finish("Beaten copper", "ff7622", 0.36, 0.51)
    root = Piece("Beast", (0, 0.60, 0))
    profile(
        root,
        [
            (0.294, -0.022, 0.246, 0.204, shadow),
            (0.326, -0.015, 0.266, 0.208, hide),
            (0.423, -0.028, 0.247, 0.183, sienna),
            (0.535, -0.043, 0.204, 0.182, hide),
            (0.669, -0.035, 0.232, 0.185, sienna),
            (0.782, -0.017, 0.297, 0.201, hide),
            (0.845, 0.015, 0.28, 0.184, umber),
            (0.942, 0.063, 0.142, 0.139, pine),
        ],
        22,
        fluting=0.148,
    )
    band(root, copper, (0, 0.325, -0.015), 0.267, 0.211, 0.013)
    for i in range(12):
        a = tau * i / 12
        v = V((cos(a), 0, sin(a)))
        root.lock(
            (v.x * 0.213, 0.495, v.z * 0.174 - 0.018),
            v * 0.05 - Y * (0.186 + 0.025 * cos(3 * a)),
            v,
            0.062,
            sienna if i % 3 else hide,
        )
    profile(
        root,
        [
            (0.448, -0.036, 0.239, 0.206, ink),
            (0.46, -0.036, 0.242, 0.212, hide),
            (0.55, -0.036, 0.23, 0.211, "502b21"),
            (0.563, -0.036, 0.221, 0.197, ink),
        ],
    )
    band(root, copper, (0, 0.55, -0.036), 0.23, 0.211, 0.008)
    studs(root, (0, 0.486, -0.036), 0.242, 0.209, 0.014, 13)
    root.oval(copper, (0, 0.5, 0.187), 0.091, 0.071, 0.035, 12, 1)
    root.oval(ink, (0, 0.5, 0.21), 0.071, 0.051, 0.025, 12)
    root.line(gold, (-0.047, 0.50, 0.237), (0.048, 0.50, 0.237), 0.011, n=6, m=1)
    # Stolen rolls, coin pouch and broad cross-body strap.
    root.oval(hide, (0.005, 0.721, -0.24), 0.241, 0.257, 0.153, 16)
    root.oval(sienna, (0.004, 0.825, -0.306), 0.239, 0.109, 0.091)
    root.line(pine, (-0.286, 0.961, -0.256), (0.286, 0.961, -0.256), 0.093, n=16)
    for side in (-1, 1):
        root.oval(copper, (side * 0.12, 0.794, -0.389), 0.028, 0.022, 0.012, 8, 1)
        root.line(
            hide,
            (side * 0.166, 0.961, -0.256),
            (side * 0.207, 0.961, -0.256),
            0.101,
            n=14,
        )
        root.line(
            jade,
            (side * 0.285, 0.961, -0.256),
            (side * 0.293, 0.961, -0.256),
            0.066,
            n=11,
        )
        root.line(
            pine,
            (side * 0.293, 0.961, -0.256),
            (side * 0.299, 0.961, -0.256),
            0.038,
            n=11,
        )
    for j in range(9):
        t = j / 8
        p = V((-0.175 + 0.368 * t, 0.557 + 0.261 * t, 0.124 + 0.055 * sin(pi * t)))
        root.line(umber, p, p + V((0.046, 0.033, 0.006)), 0.04, 0.039)
        root.oval(copper, p + Z * 0.038, 0.013, 0.013, 0.007, 6, 1)
    root.oval(sienna, (0.221, 0.414, 0.113), 0.088, 0.119, 0.084)
    band(root, brass, (0.221, 0.474, 0.113), 0.08, 0.081, 0.008, n=12)
    # A flexible throat underneath the hood keeps the lower seam
    # closed as the head turns to track the player.
    profile(
        root,
        [
            (0.80, 0.02, 0.185, 0.165, pine),
            (0.91, 0.035, 0.197, 0.163, hide),
            (0.974, 0.05, 0.17, 0.145, "433628"),
            (1.02, 0.05, 0.125, 0.132, pine),
        ],
    )
    band(root, hide, (0, 0.91, 0.038), 0.198, 0.168, 0.018)
    head = Piece("Cowl", NECK, root)
    # Cowl, angular cheekbones, flattened lantern jaw and hooked nose.
    profile(
        head,
        [
            (0.827, 0.05, 0.176, 0.139, ink),
            (0.891, 0.05, 0.262, 0.205, pine),
            (0.97, 0.043, 0.276, 0.247, "38332c"),
            (1.245, 0.006, 0.304, 0.274, "594834"),
            (1.348, 0.004, 0.262, 0.233, jade),
        ],
    )
    profile(
        head,
        [
            (0.914, 0.21, 0.079, 0.094, pine),
            (0.941, 0.217, 0.145, 0.133, jade),
            (0.995, 0.21, 0.174, 0.157, sage),
            (1.064, 0.163, 0.196, 0.187, jade),
            (1.145, 0.128, 0.252, 0.199, sage),
            (1.247, 0.091, 0.237, 0.225, "85a457"),
            (1.316, 0.067, 0.18, 0.208, jade),
            (1.365, 0.043, 0.14, 0.17, pine),
        ],
        20,
    )
    head.oval(ink, (0, 1.011, 0.349), 0.155, 0.032, 0.032, 16)
    jaw = Piece("Chin", (0, 1.015, 0.243), head)
    jaw.oval(sage, (0, 0.981, 0.336), 0.15, 0.041, 0.047)
    profile(
        head,
        [
            (1.043, 0.461, 0.033, 0.039, "8a7044"),
            (1.09, 0.431, 0.075, 0.086, "a29950"),
            (1.156, 0.373, 0.058, 0.081, sage),
            (1.245, 0.279, 0.054, 0.042, jade),
        ],
        14,
    )
    for s in (-1, 1):
        # Fold of the nostril and angular cheek pads sit under the eye.
        head.oval("9a8751", (s * 0.057, 1.089, 0.436), 0.033, 0.024, 0.043, 9)
        head.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.075, 1.064, 0.335, 0.035, 0.023),
                    (0.123, 1.094, 0.302, 0.042, 0.051),
                    (0.175, 1.112, 0.265, 0.045, 0.052),
                    (0.203, 1.158, 0.202, 0.036, 0.024),
                ]
            ],
            lambda j, a, p: blend(jade, sage, 0.63 + 0.26 * sin(a)),
            10,
        )
        head.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.032, 1.197, 0.341, 0.021, 0.024),
                    (0.084, 1.211, 0.349, 0.036, 0.033),
                    (0.136, 1.223, 0.317, 0.026, 0.028),
                    (0.196, 1.235, 0.273, 0.013, 0.018),
                ]
            ],
            "707443",
            9,
        )
        head.oval(pine, (s * 0.054, 1.078, 0.468), 0.019, 0.013, 0.028, 8)
        head.lock(
            (s * 0.045, 1.073, 0.338),
            (s * 0.182, 0.058, -0.096),
            (s * 0.35, 0, 1),
            0.057,
            jade,
        )
        eyes(head, (s * 0.121, 1.177, 0.316), s, 1.05, "goblin")
        head.lock(
            (s * 0.024, 1.201, 0.357),
            (s * 0.215, 0.105, -0.078),
            (s * 0.32, 0.44, 1),
            0.061,
            "626b43",
        )
        jaw.line(
            pearl,
            (s * 0.112, 0.984, 0.369),
            (s * 0.121, 1.051, 0.39),
            0.021,
            0.003,
            7,
            1,
        )
        for i in range(3):
            head.line(
                pearl,
                (s * (0.026 + i * 0.024), 1.031, 0.374),
                (s * (0.026 + i * 0.024), 1.009, 0.381),
                0.011,
                0.007,
                6,
            )
        # Broken mutton chops frame the folds without masking the eyes.
        for j in range(11):
            t = j / 10
            base = (s * (0.186 + 0.086 * t), 1.06 + 0.069 * t, 0.236 - 0.123 * t)
            head.lock(
                base,
                (s * (0.022 + 0.009 * sin(j)), -0.085 + 0.022 * sin(j * 4), -0.012),
                (s, 0.08, 1.0 - t),
                0.017,
                "65534a" if j % 3 else "887161",
                "332c26",
            )
        # Cupped, pink-lined ears with brass jewelry.
        border = [
            (0.18, 1.199, 0.138),
            (0.323, 1.254, 0.116),
            (0.631, 1.389, -0.036),
            (0.494, 1.208, 0.052),
            (0.387, 1.069, 0.129),
            (0.281, 1.065, 0.153),
        ]
        mid = V((s * 0.367, 1.177, 0.089))
        outer, inner = [], []
        back = head.vert(mid - Z * 0.098, pine)
        center = head.vert(mid, "904d3d")
        for x, y, z in border:
            p = V((s * x, y, z))
            outer.append(head.vert(p, jade))
            inner.append(head.vert(mid.lerp(p, 0.713) + Z * 0.018, "cc8351"))
        for i in range(len(outer)):
            head.face(0, outer[i - 1], outer[i], inner[i], inner[i - 1])
            head.face(0, inner[i], inner[i - 1], center)
            head.face(0, outer[i], outer[i - 1], back)
        head.sweep(
            [
                ((s * x, y, z), r, r * 0.8)
                for x, y, z, r in [
                    (0.233, 1.146, 0.155, 0.028),
                    (0.312, 1.203, 0.145, 0.024),
                    (0.405, 1.241, 0.096, 0.018),
                    (0.527, 1.316, 0.023, 0.009),
                ]
            ],
            "ae7551",
            6,
        )
        band(
            head,
            brass,
            (s * 0.358, 1.04, 0.126),
            0.041,
            0.057,
            0.011,
            n=14,
            vertical=True,
        )
    # Eight stitched leather gores, iron ribs, a rubbed brass brow and
    # riveted cheek guards. Leave the long ears clear of the rear wrap.
    profile(
        head,
        [
            (1.263, 0.03, 0.294, 0.295, "332821"),
            (1.316, 0.032, 0.31, 0.3, "635442"),
            (1.345, 0.032, 0.301, 0.302, "42362b"),
            (1.427, 0.014, 0.26, 0.269, "514533"),
            (1.504, -0.016, 0.17, 0.184, "382d26"),
            (1.548, -0.019, 0.086, 0.092, "5d513e"),
            (1.559, -0.019, 0.012, 0.017, "272522"),
        ],
        24,
        fluting=0.056,
    )
    for i in range(8):
        a = tau * i / 8
        axis = V((cos(a), 0, sin(a)))
        crest = [
            (axis * r + V((0, y, z)), w, w)
            for r, y, z, w in [
                (0.309, 1.316, 0.031, 0.018),
                (0.265, 1.43, 0.014, 0.017),
                (0.178, 1.51, -0.016, 0.016),
                (0.045, 1.554, -0.02, 0.01),
            ]
        ]
        head.sweep(crest, "807260", 6, 1)
    for y in (1.273, 1.333):
        band(head, "886641", (0, y, 0.03), 0.31, 0.313, 0.01)
    studs(head, (0, 1.303, 0.03), 0.309, 0.307, 0.01, 22, "c39b5e")
    head.oval("806644", (0, 1.557, -0.018), 0.071, 0.027, 0.079, 9, 1)
    for s in (-1, 1):
        head.sweep(
            [
                ((s * 0.253, 1.29, 0.19), 0.07, 0.043),
                ((s * 0.237, 1.155, 0.217), 0.051, 0.033),
                ((s * 0.207, 1.052, 0.238), 0.03, 0.024),
                ((s * 0.179, 0.976, 0.201), 0.012, 0.018),
            ],
            "514338",
            8,
            1,
        )
        for y in (1.26, 1.198, 1.13):
            head.oval(
                "af8850",
                (s * 0.25, y, 0.237 + (1.26 - y) * 0.12),
                0.012,
                0.012,
                0.012,
                6,
                1,
            )
        # Furrows and raised folds beneath the eyes.
        for i in range(3):
            head.line(
                "576546",
                (s * 0.08, 1.137 - i * 0.014, 0.326),
                (s * 0.183, 1.15 - i * 0.019, 0.292),
                0.007,
                0.002,
                5,
            )
    fit_cowl(head)
    fit_cowl(jaw)
    for s, side in ((-1, "L"), (1, "R")):
        leg = Piece("Fore" + side, (s * 0.22, 0.44, 0), root)
        # Crooked, low-set knee and articulated boot. The location of
        # the hip is kept for collector livery and replacement attachments.
        leg.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.165, 0.482, -0.012, 0.077, 0.085),
                    (0.169, 0.404, 0.024, 0.109, 0.118),
                    (0.188, 0.33, 0.079, 0.102, 0.114),
                    (0.195, 0.273, 0.106, 0.089, 0.093),
                    (0.199, 0.249, 0.104, 0.069, 0.077),
                ]
            ],
            lambda j, a, p: blend(
                "483533", "6f4937", 0.49 + 0.29 * cos(a * 7 + 0.37 * j)
            ),
            12,
            straight=-Y,
        )
        shin = Piece("Knee" + side, (s * 0.195, 0.272, 0.111), leg)
        shin.sweep(
            [
                ((s * x, y, z), r, r * 0.98)
                for x, y, z, r in [
                    (0.195, 0.325, 0.106, 0.059),
                    (0.195, 0.275, 0.111, 0.087),
                    (0.196, 0.223, 0.077, 0.083),
                    (0.19, 0.172, 0.036, 0.073),
                    (0.19, 0.118, 0.009, 0.058),
                ]
            ],
            lambda j, a, p: blend(pine, jade, 0.23 + 0.22 * cos(a * 4 + j)),
            12,
            straight=-Y,
        )
        # A lapped leather knee patch with a row of uneven stitches.
        shin.oval(umber, (s * 0.195, 0.273, 0.182), 0.081, 0.066, 0.029, 9)
        for i in range(6):
            a = i * 0.58 + 0.16
            x = s * 0.195 + 0.066 * cos(a)
            y = 0.273 + 0.051 * sin(a)
            shin.line(
                "c3a06b",
                (x, y, 0.197),
                (x - 0.011 * sin(a), y + 0.009 * cos(a), 0.198),
                0.0029,
                n=4,
            )
        leg = Piece("Boot" + side, (s * 0.19, 0.121, 0.009), shin)
        # Welt, raised heel, broad toe and laced ankle follow the moving shin.
        for rows, tone in [
            (
                [
                    (0.006, 0.066, 0.091, 0.164),
                    (0.021, 0.068, 0.106, 0.175),
                    (0.041, 0.068, 0.108, 0.175),
                ],
                shadow,
            ),
            ([(0.04, 0.069, 0.109, 0.176), (0.053, 0.068, 0.111, 0.177)], "956745"),
            (
                [
                    (0.052, 0.068, 0.108, 0.174),
                    (0.094, 0.063, 0.102, 0.168),
                    (0.117, 0.052, 0.094, 0.145),
                    (0.149, 0.013, 0.083, 0.101),
                    (0.181, 0.014, 0.083, 0.083),
                    (0.19, 0.023, 0.084, 0.081),
                ],
                hide,
            ),
        ]:
            leg.sweep(
                [((s * 0.19, y, z), w, d) for y, z, w, d in rows], tone, 14, straight=Y
            )
        for j in range(3):
            z = 0.181 - j * 0.041
            y = 0.119 + j * 0.026
            leg.line(
                "bba47f",
                (s * 0.19 - 0.043, y, z),
                (s * 0.19 + 0.043, y + 0.016, z - 0.015),
                0.005,
                n=6,
            )
        band(leg, brass, (s * 0.19, 0.175, 0.013), 0.085, 0.086, 0.007, n=14)
        band(leg, hide, (s * 0.19, 0.19, 0.023), 0.086, 0.083, 0.011, m=0, n=14)
        arm = Piece("Hand" + side, (s * 0.27, 0.81, 0), root)
        arm.sweep(
            [
                ((s * x, y, z), r, r)
                for x, y, z, r in [
                    (0.271, 0.806, 0, 0.097),
                    (0.369, 0.66, -0.018, 0.095),
                    (0.407, 0.556, 0.035, 0.062),
                    (0.411, 0.561, 0.069, 0.051),
                ]
            ],
            jade,
            11,
        )
        # Lay dented, overlapping leaves over the shoulder instead of
        # a single rigid cap. The exposed strap differs on the bag side.
        arm.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.346, 0.739, 0.008, 0.149, 0.141),
                    (0.329, 0.772, 0.007, 0.157, 0.157),
                    (0.299, 0.806, 0.002, 0.161, 0.166),
                    (0.285, 0.859, -0.006, 0.138, 0.143),
                    (0.28, 0.898, -0.014, 0.092, 0.097),
                    (0.275, 0.904, -0.011, 0.038, 0.05),
                ]
            ],
            lambda j, a, p: blend(
                "473329",
                "926449" if s > 0 else "7a6258",
                0.16 * j + 0.1 * sin(6 * a + 0.7 * j),
            ),
            14,
            1,
            Y,
        )
        for j in range(7):
            a = (j - 3) * 0.37
            edge = V((s * cos(a), -0.16, sin(a)))
            arm.lock(
                V((s * 0.332, 0.798, 0.006)) + edge * 0.156,
                (0.035 * s, -0.105 + 0.017 * cos(j), 0.009 * sin(j)),
                edge,
                0.052,
                "855232" if j % 3 else "a47249",
                umber,
            )
        if s < 0:
            for j in range(2):
                arm.sweep(
                    [
                        ((-0.319 + j * 0.075, y, z), 0.017, 0.009)
                        for y, z in [
                            (0.765, 0.159),
                            (0.828, 0.164),
                            (0.887, 0.114),
                            (0.915, 0.028),
                            (0.9, -0.09),
                            (0.845, -0.146),
                        ]
                    ],
                    sienna,
                    6,
                )

        for j in range(3):
            arm.oval(
                "473932",
                (s * (0.33 + 0.026 * j), 0.754 - j * 0.047, -0.006),
                0.107,
                0.041,
                0.135 - j * 0.013,
                10,
            )
            arm.oval(
                "a08152",
                (s * (0.428 + 0.026 * j), 0.756 - j * 0.047, 0.031),
                0.012,
                0.011,
                0.01,
                6,
                1,
            )
        band(arm, brass, (s * 0.299, 0.778, 0), 0.157, 0.17, 0.018, n=15)
        studs(arm, (s * 0.299, 0.81, 0), 0.159, 0.163, 0.013, 10)
        elbow = Piece("Elbow" + side, (s * 0.407, 0.556, 0.035), arm)
        elbow.sweep(
            [
                ((s * 0.411, y, z), r, r)
                for y, z, r in [
                    (0.558, -0.024, 0.024),
                    (0.557, 0.032, 0.069),
                    (0.557, 0.103, 0.071),
                    (0.531, 0.228, 0.057),
                ]
            ],
            jade,
            10,
            straight=Z,
        )
        elbow.line(
            hide, (s * 0.41, 0.558, 0.09), (s * 0.41, 0.532, 0.201), 0.091, 0.069, 12
        )
        elbow.line(
            brass, (s * 0.41, 0.536, 0.191), (s * 0.41, 0.532, 0.213), 0.08, 0.08, 10, 1
        )
        elbow.oval(umber, (s * 0.421, 0.522, 0.261), 0.097, 0.095, 0.079, 10)
        if s < 0:
            for i in range(4):
                elbow.oval(
                    sienna, (s * (0.36 + i * 0.037), 0.504, 0.312), 0.027, 0.052, 0.034, 8
                )
            elbow.oval(hide, (s * 0.357, 0.565, 0.289), 0.038, 0.039, 0.063, 8)
        else:
            throwing_glove(elbow)
            stone = Piece("ThrowStone", (0.429, 0.618, 0.35), elbow)
            stone.sweep(
                [
                    ((0.435, 0.521, 0.327), 0.064, 0.072),
                    ((0.434, 0.585, 0.333), 0.126, 0.101),
                    ((0.422, 0.652, 0.341), 0.106, 0.089),
                    ((0.444, 0.709, 0.309), 0.053, 0.048),
                ],
                lambda j, a, p: blend("413346", "968183", 0.16 * j + 0.23 * cos(a * 3)),
                7,
            )
            stone.lock(
                (0.376, 0.659, 0.389),
                (0.068, 0.037, -0.055),
                (0.04, 0.85, 0.64),
                0.022,
                gold,
            )
            stone.lock((0.366, 0.572, 0.409), (0.028, 0.095, -0.006), Z, 0.017, copper)
            stone.lock(
                (0.395, 0.605, 0.43), (0.092, 0.031, -0.005), (0, 0, 1), 0.013, copper
            )
    emit("goblin")


def jelly():
    finish("Acid glaze", "99ff48", 0.19, 0.045)
    root = Piece("Beast", (0, 0, 0))
    # A high, wet bell merging into asymmetric creeping pseudopods.
    rows = [
        (0.012, 0.49, 0.428, "093735"),
        (0.055, 0.552, 0.483, tide),
        (0.161, 0.536, 0.469, "247d69"),
        (0.242, 0.493, 0.457, "23a483"),
        (0.316, 0.464, 0.431, "55b978"),
        (0.445, 0.431, 0.394, "3c9860"),
        (0.554, 0.392, 0.341, "42b888"),
        (0.648, 0.319, 0.26, "78cb85"),
        (0.71, 0.24, 0.192, "a4de81"),
        (0.765, 0.123, 0.116, "acd868"),
        (0.78, 0.019, 0.018, "83b760"),
    ]
    last = None
    for y, w, d, col in rows:
        ring = []
        for j in range(88):
            a = tau * j / 88
            scallop = (
                1
                + (0.5 + 0.5 * cos(a * 8 + 0.64)) ** 2 * max(0, 0.165 - y * 0.52)
                + 0.032 * sin(a * 3 + y * 7)
            )
            p = V(
                (w * cos(a) * scallop + 0.07 * y, y, d * sin(a) * scallop - 0.079 * y)
            )
            shade = blend(col, "225545", 0.13 + 0.18 * sin(a * 14 + y * 6))
            ring.append(root.vert(p, shade))
        if last:
            for j in range(88):
                root.face(1, last[j - 1], ring[j - 1], ring[j], last[j])
        last = ring
    root.face(1, *last)
    for i in range(8):
        t = tau * i / 8 - 0.08
        root.oval(
            "228369",
            (0.526 * cos(t), 0.091, 0.472 * sin(t)),
            0.167,
            0.093,
            0.154,
            11,
            1,
        )
    # Cluster of tiny light-sensitive pores protected by curved plates.
    # The surrounding rootlets reach forwards when the bell flattens.
    for s in (-1, 1):
        for j in range(3):
            x = 0.025 + s * (0.077 + 0.073 * j)
            p = V((x, 0.416 + 0.025 * j, 0.372 - 0.04 * j - 0.019 * j * j))
            root.oval("142e23", p, 0.052, 0.045, 0.049, 9, 1)
            root.oval("bfd662", p + Z * 0.026, 0.038, 0.025, 0.032, 9, 1)
            root.oval(gleam, p + Z * 0.05, 0.023, 0.009, 0.013, 6, 2)
            root.lock(
                p + Y * 0.021 + Z * 0.017,
                (s * 0.103, 0.106, -0.072),
                (0.22 * s, 0.54, 1),
                0.044,
                "486146",
            )
        palp = Piece(
            "Palp" + ("L" if s < 0 else "R"), (s * 0.182 + 0.022, 0.299, 0.272), root
        )
        for j in range(3):
            palp.sweep(
                [
                    ((s * x + 0.022, y - j * 0.05, z), w, w * 0.9)
                    for x, y, z, w in [
                        (0.182, 0.364, 0.272, 0.075),
                        (0.229, 0.331, 0.386, 0.049),
                        (0.187, 0.264, 0.488, 0.031),
                        (0.098, 0.224, 0.509, 0.006),
                    ]
                ],
                lambda i, a, p: blend("284438", "bead70", i * 0.31),
                8,
                1,
            )
    # A recessed filter mouth and scalloped rim under the reaching palps.
    root.oval("102527", (0.022, 0.234, 0.436), 0.122, 0.093, 0.043, 12)
    for i in range(16):
        a = tau * i / 16
        outward = V((cos(a), sin(a), 0))
        p = V((0.022 + 0.118 * cos(a), 0.236 + 0.088 * sin(a), 0.442 - 0.016 * sin(a)))
        root.sweep(
            [
                (p + outward * 0.018 - Z * 0.03, 0.027, 0.026),
                (p, 0.022, 0.02),
                (p - outward * 0.039 + Z * 0.032, 0.012, 0.012),
                (p - outward * 0.055 + Z * 0.025, 0.002, 0.003),
            ],
            lambda j, a, p: blend("527954", "c3c979", j * 0.27),
            6,
            1,
        )
    # Lichen hummocks collecting a miniature garden of curled fronds.
    for i in range(31):
        a = i * 2.397
        radius = 0.238 * sqrt(i / 31)
        p = V((radius * cos(a) + 0.046, 0.746 - radius * 0.31, radius * sin(a) - 0.06))
        w = rng.uniform(0.044, 0.088)
        root.oval(blend("538c3c", "a5ce5d", rng.random()), p, w, w * 0.71, w, 7)
        root.lock(
            p,
            (0.054 * cos(a), 0.137, 0.054 * sin(a)),
            (cos(a), 0, sin(a)),
            0.032,
            "8ace46",
        )
    crest = Piece("Fronds", (0.041, 0.698, -0.076), root)
    for i in range(6):
        a = tau * (i + 0.15) / 6
        away = V((cos(a), 0, sin(a)))
        base = V((0.041, 0.761, -0.076)) + away * 0.087
        stem = base + away * 0.119 + Y * (0.184 + 0.054 * sin(i * 4))
        crest.sweep(
            [
                (
                    base.lerp(stem, t) + away * (0.04 * sin(pi * t)),
                    0.014 - 0.007 * t,
                    0.013 - 0.005 * t,
                )
                for t in [0, 0.25, 0.5, 0.75, 1]
            ],
            jade,
            6,
        )
        crest.oval(gleam, stem, 0.021, 0.033, 0.021, 7, 2)
        for j in range(3):
            crest.lock(
                base.lerp(stem, 0.22 + 0.18 * j) + away * 0.033,
                away * 0.084 + Y * 0.064 + away.cross(Y) * (0.084 * (-1) ** j),
                Y,
                0.043,
                "bfdd5d",
            )
    for i in range(65):
        a = i * 2.399
        t = rng.uniform(0.214, 0.66)
        if sin(a) > 0.57 and 0.28 < t < 0.568:
            continue
        x = 0.564 - 0.281 * t - 0.268 * max(0, t - 0.395)
        p = V((x * cos(a) + 0.07 * t, t, (x - 0.047) * sin(a) - 0.079 * t))
        r = rng.uniform(0.011, 0.034)
        root.oval("b7dc69" if i % 4 else gleam, p, r, r * 1.26, r, 6, 1 if i % 4 else 2)
    emit("slime")


def moon_wing(wing, s, upper):
    # Radial veins cut into a scalloped outline, drawn from the eyespot out.
    def surface(a, t):
        notch = 1 - 0.044 * sin(7 * a) ** 2
        u, v = t * cos(a) * notch, t * sin(a) * notch
        if upper:
            x = 1.095 + u * 0.929 + 0.091 * v
            y = 1.805 + v * (0.459 - 0.063 * u) + u * 0.357
            z = -0.047 - 0.207 * u + 0.047 * v + 0.117 * (1 - t * t)
        else:
            x = 0.845 + 0.704 * u - 0.11 * v
            y = 1.068 + 0.418 * v - 0.117 * u
            z = -0.215 - 0.095 * u + 0.044 * v + 0.084 * (1 - t * t)
        z += 0.019 * sin(14 * a) * t
        return V((s * x, y, z))

    last = []
    for radius, base in [
        (0, amber),
        (0.14, gold),
        (0.28, berry),
        (0.42, plum),
        (0.55, lilac),
        (0.639, berry),
        (0.733, "d75840"),
        (0.784, brass),
        (0.819, "462443"),
        (0.874, violet),
        (0.912, "cf6644"),
        (0.95, plum),
        (1, ink),
    ]:
        row = []
        for i in range(70 if radius else 1):
            a = i * tau / 70
            shade = rgb(base) * (0.79 + 0.16 * sin(a * 7) ** 2 + 0.085 * cos(a * 28))
            shade = blend(shade, ink, 0.6 * max(0, cos(7 * a)) ** 13)
            row.append(wing.vert(surface(a, radius), shade))
        if len(last) == 1:
            for i in range(70):
                wing.face(3, last[0], row[i - 1], row[i])
        elif last:
            for i in range(70):
                wing.face(3, last[i - 1], row[i - 1], row[i], last[i])
        last = row
    for i in range(14):
        a = tau * i / 14
        wing.oval(pearl, surface(a + 0.025, 0.86), 0.033, 0.033, 0.024, 6)
        if i % 2 == 0:
            wing.sweep(
                [(surface(a, t / 10), 0.011, 0.011) for t in range(2, 11)], plum, 5
            )
    p = surface(0, 0)
    d = 1 if upper else 0.72
    wing.oval(brass, p, 0.266 * d, 0.219 * d, 0.053, 20, 1)
    wing.oval("162044", p + Z * 0.02, 0.236 * d, 0.194 * d, 0.052, 20)
    wing.oval(tide, p + Z * 0.05, 0.147 * d, 0.145 * d, 0.041, 16, 1)
    # Mottled moon spots on the membrane echo the compound eyes. The
    # pale crescent is fine enough to read as pigment instead of a gem.
    wing.oval("182539", p + Z * 0.068, 0.112 * d, 0.103 * d, 0.031, 14)
    wing.sweep(
        [
            (p + V((0.085 * d * cos(a), 0.079 * d * sin(a), 0.096)), 0.014, 0.011)
            for a in [i * 0.19 - 0.35 for i in range(14)]
        ],
        pearl,
        5,
    )
    wing.oval(
        gleam,
        p + V((0.039 * s * d, 0.024 * d, 0.099)),
        0.031 * d,
        0.027 * d,
        0.009,
        8,
        2,
    )
    wing.oval(plum, p - Z * 0.036, 0.19 * d, 0.162 * d, 0.028, 14)
    wing.oval(tide, p - Z * 0.056, 0.133 * d, 0.12 * d, 0.025, 12, 1)
    wing.oval(gleam, p - Z * 0.083, 0.092 * d, 0.071 * d, 0.023, 10, 2)
    if not upper:
        for k in range(3):
            start = surface(-1.62 + k * 0.34, 0.75)
            wing.lock(
                start,
                (s * (0.385 - k * 0.077), -0.578 + 0.116 * k, -0.112),
                Z,
                0.128,
                berry,
            )
            wing.lock(
                start - Z * 0.026,
                (s * (0.385 - k * 0.077), -0.578 + 0.116 * k, -0.085),
                -Z,
                0.123,
                blend(berry, violet, k * 0.3),
            )
            tip = start + V((s * (0.287 - k * 0.064), -0.44 + 0.094 * k, -0.047))
            wing.oval(gold, tip, 0.029, 0.048, 0.027, 7, 1)


amber = "dd7226"


def queen():
    finish("Moon brass", "56edec", 0.31, 0.44)
    root = Piece("Beast", (0, 1.24, 0))
    profile(
        root,
        [
            (0.467, -0.242, 0.031, 0.038, ink),
            (0.554, -0.205, 0.143, 0.145, berry),
            (0.792, -0.164, 0.193, 0.204, plum),
            (1.001, -0.1, 0.254, 0.254, violet),
            (1.142, -0.076, 0.216, 0.227, ink),
            (1.365, 0, 0.339, 0.266, plum),
            (1.585, 0.105, 0.312, 0.295, berry),
            (1.747, 0.094, 0.148, 0.171, plum),
        ],
        20,
    )
    for j in range(5):
        band(
            root,
            brass,
            (0, 0.568 + 0.118 * j, -0.209 + 0.034 * j),
            0.151 + 0.025 * j,
            0.148 + 0.027 * j,
            0.019,
        )
    for k in range(3):
        for i in range(24):
            a = (i + 0.4 * k) * tau / 24
            axis = V((cos(a), 0, sin(a)))
            base = V((0, 1.48 - 0.113 * k, 0.044)) + axis * (0.28 - 0.033 * k)
            root.lock(
                base,
                axis * 0.169 - Y * rng.uniform(0.197, 0.319),
                axis,
                0.065,
                blend(gold, berry, 0.15 + 0.33 * k),
            )
    root.oval(plum, (0, 1.648, 0.198), 0.375, 0.318, 0.326, 21)
    root.oval(ink, (0, 1.608, 0.366), 0.338, 0.229, 0.219, 18)
    for s in (-1, 1):
        for k in range(3):
            p = V((s * 0.219, 1.32 - 0.093 * k, 0.121))
            q = V((s * (0.418 + 0.069 * k), 1.301 - 0.185 * k, 0.261 - 0.035 * k))
            r = V((s * (0.57 - 0.096 * k), 1.06 - 0.196 * k, 0.449 - 0.079 * k))
            root.sweep(
                [(p, 0.047, 0.051), (q, 0.033, 0.037), (r, 0.013, 0.012)], shadow, 9
            )
            root.oval(brass, q, 0.044, 0.048, 0.044, 8, 1)
            root.line(pearl, r, r - Y * 0.093 - X * s * 0.041, 0.017, 0.002)
        eye = V((s * 0.185, 1.654, 0.524))
        # The belfry moth sees through a faceted, tapering mask under
        # warm orbital scales. Keep luminous accents at the outer edge.
        root.oval("5f2b32", eye, 0.153, 0.139, 0.086, 14)
        root.sweep(
            [
                (eye + V((s * x, v, z)), w, d)
                for x, v, z, w, d in [
                    (-0.027, -0.103, 0.032, 0.028, 0.021),
                    (-0.019, -0.069, 0.051, 0.091, 0.047),
                    (0.001, -0.011, 0.065, 0.127, 0.056),
                    (0.018, 0.044, 0.058, 0.121, 0.053),
                    (0.038, 0.089, 0.041, 0.089, 0.045),
                    (0.074, 0.114, 0.026, 0.031, 0.018),
                ]
            ],
            lambda j, a, p: blend(
                "101729", "148077", 0.13 + 0.34 * (cos(8 * a + j) ** 2) + 0.29 * (j < 2)
            ),
            16,
            1,
            Y,
        )
        root.oval(pearl, eye + V((-0.037, 0.034, 0.113)), 0.024, 0.019, 0.012, 7)
        root.oval(gleam, eye + V((s * 0.053, 0.022, 0.112)), 0.012, 0.017, 0.008, 7, 2)
        for j in range(8):
            t = j / 7
            root.lock(
                eye + V((s * (0.081 - 0.132 * t), -0.063, 0.077)),
                V((s * (0.129 - 0.119 * t), -0.106 - 0.044 * t, -0.047)),
                Z,
                0.026,
                blend(copper, pearl, t),
            )
        palpus = Piece(
            "Palpus" + ("L" if s < 0 else "R"), (s * 0.067, 1.567, 0.533), root
        )
        palpus.sweep(
            [
                ((s * x, v, z), w, d)
                for x, v, z, w, d in [
                    (0.067, 1.567, 0.533, 0.035, 0.055),
                    (0.086, 1.5, 0.612, 0.032, 0.046),
                    (0.049, 1.374, 0.65, 0.025, 0.033),
                    (0.021, 1.321, 0.616, 0.012, 0.011),
                    (0.011, 1.34, 0.587, 0.002, 0.001),
                ]
            ],
            brass,
            7,
            1,
        )
        root.lock(
            (0.029 * s, 1.746, 0.491), (0.341 * s, 0.119, -0.093), Z, 0.093, brass
        )
        root.lock(
            (0.082 * s, 1.53, 0.519), (0.178 * s, -0.103, -0.107), Z, 0.065, berry
        )
        antenna = V((s * 0.149, 1.854, 0.301))
        tip = V((s * 0.658, 2.321, 0.221))
        root.line(brass, antenna, tip, 0.025, 0.011, 7, 1)
        for i in range(14):
            t = (i + 1) / 16
            p = antenna.lerp(tip, t)
            length = 0.187 * sin(t * pi)
            root.lock(p, (s * 0.039, length, -0.013), Z, 0.022, blend(amber, gold, t))
            root.lock(p, (s * length * 0.88, 0.01, 0), Z, 0.021, blend(berry, gold, t))
        root.oval(gleam, tip, 0.037, 0.053, 0.039, 8, 2)
        wing = Piece("Wing" + ("L" if s < 0 else "R"), (s * 0.19, 1.41, 0), root)
        moon_wing(wing, s, True)
        trailing = Piece(
            "Hindwing" + ("L" if s < 0 else "R"), (s * 0.19, 1.41, 0), root
        )
        moon_wing(trailing, s, False)
    for i in range(13):
        a = tau * i / 13
        axis = V((cos(a), 0, sin(a)))
        root.lock(
            V((0, 1.583, 0.016)) + axis * 0.232,
            axis * 0.131 - Y * 0.314,
            axis,
            0.108,
            blend(violet, amber, 0.3 + 0.3 * cos(i * 3.17)),
        )
    # Belfry circlet of graduating spires.
    band(root, brass, (0, 1.863, 0.195), 0.293, 0.257, 0.036)
    for i in range(10):
        a = tau * i / 10
        axis = V((sin(a), 0, cos(a)))
        p = V((0, 1.862, 0.195)) + axis * 0.27
        tip = p + axis * 0.079 + Y * (0.181 + 0.14 * (i % 2 == 0))
        root.line(gold, p, tip, 0.066, 0.009, 6, 1)
        root.oval(gleam, tip, 0.025, 0.032, 0.025, 7, 2)
    root.oval(gold, (0, 1.862, 0.455), 0.086, 0.112, 0.045, 10, 1)
    root.oval(gleam, (0, 1.871, 0.488), 0.052, 0.074, 0.025, 8, 2)
    emit("boss")


class Tentacle(Piece):
    def build(self):
        super().build()
        mesh = self.obj.data
        guide = mesh.uv_layers.new(name="Spine")
        for loop in mesh.loops:
            guide.data[loop.index].uv = self.spine[loop.vertex_index]

    def fitting(self, t):
        self.spine.extend([(t, 1)] * (len(self.vertices) - len(self.spine)))


def tentacle(root, i):
    a = tau * (i + 0.5) / 8
    p = V((0.46 * cos(a), 1.1, 0.46 * sin(a)))
    arm = Tentacle(f"Arm{i}", p, root)

    def curl(t):
        r = 0.46 + 0.891 * t + 0.205 * sin(pi * t)
        theta = a + 0.535 * t + 0.084 * sin(t * 6 + i)
        return V(
            (
                cos(theta) * r,
                1.085 - 1.493 * t + 1.051 * t**4 + 0.147 * sin(3 * t + i * 2) * t,
                r * sin(theta),
            )
        )

    def skin(j, angle, p):
        t = j / 20
        return blend(blend(plum, lilac, 0.34 + 0.24 * sin(4 * angle)), teal, t**4)

    arm.sweep(
        [
            (curl(j / 20), 0.196 - 0.179 * j / 20, 0.178 - 0.156 * j / 20)
            for j in range(21)
        ],
        skin,
        13,
    )
    arm.spine = [(j / 20, 0) for j in range(21) for _ in range(13)]
    for j in range(11):
        t = 0.19 + j * 0.069
        r = 0.176 - 0.156 * t
        axis = V((cos(a + t * 0.52), 0, sin(a + t * 0.52)))
        direction = (axis * 0.57 - Y * 0.63 + axis.cross(Y) * 0.36).normalized()
        center = curl(t) + direction * r * 0.86
        size = 0.043 * (1.44 - t)
        arm.line("e4979c", center, center + direction * 0.029, size * 0.72, size, 8)
        arm.line(
            violet,
            center + direction * 0.029,
            center + direction * 0.034,
            size * 0.62,
            size * 0.62,
            8,
        )
        arm.fitting(t)
    for t in (0.42, 0.467):
        r = 0.208 - 0.17 * t
        arm.line(brass, curl(t), curl(t + 0.021), r, r - 0.002, 12, 1)
        arm.fitting(t)
    arm.oval(gleam, curl(1), 0.045, 0.06, 0.045, 8, 2)
    arm.fitting(1)


def codex(root):
    # Curved spread with visible bindings and ruled pages tilted up for the reader.
    for s in (-1, 1):

        def point(u, v, h=0, s=s):
            return V(
                (
                    s * u * 0.693,
                    0.824 + v * 0.428 + 0.132 * sin(u * pi * 0.76) + h,
                    1.218 - 0.374 * v + h * 0.78,
                )
            )

        for k in range(4):
            last = []
            for i in range(13):
                u = i / 12
                row = [
                    root.vert(
                        point(u, v, 0.026 * k), [hide, "b99269", "bf9f68", pearl][k]
                    )
                    for v in (0, 1)
                ]
                if last:
                    root.face(0, last[0], last[1], row[1], row[0])
                last = row
        for i in range(2):
            root.sweep(
                [(point(j / 12, i, -0.01), 0.049, 0.039) for j in range(13)],
                brass,
                7,
                1,
            )
        root.line(copper, point(1, 0), point(1, 1), 0.049, 0.04, 7, 1)
        for j in range(8):
            v = 0.147 + j * 0.093
            for k in range(2, 10):
                if (k + j) % 5 == 1 or (j == 0 and k > 6):
                    continue
                root.line(
                    berry if j == 7 else umber,
                    point(k / 12, v, 0.087),
                    point((k + 1) / 12, v, 0.087),
                    0.008,
                    n=4,
                )
    root.line(berry, (0, 0.884, 1.278), (0, 0.613, 1.317), 0.036, 0.024)
    root.oval(gold, (0, 0.644, 1.335), 0.042, 0.051, 0.021, 7, 1)


def clock(root):
    orbit = Piece("Orbit", (0, 2.45, 0), root)
    for radius in (1.061, 1.203):
        band(orbit, brass, (0, 2.45, 0), radius, radius, 0.021, n=64)
    for i in range(48):
        a = tau * i / 48
        axis = V((sin(a), 0, cos(a)))
        p = V((0, 2.45, 0)) + axis * 1.122
        if i % 6 == 0:
            orbit.oval(copper, p, 0.097, 0.123, 0.089, 9, 1)
            orbit.oval(gleam, p + axis * 0.062, 0.064, 0.086, 0.064, 8, 2)
            orbit.line(gold, p, p + Y * 0.269, 0.063, 0.003, 6, 1)
            orbit.line(brass, p, p - Y * 0.267, 0.053, 0.002, 6, 1)
        else:
            orbit.line(gold, p - axis * 0.052, p + axis * 0.081, 0.013, 0.017, 5, 1)
            if i % 2 == 0:
                orbit.oval(teal, p, 0.025, 0.049, 0.025, 6)


def archivist():
    finish("Salt gold", "48ffe6", 0.32, 0.56)
    root = Piece("Beast", (0, 1.4, 0))
    profile(
        root,
        [
            (0.816, -0.021, 0.484, 0.431, plum),
            (0.887, -0.014, 0.814, 0.681, violet),
            (0.99, 0, 0.846, 0.71, lilac),
            (1.172, 0, 0.651, 0.61, violet),
            (1.413, -0.015, 0.548, 0.464, plum),
            (1.724, -0.046, 0.674, 0.553, violet),
            (1.95, -0.082, 0.648, 0.543, lilac),
            (2.227, -0.154, 0.553, 0.503, tide),
            (2.414, -0.202, 0.374, 0.321, cobalt),
            (2.515, -0.25, 0.099, 0.13, plum),
        ],
        36,
        fluting=0.2,
    )
    for i in range(8):
        tentacle(root, i)
    for i in range(18):
        a = tau * i / 18
        axis = V((sin(a), 0, cos(a)))
        base = V((0, 1.235, 0)) + axis * 0.571
        root.lock(
            base,
            axis * 0.412 - Y * (0.434 + 0.14 * (i % 2)),
            axis,
            0.149,
            blend(lilac, tide, i % 2),
        )
        root.lock(base + axis * 0.041, axis * 0.297 - Y * 0.283, axis, 0.061, brass)
        p = V((0, 2.069, -0.093)) + axis * 0.553
        tip = p + axis * 0.27 + Y * (0.64 + 0.225 * (i % 3 == 0))
        root.sweep(
            [
                (p, 0.106, 0.125),
                (p + axis * 0.061 + Y * 0.307, 0.086, 0.078),
                (tip, 0.009, 0.009),
            ],
            brass,
            8,
            1,
        )
        root.oval(teal, p + Y * 0.153 + axis * 0.101, 0.075, 0.137, 0.075, 9, 1)
        root.oval(gleam, p + Y * 0.156 + axis * 0.154, 0.047, 0.086, 0.044, 8, 2)
    for y, w, d, z in (
        (0.966, 0.863, 0.715, 0),
        (1.265, 0.616, 0.555, 0),
        (2.055, 0.642, 0.578, -0.088),
        (2.267, 0.626, 0.552, -0.098),
    ):
        band(root, copper, (0, y, z), w, d, 0.038, n=38)
        band(root, gold, (0, y + 0.037, z), w, d, 0.012, n=38)
    studs(root, (0, 0.977, 0), 0.882, 0.741, 0.033, 22)
    # Overlapping mantle fins and the two auxiliary arms supporting the book.
    for i in range(3, 16):
        a = tau * i / 18
        axis = V((sin(a), 0, cos(a)))
        p = V((0, 2.061, -0.059)) + axis * 0.56
        root.lock(
            p,
            axis * 0.136 - Y * (0.67 + 0.095 * cos(4 * a)),
            axis,
            0.159,
            blend(violet, tide, 0.63 + 0.25 * sin(a * 3)),
        )
        root.lock(p + axis * 0.041, axis * 0.126 - Y * 0.449, axis, 0.069, brass)
        root.oval(teal, p + axis * 0.131 - Y * 0.361, 0.066, 0.116, 0.067, 7, 1)
    for side in (-1, 1):
        support = [
            (0.38, 1.469, 0.216, 0.094),
            (0.5, 1.374, 0.469, 0.086),
            (0.628, 1.162, 0.71, 0.075),
            (0.646, 1.025, 0.921, 0.067),
            (0.553, 0.921, 1.099, 0.049),
            (0.439, 0.942, 1.193, 0.019),
        ]
        root.sweep(
            [((side * x, y, z), w, w) for x, y, z, w in support],
            lambda j, a, p: blend(violet, lilac, j * 0.18),
            10,
        )
        root.oval(gleam, (side * 0.44, 0.94, 1.193), 0.035, 0.037, 0.036, 7, 2)
    # Singular, luminous eye and nested astrolabe bezel.
    root.oval(ink, (0, 1.672, 0.489), 0.507, 0.409, 0.221, 24)
    for j, (w, h) in enumerate(((0.484, 0.39), (0.405, 0.328))):
        band(
            root,
            gold if j else copper,
            (0, 1.672, 0.608 + j * 0.029),
            w,
            h,
            0.034,
            n=36,
            vertical=True,
        )
    root.oval(teal, (0, 1.672, 0.634), 0.39, 0.303, 0.192, 24, 1)
    lens = Piece("Iris", (0, 1.665, 0.644), root)
    lens.oval("112637", (0, 1.668, 0.719), 0.313, 0.246, 0.127, 24, 1)
    # Asymmetrical spokes rotate within the nested brass mechanism.
    for i in range(38):
        a = tau * i / 38
        shade = blend("125869", "7addd6", 0.43 + 0.28 * sin(a * 8) + 0.24 * cos(a * 11))
        lens.sweep(
            [
                (V((w * cos(a), 1.668 + h * sin(a), z)), r, r * 0.55)
                for w, h, z, r in [
                    (0.048, 0.096, 0.848, 0.016),
                    (0.176, 0.172, 0.826, 0.027),
                    (0.271, 0.211, 0.796, 0.012),
                ]
            ],
            shade,
            5,
            2 if i % 9 == 1 else 1,
        )
    lens.oval("0c132b", (0, 1.665, 0.821), 0.074, 0.203, 0.047, 16, 1)
    lens.oval(pearl, (-0.044, 1.758, 0.862), 0.039, 0.046, 0.013, 8)
    for i in range(24):
        a = i * tau / 24
        root.oval(
            gold,
            (0.447 * cos(a), 1.672 + 0.363 * sin(a), 0.638),
            0.021,
            0.021,
            0.022,
            6,
            1,
        )
    clock(root)
    codex(root)
    emit("archivist")


if __name__ == "__main__":
    thief()
    jelly()
    queen()
    archivist()

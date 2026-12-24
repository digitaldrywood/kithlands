"""Glasshouse and Ashfall fauna. Model in Godot axes, with +Z facing the party."""

from math import cos, sin, tau
from pathlib import Path
import sys

import bpy

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import Piece, V, Y, Z, blend, emit, eyes, palette, xyz

SIDES = ((-1, "L"), (1, "R"))
ink, pearl, ivory = "101525", "96ffec", "ffdfa9"
reef, surf, tide, vermilion = "093861", "1fc2bb", "05588d", "ed4426"
char, smoke, ember, flame = "171729", "534356", "d63914", "ff9523"


def arc(p, points, c, n=8, mat=1):
    p.sweep([(a, w, w) for a, w in points], c, n, mat)


def keel(p, rows, c, n=14, mat=1):
    p.sweep([((0, y, z), w, h) for z, y, w, h in rows], c, n, mat, Z)


def spine(p, base, vec, radius, dark, bright):
    o, v = V(base), V(vec)
    arc(
        p,
        [
            (o, radius),
            (o + v * 0.42 + Y * radius * 0.46, radius * 0.76),
            (o + v * 0.75, radius * 0.41),
            (o + v, 0.002),
        ],
        lambda j, a, _: blend(dark, bright, j * 0.33 + 0.12 * cos(a * 3)),
        7,
    )


def mantis():
    # Ascending thorax, graduated abdominal shells and a scalloped, striped telson.
    b = Piece("Beast", (0, 0.5, 0))
    keel(
        b,
        [
            (-0.81, 0.24, 0.07, 0.07),
            (-0.58, 0.29, 0.20, 0.14),
            (-0.19, 0.37, 0.26, 0.19),
            (0.07, 0.48, 0.27, 0.23),
            (0.26, 0.61, 0.28, 0.24),
            (0.43, 0.76, 0.235, 0.20),
            (0.5, 0.79, 0.18, 0.13),
        ],
        lambda j, a, o: blend(reef, ivory, 0.24 - 0.75 * sin(a)),
        18,
    )
    for i in range(5):
        z = -0.76 + 0.151 * i
        h = 0.246 + 0.032 * i + 0.003 * i * i
        w = 0.16 + 0.039 * i
        keel(
            b,
            [
                (z - 0.115, h, w * 0.97, w * 0.67),
                (z - 0.095, h, w, w * 0.72),
                (z - 0.055, h, w, w * 0.75),
                (z + 0.092, h, w * 0.88, w * 0.63),
            ],
            lambda j, a, o: blend(
                reef, [ivory, surf, tide, reef][j], 0.68 + 0.25 * cos(a * 6)
            ),
            16,
        )
        for s, _ in SIDES:
            b.lock(
                (s * w * 0.72, h + 0.045, z + 0.03),
                (s * 0.083, -0.121, -0.187),
                (s, 0.2, 0),
                0.074,
                "2390bf",
                reef,
            )
    keel(
        b,
        [
            (-0.11, 0.43, 0.324, 0.257),
            (0.07, 0.54, 0.36, 0.294),
            (0.255, 0.666, 0.313, 0.275),
            (0.406, 0.773, 0.25, 0.183),
            (0.49, 0.79, 0.19, 0.14),
        ],
        lambda j, a, o: blend(reef, surf, 0.43 + 0.38 * sin(5 * a) + 0.18 * cos(j * 3)),
        22,
    )
    fan = Piece("Fan", (0, 0.265, -0.71), b)
    for i in range(-2, 3):
        p = V((i * 0.046, 0.258, -0.738))
        v = V((i * 0.172, 0.055 - 0.024 * i * i, -0.46 + 0.045 * i * i))
        fan.sweep(
            [
                (p + v * t, w, w * 0.32)
                for t, w in [
                    (0, 0.047),
                    (0.42, 0.109),
                    (0.72, 0.118),
                    (0.88, 0.09),
                    (1, 0.03),
                ]
            ],
            lambda j, a, o: [reef, tide, surf, ivory, vermilion][j],
            9,
        )
    head = Piece("Mask", (0, 0.73, 0.366), b)
    keel(
        head,
        [
            (0.315, 0.765, 0.192, 0.14),
            (0.42, 0.79, 0.265, 0.211),
            (0.55, 0.745, 0.244, 0.174),
            (0.64, 0.702, 0.16, 0.13),
            (0.695, 0.684, 0.066, 0.044),
        ],
        lambda j, a, o: blend(reef, surf, 0.4 + 0.5 * sin(3 * a)),
        16,
    )
    crown = Piece("Crown", (0, 0.903, 0.376), head)
    for i in range(-2, 3):
        spine(
            crown,
            (i * 0.075, 0.89, 0.384),
            (i * 0.116, 0.347 - 0.051 * abs(i), -0.31),
            0.062,
            vermilion,
            ivory,
        )
    for s, side in SIDES:
        for i in range(4):
            p = V((s * (0.265 - 0.036 * i), 0.635 + 0.066 * i, 0.043 + i * 0.068))
            b.lock(p, (s * 0.172, 0.113, -0.34), (s, 0.91, 0), 0.074, surf, reef)
            b.oval(pearl, p + V((s * 0.042, 0.053, -0.012)), 0.027, 0.03, 0.026, 6, 1)
        # Ridged carapace panels tuck under the gill spine roots.
        for j in range(4):
            z = 0.013 + 0.085 * j
            y = 0.515 + 0.061 * j
            r = 0.365 - 0.022 * j
            p = V((s * r * 0.45, y + 0.236, z))
            b.lock(
                p,
                (s * 0.141, -0.108, -0.15),
                (s * 0.78, 0.89, 0),
                0.087,
                "319898" if j % 2 else "126790",
                reef,
            )
            arc(
                b,
                [
                    (p + V((s * 0.006, 0.011, 0.009)), 0.008),
                    (p + V((s * 0.106, -0.074, -0.074)), 0.012),
                    (p + V((s * 0.149, -0.122, -0.113)), 0.006),
                ],
                "9edcba",
                5,
            )
        # Stalked eyes have a dark central band and an emissive glint.
        eye = Piece("Lens" + side, (s * 0.121, 0.842, 0.51), head)
        o = V((s * 0.169, 0.965, 0.604))
        arc(eye, [(eye.pivot, 0.063), (o, 0.052)], ivory)
        eye.oval(
            lambda j, a, p: [ink, reef, "138c8e", ink, "419f94", tide, reef][j],
            o,
            0.113,
            0.085,
            0.089,
            14,
            1,
        )
        # Raised orbital hoods over divided compound lenses.
        for sign in [-1, 1]:
            arc(
                eye,
                [
                    (o + V((s * x, sign * y, z)), r)
                    for x, y, z, r in [
                        (-0.093, 0.009, 0.042, 0.015),
                        (-0.061, 0.039, 0.061, 0.022),
                        (0.009, 0.057, 0.057, 0.026),
                        (0.087, 0.041, 0.031, 0.024),
                        (0.122, 0.024, -0.029, 0.003),
                    ]
                ],
                lambda j, a, _: blend(reef, "47bfc0", 0.48 + 0.37 * sin(a * 3)),
                7,
            )
        eye.oval(ink, o + V((s * 0.031, 0.0, 0.072)), 0.053, 0.033, 0.023, 10, 1)
        for j in range(4):
            x = 0.022 * j - 0.012
            arc(
                eye,
                [
                    (o + V((s * x, -0.014, 0.09)), 0.002),
                    (o + V((s * (x + 0.008), 0.0, 0.096)), 0.0028),
                    (o + V((s * (x + 0.005), 0.016, 0.09)), 0.002),
                ],
                "338884",
                5,
            )
        eye.oval(ivory, o + V((s * 0.026, 0.007, 0.094)), 0.009, 0.008, 0.005, 6, 2)
        for i in range(3):
            p = V((s * (0.105 + i * 0.012), 0.79 - i * 0.045, 0.58 - i * 0.018))
            head.lock(
                p,
                (s * 0.132, -0.034, -0.104),
                (s * 0.41, 0.49, 0.73),
                0.055,
                "60c6ba",
                reef,
            )
        arc(
            head,
            [
                ((s * 0.034, 0.692, 0.678), 0.012),
                ((s * 0.064, 0.677, 0.733), 0.018),
                ((s * 0.051, 0.633, 0.762), 0.011),
                ((s * 0.026, 0.626, 0.744), 0.003),
            ],
            "156172",
            7,
        )
        arc(
            head,
            [
                ((s * 0.036, 0.716, 0.666), 0.019),
                ((s * 0.079, 0.792, 0.623), 0.024),
                ((s * 0.145, 0.85, 0.533), 0.031),
            ],
            lambda j, a, o: blend(pearl, reef, j * 0.43),
        )
        # A joint at the socket lets the two feelers sample independently.
        whisker = Piece("Feeler" + side, (s * 0.18, 0.72, 0.596), head)
        arc(
            whisker,
            [
                ((s * 0.18, 0.72, 0.596), 0.036),
                ((s * 0.39, 0.83, 0.695), 0.021),
                ((s * 0.618, 1.03, 0.677), 0.013),
                ((s * 0.887, 1.114, 0.48), 0.003),
            ],
            lambda j, a, o: blend(vermilion, ivory, j * 0.35),
        )
        spine(
            head,
            (s * 0.106, 0.661, 0.625),
            (s * 0.1, -0.127, 0.196),
            0.034,
            vermilion,
            ivory,
        )
        spine(
            head,
            (s * 0.067, 0.707, 0.616),
            (-s * 0.052, -0.115, 0.136),
            0.043,
            ink,
            ivory,
        )
        # Raptorial elbow and separate spring-loaded hammer.
        arm = Piece("Strike" + side, (s * 0.229, 0.558, 0.172), b)
        joint = V((s * 0.555, 0.378, 0.522))
        arc(
            arm,
            [(arm.pivot, 0.093), ((s * 0.455, 0.417, 0.199), 0.115), (joint, 0.086)],
            lambda j, a, o: blend(tide, surf, 0.57 + 0.37 * sin(a)),
            10,
        )
        club = Piece("Hammer" + side, joint, arm)
        club.sweep(
            [
                (joint, 0.084, 0.085),
                ((s * 0.627, 0.456, 0.535), 0.112, 0.09),
                ((s * 0.619, 0.595, 0.626), 0.152, 0.133),
                ((s * 0.554, 0.705, 0.707), 0.158, 0.158),
                ((s * 0.515, 0.76, 0.756), 0.122, 0.11),
                ((s * 0.511, 0.79, 0.78), 0.032, 0.033),
            ],
            lambda j, a, o: blend(
                [ivory, reef, "9e1933", vermilion, "f87329", ivory][j],
                ink,
                0.11 + 0.13 * cos(a * 3),
            ),
            14,
        )
        for j in range(3):
            y = 0.51 + 0.06 * j
            arc(
                club,
                [
                    ((s * 0.545, y, 0.64 + 0.03 * j), 0.009),
                    ((s * 0.637, y + 0.022, 0.718 + 0.03 * j), 0.011),
                    ((s * 0.724, y + 0.026, 0.676 + 0.03 * j), 0.014),
                    ((s * 0.746, y - 0.01, 0.625 + 0.03 * j), 0.005),
                ],
                lambda k, a, _: blend("7b1924", "e69059", 0.35 * k),
                6,
            )
        # Thick calcified fracture face, an opposing hook and cutting vanes.
        arc(
            club,
            [
                ((s * 0.682, 0.47, 0.56), 0.044),
                ((s * 0.727, 0.648, 0.634), 0.066),
                ((s * 0.68, 0.794, 0.708), 0.045),
                ((s * 0.599, 0.896, 0.737), 0.026),
                ((s * 0.505, 0.94, 0.721), 0.002),
            ],
            lambda j, a, o: [reef, tide, vermilion, ivory, pearl][j],
        )
        for j in range(3):
            spine(
                club,
                (s * 0.55, 0.526 + j * 0.061, 0.675 + j * 0.033),
                (-s * 0.145, 0.013, 0.156),
                0.032,
                vermilion,
                ivory,
            )
        for i in range(3):
            z = -0.39 + 0.205 * i
            leg = Piece("Leg" + side + str(i), (s * 0.157, 0.348, z), b)
            arc(
                leg,
                [
                    (leg.pivot, 0.055),
                    ((s * 0.382, 0.311, z - 0.031), 0.048),
                    ((s * 0.51, 0.34, z - 0.096), 0.048),
                ],
                lambda j, a, o: [reef, surf, ivory][j],
                8,
            )
            knee = V((s * 0.51, 0.34, z - 0.096))
            leg.oval("22777a", knee, 0.054, 0.056, 0.062, 8, 1)
            shin = Piece("Ankle" + side + str(i), knee, leg)
            arc(
                shin,
                [
                    (knee, 0.045),
                    ((s * 0.56, 0.132, z - 0.026), 0.032),
                    ((s * 0.543, 0.009, z + 0.115), 0.008),
                ],
                lambda j, a, o: [ivory, vermilion, ink][j],
                8,
            )
    emit("reef_mantis")


class NewtPivot(Piece):
    def build(self):
        self.obj = bpy.data.objects.new(self.name, None)
        bpy.context.collection.objects.link(self.obj)
        self.obj.parent = self.parent.obj
        self.obj.location = xyz(self.pivot - self.parent.pivot)


class NewtLeg(Piece):
    def bend(self, knee, foot):
        incoming = (knee - self.pivot).normalized()
        outgoing = (foot - knee).normalized()
        normal = incoming.cross(outgoing).normalized()
        rings = [
            (self.pivot, 0.097, 0.0, 0.0),
            (self.pivot.lerp(knee, 0.49) + Y * 0.023, 0.116, 0.0, 0.0),
            (knee - incoming * 0.112, 0.092, 0.06, 0.04),
            (knee - incoming * 0.065, 0.078, 0.26, 0.16),
            (knee + (outgoing - incoming) * 0.022, 0.076, 0.5, 0.34),
            (knee + outgoing * 0.065, 0.073, 0.74, 0.53),
            (knee + outgoing * 0.112, 0.077, 0.94, 0.71),
            (knee.lerp(foot, 0.58), 0.074, 1.0, 0.9),
            (foot, 0.051, 1.0, 1.0),
        ]
        self.weights = []
        previous = []
        for center, radius, weight, tint in rings:
            axis = incoming.lerp(outgoing, weight).normalized()
            side = axis.cross(normal)
            ring = []
            for i in range(12):
                angle = tau * i / 12
                radial = normal * cos(angle) + side * sin(angle)
                pigment = blend(char, smoke, 0.57 + 0.32 * sin(angle * 4))
                color = blend(pigment, ember, tint * (0.69 + 0.12 * cos(angle * 3)))
                ring.append(self.vert(center + radial * radius, color))
                self.weights.append(weight)
            if previous:
                for i in range(len(ring)):
                    self.face(0, previous[i - 1], previous[i], ring[i], ring[i - 1])
            else:
                self.face(0, *reversed(ring))
            previous = ring
        self.face(0, *previous)

    def build(self):
        super().build()
        mesh = self.obj.data
        weights = mesh.uv_layers.new(name="KneeWeight")
        for loop in mesh.loops:
            weights.data[loop.index].uv = (self.weights[loop.vertex_index], 0)


def newt():
    # Hot interior glimpsed between overlapping cooled scutes.
    fire = palette[2].node_tree.nodes["Principled BSDF"]
    fire.inputs["Base Color"].default_value = (1, 0.14, 0.002, 1)
    fire.inputs["Emission Color"].default_value = (1, 0.093, 0.003, 1)
    fire.inputs["Emission Strength"].default_value = 1.53
    b = Piece("Beast", (0, 0.365, 0))
    keel(
        b,
        [
            (-0.622, 0.317, 0.131, 0.12),
            (-0.498, 0.336, 0.255, 0.19),
            (-0.297, 0.337, 0.312, 0.239),
            (-0.046, 0.342, 0.328, 0.259),
            (0.185, 0.365, 0.315, 0.255),
            (0.318, 0.369, 0.274, 0.224),
            (0.478, 0.415, 0.22, 0.195),
        ],
        lambda j, a, o: blend(
            char, "9e3621", 0.28 - 0.7 * sin(a * 3) + 0.13 * cos(j * 4)
        ),
        20,
        0,
    )
    for i in range(6):
        z = -0.451 + i * 0.137
        w = 0.306 - 0.32 * z * z
        h = 0.574 - 0.31 * z * z + 0.105 * z
        # A branching molten seam down either flank of the dorsal ridge.
        for s, _ in SIDES:
            arc(
                b,
                [
                    ((s * 0.074, h, z - 0.08), 0.016),
                    ((s * 0.122, h + 0.008, z - 0.018), 0.021),
                    ((s * w * 0.765, h - 0.064, z + 0.023), 0.014),
                    ((s * w * 0.902, h - 0.139, z + 0.045), 0.006),
                ],
                ember,
                6,
                2,
            )
            p = V((s * 0.182, h - 0.079, z))
            b.lock(
                p + Z * 0.09,
                (s * 0.121, -0.037, -0.165),
                (s * 0.72, 1, 0),
                0.095,
                smoke,
                ink,
            )
            for k in range(2):
                top = V((s * (0.055 + 0.102 * k), h + 0.039 - k * 0.027, z + 0.068))
                b.lock(
                    top,
                    (s * 0.092, -0.033, -0.133),
                    (s * 0.3, 1, 0),
                    0.073,
                    "6b4940" if (i + k) % 2 else smoke,
                    char,
                )
            b.oval(ember, (s * w, h - 0.199, z), 0.032, 0.039, 0.064, 7, 0)
        spine(
            b,
            (0, h - 0.015, z),
            (0.018 * sin(i * 4), 0.093 + 0.065 * (i / 6) ** 2, -0.153),
            0.088,
            char,
            "9e6755",
        )
    # Chain pivots follow the narrowing tail; longitudinal sail blazes at the tip.
    parent = b
    for j in range(4):
        z = -0.46 - j * 0.259
        y = [0.346, 0.248, 0.193, 0.206, 0.293][j]
        end = [0.248, 0.193, 0.206, 0.293][j]
        w = [0.23, 0.173, 0.116, 0.067, 0.009][j]
        tip = [0.173, 0.116, 0.067, 0.009][j]
        seg = Piece("Wake" + str(j), (0, y, z), parent)
        keel(
            seg,
            [
                (z - 0.3, end, tip, tip * 0.91),
                (z - 0.191, (y + end) * 0.49, (w + tip) * 0.48, (w + tip) * 0.47),
                (z - 0.072, y, w, w * 0.92),
                (z + 0.057, y, w * 0.81, w * 0.71),
            ],
            lambda k, a, o: blend(char, ember, 0.32 + 0.41 * cos(5 * a) + 0.06 * j),
            12,
            0,
        )
        p = V((0, y + w * 0.56, z - 0.065))
        spine(seg, p, (0, 0.152, -0.244), 0.054, ember, flame)
        arc(
            seg,
            [
                (p + Y * 0.035, 0.017),
                (p + Y * 0.086 - Z * 0.097, 0.02),
                (p + Y * 0.148 - Z * 0.226, 0.002),
            ],
            ember,
            6,
            2,
        )
        for s, _ in SIDES:
            for i in range(3):
                # Seat the root in the varying cross section, including
                # the two rising segments at the end of the tail.
                t = i * 0.32
                width = w + (tip - w) * t
                origin = V(
                    (s * width * 0.41, y + (end - y) * t + width * 0.61, z - 0.09 * i)
                )
                seg.lock(
                    origin,
                    (s * width * 0.5, (end - y) * 0.44 - 0.022, -0.117),
                    (s * 0.4, 0.8, 0),
                    width * 0.44,
                    smoke,
                    char,
                )
        parent = seg
    head = Piece("Mask", (0, 0.412, 0.33), b)
    keel(
        head,
        [
            (0.272, 0.436, 0.161, 0.157),
            (0.456, 0.486, 0.331, 0.235),
            (0.614, 0.51, 0.374, 0.207),
            (0.764, 0.499, 0.328, 0.164),
            (0.875, 0.492, 0.225, 0.105),
            (0.924, 0.472, 0.102, 0.064),
        ],
        lambda j, a, o: blend(char, smoke, 0.34 + 0.33 * cos(6 * a) + 0.17 * sin(j)),
        22,
        0,
    )
    jaw = Piece("Chin", (0, 0.402, 0.451), head)
    keel(
        jaw,
        [
            (0.41, 0.385, 0.236, 0.098),
            (0.597, 0.343, 0.324, 0.121),
            (0.793, 0.353, 0.298, 0.081),
            (0.895, 0.368, 0.176, 0.038),
        ],
        lambda j, a, o: blend(ember, flame, 0.6 - 0.52 * sin(a)),
        16,
    )
    keel(
        jaw,
        [
            (0.521, 0.387, 0.304, 0.032),
            (0.736, 0.408, 0.326, 0.046),
            (0.901, 0.404, 0.189, 0.02),
        ],
        ink,
        16,
    )
    jaw.oval("b82324", (0, 0.449, 0.728), 0.192, 0.028, 0.151, 11, 1)
    arc(
        jaw,
        [
            ((0, 0.427, 0.609), 0.016),
            ((0, 0.471, 0.734), 0.019),
            ((0, 0.465, 0.832), 0.007),
        ],
        ember,
        6,
        2,
    )
    crown = Piece("Crown", (0, 0.626, 0.407), head)
    for s, side in SIDES:
        # Crown spurs and feathered external gills.
        for i in range(3):
            spine(
                crown,
                (s * (0.075 + 0.075 * i), 0.658 - 0.024 * i, 0.516 - i * 0.023),
                (s * (0.104 + 0.061 * i), 0.437 - 0.077 * i, -0.414),
                0.081,
                char,
                flame,
            )
        gill = Piece("Gill" + side, (s * 0.247, 0.496, 0.389), head)
        for i in range(3):
            p = V((s * 0.252, 0.399 + 0.075 * i, 0.446))
            v = V((s * (0.334 - 0.036 * i), 0.053 + 0.121 * i, -0.26))
            spine(gill, p, v, 0.053, ember, flame)
            for j in range(5):
                o = p + v * (0.13 + j * 0.146)
                gill.lock(
                    o,
                    (-s * 0.012, 0.129 - j * 0.012, -0.075),
                    (s * 0.44, 0.18, 1),
                    0.029,
                    flame,
                    ember,
                )
                gill.lock(
                    o,
                    (s * 0.054, -0.046, -0.045),
                    (s * 0.44, 0.18, 1),
                    0.023,
                    flame,
                    ember,
                )
            arc(
                gill,
                [(p, 0.012), (p + v * 0.49 + Y * 0.054, 0.017), (p + v, 0.002)],
                flame,
                6,
                2,
            )
        eyes(head, (s * 0.28, 0.593, 0.769), s, 1.64, "newt")
        for k in range(3):
            p = V((s * (0.176 + k * 0.062), 0.66 - k * 0.006, 0.762 - k * 0.039))
            head.lock(
                p, (s * 0.11, 0.064, -0.136), (s * 0.12, 0.97, 0.34), 0.056, smoke, char
            )
        for k in range(5):
            p = V((s * (0.12 + k * 0.046), 0.506 - 0.008 * k, 0.892 - 0.027 * k))
            head.lock(
                p,
                (s * 0.033, 0.024, -0.068),
                (s * 0.38, 0.24, 0.8),
                0.032,
                "8c4f42",
                char,
            )
        # Broken vermilion line framing the jaw. The lower edge moves with it.
        arc(
            head,
            [
                ((s * 0.02, 0.445, 0.913), 0.009),
                ((s * 0.125, 0.432, 0.907), 0.018),
                ((s * 0.24, 0.419, 0.861), 0.019),
                ((s * 0.303, 0.434, 0.793), 0.017),
                ((s * 0.34, 0.451, 0.703), 0.009),
            ],
            "923f2a",
            7,
            0,
        )
        arc(
            jaw,
            [
                ((s * 0.01, 0.402, 0.9), 0.007),
                ((s * 0.168, 0.409, 0.893), 0.013),
                ((s * 0.296, 0.415, 0.804), 0.019),
                ((s * 0.309, 0.397, 0.694), 0.008),
            ],
            "542538",
            7,
            0,
        )
        spine(
            head,
            (s * 0.165, 0.653, 0.778),
            (s * 0.248, 0.117, -0.237),
            0.064,
            char,
            ember,
        )
        # Warm mottling along the brow and lateral line.
        arc(
            head,
            [
                ((s * 0.087, 0.549, 0.867), 0.013),
                ((s * 0.125, 0.638, 0.774), 0.024),
                ((s * 0.144, 0.684, 0.686), 0.018),
                ((s * 0.203, 0.673, 0.514), 0.011),
            ],
            lambda j, a, o: [smoke, "ad6135", ember, char][j],
        )
        for k in range(5):
            head.oval(
                "cf5023",
                (
                    s * (0.349 - 0.008 * k),
                    0.508 + 0.018 * sin(4 * k),
                    0.621 - 0.032 * k,
                ),
                0.021,
                0.016,
                0.017,
                6,
                0,
            )
        head.oval(ink, (s * 0.116, 0.551, 0.882), 0.033, 0.02, 0.024, 8, 1)
        for j in range(4):
            spine(
                head,
                (s * (0.146 + j * 0.047), 0.428, 0.891 - 0.026 * j),
                (-s * 0.014, -0.059 + 0.007 * j, 0.01),
                0.017,
                "c49166",
                ivory,
            )
        for i in range(2):
            f = i * 2 - 1
            z = 0.262 * f - 0.04
            hip = NewtLeg("Leg" + side + str(i), (s * 0.216, 0.329, z), b)
            knee = V((s * 0.503, 0.231, z - f * 0.112))
            foot = V((s * 0.532, 0.056, z + f * 0.165))
            hip.bend(knee, foot)
            shin = NewtPivot("Ankle" + side + str(i), knee, hip)
            pad = Piece("Pad" + side + str(i), foot, shin)
            pad.oval(ember, foot, 0.09, 0.042, 0.096, 8, 0)
            for j in range(-1, 3):
                u = V((s * (0.035 + 0.079 * j), -0.034, 0.131 - 0.024 * j * j))
                arc(
                    pad,
                    [(foot, 0.032), (foot + u * 0.66, 0.025), (foot + u, 0.017)],
                    lambda j, a, o: [ember, flame, char][j],
                    6,
                    0,
                )
    emit("kiln_newt")


if __name__ == "__main__":
    mantis()
    newt()

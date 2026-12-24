import sys
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))

from nocturnes import Piece as RigidPiece
from nocturnes import V, Y, Z, blend, emit, palette

palette[0].name = "Burnished bay"
palette[1].name = "Bridle brass"
metal = palette[1].node_tree.nodes["Principled BSDF"]
metal.inputs["Roughness"].default_value = 0.48
metal.inputs["Metallic"].default_value = 0.57
palette[3].name = "Oiled calfskin"
rng = Random(419)
sides = ((-1, "L"), (1, "R"))
mahogany, copper, shadow = "602719", "934427", "381f21"
black, mane, gleam = "16131b", "281e22", "594139"
leather, edge, stitching = "482522", "99502a", "e0ad64"
cream, linen, brass = "f0ddbc", "c7b89b", "dba650"
teal, lake, foam = "195368", "103347", "6eb4b2"


class Piece(RigidPiece):
    profile = None
    influence = None

    def sweep(self, rows, shade, n=12, m=0, straight=None):
        upper = self.name.startswith(("Shoulder", "Stifle"))
        lower = self.name.startswith(("Knee", "Hock"))
        if not (upper or lower) or self.profile or m or straight != Y:
            return super().sweep(rows, shade, n, m, straight)
        start = len(self.vertices)
        face = len(self.faces)
        super().sweep(rows, shade, n, m, straight)
        self.profile = [
            (V(point), w, d, self.shades[start + j * n : start + (j + 1) * n])
            for j, (point, w, d) in enumerate(rows)
        ]
        del self.vertices[start:]
        del self.shades[start:]
        del self.faces[face:]
        del self.slots[face:]
        if lower:
            self.parent.join_leg(self)

    def join_leg(self, joint):
        center = joint.pivot
        bottom = joint.profile
        top = self.profile
        below = [row for row in bottom if row[0].y < center.y - 0.038]
        above = [row for row in top if row[0].y > center.y + 0.038]
        low, high = below[-1], above[0]
        rim = [
            min(profile, key=lambda row: abs(row[0].y - center.y))
            for profile in (bottom, top)
        ]
        width = max(row[1] for row in rim)
        depth = max(row[2] for row in rim)
        n = max(len(low[3]), len(high[3]))

        def sample(row, i):
            colors = row[3]
            return colors[round(i * len(colors) / n) % len(colors)]

        rings = list(below)
        for t in [-0.032, 0.0, 0.032]:
            edge = low if t < 0 else high
            ratio = abs(t / (edge[0].y - center.y))
            point = center.lerp(edge[0], ratio)
            chord = high[0] - low[0]
            axis = low[0] + chord * ((point.y - low[0].y) / chord.y)
            point.z += (axis.z - point.z) * 0.32 * (1.0 - ratio)
            w = width + (edge[1] - width) * ratio
            d = depth + (edge[2] - depth) * ratio
            colors = [
                blend(sample(low, i), sample(high, i), 0.5 + t * 8) for i in range(n)
            ]
            rings.append((point, w, d, colors))
        rings.extend(above)

        def pigment(j, angle, point):
            return sample(rings[j], round(angle * n / tau))

        start = len(self.vertices)
        super().sweep([row[:3] for row in rings], pigment, n, 0, Y)
        self.influence = {}
        spread = min(0.19, max(0.13, 1.8 * depth))
        for j, row in enumerate(rings):
            t = max(0.0, min(1.0, 0.5 + (center.y - row[0].y) / (2 * spread)))
            for k in range(n):
                self.influence[start + j * n + k] = t * t * (3 - 2 * t)

    def build(self):
        super().build()
        if self.influence:
            mesh = self.obj.data
            layer = mesh.uv_layers.new(name="Leg bend")
            for loop in mesh.loops:
                weight = self.influence.get(loop.vertex_index, 0.0)
                layer.data[loop.index].uv = (weight, 0.0)


def cord(part, color, path, r=0.009, mat=3, n=6):
    part.sweep([(p, r, r) for p in path], color, n, mat)


def bead(part, color, p, r):
    part.oval(color, p, r, r, r, 7, 1)


def ring(part, center, radius, r=0.005):
    x, y, z = center
    cord(
        part,
        brass,
        [
            (x, y + cos(i * tau / 14) * radius, z + sin(i * tau / 14) * radius)
            for i in range(15)
        ],
        r,
        1,
    )


def coat(j, a, p):
    light = 0.22 + 0.41 * (p.y - 0.91) + 0.17 * sin(3 * a + p.z * 6)
    base = blend(mahogany, copper, light)
    return blend(base, shadow, max(0.0, 1.22 - p.y) * 1.12) * rng.uniform(0.94, 1.05)


def trunk():
    horse = Piece("Barrel", (0, 1.11, 0))
    rows = [
        (-0.978, 1.18, 0.083, 0.107),
        (-0.939, 1.19, 0.205, 0.200),
        (-0.847, 1.197, 0.293, 0.279),
        (-0.713, 1.202, 0.338, 0.324),
        (-0.56, 1.19, 0.341, 0.330),
        (-0.406, 1.165, 0.302, 0.310),
        (-0.275, 1.128, 0.292, 0.295),
        (-0.131, 1.087, 0.319, 0.323),
        (0.037, 1.082, 0.347, 0.344),
        (0.215, 1.114, 0.351, 0.375),
        (0.368, 1.153, 0.322, 0.41),
        (0.509, 1.169, 0.288, 0.410),
        (0.628, 1.141, 0.237, 0.324),
        (0.728, 1.12, 0.164, 0.251),
        (0.782, 1.125, 0.089, 0.152),
        (0.80, 1.125, 0.031, 0.067),
    ]
    horse.sweep([((0, y, z), w, h) for z, y, w, h in rows], coat, 28, 0, Z)
    for s, _ in sides:
        horse.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.167, 0.924, 0.466, 0.125, 0.147),
                    (0.175, 1.067, 0.525, 0.165, 0.208),
                    (0.168, 1.22, 0.536, 0.153, 0.192),
                    (0.154, 1.36, 0.426, 0.146, 0.179),
                    (0.115, 1.49, 0.367, 0.105, 0.108),
                    (0.085, 1.533, 0.36, 0.047, 0.049),
                ]
            ],
            coat,
            16,
            0,
            Y,
        )
    return horse


def neck_and_mane(body):
    neck = Piece("Crest", (0, 1.3, 0.48), body)
    neck.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (1.15, 0.568, 0.212, 0.21),
                (1.294, 0.576, 0.237, 0.29),
                (1.456, 0.599, 0.215, 0.301),
                (1.588, 0.647, 0.181, 0.275),
                (1.738, 0.731, 0.153, 0.243),
                (1.874, 0.813, 0.144, 0.204),
                (1.991, 0.887, 0.135, 0.172),
                (2.065, 0.983, 0.12, 0.124),
                (2.105, 0.998, 0.075, 0.076),
            ]
        ],
        coat,
        22,
        0,
        Y,
    )
    for s, _ in sides:
        neck.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.152, 1.313, 0.707, 0.034, 0.053),
                    (0.161, 1.452, 0.725, 0.058, 0.117),
                    (0.136, 1.588, 0.782, 0.044, 0.110),
                    (0.118, 1.738, 0.864, 0.035, 0.09),
                    (0.098, 1.877, 0.975, 0.024, 0.041),
                ]
            ],
            coat,
            11,
            0,
            Y,
        )
    spine = [
        (1.52, 0.30, 0.072),
        (1.618, 0.363, 0.099),
        (1.773, 0.459, 0.103),
        (1.927, 0.591, 0.096),
        (2.046, 0.724, 0.083),
        (2.116, 0.839, 0.083),
        (2.142, 0.968, 0.052),
    ]
    neck.sweep([((0, y, z), w, 0.071) for y, z, w in spine], mane, 14)
    for i in range(47):
        q = i / 47 * (len(spine) - 1)
        k = int(q)
        y, z, w = [a + (b - a) * (q - k) for a, b in zip(spine[k], spine[k + 1])]
        s = 1 if i % 3 else -1
        length = 0.171 + 0.121 * sin(pi * i / 47) + rng.uniform(-0.035, 0.035)
        start = V((s * w * 0.43, y + 0.024, z - 0.039))
        flow = V((s * (w + 0.033), -length, 0.065 * sin(q) - 0.038))
        neck.lock(
            start,
            flow,
            (s, 0.33, -0.14),
            rng.uniform(0.044, 0.062),
            rng.choice([gleam, "392629", "443336"]),
            black,
        )
    return neck


def head_and_bridle(neck):
    head = Piece("Poll", (0, 1.978, 1.013), neck)
    rows = [
        (2.094, 0.928, 0.069, 0.078),
        (2.067, 1.014, 0.139, 0.163),
        (1.989, 1.108, 0.153, 0.182),
        (1.901, 1.199, 0.143, 0.16),
        (1.828, 1.283, 0.115, 0.131),
        (1.748, 1.365, 0.099, 0.109),
        (1.667, 1.439, 0.108, 0.104),
        (1.618, 1.472, 0.113, 0.097),
        (1.578, 1.501, 0.097, 0.066),
        (1.555, 1.519, 0.062, 0.039),
    ]

    def face(j, a, p):
        tone = blend(mahogany, copper, 0.38 + 0.41 * sin(a))
        if j >= 6:
            tone = blend(tone, "392929", min(1, (j - 5) * 0.47))
        if sin(a) > 0.68 and abs(p.x) < (0.043 if j in [1, 2] else 0.022):
            return cream
        return tone

    head.sweep([((0, y, z), w, d) for y, z, w, d in rows], face, 24)
    for s, side in sides:
        head.oval(mahogany, (s * 0.092, 1.883, 1.079), 0.086, 0.143, 0.132, 14)
        head.oval(shadow, (s * 0.146, 2.018, 1.175), 0.024, 0.045, 0.062, 10)
        head.oval(black, (s * 0.161, 2.015, 1.19), 0.024, 0.032, 0.047, 12, 0)
        head.oval("724427", (s * 0.179, 2.011, 1.195), 0.008, 0.019, 0.028, 9, 0)
        head.oval("090a11", (s * 0.185, 2.013, 1.197), 0.005, 0.011, 0.022, 8, 0)
        bead(head, cream, (s * 0.189, 2.024, 1.207), 0.006)
        cord(
            head,
            copper,
            [
                (s * 0.148, 2.04, 1.131),
                (s * 0.169, 2.058, 1.182),
                (s * 0.143, 2.04, 1.244),
            ],
            0.011,
            0,
        )
        head.oval(black, (s * 0.088, 1.674, 1.515), 0.027, 0.037, 0.025, 10)
        cord(
            head,
            "624139",
            [
                (s * 0.101, 1.637, 1.517),
                (s * 0.115, 1.671, 1.525),
                (s * 0.10, 1.699, 1.52),
                (s * 0.08, 1.697, 1.532),
            ],
            0.008,
            0,
        )
        cord(
            head,
            black,
            [
                (s * 0.078, 1.63, 1.385),
                (s * 0.10, 1.589, 1.458),
                (s * 0.088, 1.566, 1.51),
                (0, 1.553, 1.549),
            ],
            0.006,
            0,
        )
        ear = Piece("Ear" + side, (s * 0.089, 2.118, 1.008), head)
        ear.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.081, 2.063, 0.998, 0.037, 0.044),
                    (0.102, 2.165, 0.993, 0.056, 0.051),
                    (0.116, 2.24, 1.00, 0.049, 0.035),
                    (0.121, 2.302, 1.022, 0.027, 0.019),
                    (0.129, 2.337, 1.048, 0.004, 0.004),
                ]
            ],
            lambda j, a, p: blend(mahogany, black, 0.16 + 0.22 * j),
            11,
            0,
            Y,
        )
        ear.sweep(
            [
                ((s * x, y, z), w, 0.008)
                for x, y, z, w in [
                    (0.102, 2.158, 1.04, 0.011),
                    (0.115, 2.207, 1.035, 0.035),
                    (0.125, 2.267, 1.035, 0.021),
                    (0.128, 2.303, 1.041, 0.003),
                ]
            ],
            "b16b55",
            7,
            0,
            Y,
        )
        for i in range(6):
            k = i / 5
            head.lock(
                (s * 0.034 * k, 2.155, 1.036 + k * 0.041),
                (s * 0.071 * k, -0.107 - k * 0.056, 0.162),
                (s * 0.31, 0.73, 1.0),
                0.035,
                gleam,
                black,
            )
        cheek = [
            (s * 0.096, 2.15, 0.923),
            (s * 0.158, 2.056, 1.002),
            (s * 0.185, 1.941, 1.08),
            (s * 0.159, 1.86, 1.207),
            (s * 0.113, 1.763, 1.324),
            (s * 0.11, 1.668, 1.367),
        ]
        cord(head, leather, cheek, 0.019)
        cord(head, edge, [(x + s * 0.018, y, z) for x, y, z in cheek], 0.004)
        ring(head, cheek[-1], 0.041, 0.008)
        for x, y, z in cheek[1:5]:
            bead(head, brass, (x + s * 0.019, y, z), 0.011)
        cord(
            head,
            leather,
            [
                (s * 0.11, 1.706, 1.371),
                (s * 0.11, 1.759, 1.424),
                (s * 0.072, 1.794, 1.454),
                (0, 1.811, 1.46),
            ],
            0.021,
        )
        cord(
            head,
            edge,
            [
                (s * 0.125, 1.706, 1.371),
                (s * 0.125, 1.755, 1.424),
                (s * 0.080, 1.80, 1.466),
                (0, 1.82, 1.475),
            ],
            0.006,
        )
        cord(
            head,
            leather,
            [
                (s * 0.153, 2.055, 1.034),
                (s * 0.15, 2.092, 1.137),
                (s * 0.087, 2.137, 1.172),
                (0, 2.143, 1.19),
            ],
            0.017,
        )
        rein = [
            (s * 0.121, 1.664, 1.365),
            (s * 0.18, 1.617, 1.145),
            (s * 0.238, 1.604, 0.882),
            (s * 0.242, 1.684, 0.603),
            (s * 0.246, 1.842, 0.368),
            (s * 0.132, 1.733, 0.354),
            (s * 0.066, 1.698, 0.336),
            (0, 1.686, 0.33),
        ]
        cord(neck, leather, rein, 0.012)
        cord(neck, edge, [(x + s * 0.009 if x else 0, y + 0.006, z) for x, y, z in rein], 0.004)
    bead(head, brass, (0, 2.144, 1.207), 0.028)


def leg(body, s, side, front):
    x = s * (0.187 if front else 0.194)
    if front:
        upper = Piece("Shoulder" + side, (x, 1.185, 0.492), body)
        rows = [
            (0.532, 0.501, 0.045, 0.052),
            (0.574, 0.502, 0.061, 0.067),
            (0.66, 0.49, 0.064, 0.079),
            (0.779, 0.454, 0.083, 0.111),
            (0.866, 0.446, 0.099, 0.133),
            (0.948, 0.483, 0.127, 0.179),
            (1.058, 0.502, 0.144, 0.186),
            (1.173, 0.486, 0.136, 0.158),
            (1.264, 0.445, 0.096, 0.129),
        ]
        parent = upper
        joint = (x, 0.557, 0.505)
        shin_name = "Knee"
        hoof_name = "Front"
        ankle = 0.462
    else:
        upper = Piece("Haunch" + side, (x, 1.189, -0.62), body)
        rows = [
            (0.764, -0.446, 0.068, 0.076),
            (0.827, -0.466, 0.094, 0.119),
            (0.939, -0.515, 0.115, 0.205),
            (1.038, -0.571, 0.143, 0.244),
            (1.166, -0.626, 0.162, 0.255),
            (1.272, -0.653, 0.157, 0.237),
            (1.375, -0.681, 0.123, 0.186),
            (1.435, -0.68, 0.086, 0.11),
        ]
        parent = Piece("Stifle" + side, (x, 0.841, -0.451), upper)
        parent.sweep(
            [
                ((x, y, z), w, d)
                for y, z, w, d in [
                    (0.46, -0.716, 0.048, 0.048),
                    (0.527, -0.709, 0.068, 0.07),
                    (0.611, -0.65, 0.08, 0.106),
                    (0.729, -0.537, 0.107, 0.144),
                    (0.821, -0.477, 0.107, 0.142),
                    (0.918, -0.464, 0.091, 0.114),
                ]
            ],
            lambda j, a, p: blend(shadow, mahogany, j * 0.19),
            14,
            0,
            Y,
        )
        joint = (x, 0.518, -0.709)
        shin_name = "Hock"
        hoof_name = "Hind"
        ankle = -0.664
    upper.sweep(
        [((x, y, z), w, d) for y, z, w, d in rows],
        lambda j, a, p: blend(coat(j, a, p), black, 0.8 * max(0, 1.0 - j / 4)),
        17,
        0,
        Y,
    )
    shin = Piece(shin_name + side, joint, parent)
    hoof = Piece(hoof_name + side, (x, 0.166, ankle), shin)
    sock = (front and s < 0) or (not front and s > 0)
    shin.sweep(
        [
            ((x, y, ankle + (joint[2] - ankle) * k), w, d)
            for y, k, w, d in [
                (0.119, 0, 0.041, 0.044),
                (0.158, 0, 0.052, 0.059),
                (0.194, 0.019, 0.048, 0.049),
                (0.235, 0.13, 0.037, 0.045),
                (0.276, 0.28, 0.035, 0.041),
                (0.36, 0.50, 0.036, 0.043),
                (joint[1] - 0.074, 0.92, 0.043, 0.049),
                (joint[1] - 0.014, 1.0, 0.059, 0.067),
                (joint[1] + 0.046, 1.0, 0.051, 0.059),
            ]
        ],
        lambda j, a, p: (
            blend(linen, cream, 0.5 + 0.4 * cos(a))
            if sock and j < 4
            else blend(black, shadow, 0.5 + 0.35 * cos(a))
        ),
        12,
        0,
        Y,
    )
    hoof.sweep(
        [
            ((x, y, ankle + z), w, d)
            for y, z, w, d in [
                (0.047, 0.054, 0.059, 0.069),
                (0.087, 0.046, 0.051, 0.062),
                (0.112, 0.037, 0.042, 0.046),
                (0.166, 0.0, 0.043, 0.05),
            ]
        ],
        cream if sock else mane,
        13,
        0,
        Y,
    )
    hoof.sweep(
        [
            ((x, y, ankle + z), w, d)
            for y, z, w, d in [
                (0, 0.063, 0.068, 0.087),
                (0.011, 0.065, 0.071, 0.09),
                (0.03, 0.061, 0.069, 0.087),
                (0.078, 0.043, 0.057, 0.071),
                (0.09, 0.038, 0.053, 0.059),
            ]
        ],
        lambda j, a, p: ["1a1820", "4c4140", "644e43", "433637", mane][j],
        14,
        3,
        Y,
    )


def dock(body):
    root = Piece("Dock", (0, 1.35, -0.886), body)
    root.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (1.392, -0.832, 0.049, 0.073),
                (1.337, -0.935, 0.085, 0.102),
                (1.235, -1.028, 0.109, 0.106),
                (1.083, -1.099, 0.116, 0.116),
                (0.955, -1.125, 0.108, 0.092),
                (0.88, -1.137, 0.111, 0.092),
            ]
        ],
        lambda j, a, p: blend(black, mane, 0.61 + 0.33 * cos(6 * a)),
        16,
    )
    tail = Piece("Switch", (0, 0.938, -1.128), root)
    for i in range(13):
        a = i * tau / 13
        stop = rng.uniform(0.19, 0.375)

        def strand(t, a=a, stop=stop):
            radius = 0.068 + 0.022 * sin(t * pi)
            return (
                radius * cos(a) + 0.023 * sin(t * 6),
                1.013 * (1 - t) + stop * t,
                -1.128 + radius * sin(a) - 0.158 * t - 0.035 * sin(t * 5),
            )

        tail.sweep(
            [
                (strand(t), w, w * 0.74)
                for t, w in [
                    (0, 0.052),
                    (0.17, 0.062),
                    (0.36, 0.072),
                    (0.62, 0.059),
                    (0.85, 0.033),
                    (1, 0.003),
                ]
            ],
            lambda j, b, p, a=a: blend(black, "503338", 0.29 + 0.27 * cos(a * 5 + b)),
            7,
        )


def tack(body):
    saddle = Piece("Saddle", (0, 1.50, -0.12), body)

    def drape(q, u, thickness=0):
        z = -0.51 + 0.762 * u + 0.037 * q * q * sin(pi * u)
        a = q * (1.839 - 0.25 * abs(u * 2 - 1) ** 4)
        width = 0.352 + 0.034 * sin(u * pi * 0.72)
        end = 0.073 * abs(2 * u - 1) ** 2
        height = 1.083 + end + 0.023 * u
        return V(
            ((width + thickness) * sin(a), height + (0.373 + thickness) * cos(a), z)
        )

    for s, _ in sides:
        rows = []
        for i in range(15):
            q = s * i / 14
            row = []
            for j in range(23):
                u = j / 22
                seam = 0.004 * cos((i + j) * pi * 0.77)
                color = blend(lake, teal, 0.46 + 0.36 * cos((i - j) * pi * 0.49))
                if i in [12, 14] or j in [0, 22]:
                    color = brass
                if i == 13 or j in [1, 21]:
                    color = lake
                row.append(saddle.vert(drape(q, u, seam), color))
            if i:
                for k in range(1, len(row)):
                    quad = (rows[k - 1], rows[k], row[k], row[k - 1])
                    saddle.face(0, *(quad if s > 0 else reversed(quad)))
            rows = row
        cord(
            saddle,
            edge,
            [drape(s * k / 12, 0, 0.004) for k in range(13)]
            + [drape(s, k / 16, 0.004) for k in range(1, 17)]
            + [drape(s * k / 12, 1, 0.004) for k in reversed(range(12))],
            0.013,
        )
        for i in range(7):
            u = 0.19 + i * 0.105
            points = [
                drape(s * q, u + du, 0.009)
                for q, du in [
                    (0.79, 0),
                    (0.85, 0.049),
                    (0.91, 0),
                    (0.85, -0.049),
                    (0.79, 0),
                ]
            ]
            cord(saddle, foam, points, 0.006, 0, 5)
        for z in [0.058, 0.114]:
            path = [
                (s * 0.22, 1.399, z),
                (s * 0.342, 1.324, z),
                (s * 0.378, 1.20, z),
                (s * 0.391, 1.072, z),
                (s * 0.341, 0.931, z),
                (s * 0.226, 0.806, z),
                (s * 0.08, 0.747, z),
                (0, 0.731, z),
            ]
            cord(saddle, leather, path, 0.029)
            cord(saddle, edge, [(x + s * 0.024, y, z) for x, y, z in path], 0.006)
        for inset in [-0.019, 0.019]:
            cord(
                saddle,
                leather,
                [
                    (s * 0.17, 1.461, -0.139 + inset),
                    (s * 0.314, 1.367, -0.074 + inset),
                    (s * 0.391, 1.225, 0.043 + inset),
                    (s * 0.433, 1.139, 0.103 + inset),
                ],
                0.02,
            )
        ring(saddle, (s * 0.432, 1.126, 0.113), 0.03)
        cord(
            saddle,
            brass,
            [
                (s * 0.433, 1.115, 0.115),
                (s * 0.349, 1.071, 0.115),
                (s * 0.337, 0.911, 0.115),
                (s * 0.532, 0.911, 0.115),
                (s * 0.518, 1.071, 0.115),
                (s * 0.433, 1.115, 0.115),
            ],
            0.011,
            1,
        )
        saddle.oval(brass, (s * 0.434, 0.911, 0.115), 0.11, 0.012, 0.047, 12, 1)
        for i in range(4):
            bead(
                saddle,
                stitching,
                (s * (0.41 + 0.011 * i), 1.24 - 0.025 * i, 0.018 + 0.017 * i),
                0.007,
            )
        for j in range(2):
            ring(saddle, (s * 0.34, 1.323, 0.102 - 0.36 * j), 0.027, 0.005)
        saddle.oval(leather, (s * 0.351, 1.247, -0.371), 0.062, 0.129, 0.119, 12, 3)
        saddle.oval(edge, (s * 0.372, 1.305, -0.378), 0.048, 0.07, 0.123, 12, 3)
        cord(
            saddle,
            leather,
            [
                (s * 0.42, 1.33, -0.379),
                (s * 0.424, 1.229, -0.379),
                (s * 0.405, 1.169, -0.379),
            ],
            0.018,
        )
        bead(saddle, brass, (s * 0.439, 1.253, -0.379), 0.016)
    saddle.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (-0.428, 1.491, 0.179, 0.067),
                (-0.38, 1.495, 0.254, 0.094),
                (-0.309, 1.451, 0.251, 0.089),
                (-0.18, 1.434, 0.224, 0.071),
                (-0.069, 1.426, 0.206, 0.073),
                (0.012, 1.441, 0.186, 0.078),
                (0.105, 1.483, 0.172, 0.083),
                (0.161, 1.483, 0.176, 0.042),
            ]
        ],
        lambda j, a, p: blend(leather, edge, 0.20 + 0.26 * sin(a)),
        18,
        3,
        Z,
    )
    for s, _ in sides:
        saddle.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.32, 1.171, -0.091, 0.023, 0.073),
                    (0.365, 1.217, -0.087, 0.03, 0.113),
                    (0.337, 1.279, -0.104, 0.052, 0.145),
                    (0.279, 1.375, -0.106, 0.066, 0.194),
                    (0.19, 1.439, -0.132, 0.089, 0.213),
                    (0.138, 1.475, -0.144, 0.072, 0.15),
                ]
            ],
            lambda j, a, p: blend(leather, edge, 0.06 + 0.41 * abs(cos(a))),
            14,
            3,
            Y,
        )
        cord(
            saddle,
            edge,
            [
                (s * x, y, z)
                for x, y, z in [
                    (0.18, 1.471, -0.33),
                    (0.285, 1.405, -0.289),
                    (0.36, 1.307, -0.261),
                    (0.384, 1.235, -0.20),
                    (0.395, 1.205, -0.071),
                    (0.378, 1.274, 0.049),
                    (0.279, 1.39, 0.083),
                    (0.181, 1.491, 0.069),
                ]
            ],
            0.011,
        )
    for z, y, w in [(-0.37, 1.59, 0.252), (0.085, 1.563, 0.191)]:
        cord(
            saddle,
            edge,
            [
                (w * sin(a * 0.13), y - 0.114 * (1.0 - cos(a * 0.13)), z)
                for a in range(-12, 13)
            ],
            0.019,
        )
    saddle.sweep(
        [
            ((x, 1.525, -0.536), r, r * 0.88)
            for x, r in [
                (-0.343, 0.068),
                (-0.312, 0.102),
                (-0.225, 0.102),
                (-0.078, 0.109),
                (0.082, 0.109),
                (0.248, 0.10),
                (0.312, 0.102),
                (0.343, 0.066),
            ]
        ],
        lake,
        16,
    )
    for x in [-0.257, -0.224, 0.224, 0.257]:
        cord(
            saddle,
            edge,
            [
                (
                    x,
                    1.525 + 0.109 * cos(a * tau / 16),
                    -0.536 + 0.095 * sin(a * tau / 16),
                )
                for a in range(17)
            ],
            0.014,
        )
        bead(saddle, brass, (x, 1.572, -0.628), 0.012)


def bay():
    body = trunk()
    neck = neck_and_mane(body)
    head_and_bridle(neck)
    for s, side in sides:
        leg(body, s, side, True)
        leg(body, s, side, False)
    dock(body)
    tack(body)
    emit("mount_bay")


fleece, wool, ash, root = "e2d2ad", "bca27d", "776557", "4e4543"
flint, slate, hoof_black = "38383d", "545057", "171725"
umber, amber, ivory = "613e2c", "b5814a", "f8ddab"
claret, ruby, trim = "631e28", "a43a31", "f2bb62"


def wool_tone(j, a, p):
    light = (
        0.44 + 0.82 * (p.y - 1.08) + 0.13 * sin(5 * a + j * 0.82) + 0.054 * sin(13 * a)
    )
    return blend(ash, fleece, light) * rng.uniform(0.91, 1.07)


def fleece_layers(part, rows):
    for z, y, w, h, length in rows:
        for i in range(19):
            angle = (i + 0.27) * tau / 19
            x = w * cos(angle)
            outside = V((cos(angle), sin(angle), -0.25))
            start = V((x, y + h * sin(angle), z))
            direction = V(
                (0.021 * cos(angle), -length * (0.4 - 0.25 * sin(angle)), -length)
            )
            direction *= rng.uniform(0.76, 1.15)
            color = blend(
                ash, fleece, 0.62 + 0.28 * sin(angle) + rng.uniform(-0.16, 0.23)
            )
            part.lock(start, direction, outside, rng.uniform(0.051, 0.084), color, ash)


def ram_body():
    body = Piece("Barrel", (0, 0.939, 0))
    body.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (-0.822, 1.011, 0.085, 0.141),
                (-0.778, 1.005, 0.217, 0.248),
                (-0.673, 0.987, 0.34, 0.326),
                (-0.541, 0.972, 0.396, 0.372),
                (-0.415, 0.955, 0.392, 0.353),
                (-0.309, 0.933, 0.375, 0.326),
                (-0.156, 0.91, 0.379, 0.331),
                (0.009, 0.889, 0.399, 0.36),
                (0.156, 0.91, 0.408, 0.388),
                (0.275, 0.951, 0.395, 0.404),
                (0.415, 0.976, 0.359, 0.433),
                (0.52, 1.023, 0.345, 0.416),
                (0.616, 1.053, 0.301, 0.326),
                (0.717, 1.103, 0.232, 0.234),
                (0.803, 1.16, 0.148, 0.122),
            ]
        ],
        wool_tone,
        24,
        0,
        Z,
    )
    fleece_layers(
        body,
        [
            (-0.486, 0.958, 0.39, 0.377, 0.165),
            (-0.564, 0.965, 0.385, 0.374, 0.171),
            (-0.655, 0.981, 0.359, 0.341, 0.162),
            (-0.726, 0.973, 0.301, 0.287, 0.128),
        ],
    )
    dock = Piece("Dock", (0, 1.161, -0.738), body)
    dock.sweep(
        [
            ((0, y, z), w, d)
            for y, z, w, d in [
                (1.22, -0.722, 0.066, 0.07),
                (1.165, -0.806, 0.093, 0.087),
                (1.076, -0.857, 0.117, 0.084),
                (0.989, -0.884, 0.092, 0.082),
            ]
        ],
        wool_tone,
        12,
    )
    tuft = Piece("Switch", (0, 1.02, -0.863), dock)
    for i in range(14):
        a = i * tau / 14
        tuft.lock(
            (0.071 * cos(a), 1.078, -0.881 + 0.061 * sin(a)),
            (0.044 * cos(a), rng.uniform(-0.27, -0.165), -0.043 + 0.047 * sin(a)),
            (cos(a), 0.15, sin(a)),
            0.059,
            blend(linen, wool, rng.random()),
            ash,
        )
    return body


def ram_horn(head, side):
    previous = None
    for j in range(83):
        t = j / 82
        angle = -0.55 + t * 5.61
        radius = 0.312 - 0.092 * t + 0.026 * sin(pi * t)
        x = 0.134 + 0.396 * t**0.58
        y = 1.468 + cos(angle) * radius
        z = 0.994 - sin(angle) * radius
        center = V((side * x, y, z))
        radial = V((0, cos(angle), -sin(angle)))
        girth = (0.138 - 0.068 * t - 0.066 * t**5) * (0.918 if j % 3 == 0 else 1.0)
        row = []
        band = j in [20, 21, 22, 59, 60]
        for k in range(14):
            a = tau * k / 14
            ridge = 1.0 + 0.055 * cos(a * 3)
            section = (
                (V((side * 0.91, 0, 0)) * cos(a) + radial * sin(a)) * girth * ridge
            )
            shade = blend(umber, ivory, 0.18 + 0.61 * t + 0.084 * sin(a * 4))
            if j % 3 == 0:
                shade *= 0.67
            if band:
                shade = blend(amber, trim, 0.45 + 0.38 * cos(a * 7))
                section *= 1.04
            row.append(head.vert(center + section, shade))
        if previous:
            for k in range(14):
                quad = (previous[k - 1], previous[k], row[k], row[k - 1])
                head.face(1 if band else 3, *(reversed(quad) if side > 0 else quad))
        previous = row


def ram_head(body):
    neck = Piece("Crest", (0, 1.171, 0.43), body)
    neck.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (0.24, 1.127, 0.215, 0.235),
                (0.354, 1.141, 0.315, 0.279),
                (0.463, 1.159, 0.402, 0.383),
                (0.578, 1.183, 0.411, 0.43),
                (0.666, 1.221, 0.372, 0.409),
                (0.769, 1.268, 0.332, 0.356),
                (0.853, 1.334, 0.276, 0.264),
                (0.95, 1.418, 0.204, 0.213),
            ]
        ],
        wool_tone,
        22,
        0,
        Z,
    )
    fleece_layers(
        neck,
        [
            (0.499, 1.141, 0.412, 0.413, 0.183),
            (0.584, 1.187, 0.434, 0.452, 0.196),
            (0.683, 1.217, 0.412, 0.439, 0.18),
            (0.775, 1.256, 0.363, 0.387, 0.154),
            (0.845, 1.31, 0.301, 0.327, 0.146),
        ],
    )
    for i in range(19):
        angle = tau * (0.31 + 0.38 * i / 18)
        start = V((0.342 * cos(angle), 1.201 + 0.18 * sin(angle), 0.78))
        flow = (0.017 * cos(angle), rng.uniform(-0.21, -0.36), -0.049)
        neck.lock(
            start,
            flow,
            (cos(angle), 0, 1),
            0.082,
            blend(cream, wool, rng.random()),
            ash,
        )
    head = Piece("Poll", (0, 1.408, 0.908), neck)
    rows = [
        (0.827, 1.47, 0.149, 0.147),
        (0.902, 1.48, 0.224, 0.236),
        (0.991, 1.495, 0.257, 0.275),
        (1.082, 1.501, 0.251, 0.261),
        (1.16, 1.465, 0.228, 0.235),
        (1.217, 1.429, 0.202, 0.217),
        (1.298, 1.348, 0.155, 0.188),
        (1.355, 1.294, 0.134, 0.158),
        (1.412, 1.245, 0.119, 0.116),
        (1.45, 1.243, 0.098, 0.073),
        (1.471, 1.238, 0.054, 0.051),
    ]

    def mask(j, a, p):
        if j >= 8:
            return blend(flint, black, 0.23 + 0.38 * cos(a * 3))
        if sin(a) > 0.19 and abs(p.x) < 0.046 + 0.018 * sin(j * 3):
            return cream
        return blend(flint, ash, 0.35 + 0.27 * sin(a) + 0.194 * cos(a * 4))

    head.sweep([((0, y, z), w, d) for z, y, w, d in rows], mask, 24, 0, Z)
    head.oval(flint, (0, 1.173, 1.359), 0.116, 0.064, 0.111, 14)
    for s, label in sides:
        ram_horn(head, s)
        ear = Piece("Ear" + label, (s * 0.221, 1.526, 1.009), head)
        ear.sweep(
            [
                ((s * x, y, z), w, d)
                for x, y, z, w, d in [
                    (0.191, 1.541, 1.033, 0.056, 0.052),
                    (0.303, 1.54, 1.10, 0.086, 0.072),
                    (0.385, 1.519, 1.166, 0.08, 0.058),
                    (0.455, 1.517, 1.213, 0.044, 0.027),
                    (0.49, 1.521, 1.22, 0.006, 0.004),
                ]
            ],
            ash,
            11,
        )
        ear.oval("af7359", (s * 0.373, 1.532, 1.213), 0.047, 0.031, 0.019, 8)
        head.oval(ash, (s * 0.188, 1.543, 1.181), 0.06, 0.068, 0.079, 12)
        head.oval(hoof_black, (s * 0.202, 1.531, 1.212), 0.053, 0.043, 0.052, 12)
        head.oval("d9a153", (s * 0.24, 1.536, 1.232), 0.018, 0.026, 0.037, 11)
        head.oval(black, (s * 0.256, 1.537, 1.238), 0.008, 0.009, 0.031, 10)
        bead(head, cream, (s * 0.258, 1.547, 1.252), 0.006)
        cord(
            head,
            wool,
            [
                (s * 0.204, 1.583, 1.121),
                (s * 0.242, 1.583, 1.20),
                (s * 0.193, 1.576, 1.257),
            ],
            0.018,
            0,
        )
        head.oval(black, (s * 0.066, 1.258, 1.448), 0.038, 0.023, 0.021, 11)
        cord(
            head,
            black,
            [(0, 1.215, 1.469), (s * 0.077, 1.202, 1.434), (s * 0.117, 1.198, 1.362)],
            0.007,
            0,
        )
        for k in range(10):
            x = 0.025 + 0.131 * k / 10
            head.lock(
                (s * x, 1.712, 1.085),
                (s * 0.044, -rng.uniform(0.078, 0.123), 0.109),
                (s * 0.23, 0.72, 1.0),
                0.036,
                cream,
                wool,
            )
        for k in range(13):
            x = rng.uniform(0.007, 0.146)
            head.lock(
                (s * x, 1.252, 1.253 + (0.141 - x) * 0.53),
                (s * 0.026, -0.279 + x * 0.93 + rng.uniform(-0.053, 0.04), -0.117),
                (s * 0.34, -0.16, 1.0),
                0.049,
                blend(wool, cream, rng.random()),
                root,
            )
        cord(
            head,
            leather,
            [
                (0, 1.484, 1.335),
                (s * 0.124, 1.443, 1.341),
                (s * 0.152, 1.36, 1.317),
                (s * 0.167, 1.28, 1.277),
                (s * 0.107, 1.18, 1.269),
                (0, 1.144, 1.271),
            ],
            0.021,
        )
        cord(
            head,
            amber,
            [
                (s * 0.159, 1.313, 1.311),
                (s * 0.227, 1.366, 1.178),
                (s * 0.242, 1.452, 1.077),
                (s * 0.211, 1.593, 1.013),
            ],
            0.021,
        )
        ring(head, (s * 0.174, 1.298, 1.283), 0.046, 0.01)
        cord(
            neck,
            leather,
            [
                (s * 0.181, 1.3, 1.277),
                (s * 0.277, 1.297, 1.098),
                (s * 0.375, 1.372, 0.872),
                (s * 0.366, 1.523, 0.615),
                (s * 0.246, 1.657, 0.47),
                (s * 0.14, 1.58, 0.456),
                (s * 0.066, 1.555, 0.446),
                (0, 1.55, 0.442),
            ],
            0.014,
        )
    return neck


def ram_leg(body, s, side, fore):
    x = s * 0.226
    if fore:
        hip = Piece("Shoulder" + side, (x, 1.013, 0.429), body)
        rows = [
            (0.427, 0.454, 0.063, 0.071),
            (0.529, 0.439, 0.085, 0.095),
            (0.633, 0.409, 0.117, 0.118),
            (0.728, 0.381, 0.131, 0.161),
            (0.86, 0.39, 0.165, 0.19),
            (0.963, 0.436, 0.182, 0.212),
            (1.166, 0.398, 0.141, 0.181),
        ]
        upper = hip
        pivot = (x, 0.476, 0.452)
        ankle = 0.421
    else:
        hip = Piece("Haunch" + side, (x, 1.017, -0.519), body)
        rows = [
            (0.627, -0.369, 0.094, 0.101),
            (0.756, -0.407, 0.143, 0.184),
            (0.861, -0.46, 0.179, 0.226),
            (0.986, -0.531, 0.19, 0.241),
            (1.086, -0.54, 0.185, 0.227),
            (1.194, -0.539, 0.139, 0.177),
        ]
        upper = Piece("Stifle" + side, (x, 0.737, -0.37), hip)
        upper.sweep(
            [
                ((x, y, z), w, d)
                for y, z, w, d in [
                    (0.387, -0.588, 0.061, 0.066),
                    (0.44, -0.581, 0.083, 0.081),
                    (0.541, -0.501, 0.1, 0.134),
                    (0.654, -0.402, 0.131, 0.147),
                    (0.765, -0.371, 0.103, 0.121),
                ]
            ],
            lambda j, a, p: blend(flint, ash, j * 0.22),
            12,
            0,
            Y,
        )
        pivot = (x, 0.441, -0.588)
        ankle = -0.537
    hip.sweep([((x, y, z), w, d) for y, z, w, d in rows], wool_tone, 15, 0, Y)
    for i in range(13):
        a = tau * i / 13
        hip.lock(
            (x + 0.139 * cos(a), 0.842, rows[3][1] + 0.174 * sin(a)),
            (0.033 * cos(a), rng.uniform(-0.252, -0.176), 0.028 * sin(a) - 0.025),
            (cos(a), 0, sin(a)),
            0.053,
            blend(wool, linen, rng.random()),
            ash,
        )
    shin = Piece(("Knee" if fore else "Hock") + side, pivot, upper)
    shin.sweep(
        [
            ((x, y, ankle + (pivot[2] - ankle) * k), w, d)
            for y, k, w, d in [
                (0.10, 0, 0.041, 0.04),
                (0.15, 0, 0.054, 0.066),
                (0.208, 0.22, 0.049, 0.06),
                (0.29, 0.5, 0.047, 0.054),
                (pivot[1] - 0.069, 0.86, 0.058, 0.072),
                (pivot[1], 1.0, 0.071, 0.08),
                (pivot[1] + 0.039, 1.0, 0.055, 0.06),
            ]
        ],
        lambda j, a, p: blend(hoof_black, slate, 0.19 + j * 0.079 + 0.21 * cos(3 * a)),
        13,
        0,
        Y,
    )
    foot = Piece(("Front" if fore else "Hind") + side, (x, 0.14, ankle), shin)
    foot.oval(flint, (x, 0.121, ankle + 0.018), 0.061, 0.049, 0.069, 10)
    for digit in (-1, 1):
        foot.sweep(
            [
                ((x + digit * lateral, y, ankle + z), w, d)
                for y, z, lateral, w, d in [
                    (0.0, 0.051, 0.046, 0.044, 0.087),
                    (0.016, 0.057, 0.048, 0.045, 0.091),
                    (0.067, 0.039, 0.04, 0.043, 0.076),
                    (0.089, 0.02, 0.031, 0.032, 0.059),
                    (0.118, 0.009, 0.028, 0.022, 0.041),
                ]
            ],
            lambda j, a, p: [black, "655649", "524739", hoof_black, slate][j],
            10,
            3,
            Y,
        )


def ram_tack(body):
    seat = Piece("Saddle", (0, 1.35, -0.12), body)

    def point(s, u, v):
        angle = v * 1.887
        tip = (1.0 - abs(u * 2 - 1)) * 0.118 * v * v
        return V(
            (
                s * (0.415 + 0.014 * u) * sin(angle),
                0.937 + 0.376 * cos(angle) - tip + 0.036 * abs(u * 2 - 1),
                -0.497 + 0.682 * u,
            )
        )

    for s, _ in sides:
        previous = []
        for j in range(16):
            v = j / 15
            row = []
            for i in range(21):
                p = point(s, i / 20, v)
                color = blend(
                    claret,
                    ruby,
                    0.36
                    + 0.26 * cos((i + j) * pi * 0.6)
                    + 0.24 * cos((j - i) * pi * 0.6),
                )
                if j in [12, 15] or i in [0, 20]:
                    color = trim
                row.append(seat.vert(p, color))
            if j:
                for i in range(1, len(row)):
                    quad = (previous[i - 1], previous[i], row[i], row[i - 1])
                    seat.face(0, *(quad if s > 0 else reversed(quad)))
            previous = row
        cord(
            seat,
            umber,
            [point(s, 0, i / 15) for i in range(16)]
            + [point(s, i / 20, 1) for i in range(1, 21)]
            + [point(s, 1, i / 15) for i in reversed(range(15))],
            0.014,
        )
        for i in range(9):
            x = 0.1 + i * 0.1
            cord(
                seat,
                linen,
                [
                    point(s, x + dx, y) + V((s * 0.009, 0, 0))
                    for dx, y in [(-0.05, 0.876), (0, 0.963), (0.05, 0.876)]
                ],
                0.008,
                0,
                5,
            )
        for z in [-0.404, -0.185]:
            cord(
                seat,
                leather,
                [
                    (s * 0.33, 1.25, z),
                    (s * 0.421, 1.112, z),
                    (s * 0.437, 0.952, z),
                    (s * 0.341, 0.719, z),
                    (s * 0.188, 0.627, z),
                    (0, 0.59, z),
                ],
                0.031,
            )
        pack = (s * 0.428, 1.041, -0.352)
        seat.sweep(
            [
                ((pack[0], y, pack[2]), w, d)
                for y, w, d in [
                    (0.878, 0.063, 0.101),
                    (0.91, 0.094, 0.115),
                    (1.136, 0.097, 0.131),
                    (1.193, 0.072, 0.119),
                ]
            ],
            leather,
            8,
            3,
            Y,
        )
        for y in [0.935, 1.113]:
            cord(
                seat,
                brass,
                [
                    (s * 0.407, y, -0.477),
                    (s * 0.501, y, -0.45),
                    (s * 0.53, y, -0.353),
                    (s * 0.501, y, -0.253),
                    (s * 0.403, y, -0.231),
                ],
                0.014,
                1,
            )
        bead(seat, trim, (s * 0.531, 1.033, -0.361), 0.038)
        for delta in [-0.017, 0.017]:
            cord(
                seat,
                umber,
                [
                    (s * 0.14, 1.347, -0.084 + delta),
                    (s * 0.327, 1.244, 0.027 + delta),
                    (s * 0.435, 1.162, 0.079 + delta),
                    (s * 0.514, 1.067, 0.148 + delta),
                ],
                0.018,
            )
        ring(seat, (s * 0.516, 1.059, 0.149), 0.034, 0.009)
        cord(
            seat,
            brass,
            [
                (s * 0.516, 1.044, 0.149),
                (s * 0.403, 1.002, 0.149),
                (s * 0.402, 0.864, 0.149),
                (s * 0.633, 0.864, 0.149),
                (s * 0.632, 1.002, 0.149),
                (s * 0.516, 1.044, 0.149),
            ],
            0.014,
            1,
        )
        seat.oval(amber, (s * 0.517, 0.865, 0.149), 0.119, 0.013, 0.062, 10, 3)
        cord(
            seat,
            leather,
            [
                (s * 0.19, 1.31, -0.304),
                (s * 0.318, 1.209, -0.389),
                (s * 0.402, 1.049, -0.472),
                (s * 0.391, 0.974, -0.64),
                (s * 0.25, 1.006, -0.817),
                (0, 1.052, -0.859),
            ],
            0.025,
        )
        for z in [-0.496, -0.66, -0.765]:
            bead(seat, brass, (s * (0.411 if z > -0.75 else 0.329), 0.985, z), 0.014)
    seat.sweep(
        [
            ((0, y, z), w, d)
            for z, y, w, d in [
                (-0.421, 1.338, 0.239, 0.074),
                (-0.358, 1.349, 0.267, 0.086),
                (-0.24, 1.316, 0.232, 0.055),
                (-0.119, 1.294, 0.221, 0.056),
                (0.028, 1.313, 0.211, 0.069),
                (0.135, 1.378, 0.182, 0.082),
            ]
        ],
        lambda j, a, p: blend(umber, amber, 0.13 + 0.26 * sin(a)),
        16,
        3,
        Z,
    )
    for z, y, w in [(-0.39, 1.431, 0.28), (0.119, 1.456, 0.217)]:
        cord(
            seat,
            brass,
            [
                (w * sin(i * 0.128), y - 0.16 * (1 - cos(i * 0.128)), z)
                for i in range(-11, 12)
            ],
            0.019,
            1,
        )


def ram():
    palette[0].name = "Cragborn fleece"
    body = ram_body()
    ram_head(body)
    for s, side in sides:
        ram_leg(body, s, side, True)
        ram_leg(body, s, side, False)
    ram_tack(body)
    emit("mount_ram")


if __name__ == "__main__":
    bay()
    ram()

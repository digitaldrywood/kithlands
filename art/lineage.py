"""Generate the six regional companions on the common articulated traveler rig."""

import sys
from math import cos, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from actors import brass, dark, gold, leather, pigment, silver
from companions import companion


class Regalia:
    def __init__(self, name, colors, length):
        self.name = name
        self.length = length
        self.main, self.trim, self.base, self.gleam, self.skin, self.hair = [
            pigment(name + str(i), c, glow=0.75 if i == 3 else 0)
            for i, c in enumerate(colors.split())
        ]

    def medallion(self, cloth, fold):
        n = {"brin": 6, "fenn": 8, "vara": 4, "kest": 3, "oren": 5, "sol": 10}[
            self.name
        ]
        for i in range(n):
            a = tau * i / n
            outer = fold(0.49 * sin(a), 0.44 + 0.16 * cos(a))
            inner = fold(0.20 * sin(a + 0.4), 0.44 + 0.064 * cos(a + 0.4))
            cloth.rod(gold, inner, outer, 0.018, 0.008)
            cloth.rod(
                self.gleam,
                inner,
                fold(0.49 * sin(a + 0.4), 0.44 + 0.16 * cos(a + 0.4)),
                0.01,
                0.002,
            )
        cloth.oval(self.gleam, *fold(0, 0.44), 0.039, 0.044, 0.024)

    def outfit(self, arm, wrist, s):
        x = 0.29 * s
        if self.name in ("sol", "brin"):
            arm.oval(self.base, x, 1.45, 0, 0.173, 0.14, 0.175, 10)
            arm.oval(brass, x, 1.419, 0, 0.18, 0.085, 0.179, 10)
            for i in range(3):
                wrist.oval(
                    self.trim,
                    x,
                    0.86 + i * 0.07,
                    0.11 - i * 0.032,
                    0.112,
                    0.07,
                    0.114,
                    8,
                )
            arm.oval(self.gleam, 0.394 * s, 1.47, 0.115, 0.028, 0.04, 0.029)
        if self.name == "fenn":
            for i in range(3):
                z = 0.11 - 0.11 * i
                wrist.oval(gold, 0.37 * s, 0.966, z, 0.032, 0.084, 0.036)
                wrist.oval(self.gleam, 0.37 * s, 0.94, z, 0.039, 0.054, 0.039)
        if self.name == "kest" and s == 1:
            # Folded falcon perched on the glove.
            wrist.oval(leather, 0.35, 0.988, 0.24, 0.083, 0.142, 0.096)
            wrist.oval(self.trim, 0.35, 1.105, 0.267, 0.072, 0.069, 0.079)
            wrist.rod(gold, (0.35, 1.11, 0.335), (0.35, 1.09, 0.397), 0.032, 0.003)
            for side in [-1, 1]:
                wrist.oval(
                    dark, 0.39 * side * 0.1 + 0.35, 1.118, 0.327, 0.012, 0.012, 0.009
                )
                wrist.rod(
                    self.base,
                    (0.35 + 0.064 * side, 1.04, 0.24),
                    (0.35 + 0.06 * side, 0.85, 0.12),
                    0.05,
                    0.008,
                )
        if self.name == "vara":
            for i in range(3):
                wrist.rod(
                    self.gleam,
                    (x, 0.83, 0.14),
                    (x + 0.08 * (i - 1), 0.72, 0.30),
                    0.026,
                    0.001,
                )
        if self.name == "oren":
            for i in range(6):
                a = tau * i / 6
                wrist.oval(
                    self.gleam,
                    x + 0.08 * cos(a),
                    0.85 + 0.08 * sin(a),
                    0.21,
                    0.026,
                    0.036,
                    0.022,
                    7,
                )

    def finish(self, head, root):
        for s in (-1, 1):
            if self.name == "brin":
                for i in range(5):
                    head.rod(
                        self.hair,
                        (s * i * 0.021, 1.62, 0.104 - i * 0.01),
                        (s * i * 0.025, 1.408 + i * 0.032, 0.202 - i * 0.023),
                        0.037,
                        0.016,
                    )
                head.rod(
                    brass, (s * 0.024, 1.47, 0.175), (s * 0.024, 1.445, 0.18), 0.045
                )
            if self.name == "sol":
                for i in range(5):
                    a = i * 0.64
                    head.rod(
                        gold,
                        (s * 0.145 * sin(a), 1.755, 0.138 * cos(a)),
                        (s * 0.185 * sin(a), 2.06 - i * 0.041, 0.165 * cos(a)),
                        0.055,
                        0.002,
                    )
                head.oval(self.gleam, s * 0.046, 1.68, 0.119, 0.018, 0.007, 0.005)
            if self.name == "fenn":
                head.oval(brass, s * 0.059, 1.685, 0.127, 0.069, 0.066, 0.031)
                head.oval(self.gleam, s * 0.059, 1.685, 0.144, 0.049, 0.045, 0.028)
                head.rod(
                    self.trim,
                    (s * 0.033, 1.825, 0),
                    (s * 0.16, 1.842, -0.199),
                    0.062,
                    0.031,
                )
                root.rod(
                    leather, (s * 0.15, 1.04, 0), (s * 0.25, 0.87, 0.14), 0.059, 0.081
                )
                root.oval(self.gleam, s * 0.238, 0.874, 0.202, 0.033, 0.033, 0.03)
            if self.name == "oren":
                a = (s * 0.072, 1.75, 0)
                for i, b in enumerate(
                    [
                        (0.20, 1.88, -0.05),
                        (0.24, 2.06, -0.095),
                        (0.39, 2.17, -0.135),
                        (0.435, 2.29, -0.16),
                    ]
                ):
                    b = (s * b[0], b[1], b[2])
                    head.rod(brass, a, b, 0.046 - i * 0.009, 0.03 - i * 0.009)
                    if i > 0:
                        head.rod(
                            gold,
                            a,
                            (a[0] - 0.08 * s, a[1] + 0.168, a[2] + 0.05),
                            0.027,
                            0.003,
                        )
                    a = b
            if self.name in ("vara", "oren", "kest"):
                head.rod(
                    self.skin,
                    (s * 0.092, 1.665, 0),
                    (s * 0.232, 1.768, -0.096),
                    0.045,
                    0.001,
                )
            if self.name == "vara":
                head.rod(
                    silver,
                    (s * 0.082, 1.775, -0.082),
                    (s * 0.153, 1.29, -0.192),
                    0.092,
                    0.017,
                )
                for i in range(3):
                    arm = (s * (0.135 + i * 0.057), 1.46, -0.077)
                    root.rod(
                        self.trim,
                        arm,
                        (arm[0] * 1.52, 1.68 - 0.045 * i, -0.14),
                        0.058,
                        0.001,
                    )
            if self.name == "kest":
                head.rod(
                    self.base,
                    (s * 0.105, 1.76, 0),
                    (s * 0.146, 1.494, -0.006),
                    0.092,
                    0.065,
                )
                head.oval(self.base, 0, 1.79, -0.044, 0.185, 0.155, 0.205)
                head.rod(
                    self.trim,
                    (s * 0.11, 1.84, -0.109),
                    (s * 0.237, 2.037, -0.263),
                    0.052,
                    0.003,
                )


for spec in [
    ("brin", "9c2923 ce5537 41425a f99439 b17b62 c64c26", 0.55),
    ("kest", "37502a 91af56 16312d fccd68 b77848 291e1c", 0.77),
    ("fenn", "086c73 5eb8b7 164052 f8b035 739c98 263537", 0.62),
    ("vara", "352676 7687da 231c4c 86ebff 9791cc e0edef", 1.03),
    ("oren", "145944 87b744 3a4026 b6ff84 a87c49 652e20", 1.08),
    ("sol", "231e33 ad803d 131123 ff983c 58485a 130d25", 1.16),
]:
    companion(False, Regalia(*spec))

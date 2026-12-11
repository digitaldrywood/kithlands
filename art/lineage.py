"""Generate the regional companions on the common articulated traveler rig."""

import sys
from math import cos, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from actors import brass, dark, gold, leather, pigment, silver
from ancestries import birth
from companions import companion, leaf_crown


class Regalia:
    def __init__(self, name, colors, length):
        self.name = name
        self.length = length
        self.main, self.trim, self.base, self.gleam, self.skin, self.hair = [
            pigment(name + str(i), c, glow=0.75 if i == 3 else 0)
            for i, c in enumerate(colors.split())
        ]

    def medallion(self, cloth, fold):
        n = {
            "mira": 5,
            "brin": 6,
            "vara": 4,
            "kest": 3,
            "sol": 10,
        }[self.name]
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

    def finish(self, head, root):
        if self.name == "mira":
            leaf_crown(head)
        if self.name == "kest":
            head.rod(gold, (0, 1.663, 0.1), (0, 1.614, 0.238), 0.064, 0.007)
        for s in (-1, 1):
            if self.name == "mira":
                head.rod(
                    self.skin,
                    (s * 0.103, 1.666, 0),
                    (s * 0.24, 1.784, -0.055),
                    0.045,
                    0.002,
                )
            if self.name == "sol":
                head.oval(self.skin, 0, 1.606, 0.081, 0.134, 0.098, 0.109)
                head.rod(
                    gold,
                    (s * 0.082, 1.56, 0.163),
                    (s * 0.115, 1.703, 0.207),
                    0.034,
                    0.001,
                )
                head.rod(
                    self.skin,
                    (s * 0.095, 1.67, -0.014),
                    (s * 0.248, 1.69, -0.092),
                    0.052,
                    0.012,
                )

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
            if self.name in ("vara", "kest"):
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
    ("mira", "f6e0b5 2b985f 0d5747 7dffd9 e9ac79 e3b47a", 0.95),
    ("vara", "352676 7687da 231c4c 86ebff 9791cc e0edef", 1.03),
    ("sol", "231e33 ad803d 131123 ff983c 58485a 130d25", 1.16),
]:
    companion(False, Regalia(*spec))

for name in ("rook", "fenn", "oren"):
    birth(name)

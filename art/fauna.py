"""Kingfisher Vale bestiary, local +Z faces forward. Blender -b -P art/fauna.py."""

import sys
from math import cos, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from actors import Part, brass, dark, export, gold, hide, ink, leather, pigment

coal = pigment("Slate", "34313d")
fog = pigment("Winter pelage", "82818c")
ivory = pigment("Bone", "eddbb1")
rust = pigment("Sienna", "b45a31")
amber = pigment("Ember", "ff9434", glow=2)
jade = pigment("Moss", "63964b")
teal = pigment("Reeds", "195d60")
leaf = pigment("Dew", "8cce7b")
sea = pigment("Tidepool", "267976")
opalescent = pigment("Glacier", "76ffde", glow=1.3)
violet = pigment("Midnight silk", "51295c")
rose = pigment("Rosewood", "b33d69")
root = Part("Beast", (0, 0.68, 0))
root.oval(ink, 0, 0.71, 0, 0.3, 0.36, 0.72)
root.oval(fog, 0, 0.85, 0.36, 0.33, 0.41, 0.39)
root.oval(coal, 0, 0.78, -0.47, 0.31, 0.33, 0.34)
for s in [-1, 1]:
    for k in range(5):
        root.rod(
            fog if k % 2 else ink,
            (s * 0.23, 0.95 - k * 0.08, 0.36),
            (s * (0.36 - k * 0.02), 0.88 - k * 0.1, 0.08),
            0.13,
            0.018,
        )
    for rear in [False, True]:
        z = -0.45 if rear else 0.42
        x = 0.2 * s
        limb = Part(
            ("Hind" if rear else "Fore") + ("L" if s < 0 else "R"), (x, 0.69, z), root
        )
        limb.oval(coal, x, 0.57, z, 0.135, 0.24, 0.19)
        limb.rod(fog, (x, 0.55, z), (x, 0.28, z - 0.11), 0.12, 0.07)
        limb.rod(ink, (x, 0.31, z - 0.11), (x, 0.07, z - 0.01), 0.078, 0.065)
        limb.oval(dark, x, 0.074, z + 0.055, 0.108, 0.07, 0.14)
        for digit in [-1, 1]:
            limb.oval(fog, x + digit * 0.042, 0.056, z + 0.126, 0.04, 0.047, 0.08)
head = Part("Snout", (0, 0.97, 0.47), root)
head.oval(ink, 0, 1.08, 0.64, 0.29, 0.265, 0.295)
for s in [-1, 1]:
    head.rod(coal, (s * 0.16, 1.21, 0.56), (s * 0.25, 1.55, 0.47), 0.137, 0.014)
    head.rod(rust, (s * 0.16, 1.235, 0.645), (s * 0.236, 1.46, 0.54), 0.071, 0.01)
    head.oval(amber, s * 0.15, 1.124, 0.866, 0.043, 0.029, 0.027)
    head.rod(fog, (s * 0.084, 1.13, 0.87), (s * 0.21, 1.215, 0.779), 0.034, 0.055)
    head.rod(ivory, (s * 0.1, 1, 0.87), (s * 0.11, 0.88, 0.91), 0.03, 0.004)
head.oval(ivory, 0, 0.99, 0.88, 0.166, 0.101, 0.216)
head.oval(coal, 0, 1.035, 1.06, 0.1, 0.063, 0.069)
tail = Part("Brush", (0, 0.81, -0.65), root)
tail.rod(ink, (0, 0.81, -0.6), (0, 0.6, -1.06), 0.103, 0.16)
tail.rod(fog, (0, 0.6, -1.06), (0, 0.45, -1.39), 0.16, 0.04)
export("wolf")

root = Part("Beast", (0, 0, 0))
root.rings(
    [teal, sea, sea, leaf],
    (0, 0.01, 0, 0.53, 0.47),
    (0, 0.15, 0, 0.58, 0.5),
    (0, 0.51, -0.025, 0.44, 0.42),
    (0, 0.7, 0, 0.24, 0.2),
    (0, 0.74, 0.045, 0.09, 0.07),
)
for i in range(7):
    t = tau * i / 7
    root.oval(sea, 0.46 * cos(t), 0.124, 0.41 * sin(t), 0.17, 0.126, 0.174)
for s in [-1, 1]:
    root.oval(dark, s * 0.172, 0.445, 0.368, 0.073, 0.11, 0.041)
    root.oval(opalescent, s * 0.172, 0.46, 0.411, 0.027, 0.049, 0.012)
    root.rod(leaf, (0, 0.71, 0), (s * 0.24, 0.94, 0.06), 0.068, 0.01)
root.oval(opalescent, -0.123, 0.626, 0.226, 0.067, 0.025, 0.025)
export("slime")

root = Part("Beast", (0, 0.6, 0))
root.rings(
    [leather, hide, rust],
    (0, 0.34, 0, 0.25, 0.2),
    (0, 0.56, 0, 0.195, 0.17),
    (0, 0.81, 0, 0.3, 0.215),
    (0, 0.91, 0, 0.163, 0.14),
)
root.oval(jade, 0, 1.13, 0, 0.33, 0.295, 0.3)
root.oval(teal, 0, 1.32, -0.065, 0.346, 0.18, 0.32)
root.rod(rust, (0, 1.38, 0), (0.08, 1.69, -0.28), 0.166, 0.031)
root.oval(brass, 0.08, 1.69, -0.28, 0.054, 0.054, 0.055)
root.rod(jade, (0, 1.14, 0.27), (0, 0.98, 0.466), 0.106, 0.032)
root.oval(brass, 0, 0.51, 0.177, 0.086, 0.08, 0.04)
for s in [-1, 1]:
    root.rod(jade, (s * 0.21, 1.15, 0), (s * 0.61, 1.33, -0.095), 0.152, 0.01)
    root.oval(amber, s * 0.14, 1.17, 0.26, 0.061, 0.042, 0.033)
    root.rod(teal, (s * 0.064, 1.196, 0.298), (s * 0.223, 1.259, 0.178), 0.037, 0.052)
    limb = Part("Fore" + ("L" if s < 0 else "R"), (s * 0.22, 0.44, 0), root)
    limb.rod(teal, (s * 0.15, 0.42, 0), (s * 0.185, 0.14, 0), 0.108, 0.066)
    limb.oval(leather, s * 0.185, 0.097, 0.045, 0.12, 0.1, 0.176)
    arm = Part("Hand" + ("L" if s < 0 else "R"), (s * 0.27, 0.81, 0), root)
    arm.rod(jade, (s * 0.25, 0.8, 0), (s * 0.42, 0.47, 0.19), 0.095, 0.065)
    arm.oval(hide, s * 0.43, 0.49, 0.17, 0.115, 0.11, 0.11)
    arm.oval(brass, s * 0.28, 0.818, 0, 0.155, 0.108, 0.148)
export("goblin")

# The oracle moth carries a constellation of luminous eyespots.
root = Part("Beast", (0, 1.24, 0))
root.oval(violet, 0, 1.17, -0.06, 0.31, 0.55, 0.34)
root.oval(rose, 0, 1.64, 0.12, 0.442, 0.365, 0.363)
root.oval(dark, 0, 1.59, 0.29, 0.376, 0.292, 0.29)
for s in [-1, 1]:
    root.oval(opalescent, s * 0.172, 1.635, 0.538, 0.087, 0.096, 0.057)
    root.rod(gold, (s * 0.19, 1.84, 0.25), (s * 0.53, 2.22, 0.224), 0.066, 0.021)
    root.oval(amber, s * 0.53, 2.22, 0.224, 0.07, 0.08, 0.07)
    wing = Part("Wing" + ("L" if s < 0 else "R"), (s * 0.19, 1.41, 0), root)
    for y, span, height in [(1.84, 1.72, 0.57), (0.975, 1.19, 0.4)]:
        for k, mat in enumerate([violet, rose, brass, violet, opalescent]):
            size = [1, 0.85, 0.57, 0.49, 0.18][k]
            cx = s * (0.19 + span * (0.49 + 0.041 * k))
            wing.oval(
                mat,
                cx,
                y,
                -0.052 + k * 0.048,
                span * 0.5 * size,
                height * size,
                0.065,
                22,
            )
        for i in range(6):
            a = tau * i / 6
            wing.oval(
                ivory,
                s * (0.19 + span * (0.49 + 0.432 * cos(a))),
                y + height * 0.85 * sin(a),
                0.036,
                0.046,
                0.054,
                0.041,
            )
    root.rod(gold, (s * 0.12, 1.06, 0.2), (s * 0.25, 0.6, 0.02), 0.053, 0.015)
    root.oval(opalescent, s * 0.25, 0.61, 0.02, 0.06, 0.104, 0.056)
export("boss")

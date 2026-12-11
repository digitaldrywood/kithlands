"""The Undertow Archivist. A deep-sea reader with a moving tide clock."""

import sys
from math import cos, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from actors import Part, brass, export, gold, ink, pigment

silk = pigment("Indigo mantle", "483065")
purple = pigment("Iris", "91538b")
teal = pigment("Nacre", "229692")
pearl = pigment("Phosphor", "7bfff2", glow=1.8)
vellum = pigment("Salt pages", "f4dba2")
root = Part("Beast", (0, 1.4, 0))
root.rings(
    [teal, gold, silk, purple, silk, brass],
    (0, 0.78, 0, 0.76, 0.65),
    (0, 0.9, 0, 0.91, 0.74),
    (0, 0.97, 0, 0.91, 0.74),
    (0, 1.32, 0, 0.51, 0.48),
    (0, 1.86, 0, 0.68, 0.55),
    (0, 2.26, -0.12, 0.5, 0.42),
    (0, 2.44, -0.2, 0.15, 0.18),
    n=24,
)
for i in range(8):
    a = tau * (i + 0.5) / 8
    limb = Part(f"Arm{i}", (0.46 * cos(a), 1.1, 0.46 * sin(a)), root)

    def curl(j):
        t = j / 8
        radius = 0.46 + 0.95 * t
        return (
            radius * cos(a + t * 0.64),
            1.08 - 1.53 * t + 1.02 * t**4,
            radius * sin(a + t * 0.64),
        )

    for j in range(8):
        limb.rod(
            gold if j == 5 else silk if j % 2 else purple,
            curl(j),
            curl(j + 1),
            0.19 - 0.02 * j,
            0.17 - 0.02 * j,
        )
    limb.oval(pearl, *curl(8), 0.048, 0.048, 0.048)
for i in range(12):
    a = tau * i / 12
    x, z = cos(a), sin(a)
    root.rod(
        brass,
        (x * 0.54, 1.95, z * 0.46 - 0.06),
        (x * 0.76, 2.7 + 0.15 * (i % 2), z * 0.7 - 0.14),
        0.114,
        0.008,
    )
    root.oval(teal, x * 0.59, 2.2, z * 0.57 - 0.1, 0.078, 0.128, 0.078)
root.oval(gold, 0, 1.68, 0.48, 0.48, 0.42, 0.17)
root.oval(ink, 0, 1.68, 0.54, 0.43, 0.37, 0.19)
root.oval(pearl, 0, 1.68, 0.68, 0.28, 0.27, 0.114)
root.oval(ink, 0, 1.68, 0.77, 0.06, 0.195, 0.042)
clock = Part("Orbit", (0, 2.45, 0), root)
for i in range(24):
    a = tau * i / 24
    b = tau * (i + 1) / 24
    clock.rod(
        brass,
        (1.13 * cos(a), 2.45, 1.13 * sin(a)),
        (1.13 * cos(b), 2.45, 1.13 * sin(b)),
        0.022,
    )
    if i % 3 == 0:
        clock.oval(pearl, 1.13 * cos(a), 2.45, 1.13 * sin(a), 0.072, 0.103, 0.072)
    else:
        clock.rod(
            gold,
            (1.13 * cos(a), 2.45, 1.13 * sin(a)),
            (1.23 * cos(a), 2.45, 1.23 * sin(a)),
            0.024,
        )
for side in [-1, 1]:
    for j in range(5):
        x = side * (0.1 + j * 0.11)
        root.rod(
            vellum, (x, 0.94 + abs(x) * 0.3, 1.12), (x, 1.28 + abs(x) * 0.3, 0.77), 0.08
        )
    root.rod(gold, (0, 0.9, 1.19), (0.67 * side, 1.1, 1.19), 0.048)
    root.rod(brass, (0.67 * side, 1.1, 1.19), (0.67 * side, 1.46, 0.8), 0.047)
export("archivist")

"""Articulated elemental, arboreal and aquatic bodies, authored in Godot axes."""

from math import cos, sin, tau

from actors import Part, brass, export, gold, pigment
from companions import face

lava = pigment("Molten seam", "ff4a08", glow=1.7)
core = pigment("Living coal", "ffb334", glow=1.9)
rock = pigment("Obsidian", "2f2333", 0.25)
crust = pigment("Scoria", "5d3a44")
blue = pigment("Lagoon", "118b9c")
foam = pigment("Sea glass", "46e3c8", glow=0.36)
coral = pigment("Fan coral", "fe7863")
sea = pigment("Deep current", "0e475b")
shell = pigment("Pearl", "fff3cb", 0.22)
bark = pigment("Ironbark", "613a29")
wood = pigment("Rowan", "a36737")
cambium = pigment("Sap", "c7ff71", glow=1.3)
moss = pigment("Shadow leaf", "145e48")
leaf = pigment("May leaf", "70b93a")
sun = pigment("Yellow bud", "ffc452")


def fan(part, root, tips, material, veins):
    for i, p in enumerate(tips):
        part.rod(veins, root, p, 0.014, 0.002)
        if i:
            part.face(material, root, tips[i - 1], p)
            part.face(material, root, p, tips[i - 1])


def birth(name):
    root = Part("Traveler", (0, 0, 0))
    head = Part("Cowl", (0, 1.52, 0), root)
    mantle = Part("Mantle", (0, 1.5, -0.15), root)
    tree = name == "oren"
    fish = name == "fenn"
    base, accent, shine = (
        (bark, wood, cambium)
        if tree
        else ((sea, blue, foam) if fish else (rock, crust, lava))
    )
    width = 0.21 if tree else (0.13 if fish else 0.185)
    root.rings(
        [accent, base, accent, brass, base, base, accent],
        (0, 0.71, 0, width, 0.134),
        (0, 0.79, 0, width + 0.035, 0.155),
        (0, 0.97, 0, width, 0.131),
        (0, 1.03, 0, width, 0.137),
        (0, 1.075, 0, width, 0.135),
        (0, 1.32, 0, width + 0.042, 0.159),
        (0, 1.447, 0, width + 0.092, 0.162),
        (0, 1.565, 0, 0.124, 0.11),
        n=10,
    )
    if tree:
        head.rings(
            [bark, wood, bark, wood],
            (0, 1.51, 0.059, 0.124, 0.132),
            (0, 1.716, 0, 0.204, 0.179),
            (0, 1.814, -0.02, 0.189, 0.176),
            (0, 1.977, -0.04, 0.16, 0.153),
            (0, 2.01, -0.04, 0.04, 0.045),
            n=9,
        )
        for i in range(9):
            a = tau * i / 9
            root.rod(
                wood if i % 2 else bark,
                (0.2 * sin(a), 0.73, 0.15 * cos(a)),
                (0.255 * sin(a + 0.3), 1.47, 0.165 * cos(a + 0.3)),
                0.038,
                0.059,
            )
            head.rod(
                wood,
                (sin(a) * 0.163, 1.8, cos(a) * 0.152),
                (sin(a) * 0.234, 2.01 + 0.08 * cos(i), cos(a) * 0.182),
                0.051,
                0.006,
            )
        root.oval(cambium, 0, 1.286, 0.181, 0.055, 0.102, 0.044)
        mantle.oval(moss, 0, 1.487, -0.166, 0.311, 0.113, 0.163)
    elif fish:
        face(head, foam, blue, True, True)
        # Two bone segments carry a continuous taper and bifurcated fluke.
        tail = Part("Tail", (0, 0.82, 0), root)
        tail.rings(
            [sea, blue, foam, blue, sea],
            (0, 0.234, -0.682, 0.075, 0.071),
            (0, 0.246, -0.445, 0.106, 0.142),
            (0, 0.339, -0.246, 0.124, 0.161),
            (0, 0.483, -0.08, 0.151, 0.151),
            (0, 0.669, 0, 0.185, 0.163),
            (0, 0.887, 0, 0.18, 0.166),
        )
        fin = Part("Fluke", (0, 0.234, -0.628), tail)
        mantle.rod(gold, (-0.17, 1.479, -0.121), (0.17, 1.479, -0.121), 0.022)
        for i in range(6):
            root.oval(
                coral if i % 2 else gold,
                -0.144 + 0.057 * i,
                1.4 + 0.018 * abs(i - 2),
                0.152,
                0.037,
                0.042,
                0.021,
            )
    else:
        head.oval(rock, 0, 1.701, 0, 0.172, 0.202, 0.156, 9)
        for i in range(8):
            a = tau * i / 8
            p = (0.131 * cos(a), 1.817, 0.119 * sin(a))
            q = (0.198 * cos(a), 2.02 + 0.13 * cos(3 * a), 0.156 * sin(a) - 0.073)
            head.rod(lava, p, q, 0.065, 0.001)
            head.rod(rock, p, (q[0] * 1.15, q[1] - 0.062, q[2] * 1.15), 0.069, 0.002)
            root.rod(
                lava,
                (0.201 * cos(a), 0.82, 0.142 * sin(a)),
                (0.236 * cos(a + 0.34), 1.462, 0.17 * sin(a + 0.34)),
                0.014,
                0.023,
            )
        for j in range(3):
            mantle.rod(
                crust,
                (0, 1.49, -0.18),
                ((j - 1) * 0.18, 0.69 - 0.15 * (j % 2), -0.357),
                0.094,
                0.023,
            )
        root.oval(core, 0, 1.28, 0.168, 0.081, 0.118, 0.064, 8)
    for s, label in [(-1, "L"), (1, "R")]:
        if not fish:
            x = 0.134 * s
            hip = Part("Thigh" + label, (x, 0.892, 0), root)
            knee = Part("Boot" + label, (x, 0.467, 0.014), hip)
            hip.rod(base, (x, 0.448, 0.014), (x, 0.889, 0), 0.088, 0.117)
            knee.rod(accent, (x, 0.104, 0), (x, 0.502, 0.017), 0.14, 0.103)
            knee.oval(base, x, 0.092, 0.04, 0.132, 0.091, 0.175, 9)
            for n in range(-1, 2):
                if tree:
                    knee.rod(
                        bark,
                        (x, 0.265, 0),
                        (x + 0.136 * n, 0.028, 0.284 - 0.08 * abs(n)),
                        0.067,
                        0.02,
                    )
                else:
                    knee.rod(
                        lava,
                        (x + n * 0.05, 0.127, 0.127),
                        (x + 0.062 * n, 0.454, 0.105),
                        0.012,
                        0.005,
                    )
            head.oval(
                cambium if tree else core,
                0.075 * s,
                1.702,
                0.148,
                0.042,
                0.021,
                0.028,
                8,
            )
            head.rod(accent, (0, 1.73, 0.168), (0.163 * s, 1.785, 0.107), 0.025, 0.054)
        shoulder = (width + 0.112) * s
        arm = Part("Glove" + label, (shoulder, 1.429, 0), root)
        wrist = Part("Wrist" + label, (shoulder * 1.18, 1.123, 0), arm)
        hand = (shoulder * 1.21, 0.825, 0.127)
        arm.rod(
            accent,
            (shoulder * 1.18, 1.123, 0),
            (shoulder, 1.429, 0),
            0.075 if fish else 0.115,
            0.084 if fish else 0.139,
        )
        wrist.rod(
            base,
            hand,
            (shoulder * 1.18, 1.14, 0),
            0.061 if fish else 0.151,
            0.076 if fish else 0.119,
        )
        wrist.oval(accent, *hand, 0.079 if fish else 0.137, 0.103, 0.112, 9)
        if fish:
            head.oval(brass, 0.058 * s, 1.68, 0.126, 0.063, 0.059, 0.025)
            head.oval(core, 0.058 * s, 1.68, 0.143, 0.044, 0.044, 0.024)
            fan(
                head,
                (s * 0.102, 1.637, 0),
                [
                    (s * 0.241, 1.613, -0.082),
                    (s * 0.297, 1.743, -0.096),
                    (s * 0.264, 1.907, -0.162),
                    (s * 0.165, 1.94, -0.136),
                ],
                coral,
                shell,
            )
            fan(
                fin,
                (0, 0.235, -0.619),
                [
                    (s * 0.092, 0.384, -1.06),
                    (s * 0.25, 0.415, -1.16),
                    (s * 0.438, 0.365, -1.233),
                    (s * 0.325, 0.306, -0.893),
                    (s * 0.178, 0.265, -0.745),
                ],
                foam,
                coral,
            )
            fan(
                arm,
                (s * 0.235, 1.252, 0),
                [
                    (s * 0.35, 1.278, -0.14),
                    (s * 0.379, 1.4, -0.15),
                    (s * 0.31, 1.51, -0.045),
                ],
                foam,
                gold,
            )
            for i in range(3):
                wrist.oval(
                    gold if i == 0 else foam,
                    s * 0.318,
                    0.933 + i * 0.058,
                    0.155 - i * 0.029,
                    0.028,
                    0.04,
                    0.03,
                )
                mantle.rod(
                    blue,
                    (s * 0.071, 1.755, -0.116),
                    (s * (0.102 + 0.068 * i), 1.176 + 0.062 * i, -0.3),
                    0.059,
                    0.007,
                )
        elif tree:
            for i in range(3):
                p = (s * (0.132 + i * 0.107), 1.774 - 0.169 * i, -0.011)
                q = (p[0] + s * 0.135, p[1] + 0.226, -0.065)
                r = (q[0] + s * 0.167, q[1] + 0.087, -0.087)
                part = head if i == 0 else arm
                part.rod(bark, p, q, 0.075, 0.04)
                part.rod(wood, q, r, 0.041, 0.018)
                part.rod(
                    wood, q, (q[0] - 0.047 * s, q[1] + 0.215, -0.092), 0.034, 0.006
                )
                for k in range(6):
                    theta = tau * k / 6
                    part.oval(
                        leaf if k % 3 else moss,
                        r[0] + 0.09 * cos(theta),
                        r[1] + 0.077 * sin(theta),
                        -0.088 + 0.074 * sin(k * 2),
                        0.12,
                        0.082,
                        0.121,
                        7,
                    )
                part.oval(sun, r[0], r[1], 0.054, 0.035, 0.035, 0.045)
                wrist.rod(
                    wood,
                    hand,
                    (hand[0] + 0.075 * (i - 1), 0.562 + 0.038 * i, 0.24),
                    0.046,
                    0.016,
                )
                head.rod(
                    bark,
                    (s * (0.035 + i * 0.046), 1.638, 0.142),
                    (s * 0.043, 1.31 + i * 0.075, 0.208),
                    0.047,
                    0.006,
                )
        else:
            arm.oval(lava, shoulder, 1.465, 0, 0.19, 0.155, 0.173, 8)
            arm.oval(rock, shoulder, 1.527, 0, 0.203, 0.157, 0.196, 8)
            for i in range(3):
                x = hand[0] + 0.087 * (i - 1)
                wrist.rod(shine, (x, 0.84, 0.219), (x, 1.075, 0.14), 0.026, 0.009)
                wrist.oval(crust, x, 0.789, 0.212, 0.048, 0.064, 0.053, 7)
                head.rod(
                    lava,
                    (s * 0.041, 1.584, 0.118),
                    (s * 0.145, 1.7 + 0.045 * i, 0.086),
                    0.009,
                    0.015,
                )
    export(name)

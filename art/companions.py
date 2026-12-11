"""Original Cinder and Mender models. Run blender -b --factory-startup -P art/companions.py."""

import sys
from math import cos, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from actors import Part, brass, dark, export, gold, hide, ink, leather, pigment

garnet = pigment("Garnet", "95212e")
poppy = pigment("Poppy", "da3c26")
ash = pigment("Hearth", "491426")
soot = pigment("Mulberry", "32162f")
torch = pigment("Candle flame", "ff9230", glow=0.8)
jade = pigment("Dewdrop", "69ffc7", glow=0.65)
fern = pigment("Fern", "11624a")
moss = pigment("Moss", "238561")
pine = pigment("Pine", "09393a")
linen = pigment("Linen", "f2dea8")
platinum = pigment("Snow", "fff9d5")
sand = pigment("Flax", "ab7641")
cream = pigment("Pear", "da9368")
umber = pigment("Umber", "ae6141")


def face(cowl, skin, hair, healer, custom=False):
    cowl.rings(
        skin,
        (0, 1.561, 0.038, 0.048, 0.044),
        (0, 1.602, 0.026, 0.087, 0.087),
        (0, 1.681, 0.014, 0.108, 0.112),
        (0, 1.758, 0, 0.106, 0.112),
        (0, 1.807, 0, 0.076, 0.076),
    )
    cowl.rod(skin, (0, 1.681, 0.117), (0, 1.643, 0.141), 0.01, 0.014)
    cowl.rod(ash, (-0.024, 1.613, 0.114), (0.024, 1.613, 0.114), 0.005)
    cowl.oval(hair, 0, 1.752, -0.039, 0.136, 0.112, 0.151)
    for sign in (-1, 1):
        cowl.oval(skin, 0.104 * sign, 1.66, 0, 0.021, 0.036, 0.019)
        cowl.oval(dark, 0.048 * sign, 1.678, 0.115, 0.019, 0.01, 0.007)
        cowl.rod(
            hair,
            (0.023 * sign, 1.701, 0.126),
            (0.076 * sign, 1.715, 0.098),
            0.009,
            0.006,
        )
        cowl.oval(gold, 0.12 * sign, 1.609, 0.011, 0.013, 0.024, 0.014, 8)
        for i in range(6):
            a = 0.91 + i * 0.392
            x, z = sin(a) * sign, cos(a)
            col = (
                (linen if i % 2 == 0 else sand)
                if healer
                else (dark if i % 2 == 0 else ash)
            )
            if custom:
                col = hair
            cowl.rod(
                col,
                (x * 0.074, 1.805, z * 0.09 - 0.012),
                (x * 0.112, 1.68, z * 0.145 - 0.017),
                0.046,
                0.041,
            )
            cowl.rod(
                col,
                (x * 0.112, 1.68, z * 0.145 - 0.017),
                (x * 0.137, 1.52 + 0.05 * sin(i), z * 0.145 - 0.057),
                0.043,
                0.013,
            )


def ember_hat(cowl):
    # Wide curled brim and a folded, backwards-swept cone.
    cowl.rings(
        [brass, ash, poppy, garnet, brass, gold, ash, garnet, garnet],
        (0, 1.758, -0.045, 0.358, 0.338),
        (0, 1.772, -0.045, 0.365, 0.35),
        (0, 1.79, -0.045, 0.345, 0.335),
        (0, 1.814, -0.019, 0.206, 0.19),
        (0, 1.835, -0.018, 0.196, 0.182),
        (0, 1.863, -0.025, 0.194, 0.177),
        (0, 1.872, -0.027, 0.195, 0.178),
        (0, 1.97, -0.062, 0.134, 0.127),
        (0.015, 2.059, -0.15, 0.084, 0.104),
        (0.071, 2.119, -0.289, 0.01, 0.016),
        n=24,
    )
    cowl.oval(gold, 0, 1.87, 0.15, 0.054, 0.061, 0.021, 8)
    cowl.oval(torch, 0, 1.87, 0.165, 0.031, 0.046, 0.014, 6)
    for j in range(3):
        a = (-0.152, 1.823, -0.027)
        b = (-0.238 - 0.038 * j, 1.937 + 0.036 * j, -0.11)
        cowl.rod(gold, a, b, 0.012, 0.031)
        cowl.rod(torch, b, (-0.237 - 0.045 * j, 2.0 + 0.029 * j, -0.18), 0.032, 0.002)


def leaf_crown(cowl):
    cowl.rings(
        [brass, fern, gold],
        (0, 1.723, 0, 0.139, 0.153),
        (0, 1.736, 0, 0.144, 0.154),
        (0, 1.758, 0, 0.14, 0.15),
        (0, 1.77, 0, 0.136, 0.146),
    )
    cowl.oval(jade, 0, 1.742, 0.149, 0.028, 0.052, 0.02, 8)
    # Porcelain hair knot with curved leaves fanning out from the circlet.
    cowl.oval(linen, 0, 1.829, -0.138, 0.105, 0.113, 0.105)
    for sign in (-1, 1):
        for i in range(4):
            a = (sign * 0.117, 1.72, -0.032 * i)
            b = (sign * (0.153 + 0.021 * i), 1.826 - 0.013 * i, -0.051 * i)
            c = (sign * (0.158 + 0.039 * i), 1.949 - 0.023 * i, -0.008 - 0.065 * i)
            col = gold if i == 0 else moss if i % 2 else fern
            cowl.rod(col, a, b, 0.009, 0.034)
            cowl.rod(col, b, c, 0.034, 0.002)
            cowl.rod(gold, b, c, 0.007, 0.002)
        for i in range(5):
            cowl.oval(
                linen if i % 2 else platinum,
                sign * 0.112,
                1.73 - i * 0.05,
                0.067 + 0.025 * i,
                0.025,
                0.044,
                0.031,
                8,
            )


def mantle(root, healer, style=None):
    cloth = Part("Mantle", (0, 1.51, -0.117), root)

    def fold(u, v):
        drape = style.length if style else (0.97 if healer else 1.17)
        hem = 0.23 * abs(u) if healer else -0.1 * abs(u)
        return (
            u * (0.19 + 0.16 * v),
            1.51 - drape * v + v**4 * (hem + 0.04 * cos(u * 12)),
            -0.185 - 0.43 * v**1.4 + 0.114 * u * u + cos(u * 9 + v) * 0.028,
        )

    for i in range(28):
        a, b = i / 14 - 1, (i + 1) / 14 - 1
        for j in range(16):
            v, t = j / 16, (j + 1) / 16
            color = (
                (moss if abs(a) > 0.56 else fern)
                if healer
                else (poppy if abs(a) > 0.56 else garnet)
            )
            if style:
                color = style.trim if abs(a) > 0.66 else style.main
            if j == 15 or i in (0, 27):
                color = linen if healer else ash
            if j == 14 or i in (1, 26):
                color = gold
            corners = (fold(a, v), fold(b, v), fold(b, t), fold(a, t))
            cloth.face(color, *corners)
            lining = [(x, y, z + 0.006) for x, y, z in reversed(corners)]
            cloth.face(pine if healer else ash, *lining)
    if style:
        style.medallion(cloth, fold)
        return
    if not healer:
        for sign in (-1, 1):
            for i in range(3):
                wick = fold(sign * 0.036 * i, 0.55 - i * 0.032)
                core = fold(sign * (0.45 - i * 0.165), 0.4 - i * 0.026)
                tip = fold(sign * (0.29 - i * 0.17), 0.275 - i * 0.06)
                mat = torch if i == 1 else gold
                cloth.rod(mat, wick, core, 0.018, 0.032)
                cloth.rod(mat, core, tip, 0.032, 0.003)
        return
    for sign in (-1, 1):
        for i in range(4):
            base = fold(0, 0.53 - i * 0.07)
            mid = fold(sign * (0.25 + 0.03 * i), 0.49 - i * 0.074)
            tip = fold(sign * (0.44 - 0.032 * i), 0.398 - i * 0.069)
            mat = linen if i % 2 else jade
            cloth.rod(mat, base, mid, 0.012, 0.023)
            cloth.rod(mat, mid, tip, 0.023, 0.003)
    cloth.rod(gold, fold(0, 0.61), fold(0, 0.17), 0.012)
    cloth.oval(jade, *fold(0, 0.209), 0.033, 0.055, 0.036, 8)


def companion(healer, style=None):
    root = Part("Traveler", (0, 0, 0))
    main, trim, base, gleam = (
        (linen, moss, pine, jade) if healer else (garnet, poppy, soot, torch)
    )
    skin = cream if healer else umber
    if style:
        main, trim, base, gleam, skin = (
            style.main,
            style.trim,
            style.base,
            style.gleam,
            style.skin,
        )
    root.rings(
        [gold, trim, main, main, base, gold, main, main, trim],
        (0, 0.665, 0, 0.254, 0.187),
        (0, 0.685, 0, 0.26, 0.189),
        (0, 0.729, 0, 0.243, 0.178),
        (0, 0.865, 0, 0.195, 0.149),
        (0, 1.013, 0, 0.15, 0.104),
        (0, 1.098, 0, 0.15, 0.105),
        (0, 1.113, 0, 0.156, 0.11),
        (0, 1.294, 0, 0.166, 0.119),
        (0, 1.416, 0, 0.199, 0.134),
        (0, 1.514, 0, 0.126, 0.087),
    )
    root.oval(skin, 0, 1.526, 0, 0.082, 0.115, 0.071)
    root.oval(base, 0, 1.469, -0.024, 0.25, 0.077, 0.182)
    root.oval(trim, 0, 1.512, -0.028, 0.206, 0.067, 0.167)
    for y, z in [(1.065, 0.112), (1.448, 0.148)]:
        root.oval(gold, 0, y, z, 0.056, 0.061, 0.021, 8)
        root.oval(gleam, 0, y, z + 0.016, 0.029, 0.038, 0.012, 6)
    for s, side in [(-1, "L"), (1, "R")]:
        x = 0.102 * s
        root.rod(gold, (0, 1.428, 0.142), (x * 1.58, 1.508, 0.091), 0.009)
        root.rod(trim, (0, 1.057, 0.113), (x * 1.42, 0.697, 0.157), 0.021, 0.032)
        leg = Part("Thigh" + side, (x, 0.885, 0), root)
        leg.rod(ink, (x, 0.469, 0.021), (x, 0.862, 0), 0.071, 0.073)
        boot = Part("Boot" + side, (x, 0.472, 0.021), leg)
        boot.rings(
            [dark, leather, hide, leather, base, gold, trim],
            (x, 0.005, 0.07, 0.081, 0.141),
            (x, 0.034, 0.07, 0.089, 0.149),
            (x, 0.105, 0.048, 0.083, 0.124),
            (x, 0.16, 0.004, 0.063, 0.082),
            (x, 0.245, 0, 0.077, 0.079),
            (x, 0.407, 0, 0.094, 0.1),
            (x, 0.428, 0, 0.096, 0.101),
            (x, 0.495, 0, 0.086, 0.095),
        )
        boot.oval(brass, x, 0.419, 0.098, 0.029, 0.04, 0.011, 8)
        x = s * 0.226
        arm = Part("Glove" + side, (x, 1.428, 0), root)
        arm.rod(main, (x, 1.441, 0), (x * 1.22, 1.128, -0.021), 0.082, 0.065)
        arm.rings(
            [gold, base, trim, main],
            (x, 1.321, 0, 0.122, 0.123),
            (x, 1.343, 0, 0.124, 0.122),
            (x, 1.39, 0, 0.11, 0.115),
            (x, 1.49, 0, 0.099, 0.106),
            (x * 0.92, 1.529, 0, 0.048, 0.06),
        )
        wrist = Part("Wrist" + side, (x * 1.22, 1.128, -0.021), arm)
        wrist.rings(
            [gold, base, main, trim],
            (x * 1.31, 0.887, 0.091, 0.098, 0.097),
            (x * 1.31, 0.911, 0.087, 0.096, 0.095),
            (x * 1.31, 0.963, 0.06, 0.077, 0.075),
            (x * 1.22, 1.114, -0.017, 0.081, 0.079),
            (x * 1.22, 1.165, -0.024, 0.082, 0.082),
        )
        wrist.oval(leather, x * 1.31, 0.861, 0.104, 0.06, 0.079, 0.066)
        if style:
            style.outfit(arm, wrist, s)
        elif s == 1:
            # A suspended seed or ember and its orbiting golden sparks.
            wrist.oval(gleam, 0.38, 0.823, 0.241, 0.071, 0.091, 0.071, 8)
            for i in range(6):
                a = tau * i / 6
                wrist.oval(
                    gold,
                    0.38 + 0.102 * cos(a),
                    0.823 + 0.126 * sin(a),
                    0.241,
                    0.014,
                    0.018,
                    0.014,
                    6,
                )
    head = Part("Cowl", (0, 1.555, 0), root)
    if style:
        face(head, skin, style.hair, healer, True)
        style.finish(head, root)
        mantle(root, healer, style)
        export(style.name)
        return
    face(head, skin, sand if healer else dark, healer)
    if healer:
        leaf_crown(head)
    else:
        ember_hat(head)
    mantle(root, healer)
    export("healer" if healer else "dps")


if __name__ == "__main__":
    companion(False)
    companion(True)

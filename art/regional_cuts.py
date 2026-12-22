"""Lower garments for the founder coats. Local Y is up and +Z faces out.

The yoke follows the belt and the unbound sections share field_hems' knee
and ankle deformation. Each panel is drafted over an elliptical cross
section, with a bias fold raised down its centre and a bound hem.
"""

from math import cos, sin, tau
from forge_heroes import brass, hide, russet, shade, silver, steel

# Cloth linings, bindings and face cloth. The Skyrill overlays sit outside
# the existing tanned jerkin, leaving its pouch and lacing in place.
DYES = {
    "Ashfall": ("301f2b", "b77c4a", "83302a", "b15434"),
    "Highland": ("302c43", "c4a272", "504568", "776079"),
    "Glade": ("37635a", "c5b88c", "7fada1", "a2c5ab"),
    "Foundry": ("392828", "b48856", "754531", "8b5438"),
    "Falconer": ("2d392e", "a78156", hide, russet),
    "Icewing": ("283946", "b7c0b8", "345068", "507381"),
    "Reedwing": ("283c32", "bba468", "40604a", "748351"),
    "Winterhide": ("321c18", "b4c9c7", "304355", "586773"),
}


def lining(o, name, length, flare, pleats):
    dark, binding, cloth, _ = DYES[name]
    # The wide lower third needs extra room above a boot on the upswing.
    drops = [1, 0.963, 0.95, 0.90, 0.84, 0.74, 0.63, 0.51, 0.38, 0.26, 0.14, 0]
    rows = [
        (0, 0.995 - length * t, 0, 0.197 + flare * t**0.73, 0.159 + 0.078 * t**0.72)
        for t in drops
    ]

    def fold(p, a, j):
        x, y, z = p
        t = drops[j]
        rib = 0.052 * cos(pleats * a + t * 0.83 + 0.31 * sin(3 * a))
        if name == "Glade":
            y += 0.113 * max(cos(a), 0) ** 4 * t + 0.036 * cos(6 * a) * t
        elif name == "Ashfall":
            y += 0.116 * sin(a + 0.31) * t**2
        elif name == "Highland":
            y += 0.047 * cos(8 * a) * t
        return x * (1 + t * rib), y, z * (1 + t * rib)

    o.loft([dark, binding, cloth, dark] + [cloth] * 7, rows, 48, fold)


def panel(o, name, center, sweep, length, flare, point, outer, reverse=False):
    dark, binding, cloth, contrast = DYES[name]
    # Upper edge disappears underneath the sash. Sweep may be offset
    # relative to the seam to describe an overlapping or spiralled panel.
    drops = [1, 0.956, 0.924, 0.82, 0.64, 0.43, 0.22, 0]
    prior = []
    for row, t in enumerate(drops):
        band = []
        for i in range(7):
            u = i / 3 - 1
            taper = 1 - point * t**3
            a = center + sweep * taper * u + outer * t
            down = length * t * (1 - point * 0.25 * abs(u) * t**2)
            roll = 0.018 * (1 - abs(u)) * t + 0.004 * cos(3 * u)
            bias = min(1, down / 0.24)
            w = 0.203 + 0.057 * bias + flare * down + roll
            depth = 0.163 + 0.042 * bias + 0.094 * down + roll
            if name == "Glade":
                depth += 0.037 * t * t
            elif name == "Winterhide":
                lift = min(1, down / 0.19)
                if reverse:
                    w += 0.026 * lift
                    depth += 0.028 * lift
                else:
                    w -= 0.027 * lift
                    depth -= 0.009 * lift
            band.append((w * sin(a), 0.994 - down, depth * cos(a)))
        if name == "Winterhide" and reverse:
            if row == 0:
                o.thread(
                    "d4c6ae",
                    band,
                    [0.008, 0.012, 0.013, 0.016, 0.013, 0.012, 0.008],
                    6,
                )
            elif row == 4:
                o.ball(silver, *band[3], 0.011, 0.015, 0.011, n=6)
        if prior:
            for k in range(6):
                color = contrast if reverse else cloth
                if row == 1 or k in (0, 5):
                    color = dark
                if row == 2 or (row == 4 and name == "Foundry"):
                    color = binding
                lower = prior[k : k + 2]
                upper = band[k : k + 2]
                if row in (3, 4) and k in (2, 3):
                    join = upper if row == 3 else lower
                    center_index = 3 - k
                    middle = join[center_index]
                    side = join[1 - center_index]
                    edge = tuple(0.62 * q + 0.38 * r for q, r in zip(side, middle))
                    join[center_index] = edge
                    if k == 2:
                        o.face(binding, prior[3], band[3], edge)
                    else:
                        o.face(binding, band[3], prior[3], edge)
                o.face(color, lower[0], lower[1], upper[1], upper[0])
        prior = band


def flight_scales(o):
    """Paired fans of creased steel feathers below the Skyrill hip plates."""
    for side in (-1, 1):
        for j in range(5):
            # Room for the forward knee and tail. The longest flight feather
            # hangs behind the side seam, with two shorter coverts in front.
            angle = 0.54 + j * 0.47
            length = (0.187, 0.242, 0.294, 0.315, 0.249)[j]
            prior = []
            for t in (1, 0.965, 0.905, 0.77, 0.56, 0.29, 0):
                row = []
                for i in range(7):
                    u = i / 3 - 1
                    a = side * (angle + 0.19 * t) + 0.28 * u * (1 - 0.94 * t**4)
                    rib = 0.012 * (1 - abs(u)) + 0.005 * (j % 2)
                    x = (0.273 + 0.092 * t + rib) * sin(a)
                    z = (0.197 + 0.078 * t + rib) * cos(a)
                    y = 0.785 - length * t - 0.017 * sin(angle)
                    row.append((x, y, z))
                if prior:
                    for k, face in enumerate((shade, steel, silver, steel, steel, shade)):
                        color = brass if t == 0.905 else face
                        o.face(color, prior[k], prior[k + 1], row[k + 1], row[k])
                if t == 0.56:
                    o.ball(brass, *row[3], 0.009, 0.011, 0.009, n=6)
                prior = row


def oath_plates(o, count, drop, shape, face, edge):
    half = tau / (2 * count)
    for i in range(count):
        center = i * 2 * half
        depth = drop * (1.0 - 0.12 * (i % 2))
        prior = None
        for t in (0, 0.13, 0.18, 0.58, 0.87, 0.91, 0.98, 1):
            row = []
            for u in (-1, -0.91, -0.44, 0, 0.44, 0.91, 1):
                angle = center + half * u
                if shape == "Foundry":
                    trim = 0.046 * max(0, (abs(u) - 0.44) / 0.56)
                    fold = 0.013 * (1 - abs(u))
                elif shape == "Hearth":
                    trim = 0.119 * abs(u)
                    fold = 0.032 * (1 - abs(u))
                else:
                    trim = 0.064 * u * u
                    fold = 0.011 * cos(tau * u)
                reach = (depth - trim) * t
                x = (0.217 + 0.25 * reach + fold * t) * sin(angle)
                z = (0.17 + 0.18 * reach + fold * t) * cos(angle)
                y = 0.998 - reach
                row.append((x, y, z))
            if prior:
                for j in range(6):
                    color = edge if j in (0, 5) or t in (0.18, 0.98) else face
                    if t == 1:
                        color = shade
                    o.face(color, row[j], row[j + 1], prior[j + 1], prior[j])
            if t == 0.13:
                o.ball(edge, *row[3], 0.011, 0.012, 0.011, n=6)
            prior = row


def make(garment):
    oath_plates(garment("FoundryOath"), 8, 0.346, "Foundry", steel, brass)
    oath_plates(garment("HearthOath"), 12, 0.399, "Hearth", shade, brass)
    oath_plates(garment("CloisterOath"), 10, 0.383, "Cloister", steel, silver)
    # Separate bolt names let Godot replace the skirt without copying a
    # complete torso into the game pack for every combination.
    o = garment("Glade")
    lining(o, "Glade", 0.728, 0.166, 15)
    for j in range(10):
        angle = j * tau / 10
        panel(
            o, "Glade", angle, 0.381, 0.51 - 0.14 * cos(angle), 0.22, 0.85, 0.16, j % 2
        )

    o = garment("Ashfall")
    lining(o, "Ashfall", 0.727, 0.124, 10)
    for j in range(7):
        angle = j * tau / 7
        panel(
            o,
            "Ashfall",
            angle,
            0.56,
            0.572 - 0.18 * sin(angle + 0.31),
            0.15,
            0.36,
            0.48,
            j % 2,
        )

    o = garment("Highland")
    lining(o, "Highland", 0.77, 0.157, 8)
    for j in range(8):
        panel(
            o,
            "Highland",
            j * tau / 8,
            0.359,
            0.68 if j % 2 == 0 else 0.46,
            0.22,
            0.60,
            0,
            j % 2,
        )

    o = garment("Foundry")
    lining(o, "Foundry", 0.555, 0.124, 12)
    for s in (-1, 1):
        panel(o, "Foundry", 0.95 * s, 0.47, 0.438, 0.23, 0.12, 0)
    panel(o, "Foundry", 0, 0.59, 0.638, 0.18, 0.18, 0, True)
    panel(o, "Foundry", tau / 2, 0.87, 0.593, 0.19, 0.38, 0)

    flight_scales(garment("Pinion"))

    o = garment("Falconer")
    # Asymmetric, short split tail with space for the forward leg.
    panel(o, "Falconer", -0.70, 0.37, 0.47, 0.186, 0.68, -0.23, True)
    for j in range(5):
        panel(
            o,
            "Falconer",
            1.23 + 0.61 * j,
            0.40,
            0.32 + 0.048 * j,
            0.17,
            0.55,
            0.23,
            j % 2,
        )

    o = garment("Icewing")
    for j in range(10):
        panel(
            o,
            "Icewing",
            j * tau / 10,
            0.36,
            0.42 + 0.082 * cos(j * tau / 5),
            0.152,
            0.28,
            0.12,
            j % 2,
        )

    o = garment("Reedwing")
    for j in range(12):
        angle = j * tau / 12
        panel(
            o,
            "Reedwing",
            angle,
            0.36,
            0.65 - 0.16 * cos(angle),
            0.16,
            0.68,
            0.28,
            j % 2,
        )

    o = garment("Winterhide")
    for side in (-1, 1):
        for angle, length in ((0.96, 0.394), (1.68, 0.497), (2.40, 0.564)):
            panel(o, "Winterhide", side * angle, 0.389, length, 0.174, 0.32, side * 0.24)
        for angle, length in ((1.51, 0.331), (2.13, 0.386), (2.75, 0.354)):
            panel(
                o,
                "Winterhide",
                side * angle,
                0.338,
                length,
                0.177,
                0.58,
                -side * 0.15,
                True,
            )

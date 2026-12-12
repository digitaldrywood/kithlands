"""Hearthvale wild harvests. Names bind directly to authored world site IDs."""

import sys
from math import pi, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from region import (
    bake,
    boulder,
    box,
    export,
    face,
    gem,
    pick,
    radial,
    reset,
    shaft,
    u,
    up,
)

reset()


def leaf(p, angle, length, rise, span, color, arch=0.06, tooth=False):
    forward = radial(angle)
    right = radial(angle + pi / 2)
    last = [p] * 3
    for i in range(1, 7):
        t = i / 6
        curve = sin(t * pi)
        rib = p + up * (rise * t + arch * curve) + forward * length * t
        if i == 6:
            face(color[0], last[0], last[1], rib)
            face(color[1], last[1], last[2], rib)
            break
        width = span * curve**0.71 * (0.63 if tooth and i % 2 == 0 else 1)
        edge = rib - up * width * 0.35
        now = [edge - right * width, rib, edge + right * width]
        for k in range(2):
            if i == 1:
                face(color[k], p, now[k + 1], now[k])
            else:
                face(color[k], last[k], last[k + 1], now[k + 1], now[k])
        last = now


def clump(n, extent):
    start = u(0, tau)
    for i in range(n):
        angle = start + i * 2.4
        yield radial(angle) * extent * (i / n) ** 0.5, angle


def sprays(nettle):
    for p, a in clump(6, 0.34):
        top = p + up * u(0.53, 0.82) + radial(a) * 0.13
        shaft(p, top, 0.016, "61703d", 5, 0.009)
        pair = ("456739", "88ae47") if nettle else ("7c9b82", "b3c799")
        for j in range(4):
            tip = p.lerp(top, 0.2 + 0.16 * j)
            for turn in [0, pi]:
                leaf(
                    tip,
                    a + j * 1.57 + turn,
                    0.22 - 0.024 * j,
                    0.018,
                    0.084 - 0.009 * j,
                    pair,
                    0.074,
                    nettle,
                )
        for j in range(6):
            tip = top - up * (j * 0.034)
            end = tip + radial(a + j * 2.4) * (0.04 if not nettle else 0.087)
            if nettle:
                shaft(tip, end, 0.009, "99a845", 4)
                end -= up * 0.038
                gem(end, 0.044, 0.075, "faab32")
                gem(end - up * 0.044, 0.025, 0.045, "fff187")
            else:
                gem(end, 0.037, 0.042, pick(["ceb3fd", "ac82d6", "ebe0ff"]))
    bake("moss" if nettle else "well")


def fern():
    for p, a in clump(10, 0.14):
        length = u(0.42, 0.62)
        last = p
        for j in range(1, 10):
            t = j / 9
            q = p + radial(a) * length * t + up * (0.45 * t + 0.22 * sin(t * pi))
            shaft(last, q, 0.011, "ad6335", 4, 0.009)
            last = q
            if j >= 2:
                for side in [-1, 1]:
                    leaf(
                        q,
                        a + side * 1.23,
                        0.19 * (1 - t * 0.8),
                        0.054,
                        0.038,
                        ("ae5525", "ee9838"),
                        0.02,
                    )
    bake("fern")


def reeds():
    for p, a in clump(11, 0.45):
        top = p + up * u(0.65, 1.03) + radial(a) * 0.12
        shaft(p, top, 0.014, "938653", 5, 0.009)
        shaft(top - up * 0.21, top, 0.038, "703852", 7, 0.029)
        shaft(top, top + up * 0.065, 0.012, "f7da99", 5, 0.004)
        for angle in (a, a + pi):
            leaf(p, angle, 0.25, u(0.28, 0.66), 0.038, ("507269", "93ac76"), 0.11)
    bake("marsh")


def lilies():
    for p, a in clump(5, 0.34):
        top = p + up * u(0.36, 0.68)
        shaft(p, top, 0.015, "517458", 5)
        for j in range(5):
            angle = a + j * tau / 5
            leaf(p, angle, 0.24, 0.075, 0.078, ("296757", "518866"), 0.11)
            leaf(top, angle, 0.165, 0.07, 0.067, ("b4d9ff", "fff9e8"), -0.026)
            leaf(top, angle + 0.63, 0.09, 0.114, 0.047, ("91bdef", "e1edfc"), -0.01)
        gem(top + up * 0.053, 0.053, 0.07, "ffce4a")
    bake("blossom")


def caps():
    for p, a in clump(7, 0.46):
        s = u(0.55, 1.13)
        top = p + up * (0.33 * s)
        shaft(p, top, 0.066 * s, "edded0", 8, 0.037 * s)
        shaft(top - up * 0.09 * s, top, 0.09 * s, "bf8556", 8, 0.044 * s)
        prev = None
        for width, y, c in [
            (0.03, 0, "fbcc97"),
            (0.225, 0.02, "e79c55"),
            (0.218, 0.063, "a8381e"),
            (0.146, 0.157, "cc5125"),
            (0.037, 0.193, "f08c36"),
        ]:
            row = [
                top + (radial(a + j * tau / 11) * width + up * y) * s for j in range(11)
            ]
            if prev:
                for j in range(11):
                    face(c, prev[j - 1], row[j - 1], row[j], prev[j])
            prev = row
        face("f08c36", *row)
        for j in range(4):
            gem(
                top + (radial(a + j * 1.54) * 0.13 + up * 0.167) * s,
                0.022 * s,
                0.012 * s,
                "ffe7ae",
                5,
            )
    bake("redcap")


def crystals(colors):
    for p, a in clump(6, 0.48):
        boulder(p, 0.31, u(0.19, 0.42), False)
    for p, a in clump(11, 0.45):
        axis = up + radial(a) * u(0.12, 0.79)
        start = p + up * 0.18
        length = u(0.31, 0.66)
        r = u(0.06, 0.117)
        top = start + axis * length
        tip = top + axis * r * 1.65
        ring = [radial(a + j * tau / 6) * r for j in range(6)]
        for i, d in enumerate(ring):
            e = ring[i - 1]
            face(pick(colors[:3]), start + d, start + e, top + e, top + d)
            face(pick(colors[2:]), top + d, top + e, tip)
    bake("crystal")


def cluster(site, palette):
    for p, a in clump(7, 0.46):
        h = u(0.22, 0.49)
        boulder(p, 0.27, h, False)
        if site == "iron":
            # Short laminated seams follow the slope of the host stone.
            for j in range(3):
                q = p + up * (h - 0.085 + j * 0.062)
                box(q, (0.4 - j * 0.041, 0.068, 0.19), pick(palette), a, 0.29)
        elif site == "silver":
            for j in range(3):
                q = p + radial(a + j * 1.8) * 0.125 + up * h * 0.82
                box(q, (0.14, 0.175, 0.159), pick(palette), a + 0.2 * j, 0.64)
                box(q + up * 0.082, (0.098, 0.09, 0.078), "dee9fc", a - 0.48, 0.42)
        else:
            for j in range(3):
                q = p + radial(a + j * 2.1) * 0.123 + up * h * 0.89
                r = u(0.078, 0.143)
                gem(q, r, r * 1.24, pick(palette), 8)
                gem(q + up * r * 0.79, r * 0.56, r * 0.57, "ffca54", 6)
    bake(site)


def lathe(p, profile, sides, colors):
    prev = None
    for i, (radius, y) in enumerate(profile):
        row = [p + radial(tau * j / sides) * radius + up * y for j in range(sides)]
        if prev:
            for j in range(sides):
                face(
                    colors[(i - 1) % len(colors)],
                    prev[j],
                    row[j],
                    row[j - 1],
                    prev[j - 1],
                )
        prev = row
    face(colors[-1], *row)


def orchard():
    for p, a in clump(6, 0.52):
        lathe(
            p,
            [
                (0.054, 0.004),
                (0.104, 0.072),
                (0.115, 0.153),
                (0.074, 0.193),
                (0.036, 0.172),
            ],
            10,
            ["8e211a", "bb3123", "e94825", "be4221"],
        )
        q = p + up * 0.17
        stem = q + up * 0.082 + radial(a) * 0.03
        shaft(q, stem, 0.01, "562714", 5)
        leaf(stem, a, 0.114, 0.008, 0.042, ("59912f", "87b744"), 0.023)
    bake("apple")
    shaft(-up * 0.024, up * 0.11, 0.5, "583827", 15)
    for j in range(12):
        r = 0.418 - 0.27 * (j / 11) ** 3
        y = 0.1 + j * 0.071
        lathe(
            up * y,
            [(r - 0.04, 0), (r, 0.022), (r, 0.059), (r - 0.035, 0.085)],
            20,
            ["a06228", "cf9c50", "e3b463"],
        )
        for i in range(10):
            d = radial(i * tau / 10 + j * 0.026)
            shaft(
                d * (r - 0.009) + up * y,
                d * (r - 0.009) + up * (y + 0.079),
                0.018,
                "735125",
                4,
            )
    shaft(
        up * 0.297 + radial(1.9) * 0.398,
        up * 0.297 + radial(1.9) * 0.44,
        0.079,
        "291911",
        11,
    )
    bake("apiary")


orchard()
sprays(False)
sprays(True)
fern()
reeds()
lilies()
caps()
crystals(["245f89", "409ed0", "7cd6ef", "c5fafa"])
cluster("barrow", ["9f4318", "df5e11", "f79814", "ffdb63"])
cluster("iron", ["383945", "85482b", "aa5c3d", "e88a57"])
cluster("silver", ["55597b", "8b94ad", "cbd6e3", "f5f4ff"])
export("specimens")

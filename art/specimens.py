"""Hearthvale wild harvests. Names bind directly to authored world site IDs."""

import sys
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))
import itertools

from region import (
    bake,
    boulder,
    box,
    coppercaps,
    export,
    face,
    gem,
    graded_skin,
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


def nettle_leaf(root, angle, size, bend):
    forward, side = radial(angle), radial(angle + pi / 2)
    previous = None
    for i in range(11):
        t = i / 10
        curve = sin(pi * t)
        mid = root + size * (forward * (0.24 * t) + up * (0.063 * curve + bend * t))
        width = size * (0.004 + 0.082 * curve**0.72 * (1 - 0.4 * t))
        edge = mid - up * width * 0.45
        if i % 2:
            edge += forward * size * 0.014
            width *= 1.23
        tint = "385730" if i < 3 else "578035" if i < 7 else "82a33c"
        row = [(edge - side * width, tint), (mid, "a0bc56"), (edge + side * width, tint)]
        if previous:
            for k in range(2):
                strip = [previous[k], previous[k + 1], row[k + 1], row[k]]
                face(tuple(c for _, c in strip), *(p for p, _ in strip))
        previous = row


def lantern(root, angle, scale):
    outward = radial(angle)
    elbow = root + (outward * 0.065 + up * 0.037) * scale
    crown = elbow + (outward * 0.05 - up * 0.022) * scale
    shaft(root, elbow, 0.005, "789235", 4)
    shaft(elbow, crown, 0.005, "98ab40", 4)
    rows = []
    for depth, width, color in [
        (0, 0.008, "738229"),
        (0.017, 0.032, "c67216"),
        (0.048, 0.039, "fba426"),
        (0.083, 0.032, "ffcd47"),
        (0.101, 0.046, "fff293"),
        (0.088, 0.024, "ffa325"),
    ]:
        center = crown + (outward * 0.29 - up) * depth * scale
        ring = []
        for k in range(10):
            axis = radial(angle + k * tau / 10)
            lobe = k % 2 and depth == 0.101
            offset = axis * width + up * (axis.dot(outward) * width * 0.29)
            if lobe:
                offset = offset * 0.73 + up * 0.016
            ring.append((center + offset * scale, color))
        rows.append(ring)
    graded_skin(rows)


def sprays(nettle):
    variation = Random("Lantern nettle")
    for p, a in clump(6, 0.34):
        top = p + up * u(0.53, 0.82) + radial(a) * 0.13
        shaft(p, top, 0.012 if nettle else 0.016, "61703d", 5, 0.007 if nettle else 0.009)
        for j in range(4):
            tip = p.lerp(top, 0.2 + 0.16 * j)
            for turn in [0, pi]:
                angle = a + j * (pi / 2 if nettle else 1.57) + turn
                if nettle:
                    nettle_leaf(tip, angle, 1.1 - 0.15 * j, variation.uniform(-0.06, 0.06))
                else:
                    leaf(
                        tip,
                        angle,
                        0.22 - 0.024 * j,
                        0.018,
                        0.084 - 0.009 * j,
                        ("7c9b82", "b3c799"),
                        0.074,
                    )
        for j in range(6):
            if nettle:
                lantern(top.lerp(p, j * 0.053), a + j * 2.4, 0.61 + 0.09 * j)
            else:
                end = top - up * (j * 0.034) + radial(a + j * 2.4) * 0.04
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


def wick(root, direction, height, size, turn):
    shoulder = root + direction * 0.07 + up * (height - 0.29 * size)
    joint = root + up * height * 0.34 + direction * 0.012
    shaft(root, joint, 0.017, "3b5745", 5, 0.014)
    shaft(joint, shoulder, 0.014, "89995b", 5, 0.011)
    layers = []
    for y, width, tint in [
        (0, 0.012, "424339"),
        (0.024, 0.048, "461c49"),
        (0.079, 0.055, "722051"),
        (0.19, 0.05, "a22c66"),
        (0.245, 0.045, "d45b86"),
        (0.265, 0.044, "ffe3a8"),
        (0.308, 0.034, "fff5da"),
        (0.335, 0.009, "ffcb78"),
    ]:
        center = shoulder + (up * y + direction * (0.13 * y + 0.53 * y * y)) * size
        row = []
        for j in range(10):
            rib = j * tau / 10 + turn + y
            flare = 0.006 if j % 2 and y > 0.24 else 0
            row.append((center + (radial(rib) * (width + flare) + up * flare) * size, tint))
        layers.append(row)
    graded_skin(layers)
    shaft(center, center + (up * 0.074 + direction * 0.03) * size, 0.008, "edaf42", 5, 0.002)
    for j in range(5):
        side = radial(j * tau / 5 + turn)
        across = side.cross(up) * 0.014 * size
        base = layers[4][2 * j][0]
        fold = base + (up * 0.031 + side * 0.027) * size
        tip = fold + (up * (0.042 + 0.018 * sin(j + turn)) + side * 0.015) * size
        face(("c04a63", "ffd486", "fff6db", "ffda97"), base, fold - across, tip, fold + across)


def reed_blade(root, angle, height, reach):
    forward = radial(angle)
    last = [root] * 3
    for i in range(1, 9):
        t = i / 8
        arch = sin(t * pi)
        center = root + up * (height * t + 0.19 * arch) + forward * reach * t**1.7
        width = 0.056 * sin(t * pi) ** 0.65
        side = radial(angle + pi / 2 + 0.65 * t) * width
        fold = center - forward * width * 0.48
        row = [center - side, fold, center + side]
        if i < 4:
            colors = ("133b40", "246253")
        elif i < 7:
            colors = ("287263", "6fa870")
        else:
            colors = ("7eb076", "c9d58a")
        for j, tint in enumerate(colors):
            if i == 1:
                face(tint, root, row[j + 1], row[j])
            elif i == 8:
                face(tint, last[j], last[j + 1], center)
            else:
                face(tint, last[j], last[j + 1], row[j + 1], row[j])
        last = row


def reeds():
    for p, a in clump(11, 0.45):
        height = u(0.81, 1.22)
        wick(p, radial(a), height, height * 0.92, a)
        for angle in (a, a + pi):
            reed_blade(p, angle, u(0.30, 0.79), 0.36)
        reed_blade(p, a + 1.7, height * 0.76, 0.23)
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
    # Retain clump's phase and one size draw per cap for the mineral kit.
    samples = [(p, a, u(0.78, 1.07)) for p, a in clump(7, 0.57)]
    coppercaps(samples, "redcap")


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


def orchard():
    # Windfalls sit in the grass. Keep the single phase draw
    # shared with the herb recipes. Individual fruit have an isolated stream.
    local = Random("amber-windfalls")
    for i, (p, a) in enumerate(clump(6, 0.54)):
        radius = local.uniform(0.099, 0.143)
        axis = (up + radial(a) * local.uniform(0.12, 0.84)).normalized()
        across = axis.cross(radial(a)).normalized()
        along = across.cross(axis)
        center = p + up * (0.81 * radius)
        skin = local.choice(["b02a1c", "983125", "bf3125"])
        blush = "d68433" if i % 3 else "ddb659"
        profile = [
            (0.08, -0.7, "703321"),
            (0.4, -0.83, "862621"),
            (0.67, -0.67, skin),
            (0.93, -0.24, skin),
            (1.0, 0.21, skin),
            (0.89, 0.58, skin),
            (0.63, 0.81, skin),
            (0.33, 0.79, blush),
            (0.12, 0.54, "69411d"),
        ]
        rows = [[] for _ in profile]
        for j in range(15):
            t = tau * j / 15
            d = along * cos(t) - across * sin(t)
            lobe = sin(5 * t) + 0.58 * cos(2 * t)
            for k, (w, h, tint) in enumerate(profile):
                q = d * w * (1 + lobe * 0.036)
                q += axis * (h + 0.052 * lobe * h * h)
                if k in (3, 4, 5, 6) and cos(t + a) > 0.46 + local.uniform(-0.22, 0.24):
                    tint = blush if k >= 5 else "c4421d"
                rows[k].append((center + q * radius, tint))
        graded_skin(rows)
        stem = center + axis * (1.16 * radius) + along * 0.021
        shaft(center + axis * radius * 0.49, stem, 0.008, "4f3520", 5, 0.005)
        if i % 3:
            leaf(stem, a, 0.106, -0.048, 0.038, ("447031", "769b45"), 0.035, True)
    # Some detached leaves lodged in the grass, including a half-dry one.
    for i in range(7):
        p = radial(i * 2.4) * local.uniform(0.33, 0.5)
        leaf(
            p + up * 0.003,
            i * 2.4 + 1.24,
            0.164,
            0.011,
            0.046,
            ("b4782b", "996323") if i % 3 == 0 else ("456331", "687437"),
            0.015,
            True,
        )
    bake("apple")


def skep():
    # A long coil of golden straw. Recess the fibre between courses and
    # follow the narrowing profile with split willow bindings.
    local = Random("honeyhill")
    shaft(-up * 0.045, up * 0.09, 0.486, "513428", 14)
    shaft(up * 0.09, up * 0.126, 0.515, "865537", 14)
    layers = []
    for j in range(11):
        y = j * 0.073 + 0.12
        r = 0.422 - 0.317 * (j / 10) ** 3
        for height, w, tint in [
            (0, 0.922, "835027"),
            (0.018, 0.99, "ba813b"),
            (0.045, 1.0, "d4a355"),
            (0.068, 0.97, "daad60"),
        ]:
            row = []
            for i in range(20):
                a = i * tau / 20
                ripple = 0.007 * sin(a * 4 + j * 0.54)
                radius = r * w + 0.005 * sin(a * 7) + local.uniform(-0.003, 0.003)
                row.append((radial(a) * radius + up * (y + height + ripple), tint))
            layers.append(row)
    graded_skin(layers)
    for i in range(10):
        path = []
        # Anchor both edges on the woven surface. A straight chord from
        # one coil to the next would disappear inside the tapered crown.
        for j, row in enumerate(layers):
            edge = row[2 * i][0]
            r, h = edge.xz.length, edge.y
            a = i * tau / 10 + 0.007 * j
            p = radial(a) * (r + 0.012) + up * h
            across = radial(a + pi / 2) * 0.013
            path.append((p - across, p + across))
        for (a, b), (c, d) in itertools.pairwise(path):
            face("704421", a, c, d, b)
    # Woven stopper at the crown with a loop to lift the skep.
    shaft(up * 0.887, up * 0.943, 0.115, "925326", 12, 0.076)
    left = radial(0.22)
    for i in range(9):
        a = pi * i / 9
        b = pi * (i + 1) / 9
        shaft(
            left * 0.061 * cos(a) + up * (0.935 + 0.116 * sin(a)),
            left * 0.061 * cos(b) + up * (0.935 + 0.116 * sin(b)),
            0.014,
            "85522f",
            5,
        )
    # Dark landing tunnel facing the path. A wax-polished board and twin
    # brackets distinguish its lip from the surrounding straw.
    front = radial(1.29)
    side = radial(1.29 + pi / 2)
    mouth = up * 0.32 + front * 0.429
    shaft(mouth - front * 0.062, mouth + front * 0.016, 0.091, "704021", 13)
    shaft(mouth + front * 0.017, mouth + front * 0.02, 0.071, "21160f", 13)
    box(
        mouth - up * 0.082 + front * 0.06,
        (0.305, 0.027, 0.178),
        "ba8543",
        1.29 + pi / 2,
    )
    for s in (-1, 1):
        p = mouth + side * s * 0.103
        shaft(p - up * 0.21, p + front * 0.092 - up * 0.093, 0.019, "824729", 4)
    for s in (-1, 1):
        nail = mouth + side * s * 0.128 + front * 0.097
        shaft(nail - up * 0.074, nail - up * 0.065, 0.008, "573820", 6)
    bake("apiary")


orchard()
skep()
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

"""Original shell, feather, glass and foundry details for the flooded archive.

Blender -b --factory-startup --python-exit-code 1 -P art/crownwater.py
Authored Y-up, +Z forward. All offsets relative to existing creature joints.
"""

import sys
from math import cos, sin, pi, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import Piece, V, X, Y, Z, blend, emit, parts
from reliquary import band, finish

ink = "13132d"
sea = "0c5269"
verdigris = "27aaa1"
glass = "91f3e9"
copper = "a75c2c"
gold = "ffc855"
straw = "f7dfaf"
slate = "342c4e"
wine = "8f254e"
sides = [(-1, "L"), (1, "R")]


def part(id, joint, anchor, style="Still", at=None):
    p = Piece(id + "__" + joint + "__" + style, anchor if at is None else at)
    p.anchor = V(anchor)
    return p


def spoke(a):
    return X * cos(a) + Z * sin(a)


def spine(p, root, end, width, color, m=1):
    p.sweep(
        [
            (root, width, width),
            (root + end * 0.58 + Y * width * 0.56, width * 0.67, width * 0.54),
            (root + end, 0.004, 0.004),
        ],
        lambda i, a, q: blend(color, straw, i * 0.28 + 0.14 * cos(a * 3)),
        8,
        m,
    )


def pearl(p, o, r):
    p.oval(copper, o, r, r, r, 8, 1)
    p.oval(glass, o + Z * r * 0.61, r * 0.63, r * 0.63, r * 0.61, 8, 2)


def chambered_shell():
    # A vertical coil like a nautilus in cross-section, carried above the
    # palps. Both sides have raised septa and an exposed spiral of nacre.
    b = part("cf_left", "Beast", (0, 0, 0))
    c = V((0, 0.948, -0.13))
    b.oval(ink, c, 0.393, 0.602, 0.591, 21)
    for s, side in sides:
        o = c + X * s * 0.365

        def coil(a):
            r = 0.05 + 0.038 * a
            return o + V((-s * r * 0.31, r * sin(a), r * cos(a)))

        b.sweep(
            [
                (coil(i * 0.205), 0.024 + i * 0.00068, 0.024 + i * 0.00068)
                for i in range(65)
            ],
            lambda i, a, q: blend(
                verdigris, straw, 0.23 + 0.21 * sin(i * 0.53) + 0.23 * cos(a)
            ),
            7,
            1,
        )
        for i in range(25):
            a = i * 0.26 + 6.32
            b.line(
                gold if i % 3 == 0 else sea, coil(a), coil(a - tau), 0.019, 0.011, 6, 1
            )
        pearl(b, o, 0.089)
        root = V((s * 0.30, 0.51, 0.10))
        arm = part("cf_left", "Beast", (0, 0, 0), "Siphon" + side, root)
        for j in range(3):
            pts = []
            for i in range(15):
                u = i / 14
                a = u * (pi + 0.79) + j * 0.47
                at = root + V(
                    (
                        s * (0.82 * u + 0.085 * sin(a * 2)),
                        0.335 * sin(a) - 0.09 * u,
                        0.31 * sin(a * 0.9) + 0.35 * u - j * 0.269 * u,
                    )
                )
                pts.append((at, 0.102 - 0.093 * u, 0.087 - 0.083 * u))
                if i in (5, 8, 11):
                    arm.oval(verdigris, at + X * s * 0.064, 0.028, 0.027, 0.027, 6, 1)
            arm.sweep(
                pts,
                lambda i, a, q: blend(ink, glass, 0.14 + 0.34 * cos(a) + 0.27 * i / 14),
                8,
            )
        for j in range(3):
            v = V((s * (0.26 + j * 0.11), 0.42 - 0.12 * j, 0.18))
            spine(b, c + v, v * 0.62, 0.078, gold)
    for j in range(11):
        a = j * 0.235 - 0.13
        d = V((0, sin(a), cos(a)))
        o = c + d * 0.54
        b.oval(sea, o, 0.159, 0.091, 0.082, 9, 1)
        pearl(b, o + d * 0.057, 0.049)


def reeds_and_wings():
    # Feather fans articulate with the wing's leading edge. The Echo
    # Warden's resonators and outer streamers lag its diving stroke.
    for id, color in [
        ("cf_pat02", "8cb459"),
        ("cf_pat08", copper),
        ("cf_pat13", "5862a4"),
        ("cf_right", sea),
    ]:
        b = part(id, "Flitter", (0, 0, 0))
        for s, side in sides:
            wing = part(id, "Wing" + side, (s * 0.087, 1.09, 0))
            for i in range(10):
                u = i / 9
                o = V(
                    (s * (0.123 + 0.77 * u), 1.102 + 0.237 * sin(pi * u * 0.93), 0.018)
                )
                length = 0.27 + sin(pi * u) * 0.19
                if id == "cf_pat08":
                    spine(wing, o, V((s * 0.16, 0.19 * (1 - u), -0.22)), 0.056, color)
                elif id == "cf_pat13":
                    wing.lock(
                        o, V((s * 0.32, 0.26 * u, -length)), Y, 0.115, color, glass
                    )
                    wing.lock(
                        o + Y * 0.02,
                        V((s * 0.34, 0.26 * u, -length * 0.64)),
                        Y,
                        0.047,
                        straw,
                        color,
                    )
                else:
                    wing.lock(
                        o,
                        V((s * (0.11 + 0.12 * u), -0.1, -length)),
                        Y,
                        0.091,
                        color,
                        ink,
                    )
                    wing.lock(
                        o + Y * 0.027,
                        V((s * 0.12, -0.07, -length * 0.78)),
                        Y,
                        0.027,
                        glass if id == "cf_right" else straw,
                        color,
                    )
            if id != "cf_right":
                for i in range(3):
                    b.lock(
                        V((s * 0.05, 1.016, -0.09)),
                        V((s * (0.06 + 0.11 * i), -0.42 + 0.06 * i, -0.33)),
                        Z,
                        0.068,
                        color,
                        straw,
                    )
                continue
            o = V((s * 0.11, 1.24, 0.027))
            harp = part(id, "Flitter", (0, 0, 0), "Harp" + side, o)
            for j in range(3):
                pts = []
                for i in range(22):
                    u = i / 21
                    a = (u - 0.44) * pi * 1.40
                    at = o + V(
                        (
                            s * (0.20 + 0.085 * j) * cos(a) + s * 0.22,
                            (0.21 + 0.072 * j) * sin(a) + 0.217,
                            -0.064 * j,
                        )
                    )
                    pts.append((at, 0.019, 0.024))
                harp.sweep(pts, straw if j == 1 else gold, 7, 1)
                pearl(harp, pts[-1][0], 0.042)
                harp.line(verdigris, o, pts[0][0], 0.039, 0.027, 7, 1)
            for j in range(4):
                p = V((s * 0.102, 1.13, 0.04))
                b.lock(
                    p,
                    V((s * (0.142 + j * 0.075), 0.51 - 0.086 * j, -0.085)),
                    Z,
                    0.072,
                    glass,
                    sea,
                )
                b.lock(
                    p - Y * 0.1,
                    V((s * (0.09 + j * 0.085), -0.73 + j * 0.087, -0.36)),
                    Z,
                    0.086,
                    glass,
                    ink,
                )
        if id == "cf_right":
            band(b, gold, (0, 1.061, 0.036), 0.218, 0.188, 0.025)
            pearl(b, V((0, 1.055, 0.242)), 0.079)


def bells():
    for id in ["cf_pat05", "cf_pat09", "cf_pat11"]:
        b = part(id, "Beast", (0, 0, 0))
        if id == "cf_pat05":
            for j in range(3):
                for i in range(11):
                    d = spoke(i * tau / 11 + 0.27 * j)
                    brow = max(0, d.z) ** 2
                    b.lock(
                        Y * (0.355 + j * 0.16 + brow * 0.21) + d * 0.222,
                        d * (0.59 - j * 0.13 - brow * 0.18)
                        + Y * (0.15 + j * 0.159 + brow * 0.19),
                        Y,
                        0.191,
                        "ce4257" if j != 1 else "fda457",
                        "722055",
                    )
            continue
        if id == "cf_pat09":
            for j in range(2):
                band(
                    b,
                    glass,
                    (0, 0.66 + j * 0.11, 0),
                    0.48 - j * 0.083,
                    0.48 - j * 0.083,
                    0.028,
                )
            for i in range(9):
                d = spoke(i * tau / 9)
                o = d * 0.512 + Y * 0.60
                b.oval(sea, o, 0.115, 0.12, 0.116, 8)
                pearl(b, o + d * 0.08, 0.081)
                b.lock(o, d * 0.37 - Y * 0.39, d, 0.091, glass, sea)
            continue
        # Name Thief carries a broken porcelain mask. The captured
        # travellers' wax seals hang from its two spreading valve shells.
        b.oval(ink, (0, 0.671, 0.227), 0.32, 0.314, 0.254, 15)
        b.sweep(
            [
                ((0, 0.963, 0.304), 0.104, 0.062),
                ((0, 0.773, 0.476), 0.075, 0.092),
                ((0, 0.593, 0.548), 0.046, 0.064),
                ((0, 0.443, 0.533), 0.009, 0.008),
            ],
            gold,
            9,
            1,
        )
        for s, side in sides:
            o = V((s * 0.089, 0.692, 0.459))
            wing = V((s * 0.254, 0.153, -0.124))
            for j in range(4):
                d = V((s * (0.195 + 0.022 * j), 0.253 - 0.096 * j, -0.14))
                b.lock(o + Y * (0.05 - 0.048 * j), d, Z, 0.087, straw, "af6b50")
            b.sweep(
                [
                    (o, 0.029, 0.021),
                    (o + wing * 0.41, 0.05, 0.028),
                    (o + wing, 0.009, 0.007),
                ],
                ink,
                9,
            )
            b.oval(glass, o + Z * 0.02 + wing * 0.33, 0.014, 0.039, 0.014, 8, 2)
            for j in range(4):
                b.lock(
                    o + wing * 0.237 * j + Y * 0.046,
                    V((s * 0.032, 0.351 - 0.062 * j, -0.21)),
                    Z,
                    0.058,
                    wine,
                    ink,
                )
            b.line(gold, o + Y * 0.052, o + wing + Y * 0.041, 0.022, 0.013, 7, 1)
            root = V((s * 0.252, 0.40, -0.161))
            valve = part(id, "Beast", (0, 0, 0), "Valve" + side, root)
            for j in range(9):
                d = V((s * (0.189 + j * 0.077), 0.93 - 0.066 * j, -0.205 + 0.044 * j))
                valve.lock(root, d, Z, 0.124, straw if j % 2 else wine, ink)
                valve.line(gold, root, d * 0.93 + root, 0.017, 0.011, 5, 1)
                if j % 3 == 0:
                    tip = d * 0.93 + root
                    valve.line(copper, tip, tip - Y * 0.18, 0.012, 0.013, 5, 1)
                    valve.oval(wine, tip - Y * 0.18, 0.066, 0.069, 0.028, 8, 1)
                    pearl(valve, tip - Y * 0.18 + Z * 0.024, 0.028)


def trackers():
    for id, color in [
        ("cf_pat04", verdigris),
        ("cf_pat07", "a64830"),
        ("cf_pat10", glass),
        ("cf_pat14", gold),
    ]:
        back = part(id, "Beast", (0, 0.68, 0))
        head = part(id, "Snout", (0, 0.97, 0.47))
        for s, side in sides:
            for i in range(7):
                q = V((s * 0.183, 1.082 - i * 0.032, 0.389 - 0.117 * i))
                if id == "cf_pat04":
                    back.lock(q, V((s * 0.111, 0.217, -0.32)), Y, 0.109, sea, color)
                elif id == "cf_pat07":
                    spine(back, q, V((s * 0.16, 0.29 - 0.021 * i, -0.15)), 0.103, color)
                elif id == "cf_pat10":
                    back.lock(
                        q, V((s * 0.21, 0.161, -0.324)), Y, 0.161, color, "4581bd"
                    )
                else:
                    back.lock(q, V((s * 0.214, 0.214, -0.301)), Y, 0.148, ink, copper)
                    back.lock(
                        q + Y * 0.044,
                        V((s * 0.19, 0.17, -0.241)),
                        Y,
                        0.06,
                        gold,
                        verdigris,
                    )
            p = V((s * 0.213, 1.126, 0.728))
            if id == "cf_pat14":
                p += Y * 0.126 + X * (s * 0.042) - Z * 0.045
                horn = part(id, "Snout", (0, 0.97, 0.47), "Crest" + side, p)
                for j in range(5):
                    d = V((s * (0.063 + 0.088 * j), 0.71 - 0.12 * j, -0.309))
                    horn.lock(p, d, Z, 0.106, gold, sea)
                    horn.line(copper, p, p + d * 0.95, 0.028, 0.011, 7, 1)
                    pearl(horn, p + d * 0.87, 0.039)
                head.oval(sea, p, 0.136, 0.116, 0.177, 9, 1)
                pearl(head, p + Z * 0.151, 0.069)
                head.line(gold, p + Z * 0.135, (0, 1.269, 0.909), 0.039, 0.048, 9, 1)
            elif id == "cf_pat07":
                for j in range(6):
                    head.lock(
                        p,
                        V((s * 0.207, 0.136 - 0.083 * j, -0.23)),
                        X * s,
                        0.071,
                        color,
                        straw,
                    )
            elif id == "cf_pat10":
                spine(head, p, V((s * 0.198, 0.367, -0.22)), 0.089, "579ad3")
                spine(head, p + Y * 0.153, V((s * 0.232, 0.128, -0.006)), 0.048, glass)
            else:
                for j in range(5):
                    head.lock(
                        p,
                        V((s * 0.23, 0.177 - 0.077 * j, -0.197)),
                        Z,
                        0.054,
                        glass,
                        sea,
                    )
        if id == "cf_pat14":
            band(back, copper, (0, 0.98, 0.517), 0.382, 0.37, 0.047)
            pearl(back, V((0, 0.973, 0.895)), 0.098)


def guild():
    for id in ["cf_pat03", "cf_pat06", "cf_pat12", "cf_pat15"]:
        pack = part(id, "Beast", (0, 0.60, 0))
        cap = part(id, "Cowl", (0, 0.938, 0.046))
        c = V((0, 0.933, -0.303))
        if id == "cf_pat06":
            # Nineteen offset spokes, independently rotating escapement,
            # a pair of riveted brass collectors and fluted chimney caps.
            disc = part(id, "Beast", (0, 0.60, 0), "Escapement", c)
            for r in [0.42, 0.51]:
                band(disc, gold, c, r, r, 0.039, vertical=True)
            for i in range(19):
                d = X * cos(tau * i / 19) + Y * sin(tau * i / 19)
                disc.line(copper, c + d * 0.47, c + d * 0.59, 0.049, 0.043, 6, 1)
                if i % 2:
                    disc.line(gold, c, c + d * 0.412, 0.023, 0.023, 6, 1)
                    pearl(disc, c + d * 0.485, 0.037)
            for s, side in sides:
                o = V((s * 0.323, 0.891, 0.025))
                arm = part(id, "Hand" + side, (s * 0.27, 0.81, 0))
                for j in range(3):
                    arm.oval(
                        [copper, sea, gold][j],
                        o + Y * j * 0.062,
                        0.228 - 0.022 * j,
                        0.104,
                        0.228 - 0.031 * j,
                        11,
                        1,
                    )
                tip = c + V((s * 0.325, 0.745, 0))
                pack.line(sea, tip - Y * 0.58, tip, 0.093, 0.114, 10, 1)
                for j in range(3):
                    band(pack, gold, tip - Y * j * 0.069, 0.121, 0.121, 0.019, n=11)
            cap.oval(copper, (0, 1.269, -0.031), 0.238, 0.166, 0.196, 13, 1)
            pearl(cap, V((0, 1.272, 0.164)), 0.085)
        elif id == "cf_pat03":
            for j in range(9):
                a = j * 0.68
                o = c + spoke(a) * 0.23
                pack.line(straw, o - Y * 0.278, o + Y * 0.477, 0.019, 0.014, 6)
                pack.line(
                    sea,
                    o - Y * 0.278,
                    c + spoke(a + 0.68) * 0.23 + Y * 0.477,
                    0.019,
                    0.016,
                    6,
                )
            for j in range(6):
                band(
                    pack, copper, c + Y * (j * 0.151 - 0.278), 0.238, 0.238, 0.014, n=13
                )
            for s, side in sides:
                cap.lock(
                    V((s * 0.185, 1.24, -0.01)),
                    V((s * 0.122, 0.32, -0.21)),
                    Z,
                    0.12,
                    sea,
                    glass,
                )
        elif id == "cf_pat12":
            for s, side in sides:
                for j in range(3):
                    o = c + X * s * (0.11 + 0.098 * j)
                    q = o + V((s * 0.18, 0.627 - 0.08 * j, -0.032))
                    pack.line(slate, o, q, 0.085, 0.063, 9, 1)
                    pack.line(copper, q - Y * 0.071, q, 0.085, 0.087, 9, 1)
                    pack.oval(gold, q, 0.057, 0.035, 0.059, 8, 2)
                cap.oval(copper, (s * 0.181, 1.18, 0.153), 0.091, 0.139, 0.084, 9, 1)
        else:
            # Counterweight keys on a yoke, verdigris bells and a low
            # waterman's hat with a split brim.
            cap.sweep(
                [
                    ((0, 1.25, 0), 0.385, 0.421),
                    ((0, 1.285, 0), 0.415, 0.44),
                    ((0, 1.444, -0.035), 0.089, 0.08),
                ],
                sea,
                17,
                1,
                Y,
            )
            band(cap, gold, (0, 1.283, 0), 0.414, 0.441, 0.012)
            pack.line(copper, c - X * 0.546, c + X * 0.546, 0.039, 0.039, 8)
            for s, side in sides:
                o = c + X * s * 0.493
                pack.line(gold, o, o - Y * 0.38, 0.023, 0.023, 6, 1)
                band(pack, gold, o - Y * 0.39, 0.087, 0.109, 0.018, n=14, vertical=True)


def archive():
    # Tide dials and leaves of illuminated manuscript, held by
    # the spinning archive. Open fragments surface only in phase two.
    p = part("cf_boss", "Orbit", (0, 2.45, 0))
    pages = part("cf_boss", "Orbit", (0, 2.45, 0), "Phase2")
    tide = part("cf_boss", "Orbit", (0, 2.45, 0), "Phase3")
    for i in range(5):
        d = spoke(tau * i / 5)
        q = Y * 2.46 + d * 1.267
        p.line(gold, q - Y * 0.163, q + Y * 0.09, 0.083, 0.087, 8, 1)
        p.oval(sea, q + Y * 0.105, 0.144, 0.163, 0.138, 9, 1)
        p.oval(glass, q + Y * 0.214, 0.098, 0.132, 0.095, 9, 2)
        for side in [-1, 1]:
            a = tau * (i + 0.5) / 5
            v = spoke(a)
            tangent = spoke(a + pi / 2)
            root = v * 1.24 + Y * 2.51
            spine_tip = root + v * 0.36 + Y * 0.76
            edge = tangent * side * 0.38
            corners = [root, root + edge + Y * 0.12, spine_tip + edge + Y * 0.12, spine_tip]
            pages.face(0, *[pages.vert(pt, shade) for pt, shade in zip(corners, [copper, gold, "fff3cd", straw])])
            pages.line(gold, corners[1], corners[2], 0.026, 0.018, 6, 1)
            pages.line(straw, corners[2], spine_tip, 0.021, 0.019, 6, 2)
            for row in range(3):
                start = root.lerp(spine_tip, 0.44 + 0.16 * row) + v * 0.012
                span = edge + Y * 0.12
                pages.line(sea, start + span * 0.17, start + span * (0.63 + 0.1 * row), 0.021, 0.016, 5)
        curve = []
        for j in range(10):
            t = j / 9
            axis = spoke(tau * i / 5 + 1.04 * t)
            crest = axis * (1.27 + 0.76 * sin(pi * t)) + Y * (2.54 + 1.09 * t)
            curve.append((crest, 0.17 * (1 - t * t) + 0.01, 0.085 * (1 - t) + 0.01))
        tide.sweep(curve, lambda j, a, v: blend("472884", "93ffff", j / 9 + 0.16 * cos(a * 3)), 9, 1)
        for j in range(1, len(curve)):
            start, end = curve[j - 1][0], curve[j][0]
            tide.line(glass, start + Y * curve[j - 1][1], end + Y * curve[j][1], 0.028, 0.023, 6, 2)
        pearl(tide, curve[-1][0], 0.093)


finish("Reefglass and bronze", "80f2db", 0.29, 0.54)
chambered_shell()
reeds_and_wings()
bells()
trackers()
guild()
archive()
for mesh in parts:
    mesh.pivot -= mesh.anchor
emit("crownwater")

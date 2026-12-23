"""Kithlands understory, grouped by habitat for MultiMesh instancing."""

import sys
from pathlib import Path
from math import sin, cos, tau

sys.path.insert(0, str(Path(__file__).resolve().parent))
from region import V, radial, up, shaft, gem, u, pick, face, bake, reset, export

reset()


class Blade(tuple):
    def __new__(cls, vertices):
        colors = super().__new__(cls, (v[1] for v in vertices))
        colors.uv = [(2.5 + v[2] * 0.5, 1 - v[3]) for v in vertices]
        return colors


def blade(*vertices):
    face(Blade(vertices), *(v[0] for v in vertices))


def understory(name):
    bake(name, face_uv=lambda colors, points: getattr(colors, "uv", None))


def rosette(p, n, extent, width, height, colors, serrate=False):
    a = u(0, tau)
    for i in range(n):
        a += 2.4
        along, across = radial(a), radial(a + tau / 4)
        length = u(0.61, 1.29) * extent
        tall = height * u(0.68, 1.2)
        light = pick(colors[1:])
        curl = sin(i * 3.7 + a)
        rib = (p - up * 0.014, colors[0], 0, 0)
        for j, t in enumerate([0.28, 0.57, 0.81, 1.0]):
            reach = length * t * (0.8 + 0.2 * t)
            lift = tall * (1.5 * t - (0.74 + 0.19 * curl) * t * t)
            mid = p + along * reach + up * lift + across * (0.28 * curl * width * t * t)
            spine = (mid, colors[-1] if j >= 1 else colors[1], 0, t)
            if j == 3:
                blade(rib, left, spine)
                blade(rib, spine, right)
                continue
            span = width * (0.66, 1.0, 0.48 if serrate else 0.64)[j]
            edge = mid - up * span * 0.39
            twist = up * span * curl * (t - 0.28)
            l = (edge - across * span - twist, light, -1, t)
            r = (edge + across * span + twist, colors[1], 1, t)
            if j:
                blade(rib, left, l, spine)
                blade(rib, spine, r, right)
            else:
                blade(rib, l, spine)
                blade(rib, spine, r)
            rib, left, right = spine, l, r


def grass(colors, length):
    for i in range(64):
        a = u(0, tau)
        p = radial(a) * u(0.02, 0.46) - up * 0.029
        base = radial(a + tau / 4) * u(0.008, 0.023)
        h = u(0.095, length)
        bend = radial(a) * h * u(0.23, 0.9)
        middle = p + up * h * 0.69 + bend * 0.31
        lower = colors[0]
        upper = colors[1]
        tip = pick(colors[1:])
        face((lower, lower, upper, upper), p - base, p + base, middle + base * 0.63, middle - base * 0.63)
        face((upper, upper, tip), middle - base * 0.63, middle + base * 0.63, p + up * h + bend)


def blossom(p, hue):
    shaft(p - up * 0.021, p + up * 0.29, 0.009, "536125", 4, 0.005)
    p += up * 0.29
    for j in range(6):
        b = radial(tau * j / 6)
        side = b.cross(up) * 0.023
        tip = p + b * 0.061 + up * u(0.012, 0.042)
        face(hue, p, tip - side, tip + b * 0.014, tip + side)
    gem(p + up * 0.012, 0.026, 0.019, "e9a32b", 5)


def bracket(anchor, outward, radius, phase):
    radius = min(radius, (0.485 - V((anchor.x, 0, anchor.z)).length) / 1.085)
    side = outward.cross(up)
    underside = anchor - up * radius * 0.21
    for i in range(7):
        angle = (i / 6 - 0.5) * 2.72
        flare = 1 + 0.085 * sin(phase + i * 2.7)
        ray = (outward * cos(angle) + side * sin(angle)) * radius * flare
        lip = anchor + ray + up * radius * (0.13 * cos(angle) + 0.04 * sin(phase + i))
        ridge = anchor + ray * 0.72 + up * radius * (0.17 + 0.06 * cos(angle))
        if i:
            face(("66371f", "c57d39", "c57d39"), anchor, ridge, previous_ridge)
            face(("b05d26", "b05d26", "ffe8ac", "ffe8ac"), previous_ridge, ridge, lip, previous_lip)
            face(("734829", "d4a669", "d4a669"), underside, previous_lip, lip)
        else:
            face("a56231", anchor, ridge, lip, underside)
        previous_lip, previous_ridge = lip, ridge
    face("a56231", underside, lip, ridge, anchor)


def shelf(colors, height, fungus=False):
    for k in range(7):
        p = radial(u(0, tau)) * u(0.04, 0.42)
        top = p + radial(u(0, tau)) * u(0.01, 0.06) + up * u(0.06, height)
        w = u(0.047, 0.129)
        sail = top + up * w * 0.39 + radial(u(0, tau)) * w * 0.45
        ring = [radial(i * tau / 5) * u(0.6, 1.2) * w for i in range(5)]
        for i, b in enumerate(ring):
            a = ring[i - 1]
            face(
                pick(colors[:2]), p + a - up * 0.12, p + b - up * 0.12, top + b, top + a
            )
            face(pick(colors[2:]), top + a, top + b, sail)
        if fungus and top.y > 0.145:
            outward = V((top.x, 0, top.z)).normalized()
            base = p - up * 0.12
            bracket(base.lerp(top, 0.87) + outward * w * 0.38, outward, 0.088 + w * 0.49, k)
            if p.length > 0.31:
                flank = (outward + outward.cross(up) * 0.82).normalized()
                bracket(base.lerp(top, 0.68) + flank * w * 0.38, flank, 0.094, k + 2)


green = ["233521", "55642b", "87923a", "a1a344"]
grass(green, 0.28)
for i in range(3):
    rosette(radial(i * 2.4) * 0.28, 7, 0.19, 0.042, 0.24, green)
for i in range(4):
    blossom(radial(i * 2.4) * 0.3, "e6d8a2")
understory("Clover")

grass(["19221a", "485f28", "829135"], 0.36)
for i in range(4):
    rosette(
        radial(i * 2.4) * 0.22,
        9,
        0.36,
        0.057,
        0.44,
        ["163019", "3a5b24", "697d27", "809e42"],
        True,
    )
understory("Briar")

grass(["383714", "758734", "c0aa38"], 0.31)
for i in range(3):
    rosette(radial(i * 2.4) * 0.22, 7, 0.24, 0.039, 0.25, green)
for i in range(9):
    blossom(radial(i * 2.4) * u(0.13, 0.39), pick(["f1b4c2", "f1d1aa", "9f5790"]))
understory("Campion")

grass(["234044", "428575", "5ea580", "b2a66e"], 0.39)
for i in range(3):
    rosette(
        radial(i * 2.4) * 0.25,
        7,
        0.2,
        0.045,
        0.53,
        ["342738", "962e47", "e16053", "ea9f73"],
    )
understory("Anemone")

shelf(["312327", "4e3837", "8a4842", "76372c"], 0.18)
for i in range(7):
    gem(radial(i * 2.4) * 0.36 + up * 0.044, 0.055, 0.113, "ff7927", 5)
bake("Scoria")

shelf(["24222b", "403a48", "585965", "776473"], 0.23, fungus=True)
for i in range(4):
    gem(radial(i * 2.4) * 0.28 + up * 0.093, 0.049, u(0.13, 0.27), "6895b6", 5)
bake("Pyrite")

shelf(["554339", "785d47", "aa886e", "bba388"], 0.1)
grass(["423527", "8b713d", "b59b5d", "ddc091"], 0.33)
bake("Straw")

shelf(["4a545d", "7d8799", "b9c8e1", "bfcfe6"], 0.16)
for i in range(3):
    rosette(
        radial(i * 2.4) * 0.22,
        7,
        0.28,
        0.038,
        0.37,
        ["263840", "437679", "a5cbd0", "cadce5"],
    )
understory("Rime")

# The floodplain is submerged beyond the path. Root plates project from
# alluvial islets. Their skirts reach below the water even at minimum scale.
bank = [radial(tau * j / 13) * u(0.78, 1.14) for j in range(13)]
for j, a in enumerate(bank):
    b = bank[j - 1]
    edge = a * 1.22 - up * 0.039
    other = b * 1.22 - up * 0.039
    face(
        pick(["635044", "514138", "493830"]),
        edge,
        other,
        b * 1.44 - up * 0.96,
        a * 1.44 - up * 0.96,
    )
    face(pick(["43562e", "475626", "614e35"]), edge, other, up * 0.109)
    if j % 2:
        rosette(a * 0.85, 7, 0.23, 0.047, 0.32, green)
    else:
        gem(a * 1.19 - up * 0.046, 0.214, 0.17, pick(["5d5245", "474238"]), 5)
understory("Hummock")
export("verge")

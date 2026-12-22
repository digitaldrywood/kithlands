"""Courts, trades, portals and growing landscapes for the oldest three guilds.
Built last by region_origins.py. One merged mesh per repeated feature. Stone,
bark and sea glass use the normal world material and its weather response.
"""

from math import cos, pi, sin, tau
from random import Random

from origin_masons import arched, bloom, lantern, vine
from region import (
    V,
    bake,
    bark,
    blade,
    box,
    brass,
    face,
    gem,
    oak,
    oval,
    pick,
    radial,
    shaft,
    slate,
    steel,
    u,
    up,
    warm,
)

chalk = "dec4a3"
gold = "d99749"
patina = "357771"
teal = "1e525b"
pearl = "86eee9"
rose = ["dc8668", "c16673", "e4aa81"]
pitch = "39232a"
coal = "292639"
flame = "ffb734"
lichen = ["4a6631", "628235", "719c51", "374b2b"]
forest = "243824"
sap = "bde66b"
sides = [-1, 1]


def tube(points, r, color, tip=None, n=6):
    if tip is None:
        tip = r

    def radius(k):
        return r + (tip - r) * k / (len(points) - 1)

    for i in range(1, len(points)):
        shaft(points[i - 1], points[i], radius(i - 1), color, n, radius(i))


def torus_y(p, r, w, c, n=16):
    tube([V(p) + radial(j * tau / n) * r for j in range(n + 1)], w, c, n=5)


def bryozoan(p, k):
    # Fans grow from a common calcareous stalk.
    for side in sides:
        lower = p
        for i in range(4):
            upper = lower + V((u(0.09, 0.22) * side, 0.34, u(-0.07, 0.07))) * k
            fork = upper + V((side * 0.216, 0.127, 0.015)) * k
            tube([lower, upper], (0.073 - i * 0.01) * k, pick(rose), 0.047 * k, 5)
            tube(
                [upper, fork, fork + up * u(0.128, 0.292) * k],
                0.047 * k,
                pick(rose),
                0.018 * k,
                5,
            )
            lower = upper


def shell(p, r, depth):
    # Fluted scallop with layered nacre and a curled lip.
    prev = []
    for j in range(17):
        a = 0.294 + (pi - 0.588) * j / 16
        rib = V((cos(a), sin(a), 0))
        points = [
            p
            + rib * r * t
            + V((0, 0, depth * (sin(t * pi) * 0.47 - t * 0.31 + 0.065 * (j % 2))))
            for t in [0.114, 0.51, 0.847, 1]
        ]
        if prev:
            for i in range(1, 4):
                face(
                    [chalk, "d99d87", "a75a66", "efc5a1"][i if j % 2 else 0],
                    prev[i - 1],
                    points[i - 1],
                    points[i],
                    prev[i],
                )
            shaft(prev[-1], points[-1], 0.035 * r, brass, 5)
        if j % 2 == 0:
            tube(points, 0.033 * r, "f2dcc8", 0.017 * r, 5)
        prev = points
    oval(p, 0.114 * r, 0.11 * r, 0.134 * r, pearl)


def conch_portal():
    for side in sides:
        x = side * 2.845
        # Tall salt-glazed bay windows. Each has its own fan vault.
        box((x, 1.444, 4.037), (2.333, 2.833, 0.194), teal)
        for i in [-1, 0, 1]:
            px = x + 0.68 * i
            arched(
                (px, 0.649, 4.157),
                0.298,
                1.17 if i else 1.48,
                "6ddbdf" if i else "9bf3f5",
                chalk,
            )
            shaft((px, 0.694, 4.219), (px, 1.853, 4.219), 0.026, brass, 6)
            gem((px, 1.539, 4.246), 0.103, 0.209, patina)
        shell(V((x, 2.623, 4.417)), 1.154, 0.51)
        box((x, 0.503, 4.176), (2.625, 0.205, 0.472), chalk)
        for dx in [-1, 1]:
            q = V((x + 1.227 * dx, 0, 4.083))
            shaft(q, q + up * 3.174, 0.205, patina, 8, 0.121)
            for y in [0.128, 0.554, 2.631, 3.128]:
                shaft(q + up * y, q + up * (y + 0.116), 0.229, brass, 10)
        bryozoan(V((side * 3.918, 0.14, 4.385)), 1.24)
        # Wide shoulders support the crown over the shop and the council.
        tube(
            [
                (side * 1.43, 2.312, 4.374),
                (side * 1.034, 2.836, 4.502),
                (0, 3.181, 4.661),
            ],
            0.125,
            chalk,
            0.087,
        )
        for j in range(4):
            y = 3.102 - j * 0.144
            p = V((side * (0.263 + j * 0.265), y, 4.712))
            tube([p, p - up * (0.35 - 0.06 * j)], 0.017, brass)
            gem(p - up * (0.36 - 0.06 * j), 0.073, 0.099, pearl)
    shell(V((0, 3.114, 4.744)), 1.414, 0.758)
    bake("ConchPortal")


def pearl_bed():
    # Nursery cups hung at three levels. The vials are the guild's stock.
    for sign in sides:
        shaft((sign * 0.82, -0.57, 0), (sign * 0.82, 2.174, 0), 0.151, teal, 7, 0.089)
        gem((sign * 0.82, 2.234, 0), 0.134, 0.241, pearl)
    tube([(-0.961, 2.042, 0), (0, 1.817, 0), (0.961, 2.042, 0)], 0.066, chalk)
    for i in range(5):
        x = (i - 2) * 0.327
        h = 0.76 + 0.234 * (i % 3)
        p = V((x, h, 0.015))
        shaft(p, p + up * (1.824 + abs(x) * 0.225 - h), 0.015, brass, 4)
        shaft(p, p + up * 0.218, 0.114, pick(["419788", "3983a3", "525b91"]), 9, 0.066)
        shaft(p + up * 0.192, p + up * 0.271, 0.071, brass, 7)
        gem(p - up * 0.082, 0.091, 0.11, pearl)
    shell(V((0, 0.099, 0.443)), 0.661, 0.532)
    for j in range(5):
        p = V(((j - 2) * 0.408, 0.113, -0.26))
        shaft(p - up * 0.227, p + up * 0.221, 0.167, pick(rose), 7, 0.23)
        gem(p + up * 0.263, 0.134, 0.149, "96efe9")
    bake("PearlBed")


def reef_ledge(center, radius, direction, shell, pool):
    bottom, rim, basin = [], [], []
    for k in range(12):
        a = -tau * k / 12
        edge = radial(a)
        reach = 0.86 + 0.13 * cos(3 * a + direction) + 0.08 * sin(5 * a - direction)
        swell = sin(2 * a + direction)
        lip = center + edge * (radius * reach)
        bottom.append(center.lerp(lip, 0.67) - up * (0.12 + 0.044 * swell))
        rim.append(lip + up * (0.032 + 0.045 * swell))
        basin.append(center.lerp(lip, 0.81) + up * (0.009 + 0.025 * swell))
    for i in range(len(rim)):
        face(
            ("364e55", "364e55", shell, shell), bottom[i - 1], bottom[i], rim[i], rim[i - 1]
        )
        face(shell, rim[i - 1], rim[i], basin[i], basin[i - 1])
        face(pool, basin[i - 1], basin[i], center)
        face("334551", bottom[i], bottom[i - 1], center - up * 0.14)


def sea_fan(root, bearing, growth):
    span = radial(bearing)
    normal = span.cross(up)

    def branch(path, widths, colors, fine=False):
        rings = []
        for j, point in enumerate(path):
            tangent = path[min(j + 1, len(path) - 1)] - path[max(0, j - 1)]
            across = normal.cross(tangent).normalized()
            front = tangent.normalized().cross(across)
            axes = (front, -across, -front, across)
            if fine:
                axes = (front, -0.5 * front - 0.866 * across, -0.5 * front + 0.866 * across)
            ring = [point + axis * widths[j] for axis in axes]
            for vertex in ring:
                growth[tuple(vertex)] = (1.0, max(0.0, min(1.0, (point.y - root.y) / 1.46)))
            rings.append(ring)
        for j, (a, b) in enumerate(zip(rings, rings[1:])):
            gradient = (colors[j], colors[j], colors[j + 1], colors[j + 1])
            for k in range(len(a)):
                face(gradient, a[k - 1], a[k], b[k], b[k - 1])
        if not fine or len(path) == 3:
            face(colors[-1], *rings[-1])

    def filament(a, b, width, color, end_color):
        edge = normal.cross(b - a).normalized() * width
        points = (a - edge, a + edge, b + edge * 0.64, b - edge * 0.64)
        for vertex in points:
            growth[tuple(vertex)] = (1.0, max(0.0, min(1.0, (vertex.y - root.y) / 1.46)))
        face((color, color, end_color, end_color), *points)

    crown = root + up * 0.23 + normal * 0.055
    branch([root - up * 0.06, crown], [0.104, 0.056], ["81415b", "bc5966"])
    for side in sides:
        out = span * side
        previous = None
        for i in range(4):
            spread = u(0.09, 0.22)
            curl = u(-0.07, 0.07)
            bark_color = pick(rose)
            length = u(0.128, 0.292)
            tip_color = pick(rose)
            angle = 0.108 + 0.281 * i + (spread - 0.15) * 0.85
            reach = (out * sin(angle) + up * cos(angle)) * (0.875 + spread)
            bend = out * (0.054 + i * 0.027) - up * 0.078
            elbow = crown + reach * 0.37 + bend + normal * curl
            wrist = crown + reach * 0.73 + bend * 0.72 + normal * (curl + 0.062)
            tip = crown + reach + up * length + normal * (curl * 2 + 0.035)
            knuckle = wrist.lerp(tip, 0.63) + out * curl
            branch(
                [crown, elbow, wrist, knuckle, tip],
                [0.053, 0.041, 0.033, 0.021, 0.027],
                ["bc5966", bark_color, tip_color, "ef9b8a", "fad4ab"],
            )
            for joint, direction, height in [(elbow, 1, 0.43), (wrist, -1, 0.25)]:
                split = joint + out * (direction * 0.099) + reach * 0.125 - normal * 0.041
                end = split + up * (height * 0.52 + length * 0.35) + out * (0.04 + curl)
                branch([joint, split, end], [0.026, 0.015, 0.022], [tip_color, "ef957b", "fbc19b"], True)
            rib = [elbow, elbow.lerp(wrist, 0.54), wrist, wrist.lerp(knuckle, 0.58), knuckle]
            if previous:
                stem = previous[0]
                for j in range(4):
                    inner, outer = previous[j], rib[j]
                    joint = inner.lerp(outer, 0.48 + 0.12 * sin(i + j * 2.4))
                    joint += normal * (0.021 * cos(j * 1.7 + i)) + up * 0.04
                    tint = "ef957b" if j >= 2 else tip_color
                    filament(stem, joint, 0.018, bark_color, tint)
                    filament(joint, inner.lerp(previous[j + 1], 0.92), 0.013, tint, tip_color)
                    filament(joint, outer.lerp(rib[j + 1], 0.71), 0.014, tint, "fbc19b")
                    stem = joint
            previous = rib


def cup_polyp(root, tip, pigment, phase):
    axis = (tip - root).normalized()
    side = axis.orthogonal().normalized()
    across = axis.cross(side)
    base, lip, throat = [], [], []
    for i in range(6):
        angle = tau * i / 6 + phase
        edge = side * cos(angle) + across * sin(angle)
        fold = 1 if i % 2 else -1
        base.append(root + edge * 0.062)
        lip.append(tip + edge * (0.118 + fold * 0.014) + axis * (fold * 0.038))
        throat.append(tip + edge * 0.063 - axis * (0.035 - fold * 0.009))
    face(pigment, *reversed(base))
    for i in range(6):
        face((pigment, pigment, "7897cc", "7897cc"), base[i - 1], base[i], lip[i], lip[i - 1])
        face((pearl, pearl, "39b4bd", "39b4bd"), lip[i - 1], lip[i], throat[i], throat[i - 1])
        face(("275f86", "275f86", "131a45"), throat[i - 1], throat[i], tip - axis * 0.12)


def shelf():
    # Layered limestone mesas with bowl coral and long soft polyps.
    growth = {}
    for i in range(5):
        q = radial(i * 2.4) * u(0.13, 0.892) - up * 0.662
        h = u(0.719, 2.347)
        r = u(0.326, 0.716)
        shaft(q, q + up * (h - 0.05), r, pick(["35575d", "355355", "324858"]), 7, r * 0.762)
        for j in range(3):
            p = q + up * (h - j * 0.267) + radial(i * 2.4) * (0.09 + j * 0.166)
            reef_ledge(
                p,
                r,
                i * 2.4 + j * 0.62,
                pick(["998175", "e09986", "8db4a0"]),
                pick(["417a78", "376369"]),
            )
        if i % 2:
            sea_fan(q + up * h, (i - 2) * 0.51, growth)
        else:
            for k in range(6):
                p = q + up * h + radial(k * 2.39) * 0.165
                t = p + up * u(0.22, 0.6) + radial(k * 2.39) * 0.12
                cup_polyp(p, t, pick(["50629e", "785d9d"]), k * 2.39)

    def fan_uv(_tint, points):
        return [growth.get(tuple(point), (0.0, 0.0)) for point in points]

    bake("Atoll", face_uv=fan_uv)


def furnace():
    for s in sides:
        x = s * 2.833
        box((x, 1.38, 4.019), (2.546, 2.76, 0.222), coal)
        for i in range(5):
            top = 1.765 if i in (0, 4) else 2.224
            v = x + (i - 2) * 0.359
            box(
                (v, top * 0.5 + 0.376, 4.183),
                (0.174, top, 0.083),
                pick(["fe8030", "ffbb4c", "ed641d"]),
            )
            for y in [0.561, 1.156, 1.874]:
                box((v, y, 4.269), (0.325, 0.117, 0.196), steel)
        for a in [-1, 1]:
            q = V((x + a * 1.119, 0, 4.211))
            shaft(q - up * 0.58, q + up * 3.117, 0.275, "39313a", 8, 0.2)
            for y in [0.21, 0.414, 1.772, 2.521, 2.849]:
                shaft(q + up * y, q + up * (y + 0.143), 0.289, brass, 8)
        p = V((x, 2.836, 4.076))
        tube(
            [
                p,
                p + up * 0.464,
                p + up * 0.815 + V((0, 0, -1.134)),
                p + up * 2.79 + V((0, 0, -1.134)),
            ],
            0.427,
            coal,
            0.342,
            9,
        )
        for y in [1.302, 2.24, 2.567]:
            q = p + up * y + V((0, 0, -1.134))
            shaft(q, q + up * 0.183, 0.442, brass, 9)
        for i in range(5):
            v = p + up * 2.749 + V((0, 0, -1.134)) + radial(i * 2.4) * 0.161
            gem(v, 0.124, u(0.153, 0.45), flame)
        tube(
            [
                (s * 1.38, 0.28, 4.524),
                (s * 1.38, 2.218, 4.524),
                (s * 0.83, 3.101, 4.674),
                (0, 3.51, 4.674),
            ],
            0.157,
            steel,
        )
        tube(
            [
                (s * 1.41, 0.323, 4.692),
                (s * 1.41, 2.208, 4.692),
                (s * 0.932, 3.132, 4.848),
                (0, 3.625, 4.848),
            ],
            0.046,
            brass,
        )
    for j in range(3):
        gem(
            (0, 3.471, 4.77 + j * 0.122),
            0.561 - j * 0.174,
            0.842 - j * 0.261,
            [coal, brass, flame][j],
        )
    bake("BlastPortal")


def tapping():
    for side in sides:
        x = side * 0.85
        shaft((x, -0.28, 0), (x, 2.19, 0), 0.19, steel, 8, 0.137)
        for y in [0.21, 1.584, 2.03]:
            shaft((x, y, 0), (x, y + 0.151, 0), 0.203, brass, 8)
        tube(
            [(x, 2.097, 0), (side * 0.496, 2.097, 0), (side * 0.183, 1.622, 0)],
            0.145,
            steel,
        )
        shaft(
            (side * 0.181, 1.619, 0),
            (side * 0.082, 0.817, 0.057),
            0.078,
            "ffb441",
            6,
            0.039,
        )
        box((x, 0.269, 0.416), (0.438, 0.332, 0.684), pitch)
        for k in range(3):
            q = (x, 0.473, 0.219 + 0.164 * k)
            shaft(q, V(q) + up * 0.166, 0.064, brass, 6, 0.081)
    shaft((0, -0.34, 0), (0, 0.279, 0), 0.675, steel, 9)
    shaft((0, 0.279, 0), (0, 0.867, 0), 0.357, "804a38", 12, 0.586)
    shaft((0, 0.867, 0), (0, 0.88, 0), 0.542, "ffac34", 12)
    for j in range(9):
        gem(
            radial(j * 2.4) * 0.341 + up * 0.916,
            0.087,
            u(0.06, 0.239),
            pick(["ffb036", "fc8423"]),
        )
    torus_y((0, 0.847, 0), 0.562, 0.057, brass, 12)
    bake("SapTap")


def lava_seam(rings, i, radius, stone, heat, seed):
    rng = Random(seed * 17 + i + 971)
    a, b = i - 1, i
    base, low, high, collar, _ = rings
    forks = (0, 3) if seed % 2 else (1, 5)
    count = 4 if i in forks else 3
    drift = rng.uniform(-0.31, 0.09)
    path = [(low[a], high[a], "ff341b")]
    for step in range(1, count):
        t = (step + rng.uniform(-0.27, 0.27)) / count
        shear = rng.uniform(-0.19, 0.19)
        shift = sin(pi * t) * drift + shear
        point = low[a].lerp(low[b], t) + up * (radius * shift)
        vent = step == count // 2
        width = radius * (rng.uniform(0.044, 0.084) if vent else rng.uniform(0.008, 0.026))
        tint = heat if vent else rng.choice(("ff3715", "ff5927", "ff7729"))
        point.y = min(point.y, collar[a].lerp(collar[b], t).y - width - radius * 0.04)
        path.append((point, point + up * width, tint))
    path.append((low[b], high[b], "ff2916"))
    boundary = []
    for j, ((p, q, start), (s, t, end)) in enumerate(zip(path, path[1:])):
        boundary.append(p)
        if i in forks and j == count // 2:
            along = low[b] - low[a]
            along.y = 0
            width = min(0.046, (s - p).length / along.length * 0.32)
            mouth = p.lerp(s, width * along.length / (s - p).length)
            neighbor = s if s.y > path[j - 1][0].y else path[j - 1][0]
            kink = (neighbor - p) * rng.uniform(0.33, 0.54)
            kink.y = 0
            bend = p + kink - up * radius * rng.uniform(0.29, 0.47)
            lip = bend + along * width * 0.42
            tip = bend - kink * 0.82 - up * radius * rng.uniform(0.34, 0.68)
            boundary.extend((bend, tip, lip, mouth))
            face((start, "ff8831", "ff8831", start), p, bend, lip, mouth)
            face(("ff8831", "ff2414", "ff8831"), bend, tip, lip)
            face(start, p, mouth, q)
            p = mouth
        if j == (i + seed) % 2 * (count - 1):
            face(("532122", "913327", "361920", "3c1b23"), p, s, t, q)
        else:
            face((start, end, end, start), p, s, t, q)
    crust = ("160f19", "251721", "44252a")
    edges = tuple(rng.choice(crust) for _ in path)
    foot = (stone, stone) + tuple(rng.choice(crust) for _ in range(len(boundary) + 1))
    face(foot, base[a], base[b], low[b], *reversed(boundary))
    face(edges + ("3a3039", "3a3039"), *(pair[1] for pair in path), collar[b], collar[a])


def broken_crown(collar, cap, lip, radius, seed):
    wear = Random(seed + 1627)
    fault = wear.randrange(6)
    chips = {fault, (fault + wear.choice((2, 3, 4))) % 6}
    center = lip.lerp(cap[fault], wear.uniform(0.12, 0.28)) - up * radius * wear.uniform(0.03, 0.13)
    for i in range(6):
        a, b = cap[i - 1], cap[i]
        low, high = collar[i - 1], collar[i]
        rim = wear.choice(("795d50", "584249", "635158"))
        if i in chips:
            t = wear.uniform(0.29, 0.71)
            notch = a.lerp(b, t).lerp(center, wear.uniform(0.27, 0.53))
            notch.y -= radius * wear.uniform(0.17, 0.36)
            face(("40353f", "51414a", "291f2b"), low, high, notch)
            face((rim, "392c38", "635359"), low, notch, a)
            face((rim, "705854", "392c38"), high, b, notch)
            face(("65575a", "40343a", "514449"), a, notch, center)
            face(("40343a", "675456", "514449"), notch, b, center)
        else:
            face(("40333b", "493840", rim, rim), low, high, b, a)
            face(("65575a", "675456", "514449"), a, b, center)


def basalt_column(base, top, foot, radius, stone, heat, seed):
    fracture = Random(seed).uniform
    strike = fracture(0, tau)
    slope = radial(strike) * fracture(0.18, 0.49)
    lip = top + radial(strike + 1.3) * (radius * 0.17)
    rings = [[] for _ in range(5)]
    for i in range(6):
        edge = radial(strike - i * tau / 6 + fracture(-0.09, 0.09))
        edge *= fracture(0.85, 1.06)
        crest = lip + (edge + up * edge.dot(slope)) * radius
        split = crest - up * radius * fracture(0.58, 1.17)
        chip = fracture(0.11, 0.42)
        root = base + edge * foot
        if heat == warm:
            root.x, root.z = split.x, split.z
        rings[0].append(root)
        rings[1].append(split)
        width = fracture(0.006, 0.019) if heat == warm else fracture(0.04, 0.19)
        rings[2].append(split + up * radius * width)
        rings[3].append(crest - up * radius * chip)
        rings[4].append(crest.lerp(lip, chip))
    if heat == "a34029":
        wear = Random(1807 + seed)
        shoulder = wear.randrange(6)
        for i in range(6):
            flake = (i - shoulder) % 6 in (0, 1)
            erosion = wear.uniform(0.21, 0.36) if flake else wear.uniform(0.01, 0.08)
            rings[3][i] = rings[3][i].lerp(rings[4][i], erosion)
            rings[3][i].y -= radius * erosion
            rings[1][i] = rings[1][i].lerp(rings[0][i], wear.uniform(0.04, 0.22))
    face(stone, *reversed(rings[0]))
    if heat == "b34e2a":
        face("56474a", *rings[-1])
    else:
        broken_crown(rings[3], rings[4], lip, radius, seed)
    for i in range(6):
        seam = heat if i in (0, 1, 3, 5) else "552c2b"
        rim = "70524a" if i % 3 == 0 else "483842"
        if heat == "a34029":
            root, split, _, collar, _ = rings
            face(stone, root[i - 1], root[i], split[i], split[i - 1])
            face("3a3039", split[i - 1], split[i], collar[i], collar[i - 1])
            continue
        if heat == warm and seam == heat:
            lava_seam(rings, i, radius, stone, heat, seed)
            continue
        bands = (stone, seam, "3a3039") if heat == warm else (stone, seam, "3a3039", rim)
        for j, tint in enumerate(bands):
            lo, hi = rings[j], rings[j + 1]
            face(tint, lo[i - 1], lo[i], hi[i], hi[i - 1])


def caldera():
    for i in range(7):
        r = radial(i * tau / 7)
        q = r * 0.692 - up * 0.947
        h = u(1.24, 2.23)
        p = q + up * h
        basalt_column(q, p + up * 0.296, 0.582, 0.369, pick(slate), "b34e2a", 30 + i)
        for k in range(2):
            x = q + r * 0.482 + up * (0.917 + 0.214 * k)
            gem(x, 0.064, 0.193, "fe923a")
    lobes = [(u(0.549, 1.017), pick(["ee5221", "ffab36"])) for _ in range(6)]
    rings = [[], [], [], []]
    for i in range(24):
        sector, part = divmod(i, 4)
        angle = tau * i / 24
        height, _ = lobes[sector]
        height += (lobes[(sector + 1) % 6][0] - height) * part / 4
        rings[0].append(radial(angle + 0.18) * 0.16 + up * (0.416 + height))
        rings[1].append(radial(angle + 0.08) * 0.33 + up * (0.27 + height * 0.64))
        rings[2].append(radial(angle) * 0.488 + up * (0.048 + height * 0.22))
        rings[3].append(radial(angle) * 0.488 - up * 0.68)
    for i in range(24):
        tint = lobes[i // 4][1]
        face(tint, up * 1.18, rings[0][i], rings[0][i - 1])
        for inner, outer in zip(rings, rings[1:]):
            face(tint, inner[i], outer[i], outer[i - 1])
            face(tint, inner[i], outer[i - 1], inner[i - 1])
        face(tint, -up * 0.68, rings[-1][i - 1], rings[-1][i])
    bake("Caldera")


def root_door():
    for sign in sides:
        x = 2.87 * sign
        box((x, 1.388, 4.058), (2.546, 2.776, 0.201), forest)
        for j in [-1, 0, 1]:
            px = x + j * 0.562
            arched(
                (px, 0.771, 4.193), 0.243, 1.131 if j else 1.472, "dfb575", pick(oak)
            )
        for j in range(6):
            w = j * 0.87
            start = V((sign * (3.459 + 0.51 * cos(w)), 0, 4.48 + 0.234 * sin(w)))
            points = [start]
            for i in range(1, 9):
                t = i / 8
                a = pi * t * 0.5
                points.append(
                    V(
                        (
                            sign * (3.522 * cos(a) + 0.315 * sin(a * 4 + w)),
                            sin(a) * 4.072,
                            4.394 + 0.31 * cos(w + a * 5),
                        )
                    )
                )
            tube(points, 0.281, pick(bark), 0.082, 7)
            tube(
                [
                    start + up * 0.314,
                    start + radial(w) * 0.527,
                    start + radial(w) * 1.11 - up * 0.227,
                ],
                0.184,
                pick(oak),
                0.054,
            )
        for j in range(6):
            p = V((sign * (0.26 + j * 0.594), 4.11 - j * 0.23, 4.723))
            vine(p, u(0.584, 1.157), None, sign * 0.187, lichen)
            d = radial(j * 1.55)
            blade(p, d * 0.754 + up * 0.377, up.cross(d) * 0.282, pick(lichen))
        for h in [0.217, 0.457, 0.612]:
            tube(
                [(x - 1.393, h, 4.374), (x, h + 0.117, 4.476), (x + 1.347, h, 4.37)],
                0.087,
                pick(oak),
            )
        lantern(V((sign * 1.884, 2.622, 4.655)), sap)
    bloom(V((0, 3.914, 4.899)), 0.676, "efaa68")
    bake("RootPortal")


def elder():
    for j in range(7):
        v = radial(j * tau / 7)
        stem = [
            v * 1.421 - up * 0.67,
            v * 0.439 + up * 0.491,
            v * 0.285 + up * 1.472,
            v * 0.47 + up * 2.974,
            v * 0.985 + up * 3.915,
            v * 1.829 + up * 4.683,
        ]
        tube(stem, 0.414, pick(bark), 0.119, 8)
        root = stem[1] + v * 0.54
        tube(
            [root, root + v * 0.626 - up * 0.376, root + v * 1.46 - up * 0.811],
            0.221,
            pick(oak),
            0.041,
        )
        for i in range(9):
            p = stem[-1] + V((u(-0.583, 0.542), u(-0.323, 0.521), u(-0.599, 0.722)))
            d = radial(i * 2.407)
            blade(p, d * 1.148 + up * 0.327, d.cross(up) * 0.51, pick(lichen))
            blade(p, d * 0.741 - up * 0.53, d.cross(up) * 0.484, pick(lichen))
        if j % 2:
            vine(stem[-1], 2.2, None, 0.32, lichen)
        p = stem[-2]
        tube([p, p - up * 1.147], 0.032, pick(oak))
        gem(p - up * 1.27, 0.142, 0.264, sap)
    bake("Elder")


def spring():
    shaft((0, -0.59, 0), (0, 0.811, 0), 0.819, pitch, 12, 0.612)
    shaft((0, 0.81, 0), (0, 0.832, 0), 0.596, "479c85", 12)
    for j in range(10):
        v = radial(j * tau / 10)
        tube(
            [v * 0.822 - up * 0.223, v * 0.689 + up * 0.372, v * 0.719 + up * 0.811],
            0.117,
            pick(oak),
            0.068,
        )
        p = v * 0.68 + up * 0.727
        blade(p, v * 0.369 + up * 0.527, v.cross(up) * 0.19, pick(lichen))
        if j % 3 == 0:
            bloom(p + v * 0.23 + up * 0.314, 0.16, "eaab5e")
    for side in sides:
        points = [
            (side * 0.758, 0.19, 0),
            (side * 0.812, 1.433, 0),
            (side * 0.616, 1.87, 0),
            (0, 2.138, 0),
        ]
        tube(points, 0.153, pick(oak), 0.083)
    vine((-0.594, 1.888, 0.111), 0.643, None, 0.14, lichen)
    lantern((0, 1.827, 0.081), sap)
    bake("HeartSpring")


def crossings():
    # Each causeway covers three metres. Keep its outside rail beyond the
    # navigable width, and the deck below character shadows.
    for j in range(10):
        z = j * 0.3 - 1.35
        box((0, -0.065, z), (5.24, 0.164, 0.287), pick(oak))
        for side in sides:
            gem((side * 2.222, 0.017, z), 0.038, 0.02, brass, 5)
    for side in sides:
        x = side * 2.575
        for i in range(3):
            points = []
            for j in range(11):
                a = j * tau / 10 + i * tau / 3
                points.append(
                    V(
                        (
                            x + cos(a) * 0.092,
                            0.847 + 0.094 * sin(a) - 0.211 * sin(pi * j / 10),
                            -1.5 + j * 0.30,
                        )
                    )
                )
            tube(points, 0.083, pick(bark))
        for z in [-1.34, 0.034]:
            q = V((x, -0.695, z))
            shaft(q, q + up * 1.68, 0.185, pick(bark), 7, 0.126)
            for i in sides:
                tube(
                    [
                        q + up * 0.62,
                        q + up * 0.974 + V((0, 0, i * 0.125)),
                        q + up * 1.333 + V((0, 0, i * 0.57)),
                    ],
                    0.091,
                    pick(bark),
                    0.043,
                )
            for i in range(13):
                blade(
                    q + up * 1.387,
                    radial(i * 2.4) * u(0.195, 0.353) + up * u(0.187, 0.579),
                    radial(i * 2.4 + pi / 2) * 0.096,
                    pick(lichen),
                )
            gem(q + up * 1.673, 0.125, 0.189, sap)
    bake("RootSpan")

    for j in range(3):
        z = j - 1.0
        # Running bond of dressed basalt. Keep five stone picks per course
        # so the shared seeded stream for subsequent settlements is stable.
        joints = (
            (-2.5, -1.74, -0.73, 0.56, 1.41, 2.5),
            (-2.5, -1.23, -0.24, 0.97, 1.86, 2.5),
            (-2.5, -1.47, -0.49, 0.21, 1.52, 2.5),
        )[j]
        for a, b in zip(joints, joints[1:]):
            x = (a + b) / 2
            stone = pick(slate)
            # Slightly chipped shoulders meet a darker, solid mortar bed.
            box((x, -0.077, z), (b - a - 0.006, 0.145, 0.994), coal)
            rim = [
                V((x + i * ((b - a) / 2 - 0.011), -0.0045, z + k * 0.489))
                for i, k in [(-1, -1), (-1, 1), (1, 1), (1, -1)]
            ]
            crown = [
                v.lerp(V((x, v.y, z)), 0.054 + 0.017 * sin(t + 6 * x + j))
                + up * 0.017
                for t, v in enumerate(rim)
            ]
            face(stone, *crown)
            for t in range(4):
                face(stone, rim[t - 1], rim[t], crown[t], crown[t - 1])
        for side in sides:
            box((side * 2.5, -0.042, z), (0.188, 0.151, 0.978), steel)
            box((side * 2.689, -0.056, z), (0.194, 0.096, 1.0), "291c20")
            box((side * 2.77, -0.05, z), (0.076, 0.16, 0.998), "603d31")
            for tie in sides:
                box(
                    (side * 2.676, 0.042, z + tie * 0.27),
                    (0.247, 0.026, 0.061),
                    "855239",
                    -side * tie * 0.44,
                )
            seam = 2.657 + 0.017 * sin(j * 3.1 + side)
            for k, (lo, hi) in enumerate([(-0.47, -0.33), (-0.17, 0.18), (0.33, 0.47)]):
                glow = flame if k == 1 else "d34a1f"
                edge = [
                    V((side * x, -0.006, z + dz))
                    for x, dz in [
                        (seam - 0.013, lo),
                        (seam - 0.021, hi - 0.031),
                        (seam + 0.009, hi),
                        (seam + 0.026, lo + 0.047),
                    ]
                ]
                face(("762819", glow, glow, "762819"), *edge[::side])
    for side in sides:
        x = side * 2.834
        for y in [0.32, 0.663]:
            shaft((x, y, -1.5), (x, y, 1.5), 0.101, "7b4936", 9)
            for z in [-0.88, 0.88]:
                shaft((x, y, z - 0.067), (x, y, z + 0.067), 0.158, brass, 9)
        for z in [-1.157, 0.738]:
            shaft((x, -0.589, z), (x, 0.884, z), 0.224, coal, 8, 0.163)
            shaft((x, 0.804, z), (x, 0.841, z), 0.185, flame, 8)
            gem((x, 0.899, z), 0.166, 0.12, steel)
    bake("KilnSpan")

    for side in sides:
        x = side * 2.562
        for i in range(8):
            z = i * 0.375 - 1.3125
            box((x, -0.039, z), (0.484, 0.113, 0.351), pick([chalk, patina, "c4a389"]))
            for j in range(3):
                gem(
                    (side * (1.93 - 0.42 * j + 0.103 * sin(i * pi / 4)), 0.006, z),
                    0.114 - 0.024 * j,
                    0.011,
                    pick([patina, teal, brass]),
                    6,
                )
        shaft((x, -0.23, 0), (x, 0.41, 0), 0.351, teal, 9, 0.231)
        shaft((x, 0.41, 0), (x, 0.61, 0), 0.237, chalk, 9, 0.316)
        for y in [0.12, 0.61]:
            torus_y((x, y, 0), 0.321, 0.037, brass, 10)
        oval((x, 0.789, 0), 0.224, 0.297, 0.224, pearl)
        for i in range(6):
            d = radial(i * pi / 3)
            q = V((x, 0.51, 0))
            tube(
                [q + d * 0.264, q + d * 0.314 + up * 0.265, q + d * 0.094 + up * 0.591],
                0.036,
                brass,
                0.023,
                5,
            )
        for j in sides:
            tube(
                [V((x, 0.581, 0)), V((x, 0.302, 0.754 * j)), V((x, 0.218, 1.5 * j))],
                0.046,
                chalk,
            )
    bake("NacreSpan")


def build():
    conch_portal()
    pearl_bed()
    shelf()
    furnace()
    tapping()
    caldera()
    root_door()
    elder()
    spring()
    crossings()

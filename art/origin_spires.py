"""Workshop, roost, reef, ice, willow and cloister building collections."""

from math import cos, pi, sin, tau

from origin_masons import (
    aqua,
    arched,
    band,
    board,
    bronze,
    front,
    gable,
    gold,
    ice,
    lantern,
    masonry_strip,
    medallion,
    night,
    oxide,
    pine,
    right,
    scaffolding,
    smooth,
    tiles,
    verdigris,
    vine,
)
from region import (
    V,
    bark,
    blade,
    box,
    brass,
    face,
    gem,
    oak,
    pick,
    radial,
    shaft,
    slate,
    steel,
    u,
    up,
    warm,
)


def cog(p, r, n=14, normal=front):
    p = V(p)
    x = up.cross(normal)
    band(p, r, r * 0.26, bronze, n * 2, normal)
    band(p + normal * 0.01, r * 0.981, 0.028, gold, n * 2, normal)
    shaft(p - normal * 0.141, p + normal * 0.182, r * 0.272, steel, 10)
    shaft(p + normal * 0.16, p + normal * 0.203, r * 0.172, brass, 8)
    for i in range(n):
        a = i * tau / n
        d = x * cos(a) + up * sin(a)
        e = normal.cross(d) * r * 0.108
        q = p + d * r * 0.977
        face(
            brass,
            q - e,
            q + e,
            q + e * 0.753 + d * r * 0.18,
            q - e * 0.753 + d * r * 0.18,
        )
        if i % 2:
            shaft(p + d * r * 0.166, p + d * r * 0.856, 0.044, bronze, 5)


def foundry():
    stone = ["495365", "59606b", "535a61", "68696b", "434a53"]
    for s in (-1, 1):
        masonry_strip((s * 2.461, 0.33, 0), 3.77, 1.95, 6, stone, right * s)
        for j in range(3):
            p = V((s * 2.532, 1.014, 0.768 * j - 0.772))
            arched(p, 0.214, 0.717, warm, bronze, normal=right * s)
        for j in range(4):
            p = V((s * 1.68, 3.73 + 0.672 * j, -1))
            r = 0.649 - j * 0.076
            shaft(p, p + up * 0.073, r, steel, 10)
            shaft(p + up * 0.072, p + up * 0.106, r * 1.021, brass, 10)
        p = V((s * 1.68, 6.233, -1))
        shaft(p, p + up * 0.017, 0.309, night, 10)
        shaft(p + up * 0.01, p + up * 0.042, 0.232, warm, 10)
        for j in range(6):
            d = radial(j * tau / 6)
            shaft(p + d * 0.331, p + d * 0.32 + up * 0.413, 0.036, steel, 5)
        shaft(p + up * 0.369, p + up * 0.682, 0.592, steel, 10, 0.119)
        box((s * 1.422, 1.833, 2.045), (1.021, 0.118, 0.214), bronze)
        cog((s * 2.18, 2.778, 2.293), 0.399, 12)
        cog((s * 1.678, 2.41, 2.301), 0.172, 8)
        for k in range(2):
            shaft(
                (s * (2.108 + k * 0.201), 0.28, 2.299),
                (s * (2.108 + k * 0.201), 2.398, 2.299),
                0.055,
                bronze,
                6,
            )
        lantern((s * 2.183, 1.788, 2.456), aqua)
        for k in range(5):
            box((s * 1.29, 3.317, 1.83 - k * 0.878), (2.402, 0.18, 0.746), pick(slate))
    arched((0, 0.08, 2.119), 0.649, 1.424, night, bronze, True)
    box((0, 3.42, 0.18), (2.11, 0.684, 2.454), steel)
    for s in (-1, 1):
        for j in range(8):
            x = s * (0.223 + j * 0.098)
            box((x, 3.51, 1.426), (0.052, 0.362, 0.064), warm)
    box((0, 3.898, 0.18), (2.33, 0.242, 2.66), pick(slate))
    cog((0, 3.897, 1.609), 0.461)


def lift():
    # Counterweighted rescue cage. The loaded return cable passes over a
    # trestle, round the drum and down behind the cage.
    box((0, 0.106, 0), (4.897, 0.393, 4.373), steel)
    for j in range(13):
        box(((j - 6) * 0.344, 0.337, 0), (0.336, 0.174, 4.165), pick(oak))
    for s in (-1, 1):
        for z in (-1.428, 1.428):
            p = V((s * 2.123, 0, z))
            q = V((s * 1.213, 5.486, z))
            shaft(p, q, 0.231, pick(bark), 8, 0.166)
            for k in range(5):
                a = p.lerp(q, k / 5)
                shaft(a, a + up * 0.152, 0.263 - k * 0.017, steel, 8)
                shaft(a + up * 0.103, a + up * 0.151, 0.269 - k * 0.017, brass, 8)
            shaft(p + up * 0.73, q - front * z * 2 - up * 0.896, 0.124, pick(oak), 7)
            box((s * 1.997, 0.362, z), (0.666, 0.751, 0.731), pick(slate))
        box((s * 1.293, 5.159, 0), (0.304, 0.296, 3.626), steel)
        shaft((s * 0.73, 3.881, 0.247), (s * 0.73, 5.45, 0.247), 0.055, brass, 6)
        shaft((s * 0.73, 5.45, -0.949), (s * 0.73, 1.57, -1.442), 0.056, steel, 6)
        box((s * 0.73, 1.575, -1.521), (0.785, 1.582, 0.642), pick(slate))
        for i in range(5):
            p = V((s * 0.953, 1.421, (i - 2) * 0.396))
            shaft(p, p + up * 2.2, 0.049, steel, 5)
        lantern((s * 1.71, 2.36, 1.692))
    for z in (-1.43, 1.43):
        box((0, 5.358, z), (3.603, 0.394, 0.551), pick(oak))
        for j in range(2):
            box((0, 5.444 + 0.356 * j, z), (3.966, 0.089, 0.627), steel)
    shaft((0, 5.567, -1.943), (0, 5.567, 1.887), 0.269, bronze, 12)
    cog((0, 5.567, 1.997), 0.927, 18)
    for i in range(9):
        z = (i - 4) * 0.168
        shaft((0, 5.567, z), (0, 5.567, z + 0.138), 0.61, oxide, 14)
    for i in range(7):
        x = (i - 3) * 0.301
        box((x, 1.37, 0), (0.291, 0.154, 1.82), pick(oak))
        shaft((x, 1.398, -0.81), (x, 3.599, -0.81), 0.059, steel, 5)
    for y in (1.53, 3.598):
        box((0, y, 0), (2.146, 0.111, 1.817), pick(oak) if y > 3 else steel)
    for s in (-1, 1):
        box((s * 0.965, 2.148, 0), (0.076, 0.113, 1.771), steel)
        board((s * 0.94, 3.66, 0.31), (s * 0.722, 4.11, 0.31), 0.108, 0.136, brass)
    for i in range(2):
        shaft(
            (0.67 * i - 0.337, 1.457, 0.175),
            (0.67 * i - 0.337, 1.839, 0.175),
            0.279,
            "9c7143",
            9,
            0.323,
        )


def ranger():
    gable(5.034, 4.994, 0.351, 4.752, pine, fill=pick(oak))
    for s in (-1, 1):
        for j in range(8):
            x = s * (2.46 - 0.272 * j)
            y = 0.341 + j * 0.518
            box((x, y, 0), (0.049, 0.077, 5.126), pick(bark), pitch=s * 0.52)
        for j in range(5):
            p = V((s * (2.446 - j * 0.25), 0.43 + j * 0.54, 2.635))
            shaft(p, p + up * 0.32 - right * s * 0.13, 0.099, bronze, 7)
        for i in range(8):
            vine((s * 2.451, 0.642, 0.58 * i - 2.066), u(0.29, 0.62))
        board((0, 2.264, 2.306), (1.216 * s, 1.743, 2.306), 0.121, 0.204, pick(bark))
        lantern((s * 0.995, 1.27, 2.437))
    arched((0, 0.073, 2.307), 0.557, 1.36, night, bronze, True)
    medallion((0, 3.031, 2.331), 0.524, warm)
    # Matched wings of overlapping feather shingles on the high lintel.
    for s in (-1, 1):
        for i in range(6):
            p = V((s * (0.08 + i * 0.179), 2.434 + i * 0.04, 2.496))
            blade(
                p,
                V((s * (0.48 - i * 0.062), 0.18 + i * 0.068, 0.029)),
                V((-s * 0.11, 0.056, 0)),
                pick(["c0894d", "cc9b62", "a97149"]),
            )
    gem((0, 2.423, 2.639), 0.162, 0.25, brass)


def eyrie():
    scaffolding(0, 0, 3.408, 1.491)
    for y in (0.54, 2.824, 3.42):
        for s in (-1, 1):
            box((s * 1.49, y, 0), (0.124, 0.143, 3.489), pick(oak))
            box((0, y, s * 1.49), (3.49, 0.143, 0.124), pick(oak))
    for j in range(13):
        box((0, 3.46, (j - 6) * 0.284), (4.34, 0.16, 0.279), pick(oak))
    for i in range(12):
        box((0, 0.173 + i * 0.286, 2.588 - i * 0.151), (1.17, 0.153, 0.365), pick(oak))
    for s in (-1, 1):
        for x in (0.527, 1.791):
            shaft((s * x, 3.46, 1.66), (s * x, 5.352, 1.66), 0.092, pick(oak), 6)
        shaft((s * 0.499, 0.742, 2.633), (s * 0.499, 3.97, 0.96), 0.057, pick(oak), 6)
        lantern((s * 1.715, 4.35, 1.886))
    shaft(up * 3.58, up * 5.386, 1.692, "634031", 12)
    for j in range(13):
        d = radial(j * tau / 13)
        arched(
            d * 1.698 + up * 3.91,
            0.224,
            0.556,
            warm if j % 2 else night,
            bronze,
            normal=d,
        )
    tiles(up * 5.355, 2.389, 1.618, 6, pine)
    for i in range(29):
        d = radial(i * 2.4)
        p = d * u(0.58, 0.764) + up * u(6.691, 7.052)
        shaft(p - d.cross(up) * 0.396, p + d.cross(up) * 0.396, 0.057, pick(oak), 4)
    for i in range(3):
        p = radial(i * tau / 3) * 0.329 + up * 7.121
        gem(p, 0.216, 0.31, "e2d6bb", 8)


def dispensary_shell():
    def shell_point(i, t):
        s = i / 18 - 1
        fold = sin(i * pi / 4) ** 2
        z = 2.28 + t * (1.06 - 0.44 * s * s + 0.12 * fold)
        y = 2.385 + t * (0.21 - 0.49 * s * s + 0.09 * fold) - 0.12 * t * t
        return V((s * (0.7 + t * 0.71), y, z))

    for i in range(36):
        for j in range(3):
            a, b = (shell_point(k, j / 3) for k in (i, i + 1))
            d, c = (shell_point(k, (j + 1) / 3) for k in (i, i + 1))
            face(("895f77", "c58896", "f4c7ad", "ce8589")[i % 4], a, d, c, b)
            if i % 4 == 0:
                shaft(a, d, 0.022, brass, 5)
            if i == 35:
                shaft(b, c, 0.022, brass, 5)
        shaft(d, c, 0.031, brass, 5)
    for side in (-1, 1):
        p = V((side * 1.27, 2.038, 2.846))
        shaft((side * 1.24, 1.39, 1.91), p, 0.046, bronze, 6)
        shaft(p, shell_point(18 + side * 18, 1), 0.056, brass, 6)
        gem(p - up * 0.096, 0.064, 0.145, aqua, 8)

    center = V((0, 2.843, 3.222))
    for side in (-1, 1):
        foot = shell_point(18 + side * 5, 0.74)
        shaft(foot, center + right * (side * 0.272) - up * 0.127, 0.039, brass, 6)
    shaft(center - front * 0.105, center, 0.367, brass, 32)
    shaft(center, center + front * 0.019, 0.33, "223451", 32)
    for i in range(12):
        t = tau * i / 12
        gem(center + (right * cos(t) + up * sin(t)) * 0.349, 0.023, 0.023, gold)
    base = center + front * 0.057
    for low, high, width, tip, tint in [
        (-0.232, -0.186, 0.101, 0.162, bronze),
        (-0.186, -0.063, 0.162, 0.186, "8053aa"),
        (-0.063, -0.034, 0.186, 0.161, "cc7aba"),
        (-0.034, -0.019, 0.161, 0.148, "f7c4dd"),
        (-0.019, 0.082, 0.148, 0.062, aqua),
        (0.082, 0.158, 0.062, 0.062, aqua),
        (0.158, 0.197, 0.094, 0.094, brass),
        (0.197, 0.248, 0.051, 0.061, "db935f"),
    ]:
        shaft(base + up * low, base + up * high, width, tint, 12, tip)
    gem(base + up * 0.255, 0.057, 0.045, "f3c99f", 8)
    for side in (-1, 1):
        direction = right * (side * 0.77) + front * 0.64
        heel = base - up * 0.204 + direction * 0.147
        belly = base - up * 0.063 + direction * 0.188
        collar = base + up * 0.084 + direction * 0.064
        shaft(heel, belly, 0.012, brass, 5)
        shaft(belly, collar, 0.012, brass, 5)
        gem(belly, 0.021, 0.027, gold, 6)


def reef_door(dispensary):
    arched((0, 0.111, 2.591), 0.632, 1.432, night, brass, True)
    center = V((-0.158, 0.831, 2.658))
    shaft(center, center + front * 0.022, 0.406, bronze, 24, 0.386)
    center += front * 0.022
    band(center + front * 0.004, 0.378, 0.019, gold, 24)
    shaft(center, center + front * 0.009, 0.348, "183d43", 24)
    center += front * 0.017
    if dispensary:
        heel = center - up * 0.201
        for i in range(-4, 5):
            angle = i * 0.193
            direction = up * cos(angle) + right * sin(angle)
            cross = right * cos(angle) - up * sin(angle)
            tip = heel + direction * (0.492 - 0.007 * i * i)
            ridge = tip + direction * 0.016 + front * 0.038
            width = cross * (0.047 - 0.0007 * i * i)
            face("c38364", heel, tip + width, ridge)
            face("f4c997", heel, ridge, tip - width)
        shaft(heel, heel + front * 0.034, 0.079, bronze, 12, 0.072)
        shaft(heel + front * 0.034, heel + front * 0.066, 0.062, "eac495", 12, 0.048)
        shaft(heel + front * 0.066, heel + front * 0.083, 0.048, "fae4c2", 12, 0.016)
    else:
        for i in range(-2, 3):
            base = center - up * 0.264
            tip = center + right * (i * 0.142) + up * (0.307 - i * i * 0.082)
            belly = base.lerp(tip, 0.61) + right * (0.017 * i)
            ridge = belly + front * 0.067
            width = right * 0.056
            for side, tint in [(-1, "409781"), (1, "96d4ac")]:
                lip = belly + width * side
                a, b = (base, tip) if side > 0 else (tip, base)
                face(tint, a, lip, ridge)
                face(tint, ridge, lip, b)
            shaft(base, ridge, 0.009, gold, 4)
            shaft(ridge, tip, 0.009, gold, 4)
    mount = V((0.31, 0.871, 2.696))
    shaft(mount, mount + front * 0.076, 0.056, bronze, 8, 0.039)
    pivot = mount + front * 0.074 - up * 0.087
    ring = [
        pivot + right * (0.077 * cos(i * tau / 14)) + up * (0.088 * sin(i * tau / 14))
        for i in range(14)
    ]
    for i, point in enumerate(ring):
        shaft(ring[i - 1], point, 0.016, gold, 6)


def sponge_cluster(side, dispensary):
    lip = "f1bc9c" if dispensary else "a6e2d6"
    skin = "c56275" if dispensary else "9369b6"
    for i in range(7):
        height = u(0.45, 1.031)
        angle = 0.79 + (i - 3) * 0.057
        ray = radial(angle)
        ray.x *= side
        origin = ray * (2.715 if i % 2 else 2.998)
        spread = ray * (0.02 if i % 2 else 0.094) + front * (i - 3) * 0.011
        size = 0.076 + height * 0.052
        rings = [
            (-0.07, 1.04, "482e51"),
            (0.32, 0.76, "743e68"),
            (0.73, 0.92, skin),
            (0.94, 1.09, skin),
            (1.00, 1.04, lip),
            (0.98, 0.81, lip),
            (0.86, 0.67, "61294c"),
            (0.61, 0.48, "261834"),
        ]
        previous, last = [], ""
        for level, radius, color in rings:
            center = origin + up * height * level + spread * level**2
            ring = []
            for j in range(9):
                t = tau * j / 9
                edge = radial(t) * size * radius * (1 + 0.07 * sin(3 * t + angle))
                wave = 0.017 * sin(2 * t + angle) - 0.036 * cos(t - (angle if side > 0 else pi - angle))
                ring.append(center + edge + up * wave * level**3)
            if previous:
                tint = (last, color, color, last)
                for j in range(len(ring)):
                    face(tint, previous[j - 1], ring[j - 1], ring[j], previous[j])
            else:
                face(color, *ring)
            previous, last = ring, color
        face(last, *reversed(previous))


def reef(dispensary=False):
    # The clinic has a slate foundation and a central lantern chamber.
    if dispensary:
        shaft(up * -0.29, up * 2.34, 2.328, "26566c", 16)
        for i in range(16):
            d = radial(i * tau / 16)
            shaft(d * 2.379, d * 2.377 + up * 2.55, 0.144, verdigris, 6)
        tiles(up * 2.451, 2.555, 1.828, 7, ["237175", "275861", "327688", "379d96"])
        shaft(up * 3.68, up * 5.661, 1.022, "327e91", 12)
        for i in range(12):
            d = radial(i * tau / 12)
            arched(d * 1.047 + up * 4.29, 0.145, 0.727, aqua, bronze, normal=d)
        tiles(up * 5.506, 1.249, 1.168, 4, slate)
        gem(up * 6.806, 0.208, 0.488, aqua)
        dispensary_shell()
    else:
        for i in range(14):
            t = i * tau / 14
            d, e = radial(t), radial(t + tau / 14)
            # Curved leaded skylights inset within the dome ribs.
            rings = [
                (2.394, 2.489),
                (2.117, 3.42),
                (1.548, 4.156),
                (0.671, 4.719),
                (0.318, 5.012),
            ]
            for j in range(4):
                r, y = rings[j]
                a, h = rings[j + 1]
                p, q = d * r + up * y, e * r + up * y
                l, m = d * a + up * h, e * a + up * h
                glass = pick(["366385", "457f91", "419888", "489da5", "60b3b8"])
                normal = (l - p).cross(q - p).normalized()
                center = (p + q + l + m) * 0.25 + normal * min(0.082, r * 0.054)
                corners = (p, l, m, q)
                for k, corner in enumerate(corners):
                    face(glass, corners[k - 1], corner, center)
                    width = (center - corner).cross(normal).normalized() * 0.019
                    foot = corner + normal * 0.009
                    ridge = center + normal * 0.017
                    face(verdigris, foot - width, foot + width, ridge + width, ridge - width)
                gem(center + normal * 0.027, 0.048, 0.076, gold, 4)
    for i in range(14):
        d = radial((i + 0.5) * tau / 14)
        if d.z < 0.875:
            arched(
                d * 2.392 + up * 0.758,
                0.342,
                0.912,
                pick([aqua, "54aeb9", "528c9b"]),
                bronze,
                normal=d,
            )
        if i % 2:
            vine(d * 2.437 + up * 2.461, 1.024, colors=["6d8269", "4a7365", "436b77"])
    reef_door(dispensary)
    for side in (-1, 1):
        for i in range(9):
            a = i * pi / 8
            d = right * cos(a) + up * sin(a)
            p = V((side * 1.226, 0.471, 2.009))
            shaft(
                p,
                p + d * 0.633 - front * 0.154,
                0.037,
                pick(["d79e7f", "c7766e", "daa880"]),
                5,
                0.089,
            )
        lantern((side * 0.998, 1.685, 2.39), aqua)
        sponge_cluster(side, dispensary)


def frost(clock=False):
    # The frozen archive keeps its ledger behind blue lancet panels.
    w = 1.535 if clock else 2.327
    h = 5.021 if clock else 3.061
    depth = 1.55 if clock else 1.957
    box((0, h * 0.5 - 0.111, 0), (w * 2, h + 0.222, depth * 2), "506386")
    for side in (-1, 1):
        p = V((side * w, 0, 0))
        masonry_strip(
            p + right * side * 0.011,
            depth * 2,
            h,
            round(h / 0.399),
            4 * ["546388"] + ["6f7c95", "555d78"],
            right * side,
        )
        for j in range(3):
            z = (j - 1) * 0.976
            arched(
                p + right * side * 0.113 + front * z + up * 0.835,
                0.312,
                1.323,
                aqua,
                steel,
                normal=right * side,
            )
        for s in (-1, 1):
            base = V((side * w, -0.234, s * depth))
            shaft(base, base + up * (h + 0.619), 0.314, steel, 8, 0.201)
            for y in (0.361, 0.738, h - 0.194, h):
                shaft(base + up * y, base + up * (y + 0.122), 0.358, pick(ice), 8)
            shaft(
                base + up * (h + 0.51),
                base + up * (h + 1.885),
                0.427,
                "3f536f",
                8,
                0.021,
            )
            gem(base + up * (h + 1.95), 0.092, 0.234, aqua)
    for y in (0.391, 2.658, h):
        box((0, y, 0), (w * 2 + 0.297, 0.223, depth * 2 + 0.242), steel)
        box((0, y + 0.094, 0), (w * 2 + 0.342, 0.066, depth * 2 + 0.286), "a1abc1")
    arched((0, 0.063, depth + 0.125), 0.617, 1.508, night, steel, True)
    for s in (-1, 1):
        if not clock:
            arched((s * 1.356, 0.683, depth + 0.071), 0.411, 1.277, aqua, "33324d")
        lantern((s * w * 0.842, 1.539, depth + 0.392), aqua)
    if clock:
        # One hand hangs from the cracked face. A strip of frozen numerals
        # leads down to the chest below.
        p = V((0, 3.863, depth + 0.195))
        shaft(p - front * 0.242, p, 1.139, night, 32)
        shaft(p, p + front * 0.014, 1.019, "a6bac7", 32)
        band(p + front * 0.023, 1.083, 0.079, gold, 32)
        band(p + front * 0.027, 0.73, 0.042, night, 32)
        for j in range(12):
            t = j * tau / 12
            d = right * cos(t) + up * sin(t)
            board(
                p + d * 0.791 + front * 0.041,
                p + d * 0.965 + front * 0.041,
                0.061,
                0.06,
                steel,
            )
        for a in (1.929, -1.71):
            board(
                p + front * 0.114,
                p + front * 0.114 + right * cos(a) * 0.74 + up * sin(a) * 0.74,
                0.088,
                0.061,
                night,
            )
        gem(p + front * 0.154, 0.096, 0.126, brass)
        tiles(up * h, 2.394, 3.362, 10, ["394772", "455784", "5d6799", "67739a"], 1.341)
    else:
        gable(
            w * 2 + 0.599,
            depth * 2 + 0.627,
            h,
            2.062,
            ["586d96", "697ca4", "3f5276", "53658c"],
            fill="869db4",
        )
        medallion((0, h + 0.764, depth + 0.177), 0.552, aqua, 6)
    for s in (-1, 1):
        for i in range(18):
            x = s * u(0.38, w)
            z = depth + 0.262
            height = h + 2.071 - abs(x) * 0.812 if not clock else h + 0.074
            shaft(
                (x, height, z),
                (x, height - u(0.203, 0.822), z),
                u(0.043, 0.103),
                pick(ice),
                5,
                0.006,
            )
    for j in range(3):
        box(
            (0, 0.066 + j * 0.058, depth + 0.719 - j * 0.222),
            (1.824 - j * 0.112, 0.119, 0.27),
            pick(ice),
        )


def willow(big):
    for i in range(1 + int(big)):
        p = V((1.42 * i, 1.96 + i * 2.44, 1.34 - 1.1 * i))
        tiles(p + up * 1.37, 1.584, 1.238, 5, ["577133", "698638", "576b38", "37583e"])
        for j in range(10):
            d = radial((j + 0.5) * tau / 10)
            shaft(p + d * 1.155, p + d * 1.155 + up * 1.344, 0.045, pick(bark), 6)
            if j % 3:
                vine(p + d * 1.553 + up * 1.414, u(0.491, 1.526))
        arched(p + front * 1.143, 0.271, 0.852, night, bronze, True)
        for s in (-1, 1):
            lantern(p + front * 1.109 + right * s * 0.626 + up * 0.846)
    for j in range(15):
        a = j * 0.62 + 0.31
        shaft(
            radial(a) * 2.321 + up * (j * 0.316 + 0.937),
            radial(a + 0.62) * 2.321 + up * (j * 0.316 + 1.253),
            0.027,
            "986c41",
            4,
        )
    for i in range(12):
        p = radial(i * 2.4) * 1.772
        for j in range(5):
            d = radial(j * 2.4)
            q = p + d * 0.373
            shaft(q, q + up * 0.381, 0.021, "deb677", 5)
            shaft(q + up * 0.294, q + up * 0.411, 0.164, "ac5274", 7, 0.086)
            gem(q + up * 0.344, 0.112, 0.042, "87e0ed", 5)


def cloister(bell=False):
    # The bronze bell remains at the summit. At the refuges its empty yoke
    # frames a glowing coal suspended above a basin.
    if bell:
        for i in range(4):
            shaft(
                up * (-0.372 + 0.236 * i),
                up * (-0.15 + 0.236 * i),
                2.765 - i * 0.207,
                pick(smooth),
                16,
            )
    for j in range(8):
        t = j * tau / 8
        d = radial(t)
        e = radial(t + tau / 8)
        r = 1.962 if bell else 1.538
        p = d * r
        h = 5.155 if bell else 4.07
        if bell:
            shaft(p - up * 0.079, p + up * h, 0.231, pick(smooth), 8)
            for y in (0.67, 1.34, 3.784, 4.582, 4.874):
                shaft(p + up * y, p + up * (y + 0.181), 0.322, bronze, 8)
        # Stone voussoirs, chipped on the water-facing side.
        for k in range(11):
            a = k / 11
            b = (k + 0.916) / 11
            q = (d.lerp(e, a)) * r + up * (h - 1.18 + 0.87 * sin(pi * a))
            v = (d.lerp(e, b)) * r + up * (h - 1.18 + 0.87 * sin(pi * b))
            shaft(q, v, 0.178, pick(smooth), 5)
        if j % 2:
            vine(p + up * (h - 0.281) + d * 0.221, u(1.174, 2.411))
        q = p + up * (h - 1.067) + d * 0.324
        shaft(q + up * 0.354, q + up * 0.692, 0.024, brass, 4)
        lantern(q)
    if bell:
        shaft(up * 4.782, up * 5.161, 2.457, steel, 8)
        tiles(up * 5.216, 2.573, 2.231, 7, ["386860", "3b6162", "2c4948", "427069"])
        shaft(up * 7.387, up * 8.448, 0.221, brass, 8, 0.04)
        for a, b, y, z in [
            (1.12, 1.236, 1.827, 2.026),
            (1.236, 0.728, 2.026, 2.472),
            (0.728, 0.524, 2.472, 3.956),
            (0.524, 0.204, 3.956, 4.297),
        ]:
            shaft(up * y, up * z, a, bronze, 20, b)
            shaft(up * y, up * (y + 0.096), a + 0.045, gold, 20)
        shaft(up * 1.604, up * 4.871, 0.166, night, 10)
        gem(up * 1.518, 0.247, 0.364, brass)
    else:
        tiles(up * 4.441, 2.306, 1.783, 7, ["31635f", "32706c", "365562", "477778"])
        shaft(up * 1.011, up * 1.456, 0.533, bronze, 12, 0.897)
        shaft(up * 1.439, up * 1.491, 0.917, gold, 12)
        shaft(up * 1.486, up * 1.508, 0.836, "62382e", 12)
        for i in range(10):
            d = radial(i * tau / 10)
            gem(d * 0.644 + up * 1.663, 0.098, 0.143, warm)

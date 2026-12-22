"""Objects at the actual sites where the company's founders work and investigate."""

from math import cos, sin, tau
from region import V, bake, face, box, brass, gem, geometry, oak, oval, pick, radial, shaft, shell, up

iron = "45515c"
rope = "d99854"
linen = "f2d9a0"
pearl = "a8f6ed"
ink = "333343"


def post(x, y, z, h, r, c, end=None):
    shaft((x, y, z), (x, y + h, z), r, c, 12, end)


def band(x, y, z, r, c, w=0.024, vertical=False):
    p = V((x, y, z))
    for i in range(16):
        a, b = i * tau / 16, (i + 1) * tau / 16
        u, v = radial(a), radial(b)
        if vertical:
            u, v = V((u.x, u.z, 0)), V((v.x, v.z, 0))
        shaft(p + u * r, p + v * r, w, c, 5)


def table():
    for x in [-0.51, 0.51]:
        for z in [-0.27, 0.27]:
            box((x, 0.32, z), (0.1, 0.64, 0.1), pick(oak))
            box((x, 0.12, z), (0.116, 0.08, 0.116), iron)
        box((x, 0.53, 0), (0.13, 0.12, 0.77), oak[2])
    for i in range(4):
        box((0, 0.67, (i - 1.5) * 0.207), (1.36, 0.089, 0.2), pick(oak))
    box((-0.25, 0.72, 0), (0.37, 0.018, 0.846), "386075")
    box((-0.25, 0.59, 0.414), (0.37, 0.28, 0.022), "386075")
    box((-0.25, 0.48, 0.434), (0.37, 0.035, 0.016), brass)


def frame(h=1.65):
    for x in [-0.59, 0.59]:
        box((x, h * 0.5, 0), (0.154, h, 0.168), pick(oak))
        for y in [0.14, h - 0.27]:
            box((x, y, 0), (0.173, 0.12, 0.184), iron)
            gem((x, y, 0.1), 0.046, 0.053, brass)
    box((0, h - 0.08, 0), (1.57, 0.16, 0.23), oak[2])
    for x in [-0.52, 0.52]:
        box((x, h - 0.38, 0), (0.77, 0.084, 0.084), oak[1], 0, -x * 1.38)


def chain_link(center, along, across, color):
    normal = along.cross(across)
    rings = []
    for i in range(12):
        angle = i * tau / 12
        outward = along * cos(angle) + across * sin(angle)
        point = V(center) + along * (.142 * cos(angle)) + across * (.089 * sin(angle))
        rings.append([point + .032 * (outward * cos(j * tau / 6) + normal * sin(j * tau / 6)) for j in range(6)])
    for i, row in enumerate(rings):
        last = rings[i - 1]
        for j in range(6):
            face(color, last[j - 1], row[j - 1], row[j], last[j])


def fallen_arch():
    stone = ["c98850", "d8995c", "e4ab71", "e7bb81"]
    for side in [-1, 1]:
        x = side * .816
        box((x, .078, -.34), (.633, .156, .667), stone[1])
        box((x, .204, -.34), (.527, .096, .579), stone[3])
        if side < 0:
            for h in [.256, .274]:
                box((x, h, -.34), (.448 if h < .27 else .355, .018, .448 if h < .27 else .355), brass if h < .27 else ink)
            continue
        for i in range(4):
            box((x, .398 + .305 * i, -.34), (.446, .297, .487), stone[i])
        box((x, 1.494, -.34), (.585, .101, .603), stone[3])
        box((x, 1.408, -.34), (.485, .07, .523), brass)
        for i in range(4):
            a, b = i * .26, (i + 1) * .26 - .009
            levels = []
            for z in [-.595, -.085]:
                levels.append([V((r * cos(t), 1.547 + r * sin(t), z)) for r, t in [(.59, a), (1.036, a), (1.036, b), (.59, b)]])
            shell(*levels, stone[3 - i])
        for y in [.55, .87, 1.19]:
            gem((x, y, -.09), .077, .136, brass)
    for x, z, angle in [(-.461, -.499, -.177), (-.287, -.373, .202), (.342, -.464, .256)]:
        box((x, .143, z), (.328, .273, .336), stone[0], angle)
    box((-.088, .309, .27), (.756, .618, .696), stone[1])
    box((-.088, .605, .27), (.799, .117, .743), stone[3])
    for x in [-.389, .213]:
        box((x, .294, .27), (.067, .495, .716), stone[2])
    band(-.088, .304, .624, .157, brass, .031, True)
    gem((-.088, .304, .649), .089, .122, ink)
    gem((-.088, .304, .686), .048, .078, "ffd875")


def chain_trolley():
    steel = "8999a1"
    for x in [-.96, -.48, 0, .48, .96]:
        box((x, .028, 0), (.19, .095, 1.36), oak[2])
    for side in [-1, 1]:
        z = side * .438
        box((0, .103, z), (2.26, .09, .095), iron)
        box((0, .156, z), (2.26, .032, .126), steel)
        for x in [-.45, .45]:
            for start, end, r, color in [(-.09, -.045, .246, iron), (-.045, .057, .218, steel), (.057, .076, .176, ink), (.076, .134, .084, brass)]:
                shaft((x, .39, z + side * start), (x, .39, z + side * end), r, color, 16)
            for i in range(6):
                a = i * tau / 6
                shaft((x, .39, z + side * .08), (x + .17 * cos(a), .39 + .17 * sin(a), z + side * .08), .022, iron)
    for x in [-.45, .45]:
        shaft((x, .39, -.4), (x, .39, .4), .075, ink)
    box((0, .53, 0), (1.48, .22, .68), iron)
    for i, wood in enumerate([pick(oak), pick(oak), oak[3]]):
        box((0, .71 + i * .147, 0), (1.32 + i * .08, .14, .86 + i * .046), wood)
    for side in [-1, 1]:
        box((0, 1.106, side * .46), (1.57, .098, .096), iron)
        box((side * .736, 1.106, 0), (.1, .098, .92), iron)
        for x in [-.55, .55]:
            box((x, .86, side * .461), (.103, .52, .085), steel)
            for y in [.69, 1.1]:
                gem((x, y, side * .513), .036, .035, brass)
    for row in range(3):
        for i in range(6):
            tilt = .39 if (row + i) % 2 else 1.49
            chain_link((i * .207 - .53, 1.18 + .045 * sin(i + row), .255 * (row - 1)), V((1, 0, 0)), V((0, cos(tilt), sin(tilt))), steel if i % 2 else iron)
    for i in range(6):
        angle = min(i * .43, tau / 4)
        axis = V((0, -sin(angle), cos(angle)))
        across = V((1, 0, 0)) if i % 2 else V((0, cos(angle), sin(angle)))
        chain_link((0, 1.385 - max(0, i - 2) * .194, min(.55, i * .204)), axis, across, brass)
    band(0, .625, .55, .132, brass, .032, True)


def bell():
    frame(2.05)
    for y, r, h, t in [
        (0.64, 0.42, 0.11, 0.37),
        (0.75, 0.37, 0.32, 0.24),
        (1.07, 0.24, 0.24, 0.23),
        (1.31, 0.23, 0.12, 0.082),
    ]:
        post(0, y, 0, h, r, "b6793a", t)
        band(0, y, 0, r, "ffc468")
    post(0, 1.43, 0, 0.46, 0.048, iron)
    post(0, 0.4, 0, 0.31, 0.04, rope)
    oval((0, 0.47, 0), 0.109, 0.12, 0.109, brass)


def turned(p, rows, n=14):
    """Shared rings on a lathe. Colour changes along each cross section."""
    previous = []
    for height, radius, c in rows:
        row = [V(p) + radial(tau * i / n) * radius + up * height for i in range(n)]
        if not previous:
            face(c, *row)
        else:
            for i in range(n):
                face(c, previous[i - 1], row[i - 1], row[i], previous[i])
        previous = row
    face(c, *reversed(previous))


def bottle(x, y, z, c, s=1.0):
    # Thick foot and rolled lip, shoulder blown up into a narrow neck.
    rings = [
        (0, 0.079, c),
        (0.021, 0.099, c),
        (0.065, 0.103, c),
        (0.235, 0.101, c),
        (0.292, 0.092, c),
        (0.327, 0.064, c),
        (0.35, 0.04, c),
        (0.388, 0.036, c),
        (0.394, 0.044, pearl),
        (0.421, 0.044, c),
        (0.426, 0.032, pearl),
        (0.481, 0.036, "86552d"),
        (0.493, 0.029, rope),
    ]
    turned((x, y, z), [(s * h, s * r, tint) for h, r, tint in rings], 12)
    # A narrow paper label and the red wax maker's mark face the player.
    a = radial(1.36)
    p = V((x, y + 0.163 * s, z)) + a * 0.103 * s
    box(p, (0.112 * s, 0.102 * s, 0.007 * s), linen, 1.36 - tau / 4)
    shaft(p, p + a * 0.009 * s, 0.024 * s, "b9412a", 8)


def leaking_draught():
    heel = V((-0.192, 0.873, 0.184))
    axis = V((1, -0.115, 0.128)).normalized()
    side = V((-axis.z, 0, axis.x)).normalized()
    front = side.cross(axis)
    start = len(geometry)
    bottle(0, 0, 0, "218eab", 1.255)
    for i in range(start, len(geometry)):
        color, corners = geometry[i]
        geometry[i] = (
            color,
            tuple(heel + side * x + axis * y + front * z for x, y, z in corners),
        )
    neck = heel + axis * 0.57
    shaft(neck - axis * 0.028, neck + axis * 0.028, 0.048, "164aa5", 10)
    pool = V((neck.x, 0.72, neck.z))
    shaft(neck - up * 0.032, pool, 0.022, "287dee", 7, 0.031)

    def edge(j):
        a = j * tau / 20
        r = 1 + 0.14 * sin(5 * a) + 0.08 * cos(3 * a)
        return pool + V((0.236 * cos(a), 0, 0.129 * sin(a))) * r

    for i in range(20):
        a, b = edge(i), edge(i + 1)
        u, v = pool.lerp(a, 0.74), pool.lerp(b, 0.74)
        face("142e89", pool, v, u)
        face("278fd5" if i % 4 else "54bddb", u, v, b, a)
    for x, width, length in [(0.329, 0.019, 0.09), (0.384, 0.046, 0.23), (0.441, 0.012, 0.058)]:
        lip = V((x, 0.721, 0.416))
        shaft(lip - V((0, 0, 0.125)), lip, width * 0.48, "2365c6", 7)
        end = lip - up * length
        shaft(lip, end, width * 0.48, "194caa", 7, width * 0.23)
        oval(end, width * 0.38, width * 0.59, width * 0.38, "368fe9")


def retort(c):
    table()
    p = (-0.29, 0.717, 0)
    turned(
        p,
        [
            (0, 0.284, iron),
            (0.041, 0.296, iron),
            (0.064, 0.295, brass),
            (0.083, 0.254, iron),
            (0.126, 0.232, iron),
            (0.143, 0.228, brass),
        ],
    )
    turned(
        p,
        [
            (0.144, 0.147, c),
            (0.20, 0.219, c),
            (0.286, 0.267, c),
            (0.4, 0.279, c),
            (0.486, 0.254, c),
            (0.58, 0.192, c),
            (0.628, 0.123, c),
            (0.702, 0.067, c),
            (0.845, 0.066, c),
            (0.856, 0.081, brass),
            (0.893, 0.08, brass),
            (0.914, 0.063, brass),
        ],
        20,
    )
    tube = [
        (-0.29, 1.62, 0),
        (-0.26, 1.688, 0),
        (-0.188, 1.717, 0),
        (0.294, 1.414, 0),
        (0.374, 1.34, 0),
        (0.374, 1.238, 0),
    ]
    for a, b in zip(tube, tube[1:]):
        shaft(a, b, 0.033, brass, 9)
    shaft((-0.02, 1.613, 0), (0.203, 1.472, 0), 0.061, iron, 12)
    bottle(0.379, 0.716, 0, c, 1.19)


def frozen_archive():
    frost = "97d8ec"
    enamel = "273655"
    for side in (-1, 1):
        x = side * 0.59
        box((x, 0.083, 0), (0.152, 0.166, 1.24), iron)
        for end in (-1, 1):
            shaft((x, 0.073, end * 0.57), (x, 0.209, end * 0.745), 0.07, brass, 6)
        for row in range(4):
            box((0, 0.24 + row * 0.163, side * 0.455), (1.59, 0.158, 0.103), pick(oak))
        box((side * 0.74, 0.483, 0), (0.111, 0.652, 0.812), enamel)
        shaft((side * 0.787, 0.53, 0), (side * 0.84, 0.53, 0), 0.109, brass, 8)
        for end in (-1, 1):
            box((side * 0.75, 0.489, end * 0.47), (0.137, 0.67, 0.129), iron)
    for y in (0.184, 0.798, 0.884):
        box((0, y, 0), (1.643, 0.079, 1.076), enamel)
    box((0, 0.84, 0), (1.665, 0.042, 1.099), frost)
    box((0, 0.961, 0), (1.598, 0.102, 1.018), ink)
    for side in (-1, 1):
        x = side * 0.557
        box((x, 1.011, 0), (0.123, 0.047, 1.103), brass)
        for end in (-1, 1):
            box((x, 0.583, end * 0.525), (0.123, 0.879, 0.059), brass)
            for y in (0.298, 0.704, 0.949):
                shaft((x, y, end * 0.55), (x, y, end * 0.573), 0.034, iron, 6)
        box((side * 0.221, 1.038, 0), (0.449, 0.069, 0.663), "673945")
        box((side * 0.211, 1.081, 0), (0.395, 0.034, 0.575), linen)
        for j in range(4):
            box((side * 0.21, 1.102, j * 0.113 - 0.177), (0.252, 0.012, 0.029), ink)
    box((0, 0.715, 0.548), (0.204, 0.582, 0.062), brass)
    shaft((0, 0.707, 0.578), (0, 0.707, 0.621), 0.203, enamel, 12)
    shaft((0, 0.707, 0.62), (0, 0.707, 0.648), 0.164, "7d438b", 12)
    for i in range(3):
        box((0, 0.707, 0.657), (0.267, 0.032, 0.021), pearl, 0, i * tau / 6)
    for x, length in [(-0.746, 0.26), (-0.658, 0.387), (-0.427, 0.124), (0.338, 0.23), (0.432, 0.166), (0.71, 0.43)]:
        shaft((x, 0.861, 0.539), (x, 0.86 - length, 0.582), 0.067, frost, 5, 0.006)
    for x, h in [(-0.73, 0.122), (-0.642, 0.226), (0.52, 0.205), (0.715, 0.32)]:
        shaft((x, 0.971, -0.323), (x * 1.12, 1.019 + h, -0.373), 0.132, frost, 5, 0.011)


def ledger(c):
    table()
    for side in [-1, 1]:
        x = side * 0.273
        box((x, 0.799, 0), (0.556, 0.146, 0.686), c, 0, side * 0.09)
        box((x, 0.88, 0), (0.506, 0.074, 0.602), linen, 0, side * 0.09)
        for n in range(5):
            box((x, 0.922, (n - 2) * 0.083), (0.354, 0.01, 0.018), ink, 0, side * 0.09)
    post(0.32, 0.934, 0.125, 0.034, 0.091, "b9412a")
    shaft((0.412, 0.899, 0.106), (0.61, 1.48, -0.23), 0.024, linen)
    box((0.565, 1.34, -0.154), (0.37, 0.08, 0.038), pearl, 0, 1.22)


def flooded_oath():
    table()
    spine = -0.192
    box((spine, 0.773, 0), (0.914, 0.091, 0.712), "603129")
    for side in (-1, 1):
        center = spine + side * 0.218
        box((center, 0.843, 0), (0.426, 0.059, 0.649), "ac875a")
        previous = []
        for i in range(9):
            x = spine + side * i * 0.053
            curl = (i / 8) ** 5
            tide = 0.042 * sin(i * 1.82 * side) - 0.056 * side
            edge = 0.318 - (0.041 if i == 6 and side < 0 else 0)
            depths = (-0.321, tide - 0.044, tide, tide + 0.022, 0.234, edge)
            row = [V((x, 0.891 + curl * (0.079 - z * 0.125), z)) for z in depths]
            if previous:
                left, right = (previous, row) if side > 0 else (row, previous)
                for j, shade in enumerate((linen, "c2a168", "4d493c", "476264", "38494c")):
                    face(shade, left[j], left[j + 1], right[j + 1], right[j])
                for a, b in [(left[0], right[0]), (right[-1], left[-1])]:
                    face("c8a676", a, b, V((b.x, 0.871, b.z)), V((a.x, 0.871, a.z)))
            previous = row
        for a, b in zip(previous, previous[1:]):
            if side < 0:
                a, b = b, a
            face("b79d73", a, b, V((b.x, 0.871, b.z)), V((a.x, 0.871, a.z)))
    box((spine, 0.886, 0), (0.022, 0.019, 0.648), "704534")
    for x, width in [(0.079, 0.073), (0.153, 0.036), (0.217, 0.062), (0.292, 0.052)]:
        box((spine + x, 0.898, 0.179), (width, 0.015, 0.037), "ffdb71")
    turned((0.463, 0.714, -0.062), [
        (0, 0.151, iron),
        (0.046, 0.164, brass),
        (0.095, 0.073, "7f5032"),
        (0.214, 0.065, brass),
        (0.256, 0.134, "855034"),
        (0.412, 0.216, "bd7c3c"),
        (0.455, 0.222, "ffd875"),
        (0.455, 0.185, brass),
        (0.374, 0.143, "462f29"),
        (0.372, 0.139, "27383e"),
    ])
    shaft((0.463, 1.084, -0.062), (0.49, 1.179, -0.045), 0.026, "221d21", 7, 0.017)


def nest(y, eggs):
    post(0, y, 0, 0.37, 0.445, "86552d", 0.596)
    post(0, y + 0.367, 0, 0.038, 0.529, "493126")
    for n in range(5):
        band(
            0,
            y + 0.068 + n * 0.077,
            0,
            0.47 + 0.031 * n,
            rope if n % 2 else "b67842",
            0.036,
        )
    for n in range(10):
        p = radial(n * tau / 10)
        shaft(p * 0.44 + up * y, p * 0.632 + up * (y + 0.412), 0.026, linen)
    if eggs:
        for i in range(3):
            p = radial(i * tau / 3) * 0.256 + up * (y + 0.5)
            oval(p, 0.163, 0.245, 0.17, pearl)
            for j in range(4):
                gem(
                    p + radial(j * tau / 4) * 0.125 + up * 0.145, 0.032, 0.052, "679699"
                )
    else:
        band(0, y + 0.393, 0, 0.501, rope, 0.044, True)


def crystal(c, height=1):
    for i in range(7):
        p = radial(i * tau / 7) * 0.46
        oval(
            p + up * 0.184,
            0.305,
            0.18 + (i % 3) * 0.048,
            0.28,
            pick([iron, "887874", "6e6063"]),
        )
        gem(p * 0.69 + up * 0.446, 0.173, (0.263 + (i % 3) * 0.14) * height, c)
    gem((0, 0.64, 0), 0.264, 0.635 * height, c)


def outcrop(name, strata, tilt, colors):
    for i in range(7):
        p = radial(i * tau / 7) * (0.54 + 0.04 * sin(i * 4))
        rock = pick(colors)
        shaft(p - up * 0.06, p + up * (0.12 + 0.05 * (i % 3)), 0.179, rock, 5, 0.106)
    previous = []
    for y, width, depth, offset, color in strata:
        ring = []
        for i, scale in enumerate([1, 0.86, 1.05, 0.98, 0.90, 1.04, 0.87, 1.02]):
            ray = radial(-i * tau / 8 + 0.16) * scale
            x = width * ray.x + offset
            ring.append(V((x, y + x * tilt + 0.032 * sin(5 * i), depth * ray.z)))
        if previous:
            for i in range(8):
                face(color, previous[i - 1], previous[i], ring[i], ring[i - 1])
        else:
            face(color, *reversed(ring))
        previous = ring
    for i in range(8):
        face(colors[i % 3], previous[i - 1], previous[i], V((offset, y + 0.046 + tilt * offset, 0)))
    bake(name + "Trace6")


def amber_terrace():
    outcrop("rook", [
        (-0.10, 0.66, 0.61, 0, "291f26"),
        (0.19, 0.63, 0.56, 0, "453238"),
        (0.22, 0.53, 0.46, 0, "9c492f"),
        (0.27, 0.58, 0.47, 0, "302120"),
        (0.43, 0.54, 0.38, -0.04, "653835"),
        (0.46, 0.49, 0.37, -0.04, "b16237"),
        (0.53, 0.43, 0.32, -0.08, "33272e"),
    ], -0.13, ["443039", "603634", "503732"])
    for x, y, z, r in [(-0.08, 0.78, 0, 0.32), (0.268, 0.58, 0.1, 0.17), (-0.34, 0.63, -0.12, 0.134)]:
        p = V((x, y, z))
        oval(p, r, r * 1.09, r * 0.84, "ef7716")
        for i in range(6):
            direction = radial(tau * i / 6)
            point = p + V((direction.x, 0, direction.z * 0.84)) * r
            gem(point * 0.9 + p * 0.1, r * 0.26, r * 0.46, "ffa51b")
            gem(point + up * r * 0.21, r * 0.115, r * 0.18, "ffe69c")
        oval(p + up * (0.86 * r), r * 0.61, r * 0.23, r * 0.53, "ffcd47")


def iron_seam():
    outcrop("brin", [
        (-0.17, 0.69, 0.56, 0, "453632"),
        (0.18, 0.63, 0.57, 0, "85412b"),
        (0.23, 0.62, 0.52, 0, "ce723c"),
        (0.31, 0.59, 0.49, 0, "523031"),
        (0.34, 0.58, 0.48, 0, "db9550"),
        (0.49, 0.57, 0.39, 0.025, "693934"),
        (0.55, 0.51, 0.36, 0.04, "b14d29"),
    ], 0.26, ["8c4835", "6c3a33", "a75c39"])
    for i, x in enumerate([-0.39, -0.17, 0.07, 0.29, 0.42]):
        p = V((x, 0.59 + 0.26 * x, 0.085 * sin(i * 4)))
        for j in range(3):
            q = p + V((-0.046 * j, 0.117 * j, 0))
            depth = 0.74 - abs(x) * 0.62 - j * 0.086
            yaw = -0.16 + 0.11 * i
            box(q, (0.241, 0.143, depth), "394657", yaw, 0.32)
            box(q + up * 0.049, (0.252, 0.044, depth + 0.014), "95a7b6", yaw, 0.32)
            if j == 2:
                box(q + up * 0.085, (0.214, 0.036, depth - 0.018), "bccad2", yaw, 0.32)


def mirror_fault():
    outcrop("vara", [
        (-0.13, 0.63, 0.63, 0, "30324e"),
        (0.23, 0.54, 0.6, 0.04, "515078"),
        (0.258, 0.53, 0.59, 0.04, "b5c2dd"),
        (0.42, 0.48, 0.48, 0.06, "766a8c"),
        (0.47, 0.43, 0.43, 0.08, "c1d7eb"),
    ], -0.17, ["74638a", "aca5bd", "637293"])
    for x, z, angle, scale in [(0, 0, -0.17, 1), (-0.34, 0.09, -0.82, 0.51), (0.33, -0.07, 0.74, 0.43)]:
        base = V((x, 0.34, z))
        right = V((cos(angle), -sin(angle), 0)) * scale
        rise = V((sin(angle), cos(angle), 0)) * scale
        edge = [(-0.2, 0), (0.23, 0), (0.32, 0.68), (0.09, 1.01), (-0.29, 0.82)]
        rim = [base + right * dx + rise * dy for dx, dy in edge]
        for side in [-1, 1]:
            inset = base + rise * 0.48 + V((0, 0, 0.54 * side * scale))
            pane = [p.lerp(inset, 0.24) for p in rim]
            for i, c in enumerate(["c1fcff", "308caf", "eaffff", "77daed", "338cad"]):
                quad = [rim[i - 1], rim[i], pane[i], pane[i - 1]]
                face(c, *quad[::side])
            face("63becd", *pane[::side])
            for start, end, width in [(0.19, 0.78, 0.032), (0.4, 0.68, 0.012)]:
                shift = V((0, 0, side * 0.13 * scale))
                a = base + rise * start - right * 0.143 + shift
                b = base + rise * end + right * 0.137 + shift
                shaft(a, b, width * scale, "e7ffff", 4, 0.005)


def quay_silver():
    outcrop("sol", [
        (-0.1, 0.67, 0.57, 0, "384345"),
        (0.27, 0.62, 0.52, 0, "445554"),
        (0.35, 0.57, 0.45, -0.02, "78918a"),
        (0.386, 0.58, 0.43, -0.035, "d5caaa"),
        (0.54, 0.54, 0.32, -0.06, "4c6162"),
        (0.64, 0.46, 0.245, -0.08, "263944"),
    ], 0.09, ["42535b", "50696d", "667774"])
    for i in range(5):
        x = 0.19 * (i - 2)
        base = V((x, 0.54, 0.067 * sin(3.7 * i)))
        elbow = base + V((0.13, 0.205, 0.098 * cos(2.32 * i)))
        tip = elbow + V((-0.102, 0.14 + 0.08 * (i % 3), -0.09))
        shaft(base, elbow, 0.101, "b8c4d6", 6, 0.08)
        shaft(elbow, tip, 0.094, "edf3ff", 6, 0.041)
        for side in [-1, 1]:
            fork = elbow + V((0.061, 0.116, 0.149 * side))
            shaft(elbow, fork, 0.049, "d0dcf4", 5, 0.023)
            gem(fork, 0.052, 0.1, "ffffff")
            shaft(base, base + V((-0.094, -0.19, side * 0.458)), 0.039, "dae3ff", 5, 0.01)


def spindle_bank(reef):
    right = V((1, 0, 0))
    rise = V((0, 1, -1)).normalized()
    front = right.cross(rise)
    center = up * 0.94
    frame, rim, ground = ("216365", "80c6b6", "133b4b") if reef else (oak[2], brass, ink)
    post(0, 0.31 if reef else 0.501, 0, 0.59 if reef else 0.399, 0.159, frame)
    shaft(center - front * 0.155, center - front * 0.058, 0.55, frame, 24, 0.601)
    shaft(center - front * 0.059, center - front * 0.04, 0.601, rim, 24)
    for x in (-0.28, 0.28):
        for y in (-0.28, 0.28):
            p = center + right * x + rise * y
            shaft(p - front * 0.12, p, 0.263, frame, 16, 0.246)
            for i in range(12):
                a = i * tau / 12
                d = rise * cos(a) + right * sin(a)
                if reef:
                    shaft(p + d * 0.202, p + d * 0.26, 0.064, "e9cda2", 6, 0.04)
                else:
                    shaft(p + d * 0.22, p + d * 0.265, 0.05, iron, 4)
            shaft(p, p + front * 0.034, 0.247, rim, 16, 0.229)
            shaft(p + front * 0.033, p + front * 0.052, 0.206, ground, 16)
            shaft(p + front * 0.052, p + front * 0.06, 0.079, rim, 12)
            mark = p + rise * 0.222
            shaft(mark, mark + front * 0.073, 0.047, ground, 4)
            shaft(mark + front * 0.073, mark + front * 0.094, 0.034, pearl if reef else linen, 4, 0.014)


def spindle_hand(reef):
    front = V((0, 0, 1))
    rim, metal, edge = ("308781", "80ecf5", "effff3") if reef else ("96542c", brass, "ffed99")
    if reef:
        outline = [(-0.055, -0.019), (0.014, -0.068), (0.074, 0.059), (0, 0.189), (-0.018, 0.085)]
    else:
        outline = [(-0.032, -0.08), (0.032, -0.08), (0.032, 0.081), (0.08, 0.081),
                   (0, 0.189), (-0.08, 0.081), (-0.032, 0.081)]
    base = [V((x, y, 0.003)) for x, y in outline]
    top = [v + front * 0.026 for v in base]
    shell(base, top, metal)
    tip = top[3 if reef else 4]
    crest = V((0.012 if reef else 0, 0.086, 0.052))
    face(edge, tip, top[-1 if reef else 5], crest)
    face(metal, top[2 if reef else 3], tip, crest)
    shaft(front * 0.029, crest, 0.018, edge, 5, 0.011)
    shaft(front * -0.004, front * 0.049, 0.054, rim, 10, 0.045)
    shaft(front * 0.049, front * 0.072, 0.033, edge, 8, 0.013)


def net(reef):
    twine = "669388" if reef else "966536"
    tether = "c3dfbd" if reef else rope

    def knot(i, j):
        slack = 1 - (i / 4) ** 2
        sag = 0.30 + (0.033 * i if reef else 0)
        return V((i * 0.18, 0.45 + j * 0.143 - slack * sag, slack * (8 - j) * 0.033))

    for side in [-1, 1]:
        x = side * 0.72
        if not reef:
            post(x, -1.65, 0, 1.61, 0.11, oak[1], 0.094)
        post(x, -0.04, 0, 1.84, 0.094, "394d4c" if reef else oak[2], 0.064)
        post(x, 1.78, 0, 0.024, 0.065, "92ae90" if reef else rope)
        for j in [0, 8]:
            p = knot(side * 4, j)
            post(x, p.y - 0.076, 0, 0.152, 0.104, twine)
            for dy in [-0.05, 0.016, 0.054]:
                post(x, p.y + dy, 0, 0.026, 0.11, tether)
    name = "fennTrace6" if reef else "aldenTrace6"
    bake(name)
    for i in range(-4, 4, 2):
        for j in [0, 8]:
            shaft(knot(i, j), knot(i + 2, j), 0.029, tether, 6)
    for i in [-3, -1, 1, 3]:
        p = (knot(i - 1, 8) + knot(i + 1, 8)) / 2
        oval(p, 0.074, 0.103, 0.076, "ce8463" if reef else "d79c59")
        post(p.x, p.y - 0.018, p.z, 0.036, 0.077, linen)
        gem(knot(i + 1, 0), 0.06, 0.09, iron)
    for j in range(8):
        for i in range(-4 + j % 2, 5, 2):
            for end in [i - 1, i + 1]:
                if abs(end) > 4:
                    continue
                if reef and abs(i + end) <= 3 and 3 <= j <= 5:
                    continue
                shaft(knot(i, j), knot(end, j + 1), 0.013, twine, 5)

    bake(name + "Ropes")
    if reef:
        for i in [-1, 1]:
            p = knot(0, 6)
            q = p + V((0.134 * i, -0.155, 0.052))
            shaft(p, q, 0.02, tether, 6)
            for n in [-1, 0, 1]:
                shaft(q, q + V((n * 0.047, -0.105 + 0.035 * n, n * 0.031)), 0.012, linen, 4, 0.004)
        for i, j, lean in [(-2, 4, -0.13), (-1, 1, 0.09), (1, 3, 0.12), (2, 4, 0.05)]:
            p = knot(i, j)
            blade = [
                p + V((-0.09, -0.038, 0)),
                p + V((0.02, -0.12, 0)),
                p + V((0.105, 0.017, 0)),
                p + V((lean, 0.25, 0)),
            ]
            for side in [-1, 1]:
                tip = p + V((0.012, 0.03, side * 0.094))
                for k, color in enumerate(["bdffbc", "096648", "23d968", "83ff81"]):
                    edge = (blade[k - 1], blade[k])
                    face(color, *edge[::side], tip)
                gem(tip, 0.022, 0.061, "f1ffd2")
        return

    center = knot(0, 4)
    previous = []
    for x, lift, r in [
        (-0.57, 0.045, 0.018), (-0.34, 0.012, 0.055), (-0.18, 0, 0.115),
        (0.04, 0, 0.168), (0.24, 0.008, 0.147), (0.37, 0.014, 0.093),
        (0.466, 0.01, 0.015),
    ]:
        row = [
            center + V((x, lift + r * cos(k * tau / 10), r * 0.73 * sin(k * tau / 10)))
            for k in range(10)
        ]
        if previous:
            for k in range(10):
                color = ["a8ced6", "cff1fa", "659597", "b17461", "ced9c4"][min(k, 9 - k)]
                face(color, previous[k], previous[(k + 1) % 10], row[(k + 1) % 10], row[k])
        else:
            face(iron, *reversed(row))
        previous = row
    face(iron, *previous)
    for side in [-1, 1]:
        shaft(center + V((-0.335, 0.02, 0)), center + V((-0.55, 0.04 + side * 0.136, 0)), 0.059, "607d77", 6, 0.014)
        eye = center + V((0.32, 0.047, side * 0.078))
        gem(eye, 0.038, 0.04, brass)
        gem(eye + V((0, 0, side * 0.018)), 0.026, 0.028, ink)
        shaft(center + V((0.21, 0, side * 0.104)), center + V((0.049, -0.106, side * 0.154)), 0.043, "b67956", 6, 0.009)
        for i in range(5):
            gem(center + V((0.15 - i * 0.073, 0.072 + 0.018 * (i % 2), side * (0.105 - 0.013 * abs(i - 2)))), 0.016, 0.014, ink)
    shaft(center + V((-0.046, 0.116, 0)), center + V((-0.155, 0.249, 0)), 0.061, "4f7776", 6, 0.013)
    wire = [(-0.51, -0.082, 0), (-0.49, -0.215, 0.075), (-0.39, -0.336, 0.189),
            (-0.22, -0.443, 0.235), (-0.163, -0.585, 0.303), (-0.296, -0.71, 0.38)]
    for a, b in zip(wire, wire[1:]):
        shaft(center + V(a), center + V(b), 0.021, "ffc148", 6)


def petal(p, reach, side, tip, c):
    """Folded petal with cupped edges and a slightly recurved lip."""
    center = p + reach * 0.53
    a = center + side + tip * 0.37
    b = center - side + tip * 0.37
    nose = p + reach + tip
    face(c, p, a, center)
    face(c, p, center, b)
    face(c, a, nose, center)
    face(c, b, center, nose)


def flower(p, normal, radius, c, rotation):
    # Five large petals around a second whorl and the exposed anthers.
    x = normal.orthogonal().normalized()
    y = normal.cross(x)
    for j in range(10):
        a = j * tau / 5 + rotation
        if j >= 5:
            a += tau / 10
        d = x * cos(a) + y * sin(a)
        r = radius * (1.0 if j < 5 else 0.61)
        petal(
            p,
            d * r,
            normal.cross(d) * r * 0.48,
            normal * radius * (0.27 if j < 5 else 0.43),
            c,
        )
    shaft(p, p + normal * radius * 0.54, radius * 0.23, "ffbe40", 7, radius * 0.18)


def blooms(c):
    for i in range(7):
        angle = i * 2.4
        d = radial(angle)
        p = d * (0.12 + i * 0.071)
        q = p + up * (0.54 + 0.28 * cos(i * 2.15)) + d * 0.072
        elbow = p.lerp(q, 0.51) + d * 0.065
        shaft(p, elbow, 0.018, "53713b", 6, 0.014)
        shaft(elbow, q, 0.014, "53713b", 6, 0.011)
        for j in range(4):
            axis = radial(angle + j * 2.4)
            origin = p.lerp(elbow, (j + 1) / 4)
            petal(
                origin,
                axis * 0.215,
                axis.cross(up) * 0.054,
                up * 0.107,
                "79a747" if j % 2 else "53713b",
            )
        flower(q, (up + d * 0.72 + V((0, 0, 0.48))).normalized(), 0.165, c, angle)


def listening_blossoms():
    stalks = []
    for i in range(7):
        d = radial(1.57 + 2.4 * i)
        p = d * (0.27 if not i else 0.19 + i * 0.048)
        cut = p + d * 0.035 + up * (0.205 + 0.074 * sin(i * 1.9))
        shaft(p - up * 0.04, cut, 0.024, "45613e", 6, 0.017)
        shaft(cut, cut + up * 0.008, 0.017, "dbe984", 6)
        for j in range(4):
            leaf = radial(i * 2.4 + j * 1.87)
            root = p.lerp(cut, 0.16 + j * 0.21)
            petal(root, leaf * (0.28 - j * 0.025), leaf.cross(up) * 0.077,
                  up * (0.045 + j * 0.046), ["386253", "468053", "74a962", "9fc366"][j])
        stalks.append((cut, d))
    bake("miraTrace6")
    for i, (cut, d) in enumerate(stalks):
        elbow = cut + up * 0.15 + d * 0.015
        tip = elbow + up * (0.29 + 0.173 * sin(2.22 * i)) + d * 0.098
        shaft(cut, elbow, 0.017, "6c9b47", 6, 0.014)
        shaft(elbow, tip, 0.014, "8ab559", 6, 0.011)
        facing = (up + d * 0.71).normalized()
        flower(tip, facing, 0.21 if i in [0, 1, 3] else 0.151, "f9fcff", i)
        gem(tip + facing * 0.093, 0.045, 0.051, "ffe691")


def crushed_fern():
    def frond(p, d, length, height, curl, color):
        side = d.cross(up)
        prev = p
        for j in range(1, 9):
            t = j / 8
            q = p + d * (t * length) + up * (height * sin(t * 2.23)) + side * (curl * t * t)
            shaft(prev, q, 0.016 - 0.01 * t, "cf9956", 5)
            for sign in [-1, 1]:
                reach = d * 0.112 + side * (sign * (0.186 - t * t * 0.153))
                petal(q, reach, reach.cross(up).normalized() * (0.054 - t * 0.022),
                      up * (0.019 + height * 0.073), color if j % 2 else "b38c43")
            prev = q

    track = radial(0.91)
    across = track.cross(up)
    bottom, soil = [], []
    for i in range(13):
        angle = -tau * i / 13
        rim = track * (0.698 * cos(angle)) + across * (0.48 * sin(angle))
        bottom.append(rim * 1.14 - up * 0.039)
        soil.append(rim * (0.94 + 0.063 * sin(i * 4.4)) + up * 0.089)
    shell(bottom, soil, "936445")
    for side in [-1, 1]:
        center = track * (side * 0.263 - 0.074) + across * (0.119 * side) + up * 0.09
        pads = [(center, 0.103, 0.125)]
        for j in [-1.5, -0.5, 0.5, 1.5]:
            toe = center + track * (0.237 - abs(j) * 0.057) + across * (j * 0.105)
            pads.append((toe, 0.072, 0.045))
        for p, width, depth in pads:
            ring = [track * (width * cos(-i * tau / 10)) + across * (depth * sin(-i * tau / 10)) for i in range(10)]
            lip = [p + ray + up * 0.022 for ray in ring]
            rim = [p + ray * 1.19 - up * 0.009 for ray in ring]
            inset = [p + ray * 0.89 + up * 0.003 for ray in ring]
            for i in range(10):
                face("b18359", rim[i - 1], rim[i], lip[i], lip[i - 1])
                face("523025", lip[i - 1], lip[i], inset[i], inset[i - 1])
            face("30201e", *inset)
        start = across * (side * 0.38) - track * (side * 0.261) + up * 0.073
        frond(start, track * side, 0.47, 0.052, -0.052, "766437")
    bake("kestTrace6")
    for i in range(9):
        d = radial(1.57 + i * 2.4)
        frond(up * 0.082, d, 0.64 - 0.091 * sin(i * 1.87), 0.29 + 0.105 * sin(i * 2.85),
              0.102 * cos(i), ["879244", "a34e25", "c8672e"][i % 3])


def flax_bank():
    stems = []
    for i in range(21):
        d = radial(1.57 + i * 2.4)
        p = d * (0.29 if not i else 0.061 + 0.021 * i)
        cut = p * 1.043 + up * (0.16 + 0.081 * sin(2.01 * i))
        shaft(p - up * 0.038, cut, 0.021, "8e8c40", 5, 0.017)
        shaft(cut, cut + up * 0.012, 0.017, "ffe4a2", 5)
        for j in range(2):
            blade = radial(i + j * 3.05)
            petal(p.lerp(cut, 0.3 + j * 0.38), blade * 0.169, blade.cross(up) * 0.027,
                  up * (0.136 + 0.057 * cos(i)), "8baf4a")
        stems.append((cut, d))
    bake("orenTrace6")
    for i, (cut, d) in enumerate(stems):
        joint = cut + up * 0.32 + d * 0.023
        tip = joint + up * (0.451 + 0.211 * sin(i * 1.65)) + d * 0.119
        shaft(cut, joint, 0.017, "a1ad42", 5, 0.014)
        shaft(joint, tip, 0.014, "c6b657", 5, 0.009)
        blade = radial(i * 1.9)
        petal(joint, blade * 0.127, blade.cross(up) * 0.029, up * 0.181, "91b644")
        bud = tip + blade * 0.105 - up * 0.093
        shaft(joint.lerp(tip, 0.44), bud, 0.008, "b69845", 5)
        gem(bud, 0.039, 0.054, "dba752")
        normal = (up + d * 0.84).normalized()
        for j in range(5):
            axis = radial(j * tau / 5 + i)
            petal(tip, axis * 0.112, axis.cross(up) * 0.056, normal * 0.033,
                  "86aaff" if i % 3 else "5975e3")
        gem(tip + normal * 0.026, 0.025, 0.024, linen)


def rose_gate():
    # Twin slender branches carry leaves and unevenly spaced blossoms.
    for side in [-1, 1]:
        post(0.87 * side, 0, 0, 1.1, 0.103, oak[1])
        for h in [0.12, 0.92]:
            post(0.87 * side, h, 0, 0.04, 0.117, brass)
    prev = None
    for i in range(27):
        t = i * tau / 52
        p = V((0.87 * cos(t), 1.01 + sin(t), 0))
        if prev is not None:
            shaft(prev, p, 0.073, oak[1], 7)
        prev = p
        for j in range(5):
            a = i * 1.92 + j * 2.4
            along = V((cos(a), sin(a), cos(1.7 * a))).normalized()
            tip = along * 0.196
            petal(
                p,
                tip,
                along.orthogonal().normalized() * 0.068,
                up * 0.044,
                ["38683d", "53713b", "79a747"][j % 3],
            )
        forward = V((0.45 * cos(t * 7), 0.54 * sin(t * 9), 1)).normalized()
        flower(
            p + forward * 0.115,
            forward,
            0.097 + 0.031 * cos(i * 2.8),
            "efaec2" if i % 3 else "ed799f",
            i * 1.7,
        )


def wheel(x, y, z, r):
    band(x, y, z, r, oak[1], 0.067, True)
    band(x, y, z + 0.034, r, brass, 0.03, True)
    shaft((x, y, z - 0.097), (x, y, z + 0.121), 0.114, iron)
    for i in range(10):
        a = i * tau / 10
        shaft((x, y, z), (x + r * cos(a), y + r * sin(a), z), 0.035, rope)


def pinion(p, tip, side, front, c, edge):
    """Carved quill with a raised spine and a contrasting tip."""
    axis = tip - p
    left = p + axis * 0.48 + side
    right = p + axis * 0.48 - side * 0.88
    high = p + axis * 0.56 + front
    a = left.lerp(tip, 0.56)
    b = right.lerp(tip, 0.56)
    face(c, p, high, left)
    face(c, p, right, high)
    face(c, left, high, a)
    face(c, a, high, b)
    face(c, high, right, b)
    face(edge, a, b, tip)
    face(c, p, left, a, b, right)
    face(edge, a, tip, b)
    shaft(p, high, side.length * 0.085, edge, 4, side.length * 0.025)


def eyrie_signal():
    # A carved red kite guards the path home. Drooping pennants show a lull.
    turned(
        (0, 0, 0),
        [
            (-0.05, 0.45, iron),
            (0.12, 0.4, iron),
            (0.15, 0.4, brass),
            (0.23, 0.31, oak[1]),
            (0.33, 0.23, oak[1]),
            (0.42, 0.24, brass),
            (0.43, 0.17, oak[0]),
            (1.33, 0.124, oak[0]),
            (1.53, 0.19, brass),
        ],
        8,
    )
    for s in [-1, 1]:

        def pt(x, y, z):
            return V((x * s, y, z))

        for i in range(3):
            pinion(
                pt(0, 1.16, 0.14),
                pt(0.41 - i * 0.14, 0.55 - i * 0.09, 0.22),
                pt(0.114, 0.052, 0),
                pt(0, 0, 0.046),
                "9e3720",
                linen,
            )
        # Swept primaries and overlapping short coverts along the leading edge.
        shaft(pt(0, 1.23, 0), pt(0.75, 1.68, 0), 0.12, oak[1], 7, 0.08)
        for i in range(7):
            t = i / 6
            pinion(
                pt(0.52 - 0.45 * t, 1.59 - t * 0.44, 0),
                pt(1.28 - 0.64 * t * t, 2.27 - t * 1.21, -0.18 + t * 0.24),
                pt(-0.105 + 0.11 * t, 0.16, 0.01),
                pt(0, 0, 0.086),
                ["692326", "9e3e29", "c66132"][i % 3],
                "f8ca75",
            )
        for i in range(5):
            pinion(
                pt(0.04, 1.29, 0.09),
                pt(0.94 - i * 0.114, 1.98 - i * 0.224, 0.09 + i * 0.026),
                pt(-0.07, 0.131, 0),
                pt(0, 0, 0.084),
                linen if i % 2 else rope,
                brass,
            )
        # Narrow forked cloth streamers on the outermost feathers.
        a = pt(1.01, 1.57, -0.036)
        gem(a, 0.078, 0.11, brass)
        b = a + pt(-0.036, -0.38, 0.035)
        for i in [-1, 1]:
            w = pt(0.061 * i, 0, 0)
            face("ae2723", a, a + w, b + w, b)
            face("de5128", b, b + w, b + w + pt(0.083, -0.27, 0.065))
        pinion(
            pt(0.023, 1.71, 0.145),
            pt(0.247, 1.335, 0.196),
            pt(0.094, 0.051, 0.0),
            pt(0, 0, 0.06),
            "8b4323",
            linen,
        )
        gem(pt(0.131, 1.69, 0.2), 0.048, 0.052, "ffb136")
        shaft(pt(0.04, 1.71, 0.205), pt(0.245, 1.8, 0.144), 0.053, linen, 5, 0.02)
    oval((0, 1.431, 0.072), 0.289, 0.24, 0.182, "9e432d")
    oval((0, 1.64, 0.026), 0.202, 0.228, 0.201, oak[1])
    shaft((0, 1.69, 0.193), (0, 1.639, 0.342), 0.094, "eda83f", 6, 0.056)
    shaft((0, 1.639, 0.342), (0, 1.575, 0.349), 0.055, "eda83f", 6, 0.009)


def fallen_nest():
    base = V((-0.52, 0.16, -0.53))
    normal = V((0.21, 1, 0.36)).normalized()
    across = normal.cross(V((0, 0, 1))).normalized()
    along = across.cross(normal)
    shaft(base - up * 0.12, base, 0.19, "604029", 12, 0.275)
    lining = []
    for i in range(16):
        a = tau * i / 16
        d = across * cos(a) + along * sin(a)
        lining.append(base + d * 0.26)
    face("39271c", *reversed(lining))
    for i, d in enumerate(lining):
        edge = d - base
        stem = base + edge * 0.76 - normal * 0.07
        tip = d + edge * 0.54 + normal * (0.2 + 0.06 * sin(7 * i))
        shaft(stem, tip, 0.022, "946038", 4, 0.009)
        if i % 3 == 1:
            shaft(tip - normal * 0.07, tip + edge * 0.43, 0.012, "cc9b59", 4, 0.005)
    for row, color in enumerate(["755036", "9e6432", "b87e40", "d1a05a", "e0b769"]):
        braid = []
        for i, point in enumerate(lining):
            radius = 1.03 + row * 0.1 + 0.074 * (-1) ** (row + i)
            height = row * 0.053 + 0.024 * sin(i * 1.6 + row * 0.7)
            braid.append(base + (point - base) * radius + normal * height)
        for i, point in enumerate(braid):
            shaft(braid[i - 1], point, 0.033, color, 5, 0.027)
    for i in range(8):
        d = radial(i * 2.4)
        p = base + d * 0.11 + normal * 0.037
        shaft(p, p + d.cross(normal) * 0.15, 0.014, "d1ab71", 4, 0.005)


def flight_feather(p, axis, side):
    previous = None
    bars = ["f4deb1", "f2ca87", "c87538", "ffb550", "743824", "40251f", "fff4d5"]
    for i, width in enumerate([0, 0.51, 0.93, 1, 0.86, 0.68, 0.35, 0]):
        t = i / 7
        center = p + axis * t + up * (0.067 * sin(t * tau * 0.5))
        left = center + side * width - up * (0.027 * width)
        right = center - side * width * 0.67 - up * (0.019 * width)
        if previous:
            a, b, c = previous
            tint = bars[i - 1]
            face(tint, a, b, center, left)
            face(tint, b, c, right, center)
            shaft(b, center, 0.009, "fff1ce", 4, 0.007)
        previous = left, center, right


def bracken_sign():
    fallen_nest()
    # Alternating toe and heel impressions. Three fallen pinions mark the turn.
    for i in range(5):
        p = V((0.146 * (-1) ** i + 0.047 * i, 0.019, i * 0.364 - 0.79))
        direction = radial(tau * 0.75 + 0.21 * (-1) ** i)
        cross = direction.cross(up)
        shape = [
            (-0.058, -0.14),
            (0.058, -0.14),
            (0.059, -0.039),
            (0.091, 0.045),
            (0.081, 0.119),
            (0.037, 0.149),
            (-0.055, 0.145),
            (-0.086, 0.084),
            (-0.074, 0.008),
            (-0.054, -0.045),
        ]
        sole = [p + direction * z + cross * x for x, z in shape]
        face("392419", *sole)
        crest = []
        skirt = []
        for j, point in enumerate(sole):
            churn = sin(i * 4.7 + j * 8.2)
            crest.append(point + up * (0.021 + 0.009 * churn))
            skirt.append(p + (point - p) * (1.46 + 0.27 * churn) - up * 0.025)
        for j in range(len(sole)):
            face("6b422b", sole[j - 1], crest[j - 1], crest[j], sole[j])
            face(
                ["81552d", "a77144", "92633a", "684326"][j % 4],
                crest[j - 1], skirt[j - 1], skirt[j], crest[j],
            )
        for z in [-0.086, 0.028, 0.082]:
            q = p + direction * z + up * 0.004
            width = 0.046 if z < 0 else 0.066
            shaft(q - cross * width, q + cross * width, 0.007, "83593a", 4)
    for p, axis in [
        ((-0.06, 0.06, 0.51), (-0.49, 0.14, 0.26)),
        ((0.38, 0.06, -0.21), (0.18, 0.32, 0.42)),
        ((-0.32, 0.34, -0.4), (-0.14, 0.42, -0.26)),
    ]:
        flight_feather(V(p), V(axis), V(axis).cross(up).normalized() * 0.105)
    for s in [-1, 1]:
        for i in range(3):
            if s < 0 and i == 2:
                continue
            p = V((s * 0.624, 0, 0.5 - i * 0.54))
            for j in range(2):
                d = radial(0.92 + j * 2.37 + i * 1.59)
                q = p + d * 0.14 + up * (0.21 + j * 0.077)
                end = q + d * 0.185 + up * 0.028
                shaft(p, q, 0.012, "a89a43", 4, 0.008)
                shaft(q, end, 0.008, "8f9848", 4, 0.003)
                for k in range(6):
                    a = p.lerp(q, (k + 2) / 5) if k < 3 else q.lerp(end, (k - 3) / 3)
                    for side in [-1, 1]:
                        reach = d.cross(up) * side * (0.123 - 0.014 * k) + d * 0.057
                        petal(
                            a,
                            reach,
                            d * 0.033,
                            up * 0.045,
                            ["597536", "86a236", "c2bd53"][k // 2],
                        )


def moon_bloom(p, r):
    for i in range(12):
        d = radial(i * tau / 6 + (0.45 if i >= 6 else 0))
        petal(
            p,
            d * r * (1 if i < 6 else 0.62),
            d.cross(up) * r * 0.37,
            up * r * (0.44 if i < 6 else 0.92),
            "f6ccd0" if i < 6 else "fdf9cf",
        )
    gem(p + up * r * 0.66, r * 0.26, r * 0.51, "ffe77b")


def reed_loom():
    def warp(x, y, depth=0):
        return V((x, y, 0.5 - 0.5 * y + depth))

    jade = "328274"
    for side in [-1, 1]:
        x = side * 0.62
        box((x, 0.07, 0), (0.17, 0.14, 1.05), oak[2])
        shaft((x, 0.09, -0.44), warp(x, 1.36), 0.064, oak[3])
        shaft(warp(x, 0.08), warp(x, 1.83), 0.093, oak[1], 9, 0.067)
        for y in [0.34, 1.64]:
            shaft(warp(x, y - 0.095), warp(x, y + 0.095), 0.106, jade, 9)
            for dy in [-0.086, 0.086]:
                shaft(warp(x, y + dy - 0.013), warp(x, y + dy + 0.013), 0.11, brass, 9)
        gem(warp(x, 1.84), 0.084, 0.13, "afcc68")
    for y in [0.34, 1.64]:
        shaft(warp(-0.82, y), warp(0.82, y), 0.081, oak[4], 12)
        for side in [-1, 1]:
            shaft(warp(side * 0.74, y), warp(side * 0.79, y), 0.094, rope, 10)
    for i in range(7):
        x = (i - 3) * 0.146
        shaft(warp(x, 0.34, 0.08), warp(x, 1.64, 0.08), 0.019, linen, 5)
        shaft(warp(x, 1.64), warp(x, 1.64, 0.106), 0.047, brass, 8)
        for j in range(6):
            y = 0.46 + j * 0.069
            relief = 0.033 if (i + j) % 2 else -0.033
            reed = ["b1783b", "e4bd68", jade, "c9954c", "ebcc81", "8da14b"][j]
            for side in [-1, 1]:
                shaft(warp(x, y, 0.08 + relief), warp(x + side * 0.073, y, 0.08), 0.033, reed, 5)
    shaft(warp(-0.55, 0.92, 0.115), warp(0.11, 0.92, 0.115), 0.024, "c4cf73")
    for side in [-1, 1]:
        shaft(warp(0.11, 0.92, 0.115), warp(0.11 + side * 0.31, 0.92, 0.115), 0.082, jade, 8, 0.012)
    shaft(warp(0.024, 0.92, 0.115), warp(0.196, 0.92, 0.115), 0.086, linen, 10)


def fen_portal():
    # Two roots curl around the stone. A blossom marks each tree's inner bend.
    for s in [-1, 1]:
        for k in range(3):
            old = V((s * (0.91 - k * 0.19), -0.07, 0.28 - k * 0.27))
            for i in range(1, 10):
                a = i * 0.306 - 1.23
                twist = k * tau / 3 + i * 1.186
                q = V(
                    (
                        s * (0.89 * cos(a) + 0.117 * cos(twist)),
                        1.113 + sin(a) * 1.069,
                        -0.02 + 0.131 * sin(twist),
                    )
                )
                shaft(
                    old,
                    q,
                    0.168 - 0.013 * i,
                    [oak[1], "6a422b", "65532c"][k],
                    6,
                    0.153 - 0.013 * i,
                )
                if i in [3, 5, 7, 8]:
                    for n in range(4):
                        d = radial(n * 2.4 + k * 1.72 + i * 2.1)
                        petal(
                            q,
                            d * 0.282,
                            d.cross(up) * 0.113,
                            up * (0.093 + 0.13 * cos(n)),
                            ["497241", "809b35"][n % 2],
                        )
                if k == 0 and i in [5, 7]:
                    moon_bloom(q + V((0, 0, 0.142)), 0.151)
                old = q
        for k in range(3):
            p = V((s * (0.316 + k * 0.146), 2.1 - 0.087 * k, 0.06))
            q = p - up * (0.419 + k * 0.081 + 0.12 * cos(k * 2.23 + s))
            shaft(p, q, 0.014, "849537", 4)
            gem(q, 0.06, 0.101, pearl)
        for k in range(3):
            moon_bloom(V((s * (0.39 + 0.165 * k), 0.06, 0.43 - 0.077 * k)), 0.164)
    moon_bloom(V((0, 2.112, 0.103)), 0.333)


def wind_shrine():
    # Open tubes on a curved wind chest. The altar fronts a small seed basin.
    turned(
        (0, 0, 0),
        [
            (-0.06, 0.718, "364837"),
            (0.093, 0.705, "546355"),
            (0.156, 0.655, "91a266"),
            (0.208, 0.674, oak[1]),
            (0.249, 0.62, oak[2]),
        ],
    )
    for i in range(9):
        a = -0.11 - i * 0.362
        p = radial(a) * 0.546
        h = 1.636 + 0.357 * cos(i * 0.82) - i * 0.043
        turned(
            p,
            [
                (0.195, 0.088, oak[0]),
                (0.356, 0.094, brass),
                (0.386, 0.092, "69823b"),
                (0.709, 0.083, "a6ae4e"),
                (0.744, 0.089, "577338"),
                (0.779, 0.083, "97b652"),
                (h - 0.096, 0.077, "9dbe59"),
                (h - 0.089, 0.087, brass),
                (h, 0.087, brass),
                (h, 0.064, linen),
                (h - 0.094, 0.064, "343323"),
            ],
            10,
        )
        for j in range(3):
            q = p + up * (h - 0.164 - 0.106 * j)
            shaft(q + V((0, 0, 0.07)), q + V((0, 0, 0.083)), 0.028, ink, 7)
        for j in range(2):
            d = radial(a + (1 if j else -1) * 0.7)
            petal(
                p + up * 0.31,
                d * 0.297,
                d.cross(up) * 0.084,
                up * (0.35 + 0.252 * sin(i + j)),
                "728e38",
            )
    center = V((0, 0, 0.223))
    turned(
        center,
        [
            (0.226, 0.24, oak[1]),
            (0.369, 0.149, oak[2]),
            (0.445, 0.413, "296457"),
            (0.58, 0.434, "467968"),
            (0.6, 0.441, brass),
            (0.618, 0.41, brass),
            (0.584, 0.388, "43aaa2"),
        ],
    )
    for i in range(12):
        d = radial(i * tau / 12)
        gem(center + d * 0.42 + up * 0.52, 0.034, 0.073, brass)
    # The bindings sit below the air holes on the shortest reed.
    for i in range(8):
        for sign in [-1, 1]:
            a = radial(-0.11 - i * 0.362) * 0.619
            b = radial(-0.11 - (i + 1) * 0.362) * 0.619
            shaft(
                a + up * (0.59 + sign * 0.065),
                b + up * (0.59 - sign * 0.065),
                0.026,
                rope,
                5,
            )
    moon_bloom(center + up * 0.588, 0.333)
    gem(center + up * 0.999, 0.084, 0.149, pearl)
    for s in [-1, 1]:
        for i in range(2):
            p = V((s * (0.49 - i * 0.13), 0.226, 0.21 + i * 0.207))
            h = 0.276 - i * 0.105
            post(p.x, p.y, p.z, h, 0.062, linen)
            gem(p + up * (h + 0.056), 0.033, 0.077, "ffb053")


def tide_beacon():
    def point(i, t, side):
        a = 0.29 + (tau / 2 - 0.58) * i / 52
        flute = (1 - cos(i * tau / 4)) * 0.5
        r = t * (0.955 + 0.045 * flute)
        depth = 0.26 * sin(t * tau * 0.56) + 0.088 * flute * t
        return V((cos(a) * (0.13 + r), 0.18 + 1.55 * r * sin(a), -0.54 - depth + side * 0.037))

    courses = [0.05, 0.23, 0.46, 0.5, 0.68, 0.75, 0.89, 0.96, 1]
    colors = ["74485a", "be7168", "fbcca2", "c98986", "f1b89e", "db9891", "ffdbb2", "b37172"]
    for i in range(52):
        for j, color in enumerate(colors):
            a, b = courses[j : j + 2]
            for side in [-1, 1]:
                edge = [point(i, a, side), point(i, b, side), point(i + 1, b, side), point(i + 1, a, side)]
                tint = color if i % 4 in (1, 2) else ("b27375" if j < 6 else "dfae99")
                face(tint, *(edge if side == 1 else reversed(edge)))
            if i in (0, 51):
                k = 0 if i == 0 else 52
                face("915565", point(k, a, -1), point(k, b, -1), point(k, b, 1), point(k, a, 1))
        face(linen, point(i, 1, -1), point(i + 1, 1, -1), point(i + 1, 1, 1), point(i, 1, 1))
        if i % 4 == 2:
            oval(point(i, 0.92, 1), 0.054, 0.054, 0.051, pearl)
    for height, radius, color in [(0, 0.61, "375054"), (0.13, 0.53, brass), (0.19, 0.44, "32706e")]:
        post(0, height, -0.44, 0.15, radius, color, radius * 0.82)
    for side in [-1, 1]:
        shaft((0, 0.25, -0.46), (side * 0.42, 0.38, -0.31), 0.09, brass, 8, 0.05)
    band(0, 1.202, -0.38, 0.454, brass, 0.037, True)


def ember_beacon():
    for height, radius, color in [(0, 0.89, "392932"), (0.12, 0.83, "975132"), (0.18, 0.78, iron)]:
        post(0, height, -0.33, 0.125, radius, color, radius - 0.055)
    for i in range(8):
        p = radial(i * tau / 8) * 0.59
        h = 1.27 - p.z + 0.065 * sin(3 * i)
        p.z -= 0.33
        for y, height, radius, tip, color in [
            (0.24, 0.17, 0.205, 0.173, "65352a"),
            (0.41, h - 0.59, 0.165, 0.139, "40323b"),
            (h - 0.18, 0.05, 0.163, 0.165, brass),
            (h - 0.13, 0.14, 0.155, 0.21, "6d3926"),
            (h, 0.039, 0.217, 0.214, "d48538"),
            (h + 0.039, 0.019, 0.165, 0.16, "ffaf38"),
        ]:
            post(p.x, y, p.z, height, radius, color, tip)
        for j in range(3):
            q = p + radial(j * tau / 3 + i) * 0.071
            gem(q + up * (h + 0.086), 0.071, 0.108 + 0.032 * j, ["f24e1b", "ff9a24", "ffde78"][j])
    band(0, 1.202, -0.414, 0.448, brass, 0.041, True)


def roads():
    # Home beacons share a floating return stone, framed by local craftsmanship.
    for k, name in enumerate(
        ["alden", "rook", "mira", "brin", "kest", "fenn", "vara", "oren", "sol"]
    ):
        if k == 0:
            frame()
            wheel(0, 0.67, 0, 0.58)
        elif k == 1:
            ember_beacon()
        elif k == 2:
            rose_gate()
        elif k == 3:
            for side in [-1, 1]:
                x = side * 0.66
                for i in range(5):
                    box(
                        (x, 0.163 + i * 0.313, 0),
                        (0.36, 0.3, 0.439),
                        pick([iron, "837a7b"]),
                    )
                box(
                    (side * 0.374, 1.685, 0), (0.976, 0.35, 0.51), iron, 0, -side * 0.47
                )
                band(x, 1.006, 0.246, 0.119, brass, 0.041, True)
            box((0, 1.894, 0), (0.294, 0.434, 0.6), brass)
        elif k == 4:
            eyrie_signal()
        elif k == 5:
            tide_beacon()
        elif k == 6:
            for i in [-1, 1]:
                for j in range(3):
                    h = 0.65 + 0.344 * j
                    gem(
                        (i * (0.924 - j * 0.198), h, 0.147 - j * 0.156),
                        0.207,
                        h,
                        "9cbbef",
                    )
        elif k == 7:
            fen_portal()
        else:
            for i in range(3):
                post(0, i * 0.18, 0, 0.18, 0.71 - 0.139 * i, linen)
            band(0, 1.19, 0, 0.666, brass, 0.076, True)
            for i in range(12):
                t = i * tau / 12
                shaft(
                    (0.68 * cos(t), 1.19 + 0.68 * sin(t), 0),
                    (0.984 * cos(t), 1.19 + 0.984 * sin(t), 0),
                    0.076,
                    brass,
                    5,
                    0.006,
                )
        gem((0, 1.202, 0.326), 0.186, 0.363, "63e6ff")
        if name in ("kest", "oren"):
            # Leave a landing space inside the brass ring. On approach the
            # camera can then see the return stone behind the hero's shoulder.
            inset = V((0, 0, -0.62))
            for i, (color, corners) in enumerate(geometry):
                geometry[i] = (color, tuple(V(p) + inset for p in corners))
        band(0, 0.062, 0, 1.044, brass, 0.039)
        bake(name + "Hearth")


def ember_jar():
    profile = [
        (0, .314, "342932"),
        (.056, .342, "ab7146"),
        (.086, .342, "523133"),
        (.175, .406, "76352e"),
        (.31, .476, "ab4630"),
        (.435, .502, "d49c56"),
        (.46, .504, "26303c"),
        (.584, .492, "e1ae60"),
        (.606, .486, "a94329"),
        (.7, .428, "82312c"),
        (.778, .328, "572e30"),
        (.82, .288, "30262b"),
        (.894, .288, "b9793d"),
        (.92, .346, "e0a25a"),
        (.968, .346, "ffe09a"),
        (.968, .274, "8c492c"),
        (.916, .254, "33202a"),
        (.802, .254, "211922"),
    ]
    sides = 24
    rings = [
        [radial(tau * i / sides) * radius + up * height for i in range(sides)]
        for height, radius, _ in profile
    ]
    face("35212a", *rings[0])
    face("6e251a", *reversed(rings[-1]))
    for (_, _, tint), lower, upper in zip(profile, rings, rings[1:]):
        for i in range(sides):
            face(tint, lower[i-1], upper[i-1], upper[i], lower[i])
    for i in range(12):
        angle = tau * i / 12
        normal = radial(angle)
        across = normal.cross(up)
        center = normal * .502 + up * .521
        face("ffd98a", center + up * .054, center + across * .079, center - up * .054, center - across * .079)
        gem(center + normal * .006, .022, .03, "e55b2c")
    for sign in [-1, 1]:
        path = [(.268, .854), (.428, .892), (.563, .879), (.606, .82), (.603, .748), (.55, .666), (.433, .62)]
        grip = []
        for i, (x, y) in enumerate(path):
            a, b = path[max(0, i-1)], path[min(i+1, len(path)-1)]
            tangent = V((sign * (b[0]-a[0]), b[1]-a[1], 0)).normalized()
            side = V((0, 0, 1))
            out = tangent.cross(side)
            grip.append([
                V((x * sign, y, 0)) + side * (.067 * cos(tau * j / 8)) + out * (.043 * sin(tau * j / 8))
                for j in range(8)
            ])
        for i, (a, b) in enumerate(zip(grip, grip[1:])):
            for j in range(8):
                face(brass if i in (0, 5) else "512e2a", a[j-1], a[j], b[j], b[j-1])
    post(0, .803, 0, .038, .249, "ff6524")
    for i in range(8):
        p = radial(tau * i / 8) * .175 + up * .862
        box(p, (.092, .068, .122), ["352731", "702a21", "3f2728"][i % 3], tau * i / 8, .19)
    gem((0, .92, 0), .16, .13, "ffaf35")
    for i in range(5):
        p = radial(tau * i / 5) * .082 + up * .984
        box(p, (.073, .043, .078), "9a381b", tau * i / 5, -.48)


def build():
    roads()
    post(0, 0, 0, 0.16, 0.689, oak[2])
    turned(
        (0, 0.16, 0),
        [
            (0, 0.68, "958482"),
            (0.041, 0.733, "958482"),
            (0.069, 0.737, iron),
            (0.264, 0.737, "958482"),
            (0.286, 0.738, iron),
            (0.31, 0.731, "958482"),
            (0.339, 0.704, "958482"),
        ],
        32,
    )
    for i in range(16):
        a = tau * i / 16
        box(radial(a) * 0.475 + up * 0.505, (0.431, 0.012, 0.021), iron, a)
    spindle_bank(False)
    bake("aldenTrace2")
    spindle_hand(False)
    bake("aldenPointer")
    frame()
    wheel(0, 0.78, 0.204, 0.538)
    bake("aldenTrace4")
    net(reef=False)
    bake("aldenTrace6Catch")
    bell()
    bake("aldenTrace8")
    for z in [-0.452, 0.452]:
        wheel(0, 0.391, z, 0.373)
    for i in range(5):
        box((0, 0.478 + i * 0.076, 0), (1.162, 0.078, 0.77), pick(oak))
    for z in [-0.23, 0.23]:
        box((0.86, 0.434, z), (1.119, 0.083, 0.083), oak[1], 0, -0.28)
    bake("aldenTrace9")

    ember_jar()
    bake("rookTrace0")
    blooms("ef6429")
    bake("rookTrace2")
    amber_terrace()
    bake("rookTrace6Ore")
    table()
    gem((0, 1.13, 0), 0.32, 0.441, "ff8b25")
    for i in range(4):
        band(0, 0.832 + 0.052 * i, 0, 0.382 - 0.052 * i, brass)
    bake("rookTrace8")
    for i in range(5):
        p = radial(i * 1.257) * 0.453
        post(p.x, 0, p.z, 0.512, 0.141, iron, 0.187)
        gem(p + up * 0.562, 0.149, 0.196, "ff9138")
    post(0, 0, 0, 1.25, 0.09, oak[2])
    for i in range(6):
        p = radial(i * 2.4) * 0.32 + up * (1 + i * 0.115)
        shaft(up * 0.78, p, 0.062, oak[0])
        oval(p, 0.296, 0.164, 0.269, "bd5024")
    bake("rookTrace9")

    blooms("ed799f")
    bake("miraTrace0")
    post(0, 0, 0, 1.38, 0.177, "34766d")
    for y in [0.07, 0.921, 1.342]:
        band(0, y, 0, 0.186, brass, 0.054)
    shaft((0, 1, 0), (-0.512, 1, 0), 0.086, brass)
    post(-0.512, 0.81, 0, 0.23, 0.09, brass)
    box((0.378, 1.49, 0), (1.157, 0.095, 0.091), iron, 0, 0.281)
    post(-0.512, 0, 0, 0.394, 0.236, oak[0], 0.312)
    band(-0.512, 0.393, 0, 0.312, brass)
    bake("miraTrace2")
    listening_blossoms()
    bake("miraTrace6Bloom")

    crystal("ad9f83")
    bake("brinTrace0")
    chain_trolley()
    bake("brinTrace2")
    iron_seam()
    bake("brinTrace6Ore")
    table()
    box((0, 0.948, 0), (0.443, 0.43, 0.33), iron)
    box((0, 1.206, 0), (0.891, 0.174, 0.378), iron)
    shaft((0.442, 1.21, 0), (0.81, 1.21, 0), 0.13, iron, 9, 0.023)
    band(-0.1, 1.319, 0.062, 0.137, brass, 0.056)
    bake("brinTrace8")

    bracken_sign()
    bake("kestTrace0")
    nest(0, False)
    bake("kestTrace2")
    nest(0, True)
    bake("kestTrace4")
    table()
    band(0, 0.746, 0, 0.324, rope, 0.05)
    shaft((-0.321, 0.83, 0.314), (0.413, 0.83, 0.314), 0.086, brass)
    bake("kestTrace8")
    frame(1.94)
    for x in [-0.327, 0, 0.327]:
        box((x, 1.144, 0), (0.279, 1.285 - abs(x), 0.031), "d14727" if x else linen)
    bake("kestTrace9")

    table()
    for j in range(2):
        for i, c in enumerate(["55c2a2", "218eab", "7659a9", "e98548"]):
            if not j or not i:
                height = 0.729 if i == 1 else 0.715
                bottle(i * 0.306 - 0.461, height, j * 0.334 - 0.163, c, 1.331 if not j else 0.845)
    leaking_draught()
    bake("fennTrace0")
    crystal("f1e3c2", 0.31)
    spindle_bank(True)
    bake("fennTrace2")
    spindle_hand(True)
    bake("fennPointer")
    net(reef=True)
    bake("fennTrace6Catch")
    for name, c in [("mira", "588ed2"), ("fenn", "48b6af")]:
        retort(c)
        bake(name + "Trace8")
    frozen_archive()
    bake("varaTrace2")
    for name, c, n in [
        ("vara", "5b58a3", 8),
        ("brin", "9a4022", 9),
    ]:
        ledger(c)
        bake(name + "Trace" + str(n))
    flooded_oath()
    bake("solTrace0")
    mirror_fault()
    bake("varaTrace6Ore")
    wind_shrine()
    bake("orenTrace0")
    reed_loom()
    bake("orenTrace2")
    blooms("eff492")
    bake("orenTrace4")
    table()
    nest(0.715, True)
    bake("orenTrace8")
    fallen_arch()
    bake("solTrace2")
    quay_silver()
    bake("solTrace6Ore")
    table()
    band(0, 1.14, 0, 0.406, brass, 0.061, True)
    for i in range(11):
        shaft(
            (0, 1.14, -0.182),
            (0.403 * cos(i * tau / 11), 1.14 + 0.403 * sin(i * tau / 11), 0),
            0.076,
            "b1cdd3",
            6,
            0.134,
        )
    bake("solTrace8")
    # The mother tree's hollow and glowing cambium.
    for i in range(9):
        p = radial(i * tau / 9)
        q = p * 0.423 + up * (0.97 - 0.47 * p.z)
        shaft(p * 0.56, q, 0.174, pick(oak), 7, 0.102)
        shaft(p * 0.562 + up * 0.235, p * 0.97 + up * 0.046, 0.142, oak[2], 7, 0.047)
        gem(q, 0.078, 0.123, "ff8732")
    gem((0, 0.65, 0), 0.228, 0.414, "ffb63a")
    bake("rookTrace4")
    table()
    for i in range(4):
        x = (i - 1.5) * 0.307
        post(x, 0.72, 0, 0.262, 0.102, "af623c", 0.146)
        post(x, 0.978, 0, 0.26, 0.022, "639b4b")
        for k in range(3):
            p = radial(k * 2.09)
            shaft(
                V((x, 1.02, 0)), V((x, 1.155, 0)) + p * 0.157, 0.057, "8fbd63", 6, 0.01
            )
        gem((x, 1.282, 0), 0.074, 0.102, ["d95178", "d89945", "856ac7", "dc94a5"][i])
    bake("miraTrace9")
    crushed_fern()
    bake("kestTrace6Fronds")
    frame(1.673)
    for y in [0.214, 0.858]:
        box((0, y, 0), (1.155, 0.072, 0.366), oak[2])
        for i in range(4):
            bottle(
                (i - 1.5) * 0.243,
                y + 0.038,
                0.023,
                ["357c82", "5377c4", "75b380", "a56345"][i],
                1 - i * 0.034,
            )
    bake("fennTrace9")
    for i in range(4):
        x = (i - 1.5) * 0.282
        h = 0.763 + 0.177 * (i % 3)
        post(x, 0, 0, h, 0.177, "90c2e3")
        gem((x, h, 0), 0.178, 0.281, "afe9eb")
        for j in range(3):
            box(
                (x, 0.26 + j * 0.172, 0.182),
                (0.148, 0.039, 0.02),
                ink,
                0,
                (-1) ** j * 0.413,
            )
    for x in [-0.682, 0.682]:
        post(x, 0, 0.356, 0.231, 0.14, brass)
        gem((x, 0.307, 0.356), 0.097, 0.168, "ff9032")
    bake("varaTrace4")
    frame(1.688)
    for y in [0.151, 0.853]:
        box((0, y, 0), (1.135, 0.067, 0.421), oak[3])
        for i in range(6):
            x = (i - 2.5) * 0.158
            box(
                (x, y + 0.306, 0),
                (0.137, 0.528, 0.385),
                [ink, "7e4032", "356969"][i % 3],
            )
            for h in [0.132, 0.452]:
                box((x, y + h, 0.195), (0.137, 0.048, 0.016), brass)
    bake("varaTrace9")
    flax_bank()
    bake("orenTrace6Flax")
    for x in [-0.297, 0.269]:
        for n in range(7):
            p = V((x, 0.112, n * 0.216 - 0.643))
            shaft(p, p + up * 0.216, 0.119, "559733", 6, 0.018)
            oval(p + up * 0.264, 0.103, 0.112, 0.109, "ddcd80")
    for z in [-0.91, 0.91]:
        post(0, 0, z, 0.875, 0.081, oak[2])
        box((0, 0.727, z), (0.468, 0.228, 0.075), "e3c86b")
    bake("orenTrace9")
    for x in [-0.565, 0.565]:
        post(x, 0, 0, 1.28, 0.087, brass)
        post(x, 1.28, 0, 0.26, 0.073, brass, 0.218)
        gem((x, 1.573, 0), 0.129, 0.263, "ffb830")
    band(0, 1.14, 0, 0.404, brass, 0.073, True)
    post(0, 0, 0, 0.817, 0.181, "dbb697")
    gem((0, 1.152, 0), 0.156, 0.25, "ffd674")
    bake("solTrace4")
    for i in range(4):
        post(0, i * 0.167, 0, 0.164, 0.717 - i * 0.101, "a5805e")
    for i in range(6):
        p = radial(i * tau / 6) * 0.365
        post(p.x, 0.662, p.z, 0.831, 0.034, brass)
    post(0, 1.479, 0, 0.366, 0.548, "3c7f7a", 0.039)
    post(0, 0.656, 0, 0.148, 0.337, brass)
    gem((0, 1.056, 0), 0.273, 0.331, "ffd05a")
    bake("solTrace9")

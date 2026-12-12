"""Objects at the actual sites where the company's founders work and investigate."""

from math import cos, sin, tau
from region import V, bake, face, box, brass, gem, oak, oval, pick, radial, shaft, up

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


def crystal(c):
    for i in range(7):
        p = radial(i * tau / 7) * 0.46
        oval(
            p + up * 0.184,
            0.305,
            0.18 + (i % 3) * 0.048,
            0.28,
            pick([iron, "887874", "6e6063"]),
        )
        gem(p * 0.69 + up * 0.446, 0.173, 0.263 + (i % 3) * 0.14, c)
    gem((0, 0.64, 0), 0.264, 0.635, c)


def net():
    for x in [-0.6, 0.6]:
        post(x, 0, 0, 1.52, 0.068, oak[2])
        band(x, 1.33, 0, 0.077, rope, 0.04)
    for n in range(9):
        x = -0.56 + n * 0.14
        dy = 0.62 * x * x
        shaft((x, 0.12 + dy, 0), (x, 1.126 + dy, 0), 0.014, linen)
        if n % 2 == 0:
            oval((x, 1.153 + dy, 0), 0.085, 0.11, 0.073, rope)
        if n < 8:
            for i in range(7):
                y = 0.12 + i * 0.166
                shaft(
                    (x, y + dy, 0),
                    (x + 0.14, y + 0.62 * (x + 0.14) ** 2, 0),
                    0.014,
                    linen,
                )
    oval((0, 0.697, 0.124), 0.347, 0.129, 0.087, "80b9ba")
    box((-0.364, 0.69, 0.12), (0.238, 0.217, 0.031), pearl, 0, 0.72)
    gem((0.21, 0.724, 0.208), 0.034, 0.044, ink)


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


def roads():
    # Home beacons share a floating return stone, framed by local craftsmanship.
    for k, name in enumerate(
        ["alden", "rook", "mira", "brin", "kest", "fenn", "vara", "oren", "sol"]
    ):
        if k == 0:
            frame()
            wheel(0, 0.67, 0, 0.58)
        elif k == 1:
            for i in range(6):
                p = radial(i * tau / 6) * 0.53
                post(p.x, 0, p.z, 1.06 - p.z, 0.158, iron, 0.11)
                gem(p + up * (1.12 - p.z), 0.121, 0.196, "ff662e")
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
            post(0, 0, 0, 1.24, 0.09, oak[0])
            for s in [-1, 1]:
                for i in range(6):
                    box(
                        (s * (0.69 - 0.065 * i), 1.582 - 0.097 * i, 0),
                        (1.22 - 0.14 * i, 0.123, 0.092),
                        linen if i % 2 else rope,
                        0,
                        s * 0.51,
                    )
        elif k == 5:
            for i in range(13):
                a = i * 0.209 + 0.31
                p = V((cos(a) * 1.04, 0.13 + 1.57 * sin(a), -0.17))
                shaft((0, 0.07, 0), p, 0.09, "bf7080" if i % 2 else "ffb4a8", 7, 0.18)
                oval(p, 0.169, 0.18, 0.172, linen)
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
            for s in [-1, 1]:
                for n in range(4):
                    p = V((s * (0.883 - 0.109 * n), 0, n * 0.117 - 0.21))
                    q = V((s * (0.7 - 0.134 * n), 1.96 - 0.227 * n, 0))
                    shaft(p, q, 0.132, oak[n], 8, 0.024)
                    oval(q, 0.096, 0.286, 0.132, "c1df59")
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
        band(0, 0.062, 0, 1.044, brass, 0.039)
        bake(name + "Hearth")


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
    post(0, 0.501, 0, 0.21, 0.159, iron)
    bake("aldenTrace2")
    frame()
    wheel(0, 0.78, 0.204, 0.538)
    bake("aldenTrace4")
    net()
    bake("aldenTrace6")
    bell()
    bake("aldenTrace8")
    for z in [-0.452, 0.452]:
        wheel(0, 0.391, z, 0.373)
    for i in range(5):
        box((0, 0.478 + i * 0.076, 0), (1.162, 0.078, 0.77), pick(oak))
    for z in [-0.23, 0.23]:
        box((0.86, 0.434, z), (1.119, 0.083, 0.083), oak[1], 0, -0.28)
    bake("aldenTrace9")

    for i, (y, r, h, t) in enumerate(
        [
            (0, 0.301, 0.38, 0.52),
            (0.38, 0.52, 0.28, 0.42),
            (0.66, 0.42, 0.128, 0.203),
            (0.788, 0.203, 0.112, 0.222),
        ]
    ):
        post(0, y, 0, h, r, "a64326", t)
        band(0, y, 0, r, brass, 0.043)
    for s in [-1, 1]:
        band(s * 0.453, 0.637, 0, 0.171, brass, 0.031, True)
    gem((0, 0.911, 0), 0.173, 0.342, "ff9528")
    bake("rookTrace0")
    blooms("ef6429")
    bake("rookTrace2")
    crystal("ff9439")
    bake("rookTrace6")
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
    blooms("9bc7ff")
    bake("miraTrace6")

    crystal("ad9f83")
    bake("brinTrace0")
    frame(1.91)
    for i in range(9):
        band(
            0.187 * cos(i * 1.5),
            0.246 + i * 0.178,
            0,
            0.145,
            "9bb3bd" if i % 2 else brass,
            0.046,
            True,
        )
    bake("brinTrace2")
    crystal("96aab7")
    bake("brinTrace6")
    table()
    box((0, 0.948, 0), (0.443, 0.43, 0.33), iron)
    box((0, 1.206, 0), (0.891, 0.174, 0.378), iron)
    shaft((0.442, 1.21, 0), (0.81, 1.21, 0), 0.13, iron, 9, 0.023)
    band(-0.1, 1.319, 0.062, 0.137, brass, 0.056)
    bake("brinTrace8")

    for i in range(6):
        x = 0.217 * (-1) ** i
        box((x, 0.029, i * 0.271 - 0.712), (0.214, 0.031, 0.319), "b88a53", x)
        box((x, 0.032, i * 0.271 - 0.803), (0.219, 0.032, 0.052), ink, x)
    for x in [-0.62, 0.62]:
        for z in [-0.43, 0.15, 0.58]:
            shaft((x, 0, z), (x * 1.327, 0.41, z + 0.13), 0.091, "92b533", 5, 0.002)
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
            bottle(
                i * 0.306 - 0.461, 0.72, j * 0.334 - 0.163, c, 1.331 if not j else 0.845
            )
    bake("fennTrace0")
    crystal("f1e3c2")
    bake("fennTrace2")
    net()
    bake("fennTrace6")
    for name, c in [("mira", "588ed2"), ("fenn", "48b6af")]:
        retort(c)
        bake(name + "Trace8")
    for name, c, n in [
        ("vara", ink, 2),
        ("vara", "5b58a3", 8),
        ("brin", "9a4022", 9),
        ("sol", "603129", 0),
    ]:
        ledger(c)
        bake(name + "Trace" + str(n))
    crystal("8fe7ed")
    bake("varaTrace6")
    for i in range(7):
        h = 1.271 + 0.424 * cos(i * 0.86)
        post(i * 0.167 - 0.51, 0, 0, h, 0.074, "90aa50")
        band(i * 0.167 - 0.51, h - 0.09, 0, 0.08, brass)
    bake("orenTrace0")
    nest(0, False)
    bake("orenTrace2")
    blooms("eff492")
    bake("orenTrace4")
    table()
    nest(0.715, True)
    bake("orenTrace8")
    for x in [-0.643, 0.642]:
        post(x, 0, 0, 0.351, 0.184, "aea498")
    box((0, 0.492, 0), (1.804, 0.326, 0.48), "ccbb95")
    for i in range(7):
        gem((i * 0.217 - 0.643, 0.503, 0.243), 0.073, 0.118, brass)
    bake("solTrace2")
    crystal("c7d1ec")
    bake("solTrace6")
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
    for i in range(8):
        angle = i * tau / 8
        p = radial(angle)
        vein = p.cross(up)
        shaft((0, 0.08, 0), p * 0.808 + up * 0.254, 0.019, "e2bf5a")
        for j in range(1, 7):
            q = p * (j * 0.111) + up * (0.08 + j * 0.023)
            for s in [-1, 1]:
                shaft(
                    q,
                    q + p * 0.135 + vein * (s * (0.191 - j * 0.018)) + up * 0.078,
                    0.047,
                    "619337" if j % 2 else "aac753",
                    5,
                    0.005,
                )
    bake("kestTrace6")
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
    for i in range(17):
        p = radial(i * 2.4) * (0.082 + 0.025 * i)
        q = p * 1.365 + up * (1.021 + 0.291 * sin(i))
        shaft(p, q, 0.024, "98ac4d")
        for k in range(3):
            oval(q + radial(k * tau / 3) * 0.052, 0.055, 0.04, 0.04, "8fb2ef")
    bake("orenTrace6")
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

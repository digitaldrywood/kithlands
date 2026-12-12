"""Evidence, machines and their moving parts on the four Far Roads.
Built by region_origins.py. The (+Z) face looks back towards the visitor.
Keep each Act mesh pivot at its own rotation or suspension point.
"""

from math import cos, pi, sin, tau

from origin_evidence import band, post
from region import (
    V,
    bake,
    bark,
    box,
    brass,
    face,
    gem,
    oak,
    pick,
    radial,
    shaft,
    slate,
    u,
    up,
)

iron = "303239"
ash = "393335"
rim = "f9bc55"
rope = "d8ad63"
tin = "96abb3"
snow = "e1f6ff"
ice = "86d9ef"
reed = "a5b76b"
wine = "ad3928"
sap = "739234"
teal = "12848c"


def puddle(x, z, r, c):
    post(x, -0.01, z, 0.045, r, c)
    for i in range(8):
        a = i * tau / 8
        d = radial(a)
        box(
            (x + d.x * r, 0.024, z + d.z * r),
            (0.33, 0.135, r * 0.83),
            pick(slate),
            a,
            u(-0.16, 0.16),
        )


def light(x, y, z, tint):
    post(x, y, z, 0.093, 0.217, iron, 0.156)
    post(x, y + 0.076, z, 0.347, 0.116, tint, 0.171)
    post(x, y + 0.423, z, 0.141, 0.214, brass, 0.073)
    for k in range(4):
        a = k * tau / 4
        v = radial(a)
        shaft(
            (x + v.x * 0.124, y + 0.063, z + v.z * 0.124),
            (x + v.x * 0.183, y + 0.414, z + v.z * 0.183),
            0.019,
            iron,
            4,
        )


def wick(x, z, s):
    v = V((x, 0, z))
    tip = v + V((s * 0.218, s, -0.078))
    shaft(v, tip, 0.018, "9db768", 5, 0.011)
    shaft(tip - up * 0.067, tip + up * 0.176, 0.051, rope, 6, 0.036)
    for i in (-1, 1):
        shaft(
            v + up * 0.11,
            tip * 0.54 + v * 0.46 + V((i * 0.244, 0, 0.081 * i)),
            0.041,
            sap,
            4,
            0.005,
        )


def fen():
    # Cricket has split just forward of the mast. A few ribs have pulled
    # out of the keel and the painted gunwale still clings to the bow.
    for s in (-1, 1):
        lines = []
        for j in range(6):
            x = (0.16 + j * 0.349) * s
            v = V((x, 0.108 + j**3 * 0.003, x * 0.19))
            bow = 1 - j * j * 0.03
            port = v + V((0, 0.67 + j * 0.048, bow * 0.69))
            star = v + V((0, 0.79 + j * 0.057, -bow * 0.69))
            shaft(v, star, 0.063, pick(oak), 5, 0.042)
            shaft(v, port, 0.054, rope, 5, 0.032)
            if lines:
                shaft(lines[-1][0], v, 0.117, iron, 6)
                for k in range(2):
                    for h in range(1, 6):
                        if k == 0 and j < 4 and h >= j + 1:
                            continue
                        t = h * 0.185
                        a = lines[-1][0].lerp(lines[-1][k + 1], t)
                        b = v.lerp([port, star][k], t)
                        shaft(a, b, 0.106, teal if h == 5 else pick(oak), 4, 0.091)
            lines.append([v, port, star])
        v = lines[-1][0]
        shaft(v, v + V((s * 0.33, 1.039, 0)), 0.161, pick(oak), 6, 0.088)
        for j in range(3):
            box(
                (s * (0.29 + j * 0.388), 0.09, 0.708 + j * 0.091),
                (0.831, 0.059, 0.131),
                pick(oak),
                s * (0.403 + j * 0.19),
                0.08,
            )
    shaft((-0.88, 0, -0.051), (-0.581, 1.51, -0.29), 0.139, pick(oak), 7, 0.112)
    for x in (-0.612, -0.547):
        shaft(
            (x, 1.361, -0.227),
            (x + 0.084, u(1.563, 1.86), -0.355),
            0.061,
            rope,
            4,
            0.008,
        )
    shaft((-0.649, 1.354, -0.231), (-1.942, 1.36, -0.369), 0.022, rope, 4)
    for i in range(3):
        x = -1.72 + i * 0.266
        face(
            wine,
            (x, 1.328, -0.36),
            (x + 0.235, 1.338, -0.331),
            (x + 0.076, 0.849 + i * 0.092, -0.185),
        )
    for i in range(5):
        wick(u(1, 1.82), u(-0.82, -0.57), u(0.6, 1.28))
    bake("RoadKeel")
    light(-0.41, 0.483, 0.113, rim)
    bake("RoadKeelAct")

    # One face of the post is painted in white tide intervals.
    puddle(0, 0, 0.981, "28727b")
    box((0, 1.28, 0), (0.338, 2.66, 0.26), oak[1])
    box((0, 1.32, 0.137), (0.274, 2.344, 0.028), teal)
    for i in range(17):
        long = i % 4 == 0
        box(
            (0 if long else -0.067, 0.26 + i * 0.134, 0.16),
            (0.28 if long else 0.131, 0.06 if long else 0.039, 0.024),
            snow,
        )
    for s in (-1, 1):
        post(s * 0.84, 0.05, 0, 1.357, 0.097, oak[0])
        for h in [1.026, 1.117, 1.196]:
            post(s * 0.84, h, 0, 0.061, 0.12, rope)
        shaft((s * 0.84, 1.116, 0), (0, 2.217, 0.014), 0.024, rope, 5)
        for i in range(4):
            wick(s * u(1, 1.36), u(-0.56, 0.33), u(0.5, 1.24))
    light(0, 2.57, 0, rim)
    bake("RoadMarks")
    box((0.229, 0, 0.24), (0.728, 0.107, 0.103), rim)
    box((0.51, 0, 0.264), (0.249, 0.246, 0.12), wine, 0, pi / 4)
    bake("RoadMarksAct")

    # Shell font with a fan of ridged ivory flutes above a dark basin.
    post(0, 0, 0, 0.217, 1.27, "487377", 1.19)
    post(0, 0.217, 0, 0.258, 1.18, tin, 1.352)
    post(0, 0.476, 0, 0.022, 1.257, "166779")
    band(0, 0.479, 0, 1.3, rope, 0.052)
    for i in range(-7, 8):
        a = i * 0.18
        v = V((0, 0.354, -0.732))
        tip = v + V((sin(a) * 1.16, cos(a) * 1.418, -0.281))
        shaft(v, tip, 0.037, "ffdbae" if i % 2 else snow, 6, 0.164)
        gem(tip, 0.093, 0.132, brass)
    for i in range(8):
        wick((-1 if i % 2 else 1) * u(1.18, 1.459), u(-0.71, 0.24), u(0.687, 1.297))
    bake("RoadFont")
    for z in range(-2, 3):
        shaft((-0.412, 0, z * 0.098), (0.407, 0.033, z * 0.098), 0.059, reed, 6)
    for x in (-0.21, 0.21):
        shaft((x, 0.043, -0.255), (x, 0.043, 0.249), 0.033, rope)
    light(0, 0.052, 0, "ffef8b")
    bake("RoadFontAct")

    # Paired salvaged oars support the chapel bell above the flood line.
    for s in (-1, 1):
        shaft((s * 1.124, 0, 0), (s * 0.849, 2.84, 0), 0.119, oak[2])
        shaft((s * 0.823, 0.29, 0.031), (s * 1.495, 2.41, 0), 0.068, rope)
        box((s * 1.447, 2.337, 0), (0.918, 0.247, 0.106), teal, 0, s * 1.263)
        for j in range(3):
            post(s * 0.97, 1.352 + 0.109 * j, 0, 0.076, 0.157, rope)
        light(s * 1.284, 0.03, 0.515, rim)
    box((0, 2.546, 0), (2.632, 0.197, 0.229), oak[0])
    box((0, 2.76, 0), (2.852, 0.225, 0.738), teal)
    bake("RoadBell")
    post(0, -0.421, 0, 0.385, 0.062, iron)
    post(0, -0.618, 0, 0.23, 0.316, brass, 0.141)
    post(0, -1.19, 0, 0.571, 0.429, brass, 0.306)
    post(0, -1.32, 0, 0.159, 0.625, rim, 0.43)
    gem((0, -1.394, 0), 0.125, 0.154, iron)
    for h in [-0.763, -1.028]:
        band(0, h, 0, 0.355 if h > -0.9 else 0.406, teal, 0.031)
    bake("RoadBellAct")


def shoot(v, size):
    for i in range(7):
        a = i * 2.397
        d = radial(a)
        p = v + d * 0.084 * size
        q = v + (d * 0.62 + up * u(0.19, 0.633)) * size
        c = p.lerp(q, 0.398) + up * 0.094 * size
        w = d.cross(up) * 0.174 * size
        face(pick(["769c29", "83a831", "bad85b"]), p, c + w, q, c)
        face(pick(["57923b", "89bd33"]), p, c, q, c - w)


def woods():
    for s in (-1, 1):
        post(0.718 * s, -0.129, 0, 1.487, 0.561, pick(slate), 0.324)
        post(0.718 * s, 1.358, 0, 0.144, 0.43, sap, 0.325)
        v = V((0.613 * s, 1.396, 0))
        for j in range(4):
            p = v + V((s * (0.364 - 0.093 * j), 0.323, 0.074 * j))
            shaft(v, p, 0.106 - 0.018 * j, rope, 6, 0.081 - 0.018 * j)
            shaft(v, p + V((-s * 0.278, 0.313, -0.136)), 0.068, snow, 5, 0.014)
            v = p
        for j in range(3):
            shoot(V((s * u(0.46, 1.32), 0.04, u(0.164, 0.585))), u(0.49, 0.866))
    for i in range(31):
        box(
            (u(-1.5, 1.54), 0.041, u(0.49, 1.347)),
            (0.093, 0.021, 0.162),
            "efddc5",
            u(0, tau),
        )
    bake("RoadAntlers")
    for s in (-1, 1):
        box((0.168 * s, 0.06, 0), (0.236, 0.071, 0.411), "52deff", s * 0.816)
        box((0.148 * s, 0.04, 0.211), (0.191, 0.067, 0.217), "2387ef", s * 0.376)
    shaft((0, 0.078, -0.162), (0, 0.077, 0.208), 0.037, iron)
    bake("RoadAntlersAct")

    for s in (-1, 1):
        box((0.864 * s, 1.009, 0), (0.237, 2.026, 0.319), oak[1])
        box((s * 0.864, 0.186, 0), (0.412, 0.289, 1.238), oak[2])
        for h in [0.245, 1.595]:
            box((s * 0.864, h, 0), (0.273, 0.129, 0.366), iron)
    for h in [0.373, 1.884]:
        box((0, h, 0), (2.081, 0.183, 0.571), oak[0])
    post(0, 0.473, 0, 0.185, 0.773, iron, 0.794)
    post(0, 0.658, 0, 0.191, 0.633, "ffb343", 0.588)
    for j in range(5):
        gem((u(-0.411, 0.551), 0.491, 0.696), 0.084, u(0.107, 0.306), rim)
    bake("RoadPress")
    post(0, 0, 0, 1.524, 0.139, oak[1])
    for i in range(11):
        post(0, 0.205 + i * 0.109, 0, 0.048, 0.163, brass)
    shaft((-0.743, 1.471, 0), (0.757, 1.471, 0), 0.072, iron)
    post(0, 0.043, 0, 0.145, 0.68, oak[3])
    post(0, 0, 0, 0.065, 0.687, iron)
    bake("RoadPressAct")

    # Open end faces the player, with wax cells fastened to the inner bark.
    for i in range(12):
        d = radial(i * tau / 12)
        c = V((d.x * 0.68, 0.789 + d.z * 0.68, 0))
        shaft(
            c + V((0, 0, 0.636)),
            c - V((0, 0, u(0.639, 1.12))),
            0.221,
            pick(bark),
            6,
            0.241,
        )
        gem(c + V((0, 0, 0.645)), 0.091, 0.134, pick(oak))
    shaft((0, 0.783, -0.6), (0, 0.783, 0.082), 0.566, ash, 10)
    shaft((0.31, 1.26, -0.255), (0.898, 1.932, -0.027), 0.234, bark[1], 6, 0.133)
    shoot(V((0.882, 1.832, -0.04)), 0.968)
    for j in range(7):
        a = radial(j * tau / 6) if j < 6 else V((0, 0, 0))
        v = V((a.x * 0.302, 0.807 + a.z * 0.302, 0.146))
        shaft(v, v + V((0, 0, 0.279)), 0.166, rim, 6)
        shaft(v, v + V((0, 0, 0.282)), 0.111, "884322", 6)
    bake("RoadHive")
    for i in range(9):
        shoot(V((u(-0.634, 0.618), 0.145, u(0.443, 0.798))), u(0.4, 0.653))
    bake("RoadHiveAct")

    for j in range(9):
        d = radial(j * tau / 9)
        shaft(d * 0.65, d * 1.506 + up * u(0.217, 0.667), 0.219, ash, 6, 0.167)
        shaft(d * 0.658, d * 1.469 + up * 0.104, 0.057, "cb6335", 5, 0.012)
    post(0, 0.013, 0, 0.406, 0.544, bark[2], 0.451)
    bake("RoadSeed")
    shaft((0, 0.193, 0), (0.133, 2.612, 0), 0.143, oak[1], 8, 0.044)
    for j in range(9):
        v = V((0.088, 0.774 + j * 0.219, 0))
        q = v + radial(j * 2.396) * (0.983 - 0.065 * j) + up * 0.47
        shaft(v, q, 0.061, oak[2], 5, 0.023)
        shoot(q, 0.791)
    shoot(V((0.133, 2.611, 0)), 1.037)
    bake("RoadSeedAct")


def flanged(a, b, r):
    a, b = V(a), V(b)
    shaft(a, b, r, "9d5845", 10)
    for t in [0.061, 0.172, 0.899]:
        shaft(a.lerp(b, t), a.lerp(b, t + 0.048), r * 1.17, brass, 10)


def furnace():
    # A crooked flue with six bright brass stops. A soot-smeared palm on
    # the enamel inspection hatch points along the exhaust pipe.
    box((0, 0.584, 0), (1.23, 1.243, 0.982), ash)
    flanged((0, 0.993, 0), (0, 2.261, 0), 0.41)
    flanged((0, 2.18, 0), (-1.021, 2.792, 0), 0.393)
    flanged((-1.016, 2.765, 0), (-1.016, 3.072, 0), 0.344)
    post(-1.016, 3.074, 0, 0.021, 0.331, iron)
    flanged((0.447, 0.311, 0), (1.287, 0.311, 0), 0.232)
    box((0, 0.67, 0.51), (0.891, 0.793, 0.091), "cf9f6d")
    gem((0, 0.578, 0.571), 0.169, 0.177, ash)
    for j in range(-2, 3):
        x = 0.063 * j
        shaft(
            (x, 0.601, 0.576),
            (x * 1.74, 0.931 - 0.036 * j * j, 0.573),
            0.032,
            ash,
            5,
            0.022,
        )
    for j in range(6):
        box((-0.468 + j * 0.187, 1.153, 0.525), (0.123, 0.066, 0.112), rim)
    bake("RoadFlue")
    for i in range(5):
        box((-0.321 + i * 0.16, 0.19, 0.522), (0.091, 0.164, 0.062), "ff7023")
    bake("RoadFlueAct")

    # Flywheel and pressure gauge. Rotate around the spindle.
    post(0, 0, 0, 0.284, 1.154, iron, 0.916)
    flanged((-1.397, 0.571, 0), (1.397, 0.571, 0), 0.28)
    flanged((0, 0.543, 0), (0, 1.862, 0), 0.333)
    shaft((0, 1.176, 0), (0, 1.176, 0.684), 0.143, iron, 10)
    shaft((0, 2.076, -0.166), (0, 2.076, 0.216), 0.447, brass, 12)
    shaft((0, 2.076, 0.213), (0, 2.076, 0.239), 0.387, "eee7cb", 12)
    for i in range(-4, 5):
        a = i * 0.468
        box(
            (sin(a) * 0.319, 2.076 + cos(a) * 0.319, 0.26),
            (0.046, 0.068, 0.04),
            iron,
            0,
            -a,
        )
    shaft((0, 2.076, 0.272), (0.224, 2.196, 0.268), 0.034, wine)
    bake("RoadValve")
    band(0, 0, 0, 0.681, wine, 0.093, True)
    for i in range(6):
        a = i * tau / 6
        shaft((0, 0, 0), (0.665 * cos(a), 0.665 * sin(a), 0), 0.036, brass)
    shaft((0, 0, 0), (0, 0, 0.138), 0.153, iron)
    shaft((0, 0.686, 0), (0, 0.686, 0.3), 0.064, tin)
    bake("RoadValveAct")

    # Split, wedge-shaped horn and a sloped setting hammer.
    post(0, 0, 0, 0.554, 0.647, oak[1], 0.576)
    for y in [0.099, 0.414]:
        post(0, y, 0, 0.074, 0.662 - y * 0.178, iron)
    box((0, 0.651, 0), (1.271, 0.211, 0.767), iron)
    box((0, 0.912, 0), (0.767, 0.517, 0.53), ash)
    for s in [-1, 1]:
        box((s * 0.418, 1.196, 0), (0.766, 0.312, 0.701), "566173", 0, -s * 0.041)
        box((s * 0.415, 1.371, 0), (0.761, 0.054, 0.717), tin, 0, -s * 0.041)
    shaft((0.728, 1.197, 0), (1.488, 1.351, 0), 0.217, "7e8791", 8, 0.04)
    shaft((-1.248, 0.081, 0.474), (-0.682, 1.102, 0.567), 0.061, rope)
    box((-0.72, 1.061, 0.579), (0.54, 0.233, 0.261), iron, 0, -0.51)
    for j in range(7):
        gem((u(0.78, 1.36), 0.079, u(0.046, 0.534)), 0.143, 0.133, pick(slate))
    bake("RoadPin")
    shaft((-0.373, 1.478, 0.125), (0.632, 1.478, 0.123), 0.086, "ffb124", 7, 0.046)
    shaft((-0.284, 1.478, 0.125), (-0.407, 1.478, 0.125), 0.161, "ff7132")
    bake("RoadPinAct")

    # A bellows with leather pleats, brass straps and a coal grate.
    for i in range(7):
        post(0.616, 0.219 * i, 0, 0.217, 0.737 - 0.027 * i, "754636" if i % 2 else ash)
    post(0.616, 1.513, 0, 0.59, 0.565, iron, 0.298)
    post(0.616, 2.102, 0, 0.136, 0.346, brass)
    post(0.616, 2.24, 0, 0.014, 0.29, iron)
    shaft((0.616, 0.615, 0), (0.616, 0.615, 0.603), 0.419, iron, 11)
    band(0.616, 0.615, 0.629, 0.436, brass, 0.062, True)
    for i in range(-2, 3):
        post(0.616 + 0.169 * i, 0.224, 0.677, 0.8, 0.022, ash)
    shaft((-1.093, 0.449, 0), (0.078, 0.569, 0), 0.245, brass, 8, 0.112)
    for i in range(8):
        z = 0.421 - 0.024 * i
        box(
            (-1.073, 0.254 + 0.111 * i, 0),
            (1.314 - 0.028 * i, 0.114, z * 2),
            wine if i % 2 else oak[1],
            0,
            -0.06 * i,
        )
    box((-1.161, 1.108, 0), (1.753, 0.137, 0.794), oak[2], 0, -0.412)
    bake("RoadHearth")
    shaft((0.616, 0.614, 0.606), (0.616, 0.614, 0.638), 0.39, "fc5e17", 11)
    for j in range(8):
        gem((u(0.413, 0.761), 0.485, 0.655), 0.109, u(0.116, 0.289), rim)
    bake("RoadHearthAct")


def plinth():
    post(0, 0, 0, 0.259, 0.772, pick(slate), 0.761)
    post(0, 0.259, 0, 0.169, 0.754, snow, 0.688)
    post(0, 0.421, 0, 0.188, 0.467, brass, 0.261)
    post(0, 0.607, 0, 0.255, 0.239, iron, 0.338)


def summit():
    for i in range(6):
        a = i * 0.216
        box(
            (-0.814 + i * 0.064, a, 0),
            (1.273 - i * 0.125, 0.238, 1.091 - i * 0.074),
            pick(slate),
            a,
        )
        box(
            (-0.814 + i * 0.064, a + 0.126, 0),
            (1.328 - i * 0.125, 0.074, 1.161 - i * 0.074),
            snow,
            a,
        )
    post(-0.726, 0.574, 0, 2.349, 0.092, oak[2])
    box((-0.172, 2.413, 0), (1.417, 0.077, 0.086), brass)
    for j in range(4):
        box(
            (-0.491 + 0.217 * j, 1.908, 0.023 * sin(j)),
            (0.216, 1 - 0.054 * j, 0.079),
            "365983",
            0,
            0.018 * j,
        )
    gem((-0.173, 1.984, 0.081), 0.178, 0.274, ice)
    # The abandoned choir instrument has a curved harp bow and golden strings.
    for i in range(6):
        x = 0.52 + 0.132 * i
        post(x, 0.139, 0.12, 0.441 + i * 0.132, 0.012, rope)
    shaft((0.419, 0.121, 0.116), (1.283, 0.134, 0.116), 0.064, brass)
    shaft((1.261, 0.109, 0.119), (1.263, 1.297, 0.112), 0.065, oak[2])
    shaft((0.424, 0.109, 0.11), (0.412, 0.467, 0.112), 0.079, oak[1])
    shaft((0.413, 0.453, 0.11), (1.291, 1.303, 0.11), 0.071, brass)
    bake("RoadChoir")
    box((0, 0.156, 0.689), (0.932, 0.045, 0.664), "285599")
    points = [
        (-0.346, 0.49),
        (-0.291, 0.749),
        (0.125, 0.622),
        (0.182, 0.829),
        (0.376, 0.644),
    ]
    for i, (x, z) in enumerate(points):
        gem((x, 0.203, z), 0.042, 0.06, snow)
        if i:
            shaft(
                (x, 0.203, z),
                (points[i - 1][0], 0.203, points[i - 1][1]),
                0.017,
                rope,
                4,
            )
    bake("RoadChoirAct")

    plinth()
    shaft((0, 0.778, 0), (0, 1.358, 0), 0.121, brass)
    for s in (-1, 1):
        shaft((0, 1.321, 0), (0.473 * s, 1.581, 0), 0.144, tin)
        shaft((0.463 * s, 1.581, 0), (0.463 * s, 2.639, 0), 0.141, ice, 6, 0.109)
        post(0.463 * s, 1.651, 0, 0.169, 0.148, brass)
        gem((0.463 * s, 2.652, 0), 0.109, 0.183, snow)
    shaft((-0.736, 0.421, 0.466), (0.46, 0.452, 0.466), 0.049, oak[1])
    gem((0.451, 0.511, 0.466), 0.162, 0.131, rope)
    bake("RoadFork")
    for s in (-1, 1):
        for radius in [0.733, 0.987]:
            for j in range(-3, 3):

                def arc(k, s=s, radius=radius):
                    return (
                        s * (0.12 + cos(k * 0.198) * radius),
                        2.166 + sin(k * 0.198) * radius,
                        0,
                    )

                shaft(arc(j), arc(j + 1), 0.023, ice, 4)
    bake("RoadForkAct")

    plinth()
    for s in [-1, 1]:
        shaft((0, 0.804, 0), (s * 0.916, 1.852, 0), 0.087, brass)
        shaft((s * 0.891, 1.851, 0), (s * 1.126, 1.851, 0), 0.094, iron, 8)
    band(0, 1.847, 0, 0.893, brass, 0.069, True)
    band(0, 1.847, 0, 0.755, tin, 0.039, True)
    for i in range(12):
        a = i * tau / 12
        gem((0.824 * cos(a), 1.847 + 0.824 * sin(a), 0), 0.082, 0.107, ice)
    bake("RoadLens")
    shaft((0, 0, -0.134), (0, 0, 0.072), 0.719, "77b3d4", 16, 0.696)
    for s in [-1, 1]:
        box((s * 0.238, 0, 0.09), (0.038, 0.971, 0.045), snow, 0, 0.291)
        gem((s * 0.238, 0.274, 0.129), 0.119, 0.242, snow, 4)
    bake("RoadLensAct")

    for i in range(6):
        h = i * 0.238
        box((0, h, -0.361 * i), (1.958, 0.473, 0.404), pick(slate))
        box((0, h + 0.238, -0.361 * i), (2.04, 0.062, 0.453), snow)
        if i % 2 == 0:
            for s in [-1, 1]:
                post(s * 1.089, h - 0.411, -0.361 * i, 0.991, 0.177, pick(slate))
                post(s * 1.089, h + 0.58, -0.361 * i, 0.102, 0.218, brass)
    bake("RoadStair")
    for i in [0, 2, 4]:
        for s in [-1, 1]:
            light(s * 1.089, 0.681 + 0.238 * i, -0.361 * i, "81f5fd")
    bake("RoadStairAct")


def build():
    fen()
    woods()
    furnace()
    summit()

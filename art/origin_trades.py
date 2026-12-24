"""Trade landmarks for the outer settlements. Local +Z faces the street.

Each town gets a cutaway doorfront, a workshop prop, a three-metre repeated
crossing and a bank or outcrop. Only one surface per asset. The central strip
of each crossing is clear for five metres, with the upper surface below 3 cm.
"""

from math import cos, pi, sin, tau

from origin_habitats import sides, tube
from origin_masons import (
    aqua,
    arched,
    bloom,
    board,
    bronze,
    front,
    gold,
    ice,
    lantern,
    light,
    masonry_strip,
    medallion,
    night,
    petals,
    pine,
    right,
    smooth,
    verdigris,
    vine,
)
from region import (
    V,
    bake,
    bark,
    blade,
    box,
    brass,
    face,
    gem,
    leaf,
    oak,
    oval,
    pick,
    radial,
    shaft,
    slate,
    steel,
    u,
    up,
)

flax = "dca366"
birch = "eed5a7"
cobalt = "354884"
wax = "ffd569"
red = "b93831"
silk = "ac7cce"
plum = "4b2948"


def pennant(x, y, z, width, drop, color, tip):
    """Stitched swallowtail cloth billows forward from its crossbar."""
    shaft((x - width * 0.66, y, z), (x + width * 0.66, y, z), 0.039, bronze, 6)
    for i in range(4):

        def edge(t):
            return V(
                (
                    x + (t - 0.5) * width,
                    y - drop * (0.78 + abs(t - 0.5) * 0.44),
                    z + 0.18 + 0.08 * sin(t * 7),
                )
            )

        a = i / 4
        b = (i + 1) / 4
        base = V((x + (a - 0.5) * width, y, z))
        top = V((x + (b - 0.5) * width, y, z))
        face(color, base, edge(a), edge(b), top)
        tube([edge(a), edge(b)], 0.026, tip, n=4)
    gem((x, y - drop * 0.404, z + 0.174), width * 0.142, drop * 0.204, tip, 4)


def ropes():
    # Watch cords and family knots, hung on trestles around the pulley.
    for s in sides:
        x = s * 2.845
        for j in sides:
            a = x + j * 1.19
            box((a, 1.508, 4.17), (0.194, 3.072, 0.263), pick(oak))
            for y in [0.242, 0.434, 2.34, 2.527]:
                box((a, y, 4.17), (0.244, 0.071, 0.286), steel)
            board(
                (a, 2.114, 4.311), (a - j * 0.764, 2.83, 4.311), 0.163, 0.174, pick(oak)
            )
            for i in range(4):
                box(
                    (x + j * 0.774, 1.28 + i * 0.243, 4.208),
                    (0.386, 0.224, 0.123),
                    pick([cobalt, "30416d"]),
                )
        box((x, 2.825, 4.268), (3.02, 0.225, 0.34), pick(oak))
        box((x, 1.122, 4.266), (2.174, 0.152, 0.43), pick(oak))
        for i in range(6):
            oval((x + i * 0.247 - 0.634, 1.222, 4.398), 0.149, 0.119, 0.156, pick(leaf))
            bloom(V((x + i * 0.247 - 0.634, 1.313, 4.529)), 0.087, pick([red, wax]))
        pennant(s * 1.692, 2.764, 4.488, 0.522, 1.53, cobalt, wax)
        tube(
            [
                (s * 3.927, 2.819, 4.61),
                (s * 2.92, 2.569, 4.641),
                (s * 1.33, 2.841, 4.58),
            ],
            0.037,
            flax,
        )
        for i in range(4):
            gem(
                (s * (2.471 + 0.295 * i), 2.578 + abs(i - 1.5) * 0.045, 4.642),
                0.075,
                0.134,
                flax,
            )
    box((0, 2.948, 4.349), (3.744, 0.304, 0.351), pick(oak))
    medallion((0, 3.374, 4.576), 0.667, bronze, 10)
    for s in sides:
        tube(
            [
                (s * 0.606, 3.384, 4.58),
                (s * 1.291, 2.961, 4.699),
                (s * 1.706, 3.091, 4.623),
            ],
            0.061,
            flax,
        )
    bake("Ropewalk")

    # Vertical capstan and coiled ferry hawser.
    shaft((0, 0, 0), (0, 0.19, 0), 0.75, pick(smooth), 10)
    shaft((0, 0.19, 0), (0, 1.399, 0), 0.328, pick(oak), 12, 0.271)
    for y in [0.276, 0.916]:
        shaft((0, y, 0), (0, y + 0.106, 0), 0.497, pick(oak), 12)
    for j in range(6):
        shaft(
            (0, 0.364 + 0.091 * j, 0),
            (0, 0.449 + 0.091 * j, 0),
            0.394 + 0.029 * sin(j),
            flax,
            12,
        )
    for i in range(4):
        a = up * 1.204
        b = a + radial(i * pi / 2) * 1.036
        shaft(a, b, 0.079, pick(oak))
        shaft(b, b + up * 0.176, 0.047, bronze)
    tube(
        [
            (0.339, 0.448, 0.171),
            (0.721, 0.251, 0.398),
            (0.511, 0.073, 0.827),
            (-0.425, 0.052, 1.022),
        ],
        0.062,
        flax,
    )
    bake("Capstan")

    for i in range(10):
        z = i * 0.3 - 1.35
        for s in sides:
            box((s * 1.298, -0.087, z), (2.581, 0.204, 0.283), pick(oak))
            gem((s * 2.264, 0.015, z), 0.053, 0.018, steel)
    for s in sides:
        x = s * 2.612
        box((x, -0.184, 0), (0.248, 0.441, 3), pick(oak))
        for z in [-1.33, 0, 1.33]:
            shaft((x, -0.82, z), (x, 0.999, z), 0.147, pick(oak), 8)
            for y in [0.242, 0.306, 0.749, 0.824]:
                shaft((x, y, z), (x, y + 0.056, z), 0.167, flax, 8)
            if z > 0:
                continue
            for y in [0.349, 0.81]:
                tube(
                    [(x, y, z), (x, y - 0.127, z + 0.665), (x, y, z + 1.33)],
                    0.047,
                    flax,
                    n=5,
                )
        pennant(x, 0.751, 0.128, 0.279, 0.477, cobalt, wax)
    bake("TowSpan")

    # Willow pollards on raised mud banks with cut limbs and willow switches.
    oval((0, -0.319, 0), 1.357, 0.496, 1.068, "4b5633")
    shaft((0, -0.2, 0), (0.14, 1.714, 0), 0.456, pick(bark), 8, 0.27)
    for i in range(8):
        d = radial(i * 2.4)
        q = d * u(0.434, 0.832) + up * u(1.994, 2.67)
        shaft((0.1, 1.34, 0), q, 0.172, pick(bark), 6, 0.083)
        shaft(q, q + up * 0.038, 0.08, flax, 6)
        for j in range(5):
            p = q + d * u(0.171, 0.783) + radial(j * 2.4) * 0.36
            shaft(q, p, 0.038, pick(bark), 4, 0.016)
            blade(
                p,
                up * -u(0.682, 1.43) + d * 0.215,
                radial(j * 2.4) * 0.212,
                pick(["617735", "869344", "7e893e"]),
            )
    bake("Pollard")


def quarry():
    for s in sides:
        x = s * 2.86
        masonry_strip((x, 0, 4.152), 2.657, 2.928, 7, slate)
        for i in [-1, 0, 1]:
            a = x + i * 0.54
            box((a, 1.643, 4.196), (0.455, 1.55, 0.09), steel)
            for j in range(4):
                box(
                    (a, 1.172 + j * 0.352, 4.256),
                    (0.383, 0.282, 0.064),
                    aqua if j % 3 else "58c3d3",
                )
            board((a - 0.258, 2.452, 4.281), (a, 2.707, 4.281), 0.092, 0.144, bronze)
            board((a + 0.258, 2.452, 4.281), (a, 2.707, 4.281), 0.092, 0.144, bronze)
        box((x, 0.788, 4.268), (2.069, 0.146, 0.598), pick(smooth))
        for j in sides:
            a = x + j * 1.166
            for k in range(5):
                box((a, 0.298 + k * 0.604, 4.231), (0.46, 0.58, 0.55), pick(slate))
                box((a, 0.043 + k * 0.604, 4.241), (0.499, 0.063, 0.591), bronze)
            gem((a, 1.85, 4.56), 0.152, 0.42, aqua, 4)
        board((s * 1.436, 2.217, 4.218), (s * 0.869, 2.95, 4.218), 0.394, 0.496, steel)
        board((s * 1.436, 2.217, 4.504), (s * 0.869, 2.95, 4.504), 0.094, 0.071, bronze)
        box((x, 2.997, 4.153), (2.952, 0.253, 0.82), steel)
    box((0, 3, 4.234), (2.25, 0.51, 0.574), steel)
    for i in range(16):
        t = i * tau / 16
        box(
            (0.755 * cos(t), 3.437 + 0.755 * sin(t), 4.53),
            (0.274, 0.137, 0.308),
            bronze,
            0,
            t,
        )
    medallion((0, 3.437, 4.684), 0.704, gold, 8)
    bake("QuarryPortal")

    # Trestle and vacant stone seat, a place for the missing shift.
    for x in [-0.742, 0.742]:
        box((x, 0.425, 0), (0.183, 0.861, 0.818), pick(slate))
        box((x, 0.132, 0), (0.368, 0.244, 0.929), bronze)
    box((0, 0.892, 0), (2.164, 0.178, 1.086), pick(smooth))
    for i in range(2):
        x = i * 1.086 - 0.543
        shaft((x, 0.991, 0.061), (x, 1.076, 0.061), 0.265, bronze, 10, 0.313)
        shaft((x, 1.076, 0.061), (x, 1.088, 0.061), 0.284, night, 10)
        shaft(
            (x + 0.288, 0.988, -0.243),
            (x + 0.288, 1.216, -0.243),
            0.094,
            brass,
            7,
            0.116,
        )
    box((0, 0.282, 0.985), (0.699, 0.564, 0.636), pick(slate))
    box((0, 0.556, 0.985), (0.765, 0.127, 0.694), bronze)
    box((0, 0.964, 1.258), (0.691, 0.826, 0.154), pick(slate))
    gem((0, 1.062, 1.357), 0.123, 0.218, aqua, 4)
    bake("AbsentSeat")

    for i in range(5):
        z = 0.6 * i - 1.2
        box((0, -0.09, z), (5.3, 0.185, 0.348), pick(oak))
        for s in sides:
            box((s * 1.854, -0.068, z), (1.56, 0.162, 0.573), pick(slate))
            box((s * 1.457, 0.014, z), (0.061, 0.01, 0.567), bronze)
            box((s * 0.798, 0.012, z), (0.28, 0.018, 0.193), steel)
    for s in sides:
        box((s * 0.798, 0.019, 0), (0.095, 0.017, 3), brass)
        x = s * 2.691
        for z in [-0.93, 0.93]:
            box((x, 0.154, z), (0.332, 1.326, 0.39), pick(slate))
            box((x, 0.818, z), (0.418, 0.127, 0.477), bronze)
            gem((x, 1.029, z), 0.153, 0.263, aqua)
        for j in range(5):
            box(
                (x, 0.334, j * 0.6 - 1.2),
                (0.159, 0.097, 0.748),
                steel,
                pi / 2,
                (-1) ** j * 0.672,
            )
        box((x, 0.64, 0), (0.19, 0.113, 3), bronze)
    bake("CopperRail")

    for i in range(6):
        p = radial(i * 2.41) * u(0.07, 0.987)
        h = u(0.41, 2.647)
        r = u(0.317, 0.732)
        shaft(p - up * 0.38, p + up * h, r, pick(slate), 6, r * 0.69)
        shaft(p + up * h, p + up * (h + 0.067), r * 0.708, bronze, 6)
        shaft(
            p + up * (h + 0.067),
            p + up * (h + 0.226),
            r * 0.708,
            pick(slate),
            6,
            r * 0.54,
        )
        tip = p + up * (h + 0.227)
        for j in range(3):
            end = tip + up * u(0.231, 0.731) + radial(j * 2.4) * 0.273
            shaft(tip, end, 0.11, pick(["24788c", "60d5db", "5cb1d1"]), 5, 0.067)
            shaft(end, end + up * 0.163, 0.067, aqua, 5, 0.003)
    bake("CopperSeam")


def rain():
    # A scalloped rain catcher and pairs of copper downspouts.
    for s in sides:
        x = s * 2.9
        box((x, 1.436, 4.09), (2.64, 2.766, 0.19), pine[0])
        for j in [-1, 0, 1]:
            a = x + 0.734 * j
            arched((a, 0.557, 4.209), 0.334, 1.477 if j else 1.851, "91c7aa", gold)
            shaft((a, 0.611, 4.247), (a, 2.104, 4.247), 0.031, brass, 5)
        for j in sides:
            a = x + j * 1.194
            tube(
                [(a, 0.36, 4.59), (a, 0.638, 4.32), (a, 2.69, 4.32), (a, 2.891, 4.718)],
                0.092,
                bronze,
            )
            for y in [0.335, 0.791, 1.582, 2.413]:
                shaft((a, y, 4.32), (a, y + 0.081, 4.32), 0.125, gold, 8)
            vine((a, 2.756, 4.472), 1.25, petals)
        box((x, 0.477, 4.384), (2.657, 0.217, 0.511), verdigris)
        box((x, 0.598, 4.421), (2.462, 0.023, 0.348), aqua)
        for j in range(6):
            a = x - 1.215 + j * 0.487
            p = V((a, 2.942, 4.089))
            tip = p + front * 0.756 - up * 0.158
            face(
                pick(["437354", "457951", "649069"]),
                p - right * 0.245,
                p + right * 0.246,
                tip + right * 0.194,
                tip - right * 0.194,
            )
            shaft(p - right * 0.245, tip - right * 0.194, 0.036, gold, 5)
            gem(tip, 0.114, 0.176, gold)
    for s in sides:
        tube(
            [
                (s * 1.446, 0.111, 4.23),
                (s * 1.39, 2.212, 4.23),
                (s * 0.954, 2.968, 4.316),
                (0, 3.592, 4.414),
            ],
            0.112,
            verdigris,
        )
    for j in range(9):
        a = j * tau / 9
        p = V((0, 3.149, 4.584))
        v = up * sin(a) + right * cos(a)
        blade(p, v * 0.858, (right * sin(a) - up * cos(a)) * 0.227, pick(petals))
    gem((0, 3.149, 4.62), 0.211, 0.273, wax)
    bake("RainPorch")

    # Tuned resonator bowls and hanging chimes measure the running water.
    for j in range(5):
        q = right * (j - 2) * 0.382
        h = 0.357 + j * 0.218
        shaft(q, q + up * h, 0.126, verdigris, 7)
        shaft(q + up * h, q + up * (h + 0.183), 0.105, bronze, 9, 0.27)
        shaft(q + up * (h + 0.184), q + up * (h + 0.199), 0.237, aqua, 9)
        if j > 0:
            a = q + up * (h + 0.191) - right * 0.205
            tube(
                [a, a - right * 0.124 - up * 0.047, a - right * 0.155 - up * 0.224],
                0.037,
                aqua,
                0.026,
            )
        t = q + up * 2.492
        shaft(t, t - up * (1.183 - 0.13 * j), 0.013, night, 4)
        shaft(t - up * 0.193, t - up * (1.183 - 0.13 * j), 0.041, gold, 6)
    for s in sides:
        shaft((s * 1.072, 0, 0), (s * 1.072, 2.54, 0), 0.087, pick(bark))
        vine((s * 1.017, 2.526, 0.141), 1.166, petals)
    shaft((-1.242, 2.514, 0), (1.242, 2.514, 0), 0.097, pick(bark))
    bake("RainChimes")

    for s in sides:
        x = s * 2.536
        box((x, -0.082, 0), (0.377, 0.183, 3), bronze)
        box((x, 0.013, 0), (0.275, 0.009, 3), aqua)
        for i in range(3):
            p = V((s * 2.732, 0.084, i - 1))
            shaft(p - up * 0.11, p + up * 0.356, 0.154, verdigris, 7, 0.303)
            for j in range(7):
                blade(
                    p + up * 0.345,
                    radial(j * 2.4) * 0.31 + up * u(0.214, 0.683),
                    radial(j * 2.4 + pi / 2) * 0.114,
                    pick(leaf),
                )
            bloom(p + up * 0.681, 0.246, pick(petals))
        for i in range(6):
            z = i * 0.5 - 1.25
            box(
                (s * 2.158, -0.051, z),
                (0.268, 0.126, 0.474),
                pick(["b79d79", "978571", "c6b989"]),
            )
            a = s * (1.443 + 0.242 * sin(i * tau / 6))
            gem((a, 0.006, z), 0.153, 0.018, verdigris, 6)
    bake("GardenRun")

    # Sun-bleached chalk and the entrance to the buried spring.
    for i in range(4):
        q = radial(i * 2.4) * 0.66
        h = u(0.554, 1.543)
        shaft(
            q - up * 0.45,
            q + up * h,
            0.679,
            pick(["a79a80", "938674", "968665"]),
            7,
            0.479,
        )
        oval(q + up * h, 0.587, 0.203, 0.482, pick(leaf))
        for j in range(7):
            p = q + up * (h + 0.131) + radial(j * 2.4) * u(0.189, 0.391)
            blade(p, up * u(0.153, 0.592), radial(j * 2.4) * 0.086, pick(leaf))
            if j % 3 == 0:
                bloom(p + up * 0.203, 0.121, pick(petals))
    bake("ChalkBeds")


def feather(p, delta, width, color):
    """Offset rows of vanes with one pale band and a dark terminal."""
    cross = V((-delta.y, delta.x, 0)).normalized()
    for s in sides:
        for i in range(7):
            a = p + delta * i / 8
            b = p + delta * (i + 1) / 8
            face(
                color if i < 5 else (birch if i == 5 else night),
                a,
                b,
                b + delta * 0.093 + cross * (s * width * sin((i + 1) * pi / 7)),
                a + delta * 0.093 + cross * (s * width * sin(i * pi / 7)),
            )
    shaft(p, p + delta * 0.96, width * 0.09, gold, 5, 0.007)


def watch():
    for s in sides:
        x = s * 2.829
        for j in range(11):
            a = x - 1.173 + j * 0.235
            box((a, 1.473, 4.157), (0.219, 2.871, 0.205), pick(bark))
        for j in sides:
            a = x + j * 1.213
            shaft((a, 0, 4.25), (a, 3, 4.25), 0.176, pick(oak), 8)
            for y in [0.266, 0.439, 2.498, 2.637]:
                shaft((a, y, 4.25), (a, y + 0.074, 4.25), 0.197, bronze)
        for j in range(4):
            a = x - 0.647 + j * 0.427
            box((a, 1.783, 4.287), (0.351, 1.238, 0.106), night)
            for k in range(5):
                box(
                    (a, 1.263 + 0.251 * k, 4.342),
                    (0.322, 0.224, 0.042),
                    light if k % 2 else wax,
                )
        box((x, 1.086, 4.396), (2.258, 0.144, 0.595), pick(oak))
        pennant(s * 1.694, 2.519, 4.536, 0.586, 1.482, red, birch)
        for i in range(6):
            feather(
                V((s * (0.071 + i * 0.136), 3.481, 4.634 - i * 0.028)),
                V((s * (1.765 + 0.24 * i), -1.147 + 0.216 * i, 0)),
                0.207,
                pick(["b66d3d", "8b4e30", "864827"]),
            )
        board((s * 1.558, 2.311, 4.269), (0, 3.597, 4.269), 0.221, 0.421, pick(oak))
    medallion((0, 3.156, 4.782), 0.402, gold)
    bake("WingGate")

    # Scout perch, nest, food dish and kestrel.
    for s in sides:
        shaft((0.364 * s, 0, 0), (0, 1.776, 0), 0.096, pick(oak))
    shaft((-0.98, 1.675, 0), (0.984, 1.675, 0), 0.122, pick(oak))
    shaft((0.514, 1.728, 0), (0.514, 1.934, 0), 0.074, bronze, 9, 0.283)
    for i in range(28):
        a = i * 2.391
        p = V((-0.437, 1.803 + 0.005 * i, 0))
        shaft(p + radial(a) * 0.396, p + radial(a + 0.776) * 0.436, 0.034, pick(oak), 4)
    for i in range(3):
        oval(
            V((-0.444, 1.939, 0)) + radial(i * 2.4) * 0.094, 0.079, 0.111, 0.084, birch
        )
    q = V((0.02, 2.142, 0.08))
    oval(q, 0.182, 0.327, 0.186, "bb7847")
    oval(q + up * 0.29, 0.173, 0.146, 0.157, pick(bark))
    for s in sides:
        oval(
            q + right * s * 0.093 + up * 0.307 + front * 0.122,
            0.023,
            0.023,
            0.027,
            night,
        )
        feather(
            q + right * s * 0.132 + up * 0.111, V((s * 0.156, -0.471, 0)), 0.094, night
        )
        shaft(
            q - up * 0.212 + right * s * 0.073,
            q - up * 0.39 + right * s * 0.073,
            0.019,
            flax,
            5,
        )
    shaft(
        q + up * 0.269 + front * 0.121,
        q + up * 0.211 + front * 0.257,
        0.071,
        gold,
        6,
        0.008,
    )
    bake("Mews")

    for s in sides:
        x = s * 2.693
        for i in range(6):
            z = i * 0.5 - 1.25
            shaft((x, -0.319, z), (x, 0.532, z), 0.159, pick(bark))
            shaft((x, 0.532, z), (x, 0.701, z), 0.159, flax, 6, 0.093)
            gem((s * (1.937 + 0.151 * sin(2.4 * i)), 0, z), 0.185, 0.02, pick(smooth))
        shaft((x, 0.423, -1.5), (x, 0.423, 1.5), 0.128, pick(oak))
        shaft((x, 0, 0), (x, 1.713, 0), 0.098, pick(oak))
        feather(V((x, 1.47, 0)), V((s * 0.243, 0.744, 0)), 0.171, red)
        for y in [1.14, 1.227, 1.314]:
            shaft((x, y, 0), (x, y + 0.066, 0), 0.116, flax)
    bake("ScoutTrail")

    # Fallen sapling over a nest of wind-scoured rock.
    for i in range(5):
        p = radial(i * 2.4) * 0.663
        shaft(p - up * 0.423, p + up * u(0.182, 0.766), 0.609, pick(smooth), 7, 0.328)
    a = V((-1.23, 0.217, 0))
    b = V((1.413, 1.026, 0.331))
    shaft(a, b, 0.274, pick(bark), 9, 0.168)
    shaft(b, b + right * 0.019, 0.143, flax, 9)
    for i in range(6):
        p = a.lerp(b, u(0.157, 0.896))
        q = p + up * u(0.527, 0.982) + radial(i * 2.4) * 0.374
        shaft(p, q, 0.071, pick(bark), 5, 0.022)
        for j in range(10):
            blade(
                q,
                radial(j * 2.4) * 0.326 + up * u(-0.216, 0.347),
                radial(j * 2.4 + pi / 2) * 0.104,
                pick(pine),
            )
    bake("Windfall")


def winter():
    # Ice preserves an entry in each pane. Silver dividers double as mullions.
    for s in sides:
        x = s * 2.816
        box((x, 1.393, 4.087), (2.648, 2.783, 0.217), plum)
        for i in range(6):
            a = x + (i - 2.5) * 0.391
            box((a, 1.613, 4.201), (0.362, 1.873, 0.071), pick(ice))
            for k in range(4):
                y = 1.009 + k * 0.414
                board(
                    (a - 0.128, y - 0.063, 4.253),
                    (a + 0.128, y + 0.063, 4.253),
                    0.051,
                    0.043,
                    pick([plum, cobalt]),
                )
                if (i + k) % 2 == 0:
                    board(
                        (a, y + 0.115, 4.253),
                        (a + 0.038, y - 0.141, 4.253),
                        0.027,
                        0.046,
                        plum,
                    )
        for j in sides:
            a = x + 1.226 * j
            shaft((a, 0, 4.279), (a, 3, 4.279), 0.194, cobalt, 8, 0.114)
            for y in [0.202, 0.317, 2.534, 2.673]:
                shaft((a, y, 4.279), (a, y + 0.093, 4.279), 0.216, ice[1], 8)
            gem((a, 2.983, 4.279), 0.163, 0.438, silk)
        for y in [0.578, 2.637]:
            box((x, y, 4.296), (2.755, 0.164, 0.499), cobalt)
            box((x, y + 0.087, 4.312), (2.86, 0.054, 0.522), ice[1])
        for i in range(11):
            a = x + (i - 5) * 0.234
            shaft(
                (a, 2.695, 4.529),
                (a, u(2.141, 2.577), 4.529),
                u(0.044, 0.104),
                pick(ice),
                5,
                0.006,
            )
        pennant(s * 1.617, 2.561, 4.621, 0.498, 1.474, plum, ice[1])
        tube(
            [(s * 1.371, 1.997, 4.219), (s * 0.995, 2.798, 4.319), (0, 3.79, 4.419)],
            0.12,
            ice[1],
        )
    for i in range(6):
        d = right * cos(i * tau / 6) + up * sin(i * tau / 6)
        v = front.cross(d)
        q = V((0, 3.167, 4.55))
        shaft(q, q + d * 0.623, 0.054, silk)
        for j in sides:
            shaft(q + d * 0.294, q + d * 0.424 + v * j * 0.164, 0.034, ice[1])
    gem((0, 3.167, 4.599), 0.166, 0.258, ice[1])
    bake("Scriptorium")

    # Upright tapestry loom. Individual warp threads end in a woven chevron.
    for s in sides:
        x = s * 0.883
        box((x, 1, 0), (0.165, 2.052, 0.194), pick(oak))
        box((x, 0.12, 0), (0.228, 0.238, 1.021), pick(oak))
        gem((x, 2.121, 0), 0.142, 0.246, silk)
    for y in [0.31, 0.937, 1.913]:
        shaft((-1.054, y, 0), (1.054, y, 0), 0.105, pick(oak), 8)
    for i in range(22):
        x = (i - 10.5) * 0.067
        shaft((x, 0.324, 0.126), (x, 1.943, 0.126), 0.014, birch, 4)
        h = 0.778 + abs(x) * 0.59
        box((x, 0.314 + h / 2, 0.129), (0.065, h, 0.044), plum if i % 5 else silk)
        for y in [0.248, 0.513]:
            box((x, h + y - 0.356, 0.162), (0.065, 0.114, 0.015), ice[1])
    for i in range(3):
        q = V((-0.65 + i * 0.344, 0, 0.663))
        shaft(q, q + up * 0.476, 0.107, pick(oak))
        shaft(q + up * 0.057, q + up * 0.371, 0.149, [silk, plum, cobalt][i], 10)
    bake("WinterLoom")

    for i in range(3):
        z = i - 1.0
        for j in range(-2, 3):
            x = j * 1.023
            box((x, -0.067, z), (1.005, 0.161, 0.977), pick(ice))
            for s in sides:
                box((x + s * 0.156, 0.017, z), (0.406, 0.007, 0.052), cobalt, s * 0.619)
        for s in sides:
            x = s * 2.554
            box((x, 0.093, z), (0.25, 0.248, 0.976), cobalt)
            box((x, 0.219, z), (0.25, 0.038, 0.976), ice[1])
            if i == 1:
                shaft((x, 0, z), (x, 0.668, z), 0.221, cobalt, 8, 0.16)
                gem((x, 0.895, z), 0.177, 0.438, silk)
    bake("RuneRoad")

    for i in range(7):
        p = radial(i * 2.4) * u(0.327, 1.129) - up * 0.227
        q = p + up * u(0.481, 2.914) + radial(i * 2.4) * 0.333
        shaft(p, q, 0.491, pick(["557d9e", "6b729b", "4684a9"]), 5, 0.314)
        shaft(q, q + up * u(0.183, 0.523), 0.314, pick(ice), 5, 0.037)
    for i in range(3):
        oval(radial(i * 2.4) * 1.08, 0.723, 0.274, 0.653, ice[1])
    bake("IceFloe")


def bell(p, r):
    # Share the rings of the bell so changes in taper have no internal caps.
    ring = [p + radial(i * tau / 12) * 0.31 * r for i in range(12)]
    face(bronze, *ring)
    for height, w in [
        (0.137, 0.672),
        (0.473, 0.741),
        (0.772, 0.847),
        (0.923, 1.076),
        (0.998, 1.077),
    ]:
        q = p - up * height * r
        lower = [q + radial(i * tau / 12) * w * r for i in range(12)]
        for i in range(12):
            face(
                bronze if height < 0.92 else gold,
                ring[i - 1],
                ring[i],
                lower[i],
                lower[i - 1],
            )
        ring = lower
    face(gold, *reversed(ring))
    shaft(q, q - up * 0.013, r * 0.944, night, 12)
    gem(q - up * 0.081 * r, 0.176 * r, 0.184 * r, gold)


def cloister():
    for s in sides:
        x = s * 2.845
        masonry_strip(
            (x, 0, 4.16), 2.74, 2.849, 7, ["ad916f", "bca783", "c6ae8f", "9a856b"]
        )
        for i in sides:
            a = x + i * 0.53
            arched((a, 0.699, 4.294), 0.461, 1.329, "713929", birch)
            bell(V((a, 2.189, 4.412)), 0.385)
            lantern((a, 1.127, 4.482), wax)
        for j in [-1, 0, 1]:
            a = x + j * 1.249
            shaft((a, 0.187, 4.296), (a, 2.665, 4.296), 0.159, birch, 9, 0.122)
            for y in [0.084, 0.291, 2.54, 2.663]:
                shaft((a, y, 4.296), (a, y + 0.149, 4.296), 0.192, bronze, 9)
        box((x, 2.856, 4.281), (2.809, 0.213, 0.823), birch)
        box((x, 0.583, 4.345), (2.997, 0.169, 0.651), birch)
        for j in range(6):
            a = x + (j - 2.5) * 0.394
            box((a, 2.988, 4.492), (0.246, 0.267, 0.35), bronze)
        board((s * 1.712, 2.813, 4.475), (0, 3.862, 4.475), 0.25, 0.26, birch)
    bell(V((0, 3.705, 4.483)), 0.71)
    bake("Vespers")

    for i in range(6):
        d = radial(i * tau / 6)
        q = d * 0.789
        shaft(q, q + up * 0.294, 0.15, birch, 7)
        shaft(q + up * 0.294, q + up * 0.356, 0.148, bronze, 7, 0.183)
        gem(q + up * 0.483, 0.071, 0.202, wax)
    for h, r, color in [
        (0, 0.672, birch),
        (0.17, 0.481, bronze),
        (0.269, 0.361, birch),
        (0.94, 0.437, bronze),
    ]:
        shaft((0, h, 0), (0, h + 0.166, 0), r, color, 10)
    shaft((0, 0.316, 0), (0, 1.038, 0), 0.371, birch, 9, 0.264)
    shaft((0, 1.07, 0), (0, 1.402, 0), 0.316, bronze, 10, 0.745)
    shaft((0, 1.399, 0), (0, 1.442, 0), 0.751, gold, 10)
    for i in range(9):
        p = radial(i * 2.4) * u(0.01, 0.444) + up * 1.44
        shaft(
            p,
            p + up * u(0.376, 0.892) + right * 0.118,
            0.19,
            pick(["ff6b18", wax, light]),
            5,
            0.009,
        )
    bake("Votive")

    for i in range(3):
        z = i - 1.0
        for x in range(-2, 3):
            box(
                (x, -0.064, z),
                (0.987, 0.157, 0.983),
                pick(["a69478", "b49871", "978a77"]),
            )
        for s in sides:
            x = s * 2.533
            shaft((x, -0.701, z), (x, 0.685, z), 0.129, birch, 7, 0.091)
            shaft((x, 0.074, z), (x, 0.24, z), 0.19, bronze, 7)
            shaft((x, 0.542, z), (x, 0.702, z), 0.129, bronze, 7, 0.184)
            box((s * 1.723, 0.017, z), (0.103, 0.007, 0.997), bronze)
            if i == 1:
                lantern((x, 1.086, z), wax)
    for s in sides:
        box((s * 2.54, 0.713, 0), (0.306, 0.117, 3), birch)
    medallion_floor = up * 0.021
    for r in [0.67, 0.832]:
        for i in range(18):
            a = radial(i * tau / 18)
            b = radial((i + 1) * tau / 18)
            face(
                steel,
                medallion_floor + a * r,
                medallion_floor + a * (r + 0.043),
                medallion_floor + b * (r + 0.043),
                medallion_floor + b * r,
            )
    bake("PilgrimSpan")

    # Fractured arch at high-water mark, scavenged coping laid at its foot.
    for s in sides:
        x = s * 0.981
        h = 2.217 if s == 1 else 0.824
        shaft((x, -0.54, 0), (x, h, 0), 0.302, pick(smooth), 9, 0.214)
        for y in [0.021, h - 0.192]:
            shaft((x, y, 0), (x, y + 0.163, 0), 0.329, bronze, 9)
    for i in range(5):
        a = (i + 0.5) * 0.276
        box((cos(a), 2.219 + sin(a), 0), (0.354, 0.308, 0.497), pick(smooth), 0, a)
    for j in range(8):
        p = radial(2.4 * j) * 0.925 - up * 0.146
        box(p, (0.658, 0.628, 0.572), pick(smooth), j * 0.34, j * 0.495)
    vine((0.486, 3.065, 0.281), 1.239)
    bake("SunkArch")


def build():
    ropes()
    quarry()
    rain()
    watch()
    winter()
    cloister()

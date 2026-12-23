"""Harbour mechanisms used in the Ninth Lock. Built by buried.py."""

from math import cos, sin, tau

from region import V, bake, box, gem, radial, shaft, up

iron = "334152"
brass = "c38943"
bright = "f3cd70"
teal = "187678"
plank = "96532c"
rope = "e7b56f"
ivory = "ffedcb"


def wheel():
    # Eight turned spokes, a toothed brass capstan and a square iron axle.
    axle = V((0, 0, 1))
    shaft(-axle * 0.27, axle * 0.23, 0.18, iron, 8)
    shaft(axle * 0.23, axle * 0.26, 0.12, bright, 6)
    for n in range(16):
        t = n * tau / 16
        v = V((cos(t), sin(t), 0))
        q = V((cos(t + tau / 16), sin(t + tau / 16), 0))
        shaft(v * 0.71, q * 0.71, 0.092, plank)
        shaft(v * 0.69 + axle * 0.08, q * 0.69 + axle * 0.08, 0.024, bright, 4)
        shaft(v * 0.51, q * 0.51, 0.059, brass)
        if n % 2 == 0:
            shaft(v * 0.14, v, 0.057, brass, 6, 0.039)
            shaft(v * 0.81, v * 0.966, 0.059, iron, 7, 0.083)
            shaft(v * 0.966, v, 0.084, bright, 7)
    bake("LockWheel")
    for h, radius, tint in [(0, 0.98, iron), (0.028, 0.9, brass), (0.056, 0.81, teal)]:
        shaft(up * h, up * (h + 0.034), radius, tint, 12)
    for n in range(12):
        a = tau * n / 12
        d = radial(a)
        shaft(d * 0.855 + up * 0.062, d * 0.855 + up * 0.085, 0.041, bright, 6)
        if n % 3 == 0:
            shaft(d * 0.15 + up * 0.093, d * 0.72 + up * 0.093, 0.052, ivory, 4, 0.012)
    bake("Treadle")


def launch():
    # Flat-bottomed relief boat. A copper sled keeps it off the flagstones.
    for side in (-1, 1):
        last = None
        for j, width in enumerate([0.23, 0.57, 0.73, 0.74, 0.73, 0.59, 0.23]):
            bow = abs(j - 3) ** 3 * 0.007
            v = V((side * width, bow, (j - 3) * 0.51))
            if last is not None:
                for h, tint in enumerate([plank, teal, teal, brass]):
                    dy = 0.208 + 0.132 * h
                    scale = 0.77 + 0.08 * h
                    p = V((v.x * scale, v.y + dy, v.z))
                    q = V((last.x * scale, last.y + dy, last.z))
                    shaft(p, q, 0.082, tint, 5)
            last = v
            if j % 2 == 0:
                shaft(v + up * 0.18, v + up * 0.705, 0.047, brass, 6)
                shaft(v + up * 0.66, -V((v.x, -v.y, -v.z)) + up * 0.66, 0.074, plank, 5)
        box((side * 0.3, 0.096, 0), (0.109, 0.16, 2.31), brass)
    box((0, 0.22, 0), (1.03, 0.17, 2.36), iron)
    for side in (-1, 1):
        box((0, 0.574, side * 1.521), (0.434, 0.573, 0.085), brass)
        box((0, 0.477, side * 0.745), (1.19, 0.367, 0.67), "b47139")
        for x in (-0.39, 0.39):
            box((x, 0.531, side * 0.745), (0.093, 0.472, 0.71), iron)
        for y in (0.79, 0.91):
            shaft((-0.49, y, side * 0.757), (0.49, y, side * 0.757), 0.107, ivory, 8)
        shaft((0, 0.727, side * 1.5), (0, 1.07, side * 1.5), 0.067, iron)
        gem((0, 1.16, side * 1.5), 0.129, 0.24, bright)
    shaft(up * 0.555, up * 1.95, 0.063, brass)
    for i in range(5):
        box(
            (0.126 * (i + 1), 1.68 + 0.03 * sin(2 * i), 0.052 * cos(i)),
            (0.139, 0.376 - 0.062 * i, 0.055),
            ivory,
        )
    bake("Lifeboat")


def desk():
    for sign in (-1, 1):
        for end in (-1, 1):
            box((0.786 * sign, 0.462, 0.408 * end), (0.103, 0.924, 0.103), iron)
            box((0.786 * sign, 0.09, 0.408 * end), (0.154, 0.17, 0.154), brass)
    box((0, 0.842, 0), (1.989, 0.145, 1.179), plank)
    box((0, 0.946, 0), (2.032, 0.062, 1.201), brass)
    box((0, 0.991, 0), (1.86, 0.036, 1.087), teal)
    box((0, 1.031, 0), (1.218, 0.022, 0.783), ivory, 0.131)
    for i in (-1, 1):
        shaft((i * 0.629, 1.064, -0.426), (i * 0.629, 1.064, 0.428), 0.069, rope, 8)
        for j in range(3):
            box((i * 0.252, 1.046, (j - 1) * 0.147), (0.445, 0.015, 0.041), iron, 0.131)
        for j in (0, 1):
            shaft(
                (i * 0.811, 1, 0.241 * j),
                (i * 0.811, 1.119 + j * 0.2, 0.241 * j),
                0.086,
                ivory,
            )
            gem((i * 0.811, 1.181 + j * 0.2, 0.241 * j), 0.046, 0.139, bright)
    bake("Manifest")


def gantry():
    for sign in (-1, 1):
        for z in (-0.225, 0.225):
            box((sign * 1.436, 1.541, z), (0.237, 3.082, 0.213), plank)
            for h in (0.158, 0.423, 2.421, 2.99):
                box((sign * 1.436, h, z), (0.315, 0.132, 0.296), brass)
        for j in range(8):
            y = 0.179 + j * 0.341
            box(
                (sign * 1.011, y, 0),
                (0.069 if j % 2 else 0.162, 0.4, 0.066),
                iron if j % 2 else brass,
            )
        shaft((sign * 1.457, 1.856, 0), (sign * 0.502, 2.98, 0), 0.126, brass)
        shaft(
            (sign * 1.019, 2.732, -0.259), (sign * 1.019, 2.732, 0.34), 0.326, iron, 12
        )
        shaft(
            (sign * 1.019, 2.732, 0.34), (sign * 1.019, 2.732, 0.387), 0.176, bright, 8
        )
    box((0, 3.117, 0), (3.626, 0.194, 0.732), iron)
    box((0, 3.222, 0), (3.728, 0.047, 0.771), bright)
    box((0, 2.821, 0), (1.078, 0.525, 0.272), teal)
    gem((0, 2.823, 0.184), 0.18, 0.316, bright)
    bake("LockGate")


def ward_frames():
    for ward, tint, facets in [
        ("Hoist", "852e1c", 8),
        ("Remedy", "07505c", 14),
        ("Ledger", "412249", 6),
    ]:
        for side in [-1, 1]:
            shaft((side * 0.41, 0.69, 0), (side * 0.41, 1.64, -0.27), 0.04, iron)
            for h in (0.96, 1.1, 1.24):
                shaft((side * 0.41, h, -0.14), (side * 0.41, h + 0.08, -0.15), 0.07, brass)
        for depth, radius, color in [
            (-0.09, 1.02, iron),
            (-0.045, 0.978, brass),
            (0.0, 0.924, bright),
            (0.03, 0.883, tint),
        ]:
            shaft((0, 0, depth), (0, 0, depth + 0.048), radius, color, facets)
        for i in range(facets):
            t = (i + 0.5) * tau / facets
            gem((0.777 * cos(t), 0.777 * sin(t), 0.08), 0.03, 0.043, bright, 4)
        if ward == "Hoist":
            for i in range(8):
                a = i * tau / 8
                box((cos(a), sin(a), -0.055), (0.25, 0.24, 0.18), brass, 0, a)
            shaft((0, 0.38, 0.08), (0, 0.38, 0.19), 0.273, iron, 12)
            shaft((0, 0.38, 0.19), (0, 0.38, 0.25), 0.189, bright, 12)
            shaft((0, 0.38, 0.25), (0, 0.38, 0.29), 0.08, iron, 8)
            hook = [(0, 0.18), (0, 0.0), (0.215, -0.14), (0.24, -0.35), (0.1, -0.51),
                    (-0.13, -0.51), (-0.285, -0.34), (-0.32, -0.1)]
            for i, ((x, y), (u, v)) in enumerate(zip(hook, hook[1:])):
                shaft((x, y, 0.16), (u, v, 0.16), 0.088, ivory, 7, 0.012 if i == 6 else 0.088)
                gem((x, y, 0.16), 0.09, 0.09, ivory)
        elif ward == "Remedy":
            gem((0, -0.16, 0.145), 0.43, 0.51, "40dbc3", 10)
            shaft((0, -0.13, 0.14), (0, 0.18, 0.14), 0.435, "b1ffdb", 10, 0.153)
            shaft((0, 0.16, 0.14), (0, 0.47, 0.14), 0.14, ivory)
            shaft((0, 0.42, 0.14), (0, 0.51, 0.14), 0.207, bright)
            shaft((0, 0.51, 0.14), (0, 0.61, 0.14), 0.119, plank)
            for side in [-1, 1]:
                for x, y, angle in [(0.52, 0.18, 0.83), (0.37, 0.34, 1.28)]:
                    box((side * x, y, 0.136), (0.28, 0.1, 0.09), "87cb65", 0, side * angle)
        else:
            for side in [-1, 1]:
                box((side * 0.31, -0.06, 0.125), (0.65, 0.79, 0.1), brass, 0, side * 0.18)
                box((side * 0.29, -0.01, 0.21), (0.56, 0.69, 0.095), ivory, 0, side * 0.18)
                for line in range(4):
                    box((side * 0.29, 0.182 - line * 0.123, 0.265), (0.38, 0.037, 0.024), iron, 0, side * 0.18)
            box((0, -0.055, 0.267), (0.066, 0.75, 0.065), brass)
            box((-0.125, -0.394, 0.27), (0.094, 0.36, 0.04), "ae2933")
        bake("Lock" + ward)


def build():
    wheel()
    desk()
    launch()
    gantry()
    ward_frames()

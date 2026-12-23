"""Facade and landscape pieces, in Godot metres. Local +Z faces the street.

These builders write directly to region.geometry. The caller bakes each whole
building once so its trim, greenery and glass all share one instance batch.
"""

from math import atan2, cos, pi, sin, tau

from region import (
    V,
    bark,
    blade,
    box,
    brass,
    face,
    gem,
    leaf,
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

right = V((1, 0, 0))
front = V((0, 0, 1))
night = "26212b"
light = "ffe191"
aqua = "80f2ed"
gold = "dba355"
verdigris = "32706c"
oxide = "995733"
bronze = "a9703e"
smooth = ["7d7567", "695f54", "8d7e6c", "615b54", "847463"]
clay = ["794434", "974735", "ae5637", "a34835", "723e31"]
pine = ["324440", "38473c", "415944", "2b3835", "465846"]
ice = ["a9bfdf", "ccd9ee", "7b93b8", "97b7cd"]
petals = ["b64362", "e27884", "eba195", "a52f55", "f9c99d"]


def tone(color, factor):
    return "".join(f"{min(250, int(i * factor)):02x}" for i in bytes.fromhex(color))


def board(a, b, w, d, c):
    a, b = V(a), V(b)
    delta = b - a
    box((a + b) / 2, (delta.length, w, d), c, 0, atan2(delta.y, delta.x))


def band(p, r, width, c, n=16, normal=front, start=0, end=tau):
    p = V(p)
    along = up.cross(normal)
    other = normal.cross(along)

    def ray(i):
        t = start + (end - start) * i / n
        return along * cos(t) + other * sin(t)

    a = ray(0)
    for i in range(1, n + 1):
        b = ray(i)
        face(c, p + a * r, p + b * r, p + b * (r - width), p + a * (r - width))
        a = b


def medallion(p, r, c, spokes=8, normal=front):
    p = V(p)
    shaft(p - normal * 0.12, p, r, night, 24)
    shaft(p, p + normal * 0.012, r * 0.9, c, 24)
    band(p + normal * 0.024, r, 0.066, brass, 24, normal)
    band(p + normal * 0.028, r * 0.32, 0.042, night, 16, normal)
    for i in range(spokes):
        t = i * tau / spokes
        d = up * cos(t) + up.cross(normal) * sin(t)
        center = p + normal * 0.035
        shaft(center + d * (r * 0.28), center + d * r, 0.022, night, 4)
        if spokes <= 8:
            band(center + d * (r * 0.61), r * 0.222, 0.025, night, 8, normal)


def vine(p, length, flower=None, drift=0, colors=leaf, frond=None):
    p = V(p)
    steps = max(3, int(length * 7))
    for i in range(steps):
        q = p + V((drift / steps + u(-0.067, 0.067), -length / steps, u(-0.042, 0.042)))
        shaft(p, q, 0.013, pick(bark), 3)
        for s in (-1, 1):
            v = V((s * u(0.069, 0.211), u(-0.18, 0.034), u(-0.057, 0.094)))
            w = v.cross(front) * 0.47
            mid = q + v * 0.337 + front * 0.038
            c = pick(colors)
            if frond:
                frond(q, v, w, c)
                continue
            face(c, q, mid - w, q + v)
            face(tone(c, 1.29), q, q + v, mid + w)
        if flower and i % 3 == 0:
            bloom(q + front * 0.087, u(0.068, 0.102), pick(flower))
        p = q


def bloom(p, r, c):
    for k in range(5):
        d = right * cos(k * tau / 5) + up * sin(k * tau / 5)
        blade(p, d * r + front * 0.037, d.cross(front) * r * 0.4, c)
    gem(p + front * 0.051, r * 0.31, r * 0.31, gold, 4)


def masonry_strip(p, width, height, rows, colors=smooth, normal=front):
    """Cut back mortar joints, varying coursing and exposed upper edges."""
    p = V(p)
    horiz = up.cross(normal)
    h = height / rows
    for j in range(rows):
        left = -width / 2
        while left < width / 2 - 0.001:
            stop = min(width / 2, left + u(1.22, 2.7) * h)
            if stop > width / 2 - h:
                stop = width / 2
            a, b = left + 0.007, stop - 0.007
            c = pick(colors)
            y = j * h + 0.006
            top = (j + 1) * h - 0.006
            shape = [
                (a, y),
                (b, y),
                (b, top - 0.037),
                (b - 0.035, top),
                (a + 0.039, top),
                (a, top - 0.025),
            ]
            outer = [p + up * t + horiz * x for x, t in shape]
            center = p + up * ((top + y) / 2) + horiz * ((a + b) / 2)
            depth = u(0.022, 0.057)
            inner = [v.lerp(center, 0.102) + normal * depth for v in outer]
            face(c, *inner)
            for k in range(6):
                face(
                    tone(c, 1.28 if k in (3, 4) else 0.66),
                    inner[k - 1],
                    inner[k],
                    outer[k],
                    outer[k - 1],
                )
            left = stop


def arched(p, r, h, c, trim=brass, door=False, normal=front):
    """Round-headed arcade in a local facade plane. The origin is the sill."""
    p = V(p)
    tangent = up.cross(normal)
    yaw = atan2(tangent.z, tangent.x)
    o = p + up * h
    face(c, p - tangent * r, p + tangent * r, o + tangent * r, o - tangent * r)
    arch = [
        o + (tangent * cos(i * pi / 12) + up * sin(i * pi / 12)) * r for i in range(13)
    ]
    face(warm if door else c, *arch)
    for side in (-1, 1):
        box(
            p + tangent * side * (r + 0.038) + up * h * 0.5,
            (0.091, h + 0.066, 0.125),
            trim,
            yaw,
        )
    for i in range(12):
        a, b = arch[i], arch[i + 1]
        shaft(a, b, 0.068, trim, 5)
        if i % 3 == 0:
            shaft(o + normal * 0.031, a + normal * 0.031, 0.02, night, 4)
    for y in (0, h):
        box(p + up * y + normal * 0.034, (2 * r + 0.27, 0.086, 0.151), trim, yaw)
    if door:
        for j in range(7):
            box(
                p + tangent * (j - 3) * r * 2 / 7 + up * h / 2 + normal * 0.031,
                (r * 2 / 7 - 0.008, h, 0.051),
                pick(oak),
                yaw,
            )
        for y in (0.23, h - 0.23):
            box(p + up * y + normal * 0.077, (r * 2.07, 0.077, 0.064), steel, yaw)
            for t in (-0.75, 0.75):
                gem(
                    p + tangent * t * r + up * y + normal * 0.118,
                    0.028,
                    0.031,
                    brass,
                    4,
                )
        band(
            p + tangent * 0.31 + up * 0.76 + normal * 0.102,
            0.091,
            0.023,
            gold,
            10,
            normal,
        )
    else:
        for i in (-1, 1):
            box(
                p + tangent * i * (r / 3) + up * (h / 2) + normal * 0.025,
                (0.043, h, 0.047),
                night,
                yaw,
            )
            box(
                p + up * (0.5 + i / 6) * h + normal * 0.027,
                (2 * r, 0.033, 0.058),
                night,
                yaw,
            )


def lantern(p, c=light):
    p = V(p)
    shaft(p - up * 0.21, p + up * 0.21, 0.158, c, 6, 0.19)
    for y, r, t in [(-0.29, 0.116, 0.212), (0.182, 0.25, 0.094)]:
        shaft(p + up * y, p + up * (y + 0.13), r, steel, 6, t)
    for i in range(6):
        d = radial(i * tau / 6)
        shaft(p + d * 0.168 - up * 0.21, p + d * 0.201 + up * 0.194, 0.016, brass, 4)
    gem(p + up * 0.34, 0.061, 0.099, gold)


def gable(width, depth, h, rise, colors, peak=0, fill="a37d55"):
    """Individual overlapping slate courses with chipped, staggered tails."""
    r = width / 2
    for side in (-1, 1):
        z = side * (depth / 2 - 0.263)
        face(fill, (-r + 0.247, h, z), (r - 0.247, h, z), (peak, h + rise, z))
        d = V((side * r - peak, -rise, 0))
        normal = V((side * rise, abs(d.x), 0)).normalized()
        a = V((peak, h + rise, 0))
        face(
            night,
            a + front * depth / 2,
            a - front * depth / 2,
            a + d - front * depth / 2,
            a + d + front * depth / 2,
        )
        for i in range(9):
            steps = 12
            for j in range(steps):
                p = (
                    a
                    + d * ((i + 1) / 9)
                    + front * ((j - 5.5 + (i % 2) * 0.33) * depth / steps)
                    + normal * u(0.065, 0.086)
                )
                w = front * depth * 0.491 / steps
                outer = p + d * u(0.006, 0.021)
                c = pick(colors)
                l, rim = outer - w * 0.79, outer + w * 0.79
                face(
                    c,
                    p - d * 0.132 - w - normal * 0.046,
                    p - w,
                    l,
                    rim,
                    p + w,
                    p - d * 0.132 + w - normal * 0.046,
                )
                face(tone(c, 0.48), l, rim, rim - normal * 0.064, l - normal * 0.064)
                face(tone(c, 1.38), l, rim, rim - d * 0.01 + normal * 0.002)
        for sign in (-1, 1):
            start = a + front * (depth * 0.5 + 0.05) * sign
            board(start, start + d, 0.234, 0.155, pick(bark))
            for k in (0.13, 0.58, 0.938):
                board(start + d * k, start + d * (k + 0.026), 0.25, 0.18, brass)
        box((side * r, h - 0.054, 0), (0.158, 0.196, depth + 0.18), pick(oak))
    for j in range(11):
        p = V((peak, h + rise + 0.056, (j - 5) * depth / 11))
        shaft(
            p - front * depth / 21,
            p + front * depth / 21,
            0.179,
            pick(colors),
            8,
            0.211,
        )


def tiles(p, r, h, rows, colors, flare=1):
    """Shingled cone. Each course flares at the lip and overlaps its neighbor."""
    p = V(p)
    for j in range(rows):
        low = j / rows
        high = (j + 1) / rows
        radius = r * (1 - low) ** flare
        top = r * (1 - high) ** flare
        n = max(8, round(radius * 11))
        a = p + up * h * low
        b = p + up * h * high
        shaft(a, b, radius, night, n, max(0.028, top))
        for k in range(n):
            t = tau * (k + (j % 2) * 0.5) / n
            u0, u1 = radial(t), radial(t + tau / n)
            q = a - up * u(0.019, 0.069)
            l = q + u0 * (radius + 0.105)
            m = q + u1 * (radius + 0.105)
            c = pick(colors)
            face(c, l, m, b + u1 * (top + 0.081), b + u0 * (top + 0.081))
            face(tone(c, 0.53), l, m, m - u1 * 0.094, l - u0 * 0.094)
            face(tone(c, 1.33), l, m, m + up * 0.014 - u1 * 0.015)


def scaffolding(x, z, rise, w):
    for side in (-1, 1):
        for depth in (-1, 1):
            p = V((x + side * w, 0, z + depth * w))
            shaft(p - up * 0.76, p + up * rise, 0.153, pick(oak), 7)
            for h in (0.14, rise - 0.31):
                shaft(p + up * h, p + up * (h + 0.127), 0.178, steel, 7)
            shaft(
                p + up * rise,
                p + up * (rise * 0.5) - right * side * w,
                0.071,
                pick(bark),
                6,
            )


def weirhouse():
    # An open, iron-bound waterwheel occupies the entire front bay.
    box((0, 1.37, 0), (4.51, 3.14, 3.34), "c19866")
    gable(5.24, 4.02, 2.97, 2.06, slate)
    masonry_strip((0, 0, 1.68), 4.56, 0.762, 3)
    for x in (-2.22, -1.17, 0, 1.17, 2.22):
        box((x, 1.791, 1.707), (0.139, 2.31, 0.154), pick(bark))
    for y in (0.76, 2.88):
        box((0, y, 1.697), (4.699, 0.167, 0.195), pick(bark))
    for s in (-1, 1):
        masonry_strip((2.267 * s, 0, 0), 3.4, 0.72, 3, normal=right * s)
        for y in (0.76, 2.88):
            box((s * 2.258, y, 0), (0.148, 0.162, 3.55), pick(bark))
        board((0, 4.96, 1.821), (s * 2.31, 2.877, 1.821), 0.15, 0.165, pick(oak))
        board((0, 2.91, 1.818), (s * 1.44, 3.68, 1.818), 0.117, 0.142, pick(bark))
        for i in range(5):
            vine((s * u(1.72, 2.4), 2.974, 1.972), u(0.42, 1.64), petals, s * 0.13)
        arched((s * 2.272, 0.91, 0.4), 0.44, 1.18, light, pick(bark), normal=right * s)
        arched((s * 1.706, 0.918, 1.712), 0.33, 1.01, warm, pick(bark))
        for j in range(7):
            box((s * 2.269, 1.78, (j - 3) * 0.532), (0.106, 2.24, 0.088), pick(oak))
    medallion((0, 3.794, 1.966), 0.542, warm)
    shaft((0, 1.41, 1.65), (0, 1.41, 2.36), 0.31, steel, 12)
    for j in range(10):
        masonry_strip((1.39, 3.38 + j * 0.212, -0.34), 0.649, 0.212, 1, clay)
    box((1.39, 4.38, -0.682), (0.644, 2.235, 0.663), "744636")
    for y in (5.16, 5.53):
        box((1.39, y, -0.66), (0.791, 0.127, 0.786), steel)
    for x in (1.23, 1.58):
        shaft((x, 5.58, -0.66), (x, 5.93, -0.66), 0.148, oxide, 8, 0.11)
        shaft((x, 5.85, -0.66), (x, 5.99, -0.66), 0.162, "a05c3c", 8)


def paddle():
    # Axle centered at height 1.41 by region.gd. Old ferrymen use a carved
    # brass cog on the outward hub and the names of families on brass tags.
    for z in (-0.334, 0.334):
        band((0, 0, z), 1.727, 0.128, "422725", 32)
        band((0, 0, z + 0.01), 1.608, 0.046, night, 32)
        band((0, 0, z + 0.018), 1.703, 0.028, brass, 32)
        for i in range(16):
            t = i * tau / 16
            d = V((cos(t), sin(t), 0))
            p = d * 1.57 + front * z
            box(p, (0.37, 0.093, 0.076), pick(oak), pitch=t)
            gem(p + d * 0.13 + front * 0.083, 0.037, 0.046, gold, 5)
    for k in range(16):
        t = k * tau / 16
        d = V((cos(t), sin(t), 0))
        box(d * 1.93, (0.049, 0.149, 0.82), night, pitch=t)
        box(d * 0.476 + front * 0.441, (0.208, 0.09, 0.074), oxide, pitch=t)
    for r, z, c in [
        (0.514, 0.421, night),
        (0.426, 0.464, bronze),
        (0.367, 0.515, steel),
        (0.243, 0.578, brass),
    ]:
        shaft(front * (z - 0.096), front * z, r, c, 16)
    band((0, 0, 0.529), 0.311, 0.036, gold)
    for j in range(8):
        t = j * tau / 8
        gem((0.381 * cos(t), 0.381 * sin(t), 0.479), 0.04, 0.047, brass, 5)


def watch():
    for j in range(12):
        d = radial(j * tau / 12)
        e = radial((j + 1) * tau / 12)
        shaft(d * 1.67 + up * 3.43, d * 2.12 + up * 4.22, 0.087, pick(bark), 5)
        if j % 2 == 0:
            shaft(d * 2.04 + up * 4.38, e * 2.04 + up * 4.86, 0.028, pick(oak), 4)
            shaft(e * 2.04 + up * 4.38, d * 2.04 + up * 4.86, 0.028, pick(oak), 4)
        for y in (4.344, 4.765, 5.126, 5.537):
            shaft(d * 0.859 + up * y, e * 0.859 + up * y, 0.037, steel, 4)
        shaft(d * 0.864 + up * 4.31, d * 0.864 + up * 5.77, 0.043, night, 5)
        if j % 3:
            vine(d * 2.121 + up * 4.29, u(0.615, 1.919))
    arched((0, 0.09, 2.055), 0.66, 1.32, night, pick(bark), True)
    tiles(up * 5.764, 2.24, 2.44, 8, slate)
    for s in (-1, 1):
        p = V((s * 1.15, 2.12, 1.55))
        lantern(p)
        shaft(p + up * 0.35, p + up * 1.91, 0.018, brass, 4)


def kiln_roof():
    for row in range(7):
        radius = 2.464 * (1 - row / 7)
        count = max(8, round(radius * 11))
        pitch = tau / count
        y = 2.234 + row * 0.33
        for slot in range(count):
            angle = (slot + 0.5 * (row % 2)) * pitch
            overhang = u(0.019, 0.069)
            color = pick(clay)
            soot = 1.12 - 0.085 * row
            crown = radial(angle)
            edge = []
            inset = []
            for offset, rise in ((-0.49, 0), (-0.26, 0.064), (0.1, 0.028), (0.49, 0)):
                ray = radial(angle + pitch * offset)
                lip = overhang + 0.047 * (1 - abs(offset) * 2)
                edge.append(ray * (radius + 0.079 + lip) + up * (y - lip + rise))
                inset.append(ray * (radius - 0.388) + up * (y + 0.38 + rise * 0.52))
            for j in range(3):
                a, b = edge[j : j + 2]
                shadow = tone(color, soot * 0.48)
                glaze = tone(color, soot * (1.22 if j == 0 else 1))
                face((glaze, shadow, shadow, glaze), a, inset[j], inset[j + 1], b)
                bevel = (up + crown) * 0.052
                face((glaze, glaze, shadow, shadow), a, b, b - bevel, a - bevel)
    for i in range(6):
        ray = radial(i * tau / 6)
        for j in range(6):
            base = ray * (2.59 - j * 0.352) + up * (2.28 + j * 0.33)
            end = base - ray * 0.39 + up * 0.37
            shaft(base, end, 0.085, "83442e", 7, 0.052)
            shaft(base, base.lerp(end, 0.085), 0.093, bronze, 7)
        gem(ray * 2.59 + up * 2.28, 0.122, 0.182, bronze, 6)


def kiln_portal():
    center = up * 1.13
    for side in (-1, 1):
        for course in range(4):
            box(
                (side * 0.932, 0.19 + course * 0.268, 1.84),
                (0.222, 0.258, 0.72),
                clay[(course * 3 + side) % len(clay)],
            )
    for i in range(13):
        key = i == 6
        outer = 1.105 if key else 1.045
        depth = 2.237 if key else 2.202
        a = pi * i / 13 + 0.005
        b = pi * (i + 1) / 13 - 0.005
        color = "ce8858" if key else clay[i * 3 % len(clay)]
        previous = []
        for z, inset in [(1.46, 0), (depth - 0.016, 0), (depth, 0.014)]:
            start, end = a + inset, b - inset
            ring = [
                center + front * z + (right * cos(t) + up * sin(t)) * radius
                for t, radius in [
                    (start, 0.81 + inset),
                    (start, outer - inset),
                    (end, outer - inset),
                    (end, 0.81 + inset),
                ]
            ]
            if previous:
                for j in range(4):
                    shade = 1.12 if inset else (0.47 if j == 0 else 0.78)
                    face(tone(color, shade), previous[j - 1], previous[j], ring[j], ring[j - 1])
            else:
                face(night, *reversed(ring))
            previous = ring
        face(color, *previous)


def kiln():
    kiln_roof()
    for j in range(12):
        t = (j + 0.5) * tau / 12
        d = radial(t)
        if d.z > 0.81:
            continue
        # Heat-stained radial arches, small ember inspection windows.
        arched(
            d * 1.958 + up * 0.54,
            0.255,
            0.73,
            pick([warm, "ec702b", "f38c37"]),
            night,
            normal=d,
        )
    for i in range(4):
        y = i * 0.297 + 0.031
        for j in range(18):
            t = (j + i * 0.5) * tau / 18
            a, b = radial(t), radial(t + tau / 18)
            p = a * 2.035 + up * y
            q = b * 2.035 + up * y
            face(pick(clay), p, q, q + up * 0.278, p + up * 0.278)
            face(
                "432632",
                p + up * 0.278,
                q + up * 0.278,
                q + up * 0.278 - b * 0.08,
                p + up * 0.278 - a * 0.08,
            )
    kiln_portal()
    arched((0, 0.064, 2.178), 0.782, 1.066, "f88532", night)
    for i in range(7):
        shaft(
            ((i - 3) * 0.186, 0.072, 2.254),
            ((i - 3) * 0.186, 1.184, 2.254),
            0.036,
            steel,
            5,
        )
    for y in (0.28, 0.941, 2.145, 4.667):
        r = 2.082 - y * 0.044 if y < 3 else 0.687
        shaft(up * y, up * (y + 0.106), r, steel, 24)
        shaft(up * (y + 0.083), up * (y + 0.116), r + 0.012, bronze, 24)
    for i in range(8):
        d = radial(i * tau / 8) * 0.531
        shaft(d + up * 4.666, d + up * 5.292, 0.056, steel, 5)
    shaft(up * 5.236, up * 5.571, 0.813, night, 12, 0.194)
    gem(up * 5.06, 0.35, 0.413, warm)


def mothertree():
    # An orchard survivor split by heat. Its three molten roots are braced
    # by metalwork, and the living shoots sprout incandescent fruit again.
    shaft(up * -0.48, up * 0.35, 2.28, night, 12, 1.94)
    for j in range(14):
        d = radial(j * tau / 14)
        a = d * 1.811 - up * 0.61
        b = d * 1.978 + up * u(0.45, 1.031)
        shaft(a, b, 0.384, pick(slate), 6, 0.297)
        if j % 2:
            gem(b, 0.134, 0.233, warm)
    for j in range(9):
        d = radial(j * tau / 9)
        p = d * 1.807 + up * 0.402
        q = d * 0.59 + up * 1.027
        r = d * 0.47 + up * (3.14 + 0.51 * sin(j))
        mid = d * u(1.38, 2.018) + up * u(3.34, 4.662)
        end = mid + d * 0.533 + up * u(0.86, 1.74)
        for a, b, w, tip in [
            (p, q, 0.388, 0.441),
            (q, r, 0.418, 0.27),
            (r, mid, 0.293, 0.16),
            (mid, end, 0.165, 0.08),
        ]:
            shaft(a, b, w, pick(["432532", "2b2130", "40262a"]), 7, tip)
            if j % 3 == 1:
                shaft(a + d * w * 0.903, b + d * tip, 0.062, warm, 5, 0.024)
        for k in range(5):
            t = end + radial(k * 2.39) * u(0.52, 0.98) + up * u(-0.689, 0.86)
            shaft(end - up * 0.44, t, 0.071, pick(bark), 5, 0.032)
            for i in range(16):
                a = radial(i * 2.4)
                blade(
                    t,
                    a * u(0.311, 0.793) + up * u(-0.334, 0.537),
                    a.cross(up) * 0.137,
                    pick(["8b2122", "a03724", "e55722", "ca3821", "d37c25"]),
                )
            if k % 2:
                shaft(t, t - up * 0.365, 0.016, pick(oak), 4)
                gem(t - up * 0.466, 0.142, 0.182, warm)
    for y in (1.528, 2.235):
        shaft(up * y, up * (y + 0.151), 0.935, bronze, 12)
        shaft(up * (y + 0.068), up * (y + 0.094), 0.946, gold, 12)


def bower():
    tiles(up * 2.377, 2.341, 2.19, 7, ["427864", "264e4b", "375e50", "396d62"])
    for i in range(12):
        d = radial((i + 0.5) * tau / 12)
        if d.z < 0.92:
            arched(
                d * 1.909 + up * 0.391,
                0.31,
                1.229,
                pick(["fecc85", "d99072", light]),
                verdigris,
                normal=d,
            )
        p = d * 2.481 + up * 2.536
        vine(p, u(0.391, 1.51), petals)
        if i % 2:
            bloom(p + front * 0.037, 0.199, pick(petals))
    arched((0, 0.094, 2.008), 0.544, 1.423, night, verdigris, True)
    for j in range(12):
        d = radial(j * tau / 12)
        blade(up * 4.346, d * 0.883 + up * 0.554, d.cross(up) * 0.352, pick(petals))
        shaft(up * 4.376, d * 0.276 + up * 5.042, 0.021, brass, 4)
        gem(d * 0.276 + up * 5.042, 0.06, 0.08, gold)
    for i in range(7):
        for side in (-1, 1):
            p = V((side * (0.771 + i * 0.145), 0.433, 1.804 - i * 0.115))
            shaft(p - up * 0.457, p, 0.127, pick(clay), 6, 0.162)
            bloom(p + up * 0.16, 0.162, pick(petals))
            for j in range(5):
                d = radial(j * 2.4)
                blade(
                    p, d * 0.243 + up * u(0.069, 0.261), d.cross(up) * 0.073, pick(leaf)
                )


def springhouse():
    # A roofless pumping station under a trellis of bent willow.
    for k in range(3):
        shaft(
            up * (-0.123 + k * 0.152),
            up * (0.036 + k * 0.152),
            2.586 - k * 0.201,
            pick(smooth),
            16,
        )
    for j in range(8):
        a = radial((j + 0.5) * tau / 8) * 2.071
        b = radial((j + 1.5) * tau / 8) * 2.071
        for y, r, h, c in [
            (0.313, 0.249, 0.391, smooth[2]),
            (0.61, 0.127, 2.591, verdigris),
            (2.68, 0.192, 0.163, gold),
        ]:
            shaft(a + up * y, a + up * (y + h), r, c, 8)
        p = a + up * 2.64
        for k in range(1, 11):
            t = k / 10
            q = a.lerp(b, t) + up * (2.64 + 0.857 * sin(pi * t))
            shaft(p, q, 0.064, brass, 5)
            if k % 3 == 1:
                vine(q, u(0.413, 1.174), petals)
            p = q
        shaft(a + up * 3.08, up * 5.31, 0.081, verdigris, 6)
        blade(
            up * 5.32,
            a * 1.22 - up * 1.846,
            a.cross(up) * 0.364,
            pick(["51967a", "3a806b", "326962"]),
        )
    for y, r in [(0.41, 1.336), (1.42, 0.739), (2.38, 0.449)]:
        shaft(up * y, up * (y + 0.426), r * 0.692, "d0a389", 14, r)
        shaft(up * (y + 0.391), up * (y + 0.456), r * 1.035, bronze, 14)
        shaft(up * (y + 0.431), up * (y + 0.463), r * 0.962, aqua, 14)
        if y > 1:
            for j in range(7):
                d = radial(j * tau / 7)
                shaft(
                    d * r + up * (y + 0.44),
                    d * r * 1.21 + up * (y - 0.583),
                    0.029,
                    "65ddd9",
                    4,
                )
    shaft(up * 0.344, up * 3.24, 0.146, verdigris, 8)
    gem(up * 3.376, 0.212, 0.364, aqua)
    gem(up * 5.44, 0.223, 0.342, gold)

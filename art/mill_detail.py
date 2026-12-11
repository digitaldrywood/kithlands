"""Detail pass for the Old Mill. Uses the local frame and batches in mill.py.

The valley shaders read linear vertex colors. Keep tiny reveals and cut edges
in the same mesh as the structure, reserving Lamplight for translucent panes.
"""

# ruff: noqa: F821
from math import atan2

z_axis = V((0, 0, 1))
front = V((0, -1, 0))
right = V((1, 0, 0))
bronze = "a86733"
gilt = "e2ac57"
lichen = ["53552a", "717234", "808746", "425532"]
iron = "28252a"


def exposed(c, k):
    return "".join(f"{min(255, round(n * k)):02x}" for n in bytes.fromhex(c))


def cut_board(a, b, width, depth, color):
    """Squared timber lying in the front plane, measured between end points."""
    p, q = V(a), V(b)
    d = q - p
    box((p + q) / 2, (width, depth, d.length), color, tilt=atan2(d.x, d.z))


def hoop(center, radius, thickness, depth, color, normal=front, segments=24):
    """Cast band with dark inner return and burnished outside edge."""
    o = V(center)
    a = z_axis.cross(normal)
    b = normal.cross(a)
    prev = None
    for i in range(segments + 1):
        t = tau * i / segments
        v = a * cos(t) + b * sin(t)
        p = o + v * radius
        q = p - v * thickness
        r = p - normal * depth
        s = q - normal * depth
        if prev is not None:
            p0, q0, r0, s0 = prev
            face(color, p0, p, q, q0)
            face(exposed(color, 1.23), r0, r, p, p0)
            face(exposed(color, 0.48), q0, q, s, s0)
        prev = p, q, r, s


def masonry_course(x, y, z, length, height, depth, palette):
    """Split-face ashlar, rough corners framing a recessed mortar bed."""
    start = x - length / 2
    end = x + length / 2
    while start < end - 0.001:
        stop = min(start + u(1.15, 2.45) * height, end)
        if end - stop < height * 1.1:
            stop = end
        w = (stop - start) / 2 - 0.005
        h = height / 2 - 0.005
        c = pick(palette)
        o = V(((start + stop) / 2, y, z))
        a, b, d = [], [], []
        inset = u(0.015, 0.035)
        for sx, sz in ((1, 1), (-1, 1), (-1, -1), (1, -1)):
            for j in (0, 1):
                dx = (w - j * u(0.014, 0.039)) * sx
                dz = (h - (1 - j) * u(0.014, 0.037)) * sz
                v = V((dx, 0, dz))
                a.append(o + v)
                b.append(o + v + front * (depth - inset))
                d.append(o + v * u(0.78, 0.95) + front * depth)
        for j in range(8):
            face(exposed(c, 0.7), a[j - 1], a[j], b[j], b[j - 1])
            face(
                exposed(c, 1.17 if j in (1, 2, 3) else 0.88),
                b[j - 1],
                b[j],
                d[j],
                d[j - 1],
            )
        face(c, *d)
        start = stop


def ivy(origin, height, trail):
    """A woody runner, then pairs of folded leaves on alternating petioles."""
    p = V(origin)
    n = int(height * 13)
    for i in range(n):
        q = p + V((trail / n + u(-0.044, 0.044), u(-0.013, 0.013), -height / n))
        prism(p, q, 0.014, "433625", 4, 0.011)
        for side in (-1, 1):
            o = q + front * u(0.014, 0.044)
            along = V((side * u(0.047, 0.145), u(-0.045, 0), u(-0.14, 0.032)))
            across = front.cross(along) * 0.53
            tip = o + along
            spine = o + along * 0.46 + front * 0.033
            c = pick(["426032", "738345", "637937", "859244", "4a6134", "86402c"])
            for sign in (-1, 1):
                lobe = o + along * 0.22 + sign * across
                face(c, o, lobe, spine)
                face(exposed(c, 1.18), spine, lobe, tip)
        p = q


def wheelwright():
    global batch
    batch = wheel
    # Two trenails and an iron end plate lock each scoop to the felloe.
    for i in range(24):
        t = tau * i / 24
        arm = V((0, cos(t), sin(t)))
        v = arm * 1.257
        for side in (-1, 1):
            box(
                v + right * side * 0.315,
                (0.095, 0.049, 0.365),
                iron,
                pi / 2,
                pi / 2 - t,
            )
        if i % 3 == 0:
            for delta in (-1, 1):
                q = V((0, cos(t + delta * 0.265), sin(t + delta * 0.265)))
                prism(
                    arm * 0.72 - right * 0.37,
                    q * 1.24 - right * 0.37,
                    0.061,
                    pick(oak),
                    5,
                )
            prism(
                -right * 0.49 + arm * 0.47, -right * 0.426 + arm * 0.47, 0.042, brass, 7
            )
        box(
            arm * 1.42,
            (0.092, 0.69, 0.037),
            pick(["5b4533", "503b2c", "483328"]),
            pi / 2,
            pi / 2 - t,
        )
    hoop((-0.47, 0, 0), 0.58, 0.054, 0.065, bronze, -right, 32)
    hoop((-0.67, 0, 0), 0.247, 0.035, 0.049, bronze, -right)
    for j in range(12):
        t = j * tau / 12
        pos = V((-0.675, 0.198 * cos(t), 0.198 * sin(t)))
        prism(pos, pos + right * 0.04, 0.023, steel, 6)
    prism((-0.77, 0, 0), (-0.73, 0, 0), 0.085, brass, 8)
    batch = static


def rose():
    """Leaded attic window with the eight spokes of the mill wheel."""
    global batch
    o = V((4, 1.985, 3.93))
    prism(o + front * 0.025, o - front * 0.28, 0.585, "321e19", 32)
    hoop(o + front * 0.085, 0.552, 0.074, 0.1, "71442c", segments=32)
    hoop(o + front * 0.094, 0.493, 0.032, 0.045, brass, segments=32)
    batch = glow
    for i in range(16):
        a, b = tau * i / 16, tau * (i + 1) / 16
        p = o + front * 0.045
        face(
            pick(["ff973b", "ffce74", "ffac52", "fa6e23"]),
            p,
            p + 0.474 * (right * cos(a) + z_axis * sin(a)),
            p + 0.474 * (right * cos(b) + z_axis * sin(b)),
        )
    batch = static
    for j in range(8):
        t = j * tau / 8
        arm = right * cos(t) + z_axis * sin(t)
        p = o + front * 0.074
        cut_board(p, p + arm * 0.47, 0.033, 0.038, iron)
        hoop(p + arm * 0.294, 0.116, 0.018, 0.025, "553224", segments=12)
        stud(*(p + arm * 0.523 + front * 0.018), 0.027)
    hoop(o + front * 0.092, 0.189, 0.035, 0.036, iron)
    prism(o + front * 0.05, o + front * 0.12, 0.068, brass, 8)


def casements():
    global batch
    for x in (2.62, 5.38):
        # Oak shutters folded against one jamb, strapped and pegged.
        side = -1 if x < 4 else 1
        for i in range(3):
            beam(
                (x + side * (0.486 + 0.088 * i), 2.054, 1.56),
                (0.087, 0.072, 1.01),
                pick(oak),
                edge=0.005,
            )
        for z in (1.2, 1.9):
            box((x + side * 0.57, 2.005, z), (0.284, 0.035, 0.047), iron)
            stud(x + side * 0.643, 1.987, z, 0.017)
        for i in (-1, 0, 1):
            for j in (-1, 0, 1):
                ox, oz = x + i * 0.241, 1.56 + j * 0.311
                batch = glow
                box(
                    (ox, 2.058, oz),
                    (0.237, 0.029, 0.308),
                    pick(["ffae4a", "ff9541", "ffdc87", "e57132"]),
                )
                batch = static
                for sign in (-1, 1):
                    for dy in (-1, 1):
                        cut_board(
                            (ox, 2.034, oz + dy * 0.149),
                            (ox + sign * 0.113, 2.034, oz),
                            0.012,
                            0.018,
                            "593627",
                        )
        for j in range(4):
            ivy((x + u(-0.45, 0.45), 1.927, 1.01), u(0.29, 0.79), u(-0.18, 0.18))
        beam((x, 1.933, 0.956), (0.965, 0.27, 0.13), pick(oak))
        for j in range(14):
            ox = x + u(-0.42, 0.42)
            stone(ox, 1.912, 1.0, u(0.068, 0.112), pick(lichen), u(0.08, 0.145))
            stone(
                ox,
                1.92,
                u(1.078, 1.144),
                0.032,
                pick(["b44931", "c27039", "d89a46"]),
                0.053,
            )


def scales(side, x, y, z, w, c):
    """Hand-cleft slate with diagonally cropped tails. Tip faces point downhill."""
    rise = V((side, 0, -0.77))
    normal = V((side * 0.61, 0, 0.79))
    a = V((x, y, z))
    lip = u(0.14, 0.175)
    outline = [
        (-0.177, -w),
        (lip - 0.04, -w),
        (lip, -w + u(0.022, 0.06)),
        (lip, w - 0.047),
        (lip - 0.04, w),
        (-0.177, w),
    ]
    verts = [a + rise * t + front * s * side for t, s in outline]
    face(c, *reversed(verts))
    for i in range(1, 6):
        v, p = verts[i - 1], verts[i]
        face(exposed(c, 0.56), v, p, p - normal * 0.052, v - normal * 0.052)
    # Mineral inclusions and a broken glint on the bottom lip.
    v, p = verts[2], verts[3]
    face(exposed(c, 1.5), v, p, p - rise * 0.018 + normal * 0.002)
    if u(0, 1) < 0.26:
        face(
            exposed(c, 1.23),
            v,
            v - rise * 0.12 + normal * 0.002,
            v - front * 0.05 * side,
        )


def crown():
    # Ridge of overlapping inverted clay channels, secured with copper bands.
    for j in range(15):
        y = 1.65 + j * 0.318
        for k in range(8):
            t, b = pi * k / 8, pi * (k + 1) / 8
            a = V((4, y, 5.37))
            v, p = right * cos(t) + z_axis * sin(t), right * cos(b) + z_axis * sin(b)
            face(
                pick(["834433", "91492d", "873929", "9c5631"]),
                a + v * 0.241,
                a + p * 0.241,
                a + p * 0.199 - front * 0.36,
                a + v * 0.199 - front * 0.36,
            )
            face(
                brass if j % 4 == 0 else "552c21",
                a + v * 0.241,
                a + p * 0.241,
                a + p * 0.202,
                a + v * 0.202,
            )
    prism((4, 1.71, 5.39), (4, 1.71, 6.28), 0.087, iron, 8, 0.023)
    for z, r in [(5.62, 0.172), (5.72, 0.109), (6.19, 0.073)]:
        prism((4, 1.71, z), (4, 1.71, z + 0.061), r, brass, 8, r * 0.65)
    # A swallow-tail vane with a bright, distant silhouette.
    hoop((4, 1.699, 5.995), 0.201, 0.034, 0.041, gilt, segments=16)
    cut_board((3.46, 1.71, 6), (4.58, 1.71, 6), 0.031, 0.032, brass)
    face(gilt, (3.33, 1.71, 6), (3.59, 1.71, 5.916), (3.59, 1.71, 6.084))
    for s in (-1, 1):
        face(
            bronze,
            (4.32, 1.71, 6),
            (4.48, 1.71, 6 + s * 0.126),
            (4.74, 1.71, 6 + s * 0.126),
            (4.57, 1.71, 6),
        )
        # Scrolled timber eaves, exposed rafter tails and ornamental corbels.
        for j in range(10):
            y = 1.97 + j * 0.447
            box((4 + s * 2.27, y, 2.8), (0.721, 0.105, 0.13), pick(oak), 0, s * pi / 4)
            box(
                (4 + s * 2.15, y, 2.515),
                (0.445, 0.111, 0.106),
                pick(old_oak),
                0,
                -s * 0.895,
            )
        for j in range(8):
            k = 0.46 + j * 0.259
            box(
                (4 + s * k, 1.707, 5.091 - k),
                (0.238, 0.118, 0.185),
                pick(oak),
                0,
                s * pi / 4,
            )
        for j in range(9):
            ivy((4 + s * u(1.38, 2.42), 1.7, 2.785), u(0.26, 1.29), u(-0.3, 0.3))
        for j in range(12):
            y = u(2.1, 5.8)
            # Keep the hanging leaves above the sweep of the outer scoops.
            height = u(0.18, 0.77)
            if s == -1:
                height = min(height, 0.17 + 0.23 * (y - 4) ** 2)
            ivy((4 + s * 2.51, y, 2.82), height, s * u(0, 0.13))
    # Chimney stack, stone flashing and twin cracked clay pots.
    brick = ["884e38", "784636", "774231", "604139", "9d6046", "663f2f"]
    for i in range(10):
        masonry_course(5.31, 4.501, 4.019 + i * 0.17, 0.66, 0.17, 0.065, brick)
        for j in range(2 + (i % 2)):
            w = 0.66 / (2 + (i % 2))
            box(
                (4.992, 4.45 + w * (j + 0.5), 4.019 + i * 0.17),
                (0.062, w - 0.011, 0.157),
                pick(brick),
            )
    for z in [4.72, 5.51, 5.904]:
        beam((5.31, 4.78, z), (0.732, 0.732, 0.09), iron, trim=steel)
    for x, h in [(5.119, 0.47), (5.51, 0.335)]:
        prism((x, 4.78, 5.91), (x, 4.78, 5.91 + h), 0.178, pick(brick), 12, 0.132)
        prism((x, 4.78, 5.86 + h), (x, 4.78, 5.96 + h), 0.172, "985c42", 12)
        prism((x, 4.78, 5.958 + h), (x, 4.78, 5.965 + h), 0.121, "171412", 12)


def joinery():
    # Cross braces and a buckled iron collar securing the waterwheel axle.
    for y in (3.1, 4.8):
        for s in (-1, 1):
            prism(
                (1.926, y + s * 0.73, 0.619),
                (1.926, y - s * 0.73, 2.456),
                0.087,
                pick(old_oak),
                5,
            )
    prism((1.81, 4, 1.14), (2.1, 4, 1.14), 0.417, iron, 12)
    hoop((1.79, 4, 1.14), 0.365, 0.075, 0.067, bronze, -right)
    # Whitewashed carved lintel and an iron-bound sheaf above the entrance.
    beam((4, 1.975, 2.75), (1.63, 0.198, 0.48), "392520", edge=0.028, trim="996437")
    for s in (-1, 1):
        box((4, 1.87, 2.75 + s * 0.193), (1.49, 0.041, 0.023), brass)
        for z in (2.624, 2.876):
            stud(4 + s * 0.704, 1.859, z)
        for i in range(3):
            box(
                (4 + s * (0.337 + i * 0.11), 1.858, 2.75),
                (0.056, 0.032, 0.056),
                brass,
                tilt=pi / 4,
            )
    for t in (-0.58, 0, 0.58):
        stem = right * sin(t) + z_axis * cos(t)
        base = V((4, 1.844, 2.672))
        prism(base - stem * 0.099, base + stem * 0.223, 0.012, brass, 5)
        for i in range(5):
            p = base + stem * (0.038 + i * 0.038)
            prism(
                p, p + stem * 0.044 + right * (0.045 * (-1) ** i), 0.022, gilt, 5, 0.004
            )


def handrail():
    # Knots and fractured ends break up the broad, polished walking surface.
    for i in range(19):
        x = (i - 9) * 0.234
        for _ in range(pick([0, 1, 1, 2])):
            y = u(-0.78, 0.78)
            a = x + u(-0.055, 0.055)
            for k in range(9):
                t, b = k * tau / 9, (k + 1) * tau / 9
                face(
                    "39241c",
                    (a, y, 0.004),
                    (a + 0.018 * cos(t), y + 0.048 * sin(t), 0.004),
                    (a + 0.018 * cos(b), y + 0.048 * sin(b), 0.004),
                )
            for s in (-1, 1):
                face(
                    "b4794c",
                    (a + s * 0.032, y - 0.024, 0.004),
                    (a + s * 0.028, y + 0.02, 0.004),
                    (a + s * 0.013, y + 0.114, 0.004),
                )
        for s in (-1, 1):
            y = s * u(1.098, 1.156)
            face(
                "35251f",
                (x, y, 0.005),
                (x + 0.026, y, 0.005),
                (x + u(0, 0.012), y - s * u(0.046, 0.19), 0.005),
            )
    for s in (-1, 1):
        y = s * 1.12
        for sign in (-1, 1):
            cut_board(
                (sign * 1.9, y, -0.38), (sign * 0.61, y, -0.115), 0.153, 0.152, "442921"
            )
            for i in range(2):
                a = sign * (0.08 + 0.951 * i)
                b = a + sign * 0.938
                cut_board((a, y, 0.007), (b, y, 0.442), 0.09, 0.085, "6a4033")
            # Sagging tarred ropes underneath the rail.
            p = V((0, y - 0.072, 0.37))
            for i in range(1, 25):
                t = i / 24
                q = V((sign * 2.05 * t, y - 0.077, 0.37 - 0.206 * sin(pi * t)))
                prism(p, q, 0.027, "997149" if i % 2 else "805737", 6)
                p = q
        for x in (-2.05, 0, 2.05):
            z = 1.246 if x != 0 and s == 1 else 0.72
            if z == 0.72:
                prism(
                    (x, y, z + 0.042),
                    (x, y, z + 0.127),
                    0.212,
                    iron,
                    4,
                    0.049,
                    (1, 1, 0),
                )
                prism((x, y, z + 0.12), (x, y, z + 0.16), 0.058, brass, 8, 0.026)
            # Hemp coils conform to the timber's chamfered square section.
            for k in range(3):
                corners = [
                    (-0.112, -0.126),
                    (0.112, -0.126),
                    (0.126, -0.112),
                    (0.126, 0.112),
                    (0.112, 0.126),
                    (-0.112, 0.126),
                    (-0.126, 0.112),
                    (-0.126, -0.112),
                ]
                ring = [
                    (x + a, y + b, 0.298 + k * 0.036 + a * 0.079) for a, b in corners
                ]
                for j in range(8):
                    prism(
                        ring[j - 1],
                        ring[j],
                        0.022,
                        pick(["997047", "775332", "a77e55"]),
                        5,
                    )
            prism(
                (x - 0.05, y - 0.151, 0.269),
                (x + 0.05, y - 0.151, 0.404),
                0.02,
                "986a42",
                6,
            )
            prism(
                (x + 0.05, y - 0.156, 0.269),
                (x - 0.05, y - 0.156, 0.404),
                0.02,
                "976842",
                6,
            )

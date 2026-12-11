"""Mill carpentry, mason work, and moving parts, executed by mill.py.

Uses that script's primitive builders and static, glow and wheel batches.
The timber edges have a worn highlight baked into the vertex colours.
"""

# Primitive functions, constants, and the active mesh batch are supplied
# by the parent Blender script's globals at execution time.
# ruff: noqa: F821

oak = ["784934", "865137", "905d40", "704532", "85533d", "916045"]
old_oak = ["51362b", "583829", "623d29", "543329", "452e27"]
slate = ["3e4650", "404956", "4b5360", "343a45", "515867", "484755"]
masonry = ["6b6663", "535153", "645c57", "7a7061", "4d4948", "5a5656"]
strap, steel, brass = "2c2930", "716864", "bd8347"


def beam(p, size, c, angle=0, tilt=0, edge=0.012, trim="9a714c"):
    """Octagonal footprint with a bevel on both ends, using the box axes."""
    w, d, h = (v / 2 for v in size)
    b = min(edge, w * 0.43, d * 0.43, h * 0.7)
    x = V((cos(angle), sin(angle), 0))
    y = V((-sin(angle), cos(angle), 0))
    z = x * sin(tilt) + V((0, 0, cos(tilt)))
    x = y.cross(z)

    def ring(height, inset):
        a, f = w - inset, d - inset
        k = b * 1.5 - inset * 0.7
        o = V(p) + z * height
        return [
            o + x * i + y * j
            for i, j in (
                (-a + k, -f),
                (a - k, -f),
                (a, -f + k),
                (a, f - k),
                (a - k, f),
                (-a + k, f),
                (-a, f - k),
                (-a, -f + k),
            )
        ]

    lo, hi, lid = ring(-h, 0), ring(h - b, 0), ring(h, b)
    face(c, *reversed(lo))
    face(c, *lid)
    for i in range(8):
        face(c, lo[i - 1], lo[i], hi[i], hi[i - 1])
        face(trim, hi[i - 1], hi[i], lid[i], lid[i - 1])


def stud(x, y, z, r=0.024):
    prism((x, y, z), (x, y - r * 0.68, z), r, steel, 6, r * 0.69)


def lamp(x, y, z):
    global batch
    batch = glow
    box((x, y, z), (0.216, 0.216, 0.312), "ffbf59")
    batch = static
    for s in (-1, 1):
        for t in (-1, 1):
            box((x + s * 0.11, y + t * 0.11, z), (0.027, 0.027, 0.34), strap)
        for h, w, c in [
            (0.127, 0.24, brass),
            (0.17, 0.295, strap),
            (0.201, 0.3, steel),
        ]:
            beam((x, y, z + h * s), (w, w, 0.034), c, trim=brass)
    # Crossed brass wire protects each glass face.
    for side in (-1, 1):
        for normal in (front * side, right * side):
            lat = normal.cross(z_axis)
            center = V((x, y, z)) + normal * 0.111
            for sign in (-1, 1):
                prism(
                    center - lat * 0.098 + z_axis * sign * 0.117,
                    center + lat * 0.098 - z_axis * sign * 0.117,
                    0.007,
                    bronze,
                    4,
                )
    prism((x, y, z + 0.21), (x, y, z + 0.31), 0.225, strap, 4, 0.065, (1, 1, 0))
    prism((x, y, z + 0.31), (x, y, z + 0.355), 0.045, brass, 8, 0.025)
    for i in range(10):

        def point(t):
            return x + 0.055 * cos(t), y, z + 0.4 + 0.055 * sin(t)

        prism(point(i * tau / 10), point((i + 1) * tau / 10), 0.009, steel, 5)


exec((Path(__file__).parent / "mill_detail.py").read_text(), globals())  # noqa: S102


def crossing():
    for i in range(19):
        x = (i - 9) * 0.234
        length = u(2.36, 2.47)
        beam((x, 0, -0.09), (0.227, length, 0.18), pick(oak), u(-0.005, 0.005))
        # Scored wood, dark checks and broken fibres on polished plank tops.
        for _ in range(11):
            a, y = x + u(-0.10, 0.10), u(-0.96, 0.96)
            span = u(0.04, min(0.55, 1.16 - abs(y)))
            face(
                pick(["533323", "57392c", "ad7d55"]),
                (a, y - span, 0.001),
                (a + u(0.005, 0.013), y, 0.001),
                (a + u(-0.012, 0.012), y + span, 0.001),
            )
        for y in (-0.91, 0.91):
            prism((x, y, 0.0), (x, y, 0.012), 0.027, strap, 8, 0.02)
    for s in (-1, 1):
        y = s * 1.12
        for x in (-1.86, 1.86):
            for j in range(3):
                beam(
                    (x, y, -0.59 + 0.16 * j),
                    (0.58 - j * 0.06, 0.55, 0.16),
                    pick(masonry),
                    edge=0.027,
                    trim="888276",
                )
        for h in (-0.18, 0.5):
            beam((0, y, h), (4.45, 0.14, 0.17), pick(old_oak))
            for x in (-1.8, -0.22, 0.22, 1.8):
                beam((x, y, h), (0.093, 0.157, 0.185), strap, trim=steel)
                stud(x, y - 0.08, h)
        for x in (-2.05, 0, 2.05):
            tall = x != 0 and s == 1
            h = 1.246 if tall else 0.72
            beam((x, y, h / 2 - 0.2), (0.236, 0.236, h + 0.4), pick(oak))
            for z in (0.115, 0.51, h - 0.085):
                beam((x, y, z), (0.258, 0.258, 0.096), strap, trim=steel)
                stud(x, y - 0.13, z, 0.031)
                prism((x - 0.129, y, z), (x - 0.147, y, z), 0.025, steel, 6)
            beam((x, y, h), (0.31, 0.31, 0.08), pick(oak), edge=0.018)
            if tall:
                lamp(x, y, 1.5)


def windows():
    for x in (2.62, 5.38):
        beam((x, 2.18, 1.56), (0.85, 0.19, 1.12), pick(old_oak))
        for s in (-1, 1):
            box((x + s * 0.121, 2.035, 1.56), (0.038, 0.04, 1), "4d3025")
            box((x, 2.035, 1.56 + s * 0.155), (0.74, 0.04, 0.037), "4d3025")
            beam((x + s * 0.394, 2.06, 1.56), (0.093, 0.13, 1.05), pick(oak))
            beam((x, 2.06, 1.56 + s * 0.55), (0.98, 0.245, 0.115), pick(old_oak))
            stud(x + s * 0.385, 1.94, 2.11)
            box((x + s * 0.3, 2.128, 0.89), (0.1, 0.14, 0.14), pick(old_oak))
    beam((3.2, 1.986, 2.08), (0.07, 0.47, 0.062), strap, trim=steel)
    lamp(3.2, 1.86, 1.65)


def door():
    beam((4, 2.22, 1.18), (1.42, 0.28, 2.36), "352322")
    for i in range(7):
        x = 3.46 + i * 0.18
        beam((x, 2.06, 1.15), (0.175, 0.1, 2.13), pick(oak), edge=0.007)
        for _ in range(5):
            a = x + u(-0.073, 0.073)
            z = u(0.58, 1.79)
            face(
                "523127",
                (a, 2.008, z - 0.4),
                (a + 0.009, 2.008, z),
                (a - 0.003, 2.008, z + 0.38),
            )
    for x in (3.31, 4.69):
        beam((x, 2.068, 1.16), (0.15, 0.23, 2.32), pick(old_oak))
    beam((4, 2.08, 2.305), (1.65, 0.32, 0.17), pick(oak))
    for h in (0.46, 1.88):
        beam((3.92, 1.99, h), (1.18, 0.055, 0.099), strap, trim=steel)
        box((4.47, 1.979, h), (0.129, 0.058, 0.129), strap, 0, pi / 4)
        prism((3.37, 1.965, h - 0.11), (3.37, 1.965, h + 0.11), 0.04, steel)
        for x in (3.51, 3.85, 4.18, 4.47):
            stud(x, 1.957, h, 0.022)
    beam((4.38, 1.99, 1.13), (0.18, 0.055, 0.18), strap, 0, pi / 4)
    stud(4.38, 1.953, 1.13, 0.055)

    def ring(t):
        return (4.38 + 0.09 * cos(t), 1.922, 1.04 + 0.09 * sin(t))

    for j in range(12):
        prism(ring(j * tau / 12), ring((j + 1) * tau / 12), 0.018, brass, 6)
    for j in range(3):
        left = 3.13
        for stop in (u(3.48, 3.77), u(4.17, 4.44), 4.87):
            h = 0.02 + j * 0.05 + u(-0.004, 0.004)
            beam(
                ((left + stop) / 2, 1.118 + j * 0.33, h),
                (stop - left - 0.006, 0.39, 0.12),
                pick(masonry),
                edge=0.018,
                trim="87837c",
            )
            left = stop


def mill_house():
    box((4, 4, 1.58), (4, 3.4, 3.16), "b38b63")
    for j in range(3):
        masonry_course(4, 2.31, 0.096 + j * 0.185, 4.09, 0.185, 0.155, masonry)
        for x in (2, 6):
            for i in range(7):
                beam(
                    (x, 2.55 + i * 0.49, 0.096 + j * 0.185),
                    (0.19, 0.481, 0.178),
                    pick(masonry),
                    edge=0.019,
                    trim="898279",
                )
    for x in (2, 3.23, 4.77, 6):
        beam((x, 2.22, 1.85), (0.165, 0.19, 2.65), pick(old_oak))
    for z in (0.61, 2.43, 3.13):
        beam((4, 2.22, z), (4.28, 0.21, 0.16), pick(old_oak))
        for x in (2, 6):
            beam((x, 4, z), (0.18, 3.5, 0.16), pick(old_oak))
            stud(x, 2.11, z, 0.034)
    for x in (2, 6):
        for y in (2.33, 3.97, 5.64):
            beam((x, y, 1.84), (0.18, 0.17, 2.64), pick(old_oak))
    for j in range(20):
        beam((2.1 + j * 0.2, 2.28, 2.78), (0.196, 0.07, 0.56), pick(oak))
    windows()
    door()
    roof()


def roof():
    face("b69371", (2, 2.29, 3.1), (6, 2.29, 3.1), (4, 2.29, 5.13))
    face("b69371", (6, 5.7, 3.1), (2, 5.7, 3.1), (4, 5.7, 5.13))
    for i in range(-2, 3):
        h = 2 - abs(i) * 0.6
        beam((4 + i * 0.6, 2.2, 3.12 + h / 2), (0.12, 0.17, h), pick(old_oak))
    for s in (-1, 1):
        beam(
            (4 + s * 0.69, 2.162, 3.58),
            (1.39, 0.17, 0.119),
            pick(old_oak),
            0,
            -s * 0.65,
        )
        box((4 + s * 1.22, 4, 3.93), (3.55, 4.27, 0.18), pick(old_oak), 0, s * pi / 4)
        for i in range(11):
            for j in range(14):
                k = 0.1 + i * 0.226 + u(-0.021, 0.021)
                y = 1.943 + j * 0.322 + (i % 2) * 0.126
                scales(
                    s, 4 + s * k, y, 5.386 - k + u(-0.008, 0.008), 0.159, pick(slate)
                )
                if s == -1 and u(0, 1) < 0.16:
                    for _ in range(4):
                        stone(
                            4 - k - 0.143,
                            y + u(-0.13, 0.13),
                            5.284 - k,
                            u(0.042, 0.091),
                            pick(["616932", "55592c", "46512c"]),
                            0.048,
                        )
        beam(
            (4 + s * 1.25, 1.78, 3.98), (3.66, 0.22, 0.25), pick(old_oak), 0, s * pi / 4
        )
        for k in (0.37, 1.26, 2.22):
            beam(
                (4 + s * k, 1.778, 5.23 - k),
                (0.126, 0.241, 0.267),
                strap,
                0,
                s * pi / 4,
                trim=steel,
            )
            stud(4 + s * k, 1.656, 5.23 - k)
    beam((4, 4, 5.38), (0.31, 4.75, 0.24), pick(old_oak))
    for j in range(9):
        beam(
            (5.31, 4.78, 3.92 + j * 0.21),
            (0.62, 0.62, 0.2),
            pick(masonry),
            trim="837164",
        )
    beam((5.31, 4.78, 5.81), (0.8, 0.8, 0.24), pick(old_oak))


def paddle_wheel():
    global batch
    batch = wheel
    prism((-0.7, 0, 0), (1, 0, 0), 0.149, pick(old_oak), 14)
    for x, r, c in [
        (-0.52, 0.316, pick(oak)),
        (-0.59, 0.246, strap),
        (-0.65, 0.173, steel),
        (-0.74, 0.116, strap),
    ]:
        prism((x, 0, 0), (x + 0.14, 0, 0), r, c, 16)
    for j in range(24):
        t = j * tau / 24
        y, z = cos(t), sin(t)
        for x in (-0.38, 0.38):
            beam(
                (x, 1.266 * y, 1.266 * z),
                (0.348, 0.134, 0.185),
                pick(old_oak),
                pi / 2,
                pi / 2 - t,
            )
            beam(
                (x, 1.357 * y, 1.357 * z),
                (0.363, 0.144, 0.034),
                strap,
                pi / 2,
                pi / 2 - t,
                trim=steel,
            )
            if j % 3 == 0:
                beam(
                    (x, 0.68 * y, 0.68 * z),
                    (0.148, 0.125, 1.218),
                    pick(oak),
                    pi / 2,
                    pi / 2 - t,
                )
            if x < 0:
                prism(
                    (-0.47, 1.266 * y, 1.266 * z),
                    (-0.436, 1.266 * y, 1.266 * z),
                    0.034,
                    steel,
                    7,
                )
        beam(
            (0, 1.257 * y, 1.257 * z),
            (0.074, 0.711, 0.364),
            pick(oak),
            pi / 2,
            pi / 2 - t,
        )
    batch = static


crossing()
mill_house()
paddle_wheel()
wheelwright()
casements()
rose()
crown()
joinery()
handrail()

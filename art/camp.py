"""The millwright's stall, River mint, flax bed and crop. All pivots at soil level.

Blender 4.2 -b --factory-startup --python-exit-code 1 -P art/camp.py
PREDATOR_DIR redirects the GLBs to an isolated preview directory.
"""

import sys
from math import cos, pi, sin, sqrt, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import itertools

from nocturnes import Piece, V, X, Y, Z, blend, emit, palette, pigment, rgb, rng

u = rng.uniform
pick = rng.choice
oak = ["693823", "8c5331", "603229", "84482b", "965a35"]
bark = "452720"
iron = "465162"
brass = "e4a050"
gold = "f6cf79"
navy = "16333f"
linen = "e9c693"
jade = "176464"
ink = "27232a"
mint = "81bc67"
forest = "28544b"
palette[0] = pigment("Kiln oak", 0.84)
palette[1] = pigment("Hallmarked brass", 0.33)
palette[1].node_tree.nodes["Principled BSDF"].inputs["Metallic"].default_value = 0.28
palette[3] = pigment("Waxed canvas", 0.76)


def beacon(name, tint, strength):
    p = pigment(name, 0.41, True)
    palette[2] = p
    shader = p.node_tree.nodes["Principled BSDF"].inputs
    for key in ["Base Color", "Emission Color"]:
        shader[key].default_value = (*rgb(tint), 1)
    shader["Emission Strength"].default_value = strength


def polar(angle):
    return X * cos(angle) + Z * sin(angle)


def patch(mesh, col, *points, m=0):
    mesh.face(m, *(mesh.vert(V(p), col) for p in points))


def beam(mesh, p, size, shade, m=0, yaw=0):
    # Clipped corners give long highlights on edges, dark end-grain below.
    center = V(p)
    x, y, z = (a * 0.5 for a in size)
    b = min(0.011, x * 0.29, y * 0.29, z * 0.29)
    side = polar(yaw)
    cross = side.cross(Y)
    corners = [
        (-x + b, -z),
        (-x, -z + b),
        (-x, z - b),
        (-x + b, z),
        (x - b, z),
        (x, z - b),
        (x, -z + b),
        (x - b, -z),
    ]
    rings = []
    for h, k in ((-y, b), (-y + b, 0), (y - b, 0), (y, b)):
        rings.append(
            [
                center + side * a * (1 - k / x) + cross * v * (1 - k / z) + Y * h
                for a, v in corners
            ]
        )
    patch(mesh, rgb(shade) * 0.54, *reversed(rings[0]), m=m)
    patch(mesh, rgb(shade) * 1.06, *rings[-1], m=m)
    for j in range(3):
        light = [0.62, 1, 1.51][j]
        for i in range(8):
            a, c = rings[j : j + 2]
            patch(
                mesh,
                rgb(shade) * light * (1.24 if i % 2 else 0.93),
                a[i - 1],
                a[i],
                c[i],
                c[i - 1],
                m=m,
            )


def vessel(mesh, origin, rings, n=12, m=1):
    """Continuous lathed profile with separate shoulder, foot, neck and lip."""
    mesh.sweep(
        [(V(origin) + Y * h, r, r) for h, r, _ in rings],
        lambda j, a, p: rgb(rings[j][2]) * (0.95 + 0.07 * sin(3 * a)),
        n,
        m,
        Y,
    )


def bottle(mesh, p, s, c):
    rings = [
        (0, 0.056, ink),
        (0.014, 0.074, c),
        (0.036, 0.083, c),
        (0.086, 0.086, c),
        (0.134, 0.061, c),
        (0.151, 0.039, c),
        (0.161, 0.029, ink),
        (0.191, 0.029, c),
        (0.196, 0.041, c),
        (0.212, 0.042, brass),
        (0.219, 0.028, ink),
    ]
    vessel(mesh, p, [(h * s, r * s, col) for h, r, col in rings])
    mesh.line(
        oak[2], V(p) + Y * 0.211 * s, V(p) + Y * 0.241 * s, 0.028 * s, 0.031 * s, 8
    )
    mesh.line(
        linen, V(p) + Y * 0.083 * s, V(p) + Y * 0.11 * s, 0.086 * s, 0.078 * s, 12, 3
    )
    mesh.oval(
        gold, V(p) + V((0.014, 0.09, 0.082)) * s, 0.018 * s, 0.022 * s, 0.009 * s, 7, 1
    )


def lantern(mesh):
    # Paired to the existing warm light at local (-.48,1.35,.48).
    p = V((-0.48, 1.236, 0.456))
    vessel(
        mesh,
        p,
        [
            (0, 0.056, iron),
            (0.039, 0.134, brass),
            (0.067, 0.112, iron),
            (0.073, 0.09, brass),
        ],
        8,
    )
    mesh.line(gold, p + Y * 0.069, p + Y * 0.311, 0.098, 0.116, 8, 2)
    vessel(
        mesh,
        p,
        [
            (0.302, 0.124, iron),
            (0.33, 0.148, brass),
            (0.35, 0.142, iron),
            (0.371, 0.079, iron),
            (0.414, 0.058, brass),
            (0.435, 0.027, ink),
        ],
        8,
    )
    for i in range(8):
        d = polar(i * tau / 8)
        mesh.line(
            iron, p + d * 0.1 + Y * 0.062, p + d * 0.119 + Y * 0.317, 0.008, n=5, m=1
        )
    for i in range(4):
        mesh.oval(brass, p + Y * (0.445 + i * 0.058), 0.016, 0.041, 0.016, 6, 1)
    mesh.line(iron, p + Y * 0.604, p + Y * 0.719, 0.009, n=5)


def cask(mesh):
    p = V((-1.154, -0.017, 0.116))
    sections = [
        (0, 0.221),
        (0.089, 0.243),
        (0.317, 0.267),
        (0.57, 0.25),
        (0.692, 0.223),
    ]
    for j in range(16):
        shade = rgb(pick(oak))
        left, right = [polar((j + a) * tau / 16) for a in (0.01, 0.99)]
        for (h, r), (hh, rr) in itertools.pairwise(sections):
            a, b = p + Y * h, p + Y * hh
            patch(
                mesh, shade, a + left * r, b + left * rr, b + right * rr, a + right * r
            )
        mesh.sweep([(p + left * r + Y * h, 0.005, 0.005) for h, r in sections], bark, 4)
    for y, r in ((0.063, 0.245), (0.278, 0.268), (0.56, 0.257), (0.653, 0.239)):
        vessel(
            mesh,
            p,
            [
                (y, r, iron),
                (y + 0.006, r + 0.005, "75808a"),
                (y + 0.034, r, iron),
                (y + 0.039, r - 0.005, ink),
            ],
            16,
        )
        for j in range(8):
            d = polar(j * tau / 8)
            mesh.line(
                brass,
                p + Y * (y + 0.019) + d * r,
                p + Y * (y + 0.019) + d * (r + 0.007),
                0.009,
                n=5,
                m=1,
            )
    mesh.line(oak[1], p + Y * 0.676, p + Y * 0.688, 0.221, n=16)
    for i in range(-2, 3):
        half = sqrt(0.211**2 - (i * 0.075) ** 2)
        mesh.line(
            bark,
            p + Y * 0.689 + X * i * 0.075 - Z * half,
            p + Y * 0.689 + X * i * 0.075 + Z * half,
            0.003,
            n=4,
        )
    vessel(
        mesh,
        p + Y * 0.686 - X * 0.058,
        [
            (0, 0.103, "8a5840"),
            (0.044, 0.122, "c58c58"),
            (0.063, 0.125, "edba76"),
            (0.054, 0.109, umber),
            (0.031, 0.086, ink),
        ],
        14,
        0,
    )
    for i in range(7):
        base = p + Y * 0.75 - X * 0.058 + polar(i * tau / 7) * 0.061
        mesh.oval(pick(["9e4833", "cf6134", "d49548"]), base, 0.043, 0.043, 0.044, 8, 1)
        mesh.line(bark, base + Y * 0.041, base + Y * 0.058, 0.004, n=4)


umber = "512728"


def awning(mesh):
    # Continuous tensioned ridge with a slightly sagging canvas and rolled valance.
    def cover(x, t):
        wave = 0.016 * sin(x * 21 + sin(t * 4)) + 0.005 * sin(x * 57 + t * 4)
        return V(
            (
                x,
                2.325 - 0.332 * t - 0.063 * sin(t * pi) - 0.055 * (1 - x * x) + wave,
                -0.569 + 1.104 * t,
            )
        )

    def edge(x, v):
        border = cover(x, 1)
        return border + V(
            (
                0.009 * v * sin(11 * x),
                -v * (0.207 + 0.054 * cos(5 * pi * x)),
                0.034 * v + 0.026 * v * sin(23 * x),
            )
        )

    for i in range(10):
        x = -1 + 0.2 * i
        dye = rgb(["174655", "256963", "316d67", "285963", "354861"][abs(i - 5) % 5])
        for fun, n in [(cover, 11), (edge, 5)]:
            last = []
            for j in range(n + 1):
                t = j / n
                row = []
                for k in range(6):
                    a = x + 0.04 * k
                    color = dye * (
                        0.92 + 0.11 * sin(a * 35) + 0.063 * cos(j * 7 + k * 2)
                    )
                    if k in (0, 5):
                        color *= 0.76
                    row.append(mesh.vert(fun(a, t), color))
                if last:
                    for k in range(1, 6):
                        mesh.face(3, last[k - 1], row[k - 1], row[k], last[k])
                last = row
        mesh.sweep(
            [(cover(x, j / 9) + Y * 0.006, 0.006, 0.006) for j in range(10)],
            "95aa88",
            4,
            3,
        )
        for j in range(5):
            a, b = x + 0.04 * j, x + 0.04 * (j + 1)
            for start, end in ((0.88, 1), (0.2, 0.244)):
                patch(
                    mesh,
                    gold,
                    edge(a, start) + Z * 0.006,
                    edge(a, end) + Z * 0.006,
                    edge(b, end) + Z * 0.006,
                    edge(b, start) + Z * 0.006,
                    m=3,
                )
        if i % 2 == 0:
            p = edge(x + 0.1, 0.94)
            mesh.line(brass, p, p - Y * 0.087, 0.009, 0.019, 6, 1)
            mesh.oval(gold, p - Y * 0.087, 0.024, 0.029, 0.024, 7, 1)

    # An inlaid riverbird, reflected on the Company standard.
    def stitch(points, c):
        def triangle(a, b, c0, depth):
            if depth == 0:
                patch(mesh, c, *(cover(x, t) + Y * 0.013 for x, t in (a, b, c0)), m=3)
                return
            ab, bc, ac = (a + b) * 0.5, (b + c0) * 0.5, (a + c0) * 0.5
            for tri in ((a, ab, ac), (ab, b, bc), (ac, bc, c0), (ab, bc, ac)):
                triangle(*tri, depth - 1)

        for j in range(2, len(points)):
            triangle(V(points[0]), V(points[j - 1]), V(points[j]), 3)

    for s in (-1, 1):
        for i in range(5):
            x = 0.48 - i * 0.055
            y = 0.154 + i * 0.098
            stitch(
                [
                    (s * 0.018, 0.365 + i * 0.068),
                    (s * x, y),
                    (s * (x - 0.107), y + 0.146),
                ],
                brass if i % 2 else gold,
            )
    stitch([(-0.086, 0.46), (0.01, 0.25), (0.103, 0.483), (0, 0.877)], linen)


def stall():
    beacon("Tallow glow", "ff9d45", 1.97)
    mesh = Piece("camp", (0, 0, 0))
    for x in (-0.844, 0.844):
        beam(mesh, (x, 1.121, -0.383), (0.129, 2.32, 0.143), oak[1])
        for y in (0.102, 0.891, 1.61, 2.21):
            beam(mesh, (x, y, -0.383), (0.161, 0.081, 0.18), iron, 1)
            mesh.line(gold, (x, y, -0.299), (x, y, -0.279), 0.019, n=7, m=1)
        vessel(
            mesh,
            (x, 2.241, -0.383),
            [
                (0, 0.081, iron),
                (0.062, 0.089, brass),
                (0.083, 0.057, gold),
                (0.18, 0.023, brass),
                (0.208, 0.004, gold),
            ],
            8,
        )
        mesh.line(oak[0], (x, 1.513, -0.334), (x, 1.963, 0.513), 0.039, 0.037, 8)
        for i in range(8):
            p = V((x, 1.61 + 0.065 * i, -0.31))
            mesh.line(bark, p, p + Y * 0.043, 0.006, n=4)
    beam(mesh, (0, 1.849, 0.475), (1.991, 0.073, 0.068), oak[2])
    beam(mesh, (0, 2.097, -0.39), (1.987, 0.069, 0.069), oak[2])
    for x in (-0.65, 0.65):
        for z in (-0.261, 0.23):
            beam(mesh, (x, 0.421, z), (0.131, 0.863, 0.126), pick(oak))
            for y in (0.07, 0.744):
                beam(mesh, (x, y, z), (0.144, 0.073, 0.143), iron, 1)
                mesh.line(brass, (x, y, z + 0.069), (x, y, z + 0.082), 0.015, n=7, m=1)
        mesh.line(oak[1], (x, 0.112, -0.255), (x, 0.776, 0.218), 0.044, n=6)
    for i in range(5):
        beam(mesh, (0, 0.857, -0.31 + i * 0.156), (1.606, 0.09, 0.154), oak[i])
        for x in (-0.65, 0.65):
            mesh.line(
                iron,
                (x, 0.897, -0.31 + i * 0.156),
                (x, 0.907, -0.31 + i * 0.156),
                0.016,
                n=6,
                m=1,
            )
    for i in range(4):
        beam(mesh, (0, 0.218, -0.19 + i * 0.122), (1.364, 0.073, 0.117), oak[i])
    beam(mesh, (0, 0.74, 0.248), (1.4, 0.132, 0.051), oak[2])
    for i in range(5):
        for k in range(4):
            a = V(
                (
                    -0.756 + k * 0.347 + 0.086 * sin(i + k * 0.45),
                    0.903,
                    -0.361 + i * 0.156 + 0.031 * k,
                )
            )
            patch(
                mesh,
                oak[(i + 2) % 5],
                a,
                a + X * 0.117 + Z * 0.007,
                a + X * (0.23 + 0.066 * sin(i + k)),
            )
    for x in (-0.65, 0.65):
        for i in range(7):
            a = V((x - 0.053 + 0.015 * i, 0.217 + 0.077 * cos(i * 6), 0.294))
            patch(
                mesh,
                pick([oak[2], oak[3]]),
                a,
                a + Y * 0.411 + X * 0.004,
                a + Y * 0.19 - X * 0.004,
            )
    # Folded cloth, stacking journals and tied ink samples on the lower shelf.
    for i in range(4):
        yaw = 0.075 * cos(i * 7)
        beam(
            mesh,
            (-0.283, 0.296 + 0.078 * i, 0),
            (0.46, 0.074, 0.294),
            pick([jade, bark, navy]),
            3,
            yaw,
        )
        beam(
            mesh,
            (-0.262, 0.296 + 0.078 * i, 0.079),
            (0.411, 0.046, 0.153),
            linen,
            3,
            yaw,
        )
    for i in range(3):
        bottle(mesh, (0.173 + i * 0.141, 0.257, 0.061), 0.847, pick([jade, iron, ink]))
    # Bound shelf behind the counter, wick and infusion vessels.
    beam(mesh, (0, 1.179, -0.268), (1.621, 0.044, 0.225), oak[0])
    for i in range(6):
        bottle(
            mesh,
            (-0.55 + 0.212 * i, 1.202, -0.27),
            u(0.817, 1.385),
            pick(["24a9af", "b74735", "ae6650", "836baf"]),
        )
    for x, z, c, s in (
        (0.367, 0.03, "c54f37", 1.28),
        (0.59, 0.011, "3baebb", 1.08),
        (0.49, 0.227, "71519d", 0.94),
    ):
        bottle(mesh, (x, 0.905, z), s, c)
    # Bent vellum, map and rolled margins below the lantern.
    beam(mesh, (-0.201, 0.913, 0.127), (0.57, 0.014, 0.356), linen, 3)
    for x in (-0.485, 0.081):
        mesh.line(linen, (x, 0.939, -0.07), (x, 0.939, 0.321), 0.041, n=12, m=3)
        mesh.line(umber, (x, 0.939, 0.322), (x, 0.939, 0.325), 0.02, n=8)
    for k in range(7):
        mesh.line(
            umber,
            (-0.385, 0.924, 0.012 + k * 0.032),
            (-0.17 + 0.076 * sin(k * 7), 0.924, 0.012 + k * 0.032),
            0.004,
            n=4,
        )
    mesh.oval("aa3021", (-0.019, 0.928, 0.236), 0.038, 0.011, 0.044, 8, 1)
    awning(mesh)
    lantern(mesh)
    cask(mesh)
    emit("camp")


def soil():
    beacon("Tin heads", "78858d", 0)
    mesh = Piece("plot", (0, 0, 0))
    beam(mesh, (0, 0.057, 0), (1.598, 0.141, 0.949), "332023")
    for sign in (-1, 1):
        z = 0.486 * sign
        beam(mesh, (0, 0.074, z), (1.704, 0.212, 0.08), oak[1])
        beam(mesh, (sign * 0.804, 0.074, 0), (0.083, 0.206, 0.917), oak[0])
        for x in (-0.776, 0, 0.776):
            beam(mesh, (x, 0.09, z), (0.103, 0.252, 0.137), bark)
            mesh.line(iron, (x, 0.212, z), (x, 0.228, z), 0.022, n=8, m=2)
            mesh.line(
                iron,
                (x, 0.143, z + sign * 0.066),
                (x, 0.143, z + sign * 0.074),
                0.019,
                n=8,
                m=2,
            )
        for i in range(21):
            x, y = u(-0.724, 0.591), u(0.021, 0.163)
            a = V((x, y, z + sign * 0.041))
            patch(
                mesh,
                pick(oak),
                a,
                a + Y * 0.008 + X * 0.024,
                a + X * u(0.047, 0.155) + Y * 0.007,
            )
    for row in (-0.212, 0.212):
        last = []
        for j in range(35):
            x = (j - 17) * 0.043
            ridge = []
            for i in range(11):
                d = (i - 5) * 0.043
                y = 0.127 + 0.053 * cos(d * 7) ** 2 + u(-0.009, 0.018)
                ridge.append(
                    mesh.vert(
                        V((x, y, row + d)),
                        pick(["693829", "855139", "673820", "50291f"]),
                    )
                )
            if last:
                for k in range(1, 11):
                    mesh.face(0, last[k - 1], last[k], ridge[k], ridge[k - 1])
            last = ridge
        for i in range(60):
            p = V((u(-0.704, 0.704), 0.171, row + u(-0.135, 0.135)))
            mesh.line(
                pick(["88614b", "683726", "53251c"]),
                p,
                p + Y * u(0.009, 0.035),
                u(0.018, 0.032),
                u(0.009, 0.027),
                5,
            )
    # Small marker stave keeps the bare bed legible in grass.
    beam(mesh, (0.67, 0.286, -0.375), (0.04, 0.335, 0.048), oak[1])
    beam(mesh, (0.607, 0.406, -0.369), (0.315, 0.124, 0.036), linen, 3, 0.078)
    for s in (-1, 1):
        mesh.lock((0.599, 0.378, -0.347), (s * 0.073, 0.066, -0.004), Z, 0.028, forest)
    emit("plot")


def petal(mesh, base, axis, width, lift, end, shade, tip, fold):
    # Six cross-sections of a folded, arcing leaf or corolla.
    tangent = Y.cross(axis).normalized()
    last = []
    for j in range(6):
        t = j / 5
        mid = base + axis * t + Y * (lift * sin(pi * t) + end * t)
        w = width * (0.065 + sin(pi * t) ** 0.71)
        tone = blend(shade, tip, t)
        row = [
            mesh.vert(
                mid + tangent * (w * k) + Y * abs(k) * fold * w,
                tone * (1.22 if k == 0 else 0.91),
            )
            for k in (-1, 0, 1)
        ]
        if last:
            for k in (1, 2):
                mesh.face(3, last[k - 1], row[k - 1], row[k], last[k])
        last = row


def bloom(mesh, point, angle, scale, herb):
    for j in range(5):
        axis = polar(j * tau / 5 + angle)
        petal(
            mesh,
            point,
            axis * 0.077 * scale,
            0.039 * scale,
            -0.017 * scale,
            0.025 * scale,
            "784da8" if herb else "2d61b8",
            "f6bbdd" if herb else "a9ddff",
            0.29,
        )
    mesh.line(
        gold, point - Y * 0.014, point + Y * 0.02, 0.019 * scale, 0.012 * scale, 6, 2
    )


def sprig(mesh, plant, h, herb):
    # The angled tip remains visible when the client scales seedlings to 35%.
    axis = polar(u(0, tau)) * u(0.063, 0.145)

    def point(t):
        return plant + axis * t * t + Y * h * t

    mesh.sweep(
        [(point(i / 6), 0.012 - i * 0.001, 0.012 - i * 0.001) for i in range(7)],
        "69924c",
        6,
    )
    for i in range(9):
        t = 0.098 + 0.077 * i
        p = point(t)
        d = polar(i * 2.398 + axis.x * 7)
        k = u(0.81, 1.25) * (1 - 0.043 * i)
        reach = (0.198 if herb else 0.142) * k
        petal(
            mesh,
            p,
            d * reach,
            reach * (0.27 if herb else 0.155),
            reach * 0.31,
            reach * u(-0.18, 0.65),
            forest,
            pick([mint, "8ea838", "479664"]),
            -0.26,
        )
        if herb:
            mesh.line(
                mint, p, p + d * reach * 0.43 + Y * reach * 0.368, 0.003, 0.001, 4
            )
    bloom(mesh, point(1), u(0, pi), 1, herb)
    for i in range(4 if herb else 2):
        t = 0.703 + i * 0.068
        d = polar(2.399 * i + axis.z * 3)
        base = point(t)
        tip = base + d * u(0.046, 0.119) + Y * 0.093
        mesh.line(mint, base, tip, 0.006, 0.003, 5)
        if i == 0 or herb:
            bloom(mesh, tip, i, 0.748, herb)
        else:
            # Ripe flax bolls.
            mesh.oval(brass, tip, 0.035, 0.046, 0.035, 7, 1)
            mesh.line(bark, tip + Y * 0.042, tip + Y * 0.058, 0.008, 0.002, 4)


def garden():
    beacon("Flax pollen", "ffb534", 0.38)
    crop = Piece("crop", (0, 0, 0))
    for y in (-0.215, 0.215):
        for i in range(4):
            sprig(crop, V((-0.556 + 0.369 * i, 0.167, y)), u(0.49, 0.654), False)
    emit("crop")
    beacon("Mint pollen", "fff1bb", 0.68)
    herbs = Piece("herbs", (0, 0, 0))
    for i in range(9):
        sprig(
            herbs, polar(i * 2.4) * u(0.117, 0.364) - Y * 0.021, u(0.467, 0.812), True
        )
    emit("herbs")


stall()
soil()
garden()

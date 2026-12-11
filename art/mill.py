"""Rebuild with blender -b --factory-startup --python art/mill.py.

Coordinates are in metres. Blender +Y is north (Godot -Z).
One vertex-coloured mesh per moving part, plus an emissive layer.
"""

from functools import cache
from math import cos, pi, sin, tau  # noqa: F401 - pi is shared with architecture.py
from pathlib import Path
from random import Random

import bpy
from mathutils import Vector as V

bpy.ops.wm.read_factory_settings(use_empty=True)
rand = Random(428)
pick, u = rand.choice, rand.uniform
static, wheel, glow = [], [], []
batch = static


@cache
def rgb(code):
    return tuple((i / 255) ** 2.2 for i in bytes.fromhex(code)) + (1,)


def face(c, *points):
    batch.append((rgb(c), points))


def prism(a, b, r, c, n=7, top=None, axis=None):
    a, b = V(a), V(b)
    d = (b - a).normalized()
    x = (V(axis) if axis else d.orthogonal()).normalized()
    y = d.cross(x)
    ring = [cos(i * tau / n) * x + sin(i * tau / n) * y for i in range(n)]
    bot = [a + v * r for v in ring]
    lid = [b + v * (top if top is not None else r) for v in ring]
    face(c, *reversed(bot))
    face(c, *lid)
    for i in range(n):
        face(c, bot[i - 1], bot[i], lid[i], lid[i - 1])


def box(p, size, c, angle=0, tilt=0):
    x = V((cos(angle), sin(angle), 0))
    z = V((0, 0, 1)) * cos(tilt) + x * sin(tilt)
    y = V((-sin(angle), cos(angle), 0))
    x = y.cross(z)
    w, l, h = size
    a, b, d = x * w / 2, y * l / 2, z * h / 2
    corners = [V(p) + i * a + j * b for i, j in [(-1, -1), (1, -1), (1, 1), (-1, 1)]]
    lo, hi = [[v + k * d for v in corners] for k in (-1, 1)]
    face(c, *reversed(lo))
    face(c, *hi)
    for i in range(4):
        face(c, lo[i - 1], lo[i], hi[i], hi[i - 1])


def stone(x, y, z, w, c, h=None):
    h = h or w * 0.85
    base, cap = [], []
    for i in range(7):
        t, r = i * tau / 7, w * u(0.83, 1.15)
        a, b = r * cos(t), r * sin(t)
        base.append((x + a, y + b, z - h * 0.22))
        cap.append((x + a * 0.64, y + b * 0.64, z + h * u(0.62, 1)))
    for i in range(7):
        face(c, base[i - 1], base[i], cap[i], cap[i - 1])
        face(c, cap[i - 1], cap[i], (x, y, z + h))


# Architecture gets its own deterministic stream, independent of foliage density.
exec((Path(__file__).parent / "architecture.py").read_text(), globals())  # noqa: S102 - sibling Blender source shares active batch
rand.seed(3809)
earth, basalt, grove = [], [], []
batch = earth
box((0, 0, -0.53), (4, 52, 0.26), "143037")
up = V((0, 0, 1))


def radial(angle):
    return V((cos(angle), sin(angle), 0))


def tint(c, v):
    return "".join(f"{min(255, int(x * v)):02x}" for x in bytes.fromhex(c))


def trail(x):
    return 0.18 * sin(abs(x) * 1.1 - 2)


# Low undulating banks with a dark, gently cambered track down the middle.
for side in (-1, 1):
    box((side * 13.45, 0, -0.67), (23.8, 52, 1.08), "343633")
    previous = []
    for i in range(62):
        row = []
        for j in range(86):
            x = 1.55 + i * 0.19
            y = (j - 41) * 0.205
            lane = abs(y - trail(x))
            bank = min(1, max(0, lane - 1.03))
            # Set the workbench, raised bed, and herb patch flush with the trail.
            if side == -1 and (
                (2.85 < x < 7.65 and 0 < y < 2.55)
                or (2.62 < x < 4.25 and -2.36 < y < 0)
            ):
                bank = 0
            bump = 0.08 + 0.11 * sin(x * 2.5 + y) * cos(y * 2.3)
            z = -0.018 + bank * (bump + u(-0.042, 0.042))
            if x < 1.7:
                z -= 0.28
            row.append((side * x, y, z))
            if i and j:
                c = "76533e" if lane < u(0.86, 1.2) else "414333"
                if lane > 1.5:
                    c = "323d31"
                corners = (previous[j - 1], row[j - 1], row[j], previous[j])
                face(tint(c, u(0.91, 1.06)), *corners[::side])
        previous = row


def crag(x, y, z, w, h, moss=True):
    # Faulted slabs. Small moss pillows interrupt the exposed dark slate.
    a = u(0, tau)
    lean = radial(a) * w * u(0.11, 0.3)
    c = pick(["48454a", "43464a", "3f4549", "535454", "524f4a"])
    start = V((x, y, z))
    m = pick(["758137", "596829", "75803c", "536135"])
    angles = [a + k * tau / 7 + u(-0.14, 0.14) for k in range(7)]
    prev = []
    for r, rise in [(0.98, -0.25), (1, 0.42), (0.71, 0.87), (0.32, 1)]:
        ring = [
            start
            + radial(t) * w * r * u(0.73, 1.13)
            + lean * rise
            + up * h * (rise + u(-0.09, 0.09))
            for t in angles
        ]
        if rise > 0:
            for j in range(7):
                color = m if moss and rise > u(0.79, 1.06) else c
                face(
                    tint(color, u(0.84, 1.14)),
                    prev[j - 1],
                    prev[j],
                    ring[j],
                    ring[j - 1],
                )
        prev = ring
    face(m if moss else c, *ring)


batch = basalt
for side in (-1, 1):
    for j in range(56):
        y = j * 0.28 - 7
        r = u(0.13, 0.54)
        if side == 1 and 2.45 < y < 5.6:
            continue
        h = u(0.16, 0.32) if abs(y) < 1.5 else 0.38 + r * u(0.14, 0.8)
        crag(side * u(1.3, 1.78), y, -0.44, r, h)
    for j in range(108):
        x, y = side * u(1.84, 9.4), u(-6.3, 8.3)
        if abs(y) < 1.6 or (x > 0 and x < 6.6 and 0 < y < 6):
            continue
        w = u(0.19, 0.91)
        # Set back the larger boulders from the lane and garden.
        if -8.1 < x < -2.0 and 0 < y < 3.25:
            y += 2.1
        if -4.8 < x < -2.1 and -3.1 < y < 0:
            y -= 1.4
        if abs(y) < 1.04 + w * 1.3:
            y += 0.8 if y > 0 else -0.8
        crag(x, y, -0.1, w, u(0.5, 1.1) * w)
        crag(x + w * 0.7, y - w * 0.3, -0.07, w * 0.42, w * 0.41)
    for j in range(200):
        x = side * u(2.2, 8)
        y = trail(x) + pick([-1, 1]) * (1.28 - u(0, 1) ** 2 * 1.28)
        r = u(0.014, 0.104)
        stone(
            x,
            y,
            -0.025,
            r,
            pick(["554237", "64534a", "7d624a", "88705a"]),
            0.014 + r * 0.31,
        )
for x, y, w in [
    (-0.6, -2.4, 0.44),
    (0.85, -3.9, 0.42),
    (-0.1, -5.6, 0.65),
    (-0.25, 6.1, 0.7),
    (0.4, 6.55, 0.54),
    (-0.85, 3.25, 0.35),
]:
    crag(x, y, -0.51, w, w * 0.81, False)


batch = grove
autumn = ["742628", "973025", "c4411c", "c95e22", "d78028", "8e2123"]
fronds = ["708439", "829444", "405c35", "4a652b", "69813d", "9b9e48"]


def blade(o, along, across, color):
    # Fold on the center vein.
    tip = o + along
    p = o + along * 0.44 + up * across.length * 0.22
    face(color, o, p - across, tip, p + across)


def fern(o, size):
    for i in range(8):
        d = radial(tau * i / 8 + u(-0.17, 0.17))
        r = up.cross(d)
        c = pick(fronds)
        w = size * u(0.69, 1.1)
        p = o
        for k in range(1, 7):
            t = k / 6
            q = o + w * (d * t + up * t * (1.85 - 1.57 * t))
            face(
                c,
                p - r * w * 0.016,
                q - r * w * 0.016,
                q + r * w * 0.016,
                p + r * w * 0.016,
            )
            for sign in (-1, 1):
                tip = (r * sign * 0.22 * (1 - t * 0.8) + d * 0.14 + up * 0.06) * w
                blade(
                    q,
                    tip,
                    up.cross(tip).normalized() * w * 0.044,
                    tint(c, 0.75 + t * 0.41),
                )
            p = q


for i in range(480):
    x, y = u(-9, 9), u(-5.3, 6.8)
    if abs(x) < 1.64 or abs(y) < 1.32 or 1.65 < x < 6.2 and y > 2:
        continue
    # Keep the mill steps and the initial player's silhouette clear.
    if 2.26 < x < 5.25 and y > 0:
        x += 3
    if -7.8 < x < -2.7 and 1.32 < y < 2.8:
        y += 1.36
    if -4.3 < x < -2.52 and -2.4 < y < -1.3:
        y -= 1.03
    origin = V((x, y, 0))
    if i % 5 == 0:
        fern(origin, u(0.33, 0.68))
    for j in range(10):
        d = radial(u(0, tau))
        base = origin + d * u(0.02, 0.28)
        blade(
            base,
            d * u(0.11, 0.32) + up * u(0.18, 0.47),
            up.cross(d) * u(0.02, 0.082),
            pick(fronds),
        )
    if i % 7 == 1:
        for _ in range(3):
            a = origin + radial(u(0, tau)) * 0.18
            q = a + up * u(0.36, 0.73)
            prism(a, q, 0.012, "596533", 3)
            for k in range(6):
                center = q - up * k * 0.041 + radial(2.38 * k) * 0.044
                stone(*center, 0.035, pick(["e7c5d3", "ba699f", "d475ab"]), 0.044)

for i in range(510):
    x = u(-8, 8)
    if abs(x) < 2.24:
        continue
    y = u(-1.52, 1.52)
    d = radial(u(0, tau)) * u(0.046, 0.15)
    blade(V((x, y, -0.01)), d + up * 0.011, up.cross(d) * 0.45, pick(autumn))


def limb(path, radii):
    # Twisted taper with continuous bark ridges.
    tone = [
        "473128",
        "312422",
        "524034",
        "372721",
        "42302a",
        "2c2321",
        "473931",
        "382a26",
    ]
    axis = (path[-1] - path[0]).normalized()
    a = axis.orthogonal().normalized()
    b = axis.cross(a)
    prev = []
    for k, (p, r) in enumerate(zip(path, radii)):
        ring = []
        for j in range(8):
            t = j * tau / 8 + k * 0.13
            ring.append(p + (a * cos(t) + b * sin(t)) * r * u(0.91, 1.12))
        if k:
            for j in range(8):
                face(tone[j], prev[j - 1], prev[j], ring[j], ring[j - 1])
        prev = ring


def spray(o, scale, color):
    # Descending sprays of pointed leaves with gaps between them.
    for j in range(13):
        d = radial(j * 2.4)
        base = o + d * u(0.04, 0.53) * scale + up * u(-0.23, 0.18) * scale
        c = tint(color, u(0.69, 1.14))
        for k in range(6):
            direction = radial(j * 2.4 + u(-1.7, 1.7))
            width = u(0.045, 0.129) * scale
            origin = base + direction * u(0, 0.12) * scale
            blade(
                origin,
                (direction * u(0.17, 0.39) + up * u(-0.29, 0.13)) * scale,
                up.cross(direction) * width,
                c,
            )


def maple(x, y, h, colors):
    base = V((x, y, -0.07))
    axis = radial(u(0, tau))
    trunk = [
        base + up * h * t + axis * h * b
        for t, b in [(0, 0), (0.13, 0.01), (0.37, 0.074), (0.59, 0.026), (0.85, 0.15)]
    ]
    limb(trunk, [h * s for s in [0.14, 0.092, 0.064, 0.057, 0.023]])
    for j in range(9):
        d = radial(j * tau / 9)
        limb(
            [
                trunk[1],
                base + d * h * 0.12 + up * 0.24,
                base + d * h * 0.31 + up * 0.11,
                base + d * h * 0.42,
            ],
            [h * r for r in [0.057, 0.053, 0.026, 0.01]],
        )
    for j in range(10):
        d = radial(j * 2.4)
        normal = up.cross(d)
        p = trunk[2 if j % 2 else 3]
        q = p + (d * 0.115 + up * u(0.07, 0.25)) * h
        r = q + (d * 0.175 + normal * u(-0.1, 0.1) + up * 0.059) * h
        limb([p, q, r], [h * a for a in [0.05, 0.034, 0.021]])
        c = pick(colors)
        for side in (-1, 1):
            t = r + (normal * side * 0.12 + up * u(0.05, 0.19)) * h
            s = t + d * 0.13 * h + up * h * 0.04
            limb([r, t, s], [h * a for a in (0.022, 0.014, 0.004)])
            spray(s, h * 0.245, c)
            spray(t, h * 0.19, pick(colors))
    spray(trunk[-1], h * 0.32, pick(colors))


for x, y, h in [
    (-5.6, 4.3, 4.4),
    (-2.75, 6.1, 4.3),
    (7.6, 3.45, 4.6),
    (-8.7, 3.2, 4.1),
]:
    maple(x, y, h, autumn)
for x, y in [(-7, 5.8), (-4.9, 7.1), (-2.3, 8.9), (2.3, 9.1), (6.7, 6.7)]:
    maple(x, y, 5.2, ["152f33", "29433a", "243732", "203334"])


# A raised far bank closes the sightline behind the wheel in the battle camera.
batch = basalt
for i in range(29):
    crag(-12 + i * 0.93, u(11.6, 13.2), -0.7, u(1.4, 2.1), u(2.4, 4.7))
for i in range(16):
    crag(u(9.4, 11.4), u(1.75, 6.6), -0.1, u(0.71, 1.59), u(0.8, 1.65))

batch = grove
for i in range(32):
    root = (
        V((u(-9, 11), u(10.3, 15.6), 0))
        if i < 24
        else V((u(9.5, 13.2), u(2.1, 7.8), 0))
    )
    h = u(4.6, 8.4)
    prism(root, root + up * h, 0.21, "302824", 6, 0.07)
    for j in range(6):
        crown = root + up * h * (0.26 + j * 0.132)
        span = (6 - j) * 0.27
        crown_color = pick(["173022", "19302b", "233e39", "15272a"])
        for k in range(14):
            arm = radial(tau * k / 14)
            end = crown + arm * span * u(0.8, 1.24) - up * u(0.11, 0.44)
            width = up.cross(arm) * span * 0.43
            face(crown_color, end - width, end, crown + up * 0.93)
            face(crown_color, end, end + width, crown + up * 0.93)

for x, y, z in [
    (-2.53, -1.57, 0.035),
    (-6.1, -1.7, 0.08),
    (-5.7, 2.73, 0.06),
    (-2.75, 1.78, 0.01),
    (-2.12, -2.23, 0.35),
    (2, -2.45, 0.27),
    (4.9, -1.96, 0.33),
    (5.82, 1.45, 0.08),
    (-7.63, 1.54, 0.02),
    (-4.64, -2.2, 0.33),
    (-1.8, 2.54, 0.17),
    (7.67, 1.78, 0.17),
]:
    fern(V((x, y, z)), u(0.54, 0.83))


def bake(name, faces, origin, lit=False):
    mesh = bpy.data.meshes.new(name)
    vertices, polygons, colors = [], [], []
    for c, points in faces:
        polygons.append(range(len(vertices), len(vertices) + len(points)))
        vertices.extend(points)
        colors.extend(c * len(points))
    mesh.from_pydata(vertices, [], polygons)
    attr = mesh.color_attributes.new(name="Color", type="FLOAT_COLOR", domain="POINT")
    attr.data.foreach_set("color", colors)
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    tree = mat.node_tree
    color = tree.nodes.new("ShaderNodeVertexColor")
    color.layer_name = "Color"
    shader = tree.nodes.get("Principled BSDF")
    tree.links.new(color.outputs[0], shader.inputs["Base Color"])
    shader.inputs["Roughness"].default_value = 0.92
    if lit:
        shader.inputs["Emission Color"].default_value = (1, 0.38, 0.045, 1)
        shader.inputs["Emission Strength"].default_value = 1.5
    mesh.materials.append(mat)
    obj = bpy.data.objects.new(name, mesh)
    obj.location = origin
    bpy.context.collection.objects.link(obj)


bake("Earth", earth, (0, 0, 0))
bake("Basalt", basalt, (0, 0, 0))
bake("Grove", grove, (0, 0, 0))
bake("MillWorks", static, (0, 0, 0))
bake("MillWheel", wheel, (1.2, 4, 1.14))
bake("Lamplight", glow, (0, 0, 0), True)
out = Path(__file__).resolve().parents[1] / "godot/assets/mill.glb"
bpy.ops.export_scene.gltf(filepath=str(out), export_format="GLB", export_yup=True)

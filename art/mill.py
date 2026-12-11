"""Rebuild with blender -b --factory-startup --python art/mill.py.

Coordinates are in metres. Blender +Y is north (Godot -Z).
One vertex-coloured mesh per moving part, plus an emissive layer.
"""

from functools import cache
from math import cos, pi, sin, tau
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


wood = ["81432a", "965230", "ab6438", "b97a49", "985735"]
dark, iron, gold = "492829", "334050", "d9a04d"
rocks = ["576471", "748185", "838b86", "626d78"]
grass = ["457754", "588555", "3c7151", "5d8c51", "679251"]
leaves = ["14524a", "21684d", "29805a", "469551", "699f47"]


def lantern(x, y, z):
    global batch
    for k in (-1, 1):
        box((x, y, z + 0.185 * k), (0.31, 0.31, 0.07), iron)
    for i in (-1, 1):
        for j in (-1, 1):
            box((x + i * 0.108, y + j * 0.108, z), (0.032, 0.032, 0.35), dark)
    prism((x, y, z + 0.22), (x, y, z + 0.35), 0.21, gold, 6, 0.06)
    batch = glow
    box((x, y, z), (0.21, 0.21, 0.32), "ffc55c")
    batch = static


# Creek, rocky banks and grassy terraces
box((0, 0, -0.51), (4, 52, 0.3), "177583")
for i in range(420):
    box(
        (u(-1.52, 1.52), u(-14, 14), u(-0.359, -0.35)),
        (u(0.012, 0.08), u(0.1, 1.15), 0.002),
        pick(["228893", "278292", "37989d", "68c5b9"]),
        u(-0.12, 0.12),
    )

for s in (-1, 1):
    box((s * 13.45, 0, -0.57), (23.8, 52, 1.08), "477b4e")
    for i in range(155):
        y = u(-14, 14)
        stone(
            s * u(1.32, 1.74),
            y,
            -0.36,
            u(0.14, 0.46),
            pick(rocks),
            u(0.24, 0.32 if abs(y) < 1.3 else 0.54),
        )
    for i in range(390):
        x, y = s * u(1.8, 16), u(-14, 14)
        prism(
            (x, y, -0.06),
            (x, y, u(-0.029, -0.018)),
            min(abs(x) - 1.3, u(0.18, 1.45)),
            pick(grass),
            7,
        )
    # Dirt track with scattered flagstones
    for i in range(140):
        x = 1.8 + i * 0.12
        y = sin(x * 0.8) * 0.24
        prism(
            (s * x, y, -0.12),
            (s * x, y, -0.013 + i * 0.00006),
            u(1.03, 1.34),
            pick(["a57548", "ad804e", "ae7f51", "b08050"]),
            9,
        )
        for _ in range(2):
            stone(
                s * x,
                y + u(-1.38, 1.38),
                -0.007,
                u(0.025, 0.21),
                pick(["d6aa6e", "92653e", "bd9361"]),
                u(0.008, 0.023),
            )

# Bridge
for i in range(19):
    x = (i - 9) * 0.234
    box((x, 0, -0.09), (0.225, u(2.34, 2.49), 0.18), pick(wood), u(-0.008, 0.008))
    for y in (-0.91, 0.91):
        prism((x, y, 0), (x, y, 0.013), 0.031, iron, 6)
for s in (-1, 1):
    y = s * 1.12
    for h in (-0.18, 0.51):
        box((0, y, h), (4.46, 0.135, 0.16), dark if h < 0 else wood[1])
    for x in (-2.05, 0, 2.05):
        h = 1.28 if x and s == 1 else 0.76
        box((x, y, h / 2 - 0.22), (0.24, 0.24, h + 0.44), dark)
        for z in (0.175, h - 0.1):
            box((x, y, z), (0.27, 0.27, 0.085), iron)
        box((x, y, h), (0.3, 0.3, 0.072), wood[3])
        if h > 1:
            lantern(x, y, 1.5)

# Timber-frame mill
box((4, 4, 1.58), (4, 3.4, 3.16), "dda960")
for j in range(3):
    for i in range(8):
        box((2.25 + i * 0.5, 2.27, 0.096 + j * 0.185), (0.48, 0.22, 0.178), pick(rocks))
    for x in (2, 6):
        for i in range(7):
            box(
                (x, 2.55 + i * 0.49, 0.096 + j * 0.185),
                (0.19, 0.47, 0.178),
                pick(rocks),
            )
for x in (2, 3.23, 4.77, 6):
    box((x, 2.22, 1.85), (0.165, 0.19, 2.65), dark)
for z in (0.61, 2.43, 3.13):
    box((4, 2.22, z), (4.28, 0.19, 0.16), dark)
    for x in (2, 6):
        box((x, 4, z), (0.18, 3.5, 0.16), dark)
for y in (2.33, 3.97, 5.64):
    box((6, y, 1.84), (0.18, 0.17, 2.64), dark)
for x in (2.62, 5.38):
    y = 2.18
    box((x, y, 1.56), (0.85, 0.19, 1.12), dark)
    batch = glow
    box((x, y - 0.105, 1.56), (0.68, 0.03, 0.9), "ffb345")
    batch = static
    box((x, y - 0.13, 1.56), (0.057, 0.04, 1), dark)
    box((x, y - 0.13, 1.56), (0.83, 0.04, 0.06), dark)
    box((x, y - 0.12, 0.99), (1, 0.27, 0.12), wood[1])
for y in (3.17, 4.83):
    box((6.065, y, 1.53), (0.16, 0.92, 1.22), dark)
    for k in (-1, 1):
        batch = glow
        box((6.15, y + k * 0.18, 1.53), (0.04, 0.31, 0.97), "ffb345")
        batch = static
box((4, 2.22, 1.18), (1.42, 0.28, 2.36), dark)
for i in range(7):
    box((3.46 + i * 0.18, 2.06, 1.08), (0.172, 0.1, 2.16), pick(wood))
for h in (0.4, 1.87):
    box((4, 1.98, h), (1.28, 0.084, 0.102), iron)
stone(4.41, 1.94, 1, 0.09, gold)
lantern(3.2, 2, 1.55)
for i in range(3):
    box((4, 1.12 + i * 0.33, 0.02 + i * 0.05), (1.74, 0.38, 0.12), pick(rocks))
# Gables and overlapping blue slate tiles
face("d39556", (2, 2.29, 3.1), (6, 2.29, 3.1), (4, 2.29, 5.13))
face("d39556", (6, 5.7, 3.1), (2, 5.7, 3.1), (4, 5.7, 5.13))
for i in range(-2, 3):
    h = 2 - abs(i) * 0.55
    box((4 + i * 0.55, 2.2, 3.12 + h / 2), (0.12, 0.17, h), dark)
for s in (-1, 1):
    box((4 + s * 1.22, 4, 3.93), (3.55, 4.27, 0.18), dark, 0, s * pi / 4)
    for i in range(10):
        for j in range(10):
            k = 0.11 + i * 0.25
            box(
                (4 + s * k, 2.04 + j * 0.437, 5.34 - k + u(-0.024, 0.024)),
                (0.49, 0.43, 0.095),
                pick(["354358", "405775", "396079", "49758b", "46657b"]),
                0,
                s * 0.72,
            )
    box((4 + s * 1.25, 1.78, 3.98), (3.66, 0.22, 0.25), wood[0], 0, s * pi / 4)
box((4, 4, 5.38), (0.31, 4.75, 0.24), dark)
for j in range(9):
    box((5.31, 4.78, 3.92 + j * 0.21), (0.62, 0.62, 0.2), pick(rocks))
box((5.31, 4.78, 5.81), (0.8, 0.8, 0.24), dark)

# Separate rotating paddle wheel. Local origin on axle
batch = wheel
prism((-0.68, 0, 0), (1, 0, 0), 0.18, dark, 10)
prism((-0.69, 0, 0), (-0.47, 0, 0), 0.28, iron, 10)
for j in range(20):
    t = j * tau / 20
    y, z = cos(t), sin(t)
    for x in (-0.37, 0.37):
        box((x, 1.16 * y, 1.16 * z), (0.38, 0.11, 0.145), wood[1], pi / 2, t)
        if j % 2 == 0:
            prism((x, 0, 0), (x, 1.18 * y, 1.18 * z), 0.092, dark, 5)
    prism(
        (-0.46, 1.29 * y, 1.29 * z),
        (0.46, 1.29 * y, 1.29 * z),
        0.153,
        pick(wood),
        4,
        axis=(0, y, z),
    )
batch = static


# Pine boughs, deciduous canopy, low brush and meadow flowers
def pine(x, y, h):
    prism((x, y, -0.06), (x, y, h * 0.84), h * 0.066, dark, 8, h * 0.016)
    for j in range(4):
        z = h * (0.21 + j * 0.166)
        r = h * (0.25 - j * 0.035)
        for i in range(10):
            t = i * tau / 10
            a = V((x, y, z))
            p = a + V((cos(t) * r, sin(t) * r, u(-0.14, 0.11)))
            q = a + V((cos(t + 0.67) * r, sin(t + 0.67) * r, 0.07))
            face(leaves[j], q, p, a)
            face(leaves[j + 1], p, q, a + V((0, 0, h * 0.32)))


for _ in range(110):
    x, y = u(-17, 17), u(-13, 15)
    if (
        abs(x) < 2
        or abs(y) < 3
        or (0 < x < 7 and 0 < y < 7)
        or (y < 0 and -9 < x < 10 and y > -8)
    ):
        continue
    pine(x, y, u(2.4, 6.2))
for x, y in [(-4, 4), (-7, 2.7), (-2.65, 5.8), (8, 3.2), (7, 6.6), (-10, -6)]:
    prism((x, y, 0), (x + 0.27, y, 3.8), 0.31, dark, 8, 0.165)
    for i in range(12):
        a, b = u(-1.26, 1.26), u(-1.26, 1.26)
        z = 4 - (a * a + b * b) * 0.62
        prism((x, y, 1.4), (x + a, y + b, z), 0.122, dark, 6, 0.065)
        stone(
            x + a,
            y + b,
            z,
            u(0.78, 1.3),
            pick(["ce6227", "e6922f", "f3af43", "bc4c27"]),
        )
for _ in range(360):
    x, y = u(-11, 12), u(-9, 10)
    if abs(x) < 1.78 or abs(y) < 1.44 or (1.5 < x < 6.35 and 0 < y < 6.1):
        continue
    r = u(0.14, 0.68)
    stone(x, y, -0.05, r, pick(rocks + leaves))
    for i in range(7):
        a, b = x + u(-0.77, 0.77), y + u(-0.36, 0.36)
        if abs(b) < 1.3 or abs(a) < 1.65:
            continue
        for j in range(3):
            face(
                pick(grass + ["a3b951"]),
                (a - 0.07, b, -0.03),
                (a + 0.07, b, -0.03),
                (a + u(-0.18, 0.18), b + u(-0.08, 0.08), u(0.12, 0.34)),
            )
        if i == 1:
            prism(
                (a, b, 0.1),
                (a, b, 0.22),
                0.067,
                pick(["ffc341", "f99f36", "e5c9ff"]),
                5,
                0.028,
            )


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


bake("MillValley", static, (0, 0, 0))
bake("MillWheel", wheel, (1.2, 4, 1.14))
bake("Lamplight", glow, (0, 0, 0), True)
out = Path(__file__).resolve().parents[1] / "godot/assets/mill.glb"
bpy.ops.export_scene.gltf(filepath=str(out), export_format="GLB", export_yup=True)

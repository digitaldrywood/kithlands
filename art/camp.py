"""Build Old Mill camp and farm. blender -b --factory-startup -P art/camp.py

Every mesh has a local ground pivot. Blender +Y points upriver (-Z in Godot).
"""

import itertools
from math import cos, sin, tau
from pathlib import Path
from random import Random

import bpy
from mathutils import Vector as V

out = Path(__file__).resolve().parents[1] / "godot/assets"
bpy.ops.wm.read_factory_settings(use_empty=True)
rand = Random(465)
u, pick = rand.uniform, rand.choice
verts, faces, pigments = [], [], []
up = V((0, 0, 1))


def radial(a):
    return V((cos(a), sin(a), 0))


def face(color, *points):
    faces.append(tuple(range(len(verts), len(verts) + len(points))))
    verts.extend(points)
    pigments.append(color)


def export(name):
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(verts, [], faces)
    palette = list(dict.fromkeys(pigments))
    for code in palette:
        mat = bpy.data.materials.new(name + "_" + code)
        mat.use_nodes = True
        mat.use_backface_culling = False
        inp = mat.node_tree.nodes["Principled BSDF"].inputs
        rgb = tuple((v / 255) ** 2.2 for v in bytes.fromhex(code)) + (1,)
        inp["Base Color"].default_value = rgb
        inp["Roughness"].default_value = 0.76
        if code in (gold, iron):
            inp["Metallic"].default_value = 0.43
            inp["Roughness"].default_value = 0.36
        if code in emission:
            inp["Emission Color"].default_value = rgb
            inp["Emission Strength"].default_value = emission[code]
        mesh.materials.append(mat)
    for poly, code in zip(mesh.polygons, pigments):
        poly.material_index = palette.index(code)
    obj = bpy.data.objects.new(name, mesh)
    bpy.context.collection.objects.link(obj)
    bpy.ops.export_scene.gltf(
        filepath=str(out / (name + ".glb")), export_format="GLB", export_yup=True
    )
    bpy.data.objects.remove(obj, do_unlink=True)
    verts.clear()
    faces.clear()
    pigments.clear()


def box(p, dims, c, yaw=0):
    a, b, d = (
        radial(yaw) * dims[0] / 2,
        radial(yaw + tau / 4) * dims[1] / 2,
        up * dims[2] / 2,
    )
    ring = [V(p) + a * i + b * j for i, j in ((-1, -1), (1, -1), (1, 1), (-1, 1))]
    bottom, top = [[r + k * d for r in ring] for k in (-1, 1)]
    face(c, *reversed(bottom))
    face(c, *top)
    for i in range(4):
        face(c, bottom[i - 1], bottom[i], top[i], top[i - 1])


def rod(a, b, width, c, n=9, tip=None):
    a, b = V(a), V(b)
    axis = (b - a).normalized()
    x = axis.orthogonal().normalized()
    y = axis.cross(x)
    ring = [cos(i * tau / n) * x + sin(i * tau / n) * y for i in range(n)]
    lo = [a + r * width for r in ring]
    hi = [b + r * (tip if tip is not None else width) for r in ring]
    face(c, *reversed(lo))
    face(c, *hi)
    for i in range(n):
        face(c, lo[i - 1], lo[i], hi[i], hi[i - 1])


def tower(p, profile, n=10):
    x, y, z = p
    for (h1, r1, _), (h2, r2, c) in itertools.pairwise(profile):
        rod((x, y, z + h1), (x, y, z + h2), r1, c, n, r2)


gold, iron = "d69849", "454552"
oak = ["542d1e", "62371d", "825131", "402018"]
ink, cloth, cream = "142b34", "125452", "dfac60"
amber, blue, berry = "ff7511", "23a6b9", "9848df"
emission = {amber: 1.6, blue: 0.46, berry: 0.27}


def bench():
    # Posts and a sloped, scalloped canvas fly with brass finials.
    for x in (-0.83, 0.83):
        box((x, 0.39, 1.11), (0.11, 0.12, 2.34), oak[1])
        for z in (0.05, 0.92, 1.91, 2.23):
            box((x, 0.39, z), (0.135, 0.145, 0.066), iron)
        tower(
            (x, 0.39, 2.25),
            [(0, 0.082, None), (0.065, 0.085, gold), (0.18, 0.01, gold)],
        )
        rod((x, 0.38, 1.5), (x, -0.50, 1.9), 0.035, oak[2])
    box((0, -0.5, 1.908), (1.93, 0.066, 0.061), oak[0])
    for i in range(9):
        x = -0.99 + i * 0.22
        color = cloth if i % 2 else ink

        def point(q, t, x=x):
            return (
                x + q * 0.22,
                0.58 - t * 1.13,
                2.24 - 0.25 * t - 0.12 * sin(t * tau / 2) - 0.026 * sin(q * tau / 2),
            )

        for j in range(4):
            a, b = j / 4, (j + 1) / 4
            for k in range(7):
                t = k / 7
                face(
                    color,
                    point(a, t),
                    point(a, t + 1 / 7),
                    point(b, t + 1 / 7),
                    point(b, t),
                )
            z1 = 1.87 - 0.065 * sin(a * tau / 2)
            z2 = 1.87 - 0.065 * sin(b * tau / 2)
            pa, pb = (x + a * 0.22, -0.554, z1), (x + b * 0.22, -0.554, z2)
            face(color, point(a, 1), pa, pb, point(b, 1))
            face(
                cream, pa, (pa[0], -0.554, z1 - 0.017), (pb[0], -0.554, z2 - 0.017), pb
            )
    # Brass kingfisher feathers in the center of the awning.
    for x in (-0.44, 0, 0.44):
        for sign in (-1, 1):
            a = (x, -0.561, 1.847)
            b = (x + 0.072 * sign, -0.561, 1.939)
            c = (x, -0.561, 1.881)
            face(cream, a, b, c)
    # Joinery, leg wraps, papers, glass and parchment rolls.
    for x in (-0.64, 0.64):
        for y in (-0.23, 0.28):
            box((x, y, 0.4), (0.122, 0.13, 0.89), oak[0])
            for z in (0.12, 0.72):
                box((x, y, z), (0.138, 0.146, 0.072), iron)
    for i in range(5):
        box((0, -0.31 + i * 0.165, 0.86), (1.58, 0.158, 0.083), oak[i % 3])
        for x in (-0.65, 0.65):
            rod(
                (x, -0.31 + i * 0.165, 0.899),
                (x, -0.31 + i * 0.165, 0.907),
                0.018,
                iron,
            )
    for i in range(4):
        box((0, -0.15 + i * 0.115, 0.22), (1.32, 0.112, 0.071), oak[i])
    for j in range(6):
        box(
            (-0.3 + u(-0.03, 0.03), 0.04, 0.28 + j * 0.057),
            (0.49, 0.28, 0.052),
            pick([ink, oak[1], oak[3]]),
            u(-0.26, 0.26),
        )
    box((-0.09, -0.11, 0.909), (0.46, 0.33, 0.012), cream, 0.08)
    for i in range(6):
        box(
            (-0.09, -0.22 + i * 0.034, 0.919),
            (u(0.14, 0.29), 0.009, 0.004),
            oak[1],
            0.08,
        )
    for x in (-0.34, 0.16):
        rod((x, -0.28, 0.93), (x, 0.13, 0.93), 0.034, cream)
    for x, y, c in ((0.39, 0.19, blue), (0.58, 0.16, amber), (0.47, -0.08, berry)):
        tower(
            (x, y, 0.9),
            [
                (0, 0.065, None),
                (0.07, 0.085, c),
                (0.145, 0.035, c),
                (0.176, 0.035, c),
                (0.19, 0.05, gold),
                (0.214, 0.035, oak[2]),
            ],
        )
    for i in range(4):
        rod(
            (-0.59 + i * 0.11, 0.32, 0.92), (-0.59 + i * 0.11, 0.32, 1.25), 0.049, cream
        )
    # Pendant light over the counter.
    rod((-0.5, -0.48, 1.94), (-0.5, -0.48, 1.63), 0.011, iron)
    tower(
        (-0.5, -0.48, 1.29),
        [
            (0, 0.07, None),
            (0.035, 0.13, gold),
            (0.067, 0.11, iron),
            (0.30, 0.11, amber),
            (0.33, 0.154, iron),
            (0.414, 0.035, gold),
        ],
        6,
    )
    for i in range(6):
        a = radial(i * tau / 6) * 0.111 + V((-0.5, -0.48, 1.35))
        rod(a, a + up * 0.25, 0.012, iron)
    # Grain and scuffs across the countertop.
    for i in range(84):
        x, y = u(-0.765, 0.56), u(-0.376, 0.39)
        face(
            pick([oak[2], oak[3]]),
            (x, y, 0.903),
            (x + u(0.04, 0.19), y + 0.007, 0.903),
            (x, y + 0.01, 0.903),
        )
    # Cask with staves and two iron hoops.
    p = V((-1.12, -0.12, -0.035))
    tower(
        p,
        [
            (0, 0.23, None),
            (0.35, 0.271, oak[1]),
            (0.7, 0.23, oak[1]),
            (0.72, 0.225, oak[2]),
        ],
        14,
    )
    for k in range(14):
        a = radial(k * tau / 14)
        rod(p + a * 0.23, p + a * 0.27 + up * 0.35, 0.011, oak[3])
        rod(p + a * 0.27 + up * 0.35, p + a * 0.23 + up * 0.7, 0.011, oak[3])
    for z in (0.08, 0.55):
        rod(p + up * z, p + up * (z + 0.066), 0.264, iron, 14)


def plot():
    box((0, 0, 0.037), (1.57, 0.95, 0.153), "3e2723")
    for y in (-0.49, 0.49):
        box((0, y, 0.05), (1.72, 0.078, 0.23), oak[2])
        for x in (-0.77, 0, 0.77):
            box((x, y, 0.066), (0.095, 0.113, 0.294), oak[0])
            rod((x, y, 0.21), (x, y, 0.221), 0.02, iron)
    for i in range(24):
        x = u(-0.68, 0.68)
        z = u(-0.012, 0.144)
        face(
            oak[0],
            (x, -0.531, z),
            (x + u(0.036, 0.167), -0.531, z + 0.007),
            (x, -0.531, z + 0.01),
        )
    for x in (-0.812, 0.812):
        box((x, 0, 0.045), (0.076, 0.945, 0.231), oak[1])
    for y in (-0.21, 0.21):
        rod((-0.74, y, 0.07), (0.74, y, 0.07), 0.136, "614135", 12)
        for i in range(86):
            x = u(-0.71, 0.71)
            offset = u(-0.12, 0.12)
            z = 0.206 - offset**2 * 4
            box(
                (x, y + offset, z),
                (u(0.02, 0.084), 0.043, 0.016),
                pick(["774933", "4e3023"]),
                u(0, tau),
            )


def plant(origin, height, herbal):
    o = V(origin)
    top = o + up * height
    rod(o, top, 0.016, "41622b", 5, 0.008)
    for k in range(12):
        angle = k * 2.4
        base = o + up * (height * 0.049 * k)
        radius = u(0.18, 0.27) * (1 - k / 21)
        axis = radial(angle) * radius
        tip = base + axis + up * radius * u(0.14, 1.15)
        mid = (base + tip) * 0.5 + up * 0.074
        normal = up.cross(axis) * 0.35
        for sign, color in [(1, "34582f"), (-1, "607e2b")]:
            face(color, base, mid + normal * sign, tip, mid)
    if herbal:
        for j in range(4):
            center = top - up * 0.046 * j
            for k in range(5):
                v = radial(tau * k / 5 + j)
                rod(
                    center,
                    center + v * (0.043 + 0.012 * j) + up * 0.035,
                    0.012,
                    berry,
                    5,
                    0.028,
                )
        rod(top, top + up * 0.062, 0.02, amber, 6)
    else:
        for j in range(3):
            p = o + up * (0.1 + 0.052 * j) + radial(2.4 * j) * 0.132
            tower(
                p,
                [
                    (0, 0.035, None),
                    (0.065, 0.094, "c83d12"),
                    (0.126, 0.052, "f5751f"),
                    (0.164, 0.012, "639336"),
                ],
                8,
            )


bench()
export("camp")
plot()
export("plot")
for y in (-0.21, 0.21):
    for i in range(4):
        plant((-0.54 + i * 0.36, y, 0.18), u(0.35, 0.52), False)
export("crop")
for i in range(8):
    plant(radial(i * 2.4) * u(0.13, 0.37) - up * 0.025, u(0.45, 0.81), True)
export("herbs")

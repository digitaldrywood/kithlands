"""Build Old Mill actors. Run blender -b -t 2 --factory-startup -P art/actors.py."""

import itertools
from math import cos, sin, tau
from pathlib import Path

import bpy
from mathutils import Vector

ASSETS = Path(__file__).resolve().parents[1] / "godot" / "assets"
bpy.ops.wm.read_factory_settings(use_empty=True)


def pigment(name, hex_color, metal=0, glow=0):
    mat = bpy.data.materials.new(name)
    color = [pow(value / 255, 2.2) for value in bytes.fromhex(hex_color)] + [1]
    mat.diffuse_color = color
    mat.use_nodes = True
    shader = mat.node_tree.nodes["Principled BSDF"].inputs
    shader["Base Color"].default_value = color
    shader["Metallic"].default_value = metal
    shader["Roughness"].default_value = 0.43 if metal else 0.73
    if glow:
        shader["Emission Color"].default_value = color
        shader["Emission Strength"].default_value = glow
    return mat


blue = pigment("Kingfisher", "2653a5")
sky = pigment("Silken warp", "456eba")
ink = pigment("Wool", "33303b")
navy = pigment("Stormblue", "11285b")
dark = pigment("Shadow", "19161f")
brass = pigment("Antique gold", "b57730", 0.38)
gold = pigment("Gold thread", "f6bc5d", 0.22)
hide = pigment("Chestnut", "814431")
leather = pigment("Suede", "4c3028")
steel = pigment("Tempered steel", "526179", 0.42)
silver = pigment("Silver", "a8b8cf", 0.45)
skin = pigment("Sunburnt", "c87b51")
hair = pigment("Walnut", "38241e")
lock = pigment("Oak", "563728")
purple = pigment("Thistle", "4d2f4f")
violet = pigment("Fur", "744463")
web = pigment("Burgundy", "7e3152")
rose = pigment("Vein", "ba5873")
eyes = pigment("Amber", "ff982a", glow=2)


# Draft in Godot axes. Mesh pieces are merged per articulated pivot.
def xyz(p):
    return Vector((p[0], -p[2], p[1]))


class Part:
    def __init__(self, name, pivot, parent=None):
        self.name = name
        self.pivot = xyz(pivot)
        self.parent = parent
        self.verts, self.faces, self.colors = [], [], []
        self.lookup = {}
        parts.append(self)

    def face(self, color, *points):
        indices = []
        for point in points:
            key = (tuple(point), color)
            if key not in self.lookup:
                self.lookup[key] = len(self.verts)
                self.verts.append(xyz(point) - self.pivot)
            indices.append(self.lookup[key])
        self.faces.append(tuple(indices))
        self.colors.append(color)

    def build(self):
        mesh = bpy.data.meshes.new(self.name)
        mesh.from_pydata(self.verts, [], self.faces)
        palette = list(dict.fromkeys(self.colors))
        for mat in palette:
            mesh.materials.append(mat)
        for poly, mat in zip(mesh.polygons, self.colors):
            poly.material_index = palette.index(mat)
            poly.use_smooth = True
        self.obj = bpy.data.objects.new(self.name, mesh)
        bpy.context.collection.objects.link(self.obj)
        self.obj.location = self.pivot
        if self.parent:
            self.obj.parent = self.parent.obj
            self.obj.location -= self.parent.pivot

    def rings(self, mat, *rows, n=14):
        prev = None
        for j, (x, y, z, w, d) in enumerate(rows):
            ring = [(x + w * sin(tau * i / n), y, z + d * cos(tau * i / n)) for i in range(n)]
            col = mat[j - 1] if isinstance(mat, list) else mat
            if prev:
                for i in range(n):
                    self.face(col, prev[i - 1], prev[i], ring[i], ring[i - 1])
            else:
                self.face(mat[0] if isinstance(mat, list) else mat, *reversed(ring))
            prev = ring
        self.face(col, *prev)

    def oval(self, mat, x, y, z, w, h, d, n=14):
        self.rings(
            mat,
            *(
                (x, y + h * a, z, w * b, d * b)
                for a, b in [(-0.96, 0.28), (-0.57, 0.82), (0, 1), (0.57, 0.82), (0.96, 0.28)]
            ),
            n=n,
        )

    def rod(self, mat, a, b, width, tip=None):
        axis = (Vector(b) - Vector(a)).normalized()
        u = axis.orthogonal().normalized()
        v = axis.cross(u)
        offsets = [cos(tau * i / 6) * u + sin(tau * i / 6) * v for i in range(6)]
        end = tip if tip is not None else width
        p = [Vector(a) + width * o for o in offsets]
        q = [Vector(b) + end * o for o in offsets]
        for i in range(6):
            self.face(mat, p[i - 1], p[i], q[i], q[i - 1])
        self.face(mat, *reversed(p))
        self.face(mat, *q)


def export(name):
    for part in parts:
        part.build()
    bpy.ops.export_scene.gltf(
        filepath=str(ASSETS / (name + ".glb")),
        export_format="GLB",
        export_animations=False,
        export_yup=True,
    )
    bpy.ops.object.select_all(action="SELECT")
    bpy.ops.object.delete()
    parts.clear()


parts = []

if __name__ == "__main__":
    h = Part("Traveler", (0, 0, 0))
    # Fitted gambeson, split skirt plates, cuirass, bandolier and belt.
    h.rings(
        [brass, leather, ink, steel, steel, steel],
        (0, 0.78, 0, 0.234, 0.165),
        (0, 0.80, 0, 0.236, 0.166),
        (0, 1.04, 0, 0.166, 0.121),
        (0, 1.13, 0, 0.164, 0.114),
        (0, 1.28, 0, 0.185, 0.131),
        (0, 1.46, 0.01, 0.237, 0.154),
        (0, 1.59, 0, 0.153, 0.099),
    )
    for j in range(12):
        a = j * tau / 12
        x, z = sin(a), cos(a)
        h.rod(hide, (x * 0.229, 0.785, z * 0.161), (x * 0.177, 1.04, z * 0.125), 0.013)
        h.oval(brass, x * 0.234, 0.829, z * 0.161, 0.013, 0.013, 0.013, 6)
    for y in (1.13, 1.21, 1.29):
        h.rings(
            [brass, steel],
            (0, y, 0, 0.194, 0.144),
            (0, y + 0.012, 0, 0.196, 0.146),
            (0, y + 0.082, 0, 0.186, 0.138),
        )
    h.rings(
        [brass, leather, brass],
        (0, 1.013, 0, 0.191, 0.139),
        (0, 1.026, 0, 0.195, 0.142),
        (0, 1.097, 0, 0.195, 0.142),
        (0, 1.106, 0, 0.189, 0.14),
    )
    h.oval(gold, 0, 1.06, 0.148, 0.058, 0.051, 0.018, 8)
    h.oval(leather, 0, 1.06, 0.161, 0.035, 0.032, 0.01, 8)
    h.rod(hide, (-0.169, 1.568, 0.12), (0.141, 1.102, 0.147), 0.037)
    h.rod(gold, (-0.082, 1.427, 0.153), (-0.053, 1.386, 0.16), 0.028)
    for s, side in [(-1, "L"), (1, "R")]:
        h.oval(hide, s * 0.201, 1.002, 0.07, 0.066, 0.092, 0.083, 8)
        h.oval(leather, s * 0.206, 1.032, 0.077, 0.073, 0.056, 0.084, 8)
        h.oval(brass, s * 0.28, 1.023, 0.077, 0.01, 0.014, 0.014, 6)
        x = s * 0.114
        leg = Part("Thigh" + side, (x, 0.932, 0), h)
        leg.rings(
            ink,
            (x, 0.484, 0.02, 0.079, 0.08),
            (x, 0.675, 0, 0.103, 0.104),
            (x, 0.895, 0, 0.111, 0.115),
            (x, 0.968, 0, 0.088, 0.091),
        )
        boot = Part("Boot" + side, (x, 0.506, 0.02), leg)
        boot.rings(
            [dark, leather, hide, leather, leather, hide, brass],
            (x, 0.004, 0.071, 0.092, 0.162),
            (x, 0.038, 0.071, 0.098, 0.166),
            (x, 0.102, 0.065, 0.096, 0.154),
            (x, 0.145, 0.012, 0.081, 0.096),
            (x, 0.213, 0, 0.076, 0.079),
            (x, 0.378, 0, 0.094, 0.099),
            (x, 0.443, 0, 0.104, 0.106),
            (x, 0.459, 0, 0.102, 0.104),
        )
        boot.oval(steel, x, 0.493, 0.088, 0.086, 0.098, 0.044, 10)
        boot.oval(silver, x, 0.504, 0.117, 0.061, 0.071, 0.016, 8)
        for y in (0.17, 0.33, 0.395):
            boot.rings(hide, (x, y, 0, 0.096, 0.102), (x, y + 0.028, 0, 0.098, 0.104))
            boot.oval(brass, x + s * 0.095, y + 0.014, 0.025, 0.012, 0.019, 0.025, 6)
        # Banded pauldrons overlapping a padded sleeve and articulated bracer.
        x = s * 0.26
        arm = Part("Glove" + side, (x, 1.492, 0), h)
        arm.rod(ink, (x, 1.51, 0), (x * 1.22, 1.17, -0.042), 0.096, 0.074)
        for i in range(3):
            y = 1.329 + i * 0.068
            w = 0.119 + i * 0.011
            arm.rings(
                [brass, silver, steel, steel],
                (x, y, 0, w, w * 1.1),
                (x, y + 0.015, 0, w * 1.04, w * 1.14),
                (x, y + 0.022, 0, w, w * 1.1),
                (x, y + 0.081, 0, w * 0.92, w),
                (x * 0.95, y + 0.142, 0, w * 0.48, w * 0.56),
            )
            arm.oval(gold, x + s * w, y + 0.042, 0.014, 0.012, 0.014, 0.013, 8)
        arm.oval(brass, x, 1.595, 0.003, 0.072, 0.016, 0.081)
        arm.oval(steel, x, 1.604, 0.003, 0.063, 0.013, 0.071)
        arm.oval(leather, x * 1.19, 1.179, -0.024, 0.088, 0.086, 0.085)
        hand = Part("Wrist" + side, (x * 1.19, 1.176, -0.026), arm)
        hand.rings(
            [brass, steel, steel, brass],
            (x * 1.26, 0.918, 0.079, 0.058, 0.057),
            (x * 1.26, 0.941, 0.074, 0.067, 0.066),
            (x * 1.26, 1.075, 0.016, 0.081, 0.081),
            (x * 1.21, 1.138, -0.014, 0.087, 0.087),
            (x * 1.21, 1.166, -0.026, 0.083, 0.086),
        )
        hand.oval(leather, x * 1.26, 0.88, 0.101, 0.059, 0.082, 0.072)
        for j in range(4):
            hand.oval(hide, x * 1.26, 0.841, 0.061 + 0.03 * j, 0.057, 0.05, 0.018, 7)
        hand.oval(hide, x * 1.12, 0.901, 0.152, 0.031, 0.044, 0.024)

    # High neck scarf folded over the top of the cloak.
    h.oval(skin, 0, 1.622, 0, 0.084, 0.089, 0.081)
    for i in range(3):
        h.oval([navy, blue, navy][i], 0, 1.543 + 0.039 * i, -0.052, 0.226 - i * 0.026, 0.073, 0.163)
    h.oval(brass, 0.13, 1.521, 0.137, 0.044, 0.044, 0.017, 10)
    h.oval(blue, 0.13, 1.521, 0.155, 0.026, 0.026, 0.012, 10)
    head = Part("Cowl", (0, 1.633, 0), h)
    head.rings(
        skin,
        (0, 1.637, 0.052, 0.05, 0.065),
        (0, 1.697, 0.026, 0.095, 0.101),
        (0, 1.768, 0.012, 0.112, 0.12),
        (0, 1.858, 0, 0.114, 0.123),
        (0, 1.898, 0, 0.076, 0.089),
    )
    head.rod(skin, (0, 1.79, 0.113), (0, 1.733, 0.153), 0.013, 0.019)
    head.oval(hair, 0, 1.673, 0.06, 0.083, 0.058, 0.069)
    head.oval(skin, 0, 1.707, 0.117, 0.041, 0.016, 0.019)
    head.rod(hair, (-0.029, 1.704, 0.133), (0.029, 1.704, 0.133), 0.004)
    for s in (-1, 1):
        head.oval(skin, s * 0.11, 1.739, -0.012, 0.023, 0.041, 0.025)
        head.oval(dark, s * 0.046, 1.77, 0.124, 0.021, 0.008, 0.008)
        head.rod(hair, (s * 0.022, 1.782, 0.128), (s * 0.079, 1.798, 0.092), 0.009, 0.006)
        head.rod(hair, (s * 0.096, 1.764, 0.056), (s * 0.063, 1.666, 0.082), 0.014, 0.028)
    # Swept hair, nape and loose locks.
    head.oval(hair, 0, 1.839, -0.021, 0.132, 0.109, 0.147, 18)
    for j in range(17):
        a = 0.87 + j * (tau - 1.74) / 16
        x, z = sin(a), cos(a)
        tone = lock if j % 3 == 0 else hair
        start = (x * 0.07, 1.901, z * 0.077 - 0.029)
        mid = (x * 0.111, 1.826, z * 0.125 - 0.026)
        end = (x * 0.108, 1.667 + 0.045 * sin(j * 1.3) + 0.058 * z, z * 0.115 - 0.078)
        head.rod(tone, start, mid, 0.039, 0.036)
        head.rod(tone, mid, end, 0.038, 0.004)
    for j in range(-3, 4):
        x = j * 0.025
        head.rod(
            lock if j % 3 == 0 else hair,
            (x, 1.916, 0.043),
            (x - 0.043, 1.793 + 0.007 * j, 0.116 - 6 * x * x),
            0.031,
            0.005,
        )

    # Cloth, piping and heraldry share coordinates on one windblown surface.
    cape = Part("Mantle", (0, 1.58, -0.127), h)


    def fold(u, v, offset=0):
        width = 0.227 + 0.115 * v
        pleat = (0.018 + 0.025 * v) * cos(11 * u + 1.7 * v)
        fray = (0.033 * cos(22 * u) + 0.014 * sin(53 * u)) * v**10
        return (
            u * width + 0.085 * v * v,
            1.585 - 1.212 * v + fray + 0.052 * u * u * v,
            -0.195 - 0.52 * v**1.47 + pleat + 0.093 * u * u - offset,
        )


    for j in range(25):
        for i in range(36):
            a, b = i / 18 - 1, (i + 1) / 18 - 1
            v, t = j / 25, (j + 1) / 25
            mat = navy if i in (0, 35) or j == 24 else blue
            cape.face(mat, fold(a, v), fold(b, v), fold(b, t), fold(a, t))
    for s in (-1, 1):
        for i in range(25):
            cape.rod(brass, fold(s * 0.93, i / 25, 0.006), fold(s * 0.93, (i + 1) / 25, 0.006), 0.005)
            if i % 3 == 0:
                cape.oval(gold, *fold(s * 0.85, i / 25, 0.008), 0.009, 0.012, 0.007, 6)
    for i in range(36):
        cape.rod(brass, fold(i / 18 - 1, 0.955, 0.006), fold((i + 1) / 18 - 1, 0.955, 0.006), 0.006)


    # Kingfisher in flight. Short overlapping strokes hug the draped fabric.
    def stitch(color, start, end, r1, r2):
        a, b = Vector(start), Vector(end)
        for k in range(12):
            cape.rod(
                color,
                fold(*a.lerp(b, k / 12), 0.014),
                fold(*a.lerp(b, (k + 1) / 12), 0.014),
                r1 + (r2 - r1) * k / 12,
                r1 + (r2 - r1) * (k + 1) / 12,
            )


    stitch(gold, (-0.19, 0.316), (-0.68, 0.295), 0.013, 0.001)
    stitch(gold, (-0.17, 0.318), (0.15, 0.459), 0.048, 0.015)
    stitch(gold, (0.07, 0.427), (0.44, 0.61), 0.023, 0.002)
    stitch(brass, (0.12, 0.437), (0.58, 0.561), 0.018, 0.001)
    for i in range(6):
        stitch(brass if i % 2 else gold, (0.02, 0.39), (0.24 + i * 0.081, 0.184 + i * 0.039), 0.021, 0.002)
    cape.oval(dark, *fold(-0.224, 0.308, 0.059), 0.01, 0.01, 0.009, 7)
    export("hero")

    bat = Part("Flitter", (0, 0, 0))
    bat.oval(purple, 0, 1.035, 0, 0.111, 0.195, 0.129)
    bat.oval(violet, 0, 1.039, 0.053, 0.096, 0.161, 0.105)
    bat.oval(purple, 0, 1.168, 0.093, 0.138, 0.127, 0.132)
    bat.oval(dark, 0, 1.144, 0.201, 0.081, 0.05, 0.073)
    bat.oval(rose, 0, 1.158, 0.267, 0.031, 0.017, 0.014, 8)
    for s, side in [(-1, "L"), (1, "R")]:
        bat.oval(eyes, s * 0.061, 1.194, 0.206, 0.018, 0.016, 0.011, 8)
        bat.rod(purple, (s * 0.08, 1.246, 0.055), (s * 0.185, 1.428, -0.019), 0.067, 0.006)
        bat.rod(rose, (s * 0.086, 1.265, 0.098), (s * 0.177, 1.399, 0.005), 0.037, 0.003)
        bat.rod(dark, (s * 0.076, 0.951, 0), (s * 0.097, 0.819, -0.052), 0.026, 0.009)
        wing = Part("Wing" + side, (s * 0.087, 1.09, 0), bat)
        wrist = Vector((s * 0.418, 1.439, 0.113))
        # Finger rays diverge across a tensioned, scalloped wing membrane.
        rays = [
            Vector((s * x, y, z))
            for x, y, z in [
                (0.075, 0.925, 0),
                (0.274, 0.859, -0.188),
                (0.537, 0.957, -0.278),
                (0.717, 1.105, -0.242),
                (0.946, 1.337, -0.173),
            ]
        ]
        wing.rod(purple, (s * 0.087, 1.09, 0), wrist, 0.052, 0.026)
        for ray in rays:
            wing.rod(purple, wrist, ray, 0.014, 0.004)
        for left, right in itertools.pairwise(rays):

            def membrane(u, v, wrist=wrist, left=left, right=right):
                point = wrist.lerp(left.lerp(right, u), v)
                point.y += 0.089 * sin(u * tau / 2) * v * v
                point.z -= 0.042 * sin(v * tau / 2) * sin(u * tau / 2)
                return point

            for j in range(6):
                a, b = j / 6, (j + 1) / 6
                wing.face(web, wrist, membrane(a, 0.2), membrane(b, 0.2))
                for k in range(1, 5):
                    v, t = k / 5, (k + 1) / 5
                    wing.face(web, membrane(a, v), membrane(a, t), membrane(b, t), membrane(b, v))
                wing.rod(rose, membrane(a, 1), membrane(b, 1), 0.005)
    export("bat")

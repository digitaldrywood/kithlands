"""Build the original Kingfisher Vale scenery kit and its connected ground.

Run blender -b --factory-startup --python-exit-code 1 -P art/region.py.
Art coordinates follow Godot X, Y (height), Z. Source placements live in
shared/field_world.json. The static kit is instanced in cells by region.gd.
"""

import itertools
import json
import os
from functools import cache
from math import atan2, cos, pi, sin, tau
from pathlib import Path
from random import Random

import bpy
import numpy as np
from mathutils import Vector as V

root = Path(os.getenv("REGION_ROOT", Path(__file__).resolve().parents[1]))
out = Path(os.getenv("REGION_OUT", root / "godot" / "assets"))
world = json.loads((root / "shared/field_world.json").read_text())
rng = Random(3819)
u = rng.uniform
pick = rng.choice
up = V((0, 1, 0))
oak = ["6a4028", "704534", "57322b", "80543c", "815134"]
bark = ["553b30", "533128", "634236", "3c3028"]
masonry = ["575559", "625f61", "797575", "706968", "555255"]
warm = "ffb449"
brass = "c89442"
dark = "312328"
steel = "343c4d"
umber = "382523"
leaf = ["627538", "657636", "435e39", "4d7138", "879636"]
russet = ["a6341f", "c55021", "d98934", "722525", "ae3417", "d46a24"]
teal = ["23514a", "22514c", "234739", "3d6152", "253d37"]
slate = ["304359", "3f4b5a", "304655", "405563", "4c6175"]


@cache
def rgb(c):
    return tuple((n / 255) ** 2.2 for n in bytes.fromhex(c)) + (1,)


def radial(a):
    return V((cos(a), 0, sin(a)))


def reset():
    bpy.ops.wm.read_factory_settings(use_empty=True)


def export(name):
    bpy.ops.export_scene.gltf(
        filepath=str(out / (name + ".glb")),
        export_format="GLB",
        export_yup=True,
        export_texcoords=name in ("region", "region_origins", "verge", "heritage_houses"),
    )


def make_mesh(name, coords, faces, colors):
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(coords, [], faces)
    # Stacked solids may share an end cap. Reconcile coincident faces
    # before assigning point colours and exporting the mesh.
    mesh.validate(verbose=False)
    if name in {"Terrain", "moss", "marsh", "Shrooms", "redcap", "apple", "apiary", "Fan", "Coral", "Kelp", "Scallop", "fennVista"}:
        for poly in mesh.polygons:
            poly.use_smooth = True
    attr = mesh.color_attributes.new(name="Color", type="FLOAT_COLOR", domain="POINT")
    attr.data.foreach_set("color", colors)
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    tree = mat.node_tree
    color = tree.nodes.new("ShaderNodeVertexColor")
    color.layer_name = "Color"
    bsdf = tree.nodes.get("Principled BSDF")
    tree.links.new(color.outputs[0], bsdf.inputs["Base Color"])
    if name == "Terrain":
        tree.links.new(color.outputs["Alpha"], bsdf.inputs["Alpha"])
    bsdf.inputs["Roughness"].default_value = 0.85
    bsdf.inputs["Metallic"].default_value = 0
    mat.use_backface_culling = False
    mesh.materials.append(mat)
    obj = bpy.data.objects.new(name, mesh)
    bpy.context.collection.objects.link(obj)
    return mesh


geometry = []


def face(c, *ps):
    geometry.append((c, ps))


def bake(name, face_uv=None):
    indices = {}
    faces = []
    colors = []
    coords = []
    for c, vs in geometry:
        poly = []
        for i, v in enumerate(vs):
            tint = c[i] if isinstance(c, tuple) else c
            key = (tuple(v), tint)
            if key not in indices:
                indices[key] = len(coords)
                coords.append((v[0], -v[2], v[1]))
                colors.extend(rgb(tint))
            poly.append(indices[key])
        faces.append(poly)
    mesh = make_mesh(name, coords, faces, colors)
    if face_uv:
        layer = mesh.uv_layers.new(name="Leaf", do_init=False)
        for poly, (tint, points) in zip(mesh.polygons, geometry, strict=True):
            uv = face_uv(tint, points)
            if uv:
                for index, pair in zip(poly.loop_indices, uv, strict=True):
                    layer.data[index].uv = pair
    geometry.clear()


def shell(lo, hi, c):
    face(c, *reversed(lo))
    face(c, *hi)
    for i in range(len(lo)):
        face(c, lo[i - 1], lo[i], hi[i], hi[i - 1])


def box(p, sz, c, yaw=0, pitch=0):
    f = radial(yaw)
    back = f.cross(up)
    a = (f * cos(pitch) + up * sin(pitch)) * sz[0] / 2
    b = back * sz[2] / 2
    d = (up * cos(pitch) - f * sin(pitch)) * sz[1] / 2
    ring = [V(p) + a * i + b * j for i, j in [(-1, -1), (-1, 1), (1, 1), (1, -1)]]
    shell([v - d for v in ring], [v + d for v in ring], c)


def shaft(a, b, r, c, n=7, tip=None):
    axis = V(b) - V(a)
    side = axis.orthogonal().normalized()
    cross = axis.normalized().cross(side)
    ring = [side * cos(t * tau / n) + cross * sin(t * tau / n) for t in range(n)]
    shell(
        [V(a) + v * r for v in ring],
        [V(b) + v * (tip if tip is not None else r) for v in ring],
        c,
    )


def gem(p, r, h, c, n=6):
    mid = [V(p) + radial(t * tau / n) * r for t in range(n)]
    for i in range(n):
        face(c, mid[i], mid[i - 1], V(p) + up * h)
        face(c, mid[i - 1], mid[i], V(p) - up * h)


def boulder(p, w, h, moss=True):
    angle = u(0, tau)
    directions = [
        radial(angle + i * tau / 7 + u(-0.1, 0.1)) * u(0.78, 1.1) for i in range(7)
    ]
    top = pick(leaf) if moss else pick(masonry)
    tilt = radial(angle) * u(0.08, 0.26) * w
    prev = []
    stone = pick(masonry)
    for width, y in [(0.95, -0.25), (1, 0.48), (0.67, 0.85), (0.24, 1)]:
        ring = [
            V(p) + d * w * width + up * h * (y + u(-0.09, 0.09)) + tilt * y
            for d in directions
        ]
        if prev:
            for i in range(7):
                col = top if y > 0.9 and rng.random() < 0.6 else stone
                face(col, prev[i - 1], prev[i], ring[i], ring[i - 1])
        prev = ring
    face(top, *reversed(prev))


def blade(p, s, w, c):
    a = V(p) + s * 0.44 + up * w.length * 0.25
    face(c, p, a - w, V(p) + s, a + w)


def grass():
    for i in range(30):
        d = radial(u(0, tau))
        p = d * u(0, 0.5) - up * 0.05
        blade(
            p,
            d * u(0.08, 0.29) + up * u(0.1, 0.39),
            d.cross(up) * u(0.018, 0.055),
            pick(leaf),
        )


def fern():
    for j in range(7):
        a = radial(j * tau / 7 + u(-0.21, 0.21))
        b = up.cross(a)
        prev = V((0, -0.04, 0))
        reach = u(0.39, 0.68)
        for i in range(1, 6):
            t = i / 5
            q = reach * (a * t + up * t * (2.11 - 1.77 * t))
            face(
                "8e9e45",
                prev + b * 0.012,
                prev - b * 0.012,
                q - b * 0.012,
                q + b * 0.012,
            )
            for sign in [-1, 1]:
                s = (b * sign * (0.26 - 0.2 * t) + a * 0.16 + up * 0.08) * reach
                blade(q, s, s.cross(up).normalized() * reach * 0.051, pick(leaf))
            prev = q


def flower(c):
    grass()
    for i in range(4):
        stem = radial(2.4 * i) * u(0.11, 0.31)
        tip = stem + up * u(0.42, 0.82)
        shaft(stem - up * 0.03, tip, 0.014, "769152", 3)
        if c == "d490b3":
            # Tubular foxglove blooms, opening at the lip and drooping from the stalk.
            for j in range(4):
                axis = radial(j * 2.39)
                p = tip - up * j * 0.059
                center = p + axis * 0.081 - up * 0.028
                rim = [
                    center
                    + (axis.cross(up) * cos(a * tau / 5) + up * sin(a * tau / 5))
                    * 0.034
                    for a in range(5)
                ]
                for k in range(5):
                    face(c if k % 2 else "a86691", p, rim[k - 1], rim[k])
                    face("73416b", center - axis * 0.023, rim[k], rim[k - 1])
        else:
            gem(tip, 0.033, 0.026, "d18b34", 5)
            for k in range(7):
                axis = radial(k * tau / 7)
                blade(tip, axis * 0.088 + up * 0.018, up.cross(axis) * 0.029, c)
        for k in range(4):
            axis = radial(i * 2.39 + k * 2.41)
            blade(
                stem + up * (0.063 + 0.07 * k),
                axis * 0.117 + up * 0.06,
                axis.cross(up) * 0.035,
                "628d48",
            )


def company_standard():
    # Folds and embroidery share one function so the riverbird follows the cloth.
    def weave(x, t):
        motion = 0.074 * sin(14 * x + 2 * t) + 0.028 * sin(36 * x - t * 3.4)
        return V(
            (
                x + 0.083 * t * t,
                2.313 - t * (1.219 + 0.298 * (1 - abs(x) / 0.608)),
                0.139 + motion * (0.27 + 0.73 * t) + 0.094 * sin(4 * t),
            )
        )

    shaft((0, -0.071, 0), (0, 2.804, 0), 0.091, umber, 12, 0.063)
    for y, r, h, c in [
        (0.0, 0.281, 0.079, steel),
        (0.079, 0.211, 0.073, brass),
        (0.148, 0.165, 0.081, dark),
        (0.22, 0.129, 0.062, brass),
        (0.281, 0.102, 0.298, "6c4329"),
        (0.58, 0.118, 0.043, brass),
        (0.68, 0.095, 0.054, steel),
        (2.495, 0.11, 0.052, brass),
        (2.552, 0.101, 0.092, steel),
        (2.647, 0.144, 0.04, brass),
    ]:
        shaft((0, y, 0), (0, y + h, 0), r, c, 12)
    for i in range(8):
        axis = radial(tau * i / 8)
        shaft(
            axis * 0.196 + up * 0.102,
            axis * 0.092 + up * 0.39,
            0.032,
            "92603e",
            6,
            0.019,
        )
    shaft((-0.817, 2.391, 0.037), (0.817, 2.391, 0.037), 0.042, brass, 10)
    for sign in (-1, 1):
        x = 0.731 * sign
        gem((x, 2.391, 0.037), 0.084, 0.087, brass)
        shaft((x, 2.367, 0.051), (x, 1.941, 0.101), 0.011, brass, 5)
        shaft((x, 1.948, 0.101), (x, 1.721, 0.111), 0.024, "934a34", 9, 0.066)
        gem((x, 1.923, 0.107), 0.049, 0.048, brass)
        shaft((0, 2.73, 0), (x, 2.391, 0.037), 0.014, brass, 6)
    gem((0, 2.834, 0), 0.147, 0.239, brass, 8)
    gem((0, 2.832, 0.084), 0.079, 0.142, "65bfc7", 7)
    for i in range(7):
        x = (i - 3) * 0.181
        shaft((x, 2.394, 0.039), weave(x, 0.065), 0.031, "694534", 7)
        gem(weave(x, 0.055) + V((0, 0, 0.031)), 0.025, 0.027, brass)
    for j in range(28):
        x = -0.609 + j * 0.0435
        for k in range(22):
            a, b = k / 22, (k + 1) / 22
            c = "1d4579" if sin(x * 14 + a * 1.911) > 0.19 else "234f8a"
            if k in (1, 20) or j in (1, 26):
                c = "e7ad57"
            elif k in (0, 21) or j in (0, 27):
                c = "241b36"
            face(
                c, weave(x, a), weave(x, b), weave(x + 0.0435, b), weave(x + 0.0435, a)
            )

    def embroider(c, a, b, d, depth=3):
        if depth == 0:
            face(c, *(weave(x, t) + V((0, 0, 0.019)) for x, t in (a, b, d)))
            return
        ab, bd, ad = (a + b) * 0.5, (b + d) * 0.5, (a + d) * 0.5
        for tri in ((a, ab, ad), (ab, b, bd), (ad, bd, d), (ab, bd, ad)):
            embroider(c, *tri, depth - 1)

    for sign in (-1, 1):
        for j in range(5):
            x = sign * (0.48 - 0.059 * j)
            y = 0.183 + 0.093 * j
            embroider(
                "edb95b" if j % 2 else "f9d788",
                V((sign * 0.056, 0.394 + j * 0.066)),
                V((x, y)),
                V((x - 0.108 * sign, y + 0.139)),
            )
        embroider("edbe68", V((0.094 * sign, 0.444)), V((0, 0.224)), V((0, 0.798)))
    gem(weave(0, 0.422) + V((0, 0, 0.045)), 0.047, 0.072, "9ae8d9")
    for dx in (-0.437, 0, 0.437):
        p = weave(dx, 1)
        shaft(p, p - up * 0.12, 0.012, brass, 5)
        gem(p - up * 0.135, 0.032, 0.052, brass)


def maple(colors):
    axis = radial(u(0, tau))
    trunk = [
        axis * x + up * y
        for x, y in [(0, -0.2), (0, 0.4), (0.3, 1.52), (-0.03, 2.5), (0.3, 3.5)]
    ]
    for i in range(4):
        shaft(trunk[i], trunk[i + 1], 0.45 - i * 0.09, pick(bark), 8, 0.36 - i * 0.09)
    for i in range(9):
        d = radial(i * 2.4)
        shaft(trunk[1], d * u(0.9, 1.4), 0.23, pick(bark), 5, 0.035)
        a = trunk[i % 2 + 2]
        b = a + d * u(0.37, 0.82) + up * 0.52
        c = b + d * u(0.55, 0.97) + up * 0.26
        shaft(a, b, 0.21, pick(bark), 6, 0.15)
        shaft(b, c, 0.16, pick(bark), 5, 0.083)
        for sign in [-1, 1]:
            tip = c + up.cross(d) * 0.49 * sign + d * 0.17 + up * u(0.08, 0.83)
            shaft(c, tip, 0.08, pick(bark), 5, 0.025)
            leaves(tip, pick(colors))
    leaves(trunk[-1] + up * 0.49, pick(colors))


def leaves(tip, c):
    # Clusters of pendant sprays, with a few detached leaves at the edge.
    for i in range(12):
        a = radial(i * 2.4)
        p = tip + a * u(0.06, 0.53) + up * u(-0.2, 0.36)
        for j in range(9):
            d = radial(j * 2.4 + u(-0.3, 0.3))
            length = u(0.20, 0.49)
            v = d * length + up * u(-0.27, 0.16)
            blade(p + v * 0.17, v, up.cross(d) * length * u(0.19, 0.35), c)
            if j % 2 == 0:
                blade(p + v * 0.82, v * 0.53 - up * 0.06, up.cross(d) * 0.054, c)


def spruce():
    shaft((0, -0.22, 0), (0, 5.2, 0), 0.24, "4b3126", 6, 0.04)
    for i in range(11):
        span = 1.54 - 0.125 * i
        for j in range(10):
            p = up * (1.25 + 0.382 * i + u(-0.13, 0.16))
            d = radial(j * tau / 10 + i)
            limb = d * span * u(0.79, 1.17) + up * (i * 0.068 - 0.32)
            side = up.cross(d)
            c = pick(teal)
            blade(p, limb, side * span * 0.19, c)
            for k in range(5):
                t = k * 0.185
                for sign in [-1, 1]:
                    v = (
                        limb * 0.29
                        + side * sign * span * (0.34 - 0.21 * t)
                        - up * u(0.03, 0.32)
                    )
                    blade(
                        p + limb * t,
                        v,
                        (side + d * sign) * span * (0.087 - 0.043 * t),
                        pick(teal),
                    )


def nature():
    grass()
    bake("Tuft")
    fern()
    bake("Fern")
    flower("d490b3")
    bake("Foxglove")
    flower("f0c783")
    bake("Daisy")
    for i in range(25):
        p = radial(i * 2.4) * u(0.05, 0.92) + up * 0.003
        d = radial(u(0, tau))
        blade(
            p,
            d * u(0.057, 0.17) + up * 0.012,
            up.cross(d) * u(0.023, 0.057),
            pick(russet),
        )
    bake("Litter")
    for i in range(7):
        d = radial(u(0, tau)) * u(0.15, 0.7)
        gem(d, u(0.04, 0.13), u(0.018, 0.058), pick(masonry), 5)
    bake("Pebbles")
    spruce()
    bake("Fir")
    maple(russet)
    bake("Maple")
    maple(teal)
    bake("Alder")
    for kind, moss in [("Stone", True), ("Slate", False)]:
        boulder((0, -0.04, 0), 0.85, 0.88, moss)
        boulder((0.58, -0.04, 0.18), 0.43, 0.51, moss)
        bake(kind)


def house_floor(name, w, d):
    def panel(x, z, width, depth, y, color):
        a, b = width / 2, depth / 2
        face(
            color,
            (x - a, y, z - b),
            (x - a, y, z + b),
            (x + a, y, z + b),
            (x + a, y, z - b),
        )

    def lozenge(x, z, a, b, y, color):
        face(color, (x - a, y, z), (x, y, z + b), (x + a, y, z), (x, y, z - b))

    w, d = w - 0.11, d - 0.11
    stone = name == "Smithy"
    boards = masonry if stone else ["89583a", "956443", "7c4e36", "76472d", "805134"]
    grain = Random(name)
    panel(0, 0, 2 * w, 2 * d, 0.092, dark)
    rows = round(2 * d / (0.45 if stone else 0.24))
    step = 2 * d / rows
    stagger = 2 if stone else 3
    span = 2 * w / (6 if stone else 3)
    for row in range(rows):
        start = -w
        end = start + span * (1 - (row % stagger) / stagger)
        while start < w - 0.001:
            panel(
                (start + end) / 2,
                (row + 0.5) * step - d,
                end - start - 0.014,
                step - 0.013,
                0.113,
                grain.choice(boards),
            )
            start, end = end, min(end + span, w)

    if name in ("Barn", "Cabin", "Smithy"):
        for side in (-1, 1):
            panel(side * (w - 0.09), 0, 0.18, 2 * d, 0.123, steel if stone else umber)
        if stone:
            for i in range(2):
                for j in range(4):
                    panel(
                        -w + 0.48 + i * 0.5,
                        -d + 0.35 + j * 0.54,
                        0.48,
                        0.52,
                        0.13,
                        grain.choice(["422e30", "69322c", "8b4330"]),
                    )
            for j in range(8):
                panel(-w + 0.73, -d + 0.57 + j * 0.135, 0.76, 0.081, 0.15, steel)
        return

    dye, trim = {
        "Inn": ("254b68", "cf913e"),
        "Lodge": ("823b32", "deaa65"),
        "Apothecary": ("235549", "93b874"),
        "Bazaar": ("63354a", "db8f55"),
    }[name]
    length = 2 * d - 0.36
    panel(0, 0, 1.55, length, 0.129, umber)
    panel(0, 0, 1.49, length - 0.06, 0.134, dye)
    for side in (-1, 1):
        panel(side * 0.65, 0, 0.052, length - 0.18, 0.14, trim)
        panel(0, side * (length / 2 - 0.12), 1.24, 0.043, 0.14, trim)
        for i in range(16):
            panel(
                (i - 7.5) * 0.09,
                side * (length / 2 + 0.04),
                0.054,
                0.08,
                0.129,
                "d5bc87",
            )
    if name == "Apothecary":
        panel(0, 0, 0.044, length * 0.72, 0.14, trim)
        for j in range(-2, 3):
            for side in (-1, 1):
                z = j * length * 0.15
                leaf = [
                    (0, 0.146, z),
                    (side * 0.29, 0.146, z - 0.03),
                    (side * 0.49, 0.146, z - 0.33),
                    (side * 0.15, 0.146, z - 0.26),
                ]
                face(trim, *leaf[::side])
        lozenge(0, -length * 0.36, 0.137, 0.18, 0.152, "d5bc87")
        return
    if name == "Bazaar":
        for j in range(-2, 3):
            for side in (-1, 1):
                z = j * length * 0.16
                lozenge(side * 0.28, z, 0.236, length * 0.075, 0.144, trim)
                lozenge(side * 0.28, z, 0.124, length * 0.042, 0.149, dye)
        return
    for j in (-1, 0, 1):
        z = j * length * 0.28
        if name == "Lodge":
            for a, color, y in [(0.49, trim, 0.144), (0.33, dye, 0.149)]:
                face(color, (-a, y, z + a * 0.55), (a, y, z + a * 0.55), (0, y, z - a))
            continue
        lozenge(0, z, 0.5, length * 0.132, 0.144, trim)
        lozenge(0, z, 0.39, length * 0.105, 0.149, dye)
        lozenge(0, z, 0.16, length * 0.062, 0.154, "d5bc87")
        for side in (-1, 1):
            lozenge(side * 0.49, z + length * 0.119, 0.066, 0.085, 0.144, trim)


def house(name, width, depth, height, paint, colors, overhang=False):
    w, d, h = width / 2, depth / 2, height
    box((0, h / 2, 0), (width, h, depth), paint)
    for side in [-1, 1]:
        face(paint, (-w, h, side * d), (w, h, side * d), (0, h + 1.79, side * d))
        for x in [-w, 0, w]:
            box((x, h / 2, side * d), (0.18, h + 0.1, 0.2), umber)
        for y in [0.56, h]:
            box((0, y, side * d), (2 * w + 0.3, 0.19, 0.25), umber)
            box((side * w, y, 0), (0.19, 0.2, depth), umber)
        for k in range(8):
            box(
                ((k - 3.5) * w * 0.25, 0.25, side * d),
                (w * 0.25 - 0.012, 0.49, 0.27),
                pick(masonry),
            )
        for k in range(6):
            box(
                (side * w, 0.25, (k - 2.5) * d / 3),
                (0.27, 0.5, d / 3 - 0.013),
                pick(masonry),
            )
        box((side * w, h / 2, 0), (0.21, h, 0.19), umber)
        rise = h - 0.56
        for k in (-1, 1):
            box(
                (side * (w + 0.035), h - rise / 2, k * d / 2),
                ((d * d + rise * rise) ** 0.5, 0.16, 0.11),
                umber,
                pi / 2,
                k * atan2(rise, d),
            )
        box((side * w * 0.62, 1.5, d + 0.09), (1.02, 1.21, 0.16), dark)
        for j in range(3):
            for k in range(2):
                box(
                    (
                        side * w * 0.62 + (k - 0.5) * 0.42,
                        1.51 + (j - 1) * 0.34,
                        d + 0.189,
                    ),
                    (0.36, 0.303, 0.042),
                    warm,
                )
        box((side * w * 0.62, 0.9, d + 0.17), (1.15, 0.13, 0.31), pick(oak))
        shaft((0, h, -d - 0.12), (w * side, h, d + 0.08), 0.07, umber, 5)
        shaft((0, h, d + 0.12), (w * 0.4 * side, h + 0.99, d + 0.12), 0.076, umber, 6)
        tilt = atan2(1.8, w)
        box(
            (side * w * 0.53, h + 0.92, 0),
            (w / cos(tilt) + 0.7, 0.24, depth + 0.72),
            umber,
            0,
            -side * tilt,
        )
        for i in range(8):
            for j in range(9):
                t = (i + 0.45) / 7.3
                box(
                    (
                        side * w * t,
                        h + 1.8 * (1 - t) + 0.16,
                        (j - 4) * (d + 0.29) / 4.5 + 0.055 * (i % 2),
                    ),
                    (w / cos(tilt) * 0.15, 0.11, (d + 0.28) / 4.5 - 0.008),
                    pick(colors),
                    0,
                    -side * tilt + side * 0.05,
                )
    shaft((0, h + 2, -d - 0.46), (0, h + 2, d + 0.46), 0.16, umber, 8)
    box((0, h + 0.8, d + 0.05), (0.17, 1.7, 0.22), umber)
    for j in range(7):
        box(((j - 3) * 0.165, 1, d + 0.19), (0.158, 2.04, 0.13), pick(oak))
    for y in [0.36, 1.66]:
        box((0, y, d + 0.29), (1.22, 0.13, 0.08), steel)
    gem((0.31, 1, d + 0.34), 0.099, 0.093, brass)
    if overhang:
        for side in (-1, 1):
            box((w * 0.76 * side, 1.13, d + 0.98), (0.12, 2.39, 0.12), umber)
        for j in range(14):
            box(
                ((j - 6.5) * w / 8, 2.32, d + 0.63),
                (1.39, 0.08, w / 8),
                ["d5bc87", colors[2]][j % 2],
                pi / 2,
                -0.23,
            )
    for j in range(6):
        box((-w * 0.6, h + 0.36 * j, -0.61), (0.61, 0.35, 0.61), pick(masonry))
    box((-w * 0.6, h + 2.15, -0.61), (0.87, 0.28, 0.87), dark)
    for side in [-1, 1]:
        for x in [0.67, w - 0.21]:
            box(
                (side * x, (h + 0.55) / 2, d + 0.104),
                (0.106, h - 0.55, 0.12),
                pick(oak),
            )
        for j in range(4):
            gem((side * 0.49, 0.37 + 1.28 * (j % 2), d + 0.341), 0.03, 0.03, brass)
        if name in ["Inn", "Apothecary", "Cabin"]:
            box((side * w * 0.62, 0.89, d + 0.32), (1.04, 0.21, 0.23), pick(oak))
            for k in range(11):
                p = V((side * w * 0.62 + u(-0.49, 0.49), 1.025, d + 0.31))
                blade(
                    p,
                    radial(k) * 0.14 + up * 0.16,
                    radial(k + 1.57) * 0.067,
                    pick(leaf),
                )
                gem(
                    p + up * u(0.05, 0.18),
                    0.068,
                    0.072,
                    pick(["ab3d56", "ce8c47", "dca5bd"]),
                )
        if name == "Barn":
            shaft((0, 0.15, d + 0.389), (side * 1.6, 2.27, d + 0.329), 0.066, umber, 4)
    # Rebated casements, knee braces, pegs and a divided gable. Keep
    # additions inside each house footprint and out of the doorway.
    for side in (-1, 1):
        x = side * w * 0.62
        for edge in (-1, 1):
            box((x + edge * 0.48, 1.51, d + 0.17), (0.082, 1.14, 0.155), oak[1])
            box((x + edge * 0.46, 2.12, d + 0.185), (0.11, 0.18, 0.16), umber)
            shaft(
                (x + edge * 0.46, 2.12, d + 0.26),
                (x + edge * 0.46, 2.12, d + 0.29),
                0.031,
                oak[3],
                7,
            )
        box((x, 2.095, d + 0.15), (1.15, 0.108, 0.29), oak[1])
        box((x, 1.51, d + 0.215), (0.045, 1.05, 0.047), umber)
        for k in (-1, 1):
            box((x, 1.51 + k * 0.17, d + 0.215), (0.91, 0.037, 0.045), umber)
        for k in range(1, 4):
            extent = 1.8 * (1.0 - k * 0.227)
            box(
                (side * w * k * 0.227, h + extent * 0.5, d + 0.012),
                (0.102, extent, 0.132),
                umber,
            )
        shaft(
            (side * 0.14, h + 0.04, d + 0.102),
            (side * w * 0.58, h + 0.72, d + 0.102),
            0.063,
            oak[1],
            5,
        )
        for edge in (-1, 1):
            shaft(
                (side * (w + 0.047), h - 0.91, edge * 0.034),
                (side * (w + 0.047), h - 0.035, edge * 0.76),
                0.095,
                oak[2],
                5,
            )
    box((0, 2.092, d + 0.205), (1.51, 0.15, 0.215), oak[0])
    box((0, 0.068, d + 0.29), (1.61, 0.127, 0.64), pick(masonry))
    house_floor(name, w, d)
    bake(name)


def starfall():
    iron = "39353a"
    rim = "97887a"
    hemp = "b68852"
    for side in [-1, 1]:
        for j in range(4):
            boulder(
                (side * u(2.01, 2.38), -0.1, j * 0.84 - 1.44),
                u(0.87, 1.13),
                u(2.4, 4.6),
                False,
            )
        for j in range(5):
            boulder(
                (side * u(1.72, 2.86), 0, u(1.72, 2.27)),
                u(0.22, 0.52),
                u(0.33, 1.05),
                False,
            )
    for j in range(5):
        boulder(((j - 2) * 0.81, 3.04, 0.31), 1.01, u(0.98, 1.76), False)
    box((0, 1.58, -1.41), (3.41, 3.55, 0.38), "100f13")
    box((0, 3.23, 0.24), (3.42, 0.42, 3.33), "221b1c")
    for side in [-1, 1]:
        for j in range(9):
            box((side * 1.37, j * 0.35 + 0.15, 0.3), (0.32, 0.337, 3.38), pick(bark))
    for z, color in [(-0.91, "302426"), (0.56, "563528"), (2.03, "875237")]:
        box((0, 3.04, z), (3.97, 0.37, 0.4), color)
        for side in [-1, 1]:
            x = side * 1.24
            box((x, 1.45, z), (0.35, 2.95, 0.37), color)
            box((side * 0.86, 2.59, z), (1.09, 0.22, 0.26), color, pitch=-side * pi / 4)
            if z < 2:
                continue
            box((x, 0.2, z), (0.56, 0.44, 0.57), "534950")
            for h in (0.56, 2.16, 2.73, 3.04):
                box((x, h, z), (0.395, 0.135, 0.428), iron)
                for offset in [-0.108, 0.108]:
                    shaft((x + offset, h, 2.24), (x + offset, h, 2.28), 0.037, rim, 6)
            for j in range(5):
                box(
                    (x + u(-0.14, 0.14), u(0.9, 1.69), z + 0.186),
                    (0.013, u(0.55, 0.94), 0.006),
                    pick(bark),
                )
    for i in range(13):
        box(((i - 6) * 0.31, 3.3, 1.98), (0.302, 0.146, u(1.09, 1.39)), pick(oak))
    for x in [-1.59, 0.86]:
        y = 2.17 if x < 0 else 2.38
        z = 2.52
        shaft((x, 3.31, z), (x, y, z), 0.026, iron)
        shaft((x, y - 0.21, z), (x, y + 0.21, z), 0.143, "ffcd69", 8)
        for side in [-1, 1]:
            h = y + side * 0.21
            shaft((x, h - 0.046, z), (x, h + 0.046, z), 0.207, iron, 8, 0.171)
        for i in range(4):
            foot = V((x, y - 0.21, z)) + radial(i * pi / 2 + pi / 4) * 0.149
            shaft(foot, foot + up * 0.42, 0.018, "97542c", 5)
    x = -0.51
    for side in [-1, 1]:
        z = 2.34 + side * 0.104
        box((x, 2.85, z), (0.094, 0.85, 0.068), iron)
        shaft((x, 2.61, z - 0.04), (x, 2.61, z + 0.04), 0.273, steel, 16)
    shaft((x, 2.61, 2.47), (x, 2.61, 2.5), 0.2, "865128", 12)
    shaft((x, 2.61, 2.49), (x, 2.61, 2.56), 0.076, brass, 8)
    for i in range(10):
        a = pi * i / 10
        b = pi * (i + 1) / 10
        shaft(
            (x + 0.269 * cos(a), 2.61 + 0.269 * sin(a), 2.34),
            (x + 0.269 * cos(b), 2.61 + 0.269 * sin(b), 2.34),
            0.043,
            hemp,
        )
    shaft((x + 0.269, 2.61, 2.34), (x + 0.269, 2.61, -0.83), 0.042, hemp)
    end = V((x - 0.269, 1.1, 2.34))
    shaft((x - 0.269, 2.61, 2.34), end, 0.045, hemp)
    for i in range(7):
        shaft(
            end,
            end + radial(i * 2.4) * 0.085 - up * u(0.08, 0.23),
            0.019,
            "d5aa6c",
            4,
            0.006,
        )

    def finish(tint):
        stone, timber, alloy, glass, linen, metal = 0, 1, 2, 6, 7, 13
        if tint in (iron, steel, rim):
            return metal, 1
        if tint in ("97542c", "865128", brass):
            return alloy, 1
        if tint == "ffcd69":
            return glass, 0
        if tint in (hemp, "d5aa6c"):
            return linen, 1
        if tint in masonry or tint in ("534950", "100f13"):
            return stone, 1
        return timber, 1

    bake("StarfallShaft", lambda tint, points: [finish(tint)] * len(points))


def gate(name, rock):
    for s in [-1, 1]:
        if rock:
            for j in range(5):
                boulder(
                    (s * u(1.3, 2.6), -0.1, u(-1.43, 1.22)),
                    u(0.92, 1.51),
                    u(2.5, 4.4),
                    False,
                )
        for j in range(6):
            box((s * 1.43, 0.25 + j * 0.49, 1.63), (0.68, 0.46, 0.76), pick(masonry))
        box((s * 1.43, 3.12, 1.62), (0.93, 0.35, 1), dark)
        gem((s * 1.43, 1.8, 2.1), 0.21, 0.36, "73e6e2" if rock else warm)
    box((0, 1.56, 1.43), (2.38, 3.26, 0.12), "0e0e17")
    for i in range(11):
        a = pi * i / 10
        box(
            (cos(a) * 1.43, 3.1 + sin(a) * 1.45, 1.64),
            (0.71, 0.43, 0.87),
            pick(masonry),
            0,
            a,
        )
        face(
            "10131c",
            (0, 3, 1.45),
            (cos(a) * 1.43, 3.1 + sin(a) * 1.45, 1.45),
            (cos(a - 0.33) * 1.43, 3.1 + sin(a - 0.33) * 1.45, 1.45),
        )
    gem((0, 4.35, 2.17), 0.27, 0.49, "73e6e2" if rock else brass)
    bake(name)


def graded_skin(rows):
    """Rows of (point, pigment), sharing smooth normals across pigment changes."""
    for lower, upper in itertools.pairwise(rows):
        for j in range(len(upper)):
            strip = [lower[j - 1], upper[j - 1], upper[j], lower[j]]
            face(tuple(tint for _, tint in strip), *(p for p, _ in strip))
    for row in (rows[0], rows[-1][::-1]):
        face(tuple(tint for _, tint in row), *(p for p, _ in row))


def coppercaps(samples, name):
    """Mature caps curl back to show pleated gills. Buttons retain a tight veil."""
    local = Random(name)
    for i, (root, angle, size) in enumerate(samples):
        young = i in (1, 4, 6)
        size *= 1.2 if i == 0 else 0.76 if young else 1.0
        lean = radial(angle) * local.uniform(0.08, 0.27)
        height = (0.36 if young else 0.41) * size
        crown = root + up * height + lean * height
        axis = (up + lean * local.uniform(0.8, 1.65)).normalized()
        across = axis.cross(radial(angle)).normalized()
        along = across.cross(axis)
        # Tapered stems, russet at ground level with a fine collar at maturity.
        stem = []
        for t, r, c in [
            (-0.12, 0.069, "70412a"),
            (0.14, 0.077, "b28356"),
            (0.42, 0.049, "e7c491"),
            (0.74, 0.038, "efd9a8"),
            (0.95, 0.042, "bb8757"),
            (1.16, 0.063, "c89156"),
        ]:
            p = root + up * (height * t) + lean * height * t * t
            stem.append([(p + radial(j * tau / 8) * r * size, c) for j in range(8)])
        graded_skin(stem)
        if not young:
            shaft(
                crown - axis * size * 0.103,
                crown - axis * size * 0.056,
                size * 0.064,
                "dcad70",
                9,
                size * 0.041,
            )

        # A continuous, scalloped skin wraps from stem to gill to the upper
        # surface. Change the profile with age, rather than scaling one dome.
        tone = local.choice(["af4220", "903121", "b64d1c", "98331c"])
        n = 12 if young else 18
        r = (0.155 if young else 0.23) * size
        rise = r * (1.18 if young else local.uniform(0.52, 0.82))
        bands = [
            (0.17, 0.025, "955332"),
            (0.64, 0.085, "dfa66a"),
            (0.91, 0.105, "f4cb8a"),
            (1.0, 0.24, "eab16a"),
            (0.98, 0.37, "cc692a"),
            (0.81, 0.67, tone),
            (0.49, 0.94, tone),
            (0.19, 1.0, "cc632c"),
            (0.06, 1.0 if young else 0.93, "a6481b"),
        ]
        rows = [[] for _ in bands]
        for j in range(n):
            t = j * tau / n
            d = along * cos(t) - across * sin(t)
            roll = 0.104 * sin(3 * t + angle) + 0.06 * cos(2 * t - angle)
            width = r * (1 + 0.044 * sin(5 * t - angle) + 0.072 * cos(2 * t))
            for k, (w, h, pigment) in enumerate(bands):
                tilt = (w**2) * r * roll * (0.44 if young else 1.0)
                p = crown + d * (w * width) + axis * (h * rise + tilt)
                if k in (1, 2) and j % 2:
                    p -= axis * r * 0.057
                    pigment = "b9723c"
                elif k in (5, 6) and local.random() < 0.27:
                    pigment = "d37831"
                rows[k].append((p, pigment))
        graded_skin(rows)
        # Thin veil remnants sit on the actual crown facets, not above them.
        for j in local.sample(range(n), 3 if young else 6):
            k = local.choice((5, 6))
            a, b, c = rows[k][j][0], rows[k + 1][j][0], rows[k][j - 1][0]
            p = (a + b + c) / 3 + axis * size * 0.005
            u = (b - a).normalized() * 0.016 * size
            v = (c - a).normalized() * 0.013 * size
            face(
                "f0cc89",
                *(p + u * cos(t * tau / 6) + v * sin(t * tau / 6) for t in range(6)),
            )
        # Fallen leaves curl up around the base. Their undersides remain dark.
        for j in range(3):
            d = radial(angle + j * 2.08 + local.uniform(-0.3, 0.3))
            p = root + up * 0.014
            q = p + d * local.uniform(0.13, 0.24) + up * local.uniform(0.04, 0.13)
            mid = p.lerp(q, 0.58) + up * 0.022
            rib = d.cross(up) * 0.044
            face("586231", p, q, mid + rib)
            face("7e793f", p, mid - rib, q)
    bake(name)


def crossing():
    for i in range(13):
        x = (i - 6) * 0.36
        box((x, -0.085, 0), (0.349, 0.17, 4.19), pick(oak))
        for s in (-1, 1):
            shaft((x, -0.01, s * 1.64), (x, 0.007, s * 1.64), 0.032, steel, 6)
    for z in (-1.62, 0, 1.62):
        box((0, -0.29, z), (4.68, 0.25, 0.25), "402922")
    for s in (-1, 1):
        z = 1.97 * s
        box((0, 0.68, z), (4.81, 0.16, 0.19), umber)
        box((0, -0.22, z), (4.84, 0.23, 0.2), "58382a")
        for end in (-1, 1):
            for row in range(2):
                box((end * 1.94, -0.56 + row * 0.155, s * 1.84),
                    (0.78 - row * 0.08, 0.16, 0.78), masonry[row + 1])
            box((1.07 * end, 0.34, z), (1.26, 0.12, 0.12), "67432d", pitch=end * 0.49)
            box((0.52 * end, 0.34, z), (0.94, 0.105, 0.13), "573626", pitch=-end * 0.71)
        for x in (-2.17, 0, 2.17):
            box((x, 0.13, z), (0.23, 1.52, 0.23), umber)
            box((x, -0.38, z), (0.245, 0.5, 0.245), "30252a")
            for y in (-0.15, 0.55, 0.79):
                box((x, y, z), (0.26, 0.064, 0.26), steel)
            for face_side in (-1, 1):
                shaft((x, 0.55, z), (x, 0.55, z + face_side * 0.144), 0.028, brass, 6)
            box((x, 0.86, z), (0.32, 0.11, 0.31), brass)
            if s > 0 or x:
                gem((x, 1.12, z), 0.14, 0.24, warm)
    bake("Crossing")


def waymarks():
    for sun in (True, False):
        z = -1.97
        cloth, trim = ("206375", "efb951") if sun else ("842f35", "b6c8d1")
        box((0, 1.27, z), (0.16, 0.82, 0.16), umber)
        for s in (-1, 1):
            box((s * 0.33, 1.04, z), (0.86, 0.084, 0.11), umber, pitch=-s * 0.76)
            for i in range(9):
                x = s * (0.83 + i * 0.086)
                length = 0.48 - abs(i - 4) * 0.072
                fold = z + 0.129 + 0.03 * cos(i * 1.6)
                box((x, 0.75 - length * 0.5, fold), (0.088, length, 0.039), cloth)
                box((x, 0.75 - length, fold), (0.09, 0.04, 0.046), trim)
            for x in (0.84, 1.5):
                box((s * x, 0.69, z), (0.058, 0.19, 0.25), trim)
        if sun:
            for i in range(12):
                a = i * tau / 12
                box((cos(a) * 0.45, 1.66 + sin(a) * 0.45, z),
                    (0.27 if i % 3 == 0 else 0.15, 0.052, 0.077), trim, pitch=a)
            shaft((0, 1.66, z - 0.08), (0, 1.66, z + 0.08), 0.4, trim, 16)
            shaft((0, 1.66, z - 0.1), (0, 1.66, z + 0.1), 0.335, cloth, 16)
            for s in (-1, 1):
                box((0, 1.66, z + s * 0.11), (0.37, 0.37, 0.033), trim, pitch=pi / 4)
                gem((0, 1.66, z + s * 0.15), 0.094, 0.17, warm)
        else:
            for s in (-1, 1):
                box((s * 0.32, 1.7, z), (0.78, 0.22, 0.14), "283040", pitch=s * 0.46)
                for i in range(5):
                    x = s * (0.31 + i * 0.116)
                    box((x, 1.61 + i * 0.093, z), (0.62, 0.142, 0.098),
                        slate[i], pitch=s * (0.52 + i * 0.13))
                box((s * 0.46, 1.87, z), (0.91, 0.051, 0.155), trim, pitch=s * 0.63)
            gem((0, 1.51, z), 0.244, 0.49, "1c1e2b")
            gem((0, 1.91, z), 0.176, 0.184, "242133")
            shaft((0.07, 1.91, z), (0.37, 1.84, z), 0.083, brass, 5, 0.012)
            for s in (-1, 1):
                gem((0.055, 1.96, z + s * 0.127), 0.034, 0.037, warm)
                gem((0, 1.51, z + s * 0.22), 0.083, 0.154, trim)
        bake("PilgrimDial" if sun else "RavenCrest")


def props():
    crossing()
    waymarks()
    for j in range(10):
        a = tau * j / 10
        box((cos(a) * 1.2, 0.29, sin(a) * 1.2), (0.25, 0.58, 0.73), pick(masonry), a)
    shaft((0, 0, 0), (0, 0.41, 0), 1.15, "357785", 18)
    shaft((0, 0.36, 0), (0, 1.65, 0), 0.45, "828b8d", 9, 0.17)
    gem((0, 1.98, 0), 0.34, 0.68, "73e6e2")
    for j in range(7):
        a = tau * j / 7
        shaft(
            radial(a) * 0.25 + up * 1.25,
            radial(a) * 0.84 + up * 0.41,
            0.033,
            "6fcddc",
            4,
        )
    bake("Spring")
    for j in range(5):
        box((0, 0.086 + j * 0.155, 0), (1.13, 0.142, 0.77), pick(oak))
    for s in [-1, 1]:
        box((s * 0.36, 0.41, 0), (0.11, 0.82, 0.82), brass)
        box((0, 0.55, s * 0.4), (1.17, 0.088, 0.043), steel)
    box((0, 0.54, 0.435), (0.21, 0.25, 0.055), brass)
    gem((0, 0.54, 0.48), 0.061, 0.083, warm)
    bake("Cache")
    boulder((0, -0.05, 0), 0.61, 0.53, False)
    for j in range(7):
        d = radial(j * 2.4)
        p = d * 0.19 + up * 0.28
        t = d * u(0.28, 0.58) + up * u(0.47, 1.08)
        c = pick(["6bbfc8", "48b0c9", "73e6e2"])
        shaft(p, t, 0.124, c, 5, 0.088)
        gem(t, 0.088, 0.15, c)
    bake("Ore")
    company_standard()
    bake("Banner")
    for i in range(11):
        p = radial(i * tau / 11) * 0.45
        gem(p + up * 0.085, 0.16, 0.16, pick(masonry))
        gem(p * 0.4 + up * 0.19, 0.11, u(0.23, 0.53), warm)
    shaft((0, 0.36, 0), (0, 0.77, 0), 0.39, steel, 12, 0.28)
    shaft((0, 0.75, 0), (0, 0.78, 0), 0.24, "c76632", 12)
    bake("Kettle")
    for i in range(4):
        box((0, 0.09 + i * 0.17, 0.02), (0.81, 0.16, 0.78), pick(oak))
    box((0, 0.75, 0), (0.66, 0.32, 0.56), steel)
    box((0, 0.94, 0), (1.13, 0.18, 0.64), "67758c")
    shaft((0.49, 0.93, 0), (0.88, 0.93, 0), 0.17, steel, 7, 0.023)
    bake("Anvil")
    for s in [-1, 1]:
        box((s * 0.57, 0.39, 0), (0.16, 0.82, 0.5), pick(oak))
    box((0, 0.81, 0), (1.49, 0.15, 0.78), pick(oak))
    for i in range(8):
        p = V(((i % 4 - 1.5) * 0.29, 0.99, (i // 4 - 0.5) * 0.31))
        gem(p, 0.136, 0.15, pick(["933e50", "579499", "4eb569", "bb8547"]))
        shaft(p + up * 0.09, p + up * 0.23, 0.075, brass, 6)
    bake("Elixirs")
    for j in range(20):
        p = V((u(-0.52, 0.52), 0, u(-0.5, 0.5)))
        q = p + up * u(0.5, 0.88)
        shaft(p, q, 0.019, "bd8d36", 3)
        gem(q, 0.062, 0.13, "efbd52", 4)
    bake("Wheat")
    # Keep three draws per specimen in the shared kit sequence.
    samples = []
    for j in range(8):
        angle = j * 2.4 + u(-0.11, 0.11)
        p = radial(angle) * (j / 8) ** 0.5 * u(0.55, 0.65)
        samples.append((p, angle, u(0.68, 0.91)))
    coppercaps(samples, "Shrooms")
    for j in range(4):
        h = 0.71 * j
        shaft((0, h, 0), (0, h + 0.69, 0), 0.49, pick(masonry), 9)
        shaft((0, h, 0), (0, h + 0.14, 0), 0.54, steel, 9)
    gem((0, 3.16, 0), 0.4, 0.76, "73e6e2")
    bake("Rune")
    shaft((0, 0, 0), (0, 0.79, 0), 0.49, pick(oak), 10)
    for j in range(3):
        shaft((0, 0.16 + 0.23 * j, 0), (0, 0.23 + 0.23 * j, 0), 0.515, brass, 10)
    bake("Hive")
    for i in range(5):
        p = radial(i * 2.4) * 0.38
        gem(p + up * 0.077, 0.105, 0.111, "c63b27")
    bake("Apples")


def oval(p, w, h, d, c):
    previous = []
    for y, span in [(-0.98, 0.15), (-0.6, 0.78), (0, 1), (0.7, 0.76), (0.98, 0.17)]:
        row = [
            V(p)
            + V((cos(tau * i / 12) * w * span, h * y, sin(tau * i / 12) * d * span))
            for i in range(12)
        ]
        if previous:
            for i in range(12):
                face(c, previous[i - 1], previous[i], row[i], row[i - 1])
        previous = row


def resident(name, cloak, sash, hair, skin, hat):
    # Tailored silhouettes for the people of Hearthvale.
    for side in [-1, 1]:
        s = side * 0.11
        oval((s, 0.085, 0.04), 0.086, 0.084, 0.15, umber)
        shaft((s, 0.1, 0), (s, 0.53, 0), 0.076, umber, 8, 0.091)
        shaft((s, 0.47, 0), (s, 0.53, 0), 0.097, brass, 8)
        shaft((s, 0.52, 0), (s, 0.91, 0), 0.09, steel, 9, 0.12)
        shoulder = V((side * 0.21, 1.36, 0))
        elbow = V((side * 0.292, 1.055, 0.07))
        hand = V((side * 0.21, 0.92, 0.22))
        shaft(shoulder, elbow, 0.11, cloak, 10, 0.085)
        oval(shoulder, 0.133, 0.122, 0.13, sash)
        shaft(elbow, hand, 0.081, sash, 9, 0.054)
        shaft(hand, hand + (elbow - hand) * 0.23, 0.072, brass, 9, 0.073)
        oval(hand, 0.059, 0.082, 0.074, skin)
    shaft((0, 0.64, 0), (0, 1.03, 0), 0.284, cloak, 12, 0.178)
    shaft((0, 0.66, 0), (0, 0.712, 0), 0.284, brass, 12, 0.275)
    shaft((0, 0.96, 0), (0, 1.40, 0), 0.17, cloak, 12, 0.224)
    shaft((0, 0.971, 0), (0, 1.066, 0), 0.214, dark, 12, 0.205)
    box((0, 1.018, 0.204), (0.119, 0.092, 0.023), brass)
    shaft((-0.144, 1.42, 0.16), (0.15, 1.067, 0.152), 0.044, sash, 7)
    shaft((0, 1.40, 0), (0, 1.6, 0), 0.074, skin, 10)
    oval((0, 1.434, 0), 0.222, 0.084, 0.211, sash)
    gem((0, 1.395, 0.205), 0.056, 0.087, brass)
    oval((0, 1.648, 0), 0.125, 0.166, 0.135, skin)
    oval((0, 1.737, -0.039), 0.145, 0.118, 0.159, hair)
    for s in [-1, 1]:
        oval((s * 0.053, 1.668, 0.123), 0.019, 0.012, 0.008, "211622")
        shaft((s * 0.028, 1.702, 0.124), (s * 0.085, 1.713, 0.093), 0.01, hair, 6)
        oval((s * 0.11, 1.685, -0.051), 0.045, 0.115, 0.134, hair)
        if name in ["Warden", "Weaver", "Miner"]:
            for j in range(7):
                gem(
                    (s * (0.118 + 0.01 * j), 1.599 - 0.061 * j, 0.021 * j),
                    0.047,
                    0.069,
                    hair,
                )
            gem((s * 0.191, 1.16, 0.182), 0.031, 0.059, brass)
    gem((0, 1.633, 0.133), 0.023, 0.029, skin)
    shaft((-0.025, 1.591, 0.129), (0.025, 1.591, 0.129), 0.006, "813834", 6)
    if name in ["Hermit", "Trader"]:
        shaft((0, 1.581, 0.072), (0, 1.25, 0.239), 0.116, hair, 9, 0.012)
        for i in [-1, 1]:
            oval((i * 0.053, 1.596, 0.135), 0.059, 0.035, 0.047, hair)
    if name in ["Weaver", "Hermit"]:
        shaft((0, 1.767, -0.035), (0, 1.788, -0.035), 0.35, hat, 18)
        shaft((0, 1.774, 0), (0, 1.96, 0), 0.177, hat, 15, 0.103)
        shaft((0, 1.792, 0), (0, 1.836, 0), 0.176, sash, 16, 0.169)
        for j in range(3):
            gem((-0.163 + j * 0.031, 1.84, 0.108), 0.04, 0.055, "d65538")
    elif name == "Miner":
        oval((0, 1.752, 0), 0.162, 0.129, 0.161, hat)
        shaft((0, 1.729, 0), (0, 1.76, 0), 0.178, brass, 14)
        gem((0, 1.756, 0.174), 0.05, 0.062, warm)
    else:
        oval((0, 1.811, -0.04), 0.183, 0.115, 0.151, hat)
        shaft((0, 1.744, 0), (0, 1.795, 0), 0.162, brass, 16)
        gem((0, 1.802, 0.144), 0.045, 0.062, "73e6e2")
    bake(name)


def details():
    resident("Warden", "355482", "8e4340", "432d22", "af6549", "823832")
    resident("Weaver", "477356", "ede2b5", "af5925", "cd865a", "dcac5b")
    resident("Trader", "772539", "dc8e3f", "472627", "804b39", "5c2c65")
    resident("Hermit", "655886", "367173", "d4d1c7", "b57b58", "50465d")
    resident("Miner", "674326", "487886", "332b2a", "e0a86f", "435568")
    for j in range(6):
        for k in range(4):
            box(
                ((j - 2.5) * 0.38 + 0.09 * (k % 2), -0.022, (k - 1.5) * 0.335),
                (0.366, 0.059, 0.322),
                pick(["665e54", "766452", "665d57", "6f6663", "6d6154"]),
                u(-0.015, 0.015),
            )
    bake("Paving")
    shaft((0, 0, 0), (0, 2.24, 0), 0.086, "604431", 7)
    for y in [0.13, 0.22, 1.59, 1.81]:
        shaft((0, y, 0), (0, y + 0.07, 0), 0.125, brass, 7)
    shaft((0, 1.94, 0), (0, 2.31, 0), 0.16, warm, 6)
    shaft((0, 2.29, 0), (0, 2.51, 0), 0.28, steel, 6, 0.035)
    shaft((0, 1.86, 0), (0, 1.97, 0), 0.19, steel, 6)
    for i in range(6):
        p = radial(i * tau / 6) * 0.17
        shaft(p + up * 1.96, p + up * 2.32, 0.018, steel, 4)
    gem((0, 2.53, 0), 0.045, 0.087, brass)
    bake("Beacon")
    for j in range(12):
        d = radial(j * tau / 12)
        a = d * 0.327
        b = d * 0.39 + up * 0.49
        shaft(a, b, 0.093, pick(oak), 5)
    for h in [0.093, 0.42]:
        shaft((0, h, 0), (0, h + 0.054, 0), 0.441 if h < 0.3 else 0.48, steel, 12)
    for i in range(37):
        p = radial(i * 2.4) * u(0, 0.32)
        gem(
            p + up * u(0.49, 0.61),
            0.087,
            0.094,
            pick(["b53428", "cf4228", "97a13b", "dda339"]),
        )
    bake("Bushel")
    for x in [-1, 1]:
        box((x * 0.95, 0.43, 0), (0.123, 0.84, 0.123), pick(oak))
    for h in [0.31, 0.71]:
        box((0, h, 0), (2, 0.124, 0.083), pick(oak))
    bake("Fence")
    for side in [-1, 1]:
        box((0.44 * side, 0.11, 0), (0.081, 0.12, 2.4), steel)
    for j in range(6):
        box((0, 0.044, (j - 2.5) * 0.4), (1.32, 0.08, 0.17), pick(bark))
    bake("Track")
    for i in range(6):
        box(
            (0, 0.44, i * 0.21 - 0.53),
            (1.26, 0.85, 0.203),
            pick(["bf8c39", "9f7537", "c9953c"]),
        )
    for x in [-0.38, 0.38]:
        box((x, 0.45, 0), (0.054, 0.89, 1.31), "684b27")
    bake("Hay")


def kit():
    reset()
    nature()
    details()
    props()
    house("Inn", 5.84, 4.61, 4.08, "c29068", slate, True)
    house("Bazaar", 4.7, 3.73, 2.79, "d2b880", teal, True)
    house("Smithy", 4.36, 4.5, 2.95, "958176", russet)
    house("Lodge", 4.53, 3.63, 2.76, "dfbe87", slate)
    house("Apothecary", 4.7, 4.63, 3.46, "c4b382", teal)
    house("Barn", 7.51, 4.85, 3.08, "a44b36", slate)
    house("Cabin", 3.13, 2.96, 2.34, "cca679", russet)
    gate("Portal", True)
    gate("Arch", False)
    starfall()
    export("region")


def ground():
    reset()
    # Shared vertices at 0.55m samples keep the export modest and continuously blend roads.
    z, x = np.meshgrid(
        np.linspace(-81, 81, 301), np.linspace(-91, 91, 337), indexing="ij"
    )
    dist = np.full(x.shape, 200.0)
    road = dist.copy()
    for area in world["areas"]:
        dx = abs(x - area["x"])
        dz = abs(z - area["z"])
        w = area["w"] * 0.5
        d = area["d"] * 0.5
        dist = np.minimum(dist, np.maximum(dx - w, dz - d))
        if w > d or min(w, d) > 6:
            road = np.minimum(road, np.maximum(dx - w, dz + 0.42 * np.sin(x * 0.5)))
        if d > w or min(w, d) > 6:
            road = np.minimum(road, np.maximum(dx + 0.42 * np.sin(z * 0.47), dz - d))
    # The quarry climbs into a folded wall of basalt. Inside the navmesh, all foot animation stays on y=0.
    ridge = np.clip(dist - 0.5, 0, 4) * np.clip((x - z - 28) * 0.019, 0.1, 0.9)
    rng_grid = np.random.default_rng(3819)
    wave = np.sin(x * 1.22) * np.cos(z * 0.69) + np.sin((z + x) * 0.29)
    height = -0.018 + np.maximum(0, ridge) * (0.82 + 0.16 * wave)
    height = np.where(abs(x) < 1.58, -0.57, height)
    field = np.clip((0.48 + wave * 0.25), 0, 1)

    def mix(a, b, weight):
        t = weight[:, :, None]
        return a * (1 - t) + b * t

    green = mix(np.array(rgb("314434")), np.array(rgb("5d6333")), field)
    land = mix(green, np.array(rgb("555256")), np.clip((x - z - 44) * 0.03, 0, 1))
    land = mix(land, np.array(rgb("6d5c40")), np.clip((-x - z - 47) * 0.06, 0, 1))
    level = np.clip(
        2.16 - road + wave * 0.23 + rng_grid.uniform(-0.31, 0.31, x.shape), 0, 1
    )
    land = mix(land, np.array(rgb("78513b")), level)
    land = mix(
        land,
        np.array(rgb("74665b")),
        np.clip(11 - np.maximum(abs(x + 34), abs(z)), 0, 1),
    )
    land = mix(land, np.array(rgb("353d3d")), np.clip(dist * 0.48 + 0.45, 0, 1))
    land[:, :, :3] *= rng_grid.uniform(0.9, 1.12, x.shape)[:, :, None]
    land[:, :, 3] = np.clip(road / 3.0, 0, 1)
    points = np.stack((x, -z, height), axis=-1).reshape(-1, 3)
    n = x.shape[1]
    faces = [(k, k + n, k + n + 1, k + 1) for k in range(x.size - n) if k % n != n - 1]
    make_mesh("Terrain", points, faces, land.astype("float32").ravel())
    export("region_ground")


def vault():
    """The drowned king's basalt masonry, sunken sockets and sun compass."""
    # Keep the vault independent of random draws in the outdoor kit.
    rng.seed(3819)
    reset()
    basalt = ["303746", "3f4356", "545465", "56596b", "5d6273", "494d60"]
    pale = ["727680", "615e65", "787782", "585c6d"]
    bronze = "936939"
    gold = "e2ad5e"
    aqua = "48f2f7"
    night = "131d2e"
    for variant in range(4):
        box((0, -0.195, 0), (1, 0.29, 1), night)
        for j in range(variant % 2 + 1):
            z = (j - 0.5) * 0.5 if variant % 2 else 0
            depth = 0.484 if variant % 2 else 0.984
            color = pick(["656778", "707282", "616674", "696a79"])
            box((0, -0.046, z), (0.986, 0.068, depth), color)
            box((0, -0.022, z), (0.95, 0.034, depth - 0.034), color)
        bake(f"Flag{variant}")
    for h, name in [(2, "Parapet"), (8, "Bastion")]:
        box((0, h * 0.226 - 0.5, 0), (1, h * 0.45 + 1.0, 0.72), night)
        for i in range(h):
            depth = u(0.74, 0.85)
            if i % 3 == 1:
                for x in [-0.25, 0.25]:
                    box((x, i * 0.45 + 0.22, 0), (0.488, 0.428, depth), pick(basalt))
            else:
                box((0, i * 0.45 + 0.22, 0), (0.988, 0.43, depth), pick(basalt))
        for y in [0.06, h * 0.45 - 0.07]:
            box((0, y, 0), (0.994, 0.132, 0.92), pick(pale))
        box((0, h * 0.45 - 0.21, 0), (1, 0.046, 0.874), bronze)
        bake(name)
    # Fluted columns and a segmented arcade, aligned with 4 m passages.
    for y, h, w, c in [
        (0, 0.38, 0.94, steel),
        (0.38, 0.11, 0.81, bronze),
        (0.49, 2.83, 0.71, steel),
        (3.32, 0.17, 0.79, bronze),
        (3.49, 0.4, 0.97, steel),
    ]:
        box((0, y + h / 2, 0), (w, h, w), c)
    for i in range(4):
        for side in [-0.22, 0.22]:
            mid = radial(i * pi / 2) * 0.38 + radial(i * pi / 2 + pi / 2) * side
            shaft(mid + up * 0.49, mid + up * 3.32, 0.079, pick(pale), 6)
        mid = radial(i * pi / 2) * 0.372 + up * 2.42
        gem(mid, 0.154, 0.51, bronze)
        gem(mid + radial(i * pi / 2) * 0.08, 0.104, 0.33, aqua)
    bake("Column")
    for i in range(15):
        angle = pi * (i + 0.5) / 15
        offset = V((2.294 * cos(angle), 2.17 + 1.59 * sin(angle), 0))
        pitch = atan2(-2.294 * sin(angle), 1.59 * cos(angle))
        width = (
            2.0
            * sin(pi / 30)
            * ((2.294 * sin(angle)) ** 2 + (1.59 * cos(angle)) ** 2) ** 0.5
        )
        box(offset, (width, 0.55, 0.71), pick(pale), 0, pitch + pi / 2)
        for side in [-1, 1]:
            box(
                offset + V((0, 0, side * 0.37)),
                (width, 0.095, 0.064),
                bronze,
                0,
                pitch + pi / 2,
            )
    for side in [-1, 1]:
        gem((0, 3.76, side * 0.414), 0.24, 0.55, gold)
        gem((0, 3.76, side * 0.54), 0.172, 0.36, aqua)
    bake("Arcade")
    for c, name in [(warm, "Ember"), (aqua, "Spirit")]:
        shaft((0, 0, 0), (0, 1.22, 0), 0.27, steel, 8, 0.14)
        shaft((0, 1.17, 0), (0, 1.65, 0), 0.15, bronze, 8, 0.47)
        shaft((0, 1.52, 0), (0, 1.66, 0), 0.47, steel, 8)
        for i in range(8):
            offset = radial(i * tau / 8)
            shaft(
                offset * 0.26 + up * 1.5,
                offset * 0.465 + up * 1.95,
                0.068,
                gold,
                4,
                0.007,
            )
            gem(offset * 0.166 + up * u(1.72, 1.83), 0.134, u(0.22, 0.52), c, 5)
        gem((0, 1.96, 0), 0.18, 0.47, c)
        bake(name)
    for motif, count, trim, spark in [
        ("Forge", 6, "8a3930", warm),
        ("Tide", 8, "29617b", aqua),
        ("Sun", 12, "44203c", gold),
        ("Crown", 5, "673452", warm),
        ("Seal", 4, "263758", aqua),
    ]:
        # Thin inlaid rings leave the underlying stone visible.
        for radius, width, color in [
            (0.56, 0.12, bronze),
            (0.66, 0.027, spark),
            (2.04, 0.14, trim),
            (2.19, 0.06, gold),
            (2.46, 0.19, trim),
            (2.61, 0.043, bronze),
        ]:
            for j in range(96):
                a = radial(j * tau / 96)
                b = radial((j + 1) * tau / 96)
                face(
                    color,
                    a * radius,
                    a * (radius + width),
                    b * (radius + width),
                    b * radius,
                )
        for j in range(count):
            angle = tau * j / count
            a = radial(angle)
            b = radial(angle + pi / 2)
            for side, c in [(1, gold), (-1, bronze)]:
                face(c, a * 0.74, a * 1.16 + b * side * 0.23, a * 2.01)
            for k in range(3):
                box(
                    a * 2.349 + b * ((k - 1) * 0.074),
                    (0.142 if k == 1 else 0.092, 0.007, 0.034),
                    spark,
                    angle,
                )
        bake(motif)
    shaft((0, 0, 0), (0, 0.14, 0), 0.54, steel, 8)
    shaft((0, 0.14, 0), (0, 0.31, 0), 0.48, bronze, 8, 0.32)
    shaft((0, 0.31, 0), (0, 0.84, 0), 0.27, steel, 8, 0.22)
    shaft((0, 0.82, 0), (0, 0.98, 0), 0.24, gold, 8, 0.41)
    gem((0, 1.52, 0), 0.24, 0.46, aqua)
    for i in range(6):
        point = radial(i * tau / 6) * 0.378
        gem(point + up * 1.08, 0.058, 0.24, bronze)
    bake("Prism")
    for side in [-1, 1]:
        x = side * 0.718
        box((x, 1.18, 0), (0.17, 2.36, 0.17), umber)
        shaft((x, 0, 0), (x, 0.36, 0), 0.23, steel, 8, 0.19)
        for y in [0.42, 1.83, 2.21]:
            box((x, y, 0), (0.214, 0.11, 0.214), gold)
        shaft((x, 1.51, 0), (x * 0.38, 2.17, 0), 0.066, oak[0])
    box((0, 2.19, 0), (1.94, 0.21, 0.25), umber)
    shaft((0, 0.63, 0), (0, 2.21, 0), 0.053, bronze)
    gem((0, 0.68, 0), 0.105, 0.17, aqua)
    for y, h, r, tip, c in [
        (0.83, 0.091, 0.558, 0.565, gold),
        (0.92, 0.3, 0.568, 0.379, bronze),
        (1.22, 0.47, 0.377, 0.301, bronze),
        (1.69, 0.17, 0.3, 0.156, gold),
        (1.86, 0.22, 0.106, 0.077, bronze),
    ]:
        shaft((0, y, 0), (0, y + h, 0), r, c, 16, tip)
    for i in range(12):
        gem(
            radial(i * tau / 12) * 0.341 + up * 1.424,
            0.067,
            0.18,
            gold if i % 2 == 0 else aqua,
        )
    bake("Bell")

    # The narrow faces of each standard project only a few centimetres from the
    # wall. Each keep hangs the colors of the family that held it.
    for name, cloth in [("Indigo", "252a64"), ("Wine", "692639")]:
        box((0, 2.98, 0), (1.45, 0.073, 0.087), bronze)
        for side in [-1, 1]:
            gem((0.72 * side, 2.98, 0), 0.09, 0.14, gold)
        for i in range(12):
            x = (i - 5.5) * 0.091
            height = 1.78 - abs(x) * 0.74
            z = 0.033 + 0.033 * sin(i * 1.27)
            box(
                (x, 2.967 - height * 0.5, z),
                (0.093, height, 0.045),
                gold if i in [0, 11] else cloth,
            )
            box((x, 3.02 - height, z + 0.023), (0.093, 0.055, 0.019), bronze)
        gem((0, 2.2, 0.1), 0.148, 0.47, gold)
        for side in [-1, 1]:
            gem((side * 0.208, 2.36, 0.1), 0.093, 0.217, bronze)
        bake(name)
    export("region_vault")


if __name__ == "__main__":
    kit()
    ground()
    vault()

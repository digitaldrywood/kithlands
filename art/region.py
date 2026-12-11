"""Build the original Kingfisher Vale scenery kit and its connected ground.

Run blender -b --factory-startup --python-exit-code 1 -P art/region.py.
Art coordinates follow Godot X, Y (height), Z. Source placements live in
shared/field_world.json. The static kit is instanced in cells by region.gd.
"""

import json
import os
from functools import cache
from math import atan2, cos, pi, sin, tau
from pathlib import Path
from random import Random

import bpy
import numpy as np
from mathutils import Vector as V

root = Path(__file__).resolve().parents[1]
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
        export_texcoords=False,
    )


def make_mesh(name, coords, faces, colors):
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(coords, [], faces)
    if name == "Terrain":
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
    bsdf.inputs["Roughness"].default_value = 0.85
    bsdf.inputs["Metallic"].default_value = 0
    mat.use_backface_culling = False
    mesh.materials.append(mat)
    obj = bpy.data.objects.new(name, mesh)
    bpy.context.collection.objects.link(obj)


geometry = []


def face(c, *ps):
    geometry.append((c, ps))


def bake(name):
    indices = {}
    faces = []
    colors = []
    coords = []
    for c, vs in geometry:
        poly = []
        for v in vs:
            key = (tuple(v), c)
            if key not in indices:
                indices[key] = len(coords)
                coords.append((v[0], -v[2], v[1]))
                colors.extend(rgb(c))
            poly.append(indices[key])
        faces.append(poly)
    make_mesh(name, coords, faces, colors)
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
        for j in range(6):
            gem(tip - up * j * 0.05 + radial(j * 2.39) * 0.04, 0.047, 0.061, c, 4)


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
    for i in range(8):
        a = radial(i * 2.4)
        p = tip + a * u(0.04, 0.59) + up * u(-0.18, 0.31)
        for j in range(5):
            d = radial(j * 2.4 + u(-0.2, 0.2))
            blade(
                p,
                d * u(0.34, 0.61) + up * u(-0.42, 0.14),
                up.cross(d) * u(0.12, 0.25),
                c,
            )


def spruce():
    shaft((0, -0.22, 0), (0, 5.2, 0), 0.24, "4b3126", 6, 0.04)
    for i in range(7):
        p = up * (1.3 + 0.59 * i)
        span = 1.62 - 0.2 * i
        for j in range(14):
            d = radial(j * tau / 14 + i)
            end = p + d * span * u(0.72, 1.13) - up * u(0.08, 0.4)
            side = up.cross(d) * span * 0.36
            c = pick(teal)
            face(c, end - side, end, p + up * 0.81)
            face(c, end, end + side, p + up * 0.81)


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
        for k in (-1, 1):
            box(
                (side * w, h * 0.61, k * d * 0.5),
                (0.04, 0.16, d * 1.37),
                umber,
                pi / 2,
                k * 0.71,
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
    for j in range(7):
        box((0, h + 0.8, d + 0.05), (0.17, 1.7, 0.22), umber) if j == 0 else None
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
    bake(name)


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


def props():
    for i in range(13):
        box(((i - 6) * 0.36, -0.085, 0), (0.349, 0.17, 4.19), pick(oak))
    for s in [-1, 1]:
        box((0, 0.68, 1.97 * s), (4.81, 0.16, 0.19), umber)
        for x in (-2.17, 0, 2.17):
            box((x, 0.27, 1.97 * s), (0.23, 1.24, 0.23), umber)
            box((x, 0.86, 1.97 * s), (0.32, 0.11, 0.31), brass)
            gem((x, 1.12, 1.97 * s), 0.14, 0.24, warm)
    bake("Crossing")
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
    shaft((0, 0, 0), (0, 2.72, 0), 0.085, umber, 8)
    shaft((-0.77, 2.37, 0), (0.77, 2.37, 0), 0.063, brass, 6)
    box((0, 1.75, 0.08), (1.11, 1.21, 0.046), "214d83")
    for s in [-1, 1]:
        box((s * 0.51, 1.75, 0.12), (0.063, 1.2, 0.053), brass)
        box((s * 0.17, 1.86, 0.137), (0.39, 0.10, 0.057), brass, 0, s * 0.47)
    gem((0, 1.62, 0.13), 0.13, 0.29, brass)
    gem((0, 2.85, 0), 0.15, 0.26, warm)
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
    for j in range(8):
        p = V((u(-0.42, 0.42), 0, u(-0.42, 0.42)))
        q = p + up * u(0.13, 0.27)
        shaft(p, q, 0.047, "dfc392", 5)
        shaft(q, q + up * 0.113, 0.153, "c84d39", 7, 0.062)
    bake("Shrooms")
    for j in range(4):
        h = 0.71 * j
        shaft((0, h, 0), (0, h + 0.69, 0), 0.49, pick(masonry), 9)
        shaft((0, h, 0), (0, h + 0.14, 0), 0.54, steel, 9)
    gem((0, 3.16, 0), 0.4, 0.76, "73e6e2")
    bake("Rune")
    for j in range(3):
        shaft((0, 0, 0), (0, 0.79, 0), 0.49, pick(oak), 10)
        shaft((0, 0.16 + 0.23 * j, 0), (0, 0.23 + 0.23 * j, 0), 0.515, brass, 10)
    bake("Hive")
    for i in range(5):
        p = radial(i * 2.4) * 0.38
        gem(p + up * 0.077, 0.105, 0.111, "c63b27")
    bake("Apples")


def kit():
    reset()
    nature()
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
    points = np.stack((x, -z, height), axis=-1).reshape(-1, 3)
    n = x.shape[1]
    faces = [(k, k + n, k + n + 1, k + 1) for k in range(x.size - n) if k % n != n - 1]
    make_mesh("Terrain", points, faces, land.astype("float32").ravel())
    export("region_ground")


kit()
ground()

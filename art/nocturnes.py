"""Articulated Vale predators, authored in Godot axes (+Z faces forward).

Run Blender 4.2 with --background --factory-startup --python art/nocturnes.py
after the legacy actor generators. Set PREDATOR_DIR for an isolated preview.
"""

import os
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

import bpy
from mathutils import Vector as V

OUT = Path(
    os.environ.get("PREDATOR_DIR", Path(__file__).resolve().parents[1] / "godot/assets")
)
bpy.ops.wm.read_factory_settings(use_empty=True)
rng = Random(271)
X, Y, Z = V((1, 0, 0)), V((0, 1, 0)), V((0, 0, 1))
parts = []


def pigment(name, roughness, fire=False):
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    shader = mat.node_tree.nodes["Principled BSDF"]
    shader.inputs["Roughness"].default_value = roughness
    mat.use_backface_culling = False
    if fire:
        shader.inputs["Base Color"].default_value = (1, 0.49, 0.016, 1)
        shader.inputs["Emission Color"].default_value = (1, 0.66, 0.39, 1)
        shader.inputs["Emission Strength"].default_value = 1.42
    else:
        paint = mat.node_tree.nodes.new("ShaderNodeVertexColor")
        paint.layer_name = "Coat"
        mat.node_tree.links.new(paint.outputs["Color"], shader.inputs["Base Color"])
    return mat


palette = [
    pigment("Storm pelt", 0.86),
    pigment("Polished horn", 0.35),
    pigment("Ember eyes", 0.23, True),
    pigment("Wine silk", 0.6),
]


def rgb(value):
    if isinstance(value, str):
        return V(tuple((x / 255) ** 2.2 for x in bytes.fromhex(value)))
    return value


def blend(a, b, t):
    return rgb(a).lerp(rgb(b), max(0, min(t, 1)))


def xyz(v):
    return v.x, -v.z, v.y


class Piece:
    """One animated pivot, merging detail into a small number of material draws."""

    def __init__(self, name, pivot, parent=None):
        self.pivot = V(pivot)
        self.name = name
        self.parent = parent
        self.vertices = []
        self.shades = []
        self.faces = []
        self.slots = []
        self.fibre_normals = {}
        self.pose_name = "Blink"
        self.pose_delta = {}
        self.snarl = {}
        parts.append(self)

    def vert(self, p, c):
        self.vertices.append(xyz(p - self.pivot))
        self.shades.append(rgb(c))
        return len(self.vertices) - 1

    def face(self, mat, *indices):
        self.faces.append(indices)
        self.slots.append(mat)

    def build(self):
        mesh = bpy.data.meshes.new(self.name)
        mesh.from_pydata(self.vertices, [], self.faces)
        # Godot must encounter the emissive or horn surface before the painted coat.
        slots = [m for m in (2, 1, 3, 0) if m in self.slots]
        for index in slots:
            mesh.materials.append(palette[index])
        layer = mesh.color_attributes.new("Coat", "FLOAT_COLOR", "POINT")
        for v, c in zip(layer.data, self.shades):
            # glTF COLOR_0 is normalized, including the tips of bright scales.
            v.color = (*(min(1.0, max(0.0, x)) for x in c), 1)
        for p, m in zip(mesh.polygons, self.slots):
            p.material_index = slots.index(m)
            p.use_smooth = True
        mesh.update()
        if self.fibre_normals:
            # Blend the locks back to the skin normal to carry the same lighting
            # across adjacent strands, including their narrow trailing tips.
            custom = [(0, 0, 0)] * len(mesh.vertices)
            for index, direction in self.fibre_normals.items():
                custom[index] = (
                    mesh.vertices[index].normal.lerp(direction, 0.74).normalized()
                )
            mesh.normals_split_custom_set_from_vertices(custom)
        self.obj = bpy.data.objects.new(self.name, mesh)
        bpy.context.collection.objects.link(self.obj)
        self.obj.location = xyz(self.pivot)
        if self.pose_delta:
            self.obj.shape_key_add(name="Basis", from_mix=False)
            for name, offsets in ((self.pose_name, self.pose_delta), ("Snarl", self.snarl)):
                if offsets:
                    pose = self.obj.shape_key_add(name=name, from_mix=False)
                    for index, shift in offsets.items():
                        pose.data[index].co += shift
        if self.parent:
            self.obj.parent = self.parent.obj
            self.obj.location = xyz(self.pivot - self.parent.pivot)

    def sweep(self, rows, shade, n=12, m=0, straight=None):
        # Profiles are (centre, width, depth), interpolated along a spine.
        points = [V(k[0]) for k in rows]
        last = None
        for j, (point, w, d) in enumerate(rows):
            axis = (
                straight
                if straight is not None
                else (
                    points[min(j + 1, len(rows) - 1)] - points[max(j - 1, 0)]
                ).normalized()
            )
            ref = X if abs(axis.x) < 0.94 else Z
            u = axis.cross(ref).normalized().cross(axis)
            v = axis.cross(u)
            ring = []
            for i in range(n):
                a = tau * i / n
                p = V(point) + u * w * cos(a) + v * d * sin(a)
                col = shade(j, a, p) if callable(shade) else shade
                ring.append(self.vert(p, col))
            if last:
                for i in range(n):
                    self.face(m, last[i - 1], last[i], ring[i], ring[i - 1])
            else:
                self.face(m, *reversed(ring))
            last = ring
        self.face(m, *last)

    def line(self, color, p, q, r, tip=None, n=7, m=0):
        tip = tip if tip is not None else r
        self.sweep([(p, r, r), (q, tip, tip)], color, n, m)

    def oval(self, color, p, w, h, d, n=12, m=0):
        rows = []
        for j in range(7):
            a = (j / 6 - 0.5) * pi * 0.967
            rows.append((V(p) + Y * h * sin(a), w * cos(a), d * cos(a)))
        self.sweep(rows, color, n, m, Y)

    def lock(self, base, flow, out, width, high, low=None):
        # Curled locks taper away from the skin, with a raised central ridge.
        p = V(base)
        t = V(flow)
        normal = V(out).normalized()
        side = t.cross(normal).normalized() * width
        normal = side.cross(t).normalized()
        if normal.dot(V(out)) < 0:
            normal = -normal
        dark = rgb(low) if low else rgb(high) * 0.42
        light = rgb(high)
        a = self.vert(p - side * 0.74, dark)
        b = self.vert(p + side * 0.74, dark)
        mid = p + t * 0.43 + normal * width * 0.34
        c = self.vert(mid - side, light * 0.83)
        d = self.vert(mid + side, light * 0.83)
        e = self.vert(mid + normal * width * 0.38, light * 1.28)
        tip = self.vert(p + t + normal * width * 0.28, light * 0.87)
        f = self.vert(mid - normal * width * 0.39, dark)
        for index in range(a, f + 1):
            self.fibre_normals[index] = V(xyz(normal))
        for tri in [
            (a, b, e),
            (b, d, e),
            (a, e, c),
            (c, e, tip),
            (e, d, tip),
            (a, c, f),
            (d, b, f),
            (a, f, b),
            (f, c, tip),
            (d, f, tip),
        ]:
            self.face(0, *tri)


def emit(stem):
    for part in parts:
        part.build()
    bpy.ops.export_scene.gltf(
        filepath=str(OUT / (stem + ".glb")),
        export_format="GLB",
        export_animations=False,
        export_vertex_color="ACTIVE",
        export_yup=True,
    )
    bpy.ops.object.select_all(action="SELECT")
    bpy.ops.object.delete()
    parts.clear()


ink = "161525"
coal = "303047"
indigo = "494959"
blue = "66728b"
pearl = "d3ceba"
horn = "e2c590"
throat = "341225"
nose = "1b1723"


def ear(part, p, side, k, lining):
    # Folded outer helix, deeply set cup, bright inner tragus.
    o = V(p)

    def local(x, y, z):
        return o + V((side * x, y, z)) * k

    rim = [
        (-0.105, 0.005, 0.022),
        (-0.078, 0.162, 0.019),
        (0.028, 0.274, -0.036),
        (0.12, 0.346, -0.082),
        (0.132, 0.135, -0.035),
        (0.095, 0.007, 0.022),
        (0.008, -0.027, 0.039),
    ]
    center = local(0.029, 0.111, 0.026)
    mid = part.vert(center - Z * k * 0.081, throat)
    back = part.vert(center - Z * k * 0.134, coal)
    border = []
    interior = []
    for x, y, z in rim:
        r = local(x, y, z)
        border.append(part.vert(r, blend(coal, blue, 1 - y * 2.5)))
        interior.append(part.vert(center.lerp(r, 0.73) + Z * 0.018 * k, lining))
    for i in range(len(rim)):
        part.face(0, border[i - 1], border[i], interior[i], interior[i - 1])
        part.face(0, interior[i - 1], interior[i], mid)
        part.face(0, border[i], border[i - 1], back)
    for i in range(4):
        part.lock(
            local(-0.052 + i * 0.031, 0.008, 0.031),
            (0.024 * side * k, (0.11 - 0.016 * i) * k, -0.014 * k),
            (0, 0, 1),
            0.025 * k,
            lining,
        )


def eyes(part, origin, s, k, species="wolf"):
    """Inset cornea, limbus, hand-painted iris and separate wet catchlight."""
    bat = species == "bat"
    thief = species == "goblin"
    yaw = 0.33 if thief else 0.58
    normal = V((s * sin(yaw), 0, cos(yaw)))
    along = V((s * cos(yaw), 0, -sin(yaw)))
    p = V(origin) + normal * k * 0.008
    slope = 0.05 if bat else 0.21 if thief else 0.15
    half = 0.048 if bat else 0.058
    lid = "57673e" if thief else "583440" if bat else "716b60"
    iris = "995538" if bat else "d98123" if thief else "cd9041"
    aperture = 0.039 if bat else 0.031
    newt = species == "newt"
    if newt:
        lid, iris, aperture, slope = "814332", "ff9523", 0.034, 0.08
    for sign in [-1, 1]:
        roll = []
        for i in range(11):
            u = i / 5 - 1
            bow = (1 - u * u) ** 0.8
            loc = p + k * (
                along * half * u
                + Y * (slope * half * u + sign * aperture * bow)
                + normal * (0.026 * bow - 0.002)
            )
            roll.append((loc, k * (0.005 + 0.006 * bow), k * (0.008 + 0.009 * bow)))
        start = len(part.vertices)
        shade = rgb(lid) if sign > 0 else blend(lid, ink, 0.38)
        part.sweep(roll, shade, 6)
        prior = None
        for j in range(11):
            u = j / 5 - 1
            bow = (1 - u * u) ** 0.8
            offset = -0.006 + sign * (0.008 - aperture)
            slide = Y * offset + normal * 0.005
            for index in range(start + 6 * j, start + 6 * (j + 1)):
                part.pose_delta[index] = V(xyz(slide * k * bow))
            row = []
            for t, depth, light in [(0, -0.019, 0.64), (0.5, 0.001, 1.06), (1, 0, 0.83)]:
                rim = roll[j][0]
                fixed = Y * (sign * 0.012 * (1 - t)) + normal * depth
                vertex = part.vert(rim + k * fixed, shade * light)
                row.append(vertex)
                part.pose_delta[vertex] = V(xyz(slide * (k * bow * t)))
            if prior:
                for band in range(2):
                    quad = (prior[band], row[band], row[band + 1], prior[band + 1])
                    part.face(0, *(quad if s * sign < 0 else reversed(quad)))
            prior = row
    iris_start = len(part.vertices)
    # A ring stack runs from the skull outwards to the dome of the eye.
    rings = [
        (-0.025, half, aperture, ink),
        (0.017, half * 0.86, aperture * 0.93, ink),
        (0.029, 0.033, 0.027, "291a15"),
        (0.032, 0.026, 0.024, iris),
        (0.035, 0.018, 0.017, iris),
        (0.036, 0.014, 0.016, ink),
        (0.037, 0.001, 0.001, ink),
    ]
    if newt:
        rings[4:6] = [(0.035, 0.011, 0.022, "ffbf50"), (0.036, 0.006, 0.021, ink)]
    for i, (z, w, h, tone) in enumerate(rings):
        row = []
        for j in range(16):
            a = tau * j / 16
            dx = w * cos(a)
            loc = p + k * (normal * z + along * dx + Y * (h * sin(a) + slope * dx))
            col = rgb(tone) * (1.0 - 0.42 * sin(a) + 0.16 * cos(a * 7))
            row.append(part.vert(loc, col))
        if i:
            for j in range(16):
                corners = (prev[j - 1], prev[j], row[j], row[j - 1])
                material = 2 if newt and i in (3, 4, 5) else 1
                part.face(material, *(corners if s > 0 else reversed(corners)))
        prev = row
    part.oval(
        "ffffff",
        p + (normal * 0.037 + Y * 0.01 - X * 0.008) * k,
        0.006 * k,
        0.006 * k,
        0.005 * k,
        6,
        2,
    )
    for index in range(iris_start, len(part.vertices)):
        x, back, y = part.vertices[index]
        relative = V((x, y, -back)) + part.pivot - p
        height = relative.y - slope * relative.dot(along)
        depth = max(0, relative.dot(normal) - 0.006 * k)
        shift = Y * (-height * 0.96 - 0.006 * k) - normal * (depth * 0.9)
        part.pose_delta[index] = V(xyz(shift))


def wolf():
    body = Piece("Beast", (0, 0.68, 0))
    # Croup, tucked flank, deep ribs, shoulder, and forward-canted hacking mane.
    profile = [
        (-0.76, 0.77, 0.086, 0.13),
        (-0.665, 0.77, 0.208, 0.242),
        (-0.49, 0.772, 0.265, 0.307),
        (-0.27, 0.79, 0.239, 0.247),
        (-0.12, 0.78, 0.232, 0.248),
        (0.051, 0.756, 0.271, 0.303),
        (0.204, 0.754, 0.297, 0.366),
        (0.36, 0.779, 0.313, 0.413),
        (0.49, 0.829, 0.295, 0.411),
        (0.58, 0.881, 0.254, 0.31),
        (0.668, 0.924, 0.168, 0.215),
        (0.705, 0.965, 0.092, 0.118),
    ]

    def coat(j, a, p):
        ridge = sin(a)
        side = blend("998877", blue, abs(cos(a)) * 0.8)
        color = blend(side, coal, (ridge + 0.04) * 1.58)
        color = blend(color, pearl, (-ridge - 0.25) * 1.19)
        return color * rng.uniform(0.84, 1.12)

    body.sweep([((0, y, z), w, d) for z, y, w, d in profile], coat, 24, straight=Z)
    for j, (z, y, w, d) in enumerate(profile[1:-1], 1):
        for i in range(22):
            a = tau * (i + rng.uniform(-0.28, 0.28)) / 22
            normal = V((cos(a), sin(a), 0))
            flow = V(
                (normal.x * 0.032, normal.y * 0.04 - 0.049, -rng.uniform(0.125, 0.20))
            )
            if j >= 6:
                flow *= 1.46
            pos = (
                V((w * normal.x, y + d * normal.y, z + rng.uniform(-0.024, 0.026)))
                - normal * 0.031
            )
            shade = coat(j, a, pos) * rng.uniform(0.83, 1.46)
            body.lock(pos, flow, normal, rng.uniform(0.03, 0.056), shade)
            if normal.y > -0.1:
                # Highlights echo the nap along the mane and flanks.
                for k in range(3):
                    seed = V(
                        (
                            rng.uniform(-0.018, 0.018),
                            rng.uniform(-0.012, 0.012),
                            rng.uniform(-0.036, 0.026),
                        )
                    )
                    body.lock(
                        pos + normal * 0.02 + seed,
                        flow * 0.85 + normal * 0.01,
                        normal,
                        0.016,
                        shade * rng.uniform(0.84, 1.42),
                    )
    for j in range(2, 7):
        z, y, _, depth = profile[j]
        for i in range(12):
            offset = (i - 5.5) * 0.022
            normal = V((offset * 3, 1, 0))
            body.lock(
                (
                    offset,
                    y + depth - 0.019 - offset * offset * 1.6,
                    z + 0.023 * cos(i * 3.2),
                ),
                (offset * 0.27, 0.025 + 0.044 * sin(i * 0.23), -0.171),
                normal,
                0.027,
                blend(coal, blue, 0.17 + 0.18 * sin(i * 3.45)),
            )
    for s in (-1, 1):
        for i in range(14):
            base = V(
                (
                    s * rng.uniform(0.016, 0.19),
                    1.15 + rng.uniform(-0.08, 0.05),
                    0.41 + rng.uniform(-0.07, 0.05),
                )
            )
            body.lock(
                base,
                (s * 0.059, 0.122 - i * 0.005, -0.26),
                (s * 0.35, 1, 0),
                rng.uniform(0.025, 0.046),
                blend(coal, blue, 0.13 + i * 0.036),
            )
        for i in range(7):
            body.lock(
                (s * (0.030 + i * 0.037), 0.944 - 0.011 * i, 0.573),
                (0.061 * s, -0.31 - i * 0.016, 0.076 - 0.024 * i),
                (s * 0.27, 0.02, 1),
                0.071,
                blend(pearl, blue, i * 0.118),
            )
        for rear in [False, True]:
            z = -0.45 if rear else 0.42
            x = 0.2 * s
            leg = Piece(
                ("Hind" if rear else "Fore") + ("L" if s < 0 else "R"),
                (x, 0.69, z),
                body,
            )
            # The hind knee points forward, the hock turns back.
            rows = (
                [
                    (0.931, -0.04, 0.059, 0.091),
                    (0.797, -0.019, 0.135, 0.171),
                    (0.653, 0.037, 0.152, 0.187),
                    (0.484, 0.113, 0.107, 0.112),
                    (0.395, 0.041, 0.084, 0.115),
                    (0.282, -0.112, 0.059, 0.084),
                    (0.251, -0.138, 0.059, 0.072),
                    (0.19, -0.107, 0.05, 0.054),
                    (0.094, -0.052, 0.048, 0.049),
                ]
                if rear
                else [
                    (0.952, -0.055, 0.069, 0.112),
                    (0.788, -0.034, 0.121, 0.157),
                    (0.636, -0.055, 0.123, 0.16),
                    (0.507, -0.09, 0.089, 0.114),
                    (0.376, -0.062, 0.069, 0.078),
                    (0.23, -0.019, 0.054, 0.054),
                    (0.18, -0.01, 0.061, 0.057),
                    (0.078, 0.021, 0.051, 0.049),
                ]
            )

            def leg_color(j, a, p, s=s):
                return blend(blue, coal, j * 0.15) * (0.85 + 0.26 * cos(a) * s)

            leg.sweep(
                [((x, y, z + dz), w, d) for y, dz, w, d in rows],
                leg_color,
                14,
                straight=-Y,
            )
            for i in range(5):
                leg.lock(
                    (x + s * 0.084, 0.76 - i * 0.058, z - 0.06),
                    (0.041 * s, -0.128, -0.10),
                    (s, 0, 0),
                    0.05,
                    blend(blue, coal, i * 0.21),
                )
            for i in range(13):
                t = rng.random()
                p = V(
                    (
                        x + s * (0.092 + t * 0.014),
                        0.82 - t * 0.29,
                        z + rng.uniform(-0.066, 0.036),
                    )
                )
                leg.lock(
                    p,
                    (s * 0.041, -0.135, rng.uniform(-0.15, -0.04)),
                    (s, 0, 0),
                    0.032,
                    blend(coal, blue, rng.uniform(0.15, 0.51)),
                )
            paw_z = z + rows[-1][1] + 0.042
            # Hinge at the carpal pad, above the metacarpals. Roll the
            # toes independently of shin pitch at toe-off and paw strike.
            ankle = Piece(leg.name + "Pad", (x, 0.094, paw_z - 0.042), leg)
            ankle.oval(coal, (x, 0.096, paw_z - 0.036), 0.066, 0.061, 0.07, 9)
            ankle.oval("291f28", (x, 0.022, paw_z), 0.071, 0.022, 0.063, 8)
            if not rear:
                ankle.line(
                    "77675c",
                    (x - s * 0.045, 0.12, paw_z - 0.04),
                    (x - s * 0.071, 0.09, paw_z - 0.021),
                    0.014,
                    0.001,
                    6,
                )
            ankle.oval(coal, (x, 0.076, paw_z), 0.102, 0.069, 0.116)
            for i in range(4):
                offset = (i - 1.5) * 0.051
                toe = paw_z + 0.089 - abs(offset) * 0.35
                ankle.oval(indigo, (x + offset, 0.046, toe), 0.034, 0.044, 0.061, 8)
                ankle.line(
                    "6b605a",
                    (x + offset, 0.05, toe + 0.042),
                    (x + offset, 0.017, toe + 0.092),
                    0.016,
                    0.002,
                    6,
                    1,
                )
    tail = Piece("Brush", (0, 0.81, -0.65), body)
    brush = [
        (-0.628, 0.81, 0.087),
        (-0.768, 0.822, 0.096),
        (-0.91, 0.756, 0.139),
        (-1.07, 0.635, 0.159),
        (-1.223, 0.542, 0.124),
        (-1.371, 0.517, 0.053),
        (-1.447, 0.541, 0.005),
    ]
    tail.sweep(
        [((0, y, z), r, r) for z, y, r in brush],
        lambda j, a, p: blend(blue, coal, j * 0.182),
        14,
    )
    for j, (z, y, r) in enumerate(brush[1:-1], 1):
        for i in range(12):
            a = (i + j * 0.5) * tau / 12
            q = V((cos(a), sin(a), 0))
            tail.lock(
                V((0, y, z)) + q * (r * 0.77),
                q * 0.03 + V((0, -0.078 if j < 4 else 0.016, -0.15)),
                q,
                r * 0.48,
                blend(blue, coal, j * 0.165) * rng.uniform(0.72, 1.3),
            )
    head = Piece("Snout", (0, 0.97, 0.47), body)

    def curl(start, side, lift, spread, pull, roll=0.0):
        for index in range(start, len(head.vertices)):
            _, back, _ = head.vertices[index]
            front = min(1, max(0, (head.pivot.z - back - 0.90) / 0.20))
            head.snarl[index] = V(xyz(V((spread * side, lift + front * roll, -pull))))

    skull = [
        (0.431, 1.039, 0.147, 0.173),
        (0.551, 1.072, 0.238, 0.243),
        (0.695, 1.09, 0.255, 0.245),
        (0.797, 1.062, 0.215, 0.205),
        (0.864, 1.029, 0.173, 0.151),
        (0.942, 1.002, 0.121, 0.114),
        (1.091, 0.997, 0.105, 0.082),
        (1.142, 1.002, 0.072, 0.061),
    ]

    def mask(j, a, p):
        return blend(
            blend(pearl, blue, 0.28), coal, (sin(a) + 0.39) * 1.07
        ) * rng.uniform(0.89, 1.12)

    head.sweep([((0, y, z), w, h) for z, y, w, h in skull], mask, 24, straight=Z)
    for s in (-1, 1):
        hinge = (s * 0.143, 1.202, 0.653)
        pinna = Piece("Pinna" + ("L" if s < 0 else "R"), hinge, head)
        ear(pinna, hinge, s, 0.96, "90554a")
        for i in range(16):
            y = 1.238 - i * 0.024
            pos = (s * (0.133 + 0.049 * sin(i * 0.228)), y, 0.815 - i * 0.0033)
            f = (
                s * (0.112 + 0.042 * sin(i * 0.243) + rng.uniform(-0.016, 0.019)),
                -0.041 - i * 0.009,
                rng.uniform(-0.223, -0.16),
            )
            shade = blend(blue, pearl, (i - 3) * 0.105)
            head.lock(pos, f, (s, 0.12, 0.41), 0.043, shade * rng.uniform(0.72, 1.26))
        # Short guard hairs along the orbital arch and swept cheek.
        for j in range(21):
            t = j / 20
            pos = V(
                (
                    s * (0.084 + 0.114 * t),
                    1.139 - 0.109 * t + 0.033 * sin(t * 7),
                    0.914 - 0.094 * t,
                )
            )
            flow = V((s * (0.053 + 0.02 * sin(j * 5)), 0.024 - 0.069 * t, -0.064))
            head.lock(
                pos, flow, (s * 0.58, 0.14, 0.72), 0.011, blend("938b79", pearl, t)
            )
        eyes(head, (s * 0.139, 1.113, 0.883), s, 1.14)
        brow = len(head.vertices)
        head.lock(
            (s * 0.049, 1.136, 0.932),
            (s * 0.189, 0.065, -0.12),
            (0, 1, 0.63),
            0.037,
            blue,
        )
        head.lock(
            (s * 0.079, 1.071, 0.915),
            (s * 0.16, -0.037, -0.141),
            (s, 0.13, 0.86),
            0.031,
            pearl,
        )
        curl(brow, s, -0.008, -0.006, -0.005, -0.016)
        cheek = len(head.vertices)
        head.oval("bbaa99", (s * 0.067, 0.971, 1.026), 0.073, 0.077, 0.119, 20)
        for i in range(3):
            root = V((s * (0.138 - 0.004 * i), 0.966 + 0.012 * i, 1.013 + 0.028 * i))
            head.oval(coal, root, 0.005, 0.005, 0.006, 6)
            head.line(
                "bda989",
                root,
                (s * (0.225 + 0.028 * i), 0.937 + 0.025 * i, 0.959 + 0.029 * i),
                0.0025,
                0.0004,
                4,
            )
        curl(cheek, s, 0.012, 0.009, 0.012, 0.026)
        lip = len(head.vertices)
        head.sweep(
            [
                ((s * x, y, z), w, h)
                for x, y, z, w, h in (
                    (0.095, 0.967, 0.850, 0.016, 0.021),
                    (0.117, 0.947, 0.908, 0.024, 0.031),
                    (0.113, 0.934, 0.954, 0.025, 0.038),
                    (0.112, 0.925, 1.014, 0.026, 0.041),
                    (0.108, 0.922, 1.084, 0.026, 0.044),
                    (0.083, 0.925, 1.114, 0.031, 0.041),
                    (0.055, 0.938, 1.131, 0.036, 0.037),
                    (0.019, 0.945, 1.142, 0.022, 0.029),
                )
            ],
            lambda j, a, p: blend("33242a", "bbaa99", min(1, max(0, 1.2 + 2.5 * sin(a)))),
            12,
            straight=Z,
        )
        curl(lip, s, 0.011, 0.006, 0.008, 0.052)
    head.oval(ink, (0, 0.918, 0.987), 0.110, 0.046, 0.148, 18)
    jaw = Piece("Jaw", (0, 0.9, 0.837), head)
    jaw.oval("8a4b50", (0, 0.88, 1.018), 0.071, 0.022, 0.124)
    jaw.oval("c2b59c", (0, 0.847, 0.963), 0.115, 0.044, 0.166)
    bridge = len(head.vertices)
    head.oval(nose, (0, 1.018, 1.129), 0.099, 0.064, 0.075, 14, 1)
    curl(bridge, 0, 0.013, 0, 0.006)
    for s in (-1, 1):
        muzzle = len(head.vertices)
        for j in range(4):
            tip = V(
                (s * (0.072 + 0.012 * j), 0.974 - 0.006 * (j % 2), 1.112 - 0.027 * j)
            )
            head.line("4b3535", tip, tip + Z * 0.011, 0.006, 0.004, 5)
        curl(muzzle, s, 0.012, 0.009, 0.012, 0.026)
        nostril = len(head.vertices)
        head.oval("090813", (s * 0.041, 1.018, 1.192), 0.019, 0.013, 0.006, 12)
        curl(nostril, s, 0.015, 0.002, 0.007)
        for i in range(4):
            z = 1.088 - i * 0.044
            head.line(
                horn,
                (s * 0.082, 0.961, z),
                (s * 0.11, 0.861 if i == 0 else 0.913, z - 0.01),
                0.021 if i == 0 else 0.013,
                0.002,
                7,
                1,
            )
        jaw.line(
            pearl, (s * 0.086, 0.848, 1.077), (s * 0.103, 0.907, 1.095), 0.016, 0.002
        )
        jaw.line(
            "453738",
            (s * 0.084, 0.875, 0.866),
            (s * 0.072, 0.885, 1.094),
            0.023,
            0.012,
            7,
        )
    emit("wolf")


mulberry = "472639"
mauve = "a7667e"
cherry = "8c3144"
wine = "631f3a"
flint = "70617a"


def bat():
    body = Piece("Flitter", (0, 0, 0))
    torso = [
        (0.771, -0.119, 0.031, 0.027),
        (0.855, -0.082, 0.072, 0.074),
        (0.947, -0.052, 0.097, 0.095),
        (1.034, -0.032, 0.124, 0.131),
        (1.101, 0.002, 0.146, 0.139),
        (1.16, 0.017, 0.119, 0.081),
        (1.21, 0.032, 0.089, 0.062),
    ]
    body.sweep(
        [((0, y, z), x, d) for y, z, x, d in torso],
        lambda j, a, p: blend(coal, "ac785e", max(0, -sin(a)) * 0.68),
        18,
    )

    def face(j, a, p):
        return blend(coal, flint, (0.2 + sin(a)) * 0.67)

    body.oval(face, (0, 1.152, 0.091), 0.161, 0.151, 0.15, 20)
    body.oval(ink, (0, 1.104, 0.211), 0.073, 0.032, 0.054)
    jaw = Piece("Mandible", (0, 1.112, 0.157), body)
    jaw.oval(coal, (0, 1.079, 0.205), 0.074, 0.036, 0.069, 16)
    jaw.oval(throat, (0, 1.097, 0.221), 0.064, 0.016, 0.054, 16)
    jaw.oval("a6445e", (0, 1.101, 0.233), 0.035, 0.012, 0.03)
    jaw.oval(indigo, (0, 1.068, 0.231), 0.055, 0.025, 0.042)
    body.oval("733248", (0, 1.156, 0.246), 0.068, 0.051, 0.052, 12, 1)
    for s in [-1, 1]:
        hinge = (s * 0.104, 1.225, 0.123)
        pinna = Piece("Pinna" + ("L" if s < 0 else "R"), hinge, body)
        ear(pinna, hinge, s, 0.705, "ad5756")
        eyes(body, (s * 0.072, 1.199, 0.227), s, 0.75, "bat")
        body.oval(nose, (s * 0.028, 1.153, 0.288), 0.021, 0.014, 0.011, 9)
        body.lock(
            (s * 0.01, 1.142, 0.265),
            (s * 0.055, 0.065, -0.012),
            (0, 0, 1),
            0.023,
            mauve,
        )
        body.lock(
            (s * 0.035, 1.215, 0.235),
            (s * 0.112, 0.045, -0.073),
            (0, 1, 0.45),
            0.023,
            flint,
        )
        for i in range(5):
            body.lock(
                (s * 0.091, 1.213 - 0.026 * i, 0.191),
                (s * (0.109 - 0.009 * i), -0.038 - 0.01 * i, -0.06),
                (s, 0, 1),
                0.034,
                blend(coal, flint, i * 0.2),
            )
        body.sweep(
            [
                ((s * 0.046, 1.133, 0.26), 0.012, 0.011),
                ((s * 0.047, 1.122, 0.273), 0.014, 0.012),
                ((s * 0.047, 1.105, 0.281), 0.011, 0.01),
                ((s * 0.045, 1.084, 0.284), 0.007, 0.006),
                ((s * 0.039, 1.062, 0.279), 0.001, 0.001),
            ],
            lambda j, a, p: blend("976749", horn, min(1, j * 0.51)),
            10,
            1,
        )
        for j, (y, z, x, d) in enumerate(torso[1:5]):
            for i in range(16):
                a = pi * (i + rng.uniform(0.2, 0.8)) / 16
                normal = V((s * sin(a), 0, cos(a)))
                p = V((normal.x * x, y, z + normal.z * d))
                body.lock(
                    p - normal * 0.012,
                    normal * 0.007 + V((s * 0.015, -rng.uniform(0.069, 0.116), -0.011)),
                    normal,
                    0.022,
                    blend("a17265", flint, a * 0.49),
                )
        # Heel and curled toes below the tail web.
        body.line(
            mulberry,
            (s * 0.053, 0.944, -0.043),
            (s * 0.105, 0.844, -0.096),
            0.034,
            0.022,
        )
        body.line(
            ink, (s * 0.105, 0.844, -0.096), (s * 0.085, 0.763, -0.052), 0.021, 0.013
        )
        for i in (-1, 0, 1):
            body.line(
                "ac8360",
                (s * (0.085 + i * 0.014), 0.767, -0.057),
                (s * (0.087 + 0.018 * i), 0.742, -0.027),
                0.007,
                0.001,
                5,
                1,
            )
        wing = Piece("Wing" + ("L" if s < 0 else "R"), (s * 0.087, 1.09, 0), body)

        def mirror(x, y, z, s=s):
            return V((s * x, y, z))

        shoulder = mirror(0.08, 1.096, 0)
        elbow = mirror(0.287, 1.178, -0.062)
        wrist = mirror(0.498, 1.441, 0.161)
        wing.sweep(
            [
                (shoulder, 0.054, 0.058),
                (mirror(0.179, 1.146, -0.018), 0.049, 0.046),
                (elbow, 0.034, 0.034),
                (mirror(0.373, 1.303, 0.049), 0.038, 0.032),
                (wrist, 0.026, 0.028),
            ],
            mulberry,
            11,
        )
        wing.oval(flint, wrist, 0.039, 0.037, 0.036)
        wing.line(ink, wrist, mirror(0.49, 1.51, 0.171), 0.024, 0.011)
        wing.line(
            horn,
            mirror(0.49, 1.51, 0.171),
            mirror(0.515, 1.536, 0.194),
            0.014,
            0.001,
            7,
            1,
        )
        # The finger rays diverge about the wrist. The membrane dishes between
        # them and draws inward along the trailing edge when held under tension.
        ribs = [
            (elbow, shoulder),
            (mirror(0.206, 1.052, -0.1), mirror(0.082, 0.913, -0.056)),
            (mirror(0.323, 1.086, -0.164), mirror(0.246, 0.804, -0.281)),
            (mirror(0.522, 1.126, -0.091), mirror(0.55, 0.853, -0.357)),
            (mirror(0.757, 1.211, -0.036), mirror(0.834, 1.002, -0.344)),
            (mirror(0.836, 1.402, 0.087), mirror(1.096, 1.268, -0.219)),
        ]

        def ray(i, v, ribs=ribs, wrist=wrist):
            bend, end = ribs[i]
            return wrist * (1 - v) ** 2 + bend * 2 * v * (1 - v) + end * v * v

        for i in range(len(ribs)):
            weight = 0.021 if i in (0, 5) else 0.011
            wing.sweep(
                [
                    (ray(i, v / 8), weight * (1 - v * 0.093), weight * (1 - v * 0.093))
                    for v in range(9)
                ],
                mulberry,
                7,
            )
            if i >= 2:
                wing.line("c08878", ray(i, 0.994), ray(i, 1.051), 0.008, 0.001, 5, 1)
        for i in range(5):

            def membrane(u, v, i=i, wrist=wrist, ray=ray):
                p = ray(i, v).lerp(ray(i + 1, v), u)
                d = (wrist - p).normalized()
                fold = sin(pi * u)
                p += d * (0.093 if i else 0.027) * fold * v**3
                p.z -= 0.059 * fold * sin(pi * v)
                p.z += 0.009 * sin(5 * pi * u) * sin(pi * v)
                return p

            last = []
            for j in range(14):
                v = j / 13
                row = []
                for k in range(13 if j else 1):
                    u = k / 12
                    amber = (
                        0.22
                        + 0.49 * sin(pi * u) * sin(v * pi * 0.83)
                        + 0.13 * sin(5 * pi * u) * sin(pi * v)
                    )
                    shade = blend("341e30", "994841", amber)
                    shade = blend(shade, "401d3c", max(0, (v - 0.81) * 5))
                    row.append(
                        wing.vert(membrane(u, v), shade * rng.uniform(0.92, 1.07))
                    )
                    if k and j == 1:
                        wing.face(3, last[0], row[k - 1], row[k])
                    elif k:
                        wing.face(3, last[k - 1], row[k - 1], row[k], last[k])
                last = row
            # Lighter capillary branches crossing the thin trailing web.
            for u, v in [(0.63, 0.44), (0.41, 0.58), (0.52, 0.76)]:
                p = membrane(0.017, v)
                mid = membrane(u * 0.45, v + 0.07)
                end = membrane(u, v + 0.17)
                wing.line(cherry, p, mid, 0.0038, 0.0028, 5)
                wing.line(cherry, mid, end, 0.0028, 0.0011, 5)
                wing.line(wine, mid, membrane(0.18, v + 0.189), 0.0016, 0.0005, 4)
            wing.sweep(
                [(membrane(j / 12, 1), 0.004, 0.004) for j in range(13)], "3d1833", 5
            )
    emit("bat")


if __name__ == "__main__":
    wolf()
    bat()

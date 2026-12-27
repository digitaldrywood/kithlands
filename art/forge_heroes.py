"""Build Alden and Rook in Blender. Supersedes actors.py and ancestries.py for these two.

Run blender -b --factory-startup -t 2 --python-exit-code 1 -P art/forge_heroes.py.
Set FORGE_OUT for a scratch build. Coordinates are metres in the gameplay rig.
"""

import itertools
import os
import sys
from functools import cache
from math import cos, exp, pi, sin, sqrt, tau
from pathlib import Path
from random import Random

import bpy
import numpy as np
from mathutils import Vector as V

sys.path.insert(0, str(Path(__file__).resolve().parent))
import facial_motion as motion
import physiognomy as anatomy
import likeness

OUT = Path(
    os.environ.get(
        "FORGE_OUT", Path(__file__).resolve().parents[1] / "godot" / "assets"
    )
)
rng = Random(539)
up = V((0, 1, 0))
front = V((0, 0, 1))
parts = []
coal = "333242"
ash = "5d4150"
deep = "151a27"
hide = "673820"
russet = "9e5433"
edge = "c58141"
gold = "efbb66"
brass = "ac6a2d"
shade = "2d374a"
steel = "607992"
silver = "adc5d7"
blue = "1b5192"
azure = "427eb1"
midnight = "102344"
red = "852d22"
lava = "ff4c08"
core = "ffbe36"
skin = "ad694a"
hair = "352019"
# Keep materials separated where NPC outfit dyes are applied.
MATERIAL = {
    "steel": (0.41, 0.39),
    "cloth": (0, 0.78),
    "leather": (0.04, 0.56),
    "skin": (0.0, 0.65),
    "locks": (0.0, 0.64),
    "Kingfisher": (0.04, 0.72),
    "Stormblue": (0.07, 0.69),
    "Obsidian": (0.28, 0.46),
    "Scoria": (0.14, 0.6),
    "Molten seam": (0.1, 0.41),
    "Living coal": (0, 0.39),
}


@cache
def color(c):
    return tuple((v / 255) ** 1.54 for v in bytes.fromhex(c))


def finish(c):
    if c in (brass, edge, gold, shade, steel, silver, "f6dda4"):
        return "steel"
    if c in (hide, russet, "40201b", "321c18"):
        return "leather"
    if c == lava:
        return "Molten seam"
    if c == core:
        return "Living coal"
    if c == blue:
        return "Kingfisher"
    if c == midnight:
        return "Stormblue"
    if c == red:
        return "Scoria"
    if c == coal:
        return "Obsidian"
    if c in (skin, "b96448", "e7a478"):
        return "skin"
    return "cloth"


@cache
def texture(kind):
    # A tileable grain field. Fibres, blush and hammering are in separate maps.
    size = 192
    y, x = np.mgrid[:size, :size]
    gen = np.random.default_rng(762)
    p = x * tau / size
    q = y * tau / size
    fleck = gen.normal(size=x.shape)
    if kind == "locks":
        # Tangent grain projected around each lock, independent of world axes.
        f = p + 0.025 * np.sin(q * 2 + np.sin(p))
        gloss = (
            0.78
            + 0.064 * np.sin(f * 53 + np.sin(q * 3))
            + 0.057 * np.sin(f * 71 + q)
            + 0.065 * np.cos(f * 31)
            + 0.107 * np.cos(f * 6 + np.sin(q))
            + 0.025 * fleck
        )
    elif kind == "cloth":
        gloss = (
            0.897
            + 0.05 * fleck
            + 0.064 * np.cos(58 * p + 0.4 * np.sin(4 * q)) * np.cos(45 * q)
            + 0.04 * np.cos((p + q) * 22)
        )
    elif kind == "skin":
        gloss = (
            0.953
            + 0.023 * fleck
            + 0.018 * np.sin(4 * p + np.sin(5 * q)) * np.sin(3 * q)
        )
    elif kind == "steel":
        gloss = (
            0.872
            + 0.068 * fleck
            + 0.07 * np.cos(9 * p + np.sin(3 * q))
            + 0.039 * np.cos(15 * p + 12 * q)
            + 0.045 * gen.normal(size=(size, 1))
        )
    else:
        gloss = (
            0.89
            + 0.086 * fleck
            + 0.075 * np.cos(9 * p + 1.3 * np.sin(6 * q)) * 0.8
            + 0.051 * np.sin(13 * q + 3 * np.sin(p))
        )
    data = np.ones((size, size, 4), dtype="f")
    data[:, :, :3] = np.clip(gloss[:, :, None], 0.31, 1.0)
    img = bpy.data.images.new("Handworked " + kind, size, size, alpha=False)
    img.pixels.foreach_set(data.ravel())
    img.pack()
    return img


@cache
def material(kind):
    m = bpy.data.materials.new(kind)
    m.use_nodes = True
    m.use_backface_culling = False
    bs = m.node_tree.nodes["Principled BSDF"].inputs
    metal, rough = MATERIAL[kind]
    bs["Metallic"].default_value = metal
    bs["Roughness"].default_value = rough
    if kind in ("Molten seam", "Living coal"):
        bs["Emission Color"].default_value = (
            *color(lava if kind == "Molten seam" else core),
            1,
        )
        bs["Emission Strength"].default_value = 1.35 if kind == "Molten seam" else 2.3
    else:
        node = m.node_tree.nodes.new("ShaderNodeTexImage")
        node.image = texture(
            kind if kind in ("steel", "cloth", "skin", "locks") else "leather"
        )
        m.node_tree.links.new(node.outputs[0], bs["Base Color"])
    return m


def xyz(p):
    return V((p[0], -p[2], p[1]))


def groom(path, widths):
    centers = [path[0]]
    radii = [widths[0]]
    for i in range(1, len(path) - 1):
        before = path[i - 1] - path[i]
        after = path[i + 1] - path[i]
        turn = 1.0 + before.normalized().dot(after.normalized())
        fraction = min(0.46, 0.25 + 0.30 * turn)
        span = before.length + after.length
        mid = before.lerp(after, before.length / span) if span else before
        centers.append(path[i] + mid * fraction)
        radii.append(0.72 * widths[i] + 0.14 * (widths[i - 1] + widths[i + 1]))
    return centers + [path[-1]], radii + [widths[-1]]


class Part:
    def __init__(self, name, pivot, parent=None):
        self.name = name
        self.pivot = xyz(pivot)
        self.parent = parent
        self.vertices = []
        self.faces = []
        self.groups = []
        self.colors = []
        self.lookup = {}
        self.strands = set()
        self.scalp = None
        self.fibers = {}
        self.lids = set()
        parts.append(self)

    def face(self, c, *points):
        kind = finish(c)
        ids = []
        for p in points:
            key = tuple(p), c
            if key not in self.lookup:
                self.lookup[key] = len(self.vertices)
                self.vertices.append(xyz(p) - self.pivot)
                x, y, z = p
                # Edge wear and warm cheeks, with a cooler shadow under the chin.
                light = (
                    0.92
                    + 0.07 * sin(x * 53 + z * 45) * sin(y * 84 + x * 3)
                    + rng.uniform(-0.044, 0.05)
                )
                col = np.array(color(c)) * light
                if c == skin:
                    height = y - 1.638
                    blush = exp(
                        -(((abs(x) - 0.053) / 0.03) ** 2)
                        - ((height - 0.088) / 0.025) ** 2
                    )
                    col *= np.array(
                        [1 + 0.015 * blush, 1 - 0.012 * blush, 1 - 0.012 * blush]
                    )
                    col *= max(0.47, min(1.08, 0.47 + height * 8))
                self.colors.append((*col, 1.0))
            ids.append(self.lookup[key])
        self.faces.append(ids)
        self.groups.append(kind)

    def build(self):
        if self.name == "Cowl" and hasattr(self, "motion"):
            pivot = self.pivot
            motion.separate(
                self, Part("Expression", (pivot.x, pivot.z, -pivot.y), self)
            )
        mesh = bpy.data.meshes.new(self.name)
        mesh.from_pydata(self.vertices, [], self.faces)
        if self.name == "Cowl":
            anatomy.contact(mesh, self.colors, self.groups)
        palette = list(dict.fromkeys(self.groups))
        for kind in palette:
            mesh.materials.append(material(kind))
        attr = mesh.color_attributes.new(
            name="Tint", type="FLOAT_COLOR", domain="POINT"
        )
        # Keep baked highlights in glTF’s normalized COLOR_0 range.
        colors = np.array(self.colors, dtype="f").clip(0.0, 1.0)
        attr.data.foreach_set("color", colors.ravel())
        mesh.color_attributes.active_color = attr
        uv = mesh.uv_layers.new(name="Grain")
        for poly, group in zip(mesh.polygons, self.groups):
            poly.material_index = palette.index(group)
            poly.use_smooth = True
            # Box projection keeps grain density constant even on small trim.
            axis = max(range(3), key=lambda i: abs(poly.normal[i]))
            scale = 5.6 if group == "skin" else 3.65
            for i in poly.loop_indices:
                p = self.vertices[mesh.loops[i].vertex_index]
                if group == "locks":
                    # Unwrap the final seam to the adjacent copy of the tile.
                    u, v = self.fibers[mesh.loops[i].vertex_index]
                    other = [self.fibers[j][0] for j in poly.vertices]
                    if u < 0.25 and max(other) - min(other) > 0.5:
                        u += 1.0
                    uv.data[i].uv = (u, v)
                elif mesh.loops[i].vertex_index in self.lids:
                    # Four whole tiles preserve the repeat pattern and mark
                    # only moving skin for the founder complexion control.
                    uv.data[i].uv = (4.0 + p.x * scale, p.z * scale)
                elif group == "skin" and self.name == "Cowl":
                    uv.data[i].uv = (p.x * scale, p.z * scale)
                else:
                    uv.data[i].uv = (
                        p[(axis + 1) % 3] * scale,
                        p[(axis + 2) % 3] * scale,
                    )
        obj = bpy.data.objects.new(self.name, mesh)
        bpy.context.collection.objects.link(obj)
        self.obj = obj
        motion.bind(self)
        obj.location = self.pivot
        if self.parent:
            obj.parent = self.parent.obj
            obj.location -= self.parent.pivot

    def loft(self, c, rows, n=16, deform=None, *, open_base=False):
        # Elliptical sections evaluated from the ground up.
        prev = None
        for j, (x, y, z, w, d) in enumerate(rows):
            ring = []
            for i in range(n):
                a = tau * i / n
                # Concentrate rings along the bridge and philtrum. The back
                # of the head stays inexpensive under the hair and helmets.
                if self.name == "Cowl" and deform and n >= 50:
                    a -= 0.615 * sin(a)
                p = (x + w * sin(a), y, z + d * cos(a))
                ring.append(deform(p, a, j) if deform else p)
            col = c[max(0, j - 1)] if isinstance(c, list) else c
            if prev:
                for i in range(n):
                    self.face(col, prev[i - 1], prev[i], ring[i], ring[i - 1])
            elif not open_base:
                self.face(col, *reversed(ring))
            prev = ring
        self.face(col, *prev)

    def ball(self, c, x, y, z, w, h, d, n=10):
        self.loft(
            c,
            [
                (x, y + h * sin(t), z, w * cos(t), d * cos(t))
                for t in (-1.42, -0.82, 0, 0.82, 1.42)
            ],
            n,
        )

    def thread(self, c, points, r, n=6, *, whisker=False, braided=False):
        # A parallel-transport frame prevents twisting where a braid turns.
        pts = list(map(V, points))
        # Fine beard hair shares the longitudinal UVs and dye of longer
        # locks, while retaining a round cross section at the jaw.
        fiber = whisker or (
            c in self.strands and isinstance(r, list) and max(r) > 0.0035
        )
        lock = (
            fiber and not whisker and not braided
            and self.scalp is not None and len(pts) >= 4
        )
        if lock:
            pts, r = groom(pts, r)
        phase = 0.0
        start = len(self.faces)
        prev = None
        for j, p in enumerate(pts):
            direction = (
                pts[min(j + 1, len(pts) - 1)] - pts[max(j - 1, 0)]
            ).normalized()
            if j == 0:
                u = direction.orthogonal().normalized()
                if lock:
                    outward = pts[1] - self.scalp
                    axis = outward.cross(direction)
                    if axis.length > 0.001:
                        u = axis.normalized()
            v = direction.cross(u).normalized()
            u = v.cross(direction)
            w = r[j] if isinstance(r, list) else r
            if fiber and not whisker:
                # Flatten and twist each tuft around its own transported axis.
                curl = 0.63 * sin(pts[0].x * 43 + pts[0].z * 23) * j / (len(pts) - 1)
                if lock:
                    curl *= 0.58
                across = u * cos(curl) + v * sin(curl)
                normal = direction.cross(across)
                width = 1.28 if lock else 1.12
                ring = [
                    p
                    + w
                    * (
                        across * (width + 0.045 * sin(5 * a + curl * 3.0)) * cos(a)
                        + normal
                        * (
                            0.82 * sin(a)
                            + 0.09 * cos(2 * a)
                            + 0.054 * cos(4 * a + curl * 2.0)
                        )
                    )
                    for a in (i * tau / n for i in range(n))
                ]
            else:
                ring = [
                    p + w * (u * cos(i * tau / n) + v * sin(i * tau / n))
                    for i in range(n)
                ]
            if not prev:
                self.face(c, *reversed(ring))
            else:
                for i in range(n):
                    self.face(c, prev[i - 1], prev[i], ring[i], ring[i - 1])
            if fiber:
                if j:
                    phase += (p - pts[j - 1]).length * 4.6
                for i, point in enumerate(ring):
                    vertex = self.lookup[tuple(point), c]
                    self.fibers[vertex] = (i / n, phase)
                    if lock:
                        radial = (p - self.scalp).normalized()
                        shade = (point - p).normalized().dot(radial)
                        light = 0.69 + 0.21 * shade + 0.046 * cos(i * tau / n * 2)
                        light *= 0.72 + 0.25 * sin(pi * j / (len(pts) - 1)) ** 0.7
                    else:
                        light = (
                            0.73
                            + 0.19 * sin(pi * j / (len(pts) - 1))
                            + 0.083 * sin(8.0 * i + j * 0.47)
                        )
                    red, green, blue, _ = self.colors[vertex]
                    self.colors[vertex] = (
                        red * light,
                        green * light,
                        blue * light,
                        1.0,
                    )
            prev = ring
        self.face(c, *prev)
        if fiber:
            self.groups[start:] = ["locks"] * (len(self.faces) - start)

    def trim(self, c, x, y, z, w, d, r=0.006, n=20, drop=0):
        self.thread(
            c,
            [
                (
                    x + w * sin(tau * i / n),
                    y - drop * max(0, cos(tau * i / n)) ** 5,
                    z + d * cos(tau * i / n),
                )
                for i in range(n + 1)
            ],
            r,
            5,
        )

    def studs(self, c, x, y, z, w, d, r=0.007, n=7, arc=pi):
        for a in np.linspace(-arc * 0.5, arc * 0.5, n):
            self.ball(c, x + w * sin(a), y, z + d * cos(a), r, r, r, 6)

    def jewel(self, x, y, z, size, c):
        for radius, depth, mat in [
            (1.2, 0, brass),
            (1.02, 0.19, gold),
            (0.84, 0.31, c),
        ]:
            self.ball(
                mat,
                x,
                y,
                z + depth * size,
                radius * size,
                0.94 * radius * size,
                0.36 * size,
                9,
            )


def profile(rows, y):
    for j, (a, b) in enumerate(itertools.pairwise(rows)):
        if y <= b[0]:
            t = max(0, (y - a[0]) / (b[0] - a[0]))
            if rows is not skull:
                return [m + (n - m) * t for m, n in zip(a[1:], b[1:])]
            # Hermite interpolation preserves the jawline across profile samples.
            p, q = rows[max(0, j - 1)], rows[min(len(rows) - 1, j + 2)]
            return [
                a[i]
                + (b[i] - a[i]) * t * t * (3 - 2 * t)
                + (b[0] - a[0])
                * (
                    (b[i] - p[i]) / (b[0] - p[0]) * t * (1 - t) ** 2
                    - (q[i] - a[i]) / (q[0] - a[0]) * t * t * (1 - t)
                )
                for i in (1, 2, 3)
            ]
    return rows[-1][1:]


# Chin, jaw, lower orbit, brow and cranial vault. Features are displaced along
# the front half so the nose, cheeks and orbital sockets share surface normals.
skull = [
    (0, 0.008, 0.013, 0.074),
    (0.004, 0.025, 0.028, 0.062),
    (0.012, 0.042, 0.047, 0.042),
    (0.036, 0.063, 0.068, 0.021),
    (0.067, 0.077, 0.09, 0.005),
    (0.097, 0.089, 0.101, 0.001),
    (0.123, 0.09, 0.102, -0.002),
    (0.145, 0.09, 0.104, -0.001),
    (0.175, 0.094, 0.105, -0.002),
    (0.20, 0.088, 0.099, -0.008),
    (0.225, 0.072, 0.081, -0.01),
    (0.242, 0.041, 0.052, -0.012),
    (0.249, 0.011, 0.019, -0.014),
]


relief = anatomy.planes


def surface(x, y):
    w, d, z = profile(skull, y)
    return z + d * sqrt(max(0, 1 - (x / w) ** 2)) + relief(x, y)


def portrait(root, fire):
    y0 = 1.605 if fire else 1.638
    h = Part("Cowl", (0, 1.52 if fire else 1.633, 0), root)
    # Keep shared metal as first Cowl surface. Godot can skip vertex tint
    # on the first surface when it has a material used by no other part.
    if fire:
        h.ball(gold, 0.097, y0 + 0.063, 0.009, 0.004, 0.007, 0.004, 7)
    else:
        h.thread(
            gold,
            [
                (0.095, y0 + 0.068 + 0.006 * cos(t), 0.006 + 0.006 * sin(t))
                for t in (tau * j / 7 for j in range(7))
            ],
            0.0015,
            5,
        )
    locks = {hair, "492922", "60402c", "49291e", "613e29", "42251a", "50342b", "593529"}
    h.strands = locks
    if not fire:
        h.scalp = V((0, y0 + 0.147, -0.01))
    crown(h, y0, fire)
    h.scalp = None
    h.strands = set()
    c = coal if fire else skin

    kind = "rook" if fire else "alden"

    def face(x, y, d=0):
        return x, y0 + y, surface(x, y) + likeness.depth(kind, x, y) + d

    levels = sorted(
        set([row[0] for row in skull] + [i * 0.00345 for i in range(1, 52)])
    )
    rows = []
    for y in levels:
        w, d, z = profile(skull, y)
        rows.append((0, y0 + y, z, w, d))

    def sculpt(p, a, j):
        x, y, z = p
        return (
            x,
            y,
            z
            + (relief(x, y - y0) + likeness.depth(kind, x, y - y0))
            * min(1, max(0, 2 * cos(a))),
        )

    first = motion.mark(h)
    h.loft(c, rows, 72, sculpt)
    anatomy.complexions(h, first, y0, warm=not fire)
    likeness.undertone(h, first, y0, kind)
    anatomy.neck(h, c, y0, 1.19 if fire else 1.01, 1.08 if fire else 0.98)
    for s in [-1, 1]:
        if fire:
            h.ball(c, s * 0.093, y0 + 0.097, -0.006, 0.016, 0.034, 0.019)
            h.thread(
                c,
                [
                    (
                        s * (0.097 + 0.011 * cos(a)),
                        y0 + 0.098 + 0.029 * sin(a),
                        0.012 - 0.004 * sin(a),
                    )
                    for a in [i * pi / 14 for i in range(-6, 19)]
                ],
                0.0046,
                6,
            )
            h.ball(ash, s * 0.1, y0 + 0.101, 0.004, 0.009, 0.024, 0.012)
            h.ball(gold, s * 0.097, y0 + 0.071, 0.009, 0.005, 0.007, 0.005, 8)
        else:
            likeness.ear(h, s, y0, c)
            h.ball(gold, s * 0.095, y0 + 0.073, 0.011, 0.003, 0.0036, 0.003, 8)
        anatomy.eyes(
            h,
            face,
            s,
            "rook" if fire else "alden",
            c,
            lava if fire else hair,
            core if fire else "255561",
        )
        likeness.orbit(h, face, s, kind)
        if not fire:
            likeness.ear_folds(h, s, y0, c)
    anatomy.mouth(h, face, kind)
    if fire:
        for s in (-1, 1):
            # Incandescent fissures track each cheek and fork over the temple.
            for path in [
                [
                    (0.041, 0.11),
                    (0.048, 0.097),
                    (0.043, 0.083),
                    (0.059, 0.061),
                    (0.045, 0.034),
                ],
                [(0.044, 0.083), (0.024, 0.079), (0.019, 0.068)],
                [
                    (0.052, 0.143),
                    (0.066, 0.156),
                    (0.059, 0.18),
                    (0.042, 0.187),
                    (0.028, 0.212),
                ],
                [(0.059, 0.18), (0.073, 0.189), (0.077, 0.196)],
            ]:
                fracture = []
                for a, b in itertools.pairwise(path):
                    for t in [0, 0.3, 0.58, 0.81]:
                        u = a[0] + (b[0] - a[0]) * t + rng.uniform(-0.0024, 0.0024)
                        v = a[1] + (b[1] - a[1]) * t + rng.uniform(-0.0019, 0.0019)
                        fracture.append(face(s * u, v, 0.0015))
                h.thread(
                    lava, fracture, [rng.uniform(0.0004, 0.00165) for _ in fracture], 5
                )
                if len(fracture) > 9:
                    bx, by, _ = fracture[7]
                    h.thread(
                        lava,
                        [
                            fracture[7],
                            face(bx + 0.007, by - y0 + 0.005, 0.002),
                            face(bx + 0.013, by - y0 + 0.004, 0.002),
                        ],
                        [0.001, 0.00065, 0.00012],
                        4,
                    )
    else:
        h.strands = locks
        trim_beard(h, y0, face, rng)
        for i in range(26):
            x = rng.choice([-1, 1]) * rng.uniform(0.028, 0.069)
            y = rng.uniform(0.081, 0.106)
            h.ball("80503b", *face(x, y, 0.00029), 0.00081, 0.00078, 0.00023, 5)


def trim_beard(h, y0, face, rng):
    # Parametrize the hair bed on the same jaw rings as the skin. Moving
    # along an arc avoids gaps where a flat projection leaves the jaw.
    def bed(u, t, extra=0.0):
        r = abs(u)
        flow = 0.075 * sin(16 * u + 0.7) + 0.026 * sin(41 * u)
        angle = 1.43 * u + (0.21 + flow) * t * sin(pi * 1.25 * u)
        top = (
            0.044
            - 0.009 * exp(-(((r - 0.22) / 0.14) ** 2))
            + 0.080 * r**2.86
            + 0.0038 * exp(-(((r - 0.52) / 0.18) ** 2))
            + 0.0011 * sin(79 * u)
            + 0.0022 * cos(22 * u)
        )
        base = 0.008 + 0.042 * r**3.15
        cluster = 0.5 + 0.5 * cos(43 * u + 1.2 * sin(11 * u) + t * sin(18 * u))
        y = top * (1 - t) + base * t
        w, d, z = profile(skull, y)
        x = w * sin(angle)
        loft = (0.0042 + 0.0027 * cluster) * sin(pi * max(t, 0) * 0.86)
        depth = (0.00031 + loft + extra) * min(1.0, (1.0 - r) * 14)
        return (
            x + depth * sin(angle),
            y0 + y - (0.011 + 0.003 * cluster - 0.006 * r) * t * t,
            z
            - (0.015 - 0.009 * r) * t**4
            + (d + depth) * cos(angle)
            + (relief(x, y) + likeness.depth("alden", x, y)) * min(1.0, 2 * cos(angle)),
        )

    prev = None
    for i in range(57):
        u = i / 28 - 1.0
        row = [bed(u, j / 8) for j in range(9)]
        x, y, z = row[-1]
        wrap = 1 - abs(u) ** 3
        row.append((x * 0.74, y + 0.011 * wrap, z - 0.022 * wrap))
        if prev:
            for j in range(1, len(row)):
                h.face(hair, prev[j - 1], prev[j], row[j], row[j - 1])
                h.groups[-1] = "locks"
            for v, band in [(u - 1 / 28, prev), (u, row)]:
                for j, p in enumerate(band):
                    h.fibers[h.lookup[p, hair]] = (v * 1.5 + 1.6, j * 0.028)
        prev = row
    for i in range(93):
        u = (i - 46 + rng.uniform(-0.26, 0.26)) / 47
        top = rng.uniform(-0.03, 0.17)
        base = rng.uniform(0.935, 1.035)
        vec = []
        for j in range(5):
            t = j / 4
            a = u + 0.013 * sin(j * 0.86 + i) + 0.022 * t * sin(32 * u)
            vec.append(
                bed(
                    a,
                    top + (base - top) * t,
                    0.0012 * sin(pi * t) - 0.0017 * (1.0 - t) ** 5,
                )
            )
        h.thread(
            rng.choice([hair, "44261d", "593529", "673e2d"]),
            vec,
            [0.00013, 0.0017, 0.0024, 0.00195, 0.00014],
            4,
            whisker=True,
        )
    for i in range(94):
        u = rng.uniform(-0.94, 0.94)
        t = rng.uniform(-0.178, -0.041)
        h.thread(
            rng.choice(["57372c", "492922", "734536"]),
            [
                bed(u - 0.013 * sin(3 * u), t, 0.00094),
                bed(u * 0.996, 0, 0.0017),
                bed(u * 0.993, 0.19, 0.0012),
            ],
            [0.00012, 0.00068, 0.00013],
            4,
            whisker=True,
        )
    # Each side of the moustache curls into the cheek instead of floating
    # above the upper lip. Leave a narrow part below the philtrum.
    for side in [-1, 1]:
        for i in range(16):
            t = (i + rng.random() * 0.45) / 16
            # Fan out from the philtrum and break up the lower border.
            x = 0.0005 + 0.018 * t
            y = 0.067 + 0.001 * t + rng.uniform(-0.0016, 0.0016)
            coords = [
                (x, y, 0.0003),
                (x + 0.0003, y - 0.002, 0.0019),
                (0.002 + 0.017 * t, 0.061 + 0.005 * t, 0.0032),
                (0.014 + 0.014 * t, 0.059 + 0.007 * t, 0.0053),
                (0.022 + 0.011 * t, 0.057 + 0.004 * t, 0.0046),
                (0.027 + 0.013 * t, 0.051 + 0.008 * t, 0.0038),
                (0.030 + 0.016 * t, 0.044 + 0.009 * t, 0.0034),
                (0.033 + 0.017 * t, 0.032 + rng.uniform(-0.004, 0.004), 0.002),
            ]
            h.thread(
                rng.choice([hair, "583225", "492922", "734632", "4d291e"]),
                [face(side * x, y, d) for x, y, d in coords],
                [0.00013, 0.00072, 0.0016, 0.00172, 0.0021, 0.00191, 0.00161, 0.00015],
                5,
                whisker=True,
            )


def crown(h, y, fire):
    # Hair cap follows the scalp with a higher hairline over the forehead.
    def dome(p, a, j):
        x, v, z = p
        if fire:
            return x, v - (1 - cos(a)) * 0.068 * (1 - j / 5), z
        if j == 0:
            # Recede above the temples, then sweep behind the ear. Extend
            # the nape only as far as the shorter locks along the neck.
            height = (
                0.18 - 0.054 * (1 - cos(a))
                + 0.016 * exp(-(((abs(sin(a)) - 0.62) / 0.23) ** 2)) * max(cos(a), 0)
                + 0.0028 * sin(16 * a) + 0.0018 * cos(25 * a)
            )
            w, d, offset = profile(skull, height)
            return (w + 0.001) * sin(a), y + height, offset + (d + 0.001) * cos(a)
        return x, v - (1 - cos(a)) * 0.057 * (1 - j / 5), z

    h.loft(
        coal if fire else hair,
        [
            (0, y + u, z, w, d)
            for u, z, w, d in [
                (0.17, -0.004, 0.098, 0.112),
                (0.198, -0.01, 0.099, 0.111),
                (0.222, -0.009, 0.09, 0.099),
                (0.244, -0.016, 0.073, 0.081),
                (0.258, -0.021, 0.049, 0.052),
                (0.264, -0.023, 0.014, 0.018),
            ]
        ],
        32,
        dome,
    )
    if not fire:
        # Conceal the pale scalp at the temples between the side part and
        # crown. Follow the skull as it narrows towards the occiput.
        h.loft(
            hair,
            [
                (0, y + v, z, w + 0.0032, d + 0.0031)
                for v, w, d, z in skull
                if v >= 0.20
            ],
            44,
        )
    if fire:
        # Spires are layered over luminous veins, rather than a hat.
        for i in range(11):
            a = tau * i / 11
            u, v = sin(a), cos(a)
            lift = 0.048 + 0.081 * abs(u) + rng.uniform(-0.014, 0.023)
            points = [
                (0.074 * u, y + 0.161, 0.076 * v),
                (0.095 * u, y + 0.218, 0.096 * v - 0.013),
                (0.132 * u, y + 0.218 + lift * 0.54, 0.112 * v - 0.049),
                (0.151 * u, y + 0.217 + lift, 0.12 * v - 0.105),
            ]
            start = motion.mark(h)
            h.thread(ash if i % 2 else coal, points, [0.031, 0.042, 0.026, 0.001], 7)
            likeness.basalt(h, start, points[0][1], points[-1][1])
            # Cooling veins fracture each spire into a lighter, ridged crust.
            for flank in (-1.0, 1.0):
                seam = []
                for j, (x, t, z) in enumerate(points):
                    w = [0.026, 0.037, 0.024, 0.001][j]
                    seam.append(
                        (
                            x + w * (0.8 * u + 0.54 * flank * v),
                            t,
                            z + w * (0.8 * v - 0.54 * flank * u),
                        )
                    )
                h.thread("5c3740", seam, [0.0009, 0.005, 0.0029, 0.0001], 5)
                if i % 3 == 0:
                    h.thread(
                        lava,
                        [
                            seam[1],
                            (
                                seam[1][0] + u * 0.009,
                                seam[1][1] + 0.012,
                                seam[1][2] + v * 0.002,
                            ),
                            seam[2],
                        ],
                        [0.0004, 0.0014, 0.0003],
                        4,
                    )
            h.thread(
                lava,
                [
                    (x + u * r, k, z + v * r)
                    for (x, k, z), r in zip(points, [0.026, 0.04, 0.024, 0.002])
                ],
                [0.0024, 0.0045, 0.0022, 0.0004],
            )
            h.thread(core, points[2:], [0.016, 0.002], 5)
        for i in range(7):
            x = (i - 3) * 0.019
            h.thread(
                coal,
                [
                    (x, y + 0.202, 0.019),
                    (x * 1.3, y + 0.285, -0.049),
                    (x * 1.4, y + 0.299 + rng.uniform(0.018, 0.071), -0.119),
                ],
                [0.027, 0.029, 0.001],
            )
    else:
        for side in [-1, 1]:
            for i in range(18):
                a = side * (0.81 + 2.34 * i / 17)
                flick = sin(2.34 * i + side)
                angle = a + 0.057 * flick
                u, v = sin(a), cos(a)
                h.thread(
                    rng.choice([hair, "492922", "60402c"]),
                    [
                        (0.047 * u, y + 0.235, 0.066 * v),
                        (0.078 * u, y + 0.211, 0.095 * v),
                        (0.094 * u, y + 0.173, 0.102 * v),
                        (
                            0.099 * sin(angle + side * 0.09),
                            y + 0.137 + 0.01 * flick,
                            0.099 * cos(angle) - 0.025,
                        ),
                        (
                            0.09 * sin(angle + side * 0.17),
                            y + 0.123 + 0.024 * v + 0.009 * flick,
                            0.077 * cos(angle) - 0.041,
                        ),
                        (
                            0.080 * sin(angle + 0.32 * side),
                            y + 0.099 + 0.036 * v + 0.015 * flick,
                            0.061 * cos(angle) - 0.042,
                        ),
                    ],
                    [0.011, 0.016, 0.015, 0.012, 0.006, 0.00042],
                    6,
                )
            # A fan of shorter locks bridges the ridge of the crown and
            # the temples. Their ends turn back, exposing the ear.
            for i in range(12):
                v = i / 11
                z = 0.073 - 0.148 * v
                radius = sqrt(1 - (z / 0.125) ** 2)
                sweep = 0.009 * sin(i * 2.19 + side)
                h.thread(
                    "492922" if i % 4 else hair,
                    [
                        (side * 0.039, y + 0.239, z * 0.7),
                        (side * 0.076 * radius, y + 0.237 + sweep * 0.3, z),
                        (side * 0.097 * radius, y + 0.214 + sweep * 0.5, z),
                        (side * 0.108 * radius, y + 0.181 + sweep, z - 0.012),
                        (side * 0.111 * radius, y + 0.141 + sweep, z - 0.023),
                    ],
                    [0.002, 0.009, 0.011, 0.007, 0.0002],
                    5,
                )
        # Part the crown over the right temple, sweep one side across the
        # forehead and trail both into the nape. Each root emerges from
        # beneath the cap. Keep short locks continuous around the brow.
        for i in range(31):
            v = i / 30
            x = -0.091 + 0.177 * v
            lean = 0.009 if v < 0.78 else -0.006
            lift = 0.011 * (1 - (2 * v - 1) ** 2) + rng.uniform(-0.0025, 0.003)
            pts = []
            widths = []
            ridge = []
            for j in range(16):
                t = j / 15
                a = pi * (t - 0.019) + 0.04 * cos(12 * v + 3 * t)
                X = (
                    x
                    + lean * sin(pi * t * 1.27)
                    + 0.004 * sin(8 * t + 6 * v)
                    - (0.014 if v < 0.76 else -0.004) * (1 - t) ** 4
                )
                taper = sqrt(max(0.19, 1 - (X / 0.109) ** 2))
                line = (
                    0.179
                    + 0.0048 * sin(i * 1.71)
                    + 0.0017 * cos(i)
                    + 0.016 * exp(-(((v - 0.72) / 0.18) ** 2))
                    - 0.009 * exp(-(((v - 0.23) / 0.23) ** 2))
                )
                Y = (
                    y
                    + 0.17
                    + (line - 0.17) * exp(-8 * t)
                    + (0.085 + lift * 0.65) * sin(a) * taper
                )
                Z = (
                    (0.113 + 0.005 * sin(11 * v)) * cos(a) * taper
                    - 0.015 * t
                    - 0.016 * exp(-37 * t)
                )
                # Break up the occipital edge as the larger locks taper
                # into the back layers. A straight cut read as a ledge.
                nape = t**8
                Y -= nape * (0.038 + 0.011 * sin(i * 1.57) + 0.013 * cos(8 * v))
                Z += nape * (0.017 + 0.005 * sin(i * 1.57))
                X += nape * 0.011 * sin(7 * v)
                pts.append((X, Y, Z))
                w = (
                    0.0032
                    + 0.0088 * sin(t * pi) ** 0.56
                    + 0.0015 * exp(-(((t - 0.074) / 0.07) ** 2))
                )
                widths.append(w * (1.0 - 0.86 * nape) * (0.23 if j == 0 else 1.0))
                ridge.append((X, Y + 0.67 * w * sin(a), Z + 0.67 * w * cos(a)))
            h.thread(
                rng.choice([hair, "49291e", hair, "42251a", "492922"]), pts, widths, 6
            )
            if i % 3 == 0:
                wisp = []
                for j, (X, Y, Z) in enumerate(ridge[:12]):
                    t = j / 11
                    wisp.append(
                        (
                            X + 0.004 * cos(5 * t + i),
                            Y + 0.002 * sin(4 * t + i),
                            Z + 0.002 * cos(i + t),
                        )
                    )
                h.thread(
                    "492922" if i % 4 else "593529",
                    wisp,
                    [0.00015 + 0.0022 * sin(pi * j / 11) ** 1.3 for j in range(12)],
                    4,
                )
        # Sideburns join the swept locks to the beard just in front of
        # the ear. Follow skull rings through the hollow above the jaw.
        for side in (-1, 1):
            for i in range(10):
                t = i / 9
                tuft = []
                for j, depth in enumerate([0.004, 0.007, 0.005, 0.003, 0.001]):
                    v = 0.155 - 0.019 * j + 0.005 * sin(i)
                    a = side * (1.12 + 0.24 * t + 0.034 * sin(1.7 * j + i))
                    w, d, offset = profile(skull, v)
                    tuft.append(((w + depth) * sin(a), y + v, offset + (d + depth) * cos(a)))
                h.thread(
                    "42251a" if i % 3 else "50342b",
                    tuft,
                    [0.002, 0.0045, 0.004, 0.0026, 0.0002],
                    5,
                )
        # A side part with a high root, a bent forelock and a short
        # counter-sweep. Taper a few loose ends over the temples. Keep
        # the outer ridge inside the swept volume of the fitted headwear.
        for i in range(18):
            t = i / 17
            wave = sin(1.83 * i)
            crest = 0.007 * sin(t * pi) + 0.0025 * wave
            end = 0.146 + 0.038 * t + 0.009 * wave
            path = [
                (0.046, y + 0.194 + 0.033 * t, 0.075 - 0.06 * t),
                (0.037, y + 0.216 + 0.031 * t, 0.089 - 0.045 * t),
                (0.014, y + 0.217 + 0.042 * t + crest, 0.107 - 0.058 * t),
                (-0.011, y + 0.204 + 0.05 * t + crest, 0.121 - 0.055 * t),
                (-0.031 - 0.019 * t, y + 0.185 + 0.063 * t + crest, 0.12 - 0.058 * t),
                (-0.039 - 0.044 * t, y + 0.167 + 0.056 * t, 0.111 - 0.063 * t),
                (-0.033 - 0.069 * t + 0.01 * wave, y + end, 0.108 - 0.080 * t),
            ]
            shade = [hair, "492922", "42251a", "50342b", hair][i % 5]
            widths = [0.002, 0.009, 0.012, 0.012, 0.009, 0.005, 0.00025]
            # Split the bends with a quadratic corner cut. Interpolate
            # widths along the same path so the wave rolls over the brow.
            curve, radii = [path[0]], [widths[0]]
            for j, (left, right) in enumerate(itertools.pairwise(path)):
                for blend in (0.25, 0.75):
                    curve.append(V(left).lerp(V(right), blend))
                    radii.append(widths[j] * (1 - blend) + widths[j + 1] * blend)
            h.thread(shade, curve + [path[-1]], radii + [widths[-1]], 5)
            if i % 3 == 0:
                stray = [
                    (x - 0.005 * wave, v - 0.004 + 0.008 * t,
                     z + 0.006 - 0.002 * wave)
                    for x, v, z in path
                ]
                h.thread(
                    "593529", stray, [0.0002, 0.001, 0.0018, 0.002, 0.0016, 0.001, 0.0001],
                    4, whisker=True,
                )
        for i in range(9):
            t = i / 8
            h.thread(
                "49291e" if i % 3 else "60402c",
                [
                    (0.04, y + 0.19 + 0.034 * t, 0.074 - 0.047 * t),
                    (0.058, y + 0.206 + 0.036 * t, 0.088 - 0.049 * t),
                    (0.075, y + 0.191 + 0.039 * t, 0.081 - 0.058 * t),
                    (0.088 + 0.012 * t, y + 0.169 + 0.036 * t, 0.058 - 0.059 * t),
                    (0.093 + 0.011 * t, y + 0.142 + 0.033 * t, 0.027 - 0.054 * t),
                ],
                [0.002, 0.009, 0.01, 0.007, 0.0002],
                6,
            )
        # Short regrowth follows the receding hairline and breaks up the
        # silhouette where the cap meets the forehead and ears.
        for side in (-1, 1):
            for j in range(28):
                a = j * 0.048
                height = (
                    0.179 - 0.053 * (1 - cos(a))
                    + 0.016 * exp(-(((sin(a) - 0.62) / 0.23) ** 2)) * cos(a)
                    + 0.004 * sin(13 * a + side) + 0.002 * sin(39 * a)
                )
                lock = []
                for k, extra in enumerate([0.0008, 0.004, 0.009, 0.006]):
                    b = side * (a + 0.033 * k)
                    v = height + k * 0.012
                    w, d, offset = profile(skull, v)
                    lock.append(((w + extra) * sin(b), y + v, offset + (d + extra) * cos(b)))
                h.thread("49291e" if j % 3 else "60402c", lock, [0.0001, 0.0019, 0.003, 0.0003], 4, whisker=True)
        # The small curls above the ears turn towards the nape, grazing
        # the broad side sections and interrupting their parallel ridges.
        for s in (-1, 1):
            for i in range(11):
                t = i / 10
                a = 0.007 * sin(i * 2.1 + s)
                # Pull the back locks into the taper behind the ear.
                tuck = 0.047 * t**3
                h.thread(
                    hair if i % 4 else "492922",
                    [
                        (s * (0.04 + 0.031 * t), y + 0.217 + a, 0.062 - 0.13 * t),
                        (s * (0.077 + 0.013 * t - 0.38 * tuck), y + 0.21 + a, 0.063 - 0.14 * t),
                        (
                            s * (0.099 + 0.007 * sin(3 * t) - 0.72 * tuck),
                            y + 0.171 + a,
                            0.053 - 0.151 * t,
                        ),
                        (s * (0.105 + a - tuck), y + 0.133 - 0.024 * t, 0.033 - 0.143 * t),
                        (
                            s * (0.096 + a - tuck),
                            y + 0.116 - 0.044 * t + 0.012 * sin(i),
                            0.04 - 0.154 * t,
                        ),
                    ],
                    [0.002, 0.005, 0.005, 0.003, 0.0001],
                    5,
                )
        h.thread(
            hair,
            [
                (-0.049, y + 0.228, 0.086),
                (-0.066, y + 0.196, 0.099),
                (-0.062, y + 0.161, 0.092),
                (-0.052, y + 0.15, 0.092),
            ],
            [0.011, 0.015, 0.007, 0.001],
        )


def cape(root, fire):
    p = Part("Mantle", (0, 1.5 if fire else 1.58, -0.15 if fire else -0.127), root)

    def point(u, t, back=0):
        wave = sin(12 * u + t * 2.1) + 0.5 * sin(19 * u - t * 1.7)
        x = u * (0.177 + 0.176 * t) + 0.079 * t * t
        y = (1.514 if fire else 1.583) - t * (1.146 - 0.14 * u * u + 0.04 * wave * t)
        z = (
            -0.126
            - t * 0.433
            + u * u * (0.055 + 0.056 * t)
            + wave * (0.009 + 0.023 * t)
        )
        return x, y, z - back

    for j in range(18):
        for i in range(32):
            a, b = i / 16 - 1, j / 18
            c = red if fire else blue
            if i in [0, 31] or j == 17:
                c = brass
            elif i in [1, 30] or j == 16:
                c = coal if fire else midnight
            p.face(
                c,
                point(a, b),
                point(a + 0.0625, b),
                point(a + 0.0625, b + 1 / 18),
                point(a, b + 1 / 18),
            )
    for u in (-0.89, 0.89):
        p.thread(gold, [point(u, j / 18, 0.004) for j in range(17)], 0.004)
    # A compass rose or sunburst embroidered into the pleated surface.
    for i in range(12):
        a = tau * i / 12
        w = 0.65 if i % 3 == 0 else 0.43

        def at(k, b, w=w):
            return point(w * k * sin(b), 0.44 + 0.17 * k * cos(b), 0.011)

        p.thread(
            lava if fire and i % 3 == 0 else gold,
            [at(t, a) for t in [0.31, 0.55, 0.83, 1]],
            [0.004, 0.013, 0.006, 0.001],
            5,
        )
    p.thread(
        gold,
        [
            point(0.19 * sin(a), 0.44 + 0.042 * cos(a), 0.016)
            for a in np.linspace(0, tau, 25)
        ],
        0.008,
    )


def chest(h, f):
    cloth = red if f else blue
    plate = coal if f else steel
    rim = edge if f else silver
    h.loft(
        [deep, cloth, cloth, deep, deep, deep],
        [
            (0, 0.812, 0, 0.234, 0.158),
            (0, 0.843, 0, 0.242, 0.156),
            (0, 1, 0, 0.18, 0.131),
            (0, 1.116, 0, 0.151, 0.113),
            (0, 1.27, 0, 0.18, 0.135),
            (0, 1.44, 0, 0.239, 0.14),
            (0, 1.56, 0, 0.134, 0.102),
        ],
    )
    # Sliding, overlapping abdominal lames and a fluted breastplate.
    for i in range(4):
        y = 1.069 + i * 0.061
        w = 0.172 + 0.011 * i
        d = 0.127 + 0.009 * i
        h.loft(
            [brass, plate, shade],
            [
                (0, y, 0, w, d),
                (0, y + 0.009, 0, w + 0.005, d + 0.006),
                (0, y + 0.064, 0, w - 0.001, d),
                (0, y + 0.077, 0, w - 0.008, d - 0.007),
            ],
            22,
            lambda p, a, j: (p[0], p[1] - 0.033 * max(cos(a), 0) ** 4, p[2]),
        )
        h.trim(rim, 0, y + 0.012, 0, w + 0.005, d + 0.005, 0.0034, 26, 0.033)
    h.loft(
        [brass, plate, plate, plate, shade],
        [
            (0, 1.301, 0, 0.206, 0.157),
            (0, 1.313, 0, 0.209, 0.163),
            (0, 1.407, 0, 0.237, 0.175),
            (0, 1.474, 0, 0.249, 0.154),
            (0, 1.539, 0, 0.209, 0.125),
            (0, 1.575, 0, 0.117, 0.103),
        ],
        28,
        lambda p, a, j: (
            p[0],
            p[1] - 0.068 * max(0, cos(a)) ** 6 * (1 - j / 5),
            p[2] + 0.011 * exp(-(((a if a < pi else a - tau) / 0.15) ** 2)),
        ),
    )
    for s in [-1, 1]:
        for i in range(3):
            y = 1.388 - i * 0.035
            # Winged central device.
            h.thread(
                brass if i == 1 else gold,
                [
                    (s * 0.017, y, 0.187),
                    (s * 0.075, y + 0.016, 0.172),
                    (s * 0.139, y + 0.058, 0.139),
                    (s * (0.205 - i * 0.014), y + 0.09, 0.088),
                ],
                [0.006, 0.011, 0.008, 0.0015],
                6,
            )
        h.thread(
            rim,
            [
                (s * 0.116, 1.29, 0.138),
                (s * 0.164, 1.378, 0.131),
                (s * 0.186, 1.469, 0.109),
                (s * 0.177, 1.524, 0.091),
            ],
            [0.003, 0.006, 0.007, 0.003],
            5,
        )
        # Brass-rimmed, beveled leather hip pouches.
        x = s * 0.185
        h.loft(
            [hide, russet, hide, brass],
            [
                (x, 0.928, 0.074, 0.045, 0.04),
                (x, 0.949, 0.074, 0.057, 0.059),
                (x, 1.02, 0.074, 0.062, 0.06),
                (x, 1.058, 0.074, 0.061, 0.062),
                (x, 1.064, 0.074, 0.056, 0.059),
            ],
            9,
        )
        h.ball(gold, x, 1.008, 0.137, 0.009, 0.011, 0.007)
        for j in range(3):
            v = 0.018 * j
            h.thread(
                russet if j == 1 else edge,
                [
                    (s * (0.136 + v), 1.535, 0.089),
                    (s * (0.156 + v), 1.566, 0.069),
                    (s * (0.167 + v), 1.574, -0.051),
                    (s * (0.15 + v), 1.513, -0.11),
                ],
                0.011,
            )
        h.jewel(s * 0.16, 1.505, 0.107, 0.021, core if f else azure)
    h.jewel(0, 1.385, 0.187, 0.043, core if f else azure)
    for i in range(3):
        h.loft(
            cloth if i != 1 else (ash if f else midnight),
            [
                (0, 1.518 + i * 0.026, 0, 0.155 - i * 0.016, 0.149 - i * 0.014),
                (0, 1.542 + i * 0.026, 0, 0.165 - i * 0.017, 0.168 - i * 0.019),
                (0, 1.568 + i * 0.026, 0, 0.147 - i * 0.015, 0.137 - i * 0.013),
            ],
            24,
            lambda p, a, j, i=i: (
                p[0],
                p[1] - 0.016 * cos(a) + 0.008 * sin(a * 2 + i),
                p[2],
            ),
        )
    h.loft(
        [brass, hide, russet, hide, brass],
        [
            (0, y, 0, w, w * 0.777)
            for y, w in [
                (1.005, 0.189),
                (1.013, 0.194),
                (1.035, 0.194),
                (1.061, 0.194),
                (1.079, 0.193),
                (1.085, 0.19),
            ]
        ],
        24,
    )
    h.studs(gold, 0, 1.044, 0, 0.194, 0.151, 0.006, 15)
    h.jewel(0, 1.045, 0.154, 0.044, coal)
    h.jewel(0, 1.045, 0.178, 0.02, core if f else silver)
    # Two loose panels leave enough room for the forward knee at a run.
    for s in [-1, 1]:

        def tab(u, t, s=s):
            return (
                s * (0.012 + 0.094 * u + 0.077 * t),
                1.001 - t * ((0.572 if f else 0.348) - 0.074 * u),
                0.169 - 0.066 * u * u + 0.025 * t * t + 0.013 * sin(5 * u + 3 * t),
            )

        for i in range(6):
            for j in range(9):
                u, t = i / 6, j / 9
                h.face(
                    brass if i in [0, 5] or j == 8 else cloth,
                    tab(u, t),
                    tab(u + 1 / 6, t),
                    tab(u + 1 / 6, t + 1 / 9),
                    tab(u, t + 1 / 9),
                )
        h.thread(gold, [tab(0.48, t / 9) for t in range(1, 8)], 0.004)


def limb(h, f, s, side):
    x = (0.134 if f else 0.114) * s
    hip = 0.892 if f else 0.932
    knee = hip - (0.425 if f else 0.426)
    z = 0.014 if f else 0.02
    plate = coal if f else steel
    rim = brass if f else silver
    leg = Part("Thigh" + side, (x, hip, 0), h)
    leg.loft(
        [deep, shade, deep, deep, deep],
        [
            (x, knee - 0.044, 0.02, 0.065, 0.064),
            (x, knee + 0.043, 0.021, 0.076, 0.078),
            (x, knee + 0.105, 0.018, 0.079, 0.085),
            (x, 0.744, 0, 0.104, 0.103),
            (x, 0.864, 0, 0.108, 0.119),
            (x, hip + 0.052, 0, 0.095, 0.111),
        ],
    )
    for i in range(3):
        y = hip - 0.214 + i * 0.069
        leg.loft(
            [brass, plate, shade],
            [
                (x, y, 0, 0.114, 0.117),
                (x, y + 0.009, 0, 0.12, 0.122),
                (x, y + 0.071, 0, 0.11, 0.116),
                (x, y + 0.076, 0, 0.11, 0.114),
            ],
            16,
            lambda p, a, j: (p[0], p[1] - 0.029 * cos(a) - 0.025 * s * sin(a), p[2]),
        )
        leg.ball(gold, x + s * 0.079, y + 0.019, 0.091, 0.007, 0.007, 0.007, 6)
    b = Part("Boot" + side, (x, knee, z), leg)
    b.loft(
        [deep, hide, hide, russet, hide, plate, hide],
        [
            (x, y, q, w, d)
            for y, q, w, d in [
                (0.004, 0.066, 0.073, 0.139),
                (0.029, 0.069, 0.077, 0.149),
                (0.055, 0.071, 0.079, 0.148),
                (0.089, 0.047, 0.073, 0.115),
                (0.144, 0.011, 0.064, 0.08),
                (0.223, 0, 0.062, 0.073),
                (0.349, -0.006, 0.083, 0.089),
                (knee + 0.016, 0, 0.072, 0.081),
            ]
        ],
    )
    b.loft(
        [brass, plate, shade],
        [
            (x, 0.031, 0.157, 0.076, 0.079),
            (x, 0.039, 0.157, 0.076, 0.079),
            (x, 0.074, 0.152, 0.074, 0.077),
            (x, 0.091, 0.135, 0.058, 0.056),
        ],
    )
    for y in [0.135, 0.166, 0.337, knee - 0.071]:
        w = 0.076 if y < 0.22 else 0.091
        b.loft(
            [russet, hide],
            [
                (x, y, 0, w, w + 0.009),
                (x, y + 0.006, 0, w + 0.002, w + 0.012),
                (x, y + 0.022, 0, w, w + 0.009),
            ],
        )
        b.ball(brass, x + s * w, y + 0.011, 0.021, 0.009, 0.015, 0.023)
    b.thread(
        rim,
        [(x, 0.184, 0.076), (x, 0.264, 0.087), (x, knee - 0.065, 0.093)],
        [0.01, 0.016, 0.008],
    )
    b.ball(plate, x, knee, 0.083, 0.091, 0.085, 0.066, 12)
    b.jewel(x, knee + 0.007, 0.139, 0.031, lava if f else brass)


def arm(h, f, s, side):
    x = s * (0.297 if f else 0.26)
    y = 1.429 if f else 1.492
    dx = x * 0.19 if not f else s * 0.05346
    z = 0 if f else -0.026
    joint = y - (0.306 if f else 0.316)
    a = Part("Glove" + side, (x, y, 0), h)
    p = x + dx
    plate = coal if f else steel
    rim = edge if f else silver
    a.loft(
        [deep, ash if f else midnight, plate, deep],
        [
            (p, joint - 0.048, z, 0.059, 0.062),
            (p, joint + 0.033, z, 0.078, 0.081),
            (x + dx * 0.6, y - 0.17, 0, 0.087, 0.093),
            (x, y - 0.056, 0, 0.102, 0.104),
            (x, y + 0.057, 0, 0.086, 0.083),
        ],
    )
    # A slightly larger left pauldron interlocks with the gorget.
    w = (0.15 if f else 0.139) + (0.009 if s < 0 else 0)
    for i in range(3):
        t = y - 0.135 + 0.064 * i
        r = w - 0.027 + 0.014 * i
        u = x + 0.021 * s
        a.loft(
            [brass, plate, plate, shade],
            [
                (u, t, 0, r * 0.98, r * 1.04),
                (u, t + 0.011, 0, r, r * 1.06),
                (u, t + 0.052, 0, r, r * 1.055),
                (u, t + 0.094, 0, r * 0.83, r * 0.93),
                (u, t + 0.122, 0, r * 0.41, r * 0.51),
            ],
            18,
            lambda p, a, j: (p[0], p[1] - 0.044 * s * sin(a), p[2]),
        )
        a.studs(gold, u, t + 0.031, 0, r, r * 1.067, 0.005, 5, 1.45)
    a.jewel(x + 0.025 * s, y + 0.065, 0.134, 0.026, core if f else blue)
    if f:
        for j in range(4):
            k = (j - 1.5) * 0.049
            a.thread(
                ash,
                [
                    (x + 0.036 * s, y + 0.025, k),
                    (x + 0.087 * s, y + 0.101, k),
                    (x + 0.147 * s, y + 0.159 + 0.04 * sin(j), k - 0.03),
                ],
                [0.043, 0.033, 0.002],
            )
            a.thread(
                lava,
                [
                    (x + 0.116 * s, y + 0.081, k),
                    (x + 0.132 * s, y + 0.135, k - 0.01),
                    (x + 0.147 * s, y + 0.16 + 0.04 * sin(j), k - 0.03),
                ],
                [0.009, 0.007, 0.001],
            )
    else:
        a.trim(rim, u, y + 0.027, 0, w * 0.96, w * 1.04, 0.006)
    a.ball(plate, p, joint, z, 0.084, 0.078, 0.078)
    hand = Part("Wrist" + side, (p, joint, z), a)
    hand.loft(
        [hide, plate, plate, hide],
        [
            (p + s * 0.017, joint - 0.294, z + 0.117, 0.046, 0.046),
            (p + s * 0.02, joint - 0.235, z + 0.095, 0.064, 0.068),
            (p + s * 0.015, joint - 0.135, z + 0.058, 0.079, 0.078),
            (p, joint - 0.066, z + 0.024, 0.079, 0.083),
            (p, joint + 0.034, z - 0.01, 0.065, 0.062),
        ],
    )
    for k in [0.069, 0.212, 0.252]:
        r = 0.09 - 0.117 * k
        hand.loft(
            [gold if k != 0.212 else edge, hide, brass],
            [
                (p + s * k * 0.071, joint - k + v, z + k * 0.409, r + q, r + q + 0.005)
                for v, q in [
                    (-0.016, 0.001),
                    (-0.011, 0.005),
                    (0.011, 0.005),
                    (0.016, 0.001),
                ]
            ],
        )
    hand.thread(
        rim,
        [
            (p + s * 0.078, joint - 0.071, z + 0.041),
            (p + s * 0.092, joint - 0.135, z + 0.064),
            (p + s * 0.074, joint - 0.24, z + 0.113),
        ],
        [0.009, 0.012, 0.005],
    )
    hand.ball(
        core if f else gold,
        p + s * 0.094,
        joint - 0.155,
        z + 0.074,
        0.013,
        0.028,
        0.021,
    )
    motion.fingers(
        hand, s, 1, coal if f else hide, ash if f else "40201b", lava if f else russet
    )
    if f:
        for j in range(3):
            d = j * 0.038 - 0.034
            hand.thread(
                lava,
                [
                    (p + s * 0.081, joint - 0.075, z + d + 0.026),
                    (p + s * 0.092, joint - 0.131, z + d + 0.055),
                    (p + s * 0.083, joint - 0.152, z + d + 0.052),
                    (p + s * 0.084, joint - 0.213, z + d + 0.089),
                ],
                [0.004, 0.003, 0.004, 0.002],
            )


def build(name):
    f = name == "rook"
    h = Part("Traveler", (0, 0, 0))
    portrait(h, f)
    cape(h, f)
    chest(h, f)
    if f:
        for s in [-1, 1]:
            for j in range(3):
                h.thread(
                    lava,
                    [
                        (s * (0.041 + j * 0.018), 1.36, 0.185),
                        (s * (0.061 + j * 0.016), 1.401, 0.18),
                        (s * (0.107 + j * 0.014), 1.463, 0.153),
                        (s * (0.109 + j * 0.018), 1.498, 0.123),
                    ],
                    [0.001, 0.004, 0.002, 0.001],
                )
            for i in range(6):
                a = s * (0.69 + 0.32 * i)
                h.thread(
                    brass,
                    [
                        (0.146 * sin(a), 1.542, 0.142 * cos(a)),
                        (0.182 * sin(a), 1.617, 0.149 * cos(a)),
                        (0.201 * sin(a), 1.73 - 0.106 * cos(a), 0.178 * cos(a)),
                    ],
                    [0.041, 0.027, 0.001],
                    6,
                )
                h.thread(
                    lava,
                    [
                        (0.177 * sin(a), 1.542, 0.172 * cos(a)),
                        (0.206 * sin(a), 1.617, 0.173 * cos(a)),
                        (0.201 * sin(a), 1.73 - 0.106 * cos(a), 0.178 * cos(a)),
                    ],
                    [0.005, 0.004, 0.001],
                    5,
                )

        # Incandescent seams in the shell echo the face.
        for s in [-1, 1]:
            for path in [
                [
                    (0.018, 1.525, 0.146),
                    (0.061, 1.489, 0.154),
                    (0.054, 1.457, 0.17),
                    (0.078, 1.412, 0.171),
                    (0.053, 1.379, 0.18),
                ],
                [
                    (0.076, 1.413, 0.171),
                    (0.121, 1.398, 0.156),
                    (0.145, 1.341, 0.126),
                    (0.129, 1.295, 0.127),
                ],
                [
                    (0, 1.328, 0.18),
                    (0.018, 1.272, 0.172),
                    (0.054, 1.236, 0.151),
                    (0.039, 1.178, 0.151),
                    (0.063, 1.131, 0.136),
                    (0.042, 1.083, 0.141),
                ],
            ]:
                h.thread(lava, [(s * x, y, z) for x, y, z in path], 0.0035)
    for s, side in [(-1, "L"), (1, "R")]:
        arm(h, f, s, side)
        limb(h, f, s, side)
    for part in parts:
        part.build()
    print(name, sum(len(p.vertices) for p in parts), "verts")
    bpy.ops.export_scene.gltf(
        filepath=str(OUT / (name + ".glb")),
        export_format="GLB",
        export_animations=False,
        export_yup=True,
        export_vertex_color="ACTIVE",
        export_try_sparse_sk=True,
    )
    bpy.ops.object.select_all(action="SELECT")
    bpy.ops.object.delete()
    parts.clear()


if __name__ == "__main__":
    bpy.ops.wm.read_factory_settings(use_empty=True)
    build("hero")
    build("rook")

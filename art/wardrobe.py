"""Interchangeable layers fitted to the expedition's shoulder and hip pivots.

Build from the repository root using Blender in background mode. Set FORGE_OUT
to an absolute scratch folder for a fitting run before updating game assets.
"""

import sys
from math import cos, pi, sin, tau
from pathlib import Path

import bpy
import numpy as np
from mathutils.bvhtree import BVHTree

sys.path.insert(0, str(Path(__file__).resolve().parent))
import itertools
import wardrobe_trims as trims
import regional_cuts

from forge_heroes import (
    MATERIAL,
    OUT,
    Part,
    brass,
    hide,
    material,
    parts,
    russet,
    shade,
    silver,
    steel,
)

linen = "d8c9a7"
teal = "285855"
umber = "40201b"
seam = "a68051"
flax = "997a50"
wool = "393632"
hem = "426761"
lining = "231e1b"
mail = "8899a4"


def rings():
    """Bake a repeating four-in-one knit with rows threaded over one another."""
    size = 128
    y, x = np.mgrid[:size, :size] / size
    shade_map = np.full(x.shape, 0.092)
    height = np.zeros_like(x)
    for row in range(-1, 6):
        v = (y * 4 - row) / 1.03
        slant = 1 if row % 2 else -1
        u = ((x * 4 + (row % 2) * 0.5 + 0.5) % 1 - 0.5) / 0.391
        u += v * 0.30 * slant
        dist = (np.sqrt(u**2 + v**2) - 0.87) / 0.24
        rise = np.sqrt(np.maximum(0, 1 - dist**2)) * 0.48
        strand = 0.57 + rise + 0.25 * u * slant
        over = (abs(dist) < 1.0) & (strand > height)
        height = np.where(over, strand, height)
        shade_map = np.where(over, 0.22 + rise + 0.18 * np.cos((v + u) * pi), shade_map)
    pixels = np.ones((size, size, 4), dtype="f")
    pixels[:, :, :3] = shade_map[:, :, None]
    img = bpy.data.images.new("Riveted weave", size, size, alpha=False)
    img.pixels.foreach_set(pixels.ravel())
    img.pack()
    MATERIAL["ringmail"] = (0.48, 0.61)
    m = material("ringmail")
    m.node_tree.nodes.get("Image Texture").image = img
    # Preserve illumination across seams with a periodic tangent-space normal.
    slopes = [np.roll(height, 1, axis=i) - np.roll(height, -1, axis=i) for i in [1, 0]]
    normal = np.stack([*slopes, np.ones_like(height) * 1.4], axis=-1)
    pixels[:, :, :3] = 0.5 + 0.5 * normal / np.linalg.norm(
        normal, axis=-1, keepdims=True
    )
    img = bpy.data.images.new("Link relief", size, size, alpha=False)
    img.colorspace_settings.name = "Non-Color"
    img.pixels.foreach_set(pixels.ravel())
    img.pack()
    node = m.node_tree.nodes.new("ShaderNodeTexImage")
    node.image = img
    normal_map = m.node_tree.nodes.new("ShaderNodeNormalMap")
    links = m.node_tree.links
    links.new(node.outputs[0], normal_map.inputs["Color"])
    links.new(
        normal_map.outputs[0], m.node_tree.nodes["Principled BSDF"].inputs["Normal"]
    )


# Separate removable fittings within the same draw surfaces. UV2.x carries
# one integer bit per face; field_costume drops just the replaced triangles.
CHEST, BELT, LEGS, FAULD = 1, 2, 4, 16


class Garment(Part):
    def __init__(self, name):
        super().__init__(name, (0, 0, 0))
        self.cut = 0
        self.fittings = []
        self.chain = {}
        self.repeats = 0

    def face(self, c, *points):
        # Keep the colour masks independent of occlusion and the equipment bits.
        dye = 0
        if self.name == "ClothCoat":
            if c in (teal, hem, "244845"):
                dye = 1
            elif c == linen:
                dye = 2
        self.fittings.append((self.cut, dye))
        super().face(c, *points)
        if c == mail:
            self.groups[-1] = "ringmail"
        elif self.name == "Winterhide" and c in regional_cuts.DYES["Winterhide"][2:]:
            self.groups[-1] = "leather"

    def knit(self, rows, repeats, n=40, drape=None, *, open_base=False):
        self.loft(mail, rows, n, drape, open_base=open_base)
        self.repeats = repeats
        for j, (x, y, z, w, d) in enumerate(rows):
            for i in range(n):
                a = tau * i / n
                p = (x + w * sin(a), y, z + d * cos(a))
                if drape:
                    p = drape(p, a, j)
                self.chain[self.lookup[p, mail]] = (i / n, y)

    def occlusion(self):
        """Bake short-range contact under overlapping seams and plate rims.

        The deterministic cosine-weighted hemisphere travels with each vertex.
        Limit rays to this garment, so no shadow remains after swapping a slot.
        """
        mesh = self.obj.data
        mesh.update()
        tree = BVHTree.FromPolygons(self.vertices, self.faces)
        colors = mesh.color_attributes.active_color.data
        radius = 0.057
        taps = 18
        for vertex in mesh.vertices:
            n = vertex.normal
            if n.length_squared < 0.5:
                continue
            u = n.orthogonal().normalized()
            v = n.cross(u)
            origin = vertex.co + n * 0.0013
            amount = 0.0
            for i in range(taps):
                turn = 2.39996323 * i
                r = (i + 0.5) / taps
                ray = n * (1 - r) ** 0.5 + (u * cos(turn) + v * sin(turn)) * r**0.5
                distance = tree.ray_cast(origin, ray, radius)[3]
                if distance is not None:
                    amount += (1 - distance / radius) ** 1.5
            visibility = 1 - 0.57 * amount / taps
            rgb = colors[vertex.index].color[:3]
            colors[vertex.index].color = (*[c * visibility for c in rgb], 1.0)

    def build(self):
        super().build()
        self.occlusion()
        if any(cut for cut, _ in self.fittings):
            mesh = self.obj.data
            tag = mesh.uv_layers.new(name="Fittings")
            for poly, (cut, dye) in zip(mesh.polygons, self.fittings, strict=True):
                for loop in poly.loop_indices:
                    tag.data[loop].uv = (cut, 1.0 - dye)
            mesh.uv_layers.active_index = 0
        if not self.chain:
            return
        mesh = self.obj.data
        uv = mesh.uv_layers.active
        for poly, group in zip(mesh.polygons, self.groups):
            if group != "ringmail":
                continue
            wrap = any(self.chain[i][0] > 0.75 for i in poly.vertices)
            for loop in poly.loop_indices:
                u, v = self.chain[mesh.loops[loop].vertex_index]
                if wrap and u < 0.25:
                    u += 1
                uv.data[loop].uv = (u * self.repeats, v * 16)


def patch(o, c, rows):
    """Stitch neighbouring stations along a curved panel."""
    for a, b in itertools.pairwise(rows):
        for i in range(len(a) - 1):
            o.face(c, a[i], a[i + 1], b[i + 1], b[i])


def band(o, path, col, trim, piping=0.003):
    """Flat strap with bound edges instead of a round cord."""
    rows = []
    for x, y, z, w in path:
        rows.append([(x - w, y, z - 0.004), (x, y, z + 0.003), (x + w, y, z - 0.004)])
    patch(o, col, rows)
    for i in [0, 2]:
        o.thread(trim, [row[i] for row in rows], piping, 5)


def rim(o, col, y, w, d, size=0.005, drop=0):
    o.trim(col, 0, y, 0, w, d, size, 32, drop)


def fasten(o, x, y, z, size=0.009):
    o.ball(brass, x, y, z, size, size, size * 0.55, 6)


def robe(o):
    o.cut = 8  # Lining replaced by regional cuts. Keep it under equipped aprons.
    # Pleats narrow above the waist and ease towards the hem. Shadow the
    # recessed valleys with vertex tints so the folds read at field distance.
    skirt = [
        (0.187, 0.335, 0.225),
        (0.211, 0.336, 0.225),
        (0.223, 0.335, 0.225),
        (0.261, 0.331, 0.222),
        (0.273, 0.326, 0.218),
        (0.335, 0.317, 0.216),
        (0.401, 0.307, 0.214),
        (0.471, 0.295, 0.209),
        (0.523, 0.289, 0.205),
        (0.598, 0.277, 0.198),
        (0.685, 0.264, 0.189),
        (0.771, 0.248, 0.181),
        (0.866, 0.229, 0.171),
        (0.984, 0.191, 0.149),
    ]

    def folds(p, a, j):
        x, y, z = p
        t = 1 - j / (len(skirt) - 1)
        phase = 16 * a - 0.63 * t + 0.39 * sin(3 * a)
        fold = (0.028 + 0.063 * t) * cos(phase) + 0.013 * cos(2 * phase + 0.53)
        return x * (1 + fold), y + 0.016 * t * t * cos(7 * a + 0.76), z * (1 + fold)

    o.loft(
        [teal, seam, hem, flax] + [linen] * (len(skirt) - 5),
        [(0, y, 0, w, d) for y, w, d in skirt],
        80,
        folds,
    )
    for s in [-1, 1]:
        # Two properly draped linen panels are edged with narrow gold piping.
        rows = []
        for j, (y, w, d) in enumerate(skirt[3:], 3):
            rows.append(
                [
                    folds(((w + 0.007) * sin(a), y, (d + 0.009) * cos(a)), a, j)
                    for a in [s * (0.089 + 0.060 * i) for i in range(6)]
                ]
            )
        o.cut = LEGS
        patch(o, teal, rows)
        for k in [0, 5]:
            o.thread(seam, [r[k] for r in rows], 0.0035)
        o.cut = CHEST
        band(
            o,
            [
                (s * 0.054, 1.048, 0.155, 0.046),
                (s * 0.085, 1.19, 0.153, 0.050),
                (s * 0.116, 1.344, 0.16, 0.054),
                (s * 0.137, 1.444, 0.126, 0.055),
                (s * 0.139, 1.502, 0.099, 0.052),
                (s * 0.117, 1.543, 0.014, 0.049),
                (s * 0.131, 1.512, -0.083, 0.047),
                (s * 0.125, 1.427, -0.143, 0.042),
                (s * 0.072, 1.29, -0.17, 0.038),
            ],
            teal,
            seam,
        )
    o.cut = 0
    # Cowl nestles around the neck with a gathered fold below the clasp.
    for j in range(3):
        rim(
            o,
            [hem, teal, hem][j],
            1.477 + 0.026 * j,
            0.204 - 0.021 * j,
            0.156 - 0.009 * j,
            0.025,
            0.071 - 0.009 * j,
        )
    o.cut = CHEST
    o.jewel(0, 1.389, 0.182, 0.025, "4c9981")


def jerkin(o):
    # Laced center opening and vegetable-tanned shoulder yoke.
    o.loft(
        [umber, russet, hide],
        [
            (0, 1.362, 0, 0.248, 0.18),
            (0, 1.375, 0, 0.249, 0.18),
            (0, 1.48, 0, 0.244, 0.154),
            (0, 1.55, 0, 0.136, 0.105),
        ],
        32,
    )
    for s in [-1, 1]:
        for j in range(5):
            y = 1.103 + j * 0.048
            z = 0.143 + j * 0.0082
            o.thread(
                seam, [(s * 0.032, y, z), (-s * 0.032, y + 0.046, z + 0.008)], 0.0038, 5
            )
            fasten(o, s * 0.032, y, z, 0.007)
    o.cut = CHEST
    for side in (-1, 1):
        for tier in range(3):
            y = 1.105 + tier * 0.079
            rows = []
            for rise, thickness in [(0, 0.007), (0.009, 0.019), (0.02, 0.017), (0.103, 0.004)]:
                row = []
                for k in range(13):
                    t = k / 12
                    a = side * (0.39 + 2.38 * t)
                    h = y + rise + 0.047 * abs(2 * t - 1)
                    if tier == 2 and rise > 0.1:
                        h = 1.361
                    w = 0.175 + 0.23 * (h - 1.11) + thickness
                    d = 0.138 + 0.154 * (h - 1.11) + thickness
                    row.append((w * sin(a), h, d * cos(a)))
                rows.append(row[::side])
            for j, color in enumerate((umber, russet, hide)):
                patch(o, color, rows[j:j + 2])
            o.thread(umber, rows[0], 0.004, 5)
            for end in (0, -1):
                o.thread(umber, [row[end] for row in rows], 0.004, 5)
                x, h, z = rows[2][end]
                fasten(o, x * 1.12, h + 0.004, z * 0.985, 0.008)

    band(
        o,
        [
            (-0.175, 1.511, 0.094, 0.038),
            (-0.153, 1.452, 0.147, 0.038),
            (-0.106, 1.381, 0.178, 0.037),
            (-0.042, 1.306, 0.19, 0.037),
            (0.012, 1.24, 0.187, 0.037),
            (0.081, 1.152, 0.149, 0.035),
            (0.144, 1.077, 0.089, 0.034),
        ],
        umber,
        russet,
        0.004,
    )

    def clasp(u, v, lift=0):
        return (-0.076 + 0.76 * u + 0.65 * v, 1.346 + 0.65 * u - 0.76 * v,
                0.199 + 0.16 * v + 0.13 * u + lift)

    corners = [(-0.025, -0.035), (0.025, -0.035), (0.036, -0.024),
               (0.036, 0.024), (0.025, 0.035), (-0.025, 0.035),
               (-0.036, 0.024), (-0.036, -0.024), (-0.025, -0.035)]
    o.thread(brass, [clasp(u, v) for u, v in corners], 0.0075, 8)
    o.thread(brass, [clasp(u, 0) for u in (-0.036, 0.036)], 0.005)
    o.thread(silver, [clasp(0, v, h) for v, h in [(0, 0.004), (0.026, 0.011), (0.04, 0.005)]], 0.004)
    o.thread(hide, [clasp(u, 0.055, h) for u, h in [(-0.033, -0.013), (0, -0.009), (0.033, -0.013)]], 0.008)
    for v, lift in [(0.082, -0.017), (0.112, -0.022)]:
        fasten(o, *clasp(0, v, lift), 0.006)
    for a in range(-12, 13):
        angle = a * 0.11
        if -0.61 < angle < -0.22:
            continue
        o.thread(seam, [(0.251 * sin(t), 1.388, 0.181 * cos(t))
                        for t in (angle - 0.033, angle + 0.033)], 0.0026, 4)
    for s in (-1, 1):
        fasten(o, s * 0.184, 1.416, 0.114, 0.01)
    o.cut = BELT
    # Box gussets and a folded flap, riveted to the actual belt.
    o.loft(
        [umber, hide, russet],
        [
            (0.175, 0.833, 0.119, 0.063, 0.039),
            (0.175, 0.847, 0.119, 0.076, 0.044),
            (0.175, 0.96, 0.115, 0.074, 0.044),
            (0.175, 0.994, 0.103, 0.064, 0.034),
        ],
        10,
    )
    band(
        o,
        [
            (0.175, 0.993, 0.14, 0.067),
            (0.175, 0.974, 0.163, 0.074),
            (0.175, 0.925, 0.168, 0.063),
            (0.175, 0.911, 0.168, 0.031),
        ],
        russet,
        umber,
        0.004,
    )
    fasten(o, 0.175, 0.93, 0.176, 0.012)
    o.cut = 0
    for j in range(3):
        rim(
            o,
            ["293b34", "435546", "2b3c30"][j],
            1.50 + j * 0.025,
            0.176 - 0.016 * j,
            0.132 - 0.003 * j,
            0.021,
            0.041,
        )


def mail_weight(p, a, j):
    # Between the two shoulder straps rows of links hang lowest at the
    # breastbone. Leave the UVs in the flat pattern so links follow the cloth.
    x, y, z = p
    tension = max(0, 1 - abs(y - 1.295) / 0.195)
    drape = 0.048 * tension * cos(2 * a) ** 2 * cos(a) ** 4
    skirt = max(0, 1 - abs(y - 0.735) / 0.177)
    depth = 0.008 * skirt * cos(14 * a + 2 * y)
    # The belt bunches up rings just over its upper edge.
    depth += 0.011 * max(0, 1 - abs(y - 1.096) / 0.037) * (1 + 0.4 * sin(9 * a))
    depth += tension * 0.004 * sin(11 * a + y * 12)
    return (x + depth * sin(a), y - drape, z + depth * cos(a))


def neckline(kind):
    # Lower the front edge and turn the binding inward. Keep the loft's
    # closing face below the lip so it cannot bridge the hollow at the throat.
    drop = {"Cloth": 0.030, "Leather": 0.024, "Mail": 0.013, "Plate": 0.017}[kind]

    def fit(p, a, j):
        x, y, z = p
        blend = min(1, max(0, (y - 1.538) / 0.032))
        if kind == "Cloth":
            x, y, z = fitted_bodice(p, a, j)
        front = max(0, cos(a))
        fold = 0.004 * sin(4 * a + 0.5) if kind == "Cloth" else 0
        return x, y + blend * (fold - drop * front ** 3), z

    return fit


def hauberk(o):
    o.knit(
        [
            (0, 0.626, 0, 0.254, 0.219),
            (0, 0.675, 0, 0.253, 0.211),
            (0, 0.771, 0, 0.249, 0.194),
            (0, 0.885, 0, 0.232, 0.17),
            (0, 1.017, 0, 0.193, 0.151),
            (0, 1.067, 0, 0.194, 0.151),
            (0, 1.095, 0, 0.193, 0.15),
            (0, 1.12, 0, 0.185, 0.145),
            (0, 1.214, 0, 0.207, 0.161),
            (0, 1.289, 0, 0.226, 0.171),
            (0, 1.35, 0, 0.239, 0.181),
            (0, 1.44, 0, 0.247, 0.16),
            (0, 1.53, 0, 0.139, 0.126),
        ],
        13,
        64,
        mail_weight,
        open_base=True,
    )
    rim(o, umber, 0.63, 0.254, 0.219, 0.011)
    o.loft(
        [wool, umber, hide, russet, umber],
        [
            (0, 1.495, 0, 0.167, 0.142),
            (0, 1.53, 0, 0.146, 0.123),
            (0, 1.565, 0, 0.114, 0.103),
            (0, 1.575, 0, 0.113, 0.102),
            (0, 1.579, 0, 0.103, 0.095),
            (0, 1.55, 0, 0.080, 0.071),
        ],
        32,
        neckline("Mail"),
    )
    # Quilted neck roll sits above the flexible linked coat.
    for j in range(3):
        rim(
            o,
            [shade, umber, hide][j],
            1.491 + 0.025 * j,
            0.209 - 0.031 * j,
            0.164 - 0.012 * j,
            0.023,
            0.054,
        )
    o.cut = CHEST
    for s in [-1, 1]:
        band(
            o,
            [
                (s * 0.149, 1.508, 0.1, 0.022),
                (s * 0.154, 1.444, 0.149, 0.022),
                (s * 0.133, 1.362, 0.169, 0.022),
                (s * 0.119, 1.317, 0.17, 0.016),
            ],
            hide,
            umber,
        )
        fasten(o, s * 0.123, 1.338, 0.175)
    o.cut = LEGS
    # A short woven tabard hangs in front of the split skirt.
    band(
        o,
        [
            (0, 0.551, 0.247, 0.061),
            (0, 0.603, 0.247, 0.085),
            (0, 0.684, 0.236, 0.089),
            (0, 0.771, 0.21, 0.082),
            (0, 0.885, 0.184, 0.073),
            (0, 1.01, 0.165, 0.066),
        ],
        "22394f",
        seam,
        0.004,
    )
    for s in [-1, 1]:
        o.thread(
            seam,
            [(s * 0.056, 0.692, 0.237), (0, 0.63, 0.252)],
            0.004,
        )


def cuirass(o):
    # A keeled breastplate over a two-piece fauld. Edges slope away
    # from the armpits with turned rims on the exposed steel.
    def keel(p, a, j):
        x, y, z = p
        return x, y - 0.022 * (cos(a) ** 4) * (j < 2), z + 0.022 * max(0, cos(a)) ** 12

    o.loft(
        [shade, steel, steel, steel, steel, steel, silver],
        [
            (0, 1.072, 0, 0.191, 0.145),
            (0, 1.102, 0, 0.194, 0.151),
            (0, 1.213, 0, 0.223, 0.175),
            (0, 1.313, 0, 0.249, 0.203),
            (0, 1.377, 0, 0.25, 0.207),
            (0, 1.433, 0, 0.239, 0.185),
            (0, 1.496, 0, 0.206, 0.141),
            (0, 1.514, 0, 0.17, 0.125),
        ],
        32,
        keel,
    )
    o.cut = FAULD
    for j in range(3):
        y = 0.724 + j * 0.091
        w = 0.286 - j * 0.018
        d = 0.207 - j * 0.012
        o.loft(
            [shade, brass, steel, steel],
            [
                (0, y, 0, w, d),
                (0, y + 0.009, 0, w + 0.003, d + 0.002),
                (0, y + 0.018, 0, w, d),
                (0, y + 0.095, 0, w - 0.035, d - 0.023),
                (0, y + 0.112, 0, w - 0.047, d - 0.031),
            ],
            28,
            lambda p, a, k: (p[0], p[1] - 0.039 * abs(sin(a)), p[2]),
        )
        for s in [-1, 1]:
            fasten(o, s * w * 0.61, y + 0.01, d * 0.79)
    o.cut = CHEST
    for s in [-1, 1]:
        for j in [0, 1]:
            path = [
                (s * (x + j * 0.026), y, z - j * 0.012)
                for x, y, z in [
                    (0.009, 1.117, 0.18),
                    (0.056, 1.223, 0.203),
                    (0.102, 1.338, 0.205),
                    (0.155, 1.421, 0.152),
                    (0.182, 1.462, 0.112),
                ]
            ]
            o.thread(silver, path, [0.002, 0.006, 0.008, 0.006, 0.002])
        fasten(o, s * 0.168, 1.42, 0.15)
    o.cut = 0
    o.loft(
        [shade, steel, steel, silver],
        [
            (0, 1.455, 0, 0.233, 0.166),
            (0, 1.48, 0, 0.228, 0.158),
            (0, 1.528, 0, 0.155, 0.13),
            (0, 1.579, 0, 0.128, 0.119),
            (0, 1.588, 0, 0.13, 0.12),
        ],
        32,
    )
    rim(o, brass, 1.582, 0.129, 0.12, 0.005)


def fitted_bodice(p, a, j):
    # The cloth compresses above the belt. Keep the shoulder seam and the
    # neckline fixed where the separate bindings and neck pivot are attached.
    x, y, z = p
    lift = min(1, max(0, (y - 0.995) / 0.085)) * min(1, max(0, (1.49 - y) / 0.30))
    pleat = 12 * a + 0.49 * sin(5 * a + y * 10.0) + 1.24 * (y - 1.2)
    roll = sin((y - 1.02) * 51 + 2.25 * cos(a + 0.48))
    depth = 0.0071 * cos(pleat) + 0.0023 * cos(2 * pleat + 0.31) + 0.0041 * roll
    offset = (depth - 0.0031) * lift
    return x + offset * sin(a), y + 0.004 * lift * sin(pleat * 0.5), z + offset * cos(a)


def arming_sleeve(p, a, j):
    # Soft diagonal bunching under the elbow and shoulder guards.
    x, y, z = p
    pressure = min(1, max(0, -y * 7)) * min(1, max(0, (y + 0.348) * 16))
    phase = 3 * a + 1.9 * sin(a) + 1.1 * cos(4 * a)
    rib = pressure * (0.003 * cos(7 * a + y * 4) + 0.0048 * sin(phase + y * 70))
    return x + rib * sin(a), y + 0.006 * pressure * cos(phase), z + rib * cos(a)


def tunic(kind):
    o = Garment(kind + "Coat")
    base = {"Plate": shade, "Cloth": linen, "Mail": wool, "Leather": hide}[kind]
    if kind not in ("Cloth", "Mail"):
        o.loft(
            [umber, russet if kind == "Leather" else shade, base, base],
            [
                (0, 0.739, 0, 0.258, 0.198),
                (0, 0.761, 0, 0.259, 0.198),
                (0, 0.789, 0, 0.25, 0.192),
                (0, 0.89, 0, 0.23, 0.17),
                (0, 1.035, 0, 0.192, 0.151),
            ],
            40,
            lambda p, a, j: (p[0], p[1] + 0.036 * cos(a) * (1 - j / 4), p[2]),
        )
    if kind != "Mail":
        torso = [
            (0, 0.975, 0, 0.192, 0.151),
            (0, 1.11, 0, 0.175, 0.138),
            (0, 1.227, 0, 0.201, 0.156),
            (0, 1.34, 0, 0.234, 0.174),
            (0, 1.47, 0, 0.243, 0.14),
            (0, 1.538, 0, 0.124, 0.112),
            (0, 1.582, 0, 0.096, 0.096),
        ]
        if kind == "Cloth":
            fitted = []
            for start, end in itertools.pairwise(torso):
                for t in (0, 0.25, 0.5, 0.75):
                    fitted.append(tuple(u + (v - u) * t for u, v in zip(start, end)))
            torso = fitted + [torso[-1]]
        edge = {"Cloth": [teal, seam, hem], "Leather": [russet, hide, umber],
                "Plate": [steel, silver, shade]}[kind]
        colors = [base] * (len(torso) - 1) + edge
        torso.extend([
            (0, 1.594, 0, 0.098, 0.098),
            (0, 1.597, 0, 0.089, 0.089),
            (0, 1.552, 0, 0.072, 0.069),
        ])
        o.loft(colors, torso, 64 if kind == "Cloth" else 40, neckline(kind))
    {"Cloth": robe, "Leather": jerkin, "Mail": hauberk, "Plate": cuirass}[kind](o)
    o.cut = CHEST
    if kind == "Cloth":
        trims.stole(o)
    elif kind == "Leather":
        trims.stand(o)
    elif kind == "Mail":
        trims.links(o)
    elif kind == "Plate":
        trims.bevor(o)
    o.cut = BELT
    if kind == "Leather":
        trims.cinch(o)
        trims.cases(o)
    cloth = kind == "Cloth"
    o.loft(
        [hem if cloth else umber, teal if cloth else hide, hem if cloth else umber],
        [(0, y, 0, 0.21, 0.17) for y in [0.976, 0.987, 1.053, 1.065]],
        32,
    )
    for s in [-1, 1]:
        o.thread(brass, [(s * 0.042, 0.992, 0.172), (s * 0.042, 1.051, 0.172)], 0.005)
        o.thread(
            brass,
            [(-0.042, 1.021 + 0.029 * s, 0.172), (0.042, 1.021 + 0.029 * s, 0.172)],
            0.005,
        )
    o.thread(brass, [(-0.041, 1.021, 0.172), (0.008, 1.021, 0.181)], 0.004)


def sleeve(kind, side, s):
    o = Garment(kind + side)
    if kind == "Cloth":

        def flounce(p, a, j):
            x, y, z = p
            f = cos(11 * a - 0.166 * j)
            return (
                x + 0.009 * f * sin(a),
                y - 0.012 * sin(a * s) * (1 - j / 8),
                z + 0.009 * f * cos(a),
            )

        o.loft(
            [teal, seam, hem, linen, linen, linen, linen, teal],
            [
                (s * x, y, 0, w, d)
                for x, y, w, d in [
                    (0.055, -0.307, 0.122, 0.132),
                    (0.055, -0.29, 0.127, 0.135),
                    (0.054, -0.281, 0.124, 0.134),
                    (0.054, -0.254, 0.119, 0.123),
                    (0.047, -0.175, 0.102, 0.103),
                    (0.039, -0.106, 0.103, 0.107),
                    (0.025, -0.021, 0.124, 0.125),
                    (0.01, 0.052, 0.108, 0.109),
                    (0.002, 0.098, 0.031, 0.032),
                ]
            ],
            44,
            flounce,
        )
        return
    if kind == "Mail":
        o.knit(
            [
                (s * 0.058, -0.342, 0, 0.084, 0.084),
                (s * 0.055, -0.31, 0, 0.089, 0.086),
                (s * 0.043, -0.178, 0, 0.093, 0.096),
                (s * 0.021, -0.063, 0, 0.116, 0.119),
                (s * 0.021, 0.009, 0, 0.103, 0.107),
                (s * 0.028, 0.074, 0, 0.046, 0.057),
            ],
            7,
            32,
        )
        o.trim(umber, s * 0.058, -0.341, 0, 0.087, 0.086, 0.008)
    else:
        o.loft(
            wool if kind == "Leather" else shade,
            [
                (s * 0.055, -0.347, 0, 0.077, 0.074),
                (s * 0.053, -0.318, 0, 0.079, 0.077),
                (s * 0.049, -0.288, 0, 0.081, 0.08),
                (s * 0.047, -0.251, 0, 0.084, 0.084),
                (s * 0.044, -0.218, 0, 0.086, 0.088),
                (s * 0.039, -0.188, 0, 0.09, 0.093),
                (s * 0.033, -0.156, 0, 0.095, 0.097),
                (s * 0.029, -0.124, 0, 0.099, 0.101),
                (s * 0.021, -0.081, 0, 0.104, 0.107),
                (0, 0.015, 0, 0.115, 0.119),
                (0, 0.079, 0, 0.062, 0.077),
            ],
            24,
            arming_sleeve,
        )
    if kind == "Plate":
        # Sliding lames share the shoulder arc. The lower edge rises toward
        # the inside of the elbow so it can close during casting.
        for j in [2, 1, 0]:
            x = s * (0.031 + 0.012 * j)
            y = 0.047 - j * 0.074
            w = 0.168 - j * 0.014
            o.loft(
                [shade, brass, steel, steel, steel],
                [
                    (x, y - 0.111, 0, w, w),
                    (x, y - 0.105, 0, w + 0.003, w + 0.003),
                    (x, y - 0.098, 0, w, w),
                    (x, y - 0.039, 0, w * 0.97, w * 0.95),
                    (x, y + 0.012, 0, w * 0.79, w * 0.81),
                    (x - s * 0.012, y + 0.063, 0, 0.055, 0.06),
                ],
                24,
                lambda p, a, k: (p[0], p[1] - 0.043 * s * sin(a) * (1 - k / 6), p[2]),
            )
            fasten(o, x + s * w * 0.52, y - 0.086, w * 0.86)
        return
    leather = kind == "Leather"
    for j in reversed(range(2 if s > 0 and leather else 1)):
        x = s * 0.031
        y = 0.031 - j * 0.077
        w = 0.133 - 0.006 * j
        o.loft(
            [umber, russet, hide, hide] if leather else [umber, hide, steel, shade],
            [
                (x, y - 0.118, 0, w, w + 0.006),
                (x, y - 0.105, 0, w + 0.003, w + 0.008),
                (x, y - 0.086, 0, w, w + 0.007),
                (x, y + 0.013, 0, w * 0.83, w * 0.84),
                (0, y + 0.075, 0, 0.035, 0.044),
            ],
            24,
            lambda p, a, k: (p[0], p[1] - 0.023 * s * sin(a) * (1 - k / 5), p[2]),
        )
        for i in [-1, 0, 1]:
            a = i * 0.53
            fasten(
                o, x + w * sin(a), y - 0.088 - 0.021 * s * sin(a), (w + 0.009) * cos(a)
            )
        if leather:
            for i in range(-10, 10):
                a = i * 0.116
                o.thread(
                    seam,
                    [
                        (
                            x + (w + 0.003) * sin(t),
                            y - 0.102 - 0.018 * s * sin(t),
                            (w + 0.01) * cos(t),
                        )
                        for t in (a, a + 0.07)
                    ],
                    0.0019,
                    4,
                )


def breeches(plate=False):
    o = Garment("PlateThigh" if plate else "TravelThigh")
    o.loft(
        [umber, wool, wool, wool, wool, wool],
        [
            (0, y, z, w, d)
            for y, z, w, d in [
                (-0.47, 0.017, 0.067, 0.066),
                (-0.394, 0.02, 0.081, 0.083),
                (-0.359, 0.017, 0.084, 0.089),
                (-0.286, 0.013, 0.091, 0.092),
                (-0.189, 0.01, 0.103, 0.101),
                (-0.072, 0, 0.089, 0.089),
                (0.024, 0, 0.062, 0.066),
            ]
        ],
        20,
    )
    o.trim(hide, 0, -0.316, 0.015, 0.092, 0.097, 0.008)
    if plate:
        # Paired steel tassets ride with the hip instead of a solid skirt.
        for j in range(2):
            y = -0.349 + j * 0.096
            rows = []
            for dy, width, depth in [
                (0, 0.093, 0.112),
                (0.014, 0.095, 0.116),
                (0.068, 0.103, 0.125),
                (0.114, 0.108, 0.13),
            ]:
                rows.append(
                    [
                        (
                            width * sin(t),
                            y + dy + 0.034 * (1 - cos(t)),
                            0.012 + depth * cos(t),
                        )
                        for t in [1.39 * i / 7 for i in range(-7, 8)]
                    ]
                )
            patch(o, steel, rows)
            o.thread(brass, rows[0], 0.006)
            for s in [-1, 1]:
                fasten(o, 0.059 * s, y + 0.026, 0.108)


bpy.ops.wm.read_factory_settings(use_empty=True)
rings()
breeches()
breeches(True)
for kind in ("Cloth", "Leather", "Mail", "Plate"):
    tunic(kind)
    sleeve(kind, "Left", -1)
    sleeve(kind, "Right", 1)
regional_cuts.make(Garment)
for part in parts:
    part.build()
bpy.ops.export_scene.gltf(
    filepath=str(OUT / "wardrobe.glb"),
    export_format="GLB",
    export_animations=False,
    export_yup=True,
    export_vertex_color="ACTIVE",
)

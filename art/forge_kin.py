"""Build the seven additional playable ancestries, with the field rig in metres.

Invoke Blender with -b -t 2 --factory-startup --python-exit-code 1 -P art/forge_kin.py
Optional FORGE_OUT selects a scratch output directory. KIN_ONLY accepts comma-separated
hero IDs. Run this after the original lineage.py when rebuilding the full art set.
"""

import os
import sys
from dataclasses import dataclass
from itertools import pairwise
from math import cos, exp, pi, sin, sqrt, tau
from pathlib import Path
from random import Random

import bpy
from mathutils import Vector as V

sys.path.insert(0, str(Path(__file__).resolve().parent))
import facial_motion as motion
import forge_heroes as kit
import physiognomy as anatomy
import likeness
import kin_detail
from forge_heroes import (
    brass,
    deep,
    edge,
    front,
    gold,
    hide,
    russet,
    shade,
    silver,
    steel,
    up,
)

rng = Random(6723)
right = V((1, 0, 0))
ivory = "edd8b3"
bone = "cbac87"
smoke = "342438"
bark = "5e3624"
grain = "a66336"
leaflight = "92b94a"
rust = "6f2e1f"
ink = "161321"


@dataclass(frozen=True)
class Kin:
    name: str
    skin: str
    hair: str
    strand: str
    iris: str
    main: str
    trim: str
    dark: str
    gem: str
    width: float
    depth: float
    hand: float
    head: float
    dx: float
    dy: float
    dz: float

    @property
    def heavy(self):
        return self.name in ("sol", "brin")

    @property
    def elf(self):
        return self.name in ("mira", "vara")

    @property
    def shoulder(self):
        return {"fenn": 0.242, "oren": 0.322}.get(self.name, 0.226)

    @property
    def tall(self):
        return self.name in ("oren", "fenn")

    @property
    def fabrics(self):
        return {
            "fenn": ("Deep current", "Lagoon", "Fan coral"),
            "oren": ("Shadow leaf", "May leaf", "Yellow bud"),
        }.get(self.name, [self.name + str(i) for i in range(3)])


# Skin, hair, highlights and iris, then the three livery dyes and stone.
# The last three numbers scale the facial relief in local axes.
kin = [
    Kin(
        "mira",
        "ca8660",
        "b97739",
        "ecc376",
        "12725d",
        "f4e0ba",
        "268565",
        "114a3e",
        "89faac",
        0.196,
        0.139,
        0.85,
        1.576,
        0.91,
        1.05,
        0.96,
    ),
    Kin(
        "vara",
        "867cb3",
        "8096b3",
        "becfe3",
        "72daff",
        "453379",
        "7087b3",
        "231d42",
        "96ebfc",
        0.191,
        0.137,
        0.86,
        1.574,
        0.94,
        1.04,
        0.94,
    ),
    Kin(
        "brin",
        "b46542",
        "8a321e",
        "ce612a",
        "427380",
        "9e3623",
        "da6638",
        "3d2830",
        "f5a943",
        0.225,
        0.162,
        1.03,
        1.561,
        1.11,
        1.13,
        1.12,
    ),
    Kin(
        "sol",
        "675571",
        "211c30",
        "44364e",
        "eb9f35",
        "37304b",
        "ae7332",
        "17162e",
        "ffb539",
        0.225,
        0.163,
        1.06,
        1.542,
        1.14,
        1.10,
        1.18,
    ),
    Kin(
        "kest",
        "586238",
        "25302a",
        "9da74f",
        "f0a534",
        "435832",
        "9fb960",
        "19322b",
        "ffbf56",
        0.202,
        0.142,
        0.9,
        1.561,
        1.13,
        1.04,
        1.06,
    ),
    Kin(
        "fenn",
        "3da5ac",
        "14546a",
        "45dfcf",
        "ffc557",
        "175f89",
        "2bacc6",
        "d35650",
        "96f8db",
        0.196,
        0.141,
        0.84,
        1.561,
        0.95,
        1.04,
        0.99,
    ),
    Kin(
        "oren",
        "885034",
        "523120",
        "ae6b3c",
        "cdff62",
        "396434",
        "78a740",
        "e9aa37",
        "c5fd66",
        0.267,
        0.174,
        1.20,
        1.53,
        1.45,
        1.32,
        1.41,
    ),
]


class Part(kit.Part):
    def __init__(self, k, name, pivot, parent=None):
        self.k = k
        self.groups_by_color = dict(
            zip((k.main, k.trim, k.dark), k.fabrics, strict=True)
        )
        self.groups_by_color[k.skin] = "skin"
        self.groups_by_color[k.gem] = k.name + " gem"
        super().__init__(name, pivot, parent)

    def face(self, c, *verts):
        start = len(self.vertices)
        super().face(c, *verts)
        if c in self.groups_by_color:
            self.groups[-1] = self.groups_by_color[c]
        if c == self.k.skin and self.name == "Cowl":
            for i in range(start, len(self.vertices)):
                x, _, y = self.vertices[i] + self.pivot
                y = (y - self.k.head) / self.k.dy
                cheek = exp(
                    -(((abs(x) - 0.053) / 0.021) ** 2) - ((y - 0.086) / 0.023) ** 2
                )
                light = max(0.6, min(1.07, 0.63 + y * 9))
                r, g, b, a = self.colors[i]
                self.colors[i] = (
                    r * light * (1 + 0.047 * cheek),
                    g * light * (1 - 0.079 * cheek),
                    b * light,
                    a,
                )

    def build(self):
        # Older Godot compatibility imports can omit vertex tint from a
        # material used exclusively on surface zero. Alternate shared bases.
        first = "steel" if self.name == "Cowl" else "cloth"
        if first in self.groups:
            # A gold brow may leave the cowl with the expression mesh.
            # Move a fixed face so the slot order survives separation.
            moving = set().union(*getattr(self, "motion", {}).values())
            pos = next(
                (
                    i
                    for i, kind in enumerate(self.groups)
                    if kind == first and self.faces[i][0] not in moving
                ),
                0,
            )
            for items in (self.faces, self.groups):
                items[0], items[pos] = items[pos], items[0]
        super().build()

    def plait(self, col, path, widths, shadows):
        """Shade the return under the next lock in linear vertex color."""
        start = len(self.vertices)
        sides = 6
        self.thread(col, path, widths, sides, braided=True)
        # A ring of each strand has its own points, including the two caps.
        assert len(self.vertices) - start == sides * len(shadows)
        for i, occlusion in enumerate(shadows):
            for idx in range(start + i * sides, start + (i + 1) * sides):
                r, g, b, alpha = self.colors[idx]
                self.colors[idx] = (r * occlusion, g * occlusion, b * occlusion, alpha)

    def sweep(self, col, path, radii, n=6, detail=3):
        """Smooth overlapping locks, roots and leather piping with tapered tips."""
        points = list(map(V, path))
        pts = []
        radii_out = []
        for j, (a, b) in enumerate(pairwise(points)):
            left = (b - points[max(0, j - 1)]) * 0.5
            right_v = (points[min(len(points) - 1, j + 2)] - a) * 0.5
            for k in range(detail):
                t = k / detail
                pts.append(
                    a * (1 - 3 * t * t + 2 * t**3)
                    + b * (3 * t * t - 2 * t**3)
                    + left * t * (1 - t) ** 2
                    - right_v * t * t * (1 - t)
                )
                radii_out.append(radii[j] * (1 - t) + radii[j + 1] * t)
        self.thread(col, pts + [points[-1]], radii_out + [radii[-1]], n)

    def feather(self, a, b, width, color, vein, normal, camber):
        """Asymmetric pennaceous vane with a curved rachis and parted barbs."""
        along = (b - a).normalized()
        lateral = along.cross(normal).normalized()
        if lateral.length < 0.5:
            lateral = along.orthogonal().normalized()
        outward = lateral.cross(along)
        phase = b.x * 113 + b.y * 73 + b.z * 36
        lean = 0.15 * sin(phase)
        long = (b - a).length > 0.20
        segments = 15 if long else 10
        spine, radii = [], []
        last = []
        previous = None
        for i in range(segments + 1):
            t = i / segments
            # Smoothstep camber keeps the crown gently bent at the tip.
            rise = sin(pi * t) * camber * (1.14 - 0.28 * t)
            p = a.lerp(b, t) + outward * rise
            p += lateral * (width * 0.36 * sin(pi * t) * sin(phase + 2.7 * t))
            r = (
                width
                * (0.021 + sin(pi * t) ** 0.62)
                * (0.82 + 0.14 * sin(phase + 3 * t))
            )
            row = [p]
            tones = [1.0]
            for s in (-1, 1):
                cut = (i == segments - 3 or i == segments - 6) and s * (
                    sin(phase + i)
                ) > 0
                spread = r * (1.0 + s * lean) * (0.55 if cut else 1.0)
                lift = outward * (s * 0.18 * sin(phase + 2 * t) - 0.27) * spread
                offset = lateral * (s * spread) + along * (spread * 0.67) + lift
                edge = p + offset
                tone = (0.62 + 0.56 * t) * (0.88 + 0.15 * sin(phase + i * 2.3 + s))
                if long:
                    # Split barbs stop short of the shaft.
                    inner = p + offset * 0.48 + outward * r * 0.064
                    if s < 0:
                        row.insert(0, inner)
                        tones.insert(0, tone)
                    else:
                        row.append(inner)
                        tones.append(tone)
                if s < 0:
                    row.insert(0, edge)
                    tones.insert(0, tone * 1.27)
                else:
                    row.append(edge)
                    tones.append(tone * 1.19)
            if previous:
                for j in range(len(row) - 1):
                    start = len(self.vertices)
                    self.face(color, previous[j], previous[j + 1], row[j + 1], row[j])
                    for n, value in zip(
                        self.faces[-1], [last[j], last[j + 1], tones[j + 1], tones[j]]
                    ):
                        if n < start:
                            continue
                        red, green, blue, alpha = self.colors[n]
                        glint = 0.014 * t * t if j != len(row) // 2 else 0.003 * t
                        self.colors[n] = (
                            red * value + glint * 0.4,
                            green * value + glint,
                            blue * value + glint * 0.77,
                            alpha,
                        )
            previous, last = row, tones
            spine.append(p + outward * 0.00024)
            radii.append(width * (0.049 * (1.0 - t) ** 0.72 + 0.003))
        if vein:
            self.thread(vein, spine, radii, 4)

    def petal(self, a, b, w, c, vein=None, normal=front, curve=0.015):
        """A folded leaf, feather or fluted plate, changing width along the midrib."""
        a, b = V(a), V(b)
        d = (b - a).normalized()
        across = d.cross(normal).normalized()
        if across.length < 0.5:
            across = d.orthogonal().normalized()
        out = across.cross(d)
        if (
            self.name == "Cowl"
            and self.k.name == "kest"
            and w >= 0.014
            and (b - a).length > 0.08
        ):
            self.feather(a, b, w, c, vein, normal, curve)
            return
        organic = self.name == "Cowl" and self.k.name in ("kest", "oren")
        phase = b.x * 98 + b.y * 124
        prev = None
        axis = []
        for t, r in [
            (0, 0.1),
            (0.23, 0.7),
            (0.49, 1),
            (0.75, 0.67),
            (0.94, 0.24),
            (1, 0.014),
        ]:
            p = a.lerp(b, t) + out * (sin(pi * t) * curve)
            if organic:
                p += across * (w * 0.29 * r * sin(phase + 4 * t))
                r *= 1 + 0.14 * sin(phase + 11 * t)
            axis.append(p + out * w * r * 0.22)
            row = (p - across * (w * r), axis[-1], p + across * (w * r))
            if prev:
                for i in range(2):
                    first = motion.mark(self)
                    self.face(c, prev[i], prev[i + 1], row[i + 1], row[i])
                    if organic:
                        for j in range(first, motion.mark(self)):
                            r0, g0, b0, a0 = self.colors[j]
                            value = 0.55 + 0.46 * t + 0.09 * sin(phase) + 0.062 * i
                            self.colors[j] = (r0 * value, g0 * value, b0 * value, a0)
            prev = row
        if vein:
            self.thread(
                vein, axis, [0.001, w * 0.059, w * 0.053, w * 0.039, 0.001, 0.0001], 4
            )

    def vine(self, a, b, scale=1, leaves=7):
        a, b = V(a), V(b)
        self.thread(bark, [a, b], [0.012 * scale, 0.003 * scale])
        for j in range(leaves):
            p = a.lerp(b, (j + 1) / (leaves + 1))
            v = V(((-1) ** j * 0.064, 0.045, 0.02 * sin(j))) * scale
            self.petal(
                p,
                p + v,
                0.023 * scale,
                rng.choice([leaflight, "406526", "73952e"]),
                gold if j % 3 == 0 else None,
            )


def setup_materials(k):
    for name in k.fabrics:
        kit.MATERIAL[name] = (0.08, 0.64)
    gem = k.name + " gem"
    kit.MATERIAL[gem] = (0.24, 0.28)
    bs = kit.material(gem).node_tree.nodes["Principled BSDF"].inputs
    bs["Emission Color"].default_value = (*kit.color(k.gem), 1.0)
    bs["Emission Strength"].default_value = (
        0.54 if k.name in ("oren", "fenn", "vara") else 0.19
    )


def pinna(h, s, y0, k):
    """Leaf-shaped pinna with rolled helix, deep bowl and forked antihelix."""

    def pt(x, y, z):
        if k.name == "sol":
            x, y, z = x * 1.10, y * 0.86 + 6, z - 8
        elif k.name == "vara":
            high = max(x - 101, 0)
            y += 0.28 * high
            x -= 0.13 * high
            z -= 0.23 * high
        return V((x * s * 0.001, y0 + y * 0.001, z * 0.001))

    shade = "a26457" if k.name == "mira" else "786589"
    outline = [
        pt(*xyz)
        for xyz in [
            (75, 86, 4),
            (88, 70, 7),
            (99, 69, 10),
            (110, 76, 10),
            (125, 93, 4),
            (146, 124, -15),
            (172, 171, -45),
            (146, 153, -23),
            (117, 144, -2),
            (96, 137, 10),
            (85, 128, 13),
            (76, 109, 12),
        ]
    ]
    bowl = pt(102, 101, 12)
    previous = None
    for scale, depth, color in [
        (0.02, -16, k.skin),
        (0.74, -13, k.skin),
        (1.0, 0, k.skin),
        (0.84, 5, k.skin),
        (0.61, 3, k.skin),
        (0.48, 0, shade),
        (0.045, -3, shade),
    ]:
        ring = [bowl.lerp(v, scale) + V((0, 0, depth * 0.001)) for v in outline]
        if previous:
            for i in range(len(ring)):
                quad = (previous[i - 1], previous[i], ring[i], ring[i - 1])
                h.face(color, *(quad if s > 0 else reversed(quad)))
        else:
            h.face(color, *(reversed(ring) if s > 0 else ring))
        previous = ring
    h.face(color, *(ring if s > 0 else reversed(ring)))
    h.sweep(
        k.skin,
        [
            pt(96, 84, 13),
            pt(109, 96, 15),
            pt(115, 114, 13),
            pt(141, 140, -14),
            pt(168, 165, -40),
        ],
        [0.003, 0.0038, 0.0032, 0.002, 0.00055],
    )
    h.sweep(
        k.skin,
        [pt(114, 109, 12), pt(108, 119, 15), pt(97, 125, 15)],
        [0.003, 0.002, 0.001],
    )
    h.ball(k.skin, *pt(93, 98, 13), 0.006, 0.009, 0.005, 8)
    h.ball(gold, *pt(102, 78, 15), 0.0046, 0.005, 0.004, 8)
    if k.name == "sol":
        return
    h.thread(gold, [pt(102, 78, 15), pt(102, 61, 17)], 0.0014)
    h.ball(k.gem, *pt(102, 58, 17), 0.0045, 0.009, 0.004, 8)


def sculpt(root):
    k = root.k
    h = Part(k, "Cowl", (0, 1.52 if k.tall else 1.555, 0), root)
    y0 = k.head
    big = k.heavy or k.name == "oren"
    beast = k.name in ("oren", "kest")
    underbite = 0.014 if k.name == "sol" else 0
    nose = 0.74 if k.elf else 0.55 if beast else 1.18 if big else 0.9

    def width(v):
        jaw = {"mira": -0.17, "vara": -0.06, "sol": 0.27}.get(
            k.name, 0.21 if big else -0.095
        )
        return k.dx * (1 + jaw * exp(-(((v - 0.042) / 0.042) ** 2)))

    def shape(u, v, z):
        return (
            u * width(v),
            y0 + v * k.dy,
            z * k.dz + underbite * exp(-(((v - 0.029) / 0.03) ** 2)),
        )

    def depth(u, v):
        return kit.relief(u, v) * nose + likeness.depth(k.name, u, v)

    def point(u, v, d=0):
        w, l, z = kit.profile(kit.skull, v)
        return shape(u, v, z + l * sqrt(max(0, 1 - (u / w) ** 2)) + depth(u, v) + d)

    def form(p, a, j):
        x, y, z = p
        return shape(x, y, z + depth(x, y) * min(1, max(0, 2 * cos(a))))

    rows = []
    # Deduplicate with the authored profile at millimetre precision.
    # Tiny floating-point gaps would collapse to coplanar rings on export.
    levels = {r[0] for r in kit.skull} | {mm / 1000 for mm in range(4, 180, 4)}
    for y in sorted(levels):
        w, d, z = kit.profile(kit.skull, y)
        rows.append((0, y, z, w, d))
    first = motion.mark(h)
    h.loft(k.skin, rows, 52 if beast else 64, form)
    anatomy.complexions(h, first, y0, k.dx, k.dy, k.name in ("mira", "brin"))
    if not beast:
        likeness.undertone(h, first, y0, k.name, k.dx, k.dy)
    neck = {"sol": 1.16, "brin": 1.09, "kest": 1.07, "oren": 1.11}.get(k.name, 1.0)
    anatomy.neck(h, k.skin, y0, k.dx * neck, k.dz * neck)
    for s in [-1, 1]:
        if beast:
            continue
        brow = {"vara": "54436d", "mira": "714126", "fenn": "165363"}.get(
            k.name, k.hair
        )
        anatomy.eyes(h, point, s, k.name, k.skin, brow, k.iris)
        if k.name == "fenn":
            likeness.orbit(h, point, s, k.name)
        if k.elf:
            pinna(h, s, y0, k)
        elif k.name != "sol":
            h.ball(k.skin, 0.092 * s * k.dx, y0 + 0.106, 0, 0.02, 0.038, 0.019, 10)
            h.ball(gold, 0.098 * s * k.dx, y0 + 0.074, 0.012, 0.008, 0.008, 0.007, 8)
    if not beast:
        anatomy.mouth(h, point, k.name)
    if k.name in ("mira", "vara", "brin", "sol"):
        kin_detail.features(h, point)
    if k.name == "kest":
        beak(h, point)
    elif k.name == "oren":
        grove(h, point)
    else:
        h.strands = {k.hair, k.strand, rust}
        if k.name != "fenn":
            h.scalp = V((0, y0 + 0.147 * k.dy, -0.01))
        haircap(h)
        if k.elf:
            elf(h, point)
        elif k.name == "brin":
            braids(h, point)
        elif k.name == "sol":
            ogre(h, point)
        else:
            merfolk(h, point)
        if k.elf or k.name == "brin":
            state = kit.rng.getstate()
            cowlick(h)
            kit.rng.setstate(state)


def cowlick(h):
    k = h.k
    y = k.head
    brin = k.name == "brin"
    offset = 0.012 if k.name == "vara" else -0.012
    for j in range(9):
        t = j / 8
        x = (t - 0.5) * (0.098 if brin else 0.039)
        ripple = 0.003 * sin(j * 2.42)
        peak = k.dy * (0.265 if brin else 0.255) + ripple - 0.012 * (t * 2 - 1) ** 2
        h.sweep(
            k.strand if j in (2, 6) else k.hair,
            [
                (x + offset, y + peak - 0.040, 0.032),
                (x + offset, y + peak, 0.012),
                (x * 1.18 + 0.012, y + peak + 0.002, -0.033),
                (x * 1.24 + 0.021, y + peak - (0.014 if brin else 0.030), -0.083),
                (x * 1.48 + 0.017, y + peak - 0.065, -0.110),
                (x * 1.6 + 0.003, y + peak - 0.090, -0.119),
            ],
            [0.001, 0.009, 0.011, 0.010, 0.008, 0.0004],
            5,
            2,
        )


def haircap(h):
    k = h.k
    y = k.head

    def hairline(p, a, j):
        x, v, z = p
        if k.elf and j >= 3:
            v -= 0.009
        # Raise the nape under the bound hair on Vara.
        fall = {"vara": 0.063, "sol": 0.058}.get(k.name, 0.077)
        # Sol's heavier skull extends farther into the horn sockets.
        cover = {"sol": 1.081, "brin": 1.045}.get(k.name, 1.0)
        return (
            x * k.dx * cover,
            y + (v - (1 - cos(a)) * fall * (1 - j / 4)) * k.dy,
            z * k.dz * cover,
        )

    first = motion.mark(h)
    h.loft(
        k.hair,
        [
            (0, 0.171, -0.004, 0.097, 0.111),
            (0, 0.204, -0.008, 0.096, 0.105),
            (0, 0.236, -0.016, 0.078, 0.089),
            (0, 0.253, -0.016, 0.05, 0.058),
            (0, 0.262, -0.015, 0.016, 0.021),
        ],
        28,
        hairline,
    )

    if h.scalp is not None:
        for i in range(first, motion.mark(h)):
            r, g, b, a = h.colors[i]
            h.colors[i] = r * 0.49, g * 0.48, b * 0.52, a

    if k.name == "brin":
        # The undercut slopes down past the ear. Keep a second shallow
        # layer conforming to the crown across the widest head presets.
        h.loft(
            k.hair,
            [
                (0, y + v * k.dy, z * k.dz, (w + 0.0022) * k.dx, (d + 0.0022) * k.dz)
                for v, w, d, z in kit.skull
                if v >= 0.175
            ],
            36,
        )


def winter_sweep(h, side):
    """Lift the side hair behind the ears and into the moon clasp."""
    k = h.k
    y = k.head
    shadow = "586d93"
    h.strands.add(shadow)
    for j in range(13):
        # Retain the original number of draws from the body palette stream.
        color = rng.choice([k.hair, k.hair, k.strand])
        t = j / 12
        # Start below the part. Fan the roots along the curved crown before
        # turning back, so the front locks never double over the circlet.
        wave = 0.004 * sin(j * 2.8 + side)
        ridge = 0.260 - 0.021 * (2 * t - 0.89) ** 2
        h.sweep(
            shadow if j in (6, 9, 11) else color,
            [
                (0.006, y + ridge - 0.018, -0.052 + 0.105 * t),
                (0.005 + side * 0.029, y + ridge + wave, -0.068 + 0.136 * t),
                (side * 0.068, y + ridge - 0.025 + wave, -0.076 + 0.145 * t),
                (side * 0.093, y + 0.161 + 0.025 * t + wave, -0.072 + 0.118 * t),
                (side * 0.096, y + 0.118 + 0.055 * t, -0.088 + 0.045 * t),
                (side * 0.065, y + 0.151 + 0.049 * t + wave, -0.126),
                (side * 0.009, y + 0.197 + wave, -0.153),
            ],
            [0.002, 0.013, 0.017, 0.016, 0.014, 0.013, 0.004],
            5,
            3,
        )
    # The short lower layer crosses the fan and tucks behind the ear.
    for j in range(6):
        t = j / 5
        lift = 0.009 * sin(2.6 * j)
        h.sweep(
            k.hair if j in (1, 2, 4) else shadow,
            [
                (side * 0.066, y + 0.194, 0.054 - 0.028 * t),
                (side * 0.092, y + 0.146 + lift, 0.047 - 0.037 * t),
                (side * 0.099, y + 0.108 + 0.038 * t, -0.009 - 0.035 * t),
                (side * 0.096, y + 0.086 + 0.036 * t + lift, -0.052 - 0.024 * t),
                (side * 0.072, y + 0.085 + 0.05 * t, -0.097),
                (side * 0.031, y + 0.132 + 0.039 * t, -0.137),
            ],
            [0.003, 0.009, 0.011, 0.008, 0.006, 0.0002],
            5,
            2,
        )
    # Lift curved layers from the nape. The haircap is left underneath
    # as a shadow rather than exposed as a smooth, bright panel.
    for j in range(9):
        t = (j + 0.5) / 8.5
        lift = 0.008 * sin(3 * j)
        h.sweep(
            shadow if j in (2, 7) else k.hair,
            [
                (side * 0.053 * t, y + 0.038 + 0.044 * t + lift, -0.071 + 0.023 * t),
                (
                    side * 0.087 * t,
                    y + 0.061 + 0.028 * t + lift,
                    -0.114 + 0.041 * t * t,
                ),
                (side * 0.091 * t, y + 0.112 + lift, -0.131 + 0.034 * t * t),
                (side * 0.067 * t, y + 0.162 + lift, -0.137 + 0.013 * t * t),
                (side * 0.021 * t, y + 0.213, -0.14),
            ],
            [0.002, 0.011, 0.012, 0.01, 0.002],
            6,
            2,
        )
    # Brush the outer layer from the offset part, clearing the circlet.
    for j in range(5):
        t = j / 4
        lift = 0.004 * sin(4.2 * j)
        h.sweep(
            k.strand if j == 1 else k.hair,
            [
                (0.004, y + 0.216, 0.066 - t * 0.027),
                (side * 0.039, y + 0.234 + lift + 0.015 * t, 0.076 - t * 0.039),
                (side * 0.075, y + 0.207 + lift + t * 0.027, 0.064 - t * 0.052),
                (side * 0.096, y + 0.179 + t * 0.029, 0.017 - t * 0.052),
                (side * 0.101, y + 0.164 + t * 0.028 + lift, -0.043 - t * 0.03),
                (side * 0.069, y + 0.16 + t * 0.038, -0.108),
            ],
            [0.002, 0.009, 0.011, 0.009, 0.006, 0.0004],
            5,
            3,
        )


def winter_tail(h):
    """A high, bound fall with staggered, curling ends above the mantle."""
    k = h.k
    y = k.head
    for j in range(13):
        a = tau * j / 13
        x = sin(a)
        z = cos(a)
        h.sweep(
            k.strand if j in (1, 4, 8) else k.hair,
            [
                (0.044 * x, y + 0.228, -0.075),
                (0.032 * x, y + 0.206 + 0.021 * z, -0.15),
                (0.035 * x, y + 0.24 + 0.024 * z, -0.187),
                (0.055 * x, y + 0.215 + 0.021 * z, -0.237 + 0.032 * z),
                (0.065 * x + 0.014, y + 0.114, -0.248 + 0.045 * z),
                (0.063 * x + 0.065, y + 0.043 + 0.018 * x, -0.239 + 0.034 * z),
                (0.05 * x + 0.079, y - 0.044 + 0.043 * x, -0.252 + 0.028 * z),
                (0.053 * x + 0.059, y - 0.082 + 0.046 * x + 0.017 * sin(4 * a), -0.27),
            ],
            [0.013, 0.013, 0.019, 0.021, 0.021, 0.014, 0.009, 0.0005],
            5,
            3,
        )
    for i in range(3):
        z = -0.144 - 0.009 * i
        h.thread(
            silver if i != 1 else k.dark,
            [
                (0.048 * sin(a), y + 0.207 + 0.004 * i + 0.038 * cos(a), z)
                for a in (j * tau / 24 for j in range(25))
            ],
            0.005,
        )


def elf(h, point):
    k = h.k
    snow = k.name == "vara"
    y = k.head
    for s in [-1, 1]:
        # Tuck a fan of finer roots under the metal band, break the parting
        # just above the brow and sweep each wisp back into the hair cap.
        for i in range(8):
            t = i / 7
            part = (0.012 if snow else -0.008) * (1.0 - t)
            h.sweep(
                k.strand if i in [2, 6] else k.hair,
                [
                    (
                        part + s * (0.002 + 0.026 * t),
                        y + 0.174 + 0.010 * t,
                        0.108 - 0.006 * t,
                    ),
                    (
                        part + s * (0.004 + 0.041 * t),
                        y + 0.201 + 0.005 * sin(i),
                        0.107 - 0.012 * t,
                    ),
                    (
                        part + s * (0.011 + 0.041 * t),
                        y + 0.241 - 0.011 * t,
                        0.078 - 0.007 * t,
                    ),
                    (part + s * (0.009 + 0.038 * t), y + 0.266 - 0.011 * t, 0.023),
                    (part + s * (0.014 + 0.024 * t), y + 0.252, -0.048),
                ],
                [0.002, 0.008, 0.009, 0.008, 0.0006],
                5,
                3,
            )
        if snow:
            winter_sweep(h, s)
        else:
            # Side-parted locks swept past the ears and into braids at the nape.
            for i in range(13):
                t = i / 12
                length = (0.12 + 0.108 * t) + 0.018 * sin(18 * t)
                strand = [
                    # Root and tip keep the same order along the part,
                    # avoiding a crossing fan of exposed ends over the scalp.
                    (-0.009, y + 0.245 - 0.009 * t, 0.046 - t * 0.103),
                    (
                        0.022 * s - 0.009,
                        y + 0.263 - 0.014 * (2 * t - 1) ** 2,
                        0.061 - t * 0.129,
                    ),
                    (
                        0.052 * s - 0.004,
                        y + 0.245 + 0.006 * cos(9 * t),
                        0.073 - t * 0.156,
                    ),
                    (0.088 * s, y + 0.192, 0.062 - 0.166 * t),
                    ((0.092 + 0.005 * sin(7 * t)) * s, y + 0.12, 0.043 - 0.175 * t),
                    (
                        (0.106 - 0.028 * t + 0.007 * sin(15 * t)) * s,
                        y + 0.091 - length * 0.5,
                        0.046 - t * 0.226,
                    ),
                    (
                        (0.117 - 0.052 * t + 0.015 * sin(i * 2 + s)) * s,
                        y + 0.072 - length + 0.023 * cos(2.56 * i),
                        0.087 - t * 0.288 + 0.012 * sin(i),
                    ),
                ]
                h.sweep(
                    rng.choice([k.hair, k.hair, k.strand]),
                    strand,
                    [0.002, 0.013, 0.018, 0.019, 0.016, 0.013, 0.0006],
                    5,
                )
            for i in range(9):
                a = (0.33 + i * 0.147) * s
                pts = [
                    (0.018 * s, y + 0.222, 0.047),
                    (0.077 * sin(a), y + 0.223, 0.113 * cos(a)),
                    (0.1 * sin(a), y + 0.192 + 0.009 * sin(i), 0.113 * cos(a)),
                    (
                        0.109 * sin(a),
                        y + 0.125 + 0.029 * cos(i),
                        0.081 * cos(a) - 0.017,
                    ),
                ]
                h.sweep(
                    k.strand if i % 3 == 1 else k.hair,
                    pts,
                    [0.003, 0.013, 0.011, 0.0008],
                    6,
                )
        # Three strands gathered from the temple into a flat crossing
        # plait. The outer strand returns through the gap below the middle.
        for j in range(3):
            ribbon, widths = [], []
            # Vary the pitch and tension without changing the gathering
            # point or the tie. Two depth crossings per turn need finer
            # sampling than the loose locks behind the ear.
            shadows = []
            steps = 66
            for i in range(steps + 1):
                t = i / steps
                envelope = sin(pi * t)
                turn = 18.15 * t + 0.22 * sin(t * 8 + s) * envelope
                a = turn + j * tau / 3
                shadows.append(1 - 0.43 * max(0, -sin(2 * a)))
                root = max(0.0, 1 - 5 * t) ** 2
                taper = (0.014 - 0.005 * t) * (1 + 0.10 * sin(3 * turn) * envelope)
                ribbon.append(
                    (
                        s
                        * (
                            0.103
                            + 0.006 * sin(8 * t + s)
                            - 0.038 * root
                            + taper * cos(a)
                        ),
                        y + 0.176 - 0.309 * t,
                        0.060
                        + 0.105 * t
                        + 0.012 * root
                        + 0.004 * cos(7 * t)
                        + 0.68 * taper * sin(2 * a),
                    )
                )
                widths.append((0.0105 - 0.004 * t) * (1 - 0.74 * root))
            h.plait(k.strand if j == 2 else k.hair, ribbon, widths, shadows)
        for j in range(2):
            # Keep the loose temple curls tucked behind each plait.
            a = 0.009 * j
            h.sweep(
                k.strand if j == 1 else k.hair,
                [
                    (s * (0.052 + a), y + 0.20, 0.086 - a),
                    (s * (0.082 + a), y + 0.158, 0.076 - a * 0.7),
                    (s * (0.082 + a), y + 0.101, 0.074 - a),
                    (
                        s * (0.088 + 0.014 * cos(j)),
                        y + 0.062 - 0.018 * j,
                        0.065 - 0.018 * j,
                    ),
                ],
                [0.004, 0.0052, 0.002, 0.0001],
                5,
            )
        h.ball(
            gold if not snow else silver,
            s * 0.105,
            y - 0.121,
            0.161,
            0.021,
            0.012,
            0.017,
        )
        h.sweep(
            k.strand,
            [
                (s * 0.105, y - 0.121, 0.161),
                (s * 0.115, y - 0.15, 0.165),
                (s * 0.12, y - 0.19, 0.171),
            ],
            [0.014, 0.011, 0.001],
        )
        if not snow:
            for i in range(18):
                u = rng.uniform(0.024, 0.063)
                h.ball(
                    "91472b",
                    *point(s * u, rng.uniform(0.085, 0.108), 0.001),
                    0.001,
                    0.001,
                    0.001,
                    5,
                )
        else:
            for j in range(3):
                u = 0.038 + j * 0.012
                h.petal(
                    point(s * u, 0.094 - 0.003 * j, 0.001),
                    point(s * (u + 0.012), 0.074 - 0.006 * j, 0.003),
                    0.0036,
                    k.gem,
                )
        for i in range(5):
            a = s * (0.16 + 0.2 * i)
            b = V((0.101 * sin(a), y + 0.171 + 0.022 * abs(a), 0.118 * cos(a)))
            tip = b + V((s * (0.021 + 0.009 * i), 0.046 + 0.023 * cos(i), -0.014))
            if snow:
                kin_detail.frost(h, b, s, i)
            else:
                h.petal(b, tip, 0.013, k.trim, gold)
    if not snow:
        # Sweep a full underlayer from the part down to a soft scalloped hem.
        # The lateral braids stay clear of the neck when the shoulders turn.
        for j in range(-7, 8):
            t = j / 7
            wave = sin(j * 5.17)
            h.sweep(
                k.hair if j % 3 else k.strand,
                [
                    (0.031 * t - 0.009, y + 0.245, -0.023),
                    (0.048 * t - 0.008, y + 0.258 - 0.011 * t * t, -0.068),
                    (
                        0.070 * t - 0.006,
                        y + 0.232 + 0.008 * wave,
                        -0.111 + 0.029 * t * t,
                    ),
                    (0.091 * t, y + 0.171, -0.144 + 0.032 * t * t),
                    (0.095 * t + 0.008 * wave, y + 0.067, -0.156 + 0.014 * t * t),
                    (0.082 * t + 0.007, y - 0.063, -0.188 + 0.011 * wave),
                    (
                        0.104 * t - 0.017,
                        y - 0.206 + 0.067 * t * t + 0.018 * wave,
                        -0.232 + 0.018 * wave,
                    ),
                ],
                [0.002, 0.013, 0.018, 0.019, 0.019, 0.015, 0.0006],
                5,
                2,
            )
    if snow:
        winter_tail(h)
    h.thread(
        silver if snow else gold,
        [
            (0.103 * sin(a), y + 0.157 + 0.038 * abs(a), 0.117 * cos(a))
            for a in [i * 0.085 for i in range(-16, 17)]
        ],
        0.004,
    )
    if snow:
        kin_detail.moon(h)
    else:
        h.jewel(0, y + 0.16, 0.12, 0.012, k.gem)


def braids(h, point):
    k = h.k
    y = k.head
    for i in range(-6, 7):
        a = i * 0.154
        h.sweep(
            k.hair if i % 3 else k.strand,
            [
                (0.073 * sin(a), y + 0.205, -0.088 * cos(a)),
                (0.112 * sin(a + 0.06), y + 0.142, -0.134 * cos(a + 0.06)),
                (
                    0.114 * sin(a + 0.17),
                    y + 0.077 + 0.013 * sin(i * 3.71),
                    -0.138 * cos(a + 0.17),
                ),
                (
                    0.101 * sin(a + 0.27),
                    y + 0.030 + 0.014 * sin(i * 1.83),
                    -0.12 * cos(a + 0.27),
                ),
            ],
            [0.011, 0.022, 0.016, 0.001],
            6,
            2,
        )
    # A broken fringe, broad moustache and three plaits with cast clasps.
    for s in [-1, 1]:
        for i in range(13):
            v = i / 12
            a = s * (0.79 + 2.27 * v)
            h.sweep(
                k.strand if i in (2, 7) else k.hair,
                [
                    (0.039 * sin(a), y + 0.254 + 0.008 * cos(5 * a), 0.057 * cos(a)),
                    (0.093 * sin(a), y + 0.235, 0.104 * cos(a)),
                    (
                        0.108 * sin(a + s * 0.22),
                        y + 0.163 + 0.015 * cos(3 * a),
                        0.117 * cos(a + s * 0.22),
                    ),
                    (
                        0.113 * sin(a + s * 0.37),
                        y + 0.072 + 0.026 * sin(i * 2.28 + s),
                        0.095 * cos(a + s * 0.37) - 0.029,
                    ),
                ],
                [0.017, 0.025, 0.017, 0.0008],
            )
        for j in range(7):
            # Short layers fall over the undercut instead of exposing the
            # buried ear root at the join between back and sides.
            t = j / 6
            h.sweep(
                k.hair if j % 3 else rust,
                [
                    (s * 0.084, y + 0.174, -0.012 - 0.064 * t),
                    (s * (0.116 + 0.005 * sin(j)), y + 0.13, -0.04 - 0.059 * t),
                    (s * 0.119, y + 0.095, -0.039 - 0.046 * t),
                    (
                        s * (0.104 + 0.011 * cos(j)),
                        y + 0.046 + 0.019 * cos(j),
                        -0.044 - 0.036 * t,
                    ),
                ],
                [0.009, 0.018, 0.013, 0.0002],
                5,
                2,
            )
        # Short crowns sweep over the ear to cover the transition
        # between the part and brushed-back side hair on the broad skull.
        for j in range(8):
            t = j / 7
            z = 0.065 - 0.147 * t
            fall = 0.009 * sin(2.7 * j)
            h.sweep(
                k.hair if j % 3 else k.strand,
                [
                    (s * 0.039, y + 0.243, z - 0.008),
                    (s * (0.075 + 0.007 * cos(j)), y + 0.253 + fall, z + 0.012),
                    (s * (0.103 + 0.004 * sin(j)), y + 0.218 + fall, z - 0.006),
                    (s * 0.117, y + 0.168 + fall, z - 0.023),
                    (s * 0.108, y + 0.122 + fall, z - 0.034),
                ],
                [0.001, 0.011, 0.013, 0.008, 0.00032],
                6,
                2,
            )
        # Connect the sideburn to the cheek and underside of the beard.
        # Preserve a break behind the ear where the earring is exposed.
        for j in range(9):
            t = j / 8
            flick = 0.008 * cos(2.1 * j + s)
            h.sweep(
                rust if j % 3 == 1 else k.hair,
                [
                    (s * (0.091 - 0.006 * t), y + 0.128, 0.033 + 0.029 * t),
                    (s * (0.102 - 0.009 * t), y + 0.085 + flick, 0.033 + 0.048 * t),
                    (s * (0.099 - 0.015 * t), y + 0.044 + flick, 0.036 + 0.073 * t),
                    (s * (0.079 - 0.011 * t), y + 0.009 + flick, 0.056 + 0.076 * t),
                    (
                        s * (0.057 + 0.013 * t),
                        y - 0.035 + 0.012 * sin(j),
                        0.098 + 0.045 * t,
                    ),
                    (s * (0.044 + 0.011 * t), y - 0.069 + flick, 0.143 + 0.03 * t),
                ],
                [0.003, 0.008, 0.010, 0.011, 0.008, 0.0003],
                5,
                2,
            )
        for j in range(25):
            t = j / 24
            x = s * (0.002 + 0.085 * t)
            h.sweep(
                rng.choice([k.hair, k.strand, rust]),
                [
                    (
                        x,
                        y + 0.034 + 0.064 * t + 0.004 * cos(j * 1.58),
                        0.109 - 0.054 * t * t,
                    ),
                    (
                        x * 1.13 + 0.005 * cos(j),
                        y + 0.006 + 0.04 * t,
                        0.132 - 0.034 * t * t + 0.005 * sin(j * 0.47),
                    ),
                    (
                        x * 0.97 + 0.006 * sin(j),
                        y - 0.057 + 0.036 * t + 0.008 * cos(j * 4),
                        0.163 - 0.032 * t + 0.004 * sin(j),
                    ),
                    (
                        x * (0.67 + 0.19 * cos(j)) + 0.009 * sin(2 * j + s),
                        y - 0.104 + 0.026 * t + 0.025 * sin(j),
                        0.194 + 0.009 * sin(j * 3),
                    ),
                ],
                [0.002, 0.014, 0.011, 0.0003],
            )
        for j in range(7):
            h.sweep(
                k.hair if j % 2 else k.strand,
                [
                    point(s * (0.0015 + j * 0.0012), 0.062 + j * 0.001, 0.004),
                    (
                        (0.022 + 0.002 * j) * s,
                        y + 0.065 + 0.0017 * j,
                        0.143 + 0.004 * sin(j),
                    ),
                    (
                        (0.049 + 0.003 * j) * s,
                        y + 0.049 + 0.002 * j,
                        0.133 + 0.006 * cos(j),
                    ),
                    (
                        (0.077 + 0.009 * cos(j)) * s,
                        y + 0.034 - 0.007 * j + 0.006 * cos(j),
                        0.123 + 0.006 * sin(j),
                    ),
                ],
                [0.0028, 0.007, 0.005, 0.00021],
            )
        # Lighter guard hairs turn with the underlying beard but taper
        # above the plait. Keep the sides tucked inside the shoulder plates.
        for i in range(19):
            t = (i + 0.5) / 19
            offset = 0.008 * sin(i * 2.53 + s)
            x = s * (0.006 + 0.084 * t)
            h.sweep(
                k.hair if i % 3 else k.strand,
                [
                    (x, y + 0.026 + 0.055 * t, 0.110 - 0.043 * t * t),
                    (x + 0.006 * s, y + 0.010 + 0.026 * t, 0.151 - 0.043 * t * t),
                    (x + offset, y - 0.034 + 0.029 * t, 0.172 - 0.026 * t),
                    (0.86 * x + offset, y - 0.078 + 0.021 * t, 0.193 - 0.021 * t),
                    (
                        x * 0.77 - offset,
                        y - 0.109 + 0.03 * t + 0.016 * cos(7 * i),
                        0.195 - 0.016 * t,
                    ),
                ],
                [0.002, 0.004, 0.003, 0.0016, 0.00015],
                4,
                2,
            )
    # A broad, uneven wave starts above the right brow. Keep the
    # temple clear on the other side so the part reads in profile.
    for i in range(-6, 7):
        t = i / 6
        wave = 0.006 * sin(i * 2.37)
        h.sweep(
            k.strand if i in (-4, 1, 2) else k.hair,
            [
                (0.079 * t, y + 0.193 + 0.004 * t + wave, 0.106 - 0.024 * t * t),
                (0.064 * t - 0.014, y + 0.209 + wave, 0.117 - 0.022 * t * t),
                (0.045 * t - 0.026, y + 0.262 + wave, 0.095 - 0.022 * t * t),
                (0.049 * t + 0.007, y + 0.296 - 0.02 * t * t + wave, 0.045),
                (0.047 * t + 0.019, y + 0.279 - 0.013 * t * t, -0.038),
                (0.062 * t + 0.033, y + 0.223 + wave, -0.102),
                (0.076 * t + 0.008, y + 0.171 + wave, -0.122),
            ],
            [0.004, 0.017, 0.019, 0.015, 0.018, 0.014, 0.0005],
            7,
            4,
        )
    # A wide broken hairline across the part, beneath the falling curl.
    for i in range(9):
        t = i / 8
        lift = 0.005 * sin(2.8 * i)
        h.sweep(
            k.strand if i == 3 else k.hair,
            [
                (-0.05 + 0.055 * t, y + 0.244, 0.105),
                (-0.005 + 0.04 * t, y + 0.21 + lift, 0.124 - 0.008 * t),
                (0.017 + 0.044 * t, y + 0.204 + lift, 0.12 - 0.019 * t),
                (0.055 + 0.021 * t, y + 0.188 + lift, 0.097 - 0.014 * t),
            ],
            [0.003, 0.008, 0.006, 0.0003],
            5,
            2,
        )
    kin_detail.whiskers(h)
    for s in [-1, 0, 1]:
        height = 0.164 - 0.041 * abs(s)
        # The middle bundle hangs over the raised rim of the breastplate.
        forward = 0.019 if s == 0 else 0.006
        for j in range(3):
            # Thread the beard over and under, pinching the three
            # bundles together at the mouth of each brass clasp.
            path, widths, shadows = [], [], []
            for i in range(49):
                t = i / 48
                a = 5 * pi * t + tau * j / 3
                gather = 1 - 0.48 * max(0, 5 * t - 4)
                crossing = sin(2 * a)
                # Bow around the centre clasp without shifting either endpoint.
                bow = (0.024 if s == 0 else 0.009) * sin(pi * t)
                path.append(
                    (
                        s * (0.068 - 0.012 * t) + 0.015 * cos(a) * gather,
                        y - 0.035 - height * t,
                        0.156 + 0.009 * crossing * gather + (0.054 + forward) * t + bow,
                    )
                )
                widths.append((0.016 - 0.007 * t) * gather)
                shadows.append(1 - 0.38 * max(0, -crossing))
            h.plait([rust, k.hair, k.strand][j], path, widths, shadows)
        h.loft(
            [brass, gold, brass],
            [
                (0.058 * s, y - 0.022 - height + d, 0.207 + forward, 0.028, 0.026)
                for d in [0, 0.008, 0.022, 0.029]
            ],
            12,
        )
        h.ball(
            k.gem, 0.058 * s, y - height - 0.008, 0.233 + forward, 0.008, 0.009, 0.006, 7
        )


def ogre(h, point):
    k = h.k
    y = k.head
    # A pronounced lower jaw, bone tusks, brass horn bands, and a high knot.
    for s in [-1, 1]:
        # Lift a broken ridge of hair from the diadem into the knot.
        for i in range(8):
            t = i / 7
            h.sweep(
                k.strand if i in [3, 7] else k.hair,
                [
                    (s * (0.003 + 0.073 * t), y + 0.166 + 0.025 * t, 0.125 - 0.029 * t * t),
                    (
                        s * (0.004 + 0.072 * t),
                        y + 0.206 + 0.006 * cos(i),
                        0.137 - 0.030 * t * t + 0.002 * cos(2.7 * i),
                    ),
                    (
                        s * (0.007 + 0.055 * t),
                        y + 0.246 + 0.005 * sin(i),
                        0.114 - 0.024 * t * t,
                    ),
                    (s * (0.008 + 0.042 * t), y + 0.281, 0.045 - 0.024 * t),
                    (s * (0.004 + 0.031 * t), y + 0.283, -0.022),
                ],
                [0.003, 0.011, 0.013, 0.009, 0.0006],
                6,
                2,
            )
        # Sweep temple hair behind the horn socket into the tied knot.
        for j in range(7):
            t = j / 6
            h.sweep(
                k.strand if j == 3 else k.hair,
                [
                    (s * 0.093, y + 0.112 + 0.028 * t, 0.053 - 0.063 * t),
                    (s * 0.120, y + 0.187 + 0.012 * t, 0.052 - 0.095 * t),
                    (s * 0.100, y + 0.246, 0.051 - 0.115 * t),
                    (s * 0.053, y + 0.279, -0.043 - 0.019 * t),
                ],
                [0.001, 0.016, 0.017, 0.004],
                6,
            )
        h.sweep(
            bone,
            [
                (s * 0.034, y + 0.036, 0.13),
                (s * 0.042, y + 0.05, 0.153),
                (s * 0.051, y + 0.084, 0.169),
                (s * 0.059, y + 0.121, 0.152),
            ],
            [0.015, 0.013, 0.009, 0.0004],
            9,
        )
        h.thread(
            gold, [(s * 0.041, y + 0.05, 0.153), (s * 0.044, y + 0.058, 0.158)], 0.014
        )
        pinna(h, s, y, k)
        kin_detail.horn(h, s)
        h.thread(
            brass,
            [(s * 0.129, y + 0.211, 0.007), (s * 0.151, y + 0.221, 0.016)],
            [0.041, 0.035],
            10,
        )
        h.thread(
            gold,
            [(s * 0.132, y + 0.213, 0.008), (s * 0.138, y + 0.216, 0.011)],
            0.041,
            10,
        )
        for j in range(12):
            t = j / 11
            flick = 0.003 * sin(4.1 * j + s) + 0.008 * t
            rise = t * t
            root = point(s * (0.006 + 0.079 * t), 0.022 + 0.091 * t**3, -0.004)
            h.sweep(
                k.strand if j in (2, 8) else k.hair,
                [
                    root,
                    (
                        s * (0.006 + 0.096 * t),
                        y + 0.012 + 0.070 * t**3,
                        0.125 - 0.084 * rise,
                    ),
                    (
                        s * (0.005 + 0.090 * t),
                        y - 0.004 + 0.056 * rise,
                        0.124 - 0.072 * rise,
                    ),
                    (
                        s * (0.004 + 0.078 * t),
                        y - 0.019 + 0.049 * rise + flick,
                        0.116 - 0.057 * rise,
                    ),
                    (
                        s * (0.003 + 0.052 * t),
                        y - 0.024 + 0.042 * rise + flick,
                        0.102 - 0.036 * rise,
                    ),
                ],
                [0.003, 0.009, 0.010, 0.007, 0.0006],
                5,
                2,
            )
        for j in range(4):
            t = j / 3
            h.sweep(
                k.hair,
                [
                    (s * 0.098, y + 0.152, 0.047 - 0.025 * t),
                    (s * 0.104, y + 0.110, 0.046 - 0.023 * t),
                    (s * 0.104, y + 0.074, 0.054 - 0.017 * t),
                    (s * 0.100, y + 0.047 + 0.012 * t, 0.064 - 0.016 * t),
                ],
                [0.005, 0.007, 0.008, 0.0006],
                5,
                2,
            )
        for j in range(3):
            h.thread(
                gold,
                [
                    point(s * (0.04 + 0.01 * j), 0.095, 0.003),
                    point(s * (0.036 + 0.01 * j), 0.087, 0.004),
                    point(s * (0.044 + 0.01 * j), 0.073, 0.003),
                ],
                0.0016,
                4,
            )
        state = kit.rng.getstate()
        for i in range(10):
            t = (i + 0.5) / 10
            a = 1.38 * t
            sweep = 0.01 * sin(i * 2.1 + s)
            h.sweep(
                k.strand if i in (1, 6) else k.hair,
                [
                    (s * 0.105 * sin(a), y + 0.048 + 0.069 * t, -0.137 * cos(a)),
                    (s * 0.122 * sin(a), y + 0.089 + 0.051 * t + sweep, -0.157 * cos(a)),
                    (s * 0.117 * sin(a), y + 0.15 + sweep, -0.156 * cos(a)),
                    (s * 0.092 * sin(a), y + 0.224, -0.135 * cos(a) - 0.02),
                    (s * 0.041 * sin(a), y + 0.281, -0.035 - 0.04 * cos(a)),
                ],
                [0.003, 0.013, 0.014, 0.013, 0.004],
                5,
                2,
            )
        kit.rng.setstate(state)
    for i in range(16):
        a = i * tau / 16
        x = 0.044 * sin(a)
        h.sweep(
            k.hair if i % 4 else k.strand,
            [
                (x * 2.26, y + 0.195, 0.11 * cos(a)),
                (x, y + 0.28, -0.033 + 0.039 * cos(a)),
                (x * 1.33, y + 0.327, -0.08 + 0.049 * cos(a)),
                (x, y + 0.304, -0.146),
            ],
            [0.017, 0.017, 0.022, 0.004],
        )
    h.loft(
        [brass, gold, brass],
        [(0, y + d, -0.039, 0.063, 0.063) for d in [0.27, 0.277, 0.286, 0.292]],
    )
    h.trim(gold, 0, y + 0.2, 0, 0.118, 0.132, 0.009, 24, 0.025)
    h.jewel(0, y + 0.181, 0.127, 0.021, k.gem)


def wild_lids(h, side, center, rim, rise, tint, eye, brow_start):
    """Upper and lower folds share a curved closing line at full blink."""
    cx, cy, cz = center
    blink = motion.targets(h, "Blink")
    focus = motion.targets(h, "Focus")
    # The moving folds cover the globe. Retract it into the socket
    # during closure while keeping the pupil round at half blink.
    for i in range(eye, brow_start):
        blink[i] = V((0, 0.007, 0))
    for top in (True, False):
        previous = []
        prev_shifts = []
        sign = 1 if top else -1
        for row in range(5):
            t = row / 4
            points = []
            shifts = []
            for i in range(17):
                u = i / 8 - 1
                arch = 1 - 0.98 * u * u
                x = side * (cx + 0.033 * u)
                # Anchor the outside of the fold under the brow. Curve the
                # free edge around the globe instead of sliding a flat panel.
                y = cy + u * 0.003 + sign * (rise + (1 - t) * 0.009) * arch
                if top:
                    y -= 0.003 * t * arch
                z = cz + arch * (rim + 0.004 * t) - 0.005 * (1 - t) ** 2
                points.append((x, y + sign * 0.0004, z))
                shifts.append((t * arch, t * (cy + u * 0.003 - 0.002 * arch - y)))
            if previous:
                dye = tint if row < 4 else deep
                for j in range(16):
                    quad = [previous[j], previous[j + 1], points[j + 1], points[j]]
                    h.face(dye, *(reversed(quad) if top == (side > 0) else quad))
                for line, offsets in [(previous, prev_shifts), (points, shifts)]:
                    for p, (weight, dz) in zip(line, offsets):
                        index = h.lookup[tuple(p), dye]
                        blink[index] = V(
                            (0, -0.005 * weight, dz - sign * 0.0005 * weight)
                        )
                        focus[index] = V((0, -0.001 * weight, -sign * 0.0015 * weight))
            previous = points
            prev_shifts = shifts


def wild_iris(h, cx, cy, front_depth, radius, curvature, dyes):
    """A domed iris with a limbal ring and radial fibres on the moving cap."""
    def socket(vertex, amount):
        # The Blender depth axis points into the head.
        return curvature * amount * (2 * (vertex.x - cx) + amount)

    def point(i, r):
        a = tau * (i % 32) / 32
        x, y = r * radius * cos(a), r * radius * sin(a)
        return cx + x, cy + y, front_depth - curvature * (x * x + y * y)

    center = point(0, 0)
    for i in range(32):
        edge = 0.76 + 0.09 * sin(i * 2.7)
        adjacent = 0.76 + 0.09 * sin(((i + 1) % 32) * 2.7)
        a, b = point(i, 0.58), point(i + 1, 0.58)
        h.face(deep, center, a, b)
        for outer, other, dye in (
            (edge, adjacent, dyes[i % 3]),
            (0.93, 0.93, dyes[1]),
            (1, 1, dyes[2]),
        ):
            u, v = point(i, outer), point(i + 1, other)
            h.face(dye, a, u, v, b)
            a, b = u, v
    h.ball(ivory, cx - radius * 0.28, cy + radius * 0.27, front_depth, 0.0026, 0.0026, 0.002, 8)
    return socket


def beak(h, point):
    k = h.k
    y = k.head
    for i in range(-6, 7):
        a = i * 0.174
        h.petal(
            (0.053 * sin(a), y + 0.25, -0.058 * cos(a)),
            (0.136 * sin(a), y + 0.128 + 0.009 * cos(i * 3), -0.157 * cos(a)),
            0.025,
            k.dark if i % 4 == 0 else k.main,
            k.trim if i % 3 == 1 else None,
            V((sin(a), 0, -cos(a))),
            0.042,
        )
    # Shorter folded coverts overlap the trailing edges of the crest.
    for j in range(24):
        a = tau * j / 24
        if cos(a) > 0.49:
            continue
        h.petal(
            (0.059 * sin(a), y + 0.218, 0.076 * cos(a)),
            (0.129 * sin(a), y + 0.076 + 0.025 * cos(3 * a), 0.138 * cos(a) - 0.019),
            0.025,
            k.main if j % 3 else k.dark,
            k.trim if j % 4 == 0 else None,
            V((sin(a), 0, cos(a))),
            0.032,
        )
    for j in range(-5, 6):
        t = j / 5
        h.petal(
            (0.091 * t, y + 0.26 - 0.037 * t * t, -0.046),
            (0.083 * t, y + 0.135 + 0.05 * t * t, 0.131 - 0.036 * t * t),
            0.019,
            k.main if j % 2 else k.hair,
            k.trim if j % 3 == 0 else None,
            curve=0.043,
        )
    # Shingled forehead feathers bridge the cere and the long crest.
    for row in range(3):
        for j in range(-4, 5):
            t = (j + 0.25 * (row % 2)) / 4
            lift = 0.029 * row + 0.018 * t * t
            depth = 0.13 - 0.036 * t * t - 0.009 * row
            h.petal(
                (0.068 * t, y + 0.183 + lift, depth - 0.028),
                (0.055 * t, y + 0.116 + lift + 0.004 * sin(5 * j), depth),
                0.012,
                k.hair if j % 3 == row else k.main,
                k.strand if j % 4 == row else None,
                curve=0.012,
            )
    # Falcon maxilla curves down over a separate ochre lower mandible.
    # A continuous keratin surface, shaded from the dark hook to the
    # amber cere. Shared normals keep the beak from reading as metal bands.
    def jaw_rim(p, _angle, _ring):
        x, height, depth = p
        return x, min(height, y + 0.074 - 0.38 * (depth - 0.11)), depth

    h.loft(
        "24151a",
        [
            (0, y + 0.04, 0.11, 0.021, 0.011),
            (0, y + 0.053, 0.117, 0.032, 0.014),
            (0, y + 0.072, 0.114, 0.034, 0.022),
        ],
        14,
    )
    jaw_start = motion.mark(h)
    h.loft(
        ["644127", "644127", "603d28", "301923"],
        [
            (0, y + 0.036, 0.128, 0.012, 0.019),
            (0, y + 0.042, 0.131, 0.026, 0.029),
            (0, y + 0.052, 0.13, 0.034, 0.034),
            (0, y + 0.065, 0.119, 0.042, 0.05),
            (0, y + 0.08, 0.116, 0.036, 0.049),
        ],
        18,
        jaw_rim,
    )
    base = motion.mark(h)
    mandible = range(jaw_start, base)
    h.loft(
        "c3843a",
        [
            (0, y + 0.026, 0.17, 0.001, 0.002),
            (0, y + 0.04, 0.183, 0.007, 0.007),
            (0, y + 0.05, 0.185, 0.011, 0.011),
            (0, y + 0.058, 0.175, 0.021, 0.021),
            (0, y + 0.065, 0.153, 0.031, 0.045),
            (0, y + 0.076, 0.136, 0.041, 0.062),
            (0, y + 0.083, 0.133, 0.043, 0.061),
            (0, y + 0.091, 0.129, 0.042, 0.058),
            (0, y + 0.109, 0.116, 0.026, 0.041),
            (0, y + 0.134, 0.099, 0.009, 0.009),
        ],
        22,
    )
    for i in range(base, motion.mark(h)):
        x, depth, z = h.vertices[i] + h.pivot
        tip = exp(-(((z - y - 0.035) / 0.042) ** 2))
        shade = (1 - 0.96 * tip) * (1 - abs(x) * 6 + 0.035 * sin(depth * 535))
        r, g, b, a = h.colors[i]
        h.colors[i] = r * shade, g * shade, b * shade, a
    for s in [-1, 1]:
        kin_detail.cere(h, s)
        # Soft orbital feathers overlap the edge of the globe. Keep the
        # rooted fringe outside of the animated lid and pupil ranges.
        for upper in (False, True):
            seam, weights = [], []
            for j in range(17):
                t = j / 16
                arch = sin(pi * t) ** 0.79
                seam.append(
                    (
                        s * (0.028 + 0.056 * t),
                        y
                        + 0.129
                        + (0.014 if upper else -0.016) * arch
                        + 0.004 * (t - 0.5),
                        0.103 + 0.016 * arch,
                    )
                )
                weights.append(0.001 + (0.005 if upper else 0.0031) * arch)
            h.thread(deep if upper else "724626", seam, weights, 6)
            for j in range(2, 15, 2):
                x, a, d = seam[j]
                tip = 0.011 * sin(j * 1.6 + s)
                h.petal(
                    (x, a, d - 0.002),
                    (x + 0.027 * s, a + (0.022 if upper else -0.019) + tip, d - 0.021),
                    0.006,
                    k.strand if j % 3 else k.hair,
                    curve=0.005,
                )
        eye = motion.mark(h)
        h.ball(deep, s * 0.056, y + 0.128, 0.091, 0.037, 0.0255, 0.02, 16)
        h.ball("bc6e23", s * 0.056, y + 0.129, 0.104, 0.023, 0.019, 0.02, 16)
        pupil = motion.mark(h)
        socket = wild_iris(
            h, s * 0.056, y + 0.128, 0.126, 0.017, 20,
            ("ffce61", k.iris, "713916"),
        )
        iris_end = motion.mark(h)
        brow_start = motion.mark(h)
        for i in range(4):
            h.petal(
                (s * 0.014, y + 0.141 + 0.004 * i, 0.131),
                (s * (0.128 + i * 0.009), y + 0.16 + i * 0.022, 0.039),
                0.013,
                k.strand if i == 0 else k.hair,
                edge if not i else None,
            )
        motion.eyes(
            h, eye, y + 0.128, brow_start, motion.mark(h), (pupil, iris_end, 0.0034), socket,
            arch=0.011, span=0.121,
        )
        wild_lids(
            h, s, (0.056, y + 0.128, 0.104), 0.017, 0.014, "36432c", eye, brow_start
        )
        # Layer small dark coverts under the crest and across the temple.
        for j in range(8):
            t = j / 7
            h.petal(
                (s * 0.083, y + 0.151 + 0.036 * t, 0.08 - 0.056 * t),
                (
                    s * 0.125,
                    y + 0.113 + 0.049 * t + 0.007 * sin(j * 4),
                    0.021 - 0.101 * t,
                ),
                0.013,
                k.dark if j % 3 else k.main,
                normal=V((s, 0.05, 0.16)),
                curve=0.009,
            )
        # Orbital feather tracts follow the round socket, with a dark
        # malar stripe and a narrow cream edge swept over the cheek.
        for j in range(13):
            a = (j / 12 - 0.38) * pi
            root = V(
                (
                    s * (0.056 + 0.032 * cos(a)),
                    y + 0.128 - 0.024 * sin(a),
                    0.106 - 0.008 * cos(a),
                )
            )
            tip = root + V(
                (
                    s * (0.027 + 0.009 * sin(3 * a)),
                    -0.038 - 0.015 * sin(a),
                    -0.022 - 0.018 * cos(a),
                )
            )
            h.petal(
                root,
                tip,
                0.012,
                bone if j < 9 else k.hair,
                k.trim if j % 3 == 0 else None,
                curve=0.009,
            )
        for row in range(3):
            for j in range(8):
                v = j / 8
                a = s * (0.42 + 2.5 * v)
                base = (0.093 * sin(a), y + 0.11 - row * 0.036, 0.108 * cos(a))
                tip = (0.147 * sin(a), y + 0.034 - row * 0.046, 0.104 * cos(a) - 0.046)
                h.petal(
                    base,
                    tip,
                    0.026,
                    [bone, k.dark, k.hair][row],
                    k.trim if j % 3 == 0 else None,
                    V((sin(a), 0, cos(a))),
                )
        for j in range(15):
            t = j / 14
            a = s * (0.36 + 2.39 * t)
            sweep = 0.22 * sin(t * pi)
            n = V((sin(a), 0, cos(a)))
            for row in range(2):
                arch = 0.042 * sin(pi * t) - 0.021 * t
                stagger = 0.008 * sin(2.4 * j + row + s * 0.3)
                start = a + s * 0.082 * row
                finish = start + s * (0.09 + sweep)
                root = (
                    0.114 * sin(start),
                    y + 0.107 + arch + stagger - row * 0.047,
                    0.12 * cos(start),
                )
                end = (
                    0.145 * sin(finish),
                    y + 0.021 + arch + stagger - row * 0.058,
                    0.134 * cos(finish) - 0.019,
                )
                cheek = 0.19 < t < 0.70 and row == 0
                tone = ("9e845d", "ccb88e", "d6bd93")[j % 3] if cheek else k.hair
                h.petal(
                    root,
                    end,
                    0.018 + 0.003 * sin(j * 0.71),
                    tone,
                    normal=n,
                    curve=0.018,
                )
    throat_start = motion.mark(h)
    for row, count in enumerate((11, 9, 7)):
        for j in range(count):
            t = 2 * j / (count - 1) - 1
            x = t * (0.072 - row * 0.012)
            height = y + 0.049 + row * 0.016 + 0.012 * t * t
            shade = ("926c43", "c39763", "dac399")[row]
            h.petal(
                (x * 0.64, height, 0.079 - x * x * 3),
                (
                    x,
                    height - 0.087 + 0.026 * abs(t) + 0.004 * sin(j * 2.4),
                    0.133 - x * x * 2.4 + row * 0.004,
                ),
                0.016,
                shade if j % 3 != 1 else "aa8050",
                curve=0.009,
            )
    throat = range(throat_start, motion.mark(h))
    for j in range(15):
        t = (j - 7) / 7
        h.petal(
            (t * 0.088, y + 0.156, 0.089 - 0.03 * t * t),
            (
                t * 0.157 + 0.017 * sin(5 * j),
                y + 0.348 - 0.118 * abs(t) + 0.028 * sin(4 * j),
                -0.144 + 0.042 * sin(1.8 * j),
            ),
            0.028,
            k.hair if j % 3 else k.main,
            k.strand,
            curve=0.062,
        )
        # Overlapping coverts on the crest break up the large flight feathers.
        h.petal(
            (t * 0.074, y + 0.156, 0.105 - 0.028 * t * t),
            (
                t * 0.14 + 0.018 * cos(j),
                y + 0.278 - 0.064 * t * t + 0.017 * sin(j),
                -0.01 + 0.009 * cos(j),
            ),
            0.014,
            k.hair if j % 3 else k.main,
            curve=0.029,
        )
    for i in [-1, 0, 1]:
        h.petal(
            (i * 0.045, y + 0.158, 0.108),
            (i * 0.102, y + 0.252, 0.044),
            0.019,
            gold if not i else k.trim,
        )
    speech = motion.targets(h, "Speak")
    hinge = V((0, -0.083, y + 0.073)) - h.pivot
    angle = 0.34
    for i in throat:
        x, _, height = h.vertices[i] + h.pivot
        contact = exp(-((x / 0.043) ** 2 + ((height - y - 0.028) / 0.042) ** 2))
        speech[i] = V((0, 0.009 * contact, -0.013 * contact))
    for i in mandible:
        _, back, height = h.vertices[i] - hinge
        speech[i] = V(
            (
                0,
                back * (cos(angle) - 1) - height * sin(angle),
                height * (cos(angle) - 1) + back * sin(angle),
            )
        )


def merfolk(h, point):
    k = h.k
    y = k.head
    for s in [-1, 1]:
        likeness.fin(h, s, y)
        for i in range(3):
            h.sweep(
                k.gem,
                [
                    point(s * 0.049, 0.096 - i * 0.008, 0.003),
                    point(s * 0.063, 0.099 - i * 0.008, 0.004),
                    point(s * 0.076, 0.098 - i * 0.008, 0.003),
                ],
                [0.001, 0.002, 0.0002],
            )
        for i in range(6):
            a = 0.49 * i
            h.ball(
                ivory,
                0.096 * s + 0.007 * s * cos(a),
                y + 0.09 + 0.008 * i,
                0.034 + 0.012 * sin(a),
                0.004,
                0.004,
                0.004,
                6,
            )
    for i in range(19):
        t = (i - 9) / 9
        x = 0.078 * t
        h.sweep(
            [k.strand, k.main, k.hair, k.hair, k.strand][i % 5],
            [
                (x, y + 0.168 + 0.006 * cos(i * 2.3), 0.105 - 0.047 * abs(t)),
                (x * 1.13 + 0.008 * sin(i * 0.6), y + 0.223, 0.098 - 0.033 * abs(t)),
                (
                    x * 1.35 + 0.021,
                    y + 0.286 - 0.041 * abs(t) + 0.006 * cos(i * 0.8),
                    0.012,
                ),
                (
                    x * 1.51 + 0.019 * cos(i * 0.7),
                    y + 0.248 + 0.019 * sin(i * 0.9),
                    -0.129,
                ),
                (x * 1.77, y + 0.166, -0.193),
                (x * 1.3 + 0.058, y + 0.139 + 0.051 * cos(i), -0.293),
            ],
            [0.002, 0.012, 0.016, 0.013, 0.009, 0.00035],
            6,
        )
    likeness.diadem(h)
    h.jewel(0, y + 0.163, 0.107, 0.014, k.dark)


def grove(h, point):
    k = h.k
    y = k.head
    start = motion.mark(h)
    # Buttress roots meet the trunk at different heights behind the temples.
    for i in range(-7, 8):
        a = i * 0.165
        h.sweep(
            bark if i % 4 else grain,
            [
                (0.115 * sin(a), y + 0.009, -0.108 * cos(a)),
                (0.160 * sin(a + 0.037), y + 0.089, -0.149 * cos(a)),
                (0.162 * sin(a), y + 0.179, -0.167 * cos(a)),
                (
                    0.149 * sin(a * 1.29),
                    y + 0.243 + 0.032 * cos(i * 3),
                    -0.148 * cos(a),
                ),
                (0.151 * sin(a * 1.66), y + 0.32, -0.067 * cos(a)),
            ],
            [0.005, 0.019, 0.023, 0.017, 0.001],
            6,
            2,
        )
    for s in [-1, 1]:
        h.strands = set()
        # Knotted hollows around a pair of sap-lit eyes.
        h.ball("37211b", s * 0.056, y + 0.153, 0.132, 0.054, 0.031, 0.029, 16)
        # Gnarled growth rings close over the eye hollows. Turn the
        # outer grain towards the cheek rather than tracing concentric ovals.
        for ring in range(3):
            seam, weights = [], []
            for j in range(33):
                a = tau * j / 32
                twist = 0.0015 * sin(a * 3 + s) + 0.0008 * sin(7 * a + ring)
                x = (0.032 + ring * 0.008 + twist) * cos(a)
                height = (0.014 + ring * 0.004 + twist) * sin(a)
                seam.append(
                    (
                        s * (0.053 + x),
                        y + 0.151 + height + x * (0.06 + 0.05 * ring),
                        0.164
                        - 0.006 * ring
                        - 0.009 * cos(a) ** 2
                        - 0.005 * cos(a)
                        + twist,
                    )
                )
                weights.append(0.0029 + 0.0008 * ring + 0.0013 * sin(3 * a + s + ring))
            h.thread([grain, bark, grain][ring], seam, weights, 5)
        eye = motion.mark(h)
        h.ball("d7ac5c", s * 0.053, y + 0.151, 0.159, 0.028, 0.012, 0.009, 16)
        pupil = motion.mark(h)
        socket = wild_iris(
            h, s * 0.053, y + 0.151, 0.171, 0.015, 10,
            ("dad868", "95a438", "38482b"),
        )
        brow_start = motion.mark(h)
        # A raised knot on one side turns the gaze into a question.
        for i in range(4):
            arch = 0.004 * s + i * 0.012
            h.sweep(
                ("72422a", "975832", bark, "79472a")[i],
                [
                    (s * (0.009 + i * 0.003), y + 0.168 + i * 0.01, 0.154),
                    (s * 0.043, y + 0.182 + arch, 0.153 - 0.003 * i),
                    (s * 0.079, y + 0.193 + arch, 0.142 - 0.003 * i),
                    (s * 0.116, y + 0.212 + arch, 0.097),
                    (s * (0.144 - 0.006 * i), y + 0.302 + arch, 0.042),
                ],
                [0.007, 0.014, 0.017, 0.013, 0.0007],
                7,
                2,
            )
        motion.eyes(
            h, eye, y + 0.151, brow_start, motion.mark(h), (pupil, brow_start, 0.0046), socket,
            arch=0.0085, span=0.103,
        )
        wild_lids(h, s, (0.053, y + 0.151, 0.157), 0.011, 0.011, bark, eye, brow_start)
        # The temple roots grow from two uneven forks at the ear.
        for j in range(7):
            t = j / 6
            turn = 0.017 * sin(j * 3.4)
            h.sweep(
                grain if j in (2, 6) else bark,
                [
                    (s * 0.092, y + 0.067, -0.064 + t * 0.117),
                    (s * 0.14, y + 0.122 + turn, -0.092 + t * 0.168),
                    (s * 0.154, y + 0.179 + turn, -0.076 + t * 0.138),
                    (s * 0.149, y + 0.229, -0.059 + t * 0.125),
                    (s * 0.124, y + 0.282 + turn, -0.026 + t * 0.067),
                ],
                [0.005, 0.015, 0.017, 0.011, 0.001],
                6,
                2,
            )
        h.strands = {bark, grain}
        for j in range(3):
            h.sweep(
                [bark, grain, bark][j],
                [
                    (s * (0.008 + j * 0.005), y + 0.136 - 0.008 * j, 0.155),
                    (s * 0.051, y + 0.126 - 0.009 * j, 0.159 - 0.005 * j),
                    (s * 0.095, y + 0.139 - 0.012 * j, 0.144 - 0.009 * j),
                    (s * 0.124, y + 0.178 - 0.012 * j, 0.086),
                ],
                [0.002, 0.0055, 0.009, 0.001],
                6,
            )
        # The cheek buttresses wrap inwards under the smile line. Only
        # the inner roots reach the collar. The rest follow the jaw.
        for i in range(19):
            a = 0.31 + i * 0.146
            curl = sin(2.19 * i + 0.49 * s)
            reach = exp(-((i / 3.7) ** 2))
            twist = 0.11 * sin(1.7 * i + s)
            h.sweep(
                rng.choice([bark, k.skin, grain]),
                [
                    (s * 0.131 * sin(a + 0.19), y + 0.135 + 0.009 * curl, 0.153 * cos(a)),
                    (s * 0.145 * sin(a + 0.1 + twist), y + 0.094, 0.152 * cos(a)),
                    (s * 0.128 * sin(a - 0.036), y + 0.037, 0.148 * cos(a)),
                    (s * 0.114 * sin(a + twist), y - 0.024 - 0.059 * reach, 0.137 * cos(a) + 0.05 * reach),
                    (s * 0.066 * sin(a - twist), y - 0.059 - 0.115 * reach + 0.042 * curl, 0.129 * cos(a) + 0.092 * reach),
                ],
                [0.007, 0.021, 0.019, 0.011, 0.0006],
                6,
                2,
            )
        b = V((s * 0.118, y + 0.268, -0.01))
        for j in range(3):
            tip = b + V((s * (0.075 + 0.096 * j), 0.274 - 0.056 * j, -0.09 + j * 0.062))
            bend = b.lerp(tip, 0.56) + V((s * 0.037, -0.042, 0))
            h.sweep(bark, [b, bend, tip], [0.051, 0.029, 0.002], 8)
            h.vine(bend, tip, 1.15, 6)
            h.vine(bend, bend + V((s * 0.082, 0.109, 0.025)), 0.97, 4)
        for j in range(8):
            t = j / 8
            h.petal(
                (s * 0.021, y + 0.229, 0.064),
                (s * (0.089 + 0.144 * t), y + 0.416 - 0.163 * t, 0.073 - 0.131 * t),
                0.042,
                leaflight if j % 3 == 1 else k.main,
                gold if j % 2 else None,
            )
    for i in range(-3, 4):
        u = i / 3
        h.sweep(
            bark,
            [
                (u * 0.116, y + 0.18, -0.034),
                (u * 0.131, y + 0.293, -0.059),
                (u * 0.19, y + 0.397 + 0.07 * sin(i), -0.11),
            ],
            [0.033, 0.052, 0.007],
        )
    # A fluted burl grows from a broad base into a narrow bridge.
    def flute(p, angle, row):
        x, height, depth = p
        ripple = sin(7 * angle + row * 0.22) + 0.4 * cos(11 * angle)
        return x, height, depth + 0.0016 * ripple

    h.loft(
        "844d2c",
        [
            (0, y + 0.094, 0.154, 0.009, 0.014),
            (0, y + 0.099, 0.157, 0.021, 0.022),
            (0, y + 0.108, 0.162, 0.026, 0.029),
            (0.001, y + 0.117, 0.165, 0.021, 0.028),
            (0.002, y + 0.139, 0.157, 0.015, 0.024),
            (0, y + 0.167, 0.15, 0.013, 0.019),
            (0, y + 0.189, 0.149, 0.02, 0.014),
            (0, y + 0.213, 0.133, 0.011, 0.01),
        ],
        24,
        flute,
    )
    for s in (-1, 1):
        h.sweep(
            "693b23",
            [
                (s * 0.008, y + 0.155, 0.163),
                (s * 0.017, y + 0.124, 0.167),
                (s * 0.026, y + 0.11, 0.161),
                (s * 0.033, y + 0.093, 0.154),
                (s * 0.052, y + 0.071, 0.145),
            ],
            [0.003, 0.007, 0.011, 0.007, 0.001],
            7,
        )
        h.ball("341f19", s * 0.022, y + 0.101, 0.172, 0.006, 0.003, 0.003)
        # Split fibres fan back into the jaw above the mouth.
        for j in range(3):
            h.sweep(
                ("734125", "91562d", "643821")[j],
                [
                    (s * (0.004 + 0.009 * j), y + 0.105, 0.151),
                    (s * (0.009 + 0.01 * j), y + 0.085, 0.15),
                    (s * (0.022 + 0.009 * j), y + 0.076 + 0.002 * j, 0.149),
                    (s * (0.048 + 0.006 * j), y + 0.064 - 0.01 * j, 0.146),
                    (s * 0.051, y - 0.013 * j, 0.148),
                ],
                [0.008, 0.012, 0.009, 0.006, 0.0005],
                7,
                2,
            )
    for j in range(-4, 5):
        x = 0.02 * j
        h.sweep(
            grain if j % 3 == 0 else bark,
            [
                (x, y + 0.193, 0.145 - 0.036 * abs(j) / 4),
                (x * 1.09, y + 0.268 + 0.013 * sin(j), 0.129),
                (x * 0.91, y + 0.357 + 0.032 * cos(j), 0.052),
            ],
            [0.005, 0.014, 0.002],
            5,
        )
    lips = motion.mark(h)
    speech = motion.targets(h, "Speak")
    for dye, height, depth, radius in [
        ("72402b", 0.005, 0.15, 0.006),
        ("45271c", -0.007, 0.145, 0.009),
        ("281815", 0, 0.155, 0.0027),
    ]:
        first = motion.mark(h)
        h.sweep(
            dye,
            [
                (0.044 * t, y + 0.061 + height + 0.006 * t**2 + 0.002 * t, depth - 0.005 * t**2)
                for t in (-1, -0.55, 0, 0.55, 1)
            ],
            [0.0007, radius, radius, radius, 0.0007],
            7,
        )
        for i in range(first, motion.mark(h)):
            x, _, z = h.vertices[i] + h.pivot
            u = x / 0.044
            weight = max(0, 1 - u * u)
            if height == 0:
                seam = z - y - 0.061 - 0.006 * u**2 - 0.002 * u
                rise = 3.55 * seam - 0.0065
            else:
                rise = 0.003 if height > 0 else -0.016
            speech[i] = V((-x * 0.12, 0.001 if height <= 0 else 0, rise)) * weight
    motion.press(h, lips, y + 0.061)
    kin_detail.heartwood(h, start)
    h.jewel(0, y + 0.228, 0.159, 0.026, k.gem)


def coat(h):
    k = h.k
    w, d = k.width, k.depth
    main = k.main
    trim = k.trim
    heavy = k.heavy
    leaf = k.name == "mira"
    tree = k.name == "oren"
    ice = k.name == "vara"
    fish = k.name == "fenn"
    met = silver if ice or k.name == "brin" else gold
    pad = steel if k.name == "brin" else shade if k.name == "sol" else main
    # The cloth waist follows the torso contours. Hard outer panels float on top.
    rows = [
        (0.806, 0.97, 0.97),
        (0.867, 1.001, 1),
        (0.935, 0.95, 0.96),
        (0.997, 0.83, 0.9),
        (1.102, 0.75, 0.783),
        (1.242, 0.834, 0.867),
        (1.365, 0.98, 1.002),
        (1.422, 1, 0.95),
        (1.468, 0.944, 0.839),
        (1.519, 0.61, 0.65),
    ]
    h.loft(
        [deep, k.dark, main, main, k.dark, main, main, main, k.dark],
        [(0, y, 0, w * width, d * depth) for y, width, depth in rows],
        28,
    )

    def body(a, y, offset=0.005):
        width, depth = kit.profile(rows, y)
        return ((w * width + offset) * sin(a), y, (d * depth + offset) * cos(a))

    if heavy:
        for i in range(4):
            y = 1.037 + i * 0.057
            r = w * (0.794 + i * 0.025)
            t = d * (0.864 + i * 0.036)
            h.loft(
                [brass, pad, k.dark],
                [
                    (0, y, 0, r, t),
                    (0, y + 0.014, 0, r + 0.003, t + 0.003),
                    (0, y + 0.064, 0, r, t),
                    (0, y + 0.07, 0, r - 0.008, t - 0.005),
                ],
                26,
                lambda p, a, j: (p[0], p[1] - 0.024 * cos(a) ** 6, p[2]),
            )
        h.loft(
            [brass, pad, pad, pad, shade],
            [
                (0, 1.268, 0, w * 0.9, d * 0.967),
                (0, 1.283, 0, w * 0.928, d * 1.01),
                (0, 1.366, 0, w * 1.02, d * 1.073),
                (0, 1.413, 0, w * 1.026, d * 1.047),
                (0, 1.481, 0, w * 0.87, d * 0.85),
                (0, 1.507, 0, w * 0.626, d * 0.693),
            ],
            24,
            lambda p, a, j: (
                p[0],
                p[1] - 0.062 * max(0, cos(a)) ** 4 * (1 - j / 5),
                p[2],
            ),
        )
        h.studs(brass, 0, 1.42, 0, w * 1.027, d * 1.04, 0.0055, 13)
        for s in [-1, 1]:
            for j in range(3):
                h.thread(
                    met,
                    [
                        (s * 0.012, 1.366 - j * 0.046, d * 1.111),
                        (s * 0.089, 1.334 - j * 0.038, d * 0.997),
                        (s * 0.149, 1.398 - j * 0.048, d * 0.82),
                        (s * 0.195, 1.428 - j * 0.043, d * 0.571),
                    ],
                    [0.004, 0.012, 0.007, 0.001],
                )
    elif tree:
        for i in range(26):
            a = i * tau / 26
            h.sweep(
                rng.choice([bark, grain, k.skin]),
                [
                    body(a + 0.162 * sin(t * 7 + a * 2), 0.815 + t * 0.651, 0.001)
                    for t in [0, 0.194, 0.391, 0.634, 0.856, 1]
                ],
                [0.011, 0.026, 0.018, 0.034, 0.038, 0.011],
                7,
                2,
            )
        for s in [-1, 1]:
            for j in range(6):
                h.petal(
                    body(s * 0.15, 1.23 + 0.025 * j, 0.033),
                    body(s * (0.53 + 0.121 * j), 1.273 + 0.032 * j, 0.031),
                    0.045,
                    [main, trim, k.dark][j % 3],
                    bark,
                )
    else:
        # Bias-cut lapels meeting the belt. Individual stitches are modeled.
        for s in [-1, 1]:
            stripe = [
                body(s * (0.68 - 0.633 * i / 13), 1.477 - 0.0299 * i, 0.017)
                for i in range(14)
            ]
            h.thread(trim, stripe, [0.029 - 0.0008 * i for i in range(14)], 8)
            h.thread(met, [(x + s * 0.017, y, z + 0.017) for x, y, z in stripe], 0.004)
            h.thread(
                k.dark, [(x - s * 0.018, y, z + 0.017) for x, y, z in stripe], 0.005
            )
            for i in range(1, 13, 2):
                x, y, z = stripe[i]
                h.ball(met, x, y, z + 0.029, 0.005, 0.006, 0.006, 6)
        if k.name == "kest":
            # A buckled cross-body strap.
            h.thread(
                hide,
                [body(-0.937 + 0.157 * i, 1.468 - i * 0.032, 0.045) for i in range(12)],
                0.028,
                8,
            )
            for i in [2, 4, 8, 10]:
                x, y, z = body(-0.937 + 0.157 * i, 1.468 - i * 0.032, 0.068)
                h.ball(gold, x, y, z, 0.012, 0.012, 0.009, 7)
    # A connected scarf profile avoids coincident faces at the folds.
    profile = [
        (1.434, 0.656, 0.892),
        (1.452, 0.905, 1.15),
        (1.467, 0.9, 1.15),
        (1.482, 0.825, 1.045),
        (1.49, 0.802, 1.03),
        (1.508, 0.739, 0.994),
        (1.519, 0.699, 0.905),
        (1.533, 0.679, 0.874),
        (1.552, 0.535, 0.637),
    ]
    h.loft(
        [k.dark, trim, trim, met, main, main, k.dark, trim],
        [(0, y, 0, w * u, d * v) for y, u, v in profile],
        32,
        lambda p, a, i: (p[0], p[1] - 0.016 * cos(a) + 0.007 * sin(2 * a), p[2]),
    )
    medallion(h, V((0, 1.367, d + (0.041 if tree else 0.018))))
    h.loft(
        [brass, hide, k.dark, russet, brass],
        [
            (0, y, 0, w * r, d * r * 1.094)
            for y, r in [
                (0.974, 0.881),
                (0.984, 0.893),
                (0.997, 0.891),
                (1.034, 0.885),
                (1.045, 0.88),
                (1.051, 0.87),
            ]
        ],
        24,
    )
    h.studs(met, 0, 1.018, 0, w * 0.889, d * 0.973, 0.006, 11)
    h.jewel(0, 1.012, d * 0.998, 0.031, k.gem)
    if fish:
        # Guildspeople carry stoppered coral-glass flasks.
        for s in [-1, 1]:
            for j in range(2):
                x = s * (0.117 + 0.046 * j)
                z = 0.094 - 0.036 * j
                h.ball(k.gem if j else k.dark, x, 0.951, z, 0.026, 0.041, 0.028)
                h.thread(brass, [(x, 0.978, z), (x, 1.012, z)], 0.013)
                h.trim(ivory, x, 0.965, z, 0.026, 0.026, 0.003, 10)
        return
    if tree:
        for s in [-1, 1]:
            h.vine((s * 0.11, 1.02, 0.161), (s * 0.204, 0.728, 0.12), 1.23, 8)
        return
    for s in [-1, 1]:
        # Saddle-length split riding coat. The cutaway clears the forward knee.
        length = {
            "mira": 0.535,
            "vara": 0.39,
            "brin": 0.238,
            "kest": 0.316,
            "sol": 0.47,
        }[k.name]

        def panel(u, t, s=s, length=length):
            a = s * (0.073 + 1.57 * u + 0.29 * t)
            return (
                sin(a) * (w * (0.89 + 0.272 * t)),
                0.986 - t * (length - 0.154 * u + 0.022 * sin(7 * u)),
                cos(a) * (d * (0.989 + 0.385 * t) + 0.012 * sin(18 * u + 4 * t)),
            )

        for j in range(12):
            for i in range(12):
                u, t = i / 12, j / 12
                fabric = (
                    trim
                    if i in (0, 11) or j == 11
                    else k.dark if i in (1, 10) or j == 10 else main
                )
                h.face(
                    fabric,
                    panel(u, t),
                    panel(u + 1 / 12, t),
                    panel(u + 1 / 12, t + 1 / 12),
                    panel(u, t + 1 / 12),
                )
        for u in [0.046, 0.931]:
            h.thread(met, [panel(u, i / 12) for i in range(13)], 0.0035)
        if leaf:
            for j in range(4):
                h.petal(
                    panel(0.25, 0.5 + 0.09 * j),
                    panel(0.44, 0.31 + 0.1 * j),
                    0.016,
                    trim,
                    met,
                )
        elif ice:
            h.thread(
                silver,
                [
                    panel(0.3, 0.68),
                    panel(0.51, 0.37),
                    panel(0.38, 0.66),
                    panel(0.472, 0.649),
                    panel(0.239, 0.893),
                ],
                0.005,
            )
        # Leather pouch and button.
        x = s * w * 0.902
        h.loft(
            [hide, russet, hide, edge],
            [
                (x, y, 0.048, r, 0.052)
                for y, r in [
                    (0.891, 0.032),
                    (0.905, 0.044),
                    (0.972, 0.048),
                    (1.015, 0.048),
                    (1.023, 0.041),
                ]
            ],
            9,
        )
        h.ball(gold, x, 0.963, 0.101, 0.009, 0.011, 0.006)


def medallion(h, p):
    k = h.k
    n = {"mira": 5, "kest": 3, "brin": 4, "fenn": 6, "sol": 9, "vara": 6, "oren": 8}[
        k.name
    ]
    for i in range(n):
        a = i * tau / n
        d = V((sin(a), cos(a), 0))
        h.petal(
            p + d * 0.02,
            p + d * (0.085 if i % 2 == 0 else 0.065),
            0.014,
            k.trim if i % 2 else gold,
            silver if k.name == "vara" else None,
            curve=0.008,
        )
    h.jewel(*p, 0.031, k.gem)


def mantle(root):
    k = root.k
    h = Part(k, "Mantle", (0, 1.5, -0.15) if k.tall else (0, 1.51, -0.117), root)
    if k.name in ("kest", "fenn", "oren"):
        for s in [-1, 1]:
            if k.name == "kest":
                for row in range(3):
                    for i in range(12):
                        u = i / 11
                        p = (
                            s * (0.065 + 0.115 * u),
                            1.49 - 0.123 * row,
                            -0.122 - 0.071 * row,
                        )
                        tip = (
                            s * (0.107 + 0.294 * u),
                            0.304 + 0.54 * u + 0.159 * row,
                            -0.588 + 0.224 * u - 0.04 * row,
                        )
                        h.petal(
                            p,
                            tip,
                            0.048,
                            [k.dark, k.main, k.hair][row],
                            k.trim if i % 2 else edge,
                            -front,
                            0.05,
                        )
            elif k.name == "fenn":
                for i in range(8):
                    h.petal(
                        (s * 0.046, 1.443, -0.112),
                        (s * (0.086 + 0.033 * i), 0.823 + 0.074 * i, -0.421),
                        0.039,
                        k.dark if i % 3 == 0 else k.trim,
                        k.gem,
                        -front,
                        0.077,
                    )
            else:
                for j in range(5):
                    h.vine(
                        (s * 0.119, 1.494, -0.14),
                        (
                            s * (0.086 + 0.067 * j),
                            0.601 + 0.097 * j,
                            -0.461 + 0.037 * j,
                        ),
                        1.55,
                        11,
                    )
        return
    length = {"mira": 1.114, "vara": 1.195, "sol": 1.242, "brin": 0.771}[k.name]

    def fold(u, t, extra=0):
        ripple = sin(13 * u + 1.5 * t) + 0.54 * sin(22 * u - 1.83 * t)
        edge_cut = 0.074 * cos(11 * u) if k.elf else 0.042 * cos(5 * u)
        return (
            (0.176 + 0.19 * t) * u + 0.06 * t * t,
            1.511 - length * t + (0.128 * u * u + edge_cut) * t * t,
            -0.133 - 0.457 * t + 0.063 * u * u + ripple * (0.008 + 0.023 * t) - extra,
        )

    for i in range(34):
        for j in range(18):
            u, t = i / 17 - 1, j / 18
            mat = (
                k.trim
                if i in (0, 33) or j == 17
                else k.dark if i in (1, 32) or j == 16 else k.main
            )
            h.face(
                mat,
                fold(u, t),
                fold(u + 1 / 17, t),
                fold(u + 1 / 17, t + 1 / 18),
                fold(u, t + 1 / 18),
            )
    for s in [-1, 1]:
        h.thread(
            silver if k.name == "vara" else gold,
            [fold(s * 0.861, t / 18, 0.006) for t in range(17)],
            0.004,
        )
    n = {"mira": 5, "vara": 6, "sol": 9, "brin": 4}[k.name]
    for i in range(n):
        a = i * tau / n
        h.thread(
            gold if k.heavy else k.trim,
            [
                fold(0.489 * sin(a) * t, 0.451 + 0.142 * cos(a) * t, 0.008)
                for t in [0, 0.35, 0.61, 0.88, 1]
            ],
            [0.002, 0.012, 0.019, 0.01, 0.001],
        )
    h.thread(
        brass,
        [
            fold(0.572 * sin(t * tau / 39), 0.451 + 0.164 * cos(t * tau / 39), 0.011)
            for t in range(40)
        ],
        0.005,
    )


def shoulders(h, x, y, s):
    k = h.k
    w = (0.14 if k.heavy else 0.118) * k.hand
    h.ball(k.main, x, y - 0.017, 0, w, w * 0.968, w * 1.08, 16)
    if k.heavy:
        for i in range(3):
            r = w * (0.877 + i * 0.084)
            j = y - 0.136 + i * 0.06
            h.loft(
                [brass, steel if k.name == "brin" else shade, k.dark, k.trim],
                [
                    (x, j, 0, r, r * 1.043),
                    (x, j + 0.011, 0, r * 1.035, r * 1.078),
                    (x, j + 0.082, 0, r * 0.91, r * 0.966),
                    (x, j + 0.121, 0, r * 0.666, r * 0.726),
                    (x, j + 0.129, 0, r * 0.527, r * 0.6),
                ],
                16,
                lambda p, a, i: (p[0], p[1] - 0.052 * sin(a) * s, p[2]),
            )
            h.studs(gold, x, j + 0.03, 0, r, r * 1.043, 0.006, 6)
        h.jewel(x + s * 0.014, y + 0.031, w * 1.034, 0.022, k.gem)
        if k.name == "sol":
            for j in range(3):
                h.sweep(
                    gold,
                    [
                        (x + 0.049 * s, y + 0.043, 0.067 * j - 0.067),
                        (x + 0.108 * s, y + 0.082, 0.061 * j - 0.063),
                        (
                            x + 0.176 * s,
                            y + 0.117 + 0.043 * sin(j * pi / 2),
                            0.058 * j - 0.071,
                        ),
                    ],
                    [0.028, 0.018, 0.001],
                )
    elif k.name == "oren":
        for j in range(14):
            a = tau * j / 14
            v = V((sin(a), 0, cos(a)))
            base = V((x, y + 0.127, 0))
            h.petal(
                base + v * 0.023,
                base + v * (w * 1.34) - up * (0.207 + 0.039 * sin(3 * a)),
                0.047,
                k.trim if j % 3 else k.main,
                grain,
                v,
                0.078,
            )
        for j in range(8):
            a = j * tau / 8
            h.vine(
                (x, y, 0),
                (
                    x + s * (0.135 + 0.076 * sin(a)),
                    y + 0.161 + 0.076 * cos(a),
                    0.14 * sin(a),
                ),
                1.4,
                5,
            )
    else:
        for j in range(12):
            a = tau * j / 12
            v = V((sin(a), 0, cos(a)))
            base = V((x, y + 0.101, 0))
            tip = base + v * w * 1.311 - up * (0.228 + 0.042 * sin(3 * a))
            h.petal(
                base + v * 0.034,
                tip,
                0.042,
                k.main if j % 2 else k.trim,
                gold if j % 2 else None,
                v,
                0.061,
            )
        h.trim(gold, x, y - 0.021, 0, w * 1.336, w * 1.336, 0.005)
        if k.name == "vara":
            for i in range(20):
                a = tau * i / 20
                h.ball(
                    k.hair,
                    x + 0.086 * sin(a),
                    y + 0.061 + 0.017 * cos(i),
                    0.079 * cos(a),
                    0.043,
                    0.039,
                    0.038,
                    7,
                )


def arms(root, s, side):
    k = root.k
    x = k.shoulder * s
    y = 1.429 if k.tall else 1.428
    elbow = y - (0.306 if k.tall else 0.300)
    ex = x * (1.18 if k.tall else 1.22)
    ez = 0 if k.tall else -0.021
    a = Part(k, "Glove" + side, (x, y, 0), root)
    size = k.hand
    tree = k.name == "oren"
    bird = k.name == "kest"
    fish = k.name == "fenn"
    main = bark if tree else k.main
    a.loft(
        [deep, main, main, main, k.dark],
        [
            (ex, elbow - 0.055, ez, 0.06 * size, 0.059 * size),
            (ex, elbow + 0.008, ez, 0.069 * size, 0.067 * size),
            (ex, elbow + 0.061, ez, 0.065 * size, 0.069 * size),
            (0.5 * (x + ex), y - 0.17, 0, 0.084 * size, 0.091 * size),
            (x, y - 0.086, 0, 0.086 * size, 0.087 * size),
            (x, y + 0.053, 0, 0.066 * size, 0.081 * size),
        ],
    )
    shoulders(a, x, y, s)
    a.ball(
        shade if k.heavy else main,
        ex,
        elbow,
        ez,
        0.071 * size,
        0.077 * size,
        0.075 * size,
    )
    if tree:
        for j in range(9):
            t = j * tau / 9
            a.sweep(
                grain if j % 3 == 0 else bark,
                [
                    (x + 0.067 * sin(t), y, 0.067 * cos(t)),
                    (x + 0.103 * sin(t + 0.4), y - 0.14, 0.091 * cos(t + 0.4)),
                    (ex + 0.072 * sin(t + 0.7), elbow, 0.073 * cos(t + 0.7)),
                ],
                [0.027, 0.022, 0.013],
            )
    else:
        a.trim(brass, ex, elbow + 0.081, ez, 0.074 * size, 0.078 * size, 0.009)
    wrist = Part(k, "Wrist" + side, (ex, elbow, ez), a)

    def at(u, v, w):
        return ex + s * u, elbow + v, ez + w

    plate = (
        steel
        if k.name == "brin"
        else shade if k.name == "sol" else main if tree or fish else hide
    )
    wrist.loft(
        [deep, plate, plate, k.dark],
        [
            (
                ex + s * 0.072 * t,
                elbow - t,
                ez + 0.409 * t,
                r * size,
                (r + 0.004) * size,
            )
            for t, r in [
                (0.3, 0.043),
                (0.235, 0.061),
                (0.133, 0.074),
                (0.063, 0.076),
                (-0.03, 0.053),
            ]
        ],
    )
    for j, t in enumerate([0.081, 0.21, 0.241]):
        r = (0.093 - 0.124 * t) * size
        wrist.loft(
            [brass, k.trim, gold],
            [
                (
                    ex + s * 0.071 * t,
                    elbow - t + v,
                    ez + 0.409 * t,
                    r + q,
                    r + q + 0.002,
                )
                for v, q in [(-0.014, 0), (-0.008, 0.004), (0.008, 0.004), (0.014, 0)]
            ],
        )
    wrist.jewel(*at(0.009, -0.14, 0.063 + 0.074 * size), 0.019, k.gem)
    if bird or fish or tree:
        for j in range(5):
            t = 0.04 * (j - 2)
            wrist.petal(
                at(0.057, -0.178, t + 0.069),
                at(0.148 + 0.053 * cos(35 * t), 0.061, t - 0.033),
                0.028,
                main if j % 2 else k.trim,
                k.gem if j == 2 else None,
                right * s,
            )
    # All grips use the same centre local to the elbow node, including the
    # treant's long knuckles and the merfolk's webbing.
    glove = k.skin if fish else bark if tree else edge if bird else hide
    motion.fingers(
        wrist,
        s,
        size,
        glove,
        glove,
        k.trim if fish else grain if tree else russet,
        ink if bird or tree else None,
        web_rng=kit.rng if fish else None,
    )


def legs(h, s, side):
    k = h.k
    tree = k.name == "oren"
    bird = k.name == "kest"
    x = s * (0.134 if tree else 0.102)
    hip = 0.892 if tree else 0.885
    knee = hip - (0.425 if tree else 0.413)
    z = 0.014 if tree else 0.021
    pant = bark if tree else k.dark
    plate = (
        bark
        if tree
        else steel if k.name == "brin" else shade if k.name == "sol" else hide
    )
    w = 1.06 if tree else 1 if k.heavy else 0.862
    leg = Part(k, "Thigh" + side, (x, hip, 0), h)
    leg.loft(
        [deep, pant, pant, pant, deep],
        [
            (x, y, d, r * w, r * 1.104 * w)
            for y, d, r in [
                (knee - 0.039, z, 0.054),
                (knee + 0.037, z, 0.068),
                (knee + 0.104, 0.017, 0.075),
                (0.735, 0.002, 0.094),
                (0.844, 0, 0.102),
                (hip + 0.057, 0, 0.091),
            ]
        ],
    )
    if k.heavy:
        for i in range(3):
            y = hip - 0.201 + 0.059 * i
            leg.loft(
                [brass, plate, k.main],
                [
                    (x, y + t, 0, r, r * 1.074)
                    for t, r in [
                        (0, 0.107),
                        (0.009, 0.11),
                        (0.066, 0.105),
                        (0.071, 0.102),
                    ]
                ],
                16,
                lambda p, a, j: (
                    p[0],
                    p[1] - 0.025 * cos(a) - 0.018 * s * sin(a),
                    p[2],
                ),
            )
            leg.ball(gold, x + s * 0.085, y + 0.016, 0.073, 0.007, 0.008, 0.007, 6)
    boot = Part(k, "Boot" + side, (x, knee, z), leg)
    if tree:
        boot.loft(
            [deep, bark, grain, bark, bark],
            [
                (x, y, d, r, r)
                for y, d, r in [
                    (0.004, 0.05, 0.088),
                    (0.053, 0.049, 0.091),
                    (0.115, 0.024, 0.073),
                    (0.232, 0, 0.063),
                    (0.344, -0.012, 0.081),
                    (knee + 0.042, 0.01, 0.069),
                ]
            ],
        )
        for i in range(10):
            a = i * tau / 10
            col = [bark, grain, k.skin][i % 3]
            leg.sweep(
                col,
                [
                    (x + 0.061 * sin(a), knee, z + 0.063 * cos(a)),
                    (x + 0.082 * sin(a + 0.55), 0.66, 0.081 * cos(a + 0.55)),
                    (x + 0.107 * sin(a + 0.79), hip, 0.11 * cos(a + 0.79)),
                ],
                [0.021, 0.024, 0.016],
            )
            boot.sweep(
                col,
                [
                    (x + 0.071 * sin(a), knee + 0.023, 0.021 + 0.071 * cos(a)),
                    (x + 0.083 * sin(a + 0.61), 0.338, 0.084 * cos(a + 0.61)),
                    (x + 0.063 * sin(a + 0.92), 0.174, 0.067 * cos(a + 0.92)),
                    (x + 0.075 * sin(a), 0.062, 0.069 + 0.103 * cos(a)),
                    (x + 0.101 * sin(a), 0.014, 0.075 + 0.143 * cos(a)),
                ],
                [0.019, 0.025, 0.022, 0.03, 0.006],
            )
        boot.vine((x + 0.073 * s, 0.38, 0.039), (x + 0.083 * s, 0.15, 0.029), 0.69, 6)
    elif bird:
        boot.loft(
            [edge, brass, hide, pant, pant],
            [
                (x, y, d, r, r)
                for y, d, r in [
                    (0.032, 0.036, 0.044),
                    (0.127, 0, 0.043),
                    (0.194, 0, 0.038),
                    (0.241, -0.009, 0.068),
                    (0.323, -0.014, 0.073),
                    (knee + 0.031, 0.016, 0.061),
                ]
            ],
        )
        for i in [-1, 0, 1]:
            u = x + i * 0.084
            boot.sweep(
                edge,
                [
                    (x, 0.074, 0.014),
                    (x + 0.031 * i, 0.047, 0.082),
                    (u, 0.031, 0.152 - 0.021 * abs(i)),
                ],
                [0.037, 0.024, 0.012],
                7,
            )
            boot.thread(
                deep,
                [
                    (u, 0.034, 0.14 - 0.021 * abs(i)),
                    (u, 0.028, 0.168 - 0.021 * abs(i)),
                    (u, 0.005, 0.176 - 0.021 * abs(i)),
                ],
                [0.016, 0.013, 0.003],
            )
        boot.sweep(
            edge,
            [(x, 0.083, -0.005), (x, 0.037, -0.051), (x, 0.012, -0.097)],
            [0.031, 0.022, 0.002],
        )
        for j in range(5):
            boot.trim(
                brass, x, 0.081 + j * 0.018, 0.013 - 0.003 * j, 0.042, 0.043, 0.004
            )
    else:
        boot.loft(
            [deep, hide, hide, russet, hide, plate, hide],
            [
                (x, y, d, r * w, b * w)
                for y, d, r, b in [
                    (0.004, 0.069, 0.073, 0.144),
                    (0.028, 0.07, 0.076, 0.149),
                    (0.055, 0.069, 0.079, 0.146),
                    (0.088, 0.048, 0.073, 0.115),
                    (0.14, 0.009, 0.063, 0.08),
                    (0.224, 0.001, 0.064, 0.073),
                    (0.338, -0.008, 0.081, 0.089),
                    (knee + 0.02, 0, 0.072, 0.081),
                ]
            ],
        )
        boot.loft(
            [brass, plate, shade],
            [
                (x, y, d, r * w, l * w)
                for y, d, r, l in [
                    (0.031, 0.15, 0.074, 0.077),
                    (0.037, 0.15, 0.077, 0.077),
                    (0.068, 0.139, 0.073, 0.076),
                    (0.086, 0.121, 0.057, 0.058),
                ]
            ],
        )
        for y in [0.134, 0.159, 0.324, knee - 0.074]:
            r = (0.076 if y < 0.22 else 0.087) * w
            boot.loft(
                [russet, hide],
                [
                    (x, y, 0, r, r + 0.008),
                    (x, y + 0.006, 0, r + 0.002, r + 0.012),
                    (x, y + 0.021, 0, r, r + 0.008),
                ],
            )
            boot.ball(brass, x + s * r, y + 0.011, 0.021, 0.008, 0.014, 0.017)
        boot.thread(
            silver if k.name == "vara" else gold,
            [(x, 0.18, 0.077 * w), (x, 0.26, 0.086 * w), (x, knee - 0.052, 0.097 * w)],
            [0.005, 0.011, 0.005],
        )
    boot.ball(plate, x, knee, 0.079 * w, 0.081 * w, 0.079 * w, 0.062 * w, 12)
    boot.jewel(x, knee + 0.006, 0.138 * w, 0.023 * w, k.gem)


def tail(h):
    k = h.k
    tail = Part(k, "Tail", (0, 0.82, 0), h)
    fluke = Part(k, "Fluke", (0, 0.234, -0.628), tail)
    # Parallel elliptical sections turn from hips to the horizontal peduncle.
    path = [
        (0.85, 0, 0.172),
        (0.749, -0.016, 0.179),
        (0.661, -0.026, 0.163),
        (0.557, -0.042, 0.143),
        (0.451, -0.068, 0.122),
        (0.364, -0.133, 0.107),
        (0.296, -0.216, 0.084),
        (0.258, -0.327, 0.061),
        (0.235, -0.441, 0.047),
        (0.233, -0.562, 0.044),
        (0.234, -0.67, 0.049),
    ]

    def section(i, a, scale=1):
        y, z, r = path[i]
        axis = V((0, y, z))
        before = path[max(0, i - 1)]
        after = path[min(len(path) - 1, i + 1)]
        normal = V((0, after[1] - before[1], before[0] - after[0])).normalized()
        return axis + (right * sin(a) + normal * cos(a) * 0.849) * r * scale

    for i in range(10):
        for j in range(26):
            a = tau * j / 26
            b = tau * (j + 1) / 26
            c = k.main if cos(a) < 0.35 else k.trim if cos(a) < 0.82 else k.skin
            tail.face(
                c, section(i, a), section(i + 1, a), section(i + 1, b), section(i, b)
            )
    for i in range(6):
        for j in range(22):
            a = tau * (j + 0.5 * (i % 2)) / 22
            p = section(i, a, 1.012)
            q = section(i + 1, a, 1.05)
            n = (p - V((0, *path[i][:2]))).normalized()
            tail.petal(
                p, q, path[i][2] * 0.136, k.trim if j % 4 else k.gem, None, n, 0.004
            )
    fluke.ball(k.main, 0, 0.234, -0.636, 0.063, 0.058, 0.096)
    for s in [-1, 1]:
        for j in range(7):
            tail.petal(
                (s * 0.101, 0.608 - 0.042 * j, -0.051 - 0.012 * j),
                (s * (0.207 + 0.037 * cos(j)), 0.283 - 0.024 * j, -0.224),
                0.023,
                k.trim if j % 2 else k.dark,
                k.gem,
                right * s,
            )
        tips = []
        base = V((s * 0.009, 0.231, -0.6))
        for j in range(10):
            t = j / 9
            tip = V(
                (
                    s * (0.317 - 0.292 * t),
                    0.42 - 0.159 * t + 0.028 * sin(pi * t),
                    -0.925 + 0.105 * sin(t * pi) + 0.073 * t,
                )
            )
            bend = base.lerp(tip, 0.49) + V((s * 0.052, -0.021, 0))
            fluke.sweep(
                k.gem if j in [0, 9] else k.trim,
                [base, bend, tip],
                [0.014, 0.009, 0.001],
                5,
            )
            if tips:
                previous, last = tips[-1]
                fluke.face(k.main, base, bend, previous)
                fluke.face(
                    k.dark if j in [2, 3, 9] else k.trim, bend, tip, last, previous
                )
            tips.append((bend, tip))


def build(k):
    kit.rng.seed(15 + sum(map(ord, k.name)))
    rng.seed(56 + sum(map(ord, k.name)))
    setup_materials(k)
    h = Part(k, "Traveler", (0, 0, 0))
    sculpt(h)
    coat(h)
    mantle(h)
    for s, side in [(-1, "L"), (1, "R")]:
        arms(h, s, side)
        if k.name != "fenn":
            legs(h, s, side)
    if k.name == "fenn":
        tail(h)
    for obj in kit.parts:
        obj.build()
    print(k.name, sum(len(p.vertices) for p in kit.parts), "vertices")
    bpy.ops.export_scene.gltf(
        filepath=str(kit.OUT / (k.name + ".glb")),
        export_format="GLB",
        export_yup=True,
        export_animations=False,
        export_vertex_color="ACTIVE",
        export_try_sparse_sk=True,
    )
    bpy.ops.object.select_all(action="SELECT")
    bpy.ops.object.delete()
    kit.parts.clear()


if __name__ == "__main__":
    bpy.ops.wm.read_factory_settings(use_empty=True)
    selected = os.environ.get("KIN_ONLY", "")
    for lineage in kin:
        if not selected or lineage.name in selected.split(","):
            build(lineage)

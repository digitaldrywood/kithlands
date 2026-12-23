"""Shared sculpture in local head coordinates, before the race-specific warp.

Front faces point towards +Z. Height is measured from the chin. The eyelids
and brows export with separate expression keys on the existing rig.
"""

from math import cos, exp, pi, sin, tau
from random import Random

import facial_motion as motion


def planes(x, y):
    """Bridge, cheekbone, philtrum and jaw all share the skull's normals."""
    x = abs(x)

    def pad(u, v, w, d):
        return exp(-(((x - u) / w) ** 2) - ((y - v) / d) ** 2)

    return (
        # Broad malar fat pad above the hollow of the cheek, narrowing
        # towards the ridge between the outer canthus and the temple.
        0.0084 * pad(0.044, 0.089, 0.033, 0.028)
        + 0.0039 * pad(0.064, 0.093, 0.024, 0.021)
        - 0.0031 * pad(0.057, 0.056, 0.023, 0.022)
        - 0.0091 * pad(0.035, 0.119, 0.028, 0.018)
        + 0.0037 * pad(0.032, 0.109, 0.022, 0.011)
        - 0.0012 * pad(0.026, 0.102, 0.016, 0.006)
        + 0.0072 * pad(0.026, 0.14, 0.033, 0.018)
        - 0.0024 * pad(0.066, 0.125, 0.017, 0.014)
        # Radix, nasal bridge, rounded tip, septum and paired wings.
        + 0.017 * pad(0, 0.109, 0.012, 0.034)
        + 0.0175 * pad(0, 0.091, 0.0126, 0.012)
        + 0.008 * pad(0, 0.081, 0.0055, 0.006)
        + 0.0135 * pad(0.0145, 0.086, 0.0076, 0.0077)
        - 0.0025 * pad(0.0225, 0.086, 0.004, 0.007)
        + 0.012 * pad(0, 0.057, 0.041, 0.024)
        + 0.0019 * pad(0.0055, 0.07, 0.004, 0.009)
        - 0.0019 * pad(0, 0.068, 0.004, 0.007)
        - 0.0015 * pad(0.024 + (0.077 - y) * 0.55, 0.068, 0.0065, 0.016)
        + 0.0041 * pad(0.011, 0.049, 0.017, 0.01)
        - 0.0028 * pad(0.004, 0.036, 0.021, 0.006)
        + 0.0087 * pad(0, 0.021, 0.028, 0.016)
    )


def complexions(mesh, start, floor, dx=1.0, dy=1.0, warm=True):
    """Bake restrained color zones and occlusion into the continuous head."""
    for i in range(start, len(mesh.vertices)):
        x, depth, h = mesh.vertices[i] + mesh.pivot
        if depth > 0:
            continue
        u = abs(x / dx)
        v = (h - floor) / dy

        def wash(a, b, w, d, u=u, v=v):
            return exp(-(((u - a) / w) ** 2) - ((v - b) / d) ** 2)

        r, g, b, a = mesh.colors[i]
        orbit = wash(0.035, 0.119, 0.026, 0.013)
        lip = wash(0, 0.041, 0.024, 0.008)
        hollow = wash(0.059, 0.059, 0.02, 0.017)
        nose = wash(0.011, 0.082, 0.012, 0.005)
        temple = wash(0.083, 0.139, 0.013, 0.038)
        occlusion = (
            1.0
            - 0.64 * orbit
            - 0.23 * lip
            - 0.098 * hollow
            - 0.35 * nose
            - 0.26 * temple
            - 0.28 * wash(0.062, 0.019, 0.044, 0.029)
            - 0.21 * wash(0.02, 0.183, 0.075, 0.028)
            - 0.31 * wash(0.031, 0.054, 0.007, 0.005)
            - 0.13 * wash(0.022, 0.104, 0.018, 0.004)
            - 0.09 * wash(0.014, 0.062, 0.019, 0.007)
            - 0.13 * wash(0.024 + (0.077 - v) * 0.55, 0.068, 0.005, 0.013)
        )
        # Soft suborbital shadow, warm cheek planes, and uneven pigmentation.
        under_eye = wash(0.037, 0.104, 0.019, 0.005)
        occlusion *= (
            1 - 0.14 * under_eye + 0.019 * sin(x * 839) * cos(v * 527 + depth * 394)
        )
        if warm:
            flush = 0.068 * wash(0.015, 0.086, 0.021, 0.013) + 0.084 * wash(
                0.048, 0.092, 0.02, 0.021
            )
            r *= 1.0 + flush
            g *= 1.0 - flush * 0.69
            b *= 1.0 - flush * 0.51
        mesh.colors[i] = (r * occlusion, g * occlusion, b * occlusion, a)


def stroke(h, shade, point, controls, width, samples=14):
    """Sample on the curved face, so sparse guides never cut through the skin."""
    points = []
    sizes = []
    for i in range(samples + 1):
        t = i / samples
        f = t * (len(controls) - 1)
        j = min(int(f), len(controls) - 2)
        k = f - j
        x, y, d = [a * (1 - k) + b * k for a, b in zip(controls[j], controls[j + 1])]
        points.append(point(x, y, d))
        sizes.append(width * (0.08 + 0.92 * sin(pi * t) ** 0.53))
    h.thread(shade, points, sizes, 5)


def eyes(h, point, side, kind, skin, brow, iris):
    """Sclera is a curved patch. The iris is set into it behind the lid margins."""
    s = side
    big = kind in ("sol", "brin")
    light = kind in ("mira", "vara", "fenn")
    fire = kind == "rook"
    y0 = 0.119
    rise = {
        "mira": 0.0034,
        "vara": 0.004,
        "fenn": 0.004,
        "sol": 0.002,
        "brin": 0.0024,
    }.get(kind, 0.0018)
    opening = 0.00598 if light else 0.00512 if big else 0.00555
    opening += {"mira": 0.0012, "vara": 0.00091, "brin": 0.0012, "sol": 0.0014}.get(
        kind, 0.00073
    )
    start = 0.0178 if not big else 0.0163
    span = 0.0326 if light else 0.0317
    span += {"mira": 0.0026, "vara": 0.002, "brin": 0.0011, "sol": 0.003}.get(
        kind, 0.0016
    )
    center = start + span * 0.512

    def base(t):
        return y0 + rise * t - 0.00035 * cos(pi * t)

    def line(t, r):
        edge = 0 if t in (0, 1) else sin(pi * t) ** 0.8
        y = base(t) + r * (opening if r >= 0 else 0.00444) * edge
        z = 0.0011 + edge * (0.0038 + 0.0018 * (1.0 - r * r))
        return point(s * (start + span * t), y, z)

    # Upper lid and its fold stay on the face as the eye closes.
    fold = {
        "alden": "79452e",
        "rook": "1b1824",
        "brin": "83402b",
        "sol": "423453",
        "mira": "905042",
        "fenn": "1b595f",
        "vara": "503e69",
    }[kind]
    # Each lid is a sloping surface, rounded towards the wet edge and
    # feathered back into the orbital plane where it meets the skin.
    crease = []
    previous = None
    folds = {}
    first_lid = motion.mark(h)
    for i in range(17):
        t = i / 16
        x = s * (start + span * t)
        y = base(t)
        r = max(0.006, sin(pi * t) ** 0.76)
        arch = opening * (1.05 - 0.1 * t)
        band = [
            point(x, y + offset * r, d * r + 0.001)
            for offset, d in [
                (-0.011, -0.0017),
                (-0.0064, 0.0037),
                (-0.004, 0.0046),
                (arch * 0.84, 0.0056),
                (arch + 0.0016, 0.005),
                (arch + 0.0045, 0.0019),
                (arch + 0.007, -0.0018),
            ]
        ]
        # The upper fold unrolls farther than the lower one. Anchor both
        # corners and join the margins below the iris on the curved socket.
        for p, (height, depth) in zip(
            band,
            [
                (-0.011, -0.0017),
                (-0.0064, 0.0037),
                (-0.00155, 0.0066),
                (-0.00175, 0.0067),
                (0.0021, 0.0064),
                (arch + 0.0035, 0.0023),
                (arch + 0.007, -0.0018),
            ],
        ):
            folds[p] = point(x, y + height * r, depth * r + 0.001)
        crease.append(point(x, y + (arch + 0.0043) * r, 0.0032 * r))
        if i:
            for j in (0, 1, 3, 4, 5):
                quad = [previous[j], band[j], band[j + 1], previous[j + 1]]
                h.face(skin, *(quad if s > 0 else reversed(quad)))
        previous = band
    for i in range(first_lid, motion.mark(h)):
        red, green, blue, alpha = h.colors[i]
        h.colors[i] = red * 0.75, green * 0.67, blue * 0.67, alpha
    h.thread(fold, crease, [0.00046 * sin(pi * i / 16) + 0.00004 for i in range(17)], 4)
    # Tear duct and lower orbital crease soften the sclera-to-skin edge.
    if not fire:
        stroke(
            h,
            fold,
            point,
            [
                (s * (start + span * t), base(t) - 0.0096 * sin(pi * t), 0.0008)
                for t in (0.16, 0.31, 0.48, 0.72, 0.84)
            ],
            0.00038,
            8,
        )
        h.ball(
            fold,
            *point(s * (start + 0.001), base(0), 0.002),
            0.0014,
            0.00078,
            0.0011,
            6,
        )
    first = motion.mark(h)
    previous = None
    upper = []
    lower = []
    for i in range(17):
        t = i / 16
        ring = [line(t, r) for r in (-1.0, -0.4, 0.31, 1.0)]
        # A fine dark lash line rolls over the wet edge, ahead of the
        # iris even at an oblique viewing angle.
        edge = sin(pi * t) ** 0.79
        upper.append(
            point(
                s * (start + span * t),
                base(t) + opening * 0.882 * edge,
                0.001 + 0.0069 * edge,
            )
        )
        lower.append(
            point(
                s * (start + span * t), base(t) - 0.00418 * edge, 0.001 + 0.0063 * edge
            )
        )
        if i:
            for j in range(3):
                # All rows meet at one tear duct. Close the patch with a
                # triangle fan at each end, not zero-area quadrilaterals.
                face = [previous[j], ring[j], ring[j + 1], previous[j + 1]]
                if i == 1:
                    face.pop()
                elif i == 16:
                    face.pop(2)
                tone = (
                    "ffab30"
                    if fire
                    else ("93867d" if j < 2 and i not in (1, 2, 15, 16) else "69534f")
                )
                if not fire and tone == "93867d":
                    tone = {
                        "fenn": "98b9ae",
                        "mira": "c3b3a3",
                        "vara": "b9b7cf",
                        "sol": "a99b95",
                    }.get(kind, "b3a79c")
                h.face(tone, *(face if s > 0 else reversed(face)))
        previous = ring
    lash = motion.mark(h)
    h.thread(
        "211a20" if not fire else "ff4c08",
        upper,
        [0.00015 + 0.00109 * sin(pi * i / 16) ** 0.66 for i in range(17)],
        5,
    )
    lid = motion.mark(h)
    h.thread(
        fold,
        lower,
        [0.00012 + 0.00053 * sin(pi * i / 16) ** 0.69 for i in range(17)],
        5,
    )
    y = base(0.512)
    iris_first = motion.mark(h)
    # Concentric limbal ring, striated iris and pupil, tilted with the socket.
    dark = "160f14" if not fire else "7a2e14"
    last = None
    for j, (radius, d) in enumerate(
        [(0.00664, 0.0069), (0.00587, 0.00717), (0.00368, 0.00738), (0.00016, 0.00754)]
    ):
        ring = []
        for i in range(16):
            a = tau * i / 16
            # The upper lid conceals the limbus. Keep the curved iris
            # inside the lid margins through focus and gaze movement.
            x = s * center + cos(a) * radius
            t = (s * x - start) / span
            edge = sin(pi * t) ** 0.8
            offset = 0.00058 + sin(a) * radius - rise * (t - 0.512)
            # Round behind each lid instead of flattening the outline onto it.
            # Ease in before the margin to clear the lashes during a glance.
            hidden = max(0, offset - opening * 0.72 * edge, -offset - 0.00325 * edge)
            p = point(x, base(t) + offset, d - 1.28 * hidden)
            ring.append(p)
        if j:
            for i in range(16):
                col = [dark, dark, iris, dark][j]
                if j == 2 and not fire:
                    # The upper lid casts a graduated shadow. Preserve the
                    # local hue in the darker radial bands around the iris.
                    shade = 0.78 - 0.35 * sin(tau * (i - 0.5) / 16) + 0.11 * cos(i * 9)
                    col = bytes(
                        min(255, int(c * shade)) for c in bytes.fromhex(iris)
                    ).hex()
                h.face(col, last[i - 1], last[i], ring[i], ring[i - 1])
        last = ring
    h.face(dark, *last)
    glints = motion.mark(h)
    h.ball(
        "fffbea",
        *point(s * center - 0.0023, y + 0.0017, 0.00819),
        0.00089,
        0.00073,
        0.00076,
        7,
    )
    h.ball(
        "d5c5ac",
        *point(s * center + 0.0034, y - 0.0016, 0.0082),
        0.00058,
        0.00049,
        0.00044,
        5,
    )
    eyebrow = motion.mark(h)
    # Short ascending hairs at the inner corner become flatter as they
    # approach the temple. Keep both head and tail rooted in the brow.
    rnd = Random(192 + s)

    def growth(t):
        rise = {
            "alden": 0.0025,
            "rook": 0.005,
            "fenn": 0.004,
            "mira": 0.003,
            "vara": 0.0058,
            "brin": -0.001,
            "sol": 0.006,
        }.get(kind, 0.001)
        # Lift the outer third and ease the inner edge into the ridge.
        arch = sin(pi * (t - 0.085 * sin(pi * t)))
        return 0.1358 + 0.0062 * arch + rise * t + s * 0.00078 * arch

    strip = []
    for i in range(20):
        t = i / 19
        y = growth(t)
        x = s * (0.012 + 0.061 * t)
        w = (
            (0.0069 if big else 0.0051)
            * max(0.016, 1 - t) ** 0.64
            * min(1, 0.08 + t * 5.3)
        )
        row = [
            point(x, y + d * w, 0.00032 + z * w)
            for d, z in [(-1, 0), (0, 0.64), (1, 0)]
        ]
        if strip:
            for j in range(2):
                quad = [strip[j], row[j], row[j + 1], strip[j + 1]]
                h.face(brow, *(quad if s > 0 else reversed(quad)))
        strip = row
    for j in range(20):
        t = (j + 0.42) / 23
        x = 0.012 + 0.061 * t
        v = growth(t)
        lift = (1 - t) ** 0.7
        h.thread(
            brow,
            [
                point(s * x, v - 0.0023 * lift, 0.00045),
                point(s * (x + 0.002 + t * 0.003), v + 0.00035, 0.0038 * lift),
                point(
                    s * (x + 0.004 + t * 0.006),
                    v + lift * rnd.uniform(0.004, 0.0074),
                    0.00095,
                ),
            ],
            [0.00024, 0.00097 * lift, 0.00008],
            4,
        )
    # The bridge falls away more steeply than the outer eye. Reproject
    # the iris and its highlights over the actual socket at both extremes.
    # Convert Blender coordinates back to the unscaled sculpting frame.
    floor = point(0, 0)[1]
    height_scale = (point(0, y0)[1] - floor) / y0

    def socket(vertex, travel):
        v = (vertex.z - floor) / height_scale
        scale = point(0.02, v)[0] / 0.02

        def globe(x):
            u = x / scale
            t = (s * u - start) / span
            return point(u, v, 0.0056 * sin(pi * t) ** 0.8)[2]

        # Depth increases towards -Y on the exported rig.
        return globe(vertex.x) - globe(vertex.x + travel)

    motion.eyes(
        h,
        first,
        point(0, y)[1],
        eyebrow,
        motion.mark(h),
        (iris_first, eyebrow, 0.00295),
        socket,
    )
    blink = motion.targets(h, "Blink")
    for p, target in folds.items():
        dx, dy, dz = motion.V(target) - motion.V(p)
        index = h.lookup[p, skin]
        h.lids.add(index)
        blink[index] = motion.V((dx, -dz, dy))
    # Retract the globe slightly. The lids supply the occlusion so a
    # half-closed pupil remains round and the catchlight moves with it.
    for i in range(first, eyebrow):
        if i < lash or i >= iris_first:
            # Catchlights sit proud of the cornea. Tuck them into the
            # globe before the skin crosses them to avoid white pinholes.
            blink[i] = motion.V((0, 0.0045 if i >= glints else 0.0013, 0))
            continue
        # Move each lash section with the corresponding lid edge.
        path = upper if i < lid else lower
        x = h.vertices[i].x + h.pivot.x
        j = min(range(len(path)), key=lambda k: abs(path[k][0] - x))
        t = j / 16
        r = sin(pi * t) ** 0.76
        target = point(
            s * (start + span * t), base(t) - 0.00165 * r, 0.001 + 0.007 * r
        )
        dx, dy, dz = motion.V(target) - motion.V(path[j])
        blink[i] = motion.V((dx, -dz, dy))
    _nostril(h, point, s, kind, skin)


def _nostril(h, point, side, kind, skin):
    # Roll a shaded aperture into the nasal wing. Seven sections of five
    # samples retain the old vertex budget and downstream seeded variation.
    sections = []
    previous = None
    wide = kind in ("sol", "brin")
    for i in range(7):
        t = i / 6
        edge = 0.08 + 0.92 * sin(pi * t) ** 0.72
        x = side * (0.0046 + (0.014 if wide else 0.012) * t)
        y = 0.0793 + 0.0028 * t + 0.00125 * sin(pi * t)
        row = [
            point(x, y + height * edge, 0.00063 + protrusion * edge)
            for height, protrusion in [
                (-0.0016, 0.0003),
                (-0.0009, 0.001),
                (0.00032, 0.0009),
                (0.00145, 0.0018),
                (0.0035, 0.0001),
            ]
        ]
        if previous:
            for j in range(4):
                quad = [previous[j], row[j], row[j + 1], previous[j + 1]]
                h.face(skin, *(quad if side > 0 else reversed(quad)))
        previous = row
        sections.append(row)
    for row in sections:
        for p, shade in zip(row, (0.72, 0.175, 0.082, 0.56, 1.0)):
            k = h.lookup[tuple(p), skin]
            r, g, b, a = h.colors[k]
            scale = shade ** (0.7 if kind == "rook" else 1)
            h.colors[k] = r * scale, g * scale, b * scale, a


def mouth(h, point, kind):
    lip, lower = {
        "mira": ("924842", "b76855"),
        "vara": ("563451", "81496a"),
        "fenn": ("28536d", "5d9197"),
        "sol": ("543347", "77415d"),
        "brin": ("834234", "b06642"),
        "alden": ("8a4530", "b96c54"),
        "rook": ("312130", "b74c24"),
    }[kind]
    focus = motion.targets(h, "Focus")
    relief = motion.targets(h, "Relief")
    width = 0.031 if kind in ("sol", "alden", "brin") else 0.0274
    width += {
        "alden": 0.001,
        "rook": 0.005,
        "fenn": 0.0028,
        "mira": 0.0026,
        "vara": 0.0038,
        "sol": 0.0047,
    }.get(kind, 0.0)
    arc = {"alden": 0.0022, "mira": 0.0029, "sol": -0.0028, "brin": -0.0013}.get(
        kind, 0.0007
    )
    last = None
    seam = []
    offsets = {}
    smiles = {}
    speech = motion.targets(h, "Speak")
    vowels = {}
    inside = []
    opening = (0, -0.00225, -0.00395, 0.0013, 0.00083, 0)
    for i in range(23):
        t = i / 11 - 1
        x = t * width
        volume = (1.0 - t * t) ** 1.16
        y = 0.054 + arc * t * t + 0.00053 * sin(pi * abs(t) * 2) + 0.00046 * t
        upper = 0.0041 + 0.0019 * exp(-(((abs(t) - 0.29) / 0.21) ** 2))
        row = []
        for dy, dz in [
            (-0.0087, 0),
            (-0.0047, 0.0042),
            (-0.0014, 0.0047),
            (0, 0.0037),
            (0.0024, 0.0051),
            (upper, 0),
        ]:
            height = y + dy * volume
            weight = volume if dz else 0
            depth = 0.00018 + (dz - 0.00018) * weight if weight else -0.00051
            p = point(x, height, depth)
            row.append(p)
            target = point(
                x + x * 0.036 * weight,
                height - ((height - 0.054) * 0.24 + abs(x) * 0.067) * weight,
                depth - 0.00085 * weight,
            )
            dx, dy_world, dz_world = motion.V(target) - motion.V(p)
            offsets[p] = motion.V((dx, -dz_world, dy_world))
            smile = 1 - (1 - t * t) ** 4
            curl = (0.0047 * smile * (1 + 0.06 * t) - 0.00148) * weight
            if dy > 0:
                curl *= (upper - dy) / upper
            target = point(x + x * 0.071 * weight, height + curl, depth)
            dx, dy_world, dz_world = motion.V(target) - motion.V(p)
            smiles[p] = motion.V((dx, -dz_world, dy_world))
            travel = opening[len(row) - 1] * weight * volume
            target = point(x - x * 0.045 * weight, height + travel, depth)
            dx, dy_world, dz_world = motion.V(target) - motion.V(p)
            vowels[p] = motion.V((dx, -dz_world, dy_world))
        if i:
            for j in range(5):
                # Likewise each corner of the mouth is one shared point.
                points = [last[j], row[j], row[j + 1], last[j + 1]]
                if i == 1:
                    points.pop()
                elif i == 22:
                    points.pop(2)
                tint = lower if j < 3 else lip
                h.face(tint, *points)
                for p in points:
                    focus[h.lookup[p, tint]] = offsets[p]
                    relief[h.lookup[p, tint]] = smiles[p]
                    speech[h.lookup[p, tint]] = vowels[p]
                if j == 2:
                    inside.append(h.faces[-1])
        last = row
        center = point(x, y, 0.00018 + 0.00408 * volume) if volume else row[3]
        seam.append((center, offsets[row[3]], smiles[row[3]], vowels[row[3]]))
    lining = {}
    for face in inside:
        for j, source in enumerate(face):
            if source not in lining:
                index = motion.mark(h)
                lining[source] = index
                h.vertices.append(h.vertices[source].copy())
                h.colors.append((0.068, 0.026, 0.046, 1.0))
                for pose in (speech, relief, focus):
                    pose[index] = pose[source]
            face[j] = lining[source]
    first = motion.mark(h)
    path = [sample[0] for sample in seam]
    h.thread(
        "37202a", path, [0.00019 + 0.00059 * sin(pi * i / 22) for i in range(23)], 5
    )
    for i in range(first, motion.mark(h)):
        x = h.vertices[i].x + h.pivot.x
        _, focus[i], relief[i], speech[i] = min(
            seam, key=lambda sample: abs(sample[0][0] - x)
        )


def neck(h, skin, y, dx=1.0, dz=1.0):
    """Shape the throat in chin-relative metres, preserving both attachment rings."""
    # Width opens earlier at the sides into the upper trapezius. Hold the
    # front close to the old pattern so it clears the collar when nodding.
    # Keep nine rings of 28 points to preserve the seeded detail that follows.
    rows = [
        (-0.112, -0.012, 0.090, 0.082),
        (-0.085, -0.013, 0.088, 0.068),
        (-0.064, -0.014, 0.078, 0.061),
        (-0.045, -0.015, 0.065, 0.057),
        (-0.024, -0.015, 0.057, 0.055),
        (0.001, -0.014, 0.056, 0.056),
        (0.026, -0.019, 0.060, 0.063),
        (0.053, -0.020, 0.061, 0.063),
        (0.093, -0.006, 0.060, 0.060),
    ]

    def throat(p, angle, row):
        x, height, z = p
        v = rows[row][0]
        a = min(angle, tau - angle)
        # A paired ridge runs down from behind each ear toward the sternum.
        # Leave a shallow hollow to either side of the larynx.
        axis = 0.34 + 1.18 * min(1, max(0, (v + 0.080) / 0.113))
        t = exp(-(((v + 0.030) / 0.053) ** 2))
        tendon = exp(-(((a - axis) / 0.26) ** 2))
        hollow = exp(-(((a - axis - 0.44) / 0.32) ** 2))
        ridge = t * (0.008 * tendon - 0.0025 * hollow)
        larynx = 0.005 * exp(-((a / 0.27) ** 2) - ((v + 0.023) / 0.017) ** 2)
        notch = 0.005 * exp(-((a / 0.34) ** 2) - ((v + 0.066) / 0.017) ** 2)
        # The back of the neck rises toward the base of the skull.
        nape = 0.008 * exp(-(((a - 2.52) / 0.65) ** 2) - ((v + 0.041) / 0.036) ** 2)
        if row == 0 or row == len(rows) - 1:
            return p
        return (
            x + dx * (ridge + nape) * sin(angle),
            height,
            z + dz * ((ridge + nape) * cos(angle) + larynx - notch),
        )

    start = motion.mark(h)
    h.loft(skin, [(0, y + v, z, w * dx, d * dz) for v, z, w, d in rows], 28, throat)
    for i in range(start, motion.mark(h)):
        x, _, height = h.vertices[i] + h.pivot
        v = height - y
        # Ambient contact at the collar and under the jaw, with a soft
        # central dip between the two clavicular insertions.
        dark = (
            0.46 * exp(-(((v + 0.005) / 0.030) ** 2))
            + 0.22 * exp(-(((v + 0.078) / 0.019) ** 2))
            + 0.19 * exp(-((x / (0.017 * dx)) ** 2) - ((v + 0.064) / 0.014) ** 2)
        )
        r, g, b, a = h.colors[i]
        h.colors[i] = (r * (1.0 - 0.83 * dark), g * (1.0 - dark), b * (1.0 - dark), a)


def contact(mesh, colors, groups):
    """Bake short-range ambient shadow into the skin, never on moving parts.

    Fixed cosine-weighted directions keep the softening deterministic. The
    fairly short cutoff keeps the nose, ears, beard and hairline in contact
    with the face without painting in the direction of the creator lights.
    """
    from mathutils import Vector
    from mathutils.bvhtree import BVHTree

    indices = {
        i
        for face, group in zip(mesh.polygons, groups)
        if group in ("skin", "Obsidian")
        for i in face.vertices
    }
    surface = BVHTree.FromPolygons(
        [v.co for v in mesh.vertices], [face.vertices[:] for face in mesh.polygons]
    )
    count = 28
    radius = 0.028
    directions = []
    for j in range(count):
        angle = j * 2.399963
        radial = ((j + 0.5) / count) ** 0.5
        directions.append(
            Vector(
                (radial * cos(angle), radial * sin(angle), (1 - radial * radial) ** 0.5)
            )
        )
    for i in indices:
        v = mesh.vertices[i]
        n = v.normal
        if n.length_squared < 0.5:
            continue
        basis = n.to_track_quat("Z", "Y")
        origin = v.co + n * 0.00029
        shadow = 0.0
        for ray in directions:
            distance = surface.ray_cast(origin, basis @ ray, radius)[3]
            if distance is not None:
                shadow += 1 - distance / radius
        red, green, blue, alpha = colors[i]
        density = shadow / count
        colors[i] = (
            red * (1 - 0.55 * density),
            green * (1 - 0.63 * density),
            blue * (1 - 0.68 * density),
            alpha,
        )

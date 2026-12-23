"""Sparse shape keys on the authored, unmodified pivot hierarchy.

All offsets use Blender coordinates. Local Z is height, -Y faces forward.
The eye loop, brow and each digit are tagged as they are sculpted so a
coincident headdress or gauntlet can never move along with an eyelid.
"""

from math import cos, exp, pi, sin, tau

from mathutils import Vector as V


def mark(mesh):
    return len(mesh.vertices)


def targets(mesh, name):
    if not hasattr(mesh, "motion"):
        mesh.motion = {}
    return mesh.motion.setdefault(name, {})


def eyes(
    mesh, first, y, brow_start, brow_end, gaze, socket=None, *, arch=0.006, span=0.081
):
    blink = targets(mesh, "Blink")
    focus = targets(mesh, "Focus")
    pupil, end, travel = gaze
    for i in range(pupil, end):
        # Each iris follows the rounded globe as it traverses its socket.
        x = mesh.vertices[i].x
        for name, amount in (("GlanceLeft", -travel), ("GlanceRight", travel)):
            if socket is None:
                depth = amount * (0.18 if x > 0 else -0.18)
            else:
                depth = socket(mesh.vertices[i] + mesh.pivot, amount)
            targets(mesh, name)[i] = V((amount, depth, 0))
    cy = y - mesh.pivot.z
    for i in range(first, brow_start):
        _, _, h = mesh.vertices[i]
        # Close towards the lower rim, withdrawing the pupil into its socket.
        blink[i] = V((0, 0.002, (cy - 0.0022 - h) * 0.94))
    relief = targets(mesh, "Relief")
    for i in range(brow_start, brow_end):
        x, _, h = mesh.vertices[i]
        lift = min(1, abs(x) / 0.067)
        focus[i] = V((0, -0.0012, -0.009 + 0.011 * lift))
        u = min(1, abs(x) / span)
        rise = arch * (1 - u * u) ** 2 * (1 + 0.19 * x / span)
        relief[i] = V((0, -0.14 * rise, rise))


def press(mesh, first, y):
    relief = targets(mesh, "Relief")
    focus = targets(mesh, "Focus")
    for i in range(first, mark(mesh)):
        x, _, z = mesh.vertices[i]
        h = z + mesh.pivot.z - y
        focus[i] = V((x * 0.036, -0.0008, -h * 0.24 - abs(x) * 0.067))
        relief[i] = V((x * 0.031, 0, 0.0048 * (x / 0.044) ** 2))


def fingers(hand, side, size, palm, glove, seam, claw=None, *, web_rng=None):
    """An arched palm, opposing thumb and three joint arcs per digit.

    Profiles run from the back of the hand towards the palm, around a
    shared grip axis. All three poses use corresponding points on each joint.
    """
    origin = V((hand.pivot.x, hand.pivot.z, -hand.pivot.y))

    def pos(x, y, z):
        return origin + V(
            (
                side * (0.036 + (x - 0.036) * size),
                -0.323 + (y + 0.323) * size,
                0.132 + (z - 0.132) * size,
            )
        )

    # One continuous palm. Lift the thumb and little-finger pads out
    # of the same rings, leaving a hollow down the grip axis. The old
    # intersecting spheres broke the highlight across both pads.
    rows = [
        (0.046, -0.355, 0.137, 0.008, 0.024),
        (0.044, -0.348, 0.136, 0.019, 0.046),
        (0.037, -0.335, 0.135, 0.031, 0.055),
        (0.034, -0.321, 0.134, 0.038, 0.060),
        (0.032, -0.305, 0.132, 0.040, 0.061),
        (0.030, -0.289, 0.128, 0.040, 0.057),
        (0.028, -0.270, 0.121, 0.037, 0.052),
        (0.025, -0.253, 0.112, 0.034, 0.043),
        (0.023, -0.236, 0.103, 0.031, 0.033),
    ]

    def edge_lift(lateral, j):
        return 0.014 * max(0, -lateral) ** 2 * max(0, 1 - j / 5)

    def sculpt(point, angle, j):
        x, y, z = point
        inner = max(0, -side * sin(angle))
        lateral = cos(angle)
        thumb = exp(-((lateral - 0.54) / 0.35) ** 2 - ((j - 5.2) / 1.7) ** 2)
        heel = exp(-((lateral + 0.52) / 0.34) ** 2 - ((j - 4.5) / 1.8) ** 2)
        cup = exp(-((lateral - 0.04) / 0.32) ** 2 - ((j - 3.6) / 1.6) ** 2)
        relief = 0.016 * thumb + 0.012 * heel - 0.008 * cup
        # The outside edge sweeps up towards the shorter little finger.
        return x - side * size * inner * relief, y + size * edge_lift(lateral, j), z

    first = mark(hand)
    hand.loft(
        palm,
        [(*pos(x, y, z), w * size, d * size) for x, y, z, w, d in rows],
        22,
        sculpt,
    )
    # Darken the crease below the finger roots and wrap the shadow
    # around the base of the thumb, including on the mirrored palm.
    for idx in range(first, mark(hand)):
        x, z, y = hand.vertices[idx]
        u = (side * x - 0.036) / size + 0.036
        v = (y + 0.323) / size
        w = (-z - 0.132) / size
        if u < 0.026:
            fold = exp(-((v - 0.003 - w * 0.21) / 0.006) ** 2)
            cup = exp(-((w - 0.005) / 0.017) ** 2 - ((v - 0.024) / 0.031) ** 2)
            light = 1 - 0.26 * fold - 0.29 * cup
            r, g, b, _ = hand.colors[idx]
            hand.colors[idx] = (r * light, g * light, b * light, 1.0)

    digits = []
    for i in range(4):
        z = 0.175 - 0.0284 * i
        # The index and little finger sit higher than the middle knuckle.
        shift = [0.003, 0, 0.004, 0.012][i]
        extent = [0.94, 1, 0.953, 0.79][i]
        r = [0.014, 0.0147, 0.0137, 0.012][i] * size
        hand.ball(
            glove,
            *pos(0.06 - abs(i - 1) * 0.003, -0.317 + shift, z),
            r * 0.95,
            r * 1.15,
            r,
            8
        )
        ridge = []
        for j, inset in [(6, 0.004), (4, 0.001), (3, 0.004)]:
            x, y, center, width, depth = rows[j]
            lateral = (z - rows[4][2]) / rows[4][4]
            if j == 6:
                lateral *= 0.8
            reach = width * (1 - lateral * lateral) ** 0.5
            lift = edge_lift(lateral, j)
            ridge.append(pos(x + reach - inset, y + lift, center + lateral * depth))
        hand.thread(seam, ridge, [size * r for r in (0.0017, 0.0032, 0.0017)], 6)

        def path(opened, shift=shift, z=z, i=i, extent=extent):
            # Integrate physical lengths instead of stretching the fingertips.
            p = pos(0.051, -0.309 + shift, z)
            result = [p]
            splay = 0.052 + ((1.5 - i) * 0.168 - 0.052) * opened
            for length, bent, extended in [
                (0.026, 0.04, 0.04),
                (0.024, 0.345, 0.08),
                (0.018, 0.976, 0.14),
                (0.019, 1.71, 0.19),
                (0.015, 2.35, 0.36),
                (0.01, 2.86, 0.49),
                (0.006, 3.02, 0.51),
            ]:
                a = bent + (extended - bent + (i - 1) * 0.037) * opened
                p = (
                    p
                    + V((-side * sin(a), -cos(a), splay)).normalized()
                    * length
                    * size
                    * extent
                )
                result.append(p)
            return result

        closed, open_hand, rest = path(False), path(True), path(0.64 - 0.08 * i)
        digits.append((closed, open_hand, rest))
        _curve(
            hand,
            side,
            closed,
            open_hand,
            [r * k for k in [1, 1.1, 0.88, 1.03, 0.85, 0.92, 0.73, 0.24]],
            glove,
            claw,
            rest,
        )
    if web_rng is not None:
        # Keep extra vertices from changing the seeded detail of later parts.
        state = web_rng.getstate()
        for upper, lower in zip(digits, digits[1:]):
            _web(hand, side, size, palm, upper, lower)
        web_rng.setstate(state)

    thumb = [
        pos(0.032, -0.271, 0.141),
        pos(0.015, -0.289, 0.16),
        pos(0.001, -0.305, 0.177),
    ]
    bent = thumb + [
        pos(-0.009, -0.319, 0.177),
        pos(-0.013, -0.332, 0.16),
        pos(-0.006, -0.339, 0.149),
    ]
    free = thumb + [
        pos(-0.012, -0.315, 0.194),
        pos(-0.021, -0.329, 0.207),
        pos(-0.02, -0.34, 0.211),
    ]
    relaxed = thumb.copy()
    for j in range(len(thumb), len(bent)):
        grip = bent[j] - bent[j - 1]
        reach = free[j] - free[j - 1]
        direction = (grip.normalized() + reach.normalized()).normalized()
        relaxed.append(relaxed[-1] + direction * ((grip.length + reach.length) * 0.5))
    _curve(
        hand,
        side,
        bent,
        free,
        [size * k for k in [0.018, 0.020, 0.017, 0.015, 0.013, 0.004]],
        palm,
        claw,
        relaxed,
    )


def _web(hand, side, size, color, upper, lower):
    """A closed, scalloped membrane follows two neighboring finger arcs."""
    def surface(a, b, reach):
        points = []
        for depth in (-1, 1):
            for j in range(4):
                for i in range(7):
                    t = i / 6
                    arch = sin(pi * t)
                    distance = 0.55 + (reach - 0.55 - arch * 0.92) * j / 3
                    k = int(distance)
                    start, end = a[k].lerp(b[k], t), a[k + 1].lerp(b[k + 1], t)
                    p = start.lerp(end, distance - k)
                    p.x += size * (0.0013 * depth + 0.002 * side * arch)
                    points.append(p)
        return points

    poses = [surface(a, b, reach) for a, b, reach in zip(upper, lower, (2.4, 4.6, 3.5))]
    base = poses[0]
    for j in range(3):
        for i in range(6):
            n = j * 7 + i
            hand.face(color, *(base[n + k] for k in (0, 1, 8, 7)))
            hand.face(color, *(base[n + k] for k in (28, 35, 36, 29)))
    loop = [*range(7), 13, 20, *range(27, 20, -1), 14, 7, 0]
    for a, b in zip(loop, loop[1:]):
        hand.face(color, base[a], base[a + 28], base[b + 28], base[b])
    for i, point in enumerate(base):
        idx = hand.lookup[tuple(point), color]
        r, g, b, _ = hand.colors[idx]
        light = 0.59 + (0.38 if i % 28 >= 21 else 0)
        hand.colors[idx] = (r * light, g * light, b * light, 1.0)
        delta = poses[1][i] - point
        targets(hand, "Release")[idx] = V((delta.x, -delta.z, delta.y))
        delta = poses[2][i] - point
        targets(hand, "Relax")[idx] = V((delta.x, -delta.z, delta.y))


def _curve(hand, side, bent, free, radii, shade, claw, relaxed):
    # Offset cardinal midpoints through both poses so thumb opposition,
    # fingertip flexion and knuckles retain the same topology.
    def curved(path):
        out = []
        for j in range(len(path) - 1):
            a, b = path[j : j + 2]
            d = (b - path[max(0, j - 1)]) - (path[min(len(path) - 1, j + 2)] - a)
            out.extend((a, (a + b) * 0.5 + d * 0.064))
        return [*out, path[-1]]

    rest = curved(relaxed)
    bent, free, radii = curved(bent), curved(free), curved(radii)

    def ring(path, j):
        axis = (path[min(j + 1, len(path) - 1)] - path[max(j - 1, 0)]).normalized()
        across = axis.cross(V((0, 0, 1))).normalized()
        outward = axis.cross(across)
        return [
            path[j]
            + (across * cos(a * tau / 8) + outward * sin(a * tau / 8) * 0.93) * radii[j]
            for a in range(8)
        ]

    last = prev_open = prev_rest = None
    for j in range(len(bent)):
        base = ring(bent, j)
        opened = ring(free, j)
        resting = ring(rest, j)
        color = claw if claw and j >= len(bent) - 3 else shade
        if last:
            for i in range(8):
                hand.face(color, last[i - 1], last[i], base[i], base[i - 1])
        else:
            hand.face(color, *reversed(base))
        # Darken the grip surface and recesses between the dorsal knuckles.
        for i, vertex in enumerate(base):
            idx = hand.lookup[tuple(vertex), color]
            red, green, blue, _ = hand.colors[idx]
            ridge = 1.0 + 0.085 * cos(0.5 * pi * (j - 2))
            light = ridge * (0.90 - 0.17 * side * cos(i * tau / 8))
            hand.colors[idx] = (red * light, green * light, blue * light, 1.0)
        release = targets(hand, "Release")
        for a, b in zip((last or []) + base, (prev_open if last else []) + opened):
            delta = b - a
            release[hand.lookup[tuple(a), color]] = V((delta.x, -delta.z, delta.y))
        relax = targets(hand, "Relax")
        for a, b in zip((last or []) + base, (prev_rest or []) + resting):
            d = b - a
            relax[hand.lookup[tuple(a), color]] = V((d.x, -d.z, d.y))
        prev_rest = resting
        last = base
        prev_open = opened
    hand.face(color, *last)


def bind(part):
    if not hasattr(part, "motion"):
        return
    part.obj.shape_key_add(name="Basis", from_mix=False)
    for key, deltas in part.motion.items():
        shape = part.obj.shape_key_add(name=key, from_mix=False)
        for i, offset in deltas.items():
            shape.data[i].co += offset


def separate(head, animated):
    """Restrict GPU morph buffers to moving features, independent of hair cost."""
    affected = set().union(*head.motion.values())
    vertices = sorted(affected)
    remap = {v: j for j, v in enumerate(vertices)}
    animated.vertices = [head.vertices[i] for i in vertices]
    animated.colors = [head.colors[i] for i in vertices]
    animated.lids = {remap[i] for i in head.lids}
    animated.motion = {
        key: {remap[i]: v for i, v in values.items()}
        for key, values in head.motion.items()
    }
    del head.motion
    faces, groups = head.faces, head.groups
    head.faces, head.groups = [], []
    for face, group in zip(faces, groups):
        if face[0] in affected:
            animated.faces.append([remap[i] for i in face])
            animated.groups.append(group)
        else:
            head.faces.append(face)
            head.groups.append(group)

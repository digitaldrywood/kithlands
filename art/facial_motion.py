"""Sparse shape keys on the authored, unmodified pivot hierarchy.

All offsets use Blender coordinates. Local Z is height, -Y faces forward.
The eye loop, brow and each digit are tagged as they are sculpted so a
coincident headdress or gauntlet can never move along with an eyelid.
"""

from math import cos, pi, sin, tau

from mathutils import Vector as V


def mark(mesh):
    return len(mesh.vertices)


def targets(mesh, name):
    if not hasattr(mesh, "motion"):
        mesh.motion = {}
    return mesh.motion.setdefault(name, {})


def eyes(mesh, first, y, brow_start, brow_end, gaze):
    blink = targets(mesh, "Blink")
    focus = targets(mesh, "Focus")
    pupil, end, travel = gaze
    for i in range(pupil, end):
        # Each iris follows the rounded globe as it traverses its socket.
        x = mesh.vertices[i].x
        for name, amount in (("GlanceLeft", -travel), ("GlanceRight", travel)):
            targets(mesh, name)[i] = V((amount, amount * (0.18 if x > 0 else -0.18), 0))
    cy = y - mesh.pivot.z
    for i in range(first, brow_start):
        _, _, h = mesh.vertices[i]
        # Close towards the lower rim, withdrawing the pupil into its socket.
        blink[i] = V((0, 0.002, (cy - 0.0022 - h) * 0.94))
    for i in range(brow_start, brow_end):
        x, _, h = mesh.vertices[i]
        lift = min(1, abs(x) / 0.067)
        focus[i] = V((0, -0.0012, -0.009 + 0.011 * lift))


def press(mesh, first, y):
    focus = targets(mesh, "Focus")
    for i in range(first, mark(mesh)):
        x, _, z = mesh.vertices[i]
        h = z + mesh.pivot.z - y
        focus[i] = V((x * 0.036, -0.0008, -h * 0.24 - abs(x) * 0.067))


def fingers(hand, side, size, palm, glove, seam, claw=None):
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

    hand.loft(
        palm,
        [
            (*pos(x, y, z), w * size, d * size)
            for x, y, z, w, d in [
                (0.041, -0.356, 0.133, 0.007, 0.023),
                (0.036, -0.349, 0.133, 0.021, 0.048),
                (0.036, -0.333, 0.133, 0.034, 0.056),
                (0.032, -0.314, 0.133, 0.039, 0.062),
                (0.03, -0.287, 0.126, 0.042, 0.058),
                (0.025, -0.253, 0.112, 0.034, 0.043),
                (0.023, -0.236, 0.103, 0.031, 0.033),
            ]
        ],
        14,
    )
    # Thumb and little-finger pads cup the grip rather than leaving the
    # inside of the hand flat. The knuckles sit just proud of the tendons.
    hand.ball(
        palm, *pos(0.006, -0.297, 0.153), 0.019 * size, 0.034 * size, 0.027 * size
    )
    hand.ball(
        palm, *pos(0.011, -0.307, 0.107), 0.018 * size, 0.036 * size, 0.022 * size
    )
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
        hand.thread(
            seam,
            [
                pos(0.052, -0.271, z - 0.009),
                pos(0.068 - 0.002 * abs(i - 1), -0.304 + shift, z),
                pos(0.064, -0.331 + shift, z),
            ],
            [0.0017, 0.0041, 0.0017],
            6,
        )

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

        _curve(
            hand,
            side,
            path(False),
            path(True),
            [r * k for k in [1, 1.1, 0.88, 1.03, 0.85, 0.92, 0.73, 0.24]],
            glove,
            claw,
            path(0.64 - 0.08 * i),
        )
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
    _curve(
        hand,
        side,
        bent,
        free,
        [size * k for k in [0.018, 0.020, 0.017, 0.015, 0.013, 0.004]],
        palm,
        claw,
    )


def _curve(hand, side, bent, free, radii, shade, claw, relaxed=None):
    # Offset cardinal midpoints through both poses so thumb opposition,
    # fingertip flexion and knuckles retain the same topology.
    def curved(path):
        out = []
        for j in range(len(path) - 1):
            a, b = path[j : j + 2]
            d = (b - path[max(0, j - 1)]) - (path[min(len(path) - 1, j + 2)] - a)
            out.extend((a, (a + b) * 0.5 + d * 0.064))
        return [*out, path[-1]]

    rest = curved(relaxed or [a.lerp(b, 0.52) for a, b in zip(bent, free)])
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
        if side < 0:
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

"""A coppiced emberfruit tree for Ashfall's basalt orchard."""

from math import cos, sin, tau

from region import V, face, gem, pick, radial, u, up

# Keep woody surfaces in the Crown shader's bark range even above the fork.
BARK = ("593a2b", "452c21", "64432f", "513224", "714831")
FLUSHES = (
    ("862039", "b72c2f", "df5131", "ef8042"),
    ("811b34", "a52235", "ce3731", "dc6034"),
    ("952632", "c83c25", "e7572e", "f59653"),
)


def limb(path, sides):
    """Carry the bark ridges around each bend. Ends are buried in the joint."""
    prev = []
    side = (path[1][0] - path[0][0]).orthogonal().normalized()
    for j, (p, r) in enumerate(path):
        axis = (
            path[min(j + 1, len(path) - 1)][0] - path[max(j - 1, 0)][0]
        ).normalized()
        across = axis.cross(side).normalized()
        side = across.cross(axis)
        ring = []
        for i in range(sides):
            angle = tau * i / sides
            width = r * (1 + 0.12 * cos(3 * angle + j * 0.54))
            ring.append(p + (side * cos(angle) + across * sin(angle)) * width)
        if prev:
            for i in range(sides):
                face(BARK[i % len(BARK)], prev[i - 1], prev[i], ring[i], ring[i - 1])
        prev = ring


def blade_uv(tint, points):
    if isinstance(tint, tuple) and len(points) == 4:
        return ((0.5, 1), (1, 0.57), (0.5, 0), (0, 0.57))


def spray(tip, angle, colors):
    # Alternate arching and pendant shoots. Cupped, lighter tips catch the
    # light over the deep red leaf bases, particularly from the high camera.
    d = radial(angle)
    bud = tip + d * u(0.11, 0.31) + up * u(-0.21, 0.19)
    w = d.cross(up) * 0.018
    face(BARK[0], tip - w, tip + w, bud)
    face(BARK[2], tip - up * 0.018, tip + up * 0.018, bud)
    for j in range(9):
        axis = radial(angle + 2.4 * j + u(-0.34, 0.34))
        length = u(0.23, 0.435)
        end = bud + axis * length + up * u(-0.28, 0.12)
        width = axis.cross(up) * length * u(0.23, 0.41)
        mid = bud.lerp(end, 0.43) + up * 0.054
        bright = 2 if end.y > bud.y or j == 1 else 1
        face(
            (colors[0], colors[1], colors[bright], colors[1]),
            bud,
            mid + width,
            end,
            mid - width,
        )
        if j % 3 == 0:
            # A second, smaller leaflet turns back along the drooping tip.
            base = mid.lerp(end, 0.53)
            t = end + axis * 0.107 + width - up * 0.103
            face(
                (colors[1], colors[2], colors[bright + 1], colors[2]),
                base,
                end + width * 0.65,
                t,
                end - width * 0.53,
            )


def build():
    # The orchard placement sinks the trunk 27 cm. Bend the roots over
    # that lip, then bury their tapered ends in the surrounding clinker.
    trunk = [
        (V((0, -0.27, 0)), 0.38),
        (V((0, 0.31, 0)), 0.35),
        (V((-0.065, 0.65, 0.021)), 0.245),
        (V((-0.14, 1.02, 0.084)), 0.202),
        (V((0.034, 1.38, 0.031)), 0.157),
        (V((0.094, 1.73, -0.064)), 0.118),
        (V((-0.012, 2.08, -0.043)), 0.084),
    ]
    limb(trunk, 8)
    for i in range(6):
        d = radial(i * tau / 6 + 0.16 * sin(i * 4))
        toe = d * (0.91 + 0.22 * cos(i * 2)) + d.cross(up) * 0.15 - up * 0.09
        limb(
            [
                (trunk[2][0] + d * 0.09, 0.16),
                (d * 0.46 + up * 0.35, 0.118),
                (toe, 0.028),
            ],
            4,
        )

    # Preserve the landscape RNG sequence: two limbs (four draws each),
    # one colour choice and twelve sprays (two draws + nine leaves of four).
    for pair in range(4):
        tips = []
        for i in (pair * 2, pair * 2 + 1):
            angle = i * 2.4 + u(-0.21, 0.21)
            d = radial(angle)
            side = d.cross(up)
            base, r = trunk[3 + pair]
            reach = u(0.82, 1.16) - 0.18 * pair
            bend = base + d * (reach * 0.41) + up * u(0.28, 0.49)
            fork = bend + d * (reach * 0.39) + side * 0.13 + up * 0.071
            tip = fork + d * (reach * 0.29) - side * 0.24 + up * u(0.19, 0.46)
            other = fork + side * 0.32 + up * 0.18 + d * 0.14
            limb([(base, r * 0.68), (bend, r * 0.46), (fork, 0.047), (tip, 0.016)], 5)
            limb([(fork, 0.034), (other, 0.014)], 4)
            tips.extend((tip, other))
            if i % 2 == 0:
                gem(fork - up * 0.066, 0.065, 0.084, "ee8834", 5)
        colors = pick(FLUSHES)
        for j, tip in enumerate(tips):
            for k in range(3):
                spray(tip, j * 2.4 + k * tau / 3, colors)

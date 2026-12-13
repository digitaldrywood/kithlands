"""Two calcified colonies. Share the loops between branches' growth rings."""

from math import cos, sin, tau
from random import Random

from region import bake, face, radial, rng, up


def branch(points, radii, colors, sides=5):
    """Transport a radial frame along the spine to keep the ridges aligned."""
    across = (points[1] - points[0]).orthogonal().normalized()
    last = None
    for j, (p, width, shade) in enumerate(zip(points, radii, colors, strict=True)):
        axis = (
            points[min(j + 1, len(points) - 1)] - points[max(0, j - 1)]
        ).normalized()
        around = axis.cross(across).normalized()
        across = around.cross(axis)
        ring = [
            p + (across * cos(k * tau / sides) + around * sin(k * tau / sides)) * width
            for k in range(sides)
        ]
        if last:
            tint = (colors[j - 1], colors[j - 1], shade, shade)
            for k in range(sides):
                face(tint, last[k - 1], last[k], ring[k], ring[k - 1])
        last = ring
    face(colors[-1], *last)


def staghorn(dice):
    # Broad low limbs shade short shoots. The central leader grows toward
    # the sun. Young tips retain an ivory edge as the skeleton thickens.
    for j in range(7):
        a = 2.4 * j
        d = radial(a)
        side = d.cross(up)
        reach = 0.14 if j == 0 else dice.uniform(0.54, 0.86)
        h = 1.96 if j == 0 else dice.uniform(1.07, 1.65)
        root = d * 0.085 - up * 0.16
        p = d * (reach * 0.33) + up * 0.31
        q = d * (reach * 0.74) + up * (h * 0.43) + side * 0.08
        r = d * reach + up * (h * 0.76)
        t = d * (reach + 0.046) + up * h - side * 0.056
        branch(
            [root, p, q, r, t - up * 0.08, t],
            [0.175, 0.128, 0.108, 0.081, 0.053, 0.031],
            ["462341", "93334e", "c14a56", "ee7159", "f5a575", "f9deba"],
            6,
        )
        for k, node in enumerate([p, q, r, r.lerp(t, dice.uniform(0.28, 0.53))]):
            drift = side * (-1 if (k + j) % 2 else 1)
            out = drift * dice.uniform(0.15, 0.33) + d * (0.22 - 0.056 * k)
            height = dice.uniform(0.28, 0.52) - k * 0.036
            elbow = node + 0.83 * out + up * height * 0.39
            end = node + out + up * height + drift * dice.uniform(-0.056, 0.061)
            branch(
                [node, elbow, end - up * 0.061 - out * 0.088, end],
                [0.079 - k * 0.009, 0.057, 0.042, 0.024],
                ["b83f54", "dc5957", "fa9562", "fbe1ad"],
            )
            # Kinked secondary forks break up the parallel fingers.
            if k < 2:
                bud = elbow + d * 0.126 + drift * 0.034 + up * 0.153
                branch(
                    [elbow, bud, bud + up * 0.089],
                    [0.046, 0.036, 0.017],
                    ["d0575a", "f68560", "face99"],
                    4,
                )
    bake("Coral")


def fan(dice, origin, yaw, h, count):
    # Current bends the two lobes in the same direction. Offset the lace
    # out of plane so the branching web still reads from a side view.
    across = radial(yaw)
    bow = across.cross(up)
    prior = None
    for i in range(count):
        u = i / (count - 1) * 2 - 1
        height = h * (1 - 0.46 * u * u) * dice.uniform(0.91, 1.06)
        spine = [origin]
        for j in range(1, 7):
            t = j / 6
            spread = u * h * 0.49 * sin(1.46 * t)
            curl = h * (0.084 * sin(4.3 * u) * t + 0.105 * t**3)
            spine.append(
                origin
                + up * (height * t)
                + bow * curl
                + across * (spread + dice.uniform(-0.034, 0.034))
            )
        branch(
            spine,
            [0.082, 0.056, 0.048, 0.042, 0.036, 0.027, 0.016],
            ["352352", "52337d", "7354ac", "9457cd", "b075db", "db9cee", "a3f4ef"],
            4,
        )
        if prior:
            for j in (2, 3, 4, 5):
                edge = prior[j].lerp(prior[j + 1], dice.uniform(0.22, 0.78))
                branch([spine[j], edge], [0.025, 0.016], ["9664c9", "b57cd8"], 3)
            point = (prior[6] + spine[6]) * 0.5 + up * dice.uniform(-0.065, 0.085)
            joint = spine[5].lerp(point, 0.56) + bow * 0.038
            branch(
                [spine[5], joint, point],
                [0.031, 0.025, 0.012],
                ["ab6cdb", "d89df3", "a3f4ef"],
                4,
            )
        prior = spine


def build():
    # Keep the remainder of this seeded landscape unchanged. The old
    # six stems per mesh consumed two draws and three forks of four.
    for _ in range(2 * 6 * (2 + 3 * 4)):
        rng.random()
    dice = Random(1903)
    staghorn(dice)
    branch(
        [up * -0.14, up * 0.23, up * 0.57],
        [0.216, 0.117, 0.077],
        ["342344", "4b386a", "6143a4"],
        7,
    )
    fan(dice, up * 0.31, 0.46, 1.74, 11)
    fan(dice, up * 0.12, 1.92, 1.21, 7)
    bake("Fan")

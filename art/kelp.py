"""Rooted sugar kelp for the instanced Glasshouse scenery kit."""

from math import cos, pi, sin, tau
from random import Random

from region import bake, face, leaf, pick, radial, rng, u, up


def _frond(root, angle, height, reach, steps, local):
    twist = local.choice((-1, 1)) * local.uniform(0.84, 1.72)
    phase = local.uniform(0, tau)
    width = local.uniform(0.115, 0.171) * min(1, 0.62 + 0.28 * height)
    across = radial(angle).cross(up)
    # A shared ridge and darker trough on either side give the blade depth
    # even at grazing angles. The tip and exposed margins catch more light.
    palette = local.choice(
        [
            ("173f42", "287f69", "67c893", "bfe99a"),
            ("153a42", "167369", "42b9a0", "99ead0"),
            ("204c45", "378965", "81c87c", "d0ec8a"),
        ]
    )
    last, colors = (), ()
    for j in range(steps + 1):
        t = j / steps
        wave = phase + tau * t
        span = width * (0.035 + sin(pi * t) ** 0.69)
        # A submerged fan leans into one current but each blade curls back
        # at a different height. Short new growth spreads along the floor.
        center = (
            root
            + up * height * (t + 0.095 * sin(pi * t))
            + radial(angle) * reach * (t * t + 0.12 * sin(wave) * t)
            + across * (0.075 * height * sin(wave) * t)
            + radial(0.42) * height * 0.14 * t**2
        )
        normal = radial(angle + twist * t + 0.22 * sin(wave))
        side = normal.cross(up)
        ripple = 0.18 * cos(2.7 * wave)
        row = (
            center - side * span * (1 + ripple) + normal * span * (0.24 + ripple),
            center - side * span * 0.35,
            center + normal * span * 0.17,
            center + side * span * 0.35,
            center + side * span * (1 - ripple) + normal * span * (0.24 - ripple),
        )
        base = int(t > 0.15) + int(t > 0.78)
        rim, body, rib = palette[base + 1], palette[base], palette[min(3, base + 2)]
        shades = (rim, body, rib, body, rim)
        if j:
            for k in range(4):
                face(
                    (colors[k], shades[k], shades[k + 1], colors[k + 1]),
                    last[k],
                    row[k],
                    row[k + 1],
                    last[k + 1],
                )
        last, colors = row, shades


def bed():
    local = Random()
    local.setstate(rng.getstate())
    for i in range(7):
        angle = i * 2.4
        height = u(0.78, 2.93)
        root = radial(angle) * u(0.18, 0.55) - up * 0.043
        # Preserve the old ten ribbon and five lateral blade colour draws.
        # choice() consumes variable bits, so keep order and cardinality.
        for j in range(10):
            pick(range(4))
            if j % 2 == 0:
                pick(leaf)
        _frond(root, angle, height, local.uniform(0.27, 0.55), 11, local)
        if i % 3 != 1:
            _frond(root, angle + 0.91, height * 0.48, 0.56, 6, local)
    bake("Kelp")

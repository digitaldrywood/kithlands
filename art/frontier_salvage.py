import sys
from math import atan2, cos, pi, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from origin_masons import front, night, petals, right, vine
from region import (
    V,
    bake,
    box,
    brass,
    export,
    face,
    gem,
    oak,
    pick,
    radial,
    reset,
    shaft,
    u,
    up,
)

iron = "45515c"
copper = "b6793a"
gold = "ffc468"
hemp = "deae70"
moss = ["46572f", "788440", "92a658", "5f853e"]
stone = ["362c32", "53434a", "685151", "453640"]


def beam(a, b, height, width, color):
    a, b = V(a), V(b)
    d = b - a
    pitch = atan2(d.y, (d.x**2 + d.z**2) ** 0.5)
    box((a + b) / 2, (d.length, height, width), color, atan2(d.z, d.x), pitch)


def coil(axis):
    prev = []
    for i in range(145):
        direction = up * cos(i * tau / 12) + front * sin(i * tau / 12)
        center = axis + right * ((i - 72) / 144) + direction * 0.319
        row = [
            center + (right * cos(tau * j / 5) + direction * sin(tau * j / 5)) * 0.046
            for j in range(5)
        ]
        if prev:
            for j, tint in enumerate(["92643c", "bb8951", hemp, "efc78c", hemp]):
                face(tint, prev[j - 1], prev[j], row[j], row[j - 1])
        prev = row


def bucket(z):
    for i in range(12):
        a = radial((i + 0.5) * tau / 12)
        box(a * 0.34 + V((0, 0.54, z)), (0.186, 0.51, 0.053), pick(oak), i * tau / 12 + pi * 7 / 12)
    for y, c in [(0.36, iron), (0.7, copper)]:
        shaft((0, y, z), (0, y + 0.064, z), 0.385, c, 12)
    for i in range(7):
        p = radial(i * 2.4) * (0.19 if i else 0)
        gem(p + V((0, 0.8, z)), 0.093, u(0.12, 0.21), pick(["55c2a2", "a8f6ed", "218eab"]))
    for side in [-1, 1]:
        p = V((side * 0.374, 0.735, z))
        shaft(p, (0, 1.16, z), 0.032, iron, 5)
        gem(p, 0.069, 0.055, gold)
    shaft((0, 1.1, z), (0, 1.72, z), 0.041, hemp)
    shaft((0, 1.135, z), (0, 1.24, z), 0.066, copper)


def winch():
    axis = V((0, 1.74, -0.08))
    box((0, 0.119, -0.45), (1.66, 0.2, 0.24), oak[2])
    for side in [-1, 1]:
        x = 0.801 * side
        box((x, 0.104, 0), (0.41, 0.208, 1.76), oak[0])
        for end in [-1, 1]:
            z = 0.69 * end
            box((x, 0.132, z), (0.43, 0.229, 0.196), iron)
            beam((x, 0.154, z), (x, 1.81, -0.08), 0.194, 0.252, pick(oak))
            shaft((x, 0.123, z + 0.09), (x, 0.123, z + 0.13), 0.052, brass, 6)
        box((x, 1.69, -0.08), (0.33, 0.43, 0.45), oak[3])
        for y, c in [(1.53, iron), (1.865, copper)]:
            box((x, y, -0.08), (0.36, 0.079, 0.48), c)
        for a, b, r, c in [
            (0.52, 0.616, 0.494, oak[1]),
            (0.54, 0.581, 0.51, brass),
            (0.63, 1.015, 0.092, iron),
            (0.948, 1.02, 0.171, copper),
        ]:
            shaft(axis + right * (side * a), axis + right * (side * b), r, c, 16)
    shaft(axis - right * 0.53, axis + right * 0.53, 0.284, oak[2], 12)
    coil(axis)
    bucket(axis.z + 0.319)
    hub = axis + right * 1.049
    shaft(hub - right * 0.102, hub + right * 0.085, 0.151, brass, 8)
    for i in range(12):
        d = up * cos(i * tau / 12) + front * sin(i * tau / 12)
        e = up * cos((i + 1) * tau / 12) + front * sin((i + 1) * tau / 12)
        shaft(hub + d * 0.577, hub + e * 0.577, 0.073, copper, 6)
        if i % 2 == 0:
            shaft(hub + d * 0.121, hub + d * 0.678, 0.058, oak[3], 5)
            gem(hub + d * 0.576 + right * 0.062, 0.063, 0.062, gold)
    shaft(hub + front * 0.576, hub + front * 0.576 + right * 0.28, 0.068, oak[2], 7)
    for p, length in [((-0.77, 1.95, 0.16), 0.94), ((-0.85, 1.01, 0.4), 0.62), ((0.82, 0.7, 0.57), 0.42)]:
        vine(p, length, petals, colors=moss)
    bake("SunkenWinch")


def gate():
    for x in [-0.8, 0.8]:
        for y, w, h, c in [
            (0.18, 0.572, 0.36, stone[0]),
            (0.93, 0.37, 1.38, stone[2]),
            (1.57, 0.42, 0.124, iron),
            (1.71, 0.443, 0.147, copper),
        ]:
            box((x, y, -0.55), (w, h, w), c)
        for y in [0.485, 1.34]:
            box((x, y, -0.55), (0.408, 0.094, 0.418), iron)
            shaft((x, y, -0.36), (x, y, -0.308), 0.045, gold, 6)
        beam((x * 1.51, 0.089, 0.57), (x, 1.276, -0.53), 0.158, 0.142, iron)
        box((x * 1.51, 0.108, 0.57), (0.318, 0.216, 0.42), stone[1])
    box((0, 1.631, -0.55), (1.38, 0.192, 0.272), iron)
    box((0, 1.408, -0.59), (1.22, 0.287, 0.141), night)
    for i in range(-3, 4):
        box((i * 0.178, 1.415, -0.5), (0.092, 0.33, 0.073), copper)
    shaft((0, 1.411, -0.55), (0, 2.22, -0.55), 0.074, iron, 8)
    for i in range(4):
        shaft((0, 1.778 + i * 0.06, -0.55), (0, 1.809 + i * 0.06, -0.55), 0.096, brass, 8)
    hub = V((0, 2.081, -0.55))
    for i in range(10):
        d, e = radial(i * tau / 10), radial((i + 1) * tau / 10)
        shaft(hub + d * 0.331, hub + e * 0.331, 0.043, copper, 5)
        if i % 2 == 0:
            shaft(hub, hub + d * 0.325, 0.036, brass, 5)
    gem(hub, 0.132, 0.147, gold)


def sluice():
    gate()
    start = V((0, 1.126, -0.694))
    end = V((0, 0.247, 0.893))
    along = (end - start).normalized()
    normal = along.cross(right)
    beam(start - normal * 0.13, end - normal * 0.13, 0.236, 1.06, night)
    for side in [-1, 1]:
        for i in range(5):
            a = start.lerp(end, i / 5) + right * (0.574 * side)
            b = start.lerp(end, (i + 1) / 5) + right * (0.574 * side)
            beam(a, b, 0.349, 0.209, stone[(i + 1) % 4])
            beam(a + normal * 0.179, b + normal * 0.179, 0.055, 0.213, iron)
            gem((a + b) / 2 + normal * 0.214, 0.046, 0.04, brass)
    prev = []
    for i in range(11):
        center = start.lerp(end, i / 10)
        row = [center + right * (x + u(-0.034, 0.034)) + normal * u(0.01, 0.054) for x in [-0.53, -0.326, -0.128, 0.128, 0.347, 0.53]]
        if prev:
            for j, tints in enumerate([["7b241b", "ae3318"], ["f4621a", "ff9029"], ["ffe880", "ffcb47"], ["fb7c1e", "ffab40"], ["721f22", "d54812"]]):
                face(pick(tints), prev[j], row[j], row[j + 1], prev[j + 1])
        prev = row
        if i in [3, 7, 8, 9]:
            beam(center - right * 0.573 + normal * 0.119, center + right * 0.573 + normal * 0.119, 0.068, 0.071, iron)
        elif i not in [0, 10]:
            for side in [-1, 1]:
                gem(center + right * (u(0.24, 0.438) * side) + normal * 0.06, u(0.057, 0.134), u(0.07, 0.125), pick(stone))
    box((0, 0.077, 0.798), (1.41, 0.154, 0.47), stone[0])
    for i in range(9):
        gem((i * 0.118 - 0.472, 0.18, 0.962), 0.087, u(0.103, 0.159), pick(stone + ["d54812"]))
    bake("SlagSluice")


if __name__ == "__main__":
    reset()
    winch()
    sluice()
    export("frontier_salvage")

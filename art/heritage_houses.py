"""Blender -b --factory-startup --python-exit-code 1 -P art/heritage_houses.py.

One assembly per homeland. Door is +Z, side walls cut independently,
perimeter controls stay on the floor when the camera looks through a wall.
"""

import json
import sys
from math import atan2, cos, sin, tau
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from origin_masons import (
    arched,
    band,
    bloom,
    bronze,
    front,
    gold,
    ice,
    lantern,
    medallion,
    night,
    right,
    tone,
    vine,
)
from origin_rooms import dyes
from origin_trades import bell, feather
from region import (
    V,
    bake,
    box,
    brass,
    export,
    face,
    gem,
    leaf,
    oak,
    oval,
    pick,
    radial,
    reset,
    shaft,
    u,
    up,
)

sides = (-1, 1)
organic = ("mira", "oren", "fenn")
industrial = ("alden", "rook", "brin")


def inlay(key, trim, glow):
    def tile(color, *points, angle=0, level=0):
        line = radial(angle)
        across = radial(angle - tau / 4)
        center = up * (0.038 + level * 0.003)
        area = sum(
            x * b - y * a for (x, y), (a, b) in zip(points, points[1:] + points[:1])
        )
        ring = points if area > 0 else reversed(points)
        face(color, *(center + line * x + across * y for x, y in ring))

    def gem_at(x, y, w, h, angle=0):
        tile(trim, (x, y - h), (x - w, y), (x, y + h), angle=angle)
        tile(glow, (x, y - h), (x + w, y), (x, y + h), angle=angle)

    def waves(y, size):
        for i in range(-3, 3):
            x = i * size
            height = y + (i % 2) * 0.11
            end = 2 * y + 0.11 - height
            tile(
                glow,
                (x, height),
                (x + size, end),
                (x + size, end - 0.09),
                (x, height - 0.09),
            )

    def leaves(y, width):
        for s in sides:
            tip = (s * width, y + 0.65)
            tile(trim, (s * 0.06, y), (s * 0.35, y + 0.5), tip)
            tile(glow, (s * 0.06, y), (s * 0.7, y + 0.09), tip)

    def fire(y, scale):
        for s in sides:
            points = [
                (0, 0),
                (0.51, 0.22),
                (0.67, 0.65),
                (0.46, 1.19),
                (0.29, 0.85),
                (0, 1.75),
            ]
            tile(
                trim if s < 0 else glow,
                *((s * x * scale, y + z * scale) for x, z in points)
            )
        tile(
            "ffe8a1",
            (-0.25 * scale, y + 0.42 * scale),
            (0, y + 0.12 * scale),
            (0.25 * scale, y + 0.42 * scale),
            (0, y + scale),
            level=1,
        )

    if key == "alden":
        tile(trim, (-1.43, -0.22), (1.43, -0.22), (0.85, -0.65), (-0.83, -0.65))
        tile(glow, (-0.14, 1.43), (-0.14, -0.12), (-1.29, -0.12))
        tile(trim, (0, 1.19), (1.17, -0.12), (0, -0.12))
        tile(glow, (0, 1.45), (0.7, 1.21), (0.21, 1.15))
        waves(-0.93, 0.36)
        waves(-1.24, 0.23)
    elif key == "rook":
        fire(-0.26, 1)
        for s in sides:
            tile(trim, (0, -0.38), (s * 1.32, -0.05), (s * 0.84, -0.81))
            tile(glow, (s * 0.07, -0.5), (s * 0.72, -0.88), (s * 0.07, -1.48))
            gem_at(s * 1.07, 0.53, 0.15, 0.34)
    elif key == "mira":
        gem_at(0, 0.61, 0.36, 0.88)
        leaves(-0.29, 1.34)
        for s in sides:
            tile(glow, (s * 0.2, 0.12), (s * 0.81, 1.04), (s * 0.7, 0.43))
        waves(-0.68, 0.42)
        waves(-1.02, 0.34)
        gem_at(0, -1.34, 0.22, 0.14)
    elif key == "brin":
        for i in range(12):
            a = tau * i / 12
            tile(
                trim if i % 2 else glow,
                (-0.21, 1.01),
                (0.21, 1.01),
                (0.17, 1.48),
                (-0.17, 1.48),
                angle=a,
            )
            tile(
                trim,
                (-0.22, 0.83),
                (0.22, 0.83),
                (0.29, 1.09),
                (-0.29, 1.09),
                angle=a,
                level=1,
            )
        for i in range(4):
            gem_at(0, 0.53, 0.18, 0.36, tau * i / 4)
        gem_at(0, 0, 0.18, 0.18)
    elif key == "kest":
        gem_at(0, 0.52, 0.46, 0.94)
        for s in sides:
            for i in range(3):
                y = 0.57 - i * 0.29
                x = 1.31 - i * 0.21
                tile(
                    glow if i == 1 else trim,
                    (s * 0.51, y),
                    (s * x, y + 0.28),
                    (s * (x - 0.18), y),
                    (s * 0.43, y - 0.22),
                )
            tile(trim, (s * 0.08, -0.44), (s * 0.76, -1.17), (s * 0.22, -1.37))
    elif key == "fenn":
        for s in sides:
            tile(
                trim if s < 0 else glow,
                (0, 1.28),
                (s * 0.25, 1.28),
                (s * 0.2, 0.74),
                (s * 0.71, 0.23),
                (s * 0.61, -0.34),
                (s * 0.31, -0.55),
                (0, -0.55),
            )
            gem_at(s * 1.05, 0.08, 0.18, 0.47)
        tile(glow, (-0.36, 1.38), (0.36, 1.38), (0.36, 1.5), (-0.36, 1.5))
        tile(
            "29637d", (-0.55, 0.16), (0.52, -0.01), (0.27, -0.4), (-0.29, -0.4), level=1
        )
        waves(-0.83, 0.39)
        waves(-1.16, 0.29)
    elif key == "vara":
        for i in range(6):
            a = tau * i / 6
            gem_at(0, 0.89, 0.14, 0.66, a)
            for s in sides:
                tile(
                    trim,
                    (s * 0.08, 0.81),
                    (s * 0.45, 1.2),
                    (s * 0.39, 0.91),
                    (s * 0.11, 0.63),
                    angle=a,
                    level=1,
                )
        gem_at(0, 0, 0.25, 0.25)
    elif key == "oren":
        leaves(0.44, 1.03)
        gem_at(0, -0.42, 0.52, 0.91)
        for s in sides:
            tile(
                trim,
                (s * 0.41, -1.32),
                (s * 1.19, -0.81),
                (s * 1.43, 0.22),
                (s * 0.97, -0.42),
            )
            tile(glow, (s * 0.67, -0.27), (s * 1.17, 0.43), (s * 0.35, 0.23))
    elif key == "sol":
        fire(-0.26, 0.96)
        tile(trim, (-1.35, -0.35), (1.35, -0.35), (0.48, -0.91), (-0.48, -0.91))
        tile(glow, (-0.71, -1.31), (0.71, -1.31), (0.23, -1.01), (-0.23, -1.01))
        for s in sides:
            gem_at(s * 0.94, 0.28, 0.12, 0.31)
            gem_at(s * 1.28, 0.19, 0.08, 0.2)
    else:
        raise ValueError(key)


def deck(key, c, base, trim, glow):
    wood = key in ("alden", "kest", "oren")
    for i in range(16):
        count = 2 if wood else 6 + i % 2
        for j in range(count):
            w = 10.76 / count
            box(
                ((j + 0.5) * w - 5.38, -0.104, (i - 7.5) * 0.544),
                (w - 0.009, 0.245, 0.535),
                pick(oak) if wood else tone(base, u(1.1, 1.53)),
            )
    for i in range(7):
        box(
            (0, -0.115, 4.47 + i * 0.385),
            (2.71, 0.249, 0.377),
            pick(oak) if wood else tone(base, u(1.15, 1.45)),
        )
    # Axis bars and inlaid circular mosaic.
    for x in sides:
        box((x * 1.19, 0.024, 2.86), (0.077, 0.006, 3.02), trim)
        box((x * 3.12, 0.025, 0.92), (3.33, 0.006, 0.09), trim)
    shaft((0, 0.021, 0), (0, 0.032, 0), 2.13, c, 40)
    for r, color in [(2.15, trim), (1.94, night), (1.7, trim)]:
        for i in range(32):
            a = radial(i * tau / 32)
            b = radial((i + 1) * tau / 32)
            p = up * 0.04
            face(color, p + a * r, p + a * (r - 0.076), p + b * (r - 0.076), p + b * r)
    inlay(key, trim, glow)
    bake(key + "Deck")


def opening(key, p, n, c, base, trim, glow):
    t = up.cross(n)
    m = p + up * 0.74
    if key == "fenn":
        shaft(m - n * 0.02, m + n * 0.05, 0.636, c, 21)
        for j in range(9):
            a = up * sin(tau * j / 9) + t * cos(tau * j / 9)
            q = m + n * 0.085
            shaft(q, q + a * 0.54, 0.013, trim, 4, 0.122)
            oval(q + a * 0.54, 0.083, 0.083, 0.083, glow)
        oval(m + n * 0.14, 0.158, 0.158, 0.158, "ffdec9")
    elif key == "oren":
        for j in range(11):
            q = p + t * (j - 5) * 0.094
            shaft(q - up * 0.37, q + up * u(1.62, 1.9), 0.052, pick(leaf))
        for j in range(5):
            q = p + up * j * 0.316 + n * 0.063
            shaft(q - t * 0.57, q + t * 0.57, 0.044, trim)
        band(m + n * 0.128, 0.36, 0.063, glow, 12, n)
    elif key in ("brin", "rook"):
        shaft(m, m + n * 0.071, 0.635, night, 8)
        band(m + n * 0.079, 0.666, 0.093, trim, 8, n)
        if key == "rook":
            shaft(m + n * 0.08, m + n * 0.085, 0.494, "e44e26", 9)
            for j in range(5):
                q = m + n * 0.112 + up * (j - 2) * 0.185
                shaft(q - t * 0.475, q + t * 0.475, 0.061, base, 5)
        else:
            for side in sides:
                a = t * side * 0.521
                shaft(p + a - up * 0.61, p + a + up * 1.964, 0.102, trim, 5)
                shaft(p + a, m + n * 0.15, 0.081, trim, 5)
            gem(m + n * 0.182, 0.224, 0.462, glow, 5)
    elif key == "kest":
        q = m + up * 0.98
        shaft(q - t * 0.61, q + t * 0.61, 0.067, trim)
        for side in sides:
            a = t * side * 0.527
            face(c, q, q + a, p + a - up * 0.269, p + up * 0.277)
            shaft(q + a, p + a - up * 0.269, 0.041, trim, 4)
            shaft(
                m + n * 0.05,
                m + n * 0.05 + t * side * 0.373 + up * 0.388,
                0.053,
                glow,
                4,
            )
    elif key == "vara":
        face(c, m + up * 0.992, m + t * 0.573, m - up * 0.992, m - t * 0.573)
        for j in range(8):
            a = t * cos(tau * j / 8) + up * sin(tau * j / 8)
            shaft(m + n * 0.064, m + n * 0.064 + a * 0.624, 0.079, pick(ice), 5, 0.021)
        band(m + n * 0.083, 0.441, 0.042, trim, 12, n)
    elif key == "sol":
        medallion(m, 0.657, c, 8, n)
        for j in range(8):
            a = t * cos(tau * j / 8) + up * sin(tau * j / 8)
            gem(m + n * 0.036 + a * 0.401, 0.102, 0.141, glow if j % 2 else trim)
    else:
        arched(p, 0.41, 0.91, c, trim, normal=n)
        if key == "mira":
            for side in sides:
                q = p + t * 0.535 * side
                shaft(q, q + up * 1.35, 0.071, pick(leaf), 5)
                bloom(q + up * 1.37, 0.228, glow)


def wall(key, name, n, c, base, trim, glow):
    wide = name in ("Entry", "Gallery")
    beam = 5.46 if wide else 4.48
    center = n * (4.47 if wide else 5.47)
    tangent = up.cross(n)
    yaw = atan2(tangent.z, tangent.x)

    def beam_at(x, y, z, width, height, depth, col):
        box(center + tangent * x + up * y + n * z, (width, height, depth), col, yaw)

    # Mixed plaster and timber, staggered bricks or fluted pearl screens.
    for s in sides:
        gap = 1.46 if name == "Entry" else 0
        w = beam - gap
        width = w / 3
        beam_at(s * (gap + w / 2), 1.85, 0, w, 3.68, 0.22, tone(base, 0.76))
        for i in range(3):
            x = s * (gap + width * (i + 0.5))
            if key in ("brin", "sol", "rook", "vara"):
                for j in range(6):
                    beam_at(
                        x,
                        0.31 + 0.617 * j,
                        0,
                        width - 0.014,
                        0.604,
                        0.33,
                        tone(base, u(1.32, 1.8)),
                    )
            else:
                beam_at(x, 1.85, 0, width - 0.01, 3.7, 0.31, tone(base, u(1.43, 1.78)))
            for sign in sides:
                p = center + tangent * x + n * 0.183 * sign + up * 1.38
                if key == "brin" and name == "Gallery" and i == 0 and sign == -1:
                    continue
                if i == 1 or (name != "Entry" and i == 0 and wide):
                    opening(key, p, n * sign, c, base, trim, glow)
                elif key in organic:
                    vine(p + up * 2.02, u(0.74, 1.52), [glow])
                elif i == 2:
                    # Boards around the inset working shelves.
                    for j in range(3):
                        loc = p + up * (0.51 * j)
                        beam_at(x, loc.y, 0.263 * sign, width * 0.83, 0.066, 0.23, trim)
                        for k in range(3):
                            q = (
                                loc
                                + tangent * (k - 1) * 0.25
                                + up * 0.035
                                + n * (0.081 * sign)
                            )
                            shaft(
                                q,
                                q + up * u(0.17, 0.39),
                                0.09,
                                pick((c, trim, base)),
                                6,
                                0.069,
                            )
        x = s * (beam - 0.21 if not gap else gap + 0.09)
        p = center + tangent * x
        shaft(p, p + up * 3.7, 0.247, base, 8, 0.163)
        for h in (0.14, 0.54, 3.26, 3.56):
            shaft(p + up * h, p + up * (h + 0.142), 0.285, trim, 8)
        if name == "Entry":
            lantern(p + n * 0.428 + up * 2.36, glow)
            shaft(p + up * 2.66, p + n * 0.441 + up * 2.66, 0.046, trim)
        beam_at(s * (gap + w / 2), 0.39, 0, w, 0.59, 0.47, base)
        beam_at(s * (gap + w / 2), 0.74, 0, w, 0.081, 0.492, trim)
    beam_at(0, 3.55, 0, beam * 2, 0.38, 0.46, base)
    beam_at(0, 3.42, 0, beam * 2, 0.069, 0.51, trim)
    if name == "Entry":
        for s in sides:
            shaft(
                center + tangent * 1.46 * s + up * 2.54,
                center + tangent * 0.71 * s + up * 3.49,
                0.13,
                trim,
                6,
            )
        medallion(center + n * 0.315 + up * 3.28, 0.42, c, 6)
    if name == "Gallery":
        backboard(c, trim)
    bake(key + name)


def backboard(c, trim):
    hub = V((0, 2.88, -2.97))
    back = hub - front * 1.01
    for i in range(-6, 7):
        box(back + right * i * 0.246 - up * 0.128, (0.241, 1.82, 0.09), tone(c, 0.57 if i % 2 else 0.65))
    for s in sides:
        panel = back + right * s * 1.024 - up * 1.56
        box(panel, (1.232, 1.08, 0.11), night)
        for j in range(5):
            box(panel + right * (j - 2) * 0.23 + front * 0.051, (0.217, 0.93, 0.07), tone(c, 0.72))
        for edge in sides:
            box(panel + right * edge * 0.587 + front * 0.068, (0.043, 1.06, 0.071), trim)
        medallion(panel + front * 0.103, 0.221, c, 6)
        post = back + right * s * 1.62
        box(post - up * 0.128, (0.116, 2.04, 0.17), night)
        for h in (-0.97, 0.68):
            tip = post + up * h + front * 0.086
            shaft(tip, tip + front * 0.048, 0.072, trim, 8)
        box(back + up * (s * 0.93 - 0.128), (3.38, 0.08, 0.14), trim)


def bearing(key, base, trim):
    hub = V((0, 2.88, -2.97))
    hanging = key in ("mira", "fenn", "rook", "brin")
    height = 3.836 if hanging else hub.y
    depth = -3.89 if hanging else -3.978
    crown = V((0, height, depth))
    box(crown, (3.55, 0.166, 0.142), tone(base, 1.18))
    for s in sides:
        foot = V((s * 1.62, 0, -3.852))
        box(foot + up * (height / 2), (0.163, height, 0.192), base)
        box(foot + up * 0.084, (0.35, 0.168, 0.59), night)
        box(foot + up * 0.21, (0.238, 0.116, 0.292), trim)
        shaft(foot + up * 0.74, foot + front * 0.245 + up * 0.15, 0.057, bronze, 6)
        joint = crown + right * (1.62 * s)
        shaft(joint - up * 0.53, joint - right * (0.52 * s), 0.069, trim, 6)
        box(joint, (0.202, 0.23, 0.19), bronze)
        shaft(joint - front * 0.114, joint + front * 0.114, 0.049, gold, 8)
    if hanging:
        box(hub - front * 0.45 + up * 0.956, (0.25, 0.14, 1.23), night)
        shaft(hub + up * (0.41 if key == "brin" else 0), hub + up * 0.963, 0.066, bronze)
        shaft(hub + up * 0.83, hub + up * 0.92, 0.125, gold)
    else:
        shaft(crown, hub, 0.096, bronze)
        shaft(crown, crown + front * 0.154, 0.23, trim, 12, 0.144)


def roof(key, c, base, trim, glow):
    peak = {
        "alden": 2.1,
        "rook": 1.33,
        "brin": 0.65,
        "fenn": 2.25,
        "kest": 2.46,
        "vara": 3.3,
        "mira": 2.8,
        "oren": 1.65,
        "sol": 2.22,
    }[key]
    hip = key in ("brin", "sol", "mira", "fenn")

    def point(i, t):
        a = (i % 48) / 48 * tau
        r = radial(a)
        scale = 1 / max(abs(r.x), abs(r.z))
        x, z = r.x * scale * 6.03, r.z * scale * 5.03
        y = 3.78 + peak * t
        if key in organic:
            y += 0.293 * sin(7 * a) * (1.0 - t)
        if key in ("kest", "vara"):
            y += 0.62 * (abs(x * z) / 30) ** 5 * (1.0 - t)
        return V((x * (1.0 - t), y, z * (1.0 - t if hip else 1.0 - 0.36 * t)))

    for i in range(48):
        for j in range(6):
            q, r = j / 6, (j + 1) / 6
            a, b, d, e = point(i, q), point(i + 1, q), point(i + 1, r), point(i, r)
            col = tone(c, u(0.84, 1.17) * (1.21 if j % 2 else 1))
            face(col, a, b, d) if (d - e).length < 0.001 else face(col, a, b, d, e)
            if j % 2 == 0:
                shaft(a, b, 0.065 if j == 0 else 0.035, trim if j == 0 else base, 4)
        if i % 6 == 0:
            shaft(point(i, 0), point(i, 1), 0.087, trim, 6)
    top = up * (3.78 + peak)
    if not hip:
        shaft(top - front * 3.3, top + front * 3.3, 0.156, trim)
    if key in ("brin", "rook", "alden"):
        for s in sides:
            p = top + front * s * (0.86 if hip else 2.29)
            shaft(p - up * 0.81, p + up, 0.65, base, 8, 0.462)
            shaft(p + up * 0.93, p + up * 1.11, 0.55, trim, 8)
            shaft(p + up * 1.11, p + up * 1.12, 0.42, night, 8)
    elif key in organic:
        for i in range(9):
            p = top + radial(i * tau / 9) * 0.84
            shaft(top, p + up * u(0.29, 1.13), 0.223, trim, 6, 0.021)
        gem(top + up * 0.37, 0.45, 0.91, glow)
    else:
        shaft(top, top + up * 1.52, 0.109, trim)
        gem(top + up * 1.55, 0.208, 0.52, glow)
        if key == "kest":
            feather(top + up * 1.3, right * 1.7, 0.29, trim)
    bake(key + "Canopy")


def machine(key, c, base, trim, glow):
    # Moving pieces are local to the axle at the back of the room.
    o = V((0, 0, 0))
    if key == "alden":
        for z in (-0.21, 0.21):
            band(front * z, 1.22, 0.16, trim, 24)
        for i in range(12):
            p = up * cos(i * tau / 12) + right * sin(i * tau / 12)
            shaft(o, p * 1.17, 0.084, pick(oak))
            shaft(p * 1.14 - front * 0.28, p * 1.14 + front * 0.28, 0.12, pick(oak), 6)
        medallion(front * 0.26, 0.4, c)
    elif key == "rook":
        for i in range(9):
            p = radial(i * tau / 9) * 0.82
            shaft(o, p, 0.08, trim)
            oval(p, 0.24, 0.23, 0.24, "de4821")
            gem(p + up * 0.24, 0.094, 0.12, leaf[i % 4])
        gem(o, 0.36, 0.76, glow)
    elif key == "mira":
        for i in range(7):
            p = radial(i * tau / 7) * 0.856
            h = 1.0 - 0.062 * i
            shaft(p - up * h, p + up * h, 0.11, trim, 8)
            bell(p - up * h, 0.16)
            shaft(o, p + up * h, 0.048, base)
        gem(o, 0.23, 0.63, glow)
    elif key == "brin":
        shaft(-right * 1.3, right * 1.3, 0.068, trim)
        for s in sides:
            for i in range(3):
                p = right * s + radial(i * tau / 3) * 0.39
                shaft(right * s, p - up * 0.76, 0.021, gold)
            shaft(right * s - up * 0.97, right * s - up * 0.76, 0.139, trim, 12, 0.443)
            gem(right * s - up * 0.69, 0.19, 0.2, glow)
    elif key == "kest":
        for s in sides:
            face(c, o + up * 1.18, right * s * 1.22, o - up * 1.17)
            for j in range(5):
                feather(
                    right * s * 0.51,
                    right * s * (0.78 + j * 0.119) + up * (0.39 - j * 0.174),
                    0.114,
                    trim,
                )
        shaft(-up * 1.28, up * 1.32, 0.045, gold)
        shaft(-right * 1.26, right * 1.26, 0.045, gold)
    elif key == "fenn":
        for i in range(8):
            p = radial(i * tau / 8) * 0.766
            shaft(o, p, 0.044, gold)
            shaft(p - up * 0.32, p + up * 0.18, 0.175, c, 8, 0.229)
            shaft(p + up * 0.18, p + up * 0.36, 0.229, glow, 8, 0.094)
            shaft(p + up * 0.36, p + up * 0.51, 0.094, trim)
        oval(o, 0.42, 0.51, 0.42, glow)
    elif key == "vara":
        for i in range(12):
            a = up * cos(i * tau / 12) + right * sin(i * tau / 12)
            shaft(o, a * 1.23, 0.086, pick(ice), 5, 0.012)
            for s in sides:
                shaft(
                    a * 0.67,
                    a * 1.02 + a.cross(front) * s * 0.22,
                    0.051,
                    trim,
                    5,
                    0.018,
                )
        band(o, 0.84, 0.075, trim)
        gem(o, 0.23, 0.57, glow)
    elif key == "oren":
        for s in sides:
            shaft(right * s + up * 0.712, right * s - up * 0.47, 0.067, trim)
            for j in range(5):
                a = right * s + front * (j - 2) * 0.143
                shaft(
                    a - up * 0.47, front * (j - 2) * 0.143 - up * 0.814, 0.11, pick(oak)
                )
        bloom(-up * 0.32, 0.373, glow)
    else:
        bell(up * 0.58, 1.09)
        for y, r in [(0.137, 0.672), (0.473, 0.741), (0.772, 0.847)]:
            edge = up * (0.58 - y * 1.09)
            shaft(edge + up * 0.017, edge - up * 0.017, r * 1.09 + 0.02, gold, 12)
        for j in range(12):
            normal = radial((j + 0.5) * tau / 12)
            rivet = normal * 0.772 + up * 0.224
            shaft(rivet - normal * 0.06, rivet + normal * 0.015, 0.048, gold, 6)
        for s in sides:
            bell(right * 1.24 * s + up * 0.28, 0.296)

    if key == "sol":
        shaft(-right * 1.31 + up * 0.604, right * 1.31 + up * 0.604, 0.083, bronze)
        for s in sides:
            p = right * s * 1.24 + up * 0.28
            shaft(p, p + up * 0.33, 0.052, gold)
        shaft(o, up * 0.62, 0.073, bronze)
    if key == "brin":
        shaft(o, up * 0.97, 0.059, gold)
    if key == "oren":
        shaft(-right + up * 0.65, right + up * 0.65, 0.08, trim)
        shaft(-up * 0.32, up * 0.65, 0.074, bronze)
    if key in ("alden", "vara", "oren", "kest"):
        for j in range(8):
            a = up * cos(j * tau / 8) + right * sin(j * tau / 8)
            p = a * 1.141 + front * 0.204 if key == "alden" else a * 0.112 + front * 0.12
            shaft(p, p + front * 0.042, 0.033, gold, 6)
        if key != "alden":
            shaft(-front * 0.13, front * 0.134, 0.173, bronze, 16)

    def finish(tint, points):
        if tint in (gold, bronze, brass) or (tint == trim and key != "kest"):
            surface = 1
        elif tint == glow:
            surface = 2
        elif key == "kest":
            surface = 3
        elif tint in ice:
            surface = 5
        elif tint in oak or tint == base:
            surface = 0
        else:
            surface = 4
        return [(surface, 0)] * len(points)

    bake(key + "Mechanism", finish)


def furniture(key, c, base, trim, glow):
    # Pair of relic displays on the perimeter, clear of every console.
    for s in sides:
        p = right * s * 3.59 - front * 4.21
        box(p + up * 0.42, (2.1, 0.8, 0.56), base)
        box(p + up * 0.86, (2.18, 0.12, 0.63), trim)
        if key in ("oren", "rook", "mira"):
            for i in range(4):
                q = p + right * (i - 1.5) * 0.486 + up * 0.92
                shaft(q, q + up * 0.41, 0.14, c, 8, 0.21)
                bloom(q + up * u(0.39, 0.63), 0.24, pick([glow, c, leaf[2]]))
        elif key in ("vara", "brin"):
            for i in range(9):
                q = p + right * (i - 4) * 0.201 + up * 0.92
                box(q + up * 0.28, (0.173, u(0.36, 0.81), 0.39), pick([base, c, trim]))
                box(q + up * 0.38, (0.177, 0.033, 0.396), glow)
        elif key in ("kest", "alden"):
            for i in range(5):
                q = p + right * (i - 2) * 0.381 + up * 0.92
                shaft(q, q + up * 0.77, 0.114, pick(oak))
                for j in range(4):
                    shaft(
                        q + up * (0.11 + j * 0.12),
                        q + up * (0.219 + j * 0.12),
                        0.169,
                        c if i % 2 else trim,
                        8,
                    )
        else:
            for i in range(7):
                q = p + right * (i - 3) * 0.295 + up * 0.92
                h = u(0.18, 0.71)
                shaft(q, q + up * h, 0.093, trim if key == "sol" else c)
                gem(q + up * (h + 0.084), 0.065, 0.121, glow)
    for i, n in enumerate([right, front, -right]):
        p = [V((-5.14, 0, 0.9)), V((0, 0, -4.14)), V((5.14, 0, 0.9))][i]
        q = p + up * 0.87
        shaft(p, q, 0.35, base, 8, 0.24)
        shaft(q - up * 0.094, q + up * 0.073, 0.376, trim, 8)
        medallion(q + n * 0.33 - up * 0.37, 0.186, c, 4, n)
    box((1.24, 0.66, 4.39), (0.25, 1.32, 0.21), base)
    box((1.24, 1.28, 4.52), (0.67, 0.45, 0.08), trim)
    for y in (1.18, 1.28, 1.38):
        box((1.24, y, 4.565), (0.412, 0.039, 0.013), base)
    bearing(key, base, trim)
    bake(key + "Relics")


def station(label, c, base, trim, glow):
    # Personal objects, stored in the same order as the public site labels.
    o = V((0, 0, 0))
    if label == "Bell":
        bell(up * 0.239, 0.29)
        band(up * 0.26, 0.075, 0.037, trim)
    elif label in ("Drum", "Rope", "Crank"):
        shaft(-up * 0.21, up * 0.21, 0.2, base, 14)
        for s in sides:
            shaft(up * 0.21 * s, up * 0.26 * s, 0.27, trim, 14)
        if label == "Drum":
            shaft(up * 0.26, up * 0.27, 0.227, "dac5a2", 14)
            for i in range(8):
                a = radial(i * tau / 8) * 0.231
                shaft(a - up * 0.2, a + up * 0.2, 0.014, glow, 4)
        elif label == "Rope":
            for i in range(6):
                shaft(
                    up * (i * 0.071 - 0.206),
                    up * (i * 0.071 - 0.139),
                    0.23,
                    "bea575",
                    14,
                )
        else:
            shaft(up * 0.29, up * 0.29 + right * 0.258, 0.041, gold)
            shaft(up * 0.29 + right * 0.258, up * 0.413 + right * 0.258, 0.056, base)
    elif label in ("Ash", "Soil", "Coal", "Sand"):
        shaft(-up * 0.24, o, 0.176, trim, 12, 0.328)
        for i in range(9):
            a = radial(i * 2.4) * u(0.09, 0.17)
            gem(
                a + up * u(0, 0.083),
                0.16,
                u(0.11, 0.25),
                {"Ash": "bebab0", "Soil": "633020", "Coal": "31252c", "Sand": "e2b077"}[
                    label
                ],
            )
        if label == "Coal":
            gem(up * 0.148, 0.157, 0.16, "ff8431")
    elif label in ("Flame", "Wick", "Oil"):
        shaft(-up * 0.27, o, 0.167, c, 8, 0.22)
        shaft(-up * 0.043, up * 0.047, 0.235, trim, 8)
        gem(up * 0.14, 0.14, 0.268, "ffa93a" if label != "Oil" else glow)
        gem(front * 0.078 + up * 0.125, 0.082, 0.178, "fff8bd")
    elif label in ("Glass", "Mist", "Rain", "Ink"):
        shaft(-up * 0.26, up * 0.087, 0.169, c, 10, 0.23)
        shaft(up * 0.087, up * 0.19, 0.23, glow, 10, 0.089)
        shaft(up * 0.19, up * 0.29, 0.089, trim)
        gem(up * 0.31, 0.11, 0.07, glow)
        for i in range(5):
            gem(radial(tau * i / 5) * 0.212, 0.046, 0.081, glow)
    elif label in ("Root", "Vine", "Reed", "Seed"):
        shaft(-up * 0.25, -up * 0.069, 0.186, trim, 9, 0.236)
        if label == "Seed":
            oval(up * 0.071, 0.182, 0.221, 0.182, "efb84b")
            bloom(up * 0.265, 0.127, glow)
        else:
            for i in range(7):
                a = radial(i * 2.4)
                b = a * 0.23 + up * u(0.15, 0.44)
                shaft(a * 0.103 - up * 0.076, b, 0.024, pick(leaf))
                gem(b, 0.068, 0.084, trim if label == "Reed" else glow)
    elif label in ("Gale", "Wing", "Tail"):
        for s in range(-1, 2):
            feather(-up * 0.27, up * 0.618 + right * s * 0.203, 0.106, glow if s else c)
        shaft(-up * 0.27, -up * 0.147, 0.067, trim)
    elif label == "Latch":
        box(o, (0.423, 0.446, 0.163), trim)
        band(up * 0.181, 0.166, 0.055, gold)
        shaft(front * 0.085, front * 0.093, 0.06, base)
        box(front * 0.089 - up * 0.07, (0.064, 0.094, 0.036), night)
    elif label == "Chain":
        for i in range(3):
            band(up * (i - 1) * 0.19, 0.147, 0.047, gold, 12, front if i % 2 else right)
    elif label == "Seal":
        shaft(-up * 0.21, -up * 0.114, 0.23, trim, 10)
        shaft(-up * 0.114, up * 0.15, 0.141, base, 8, 0.103)
        oval(up * 0.165, 0.186, 0.147, 0.186, c)
    elif label == "Ice":
        for i in range(6):
            gem(radial(i * 2.4) * 0.163, 0.127, u(0.235, 0.387), pick(ice))
    else:
        raise ValueError(label)


houses = {
    item["id"]: item["heritage"]
    for item in json.loads(
        (Path(__file__).resolve().parents[1] / "shared/field_origins.json").read_text()
    )["stories"]
}
reset()
for key, colors in dyes.items():
    deck(key, *colors)
    for label, n in [
        ("Entry", front),
        ("Gallery", -front),
        ("West", -right),
        ("East", right),
    ]:
        wall(key, label, n, *colors)
    roof(key, *colors)
    machine(key, *colors)
    furniture(key, *colors)
    for i, label in enumerate(houses[key]["controls"]):
        station(label, *colors)
        bake(key + "Signal" + str(i))
export("heritage_houses")

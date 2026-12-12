"""Boss and Reckoning anatomy. Geometry positions are in Godot rest space.

Build with Blender -b --factory-startup -P art/sovereigns.py. Boss identity
comes from the Go frame's kind field. Colour is never an identity key.
"""

from pathlib import Path
from math import sin, cos, tau, pi
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from nocturnes import Piece, X, Y, Z, V, blend, emit, parts
from reliquary import finish, band, fit_cowl, NECK

finish("Hammered electrum", "ffa949", 0.32, 0.59)
gold, brass, bronze, ivory, coal, blue, iron = (
    "ffd794",
    "c3914d",
    "815331",
    "f7eac4",
    "221928",
    "254055",
    "526074",
)
sides = [-1, 1]


def radial(t):
    return X * cos(t) + Z * sin(t)


def part(id, joint, origin, motion="Still"):
    # The glTF mesh will be mounted directly on the requested joint.
    p = Piece(f"{id}__{joint}__{motion}", origin)
    p.bind = V(origin)
    return p


def spine(p, path, base, tip, metal=0, n=8):
    p.sweep(
        [(pt, w, w) for pt, w in path],
        lambda j, a, v: blend(
            base, tip, 0.08 * cos(a * 4) + (j / (len(path) - 1)) ** 1.4
        ),
        n,
        metal,
    )


def rose(p, at, k):
    for i in range(11):
        angle = i * 2.4
        direction = X * cos(angle) + Y * sin(angle) + Z * (0.52 + 0.17 * sin(angle * 3))
        p.lock(
            at,
            direction * k * (1.0 - 0.048 * i),
            Z,
            0.57 * k,
            blend("f17b72", "9b162f", i / 11),
            "571b36",
        )
    p.oval(gold, at + Z * k * 0.69, 0.24 * k, 0.19 * k, 0.24 * k, 7, 2)


def ruff(p, palette):
    for i in range(19):
        a = tau * i / 19
        d = X * cos(a) + Y * sin(a)
        q = V((0, 0.875, 0.401)) + d * 0.245
        p.lock(
            q,
            d * (0.244 + 0.073 * sin(i * 3.5)) - Z * 0.224,
            d,
            0.105,
            palette[i % len(palette)],
        )


def vesper():
    body = part("warden_hound", "Beast", (0, 0.68, 0))
    ruff(body, ["b6b3bf", "ede3cc", "a49db5"])
    # Two braids of hawthorn twisting around the collar.
    for strand in sides:
        last = None
        for i in range(37):
            a = i * tau / 36
            d = X * cos(a) + Y * sin(a)
            p = (
                V((0, 0.899, 0.441))
                + d * (0.335 + strand * 0.021 * sin(5 * a))
                + Z * (strand * 0.053 * cos(5 * a))
            )
            if last is not None:
                body.line("674438" if strand < 0 else "ac7947", last, p, 0.031, n=6)
            last = p
            if i % 3 == 0:
                spine(
                    body,
                    [
                        (p, 0.041),
                        (p + d * 0.099 + Z * 0.02, 0.027),
                        (p + d * 0.18 - Z * 0.036, 0.003),
                    ],
                    bronze,
                    ivory,
                )
            if i in (0, 4, 8, 12, 16, 20) and strand > 0:
                rose(body, p + d * 0.094 + Z * 0.065, 0.154)
    band(body, gold, (0, 0.541, 0.541), 0.087, 0.117, 0.016, vertical=True)
    body.oval("a12039", (0, 0.541, 0.541), 0.058, 0.087, 0.037, 10, 1)
    head = part("warden_hound", "Snout", (0, 0.97, 0.47))
    for s in sides:
        q = V((s * 0.129, 1.17, 0.788))
        spine(
            head,
            [
                (q, 0.057),
                ((s * 0.296, 1.33, 0.694), 0.042),
                ((s * 0.315, 1.53, 0.602), 0.035),
                ((s * 0.172, 1.69, 0.565), 0.018),
                ((s * 0.034, 1.65, 0.597), 0.004),
            ],
            bronze,
            gold,
            1,
        )
        for i in range(4):
            t = i * 0.25
            b = V((s * (0.26 + 0.05 * sin(t * pi)), 1.325 + t * 0.25, 0.66 - 0.1 * t))
            head.lock(
                b,
                (s * (0.255 - 0.06 * t), 0.021 + 0.14 * t, -0.094),
                Z,
                0.063,
                ["446136", "8e973c"][i % 2],
            )
        rose(head, V((s * 0.283, 1.35, 0.731)), 0.132)
        for i in range(7):
            a = i / 7
            head.lock(
                (s * 0.169, 1.06 - a * 0.146, 0.812),
                (s * 0.127, -0.075, -0.159),
                (s, 0, 0.7),
                0.041,
                "eee7c5",
                "786768",
            )
        paw = part("warden_hound", "ForeL" if s < 0 else "ForeR", (s * 0.2, 0.69, 0.42))
        for row in range(2):
            band(
                paw,
                brass,
                (s * 0.20, 0.285 + row * 0.065, 0.386 - row * 0.018),
                0.077,
                0.083,
                0.013,
                n=11,
            )
        for j in range(5):
            paw.lock(
                (s * 0.255, 0.404, 0.389 - j * 0.009),
                (s * 0.051, -0.037 - j * 0.028, -0.175),
                X * s,
                0.04,
                "f3c670",
                "973439",
            )
    tail = part("warden_hound", "Brush", (0, 0.81, -0.65))
    for s in sides:
        for j in range(8):
            t = j / 8
            tail.lock(
                (s * 0.084, 0.79 - t * 0.29, -0.69 - t * 0.59),
                (s * (0.065 + t * 0.147), 0.106, -0.35),
                (s, 1, 0),
                0.068,
                blend("785770", "ffd690", t),
            )


def hart():
    p = part("rowan_boss", "Snout", (0, 0.97, 0.47))
    for s in sides:
        beam = [
            (V((s * x, y, z)), r)
            for x, y, z, r in [
                (0.115, 1.16, 0.756, 0.072),
                (0.31, 1.44, 0.652, 0.061),
                (0.603, 1.568, 0.571, 0.052),
                (0.71, 1.79, 0.39, 0.046),
                (0.627, 1.98, 0.302, 0.024),
                (0.504, 2.124, 0.27, 0.002),
            ]
        ]
        spine(p, beam, "392128", "ffd388", n=12)
        for i in range(1, 5):
            q, w = beam[i]
            d = V((s * (0.14 if i % 2 else -0.124), 0.24, 0.13))
            spine(
                p,
                [(q, w * 0.84), (q + d * 0.61, 0.029), (q + d + Y * 0.08, 0.003)],
                "79442b",
                ivory,
            )
            if i < 3:
                for j in range(5):
                    p.lock(
                        q,
                        (s * (0.05 + j * 0.047), -0.22 + j * 0.041, 0.043),
                        Z,
                        0.046,
                        ["aa3f16", "de8a34"][j % 2],
                    )
        for i in range(6):
            p.lock(
                (s * 0.079, 0.85, 0.912 + i * 0.024),
                (s * 0.054, -0.24 - i * 0.025, -0.042),
                Z,
                0.039,
                "ab6d40",
                "51261f",
            )
    body = part("rowan_boss", "Beast", (0, 0.68, 0))
    ruff(body, ["823a24", "b86729", "cc9361"])


def salt():
    p = part("brine_boss", "Snout", (0, 0.97, 0.47))
    for s in sides:
        spine(
            p,
            [
                ((s * 0.122, 0.937, 1.047), 0.067),
                ((s * 0.179, 0.838, 1.093), 0.054),
                ((s * 0.24, 0.798, 1.17), 0.042),
                ((s * 0.316, 0.901, 1.247), 0.026),
                ((s * 0.34, 1.068, 1.246), 0.002),
            ],
            "796956",
            ivory,
            n=13,
        )
        for j in range(6):
            p.lock(
                (s * 0.158, 0.983 + j * 0.03, 0.784),
                (s * (0.21 + j * 0.025), -0.17 + j * 0.063, -0.172),
                Z,
                0.062,
                "81c6bd",
                "203644",
            )
    back = part("brine_boss", "Beast", (0, 0.68, 0))
    for i in range(4):
        z = 0.44 - i * 0.266
        h = 1.61 - 0.106 * i
        back.sweep(
            [
                ((0, 0.92, z), 0.094, 0.243),
                ((0, 1.166, z - 0.064), 0.078, 0.152),
                ((0, h - 0.067, z - 0.205), 0.042, 0.068),
                ((0, h, z - 0.283), 0.004, 0.005),
            ],
            lambda j, a, v: blend("25465a", "a6e5df", j / 3),
        )
    for s in sides:
        for j in range(7):
            back.lock(
                (s * 0.244, 0.926, 0.357 - j * 0.122),
                (s * 0.164, -0.197, -0.159),
                (s, 0.25, 0),
                0.076,
                "4d8491",
                "273454",
            )


def kiln():
    p = part("clinker_boss", "Beast", (0, 0, 0))
    for i in range(11):
        d = radial(i * tau / 11)
        if d.z > 0.63:
            continue
        a = d * 0.314 + Y * 0.365
        b = d * 0.483 + Y * (0.89 + 0.143 * cos(i * 3.08))
        spine(
            p,
            [(a, 0.076), (b - Y * 0.243, 0.093), (b, 0.055), (b + Y * 0.091, 0.003)],
            coal,
            "b1683d",
            1,
            6,
        )
        p.line(gold, b - Y * 0.133, b - Y * 0.117, 0.081, n=6, m=2)
        p.lock(a, a * 0.4 - Y * 0.39, d, 0.14, "513232", coal)
    band(p, brass, (0, 0.67, 0), 0.426, 0.427, 0.029, n=22)
    for s in sides:
        arm = part("clinker_boss", "Beast", (0, 0, 0), "Fist" + str(s + 1))
        for j in range(5):
            p.lock(
                (s * (0.027 + j * 0.054), 0.644, 0.25 - j * 0.012),
                (s * (0.049 + 0.022 * j), 0.086 + 0.021 * j, 0.085),
                Z,
                0.067,
                "b65d30",
                "391b29",
            )
        q = V((s * 0.394, 0.306, 0))
        elbow = V((s * 0.709, 0.18, 0.183))
        hand = V((s * 0.78, 0.378, 0.375))
        spine(arm, [(q, 0.131), (elbow, 0.147), (hand, 0.182)], "4b2e31", coal, 1, 7)
        for i in range(3):
            f = hand + Z * (0.071 * i) + X * (s * (0.097 - i * 0.08))
            arm.oval("5b3836", f, 0.091, 0.157, 0.09, 7, 1)
            arm.line(gold, f + Y * 0.081, f + Y * 0.099, 0.092, n=7, m=2)


def snow():
    p = part("rime_boss", "Flitter", (0, 0, 0))
    for s in sides:
        wing = part("rime_boss", "WingL" if s == -1 else "WingR", (s * 0.087, 1.09, 0))
        for i in range(13):
            t = i / 12
            q = V((s * (0.212 + 0.41 * t), 1.113 + 0.28 * t, 0.007 + 0.12 * t))
            wing.lock(
                q,
                (s * (0.21 + 0.46 * t), -0.374 + 0.52 * t, -0.104),
                Z,
                0.067,
                blend("5372ab", ivory, t),
                "31446b",
            )
            wing.lock(
                q + Z * 0.023,
                (s * (0.155 + 0.27 * t), -0.203 + 0.324 * t, -0.044),
                Z,
                0.039,
                "a8dcf5",
                "5368a7",
            )
        for i in range(6):
            p.lock(
                (s * 0.108, 1.101 + 0.023 * i, 0.168),
                (s * 0.212, -0.142 + 0.051 * i, -0.11),
                Z,
                0.056,
                "eef7ed",
                "7290a9",
            )
        spine(
            p,
            [
                ((s * 0.08, 1.26, 0.146), 0.041),
                ((s * 0.15, 1.447, 0.11), 0.03),
                ((s * 0.136, 1.582, 0.068), 0.003),
            ],
            blue,
            ivory,
        )


def smith():
    p = part("wake_forger", "Beast", (0, 0.6, 0))
    face = part("wake_forger", "Cowl", NECK)
    for s in sides:
        # Blackened twin chimneys and ridged forge pauldrons.
        q = V((s * 0.224, 0.848, -0.277))
        top = q + Y * (0.706 if s < 0 else 0.928) + X * (s * 0.143)
        p.line(iron, q, top, 0.109, 0.086, 9, 1)
        for i in range(4):
            v = q.lerp(top, 0.53 + 0.145 * i)
            p.line(brass, v, v + Y * 0.032, 0.109, 0.123, 9, 1)
        p.oval(gold, top, 0.086, 0.017, 0.086, 9, 2)
        p.oval(iron, (s * 0.34, 0.865, 0.01), 0.23, 0.156, 0.282, 12, 1)
        for j in range(3):
            p.lock(
                (s * (0.294 + j * 0.06), 0.996, 0.074),
                (s * 0.212, 0.266 - j * 0.101, -0.087),
                Z,
                0.061,
                "a26b42",
                "3c2b39",
            )
        for j in range(8):
            face.lock(
                (s * (0.016 + j * 0.016), 0.992, 0.354 - j * 0.006),
                (s * (0.01 + j * 0.009), -0.321 + j * 0.023, -0.073),
                Z,
                0.041,
                ["c57b38", "81412b"][j % 2],
            )
    band(face, brass, (0, 1.33, 0.094), 0.213, 0.256, 0.024)
    face.line(iron, (0, 1.39, 0.323), (0, 1.192, 0.438), 0.045, 0.025, 8, 1)
    face.oval(gold, (0, 1.346, 0.351), 0.026, 0.029, 0.017, 7, 2)


def choir():
    p = part("wake_singer", "Beast", (0, 1.24, 0))
    for s in sides:
        for i in range(4):
            q = V((s * (0.152 + i * 0.143), 1.421, -0.218))
            top = q + Y * (1.42 - 0.149 * i) + X * (s * (0.12 + 0.091 * i))
            p.line(blue, q, top, 0.079, 0.074, 8, 1)
            for t in [0.31, 0.9, 1.0]:
                v = q.lerp(top, t)
                p.line(gold, v, v + Y * 0.046, 0.085, 0.097, 8, 1)
            p.oval("fffbd2", top + Y * 0.054, 0.067, 0.029, 0.067, 8, 2)
            p.line(brass, (s * 0.25, 1.371, -0.07), q + Y * 0.29, 0.024, n=6, m=1)
        for i in range(11):
            q = V((s * 0.29, 1.57 - i * 0.063, 0.155))
            p.lock(
                q,
                (s * (0.19 + 0.106 * sin(i * 0.68)), -0.327, -0.065),
                Z,
                0.098,
                blend("c2f0f4", "385694", i / 12),
            )


def bell():
    for s in sides:
        wing = part("boss", "WingL" if s < 0 else "WingR", (s * 0.19, 1.41, 0))
        for j in range(3):
            q = V((s * (0.49 + j * 0.217), 1.31 - j * 0.08, 0.047))
            clapper = q - Y * (0.64 - j * 0.12)
            wing.line(brass, q, clapper, 0.014, n=6, m=1)
            wing.sweep(
                [
                    (clapper + Y * y, r, r)
                    for y, r in [
                        (0.13, 0.012),
                        (0.099, 0.066),
                        (0.02, 0.078),
                        (-0.064, 0.115),
                        (-0.08, 0.119),
                    ]
                ],
                gold,
                10,
                1,
            )
            wing.oval(amber, clapper - Y * 0.096, 0.034, 0.046, 0.034, 7, 2)


def pilot():
    wheel = part("wake_lord", "Beast", (0, 1.4, 0), "Helmspin")
    q = V((0, 1.922, -0.658))
    for radius in [1.343, 1.419]:
        band(wheel, brass, q, radius, radius, 0.036, n=48, vertical=True)
    for i in range(10):
        a = tau * i / 10
        d = X * cos(a) + Y * sin(a)
        wheel.line("814832", q, q + d * 1.618, 0.076, 0.043, n=8, m=1)
        wheel.oval(gold, q + d * 1.593, 0.076, 0.076, 0.076, 8, 1)
    p = part("wake_lord", "Beast", (0, 1.4, 0))
    for s in sides:
        for i in range(8):
            p.lock(
                (s * 0.539, 2.18 - i * 0.114, 0.156),
                (s * (0.48 + i * 0.034), -0.48, -0.094),
                Z,
                0.156,
                ["84312b", "d49441", "5c2e35"][i % 3],
            )


def archivist():
    p = part("archivist", "Orbit", (0, 2.45, 0))
    for j in range(5):
        d = radial(tau * j / 5)
        q = V((0, 2.31, 0)) + d * 1.341
        t = q + Y * 0.432 + d * 0.161
        p.line(ivory, q, t, 0.076, 0.073, n=10)
        for r in [0.0, 0.16, 0.81, 0.95]:
            v = q.lerp(t, r)
            p.line(brass, v, v + Y * 0.025, 0.085, n=9, m=1)


def wake():
    p = part("wake_hound", "Beast", (0, 0.68, 0))
    ruff(p, ["32808c", "5da1a4", "6486ad"])
    for s in sides:
        for i in range(11):
            p.lock(
                (s * 0.076, 1.044, 0.373 - i * 0.076),
                (s * 0.042, 0.31 - i * 0.014, -0.27),
                X,
                0.094,
                "89cdd8",
                "37476e",
            )
    glass = part("wake_glass", "Flitter", (0, 0, 0))
    for s in sides:
        for i in range(5):
            q = V((s * 0.11, 1.19, 0.034))
            t = q + V((s * (0.13 + 0.054 * i), 0.463 - i * 0.097, -0.112))
            spine(
                glass,
                [(q, 0.024), (q.lerp(t, 0.64), 0.057), (t, 0.002)],
                "604984",
                "ebcef9",
                1,
                5,
            )
    guard = part("wake_warden", "Beast", (0, 0.60, 0))
    horns = part("wake_warden", "Cowl", NECK)
    for s in sides:
        horn = [
            ((s * 0.135, 1.308, 0.027), 0.083),
            ((s * 0.287, 1.433, 0.066), 0.089),
            ((s * 0.4, 1.358, 0.148), 0.069),
            ((s * 0.413, 1.231, 0.22), 0.041),
            ((s * 0.358, 1.206, 0.302), 0.006),
        ]
        spine(horns, horn, iron, brass, 1)
        for j in range(8):
            t = j / 7
            q = V((s * (0.215 + 0.313 * t), 0.958 - 0.608 * t, 0.016 + 0.177 * t))
            band(guard, iron, q, 0.038, 0.068, 0.015, 1, 10, True)
        guard.oval("536577", (s * 0.319, 0.861, 0), 0.162, 0.12, 0.224, 10, 1)
    ink = part("wake_ink", "Beast", (0, 0, 0))
    for s in sides:
        stem = V((s * 0.146, 0.557, 0.03))
        tip = stem + V((s * 0.368, 0.637, -0.234))
        ink.line(blue, stem, tip, 0.024, 0.009, n=7)
        for j in range(10):
            v = stem.lerp(tip, 0.16 + j * 0.073)
            ink.lock(
                v, (s * 0.22, 0.021 + j * 0.01, -0.03), Z, 0.046, "925599", "322340"
            )
            ink.lock(v, (-s * 0.024, 0.18, -0.027), Z, 0.039, "6d5688", "312953")


def changes():
    # Phase meshes stay attached to their moving body or wing. Each stage
    # replaces the previous one and is selected by the combat frame.
    for phase in [2, 3]:
        winter = phase == 3
        cape = part("warden_hound", "Beast", (0, 0.68, 0), "Phase" + str(phase))
        for s in sides:
            for j in range(9):
                t = j / 9
                q = V(
                    (s * (0.117 + 0.052 * cos(j)), 1.041 - 0.15 * t, 0.403 - t * 0.92)
                )
                b = q + V((s * (0.18 + 0.073 * sin(3 * j)), 0.367 - 0.121 * t, -0.179))
                if winter:
                    spine(
                        cape,
                        [(q, 0.074), (b, 0.061), (b + Y * 0.091 - Z * 0.096, 0.003)],
                        "2972a1",
                        "dcffff",
                        1,
                        5,
                    )
                else:
                    cape.lock(
                        q,
                        (s * 0.135, 0.353 - 0.104 * t, -0.34),
                        (s, 0.063, 0.041),
                        0.104,
                        "f04c18",
                        "6a202c",
                    )
                    cape.line(gold, q, b, 0.036, 0.003, n=6, m=2)
        # Arcs of broken bell metal and luminous notes above the wing joints.
        for singer in [False, True]:
            p = part(
                "wake_singer" if singer else "boss",
                "Beast",
                (0, 1.24, 0),
                "Phase" + str(phase),
            )
            for j in range(7 if phase == 2 else 13):
                a = tau * j / (7 if phase == 2 else 13)
                q = V((0, 1.674, -0.403))
                d = X * cos(a) + Y * sin(a)
                base = q + d * (0.663 if singer else 0.57)
                end = base + d * (0.583 if phase == 3 else 0.336)
                if singer:
                    band(p, "8dc1d6", end, 0.081, 0.101, 0.014, 1, 11, True)
                    p.line(
                        gold,
                        end + X * 0.076,
                        end + X * 0.076 + Y * 0.293,
                        0.012,
                        n=5,
                        m=2,
                    )
                else:
                    spine(
                        p,
                        [(base, 0.033), (end - d * 0.089, 0.104), (end, 0.003)],
                        "7d4034",
                        gold,
                        1,
                        4,
                    )
                    p.line(gold, base, end, 0.022, 0.009, n=5, m=2)
        p = part("wake_forger", "Beast", (0, 0.6, 0), "Phase" + str(phase))
        for s in sides:
            for i in range(5):
                v = V((s * (0.302 + 0.052 * i), 0.912, 0.076))
                p.line(
                    amber,
                    v,
                    v + X * s * 0.041 + Y * (0.123 if phase == 2 else 0.362),
                    0.035,
                    0.005,
                    n=5,
                    m=2,
                )
                band(p, brass, v, 0.051, 0.057, 0.011, n=9)
    for id in ["archivist", "wake_lord"]:
        for phase in range(2, 5 if id == "wake_lord" else 4):
            p = part(id, "Orbit", (0, 2.45, 0), "Phase" + str(phase))
            for j in range(phase * 3):
                a = j * tau / (phase * 3)
                d = radial(a)
                b = V((0, 2.23, 0)) + d * (1.53 - 0.22 * (j % 2))
                if id == "archivist":
                    p.lock(
                        b,
                        (-d.z * 0.353, -0.5, d.x * 0.353),
                        d,
                        0.127,
                        "74e6c5" if phase == 2 else "ab8cfc",
                        blue,
                    )
                    p.line(gold, b, b + Y * 0.158, 0.023, 0.004, n=5, m=2)
                else:
                    band(p, brass, b, 0.106, 0.106, 0.016, 1, 10, True)
                    for s in sides:
                        p.line(gold, b, b + X * 0.157 * s, 0.027, 0.003, n=5, m=1)
                        p.line(
                            "81e5ff",
                            b,
                            b + Y * (0.248 + 0.16 * (phase - 2)) * s,
                            0.043,
                            0.003,
                            n=5,
                            m=1,
                        )
    p = part("rowan_boss", "Snout", (0, 0.97, 0.47), "Phase2")
    for s in sides:
        for j in range(14):
            q = V(
                (
                    s * (0.503 + 0.191 * sin(j * 4.8)),
                    1.594 + j * 0.024,
                    0.505 + 0.112 * cos(j * 3),
                )
            )
            p.lock(q, (s * 0.175, 0.074, -0.078), Z, 0.076, "d6953d", "7b2c1f")
            p.oval(gold, q, 0.026, 0.028, 0.031, 6, 2)
    p = part("brine_boss", "Beast", (0, 0.68, 0), "Phase2")
    for s in sides:
        for j in range(7):
            q = V((s * 0.286, 0.823, 0.347 - 0.13 * j))
            p.lock(
                q, (s * 0.396, 0.41 - j * 0.067, -0.291), Z, 0.081, "d9eece", "3784a1"
            )
    p = part("clinker_boss", "Beast", (0, 0, 0), "Phase2")
    for i in range(13):
        d = radial(i * tau / 13)
        q = Y * 0.617 + d * 0.302
        p.line(
            gold,
            q,
            q + d * 0.148 + Y * (0.551 + 0.121 * sin(i * 3)),
            0.064,
            0.002,
            n=5,
            m=2,
        )
    for s in sides:
        p = part(
            "rime_boss", "WingL" if s < 0 else "WingR", (s * 0.087, 1.09, 0), "Phase2"
        )
        for j in range(6):
            q = V((s * (0.184 + 0.076 * j), 1.15 + 0.046 * j, 0.143))
            spine(
                p,
                [
                    (q, 0.037),
                    (q + Y * 0.118, 0.061),
                    (q + Y * 0.29 + X * 0.13 * s, 0.003),
                ],
                "46799d",
                "deffff",
                1,
                5,
            )


amber = "fcb042"
changes()
for design in [
    vesper,
    hart,
    salt,
    kiln,
    snow,
    smith,
    choir,
    bell,
    pilot,
    archivist,
    wake,
]:
    design()
for p in parts:
    if p.name.split("__")[1] == "Cowl":
        fit_cowl(p)
    p.pivot -= p.bind
emit("sovereigns")

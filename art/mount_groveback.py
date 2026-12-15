import sys
from math import cos, pi, sin, tau
from pathlib import Path
from random import Random

sys.path.insert(0, str(Path(__file__).resolve().parent))
from mounts import Piece, V, Y, Z, blend, cord, emit, palette, sides

seed = Random(271)
peat, bark, cedar, honey, straw = "281e27", "4a3231", "875337", "cb8741", "f0c57d"
marl, pine, ivy, grass, lime = "1c3338", "214635", "487545", "82aa42", "c0ce65"
shadow, scale, lichen, rush = "273637", "47544a", "778362", "b5b079"
ink, red, orange, cream = "12141a", "a7372c", "ee7437", "ffe4ba"


def glow(part, base, r):
    part.sweep(
        [
            (V(base) + Y * r * t, r * w, r * w)
            for t, w in [(-0.87, 0.37), (0, 1.0), (0.87, 0.37)]
        ],
        cream,
        4,
        2,
        Y,
    )


def hide(j, a, p):
    mottling = 0.33 + 0.163 * sin(4 * a + j * 0.831) + 0.14 * cos(7 * a + j * 1.02)
    return blend(
        blend(shadow, scale, mottling + 0.32),
        lichen,
        max(0.0, 0.77 - p.y) * 0.68 + 0.19 * cos(j * 4 + a),
    )


def wood(j, a, p):
    return blend(
        bark, cedar, 0.46 + 0.29 * sin(a * 5 + j * 0.42) + 0.18 * sin(a * 3 + j * 0.27)
    )


def branch(part, rows, n=8):
    part.sweep([(p, r, r) for p, r in rows], wood, n)


def leaf(part, p, flow, width, high):
    part.lock(p, flow, (0, 1.0, 0.031), width, high, ivy)


def shell_point(a, t, h=0.0):
    return V(
        (
            (0.703 + h) * cos(a) * sin(t),
            0.767 + (0.529 + h) * cos(t),
            (1.144 + h) * sin(a) * sin(t) - 0.058,
        )
    )


def shell(body):
    body.sweep(
        [
            ((0, y, -0.058), w, d)
            for y, w, d in [
                (0.396, 0.361, 0.651),
                (0.426, 0.469, 0.834),
                (0.565, 0.617, 0.957),
                (0.733, 0.679, 1.038),
                (0.797, 0.693, 1.072),
            ]
        ],
        lambda j, a, p: blend(bark, rush, 0.81 - 0.143 * j + 0.108 * sin(a * 13)),
        32,
        0,
        Y,
    )
    rows = []
    for j in range(12):
        t = 1.594 - j * 0.143
        row = [body.vert(shell_point(k * tau / 40, t, -0.011), peat) for k in range(40)]
        if rows:
            for k in range(40):
                body.face(0, rows[k], rows[k - 1], row[k - 1], row[k])
        rows = row
    for tier, (a0, a1, count) in enumerate(
        [(0.0, 0.544, 7), (0.544, 1.036, 12), (1.036, 1.431, 18), (1.431, 1.627, 24)]
    ):
        for k in range(count):
            center = tau * k / count + tier * 0.202
            dark = blend(peat, bark, seed.random())
            top = blend(pine, cedar, seed.uniform(0.13, 0.76))
            tones = [
                dark,
                bark,
                blend(cedar, honey, 0.57),
                top,
                blend(top, ivy, 0.41),
                top,
            ]
            prev = []
            for j, (size, lift) in enumerate(
                [
                    (1.0, -0.033),
                    (0.994, 0.012),
                    (0.918, 0.041),
                    (0.84, 0.049),
                    (0.54, 0.063),
                    (0.19, 0.081),
                ]
            ):
                row = []
                for m in range(10):
                    a = center + pi / count * size * max(
                        -1.0, min(1.0, cos(tau * m / 10) * 1.21)
                    )
                    t = (a1 + a0) * 0.5 - (a1 - a0) * 0.5 * size * max(
                        -1.0, min(1.0, sin(tau * m / 10) * 1.43)
                    )
                    row.append(body.vert(shell_point(a, t, lift), tones[j]))
                if prev:
                    for i in range(10):
                        body.face(0, prev[i - 1], prev[i], row[i], row[i - 1])
                prev = row
            body.face(0, *prev)
    for t, h, r, color in [(1.49, 0.048, 0.033, bark), (1.618, 0.044, 0.023, honey)]:
        cord(body, color, [shell_point(i * tau / 68, t, h) for i in range(69)], r, 0)
    for i in range(61):
        a = i * tau / 61
        if abs(sin(a)) < 0.382:
            continue
        p = shell_point(a, seed.uniform(0.82, 1.399), 0.047)
        for j in range(4):
            leaf(
                body,
                p,
                (
                    0.108 * cos(a) + seed.uniform(-0.062, 0.064),
                    seed.uniform(0.016, 0.14),
                    0.092 * sin(a) + seed.uniform(-0.084, 0.084),
                ),
                seed.uniform(0.022, 0.049),
                seed.choice([grass, lime, ivy]),
            )
        if i % 3 == 1:
            glow(body, p + Y * 0.053, 0.015)


def toadstool(part, p, size, lean, hue):
    s = size
    apex = V(p) + V(lean) * s
    part.sweep(
        [
            (V(p) + V(lean) * t * s + Z * 0.046 * sin(t * pi) * s, r * s, r * s)
            for t, r in [(0, 0.068), (0.31, 0.043), (0.76, 0.039), (1, 0.059)]
        ],
        lambda j, a, p: [bark, honey, cream, cream][j],
        8,
    )
    part.sweep(
        [
            (apex + Y * y * s, r * s, r * 0.89 * s)
            for y, r in [
                (-0.045, 0.052),
                (-0.035, 0.129),
                (-0.068, 0.189),
                (-0.036, 0.198),
                (0.044, 0.141),
                (0.078, 0.074),
                (0.088, 0.011),
            ]
        ],
        lambda j, a, p: [
            cream,
            straw,
            orange,
            hue,
            hue,
            blend(hue, cream, 0.27),
            cream,
        ][j],
        13,
        0,
        Y,
    )
    cord(
        part,
        cream,
        [
            apex + V((0.189 * cos(tau * k / 15), -0.056, 0.169 * sin(tau * k / 15))) * s
            for k in range(16)
        ],
        0.012 * s,
        2,
        5,
    )
    for k in range(5):
        a = tau * k / 5
        glow(part, apex + V((0.131 * cos(a), 0.047, 0.115 * sin(a))) * s, 0.018 * s)


def grove(body):
    tree = Piece("Sapling", (0, 1.121, -0.827), body)
    branch(
        tree,
        [
            ((0, 1.068, -0.799), 0.199),
            ((0.016, 1.259, -0.803), 0.155),
            ((0.084, 1.39, -0.896), 0.112),
            ((0.112, 1.499, -1.041), 0.083),
            ((0.068, 1.674, -1.087), 0.07),
            ((-0.098, 1.84, -1.166), 0.047),
            ((-0.146, 1.942, -1.18), 0.026),
        ],
        13,
    )
    for i in range(7):
        a = tau * i / 7
        branch(
            tree,
            [
                ((0.032, 1.319, -0.864), 0.079),
                (
                    (0.194 * cos(a), 1.167 + 0.089 * sin(a), -0.84 + 0.217 * sin(a)),
                    0.052,
                ),
                (
                    (0.381 * cos(a), 1.036 + 0.124 * sin(a), -0.84 + 0.321 * sin(a)),
                    0.014,
                ),
            ],
        )
    for i, (x, y, z, r) in enumerate(
        [
            (-0.178, 1.936, -1.156, 0.359),
            (0.252, 1.731, -1.29, 0.316),
            (-0.395, 1.59, -1.08, 0.246),
            (0.416, 1.711, -0.91, 0.202),
        ]
    ):
        center = V((x, y, z))
        branch(
            tree,
            [
                ((0.1, 1.478, -1.012), 0.066),
                ((x * 0.57, y - 0.16, z), 0.047),
                (center, 0.029),
            ],
        )
        for j in range(5):
            a = j * tau / 5
            p = center + V((r * 0.458 * cos(a), 0.057 * sin(a * 2), r * 0.57 * sin(a)))
            tree.oval(
                blend(pine, ivy, seed.random()), p, r * 0.618, r * 0.313, r * 0.572, 7
            )
            for k in range(15):
                u = k * tau / 15
                leaf(
                    tree,
                    p + V((0.41 * cos(u), 0.24, 0.36 * sin(u))) * r,
                    V((0.478 * cos(u), seed.uniform(-0.49, 0.31), 0.612 * sin(u))) * r,
                    r * 0.157,
                    seed.choice([grass, ivy, lime]),
                )
            if j % 2:
                p.y -= 0.09
                cord(tree, ivy, [p, p - Y * 0.136], 0.005)
                glow(tree, p - Y * 0.136, 0.022)
    for i in range(6):
        side = 1 if i % 2 else -1
        lane = i // 2
        p = V(
            [
                (side * 0.384, 1.09, -0.62),
                (side * 0.478, 0.944, -0.829),
                (side * 0.428, 1.038, 0.536),
            ][lane]
        )
        part = Piece("Frond" + str(i), p, body)
        toadstool(
            part,
            p,
            [0.91, 0.702, 0.653][lane],
            (side * 0.213, [0.537, 0.46, 0.487][lane], -0.11),
            [red, orange, red][lane],
        )
        toadstool(
            part,
            p + V((side * 0.048, -0.027, 0.042)),
            0.492,
            (side * 0.482, 0.461, 0.033),
            orange,
        )
        for j in range(5):
            a = j * pi / 4
            leaf(part, p, (side * 0.282 * cos(a), 0.244, 0.189 * sin(a)), 0.063, grass)
    for i in range(7):
        a = -2.36 + i * 0.253
        toadstool(
            body,
            shell_point(a, 1.23, 0.04),
            0.364,
            (0.163 * cos(a), 0.369, -0.257),
            red,
        )


def neck(body):
    stem = Piece("Crest", (0, 0.728, 0.76), body)
    stem.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (0.567, 0.711, 0.217, 0.201),
                (0.803, 0.727, 0.282, 0.254),
                (1.022, 0.754, 0.252, 0.237),
                (1.169, 0.843, 0.217, 0.213),
                (1.287, 1.01, 0.188, 0.181),
                (1.34, 1.209, 0.177, 0.182),
                (1.424, 1.342, 0.192, 0.179),
            ]
        ],
        hide,
        21,
    )
    for j in range(6):
        a = 0.208 * j
        center = V((0, 0.738 + 0.482 * (1 - cos(a)), 0.968 + 0.361 * sin(a)))
        radius = 0.231 - 0.011 * j
        cord(
            stem,
            scale,
            [
                center
                + V(
                    (
                        cos(i * tau / 18),
                        sin(i * tau / 18) * cos(a),
                        -sin(i * tau / 18) * sin(a),
                    )
                )
                * radius
                for i in range(19)
            ],
            0.014,
            0,
        )
    head = Piece("Poll", (0, 1.325, 1.402), stem)
    head.sweep(
        [
            ((0, y, z), w, h)
            for z, y, w, h in [
                (1.202, 1.343, 0.096, 0.113),
                (1.282, 1.376, 0.221, 0.206),
                (1.407, 1.387, 0.256, 0.237),
                (1.56, 1.369, 0.238, 0.212),
                (1.676, 1.335, 0.182, 0.158),
                (1.783, 1.31, 0.119, 0.101),
                (1.827, 1.299, 0.047, 0.066),
            ]
        ],
        lambda j, a, p: blend(scale, lichen, 0.36 + 0.22 * sin(4 * a + j)),
        21,
        0,
        Z,
    )
    head.oval(rush, (0, 1.215, 1.604), 0.179, 0.083, 0.206)
    for side, label in sides:
        ear = Piece("Ear" + label, (side * 0.206, 1.414, 1.311), head)
        for j in range(4):
            leaf(
                ear,
                (side * 0.165, 1.421, 1.358),
                (side * (0.218 - 0.017 * j), 0.206 - 0.086 * j, -0.143 - 0.044 * j),
                0.068,
                [lime, grass, ivy, grass][j],
            )
        head.oval(shadow, (side * 0.222, 1.396, 1.548), 0.083, 0.093, 0.097)
        head.oval(honey, (side * 0.253, 1.394, 1.584), 0.055, 0.068, 0.074)
        head.oval(ink, (side * 0.277, 1.401, 1.613), 0.047, 0.062, 0.048)
        glow(head, (side * 0.309, 1.434, 1.629), 0.015)
        cord(
            head,
            lichen,
            [
                (side * 0.203, 1.437, 1.656),
                (side * 0.241, 1.485, 1.584),
                (side * 0.234, 1.493, 1.484),
                (side * 0.208, 1.452, 1.427),
            ],
            0.034,
            0,
        )
        head.oval(ink, (side * 0.089, 1.362, 1.788), 0.019, 0.016, 0.022, 7)
        cord(
            head,
            peat,
            [
                (side * 0.219, 1.291, 1.527),
                (side * 0.19, 1.261, 1.626),
                (side * 0.135, 1.245, 1.739),
                (side * 0.049, 1.236, 1.817),
                (0, 1.226, 1.83),
            ],
            0.011,
            0,
        )
        for j in range(4):
            head.oval(
                straw,
                (side * 0.246, 1.328 + 0.018 * cos(j * 2), 1.51 - 0.045 * j),
                0.017,
                0.016,
                0.021,
                6,
            )
        for j in range(6):
            head.lock(
                (side * (0.06 + j * 0.02), 1.188, 1.537 - 0.044 * j),
                (side * 0.021, -0.161 - 0.084 * sin(j * 0.76), -0.108),
                (side, -0.2, 0.95),
                0.043,
                grass,
                pine,
            )
    return stem


def leg(body, s, label, fore):
    x = s * (0.476 if fore else 0.439)

    def flesh(part, rows):
        part.sweep([((x, y, z), w, d) for y, z, w, d in rows], hide, 15, 0, Y)

    if fore:
        upper = Piece("Shoulder" + label, (x, 0.746, 0.559), body)
        flesh(
            upper,
            [
                (0.281, 0.724, 0.086, 0.122),
                (0.371, 0.719, 0.159, 0.184),
                (0.501, 0.674, 0.181, 0.207),
                (0.628, 0.612, 0.193, 0.208),
                (0.721, 0.557, 0.211, 0.194),
                (0.856, 0.512, 0.125, 0.121),
            ],
        )
        knee = (x, 0.365, 0.717)
        ankle = 0.767
    else:
        hip = Piece("Haunch" + label, (x, 0.766, -0.638), body)
        flesh(
            hip,
            [
                (0.373, -0.485, 0.118, 0.142),
                (0.479, -0.483, 0.173, 0.192),
                (0.597, -0.562, 0.189, 0.209),
                (0.699, -0.649, 0.21, 0.218),
                (0.795, -0.695, 0.148, 0.175),
            ],
        )
        upper = Piece("Stifle" + label, (x, 0.494, -0.487), hip)
        flesh(
            upper,
            [
                (0.239, -0.775, 0.096, 0.129),
                (0.319, -0.775, 0.153, 0.165),
                (0.427, -0.631, 0.166, 0.199),
                (0.488, -0.516, 0.167, 0.183),
                (0.566, -0.496, 0.126, 0.139),
            ],
        )
        knee = (x, 0.327, -0.782)
        ankle = -0.706
    shin = Piece(("Knee" if fore else "Hock") + label, knee, upper)
    flesh(
        shin,
        [
            (0.086, ankle, 0.134, 0.135),
            (0.174, ankle, 0.174, 0.168),
            (0.267, knee[2], 0.147, 0.161),
            (0.356, knee[2], 0.148, 0.154),
            (0.414, knee[2], 0.087, 0.096),
        ],
    )
    for i in range(3):
        for j in range(5):
            a = (j - 0.74 + (0.36 if i % 2 else 0)) * pi / 6
            point = (x + s * 0.144 * cos(a), 0.187 + i * 0.068, ankle + 0.146 * sin(a))
            shin.oval(
                blend(scale, lichen, seed.random()), point, 0.044, 0.048, 0.046, 6
            )
    foot = Piece(("Front" if fore else "Hind") + label, (x, 0.139, ankle), shin)
    flesh(
        foot,
        [
            (0.008, ankle + 0.034, 0.163, 0.184),
            (0.059, ankle + 0.033, 0.187, 0.217),
            (0.141, ankle + 0.023, 0.169, 0.187),
            (0.219, ankle, 0.111, 0.132),
        ],
    )
    for j in range(4):
        dx = (j - 1.5) * 0.084
        dz = 0.218 - abs(dx) * 0.43
        foot.sweep(
            [
                ((x + dx, 0.088, ankle + dz - 0.051), 0.059, 0.067),
                ((x + dx, 0.061, ankle + dz + 0.012), 0.052, 0.047),
                ((x + dx, 0.025, ankle + dz + 0.077), 0.029, 0.019),
            ],
            rush,
            8,
            0,
            Z,
        )


def tack(body):
    seat = Piece("Saddle", (0, 1.662, -0.06), body)
    seat.oval(cedar, (0, 1.408, -0.079), 0.327, 0.104, 0.354, 15, 3)
    seat.oval(bark, (0, 1.454, -0.079), 0.298, 0.092, 0.318, 15, 3)
    seat.sweep(
        [
            ((0, y + 0.117, z), w, h + 0.025)
            for z, y, w, h in [
                (-0.412, 1.419, 0.241, 0.081),
                (-0.301, 1.43, 0.271, 0.133),
                (-0.131, 1.405, 0.292, 0.118),
                (0.019, 1.401, 0.268, 0.119),
                (0.133, 1.428, 0.236, 0.151),
                (0.201, 1.419, 0.181, 0.103),
            ]
        ],
        wood,
        16,
        3,
        Z,
    )
    for s, _ in sides:
        cord(
            seat,
            bark,
            [
                (s * 0.189, 1.561, 0.121),
                (s * 0.452, 1.443, 0.163),
                (s * 0.665, 1.331, 0.159),
            ],
            0.041,
        )
        cord(
            seat,
            honey,
            [
                (s * x, y + 0.142, 0.16)
                for x, y in [
                    (0.665, 1.221),
                    (0.515, 1.161),
                    (0.518, 1.044),
                    (0.796, 1.044),
                    (0.792, 1.161),
                    (0.665, 1.221),
                ]
            ],
            0.018,
            1,
        )
        seat.oval(cedar, (s * 0.655, 1.182, 0.16), 0.148, 0.018, 0.057, 10, 3)
        cord(
            seat,
            bark,
            [
                (s * 0.285, 1.231, 0.552),
                (s * 0.283, 1.454, 0.46),
                (s * 0.286, 1.793, 0.442),
                (s * 0.273, 2.021, 0.419),
            ],
            0.018,
        )
        for i in range(4):
            leaf(
                seat,
                (s * 0.27, 1.382, 0.496),
                (s * (0.147 - 0.027 * i), 0.133, 0.084 - 0.061 * i),
                0.038,
                grass,
            )


def groveback():
    palette[0].name = "Moss agate"
    palette[1].name = "Amber"
    palette[2].name = "Foxfire"
    palette[3].name = "Willow"
    fire = palette[2].node_tree.nodes["Principled BSDF"]
    fire.inputs["Base Color"].default_value = (0.91, 0.445, 0.093, 1.0)
    fire.inputs["Emission Color"].default_value = (1.0, 0.588, 0.112, 1.0)
    fire.inputs["Emission Strength"].default_value = 2.43
    body = Piece("Barrel", (0, 0.784, 0))
    shell(body)
    grove(body)
    neck(body)
    for s, label in sides:
        leg(body, s, label, True)
        leg(body, s, label, False)
    tack(body)
    tail = Piece("Dock", (0, 0.641, -1.018), body)
    tail.sweep(
        [
            ((0, y, z), r, r)
            for y, z, r in [
                (0.661, -0.948, 0.118),
                (0.61, -1.152, 0.108),
                (0.511, -1.274, 0.078),
            ]
        ],
        hide,
    )
    tip = Piece("Switch", (0, 0.55, -1.238), tail)
    tip.sweep(
        [
            ((0, y, z), r, r)
            for y, z, r in [
                (0.56, -1.212, 0.079),
                (0.485, -1.319, 0.071),
                (0.408, -1.394, 0.034),
                (0.402, -1.472, 0.009),
            ]
        ],
        hide,
    )
    emit("mount_groveback")


if __name__ == "__main__":
    groveback()

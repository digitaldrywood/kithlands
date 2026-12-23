from math import cos, sin, tau

from nocturnes import V, X, Y, Z, blend


def marsh(joint, taper, horn, frond):
    def shelf(mesh, base, size):
        mesh.sweep(
            [
                (base + Y * (size * h), size * w, size * w * 0.83)
                for h, w in [(-0.16, 0.3), (0, 1), (0.16, 0.99), (0.44, 0.71), (0.57, 0.31)]
            ],
            lambda i, a, p: blend(
                ["765053", "ffdcac", "dd7657", "9f3a54", "652e4b"][i],
                "f9c385",
                0.13 + 0.18 * cos(5 * a),
            ),
            11,
        )
        for i in range(4):
            a = i * 2.4
            spot = base + (X * cos(a) + Z * sin(a) * 0.83) * size * 0.56
            mesh.oval("ffcd90", spot + Y * size * 0.48, size * 0.115, size * 0.085, size * 0.11, 5)

    rope = joint("origin_alden_1", "WingL", "Still")
    wrist = V((-0.411, 0.351, 0.161))
    strand = []
    for i in range(33):
        a = tau * i / 10
        at = wrist + X * (i * 0.008 - 0.1) + (Y * cos(a) + Z * sin(a)) * 0.081
        strand.append((at, 0.021, 0.021))
    end = wrist + V((0.21, -0.51, -0.037))
    strand.extend(
        [
            (wrist + V((0.21, -0.13, 0.09)), 0.023, 0.023),
            (wrist + V((0.14, -0.32, 0.08)), 0.024, 0.024),
            (end, 0.026, 0.026),
        ]
    )
    rope.sweep(strand, lambda j, a, p: blend("865026", "ffda85", 0.5 + 0.5 * cos(3 * a - j)), 9)
    for i in range(5):
        loose = end + V((0.067 * cos(i * 2.4), -0.13 - i * 0.014, 0.065 * sin(i * 2.4)))
        rope.line("e7b063", end, loose, 0.016, 0.003, 5)

    echo = joint("origin_mira_1", "Flitter", "Still")
    reed = joint("origin_oren_1", "Flitter", "Still")
    for sign, side in [(-1, "WingL"), (1, "WingR")]:
        shelf(echo, V((sign * 0.098, 1.055, -0.048)), 0.107)
        mould = joint("origin_mira_1", side, "Still")
        feathers = joint("origin_oren_1", side, "Still")
        at = V((sign * 0.411, 0.351, 0.161))
        for i in range(3):
            base = at + V((sign * 0.108 * i, -0.018 * i, -0.034 * i))
            shelf(mould, base, 0.112 - i * 0.021)
            reed.lock(
                (sign * 0.066, 0.94 - 0.04 * i, -0.08),
                (sign * (0.37 - i * 0.13), -0.18 - 0.081 * i, -0.44),
                Y + Z,
                0.068,
                "d3c77b",
                "36655b",
            )
        for i in range(5):
            root = at + V((sign * i * 0.091, -0.017 * i, -0.032 * i))
            reach = V((sign * (0.29 + 0.023 * i), 0.21 - 0.062 * i, -0.32))
            frond(feathers, root, reach, Z + Y, 0.054, "245e50", "efcd76")

    gate = joint("origin_alden_3", "Beast", "Still")
    spores = joint("origin_mira_3", "Beast", "Still")
    bloom = joint("origin_oren_3", "Beast", "Still")
    bell = joint("chronicle_alden", "Beast", "Still")
    center = V((0.041, 0.67, -0.076))
    for i in range(9):
        a = tau * i / 9
        radial = X * cos(a) + Z * sin(a)
        foot = center + radial * 0.22 - Y * 0.112
        tip = foot + radial * 0.158 + Y * (0.34 + 0.102 * sin(8 * i))
        taper(
            gate,
            [(foot, 0.089, 0.088), (tip, 0.087, 0.087), (tip + Y * 0.043, 0.041, 0.038)],
            "172c34",
            "87674e",
            n=4,
        )
        gate.oval("c99e56", tip + radial * 0.073 - Y * 0.065, 0.039, 0.037, 0.039, 7, 1)
        cap = foot + radial * 0.19 + Y * (0.18 + 0.095 * cos(4 * i))
        horn(spores, [(foot, 0.072), (cap, 0.032)], "623247", "de9d77")
        shelf(spores, cap, 0.127 + 0.043 * sin(7 * i))
        frond(bloom, foot, radial * 0.44 + Y * 0.135, Y, 0.145, "164e50", "83a952")
        frond(
            bloom,
            center,
            radial * 0.414 + Y * (0.288 + 0.057 * cos(4 * i)),
            Y - radial,
            0.136,
            "673059",
            "ff9986",
        )
        bud = center + radial * 0.122 + Y * 0.324
        horn(bloom, [(center, 0.045), (bud, 0.017)], "ab5e39", "efb746")
        bloom.oval("ffd069", bud, 0.039, 0.062, 0.039, 7, 1)

    for j in range(2):
        peak = center + V((0.135 - 0.251 * j, 0.25 + j * 0.145, 0.065 - 0.17 * j))
        horn(spores, [(center, 0.108), (peak, 0.058)], "822f48", "ffcc94")
        shelf(spores, peak, 0.235 - 0.023 * j)

    profile = [
        (-0.092, 0.48, "54443d"),
        (-0.058, 0.486, "daa65d"),
        (-0.02, 0.419, "835836"),
        (0.068, 0.347, "368177"),
        (0.23, 0.295, "755433"),
        (0.255, 0.306, "e1af58"),
        (0.285, 0.291, "7e542f"),
        (0.349, 0.255, "5e5540"),
        (0.392, 0.138, "b49052"),
    ]
    bell.sweep(
        [(center + Y * h, r, r) for h, r, color in profile],
        lambda i, a, p: blend(profile[i][2], "286258", 0.16 + 0.31 * sin(a * 4 + i * 0.27)),
        27,
        1,
    )
    for i in range(9):
        a = tau * i / 9
        radial = X * cos(a) + Z * sin(a)
        bell.line("f0c06c", center + radial * 0.349 + Y * 0.07, center + radial * 0.315 + Y * 0.177, 0.019, 0.025, 6, 1)
    for sign in (-1, 1):
        foot = center + X * (sign * 0.091) + Y * 0.362
        horn(
            bell,
            [(foot, 0.045), (foot + Y * 0.119, 0.039), (center + Y * 0.53, 0.043)],
            "644c31",
            "e9bc6d",
        )


def rare_marsh(joint, taper, horn, frond):
    shroud = joint("rare_alden", "Flitter", "Still")
    for sign, side in [(-1, "WingL"), (1, "WingR")]:
        fabric = joint("rare_alden", side, "Still")
        for i, (x, y, z) in enumerate(
            [(0.246, 0.804, -0.281), (0.55, 0.853, -0.357), (0.834, 1.002, -0.344)]
        ):
            foot = V((sign * (x - 0.087), y - 1.09, z))
            wrist = V((sign * 0.411, 0.351, 0.161))
            sweep = V((sign * (0.06 + i * 0.092), -0.18 - i * 0.043, -0.36))
            taper(
                fabric,
                [
                    (wrist, 0.019, 0.017),
                    (wrist.lerp(foot, 0.68) + Z * 0.087, 0.115, 0.033),
                    (foot, 0.123, 0.035),
                    (foot + sweep * 0.7, 0.064, 0.015),
                    (foot + sweep, 0.012, 0.008),
                ],
                "62849a",
                "f8efdb",
                n=6,
            )
            for j in (-1, 1):
                start = foot + X * (0.071 * j)
                fabric.line("d4e8d9", start, start + sweep * (0.58 + j * 0.21), 0.019, 0.003, 4)
        for i in range(5):
            shroud.lock(
                (sign * 0.085, 1.088, 0.093 - i * 0.038),
                (sign * (0.14 + 0.023 * i), -0.39 - i * 0.061, -0.08 * i),
                Z + X * sign,
                0.102,
                "eee6ce",
                "6893a7",
            )

    graft = joint("rare_mira", "Beast", "Still")
    trunk = V((0.04, 0.573, -0.08))
    fork = V((-0.063, 0.87, -0.092))
    horn(graft, [(trunk, 0.225), (fork, 0.123), (fork + Y * 0.092, 0.103)], "342939", "ba865f", 9)
    for sign in (-1, 1):
        elbow = fork + V((0.39 * sign, 0.047, -0.028))
        bud = elbow + V((sign * 0.12, 0.119, 0.093))
        horn(graft, [(fork, 0.1), (elbow, 0.064), (bud, 0.044)], "533139", "8d6140")
        for i in range(5):
            a = i * tau / 5
            reach = (X * cos(a) + Z * sin(a)) * 0.157 + Y * 0.077
            frond(graft, bud, reach, Y, 0.079, "8d2948", "ffd8c3")
        graft.oval("ffc378", bud + Y * 0.043, 0.063, 0.068, 0.056, 7)
        for i in range(3):
            start = V((sign * 0.257, 0.55, 0.146 - 0.185 * i))
            bend = start + V((sign * (0.352 + i * 0.035), 0.11 - i * 0.071, 0.067))
            hook = bend + V((sign * 0.131, -0.272, 0.018))
            tip = hook + V((-sign * 0.081, -0.161, 0.071))
            horn(graft, [(start, 0.083), (bend, 0.061), (hook, 0.041), (tip, 0.004)], "593537", "e8a28b")
            graft.line("e9b6a3", bend, bend + X * sign * 0.161 + Y * 0.12, 0.038, 0.002, 5)

    lantern = joint("rare_oren", "Beast", "Still")
    hook = V((0.067, 1.114, 0.296))
    horn(
        lantern,
        [(trunk, 0.141), ((-0.186, 0.94, -0.144), 0.069), ((-0.112, 1.16, 0.077), 0.052), (hook, 0.034)],
        "13504f",
        "b4be62",
        8,
    )
    pod = hook - Y * 0.17
    lantern.oval("ffd94a", pod, 0.124, 0.163, 0.12, 11, 2)
    for i in range(7):
        a = tau * i / 7
        radial = X * cos(a) + Z * sin(a)
        rib = pod + radial * 0.141
        horn(lantern, [(hook, 0.031), (rib, 0.016), (pod - Y * 0.175, 0.021)], "395642", "887b2a", 5)
        reach = radial * 0.417 + Y * (0.113 + 0.113 * cos(4 * a))
        if radial.z < 0.63:
            frond(lantern, trunk + radial * 0.214, reach, Y, 0.109, "123f44", "8db471")

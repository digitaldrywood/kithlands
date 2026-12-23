from math import cos, pi, sin

from nocturnes import V, X, Y, Z


def hounds(joint, taper, horn):
    ore = joint("origin_brin_3", "Beast", "Still")
    brow = joint("origin_brin_3", "Snout", "Still")
    for side in (-1, 1):
        for i, length in enumerate((0.36, 0.48, 0.29, 0.23, 0.18)):
            root = V((side * 0.105, 0.34 - 0.025 * i, 0.38 - 0.17 * i))
            vein = V((side * (0.36 + 0.11 * i), 1, -0.57)) * length
            taper(
                ore,
                [
                    (root, 0.112, 0.11),
                    (root + vein * 0.39, 0.107, 0.105),
                    (root + vein * 0.81, 0.076, 0.068),
                    (root + vein, 0.012, 0.009),
                ],
                "273647",
                "92edee",
                n=5,
            )
            ore.lock(root, vein * 0.54 + X * side * 0.16, Z, 0.092, "b67944", "37282a")
        for i in range(3):
            base = V((side * 0.18, 0.16 - i * 0.05, 0.24))
            horn(
                brow,
                [(base, 0.074), (base + V((side * 0.16, 0.08, -0.08)), 0.06),
                 (base + V((side * 0.24, 0.17 - i * 0.05, -0.22)), 0.006)],
                "314058", "98ece4", 5,
            )

    mantle = joint("origin_kest_1", "Beast", "Still")
    whiskers = joint("origin_kest_1", "Snout", "Still")
    for side in (-1, 1):
        across = X * side
        for row in range(6):
            for i, tint in enumerate(("82402c", "c76935", "db9852", "eed1a3")):
                root = V((side * (0.085 + i * 0.057), 0.46 - i * 0.086 - 0.024 * row, 0.42 - row * 0.147))
                reach = V((side * (0.19 - 0.016 * row), 0.12 - 0.117 * i, -0.44 + i * 0.028))
                mantle.lock(root, reach, across + Y * (1.6 - 0.49 * i), 0.114, tint, "512b24")
        for i in range(6):
            root = V((side * 0.17, 0.175 - i * 0.039, 0.305))
            flow = V((side * (0.22 + 0.072 * sin(i)), 0.05 - 0.071 * i, -0.24))
            whiskers.lock(root, flow, Z, 0.081, "d58b44" if i < 3 else "ffdfb7", "693625")

    coat = joint("origin_vara_3", "Beast", "Still")
    brass = "ecb967"
    for z, height, width, depth in ((0.31, 0.115, 0.414, 0.538), (0.13, 0.09, 0.373, 0.46), (-0.05, 0.09, 0.333, 0.394)):
        coat.sweep(
            [((0, height, z + dz), width * scale, depth * scale)
             for dz, scale in ((-0.126, 1), (-0.09, 1.025), (0.078, 0.95), (0.116, 0.89))],
            "822737", 16, straight=Z,
        )
        for side in (-1, 1):
            edge = [V((side * width * 1.022 * sin(i * pi / 8), height + depth * 1.022 * cos(i * pi / 8), z - 0.099)) for i in range(6)]
            for a, b in zip(edge, edge[1:]):
                coat.line(brass, a, b, 0.018, n=5)
            coat.oval(brass, edge[3], 0.032, 0.035, 0.033, 6)
    for side in (-1, 1):
        plate = V((side * 0.405, 0.156, 0.32))
        coat.oval("30253b", plate, 0.051, 0.18, 0.135, 8)
        boss = plate + X * side * 0.05
        for offset in (Y * 0.13, Z * 0.095):
            coat.line(brass, boss - offset, boss, 0.007, 0.045)
            coat.line(brass, boss, boss + offset, 0.045, 0.007)

    arch = joint("origin_sol_1", "Beast", "Still")
    bell = joint("origin_sol_1", "Snout", "Still")
    for side in (-1, 1):
        for radius in (0.52, 0.61):
            points = [V((side * radius * sin(i * pi / 16), 0.34 + radius * cos(i * pi / 16), 0.19)) for i in range(9)]
            for a, b in zip(points, points[1:]):
                arch.line(brass, a, b, 0.022, n=6)
        for i in range(1, 9, 2):
            ray = V((side * sin(i * pi / 16), cos(i * pi / 16), 0))
            foot = V((0, 0.34, 0.19))
            arch.line("ffedbc", foot + ray * 0.52, foot + ray * 0.61, 0.013, n=5)
        horn(arch, [((side * 0.24, 0.11, 0.21), 0.134),
                    ((side * 0.49, 0.225, 0.19), 0.108),
                    ((side * 0.574, 0.36, 0.19), 0.074)], "55462e", brass)
        for i in range(4):
            arch.lock((side * 0.24, 0.32 - i * 0.054, 0.26),
                      (side * 0.22, -0.12 - 0.08 * i, -0.46), X * side, 0.097, "ffefd0", "938575")
        bell.line("53383a", (side * 0.21, 0.01, 0.23), (0, -0.206, 0.328), 0.034)
    bell.sweep([((0, y, 0.328), r, r) for y, r in ((-0.379, 0.11), (-0.35, 0.107), (-0.296, 0.075), (-0.234, 0.069), (-0.196, 0.026))], brass, 10)
    bell.oval("69442e", (0, -0.387, 0.328), 0.039, 0.041, 0.039, 7)

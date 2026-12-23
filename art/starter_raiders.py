from math import cos, sin, tau

from nocturnes import V, X, Y, Z
from reliquary import band


def raiders(joint, taper, horn):
    brass, bronze, iron = "eeb763", "95522e", "343449"
    silver, glass, indigo = "dcefff", "84cbe2", "273554"

    def lens(piece, base, length, radius, color, lit=False):
        rim = base + Z * length
        piece.line(iron, base, rim, radius * 0.78, radius, 12, 1)
        piece.line(brass, rim - Z * 0.025, rim, radius * 1.07, n=12, m=1)
        piece.oval(color, rim, radius * 0.81, radius * 0.81, 0.021, 12, 2 if lit else 1)

    miner = joint("origin_brin_1", "Cowl", "Still")
    taper(
        miner,
        [
            ((0, 0.315, 0.012), 0.33, 0.338),
            ((0, 0.351, 0.002), 0.257, 0.26),
            ((0, 0.433, -0.025), 0.202, 0.208),
            ((0, 0.495, -0.038), 0.125, 0.128),
            ((0, 0.52, -0.042), 0.054, 0.06),
        ],
        "573324",
        "efaa43",
        1,
        18,
    )
    band(miner, brass, (0, 0.315, 0.012), 0.33, 0.338, 0.013)
    lens(miner, V((0, 0.406, 0.117)), 0.183, 0.101, "fff6ab", True)

    poacher = joint("origin_kest_3", "Cowl", "Still")
    band(poacher, "779e45", (0, 0.34, -0.011), 0.23, 0.25, 0.034, 0)
    for i, color in enumerate(["479179", "e6c482", "99ca68"]):
        start = V((-0.175, 0.343, 0.139 - 0.071 * i))
        plume = V((-0.105 - i * 0.125, 0.414 - i * 0.098, -0.17))
        poacher.lock(start, plume, Z, 0.084, color, "244434")
        poacher.line("c99c57", start, start + plume * 0.84 + Z * 0.037, 0.012, 0.004)
    basket = joint("origin_kest_3", "Beast", "Still")
    taper(
        basket,
        [((0, -0.067, -0.376), 0.173, 0.12), ((0, 0.243, -0.389), 0.31, 0.182)],
        "673914",
        "db9955",
        n=14,
    )
    for i in range(4):
        band(
            basket,
            "9a5a2a",
            (0, 0.023 + i * 0.074, -0.389),
            0.213 + i * 0.033,
            0.138 + i * 0.015,
            0.016,
            0,
            14,
        )
    for i in (-1, 0, 1):
        at = V((i * 0.162, 0.304 - abs(i) * 0.044, -0.417))
        basket.oval("caead6", at, 0.089, 0.136, 0.085, 9)
        for s in (-1, 1):
            basket.oval(
                "507b64",
                at + V((s * 0.038, 0.063 + s * 0.022, -0.065)),
                0.015,
                0.018,
                0.012,
                5,
            )

    lookout = joint("origin_vara_1", "Cowl", "Still")
    lens(lookout, V((0.094, 0.225, 0.193)), 0.215, 0.08, glass)
    band(lookout, indigo, (0, 0.344, -0.018), 0.236, 0.251, 0.043, 0)
    for i in range(6):
        lookout.lock(
            (0, 0.427, 0.098 - 0.06 * i),
            (0, 0.337 - 0.042 * i, -0.124 - 0.044 * i),
            Y + Z,
            0.089,
            "9ad9ef" if i == 0 else "5d78b7",
            indigo,
        )
    for s in (-1, 1):
        lookout.line(
            silver, (0, 0.46, 0.151), (s * 0.202, 0.329, 0.14), 0.023, 0.013, 6, 1
        )

    still = joint("origin_sol_3", "Beast", "Still")
    for s in (-1, 1):
        at = V((s * 0.149, 0.107, -0.405))
        still.oval(bronze, at, 0.154, 0.221, 0.135, 12, 1)
        band(still, brass, at, 0.156, 0.135, 0.02, n=12)
        spout = at + V((s * 0.221, 0.5 if s > 0 else 0.39, -0.034))
        horn(
            still,
            [
                (at + Y * 0.154, 0.088),
                (at + Y * 0.29, 0.064),
                (spout - X * s * 0.058, 0.049),
                (spout, 0.047),
            ],
            bronze,
            brass,
            9,
        )
        still.line(iron, spout, spout + X * s * 0.063, 0.06, n=9, m=1)
    goggles = joint("origin_sol_3", "Cowl", "Still")
    for s in (-1, 1):
        lens(goggles, V((s * 0.094, 0.232, 0.189)), 0.11, 0.082, "bc5835")

    witness = joint("chronicle_vara", "Cowl", "Still")
    band(witness, silver, (0, 0.353, -0.012), 0.231, 0.249, 0.031)
    for i in range(9):
        a = tau * i / 9
        normal = X * sin(a) + Z * cos(a)
        foot = normal * 0.225 + Y * 0.341
        reach = normal * 0.204 + Y * (0.448 if i % 3 == 0 else 0.273)
        witness.lock(foot, reach, normal, 0.121, "b1b6f8", indigo)
        witness.lock(
            foot + normal * 0.064, reach * 0.78, normal, 0.076, "eaffff", "5274ae"
        )
    for s in (-1, 1):
        witness.lock(
            (s * 0.183, 0.34, 0.18), (s * 0.064, -0.298, 0.04), Z, 0.074, glass, indigo
        )

    thief = joint("chronicle_sol", "Cowl", "Still")
    band(thief, bronze, (0, 0.351, -0.02), 0.234, 0.24, 0.035)
    for i in range(5):
        a = tau * i / 5
        foot = (X * sin(a) + Z * cos(a)) * 0.22 + Y * 0.346
        wick = foot + Y * (0.319 if i == 0 else 0.202)
        thief.line("ffe5a3", foot, wick, 0.06, 0.05, 9)
        thief.line(brass, foot, foot + Y * 0.089, 0.067, 0.08, 9, 1)
        thief.line(iron, wick, wick + Y * 0.052, 0.012)
        taper(
            thief,
            [
                (wick + Y * 0.035, 0.025, 0.024),
                (wick + Y * 0.087, 0.048, 0.043),
                (wick + Y * 0.184 - Z * 0.047, 0.003, 0.003),
            ],
            "ff9724",
            "ffef91",
            2,
            7,
        )


def rare_raiders(joint, taper, horn):
    taker = joint("rare_kest", "Cowl", "Still")
    taper(
        taker,
        [
            ((0, 0.33, -0.015), 0.253, 0.266),
            ((0, 0.448, -0.028), 0.219, 0.237),
            ((0, 0.503, -0.035), 0.168, 0.169),
            ((0, 0.536, -0.04), 0.052, 0.056),
        ],
        "1b3044",
        "478694",
        n=14,
    )
    horn(
        taker,
        [
            ((0, 0.407, 0.168), 0.106),
            ((0, 0.393, 0.298), 0.085),
            ((0, 0.354, 0.385), 0.046),
            ((0, 0.259, 0.415), 0.006),
        ],
        "ad5924",
        "ffda86",
        8,
    )
    for s in (-1, 1):
        for i, color in enumerate(("fff3cc", "99e4d3", "4bb4ae", "347187", "274166")):
            root = V((s * 0.166, 0.389 - i * 0.019, 0.06 - i * 0.037))
            plume = V((s * (0.403 + 0.032 * i), 0.404 - i * 0.119, -0.181))
            taker.lock(root, plume, Z, 0.089, color, "112337")
            taker.line("d5b17e", root, root + plume * 0.83 + Z * 0.044, 0.012, 0.003)
        taker.lock(
            (s * 0.038, 0.367, 0.244),
            (s * 0.278, 0.091, -0.094),
            Z,
            0.082,
            "ffdb80",
            "743e23",
        )
    taker.oval("a7efd2", (0, 0.516, 0.148), 0.079, 0.115, 0.075, 9, 1)
    band(taker, "ba8046", (0, 0.475, 0.148), 0.076, 0.073, 0.015, n=12)

    oath = joint("rare_sol", "Cowl", "Still")
    sun = V((0, 0.469, -0.266))
    band(oath, "b66025", sun, 0.36, 0.36, 0.039, 1, 24, True)
    band(oath, "ffcc66", sun, 0.32, 0.32, 0.013, 2, 24, True)
    for i in range(-5, 6):
        a = tau * i / 16
        radial = X * sin(a) + Y * cos(a)
        root = sun + radial * 0.358
        reach = radial * (0.242 if i % 2 == 0 else 0.139)
        oath.lock(root, reach, Z, 0.064, "ffb53d", "85311c")
        oath.line(
            "fff3ab",
            root + Z * 0.035,
            root + reach * 0.71 + Z * 0.039,
            0.013,
            0.003,
            5,
            2,
        )
    for s in (-1, 1):
        oath.line(
            "b66025",
            (s * 0.166, 0.353, 0),
            sun + X * s * 0.333 - Y * 0.138,
            0.036,
            n=7,
            m=1,
        )
        oath.lock(
            (0, 0.381, 0.248), (s * 0.252, -0.08, -0.156), Z, 0.087, "aa341b", "442435"
        )
    seal = V((0, 0.401, 0.232))
    oath.line("29172a", seal - Z * 0.083, seal, 0.123, n=12, m=1)
    band(oath, "ffe695", seal, 0.113, 0.113, 0.017, 2, 16, True)
    oath.lock(seal + Y * 0.069, -Y * 0.143, Z, 0.041, "ffb454", "942b19")

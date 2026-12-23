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

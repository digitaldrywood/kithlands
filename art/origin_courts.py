"""Hand-laid surface inlays and storytelling around the two homeland squares.

The central cross, residents' walkways, return gate and first objective stay
clear of raised decoration. Keep all nine courts in separate instance batches.
"""

from math import pi, sin, tau

from origin_masons import (
    aqua,
    bloom,
    bronze,
    front,
    gold,
    lantern,
    night,
    petals,
    pine,
    right,
    smooth,
    tone,
    verdigris,
)
from region import (
    V,
    bake,
    bark,
    blade,
    box,
    brass,
    face,
    gem,
    leaf,
    oak,
    pick,
    radial,
    rng,
    shaft,
    slate,
    steel,
    u,
    up,
    warm,
)


def course(r, w, y, n, palette, start=0, end=tau):
    """Segmented inset with a bevel facing the light."""
    for i in range(n):
        d = radial(start + (i + 0.016) * (end - start) / n)
        e = radial(start + (i + 0.984) * (end - start) / n)
        a = up * y
        c = pick(palette)
        face(c, a + r * d, a + (r - w) * d, a + (r - w) * e, a + r * e)
        face(
            tone(c, 1.243),
            a + r * d,
            a + r * e,
            a + (r + 0.015) * e - up * 0.008,
            a + (r + 0.015) * d - up * 0.008,
        )


def inlay(n, r, y, colors, offset=0, inner=0.42):
    """Split lozenges, with different colors on either side of each seam."""
    for j in range(n):
        d = radial(tau * j / n + offset)
        w = d.cross(up) * r * 0.683 / n
        p = up * y
        a = p + d * r * inner
        b = p + d * r
        m = p + d * r * (inner + 0.23)
        c = pick(colors)
        face(c, a, m + w, b)
        face(tone(c, 0.65), a, b, m - w)


def chips(p, c, radius=0.452, n=18):
    for i in range(n):
        p0 = p + radial(i * 2.4) * u(0.02, radius)
        size = u(0.046, 0.112)
        gem(p0, size, size * u(0.442, 1.04), pick(c), 5)


def altar(p, c):
    for h, w, r, v in (
        (-0.061, 0.512, 0.53, steel),
        (0.064, 0.512, 0.348, c),
        (0.221, 0.316, 0.261, bronze),
        (0.352, 0.239, 0.436, c),
        (0.542, 0.521, 0.521, bronze),
    ):
        shaft(p + up * h, p + up * (h + 0.172), w, v, 8, r)
    return p + up * 0.723


def bench(p, c):
    for s in (-1, 1):
        for z in (-1, 1):
            t = p + right * s * 0.823 + front * z * 0.286
            shaft(t, t + up * 0.863, 0.071, pick(bark), 5)
        box(p + right * s * 0.823 + up * 0.236, (0.127, 0.081, 0.77), c)
    for j in range(4):
        box(
            p + up * 0.894 + front * (j - 1.5) * 0.192, (2.022, 0.114, 0.187), pick(oak)
        )
    for j in range(2):
        box(p + up * 0.288 + front * (j - 0.5) * 0.218, (1.815, 0.06, 0.205), pick(oak))
    return p + up * 0.954


def urn(p, size, c, glaze):
    rings = [
        (0, 0.209),
        (0.058, 0.251),
        (0.306, 0.329),
        (0.482, 0.281),
        (0.581, 0.157),
        (0.632, 0.194),
    ]
    prev = []
    for j, (h, r) in enumerate(rings):
        this = [p + size * (radial(i * tau / 9) * r + up * h) for i in range(9)]
        if prev:
            for i in range(9):
                face(
                    glaze if j in (1, 3, 5) else c,
                    prev[i - 1],
                    prev[i],
                    this[i],
                    this[i - 1],
                )
        prev = this
    face(night, *reversed(prev))
    return p + up * size * 0.633


def basket(p, r, c):
    for j in range(5):
        stem = p + up * r * j * 0.148
        shaft(
            stem,
            stem + up * r * 0.145,
            r * (0.837 + j * 0.047),
            pick(["a27146", "83532f", "ad7640"]),
            11,
        )
    for i in range(18):
        d = radial(i * tau / 18)
        shaft(p + d * r * 0.836, p + d * r * 1.042 + up * r * 0.771, r * 0.028, c, 4)
    return p + up * r * 0.75


def clothline(o, w, colors):
    for s in (-1, 1):
        p = o + right * s * w
        shaft(p - up * 0.163, p + up * 1.815, 0.068, pick(oak), 6)
        shaft(p + up * 1.596, p + up * 1.719, 0.088, brass, 6)
        gem(p + up * 1.847, 0.101, 0.156, gold)
    p = o - right * w + up * 1.61
    for i in range(1, 19):
        t = i / 18
        q = o + right * w * (2 * t - 1) + up * (1.61 - sin(pi * t) * 0.247)
        shaft(p, q, 0.019, "996e44", 4)
        if i % 2 == 0:
            a = p - right * w / 15
            b = p + right * w / 15
            c = p - up * u(0.29, 0.613) + front * u(0.047, 0.16)
            face(pick(colors), a, b, c + right * 0.077, c - right * 0.077)
            face(brass, c - right * 0.077, c + right * 0.077, c - up * 0.059)
        p = q


def planted(p, colors, flowers=None, scale=1):
    for j in range(13):
        d = radial(j * 2.4)
        q = p + d * u(0.01, 0.22) * scale
        tip = d * u(0.158, 0.491) + up * u(0.089, 0.589)
        a = tip.cross(up).normalized() * u(0.039, 0.089) * scale
        blade(q, tip * scale, a, pick(colors))
        if flowers and j % 5 == 0:
            stalk = q + up * u(0.214, 0.499) * scale
            shaft(q, stalk, 0.011, pick(colors), 3)
            bloom(stalk, scale * 0.084, pick(flowers))


def candles(p, n):
    for j in range(n):
        q = p + radial(j * 2.4) * u(0.069, 0.367)
        h = u(0.112, 0.348)
        shaft(q, q + up * h, 0.063, pick(["edc983", "fbdf96", "c38952"]), 6)
        gem(q + up * (h + 0.061), 0.037, 0.088, warm, 4)


def alden():
    # Watch cords dry alongside the meal sacks, each in its family's dye.
    course(2.627, 0.168, 0.011, 46, ["534037", "574532", "6a4b32"])
    course(2.466, 0.048, 0.013, 28, ["bc8741", "997143"])
    course(1.947, 0.076, 0.015, 26, ["6b4e36"])
    for j in range(16):
        d = radial(j * tau / 16)
        p = up * 0.017 + d * 2.221
        w = d.cross(up) * 0.064
        face(
            bronze,
            p - d * 0.19 - w,
            p - d * 0.19 + w,
            p + d * 0.19 + w,
            p + d * 0.19 - w,
        )
    clothline(
        V((-2.284, 0, -5.904)),
        1.084,
        ["5a3752", "285466", "d69739", "2c6563", "8d3021"],
    )
    for j in range(5):
        p = V((-2.73 + j * 0.501, 0, -5.647))
        size = u(0.872, 1.343)
        q = urn(p, size, pick(["c9935d", "ae7a4b", "b09068"]), "926230")
        shaft(q, q + up * 0.109, 0.129, "d1aa76", 7, 0.174)
        shaft(q - up * 0.053, q + up * 0.031, 0.114, "664333", 7)
    p = V((3.922, 0, -5.341))
    for j in range(4):
        o = p + right * (j % 2) * 0.531 + front * (j // 2) * 0.459
        q = basket(o, 0.303, bark[0])
        for i in range(17):
            d = radial(i * 2.401)
            v = q + d * u(0.01, 0.221)
            t = v + up * u(0.337, 0.739) + d * 0.167
            shaft(v, t, 0.014, "b5974c", 3)
            shaft(
                t, t + up * 0.171, 0.046, pick(["d8ae4a", "c68c3b", "ebcc7a"]), 4, 0.012
            )


def emberfruit(center, yaw, blush, leaf):
    rings = []
    for height, radius in ((-0.078, 0.052), (-0.012, 0.092), (0.043, 0.089), (0.078, 0.054)):
        ring = [
            center + radial(yaw + tau * i / 8) * radius + up * (height + 0.004 * (i % 2))
            for i in range(8)
        ]
        if rings:
            low = rings[-1]
            for i in range(8):
                lower = "6a231c" if len(rings) == 1 else blush
                upper = "e96b26" if len(rings) == 3 and i < 4 else blush
                face((lower, lower, upper, upper), low[i], low[i - 1], ring[i - 1], ring[i])
        rings.append(ring)
    face("562222", *rings[0])
    dimple = center + up * 0.059
    for i in range(8):
        face((blush, blush, "772a14"), rings[-1][i], rings[-1][i - 1], dimple)
    axis = radial(yaw)
    stem = dimple + up * 0.065 + axis * 0.021
    shaft(dimple, stem, 0.011, "532c1a", 4, 0.007)
    if leaf:
        blade(stem - up * 0.013, axis * 0.11 - up * 0.029, axis.cross(up) * 0.032, "88833a")


def rook():
    # Burnt irrigation channels vein the orchard basalt.
    for i in range(11):
        d = radial(i * tau / 11)
        p = d * u(1.511, 2.532) + up * 0.007
        w = d.cross(up)
        a = w * 0.005
        tint = "572526"
        for j in range(7):
            q = p + d * u(0.205, 0.641) + w * u(-0.469, 0.476)
            b = w * u(0.021, 0.067) * (0.08 if j == 6 else 0.78)
            heat = pick(["bd5321", "904328", "9b341d", warm])
            face("34202a", p - a * 2, p + a * 2, q + b * 2, q - b * 2)
            face(
                (tint, tint, heat, heat),
                p - a + up * 0.002,
                p + a + up * 0.002,
                q + b + up * 0.002,
                q - b + up * 0.002,
            )
            p, a, tint = q, b, heat
    for x in (-3.4, 3.5):
        p = V((x, 0, -5.421))
        for j in range(11):
            d = radial(j * 2.4)
            t = p + d * u(0.218, 0.786)
            h = u(0.18, 0.721)
            shaft(t - up * 0.182, t + up * h, 0.224, pick(slate), 6)
            shaft(t + up * (h - 0.115), t + up * (h - 0.083), 0.228, "d75d23", 6)
        for i in range(3):
            q = basket(p + right * (i - 1) * 0.67 + front * 0.882, 0.327, "543026")
            for j in range(11):
                yaw = i * 0.91 + u(0, 0.24)
                height = u(0.024, 0.041)
                color = pick(["ae271a", "d99228", "ec5423", "d33524"])
                if j < 7:
                    center = q + radial(i * 0.91 + tau * j / 7) * 0.217 + up * height
                elif j == 7:
                    center = q + up * height
                else:
                    center = q + radial(i * 0.91 + tau * j / 3) * 0.113 + up * (height + 0.139)
                emberfruit(center, yaw + 2.4 * j, color, j >= 8 or j % 3 == 1)
            planted(q + up * 0.138, ["893326", "9c4623", "d27b31"], scale=0.473)


def mira():
    # Flowerbed arcs leave two broad, traversable aisles across the garden.
    for j in range(4):
        a = j * pi / 2 + 0.53
        b = a + 0.504
        course(4.487, 0.108, 0.074, 8, smooth, a, b)
        course(3.37, 0.142, 0.076, 7, smooth, a, b)
        for k in range(10):
            q = radial(u(a, b)) * u(3.45, 4.35)
            planted(q, leaf, petals + ["d7b9e1", "fff2d8"], u(0.57, 1.038))
        t = radial((a + b) / 2)
        q = urn(t * 3.926, 1.022, "ae6743", verdigris)
        planted(q, leaf, petals)
    for k in range(8):
        d = radial(k * tau / 8)
        for i in range(4):
            p = up * 0.008 + d * (1.75 + 0.317 * i)
            blade(
                p, d * 0.298, d.cross(up) * 0.095, pick(["a5764b", "bb9362", "b7805a"])
            )
    for k in range(100):
        d = radial(k * 2.4)
        blade(
            d * u(0.881, 4.21) + up * u(0.007, 0.022),
            radial(u(0, tau)) * 0.084,
            d * 0.036,
            pick(petals),
        )


def brin():
    course(2.37, 0.265, 0.009, 24, slate)
    for r in (2.01, 2.154, 2.396):
        course(r, 0.039, 0.014, 24, [bronze, brass])
    for i in range(16):
        t = i * tau / 16
        box(radial(t) * 2.473 + up * 0.001, (0.241, 0.031, 0.174), steel, t)
        gem(radial(t) * 2.246 + up * 0.02, 0.046, 0.026, gold)
    # A bent tramline ending in a cart of luminous raw ore.
    for side in (-1, 1):
        for i in range(9):
            z = -6.44 + i * 0.384
            if side < 0:
                box((3.91, 0.029, z), (1.654, 0.066, 0.144), pick(oak))
            gem((3.91 + side * 0.657, 0.069, z), 0.053, 0.041, bronze)
        box((3.91 + side * 0.532, 0.096, -4.944), (0.086, 0.076, 3.36), steel)
        for s in (-1, 1):
            p = V((3.91 + side * 0.577, 0.374, -5.07 + s * 0.527))
            shaft(p - right * 0.081, p + right * 0.081, 0.279, steel, 10)
            shaft(p - right * 0.106, p + right * 0.106, 0.126, brass, 8)
        box((3.91 + side * 0.638, 0.808, -5.07), (0.096, 0.791, 1.608), pick(slate))
        box((3.91, 0.808, -5.07 + side * 0.785), (1.321, 0.791, 0.097), pick(slate))
        box((3.91 + side * 0.638, 1.219, -5.07), (0.157, 0.078, 1.741), brass)
    chips(V((3.93, 1.182, -5.015)), ["587888", "437989", "68def5", aqua], 0.578, 35)
    for k in range(31):
        p = V((3.91 + u(-0.53, 0.51), 1.178, -5.07 + u(-0.68, 0.68)))
        gem(
            p,
            u(0.129, 0.242),
            u(0.147, 0.483),
            pick(["30618a", "73c0d9", "639cc1", aqua]),
            5,
        )


def kest():
    clothline(V((3.742, 0, -4.974)), 1.283, ["416641", "914524", "b08656", "793528"])
    for k in range(43):
        t = u(0, tau)
        d = radial(t)
        p = d * u(1.212, 4.473) + up * 0.013
        a = radial(t + u(0.1, 1.471))
        side = a.cross(up)
        length = u(0.16, 0.473)
        c = pick(["cfbda1", "966944", "b28151", "81512f"])
        for s in (-1, 1):
            face(c, p, p + a * length, p + a * length * 0.49 + side * s * 0.062)
        face(
            "e3c68d",
            p - a * 0.038 + up * 0.002,
            p + a * length + up * 0.002,
            p + side * 0.013 + up * 0.003,
        )
    for k in range(5):
        p = V((3.024 + k * 0.416, 0, -4.655))
        planted(p, leaf)
        q = urn(p, 1.03, "77502c", bronze)
        planted(q, pine, scale=1.246)
    for k in range(14):
        p = V((-2.521 + u(-1.081, 0.887), 0, -5.166 + u(-0.337, 0.441)))
        planted(p, leaf, ["d3874b", "dc8e34"], 0.711)


def fenn():
    # Nautilus set in the sand, opposite graduated chemist's bottles.
    for j in range(82):
        t = j * 0.145
        p = radial(t) * (0.26 + t * 0.213) + up * 0.011
        q = radial(t + 0.145) * (0.26 + (t + 0.145) * 0.213) + up * 0.011
        v = radial(t) * 0.074
        face(pick(["be9469", "beaa7d", "617d81"]), p - v, p + v, q + v, q - v)
        if j % 4 == 0:
            gem(p, 0.08, 0.045, pick(["b2cac7", "ce8c72", "dbcc9d"]), 6)
    q = bench(V((3.831, 0, -5.352)), gold)
    for j in range(2):
        for k in range(6):
            p = q + right * (k - 2.5) * 0.295 + front * (j - 0.5) * 0.342
            h = u(0.248, 0.541)
            c = pick(["427c79", "5a587c", "64b4ac", "d88654", aqua])
            shaft(p, p + up * h * 0.517, 0.104, c, 8, 0.14)
            shaft(p + up * h * 0.51, p + up * h * 0.816, 0.14, c, 8, 0.041)
            shaft(p + up * h * 0.81, p + up * h, 0.054, gold, 7)
            shaft(p + up * h, p + up * (h + 0.064), 0.048, oak[2], 6)
    for s in (-1, 1):
        for j in range(17):
            p = V((s * u(2.818, 5.081), 0, u(2.843, 4.601)))
            d = radial(j * 2.4)
            h = u(0.167, 0.697)
            shaft(
                p,
                p + d * 0.112 + up * h,
                0.067,
                pick(["563d75", "8d577d", "bd625e"]),
                6,
                0.107,
            )
            gem(p + d * 0.112 + up * h, 0.088, 0.082, pick(["d8bec4", "e4bf87", aqua]))


def vara():
    # A ring of clock numerals and a scribe's many sealed ledger rolls.
    for r in (1.67, 2.11, 2.213):
        course(r, 0.057, 0.012, 48, ["4c535e", "474668"])
    inlay(8, 1.63, 0.012, ["8dacb6", "788cba"], inner=0.223)
    inlay(8, 1.254, 0.014, ["606888", "4a5a76"], pi / 8)
    for j in range(12):
        t = j * tau / 12
        for k in range(1 + j % 3):
            d = radial(t)
            p = d * 1.893 + d.cross(up) * (k - j % 3 * 0.5) * 0.092
            box(p, (0.237, 0.031, 0.047), bronze, t)
    q = bench(V((3.964, 0, -5.226)), steel)
    for j in range(7):
        p = q + right * (j - 3) * 0.231
        for k in range(1 + j % 3):
            p = p + up * (0.091 if k == 0 else 0.179)
            shaft(p - front * 0.298, p + front * 0.293, 0.094, "c6a778", 8)
            shaft(p - front * 0.04, p + front * 0.036, 0.103, "813034", 8)
    for s in (-1, 1):
        for j in range(14):
            p = V((s * u(2.898, 5.31), 0, u(3.513, 5.741)))
            q = p + up * u(0.141, 0.657) + right * u(-0.231, 0.221)
            shaft(p, q, 0.073, pick(["899fbd", "a2a7c2", "6b82b5"]), 5, 0.017)


def oren():
    for sign in (-1, 1):
        x = sign * 2.838
        for z in (-2.31, -1.073, 1.073, 2.31):
            p = V((x, 0, z))
            shaft(p, p + up * 0.346, 0.109, pick(bark), 7)
            for y in (0.216, 0.261):
                shaft(p + up * y, p + up * (y + 0.038), 0.121, "97734a", 7)
        for z in (-1.693, 1.693):
            p = V((x, 0.232, z - 0.623))
            q = p + front * 0.622 - up * 0.128
            shaft(p, q, 0.029, "b29867", 5)
            shaft(q, p + front * 1.244, 0.029, "b29867", 5)
    for j in range(2):
        for k in range(18):
            d = radial(k * 2.4)
            p = V((3.841 if j else -3.627, 0, -4.55 if j else 4.32)) + d * u(
                0.016, 1.381
            )
            planted(p, ["507847", "758937", "387453"], scale=u(0.48, 1.136))
            q = p + up * u(0.222, 0.813)
            shaft(p, q, 0.058, "ae845d", 5, 0.083)
            shaft(
                q, q + up * 0.127, 0.229, pick(["974161", "8e4d65", "a84b72"]), 8, 0.054
            )
            for i in range(4):
                gem(q + radial(i * pi / 2) * 0.172, 0.033, 0.037, aqua)
    for j in range(25):
        t = u(-2.604, 2.604)
        x = u(-2.81, 2.81)
        face(
            "38211e",
            (x, 0.022, t),
            (x + 0.426, 0.022, t - 0.005),
            (x, 0.022, t + 0.018),
        )


def sol():
    # Limestone rays lead into the cloister. A bell fragment rests among
    # votives on the left, a small hand bell on the right.
    for r in (2.127, 2.451):
        course(r, 0.115, 0.017, 36, [brass, "ac7744", "9c7751"])
    inlay(12, 1.948, 0.011, ["b07f49", "a18456"], inner=0.316)
    course(0.625, 0.065, 0.017, 18, [bronze])
    for x in (-3.613, 3.823):
        p = V((x, 0, -5.366))
        q = altar(p, "988868")
        candles(q, 6)
        for j in range(6):
            d = radial(j * 2.4)
            v = p + d * 0.877
            box(v + up * 0.066, (0.457, 0.183, 0.28), pick(smooth), j * 2.4)
            candles(v + up * 0.158, 3)
        lantern(p + up * 1.817)
        for s in (-1, 1):
            shaft(
                p + right * s * 0.392,
                p + up * 2.396 + right * s * 0.392,
                0.068,
                bronze,
                6,
            )
        box(p + up * 2.286, (1.047, 0.124, 0.126), brass)
        shaft(p + up * 2.102, p + up * 2.308, 0.019, night, 5)


def courts():
    for i, build in enumerate((alden, rook, mira, brin, kest, fenn, vara, oren, sol)):
        rng.seed(722 + i)
        build()
        bake(build.__name__ + "Court")

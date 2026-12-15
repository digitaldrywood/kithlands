# /// script
# dependencies = ["numpy>=2", "soundfile>=0.13"]
# ///
"""Original mono cloth, shell, ice and lava Foley. uv run art/field_foley.py"""

from pathlib import Path

import numpy as np
import soundfile as sf

OUT = Path(__file__).resolve().parents[1] / "godot" / "audio" / "sfx"
RATE = 24000
rng = np.random.default_rng(33421)
tau = 2 * np.pi


def sound(name, duration, layers):
    wave = np.zeros(round(duration * RATE))
    for start, signal, gain in layers:
        offset = round(start * RATE)
        size = min(len(signal), len(wave) - offset)
        wave[offset : offset + size] += signal[:size] * gain
    # High crest factors for transient contacts. Leave space for simultaneous
    # boot, garment, voice, environmental and musical layers on the mixer.
    wave[-240:] *= np.linspace(1, 0, 240)
    wave *= min(0.61 / np.max(abs(wave)), 0.093 / np.sqrt(np.mean(wave**2)))
    sf.write(OUT / f"{name}.wav", wave, RATE, subtype="PCM_16")


def pulse(hz, seconds, width=0, rise=0.002, sweep=0, noise=rng):
    t = np.arange(round(seconds * RATE)) / RATE
    if width:
        bins = np.fft.rfftfreq(len(t), 1 / RATE)
        band = np.exp(-0.5 * ((bins - hz) / width) ** 2)
        band *= 1 - np.exp(-((bins / 62) ** 2))
        carrier = np.fft.irfft(
            band * np.exp(1j * noise.uniform(0, tau, len(bins))), n=len(t)
        )
        carrier /= np.std(carrier)
    else:
        carrier = np.sin(tau * t * (hz + sweep * t * 0.5))
    return carrier * (1 - np.exp(-t / rise)) * np.exp(-5.2 * t / seconds)


# The sleeve brushes twice, then settles against the body.
sound(
    "sleeve",
    0.30,
    [
        (0.008, pulse(920, 0.25, 490, 0.049), 0.65),
        (0.027, pulse(2360, 0.13, 900, 0.025), 0.29),
        (0.097, pulse(1250, 0.19, 710, 0.033), 0.48),
    ],
)
friction = np.random.default_rng(18373)
# Leather straps flex under tension then creak back against the buckle.
sound(
    "strap",
    0.29,
    [
        (0.012, pulse(420, 0.20, 180, 0.017), 0.41),
        (0.043, pulse(269, 0.15, sweep=760, rise=0.011), 0.08),
        (0.072, pulse(890, 0.12, 240), 0.28),
        (0.109, pulse(197, 0.18, sweep=-440), 0.06),
    ]
    + [
        (0.019 + i * 0.0061 + i**2 * 0.00017, pulse(460 + i * 17, 0.036, 180, noise=friction), 0.09)
        for i in range(21)
    ],
)
# Independent rings moving against their neighbours.
links = [(0.015, pulse(990, 0.23, 410, 0.031), 0.41)]
for _ in range(19):
    at = rng.triangular(0.006, 0.033, 0.16)
    pitch = rng.uniform(1460, 3830)
    links.append((at, pulse(pitch, rng.uniform(0.04, 0.13)), 0.13))
    links.append((at, pulse(pitch * 1.83, 0.045), 0.036))
sound("rings", 0.29, links)
# Two overlapping plate contacts, low shell modes decaying under higher ones.
plates = []
for at, hz, level in [(0.009, 348, 0.66), (0.067, 423, 0.43)]:
    plates.append((at, pulse(1100, 0.087, 670), level))
    for k in [1, 1.71, 2.8, 4.63]:
        plates.append((at, pulse(hz * k, 0.24 / np.sqrt(k)), level / k))
sound("lames", 0.31, plates)

# Friable glass and scoria, an ice slab, and a muffled underwater kick.
sound(
    "scoria",
    0.24,
    [
        (0, pulse(155, 0.17, 81), 0.74),
        (0.008, pulse(688, 0.12, 337), 0.57),
    ]
    + [
        (rng.uniform(0.016, 0.148), pulse(rng.uniform(1200, 3690), 0.065, 430), 0.28)
        for _ in range(13)
    ],
)
sound(
    "glaze",
    0.28,
    [
        (0, pulse(307, 0.11, 160), 0.66),
        (0.006, pulse(814, 0.24, sweep=-135), 0.28),
        (0.026, pulse(1106, 0.18, sweep=198), 0.24),
        (0.051, pulse(2440, 0.13, 620), 0.18),
    ],
)
sound(
    "fin",
    0.36,
    [
        (0, pulse(155, 0.35, 65, 0.034), 0.88),
        (0.062, pulse(454, 0.29, 181, 0.038), 0.39),
        (0.11, pulse(404, 0.13, sweep=970), 0.071),
        (0.143, pulse(594, 0.085, sweep=1250), 0.049),
    ],
)

# A school rushing past followed by a trail of bubbles. A thermal vent
# fractures, releases pressure in two breaths and trails off into steam.
sound(
    "shoal",
    1.64,
    [
        (0, pulse(234, 1.4, 115, 0.32), 0.84),
        (0.32, pulse(723, 1.19, 340, 0.23), 0.38),
    ]
    + [
        (rng.uniform(0.36, 1.44), pulse(rng.uniform(440, 927), 0.13, sweep=1910), 0.065)
        for _ in range(24)
    ],
)
sound(
    "vent",
    1.93,
    [
        (0, pulse(83, 1.18, 33, 0.078), 0.47),
        (0.13, pulse(380, 1.68, 161, 0.18), 0.58),
        (0.45, pulse(1187, 1.46, 570, 0.24), 0.20),
    ]
    + [
        (rng.uniform(0.035, 0.45), pulse(rng.uniform(430, 930), 0.091, 310), 0.16)
        for _ in range(8)
    ],
)

# A shell closing twice, then a pocket of trapped air escaping. Leave the
# first half of the windup clear enough to hear an approaching second foe.
sound(
    "clack",
    0.67,
    [(0.025, pulse(227, 0.51, 81, 0.009), 0.55)]
    + [
        (at, pulse(hz, length, width, 0.001), level)
        for at in (0.012, 0.146)
        for hz, length, width, level in (
            (804, 0.125, 120, 0.62),
            (1730, 0.064, 640, 0.43),
            (402, 0.093, 0, 0.33),
        )
    ]
    + [
        (at, pulse(hz, 0.083, sweep=1180), level)
        for at, hz, level in (
            (0.173, 437, 0.19), (0.186, 372, 0.22), (0.220, 830, 0.12),
            (0.311, 576, 0.09), (0.388, 490, 0.075), (0.472, 804, 0.041),
        )
    ],
)

# Low throat rattle, pressure release, then burning grit. Descending formants
# leave room in the upper register for the party's casting sounds.
sound(
    "hiss",
    0.92,
    [
        (0.03, pulse(270, 0.78, 95, 0.05), 0.58),
        (0.04, pulse(1760, 0.84, 670, 0.14), 0.34),
        (0.23, pulse(840, 0.64, 260, 0.09), 0.26),
    ]
    + [
        (0.04 * i, pulse(230 - 12 * i, 0.18, 37, 0.004), 0.42)
        for i in range(9)
    ],
)
sound(
    "crackle",
    0.62,
    [
        (0.01, pulse(118, 0.57, 54, 0.006), 0.53),
        (0.084, pulse(352, 0.46, 133, 0.04), 0.29),
    ]
    + [
        (rng.uniform(0.0, 0.38), pulse(rng.uniform(680, 2600), 0.059, 463, 0.001), 0.27)
        for _ in range(18)
    ],
)

# A pinch and tear, followed by loose leaves brushing the gatherer's cuff.
sound(
    "sprig",
    0.50,
    [
        (0.00, pulse(1580, 0.33, 910, 0.056), 0.68),
        (0.09, pulse(3420, 0.16, 1230, 0.012), 0.28),
        (0.13, pulse(478, 0.046, 160), 0.88),
        (0.14, pulse(1980, 0.042, 940), 0.59),
        (0.18, pulse(1050, 0.31, 570, 0.043), 0.56),
    ],
)
# Seedbed earth breaks in clumps and smaller grains fall back into the furrow.
sound(
    "loam",
    0.56,
    [
        (0.015, pulse(170, 0.31, 85, 0.019), 0.75),
        (0.041, pulse(590, 0.33, 351, 0.049), 0.64),
    ]
    + [
        (rng.triangular(0.09, 0.18, 0.49), pulse(rng.uniform(400, 2700), 0.059, 240),
         rng.uniform(0.035, 0.17))
        for _ in range(55)
    ],
)
# A blown vial, rising beads of gas and the hollow cork seating at the end.
sound(
    "vial",
    0.84,
    [(0.006, pulse(hz, 0.65), gain) for hz, gain in [(1358, 0.24), (2840, 0.10), (4081, 0.07)]]
    + [
        (at, pulse(hz, 0.118, rise=0.004, sweep=4600), 0.42)
        for at, hz in [(0.08, 317), (0.17, 455), (0.225, 380), (0.31, 610), (0.38, 670)]
    ]
    + [
        (0.545, pulse(440, 0.23, sweep=-1430), 0.65),
        (0.540, pulse(1250, 0.11, 740), 0.42),
    ],
)
# Two diminishing contacts excite the same inharmonic iron modes.
sound(
    "anvil",
    0.94,
    [
        (at, pulse(hz, decay), gain * level)
        for at, level in [(0.004, 1.0), (0.225, 0.48)]
        for hz, decay, gain in [(209, 0.33, 0.52), (711, 0.7, 0.31), (1274, 0.78, 0.22),
                                (1921, 0.54, 0.13), (3221, 0.28, 0.11)]
    ]
    + [(at, pulse(1650, 0.082, 980), gain) for at, gain in [(0.0, 0.65), (0.221, 0.35)]],
)
# A short felt-backed wooden detent when keyboard or controller focus moves.
sound(
    "detent",
    0.108,
    [
        (0.001, pulse(476, 0.094), 0.46),
        (0.007, pulse(845, 0.064), 0.13),
        (0.003, pulse(1640, 0.066, 620), 0.21),
    ],
)

# A pressure front followed by streams of tiny, rising bubble resonances.
# Leave room for the dry hit cue that only plays on actual contact.
spray = np.random.default_rng(4721)
sound(
    "breaker",
    0.72,
    [
        (0, pulse(184, 0.21, sweep=-610), 0.95),
        (0.009, pulse(295, 0.61, 135, 0.013), 1.1),
        (0.035, pulse(1130, 0.67, 535, 0.066), 0.58),
    ]
    + [
        (at, pulse(hz, 0.066, sweep=hz * 8), 0.48 * (1 - at))
        for at, hz in zip(spray.uniform(0.04, 0.55, 61), spray.uniform(335, 1770, 61))
    ],
)
# Short basalt fracture with diminishing chips. The next windup can begin
# on the same frame, so keep the main weight below its crackling warning.
sound(
    "fracture",
    0.54,
    [
        (0, pulse(139, 0.36, sweep=-330), 1.15),
        (0.002, pulse(143, 0.53, 78), 1.1),
        (0.004, pulse(590, 0.17, 335), 0.64),
        (0.062, pulse(243, 0.39, 108, 0.03), 0.52),
    ]
    + [
        (at, pulse(hz, 0.06, 170), 0.31 * (1 - at * 2))
        for at, hz in zip(spray.uniform(0.04, 0.44, 28), spray.uniform(740, 3100, 28))
    ],
)


def hoof(shift):
    return [
        (0, pulse(106 * shift, 0.19, sweep=-190), 0.82),
        (0.001, pulse(375 * shift, 0.112, 68, 0.00075), 0.51),
        (0.003, pulse(1710 * shift, 0.038, 615, 0.0005), 0.34),
        (0.009, pulse(645 * shift, 0.067, 118), 0.26),
        (0.018, pulse(213, 0.14, 130), 0.38),
    ]


sound("hoof", 0.2, hoof(1))
sound(
    "hooves",
    0.22,
    hoof(0.91) + [(t + 0.023, y, gain * 0.8) for t, y, gain in hoof(1.12)],
)


def pad(scale):
    return [
        (0, pulse(96 * scale, 0.182, 42, 0.007), 0.91),
        (0.008, pulse(237 * scale, 0.15, 128, 0.009), 0.6),
        (0.026, pulse(1090, 0.114, 544, 0.011), 0.24),
    ]


sound("pad", 0.21, pad(1))
sound(
    "pads",
    0.26,
    pad(0.93) + [(t + 0.041, y, gain * 0.9) for t, y, gain in pad(1.1)],
)

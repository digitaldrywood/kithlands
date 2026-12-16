# /// script
# dependencies = ["numpy>=2", "soundfile>=0.13"]
# ///
"""Between the Reeds. Original instruments, score and Foley. uv run art/score.py"""

from pathlib import Path

import numpy as np
import soundfile as sf

OUT = Path(__file__).resolve().parents[1] / "godot" / "audio"
(OUT / "sfx").mkdir(exist_ok=True)
R = 24000
BEAT = 60 / 96
N = round(R * BEAT * 4 * 24)
tau = np.pi * 2
rng = np.random.default_rng(14121)
mix = np.zeros((N, 2))


def clock(seconds):
    return np.arange(round(R * seconds)) / R


def hiss(t, center, width):
    bins = np.fft.rfftfreq(len(t), 1 / R)
    env = np.exp(-0.5 * ((bins - center) / width) ** 2) * (
        1 - np.exp(-((bins / 80) ** 2))
    )
    y = np.fft.irfft(env * np.exp(1j * rng.uniform(0, tau, len(bins))), n=len(t))
    return y / np.std(y)


def envelope(t, rise, fall):
    return (1 - np.exp(-t / rise)) * (1 - np.exp((t - t[-1]) / fall))


def place(y, start, gain, pan):
    # Overdub the previous pass's release tails into the start of the loop.
    i = (np.arange(len(y)) + round(start * R)) % N
    mix[i] += np.outer(gain * y, [np.sqrt(1 - pan), np.sqrt(1 + pan)])


def voice(note, length, instrument):
    f = 440 * 2 ** ((note - 69 + rng.normal(0, 0.017)) / 12)
    t = clock(length)
    phase = tau * f * t
    if instrument in ("lute", "pizz"):
        decay = 3.3 if instrument == "lute" else 7
        y = 0.19 * hiss(t, 2250, 1600) * np.exp(-110 * t)
        contact = rng.uniform(0.14, 0.24)
        for k in range(1, min(16, int(9500 / f))):
            partial = np.sin(phase * k * (1 + 0.000035 * k * k))
            y += (
                partial
                * np.sin(contact * np.pi * k)
                * np.exp(-decay * t * (0.55 + 0.15 * k))
                / k**1.12
            )
        return y * envelope(t, 0.002, 0.09)
    if instrument == "reed":
        bend = phase + 0.095 * np.sin(tau * 5 * t) + 0.44 * np.exp(-25 * t)
        air = 0.04 * hiss(t, 1450, 660)
        y = np.sin(bend) + 0.19 * np.sin(2 * bend) + 0.095 * np.sin(3 * bend)
        return (
            envelope(t, 0.06, 0.15) * (y + air) * (0.87 + 0.13 * np.sin(tau * 1.7 * t))
        )
    y = np.zeros_like(t)
    horn = instrument == "horn"
    for detune in (-0.003, 0.002, 0):
        vibrato = 0.11 * np.sin(tau * rng.uniform(4, 5) * t)
        a = phase * (1 + detune) + vibrato + rng.uniform(0, tau)
        for k in range(1, min(13, int(9500 / f))):
            bloom = (1 - np.exp(-t * 0.9 * k)) if horn else 1
            y += np.sin(k * a) * bloom / k ** (1.05 if horn else 1.45)
    return y * envelope(t, 0.16 if horn else 0.39, 0.27) / 2


def strike(base, weight):
    t = clock(1.4)
    phase = tau * base * (t + 0.018 * (1 - np.exp(-55 * t)))
    body = sum(
        np.sin(phase * q) * np.exp(-t * 4 * q) / q for q in [1, 1.51, 2.13, 3.04]
    )
    skin = hiss(t, 810, 680) * np.exp(-36 * t)
    return envelope(t, 0.0015, 0.07) * (body + weight * skin)


def render(stem, filename, level, wet=0.23):
    # Independent short reflections and circular convolution keep stems phase aligned.
    size = len(stem)
    for ch in range(2):
        t = clock(min(3, size / R))
        room = hiss(t, 700, 2600) * np.exp(-2.75 * t) * (t > 0.024)
        room /= np.linalg.norm(room)
        room[int(R * (0.081 + ch * 0.043))] += 0.55
        stem[:, ch] += wet * np.fft.irfft(
            np.fft.rfft(stem[:, ch]) * np.fft.rfft(room, size), n=size
        )
    stem *= min(0.70 / np.max(abs(stem)), level / np.sqrt(np.mean(stem * stem)))
    sf.write(OUT / (filename + ".ogg"), stem, R)
    print(filename, np.round(np.sqrt(np.mean(stem**2)), 3), round(np.max(abs(stem)), 3))
    stem.fill(0)


# D Aeolian. Each four-bar question is answered with a different cadence.
chords = {
    "d": (38, 45, 53, 57, 62),
    "b": (34, 41, 50, 53, 60),
    "f": (41, 48, 53, 57, 60),
    "c": (36, 43, 52, 55, 62),
    "g": (31, 38, 50, 58, 62),
    "a": (33, 40, 52, 55, 60),
}
bars = "dbfcgbda" + "dfcbgfcd" + "bgfdgbcd"
airs = {
    0: [(1, 69, 1.7), (2.5, 72, 0.6), (3, 74, 2.6)],
    2: [(0, 72, 1.2), (1, 69, 1.7), (2.5, 65, 0.7), (3, 67, 2.1)],
    5: [(0, 65, 1.1), (1, 62, 2.3), (3, 60, 0.9)],
    6: [(0, 57, 2), (2, 62, 1.3), (3, 65, 0.9)],
    10: [(1, 67, 1.3), (2, 72, 1), (3, 76, 1)],
    11: [(0, 77, 1.8), (1.5, 74, 1.1), (2.5, 72, 1.3)],
    12: [(0, 70, 2.2), (2, 67, 1.6), (3.5, 69, 1)],
    13: [(0.5, 65, 1.7), (2, 60, 1.5), (3.5, 64, 1.1)],
    14: [(0.5, 67, 2.2), (2.5, 64, 1.5)],
    15: [(0, 62, 3.5)],
    19: [(0, 74, 1.6), (1.5, 76, 0.65), (2, 77, 2.5)],
    20: [(0.5, 79, 1.7), (2, 74, 2.3)],
    21: [(0.5, 70, 1.1), (1.5, 72, 0.7), (2, 74, 1.8)],
    22: [(0, 72, 1.7), (1.5, 67, 1.1), (2.5, 64, 1.6)],
    23: [(0, 62, 2.9)],
}


def play(offset, pitch, beats, kind, level, side):
    place(
        voice(pitch, beats * BEAT, kind),
        (bar * 4 + offset) * BEAT + rng.normal(0, 0.009),
        level,
        side,
    )


for bar, chord in enumerate(bars):
    notes = chords[chord]
    for i, side in [(0, 0.12), (2, -0.36), (3, 0.45)]:
        play(0, notes[i], 5.2, "bow", 0.44 if i == 0 else 0.19, side)
    pattern = [(0, 1, 2, 4, 3, 2), (1, 2, 4, 3, 4, 2), (0, 2, 3, 4, 2, 1)][bar % 3]
    for i, time in zip(pattern, [0, 0.51, 1, 1.56, 2.5, 3.05]):
        play(time, notes[i] + 12, 3.8, "lute", rng.uniform(0.39, 0.65), -0.37)
    for time, pitch, length in airs.get(bar, []):
        play(time, pitch, length, "reed", 0.29, 0.21)
render(mix, "reeds", 0.067, 0.33)

for bar, chord in enumerate(bars):
    notes = chords[chord]
    for step, amp in [(0, 0.93), (1.5, 0.44), (2, 0.71), (3.5, 0.35)]:
        place(
            strike(73 if step % 1 == 0 else 112, 0.48),
            (bar * 4 + step) * BEAT,
            amp,
            -0.08,
        )
    for i, idx in enumerate([0, 0, 1, 2, 0, 1, 3, 1]):
        play(i * 0.5, notes[idx] + 12, 1.5, "pizz", 0.94 if i % 3 == 0 else 0.53, 0.22)
    if bar % 4 == 3:
        for i in range(5):
            place(
                strike(125, 0.73),
                (bar * 4 + 2.75 + i * 0.25) * BEAT,
                0.16 + i * 0.08,
                0.4,
            )
render(mix, "pursuit", 0.066)

for bar, chord in enumerate(bars):
    notes = chords[chord]
    for k in [0, 1, 2]:
        play(
            0,
            notes[k] + 12,
            3.9 if bar % 2 else 2.4,
            "horn",
            0.42,
            [-0.2, 0.3, 0.51][k],
        )
    if bar % 2 == 0:
        play(2.25, notes[3] + 12, 1.6, "horn", 0.51, -0.27)
    for beat in [0, 0.75, 1.5, 2.5, 3]:
        place(strike(49, 0.25), (bar * 4 + beat) * BEAT, 0.70, -0.12)
    if bar % 4 == 0:
        t = clock(3)
        place(
            hiss(t, 5900, 1740) * envelope(t, 0.02, 0.3) * np.exp(-1.7 * t),
            bar * 4 * BEAT,
            0.33,
            0.33,
        )
render(mix, "crown", 0.064, 0.31)


# Foley uses short mono samples. Material resonance frequencies are intentionally
# inharmonic for iron, tonal for relics, and noisy for boots and cloth.
def foley(name, duration, layers):
    wave = clock(duration) * 0
    for start, y, level in layers:
        i = round(R * start)
        n = min(len(y), len(wave) - i)
        wave[i : i + n] += y[:n] * level
    wave *= envelope(clock(duration), 0.001, 0.021)
    wave *= min(0.63 / np.max(abs(wave)), 0.108 / np.sqrt(np.mean(wave**2)))
    sf.write(OUT / "sfx" / (name + ".wav"), wave, R, subtype="PCM_16")


def dust(hz, length, rise=0.002):
    t = clock(length)
    return hiss(t, hz, hz * 0.51) * envelope(t, rise, 0.02) * np.exp(-5 * t / length)


def ring(f, length=0.44):
    t = clock(length)
    return sum(
        np.sin(tau * t * f * k) * np.exp(-5 * t / length * np.sqrt(k)) / k
        for k in [1, 1.51, 2.67, 4.07]
    ) * envelope(t, 0.002, 0.023)


def gliss(f, end, length):
    t = clock(length)
    return (
        np.sin(tau * (f * t + (end - f) * t * t / (2 * length)))
        * np.sin(np.pi * t / length) ** 2
    )


for name, hz in [("boot", 670), ("stone", 1550), ("sand", 2600)]:
    foley(
        name,
        0.26,
        [
            (0, dust(136, 0.29), 1),
            (0.024, dust(hz, 0.26, 0.009), 0.65),
            (0.076, dust(1650, 0.14), 0.23),
        ],
    )
foley(
    "page",
    0.32,
    [
        (0, dust(1200, 0.29, 0.075), 1),
        (0.09, dust(3000, 0.23, 0.02), 0.22),
        (0.17, dust(344, 0.21), 0.12),
    ],
)
foley(
    "equip",
    0.55,
    [
        (0, dust(780, 0.22), 0.58),
        (0.07, ring(1230), 0.68),
        (0.11, ring(1700), 0.3),
        (0.13, dust(270, 0.17), 0.47),
    ],
)
foley(
    "craft",
    0.9,
    [
        (0, dust(370, 0.17), 0.54),
        (0, ring(840, 0.35), 0.69),
        (0.25, dust(260, 0.22), 0.73),
        (0.25, ring(1120, 0.7), 0.8),
        (0.28, ring(1860, 0.68), 0.48),
    ],
)
foley(
    "gather",
    0.52,
    [
        (0, dust(3100, 0.45, 0.038), 0.89),
        (0.09, dust(520, 0.2), 0.45),
        (0.13, dust(1200, 0.3, 0.03), 0.41),
        (0.21, voice(72, 0.32, "lute"), 0.38),
    ],
)
foley(
    "strike",
    0.48,
    [
        (0, dust(940, 0.27, 0.047), 0.76),
        (0.067, dust(220, 0.2), 0.63),
        (0.067, ring(568, 0.4), 0.21),
    ],
)
foley("hit", 0.31, [(0, strike(85, 0.69), 0.77), (0.024, dust(436, 0.22), 1)])
foley(
    "guard",
    0.64,
    [
        (0, ring(382, 0.53), 0.51),
        (0.01, strike(119, 0.68), 1),
        (0.027, ring(1048, 0.72), 0.39),
    ],
)
foley(
    "spark",
    0.61,
    [
        (0, dust(2500, 0.48, 0.06), 0.8),
        (0, gliss(290, 760, 0.27), 0.23),
        (0.12, ring(692, 0.53), 0.2),
        (0.14, dust(330, 0.24), 0.31),
    ],
)
for name, pitches, gap in [
    ("mend", [67, 74, 79], 0.106),
    ("notice", [50, 57], 0.072),
    ("level", [62, 69, 72, 76, 81], 0.118),
]:
    foley(
        name,
        1.1 + gap * len(pitches),
        [(i * gap, voice(p, 1.27, "lute"), 1) for i, p in enumerate(pitches)],
    )
foley(
    "warbler",
    1.56,
    [(0, gliss(1950, 2920, 0.24), 0.5), (0.25, gliss(2570, 1920, 0.17), 0.5)]
    + [
        (0.59 + 0.086 * i, gliss(2840, 2200 + i * 68, 0.078), 0.5 - 0.047 * i)
        for i in range(8)
    ],
)
foley(
    "owl",
    2.24,
    [
        (0, gliss(413, 341, 0.6), 0.67),
        (0.91, gliss(401, 363, 0.27), 0.52),
        (1.23, gliss(390, 337, 0.79), 0.46),
    ],
)
foley("chime", 2.6, [(0, ring(587, 2.37), 0.8), (0.49, ring(880, 2), 0.44)])
foley(
    "forge",
    1.4,
    [
        (0, dust(270, 0.25), 0.67),
        (0, ring(743, 0.53), 1),
        (0.53, ring(745, 0.91), 0.68),
        (0.58, dust(490, 0.33), 0.56),
    ],
)

# Soft showers, wind in branches and high night insects. Loops are periodic
# noise with slow whole-cycle modulations to keep the weather in motion.
for name, f, w in [("drizzle", 2850, 2400), ("wind", 317, 164), ("night", 3820, 70)]:
    t = clock(14)
    air = np.zeros((len(t), 2))
    for ch in range(2):
        cycles = tau * t / 14
        air[:, ch] = hiss(t, f, w) * (
            0.69 + 0.18 * np.sin(3 * cycles + ch) + 0.12 * np.cos(5 * cycles - ch)
        )
        if name == "night":
            air[:, ch] *= (0.62 + 0.38 * np.sin((66 + ch) * cycles)) ** 3
            air[:, ch] += 0.035 * hiss(t, 322, 156)
        if name == "drizzle":
            for _ in range(380):
                j = rng.integers(0, len(t) - 1200)
                air[j : j + 1200, ch] += 2.4 * dust(rng.uniform(1500, 4200), 0.05)
    render(air, name, 0.053, 0)


# A compact mono accent identifies each of the landscapes sharing a base bed.
foley(
    "hawk",
    1.65,
    [
        (0, gliss(1960, 950, 1.12), 0.9),
        (0.04, gliss(2010, 950, 1.1), 0.4),
        (0.78, gliss(1350, 855, 0.56), 0.22),
    ],
)
foley(
    "ice",
    1.94,
    [
        (0, ring(2220, 0.7), 0.47),
        (0.24, ring(1760, 1.2), 0.8),
        (0.52, ring(2639, 1.4), 0.42),
    ],
)
foley(
    "spring",
    1.68,
    [
        (0, gliss(550, 1230, 0.1), 1),
        (0.46, gliss(410, 1160, 0.15), 0.75),
        (0.58, gliss(790, 1430, 0.09), 0.72),
        (0.62, dust(2140, 0.68, 0.06), 0.24),
    ],
)
foley(
    "bubbles",
    1.8,
    [
        (
            i * 0.128 + rng.uniform(0, 0.1),
            gliss(rng.uniform(250, 520), rng.uniform(680, 1110), 0.12),
            rng.uniform(0.23, 0.5),
        )
        for i in range(12)
    ],
)
foley(
    "frog",
    1.7,
    [
        (0.48 * j + i * 0.037, gliss(430 - 15 * i, 300, 0.038), np.sin((i + 1) * 0.32))
        for i in range(8)
        for j in range(3)
    ],
)
foley(
    "embers",
    1.84,
    [(0, dust(242, 1.85, 0.34), 0.21)]
    + [
        (
            rng.uniform(0.1, 1.57),
            dust(rng.uniform(414, 3800), 0.065),
            rng.uniform(0.1, 0.52),
        )
        for _ in range(14)
    ],
)


# Two companion movements share Reeds' bar lengths and harmony, so the battle
# parts can carry across a portal, sunset, or exploration reprise without a cut.
def glass(key, duration):
    t = clock(duration)
    f = 440 * 2 ** ((key - 69) / 12)
    # Hammered bowls, with beating rims, a short mallet and inharmonic modes.
    y = np.zeros_like(t)
    for ratio, gain, decay in [
        (1, 1, 1),
        (1.0027, 0.37, 1.6),
        (2.004, 0.19, 1.78),
        (3.77, 0.10, 3.4),
        (5.19, 0.063, 4.9),
    ]:
        y += gain * np.sin(tau * f * ratio * t) * np.exp(-decay * t)
    return y * envelope(t, 0.006, 0.32)


# Saltglass: widely spaced bell answering a three-note bass and breathing choir.
# Choir formants are broad enough to sing the melody without following its pitch.
def vowel(key, duration, bright):
    t = clock(duration)
    formants = (
        [(465, 81, 0.62), (1020, 134, 0.3), (2540, 205, 0.17)]
        if bright
        else [(322, 72, 0.68), (750, 113, 0.21), (2120, 186, 0.11)]
    )
    y = np.zeros_like(t)
    for drift in [-0.004, 0.0031]:
        f = 440 * 2 ** ((key - 69) / 12) * (1 + drift)
        a = tau * t * f + 0.09 * np.sin(tau * t * rng.uniform(4.1, 5.4))
        for k in range(1, min(23, int(3500 / f))):
            gain = 0.65 / k**1.8 + sum(
                v * np.exp(-0.5 * ((f * k - c) / w) ** 2) for c, w, v in formants
            )
            y += np.sin(a * k + rng.uniform(-np.pi, np.pi)) * gain
    return 0.5 * y * envelope(t, 0.46, 0.59)


def line(sequence, instrument, gain, side):
    for beat, pitch, count in sequence:
        place(instrument(pitch, BEAT * count), beat * BEAT, gain, side)


saltglass = [
    (2, 74, 6),
    (5, 69, 5),
    (6.5, 65, 7),
    (10, 72, 5),
    (11, 69, 5),
    (13.5, 67, 7),
    (19, 62, 5),
    (19.75, 67, 5),
    (21, 70, 6),
    (23.5, 65, 8),
    (27, 69, 5),
    (29, 64, 7),
    (34, 62, 8),
    (36.5, 65, 7),
    (40, 64, 5),
    (42, 67, 6),
    (43.5, 70, 7),
    (46, 74, 8),
    (52, 72, 8),
    (54.5, 69, 6),
    (56, 64, 6),
    (58.5, 67, 6),
    (60, 62, 8),
    (66, 77, 6),
    (67, 74, 7),
    (70.5, 70, 7),
    (73, 72, 8),
    (78, 69, 6),
    (80.5, 67, 6),
    (82, 62, 8),
    (85, 65, 5),
    (87, 70, 7),
    (89, 67, 6),
    (90.5, 64, 7),
    (92, 62, 8),
]
line(saltglass, glass, 0.34, 0.26)
for bar, chord in enumerate(bars):
    notes = chords[chord]
    play(0, notes[0], 5.7, "bow", 0.25, -0.06)
    place(vowel(notes[2], 3.52, bar % 3 == 2), bar * 4 * BEAT, 0.28, -0.34)
    if bar % 4 != 3:
        place(vowel(notes[4], 3, True), (bar * 4 + 0.32) * BEAT, 0.18, 0.38)
    for beat, i in [(0, 1), (1.5, 3), (3, 2)]:
        play(beat, notes[i], 3.65, "lute", 0.42, -0.24)
render(mix, "saltglass", 0.063, 0.41)

# Basalt: the quarry's work song. Four phrases for viola, stopped brass and
# alternating wood-block accents on the grouped beats 3+3+2.
for bar, chord in enumerate(bars):
    notes = chords[chord]
    play(0, notes[0], 4.9, "bow", 0.39, 0.08)
    play(0, notes[1], 4.2, "bow", 0.19, -0.3)
    if bar % 4 == 3:
        play(1.0, notes[2], 2.7, "horn", 0.46, -0.14)
        continue
    for offset, idx in [(0, 1), (1.5, 3), (3, 2)]:
        play(offset, notes[idx], 1.6, "pizz", 0.59, 0.27)
        place(strike(91 + idx * 23, 0.21), (bar * 4 + offset) * BEAT, 0.12, -0.33)
    motif = [[2, 4, 3], [3, 2, 1], [4, 3, 4]][bar % 4]
    for offset, idx, duration in zip([0, 1, 2.5], motif, [1.64, 2, 2.25]):
        play(
            offset,
            notes[idx] + (12 if 8 <= bar < 16 else 0),
            duration,
            "bow",
            0.33,
            -0.11,
        )
    if bar >= 16:
        play(2, notes[4], 2.5, "horn", 0.23, 0.48)
render(mix, "basalt", 0.064, 0.30)

# Short, mostly dry mono cues. Positional falloff and the master limiter belong
# to the game mixer, preserving independent user controls for these channels.
foley("tap", 0.105, [(0, dust(1450, 0.063), 0.18), (0.009, ring(506, 0.09), 0.69)])
foley(
    "coins",
    0.45,
    [(i * 0.064, ring(f, 0.31), 0.53) for i, f in enumerate((1691, 2048, 1524))]
    + [(0, dust(610, 0.36), 0.45)],
)
foley(
    "timber",
    0.22,
    [
        (0, dust(727, 0.16), 0.58),
        (0.011, ring(167, 0.18), 0.54),
        (0.06, dust(281, 0.14), 0.27),
    ],
)
foley(
    "snow",
    0.31,
    [(0, dust(482, 0.18), 0.72)]
    + [
        (rng.uniform(0.02, 0.19), dust(rng.uniform(1760, 4450), 0.092), 0.26)
        for _ in range(12)
    ],
)
foley(
    "splash",
    0.59,
    [(0, dust(1070, 0.5, 0.032), 0.41)]
    + [
        (rng.uniform(0.045, 0.35), gliss(f, f * 1.69, 0.058), 0.28)
        for f in rng.uniform(347, 1432, 15)
    ],
)
foley(
    "quarry",
    0.48,
    [
        (0, dust(528, 0.24), 0.57),
        (0.023, ring(1722, 0.39), 0.56),
        (0.104, dust(2774, 0.34), 0.32),
    ],
)
foley(
    "stir",
    0.64,
    [(0.05 * i, gliss(317 + i * 23, 635 + i * 27, 0.087), 0.23) for i in range(9)]
    + [(0, dust(204, 0.54, 0.064), 0.37), (0.37, ring(1113, 0.19), 0.34)],
)
foley(
    "bow",
    0.33,
    [
        (0, gliss(442, 159, 0.101), 0.7),
        (0.023, dust(2167, 0.29, 0.02), 0.22),
        (0.165, dust(255, 0.159), 0.66),
    ],
)
foley(
    "rime",
    0.48,
    [
        (0.043 * i, ring(f, 0.24), 0.45)
        for i, f in enumerate((1174, 1760, 1320, 2349, 1568))
    ]
    + [(0.04, dust(2920, 0.44, 0.061), 0.18)],
)
foley(
    "tide",
    0.49,
    [
        (0, gliss(359, 83, 0.36), 0.61),
        (0.087, dust(611, 0.34, 0.043), 0.53),
        (0.102, gliss(877, 285, 0.33), 0.34),
    ],
)
foley(
    "briar",
    0.55,
    [
        (0, dust(538, 0.46, 0.052), 0.51),
        (0.087, ring(587, 0.4), 0.56),
        (0.146, ring(880, 0.39), 0.52),
    ],
)
foley(
    "sunder",
    0.39,
    [
        (0, dust(411, 0.28), 0.47),
        (0.021, ring(103, 0.36), 0.8),
        (0.029, ring(718, 0.23), 0.62),
    ],
)
foley(
    "bark",
    0.49,
    [(0, dust(273, 0.38, 0.051), 0.44)]
    + [(0, gliss(152 * i, 81 * i, 0.27), 0.4 / i) for i in range(1, 8)],
)
foley("wings", 0.6, [(0.17 * i, dust(332, 0.23, 0.091), 0.6) for i in range(3)])
foley(
    "cart",
    1.37,
    [(0.152 * i, ring(113 + i % 3 * 22, 0.2), 0.4) for i in range(7)]
    + [
        (0.084, dust(367, 1.24, 0.25), 0.27),
        (0.41, gliss(723, 638, 0.37), 0.17),
        (0.63, ring(715, 0.43), 0.21),
    ],
)

# Lamplighter's round. Two fretted instruments trade the pickup across
# the room. The pulse alternates a long and a short half-beat.
for bar, chord in enumerate(bars):
    notes = chords[chord]
    side = 0.43 if (bar // 2) % 2 else -0.43
    play(0, notes[0], 2.3, "pizz", 0.62, 0)
    play(2, notes[1], 1.9, "pizz", 0.44, 0.06)
    if bar % 8 == 7:
        play(0.67, notes[4], 4.1, "horn", 0.32, -side)
        continue
    pattern = [(2, 4, 3, 2, 1), (3, 4, 2, 3, 4), (4, 3, 4, 3, 2), (1, 2, 3, 1, 2)][
        bar % 4
    ]
    for onset, index in zip([0.03, 0.67, 1.0, 2.02, 3.67], pattern):
        play(onset, notes[index] + 12, 1.8, "lute", 0.46 if onset < 2 else 0.34, side)
    for onset in (1.65, 2.66):
        play(onset, notes[2], 1.7, "lute", 0.26, -side)
        play(onset + 0.035, notes[3], 1.6, "lute", 0.21, -side)
    if 8 <= bar < 16:
        play(0.6, notes[4] + 12, 2.8, "reed", 0.14, -side)
render(mix, "lamplighter", 0.062, 0.2)

# Long Land. Across the high passes a low horn plays into the rest of
# the next bar. The answering solo is a little nearer on each return.
for bar, chord in enumerate(bars):
    notes = chords[chord]
    play(0.0, notes[0], 5.25, "bow", 0.28, 0.06)
    if bar % 2 == 0:
        play(0.4, notes[1], 4.8, "horn", 0.39, -0.33)
        play(2.55, notes[3], 3.1, "horn", 0.21, -0.26)
    else:
        for offset, idx in [(1.0, 4), (2.5, 3), (3.0, 2)]:
            play(offset, notes[idx] + 12, 2.8, "lute", 0.23, 0.38)
    if bar % 8 in (2, 3, 4, 5):
        play(0.15, notes[4] + 12, 4.4, "bow", 0.09 + 0.003 * bar, 0.41 - 0.012 * bar)
    if 7 < bar < 22:
        for offset, pitch in [(0, 67), (3.5, 104)]:
            place(strike(pitch, 0.12), (4 * bar + offset) * BEAT, 0.12, -0.09)
render(mix, "longland", 0.061, 0.4)

# Watchfires. Silence between moving voices leaves room for the night
# fauna. A sustained natural fifth below each phrase anchors the bowls.
for bar, chord in enumerate(bars):
    notes = chords[chord]
    place(vowel(notes[0] + 12, 5.6 * BEAT, False), 4 * bar * BEAT, 0.4, -0.22)
    if bar % 4 in (0, 2):
        place(vowel(notes[1] + 12, 5 * BEAT, True), (4 * bar + 1) * BEAT, 0.21, 0.25)
    if 8 <= bar < 16:
        play(1, notes[3], 3.9, "bow", 0.095, 0.14)
line(
    [
        (0, 62, 7),
        (3.5, 69, 4),
        (6, 65, 4),
        (11, 60, 7),
        (13, 64, 5),
        (21, 58, 6),
        (23, 62, 5),
        (27, 69, 6),
        (30, 64, 5),
        (36, 72, 5),
        (38.5, 69, 6),
        (41, 67, 6),
        (47, 65, 4),
        (48, 62, 6),
        (53.5, 60, 4),
        (58.5, 55, 6),
        (62, 57, 6),
        (66, 62, 7),
        (72, 65, 5),
        (73.5, 69, 4),
        (77, 74, 6),
        (83, 70, 5),
        (86, 65, 5),
        (89.5, 64, 7),
        (92, 62, 8),
    ],
    glass,
    0.115,
    0.36,
)
render(mix, "watchfires", 0.053, 0.5)

# Three signatures share the score's D minor, 96 BPM and instrument palette.
# Intercede opens the fifth from a struck bowl into a soft answering choir.
rng = np.random.default_rng(7349)
step = BEAT / 4
foley(
    "oath",
    1.03,
    [
        (0, glass(62, 0.89), 0.63),
        (0.012, dust(1450, 0.19, 0.026), 0.095),
        (0.025, vowel(57, 0.97, False), 1.45),
        (step, glass(69, 0.75), 0.47),
        (step * 2, glass(74, 0.65), 0.27),
    ],
)
# Quickstep is a picked D-F-A-D run with the final octave on the offbeat.
foley(
    "song",
    0.8,
    [
        (0, voice(62, 0.52, "lute"), 0.66),
        (step, voice(65, 0.44, "pizz"), 0.61),
        (step * 1.5, voice(69, 0.42, "lute"), 0.54),
        (step * 2, voice(74, 0.47, "lute"), 0.74),
        (step * 2, voice(62, 0.45, "reed"), 0.22),
    ],
)
# Lockdown's two chain catches close on a low D drum and a ringing iron fifth.
foley(
    "anchor",
    0.77,
    [
        (0, ring(880, 0.22), 0.27),
        (0.004, dust(2300, 0.14), 0.18),
        (step / 2, ring(587.33, 0.26), 0.35),
        (step, strike(73.42, 0.32), 0.77),
        (step, ring(220, 0.55), 0.42),
        (step + 0.013, dust(410, 0.36), 0.24),
    ],
)

rng = np.random.default_rng(4247)
foley(
    "tuning_fork",
    2.12,
    [
        (0, dust(1810, 0.076), 0.12),
        (0, glass(74, 2.1), 0.44),
        (0.034, glass(62, 1.84), 0.14),
        (0.29, glass(74, 1.64), 0.07),
    ],
)
choir = [(0, glass(74, 2.56), 0.18)]
for start, note, beats, bright, volume in [
    (0.02, 50, 5, False, 0.93),
    (0.12, 57, 6, False, 0.71),
    (0.46, 62, 3, True, 0.68),
    (1.51, 65, 3, True, 0.63),
    (2.48, 69, 4, True, 0.44),
    (2.88, 53, 4, False, 0.73),
    (3.31, 62, 4, False, 0.79),
]:
    phrase = vowel(note, beats * BEAT, bright)
    choir.append((start, phrase, volume))
    choir.append((start + 0.196, phrase, volume * 0.18))
    choir.append((start + 0.413, phrase, volume * 0.08))
foley("pass_choir", 6.34, choir)

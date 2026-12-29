# /// script
# dependencies = ["numpy>=2", "soundfile>=0.13"]
# ///
"""Original stereo environmental loops. Rebuild with uv run art/soundscapes.py."""

from pathlib import Path

import numpy as np
import soundfile as sf

OUT = Path(__file__).resolve().parents[1] / "godot" / "audio"
OUT.mkdir(exist_ok=True)
R = 24000
L = R * 24
rng = np.random.default_rng(88319)
tau = np.pi * 2
t = np.arange(L) / R


def air(freq, width):
    bins = np.fft.rfftfreq(L, 1 / R)
    spectrum = np.exp(-0.5 * ((bins - freq) / width) ** 2) * (
        1 - np.exp(-((bins / 52) ** 2))
    )
    wave = np.fft.irfft(spectrum * np.exp(1j * rng.uniform(0, tau, len(bins))))
    return wave / np.std(wave)


def note(start, pitch, sweep, life, level, pan, metal=False):
    u = np.arange(int(R * life)) / R
    phase = tau * (pitch * u + sweep * u * u / 2)
    envelope = (1 - np.exp(-u * 110)) * np.exp(-6 * u / life)
    wave = (
        np.sin(phase)
        + 0.33 * np.sin(phase * (2.72 if metal else 2.01))
        + 0.14 * np.sin(phase * 4.07)
    )
    span = (int(R * start) + np.arange(len(u))) % L
    mix[span] += np.outer(wave * envelope * level, [np.sqrt(1 - pan), np.sqrt(pan)])


for zone, freq, width in [
    ("river", 660, 1800),
    ("grove", 330, 310),
    ("cavern", 161, 61),
    ("reef", 211, 126),
    ("caldera", 124, 92),
]:
    mix = np.zeros((L, 2))
    for side in range(2):
        wind = air(freq, width) * 0.028 + air(107, 44) * 0.023
        mix[:, side] += wind * (
            0.74 + 0.24 * np.sin(tau * t / 8 + 0.5 * side) + 0.14 * np.cos(tau * t / 3)
        )
    if zone == "grove":
        for _ in range(6):
            start = rng.uniform(0, 24)
            pitch = rng.uniform(1600, 2650)
            pan = rng.random()
            for j in range(rng.integers(2, 5)):
                note(
                    start + 0.166 * j,
                    pitch * (1 - 0.063 * j),
                    rng.uniform(1250, 4400),
                    0.25,
                    0.062,
                    pan,
                )
    elif zone == "caldera":
        for _ in range(208):
            note(
                rng.uniform(0, 24),
                rng.uniform(240, 900),
                -600,
                0.058,
                0.08,
                rng.random(),
                True,
            )
    elif zone == "cavern":
        for j, pitch in enumerate([293.66, 440, 587.33, 329.63, 220]):
            for i in range(4):
                note(
                    5 * j + i * 0.29,
                    pitch,
                    0,
                    5,
                    0.082 / (1 + i) ** 1.7,
                    (j + i) % 2 * 0.65 + 0.17,
                    True,
                )
    else:
        for _ in range(128 if zone == "river" else 39):
            pitch = rng.uniform(480, 1100) * (2.3 if zone == "river" else 0.76)
            note(rng.uniform(0, 24), pitch, pitch * 2, 0.21, 0.049, rng.random())
    if zone == "river":
        loop = mix[: R * 12].copy()
        fade = np.linspace(0, np.pi / 2, R)[:, None]
        loop[-R:] = loop[-R:] * np.cos(fade) + mix[-R:] * np.sin(fade)
        mix = loop
    sf.write(
        OUT / (zone + ".ogg"),
        np.clip(mix, -0.95, 0.95),
        R,
        format="OGG",
        subtype="VORBIS",
    )

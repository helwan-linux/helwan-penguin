#!/usr/bin/env python3
"""Generates the new sound effects and music loops of Helwan Penguin.

Everything is synthesised (square/triangle/noise), so the game stays free of
third-party audio.  Run from the repository root:

    python3 tools/genaudio.py

Sound effects are 16-bit mono 44.1 kHz; music is 8-bit mono 16 kHz loops.
"""
import wave
import numpy as np

OUT = "internal/audio/"
SR = 44100
rng = np.random.default_rng(7)


def write16(name, data, sr=SR):
    data = np.clip(data, -1, 1)
    with wave.open(OUT + name + ".wav", "wb") as w:
        w.setnchannels(1); w.setsampwidth(2); w.setframerate(sr)
        w.writeframes((data * 32000).astype("<i2").tobytes())


def write8(name, data, sr):
    data = np.clip(data, -1, 1)
    with wave.open(OUT + name + ".wav", "wb") as w:
        w.setnchannels(1); w.setsampwidth(1); w.setframerate(sr)
        w.writeframes(((data * 0.9 * 127) + 128).astype("u1").tobytes())


def t(seconds, sr=SR):
    return np.arange(int(seconds * sr)) / sr


def square(f, x, duty=0.5):
    return np.where((f * x) % 1.0 < duty, 1.0, -1.0)


def tri(f, x):
    return 2 * np.abs(2 * ((f * x) % 1.0) - 1) - 1


def env(n, attack=0.01, release=0.2, sr=SR):
    e = np.ones(n)
    a = max(1, int(attack * sr)); r = max(1, int(release * n))
    e[:a] = np.linspace(0, 1, a)
    e[-r:] *= np.linspace(1, 0, r)
    return e


def sweep(f0, f1, dur, wave_fn=square, sr=SR):
    x = t(dur, sr)
    f = np.linspace(f0, f1, len(x))
    phase = np.cumsum(f) / sr
    return wave_fn(1.0, phase) if wave_fn is not tri else tri(1.0, phase)


def note_freq(semi):  # semitones above C4
    return 261.63 * 2 ** (semi / 12)


# ----------------------------------------------------------------- effects
def sfx():
    n = int(0.16 * SR)
    noise = rng.uniform(-1, 1, n) * np.linspace(1, 0, n) ** 2
    write16("shoot", 0.45 * sweep(900, 180, 0.16) * env(n, 0.002, 0.8) + 0.25 * noise)

    n = int(0.22 * SR)
    bub = sweep(300, 900, 0.22, tri) * np.linspace(1, 0, n) ** 1.5
    write16("water", 0.5 * bub + 0.12 * rng.uniform(-1, 1, n) * np.linspace(1, 0, n))

    parts = [0.5 * square(note_freq(s), t(0.07)) * env(int(0.07 * SR), 0.004, 0.5)
             for s in (0, 4, 7, 12, 16)]
    write16("powerup", np.concatenate(parts))

    x = t(0.35)
    write16("shield", 0.5 * tri(note_freq(7), x) * env(len(x), 0.01, 0.9)
            + 0.3 * tri(note_freq(19), x) * env(len(x), 0.05, 0.9))

    write16("airjump", 0.45 * sweep(350, 900, 0.14) * env(int(0.14 * SR), 0.003, 0.6))

    n = int(0.55 * SR)
    wail = sweep(700, 160, 0.55, tri) * (1 + 0.3 * np.sin(t(0.55) * 40))
    write16("ghost", 0.5 * wail * env(n, 0.01, 0.9))

    n = int(0.45 * SR)
    boom = sweep(140, 35, 0.45, tri) * np.linspace(1, 0, n) ** 1.2
    write16("slam", 0.9 * boom + 0.4 * rng.uniform(-1, 1, n) * np.linspace(1, 0, n) ** 3)

    n = int(0.09 * SR)
    write16("orb", 0.4 * sweep(500, 800, 0.09, tri) * env(n, 0.002, 0.7))

    parts = [0.45 * square(note_freq(s), t(0.11)) * env(int(0.11 * SR), 0.004, 0.6)
             for s in (7, 14)]
    write16("checkpoint", np.concatenate(parts))

    n = int(0.05 * SR)
    write16("select", 0.35 * square(note_freq(12), t(0.05)) * env(n, 0.002, 0.6))


# ------------------------------------------------------------------- music
SCALES = {
    "major": [0, 2, 4, 5, 7, 9, 11],
    "minor": [0, 2, 3, 5, 7, 8, 10],
    "dorian": [0, 2, 3, 5, 7, 9, 10],
    "phrygian": [0, 1, 3, 5, 7, 8, 10],
    "lydian": [0, 2, 4, 6, 7, 9, 11],
    "harmonic": [0, 2, 3, 5, 7, 8, 11],
}

# name: (bpm, scale, root semitone, lead duty, drums, mood seed)
TRACKS = {
    "menu":    (104, "major",    -3, 0.50, True, 1),
    "world1":  (108, "major",    0,  0.50, True, 2),
    "world2":  (116, "lydian",   2,  0.25, True, 3),
    "world3":  (122, "dorian",   -2, 0.50, True, 4),
    "world4":  (112, "phrygian", 4,  0.25, True, 5),
    "world5":  (126, "lydian",   -5, 0.50, True, 6),
    "world6":  (100, "minor",    -4, 0.25, True, 7),
    "world7":  (120, "major",    3,  0.125, True, 8),
    "world8":  (92,  "harmonic", -7, 0.25, False, 9),
    "world9":  (138, "phrygian", -5, 0.50, True, 10),
    "world10": (84,  "minor",    -9, 0.125, False, 11),
    "world11": (88,  "dorian",   -2, 0.50, False, 12),
    "world12": (144, "harmonic", -1, 0.25, True, 13),
}

MSR = 16000
BARS = 8


def make_track(name, bpm, scale_name, root, duty, drums, seed):
    r = np.random.default_rng(seed * 101)
    scale = SCALES[scale_name]
    beat = 60.0 / bpm
    step = beat / 2  # eighth notes
    steps = BARS * 8
    total = int(round(steps * step * MSR))
    out = np.zeros(total + MSR)

    def deg(d):  # scale degree -> semitone, may exceed an octave
        return root + scale[d % 7] + 12 * (d // 7)

    # Four-bar chord loop, repeated twice with a variation in the lead.
    progression = [0, 5, 3, 4] if scale_name in ("major", "lydian") else [0, 5, 2, 6]
    for i in range(steps):
        bar = i // 8
        chord = progression[bar % 4]
        pos = i * step

        # Bass on every beat (triangle, an octave down).
        if i % 2 == 0:
            f = note_freq(deg(chord) - 12)
            x = t(step * 1.8, MSR)
            n = len(x)
            out[int(pos * MSR):int(pos * MSR) + n] += 0.42 * tri(f, x) * env(n, 0.004, 0.5, MSR)

        # Arpeggio (square, quiet).
        arp = [0, 2, 4, 2][i % 4] + chord
        f = note_freq(deg(arp))
        x = t(step * 0.95, MSR)
        n = len(x)
        out[int(pos * MSR):int(pos * MSR) + n] += 0.13 * square(f, x, duty) * env(n, 0.003, 0.7, MSR)

        # Lead melody on a pseudo-random pattern, rests included.
        if (bar % 4 != 3 or i % 8 < 4) and r.random() < 0.62:
            d = chord + int(r.choice([0, 2, 4, 5, 7, 9]))
            if bar >= 4 and r.random() < 0.4:
                d += 2
            length = float(r.choice([1, 1, 2, 3])) * step
            f = note_freq(deg(d) + 12)
            x = t(length * 0.92, MSR)
            n = len(x)
            vib = 1 + 0.004 * np.sin(x * 36)
            out[int(pos * MSR):int(pos * MSR) + n] += 0.2 * square(f * vib, x, duty) * env(n, 0.006, 0.55, MSR)

        if drums:
            if i % 2 == 0:  # kick on beats
                x = t(0.12, MSR)
                kick = np.sin(2 * np.pi * np.cumsum(np.linspace(130, 45, len(x))) / MSR)
                out[int(pos * MSR):int(pos * MSR) + len(x)] += 0.5 * kick * np.linspace(1, 0, len(x))
            if i % 4 == 2:  # snare on 2 and 4
                n = int(0.1 * MSR)
                out[int(pos * MSR):int(pos * MSR) + n] += 0.22 * r.uniform(-1, 1, n) * np.linspace(1, 0, n)
            if i % 2 == 1:  # hat
                n = int(0.03 * MSR)
                out[int(pos * MSR):int(pos * MSR) + n] += 0.1 * r.uniform(-1, 1, n) * np.linspace(1, 0, n)

    # Make the loop seamless: fold the tail that rang past the end onto the start.
    tail = out[total:]
    out = out[:total]
    out[:len(tail)] += tail[:len(out)]

    peak = np.max(np.abs(out)) or 1
    write8("music_" + name, out / peak * 0.8, MSR)


if __name__ == "__main__":
    sfx()
    for name, args in TRACKS.items():
        make_track(name, *args)
    print("done")

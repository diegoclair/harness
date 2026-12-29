"""What in an effects track sounds like a broken headphone: stretches of plain noise, and the sharp ticks inside or outside them.

Measure the effects alone, without the voice: an S is noise too, and hides the rest.
"""
import argparse

import numpy as np

from media import RATE, clock_time, db, read

WINDOW, STEP = 2048, 1024
# How flat the spectrum is, from 0, a pure note, to 1, plain hiss. Effects refused by ear as static ran from 0.028 up, and the ones that replaced them under 0.001.
NOISY = 0.02
LOUD_ENOUGH, LONG_ENOUGH, JOIN = -50.0, 0.2, 0.12
# One sample leaping this far over what its neighbours do is heard as a tick.
LEAP, LEAST_LEAP = 14.0, 0.02


def spectra(x):
    """Per window: level in dB, flatness between 100 Hz and 16 kHz, share of the energy over 5 kHz."""
    freq = np.fft.rfftfreq(WINDOW, 1 / RATE)
    band, high, shape = (freq > 100) & (freq < 16000), freq > 5000, np.hanning(WINDOW)
    x = np.concatenate([x, np.zeros(WINDOW)])
    rows = []
    for i in range(0, len(x) - WINDOW, STEP):
        part = x[i: i + WINDOW]
        power = np.abs(np.fft.rfft(part * shape)) ** 2 + 1e-14
        rows.append((db(part), np.exp(np.log(power[band]).mean()) / power[band].mean(), power[high].sum() / power.sum()))
    return np.array(rows)


def noisy(x):
    """[(from, to, level, flatness, share over 5 kHz)] of each stretch of audible noise."""
    rows = spectra(x)
    if not len(rows):
        return []
    at, found = np.flatnonzero((rows[:, 0] > LOUD_ENOUGH) & (rows[:, 1] > NOISY)), []
    for k in at:
        if found and (k - found[-1][1]) * STEP / RATE <= JOIN: found[-1][1] = k
        else: found.append([k, k])
    out = []
    for a, b in found:
        part = rows[a: b + 1]
        # The silence around a sound shares its first and last window with it.
        a_s, b_s = (a + 0.5) * STEP / RATE, (b + 1.5) * STEP / RATE
        if b_s - a_s >= LONG_ENOUGH:
            weight = 10 ** (part[:, 0] / 10)
            out.append((a_s, b_s, float(10 * np.log10(weight.mean())), *(float((part[:, k] * weight).sum() / weight.sum()) for k in (1, 2))))
    return out


def ticks(x):
    bend = np.abs(np.diff(x, 2))
    n = 256
    usual = np.sqrt(np.convolve(bend ** 2, np.ones(n) / n, "same"))
    # The tick lifts its own neighbourhood, so it is weighed against the quieter side of it.
    around = np.minimum(np.roll(usual, n), np.roll(usual, -n))
    hits = np.flatnonzero((bend > LEAST_LEAP) & (bend > LEAP * (around + 1e-4)))
    return [float(h / RATE) for i, h in enumerate(hits) if i == 0 or h - hits[i - 1] > RATE * 0.01]


def main():
    p = argparse.ArgumentParser(prog="film noise", description=__doc__)
    p.add_argument("effects", help="the effects alone, as a wav or any media")
    a = p.parse_args()
    x = read(a.effects)
    rows, sharp = noisy(x), ticks(x)
    print(f"{len(rows)} stretches of noise, {sum(e - s for s, e, *_ in rows):.1f} s in all")
    for s, e, level, flat, high in rows:
        inside = sum(s <= t <= e for t in sharp)
        print(f"  {clock_time(s)} to {clock_time(e)}  {level:.0f} dB, {flat:.2f} flat, {high * 100:.0f}% over 5 kHz, {inside / (e - s):.0f} sharp ticks a second")
    alone = [t for t in sharp if not any(s <= t <= e for s, e, *_ in rows)]
    if alone:
        print(f"{len(alone)} sharp ticks on their own, which is how a wave cut without a fade sounds: " + ", ".join(clock_time(t) for t in alone[:12]) + (" and more" if len(alone) > 12 else ""))
    if rows:
        print("listen to each on earphones: rain or paper is noise on purpose, electricity or a hiss under a voice is not")


if __name__ == "__main__":
    main()

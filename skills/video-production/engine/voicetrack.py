"""The narration on the film's clock, for a sound script to import or for a mix to take as a file.

Library: from voicetrack import load_clock, even_lines, on_film, room_tone
The reading is never cut: the film waits inside its silences, and gain moves only where the voice is quiet.
"""
import argparse, re, sys

import numpy as np

import clock as clocks
from media import RATE, clock_time, read, speech_db, write16

# A line lifted more than this brings its own breath and room up with it.
MOST_DOWN, MOST_UP = -9.0, 6.0
EDGE = 0.05
RAMP = 0.015


def load_clock(path):
    return clocks.load_js(path)[0]


def on_reading(clock, t):
    """A film time back on the narration's own clock."""
    rested = 0.0
    for at, wait in sorted(clock["waits"]):
        if t > at + rested: rested += min(wait, t - at - rested)
    return t - rested


def lines_of(clock):
    return {k: (on_reading(clock, v["from"]), on_reading(clock, v["to"])) for k, v in clock["lines"].items()}


def line_levels(x, clock):
    return {k: speech_db(x[int(a * RATE): int(b * RATE)]) for k, (a, b) in lines_of(clock).items()}


def even_lines(x, clock, extra=None):
    """Each line brought to the middle one: one reading drifts in loudness over minutes. `extra` is a taste, in dB, per line."""
    levels = line_levels(x, clock)
    middle = float(np.median(list(levels.values())))
    gains = {k: float(np.clip(middle - v, MOST_DOWN, MOST_UP)) + (extra or {}).get(k, 0.0) for k, v in levels.items()}
    spans = lines_of(clock)
    at = [e for a, b in spans.values() for e in (a - EDGE, b + EDGE)]
    at = np.maximum.accumulate(at)
    curve = np.interp(np.arange(len(x)) / RATE, at, np.repeat(list(gains.values()), 2))
    return x * 10 ** (curve / 20), gains


def lift(x, a, b, gain, rate=RATE):
    """One stretch louder or quieter; nothing outside a to b changes."""
    i, j = max(0, int(a * rate)), min(len(x), int(b * rate))
    n = min(int(RAMP * rate), (j - i) // 2)
    curve = np.full(j - i, float(gain))
    curve[:n] *= np.linspace(0, 1, n); curve[j - i - n:] *= np.linspace(1, 0, n)
    out = x.copy()
    out[i:j] = out[i:j] * 10 ** (curve / 20).reshape(-1, *[1] * (x.ndim - 1))
    return out


def on_film(x, clock):
    """The whole reading, resting where the film waits."""
    out = np.zeros(max(int(clock["duration"] * RATE), len(x) + int(sum(w for _, w in clock["waits"]) * RATE)))
    cuts, rested, soft = [0.0] + [at for at, _ in sorted(clock["waits"])] + [len(x) / RATE], 0.0, int(0.008 * RATE)
    for n, (a, b) in enumerate(zip(cuts, cuts[1:])):
        part = x[int(a * RATE): int(b * RATE)].copy()
        if n: part[:soft] *= np.linspace(0, 1, soft)
        if n + 2 < len(cuts): part[-soft:] *= np.linspace(1, 0, soft)
        i = int(round((a + rested) * RATE))
        out[i: i + len(part)] = part[: len(out) - i]
        if n < len(clock["waits"]): rested += sorted(clock["waits"])[n][1]
    return out[: int(clock["duration"] * RATE)] if clock["duration"] else out


def room_tone(samples, level, channels=1, seed=7):
    """The air of a room: low and even, so a pause never falls into nothing and nobody hears a hiss."""
    from scipy.signal import butter, sosfilt
    rng = np.random.default_rng(seed)
    air = np.stack([sosfilt(butter(2, 420 / (RATE / 2), "low", output="sos"), rng.standard_normal(samples)) for _ in range(channels)], 1)
    air *= 10 ** (level / 20) / np.sqrt(np.mean(air ** 2))
    return air if channels > 1 else air[:, 0]


def main():
    p = argparse.ArgumentParser(prog="film voice", description="The narration laid on the film's clock as one track, its lines at one level.")
    p.add_argument("narration"); p.add_argument("--clock", required=True); p.add_argument("--out", required=True)
    p.add_argument("--as-read", action="store_true", help="keep the reading's own levels, only measure them")
    p.add_argument("--gain", action="append", default=[], metavar="LINE[:WORD]=DB", help="a line, or one word of it, louder or quieter than that")
    a = p.parse_args()
    clock, x, lines, words = load_clock(a.clock), read(a.narration), {}, []
    for g in a.gain:
        m = re.fullmatch(r"([^:=]+)(?::([^=#]+)(?:#(\d+))?)?=([-+]?[\d.]+)", g)
        if not m: sys.exit(f"a gain is line=dB or line:word=dB, got {g}")
        if m[1] not in clock["lines"]: sys.exit(f"the clock has no line {m[1]}")
        if m[2]: words.append((clocks.find_word(clock["lines"], m[1], m[2], int(m[3] or 1)), float(m[4])))
        else: lines[m[1]] = float(m[4])
    before = line_levels(x, clock)
    if a.as_read:
        gains = {k: 0.0 for k in before}
        for k, g in lines.items(): x = lift(x, *lines_of(clock)[k], g)
    else: x, gains = even_lines(x, clock, lines)
    for (word, start, end), g in words: x = lift(x, on_reading(clock, start), on_reading(clock, end), g)
    after = line_levels(x, clock)
    for k in before: print(f"{k:12} {before[k]:6.1f} -> {after[k]:6.1f} dB  {'' if abs(before[k] - np.median(list(before.values()))) < 3 else 'was off from the others'}")
    spread = lambda v: max(v.values()) - min(v.values())
    out = on_film(x, clock)
    peak = np.abs(out).max()
    if peak > 1: sys.exit(f"the levelled voice passes full scale by {20 * np.log10(peak):.1f} dB: lower the gain asked for")
    write16(a.out, np.round(out * 32767).astype(np.int16)[:, None])
    print(f"{a.out}: {clock_time(len(out) / RATE)}, lines {spread(before):.1f} dB apart before and {spread(after):.1f} after")


if __name__ == "__main__":
    main()

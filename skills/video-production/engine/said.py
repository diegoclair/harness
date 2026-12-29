"""One word everywhere it is said, in one narration or several, and which time it is said unlike the others.

It points at the odd one and joins them all for an ear; it never says which one is right.
"""
import argparse, difflib, os

import numpy as np

import clock as clocks
from media import RATE, clock_time, read, speech_db, write16

RATE_IN, HOP, FRAME, BANDS = 16000, 160, 400, 32
EDGE, REST = 0.03, 0.4
# Heard this close to the word, a transcription still means it.
ALIKE = 0.75


def mel(x):
    """Log energy per band every 10 ms, its own average taken out so that a louder or darker take of the word compares equal."""
    freq = np.fft.rfftfreq(512, 1 / RATE_IN)
    points = 700 * (10 ** (np.linspace(np.log10(1 + 120 / 700), np.log10(1 + 7000 / 700), BANDS + 2)) - 1)
    bank = np.stack([np.clip(np.minimum((freq - a) / (b - a), (c - freq) / (c - b)), 0, None) for a, b, c in zip(points, points[1:], points[2:])])
    frames = np.stack([x[i: i + FRAME] * np.hamming(FRAME) for i in range(0, max(1, len(x) - FRAME), HOP)])
    power = np.abs(np.fft.rfft(frames, 512)) ** 2 @ bank.T
    out = np.log10(np.maximum(power, power.max() * 1e-5))
    return out - out.mean()


def apart(a, b):
    """How far two sayings are once their times are stretched onto each other."""
    cost = np.sqrt(((a[:, None] - b[None]) ** 2).mean(2))
    best = np.full((len(a) + 1, len(b) + 1), np.inf); best[0, 0] = 0
    for i in range(len(a)):
        for j in range(len(b)):
            best[i + 1, j + 1] = cost[i, j] + min(best[i, j] , best[i, j + 1], best[i + 1, j])
    return float(best[-1, -1] / (len(a) + len(b)))


def places(media, word, script, store, language):
    """Every time the word is said: from, to, what was heard there, and the words around it."""
    heard = clocks.heard_in(media, store, language)
    if script:
        built, _ = clocks.build(media, clocks.load_script(script), heard)
        rows, same = clocks.words_of(built), lambda w: clocks.plain(w) == word
    else:
        rows, same = heard, lambda w: difflib.SequenceMatcher(None, clocks.plain(w), word).ratio() >= ALIKE
    out = []
    for i, (w, a, b) in enumerate(rows):
        if same(w):
            there = " ".join(h[0] for h in heard if min(b, h[2]) - max(a, h[1]) > 0.4 * min(b - a, h[2] - h[1]))
            out.append((a, b, there, " ".join(r[0] for r in rows[max(0, i - 1): i + 2])))
    return out


def main():
    p = argparse.ArgumentParser(prog="film said", description=__doc__)
    p.add_argument("word"); p.add_argument("media", nargs="+", help="narrations or films")
    p.add_argument("--script", action="append", help="film.json or a text file, one for all or one per media in the same order: finds the word where it is written, however it was heard")
    p.add_argument("--words", help="kept transcription, written when it lacks a file"); p.add_argument("--lang")
    p.add_argument("--out", help="a wav with every saying in the order printed")
    a = p.parse_args()
    word, takes = clocks.plain(a.word), []
    scripts = a.script or [None]
    if len(scripts) not in (1, len(a.media)):
        raise SystemExit("give one script for every file, or one per file")
    for m, script in zip(a.media, scripts * len(a.media) if len(scripts) == 1 else scripts):
        x, wide = read(m, RATE_IN), read(m)
        for s, e, there, near in places(m, word, script, a.words, a.lang):
            cut = lambda y, rate: y[max(0, int((s - EDGE) * rate)): int((e + EDGE) * rate)]
            takes.append({"file": os.path.basename(m), "from": s, "to": e, "near": near, "heard": there, "mel": mel(cut(x, RATE_IN)), "sound": cut(wide, RATE)})
    if not takes:
        raise SystemExit(f"{a.word} is not heard in {', '.join(a.media)}: name the script with --script, or check the word")
    far = np.array([[apart(p["mel"], q["mel"]) if p is not q else np.nan for q in takes] for p in takes]) if len(takes) > 2 else None
    each = np.nanmedian(far, 1) if far is not None else [None] * len(takes)
    usual = float(np.median(each)) if far is not None else None
    for n, (t, d) in enumerate(zip(takes, each), 1):
        note = "" if d is None else f"  {d / usual:.2f} times the usual distance from the others"
        print(f"{n:3}  {t['file'][:32]} {clock_time(t['from'])}  {t['to'] - t['from']:.2f} s  {speech_db(t['sound']):.0f} dB{note}  '{t['near']}', heard as '{t['heard']}'")
    if far is not None:
        k = int(np.argmax(each)) + 1
        print(f"the one least like the others is {k}: hear it first")
    if a.out:
        rest = np.zeros(int(REST * RATE))
        write16(a.out, (np.concatenate([np.concatenate([t["sound"], rest]) for t in takes])[:, None] * 32767).astype(np.int16))
        print(f"{a.out}: all {len(takes)}, {REST} s apart")


if __name__ == "__main__":
    main()

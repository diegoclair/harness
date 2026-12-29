"""Repairs on a finished sound or film: one stretch's level, one rest that is too long, the floor under the pauses.

The picture is copied, never encoded, unless frames leave it; samples outside the stretch stay the ones they were.
"""
import argparse, json, sys

import numpy as np

from media import HOLE_DB, RATE, clock_time, db, has_picture, holes, loudness, read16, run, save, write16
from voicetrack import lift, room_tone

FADE = 0.02
SMALL = (96, 54)


def to16(x):
    return np.clip(np.round(x), -32768, 32767).astype(np.int16)


def report(path):
    lufs, peak = loudness(path)
    # The encoder rounds a wave's corners upward, so the file that is published is the one measured.
    print(f"{path}: {lufs:.1f} LUFS, true peak {peak:.1f} dBTP" + ("  over -1: lower the loudest hit" if peak > -1 else ""))


def fps_of(path):
    a, b = run("ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=r_frame_rate", "-of", "csv=p=0", path).stdout.decode().strip().strip(",").split("/")
    return int(a) / int(b)


def thumbs(path, first, count, fps):
    raw = run("ffmpeg", "-v", "error", "-ss", max(0, (first - 0.5) / fps), "-i", path, "-frames:v", count, "-fps_mode", "passthrough", "-vf", f"scale={SMALL[0]}:{SMALL[1]}:flags=area,format=gray", "-f", "rawvideo", "-").stdout
    return np.frombuffer(raw, np.uint8).reshape(-1, SMALL[1], SMALL[0]).astype(float)


def shorten(x, a, b, cut, fps=30.0, pictures=None):
    """Which frames leave: where the sound is quietest on both sides and the picture jumps least."""
    n = int(round(cut * fps))
    first, last = int(np.ceil(a * fps)), int(np.floor(b * fps)) - n
    if n < 1 or last < first:
        raise SystemExit(f"{clock_time(a)} to {clock_time(b)} has no room to lose {cut} s: widen the stretch or cut less")
    mono, w = x.mean(1) / 32768, int(0.03 * RATE)
    quiet = lambda f: db(mono[max(0, int(f / fps * RATE) - w): int(f / fps * RATE) + w])
    options = []
    for p in range(first, last + 1):
        jump = 0.0 if pictures is None else float(np.abs(pictures[p - first] - pictures[p + n - first + 1]).mean())
        options.append((max(quiet(p), quiet(p + n)), jump, p))
    floor = min(o[0] for o in options)
    sound, jump, p = min((o for o in options if o[0] <= floor + 6), key=lambda o: (round(o[1], 1), o[0]))
    i, j, f = int(round(p / fps * RATE)), int(round((p + n) / fps * RATE)), int(FADE * RATE)
    out_, in_ = np.cos(np.linspace(0, np.pi / 2, f))[:, None], np.sin(np.linspace(0, np.pi / 2, f))[:, None]
    seam = to16(x[i: i + f] * out_ + x[j: j + f] * in_)
    return np.concatenate([x[:i], seam, x[j + f:]]), p, n, sound, jump


def main():
    top = argparse.ArgumentParser(prog="film", description=__doc__)
    sub = top.add_subparsers(dest="verb", required=True)
    p = sub.add_parser("room", help="an even, low air under the whole mix, so no pause falls into nothing")
    p.add_argument("media"); p.add_argument("--db", type=float, default=-48.0); p.add_argument("--out", required=True)
    p = sub.add_parser("gain", help="one stretch, or one word, louder or quieter in the finished mix")
    p.add_argument("media"); p.add_argument("--between", nargs=2, type=float, required=True, metavar=("FROM", "TO")); p.add_argument("--db", type=float, required=True); p.add_argument("--out", required=True)
    p = sub.add_parser("pause", help="plan the shortening of one rest (called by film pause)")
    p.add_argument("media"); p.add_argument("--between", nargs=2, type=float, required=True); p.add_argument("--cut", type=float, required=True); p.add_argument("--sound", required=True)
    a = top.parse_args()
    x = read16(a.media)
    if a.verb == "room":
        before = holes(x / 32768)
        y = to16(x + room_tone(len(x), a.db, x.shape[1]).reshape(len(x), -1) * 32768)
        save(a.out, y, a.media)
        after = holes(read16(a.out) / 32768)
        print(f"rests under {HOLE_DB:.0f} dB: {len(before)} before ({sum(q - p for p, q in before):.1f} s), {len(after)} after")
        report(a.out)
    elif a.verb == "gain":
        s, e = a.between
        y = to16(lift(x.astype(float), s, e, a.db))
        save(a.out, y, a.media)
        i, j = int(s * RATE), int(e * RATE)
        print(f"{clock_time(s)} to {clock_time(e)}: {db(x[i:j] / 32768):.1f} -> {db(y[i:j] / 32768):.1f} dB; the mix outside it is sample for sample the same" if (x[:i] == y[:i]).all() and (x[j:] == y[j:]).all() else sys.exit("the repair leaked out of its stretch"))
        report(a.out)
    else:
        s, e = a.between
        fps, pictures = 30.0, None
        if has_picture(a.media):
            fps = fps_of(a.media)
            first = int(np.ceil(s * fps))
            # One frame before the first cut, so each option compares the two frames that would touch.
            pictures = thumbs(a.media, first - 1, int(np.floor(e * fps)) - first + 3, fps)
        y, p, n, sound, jump = shorten(x, s, e, a.cut, fps, pictures)
        write16(a.sound, y)
        print(json.dumps({"from": p, "to": p + n, "fps": fps, "sound": round(sound, 1), "jump": round(jump, 2)}))


if __name__ == "__main__":
    main()

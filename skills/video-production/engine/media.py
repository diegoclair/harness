"""What the audio tools share: reading any media as samples, writing it back beside an untouched picture, and the measures they agree on.

Command: media.py find <sound.wav> <media>   where a known sound plays inside a longer one
"""
import json, os, re, subprocess, sys

import numpy as np

RATE = 48000
# A word ends into the room, not into zero, so a pause is what stays under this level.
SILENCE_DB, SHORTEST_PAUSE = -40.0, 0.08
# Below this a listener on earphones hears the sound switch off; a pause shorter than the hole passes unnoticed.
HOLE_DB, HOLE_SEC = -50.0, 0.3


def run(*cmd, **kw):
    done = subprocess.run([str(c) for c in cmd], capture_output=True, **kw)
    if done.returncode:
        tail = done.stderr if isinstance(done.stderr, str) else done.stderr.decode(errors="replace")
        raise SystemExit(f"{os.path.basename(str(cmd[0]))} failed: {tail.strip()[-600:]}")
    return done


def has_picture(path):
    return bool(run("ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=index", "-of", "csv=p=0", path).stdout.strip())


def read16(path, rate=RATE):
    """Samples as stored, one column per channel, so an edit can leave every other sample untouched."""
    channels = int(run("ffprobe", "-v", "error", "-select_streams", "a:0", "-show_entries", "stream=channels", "-of", "csv=p=0", path).stdout.split(b"\n")[0].strip(b", "))
    raw = run("ffmpeg", "-v", "error", "-i", path, "-map", "0:a:0", "-ar", rate, "-f", "s16le", "-").stdout
    return np.frombuffer(raw, np.int16).reshape(-1, channels).copy()


def read(path, rate=RATE):
    return read16(path, rate).mean(1) / 32768


def write16(path, x, rate=RATE):
    # Exact samples in, exact samples out: no dither, no gain.
    run("ffmpeg", "-v", "error", "-y", "-f", "s16le", "-ar", rate, "-ac", x.shape[1], "-i", "-", "-c:a", "pcm_s16le", path, input=x.astype("<i2").tobytes())


def save(path, x, source, rate=RATE):
    """The new sound as a wav, or under the source's own picture, whose stream is copied and never encoded again."""
    if not has_picture(source) or path.lower().endswith(".wav"):
        write16(path, x, rate)
        return
    run("ffmpeg", "-v", "error", "-y", "-i", source, "-f", "s16le", "-ar", rate, "-ac", x.shape[1], "-i", "-", "-map", "0:v:0", "-map", "1:a",
        "-c:v", "copy", "-c:a", "aac", "-b:a", "192k", "-movflags", "+faststart", path, input=x.astype("<i2").tobytes())


def db(x):
    if not len(x):
        return -120.0
    return float(10 * np.log10(np.mean(np.square(x)) + 1e-12))


def speech_db(x, frame=960):
    """Level of the loud part of a line, so its own pauses do not make it look quiet."""
    if len(x) < frame:
        return db(x)
    power = (x[: len(x) // frame * frame].reshape(-1, frame) ** 2).mean(1)
    return float(10 * np.log10(power[power >= power.max() * 0.003].mean() + 1e-12))


def silences(x, rate=RATE, floor=SILENCE_DB, shortest=SHORTEST_PAUSE):
    loud = np.flatnonzero(np.abs(x) > 10 ** (floor / 20))
    if not len(loud):
        return [(0.0, len(x) / rate)]
    edges = np.concatenate([[-1], loud, [len(x)]])
    at = np.flatnonzero(np.diff(edges) > shortest * rate)
    return [((edges[i] + 1) / rate, edges[i + 1] / rate) for i in at]


def holes(x, rate=RATE):
    """Stretches where the whole mix falls away, read on 50 ms windows over every channel, since a fold to mono hides half of a wide room."""
    n, power = rate // 20, np.square(x).mean(1) if x.ndim > 1 else np.square(x)
    quiet = (power[: len(x) // n * n].reshape(-1, n).mean(1) < 10 ** (HOLE_DB / 10)).astype(int)
    step = np.diff(np.concatenate([[0], quiet, [0]]))
    return [(float(a) / 20, float(b) / 20) for a, b in zip(np.flatnonzero(step == 1), np.flatnonzero(step == -1)) if (b - a) / 20 >= HOLE_SEC]


def loudness(path):
    log = run("ffmpeg", "-hide_banner", "-nostats", "-i", path, "-vn", "-af", "ebur128=peak=true", "-f", "null", "-", text=True).stderr
    tail = log[log.rindex("Summary:"):]
    return float(re.search(r"I:\s*(-?[\d.]+|-inf) LUFS", tail)[1]), float(re.search(r"Peak:\s*(-?[\d.]+|-inf) dBFS", tail)[1])


def find(sound, media, least=0.35, rate=8000):
    """Seconds where the sound plays, with how alike the two are there (1 is the same sound alone)."""
    from scipy.signal import fftconvolve
    a, b = read(sound, rate), read(media, rate)
    if len(a) > len(b):
        return []
    # A close is often cut by the film's own end, so the sound may hang over it by half and is weighed by the part that plays.
    long, b = len(b), np.concatenate([b, np.zeros(len(a) // 2)])
    heard, played = np.concatenate([[0], np.cumsum(b ** 2)]), np.cumsum(a ** 2)
    starts = np.arange(len(b) - len(a) + 1)
    norm = np.sqrt(np.maximum(heard[starts + len(a)] - heard[starts], 1e-6) * played[np.minimum(len(a), long - starts) - 1])
    alike, found = fftconvolve(b, a[::-1], mode="valid") / norm, []
    while alike.max() >= least:
        k = int(alike.argmax())
        found.append({"at": round(k / rate, 2), "alike": round(float(alike[k]), 2)})
        alike[max(0, k - len(a)): k + len(a)] = 0
    return sorted(found, key=lambda f: f["at"])


def clock_time(s):
    return f"{int(s // 60)}:{s % 60:05.2f}"


if __name__ == "__main__":
    if len(sys.argv) != 4 or sys.argv[1] != "find":
        sys.exit(__doc__)
    print(json.dumps(find(sys.argv[2], sys.argv[3])))

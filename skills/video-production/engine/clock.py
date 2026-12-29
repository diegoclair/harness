"""The film's one clock, read from the narration: when each word of the script is heard, once the film has made its waits.

A line is named by its id in film.json, or by its number in a text file with one spoken line per row.
"""
import argparse, bisect, difflib, json, os, re, sys, unicodedata

from media import RATE, clock_time, read, silences

# A caption longer than this wraps to three rows on a phone, a shorter one than the second flashes by, and past the third nobody reads along.
LONGEST, SHORTEST, FASTEST = 74, 16, 20
# The wait opens a little after the word, so its last breath still belongs to it.
AFTER_WORD = 0.2


def plain(word):
    return re.sub(r"\W", "", unicodedata.normalize("NFD", word.lower()).encode("ascii", "ignore").decode())


def load_js(path):
    """The one JSON object of a timing file, with what surrounds it, so a page can load the same file."""
    text = open(path, encoding="utf8").read()
    a, b = text.index("{"), text.rindex("}") + 1
    return json.loads(text[a:b]), text[:a], text[b:]


def load_script(path):
    if path.endswith(".json"):
        lines = json.load(open(path, encoding="utf8"))["lines"]
        if isinstance(lines, dict):
            return [(k, " ".join(w[0] for w in v["words"])) for k, v in lines.items()]
        return [(l["id"], re.sub(r"[\[\]|]", " ", l["text"])) for l in lines]
    rows = [r.strip() for r in open(path, encoding="utf8") if r.strip()]
    return [(str(n), re.sub(r"<[^>]*>", " ", r)) for n, r in enumerate(rows, 1)]


def words_of(data, name=None):
    """Heard words from any file that keeps them: a list, a list per audio file, or a clock."""
    if isinstance(data, dict) and isinstance(data.get("lines"), dict):
        return [w for line in data["lines"].values() for w in line["words"]]
    if isinstance(data, dict):
        if name is not None and name not in data and len(data) > 1:
            raise SystemExit(f"no words for {name}: the file has {', '.join(data)}")
        data = data[name] if name in data else next(iter(data.values()))
    return data


def transcribe(path, language=None):
    import whisper_model
    segments, _ = whisper_model.load().transcribe(path, language=language, beam_size=5, word_timestamps=True, condition_on_previous_text=False)
    return [[w.word.strip(), round(float(w.start), 2), round(float(w.end), 2)] for s in segments for w in s.words]


def heard_in(audio, store, language=None):
    """The words of one audio file, transcribed only when the store does not hold that very file."""
    name = os.path.splitext(os.path.basename(audio))[0]
    kept = json.load(open(store, encoding="utf8")) if store and os.path.exists(store) else {}
    if isinstance(kept, list):
        return kept
    if name not in kept:
        kept[name] = transcribe(audio, language)
        if store:
            json.dump(kept, open(store, "w", encoding="utf8"), ensure_ascii=False)
    return kept[name]


def place(script, heard):
    """[start, end] of every script word. A word heard another way still marks its place."""
    said, times = [plain(w) for _, w in script], {}
    for _, a, a2, b, b2 in difflib.SequenceMatcher(None, said, [plain(w[0]) for w in heard], autojunk=False).get_opcodes():
        if a2 == a or b2 == b:
            continue
        if a2 - a == b2 - b:
            for i in range(a2 - a):
                times[a + i] = list(heard[b + i][1:3])
            continue
        # A name split in two, or a figure said in words, shares the stretch it was heard in by the letters of each word.
        start, long = heard[b][1], heard[b2 - 1][2] - heard[b][1]
        sizes = [max(1, len(w)) for w in said[a:a2]]
        for i in range(a2 - a):
            times[a + i] = [start + long * sum(sizes[:k]) / sum(sizes) for k in (i, i + 1)]
    if not times:
        raise SystemExit("the script and the narration share no word")
    known, guessed = sorted(times), []
    for i in range(len(said)):
        if i in times:
            continue
        guessed.append(i)
        k = bisect.bisect(known, i)
        before = times[known[k - 1]][1] if k else heard[0][1]
        after = times[known[k]][0] if k < len(known) else heard[-1][2]
        gap = (known[k] if k < len(known) else len(said)) - (known[k - 1] if k else -1)
        step, n = max(0, after - before) / gap, i - (known[k - 1] if k else -1) - 1
        times[i] = [before + step * n, before + step * (n + 1)]
    return [times[i] for i in range(len(said))], guessed


def parse_waits(waits):
    out = []
    for w in waits or []:
        m = re.fullmatch(r"([^:=]+)(?::([^=#]+)(?:#(\d+))?)?=([\d.]+)", w)
        if not m:
            raise SystemExit(f"a wait is line=seconds or line:word=seconds, got {w}")
        out.append((m[1], m[2], int(m[3] or 1), float(m[4])))
    return out


def find_word(lines, line, word, nth=1):
    if line not in lines:
        raise SystemExit(f"the script has no line {line}: it has {', '.join(lines)}")
    hits = [w for w in lines[line]["words"] if plain(w[0]) == plain(word)]
    if len(hits) < nth:
        raise SystemExit(f"line {line} does not say {word}" + (f" {nth} times" if nth > 1 else ""))
    return hits[nth - 1]


def within_voice(heard, pauses):
    """Heard words with their edges on the voice: a transcriber runs a word over the pause beside it, and the measured silence is the truth."""
    # A stop consonant is a silence too, so away from the very edge only a real pause counts.
    near, real = 0.12, 0.15
    opens = lambda a, b: next((q for p, q in pauses if q > a and p <= a + (near if q - p >= real else 0.02) and q < b - 0.03), a)
    closes = lambda a, b: next((p for p, q in reversed(pauses) if p < b and q >= b - (near if q - p >= real else 0.02) and p > a + 0.03), b)
    voiced = []
    for w, a, b in heard:
        a = opens(a, b)
        voiced.append([w, a, closes(a, b)])
    return voiced


def build(narration, script, heard, waits=(), tail=0.0):
    x = read(narration)
    pauses = silences(x)
    flat = [(line, w) for line, text in script for w in text.split() if plain(w)]
    voiced = within_voice(heard, pauses)
    times, guessed = place(flat, voiced)
    lines = {}
    for (line, word), (a, b) in zip(flat, times):
        lines.setdefault(line, {"words": []})["words"].append([word, a, b])
    gaps = []
    for line, word, nth, long in parse_waits(waits):
        if line not in lines:
            raise SystemExit(f"the script has no line {line}: it has {', '.join(lines)}")
        end = find_word(lines, line, word, nth)[2] if word else lines[line]["words"][-1][2]
        a, b = min(pauses, key=lambda p: abs(p[0] - end), default=(0, 0))
        if abs(a - end) > 0.4:
            raise SystemExit(f"the voice does not stop after {line}{':' + word if word else ''}, so the film cannot wait there: ask the script for a pause")
        if long < b - a:
            raise SystemExit(f"the voice already rests {b - a:.2f} s after {line}{':' + word if word else ''}; a film only waits longer, it never cuts the voice")
        gaps.append([round(float(a + min(AFTER_WORD, (b - a) / 2)), 3), round(float(long - (b - a)), 3)])
    gaps.sort()
    later = lambda t: round(float(t) + sum(w for at, w in gaps if t > at), 3)
    placed = {}
    for name, line in lines.items():
        words = [[w, later(a), later(b)] for w, a, b in line["words"]]
        placed[name] = {"from": words[0][1], "to": words[-1][2], "words": words}
    clock = {"duration": round(later(len(x) / RATE) + tail, 3), "waits": gaps, "lines": placed}
    return clock, [f"{flat[i][0]}: {flat[i][1]}" for i in guessed]


def write_clock(path, clock, name):
    body = "{\n" + ",\n".join(f"  {json.dumps(k)}: {json.dumps(v, ensure_ascii=False)}" for k, v in clock.items() if k != "lines")
    body += ',\n  "lines": {\n' + ",\n".join(f"    {json.dumps(k, ensure_ascii=False)}: {json.dumps(v, ensure_ascii=False)}" for k, v in clock["lines"].items()) + "\n  }\n}"
    with open(path, "w", encoding="utf8") as out:
        out.write(f"// Written by film clock from the narration; never by hand.\nconst {name} = {body};\n" if path.endswith(".js") else body + "\n")


# ---------- captions ----------
def middle(words):
    """Where a long phrase breaks: near its middle, never right after a short linking word."""
    size = [len(w[0]) + 1 for w in words]
    options = [k for k in range(1, len(words)) if len(plain(words[k - 1][0])) > 3] or list(range(1, len(words)))
    return min(options, key=lambda k: abs(sum(size[:k]) - sum(size) / 2))


def captions(clock, longest=LONGEST):
    text = lambda ws: " ".join(w[0] for w in ws)
    cues = []
    for line in clock["lines"].values():
        phrases, now = [], []
        for w in line["words"]:
            now.append(w)
            if w[0][-1] in ".?!:,;…":
                phrases.append(now); now = []
        if now: phrases.append(now)
        joined = []
        for p in phrases:
            fits = joined and len(text(joined[-1])) + 1 + len(text(p)) <= longest
            if fits and (joined[-1][-1][0][-1] not in ".?!…" or len(text(joined[-1])) < SHORTEST or len(text(p)) < SHORTEST): joined[-1] = joined[-1] + p
            else: joined.append(p)
        for p in joined:
            queue = [p]
            while queue:
                c = queue.pop(0)
                if len(text(c)) > longest and len(c) > 1:
                    k = middle(c); queue[:0] = [c[:k], c[k:]]
                else: cues.append(c)
    # Two phrases said too fast to read apart share their time instead.
    n = 0
    while n + 1 < len(cues):
        a, b = cues[n], cues[n + 1]
        if a[-1][0][-1] not in ".?!…" and len(text(a)) / max(0.01, b[0][1] - a[0][1]) > FASTEST:
            whole = a + b
            if len(text(whole)) <= longest: cues[n: n + 2] = [whole]; continue
            k = middle(whole); cues[n: n + 2] = [whole[:k], whole[k:]]
        n += 1
    out = []
    for n, c in enumerate(cues):
        # A pause in the voice is a pause in the captions too.
        until = c[-1][2] + 0.4
        if n + 1 < len(cues): until = min(until, cues[n + 1][0][1] - 0.04)
        out.append((c[0][1], max(until, c[0][1] + 0.1), text(c)))
    return out


def stamp(s):
    ms = round(s * 1000)
    return "%02d:%02d:%02d,%03d" % (ms // 3600000, ms // 60000 % 60, ms // 1000 % 60, ms % 1000)


def unstamp(t):
    h, m, s = t.replace(",", ".").split(":")
    return int(h) * 3600 + int(m) * 60 + float(s)


def read_srt(path):
    with open(path, encoding="utf8") as file: blocks = re.split(r"\n\s*\n", file.read().strip())
    found = [re.search(r"([\d:,.]+) --> ([\d:,.]+)[^\n]*\n(.*)", b, re.S) for b in blocks]
    return [(unstamp(m[1]), unstamp(m[2]), m[3].strip()) for m in found if m]


def write_srt(path, cues):
    with open(path, "w", encoding="utf8") as out:
        for n, (a, b, text) in enumerate(cues, 1):
            out.write(f"{n}\n{stamp(a)} --> {stamp(b)}\n{text}\n\n")


def srt_findings(path, script, length):
    """What a viewer or an upload would trip over in a caption file: [(at, what)]."""
    cues, out = read_srt(path), []
    if not cues: return [(0, "no caption in the file")]
    for n, (a, b, text) in enumerate(cues):
        row = max(len(r) for r in text.split("\n"))
        if b <= a: out.append((a, f"a caption ends before it starts: {text}"))
        if n and a < cues[n - 1][1] - 0.001: out.append((a, f"starts before the one above it leaves: {text}"))
        if row > LONGEST: out.append((a, f"{row} letters in one row, over {LONGEST}: {text}"))
        if length and b > length + 0.05: out.append((a, f"stays after the film ends: {text}"))
    said, shown = [plain(w) for _, t in script for w in t.split() if plain(w)], [plain(w) for c in cues for w in c[2].split() if plain(w)]
    for tag, a, b, c, d in difflib.SequenceMatcher(None, said, shown, autojunk=False).get_opcodes():
        if tag != "equal": out.append((0, f"script says '{' '.join(said[a:b])}', captions '{' '.join(shown[c:d])}'"))
    return out


# ---------- a new reading ----------
def between(old, new):
    """Every moment of one reading, carried to the same word of the next one."""
    pairs = [(0.0, 0.0)]
    for a, b, n in difflib.SequenceMatcher(None, [plain(w[0]) for w in old], [plain(w[0]) for w in new], autojunk=False).get_matching_blocks():
        for i in range(n):
            # A short word matched alone is as likely another one of the same spelling.
            if n > 1 or len(plain(old[a + i][0])) > 4:
                pairs += [(old[a + i][k], new[b + i][k]) for k in (1, 2)]
    pairs.append((old[-1][2], new[-1][2]))
    clean = [pairs[0]]
    for p in sorted(set(pairs))[1:]:
        if p[0] > clean[-1][0] + 1e-6 and p[1] > clean[-1][1] + 1e-6: clean.append(p)
    X, Y = zip(*clean)

    def move(t):
        if t <= 0: return t
        if t >= X[-1]: return t - X[-1] + Y[-1]
        i = bisect.bisect_right(X, t) - 1
        return Y[i] + (Y[i + 1] - Y[i]) * (t - X[i]) / (X[i + 1] - X[i])

    lost = [(a, b) for tag, a, b, *_ in difflib.SequenceMatcher(None, [plain(w[0]) for w in old], [plain(w[0]) for w in new], autojunk=False).get_opcodes() if tag in ("delete", "replace")]
    return move, [(old[a][1], old[b - 1][2], " ".join(w[0] for w in old[a:b])) for a, b in lost]


def carry(value, move, keep, path="", moved=None):
    """Each number of a timing file moved by its word, unless its path is one the caller keeps."""
    if any(re.fullmatch(k.replace(".", r"\.").replace("*", r"[^.]+"), path) or path.startswith(k + ".") for k in keep):
        return value
    if isinstance(value, dict): return {k: carry(v, move, keep, f"{path}.{k}".lstrip("."), moved) for k, v in value.items()}
    if isinstance(value, list): return [carry(v, move, keep, f"{path}.{i}".lstrip("."), moved) for i, v in enumerate(value)]
    if isinstance(value, (int, float)) and not isinstance(value, bool):
        to = round(move(value), 3)
        moved.append((path, value, to))
        return to
    return value


def main():
    top = argparse.ArgumentParser(prog="film", description=__doc__)
    sub = top.add_subparsers(dest="verb", required=True)
    lang = dict(help="the spoken language, such as pt or en; the model decides when it is left out")
    p = sub.add_parser("words", help="when each word is heard in one or more audio or video files")
    p.add_argument("media", nargs="+"); p.add_argument("--out", required=True); p.add_argument("--lang", **lang)
    p = sub.add_parser("clock", help="the film's clock: every script word on film time, with the film's waits counted")
    p.add_argument("narration"); p.add_argument("--script", required=True, help="film.json, or a text file with one spoken line per row")
    p.add_argument("--words", help="kept transcription; written when it does not hold this narration yet"); p.add_argument("--lang", **lang)
    p.add_argument("--wait", action="append", default=[], metavar="LINE[:WORD]=SECONDS", help="how long the film rests after a line, or after one word of it")
    p.add_argument("--tail", type=float, default=0.0, help="seconds of film after the narration's end"); p.add_argument("--name", default="CLOCK", help="the constant's name in a .js clock")
    p.add_argument("--out", required=True, help="clock.json, or clock.js for a page to load")
    p = sub.add_parser("captions", help="a caption file in the script's own words, from the clock")
    p.add_argument("clock"); p.add_argument("out"); p.add_argument("--longest", type=int, default=LONGEST)
    p = sub.add_parser("srt", help="what is wrong in a caption file, as JSON (called by film check)")
    p.add_argument("captions"); p.add_argument("--script", required=True); p.add_argument("--length", type=float, default=0)
    p = sub.add_parser("retime", help="move hand-written times from one reading of the narration to the next")
    p.add_argument("timing", help="a .json, or a .js holding one JSON object"); p.add_argument("--old", required=True, help="words or clock of the reading the times were written on")
    p.add_argument("--new", required=True); p.add_argument("--keep", action="append", default=[], metavar="PATH", help="a value that is no moment, such as waits.*.1 or fps")
    p.add_argument("--out", required=True)
    a = top.parse_args()

    if a.verb == "words":
        for m in a.media:
            ws = heard_in(m, a.out, a.lang)
            print(f"{os.path.basename(m)}: {len(ws)} words, {clock_time(ws[0][1])} to {clock_time(ws[-1][2])}" if ws else f"{os.path.basename(m)}: no speech heard")
    elif a.verb == "clock":
        clock, guessed = build(a.narration, load_script(a.script), heard_in(a.narration, a.words, a.lang), a.wait, a.tail)
        write_clock(a.out, clock, a.name)
        for k, v in clock["lines"].items(): print(f"{k:12} {clock_time(v['from'])} to {clock_time(v['to'])}  {len(v['words']) / max(0.1, v['to'] - v['from']):.1f} words/s")
        if guessed: print(f"{len(guessed)} words were not heard and stand between their neighbours, check them: " + "; ".join(guessed[:12]))
        print(f"{a.out}: {clock['duration']} s, waits {clock['waits']}")
    elif a.verb == "captions":
        cues = captions(load_js(a.clock)[0], a.longest)
        write_srt(a.out, cues)
        fast = [c for c in cues if len(c[2]) / (c[1] - c[0]) > FASTEST]
        print(f"{a.out}: {len(cues)} captions, longest {max(len(c[2]) for c in cues)} letters, {len(fast)} over {FASTEST} letters a second")
        for x, _, t in fast: print(f"  {clock_time(x)} {t}")
    elif a.verb == "srt":
        print(json.dumps(srt_findings(a.captions, load_script(a.script), a.length), ensure_ascii=False))
    else:
        old, new = (words_of(load_js(f)[0] if f.endswith(".js") else json.load(open(f, encoding="utf8"))) for f in (a.old, a.new))
        data, head, foot = load_js(a.timing)
        move, lost = between(old, new)
        moved = []
        out = carry(data, move, a.keep, moved=moved)
        rows = ",\n".join(f"  {json.dumps(k)}: {json.dumps(v, ensure_ascii=False)}" for k, v in out.items())
        open(a.out, "w", encoding="utf8").write(head + "{\n" + rows + "\n}" + foot)
        print(f"{a.out}: {len(moved)} moments moved, by {min(t - f for _, f, t in moved):+.2f} to {max(t - f for _, f, t in moved):+.2f} s")
        for path, f, t in moved:
            word = next((w for s, e, w in lost if s <= f <= e), None)
            if word: print(f"  {path}: {f} -> {t} sits on words the new reading does not say ({word}): place it by hand")


if __name__ == "__main__":
    main()

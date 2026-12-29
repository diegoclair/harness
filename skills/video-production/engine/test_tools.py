import json, os, sys, tempfile, unittest
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import numpy as np
import clock, media, mixfix, noise, said, voicetrack

R = media.RATE
rng = np.random.default_rng(3)


def spoken(pairs, length, level=0.2):
    """A stand-in for a voice: a buzz wherever a word is said, silence elsewhere."""
    t = np.arange(int(length * R)) / R
    buzz, gate = sum(np.sin(2 * np.pi * 140 * k * t) / k for k in range(1, 6)), np.zeros(len(t))
    for a, b in pairs: gate[int(a * R): int(b * R)] = 1
    return buzz * gate * level


def saved(x, name="v.wav"):
    path = os.path.join(tempfile.mkdtemp(), name)
    media.write16(path, (np.atleast_2d(x.T).T * 32767).round().astype(np.int16))
    return path


WORDS = [["one", 0.5, 0.9], ["two.", 1.0, 1.4], ["three", 2.4, 2.8], ["four.", 2.9, 3.3]]
SCRIPT = [("a", "One two."), ("b", "Three four.")]


class Clock(unittest.TestCase):
    def setUp(self):
        self.reading = saved(spoken([w[1:] for w in WORDS], 4))

    def test_the_film_waits_only_inside_a_rest_and_everything_after_moves(self):
        c, guessed = clock.build(self.reading, SCRIPT, WORDS, ["a=2.0"])
        self.assertEqual(guessed, [])
        self.assertAlmostEqual(c["lines"]["b"]["from"] - c["lines"]["a"]["to"], 2.0, delta=0.03)
        self.assertAlmostEqual(c["duration"], 5.0, delta=0.03)

    def test_a_wait_shorter_than_the_rest_the_voice_makes_is_refused(self):
        with self.assertRaises(SystemExit): clock.build(self.reading, SCRIPT, WORDS, ["a=0.5"])

    def test_a_wait_where_the_voice_does_not_stop_is_refused(self):
        run_on = saved(spoken([(0.5, 3.3)], 4))
        with self.assertRaises(SystemExit): clock.build(run_on, SCRIPT, WORDS, ["a:one=1"])

    def test_a_word_stretched_over_the_pause_beside_it_is_pulled_back_to_the_voice(self):
        late = [WORDS[0], ["two.", 1.0, 2.3], *WORDS[2:]]
        c, _ = clock.build(self.reading, SCRIPT, late)
        self.assertAlmostEqual(c["lines"]["a"]["to"], 1.4, delta=0.03)

    def test_a_word_nobody_heard_is_named(self):
        _, guessed = clock.build(self.reading, SCRIPT, [WORDS[0], *WORDS[2:]])
        self.assertEqual(guessed, ["a: two."])

    def test_a_word_heard_another_way_after_a_rest_leaves_the_one_before_it_where_the_voice_stopped(self):
        said = [("a", w) for w in "branco quarenta e um.".split()] + [("b", w) for w in "Tá longe".split()]
        heard = [["branco,", 0.0, 0.4], ["41.", 0.4, 0.9], ["Está", 1.3, 1.5], ["longe", 1.5, 1.8]]
        times, guessed = clock.place(said, heard)
        self.assertEqual(guessed, [])
        self.assertAlmostEqual(times[3][1], 0.9)
        self.assertEqual(times[4], [1.3, 1.5])

    def test_no_word_lies_across_a_rest_even_when_none_sounds_alike(self):
        heard = [["branco", 0.0, 0.4], ["41.", 0.4, 0.9], ["Hum", 1.3, 1.5], ["longe", 1.5, 1.8]]
        times, _ = clock.place([("a", w) for w in "branco quarenta e um tá longe".split()], heard)
        self.assertTrue(all(b <= 0.9 or a >= 1.3 for a, b in times), times)

    def test_a_name_heard_in_two_pieces_and_a_swallowed_word_keep_the_whole_stretch(self):
        times, _ = clock.place([("a", w) for w in "na Rednev hoje".split()], [["na", 0.0, 0.2], ["Rede", 0.2, 0.5], ["Neve", 0.5, 0.8], ["hoje", 0.8, 1.0]])
        self.assertEqual(times[1], [0.2, 0.8])
        times, guessed = clock.place([("a", w) for w in "Você abre os".split()], [["Sabe", 0.0, 0.26], ["os", 0.26, 0.4]])
        self.assertEqual((guessed, times[0][0], times[1][1]), ([], 0.0, 0.26))
        self.assertGreater(times[1][0], 0.1)

    def test_captions_keep_the_scripts_words_and_never_overlap(self):
        c, _ = clock.build(self.reading, SCRIPT, WORDS)
        cues = clock.captions(c)
        self.assertEqual(" ".join(t for _, _, t in cues), "One two. Three four.")
        self.assertTrue(all(a[1] <= b[0] for a, b in zip(cues, cues[1:])))

    def test_a_rest_inside_a_line_parts_its_captions(self):
        line = [["Look", 0.0, 0.3], ["at", 0.3, 0.4], ["this", 0.4, 0.6], ["it", 2.6, 2.7], ["is", 2.7, 2.8], ["blue", 2.8, 3.0]]
        cues = clock.captions({"lines": {"a": {"words": line}}})
        self.assertEqual([t for _, _, t in cues], ["Look at this", "it is blue"])
        self.assertLess(cues[0][1], 2.6)
        self.assertEqual(cues[1][0], 2.6)

    def test_a_phrase_said_fast_is_not_joined_to_what_comes_after_a_rest(self):
        fast = [[f"syllables{k}", k * 0.35, k * 0.35 + 0.35] for k in range(6)]
        cues = clock.captions({"lines": {"a": {"words": [*fast, ["answer", 2.9, 3.2]]}}})
        self.assertEqual(cues[-1][::2], (2.9, "answer"))

    def test_a_caption_file_that_lies_is_told(self):
        path = os.path.join(tempfile.mkdtemp(), "c.srt")
        clock.write_srt(path, [(0.5, 1.5, "One too."), (1.4, 2.0, "Three four.")])
        said_ = " ".join(t for _, t in clock.srt_findings(path, SCRIPT, 1.8))
        for part in ("starts before", "after the film ends", "'two'"): self.assertIn(part, said_)

    def test_a_hand_written_time_follows_its_word_to_the_new_reading(self):
        new = [[w, a * 1.5 + 1, b * 1.5 + 1] for w, a, b in WORDS]
        move, lost = clock.between(WORDS, new)
        self.assertEqual(lost, [])
        self.assertAlmostEqual(move(2.6), 2.6 * 1.5 + 1, places=5)
        out = clock.carry({"tap": 2.6, "fps": 30, "at": [0.5, 2.9]}, move, ["fps"], moved=[])
        self.assertEqual(out, {"tap": 4.9, "fps": 30, "at": [1.75, 5.35]})


class Mix(unittest.TestCase):
    def test_a_repair_leaves_every_sample_outside_its_stretch(self):
        x = rng.uniform(-0.3, 0.3, (R * 3, 2))
        y = voicetrack.lift(x, 1, 2, -6)
        self.assertTrue((x[:R] == y[:R]).all() and (x[2 * R:] == y[2 * R:]).all())
        self.assertAlmostEqual(media.db(y[int(1.2 * R): int(1.8 * R)]) - media.db(x[int(1.2 * R): int(1.8 * R)]), -6, delta=0.01)

    def test_a_shortened_rest_loses_only_silence(self):
        x = (np.stack([spoken([(0, 1), (3, 4)], 4)] * 2, 1) * 32767).astype(np.int16)
        y, first, frames, *_ = mixfix.shorten(x, 1, 3, 1.0)
        self.assertEqual(frames, 30)
        self.assertEqual(len(x) - len(y), R)
        self.assertTrue((y[: int(first / 30 * R)] == x[: int(first / 30 * R)]).all() and (y[-R:] == x[-R:]).all())

    def test_a_rest_with_no_room_is_refused(self):
        with self.assertRaises(SystemExit): mixfix.shorten(np.zeros((R * 2, 1), np.int16), 0.5, 1, 0.8)

    def test_room_tone_fills_the_holes_of_a_wide_mix(self):
        x = np.stack([spoken([(0, 1), (2, 3)], 3)] * 2, 1)
        self.assertEqual(len(media.holes(x)), 1)
        self.assertEqual(media.holes(x + voicetrack.room_tone(len(x), -46, 2)), [])

    def test_lines_come_to_the_same_level(self):
        x = np.concatenate([spoken([(0, 1)], 1.5, 0.05), spoken([(0, 1)], 1.5, 0.1), spoken([(0, 1)], 1.5, 0.15)])
        c = {"duration": 4.5, "waits": [], "lines": {k: {"from": f, "to": f + 1} for k, f in (("a", 0.0), ("b", 1.5), ("c", 3.0))}}
        levels = voicetrack.line_levels(voicetrack.even_lines(x, c)[0], c)
        self.assertLess(max(levels.values()) - min(levels.values()), 0.2)

    def test_a_known_sound_is_found_even_cut_by_the_end(self):
        jingle, x = rng.uniform(-0.3, 0.3, 2 * R), rng.uniform(-0.02, 0.02, 6 * R)
        x[int(4.8 * R):] += jingle[: len(x) - int(4.8 * R)]
        found = media.find(saved(jingle), saved(x))
        self.assertEqual([round(f["at"], 1) for f in found], [4.8])


class Listening(unittest.TestCase):
    def test_a_hiss_is_named_and_a_note_is_not(self):
        t = np.arange(R) / R
        note, hiss = np.sin(2 * np.pi * 440 * t) * 0.2, rng.normal(0, 0.05, R)
        rows = noise.noisy(np.concatenate([note, np.zeros(R), hiss, np.zeros(R)]))
        self.assertEqual(len(rows), 1)
        self.assertAlmostEqual(rows[0][0], 2, delta=0.1)

    def test_the_saying_unlike_the_others_stands_apart(self):
        t = np.arange(int(0.5 * said.RATE_IN)) / said.RATE_IN
        word = lambda f, g: said.mel(np.sin(2 * np.pi * np.where(t < 0.25, f, g) * t) * 0.3)
        a, b, odd = word(400, 900), word(405, 910), word(400, 2600)
        self.assertGreater(said.apart(a, odd), 2 * said.apart(a, b))


if __name__ == "__main__":
    unittest.main()

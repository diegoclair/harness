"""What `film build` hands to a page film's sound.py: from film import CLOCK, CUE, VOICE, OUT"""
import json, os

if "FILM_SOUND" not in os.environ:
    raise SystemExit("a film's sound.py is run by film build --sound-only, which gives it the clock and the voice")
with open(os.environ["FILM_SOUND"], encoding="utf8") as _given:
    CLOCK, CUE, VOICE, OUT = map(json.load(_given).get, ("clock", "cue", "voice", "out"))

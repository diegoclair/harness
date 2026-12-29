# The film's tools: build, capture, repair, measure, look

Read this before writing a script that times, captions, levels, renders, repairs or inspects a film: it probably exists.
They work on any film, declared or drawn by hand, from any folder. `film <tool>` stands for
`node ~/.claude/skills/video-production/engine/film.mjs <tool>`, and `--help` after a tool gives every option.

## Contents

- What a film has to offer them
- A page film, from its folder to the mp4
- Taking an app's screens
- Building one part at a time
- Repairing one part
- Measuring before a reviewer
- Looking
- What they do not decide

## What a film has to offer them

- **A page** answers two things: `window.ready`, a promise kept when fonts and images are in, and
  `window.render(seconds)`, which draws that second and nothing else. It is given as a file or as an address.
- **A script** is `film.json` (its `lines`, each with `id` and `text`) or a text file with one spoken line per row. A line is
  named by its id, or by its row number.
- **A clock** is what `film clock` writes: `duration`, `waits`, and per line `from`, `to` and `words` as `[word, from, to]`.
  As `.js` it is one constant, for a page to load beside its scenes.
- **A transcription is kept in a file** with `--words` or `--out` and read from there the next time. Name the language with
  `--lang`.

## A page film, from its folder to the mp4

```sh
film new <folder> --page --title "..."     # film.json, film.html, scenes.js, sound.py and a .gitignore
film run <folder> --to voice               # the reading, paid once, after the lines were approved; --no-new-voice spends nothing
film build <folder>                        # a draft and its .srt; the first one listens to the narration
film build <folder> --sound-only           # a new mix, wording or caption under the picture already drawn
film sheet <folder>/film.html --clock <folder>/.build/clock.js --out sheet.jpg   # scenes, without a render
film build <folder> --final --name <name>
film art covers/a.html covers/b.html --out drafts/covers --grain 3 --stamp 3:07  # one HTML file per cover, and the sheet to judge them
```

- **The film's rests, size and name are in `film.json`**; what the page and the sound script are given is in
  [`engine/README.md`](../engine/README.md), "The page film".
- **A cover's page links the kit's stylesheet at `/__kit/`** and the kit's mounts at their own address. It fails when it loses a file.

## Taking an app's screens

The walk belongs to the film; opening the app, the pictures and the places come from `engine/capture.mjs`:

```js
import os from "node:os";
const { walk } = await import(`${os.homedir()}/.claude/skills/video-production/engine/capture.mjs`);
await walk({
  app: "dist", out: "../screens", viewport: { width: 1440, height: 810 }, locale: "en-GB", timezone: "Europe/London",
  now: "2030-01-19T10:20:00Z", hide: page => [page.locator("#demo-bar")],
}, async ({ page, address, shot }) => {
  await page.goto(`${address}/orders`);
  await shot("orders", { print: page.getByRole("button", { name: "Print" }) });
});
```

- **`app` is a built folder**, where an address of the app's own answers with its `index.html`, **or the address of a running one.**
- **`now` is the time the app starts at**, and `frozen: true` stops it there. `scale` is 2 and reduced motion is on unless told.
- **`shot` hides, waits** for fonts, images and motion, and writes `orders.jpg` and, in `places.js`, `PLACES.orders.print` as
  `[x, y, width, height]` in the app's pixels. A walk that retakes one screen keeps the places of the others.
- **A step that fails ends the walk with a picture of the screen it stopped on**, named in the error.

## Building one part at a time

```sh
film clock voice/take.wav --script film.json --words words.json --lang en --wait close=1.4 --wait hook:done=0.9 --out clock.js
film captions clock.js film.srt
film voice voice/take.wav --clock clock.js --out voice.wav        # --gain close=-2, or close:word=-2, for one taste
film render film.html picture.mp4 --to 62.4 --audio mix.wav       # one render at a time on a machine
film storyboard board.json --out board.html                      # before any scene: pictures and the words over them
```

- **A wait is the length of the whole rest**, and it opens only where the voice already stops; the rest is refused, because the
  narration is never cut. When the voice does not stop there, the pause belongs in the script.
- **A rest inside a sentence parts its captions too**, so none tells the answer before the voice.
- **Words the transcriber missed are named**, and stand between their neighbours until someone looks.
- **`film voice` prints each line's level before and after** and marks the ones that were off: a line far from the others in
  the reading is worth an ear even once it is level.
- A film's own sound script imports the same functions from `engine/voicetrack.py` instead of taking the file.

## Repairing one part

| What was refused | Command |
|---|---|
| the narration was taken again and the hand-written times are late | `film retime timing.js --old words-1.json --new words-2.json --keep fps --out timing.js` |
| one scene has a mistake | fix the page, then `film patch film.mp4 film.html --from 41 --to 46 --out new.mp4` |
| a scene now lasts longer or shorter | the same, with `--shift 0.8 --sound mix.wav`: how much later the rest comes, and the new mix |
| one rest is too long | `film pause film.mp4 --between 63.4 65.7 --cut 1.2 --captions film.srt new.srt --out new.mp4` |
| one word or one moment is too loud | `film gain film.mp4 --between 63.8 64.1 --db -3 --out new.mp4` |
| the sound seems to switch off between sentences | `film room film.mp4 --out new.mp4` |

- **`patch` and `pause` copy the picture outside the change without encoding it**, from key frame to key frame, compare every
  packet of it with the old film, and fail instead of delivering a film that differs.
- **`patch` compares the page with the film on both sides of the stretch.** When the page has changed there too, it stops and
  says from where the two agree again. That is the stretch to give it.
- **`gain`, `room` and `pause` encode the sound once more**, so repair from the mix's own wav when it exists, and all at once.
- **`retime` moves every number of the file**: name with `--keep` the ones that are sizes, places or lengths. It lists the
  times that sat on words the new reading does not say.
- **A repair is for a film being finished.** The source changes with it, or the next whole render brings the defect back.

## Measuring before a reviewer

```sh
film check film.mp4 --script film.json --captions film.srt --page film.html --close brand.wav --cover cover.jpg --lang en --out check/
film legible film.html --clock clock.js          # while scenes are being drawn
film noise effects.wav                           # the effects alone, before the mix
film said Acme take-1.wav take-2.wav --script film.json --out acme.wav
python scripts/review.py take.wav lines.txt out/ # a narration alone, before it is accepted
```

- **`check` ends with an error while a finding stands.** A finding is fixed, or answered in one line to the reviewer: it is a
  measure, and a held joke or a label meant as texture may be right.
- **`legible` reads the page, not the picture of it**: size on a phone, the time each text can be read, joined when it is typed or
  counts. The words inside a screenshot cannot be read this way, so it lists the smallest letter each picture may hold.
- **`noise` is for an effects track with no voice**, whose consonants are noise too. It names stretches to hear on earphones.
- **`said` ranks, it does not judge.** The saying least like the others is where an ear starts; two sayings cannot be ranked.
  Give it the script: a word said wrong is the one the transcriber writes another way.

## Looking

```sh
film sheet film.html --clock clock.js --line hook,close --out lines.jpg    # each line as it starts, holds and ends
film sheet film-a.mp4 film-b.mp4 film-c.mp4 --last 6 --out closes.jpg      # one row per film: is the brand's close there?
film sheet film.mp4 --from 40 --to 46 --every 0.5 --out scene.jpg
film cover a.jpg b.jpg c.jpg --stamp 3:07 --out covers.jpg                 # large, small on dark and light, and what the stamp hides
film picks list.txt --title "..." --hint "..." --yes "..." --no "..." --none "..." --out picks.html
```

`picks` takes images, addresses or video ids and remembers the clicks; the person sends back the line at its foot. Its words
are given in that person's language.

## What they do not decide

The tone, the taste, whether an effect is right for its moment and whether a word sounds like the brand stay with an ear. Limits
live in `engine/qa-thresholds.mjs`, or beside the measure in the Python tools, each with the case it came from.

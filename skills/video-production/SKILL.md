---
name: video-production
version: 0.5.0
description: >-
  Produces videos that look and sound made for their subject: Reels, Shorts, paid ads, feature and news films, and long
  landscape YouTube tutorials with their thumbnail. A written treatment is chosen per film before any scene, the script
  is reviewed before any voice, one synthetic narration per cut plays whole while the scenes follow it, sound is designed
  per piece, and script-reviewer and video-reviewer judge it before a human. Use it WHENEVER a video, Reel, Short,
  anúncio, criativo, tutorial, "vídeo longo", vídeo de função or "capa do YouTube"/thumbnail is planned, scripted, voiced
  (TTS, locução, narração), scored, rendered, fixed or scheduled, or when a human says videos "saem todos iguais" or
  "parece template", the music "é a mesma", the voice is "sem energia", a word "trava", a scene "passou rápido" or the
  "capa está ruim", even when "video" is never said. Not for the words of the hook or offer (sales-copy) nor a web page
  (ui-ux).
---

# video-production

Two incidents made this. In an ad campaign, six films were rejected by ear, one defect at a time, and every defect
came from the pipeline: a narration cut into lines broke words and pushed sentences into each other; lines generated
apart sounded like different people; a body written for one hook was pasted under another. Later, with those defects
gone, the founder said every film looked and sounded the same, and a round of three openings in three different
languages showed why: the kit had been choosing the treatment for everyone. What is here is the order that stops both.

## Two rules under everything

**The film is designed for its subject.** Before any scene, voice or sound, the film has a written treatment: a tone
sentence, exactly one sound identity, a picture language, a voice delivery, and its pacing and caption form. A kit's
score, scenes and caption style are a library to borrow from, never a default. Read `references/treatment.md` before
the first scene of any film.

**The video adapts to the voice.** A synthetic voice reads a whole script better than any edit of it, so the
narration is generated once per cut, in one call, and played whole; nothing cuts, stretches or trims its pauses. The
pipeline only locates each line inside it and changes scene there. A scene that needs more time gets it from the
script (punctuation, the TTS's pause tags) or from its own timing. A fixed target duration is the same mistake in
disguise: the film lasts what its speech needs.

## The order

Before scripting any timing, caption, level, build, render, repair, contact sheet, cover or screen capture by hand, read
`references/tools.md`: the engine has a command for it, and for fixing one part of a finished film without rendering the
rest. **A film's folder holds only its own sources** (script, scenes, pictures, sound score, pinned voice), never a copy
of such a script: what the engine lacks is added to the engine.

A film over a minute, or a landscape tutorial, also follows `references/long-film.md`: read it before the script.

1. **Words first, from sales-copy.** The hook, the claim and the offer come from the sales-copy skill and the
   project's brand and message docs. Read sales-copy's short-video reference for the shape of the piece. A news, law
   or rule film is told by its effect on the viewer (does it affect me, what do I do), and its subject is checked
   against the profile's last two weeks in every format, not only against its films.
2. **Treatment, before anything is built.** Write the five lines and hold them against the project's last three
   films; when the direction is open, show the human two or three short openings of the same story in different
   languages and build the one they pick. Read `references/treatment.md`.
3. **Script per variant, as speech.** Write each cut as a person would say it, then read each variant whole, from
   its own hook to its close. The first sentence is the viewer's stake, not the tool. Read `references/script.md` while
   writing it.
4. **script-reviewer before any voice.** Dispatch the `script-reviewer` agent with every variant's full spoken text,
   the treatment and the project's brand rules. A line that did not change since its last approval is not sent again.
5. **Voice by ear, then narration.** Pick the voice and its delivery with the human from samples heard side by
   side, then generate one narration per cut. A slow, flat read is a defect to fix before any scene is drawn. Read
   `references/narration.md` before choosing a voice, writing a style or asking for another take. Before accepting a
   take, run `scripts/review.py` on it, and `film said` for each name that must sound right.
6. **Scenes follow the narration, and each line gets its own picture.** Cuts land where the voice changes line;
   captions follow its words; what a scene animates after a line happens inside the time the voice leaves and stays
   long enough to read. Before the first full render, run `film legible` on the page.
   A generated clip of a person (Veo or the like) is prompted only after reading `references/generated-clips.md`:
   a generation is scarce and the face, the gesture and the first frame are written, not hoped for.
7. **Sound for this film.** Cue sheet from the picture, the identity the treatment named, an arc that follows the
   argument. Read `references/sound.md` before writing any sound, and run `film noise` on the
   effects before mixing them.
8. **Frame 0 and the cover.** Read `references/frame-and-cover.md` before the first render that will be shown, and
   `references/youtube-thumbnail.md` before drawing the thumbnail of a landscape YouTube video, with its
   title beside it, written by `references/youtube-title.md`.
9. **video-reviewer before the human; the builder is never the judge.** Before calling it, run `film check` and clear or
   answer each finding. Dispatch the `video-reviewer` agent on each
   render with its script, the treatment and the strips of the project's recent films. Fix what it rejects, render,
   and send it again with its context kept. Only an approved render goes to the human, whose ear is the last word.
10. **Publish.** Read `references/publish.md` before the piece is scheduled: the AI label, the alt text, the cover
    in the platform's crops. Read `references/caption-and-comments.md` before writing the caption or title, choosing
    the film's ask or its comment word, or setting up the reply and the direct message that answer a comment.
11. **Keep what was approved, and what was learned.** Before regenerating anything an approved film depends on,
    copy the approved render aside. After the human's verdict, the project's kit gains the film's treatment line and,
    when a direction was praised or rejected, the reason in the human's own words.

## What a change costs

Any change to the spoken text, the voice or its delivery is a new narration for every cut that shares it. Say that
to the human before the change, with the price, and re-review every affected cut. A change to a scene, a caption or
the sound touches no voice and costs a render and a review.

## The engine and the kit

The engine ships with this skill, in `engine/`: run it as `node ~/.claude/skills/video-production/engine/film.mjs`.
`film run <film folder>` renders a declarative film (a `film.json` over the kit's scenes, with the shared score
unless the film carries its own). That path fits a film whose treatment the catalogue can carry. A film whose
treatment needs its own pictures or its own sound is a page film: `film new <folder> --page` starts it with a page and
a sound script of its own, over the kit's shared pieces, and `film build <folder>` makes the draft and the final. What
belongs to the project (scenes, brand, approved voices and deliveries, pronunciation, reference films and the history
the variety check reads) is the repo's kit, `video-kit/` in the nearest folder above the film: read its README before
starting, and `engine/README.md` for the film and kit contract. `scripts/review.py` reads only the rendered file and its script.

Revalidate when: a TTS model changes how it reads tags or styles, the engine stops narrating whole, a defect reaches
the human that neither reviewer would have caught, a human again says the films look alike, or a thumbnail is refused.

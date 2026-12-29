// A page film from its own sources: the narration sets the clock, the film's sound script and its page follow it, and the two are joined.
import { createHash } from "node:crypto";
import { copyFileSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import vm from "node:vm";
import { DRAFTS, kitAbove, kitFile } from "./kit.mjs";
import { loadJs } from "./look.mjs";
import { ENGINE } from "./mounts.mjs";
import { ff, renderPage, sizeOf } from "./page.mjs";
import { runPython, SINGLE_THREAD, workFolder } from "./setup.mjs";

// The short side of a draft: small enough to draw in half the time, large enough to read the words on it.
const DRAFT_SIDE = 720;
// The encoder overshoots the peaks it is given, and a player clips what passes full scale between the samples too.
const PEAKS = "aresample=192000,alimiter=limit=0.7:attack=2:release=40:level=false,aresample=48000";

function pageFilm(dir) {
  const file = path.join(dir, "film.json");
  if (!existsSync(file)) throw new Error(`${dir} has no film.json: "film new ${dir} --page" starts a page film`);
  const film = JSON.parse(readFileSync(file, "utf8"));
  if (!film.page) throw new Error(`${dir} declares no "page" in film.json: "film run ${dir}" builds a film of the kit's scenes`);
  return film;
}

/** The reading film.json pins, or the only one the film holds. */
function readingOf(dir, film) {
  if (film.narration) {
    if (!existsSync(path.join(dir, film.narration.file))) throw new Error(`the film's narration ${film.narration.file} is missing`);
    return film.narration;
  }
  const voice = path.join(dir, "voice"), takes = existsSync(voice) ? readdirSync(voice).filter(f => f.endsWith(".wav")) : [];
  if (!takes.length) throw new Error(`${dir} has no reading yet: "film run ${dir} --to voice" makes it from the lines of film.json`);
  if (takes.length > 1) throw new Error(`voice/ holds ${takes.join(", ")}: name the film's own in film.json as "narration": { "file": "voice/${takes[0]}" }`);
  return { file: `voice/${takes[0]}` };
}

/** The film's moments, read as the page reads them: after the clock, in the same scope. */
function readCues(dir, clockFile) {
  const file = path.join(dir, "cues.js");
  if (!existsSync(file)) return {};
  const scope = vm.createContext({});
  for (const script of [clockFile, file]) vm.runInContext(readFileSync(script, "utf8"), scope, { filename: script });
  if (vm.runInContext("typeof CUE", scope) !== "object") throw new Error("cues.js declares no CUE: the film's moments are one object of that name");
  return JSON.parse(vm.runInContext("JSON.stringify(CUE)", scope));
}

export async function build(dir, { final, soundOnly, name }) {
  const film = pageFilm(dir), take = readingOf(dir, film), kit = kitAbove(dir), work = workFolder(dir), inWork = file => path.join(work, file);
  const quality = final ? "final" : "draft", picture = inWork(`picture-${quality}.mp4`), drawnOn = `${picture}.times`;
  if (soundOnly && !existsSync(drawnOn)) throw new Error(`there is no ${quality} picture of ${dir} to keep: build it once without --sound-only`);
  const clockFile = path.join(dir, ".build", "clock.js"), voice = inWork("voice.wav"), mix = inWork("mix.wav"), sound = inWork("sound.wav"), captions = inWork("captions.srt");
  mkdirSync(path.dirname(clockFile), { recursive: true });
  // Whoever is at the machine keeps using it while the film is drawn.
  os.setPriority(10);

  const narration = path.join(dir, take.file), reading = createHash("sha256").update(readFileSync(narration)).digest("hex").slice(0, 16);
  const words = take.words ? path.join(dir, take.words) : inWork(`words-${reading}.json`);
  if (!existsSync(words)) console.log("listening to the narration, once for this reading");
  const waits = Object.entries(film.page.waits ?? {}).flatMap(([at, seconds]) => ["--wait", `${at}=${seconds}`]);
  const tool = (script, ...args) => console.log(runPython([path.join(ENGINE, script), ...args.map(String)]).trim());
  tool("clock.py", "clock", narration, "--script", path.join(dir, "film.json"), "--words", words, ...(kit?.lang ? ["--lang", kit.lang.split("-")[0]] : []), ...waits, "--tail", film.page.tail ?? 0, "--out", clockFile);
  const clock = loadJs(clockFile), times = JSON.stringify([reading, clock.duration, clock.waits]);
  if (soundOnly && readFileSync(drawnOn, "utf8") !== times) throw new Error(`the voice moved since the ${quality} picture was drawn, and the two would part: build without --sound-only`);
  tool("clock.py", "captions", clockFile, captions);
  tool("voicetrack.py", narration, "--clock", clockFile, "--out", voice);

  const given = inWork("sound.json"), kitSound = kit?.page?.sound ? [kitFile(kit, kit.page.sound)] : [];
  writeFileSync(given, JSON.stringify({ clock, cue: readCues(dir, clockFile), voice, out: mix }));
  rmSync(mix, { force: true });
  process.stdout.write(runPython(["sound.py"], { cwd: dir, env: { ...SINGLE_THREAD, FILM_SOUND: given, PYTHONPATH: [ENGINE, ...kitSound].join(path.delimiter), PYTHONDONTWRITEBYTECODE: "1" } }));
  if (!existsSync(mix)) throw new Error("sound.py ended without writing its OUT");
  ff(["-i", mix, "-af", PEAKS, sound]);

  if (!soundOnly) {
    const size = sizeOf(film.page.size), scale = final ? 1 : Math.min(1, DRAFT_SIDE / Math.min(size.width, size.height));
    rmSync(drawnOn, { force: true });
    await renderPage({ target: path.join(dir, "film.html"), out: picture, to: clock.duration, size, scale });
    writeFileSync(drawnOn, times);
  }
  const drafts = path.resolve(dir, kit?.page?.drafts ?? DRAFTS), out = path.join(drafts, name ?? `${film.page.name ?? path.basename(path.resolve(dir))}-${quality}`);
  mkdirSync(drafts, { recursive: true });
  ff(["-i", picture, "-i", sound, "-map", "0:v", "-map", "1:a", "-c:v", "copy", "-c:a", "aac", "-b:a", "192k", "-shortest", "-movflags", "+faststart", `${out}.mp4`]);
  copyFileSync(captions, `${out}.srt`);
  console.log(`${out}.mp4 and .srt: ${clock.duration} s\nthe parts it was made of: ${work}`);
}

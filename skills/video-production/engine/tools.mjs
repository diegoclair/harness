// The verbs that work on files, for any film however it was built: each names its script or its function.
import { spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import path from "node:path";
import { ENGINE } from "./mounts.mjs";
import { PYTHON } from "./setup.mjs";

const SCRIPTS = { words: "clock.py", clock: "clock.py", captions: "clock.py", retime: "clock.py", room: "mixfix.py", gain: "mixfix.py", voice: "voicetrack.py", noise: "noise.py", said: "said.py" };
const OWN_VERB = new Set(["clock.py", "mixfix.py"]);
const MODULES = {
  render: ["./page.mjs", "render", "RENDER_HELP"], patch: ["./splice.mjs", "patch", "PATCH_HELP"], pause: ["./splice.mjs", "pause", "PAUSE_HELP"],
  sheet: ["./look.mjs", "sheet", "SHEET_HELP"], cover: ["./look.mjs", "cover", "COVER_HELP"], picks: ["./look.mjs", "picks", "PICKS_HELP"], storyboard: ["./look.mjs", "storyboard", "STORYBOARD_HELP"],
  art: ["./art.mjs", "art", "ART_HELP"], legible: ["./legible.mjs", "legible", "LEGIBLE_HELP"], check: ["./check.mjs", "check", "CHECK_HELP"],
};

export const TOOLS_USAGE = `
on any film or page, from any folder; "film <tool> --help" says the rest
build    film words <audio...> --out words.json                  when each word is heard
         film clock <narration> --script film.json --out clock.js [--wait line=1.4]   every word on the film's time
         film captions <clock> <out.srt>                         captions in the script's words
         film voice <narration> --clock clock.js --out voice.wav the reading on that time, its lines at one level
         film render <page.html> <out.mp4> --to 60               a page that answers window.render(seconds)
         film art <cover.html...> --out folder [--stamp 3:07]    still pages as pictures, each cover from its own HTML file
         film storyboard <board.json> --out board.html           pictures and their words, before any scene is built
repair   film retime <timing.js> --old words.json --new words2.json --out timing.js   hand-written times, on a new reading
         film patch <film.mp4> <page.html> --from 40 --to 46 --out new.mp4            draw one stretch again, copy the rest
         film pause <film.mp4> --between 63 66 --cut 1.2 --out new.mp4                shorten one rest
         film gain <film.mp4> --between 63 64 --db -3 --out new.mp4                   one stretch or word, louder or quieter
         film room <film.mp4> --out new.mp4                      no rest falls into nothing
measure  film check <film.mp4> --script film.json --out folder   everything that needs no opinion, before a reviewer
         film legible <page.html> --clock clock.js               text too small, or gone too soon, on a phone
         film noise <effects.wav>                                what sounds like a broken headphone
         film said <word> <audio...>                             one word everywhere it is said, and the odd one
look     film sheet <film...> --at 1,5,9 | --clock | --every | --last --out sheet.jpg
         film cover <cover.jpg...> --stamp 3:07 --out sheet.jpg  covers at the size they are seen
         film picks <images or video ids...> --out page.html     a person clicks the ones they like`;

export const isTool = verb => [SCRIPTS, MODULES].some(set => Object.hasOwn(set, verb ?? ""));

export async function runTool(verb, argv) {
  if (verb in MODULES) {
    const [file, name, help] = MODULES[verb], module = await import(file);
    if (!argv.length || argv.includes("--help") || argv.includes("-h")) return console.log(module[help]);
    return module[name](argv);
  }
  if (!existsSync(PYTHON)) throw new Error(`run "film setup" once on this machine`);
  const script = SCRIPTS[verb], r = spawnSync(PYTHON, [path.join(ENGINE, script), ...(OWN_VERB.has(script) ? [verb] : []), ...(argv.length ? argv : ["--help"])], { stdio: "inherit" });
  if (r.error) throw r.error;
  process.exitCode = r.status ?? 1;
}

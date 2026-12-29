// A film that is a page: anything that answers window.ready and window.render(seconds), opened from its file or its address.
import { spawn, spawnSync } from "node:child_process";
import { existsSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { parseArgs } from "node:util";
import { openUrl } from "./lib.mjs";
import { inTurn } from "./turn.mjs";

export const ARGS = ["--allow-file-access-from-files", "--force-color-profile=srgb", "--font-render-hinting=none"];
const JPEG = { type: "jpeg", quality: 95 };
// What a page film is encoded with, and what a patch of it has to match to be joined without encoding the rest.
const X264 = ["-c:v", "libx264", "-preset", "medium", "-crf", "17", "-pix_fmt", "yuv420p"];

export const isPage = target => /^https?:/.test(target) || /\.html?($|[?#])/.test(target);

export function sizeOf(text = "1920x1080") {
  const m = /^(\d+)x(\d+)$/.exec(text);
  if (!m) throw new Error(`a size is written 1920x1080, got ${text}`);
  return { width: +m[1], height: +m[2] };
}

export async function openPage(target, viewport, scale) {
  const [file, tail = ""] = target.split(/(?=[?#])/);
  if (!/^https?:/.test(target) && !existsSync(file)) throw new Error(`no page at ${file}`);
  const film = await openUrl(/^https?:/.test(target) ? target : pathToFileURL(path.resolve(file)).href + tail, { viewport, scale, args: ARGS });
  if (await film.page.evaluate(() => typeof window.render !== "function")) {
    film.lost.length = 0;
    await film.close();
    throw new Error(`${target} has no window.render(seconds): it is not a film page`);
  }
  if (film.lost.length) await film.close();
  return film;
}

// A browser on a crowded machine can stop drawing without an error, and a render would then wait for ever.
const STUCK_SEC = 60;

// A machine starting several browsers at once makes one fail a picture it takes a moment later, and a frame is the same whenever it is drawn.
const takePicture = (page, options) => page.screenshot(options).catch(async e => {
  if (!/Unable to capture screenshot/.test(e.message)) throw e;
  await page.waitForTimeout(500);
  return page.screenshot(options);
});

export async function shoot(page, t, options = JPEG) {
  let timer;
  const stuck = new Promise((_, no) => { timer = setTimeout(() => no(new Error(`the browser stopped drawing at ${t.toFixed(2)} s: run the same command again`)), STUCK_SEC * 1000); });
  try {
    return await Promise.race([page.evaluate(t => window.render(t), t).then(() => takePicture(page, options)), stuck]);
  } finally {
    clearTimeout(timer);
  }
}

export function ff(args, input) {
  const r = spawnSync("ffmpeg", ["-y", "-loglevel", "error", ...args], { input, maxBuffer: 1 << 30 });
  if (r.status) throw new Error(`ffmpeg: ${r.stderr.toString().trim().slice(-600)}`);
  return r.stdout;
}

export function probe(file, entries, stream = "v:0") {
  const r = spawnSync("ffprobe", ["-v", "error", "-select_streams", stream, "-show_entries", entries, "-of", "json", file], { encoding: "utf8", maxBuffer: 1 << 28 });
  if (r.status) throw new Error(`cannot read ${file}: ${r.stderr.trim()}`);
  return JSON.parse(r.stdout);
}

// The sound may outlast the picture by some milliseconds, and there is no frame to show there.
export const durationOf = file => +(probe(file, "stream=duration").streams[0]?.duration ?? probe(file, "format=duration").format.duration);

export const write = (stream, data) => (stream.write(data) ? null : new Promise(done => stream.once("drain", done)));

export const ended = child => new Promise((done, no) => { child.on("error", no); child.on("close", code => (code ? no(new Error(`ffmpeg ended with ${code}`)) : done())); });

async function drawStretch({ target, size, scale, fps }, from, to, out) {
  const { page, close } = await openPage(target, size, scale);
  const enc = spawn("ffmpeg", ["-y", "-loglevel", "error", "-f", "image2pipe", "-framerate", String(fps), "-c:v", "mjpeg", "-i", "-", ...X264, out], { stdio: ["pipe", "inherit", "inherit"] });
  const done = ended(enc);
  for (let i = from; i < to; i++) await write(enc.stdin, await shoot(page, i / fps));
  enc.stdin.end();
  await done;
  await close();
}

export async function renderPage({ target, out, from = 0, to, size, scale, fps = 30, workers = 4, audio }) {
  const a = Math.round(from * fps), n = Math.round(to * fps) - a;
  if (!(n > 0)) throw new Error("nothing to draw: --to is the second the film ends at");
  // Several pages draw at once, each its own stretch of the timeline.
  const crew = Math.max(1, Math.min(workers, Math.ceil(n / fps))), at = i => a + Math.round((n * i) / crew);
  const parts = Array.from({ length: crew }, (_, i) => `${out}.${i}.part.mp4`), list = `${out}.parts.txt`;
  try {
    await inTurn(() => Promise.all(parts.map((file, i) => drawStretch({ target, size, scale, fps }, at(i), at(i + 1), file))));
    writeFileSync(list, parts.map(f => `file '${path.resolve(f)}'`).join("\n"));
    ff(["-f", "concat", "-safe", "0", "-i", list, ...(audio ? ["-i", audio, "-map", "0:v", "-map", "1:a", "-c:a", "aac", "-b:a", "192k", "-shortest"] : []), "-c:v", "copy", "-movflags", "+faststart", out]);
  } finally {
    for (const f of [...parts, list]) rmSync(f, { force: true });
  }
  return n;
}

export const RENDER_HELP = `film render <page.html> <out.mp4> --to <seconds> [--from s] [--audio mix.wav] [--size 1920x1080] [--fps 30] [--workers 4]
draws a page film, several stretches at once, and joins its sound`;

export async function render(argv) {
  const { values: v, positionals: [target, out] } = parseArgs({ args: argv, allowPositionals: true, options: { from: { type: "string" }, to: { type: "string" }, audio: { type: "string" }, size: { type: "string" }, fps: { type: "string" }, workers: { type: "string" } } });
  if (!out || !v.to) throw new Error(RENDER_HELP);
  const n = await renderPage({ target, out, from: +(v.from ?? 0), to: +v.to, size: sizeOf(v.size), fps: +(v.fps ?? 30), workers: +(v.workers ?? 4), audio: v.audio });
  console.log(`${out}: ${n} frames`);
}

// Changes a stretch of a finished film and joins it back: the rest of the picture is copied packet by packet, never encoded again.
import { spawn, spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";
import { parseArgs } from "node:util";
import { ENGINE } from "./mounts.mjs";
import { ended, ff, openPage, probe, shoot, write } from "./page.mjs";
import { PYTHON } from "./setup.mjs";

// Mean luma steps, 0 to 255, between the film and the page on the frame beside a join; two drawings of one frame stay well under it.
const SAME_FRAME = 1.5;
// Half seconds walked outward, from a join that would jump, looking for one that would not.
const SEARCH = 20;
// What the joined stretch has to share with the film's own encoder; the rest of its options do not reach the decoder.
const PASSED = ["cabac", "ref", "deblock", "me", "subme", "trellis", "8x8dct", "bframes", "b_pyramid", "b_adapt", "weightb", "weightp", "rc_lookahead", "keyint", "crf"];

function describe(file) {
  const s = probe(file, "stream=width,height,pix_fmt,r_frame_rate,codec_name,sample_aspect_ratio,color_range,color_space,color_transfer,color_primaries,nb_frames").streams[0];
  const [p, q] = s.r_frame_rate.split("/").map(Number), fps = p / q;
  if (s.codec_name !== "h264") throw new Error(`${file} is ${s.codec_name}: only an H.264 film can be joined without encoding it whole`);
  const keys = probe(file, "packet=pts_time,flags").packets.filter(k => k.flags.startsWith("K")).map(k => Math.round(+k.pts_time * fps)).sort((a, b) => a - b);
  const settings = /x264 - core[^]*?options: ([^\0\x80]*)/.exec(readHead(file))?.[1];
  if (!settings) throw new Error(`${file} does not say how it was encoded: render it whole`);
  const options = Object.fromEntries(settings.trim().split(/\s+/).map(o => o.split("=")));
  if (!options.crf) throw new Error(`${file} was not encoded by quality (crf): render it whole`);
  return { ...s, fps, rate: s.r_frame_rate, frames: +s.nb_frames, keys, options };
}

// The encoder writes its settings into the first picture packet.
const readHead = file => spawnSync("ffmpeg", ["-v", "error", "-i", file, "-map", "0:v", "-frames:v", "1", "-c", "copy", "-bsf:v", "h264_mp4toannexb", "-f", "h264", "-"], { encoding: "latin1", maxBuffer: 1 << 28 }).stdout;

function encoder(film, out) {
  const known = PASSED.filter(k => film.options[k] !== undefined).map(k => `${k.replace("_", "-")}=${film.options[k].replace(/:/g, "\\:")}`);
  const colour = [["-color_range", film.color_range], ["-colorspace", film.color_space], ["-color_trc", film.color_transfer], ["-color_primaries", film.color_primaries]].filter(([, v]) => v && v !== "unknown").flat();
  const shape = /^[1-9]\d*:[1-9]/.test(film.sample_aspect_ratio ?? "") ? ["-vf", `setsar=${film.sample_aspect_ratio.replace(":", "/")}`] : [];
  return spawn("ffmpeg", ["-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", film.pix_fmt, "-s", `${film.width}x${film.height}`, "-framerate", film.rate, "-i", "-", ...shape,
    "-c:v", "libx264", "-crf", film.options.crf, "-x264-params", known.join(":"), "-pix_fmt", film.pix_fmt, ...colour, "-video_track_timescale", "15360", out], { stdio: ["pipe", "inherit", "inherit"] });
}

const frameBytes = film => (film.width * film.height * 3) / 2;
const readFrames = (file, film, from, count) => ff(["-ss", String(Math.max(0, (from - 0.5) / film.fps)), "-i", file, "-frames:v", String(count), "-fps_mode", "passthrough", "-f", "rawvideo", "-pix_fmt", film.pix_fmt, "-"]);

// Old frames pass through in small lots, so a long stretch between key frames never fills the memory.
async function passFrames(file, film, from, to, sink) {
  for (let i = from; i < to; i += 60) {
    const n = Math.min(60, to - i), raw = readFrames(file, film, i, n);
    if (raw.length !== n * frameBytes(film)) throw new Error(`${file} ended before frame ${i + n}`);
    await write(sink, raw);
  }
}

const jpegToRaw = (jpeg, film) => ff(["-f", "mjpeg", "-i", "-", "-frames:v", "1", "-s", `${film.width}x${film.height}`, "-f", "rawvideo", "-pix_fmt", film.pix_fmt, "-"], jpeg);

function lumaDiff(a, b, film) {
  let sum = 0;
  const n = film.width * film.height;
  for (let i = 0; i < n; i += 3) sum += Math.abs(a[i] - b[i]);
  return sum / (n / 3);
}

function packets(file) {
  return ff(["-i", file, "-map", "0:v", "-c", "copy", "-bsf:v", "h264_mp4toannexb", "-f", "framemd5", "-"]).toString().split("\n").filter(l => l && !l.startsWith("#")).map(l => l.split(",").at(-1).trim());
}

const headers = file => spawnSync("ffprobe", ["-v", "error", "-select_streams", "v:0", "-show_data_hash", "md5", "-show_entries", "stream=extradata_hash", "-of", "csv=p=0", file], { encoding: "utf8" }).stdout.match(/[0-9a-f]{32}/)?.[0];

/** Frames before `from` and from `resume` on are the film's own; `draw(sink)` writes what goes between them. */
export async function splice({ film: file, out, from, resume, draw, sound }) {
  const film = describe(file);
  if (from < 0 || resume > film.frames || resume < from) throw new Error(`the film has ${film.frames} frames, asked for ${from} to ${resume}`);
  const open = film.keys.filter(k => k <= from).at(-1) ?? 0, close = film.keys.find(k => k >= resume) ?? film.frames;
  const work = mkdtempSync(path.join(path.dirname(path.resolve(out)), ".splice-"));
  try {
    const cuts = [open, close].filter(k => k > 0 && k < film.frames);
    if (cuts.length) ff(["-i", file, "-map", "0:v", "-c", "copy", "-f", "segment", "-segment_frames", [...new Set(cuts)].join(","), "-segment_format", "mp4", "-reset_timestamps", "1", path.join(work, "old%d.mp4")]);
    const middle = path.join(work, "new.mp4"), enc = encoder(film, middle), done = ended(enc);
    await passFrames(file, film, open, from, enc.stdin);
    await draw(enc.stdin, film);
    await passFrames(file, film, resume, close, enc.stdin);
    enc.stdin.end();
    await done;
    if (headers(middle) !== headers(file)) throw new Error("the new stretch cannot share the film's stream headers: render the film whole");
    const head = open > 0 ? [path.join(work, "old0.mp4")] : [];
    const tail = close < film.frames ? [path.join(work, `old${cuts.length === 1 || open === close ? 1 : 2}.mp4`)] : [];
    writeFileSync(path.join(work, "list.txt"), [...head, middle, ...tail].map(f => `file '${f}'`).join("\n"));
    const from2 = sound ?? file, copy = !sound;
    ff(["-f", "concat", "-safe", "0", "-i", path.join(work, "list.txt"), "-i", from2, "-map", "0:v", "-map", "1:a?", "-c:v", "copy", ...(copy ? ["-c:a", "copy"] : ["-c:a", "aac", "-b:a", "192k"]), "-movflags", "+faststart", out]);
    const was = packets(file), is = packets(out), kept = was.length - close;
    const same = was.slice(0, open).every((p, i) => p === is[i]) && was.slice(close).every((p, i) => p === is[is.length - kept + i]);
    if (!same) throw new Error("the film outside the stretch came out different: nothing was repaired, render it whole");
    const at = k => (k / film.fps).toFixed(2);
    console.log(`copied untouched: 0 to ${at(open)} s and ${at(close)} s to the end, ${open + kept} of ${film.frames} frames, every packet compared`);
    console.log(`encoded again: ${at(open)} to ${at(close)} s of the old film, the nearest key frames around the change`);
    return { film, open, close };
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}

export const PATCH_HELP = `film patch <film.mp4> <page.html> --from s --to s --out new.mp4 [--shift s] [--sound mix.wav]
draws only that stretch of the page again and joins it to the film
--from, --to  the stretch, on the page's clock as it is now
--shift       how much later (or, negative, earlier) everything after the stretch now comes; the film's sound then has to be given again
--sound       the film's new sound; without it the old one is copied`;

export async function patch(argv) {
  const { values: v, positionals: [file, target] } = parseArgs({ args: argv.map(a => (/^-[\d.]/.test(a) ? ` ${a}` : a)), allowPositionals: true, options: { from: { type: "string" }, to: { type: "string" }, out: { type: "string" }, shift: { type: "string" }, sound: { type: "string" }, force: { type: "boolean" } } });
  if (!target || !v.from || !v.to || !v.out) throw new Error(PATCH_HELP);
  const shift = +(v.shift ?? 0);
  if (shift && !v.sound) throw new Error("the picture moves, so the sound has to be the one of the new clock: give it with --sound");
  const film = describe(file), from = Math.round(+v.from * film.fps), to = Math.round(+v.to * film.fps), resume = to - Math.round(shift * film.fps);
  const { page, close } = await openPage(target, { width: film.width, height: film.height });
  const apart = async (mine, theirs) => lumaDiff(jpegToRaw(await shoot(page, mine / film.fps), film), readFrames(file, film, theirs, 1), film);
  for (const [mine, theirs, side, step] of [[from - 1, from - 1, "before", -1], [to, resume, "after", 1]]) {
    if (theirs < 0 || theirs >= film.frames) continue;
    const d = await apart(mine, theirs);
    console.log(`the frame ${side} the stretch differs from the page by ${d.toFixed(2)} luma steps`);
    if (d <= SAME_FRAME || v.force) continue;
    let agree = null;
    for (let k = 1; k <= SEARCH && agree === null; k++) {
      const off = step * Math.round((k * film.fps) / 2);
      if (theirs + off < 0 || theirs + off >= film.frames) break;
      if (await apart(mine + off, theirs + off) <= SAME_FRAME) agree = (mine + off + (step < 0 ? 1 : 0)) / film.fps;
    }
    await close();
    throw new Error(`the page has also changed ${side} the stretch, and the join would jump: ${agree === null ? `they do not agree again within ${SEARCH / 2} s, so check ${side === "after" ? "--shift" : "that this page is that film's"}` : `they agree again with ${side === "after" ? "--to" : "--from"} ${agree.toFixed(2)}`}`);
  }
  await splice({ film: file, out: v.out, from, resume, sound: v.sound, draw: async (sink, film) => { for (let i = from; i < to; i++) await write(sink, jpegToRaw(await shoot(page, i / film.fps), film)); } });
  await close();
  console.log(`${v.out}: ${to - from} frames drawn`);
}

export const PAUSE_HELP = `film pause <film.mp4 | sound.wav> --between s s --cut s --out new [--captions in.srt out.srt]
takes seconds out of one rest that is too long and brings everything after it closer
the cut falls inside the stretch where the sound is lowest and the picture jumps least`;

export async function pause(argv) {
  const at = argv.indexOf("--between"), caps = argv.indexOf("--captions");
  const pair = i => (i < 0 ? [] : argv.slice(i + 1, i + 3));
  const [a, b] = pair(at), [subs, subsOut] = pair(caps);
  const rest = argv.filter((_, i) => !(at >= 0 && i >= at && i <= at + 2) && !(caps >= 0 && i >= caps && i <= caps + 2));
  const { values: v, positionals: [file] } = parseArgs({ args: rest, allowPositionals: true, options: { cut: { type: "string" }, out: { type: "string" } } });
  if (!file || !b || !v.cut || !v.out || (caps >= 0 && !subsOut)) throw new Error(PAUSE_HELP);
  const picture = !!probe(file, "stream=index").streams.length, sound = picture ? `${v.out}.sound.wav` : v.out;
  const r = spawnSync(PYTHON, [path.join(ENGINE, "mixfix.py"), "pause", file, "--between", a, b, "--cut", v.cut, "--sound", sound], { encoding: "utf8" });
  if (r.error) throw new Error('run "film setup" once on this machine');
  if (r.status) throw new Error(r.stderr.trim().split("\n").at(-1));
  const plan = JSON.parse(r.stdout), gone = (plan.to - plan.from) / plan.fps, start = plan.from / plan.fps;
  try {
    if (picture) await splice({ film: file, out: v.out, from: plan.from, resume: plan.to, sound, draw: async () => {} });
  } finally {
    if (picture) rmSync(sound, { force: true });
  }
  if (subs) writeFileSync(subsOut, shiftCaptions(readFileSync(subs, "utf8"), start, gone));
  console.log(`${v.out}: ${gone.toFixed(3)} s left at ${start.toFixed(2)} s, where the sound is at ${plan.sound} dB${picture ? ` and the picture jumps ${plan.jump} luma steps` : ""}`);
  if (picture && plan.jump > SAME_FRAME) console.log("the jump may be seen: look at the join, or shorten the wait in the film's clock and use film patch");
}

export function shiftCaptions(text, start, gone) {
  const read = s => { const [h, m, x] = s.replace(",", ".").split(":"); return +h * 3600 + +m * 60 + +x; };
  const show = s => new Date(Math.round(s * 1000)).toISOString().slice(11, 23).replace(".", ",");
  const move = s => (s <= start ? s : Math.max(start, s - gone));
  return text.replace(/([\d:,.]+) --> ([\d:,.]+)/g, (_, a, b) => `${show(move(read(a)))} --> ${show(move(read(b)))}`);
}

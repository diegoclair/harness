// The measurable half of a review, run before a reviewer or a person is asked to look.
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { parseArgs } from "node:util";
import { judge, measure, report } from "./legible.mjs";
import { clock, coverSheet } from "./look.mjs";
import { ENGINE } from "./mounts.mjs";
import { durationOf, sizeOf } from "./page.mjs";
import { PYTHON } from "./setup.mjs";

// A close begins in the last seconds; a brand sound heard earlier is the opening.
const CLOSE_SEC = 12;
// What a machine hears and only a person can settle: it is listed, and never holds a film back.
const FOR_THE_EAR = new Set(["transcript", "slow-read", "unheard-line"]);

export const CHECK_HELP = `film check <film.mp4> --script film.json|lines.txt --out folder [...]
runs every check that needs no opinion, prints one list with times, and ends with an error while a finding stands
always: words, pauses, pace, pitch and level per line, rests that fall silent, peak, the last frame's centring
--captions film.srt       order, length and wording of the captions
--page film.html          text size on a phone and time to read it    [--size 1920x1080]
--close brand.wav         the brand's closing sound plays in the last ${CLOSE_SEC} seconds
--cover cover.jpg         size, and the sheet with the duration stamp
--lang pt                 the spoken language`;

const python = (args, env = {}) => {
  const r = spawnSync(PYTHON, args, { encoding: "utf8", env: { ...process.env, ...env }, maxBuffer: 1 << 28 });
  if (r.error) throw new Error(`${r.error.message}: run "film setup" once on this machine`);
  if (r.status) throw new Error(r.stderr.trim().split("\n").slice(-3).join("\n"));
  return r.stdout;
};

export function spokenLines(file) {
  if (!file.endsWith(".json")) return readFileSync(file, "utf8");
  return JSON.parse(readFileSync(file, "utf8")).lines.map(l => l.text.replace(/<[^>]*>/g, " ").replace(/[[\]|]/g, " ").replace(/\s+/g, " ").trim()).join("\n");
}

export async function check(argv) {
  const { values: v, positionals: [film] } = parseArgs({ args: argv, allowPositionals: true, options: Object.fromEntries(["script", "out", "captions", "page", "size", "close", "cover", "lang"].map(k => [k, { type: "string" }])) });
  if (!film || !v.script || !v.out) throw new Error(CHECK_HELP);
  mkdirSync(v.out, { recursive: true });
  const lines = path.join(v.out, "lines.txt"), length = durationOf(film), found = [], add = (kind, at, text) => found.push({ kind, at, text });
  writeFileSync(lines, `${spokenLines(v.script)}\n`);
  python([path.join(ENGINE, "..", "scripts", "review.py"), film, lines, v.out], v.lang ? { REVIEW_LANG: v.lang } : {});
  const review = JSON.parse(readFileSync(path.join(v.out, "review.json"), "utf8"));
  for (const f of review.findings) add(f.kind, f.at, f.text);
  if (v.captions) for (const [at, text] of JSON.parse(python([path.join(ENGINE, "clock.py"), "srt", v.captions, "--script", v.script, "--length", String(length)]))) add("captions", at, text);
  if (v.close) {
    const plays = JSON.parse(python([path.join(ENGINE, "media.py"), "find", v.close, film]));
    if (!plays.some(p => p.at > length - CLOSE_SEC)) add("close", length, `the brand's closing sound does not play at the end${plays.length ? `, only at ${plays.map(p => clock(p.at)).join(", ")}` : ""}`);
  }
  if (v.page) {
    const seen = await measure(v.page, { size: sizeOf(v.size), to: length }), { small, brief } = judge(seen.texts);
    writeFileSync(path.join(v.out, "legible.txt"), `${report(seen, true).text}\n`);
    for (const l of small) add("small-text", l.from, `${l.pt.toFixed(1)} pt on a phone: ${l.text}`);
    for (const l of brief) add("brief-text", l.from, `${l.seconds.toFixed(1)} s on screen, needs ${l.need.toFixed(1)}: ${l.text}`);
  }
  if (v.cover) for (const c of await coverSheet([v.cover], path.join(v.out, "cover.jpg"), clock(length).split(".")[0])) if (c.bad) add("cover", 0, c.text);
  found.sort((a, b) => a.at - b.at);
  writeFileSync(path.join(v.out, "check.json"), JSON.stringify(found, null, 1));
  const stands = found.filter(f => !FOR_THE_EAR.has(f.kind)), ear = Object.values(Object.groupBy(found.filter(f => FOR_THE_EAR.has(f.kind)), f => f.text.split(", heard")[0]));
  for (const f of stands) console.log(`${clock(f.at).padStart(8)}  ${f.kind.padEnd(12)} ${f.text}`);
  if (ear.length) console.log("for the ear, a name or a figure is often only misheard:");
  for (const [f, ...again] of ear) console.log(`${clock(f.at).padStart(8)}  ${f.text.replace(/ \([^()]*confirm by ear\)$/, "")}${again.length ? `, and at ${again.map(x => clock(x.at)).join(", ")}` : ""}`);
  const left = [!v.captions && "captions", !v.page && "text size and time", !v.close && "brand close", !v.cover && "cover"].filter(Boolean);
  console.log(`${stands.length} findings, ${review.loudness_lufs} LUFS, peak ${review.true_peak_dbtp} dBTP${left.length ? `; not checked: ${left.join(", ")}` : ""}. Frames to look at: ${path.join(v.out, "grid.png")}`);
  if (stands.length) process.exitCode = 1;
}

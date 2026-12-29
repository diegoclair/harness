import test from "node:test";
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { ENGINE } from "./mounts.mjs";
import { glanceSeconds, judge, lifetimes, pointsPerPixel } from "./legible.mjs";
import { sizeOf } from "./page.mjs";
import { shiftCaptions } from "./splice.mjs";

const FILM = path.join(ENGINE, "film.mjs");
const temp = () => mkdtempSync(path.join(os.tmpdir(), "film-tools-"));
const film = (...args) => spawnSync(process.execPath, [FILM, ...args.map(String)], { encoding: "utf8", cwd: temp() });
const frames = file => execFileSync("ffmpeg", ["-v", "error", "-i", file, "-map", "0:v", "-f", "framemd5", "-"], { encoding: "utf8" }).split("\n").filter(l => l && !l.startsWith("#")).map(l => l.split(",").at(-1).trim());
const SIZE = "320x180";

/** A page film: a bar that travels, and one word whose size and stay the test chooses. */
function page(dir, name, { colour = "#36c", px = 40, stay = [0, 99] } = {}) {
  const file = path.join(dir, name);
  writeFileSync(file, `<!doctype html><body style="margin:0;background:#eee;overflow:hidden"><i style="position:absolute;width:40px;height:40px"></i><p style="position:absolute;top:60px;font:${px}px sans-serif">Hello there</p>
<script>window.ready=Promise.resolve();window.render=t=>{const i=document.querySelector("i");i.style.left=(t*30%280)+"px";i.style.background=t>=2&&t<3?"${colour}":"#36c";document.querySelector("p").style.opacity=t>=${stay[0]}&&t<${stay[1]}?1:0}</script>`);
  return file;
}

test("a patched stretch is new and every other frame of the film is the old one, bit for bit", () => {
  const dir = temp(), old = path.join(dir, "old.mp4"), out = path.join(dir, "new.mp4");
  assert.equal(film("render", page(dir, "a.html"), old, "--to", 12, "--size", SIZE, "--workers", 1).status, 0);
  // Key frames near the change, so there is an untouched head and tail to compare.
  const keyed = path.join(dir, "keyed.mp4");
  execFileSync("ffmpeg", ["-v", "error", "-y", "-i", old, "-c:v", "libx264", "-preset", "medium", "-crf", "17", "-g", "30", keyed]);
  const red = page(dir, "b.html", { colour: "#c00" }), r = film("patch", keyed, red, "--from", 2, "--to", 3, "--out", out);
  assert.equal(r.status, 0, r.stderr);
  const was = frames(keyed), is = frames(out);
  assert.equal(is.length, was.length);
  assert.deepEqual(is.slice(0, 60), was.slice(0, 60));
  assert.deepEqual(is.slice(90), was.slice(90));
  assert.notDeepEqual(is.slice(60, 90), was.slice(60, 90));
});

test("a patch that would jump at its edge is refused, and says where it would not", () => {
  const dir = temp(), old = path.join(dir, "old.mp4");
  const drawn = film("render", page(dir, "a.html"), old, "--to", 6, "--size", SIZE, "--workers", 1);
  assert.equal(drawn.status, 0, drawn.stderr);
  const r = film("patch", old, page(dir, "b.html", { colour: "#000" }), "--from", 1, "--to", 2.2, "--out", path.join(dir, "new.mp4"));
  assert.equal(r.status, 1);
  assert.match(r.stderr, /agree again with --to 3\.\d+/);
});

test("captions after a shortened rest come closer and the ones before stay", () => {
  const srt = "1\n00:00:01,000 --> 00:00:02,000\nA\n\n2\n00:00:05,500 --> 00:01:00,250\nB\n";
  assert.equal(shiftCaptions(srt, 3, 1.25), "1\n00:00:01,000 --> 00:00:02,000\nA\n\n2\n00:00:04,250 --> 00:00:59,000\nB\n");
});

test("a text too small or gone too soon on a phone is named", () => {
  const dir = temp(), run = options => film("legible", page(dir, "p.html", options), "--to", 3, "--size", "1920x1080").stdout;
  assert.match(run({ px: 60, stay: [0.5, 2.5] }), /0 under 9 pt[^]*0 gone before/);
  assert.match(run({ px: 20, stay: [0.5, 2.5] }), /1 under 9 pt[^]*7\.2 pt[^]*Hello there/);
  assert.match(run({ px: 60, stay: [1, 1.4] }), /1 gone before[^]*0\.4 s of 0\.8/);
});

test("a word typed letter by letter, or a figure that counts, is one text", () => {
  const at = (...rows) => rows.map((text, i) => ({ t: i / 10, texts: text ? [{ text, px: 40 }] : [] }));
  assert.deepEqual(lifetimes(at("He", "Hell", "Hello", "Hello"), 0.1).map(l => l.text), ["Hello"]);
  assert.equal(lifetimes(at("R$ 1", "R$ 20", "R$ 300"), 0.1).length, 1);
  assert.equal(lifetimes(at("One", null, "Two"), 0.1).length, 2);
});

test("a text cut by the measure's own edge is not called brief", () => {
  const texts = [{ text: "a b", seconds: 0.3, need: glanceSeconds("a b"), pt: 20, cut: true }, { text: "c d", seconds: 0.3, need: glanceSeconds("c d"), pt: 20, cut: false }];
  assert.deepEqual(judge(texts).brief.map(l => l.text), ["c d"]);
});

test("a film is read on the phone's width, upright or lying down", () => {
  assert.equal(pointsPerPixel(sizeOf("1080x1920")), 390 / 1080);
  assert.equal(pointsPerPixel(sizeOf("1920x1080")), 390 / 1080);
});

test("a page to pick from keeps what it was given, whatever its name holds", () => {
  const dir = temp(), out = path.join(dir, "picks.html"), odd = path.join(dir, "a \"b\" & <c>.jpg");
  execFileSync("ffmpeg", ["-v", "error", "-f", "lavfi", "-i", "color=red:s=160x90", "-frames:v", "1", odd]);
  assert.equal(film("picks", odd, "abcdefghijk", "--out", out).status, 0);
  const html = readFileSync(out, "utf8");
  assert.match(html, /vi\/abcdefghijk\//);
  assert.ok(new URL(/<img src="([^"]+)"/.exec(html)[1], pathToFileURL(out)).pathname.endsWith("%22b%22%20%26%20%3Cc%3E.jpg"));
  assert.equal(film("picks", "no such thing", "--out", out).status, 1);
});

test("every tool explains itself", () => {
  for (const verb of ["words", "clock", "captions", "retime", "voice", "room", "gain", "noise", "said", "render", "art", "patch", "pause", "sheet", "cover", "picks", "storyboard", "legible", "check"]) {
    const r = film(verb, "--help");
    assert.equal(r.status, 0, `${verb}: ${r.stderr}`);
    assert.match(r.stdout, new RegExp(`film ${verb}\\b`));
  }
});

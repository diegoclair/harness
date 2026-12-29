import test from "node:test";
import assert from "node:assert/strict";
import { execFileSync, spawn, spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import { walk } from "./capture.mjs";
import { loadJs } from "./look.mjs";
import { ENGINE } from "./mounts.mjs";
import { probe, shoot } from "./page.mjs";
import { voiceKey } from "./narration.mjs";
import { CACHE, PYTHON, workFolder } from "./setup.mjs";

const temp = () => mkdtempSync(path.join(os.tmpdir(), "page-film-"));
const write = (file, text) => { mkdirSync(path.dirname(file), { recursive: true }); writeFileSync(file, typeof text === "string" ? text : JSON.stringify(text)); };
const film = (...args) => spawnSync(process.execPath, [path.join(ENGINE, "film.mjs"), ...args], { encoding: "utf8" });
const files = dir => readdirSync(dir, { recursive: true, withFileTypes: true }).filter(f => f.isFile()).map(f => path.relative(dir, path.join(f.parentPath, f.name))).sort();
const edit = (file, change) => { const data = JSON.parse(readFileSync(file, "utf8")); change(data); writeFileSync(file, JSON.stringify(data)); };

const WORDS = [["One", 0.3, 0.6], ["two.", 0.65, 0.9], ["Three", 1.5, 1.8], ["four.", 1.85, 2.1]];

/** A film nobody spoke: a tone wherever a word is said, and the words written beside it. */
function speak(dir) {
  mkdirSync(path.join(dir, "voice"), { recursive: true });
  const said = WORDS.map(([, a, b]) => `between(t,${a},${b})`).join("+");
  execFileSync("ffmpeg", ["-v", "error", "-y", "-f", "lavfi", "-i", `aevalsrc='0.2*sin(2*PI*220*t)*(${said})':d=2.5:s=48000`, path.join(dir, "voice", "take.wav")]);
  write(path.join(dir, "voice", "words.json"), { take: WORDS });
  edit(path.join(dir, "film.json"), data => {
    data.narration = { file: "voice/take.wav", words: "voice/words.json" };
    data.lines = [{ id: "a", text: "One two." }, { id: "b", text: "Three four." }];
    Object.assign(data.page, { size: "320x180", tail: 0.5, waits: { a: 1.2 } });
  });
}

/** A page film scaffolded in a repository of its own, with the kit when one is given. */
function pageFilm(t, kit) {
  const repo = temp(), dir = path.join(repo, "films", "quiz");
  execFileSync("git", ["init", "-q", repo]);
  if (kit) for (const [name, text] of Object.entries(kit)) write(path.join(repo, "video-kit", name), text);
  const made = film("new", dir, "--page", "--title", "Quiz");
  assert.equal(made.status, 0, made.stderr);
  t.after(() => { rmSync(workFolder(dir), { recursive: true, force: true }); rmSync(repo, { recursive: true, force: true }); });
  return { repo, dir };
}

test("a page film keeps in git its sources and its voice, and nothing a build writes", t => {
  const { repo, dir } = pageFilm(t);
  const kept = [...files(dir), "cues.js", "voice/take.wav", "voice/words.json", "screens/home.jpg"], made = [".build/clock.js", "drafts/quiz-draft.mp4", "drafts/quiz-draft.srt", "out/mix.wav", "__pycache__/sound.pyc", "picture.mp4"];
  for (const f of [...kept, ...made]) if (!existsSync(path.join(dir, f))) write(path.join(dir, f), "");
  const ignored = f => spawnSync("git", ["-C", repo, "check-ignore", "-q", path.join(dir, f)]).status === 0;
  assert.deepEqual(kept.filter(ignored), []);
  assert.deepEqual(made.filter(f => !ignored(f)), []);
  assert.match(film("new", dir, "--page").stderr, /already has a film\.html/);
});

test("the kit's template wins file by file, and its pieces are loaded from the kit by the page", t => {
  const { dir } = pageFilm(t, { "kit.json": { lang: "pt-BR", page: { template: "start", pieces: ["page/lib.js", "page/look.css"], drafts: "renders" } }, "start/scenes.js": "// the kit's own", "page/lib.js": "", "page/look.css": "" });
  assert.equal(readFileSync(path.join(dir, "scenes.js"), "utf8"), "// the kit's own");
  const html = readFileSync(path.join(dir, "film.html"), "utf8");
  assert.match(html, /<html lang="pt-BR">[^]*<script src="\.\.\/\.\.\/video-kit\/page\/lib\.js"><\/script>\n<link rel="stylesheet" href="\.\.\/\.\.\/video-kit\/page\/look\.css">/);
  assert.match(readFileSync(path.join(dir, ".gitignore"), "utf8"), /^renders\/$/m);
});

test("run and serve send a page film to its own command, and build sends a declared film back", t => {
  const { dir, repo } = pageFilm(t);
  for (const verb of ["run", "serve"]) assert.match(film(verb, dir).stderr, /is a page film: "film run .*"film build /);
  assert.match(film("build", dir).stderr, /has no reading yet: "film run .* --to voice"/);
  write(path.join(repo, "declared", "film.json"), { lines: [] });
  assert.match(film("build", path.join(repo, "declared")).stderr, /declares no "page"[^]*film run/);
});

test("a page film's reading is made by run, checked before any spend, and found by build without a pin", t => {
  const whole = { model: "gemini-x", instructions: "calm" }, says = ["One two.", "Three four."];
  const { dir } = pageFilm(t, { "kit.json": { dictionary: "words.json", voice: "whole", voices: { whole, lines: { model: "tts-x", instructions: "calm" } } }, "words.json": { entries: [], takes: [] } });
  const home = temp(), spend = { encoding: "utf8", env: { ...process.env, HOME: home, GEMINI_API_KEY: "", OPENAI_API_KEY: "" } };
  const read = () => spawnSync(process.execPath, [path.join(ENGINE, "film.mjs"), "run", dir, "--to", "voice", "--no-new-voice"], spend);
  const file = path.join(dir, "film.json"), key = voiceKey({ ...whole, voice: "whole" }, says.join(" <long pause> "));
  edit(file, data => { data.lines = [{ id: "a", text: says[0] }, { id: "b", text: says[1] }]; });
  assert.match(read().stderr, new RegExp(`no narration voice/${key}\\.wav[^]*spending is off`));

  edit(file, data => { data.lines[0].text = "One 2."; });
  assert.match(read().stdout, /figures in the spoken text of a/);
  edit(file, data => { data.lines[0] = { id: "b", text: says[0] }; });
  assert.match(read().stderr, /repeated id/);
  edit(file, data => { data.lines[0].id = "a"; data.voice = { voice: "stranger" }; });
  assert.match(read().stderr, /unknown voice stranger/);
  edit(file, data => { data.voice = { voice: "lines" }; });
  assert.match(read().stderr, /plays one whole reading, and lines is read line by line/);
  edit(file, data => { delete data.voice; });
  assert.match(film("run", dir, "--to", "mix").stderr, /is a page film/);

  speak(dir);
  edit(file, data => { delete data.narration; });
  const spoken = path.join(dir, "voice", `${key}.wav`), kept = path.join(home, ".cache", "video-production", "voice", `${voiceKey({ ...whole, voice: "whole" }, says[0])}.wav`);
  for (const copy of [spoken, kept]) { mkdirSync(path.dirname(copy), { recursive: true }); copyFileSync(path.join(dir, "voice", "take.wav"), copy); }
  write(spoken.replace(".wav", ".spans.json"), { lines: { a: { offset: 0, speech: [0.3, 0.9], pauses: [] }, b: { offset: 1.2, speech: [0.3, 0.9], pauses: [] } } });
  const made = read();
  assert.equal(made.status, 0, made.stderr);
  assert.match(made.stdout, /film build .* makes the film/);
  assert.match(film("build", dir).stderr, new RegExp(`voice/ holds .*take\\.wav.*: name the film's own`));
  rmSync(path.join(dir, "voice", "take.wav"));
  // The words of this silent reading, where the build looks for them before listening.
  const heard = createHash("sha256").update(readFileSync(spoken)).digest("hex").slice(0, 16);
  write(path.join(workFolder(dir), `words-${heard}.json`), { [key]: WORDS });
  const built = film("build", dir);
  assert.equal(built.status, 0, built.stderr);
  assert.ok(existsSync(path.join(dir, "drafts", "quiz-draft.mp4")));

  const sampled = spawnSync(process.execPath, [path.join(ENGINE, "film.mjs"), "sample", dir, "a", path.join(home, "samples"), "whole"], spend);
  assert.equal(sampled.status, 0, sampled.stderr);
  assert.ok(existsSync(path.join(home, "samples", "a-whole.mp3")));
  edit(file, data => { data.narration = { file: `voice/${key}.wav` }; });
  assert.match(read().stderr, /pins the reading voice/);
});

test("a page film is built from its narration, leaves nothing behind, and keeps its picture while only the sound changes", t => {
  const { dir } = pageFilm(t, { "kit.json": { page: { sound: "sound" } }, "sound/kitsound.py": "LEVEL = 0.5\n" });
  speak(dir);
  write(path.join(dir, "cues.js"), "const CUE = { turn: CLOCK.lines.b.from };");
  write(path.join(dir, "sound.py"), `from film import CLOCK, CUE, OUT, VOICE\nimport kitsound\nfrom media import read16, write16\nassert CUE["turn"] == CLOCK["lines"]["b"]["from"]\nwrite16(OUT, (read16(VOICE) * kitsound.LEVEL).astype("int16"))\n`);
  assert.match(film("build", dir, "--sound-only").stderr, /no draft picture/);
  const before = files(dir), built = film("build", dir);
  assert.equal(built.status, 0, built.stderr);
  assert.deepEqual(files(dir).filter(f => !before.includes(f)), [".build/clock.js", "drafts/quiz-draft.mp4", "drafts/quiz-draft.srt"]);
  const mp4 = path.join(dir, "drafts", "quiz-draft.mp4"), clock = loadJs(path.join(dir, ".build", "clock.js"));
  // The narration, the wait's part that the voice did not rest, and the tail.
  assert.ok(Math.abs(clock.duration - (2.5 + 0.6 + 0.5)) < 0.05, `${clock.duration}`);
  for (const stream of ["v:0", "a:0"]) assert.ok(Math.abs(+probe(mp4, "stream=duration", stream).streams[0].duration - clock.duration) < 0.05, stream);
  assert.match(readFileSync(path.join(dir, "drafts", "quiz-draft.srt"), "utf8"), /One two\.[^]*Three four\./);

  const pictureOf = file => execFileSync("ffmpeg", ["-v", "error", "-i", file, "-map", "0:v", "-c", "copy", "-f", "md5", "-"], { encoding: "utf8" });
  write(path.join(dir, "scenes.js"), "function drawScenes() { document.body.style.background = 'red'; }");
  assert.equal(film("build", dir, "--sound-only", "--name", "second").status, 0);
  assert.equal(pictureOf(path.join(dir, "drafts", "second.mp4")), pictureOf(mp4));
  edit(path.join(dir, "film.json"), data => { data.page.waits.a = 1.5; });
  assert.match(film("build", dir, "--sound-only").stderr, /the voice moved since the draft picture/);
});

test("a draft is the whole frame, smaller, and the final keeps the film's size", t => {
  const { dir } = pageFilm(t);
  speak(dir);
  edit(path.join(dir, "film.json"), data => { Object.assign(data.page, { size: "1920x1080", tail: 0, waits: {} }); });
  write(path.join(dir, "scenes.js"), "function drawScenes() { document.body.innerHTML = '<i style=\"position:fixed;right:0;bottom:0;width:50%;height:50%;background:#f00\"></i>'; }");
  for (const [flags, name, width] of [[[], "draft", 1280], [["--final"], "final", 1920]]) {
    const r = film("build", dir, ...flags), mp4 = path.join(dir, "drafts", `quiz-${name}.mp4`);
    assert.equal(r.status, 0, r.stderr);
    assert.equal(probe(mp4, "stream=width").streams[0].width, width);
    const [red, , blue] = execFileSync("ffmpeg", ["-v", "error", "-i", mp4, "-frames:v", "1", "-vf", "crop=iw/4:ih/4:iw*3/4:ih*3/4,scale=1:1", "-f", "rawvideo", "-pix_fmt", "rgb24", "-"]);
    assert.ok(red > 200 && blue < 60, `${name}: ${red} ${blue}`);
  }
});

test("a render waits for the one already running on the machine", async t => {
  const dir = temp(), page = path.join(dir, "p.html"), out = path.join(dir, "p.mp4");
  write(page, "<!doctype html><script>window.ready=1;window.render=()=>{}</script>");
  const other = spawn(PYTHON, [path.join(ENGINE, "turn.py"), path.join(CACHE, "render.lock")], { stdio: ["pipe", "pipe", "ignore"] });
  t.after(() => other.kill());
  await new Promise(held => other.stdout.once("data", held));
  const mine = spawn(process.execPath, [path.join(ENGINE, "film.mjs"), "render", page, out, "--to", "0.2", "--size", "64x64"], { stdio: ["ignore", "ignore", "pipe"] });
  const ended = new Promise(done => mine.on("close", done));
  await Promise.race([ended, new Promise(waits => mine.stderr.on("data", d => /waiting for another render/.test(d) && waits()))]);
  assert.equal(existsSync(out), false);
  other.stdin.end();
  assert.equal(await ended, 0);
  assert.ok(existsSync(out));
});

test("a page that fails while it is drawn ends the command and lets the next render in", () => {
  const dir = temp(), page = path.join(dir, "p.html");
  write(page, "<!doctype html><script>window.ready=1;window.render=t=>{if(t>0.1)throw new Error('no scene')}</script>");
  const r = spawnSync(process.execPath, [path.join(ENGINE, "film.mjs"), "render", page, path.join(dir, "p.mp4"), "--to", "0.5", "--size", "64x64"], { encoding: "utf8", timeout: 60000 });
  assert.equal(r.status, 1);
  assert.match(r.stderr, /no scene/);
});

test("a frame the browser failed to take is taken again, and any other failure stands", async () => {
  const failing = (...failures) => ({ evaluate: async () => {}, waitForTimeout: async () => {}, screenshot: async () => { const e = failures.shift(); if (e) throw new Error(e); return "frame"; } });
  assert.equal(await shoot(failing("Protocol error: Unable to capture screenshot"), 1), "frame");
  await assert.rejects(shoot(failing("the page closed"), 1), /the page closed/);
});

test("a still page is drawn at its size with the kit's stylesheet, grained evenly, and a lost file fails it", t => {
  const { repo } = pageFilm(t, { "kit.json": { root: "..", styles: "look.css" }, "look.css": "main{background:#808080}" });
  const page = path.join(repo, "covers", "a.html"), out = path.join(repo, "covers", "drawn"), css = '<!doctype html><link rel="stylesheet" href="/__kit/look.css"><style>body{margin:0}main{height:100vh}</style><main></main>';
  write(page, css);
  assert.equal(film("art", page, "--out", out, "--size", "1280x720", "--grain", "3", "--stamp", "3:07").status, 0);
  const size = probe(path.join(out, "a.jpg"), "stream=width,height").streams[0];
  assert.deepEqual([size.width, size.height], [1280, 720]);
  assert.ok(existsSync(path.join(out, "sheet.jpg")));
  const grey = execFileSync("ffmpeg", ["-v", "error", "-i", path.join(out, "a.jpg"), "-f", "rawvideo", "-pix_fmt", "gray", "-"], { maxBuffer: 1 << 24 });
  const depth = part => { const mean = part.reduce((a, b) => a + b) / part.length; return Math.sqrt(part.reduce((a, b) => a + (b - mean) ** 2, 0) / part.length); };
  const half = grey.length / 2;
  for (const part of [grey.subarray(0, half), grey.subarray(half)]) assert.ok(Math.abs(depth(part) - 3) < 0.5, `${depth(part)}`);
  write(page, `${css}<img src="gone.png">`);
  const r = film("art", page, "--out", out);
  assert.equal(r.status, 1);
  assert.match(r.stderr, /404 .*gone\.png/);
});

test("a walk opens an address inside a built app, hides what it is told, waits for its pictures, and keeps where each target sits", async t => {
  const dir = temp(), app = path.join(dir, "app"), out = path.join(dir, "screens");
  t.after(() => rmSync(workFolder(out), { recursive: true, force: true }));
  write(path.join(app, "index.html"), `<!doctype html><script src="/app.js"></script><body style="margin:0"><nav style="height:50px">band</nav><button style="position:absolute;left:30px;width:120px;height:40px;border:0">Go</button>`);
  write(path.join(app, "app.js"), "");
  const start = "2030-01-02T10:00:00Z", look = { app, out, viewport: { width: 400, height: 300 }, locale: "en-GB", timezone: "Europe/London", hide: page => [page.locator("nav")] };
  await walk({ ...look, now: start }, async ({ page, address, shot }) => {
    await page.goto(`${address}/orders/12`);
    assert.equal(await page.evaluate(() => location.pathname), "/orders/12");
    assert.equal((await page.request.get(`${address}/gone.js`)).status(), 404);
    const first = await page.evaluate(() => Date.now());
    await shot("orders", { go: page.getByRole("button", { name: "Go" }) });
    const passed = await page.evaluate(() => Date.now()) - first;
    assert.ok(first - Date.parse(start) < 20000 && passed > 200 && passed < 20000, `${first} ${passed}`);
  });
  assert.equal(probe(path.join(out, "orders.jpg"), "stream=width").streams[0].width, 800);
  await walk({ ...look, now: start, frozen: true }, async ({ page, address, shot }) => {
    await page.goto(address);
    await page.route("**/late.svg", async route => {
      await new Promise(done => setTimeout(done, 900));
      await route.fulfill({ contentType: "image/svg+xml", body: '<svg xmlns="http://www.w3.org/2000/svg" width="400" height="300"><rect width="400" height="300" fill="#f00"/></svg>' });
    });
    await page.evaluate(() => { document.body.innerHTML = '<img src="/late.svg">'; });
    await shot("home");
    const [red, green] = execFileSync("ffmpeg", ["-v", "error", "-i", path.join(out, "home.jpg"), "-vf", "scale=1:1", "-f", "rawvideo", "-pix_fmt", "rgb24", "-"]);
    assert.ok(red > 200 && green < 60, `${red} ${green}`);
    assert.equal(await page.evaluate(() => Date.now()), Date.parse(start));
  });
  assert.deepEqual(loadJs(path.join(out, "places.js")), { orders: { go: [30, 0, 120, 40] }, home: {} });
  await assert.rejects(walk(look, async ({ page, address, shot }) => {
    await page.goto(`${address}/orders`);
    await page.evaluate(() => document.querySelector("button").remove());
    page.setDefaultTimeout(300);
    await shot("orders", { go: page.getByRole("button", { name: "Go" }) });
  }), e => /\/orders, on this screen: (.*failed\.jpg)/.test(e.message) && existsSync(RegExp.$1));
});

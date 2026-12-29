// What a person or a reviewer looks at: a sheet of moments, films side by side, covers at the size they are seen, a page to pick from, a storyboard.
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { parseArgs } from "node:util";
import { openUrl } from "./lib.mjs";
import { ARGS, durationOf, isPage, openPage, shoot, sizeOf } from "./page.mjs";

// The width a phone's list and a computer's side column show a thumbnail at.
const SMALL = 180;
const CSS = `*{box-sizing:border-box;margin:0}body{background:#17181b;color:#f2f2f2;font:16px/1.4 system-ui,sans-serif;padding:24px}img{display:block;width:100%}
.grid{display:grid;gap:14px}figure{position:relative}figcaption{padding:5px 2px;color:#d3d5da;overflow-wrap:anywhere}figcaption b{color:#fff}h1{font-size:26px}h2{font-size:18px;margin:18px 0 8px}`;

const safe = s => String(s).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
export const clock = s => `${Math.floor(s / 60)}:${(s % 60).toFixed(2).padStart(5, "0")}`;
const src = file => (/^https?:/.test(file) ? file : pathToFileURL(path.resolve(file)).href);
const folderFor = out => mkdtempSync(path.join(path.dirname(path.resolve(out)), ".look-"));
const document = (title, body, css = "") => `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>${safe(title)}</title><style>${CSS}${css}</style>${body}`;

/** A page made of files on disk, as one picture; `ask` runs in it first and gives back what it measured. */
async function snap(html, out, width, ask) {
  const work = folderFor(out), file = path.join(work, "sheet.html");
  writeFileSync(file, html);
  const { page, close } = await openUrl(pathToFileURL(file).href, { viewport: { width, height: 600 }, args: ARGS });
  try {
    const answer = ask ? await page.evaluate(ask.run, ask.with) : null;
    await page.screenshot({ path: out, fullPage: true, ...(/\.jpe?g$/i.test(out) ? { type: "jpeg", quality: 88 } : {}) });
    return answer;
  } finally {
    await close();
    rmSync(work, { recursive: true, force: true });
  }
}

/** Pictures of a film, or of a film page, at the given seconds. */
export async function stills(source, times, folder, prefix, size) {
  const files = times.map((_, i) => path.join(folder, `${prefix}-${i}.jpg`));
  if (isPage(source)) {
    const { page, close } = await openPage(source, size);
    for (const [i, t] of times.entries()) await shoot(page, t, { type: "jpeg", quality: 88, path: files[i] });
    await close();
    return files;
  }
  for (const [i, t] of times.entries()) {
    const r = spawnSync("ffmpeg", ["-v", "error", "-y", "-ss", t.toFixed(3), "-i", source, "-frames:v", "1", "-q:v", "3", files[i]], { encoding: "utf8" });
    if (r.status || !existsSync(files[i])) throw new Error(`${source} has no picture at ${clock(t)}`);
  }
  return files;
}

/** The one JSON object of a file a page loads as a script. */
export const loadJs = file => {
  const text = readFileSync(file, "utf8");
  return JSON.parse(text.slice(text.indexOf("{"), text.lastIndexOf("}") + 1));
};

function moments(v, length) {
  if (v.at) return v.at.split(",").map(t => ({ t: +t }));
  if (v.clock) {
    const { lines } = loadJs(v.clock), only = v.line?.split(",");
    const chosen = Object.entries(lines).filter(([id]) => !only || only.includes(id));
    if (!chosen.length) throw new Error(`the clock has no line ${v.line}: it has ${Object.keys(lines).join(", ")}`);
    return chosen.flatMap(([id, l]) => [["starts", l.from + 0.1], ["middle", (l.from + l.to) / 2], ["ends", l.to - 0.05]].map(([when, t]) => ({ t, note: `${id} ${when}` })));
  }
  const from = v.last ? Math.max(0, length - +v.last) : +(v.from ?? 0), to = Math.min(length, +(v.to ?? length)) - 0.04;
  const step = v.every ? +v.every : (to - from) / (+(v.count ?? 6) - 1);
  if (!(step > 0)) throw new Error("nothing to show between those times");
  return Array.from({ length: Math.floor((to - from) / step + 1.001) }, (_, i) => ({ t: from + i * step }));
}

export const SHEET_HELP = `film sheet <film.mp4 | page.html> [more films] --out sheet.jpg  and one of
  --at 1.5,12,60               those seconds
  --clock clock.json [--line id,id]   the start, middle and end of each line
  --every 2 [--from s --to s]  one picture every so often
  --last 6 [--count 6]         the end of each film, so several closes are compared at a glance
several films stand one per row, at the same moments
--length s   how long a page lasts, for --every and --last    --size 1920x1080   a page's size    --cols 4   --width 480`;

export async function sheet(argv) {
  const { values: v, positionals: sources } = parseArgs({ args: argv, allowPositionals: true, options: Object.fromEntries(["at", "clock", "line", "every", "from", "to", "last", "count", "out", "length", "size", "cols", "width"].map(k => [k, { type: "string" }])) });
  if (!sources.length || !v.out || !(v.at || v.clock || v.every || v.last)) throw new Error(SHEET_HELP);
  const work = folderFor(v.out), rows = [];
  try {
    for (const [i, source] of sources.entries()) {
      const needsEnd = !v.at && !v.clock;
      if (needsEnd && isPage(source) && !v.length) throw new Error("a page does not say how long it is: add --length");
      const list = moments(v, needsEnd ? (isPage(source) ? +v.length : durationOf(source)) : 0);
      const files = await stills(source, list.map(m => m.t), work, `s${i}`, sizeOf(v.size));
      rows.push({ source, cells: list.map((m, k) => `<figure><img src="${src(files[k])}"><figcaption><b>${clock(m.t)}</b> ${safe(m.note ?? "")}</figcaption></figure>`) });
    }
    const longest = Math.max(...rows.map(r => r.cells.length)), cols = rows.length > 1 ? longest : Math.min(longest, +(v.cols ?? (v.clock ? 3 : 4))), width = +(v.width ?? (rows.length > 1 ? 360 : 480));
    await snap(document("sheet", rows.map(r => `<h2>${safe(path.basename(r.source))}</h2><div class="grid" style="grid-template-columns:repeat(${cols},1fr)">${r.cells.join("")}</div>`).join("")), v.out, cols * (width + 14) + 34);
    console.log(`${v.out}: ${rows.map(r => `${path.basename(r.source)} at ${r.cells.length} moments`).join(", ")}`);
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}

export const COVER_HELP = `film cover <cover.jpg> [more covers] --out sheet.jpg [--stamp 3:07]
each cover large, and at ${SMALL} px on a dark and on a light page under the duration stamp, beside what the stamp hides`;

export async function cover(argv) {
  const { values: v, positionals: covers } = parseArgs({ args: argv, allowPositionals: true, options: { out: { type: "string" }, stamp: { type: "string" } } });
  if (!covers.length || !v.out) throw new Error(COVER_HELP);
  const findings = await coverSheet(covers, v.out, v.stamp ?? "10:00");
  for (const f of findings) console.log(f.text);
  console.log(v.out);
}

export async function coverSheet(covers, out, stamp) {
  const card = floor => `<div style="background:${floor};padding:22px;border-radius:8px"><div class="small"><img><i>${safe(stamp)}</i></div></div>`;
  const css = `.small{position:relative;width:${SMALL}px}.small img{aspect-ratio:16/9;object-fit:cover;border-radius:6px}.small i{position:absolute;right:4px;bottom:4px;background:rgba(0,0,0,.8);color:#fff;font:500 12px/18px Roboto,Arial,sans-serif;padding:0 4px;border-radius:4px}
.pair{display:flex;gap:14px;margin-top:12px}canvas{display:block;height:110px;border-radius:8px}`;
  const body = `<div class="grid" style="grid-template-columns:repeat(${Math.min(3, covers.length)},900px);gap:32px">${covers.map((c, i) => `<figure data-src="${safe(src(c))}"><figcaption><b>${i + 1}</b> ${safe(path.basename(c))}</figcaption><img><div class="pair">${card("#0f0f0f")}${card("#fff")}<div><canvas></canvas><small>under the stamp</small></div></div></figure>`).join("")}</div>`;
  const seen = await snap(document("covers", body, css), out, Math.min(3, covers.length) * 932 + 16, { run: async () => {
    const all = [];
    for (const f of document.querySelectorAll("figure")) {
      const pictures = [...f.querySelectorAll("img")];
      await Promise.all(pictures.map(p => { p.src = f.dataset.src; return p.decode(); }));
      const box = f.querySelector(".small").getBoundingClientRect(), hid = f.querySelector(".small i").getBoundingClientRect();
      const [x, y, sw, sh] = [hid.left - box.left, hid.top - box.top, hid.width, hid.height];
      const crop = f.querySelector("canvas"), k = pictures[0].naturalWidth / box.width;
      [crop.width, crop.height] = [sw * 6, sh * 6];
      crop.getContext("2d").drawImage(pictures[0], x * k, y * k, sw * k, sh * k, 0, 0, sw * 6, sh * 6);
      all.push({ width: pictures[0].naturalWidth, height: pictures[0].naturalHeight });
    }
    return all;
  } });
  return seen.map((s, i) => {
    const bad = s.width < 1280 || Math.abs(s.width / s.height - 16 / 9) > 0.01;
    return { bad, text: `${path.basename(covers[i])}: ${s.width}x${s.height}${bad ? ", and a cover is 16:9 and at least 1280 wide" : ""}` };
  });
}

export const PICKS_HELP = `film picks <list.txt | images or video ids...> --out page.html [--title "..."] [--hint "..."] [--yes "..."] [--no "..."] [--none "..."]
a page to open and click: once for liked, twice for refused; it keeps the choice and writes the numbers to send back
an 11 letter YouTube id stands for that video's thumbnail; a list file has one image, address or id per row`;

export async function picks(argv) {
  const { values: v, positionals } = parseArgs({ args: argv, allowPositionals: true, options: Object.fromEntries(["out", "title", "hint", "yes", "no", "none"].map(k => [k, { type: "string" }])) });
  const items = positionals.flatMap(p => (p.endsWith(".txt") ? readFileSync(p, "utf8").split("\n").map(r => r.trim()).filter(Boolean) : [p]));
  if (!items.length || !v.out) throw new Error(PICKS_HELP);
  const from = path.dirname(path.resolve(v.out));
  const link = item => {
    if (/^https?:/.test(item)) return item;
    if (existsSync(item)) return path.relative(from, path.resolve(item)).split(path.sep).map(encodeURIComponent).join("/");
    if (/^[\w-]{11}$/.test(item)) return `https://i.ytimg.com/vi/${item}/hq720.jpg`;
    throw new Error(`${item} is neither a file, an address nor a video id`);
  };
  const say = { yes: v.yes ?? "Liked", no: v.no ?? "Refused", none: v.none ?? "none yet" };
  const css = `body{padding-bottom:110px}h1+p{color:#bbb;margin:4px 0 20px}main{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,330px),1fr));gap:18px}
button{all:unset;cursor:pointer;border-radius:12px;outline:5px solid transparent}button:focus-visible{outline-color:#888}main img{aspect-ratio:16/9;object-fit:cover;border-radius:12px}button b{display:block;padding:4px 10px 6px;font-size:20px}
.k1{outline-color:#2fbf71}.k2{outline-color:#e5484d}.k2 img{opacity:.4}footer{position:fixed;inset:auto 0 0 0;background:#000;padding:18px 24px;font-size:19px}`;
  // The choice is kept under what the page shows, so another round never opens with the last one's answers.
  const key = `picks:${items.join("|")}`;
  const script = `const key=${JSON.stringify(key).replace(/</g, "\\u003c")},say=${JSON.stringify(say).replace(/</g, "\\u003c")},kept=JSON.parse(localStorage.getItem(key)||"{}"),all=[...document.querySelectorAll("main button")];
const list=k=>all.map((_,i)=>i+1).filter(n=>(kept[n]||0)===k).join(", ")||say.none;
const draw=()=>{all.forEach((b,i)=>b.className="k"+(kept[i+1]||0));document.querySelector("footer").textContent=say.yes+": "+list(1)+"   |   "+say.no+": "+list(2);localStorage.setItem(key,JSON.stringify(kept))};
all.forEach((b,i)=>b.onclick=()=>{kept[i+1]=((kept[i+1]||0)+1)%3;draw()});draw()`;
  writeFileSync(v.out, document(v.title ?? "Which ones do you like?", `<h1>${safe(v.title ?? "Which ones do you like?")}</h1><p>${safe(v.hint ?? "One click: liked. Two clicks: refused.")}</p><main>${items.map((item, i) => `<button><img src="${safe(link(item))}" alt="${i + 1}"><b>${i + 1}</b></button>`).join("")}</main><footer></footer><script>${script}</script>`, css));
  console.log(`${v.out}: ${items.length} to pick from`);
}

export const STORYBOARD_HELP = `film storyboard <board.json> --out board.html [--title "..."] [--hint "..."]
the pictures of a film in order, each with its title and the words said over it, as a page and as one image beside it
board.json is [{"image": "01.jpg", "title": "...", "words": "..."}], images named from the board's own folder`;

export async function storyboard(argv) {
  const { values: v, positionals: [file] } = parseArgs({ args: argv, allowPositionals: true, options: { out: { type: "string" }, title: { type: "string" }, hint: { type: "string" } } });
  if (!file || !v.out) throw new Error(STORYBOARD_HELP);
  const board = JSON.parse(readFileSync(file, "utf8")), from = path.dirname(path.resolve(v.out)), at = image => path.resolve(path.dirname(file), image);
  for (const [i, b] of board.entries()) if (!b.image || !existsSync(at(b.image))) throw new Error(`picture ${i + 1} of the board is missing: ${b.image}`);
  const css = `body{padding:40px clamp(16px,4vw,64px);font-size:18px}header p{color:#c7c9cf;margin:10px 0 32px;max-width:70ch}main{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,460px),1fr));gap:32px 26px}main img{border-radius:12px}figcaption p{margin-top:4px}`;
  const page = link => document(v.title ?? "Storyboard", `<header><h1>${safe(v.title ?? "Storyboard")}</h1><p>${safe(v.hint ?? "")}</p></header><main>${board.map((b, i) => `<figure><img src="${safe(link(at(b.image)))}" alt=""><figcaption><b>${i + 1}. ${safe(b.title ?? "")}</b><p>${safe(b.words ?? "")}</p></figcaption></figure>`).join("")}</main>`, css);
  const image = v.out.replace(/\.html?$/, "") + ".jpg";
  writeFileSync(v.out, page(p => path.relative(from, p).split(path.sep).map(encodeURIComponent).join("/")));
  await snap(page(src), image, 1960);
  console.log(`${v.out} and ${image}: ${board.length} pictures`);
}

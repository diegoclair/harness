// Every text a film page shows, by how large it is on a phone and how long it can be read.
import { parseArgs } from "node:util";
import { clock, readClock } from "./look.mjs";
import { openPage, sizeOf } from "./page.mjs";
import { THRESHOLDS as T } from "./qa-thresholds.mjs";

// The narrow side, in points, of the phone most people hold; a landscape film is watched with the phone turned.
const PHONE = 390;
export const pointsPerPixel = ({ width, height }) => PHONE / Math.min(width, height);

// Runs in the page: the texts a person could read now, one entry per block, with the drawn size of its smallest letter.
function readable() {
  const W = innerWidth, H = innerHeight, chain = new Map(), found = new Map(), images = [];
  const look = el => {
    if (chain.has(el)) return chain.get(el);
    const s = getComputedStyle(el), up = el.parentElement ? look(el.parentElement) : { seen: 1, box: [0, 0, W, H] };
    // What stands free of its parent is cut only by the box it is placed in.
    const holder = s.position === "fixed" ? null : s.position === "absolute" ? el.offsetParent : el.parentElement;
    let box = holder ? look(holder).box : [0, 0, W, H];
    const seen = s.display === "none" || s.contentVisibility === "hidden" ? 0 : up.seen * +s.opacity;
    if (el !== document.body && el !== document.documentElement && (s.overflowX !== "visible" || s.overflowY !== "visible")) {
      const r = el.getBoundingClientRect();
      box = [Math.max(box[0], r.left), Math.max(box[1], r.top), Math.min(box[2], r.right), Math.min(box[3], r.bottom)];
    }
    const it = { seen, box, s };
    chain.set(el, it);
    return it;
  };
  const alpha = colour => { const m = /rgba?\(([^)]+)\)/.exec(colour); return m ? +(m[1].split(/[,/]/)[3] ?? 1) : 1; };
  const covers = el => look(el).seen > 0.9 && look(el).s.visibility === "visible" && (/^(IMG|VIDEO)$/.test(el.tagName) || (!(el instanceof SVGElement) && alpha(look(el).s.backgroundColor) > 0.9));
  const within = (r, box) => { const w = Math.min(r.right, box[2]) - Math.max(r.left, box[0]), h = Math.min(r.bottom, box[3]) - Math.max(r.top, box[1]); return w > 0 && h > 0 ? (w * h) / Math.max(1, r.width * r.height) : 0; };
  const uncovered = (el, r) => [0.15, 0.5, 0.85].filter(k => {
    for (const top of document.elementsFromPoint(r.left + r.width * k, r.top + r.height / 2)) {
      if (top === el || el.contains(top) || top.contains(el)) return true;
      if (covers(top)) return false;
    }
    return true;
  }).length >= 2;
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let node; (node = walk.nextNode());) {
    const text = node.data.replace(/\s+/g, " "), el = node.parentElement;
    if (!text.trim() || /^(SCRIPT|STYLE|NOSCRIPT|TEMPLATE|TITLE|DESC)$/i.test(el.tagName)) continue;
    const { seen, box, s } = look(el);
    if (seen < 0.6 || s.visibility !== "visible" || (alpha(s.color) < 0.4 && !(el instanceof SVGElement))) continue;
    const range = document.createRange();
    range.selectNodeContents(node);
    const r = range.getBoundingClientRect();
    if (!r.width || !r.height || within(r, box) < 0.9 || !uncovered(el, r)) continue;
    let scale = 1;
    if (el instanceof SVGElement) { const m = el.getScreenCTM?.(); if (m) scale = Math.sqrt(Math.abs(m.a * m.d - m.b * m.c)); }
    else { let m = new DOMMatrix(); for (let p = el; p; p = p.parentElement) { const c = look(p).s; if (c.transform !== "none") m = new DOMMatrix(c.transform).multiply(m); if (c.scale && c.scale !== "none") m = new DOMMatrix(`scale(${c.scale.split(" ").slice(0, 2).join(",")})`).multiply(m); if (c.zoom && +c.zoom !== 1) m = m.scale(+c.zoom); } scale = Math.sqrt(Math.abs(m.a * m.d - m.b * m.c)); }
    let block = el;
    while (block.parentElement && (/^inline/.test(look(block).s.display) || block instanceof SVGTSpanElement)) block = block.parentElement;
    const it = found.get(block) ?? { text: "", px: Infinity };
    it.text += text;
    it.px = Math.min(it.px, parseFloat(s.fontSize) * scale);
    found.set(block, it);
  }
  for (const img of document.images) {
    const { seen, box } = look(img), r = img.getBoundingClientRect();
    if (seen < 0.6 || !img.naturalWidth || r.width * r.height < W * H * 0.08 || within(r, box) < 0.2 || /\.svg($|\?)/.test(img.currentSrc)) continue;
    images.push({ name: decodeURIComponent(img.currentSrc.split("/").pop().slice(0, 60)), scale: r.width / img.naturalWidth });
  }
  return { texts: [...found.values()].map(f => ({ text: f.text.replace(/\s+/g, " ").trim(), px: f.px })).filter(f => /[\p{L}\p{N}]/u.test(f.text)), images };
}

const words = text => text.split(/\s+/).filter(w => /[\p{L}\p{N}]/u.test(w)).length;
export const glanceSeconds = text => Math.max(T.glanceMinSec, words(text) / T.glanceWps);
// A figure that changes sooner than this is counting, and nobody is meant to read each step.
const COUNTING = 0.65;
const figures = text => text.replace(/\d[\d.,:]*/g, "#");

/** Joins what one text became: typed letter by letter, revealed word by word, or counting. `frames` is [{t, texts}]. */
export function lifetimes(frames, step) {
  const live = new Map(), all = [];
  for (const { t, texts } of frames) {
    const now = new Set(texts.map(x => x.text)), gone = [...live.values()].filter(l => !now.has(l.shown));
    for (const l of gone) live.delete(l.shown);
    for (const { text, px } of texts) {
      let l = live.get(text);
      if (!l) {
        const k = gone.findIndex(g => t - g.last < step * 1.5 && (text.startsWith(g.shown) || g.shown.startsWith(text) || (figures(text) === figures(g.shown) && g.last - g.since < COUNTING)));
        if (k >= 0) { [l] = gone.splice(k, 1); l.shown = text; l.since = t; if (text.length >= l.text.length) l.text = text; }
        else { l = { text, shown: text, from: t, since: t, px: 0 }; all.push(l); }
        live.set(text, l);
      }
      l.last = t;
      // A text that grows into place is judged by the size it reaches.
      l.px = Math.max(l.px, px);
    }
  }
  return all.map(l => ({ text: l.text, from: l.from, to: l.last + step, px: l.px }));
}

export async function measure(target, { size, from = 0, to, step = 0.1 }) {
  const { page, close } = await openPage(target, size), frames = [], images = new Map();
  // A layer that lets the pointer through still hides what is under it.
  await page.addStyleTag({ content: "*{pointer-events:auto!important}" });
  for (let i = 0; from + i * step < to - 1e-6; i++) {
    const t = from + i * step;
    await page.evaluate(t => window.render(t), t);
    const seen = await page.evaluate(readable);
    frames.push({ t, texts: seen.texts });
    for (const { name, scale } of seen.images) { const it = images.get(name) ?? { name, scale: 0, from: t }; if (scale > it.scale) Object.assign(it, { scale, at: t }); images.set(name, it); }
  }
  await close();
  const pt = pointsPerPixel(size);
  return {
    texts: lifetimes(frames, step).map(l => ({ ...l, pt: l.px * pt, seconds: l.to - l.from, need: glanceSeconds(l.text), cut: l.from <= from + 1e-6 || l.to >= to - step / 2 })),
    images: [...images.values()].map(i => ({ ...i, floor: T.phoneTextMinPt / (i.scale * pt) })),
  };
}

export function judge(texts) {
  const small = texts.filter(l => l.seconds >= T.glanceMinSec / 2 && l.pt < T.phoneTextMinPt - 0.05).sort((a, b) => a.pt - b.pt);
  // A text already there when the measure starts, or still there when it ends, was read for longer than was seen.
  const brief = texts.filter(l => !l.cut && l.seconds < l.need - 0.05).sort((a, b) => a.seconds / a.need - b.seconds / b.need);
  return { small, brief };
}

export const LEGIBLE_HELP = `film legible <page.html> (--to seconds | --clock clock.json) [--from s] [--size 1920x1080] [--step 0.1] [--all]
what a person on a phone cannot read: text under ${T.phoneTextMinPt} pt, and text gone before its words can be taken in
a picture's own text cannot be measured, so each large picture is listed with the smallest letter it may hold
--all  every text with its size and time`;

const short = text => (text.length > 60 ? `${text.slice(0, 57)}...` : text);
const row = l => `  ${clock(l.from)}  ${l.pt.toFixed(1).padStart(5)} pt  ${l.seconds.toFixed(1)} s of ${l.need.toFixed(1)}  ${short(l.text)}`;

// The same words shown again and again are one thing to fix.
const once = list => [...new Map(list.toReversed().map(l => [l.text, l])).values()].reverse();

const alike = images => Object.values(Object.groupBy(images, i => `${Math.round(i.scale * 100)}`));

export function report({ texts, images }, all) {
  const { small, brief } = judge(texts), out = [];
  if (all) out.push(`${texts.length} texts:`, ...texts.map(row));
  out.push(`${once(small).length} under ${T.phoneTextMinPt} pt on a phone${small.length ? ":" : ""}`, ...once(small).map(row));
  out.push(`${once(brief).length} gone before they can be read${brief.length ? ":" : ""}`, ...once(brief).map(row));
  if (images.length) out.push("pictures, whose own text only an eye can judge:", ...alike(images).map(g => `  ${clock(g[0].at)}  drawn at ${(g[0].scale * 100).toFixed(0)}%, so a letter under ${Math.ceil(g[0].floor)} px in the file is too small: ${g.slice(0, 3).map(i => i.name).join(", ")}${g.length > 3 ? ` and ${g.length - 3} more` : ""}`));
  return { text: out.join("\n"), findings: once(small).length + once(brief).length };
}

export async function legible(argv) {
  const { values: v, positionals: [target] } = parseArgs({ args: argv, allowPositionals: true, options: { from: { type: "string" }, to: { type: "string" }, clock: { type: "string" }, size: { type: "string" }, step: { type: "string" }, all: { type: "boolean" } } });
  if (!target || !(v.to || v.clock)) throw new Error(LEGIBLE_HELP);
  const { text } = report(await measure(target, { size: sizeOf(v.size), from: +(v.from ?? 0), to: +(v.to ?? readClock(v.clock).duration), step: +(v.step ?? 0.1) }), v.all);
  console.log(text);
}

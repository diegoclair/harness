// Still pages as pictures: a cover is drawn from its own HTML file, where the kit's stylesheet and mounts are served as they are to a film.
import path from "node:path";
import { mkdirSync, statSync } from "node:fs";
import { parseArgs } from "node:util";
import { kitAbove, serverRoot } from "./kit.mjs";
import { openUrl, settled } from "./lib.mjs";
import { coverSheet } from "./look.mjs";
import { ENGINE, mountTable } from "./mounts.mjs";
import { ARGS, ff, sizeOf } from "./page.mjs";
import { startServer } from "./serve.mjs";

const SHEET = "sheet.jpg";

export const ART_HELP = `film art <page.html> [more pages] --out folder [--size 1920x1080] [--grain 3] [--stamp 3:07] [--root dir]
draws each page once into <its name>.jpg, and fails when it lost a font, an image or any other file
the kit's stylesheet is at /__kit/ and the kit's mounts at their own address; --root is the folder the pages are served from
--grain n     an even film grain over the picture and its type, n levels of 255 deep
--stamp 3:07  also ${SHEET}: every cover at the size it is seen, under its duration, as "film cover" does`;

/** Grain in the light, and a third of it in the colour, as film has it. */
function grainFilter(depth) {
  // The filter counts its strength in whole steps, and measured on a flat grey about 1.9 of them make one level.
  const strength = levels => Math.round(levels * 1.9);
  return `,noise=c0s=${strength(depth)}:c1s=${strength(depth / 3)}:c2s=${strength(depth / 3)}:all_seed=11`;
}

async function drawStill(file, out, size, grain, rootFlag) {
  const dir = path.dirname(path.resolve(file)), kit = kitAbove(dir), root = kit ? serverRoot(kit, dir, rootFlag) : path.resolve(rootFlag ?? dir);
  const address = path.relative(root, path.resolve(file)).split(path.sep);
  if (address[0] === "..") throw new Error(`${file} is outside ${root}, the folder the pages are served from: move it in, or name another with --root`);
  const server = await startServer(root, mountTable(kit), path.join(ENGINE, "player.html"));
  try {
    const { page, close } = await openUrl(`${server.origin}/${address.map(encodeURIComponent).join("/")}`, { viewport: size, args: ARGS });
    let picture;
    try {
      await settled(page);
      picture = await page.screenshot();
    } finally {
      await close();
    }
    ff(["-f", "image2pipe", "-c:v", "png", "-i", "-", "-vf", `format=yuvj444p${grain ? grainFilter(grain) : ""}`, "-q:v", "2", "-update", "1", out], picture);
  } finally {
    server.stop();
  }
}

export async function art(argv) {
  const { values: v, positionals: pages } = parseArgs({ args: argv, allowPositionals: true, options: Object.fromEntries(["out", "size", "grain", "stamp", "root"].map(k => [k, { type: "string" }])) });
  if (!pages.length || !v.out) throw new Error(ART_HELP);
  const size = sizeOf(v.size), grain = +(v.grain ?? 0), names = pages.map(p => `${path.basename(p, path.extname(p))}.jpg`);
  if (!(grain >= 0)) throw new Error(`a grain is a number of levels, got ${v.grain}`);
  const twice = [...names, ...(v.stamp ? [SHEET] : [])].find((n, i, all) => all.indexOf(n) !== i);
  if (twice) throw new Error(`two pictures would be written as ${twice}: rename one page`);
  mkdirSync(v.out, { recursive: true });
  const covers = names.map(n => path.join(v.out, n));
  for (const [i, page] of pages.entries()) {
    await drawStill(page, covers[i], size, grain, v.root);
    console.log(`${covers[i]}: ${size.width}x${size.height}, ${Math.round(statSync(covers[i]).size / 1024)} KB`);
  }
  if (!v.stamp) return;
  const sheet = path.join(v.out, SHEET);
  for (const f of await coverSheet(covers, sheet, v.stamp)) if (f.bad) console.log(f.text);
  console.log(sheet);
}

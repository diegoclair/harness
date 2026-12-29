import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { DRAFTS, kitFile } from "./kit.mjs";
import { ENGINE } from "./mounts.mjs";

// A film's approved narration lives in its voice folder and is versioned; every other render output stays out of git.
const GITIGNORE = ["node_modules/", "out/", "shots/", "*.mp4", "*.wav", "!voice/*.wav", "!voice/*.json", "cues*.json", ".build/", "clips/", ""].join("\n");

// What a page film's build, or a script beside it, writes and can write again.
const NOT_SOURCES = [".build/", "out/", "node_modules/", "__pycache__/", "*.mp4", "*.wav", "!voice/*.wav"];

export function scaffold(dir, title, kit) {
  if (existsSync(path.join(dir, "film.json"))) throw new Error(`${dir} already has a film.json`);
  const film = { ...JSON.parse(readFileSync(kitFile(kit, kit.template), "utf8")), title: title ?? path.basename(path.resolve(dir)) };
  mkdirSync(dir, { recursive: true });
  writeFileSync(path.join(dir, "film.json"), `${JSON.stringify(film, null, 2)}\n`);
  writeFileSync(path.join(dir, ".gitignore"), GITIGNORE);
  return `${path.join(dir, "film.json")} is ready: write the lines, "film scenes ${dir}" lists what each can use, then "film run ${dir}"`;
}

const tagFor = url => (url.endsWith(".css") ? `<link rel="stylesheet" href="${url}">` : `<script src="${url}"></script>`);

/** A film drawn as a page. A file of the kit's own template wins over the engine's file of the same name. */
export function scaffoldPage(dir, title, kit) {
  const ofKit = kit?.page ?? {}, from = [path.join(ENGINE, "page-template"), ...(ofKit.template ? [kitFile(kit, ofKit.template)] : [])];
  const taken = from.flatMap(folder => readdirSync(folder)).find(name => existsSync(path.join(dir, name)));
  if (taken) throw new Error(`${dir} already has a ${taken}`);
  for (const folder of from) cpSync(folder, dir, { recursive: true });
  // Relative addresses, so the page also opens straight from its file, in any tool and in a browser.
  const pieces = (ofKit.pieces ?? []).map(piece => tagFor(path.relative(dir, kitFile(kit, piece)).split(path.sep).join("/")));
  const page = path.join(dir, "film.html"), film = path.join(dir, "film.json"), name = path.basename(path.resolve(dir));
  writeFileSync(page, readFileSync(page, "utf8").replaceAll("{{lang}}", kit?.lang ?? "en").replaceAll("{{pieces}}", pieces.join("\n")));
  const sources = JSON.parse(readFileSync(film, "utf8"));
  writeFileSync(film, `${JSON.stringify({ ...sources, title: title ?? name, page: { ...sources.page, name } }, null, 2)}\n`);
  const drafts = path.normalize(ofKit.drafts ?? DRAFTS);
  writeFileSync(path.join(dir, ".gitignore"), [...NOT_SOURCES, ...(drafts.startsWith("..") ? [] : [`${drafts}/`]), ""].join("\n"));
  return `${dir} is ready: write the lines in film.json, then "film run ${dir} --to voice" for the reading and "film build ${dir}" for the film`;
}

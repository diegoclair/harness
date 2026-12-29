import path from "node:path";
import { requireDependency } from "./setup.mjs";

export const { chromium } = requireDependency("playwright-core");

function filmUrl(fmt) {
  const { FILM_ORIGIN: origin, FILM_ROOT: root, FILM_QUERY: query } = process.env;
  if (!origin || !root) throw new Error("this step runs inside \"film run\", which serves the film");
  const rel = path.relative(root, process.cwd()).split(path.sep).join("/");
  return `${origin}/${rel}/film.html?capture=1${fmt === "v" ? "&fmt=v" : ""}${query ? `&${query}` : ""}`;
}

export const frameSize = fmt => (fmt === "v" ? { width: 1080, height: 1920 } : { width: 1920, height: 1080 });

// A frame drawn without its font, image or script is a wrong frame, so any lost request fails the step on close.
export async function openUrl(url, { viewport, scale, args } = {}) {
  const browser = await chromium.launch(args ? { args } : undefined);
  const page = await browser.newPage({ ...(viewport && { viewport }), ...(scale && { deviceScaleFactor: scale }) });
  const lost = [];
  page.on("pageerror", e => lost.push(`page error: ${e.message}`));
  page.on("requestfailed", r => lost.push(`${r.failure()?.errorText ?? "failed"} ${r.url()}`));
  page.on("response", r => { if (r.status() >= 400) lost.push(`${r.status()} ${r.url()}`); });
  const close = async () => {
    await browser.close();
    if (lost.length) throw new Error(`the film page lost what it needed:\n  ${lost.join("\n  ")}`);
  };
  try {
    await page.goto(url);
    await page.evaluate(() => window.ready);
  } catch (e) {
    await close();
    throw e;
  }
  return { page, close, lost };
}

export const openFilm = ({ fmt = "h", ...rest } = {}) => openUrl(filmUrl(fmt), rest);

/** Until fonts and the images in view are in, and nothing that has an end is still moving. */
export async function settled(page) {
  await page.waitForFunction(() => {
    // An image still on its way may have no size yet, so its place is what counts.
    const inView = image => { const b = image.getBoundingClientRect(); return image.checkVisibility() && b.bottom >= 0 && b.right >= 0 && b.top < innerHeight && b.left < innerWidth; };
    const moving = a => a.playState === "running" && a.timeline instanceof DocumentTimeline && a.effect?.getComputedTiming().endTime !== Infinity;
    return document.fonts.status === "loaded" && [...document.images].every(i => i.complete || !inView(i)) && !document.getAnimations().some(moving);
  });
  await page.evaluate(() => Promise.all([...document.images].filter(i => i.complete).map(i => i.decode().catch(() => {}))));
}

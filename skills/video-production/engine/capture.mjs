// A walk through a real app that leaves pictures of its screens, and where each thing sits in them, for a page film to load.
import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { chromium, settled } from "./lib.mjs";
import { loadJs } from "./look.mjs";
import { resolveSite, serveFiles } from "./serve.mjs";
import { workFolder } from "./setup.mjs";

// What a script moves says nothing when it stops, and this outlasts an app's usual transition.
const MOVED_BY_SCRIPT_MS = 300;
const PLACES = "places.js";

/** Several walks may take screens into one folder, and a screen taken again replaces only its own places. */
function keepPlaces(out, taken) {
  const file = path.join(out, PLACES), places = { ...(existsSync(file) ? loadJs(file) : {}), ...taken };
  const rows = Object.entries(places).map(([name, boxes]) => `  ${JSON.stringify(name)}: ${JSON.stringify(boxes)}`);
  writeFileSync(file, `// Written by the capture: x, y, width and height of each thing on its screen, in the app's own pixels.\nconst PLACES = {\n${rows.join(",\n")}\n};\n`);
}

/**
 * `app` is a built folder or an address; `hide(page)` lists the locators no picture may show; `now` is the moment the app
 * believes it is, which stands still when `frozen`. The steps get { page, address, shot }.
 */
export async function walk({ app, out, viewport, scale = 2, locale, timezone, now, frozen, reducedMotion = true, hide = () => [] }, steps) {
  if (!/^https?:/.test(app) && !existsSync(path.join(app, "index.html"))) throw new Error(`${app} has no index.html: build the app first`);
  const server = /^https?:/.test(app) ? null : await serveFiles(url => resolveSite(path.resolve(app), url));
  const address = server?.origin ?? app.replace(/\/$/, ""), taken = {};
  mkdirSync(out, { recursive: true });
  const browser = await chromium.launch();
  try {
    const context = await browser.newContext({ viewport, deviceScaleFactor: scale, locale, timezoneId: timezone, reducedMotion: reducedMotion ? "reduce" : "no-preference" });
    if (now) await (frozen ? context.clock.setFixedTime(now) : context.clock.setSystemTime(now));
    const page = await context.newPage();
    const shot = async (name, targets = {}) => {
      for (const unwanted of hide(page)) await unwanted.evaluateAll(all => all.forEach(one => one.style.setProperty("display", "none", "important")));
      await page.waitForTimeout(MOVED_BY_SCRIPT_MS);
      await settled(page);
      const boxes = {};
      for (const [key, target] of Object.entries(targets)) {
        const box = await target.first().boundingBox();
        if (!box) throw new Error(`${name}: ${key} is not on the screen`);
        boxes[key] = [box.x, box.y, box.width, box.height].map(n => Math.round(n * 10) / 10);
      }
      await page.screenshot({ path: path.join(out, `${name}.jpg`), type: "jpeg", quality: 92 });
      taken[name] = boxes;
    };
    try {
      await steps({ page, address, shot });
    } catch (e) {
      const failed = path.join(workFolder(out), "failed.jpg");
      await page.screenshot({ path: failed, type: "jpeg", quality: 80 });
      throw new Error(`${e.message}\nthe walk stopped at ${page.url()}, on this screen: ${failed}`, { cause: e });
    }
  } finally {
    if (Object.keys(taken).length) keepPlaces(out, taken);
    await browser.close();
    server?.stop();
  }
}

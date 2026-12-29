import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { copyFileSync, existsSync, mkdirSync, readFileSync, realpathSync } from "node:fs";
import { createRequire } from "node:module";
import os from "node:os";
import path from "node:path";
import { ENGINE } from "./mounts.mjs";

// A reinstall wipes the skill folder, so everything downloaded lives here instead.
export const CACHE = path.join(os.homedir(), ".cache", "video-production");
export const PYTHON = path.join(CACHE, "venv", "bin", "python");
export const VOICE_CACHE = path.join(CACHE, "voice");
const NODE_DIR = path.join(CACHE, "node");
// numpy's thread pools fight each other when films run side by side, and a mix changes nothing with more of them.
export const SINGLE_THREAD = { OPENBLAS_NUM_THREADS: "1", OMP_NUM_THREADS: "1" };

/** Where the heavy files made for one folder live, so that none is ever written in it. */
export function workFolder(dir) {
  const at = realpathSync(dir), folder = path.join(CACHE, "work", `${path.basename(at)}-${createHash("sha256").update(at).digest("hex").slice(0, 8)}`);
  mkdirSync(folder, { recursive: true });
  return folder;
}

export function runPython(args, { cwd, env = {} } = {}) {
  const r = spawnSync(PYTHON, args, { cwd, encoding: "utf8", env: { ...process.env, ...env }, maxBuffer: 1 << 28 });
  if (r.error) throw new Error(`${r.error.message}: run "film setup" once on this machine`);
  if (r.status) throw new Error(r.stderr.trim().split("\n").slice(-3).join("\n"));
  return r.stdout;
}

export function requireDependency(name) {
  try {
    return createRequire(path.join(NODE_DIR, "package.json"))(name);
  } catch (e) {
    if (e.code === "MODULE_NOT_FOUND") throw new Error(`${name} is missing: run "film setup" once on this machine`);
    throw e;
  }
}

function run(cmd, args, opts = {}) {
  const r = spawnSync(cmd, args, { stdio: "inherit", ...opts });
  if (r.error) throw r.error;
  if (r.status) throw new Error(`${path.basename(cmd)} ${args.slice(0, 2).join(" ")} exited ${r.status}`);
}

const same = (a, b) => existsSync(a) && existsSync(b) && readFileSync(a).equals(readFileSync(b));

function nodeModules() {
  mkdirSync(NODE_DIR, { recursive: true });
  const lock = path.join(NODE_DIR, "package-lock.json");
  if (same(path.join(ENGINE, "package-lock.json"), lock) && existsSync(path.join(NODE_DIR, "node_modules", "playwright-core"))) return;
  for (const f of ["package.json", "package-lock.json"]) copyFileSync(path.join(ENGINE, f), path.join(NODE_DIR, f));
  run("npm", ["ci", "--no-audit", "--no-fund"], { cwd: NODE_DIR });
}

function pythonEnv() {
  const pinned = path.join(CACHE, "venv", "requirements.txt");
  if (same(path.join(ENGINE, "requirements.txt"), pinned)) return;
  if (!existsSync(PYTHON)) run("python3", ["-m", "venv", path.join(CACHE, "venv")]);
  run(PYTHON, ["-m", "pip", "install", "-q", "-r", path.join(ENGINE, "requirements.txt")]);
  copyFileSync(path.join(ENGINE, "requirements.txt"), pinned);
}

export function setup() {
  nodeModules();
  // Playwright deletes browsers it thinks unused, and those may belong to another project on this machine.
  run(process.execPath, [path.join(NODE_DIR, "node_modules", "playwright-core", "cli.js"), "install", "chromium"], { env: { ...process.env, PLAYWRIGHT_SKIP_BROWSER_GC: "1" } });
  pythonEnv();
  run(PYTHON, [path.join(ENGINE, "whisper_model.py")]);
  mkdirSync(VOICE_CACHE, { recursive: true });
}

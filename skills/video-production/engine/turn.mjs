import { spawn } from "node:child_process";
import path from "node:path";
import { ENGINE } from "./mounts.mjs";
import { CACHE, PYTHON } from "./setup.mjs";

/** Runs a heavy render once no other one is running on this machine: two at once take longer than one after the other. */
export async function inTurn(render) {
  const lock = spawn(PYTHON, [path.join(ENGINE, "turn.py"), path.join(CACHE, "render.lock")], { stdio: ["pipe", "pipe", "inherit"] });
  await new Promise((held, no) => {
    lock.stdout.once("data", held);
    lock.once("error", e => no(new Error(`${e.message}: run "film setup" once on this machine`)));
    lock.once("close", code => no(new Error(`the render lock ended with ${code}`)));
  });
  try {
    return await render();
  } finally {
    lock.stdin.end();
  }
}

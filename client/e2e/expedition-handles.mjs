// Exercise the actual generated functions with a fresh WebGL2 context.
// No field server, save or gameplay context is involved.
import assert from "node:assert/strict";
import { mkdtemp, readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { join } from "node:path";
import { chromium, webkit } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const engine = process.argv.includes("--webkit") ? webkit : chromium;
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const scratch = fileURLToPath(new URL("../tmp/", import.meta.url));
const glue = await readFile(
  join(scratch, "expedition-" + port, "web/index.js"),
  "utf8",
);
function section(from, until) {
  const start = glue.indexOf(from);
  const end = glue.indexOf(until, start);
  assert(start >= 0 && end > start, "Missing web export fragment " + from);
  return glue.slice(start, end);
}
const kinds = [
  "Buffers",
  "Textures",
  "VertexArrays",
  "Framebuffers",
  "Renderbuffers",
];
const calls = [
  ...kinds.flatMap((k) => ["Gen" + k, "Delete" + k]),
  "FenceSync",
  "DeleteSync",
];
const functions = calls
  .map((name) => section("var _emscripten_gl" + name + "=", ";var _gl" + name))
  .join(";\n");
const dir = await mkdtemp(join(scratch, "handles-web-"));
const context = await engine.launchPersistentContext(join(dir, "profile"), {
  headless: true,
  ...(engine === chromium && process.platform === "darwin"
    ? { channel: "chrome", args: ["--use-angle=metal"] }
    : {}),
});
try {
  const page = await context.newPage();
  await page.addScriptTag({
    content: [
      'var GLctx=document.createElement("canvas").getContext("webgl2");',
      "var HEAP32=new Int32Array(10);",
      section("var GL={counter:1,", ",getSource:") + "};",
      functions,
    ].join("\n"),
  });
  const result = await page.evaluate((kinds) => {
    const ids = [];
    for (const name of kinds) {
      const gen = window["_emscripten_glGen" + name];
      const del = window["_emscripten_glDelete" + name];
      gen(2, 0);
      const [first, second] = HEAP32;
      HEAP32.set([first, first, 0]);
      del(3, 0);
      gen(2, 0);
      if (HEAP32[0] !== first) throw Error(name + " didn't reuse its own ID");
      ids.push(second, ...HEAP32.slice(0, 2));
    }
    const fence = () =>
      window._emscripten_glFenceSync(GLctx.SYNC_GPU_COMMANDS_COMPLETE, 0);
    const old = fence();
    window._emscripten_glDeleteSync(old);
    ids.push(fence());
    if (ids.at(-1) !== old) throw Error("sync ID wasn't reused");
    const fresh = GL.counter;
    for (let i = 0; i < 200; i++) {
      for (const name of kinds) {
        window["_emscripten_glGen" + name](3, 0);
        window["_emscripten_glDelete" + name](3, 0);
      }
      window._emscripten_glDeleteSync(fence());
    }
    return {
      ids,
      growth: GL.counter - fresh,
      error: GLctx.getError(),
      lost: GLctx.isContextLost(),
    };
  }, kinds);
  console.log(result);
  assert(!result.lost);
  assert.equal(result.error, 0);
  assert.equal(result.growth, kinds.length * 3 + 1);
  assert(result.ids.every((id) => id > 0));
  assert.equal(new Set(result.ids).size, result.ids.length);
} finally {
  await closeProofBrowser(context, dir);
}

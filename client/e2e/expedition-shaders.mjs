import { chromium, webkit } from "@playwright/test";
import { readFileSync, mkdtempSync, rmdirSync } from "node:fs";
import assert from "node:assert/strict";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { closeProofBrowser } from "./expedition-cleanup.mjs";
const root = fileURLToPath(new URL("../../", import.meta.url));
const engine = process.argv.includes("--webkit") ? webkit : chromium;
const dir = mkdtempSync(join(root, "client/tmp/shader-check-"));
let ctx;
try {
  ctx = await engine.launchPersistentContext(join(dir, "profile"), {
    headless: true,
    ...(engine === chromium && process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = await ctx.newPage();
  await page.addScriptTag({
    content:
      readFileSync(join(root, "scripts/expedition_shaders.js"), "utf8") +
      ";window.schedule=fieldShaders;",
  });
  const result = await page.evaluate(async () => {
    const gl = document.createElement("canvas").getContext("webgl2");
    const header =
      "#version 300 es\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define BASE_PASS\n#define APPLY_TONEMAPPING\n#define MAX_ROUGHNESS_LOD 7.0\n";
    const shaders = [];
    const original = gl.createShader.bind(gl);
    gl.createShader = (type) => {
      const s = original(type);
      shaders.push(s);
      return s;
    };
    const outputs = [];
    for (const mode of [
      "\n",
      "\n#define USE_INSTANCING\n",
      "#define MODE_RENDER_DEPTH\n",
    ]) {
      const code =
        header +
        mode +
        "#ifdef MODE_RENDER_DEPTH\n#error expected_failure\n#endif\nvoid main(){gl_Position=vec4(1.0);}";
      const next = schedule.source(
        gl,
        schedule.create(gl, gl.VERTEX_SHADER),
        code,
      );
      schedule.compile(gl, next);
      outputs.push([
        gl.getShaderParameter(next, gl.COMPILE_STATUS),
        gl.getShaderInfoLog(next).includes("expected_failure"),
        gl.getShaderSource(next) === code,
      ]);
      gl.deleteShader(next);
    }
    await Promise.resolve();
    return [
      outputs,
      shaders.length,
      shaders.filter((s) => gl.isShader(s)).length,
      gl.getError(),
    ];
  });
  console.log(engine.name(), JSON.stringify(result));
  assert.deepEqual(result, [
    [
      [true, false, true],
      [true, false, true],
      [false, true, true],
    ],
    6,
    0,
    0,
  ]);
} finally {
  await closeProofBrowser(ctx, dir);
  rmdirSync(dir);
}

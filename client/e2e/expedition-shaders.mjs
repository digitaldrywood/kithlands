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
      "#version 300 es\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define BASE_PASS\n#define APPLY_TONEMAPPING\n#define MAX_ROUGHNESS_LOD 7.0\n\n#define MAX_DECALS 64\n";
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
    const programs = [];
    const create = gl.createProgram.bind(gl);
    gl.createProgram = () => {
      const program = create();
      programs.push(program);
      return program;
    };
    const links = [];
    for (const mode of [
      "\n",
      "\n#define USE_INSTANCING\n",
      "#define MODE_RENDER_DEPTH\n",
    ]) {
      const handle = schedule.program(gl);
      const stages = [
        [
          gl.VERTEX_SHADER,
          "out highp vec4 tint; void main(){tint=gl_Position=vec4(1.0);}",
        ],
        [
          gl.FRAGMENT_SHADER,
          "precision highp float;\n#ifdef USE_INSTANCING\nin vec3 tint;\n#else\nin vec4 tint;\n#endif\nout vec4 color; void main(){color=vec4(tint.xyz,1.0);}",
        ],
      ].map(([type, body]) => {
        const shader = schedule.source(
          gl,
          schedule.create(gl, type),
          header + mode + body,
        );
        schedule.compile(gl, shader);
        schedule.attach(gl, handle, shader);
        return shader;
      });
      const program = schedule.link(gl, handle);
      const attached = gl.getAttachedShaders(program);
      links.push([
        gl.getProgramParameter(program, gl.LINK_STATUS),
        stages.every((shader) => attached.includes(shader)),
        program === handle,
      ]);
      gl.deleteProgram(program);
      for (const shader of stages) gl.deleteShader(shader);
    }
    await Promise.resolve();
    return [
      outputs,
      links,
      programs.length,
      programs.filter((p) => gl.isProgram(p)).length,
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
    [
      [true, true, true],
      [false, true, false],
      [true, true, false],
    ],
    6,
    0,
    18,
    0,
    0,
  ]);
} finally {
  await closeProofBrowser(ctx, dir);
  rmdirSync(dir);
}

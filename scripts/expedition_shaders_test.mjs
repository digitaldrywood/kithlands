import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { runInNewContext } from "node:vm";

const script = readFileSync(new URL("expedition_shaders.js", import.meta.url), "utf8");
const scheduler = runInNewContext(script + "\nfieldShaders", { queueMicrotask });
const header = "#version 300 es\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define BASE_PASS\n#define APPLY_TONEMAPPING\n#define MAX_ROUGHNESS_LOD 7.0\n";
const base = header + "\nvoid main() {}";
const instanced = header + "\n#define USE_INSTANCING\nvoid main() {}";
const depth = header + "#define MODE_RENDER_DEPTH\nvoid main() {}";
const both = header + "#define MODE_RENDER_DEPTH \n#define USE_INSTANCING\nvoid main() {}";

function context() {
  const live = new Set();
  const calls = [];
  return {
    calls,
    live,
    createShader(type) {
      const shader = { type };
      live.add(shader);
      return shader;
    },
    deleteShader(shader) {
      assert(live.delete(shader));
    },
    shaderSource(shader, code) {
      assert(live.has(shader));
      shader.code = code;
    },
    compileShader(shader) {
      assert(live.has(shader));
      shader.error = shader.code === depth ? "invalid depth" : "";
      calls.push(shader);
    },
    isContextLost: () => false,
  };
}

function compile(gl, type, code) {
  const shader = scheduler.source(gl, scheduler.create(gl, type), code);
  scheduler.compile(gl, shader);
  assert.equal(shader.type, type);
  assert.equal(shader.code, code);
  return shader;
}

test("interleaved stages use each compiled object once and retain its error", async () => {
  const gl = context();
  for (const [index, code] of [base, instanced, depth, both].entries()) {
    for (const type of [0, 1]) {
      const shader = compile(gl, type, code);
      assert.equal(shader, gl.calls[4 * type + index]);
      assert.equal(shader.error, code === depth ? "invalid depth" : "");
    }
  }
  await Promise.resolve();
  assert.equal(gl.calls.length, 8);
  assert.equal(gl.live.size, 8);
});

test("unexpected source, context loss and unfinished batches release pending shaders", async () => {
  for (const lost of [false, true]) {
    const gl = context();
    compile(gl, 1, base);
    assert.equal(gl.live.size, 4);
    gl.isContextLost = () => lost;
    compile(gl, 1, lost ? instanced : "different material");
    assert.equal(gl.live.size, 2);
  }
  const gl = context();
  compile(gl, 1, base);
  const other = context();
  compile(other, 1, instanced);
  assert.equal(other.calls.length, 1);
  await Promise.resolve();
  assert.equal(gl.live.size, 1);
  assert.equal(other.live.size, 1);
});

test("replacing source or recompiling uses the original handle", () => {
  const gl = context();
  compile(gl, 1, base);
  const shader = scheduler.source(gl, scheduler.create(gl, 1), instanced);
  assert.equal(scheduler.source(gl, shader, "revised"), shader);
  scheduler.compile(gl, shader);
  scheduler.compile(gl, shader);
  assert.equal(gl.calls.length, 6);
  assert.equal(gl.calls.at(-1), shader);
  assert.equal(shader.code, "revised");
});

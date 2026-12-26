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

function renderer() {
  const programs = new Set();
  const links = [];
  return {
    ...context(),
    programs,
    links,
    createProgram() {
      const handle = { stages: [] };
      programs.add(handle);
      return handle;
    },
    attachShader(handle, shader) {
      assert(this.live.has(shader));
      handle.stages.push(shader);
    },
    linkProgram(handle) {
      links.push(handle);
      handle.failed = handle.stages.some((shader) => shader.error);
    },
    deleteProgram(handle) {
      assert(programs.delete(handle));
    },
  };
}

function pair(gl, code) {
  return [compile(gl, 1, code), compile(gl, 2, code)];
}

function attach(gl, stages) {
  const handle = scheduler.program(gl);
  for (const stage of stages) scheduler.attach(gl, handle, stage);
  return handle;
}

test("links each exact stage pair once and preserves a failed variant", async () => {
  const gl = renderer();
  for (const code of [base, instanced, depth, both]) {
    const stages = pair(gl, code);
    const handle = scheduler.link(gl, attach(gl, stages));
    assert.equal(gl.links.length, 4);
    assert(gl.programs.has(handle));
    assert.deepEqual(handle.stages, stages);
    assert.equal(handle.failed, code === depth);
  }
  await Promise.resolve();
  assert.equal(gl.programs.size, 4);
});

test("unused links expire and changed programs link normally", async () => {
  for (const action of ["feedback", "source", "compile", "lost", "order", "skip"]) {
    const gl = renderer();
    scheduler.link(gl, attach(gl, pair(gl, base)));
    const stages = pair(gl, instanced);
    if (action === "order") stages.reverse();
    if (action === "compile") scheduler.compile(gl, stages[0]);
    if (action === "source") {
      for (const stage of stages) scheduler.source(gl, stage, "changed");
    }
    if (action === "lost") gl.isContextLost = () => true;
    if (action !== "skip") {
      const handle = attach(gl, stages);
      if (action === "feedback") scheduler.invalidate(handle);
      assert.equal(scheduler.link(gl, handle), handle);
      assert.equal(gl.links.at(-1), handle);
    }
    await Promise.resolve();
    assert.equal(gl.programs.size, action === "skip" ? 1 : 2);
  }
});

test("Godot 4.8 puts all four passes after the decal limit", async () => {
  for (const limit of [16, 64]) {
    const gl = renderer();
    const start = header + "\n#define MAX_DECALS " + limit + "\n";
    const passes = ["\n", "\n#define USE_INSTANCING\n", "#define MODE_RENDER_DEPTH\n", "#define MODE_RENDER_DEPTH \n#define USE_INSTANCING\n"];
    for (const pass of passes) {
      const stages = pair(gl, start + pass + "\nvoid main() {}");
      const handle = scheduler.link(gl, attach(gl, stages));
      assert.deepEqual(handle.stages, stages);
    }
    await Promise.resolve();
    assert.equal(gl.calls.length, 8);
    assert.equal(gl.links.length, 4);
    assert.equal(gl.live.size, 8);
    assert.equal(gl.programs.size, 4);
  }
});

test("an expired shader batch cannot be linked later", async () => {
  const gl = renderer();
  const stages = pair(gl, base);
  await Promise.resolve();
  const handle = attach(gl, stages);
  assert.equal(scheduler.link(gl, handle), handle);
  assert.equal(gl.links.length, 1);
});

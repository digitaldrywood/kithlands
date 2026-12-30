import assert from "node:assert/strict";
import { addFirstWalks } from "../client/e2e/expedition-paths.mjs";
import { readFileSync } from "node:fs";
import { gzipSync } from "node:zlib";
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

const cacheScript = readFileSync(new URL("expedition_shader_cache.js", import.meta.url), "utf8");
const engine = "kith-" + "a".repeat(64);
const pack = "kith-" + "b".repeat(64) + ".pck";
const fragment = "#version 300 es\n#define DISABLE_LIGHTMAP\n\nvoid main() {}";
const vertex = fragment + "\n";

function startup(store, fetch) {
  const deadlines = [];
  const setTimeout = (run, ms) => deadlines.push({ run, ms });
  const env = { queueMicrotask, setTimeout, caches: { open: async () => store }, Blob, Response, btoa, DecompressionStream, fetch };
  env.window = env;
  const api = runInNewContext(cacheScript + "\n" + script + "\nfieldShaders", env);
  const cache = env.kithlandsShaderCache;
  const gl = {
    ...renderer(),
    flush() {},
    FRAGMENT_SHADER: 1,
    VERTEX_SHADER: 2,
    getContextAttributes: () => ({ preserveDrawingBuffer: true, depth: true, premultipliedAlpha: true }),
    getExtension: (name) => name === "KHR_parallel_shader_compile",
  };
  gl.canvas = { getContext: () => gl };
  function link(frag, vert) {
    const handle = api.program(gl);
    for (const [type, code] of [[1, frag], [2, vert]]) {
      const shader = api.source(gl, api.create(gl, type), code);
      api.compile(gl, shader);
      api.attach(gl, handle, shader);
    }
    return api.link(gl, handle);
  }
  return { gl, cache, link, deadlines };
}

async function savedShaders() {
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  const { gl, cache, link } = startup(store);
  await cache.start(gl.canvas, engine, pack);
  link(fragment, vertex);
  link(fragment + " ", vertex + " ");
  await cache.finish(true);
  assert(store.response);
  return store;
}

test("returning shader cache reuses exact pairs once and deletes unused GPU handles", async () => {
  const { gl, cache, link } = startup(await savedShaders());
  await cache.start(gl.canvas, engine, pack);
  assert.equal(gl.links.length, 2);
  const original = link(fragment, vertex);
  assert.equal(original, gl.links[0]);
  assert.notEqual(link(fragment, vertex), original);
  await cache.finish(true);
  assert.equal(gl.links.length, 3);
  assert.equal(gl.programs.size, 2);
  assert.equal(gl.live.size, 4);
});

test("changed shader stage, order, or lost context cannot use a cached link", async () => {
  const store = await savedShaders();
  for (const [left, right, lost] of [[fragment, vertex + "  "], [vertex, fragment], [fragment, vertex, true]]) {
    const { gl, cache, link } = startup(store);
    await cache.start(gl.canvas, engine, pack);
    if (lost) gl.isContextLost = () => true;
    const handle = link(left, right);
    assert.equal(handle, gl.links[2]);
    assert.deepEqual(handle.stages.map((item) => item.code), [left, right]);
    cache.finish(false);
    assert.equal(gl.programs.size, 1);
    assert.equal(gl.live.size, 2);
  }
});

test("shader cache declines old builds, malformed data, denied storage and late reads", async () => {
  const saved = await savedShaders();
  const headers = saved.response.headers;
  for (const store of [
    { match: async () => new Response("{}", { headers }) },
    { match: async () => new Response("not JSON", { headers }) },
    { match: async () => new Response(" ".repeat(2097153), { headers }) },
    { match: saved.match, changed: true },
    { match: async () => { throw Error(); }, put: async () => { throw Error(); } },
  ]) {
    const { gl, cache, link } = startup(store);
    await cache.start(gl.canvas, engine, store.changed ? engine + ".pck" : pack);
    assert.equal(gl.links.length, 0);
    link(fragment, vertex);
    await cache.finish(true);
    assert.equal(gl.programs.size, 1);
  }
  const { gl, cache, link } = startup(saved);
  const pending = cache.start(gl.canvas, engine, pack);
  link(fragment, vertex);
  await pending;
  assert.equal(gl.links.length, 1);
  cache.finish(false);
});

test("cold arrivals use verified common pairs until a local sample is available", async () => {
  const saved = await savedShaders();
  const seed = "1f".repeat(32);
  const packed = gzipSync(await saved.response.clone().text());
  for (const mode of ["cold", "warm", "damaged", "oversized", "missing", "offline"]) {
    const requests = [];
    const { gl, cache, link } = startup(mode === "warm" ? saved : { match: async () => null }, async (url, init) => {
      requests.push([url, init.integrity]);
      if (mode === "offline") throw Error();
      if (mode === "missing") return new Response(null, { status: 404 });
      if (mode === "damaged") return new Response("invalid");
      if (mode === "oversized") return new Response(gzipSync(" ".repeat(2097153)));
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, seed);
    assert.deepEqual(requests, mode === "warm" ? [] : [
      ["arrival.bin?" + seed, "sha256-" + Buffer.from(seed, "hex").toString("base64")],
    ]);
    assert.equal(gl.links.length, ["warm", "cold"].includes(mode) ? 2 : 0);
    assert.equal(link(fragment, vertex), gl.links[0]);
    cache.finish(false);
    assert.equal(gl.programs.size, 1);
  }
});

test("cold arrivals prepare only the current homeland or shared fallback", async () => {
  const saved = await savedShaders();
  const data = await saved.response.clone().json();
  data.programs = data.pairs;
  data.origins = { fenn: [0, 1], rook: [1] };
  data.pairs = [0];
  const packed = gzipSync(JSON.stringify(data));
  for (const origin of ["fenn", "rook", "alden", "", "constructor"]) {
    const { gl, cache, link } = startup({ match: async () => undefined }, async () => new Response(packed));
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), origin);
    assert.equal(gl.links.length, origin === "fenn" ? 2 : 1);
    const suffix = origin === "rook" ? " " : "";
    assert.equal(link(fragment + suffix, vertex + suffix), gl.links[0]);
    cache.finish(false);
    assert.equal(gl.programs.size, 1);
  }
});

test("Alden keeps one exact terrain lighting pair for the first turn across cold and local arrivals", async () => {
  const terrain = "\n#define DO_SIDE_CHECK\n#define COLOR_USED\nfloat m_natural_rock;\n";
  const ground = header + terrain;
  const lit = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n" +
    "#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_SPOT\n#define DISABLE_LIGHT_AREA\n" +
    "#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define SHADOW_MODE_PCF_5\n" +
    "#define BASE_PASS\n#define USE_ADDITIVE_LIGHTING\n#define MAX_ROUGHNESS_LOD 7.0\n" + terrain;
  const packed = gzipSync(JSON.stringify({ blocks: [ground, ground + " "], pairs: [[[0], [1]]] }));
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  let requests = 0;
  for (const mode of ["cold", "local", "expired", "changed", "lost", "cancel", "other"]) {
    const { gl, cache, link, deadlines } = startup(store, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), mode === "other" ? "rook" : "alden");
    assert.equal(gl.links.length, mode === "other" ? 1 : 2);
    assert.equal(link(ground, ground + " "), gl.links[0]);
    await cache.finish(mode !== "cancel");
    if (mode === "cancel" || mode === "other") {
      assert.equal(deadlines.length, 0);
      assert.equal(gl.programs.size, 1);
      assert.equal(gl.live.size, 2);
      continue;
    }
    assert.equal(requests, 1);
    assert.equal((await store.response.clone().json()).pairs.length, 1);
    assert.equal(deadlines.length, 1);
    assert.equal(deadlines[0].ms, 30000);
    if (mode === "expired") {
      deadlines[0].run();
      assert.equal(gl.programs.size, 1);
      assert.equal(gl.live.size, 2);
      assert.notEqual(link(lit, lit + " "), gl.links[1]);
      continue;
    }
    if (mode === "lost") gl.isContextLost = () => true;
    const turned = link(lit, lit + (mode === "changed" ? "  " : " "));
    assert.equal(turned === gl.links[1], mode === "cold" || mode === "local");
    deadlines[0].run();
    assert.equal(gl.programs.size, 2);
    assert.equal(gl.live.size, 4);
    assert.notEqual(link(lit, lit + " "), turned);
  }
});

test("starter walks share exact compiled passes across reload and leave other homelands alone", async () => {
  const flags = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n";
  const combined = flags + "#define DISABLE_LIGHT_AREA\n#define USE_DEPTH_FOG\n";
  const spot = combined.replace("#define DISABLE_LIGHT_AREA", "#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_AREA");
  const trail = header + "float m_shelf; float m_footprint;";
  const lava = combined + "float m_grain; float m_vent;";
  const lit = lava.replace(combined, spot);
  const grove = spot + "#define COLOR_USED\n#define USE_ADDITIVE_LIGHTING\nfloat m_natural_rock;";
  const stages = [base, trail, lava, grove];
  const data = {
    blocks: stages.flatMap(code => [code, code + " "]),
    programs: stages.map((_, i) => [[2 * i], [2 * i + 1]]),
    pairs: [0],
    origins: { alden: [0], rook: [0, 2], mira: [0], sol: [0] },
  };
  const legacy = structuredClone(data);
  const packed = gzipSync(JSON.stringify(addFirstWalks(data)));
  assert.deepEqual(data.origins, { alden: [0, 1], rook: [0, 2, 4], mira: [0, 1, 3], sol: [0] });
  assert.deepEqual(data.walks, { alden: 1, rook: 1, mira: 2 });
  const older = structuredClone(data);
  older.origins.mira.splice(1, 1);
  older.walks.mira = 1;
  assert.deepEqual(addFirstWalks(older), data);
  assert.deepEqual(addFirstWalks(structuredClone(data)), data);
  for (const [hero, exit] of Object.entries({ alden: trail, rook: lit, mira: grove, sol: null })) {
    const store = {
      match: async () => store.response?.clone(),
      put: async (_, response) => { store.response = response; },
    };
    let requests = 0;
    for (const mode of ["legacy", "upgrade", "local", "expired"]) {
      const { gl, cache, link, deadlines } = startup(store, async () => {
        requests++;
        return new Response(mode === "legacy" ? gzipSync(JSON.stringify(legacy)) : packed);
      });
      const old = mode === "legacy";
      await cache.start(gl.canvas, engine, pack, (old ? "aa" : "bb").repeat(32), hero);
      assert.equal(gl.links.length, (old ? legacy : data).origins[hero].length);
      for (const id of legacy.origins[hero]) link(stages[id], stages[id] + " ");
      await cache.finish(true);
      if (!exit || old) {
        assert.equal(deadlines.length, 0);
        continue;
      }
      assert.equal(requests, 2);
      assert.equal(deadlines.length, 1);
      const program = gl.links.at(-1);
      if (mode === "expired") {
        deadlines[0].run();
        assert(!gl.programs.has(program));
      } else {
        assert.equal(link(exit, exit + " "), program);
        deadlines[0].run();
        assert(gl.programs.has(program));
      }
    }
  }
});

test("Alden reserves only seven street-lit outfit and footprint pairs across a reload", async () => {
  const start = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n";
  const flags = "#define DISABLE_LIGHT_AREA\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n";
  const names = ["m_pattern; float m_canopy_or_bed", "m_field_lead", "m_footprint_grade", "m_flex",
    "m_hide_tile", "m_pattern", "m_finish", "m_fibers", "m_footprint_grade", "m_pattern"];
  const source = names.map((name, i) => start + flags + "float " + name + "; float u" + i + ";");
  const lit = source.map(code => start + "#define DISABLE_LIGHT_OMNI\n" + code.slice(start.length));
  const packed = gzipSync(JSON.stringify({
    blocks: source.flatMap(code => [code, code + " "]),
    pairs: source.map((_, i) => [[2 * i], [2 * i + 1]]),
  }));
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  let requests = 0;
  for (const mode of ["cold", "local", "cancel", "lost", "expired", "other"]) {
    const { gl, cache, link, deadlines } = startup(store, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), mode === "other" ? "rook" : "alden");
    assert.equal(gl.links.length, source.length + (mode === "other" ? 0 : 7));
    for (const [i, code] of source.entries()) assert.equal(link(code, code + " "), gl.links[i]);
    if (mode === "lost") gl.isContextLost = () => true;
    await cache.finish(mode !== "cancel");
    if (["cancel", "lost", "other"].includes(mode)) {
      assert.equal(deadlines.length, 0);
      assert.equal(gl.programs.size, source.length);
      continue;
    }
    assert.equal(requests, 1);
    assert.equal((await store.response.clone().json()).pairs.length, source.length + 7);
    assert.equal(deadlines.length, 1);
    if (mode === "expired") {
      deadlines[0].run();
      assert.equal(gl.programs.size, source.length);
      continue;
    }
    for (const [i, code] of lit.slice(2, 9).entries()) {
      assert.equal(link(code, code + " "), gl.links[source.length + i]);
    }
    deadlines[0].run();
    assert.equal(gl.programs.size, source.length + 7);
  }
});

test("Alden retains at most twelve unused local terrain programs and releases them on expiry", async () => {
  const terrain = Array.from({ length: 14 }, (_, i) => fragment + "\n#define USE_ADDITIVE_LIGHTING\nfloat m_natural_rock_" + i + ";");
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  const first = startup(store);
  await first.cache.start(first.gl.canvas, engine, pack, undefined, "alden");
  for (const stage of [base, ...terrain]) first.link(stage, stage + " ");
  await first.cache.finish(true);
  for (const mode of ["lost", "cancel", "expired", "turn"]) {
    const { gl, cache, link, deadlines } = startup(store);
    await cache.start(gl.canvas, engine, pack, undefined, "alden");
    assert.equal(gl.links.length, 15);
    assert.equal(link(base, base + " "), gl.links[0]);
    gl.isContextLost = () => mode === "lost";
    await cache.finish(mode !== "cancel");
    if (mode === "lost" || mode === "cancel") {
      assert.equal(deadlines.length, 0);
      assert.equal(gl.programs.size, 1);
      assert.equal(gl.live.size, 2);
      continue;
    }
    assert.equal(gl.programs.size, 13);
    assert.equal(gl.live.size, 26);
    assert.equal(deadlines.length, 1);
    if (mode === "turn") {
      assert.equal(link(terrain[11], terrain[11] + " "), gl.links[12]);
      assert.notEqual(link(terrain[12], terrain[12] + " "), gl.links[13]);
    }
    deadlines[0].run();
    assert.equal(gl.programs.size, mode === "turn" ? 3 : 1);
    assert.equal(gl.live.size, mode === "turn" ? 6 : 2);
  }
});

test("A foggy road can reuse a matching warning with or without nearby lights", async () => {
  const prefix = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n";
  const effect = "#define DISABLE_LIGHT_SPOT\n#define USE_DEPTH_FOG\nfloat m_spill_origin;";
  const lit = prefix + effect;
  const dark = prefix + "#define DISABLE_LIGHT_OMNI\n" + effect;
  for (const mode of ["lit", "both", "lost", "changed", "expired", "cancel", "mismatch", "vale"]) {
    const blocks = [lit, mode === "mismatch" ? vertex : lit + " ", dark, dark + " "];
    const pairs = mode === "both" ? [[[0], [1]], [[2], [3]]] : [[[0], [1]]];
    const packed = gzipSync(JSON.stringify({ blocks, pairs }));
    const { gl, cache, link, deadlines } = startup({ match: async () => null }, async () => new Response(packed));
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), mode === "vale" ? "vale" : "");
    const eligible = mode !== "mismatch" && mode !== "vale";
    assert.equal(gl.links.length, eligible ? 2 : 1);
    assert.equal(link(lit, blocks[1]), gl.links[0]);
    await cache.finish(mode !== "cancel");
    if (!eligible || mode === "cancel") {
      assert.equal(deadlines.length, 0);
      assert.equal(gl.programs.size, 1);
      continue;
    }
    if (mode === "lost") gl.isContextLost = () => true;
    if (mode === "expired") deadlines[0].run();
    const warning = link(dark, mode === "changed" ? dark + "  " : dark + " ");
    assert.equal(warning === gl.links[1], mode === "lit" || mode === "both");
    if (mode !== "expired") deadlines[0].run();
    assert.equal(gl.programs.size, 2);
    assert.equal(gl.live.size, 4);
  }
});

test("Returning on the road keeps twelve exact light, equipment and contact programs for the first fight", async () => {
  const rock = fragment + "\n#define USE_ADDITIVE_LIGHTING\n#define USE_INSTANCING\nfloat m_natural_rock;";
  const flat = header + "#define MODE_UNSHADED\n";
  const gear = flat + "#define COLOR_USED\nfloat m_roughness_texture_channel;";
  const contact = flat + "smoothstep(0.04, 0.96, m_r)";
  const ignored = [rock + "\n#define DISABLE_LIGHT_OMNI", flat, fragment + "\nfloat m_natural_rock;"];
  const extras = Array.from({ length: 10 }, (_, i) => gear + "float tint" + i + ";");
  const stages = [...ignored, rock, gear, contact, ...extras];
  const packed = gzipSync(JSON.stringify({
    blocks: stages.flatMap(stage => [stage, stage + " "]),
    pairs: stages.map((_, i) => [[2 * i], [2 * i + 1]]),
  }));
  for (const mode of ["road", "origin", "cancel", "lost", "expired"]) {
    const { gl, cache, link, deadlines } = startup({ match: async () => null }, async () => new Response(packed));
    const origin = mode === "origin" ? "fenn" : "";
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), origin);
    assert.equal(gl.links.length, stages.length);
    gl.isContextLost = () => mode === "lost";
    await cache.finish(mode !== "cancel");
    if (mode !== "road" && mode !== "expired") {
      assert.equal(deadlines.length, 0);
      assert.equal(gl.programs.size, 0);
      continue;
    }
    assert.equal(gl.programs.size, 12);
    assert.equal(deadlines[0].ms, 30000);
    if (mode === "road") {
      for (const stage of [rock, gear, contact]) {
        assert.equal(link(stage, stage + " "), gl.links[stages.indexOf(stage)]);
      }
    }
    deadlines[0].run();
    assert.equal(gl.programs.size, mode === "road" ? 3 : 0);
    assert.equal(gl.live.size, mode === "road" ? 6 : 0);
  }
});

test("A local road reload can still reuse the first unseen terrain pass without growing the cache", async () => {
  const rock = fragment + "\n#define USE_ADDITIVE_LIGHTING\n#define DISABLE_LIGHT_SPOT\n#define USE_INSTANCING\nfloat m_natural_rock;";
  const packed = gzipSync(JSON.stringify({ blocks: [fragment, vertex, rock, rock + " "], pairs: [[[0], [1]], [[2], [3]]] }));
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  let requests = 0;
  for (let i = 0; i < 3; i++) {
    const { gl, cache, link, deadlines } = startup(store, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), "");
    assert.equal(gl.links.length, 2);
    assert.equal(link(fragment, vertex), gl.links[0]);
    await cache.finish(true);
    assert.equal((await store.response.clone().json()).pairs.length, 2);
    assert.equal(link(rock, rock + " "), gl.links[1]);
    deadlines[0].run();
  }
  assert.equal(requests, 1);
});

test("Optional terrain does not displace a full arrival cache", async () => {
  const rock = fragment + "\n#define USE_ADDITIVE_LIGHTING\n#define DISABLE_LIGHT_SPOT\n#define USE_INSTANCING\nfloat m_natural_rock;";
  const packed = gzipSync(JSON.stringify({
    blocks: [rock + "x".repeat(24000), rock + "y".repeat(24000)],
    pairs: [[[0], [1]]],
  }));
  const store = {
    match: async () => null,
    put: async (_, response) => { store.response = response; },
  };
  const { gl, cache, link, deadlines } = startup(store, async () => new Response(packed));
  await cache.start(gl.canvas, engine, pack, "1f".repeat(32), "");
  for (let i = 0; i < 9; i++) {
    const data = "x".repeat(113 * 1024) + i;
    link(fragment + data, vertex + data);
  }
  await cache.finish(true);
  assert.equal((await store.response.json()).pairs.length, 9);
  deadlines[0].run();
});

test("Vale reuses at most 42 prepared mill, camp, light and wing programs after arrival", async () => {
  const mill = Array.from({ length: 18 }, (_, i) =>
    fragment + "\nfloat " + (i < 10 ? "m_mill_cut" : "m_millrace") + i + ";");
  const camp = Array.from({ length: 6 }, (_, i) => fragment + "\nfloat m_paint, m_dyed" + i + ";");
  const lights = Array.from({ length: 11 }, (_, i) =>
    fragment + "\nfloat m_texture_emission, m_roughness_texture_channel" + i + ";");
  const halos = Array.from({ length: 5 }, (_, i) =>
    fragment + "\nfloat m_cover" + i + "=m_view_coverage(model_matrix[3].xyz);");
  const wings = Array.from({ length: 3 }, (_, i) => fragment + "\nfloat m_kiln_horn" + i + ";");
  const stages = [
    fragment, fragment + "\nfloat m_paint;", fragment + "\nfloat m_texture_emission;",
    fragment + "\nfloat m_kiln_horn, m_wing_lag;", base + "\nfloat m_kiln_horn;",
    ...camp, ...lights, ...mill, ...halos, ...wings,
  ];
  const packed = gzipSync(JSON.stringify({
    blocks: stages.flatMap(stage => [stage, stage + " "]),
    pairs: stages.map((_, i) => [[2 * i], [2 * i + 1]]),
  }));
  for (const origin of ["vale", "alden"]) {
    const { gl, cache, link, deadlines } = startup({ match: async () => null }, async () => new Response(packed));
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), origin);
    await cache.finish(true);
    assert.equal(gl.links.length, stages.length);
    if (origin === "alden") {
      assert.equal(deadlines.length, 0);
      assert.equal(gl.programs.size, 0);
      continue;
    }
    assert.equal(gl.programs.size, 42);
    assert.equal(gl.live.size, 84);
    for (const stage of [mill[0], mill[17], camp[5], lights[10], halos[4], wings[1]]) {
      assert.equal(link(stage, stage + " "), gl.links[stages.indexOf(stage)]);
    }
    assert.notEqual(link(wings[2], wings[2] + " "), gl.links[stages.indexOf(wings[2])]);
    assert.equal(deadlines[0].ms, 30000);
    deadlines[0].run();
    assert.equal(gl.programs.size, 7);
    assert.equal(gl.live.size, 14);
  }
});

test("riding submits separate exact mount programs once without disturbing a pending Vale crossing", async () => {
  const mill = fragment + "\nfloat m_millrace;";
  const coat = fragment + "\nfloat m_density;";
  const veil = fragment + "\nfloat m_departure;";
  const stages = [mill, coat, veil];
  const packed = gzipSync(JSON.stringify({
    blocks: stages.flatMap(stage => [stage, stage + " "]),
    programs: stages.map((_, i) => [[2 * i], [2 * i + 1]]),
    pairs: [0], saddle: [1, 2],
  }));
  let requests = 0;
  const { gl, cache, link, deadlines } = startup({ match: async () => null }, async () => {
    requests++;
    return new Response(packed);
  });
  await cache.start(gl.canvas, engine, pack, "1f".repeat(32), "vale");
  await cache.finish(true);
  assert.equal(gl.links.length, 1);
  assert.equal(requests, 1);
  await Promise.all([cache.ride(), cache.ride()]);
  assert.equal(requests, 2);
  assert.equal(gl.links.length, 3);
  assert.equal(link(coat, coat + " "), gl.links[1]);
  assert.equal(link(mill, mill + " "), gl.links[0]);
  assert.equal(deadlines.length, 2);
  deadlines.find(({ ms }) => ms === 3000).run();
  assert.equal(gl.programs.size, 2);
  assert.equal(gl.live.size, 4);
  assert.notEqual(link(veil, veil + " "), gl.links[2]);
  await cache.ride();
  assert.equal(requests, 2);
});

test("mount warming falls back on local reload, interruption, old seeds or unsupported graphics", async () => {
  for (const mode of ["reload", "lost", "old", "oversize", "offline", "cancel", "interrupted", "unsupported"]) {
    const store = await savedShaders();
    let requests = 0;
    const { gl, cache, link, deadlines } = startup(store, async () => {
      requests++;
      if (mode === "offline") throw Error();
      if (mode === "interrupted") cache.finish(false);
      return new Response(gzipSync(JSON.stringify({
        blocks: [fragment, vertex], programs: [[[0], [1]]],
        saddle: mode === "old" ? undefined : Array(mode === "oversize" ? 13 : 1).fill(0),
      })));
    });
    if (mode === "unsupported") gl.getExtension = () => false;
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32));
    await cache.finish(mode !== "cancel");
    assert.equal(requests, 0);
    if (mode === "lost") gl.isContextLost = () => true;
    await cache.ride();
    assert.equal(requests, ["lost", "cancel", "unsupported"].includes(mode) ? 0 : 1);
    assert.equal(deadlines.length, mode === "reload" ? 1 : 0);
    if (mode === "reload") {
      assert.equal(link(fragment, vertex), gl.links.at(-1));
      deadlines[0].run();
    }
    assert.equal(gl.programs.size, mode === "reload" ? 1 : 0);
  }
});

test("a fully matched cold seed still saves a local copy for the next visit", async () => {
  const sample = await savedShaders();
  const packed = gzipSync(await sample.response.clone().text());
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  let requests = 0;
  for (let visit = 0; visit < 2; visit++) {
    const { gl, cache, link } = startup(store, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), "fenn");
    assert.equal(gl.links.length, visit === 0 ? 2 : 1);
    assert.equal(link(fragment, vertex), gl.links[0]);
    await cache.finish(true);
    assert.equal(requests, 1);
  }
});

test("a warm sample belongs to the saved homeland", async () => {
  const sample = await savedShaders();
  const data = await sample.response.clone().json();
  data.programs = data.pairs;
  data.origins = { alden: [0], fenn: [1] };
  data.pairs = [0];
  const packed = gzipSync(JSON.stringify(data));
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  let requests = 0;
  for (const [origin, expected] of [["alden", 1], ["alden", 1], ["fenn", 2], ["fenn", 2]]) {
    const { gl, cache, link } = startup(store, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), origin);
    assert.equal(requests, expected);
    const suffix = origin === "fenn" ? " " : "";
    assert.equal(link(fragment + suffix, vertex + suffix), gl.links[0]);
    await cache.finish(true);
  }
});

test("failed preparation and interrupted startup release all unclaimed resources", async () => {
  const store = await savedShaders();
  for (const mode of ["unsupported", "allocation", "cancel"]) {
    const { gl, cache } = startup(store);
    if (mode === "unsupported") gl.getExtension = () => null;
    if (mode === "allocation") {
      const create = gl.createShader;
      gl.createShader = (type) => gl.live.size === 3 ? null : create(type);
    }
    await cache.start(gl.canvas, engine, pack);
    assert.equal(gl.live.size, mode === "cancel" ? 4 : 0);
    cache.finish(false);
    cache.finish(false);
    assert.equal(gl.programs.size, 0);
    assert.equal(gl.live.size, 0);
  }
});

test("first NPC interaction prepares up to three matching portrait lights without a second download", async () => {
  const material = "#define COLOR_USED\nvec4 m_metallic_texture_channel;\n";
  const variants = [instanced, depth, header, header, header, header].map((flag, i) => flag + material + i);
  const packed = gzipSync(JSON.stringify({
    blocks: variants.flatMap(code => [code, code + " "]),
    pairs: variants.map((_, i) => [[i * 2], [i * 2 + 1]]),
  }));
  const lit = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_SPOT\n#define DISABLE_LIGHT_AREA\n" +
    "#define DISABLE_REFLECTION_PROBE\n#define DISABLE_FOG\n#define USE_RADIANCE_MAP\n#define SHADOW_MODE_PCF_5\n" +
    "#define BASE_PASS\n#define USE_ADDITIVE_LIGHTING\n#define MAX_ROUGHNESS_LOD 7.0\n" + material + "2";
  for (const mode of ["exact", "directional", "expired", "lost", "cancel", "failed"]) {
    let requests = 0;
    const { gl, cache, link, deadlines } = startup({ match: async () => null }, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), "vale");
    await cache.finish(mode !== "cancel");
    assert.equal(gl.links.length, 6);
    assert.equal(gl.programs.size, 0);
    if (mode === "lost") gl.isContextLost = () => true;
    if (mode === "failed") gl.createShader = () => null;
    cache.greet(mode !== "directional");
    cache.greet();
    assert.equal(requests, 1);
    if (["cancel", "lost", "failed"].includes(mode)) {
      assert.equal(gl.programs.size, 0);
      assert.equal(gl.live.size, 0);
      continue;
    }
    assert.equal(gl.programs.size, 3);
    const match = mode === "exact" || mode === "directional";
    const source = mode === "directional"
      ? lit.replace("DISABLE_LIGHTMAP\n", "DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_OMNI\n")
      : lit;
    if (match) assert.equal(link(source, source + " "), gl.links[6]);
    deadlines.forEach(({ run }) => run());
    assert.equal(gl.programs.size, match ? 1 : 0);
    assert.equal(gl.live.size, gl.programs.size * 2);
    assert.notEqual(link(source, source + " "), gl.links[6]);
  }
});

test("Ropewalk uses the Vale archive and keeps its first fight ready across a local reload", async () => {
  const gear = fragment + "\n#define UV_USED\nfloat m_roughness_texture_channel;";
  const wing = fragment + "\nfloat m_wing_lag, m_kiln_horn;";
  const mark = fragment + "\n#define UV_USED\nfloat m_footprint;";
  const stages = [fragment, ...Array.from({ length: 43 }, (_, i) => fragment + "\nfloat m_mill_cut" + i), gear, wing, mark, fragment + "\nfloat unrelated;"];
  const packed = gzipSync(JSON.stringify({
    blocks: stages.flatMap(code => [code, code + " "]),
    programs: stages.map((_, i) => [[i * 2], [i * 2 + 1]]),
    pairs: [0],
    origins: { vale: stages.map((_, i) => i) },
  }));
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  let requests = 0;
  for (let i = 0; i < 2; i++) {
    const { gl, cache, link, deadlines } = startup(store, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), "ropewalk");
    assert.equal(gl.links.length, i ? 43 : stages.length - 1);
    assert.equal(link(fragment, fragment + " "), gl.links[0]);
    await cache.finish(true);
    assert.equal(gl.programs.size, 43);
    const before = gl.links.length;
    for (const source of [gear, wing, mark]) link(source, source + " ");
    assert.equal(gl.links.length, before);
    deadlines[0].run();
    assert.equal(gl.programs.size, 4);
    assert.equal(gl.live.size, 8);
  }
  assert.equal(requests, 1);
});

test("the garden path prepares the shaded ledge, footprint and river shadow", () => {
  const fog = "#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_SPOT\n#define USE_DEPTH_FOG\n";
  const rock = fog + "#define USE_ADDITIVE_LIGHTING\n#define COLOR_USED\nfloat m_natural_rock;";
  const track = fog + "float m_shelf; float m_footprint;";
  const river = "#define RENDER_SHADOWS\nfloat m_tide_drift; float m_texture_field;";
  const stages = [base, rock, track, river, track + " float m_age;"];
  const data = {
    blocks: stages,
    programs: stages.map((_, i) => [[i], [i]]),
    origins: { alden: [0, 3], rook: [0, 1], mira: [0], brin: [0] },
  };
  addFirstWalks(data);
  assert.deepEqual(data.origins, { alden: [0, 3], rook: [0, 1], mira: [0, 1, 2, 3], brin: [0] });
  assert.deepEqual(data.walks, { alden: 0, rook: 0, mira: 3 });
  assert.deepEqual(addFirstWalks(structuredClone(data)), data);
  const invalid = structuredClone(data);
  invalid.walks.mira = 5;
  assert.throws(() => addFirstWalks(invalid));
});

test("Shared roads keep four terrain passes, fog and five fishing passes without evicting battle programs", async () => {
  const rock = "#define DO_SIDE_CHECK\n#define NORMAL_USED\nfloat m_natural_rock;";
  const wake = "float m_wake() { return m_echo + m_arc; }";
  const ground = [base, instanced, depth, both].map(code => code.replace("void main() {}", rock));
  const lit = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n" +
    "#define DISABLE_LIGHT_SPOT\n#define USE_DEPTH_FOG\n#define USE_ADDITIVE_LIGHTING\n#define USE_INSTANCING\n" + rock;
  const fog = lit.replace("#define DISABLE_LIGHT_SPOT", "#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_SPOT");
  const pool = [base, instanced, depth, both, fragment].map(code => code + "\n" + wake);
  const gear = Array.from({ length: 12 }, (_, i) =>
    header + "#define MODE_UNSHADED\n#define COLOR_USED\nfloat m_roughness_texture_channel" + i + ";");
  const stages = [fragment, lit, ...gear, ...ground, ...pool, fragment + "float m_wake();"];
  const packed = gzipSync(JSON.stringify({
    blocks: stages.flatMap(code => [code, code + " "]),
    pairs: stages.map((_, i) => [[2 * i], [2 * i + 1]]),
  }));
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  let requests = 0;
  for (const mode of ["cold", "local", "expired", "cancel"]) {
    const { gl, cache, link, deadlines } = startup(store, async () => {
      requests++;
      return new Response(packed);
    });
    await cache.start(gl.canvas, engine, pack, "1f".repeat(32), "");
    assert.equal(requests, 1);
    assert.equal(gl.links.length, mode === "cold" ? stages.length + 1 : 12);
    assert.equal(link(fragment, fragment + " "), gl.links[0]);
    await cache.finish(mode !== "cancel");
    if (mode === "cancel") {
      assert.equal(deadlines.length, 0);
      assert.equal(gl.programs.size, 1);
      continue;
    }
    assert.equal((await store.response.clone().json()).pairs.length, 12);
    if (mode === "expired") {
      deadlines[0].run();
      assert.equal(gl.programs.size, 1);
      continue;
    }
    const passes = [...ground, fog, ...pool, lit];
    if (mode === "cold") passes.push(...gear.slice(0, 11));
    const count = gl.links.length;
    for (const stage of passes) link(stage, stage + " ");
    assert.equal(gl.links.length, count);
    deadlines[0].run();
    assert.equal(gl.programs.size, passes.length + 1);
  }
});

test("A changed shared road seed replaces a local arrival even when the engine and pack match", async () => {
  const store = {
    match: async () => store.response?.clone(),
    put: async (_, response) => { store.response = response; },
  };
  const wake = fragment + "float m_wake(){return m_echo + m_arc;}";
  const blocks = [fragment, vertex, wake, wake + " "];
  let requests = 0;
  for (const mode of ["old", "updated", "repeat"]) {
    const old = mode === "old";
    const { gl, cache, link, deadlines } = startup(store, async () => {
      requests++;
      const pairs = [[[0], [1]]];
      if (!old) pairs.push([[2], [3]]);
      return new Response(gzipSync(JSON.stringify({ blocks, pairs })));
    });
    await cache.start(gl.canvas, engine, pack, (old ? "aa" : "bb").repeat(32), "");
    link(fragment, vertex);
    await cache.finish(true);
    assert.equal(requests, old ? 1 : 2);
    if (!old) {
      assert.equal(link(wake, wake + " "), gl.links[1]);
      deadlines[0].run();
    }
  }
});

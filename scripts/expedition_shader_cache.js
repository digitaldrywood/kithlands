if (typeof window !== "undefined") window.kithlandsShaderCache = (() => {
  const maxPairs = 320;
  const maxBytes = 2 * 1024 * 1024;
  const maxStage = 256 * 1024;
  const maxTotal = 48 * 1024 * 1024;
  const sceneBase = "#version 300 es\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define BASE_PASS\n#define APPLY_TONEMAPPING\n";
  const key = "/kithlands-arrival-shaders";
  let session, turning, saddle, portrait;

  function spatial(code) {
    return code.startsWith("#version 300 es\n#define DISABLE_REFLECTION_PROBE\n") ||
      code.startsWith("#version 300 es\n#define DISABLE_LIGHTMAP\n");
  }

  function release(s) {
    for (const entry of s.programs) {
      if (!entry.used) s.gl.deleteProgram(entry.program);
    }
    for (const list of s.pending.values()) {
      for (const item of list) s.gl.deleteShader(item.shader);
    }
    s.programs.length = 0;
    s.pending.clear();
  }

  function firstTurn(sources, total) {
    if (sources.length >= maxPairs) return;
    const base = sceneBase;
    const additive = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n" +
      "#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_SPOT\n#define DISABLE_LIGHT_AREA\n" +
      "#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define SHADOW_MODE_PCF_5\n" +
      "#define BASE_PASS\n#define USE_ADDITIVE_LIGHTING\n";
    const terrain = sources.find(([code]) => code.startsWith(base) &&
      code.includes("m_natural_rock") && code.includes("#define DO_SIDE_CHECK\n#define COLOR_USED") &&
      !code.includes("#define USE_INSTANCING") && !code.includes("#define MODE_RENDER_DEPTH"));
    if (!terrain || !terrain[1].startsWith(base)) return;
    const pair = terrain.map(code => additive + code.slice(base.length));
    return uniquePair(sources, pair, total);
  }

  function streetLights(sources, total) {
    const start = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n";
    const area = "#define DISABLE_LIGHT_AREA\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n";
    const spot = start + "#define DISABLE_LIGHT_OMNI\n";
    const materials = sources.filter(([code]) => code.startsWith(start) && !code.includes("m_canopy_or_bed") &&
      /m_(hide_tile|flex|fibers|finish|pattern|footprint_grade)\b/.test(code));
    const lights = materials.filter(pair => pair.every(code => code.startsWith(spot + area))).slice(0, 7);
    for (const pair of materials) {
      if (lights.length === 7 || sources.length === maxPairs) break;
      if (!pair.every(code => code.startsWith(start + area))) continue;
      const lit = uniquePair(sources, pair.map(code => spot + code.slice(start.length)), total);
      if (!lit) continue;
      sources.push(lit);
      lights.push(lit);
      total += lit[0].length + lit[1].length + 4;
    }
    return lights;
  }

  function roadTerrain(code) {
    return code.slice(0, 1024).includes("#define DO_SIDE_CHECK\n#define NORMAL_USED") &&
      code.includes("m_natural_rock");
  }

  function roadLighting(sources, total, matches) {
    if (sources.length >= maxPairs) return;
    const start = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_DIRECTIONAL\n";
    const lit = start + "#define DISABLE_LIGHT_SPOT\n";
    const source = sources.find(([code]) =>
      code.startsWith(lit) && code.slice(0, 512).includes("#define USE_DEPTH_FOG") && matches(code));
    if (!source || !source[1].startsWith(lit)) return;
    const pair = source.map(code => start + "#define DISABLE_LIGHT_OMNI\n" + code.slice(start.length));
    return uniquePair(sources, pair, total);
  }

  function uniquePair(sources, pair, total) {
    if (pair[0] === pair[1] || pair.some(code => code.length + 2 > maxStage) ||
        total + pair[0].length + pair[1].length + 4 > maxTotal ||
        sources.some(stages => stages.some(code => pair.includes(code)))) return;
    return pair;
  }

  function winchMaterial([code]) {
    const flags = code.slice(0, 900);
    if (code.includes("m_wing_lag") && code.includes("m_kiln_horn")) {
      return flags.includes("#define DISABLE_LIGHTMAP") && !flags.includes("#define USE_INSTANCING");
    }
    if (!flags.includes("#define UV_USED")) return false;
    if (code.includes("m_footprint")) return !flags.includes("#define COLOR_USED");
    return code.includes("m_roughness_texture_channel") && !code.includes("m_texture_emission") &&
      (flags.includes("#define MODE_UNSHADED") || !flags.includes("#define COLOR_USED"));
  }

  function restore(s, data, common) {
    const { blocks, pairs, programs } = data;
    if (!Array.isArray(blocks) || !Array.isArray(pairs) || !pairs.length || pairs.length > maxPairs) return;
    let total = 0;
    function decode(indices) {
      if (!Array.isArray(indices) || indices.length > 1024) throw Error();
      let size = 0;
      const code = indices.map((index) => {
        const text = blocks[index];
        if (!Number.isInteger(index) || typeof text !== "string") throw Error();
        size += text.length + 2;
        if (size > maxStage) throw Error();
        return text;
      }).join("\n\n");
      total += size;
      if (total > maxTotal || !spatial(code)) throw Error();
      return code;
    }
    let sources = pairs.map((pair) => {
      if (programs) {
        if (!Array.isArray(programs) || !Number.isInteger(pair)) throw Error();
        pair = programs[pair];
      }
      if (!Array.isArray(pair) || pair.length !== 2) throw Error();
      return pair.map(decode);
    });
    if (common) {
      sources = sources.filter((pair, i) => common.has(pairs[i]) || winchMaterial(pair) ||
        pair[0].includes("m_mill_cut") || pair[0].includes("m_millrace") || pair[0].includes("m_dyed"));
    }
    const gl = s.canvas.getContext("webgl2", { alpha: false, antialias: false, preserveDrawingBuffer: true });
    if (!gl || gl.isContextLost() || !gl.getExtension("KHR_parallel_shader_compile")) return;
    s.gl = gl;
    const count = data.walks?.[s.origin];
    const walk = Number.isInteger(count) && count > 0 && count <= 10 && count < sources.length &&
      ["alden", "rook", "mira"].includes(s.origin) ? sources.slice(-count) : [];
    if (s.origin === "alden") {
      const terrain = firstTurn(sources, total);
      s.turns = sources.filter(([code]) =>
        code.slice(0, 512).includes("#define USE_ADDITIVE_LIGHTING") && code.includes("m_natural_rock"));
      if (terrain) {
        sources.push(terrain);
        s.turns.unshift(terrain);
        total += terrain[0].length + terrain[1].length + 4;
      }
      s.street = streetLights(sources, total);
      s.turns.unshift(...s.street);
    } else if (s.origin === "") {
      const warning = roadLighting(sources, total, code => code.includes("m_spill_origin"));
      s.turns = sources.filter(([code]) => {
        const flags = code.slice(0, 1024);
        if (flags.includes("#define DISABLE_LIGHT_OMNI") && flags.includes("#define USE_DEPTH_FOG") &&
            code.includes("m_spill_origin")) return true;
        if (flags.includes("#define MODE_UNSHADED") && flags.includes("#define APPLY_TONEMAPPING")) {
          return code.includes("smoothstep(0.04, 0.96, m_r)") ||
            (flags.includes("#define COLOR_USED") && code.includes("m_roughness_texture_channel"));
        }
        return flags.includes("#define USE_ADDITIVE_LIGHTING") && flags.includes("#define USE_INSTANCING") &&
          !flags.includes("#define DISABLE_LIGHT_OMNI") && code.includes("m_natural_rock");
      });
      if (warning) {
        sources.push(warning);
        s.turns.unshift(warning);
        total += warning[0].length + warning[1].length + 4;
      }
      const fog = roadLighting(sources, total, code => code.slice(0, 1024).includes("#define USE_INSTANCING") && roadTerrain(code));
      if (fog) sources.push(fog);
      const terrain = sources.filter(([code]) => {
        const flags = code.slice(0, 1024);
        return (code.startsWith(sceneBase) || (flags.includes("#define DISABLE_LIGHT_OMNI") &&
          flags.includes("#define DISABLE_LIGHT_SPOT") && flags.includes("#define USE_INSTANCING") &&
          flags.includes("#define USE_DEPTH_FOG"))) && roadTerrain(code);
      }).slice(0, 5);
      const pools = sources.filter(([code]) => code.includes("float m_wake(") &&
        code.includes("m_echo") && code.includes("m_arc")).slice(0, 5);
      s.coastalPairs = new Set([...terrain, ...pools]);
      s.turns.unshift(...s.coastalPairs);
    } else if (s.origin === "vale" || s.origin === "ropewalk") {
      s.turns = sources.filter(([code]) => code.includes("m_mill_cut") || code.includes("m_millrace"));
      if (s.origin === "ropewalk") s.turns.unshift(...sources.filter(winchMaterial));
      s.turns.push(...sources.filter(([code]) =>
        (code.includes("m_texture_emission") && code.includes("m_roughness_texture_channel")) ||
        (code.includes("m_paint") && code.includes("m_dyed"))));
      s.turns.push(...sources.filter(([code]) =>
        code.includes("m_view_coverage(model_matrix") ||
        (code.startsWith("#version 300 es\n#define DISABLE_LIGHTMAP") && code.includes("m_kiln_horn") && !code.includes("m_wing_lag"))));
    }
    if (walk.length) {
      s.walk = new Set(walk.map(([code]) => code));
      s.turns = [...walk, ...(s.turns || [])];
    }
    if (s === session) {
      s.portraits = sources.filter(([left, right]) => {
        const flags = left.slice(0, 768);
        return Math.max(left.length, right.length) + directionalPortrait.length - sceneBase.length + 2 <= maxStage &&
          left.startsWith(sceneBase) && right.startsWith(sceneBase) &&
          flags.includes("#define COLOR_USED") && !flags.includes("#define MODE_") &&
          !flags.includes("#define USE_INSTANCING") && left.includes("m_metallic_texture_channel");
      }).slice(0, 3);
    }
    compile(s, sources);
  }

  function compile(s, sources) {
    const gl = s.gl;
    for (const [left, right] of sources) {
      const entry = { program: gl.createProgram(), used: false };
      if (!entry.program) throw Error();
      s.programs.push(entry);
      function prepare(type, code) {
        const shader = gl.createShader(type);
        if (!shader) throw Error();
        if (!s.pending.has(code)) s.pending.set(code, []);
        s.pending.get(code).push({ shader, type, entry });
        gl.shaderSource(shader, code);
        gl.compileShader(shader);
        gl.attachShader(entry.program, shader);
        return shader;
      }
      entry.a = prepare(gl.FRAGMENT_SHADER, left);
      entry.b = prepare(gl.VERTEX_SHADER, right);
      gl.linkProgram(entry.program);
    }
  }

  async function sharedSources(hash) {
    if (!/^[a-f0-9]{64}$/.test(hash) || typeof DecompressionStream !== "function") return;
    const digest = btoa(String.fromCharCode(...hash.match(/../g).map(hex => parseInt(hex, 16))));
    const response = await fetch("arrival.bin?" + hash, { integrity: "sha256-" + digest, priority: "low" });
    if (!response.ok || !response.body) return;
    const reader = response.body.pipeThrough(new DecompressionStream("gzip")).getReader();
    const chunks = [];
    let size = 0;
    for (;;) {
      const { value, done } = await reader.read();
      if (done) return new Blob(chunks);
      size += value.byteLength;
      if (size > maxBytes) {
        await reader.cancel();
        return;
      }
      chunks.push(value);
    }
  }

  async function start(canvas, engine, pack, seed, origin) {
    if (session || !/^kith-[a-f0-9]{64}$/.test(engine) || !/^kith-[a-f0-9]{64}\.pck$/.test(pack)) return;
    portrait = null;
    turning = null;
    saddle = null;
    const s = session = {
      canvas, origin, seed, version: "1/" + engine + "/" + pack + "/" + (origin || ""),
      pending: new Map(), programs: [], sources: new WeakMap(),
      blocks: new Map(), pairs: [], total: 0,
    };
    if (["", "alden", "rook", "mira"].includes(origin) && seed) s.version += "/" + seed;
    try {
      const store = await caches.open("kithlands-shaders");
      if (session !== s || s.drawing) return;
      s.store = store;
      const response = await store.match(key);
      if (session !== s || s.drawing) return;
      s.local = response?.headers.get("X-Build") === s.version;
      const body = s.local
        ? await response.blob()
        : await sharedSources(seed);
      if (!body || body.size > maxBytes || session !== s || s.drawing) return;
      const data = JSON.parse(await body.text());
      const region = origin === "ropewalk" ? "vale" : origin;
      const common = origin === "ropewalk" && data.origins?.vale ? new Set(data.pairs) : null;
      if (data.origins && region && Object.hasOwn(data.origins, region)) data.pairs = data.origins[region];
      if (session === s && !s.drawing) restore(s, data, common);
    } catch {
      release(s);
    }
  }

  const portraitLight = "#version 300 es\n#define DISABLE_LIGHTMAP\n#define DISABLE_LIGHT_SPOT\n#define DISABLE_LIGHT_AREA\n" +
    "#define DISABLE_REFLECTION_PROBE\n#define DISABLE_FOG\n#define USE_RADIANCE_MAP\n#define SHADOW_MODE_PCF_5\n" +
    "#define BASE_PASS\n#define USE_ADDITIVE_LIGHTING\n";
  const directionalPortrait = portraitLight.replace("#define DISABLE_LIGHT_SPOT",
    "#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_SPOT");

  function greet(lantern = true) {
    const s = portrait;
    if (!s?.sources || s.gl.isContextLost()) return;
    const sources = s.sources;
    s.sources = null;
    try {
      const lighting = lantern ? portraitLight : directionalPortrait;
      compile(s, sources.map(pair => pair.map(code => code.replace(sceneBase, lighting))));
      s.gl.flush();
      setTimeout(() => {
        if (s === portrait) portrait = null;
        release(s);
      }, 900);
    } catch {
      portrait = null;
      release(s);
    }
  }

  async function ride() {
    const s = saddle;
    if (!s?.seed || s.gl.isContextLost()) return;
    const seed = s.seed;
    s.seed = null;
    try {
      const body = await sharedSources(seed);
      if (!body || s !== saddle || s.gl.isContextLost()) return;
      const data = JSON.parse(await body.text());
      if (s !== saddle || !Array.isArray(data.saddle) ||
          !data.saddle.length || data.saddle.length > 12) return;
      s.programs = [];
      s.pending = new Map();
      restore(s, { ...data, pairs: data.saddle });
      s.gl.flush();
      setTimeout(() => {
        if (s === saddle) saddle = null;
        release(s);
      }, 3000);
    } catch {
      if (s.programs) release(s);
    }
  }

  function take(gl, type, code) {
    const s = session || (saddle?.pending?.has(code) ? saddle : portrait?.pending.has(code) ? portrait : turning);
    if (!s || gl.canvas !== s.canvas) return;
    s.drawing = true;
    if (gl !== s.gl || gl.isContextLost()) return;
    const list = s.pending.get(code);
    if (list?.[0]?.type !== type) return;
    const item = list.shift();
    if (!list.length) s.pending.delete(code);
    return item;
  }

  function record(gl, shader, type, code) {
    const s = session;
    if (!s?.store || gl.canvas !== s.canvas || s.pairs.length >= maxPairs) return;
    if (type !== undefined && code.length + 2 <= maxStage && spatial(code)) {
      s.sources.set(shader, { type, code });
    } else {
      s.sources.delete(shader);
    }
  }

  function capture(gl, a, b) {
    const s = session;
    if (!s?.store || s.pairs.length >= maxPairs) return;
    const left = s.sources.get(a), right = s.sources.get(b);
    if (!left || !right || left.type !== gl.FRAGMENT_SHADER || right.type !== gl.VERTEX_SHADER) return;
    if (!s.supported) {
      const attrs = gl.getContextAttributes();
      if (!attrs || attrs.alpha || attrs.antialias || !attrs.preserveDrawingBuffer ||
          !attrs.depth || attrs.stencil || !attrs.premultipliedAlpha ||
          !gl.getExtension("KHR_parallel_shader_compile")) {
        s.store = null;
        return;
      }
      s.supported = true;
    }
    s.total += left.code.length + right.code.length + 4;
    if (s.total > maxTotal) return;
    encodePair(s, left.code, right.code);
    s.sources.delete(a);
    s.sources.delete(b);
  }

  function encodePair(s, left, right) {
    function encode(code) {
      return code.split("\n\n").map((block) => {
        if (!s.blocks.has(block)) s.blocks.set(block, s.blocks.size);
        return s.blocks.get(block);
      });
    }
    s.pairs.push([encode(left), encode(right)]);
  }

  function retainCamera(s) {
    if (!s.turns?.length || s.gl.isContextLost()) return;
    const pending = new Map();
    const programs = [], reserve = [], walk = [];
    const limit = s.origin === "vale" || s.origin === "ropewalk" ? 42 : Math.max(12, 8 + (s.walk?.size || 0));
    const shore = [];
    for (const pair of s.turns) {
      const [left, right] = pair;
      const a = s.pending.get(left), b = s.pending.get(right);
      if (a?.length !== 1 || b?.length !== 1 || a[0].entry !== b[0].entry || a === b) continue;
      programs.push(a[0].entry);
      if (s.coastalPairs?.has(pair)) shore.push(pair);
      else if (s.walk?.has(left)) walk.push([left, right]);
      else if (s.origin === "ropewalk" || s.street?.some(pair => pair[0] === left)) reserve.push([left, right]);
      else if (s.origin === "" && reserve.length < 2 && left.slice(0, 512).includes("#define DISABLE_LIGHT_SPOT") &&
          left.includes("m_natural_rock")) reserve.push([left, right]);
      pending.set(left, a);
      pending.set(right, b);
      s.pending.delete(left);
      s.pending.delete(right);
      if (programs.length === limit + shore.length) break;
    }
    if (!programs.length) return;
    s.programs = s.programs.filter(entry => !programs.includes(entry));
    const held = turning = { pending, gl: s.gl, canvas: s.canvas, programs };
    setTimeout(() => {
      if (turning === held) turning = null;
      release(held);
    }, 30000);
    s.walkCount = walk.length;
    s.shore = shore;
    return reserve.concat(walk);
  }

  function finish(save) {
    const s = session;
    session = null;
    if (!save) saddle = portrait = null;
    if (!s) return;
    if (save && s.gl && s.seed) saddle = { canvas: s.canvas, gl: s.gl, seed: s.seed };
    if (save && s.portraits?.length) {
      portrait = { canvas: s.canvas, gl: s.gl, sources: s.portraits, programs: [], pending: new Map() };
    }
    const reserve = save && retainCamera(s);
    const matched = s.programs.filter((entry) => entry.used).length;
    release(s);
    if (!save || !s.store || !s.pairs.length || (s.local && matched >= s.pairs.length * .95)) return;
    try {
      const initial = s.pairs.length, blocks = s.blocks.size;
      function append(pairs) {
        for (const [left, right] of pairs || []) {
          s.total += left.length + right.length + 4;
          if (s.total > maxTotal || s.pairs.length >= maxPairs) break;
          encodePair(s, left, right);
        }
      }
      append(reserve);
      const saved = s.pairs.length, savedBlocks = s.blocks.size;
      append(s.shore);
      const data = { blocks: [...s.blocks.keys()], pairs: s.pairs };
      if (s.walkCount && data.pairs.length === initial + reserve.length) data.walks = { [s.origin]: s.walkCount };
      let body = new Blob([JSON.stringify(data)]);
      if (body.size > maxBytes && data.pairs.length > saved) {
        data.pairs.length = saved;
        data.blocks.length = savedBlocks;
        body = new Blob([JSON.stringify(data)]);
      }
      if (body.size > maxBytes && data.pairs.length > initial) {
        delete data.walks;
        data.pairs.length = initial;
        data.blocks.length = blocks;
        body = new Blob([JSON.stringify(data)]);
      }
      if (body.size > maxBytes) return;
      return s.store.put(key, new Response(body, { headers: { "X-Build": s.version } })).catch(() => {});
    } catch {
      return;
    }
  }

  return { start, take, record, capture, finish, ride, greet };
})();

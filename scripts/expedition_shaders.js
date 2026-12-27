const fieldShaders = (() => {
  const cache = globalThis.kithlandsShaderCache;
  const fresh = new WeakMap();
  const candidates = new WeakMap();
  const compiled = new WeakSet();
  const programs = new WeakMap();
  const groups = new WeakMap();
  const linked = new WeakMap();
  const contexts = new WeakMap();
  const prefix =
    "#version 300 es\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define BASE_PASS\n#define APPLY_TONEMAPPING\n";
  const headerEnd = /#define MAX_ROUGHNESS_LOD 7\.0\n\n(?:#define MAX_DECALS [0-9]+\n\n|(?!#define MAX_DECALS ))/;
  const variants = [
    "\n#define USE_INSTANCING\n",
    "#define MODE_RENDER_DEPTH\n",
    "#define MODE_RENDER_DEPTH \n#define USE_INSTANCING\n",
  ];

  function discard(gl, batches, type, batch) {
    if (batches.get(type) !== batch) return;
    batches.delete(type);
    for (const entry of batch) gl.deleteShader(entry.shader);
    batch.length = 0;
  }

  function create(gl, type) {
    const shader = gl.createShader(type);
    if (shader) fresh.set(shader, type);
    return shader;
  }

  function source(gl, shader, code) {
    const type = fresh.get(shader);
    const result = stage(gl, shader, code, type);
    cache?.record(gl, result, type, code);
    return result;
  }

  function stage(gl, shader, code, type) {
    groups.delete(shader);
    linked.delete(shader);
    compiled.delete(shader);
    candidates.delete(shader);
    fresh.delete(shader);
    if (type !== undefined) {
      const cached = cache?.take(gl, type, code);
      if (cached) {
        gl.deleteShader(shader);
        compiled.add(cached.shader);
        linked.set(cached.shader, cached.entry);
        return cached.shader;
      }
      const batches = contexts.get(gl);
      const batch = batches?.get(type);
      if (batch) {
        if (batch[0].code === code && !gl.isContextLost()) {
          gl.deleteShader(shader);
          const next = batch.shift().shader;
          if (!batch.length) batches.delete(type);
          compiled.add(next);
          return next;
        }
        discard(gl, batches, type, batch);
      }
      if (code.startsWith(prefix)) {
        const match = headerEnd.exec(code);
        if (match) {
          const offset = match.index + match[0].length;
          if (!code.startsWith("#define USE_INSTANCING", offset)) {
            candidates.set(shader, { type, code, offset });
          }
        }
      }
    }
    gl.shaderSource(shader, code);
    return shader;
  }

  function compile(gl, shader) {
    if (compiled.delete(shader)) return;
    linked.delete(shader);
    groups.delete(shader);
    gl.compileShader(shader);
    const candidate = candidates.get(shader);
    candidates.delete(shader);
    fresh.delete(shader);
    if (!candidate?.code || gl.isContextLost()) return;
    const { type, code, offset } = candidate;
    if (!contexts.has(gl)) contexts.set(gl, new Map());
    const batches = contexts.get(gl);
    if (batches.has(type)) return;
    const batch = [];
    for (const suffix of variants) {
      const next = gl.createShader(type);
      if (!next) break;
      const variant = code.slice(0, offset - 1) + suffix + code.slice(offset);
      gl.shaderSource(next, variant);
      gl.compileShader(next);
      batch.push({ shader: next, code: variant });
    }
    if (batch.length) {
      groups.set(shader, batch);
      batches.set(type, batch);
      queueMicrotask(() => discard(gl, batches, type, batch));
    }
  }

  function program(gl) {
    const handle = gl.createProgram();
    if (handle) programs.set(handle, []);
    return handle;
  }

  function attach(gl, handle, shader) {
    gl.attachShader(handle, shader);
    programs.get(handle)?.push(shader);
  }

  function invalidate(handle) {
    programs.delete(handle);
  }

  function link(gl, handle) {
    const pair = programs.get(handle);
    invalidate(handle);
    if (pair?.length !== 2 || gl.isContextLost()) {
      gl.linkProgram(handle);
      return handle;
    }
    const [a, b] = pair;
    cache?.capture(gl, a, b);
    const ready = linked.get(a);
    if (ready && ready === linked.get(b) && ready.a === a && ready.b === b) {
      ready.used = true;
      linked.delete(a);
      linked.delete(b);
      gl.deleteProgram(handle);
      return ready.program;
    }
    gl.linkProgram(handle);
    const first = groups.get(a);
    const second = groups.get(b);
    if (
      first?.length === variants.length &&
      second?.length === variants.length &&
      first !== second
    ) {
      groups.delete(a);
      groups.delete(b);
      for (let i = 0; i < first.length; i++) {
        const program = gl.createProgram();
        if (!program) break;
        const left = first[i].shader;
        const right = second[i].shader;
        gl.attachShader(program, left);
        gl.attachShader(program, right);
        gl.linkProgram(program);
        const entry = { a: left, b: right, program };
        linked.set(left, entry);
        linked.set(right, entry);
        queueMicrotask(() => {
          if (!entry.used) {
            if (linked.get(left) === entry) linked.delete(left);
            if (linked.get(right) === entry) linked.delete(right);
            gl.deleteProgram(program);
          }
        });
      }
    }
    return handle;
  }

  return { create, source, compile, program, attach, invalidate, link };
})();

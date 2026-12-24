const fieldShaders = (() => {
  const fresh = new WeakMap();
  const candidates = new WeakMap();
  const compiled = new WeakSet();
  const contexts = new WeakMap();
  const prefix =
    "#version 300 es\n#define DISABLE_REFLECTION_PROBE\n#define USE_RADIANCE_MAP\n#define BASE_PASS\n#define APPLY_TONEMAPPING\n";
  const marker = "#define MAX_ROUGHNESS_LOD 7.0\n\n";
  const variants = [
    "\n#define USE_INSTANCING\n",
    "#define MODE_RENDER_DEPTH\n",
    "#define MODE_RENDER_DEPTH \n#define USE_INSTANCING\n",
  ];

  function discard(gl, batches, type, batch) {
    if (batches.get(type) !== batch) return;
    batches.delete(type);
    for (const entry of batch) gl.deleteShader(entry.shader);
  }

  function create(gl, type) {
    const shader = gl.createShader(type);
    if (shader) fresh.set(shader, type);
    return shader;
  }

  function source(gl, shader, code) {
    compiled.delete(shader);
    candidates.delete(shader);
    const type = fresh.get(shader);
    fresh.delete(shader);
    if (type !== undefined) {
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
      if (code.startsWith(prefix) && code.includes(marker) && !code.includes("#define USE_INSTANCING")) {
        candidates.set(shader, { type, code });
      }
    }
    gl.shaderSource(shader, code);
    return shader;
  }

  function compile(gl, shader) {
    if (compiled.delete(shader)) return;
    gl.compileShader(shader);
    const candidate = candidates.get(shader);
    candidates.delete(shader);
    fresh.delete(shader);
    if (!candidate?.code || gl.isContextLost()) return;
    const { type, code } = candidate;
    if (!contexts.has(gl)) contexts.set(gl, new Map());
    const batches = contexts.get(gl);
    if (batches.has(type)) return;
    const batch = [];
    for (const suffix of variants) {
      const next = gl.createShader(type);
      if (!next) break;
      const variant = code.replace(marker, marker.slice(0, -1) + suffix);
      gl.shaderSource(next, variant);
      gl.compileShader(next);
      batch.push({ shader: next, code: variant });
    }
    if (batch.length) {
      batches.set(type, batch);
      queueMicrotask(() => discard(gl, batches, type, batch));
    }
  }

  return { create, source, compile };
})();

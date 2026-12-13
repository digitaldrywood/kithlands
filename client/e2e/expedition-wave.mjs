// Runs in Playwright's page context. It never changes simulation or animation time.
export function observeWave() {
  // Keep the exported client untouched. In this proof browser only,
  // sample the wave material at its draw and copy the completed frame
  // before WebGL discards its drawing buffer.
  const gl = WebGL2RenderingContext.prototype;
  const { shaderSource, attachShader, useProgram, drawElements } = gl;
  const waves = new WeakSet();
  const materials = new WeakMap();
  let current, sample;
  gl.shaderSource = function (shader, source) {
    if (
      source.includes("m_sea;") &&
      source.includes("m_shelf;") &&
      source.includes("m_age;")
    )
      waves.add(shader);
    return shaderSource.call(this, shader, source);
  };
  gl.attachShader = function (program, shader) {
    if (waves.has(shader)) materials.set(program, {});
    return attachShader.call(this, program, shader);
  };
  gl.useProgram = function (program) {
    current = materials.get(program);
    return useProgram.call(this, program);
  };
  gl.drawElements = function (...args) {
    if (current && window.watchWave) {
      if (current.binding === undefined) {
        const program = this.getParameter(this.CURRENT_PROGRAM);
        const indices = this.getUniformIndices(program, ["m_age"]);
        const [block] = this.getActiveUniforms(
          program,
          indices,
          this.UNIFORM_BLOCK_INDEX,
        );
        current.binding = this.getActiveUniformBlockParameter(
          program,
          block,
          this.UNIFORM_BLOCK_BINDING,
        );
        [current.offset] = this.getActiveUniforms(
          program,
          indices,
          this.UNIFORM_OFFSET,
        );
      }
      const previous = this.getParameter(this.UNIFORM_BUFFER_BINDING);
      const buffer = this.getIndexedParameter(
        this.UNIFORM_BUFFER_BINDING,
        current.binding,
      );
      const start = this.getIndexedParameter(
        this.UNIFORM_BUFFER_START,
        current.binding,
      );
      const age = new Float32Array(1);
      try {
        this.bindBuffer(this.UNIFORM_BUFFER, buffer);
        this.getBufferSubData(this.UNIFORM_BUFFER, start + current.offset, age);
      } finally {
        this.bindBuffer(this.UNIFORM_BUFFER, previous);
      }
      sample = { canvas: this.canvas, age: age[0] };
    }
    return drawElements.apply(this, args);
  };
  const raf = window.requestAnimationFrame.bind(window);

  const targets = { impact: 0.16, crest: 0.45 };
  const frames = {};
  window.readWave = () =>
    Object.entries(frames).map(([name, { age, copy }]) => ({
      name,
      age,
      png: copy.toDataURL().split(",")[1],
    }));
  window.requestAnimationFrame = (callback) =>
    raf((time) => {
      callback(time);
      if (!sample) return;
      const { canvas, age } = sample;
      sample = null;
      for (const [name, target] of Object.entries(targets)) {
        const frame = frames[name];
        if (
          Math.abs(age - target) > 0.1 ||
          (frame && Math.abs(frame.age - target) <= Math.abs(age - target))
        )
          continue;
        const copy = frame?.copy ?? document.createElement("canvas");
        if (!frame) {
          copy.width = canvas.width;
          copy.height = canvas.height;
        }
        copy.getContext("2d").drawImage(canvas, 0, 0);
        frames[name] = { age, copy };
      }
      if (age >= targets.crest) window.watchWave = false;
    });
}

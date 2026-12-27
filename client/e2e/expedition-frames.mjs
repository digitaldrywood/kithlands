import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";

export async function residentBytes(browser) {
  const { processInfo } = await browser.send("SystemInfo.getProcessInfo");
  const roles = new Map(processInfo.map(({ id, type }) => [id, type]));
  const output = execFileSync(
    "ps",
    ["-p", [...roles.keys()].join(","), "-o", "pid=,rss="],
    { encoding: "utf8" },
  );
  const byRole = {};
  for (const line of output.trim().split("\n")) {
    const [pid, kb] = line.trim().split(/\s+/).map(Number);
    const role = roles.get(pid);
    assert(role && kb > 0);
    byRole[role] = (byRole[role] ?? 0) + 1024 * kb;
  }
  assert(byRole.browser && byRole.renderer, "Missing Chrome processes");
  return byRole;
}

export function frameStats(stamps) {
  assert(stamps.length > 1, "No WebGL frame intervals recorded");
  const intervals = stamps
    .slice(1)
    .map((t, i) => t - stamps[i])
    .sort((a, b) => a - b);
  const elapsed = stamps.at(-1) - stamps[0];
  return {
    frames: stamps.length,
    elapsed,
    fps: (1000 * intervals.length) / elapsed,
    p95_ms: intervals[Math.floor(0.95 * intervals.length)],
    slowest_ms: intervals.at(-1),
    over_33_ms: intervals.filter((dt) => dt > 33.34).length,
    over_50_ms: intervals.filter((dt) => dt > 50).length,
  };
}

export async function recordDraws(page, combatFrames) {
  await page.addInitScript((trackShaders) => {
    const api = WebGL2RenderingContext.prototype;
    if (trackShaders) {
      window.shaderCalls = [];
      const sources = new WeakMap();
      const upload = api.shaderSource;
      api.shaderSource = function (shader, source) {
        sources.set(shader, source);
        return upload.apply(this, arguments);
      };
      for (const method of ["compileShader", "linkProgram"]) {
        const original = api[method];
        api[method] = function () {
          const start = performance.now();
          const result = original.apply(this, arguments);
          if (this.canvas.id === "canvas")
            window.shaderCalls.push({
              method,
              start,
              duration: performance.now() - start,
              source: sources.get(arguments[0]),
            });
          return result;
        };
      }
    }
    let drawn = false;
    window.sceneFrames = [];
    for (const method of [
      "drawElements",
      "drawArrays",
      "drawElementsInstanced",
      "drawArraysInstanced",
    ]) {
      const draw = api[method];
      api[method] = function () {
        if (!drawn && this.canvas.id === "canvas") drawn = true;
        return draw.apply(this, arguments);
      };
    }
    function sample() {
      if (drawn) window.sceneFrames.push(performance.now());
      drawn = false;
      requestAnimationFrame(sample);
    }
    requestAnimationFrame(sample);
  }, combatFrames);
}

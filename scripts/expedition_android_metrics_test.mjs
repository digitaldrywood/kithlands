import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { runInNewContext } from "node:vm";
import {
  frameSample,
  instrument,
  measure,
  parseMemory,
  summary,
} from "./expedition_android_metrics.mjs";

test("aggregate package memory without counting graphics and heap rows twice", () => {
  assert.deepEqual(
    parseMemory(
      "Graphics: 10\n TOTAL PSS: 234 TOTAL RSS: 342\n TOTAL PSS: 123 TOTAL RSS: 223",
    ),
    { processes: 2, pssKiB: 357, rssKiB: 565 },
  );
  assert.equal(parseMemory("TOTAL PSS: 111 TOTAL SWAP PSS: 42").rssKiB, null);
  assert.throws(() => parseMemory("No process found"));
});

test("draw pacing includes idle time, gaps and empty windows", () => {
  assert.deepEqual(frameSample([10, 26, 42, 105], 200), {
    frames: 4,
    hz: 20,
    p95IntervalMs: 63,
    over50ms: 1,
  });
  assert.equal(frameSample([], 1000).hz, 0);
  assert.equal(frameSample([9], 1000).p95IntervalMs, null);
  assert.equal(summary([]).missing.length, 7);
});

test("instrumented shell counts draws, filters API traffic and checks interrupted movement", () => {
  const html = readFileSync(
    new URL("expedition.html", import.meta.url),
    "utf8",
  ).replace("$GODOT_URL", "index.js");
  const app = instrument(html, "http://localhost:9001/sample");
  assert(
    app.includes(
      "window.tabletMetrics.step(body,status); complete(status, text);",
    ),
  );
  assert.throws(() => instrument("not a field export", ""));
  const events = {},
    samples = [];
  const canvas = {
    addEventListener(k, f) {
      events[k] = f;
    },
  };
  let at = 100,
    tick;
  class GL {
    canvas = canvas;
    drawArrays() {}
  }
  const mock = {
    document: {
      getElementById: () => canvas,
      addEventListener: canvas.addEventListener,
    },
    location: { origin: "http://localhost:9000" },
    URL,
    WebGL2RenderingContext: GL,
    requestAnimationFrame(f) {
      tick = f;
    },
    navigator: {
      maxTouchPoints: 5,
      sendBeacon(url, s) {
        samples.push(JSON.parse(s));
      },
    },
    innerWidth: 900,
    innerHeight: 700,
    window: { addEventListener: canvas.addEventListener },
    performance: {
      timeOrigin: 1,
      now: () => at,
      getEntriesByType(kind) {
        return kind === "navigation"
          ? [{ transferSize: 10 }]
          : [
              { name: "http://localhost:9000/k.wasm", transferSize: 100 },
              { name: "http://localhost:9000/packs/c.zip", transferSize: 200 },
              { name: "http://localhost:9000/step?slot=1", transferSize: 800 },
            ];
      },
    },
  };
  runInNewContext(
    app.match(/<script>(\(function probe[\s\S]+?)<\/script>/)[1],
    mock,
  );
  const client = mock.window.tabletMetrics;
  mock.window.kithlandsRegionTiming = { name: "http://localhost:9000/packs/region.zip", transferSize: 410 };
  client.ready();
  assert.equal(samples[0].transferBytes, 720);
  assert.equal(samples[0].packBytes, 610);
  const gl = new GL();
  gl.drawArrays();
  gl.drawArrays();
  tick(110);
  tick(130);
  events.touchstart({ touches: [1] });
  client.step('{"dx":1}', 200);
  events.touchcancel();
  events.blur();
  client.step("{}", 500);
  assert.equal(samples.length, 1);
  client.step("{}", 200);
  events.touchstart({ touches: [1, 2] });
  client.step('{"dz":1,"leader":1}', 200);
  at = 10160;
  tick(at);
  const frame = samples.at(-1);
  assert.equal(frame.raf.frames, 3);
  assert.equal(frame.gameDraws.frames, 1);
  assert.equal(frame.input.interrupted, 1);
  assert.equal(frame.input.resumed, 1);
  assert.equal(frame.input.requestFailures, 1);
  assert.equal(frame.input.multi, 1);
  const memory = [100, 105, 103].map((pssKiB) => ({ type: "chrome", pssKiB }));
  const result = summary(
    samples.concat(memory, { type: "ready", wasmBytes: 0 }),
  );
  assert.equal(result.pssChangeKiB, 3);
  assert.deepEqual(result.missing, []);
  at += 120;
  gl.drawArrays();
  tick(at);
  mock.document.hidden = true;
  events.visibilitychange();
  const boundary = samples.at(-1);
  assert.equal(boundary.raf.frames, 1);
  assert.equal(boundary.raf.p95IntervalMs, 120);
  assert.equal(boundary.gameDraws.frames, 1);
  assert.equal(boundary.gameDraws.p95IntervalMs, at - 110);
  assert.equal(boundary.gameDraws.over50ms, 1);
  const count = samples.length;
  at += 30000;
  tick(at);
  assert.equal(samples.length, count);
  mock.document.hidden = false;
  events.visibilitychange();
  for (let i = 0; i < 2; i++) {
    at += 16;
    gl.drawArrays();
    tick(at);
  }
  mock.document.hidden = true;
  events.visibilitychange();
  const resumed = samples.at(-1);
  assert.equal(resumed.raf.over50ms, 0);
  assert.equal(resumed.gameDraws.p95IntervalMs, 16);
});

test("invalid ports are rejected before any device command", async () => {
  const calls = [];
  await assert.rejects(measure(1, 1, (...args) => calls.push(args)));
  assert.equal(calls.length, 0);
});

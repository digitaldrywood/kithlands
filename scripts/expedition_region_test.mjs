import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { runInNewContext } from "node:vm";

const shell = readFileSync(new URL("expedition.html", import.meta.url), "utf8");
const loader = shell.slice(shell.indexOf("const send ="), shell.indexOf("const lookCanvas ="));
const site = "http://localhost:9000";
const region = site + "/packs/test.zip";

function load(mode = "ready") {
  let observer, timer, worker, terminated = 0;
  const reads = [], direct = [], deadlines = [];
  const wasm = {
    name: site + "/game.wasm",
    transferSize: mode === "cached" ? 0 : 6674931,
    duration: mode === "slow-link" ? 21400 : 5600,
  };
  const pck = { name: site + "/game.pck", transferSize: 40 };
  class Reader {
    constructor() {
      if (mode === "blocked") throw Error();
      worker = this;
      const self = {
        postMessage: (data) => queueMicrotask(() => this.onmessage({ data })),
      };
      this.send = (url) => self.onmessage({ data: url });
      const performance = {
        timeOrigin: 300,
        getEntriesByName: () => [{ startTime: 50, responseEnd: 80, transferSize: 303, decodedBodySize: 3, encodedBodySize: 3 }],
      };
      const fetch = async (url) => {
        reads.push(url);
        if (mode === "offline") throw Error();
        return new Response("zip", { headers: { "Content-Length": mode === "short" ? "4" : "3" } });
      };
      if (mode !== "slow") runInNewContext(loader.slice(loader.indexOf("function regionReader"), loader.indexOf("function openRegionReader")) + "\nregionReader()", { self, performance, fetch });
    }
    postMessage(url) {
      if (mode === "post") throw Error();
      if (mode !== "timeout" && mode !== "error") this.send(url);
    }
    terminate() { terminated++; }
  }
  class Monitor {
    constructor(callback) { observer = callback; }
    observe() {}
    disconnect() {}
  }
  const env = {
    fetch: async (url, init) => {
      direct.push([url, init.cache]);
      return new Response("normal");
    },
    location: { href: site + "/", origin: site },
    navigator: mode === "webkit" ? {} : { userAgentData: { brands: [{ brand: "Chromium" }] } },
    performance: { timeOrigin: 100 },
    setTimeout(fn, delay) {
      deadlines.push(delay);
      return (timer = fn);
    },
    clearTimeout: () => { timer = null; },
    Worker: mode === "unsupported" ? undefined : Reader,
    PerformanceObserver: Monitor, URL, Blob, Response, TransformStream,
  };
  env.window = env;
  const code = loader.replace("returningPlayer = false", "returningPlayer = " + (mode !== "new")).replace("regionHash = ''", "regionHash = 'test'");
  runInNewContext(code + '\nprepareRegion("game", "game.pck")', env);
  return {
    env, direct, reads, deadlines,
    worker: () => worker,
    terminated: () => terminated,
    core: () => observer?.({ getEntries: () => [wasm] }),
    data: () => observer?.({ getEntries: () => [pck] }),
    timeout: () => timer(),
    get: () => env.fetch(region, { method: "GET" }),
  };
}

test("a cold return requests one scene only after both core assets and preserves size and timing", async () => {
  const app = load();
  app.core();
  await Promise.resolve();
  assert.deepEqual(app.reads, []);
  app.data();
  const response = await app.get();
  assert.equal(await response.text(), "zip");
  assert.equal(response.headers.get("Content-Length"), "3");
  assert.deepEqual(app.deadlines, [10000, 30000]);
  assert.deepEqual(app.reads, [region]);
  assert.deepEqual(app.direct, []);
  assert.equal(app.terminated(), 1);
  assert.equal(app.env.kithlandsRegionTiming.startTime, 250);
  assert.equal(app.env.kithlandsRegionTiming.responseEnd, 280);
  await app.get();
  assert.deepEqual(app.direct, [[region, "reload"]]);
});

test("blocked, unavailable, stalled or failed readers always fall back to the original request", async () => {
  for (const mode of ["webkit", "blocked", "unsupported", "slow", "timeout", "post", "offline", "short", "error"]) {
    const app = load(mode);
    app.core();
    await Promise.resolve();
    app.data();
    const result = app.get();
    if (mode === "timeout") app.timeout();
    if (mode === "error") app.worker().onerror();
    assert.equal(await (await result).text(), "normal", mode);
    assert.deepEqual(app.direct, [[region, undefined]], mode);
    assert.equal(app.terminated(), app.worker() ? 1 : 0, mode);
  }
});

test("creation, warm reloads and already requested packs never trigger additional downloads", async () => {
  for (const mode of ["new", "cached", "already"]) {
    const app = load(mode);
    app.core();
    await Promise.resolve();
    if (mode === "already") await app.get();
    app.data();
    assert.equal(app.direct.length, mode === "already" ? 1 : 0);
    assert.deepEqual(app.reads, []);
    assert.equal(app.terminated(), mode === "already" ? 1 : 0);
  }
});

test("a 2.5 Mbps transfer or expired worker readiness keeps one direct download", async () => {
  for (const mode of ["slow-link", "expired"]) {
    const app = load(mode);
    app.core();
    await Promise.resolve();
    if (mode === "expired") app.timeout();
    app.data();
    assert.equal(await (await app.get()).text(), "normal");
    assert.deepEqual(app.reads, []);
    assert.deepEqual(app.direct, [[region, undefined]]);
    assert.deepEqual(app.deadlines, mode === "expired" ? [10000] : []);
  }
});

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { runInNewContext } from "node:vm";

const shell = readFileSync(new URL("expedition.html", import.meta.url), "utf8");
const loader = shell.slice(shell.indexOf("const send ="), shell.indexOf("const lookCanvas ="));
const display = shell.slice(shell.indexOf("const arrival ="), shell.indexOf("let slow;"));
const site = "http://localhost:9000";
const region = site + "/packs/test.zip";

function load(mode = "ready", origin = "") {
  let observer, timer, worker, terminated = 0;
  const reads = [], direct = [], deadlines = [], preloads = [];
  const ui = {
    message: { textContent: "Opening your adventures…" },
    retry: { hidden: true },
    amount: { textContent: "" },
    download: {
      setAttribute(name, value) { this[name] = value; },
      removeAttribute(name) { delete this[name]; },
    },
  };
  let finish;
  function partial() {
    const bytes = new Uint8Array(256 * 1024);
    return new Response(new ReadableStream({
      start(controller) {
        controller.enqueue(bytes);
        finish = () => {
          controller.enqueue(bytes);
          controller.close();
        };
      },
    }), { headers: { "Content-Length": String(2 * bytes.length) } });
  }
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
        if (mode === "stream") return partial();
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
    document: {
      getElementById: (id) => ui[id],
      createElement: (name) => ({ name }),
      head: { append: (link) => preloads.push(link) },
    },
    fetch: async (url, init) => {
      direct.push([url, init.cache]);
      if (mode === "cached" && url === region) return partial();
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
  const code = loader.replace("returningPlayer = false", "returningPlayer = " + (mode !== "new")).replace("regionHash = ''", "regionHash = 'test'").replace("founderHash = ''", "founderHash = 'founder'").replace("arrivalOrigin = ''", "arrivalOrigin = " + JSON.stringify(origin));
  runInNewContext(code + display + '\nprepareRegion("game", "game.pck"); window.done = () => { started = true; }', env);
  return {
    env, direct, reads, deadlines, ui, preloads,
    finish: () => finish(),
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

test("cold landscape progress reflects actual bytes and waits for the party before drawing", async () => {
  const app = load("stream");
  const { message, download, amount } = app.ui;
  app.core();
  await Promise.resolve();
  app.data();
  await new Promise(setImmediate);
  assert.equal(message.textContent, "Loading the landscape…");
  assert.equal(download.value, 262144);
  assert.equal(download.max, 524288);
  assert.equal(amount.textContent, "50%");
  const party = await app.env.fetch(site + "/packs/hero.zip", { method: "GET" });
  const result = app.get();
  assert.equal(amount.textContent, "50%");
  app.finish();
  assert.equal((await (await result).arrayBuffer()).byteLength, 524288);
  assert.equal(message.textContent, "Preparing your party…");
  assert.equal(amount.textContent, "");
  assert.equal(download.value, undefined);
  await party.text();
  assert.equal(message.textContent, "Drawing the world…");
  app.env.done();
  await (await app.get()).text();
  assert.equal(message.textContent, "Drawing the world…");
});

test("a cold Vale party shares one bounded wait for the landscape", async () => {
  for (const release of ["complete", "deadline"]) {
    const app = load("stream", "vale");
    app.core();
    await Promise.resolve();
    app.data();
    await new Promise(setImmediate);
    const map = app.get();
    const rigs = ["alden", "rook", "mira"].map((id) => site + "/packs/" + id + ".zip");
    const party = rigs.map((url) => app.env.fetch(url, { method: "GET" }));
    assert.deepEqual(app.direct, []);
    assert.deepEqual(app.deadlines, [10000, 30000, 1400]);
    if (release === "complete") app.finish();
    else app.timeout();
    await new Promise(setImmediate);
    assert.deepEqual(app.direct, rigs.map((url) => [url, undefined]));
    if (release === "deadline") app.finish();
    assert.equal((await (await map).arrayBuffer()).byteLength, 524288);
    for (const response of party) assert.equal(await (await response).text(), "normal");
    assert.deepEqual(app.reads, [region]);
  }
});

test("direct streams report known sizes and leave timeout instructions intact", async () => {
  const app = load("cached");
  app.core();
  app.data();
  const body = (await app.get()).arrayBuffer();
  await new Promise(setImmediate);
  assert.equal(app.ui.amount.textContent, "50%");
  app.ui.retry.hidden = false;
  app.ui.message.textContent = "Try again";
  app.finish();
  await body;
  assert.equal(app.ui.message.textContent, "Try again");
});

test("a failed worker clears stale progress and unknown response sizes stay indeterminate", async () => {
  const app = load("stream");
  app.core();
  await Promise.resolve();
  app.data();
  await new Promise(setImmediate);
  const result = app.get();
  app.timeout();
  assert.equal(app.ui.amount.textContent, "");
  assert.equal(app.ui.download.value, undefined);
  app.finish();
  assert.equal(await (await result).text(), "normal");
  assert.equal(app.ui.message.textContent, "Drawing the world…");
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

test("only a new adventure preloads the default hero for the creator", () => {
  assert.deepEqual(load("new").preloads, [{
    name: "link", rel: "preload", as: "fetch", crossOrigin: "anonymous", href: site + "/packs/founder.zip",
  }]);
  assert.deepEqual(load().preloads, []);
  assert.deepEqual(load("cached").preloads, []);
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

test("visible movement polls decode compressed snapshots once and leave commands on keepalive", async () => {
  const url = site + "/step?slot=3&pages=1";
  const polls = [], actions = [], replies = [];
  const env = {
    document: { hidden: false },
    location: { origin: site },
    AbortController, Headers, Response, setTimeout, clearTimeout,
    fetch: async (target, options) => {
      actions.push({ target, ...options });
      return new Response("saved");
    },
    XMLHttpRequest: class {
      headers = new Headers();
      open(method, target) {
        this.method = method;
        this.target = target;
      }
      setRequestHeader(key, value) { this.headers.set(key, value); }
      send(body) {
        this.body = body;
        polls.push(this);
      }
    },
  };
  env.window = env;
  const step = shell.slice(shell.indexOf("const pollKeys ="), shell.indexOf("const arrival ="));
  runInNewContext(loader + step, env);
  const move = { init: false, dx: 0.25, dz: -0.5, survey_rev: 4 };
  const request = (data) => env.kithlandsStep(url, JSON.stringify(data), "5/abc", 12000, (...args) => replies.push(args));
  for (const status of [503, 0, 200]) {
    await request(move);
    const poll = polls.at(-1);
    assert.equal(poll.method, "POST");
    assert.equal(poll.target, url);
    assert.equal(poll.timeout, 12000);
    assert.equal(poll.body, JSON.stringify(move));
    assert.equal(poll.headers.get("Content-Type"), "application/json");
    assert.equal(poll.headers.get("X-Field-Sections"), "5/abc");
    assert.equal(poll.headers.get("X-Field-Compression"), "gzip");
    Object.assign(poll, { status, responseText: "new" });
    poll.onloadend();
  }
  assert.deepEqual(replies, [[503, ""], [0, ""], [200, "new"]]);
  for (const extra of [{ init: true }, { leader: 0 }, { action: "spark" }, { future: false }]) {
    await request({ ...move, ...extra });
  }
  env.document.hidden = true;
  await request(move);
  env.document.hidden = false;
  env.XMLHttpRequest = undefined;
  await request(move);
  assert.equal(polls.length, 3);
  assert.equal(actions.length, 6);
  assert.ok(actions.every(a => a.keepalive && a.headers.get("X-Field-Compression") === "gzip"));
  assert.deepEqual(replies.slice(3), actions.map(() => [200, "saved"]));
});

import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import {
  appendFileSync,
  existsSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { createServer } from "node:http";
import { homedir } from "node:os";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));

export function parseMemory(text) {
  const rows = [
    ...text.matchAll(/TOTAL PSS:\s*(\d+)(?:\s+TOTAL RSS:\s*(\d+))?/g),
  ];
  if (!rows.length)
    throw Error("Chrome package PSS unavailable from dumpsys meminfo");
  return {
    processes: rows.length,
    pssKiB: rows.reduce((n, row) => n + Number(row[1]), 0),
    rssKiB: rows.every((row) => row[2])
      ? rows.reduce((n, row) => n + Number(row[2]), 0)
      : null,
  };
}

export function summary(samples) {
  const frames = samples.filter((s) => s.type === "frames");
  const memory = samples.filter((s) => s.type === "chrome");
  const duration = frames.reduce((sum, f) => sum + f.durationMs, 0);
  const draws = frames.reduce((sum, f) => sum + f.gameDraws.frames, 0);
  const actions = new Map(frames.map((f) => [f.navigation, f.input]));
  const gaps = [];
  if (!samples.some((s) => s.type === "ready" && s.wasmBytes > 0))
    gaps.push("WASM transfer");
  if (!draws) gaps.push("WebGL draws");
  if (samples.filter((s) => s.type === "ready").length < 2)
    gaps.push("repeat startup");
  if (memory.length < 3) gaps.push("sustained Chrome memory");
  if (![...actions.values()].some((i) => i.multi)) gaps.push("multi-touch");
  if (![...actions.values()].some((i) => i.touches && i.actionCommands))
    gaps.push("touch and party commands");
  if (![...actions.values()].some((i) => i.resumed))
    gaps.push("interrupted movement recovery");
  return {
    visibleMs: duration,
    drawHz: duration ? Math.round((draws * 10000) / duration) / 10 : null,
    memorySamples: memory.length,
    pssChangeKiB:
      memory.length > 1 ? memory.at(-1).pssKiB - memory[0].pssKiB : null,
    missing: gaps,
  };
}

export function frameSample(stamps, elapsed, previous) {
  const deltas = stamps.slice(1).map((t, i) => t - stamps[i]);
  if (stamps.length && previous !== undefined) deltas.push(stamps[0] - previous);
  deltas.sort((a, b) => a - b);
  return {
    frames: stamps.length,
    hz: elapsed > 0 ? Math.round((stamps.length * 10000) / elapsed) / 10 : null,
    p95IntervalMs: deltas.length
      ? Math.round(deltas[Math.ceil(0.95 * deltas.length) - 1] * 10) / 10
      : null,
    over50ms: deltas.filter((x) => x > 50).length,
  };
}

export function probe(endpoint, summarize) {
  const canvas = document.getElementById("canvas");
  const now = () => performance.now();
  const log = (type, data) => {
    try {
      navigator.sendBeacon(
        endpoint,
        JSON.stringify({
          type,
          navigation: performance.timeOrigin,
          ms: Math.round(now()),
          ...data,
        }),
      );
    } catch {
      console.warn("Tablet metrics unavailable");
    }
  };
  let drawn = false,
    start = null,
    last = 0,
    moving = false,
    interrupted = false,
    released = false;
  const raf = [],
    draws = [];
  let lastRaf, lastDraw;
  const input = {
    touches: 0,
    multi: 0,
    cancelled: 0,
    interrupted: 0,
    stopped: 0,
    resumed: 0,
    moveCommands: 0,
    actionCommands: 0,
    acknowledgements: 0,
    requestFailures: 0,
  };
  for (const key of [
    "drawElements",
    "drawArrays",
    "drawElementsInstanced",
    "drawArraysInstanced",
  ]) {
    const api = WebGL2RenderingContext.prototype;
    const fn = api[key];
    api[key] = function () {
      if (!drawn && this.canvas === canvas) drawn = true;
      return fn.apply(this, arguments);
    };
  }
  function flush() {
    if (start === null) return;
    const t = now(),
      durationMs = t - start;
    if (durationMs > 0)
      log("frames", {
        durationMs: Math.round(durationMs),
        raf: summarize(raf, durationMs, lastRaf),
        gameDraws: summarize(draws, durationMs, lastDraw),
        input: { ...input },
        width: innerWidth,
        height: innerHeight,
      });
    start = t;
    lastRaf = raf.at(-1) ?? lastRaf;
    lastDraw = draws.at(-1) ?? lastDraw;
    raf.length = draws.length = 0;
  }
  function tick(t) {
    if (start !== null && !document.hidden && t >= start) {
      raf.push(t);
      if (drawn) draws.push(t);
      if (t - start >= 10000) flush();
    }
    drawn = false;
    requestAnimationFrame(tick);
  }
  requestAnimationFrame(tick);
  const interrupt = () => {
    if (moving && !interrupted) {
      input.interrupted++;
      interrupted = true;
      released = false;
      last = now();
    }
  };
  canvas.addEventListener(
    "touchstart",
    (e) => {
      input.touches++;
      if (e.touches.length > 1) input.multi++;
      if (released) interrupted = false;
    },
    { passive: true },
  );
  canvas.addEventListener(
    "touchcancel",
    () => {
      input.cancelled++;
      interrupt();
    },
    { passive: true },
  );
  window.addEventListener("blur", interrupt);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) {
      interrupt();
      flush();
      lastRaf = lastDraw = undefined;
      start = null;
    } else if (ready) start = now();
    drawn = false;
  });
  let ready = false;
  window.tabletMetrics = {
    ready() {
      ready = true;
      start = document.hidden ? null : now();
      const files = performance
        .getEntriesByType("resource")
        .concat(window.kithlandsRegionTiming ?? [])
        .filter(
          (e) =>
            new URL(e.name).origin === location.origin &&
            !new URL(e.name).pathname.startsWith("/step"),
        );
      const navigation = performance.getEntriesByType("navigation")[0];
      log("ready", {
        width: innerWidth,
        height: innerHeight,
        maxTouchPoints: navigator.maxTouchPoints,
        resources: files.length,
        transferBytes: files.reduce(
          (sum, f) => sum + f.transferSize,
          navigation?.transferSize ?? 0,
        ),
        zeroTransfer: files.filter((f) => !f.transferSize).length,
        wasmBytes:
          files.find((f) => new URL(f.name).pathname.endsWith(".wasm"))
            ?.transferSize ?? null,
        packBytes: files
          .filter((f) => new URL(f.name).pathname.endsWith(".zip"))
          .reduce((sum, f) => sum + f.transferSize, 0),
      });
    },
    step(body, status) {
      if (status !== 200) {
        input.requestFailures++;
        return;
      }
      input.acknowledgements++;
      let command;
      try {
        command = JSON.parse(body);
      } catch {
        input.requestFailures++;
        return;
      }
      if (command.action || command.leader != null || command.go)
        input.actionCommands++;
      moving = Boolean(command.dx || command.dz);
      if (moving) input.moveCommands++;
      if (interrupted && !moving && !released) {
        input.stopped++;
        released = true;
        log("movementStopped", { elapsedMs: Math.round(now() - last) });
      } else if (!interrupted && released && moving) {
        input.resumed++;
        released = false;
        log("movementResumed", {});
      }
    },
  };
}

export function instrument(html, endpoint) {
  const patches = [
    [
      '<script src="index.js"></script>',
      "<script>(" +
        probe.toString() +
        ")(" +
        JSON.stringify(endpoint) +
        "," +
        frameSample.toString() +
        ');</script><script src="index.js"></script>',
    ],
    ["started = true;", "started = true; window.tabletMetrics.ready();"],
    [
      "complete(status, text);",
      "window.tabletMetrics.step(body,status); complete(status, text);",
    ],
  ];
  for (const [before, after] of patches) {
    if (html.split(before).length !== 2)
      throw Error("Incompatible game shell: " + before);
    html = html.replace(before, () => after);
  }
  return html;
}

function adb(...args) {
  const sdk = [
    process.env.ANDROID_HOME,
    process.env.ANDROID_SDK_ROOT,
    join(homedir(), "Android/Sdk"),
    join(homedir(), "Library/Android/sdk"),
  ];
  const tool =
    sdk
      .filter(Boolean)
      .map((dir) => join(dir, "platform-tools/adb"))
      .find(existsSync) ?? "adb";
  return execFileSync(tool, ["-d", ...args], {
    encoding: "utf8",
    timeout: 12000,
    maxBuffer: 8 * 1024 * 1024,
  }).trim();
}

const help = `node scripts/expedition_android_metrics.mjs FIELD_PORT [minutes]
Use an existing web export, a USB-authorized Android tablet and Chrome. Default 15 minutes.
A disposable party and two temporary reverse ports are used. No installation, existing save access or browser automation.
In Chrome, close unrelated tabs first for stable memory readings. Enter the printed address. Move using the stick, tap a party frame and fight. Hold movement while switching apps, return, check for drift, then move again. Rotate and try a two-finger gesture. Repeat the same route throughout. Reload once at the end to compare warm startup.
The ready event measures navigation through the game ready callback. transferBytes includes the document and completed resources except step requests. Confirm nonzero wasmBytes for a network load. This measures USB transfer, not cellular performance.
Frames are visible-window RAF and WebGL draw-bearing callbacks, not physical presentations. Input counts reset on reload and are cumulative per navigation. Verify actual responses and comfort on the tablet. Memory is aggregate Chrome package PSS and RSS where available, including other tabs. This browser test cannot certify the native APK, which needs its own install and matching Mac host.`;

export async function measure(port, minutes, device = adb) {
  if (
    !Number.isInteger(port) ||
    port < 1024 ||
    port > 65535 ||
    !Number.isFinite(minutes) ||
    minutes < 1 ||
    minutes > 180
  )
    throw Error(help);
  const build = join(root, "client/tmp/expedition-" + port);
  const web = join(build, "web");
  const html = readFileSync(join(web, "index.html"), "utf8");
  if (!existsSync(join(build, "field")))
    throw Error("Missing field host for " + build);
  if (
    device("get-state") !== "device" ||
    ["ro.kernel.qemu", "ro.boot.qemu"].some(
      (prop) => device("shell", "getprop", prop) === "1",
    )
  )
    throw Error("Requires one physical USB tablet");
  if (
    !device("shell", "pm", "path", "com.android.chrome").startsWith("package:")
  )
    throw Error("Chrome for Android is required");
  const out = mkdtempSync(join(root, "client/tmp/tablet-metrics-"));
  const scratch = mkdtempSync(join(out, "scratch-"));
  const temp = mkdtempSync(join(scratch, "web-"));
  const report = join(out, "metrics.jsonl");
  const log = (row) => {
    const entry = JSON.stringify({ at: new Date().toISOString(), ...row });
    appendFileSync(report, entry + "\n");
    console.log(entry);
  };
  const mappings = [];
  const observations = [];
  let game, origin, interval, limit, finish;
  const stop = new Promise((resolve) => {
    finish = resolve;
  });
  for (const signal of ["SIGTERM", "SIGINT"]) process.once(signal, finish);
  const receiver = createServer(async (req, res) => {
    if (
      !origin ||
      req.headers.origin !== origin ||
      req.method !== "POST" ||
      req.url !== "/sample" ||
      !(Number(req.headers["content-length"]) <= 4096)
    )
      return res.writeHead(403).end();
    try {
      let raw = "";
      for await (const part of req) raw += part;
      const sample = JSON.parse(raw);
      if (
        !["frames", "ready", "movementStopped", "movementResumed"].includes(
          sample.type,
        )
      )
        throw Error("Invalid sample");
      log(sample);
      observations.push(sample);
      if (sample.type === "ready" && !interval) {
        clearTimeout(limit);
        limit = setTimeout(finish, minutes * 60000);
        interval = setInterval(memory, 15000);
        memory();
      }
      res.writeHead(204).end();
    } catch {
      res.writeHead(400).end();
    }
  });
  function memory() {
    try {
      const sample = {
        type: "chrome",
        ...parseMemory(
          device(
            "shell",
            "dumpsys",
            "meminfo",
            "-a",
            "--package",
            "com.android.chrome",
          ),
        ),
      };
      observations.push(sample);
      log(sample);
    } catch {
      log({ type: "missingMemory" });
    }
  }
  try {
    receiver.listen(0, "127.0.0.1");
    await once(receiver, "listening");
    const collector = receiver.address().port;
    for (const name of readdirSync(web)) {
      if (name !== "index.html") symlinkSync(join(web, name), join(temp, name));
    }
    writeFileSync(
      join(temp, "index.html"),
      instrument(html, "http://localhost:" + collector + "/sample"),
    );
    const save = join(scratch, "party.json");
    execFileSync(
      "go",
      ["test", "-count=1", "./cmd/mill_preview", "-run", "^TestPartyFixture$"],
      {
        cwd: join(root, "server"),
        env: { ...process.env, KITHLANDS_PARTY_FIXTURE: save },
        stdio: "inherit",
      },
    );
    game = spawn(
      join(build, "field"),
      [
        "-field",
        "-create",
        "-shared",
        join(root, "shared"),
        "-web",
        temp,
        "-save",
        save,
        "-port",
        "0",
        "-report-port",
      ],
      { stdio: ["ignore", "pipe", "inherit"] },
    );
    const [bound] = await Promise.race([
      once(createInterface({ input: game.stdout }), "line"),
      once(game, "exit").then(() => {
        throw Error("Host exited before launch");
      }),
    ]);
    if (!/^\d+$/.test(bound)) throw Error("Missing game port");
    for (const number of [collector, bound]) {
      const socket = "tcp:" + number;
      device("reverse", "--no-rebind", socket, socket);
      mappings.push(socket);
    }
    origin = "http://localhost:" + bound;
    console.log(help + "\n" + report + "\n" + origin + "/");
    log({
      type: "start",
      port,
      minutes,
      android: device("shell", "getprop", "ro.build.version.sdk"),
    });
    limit = setTimeout(() => finish("startup timeout"), 180000);
    const reason = await Promise.race([
      stop,
      once(game, "exit").then(() => "host exited"),
    ]);
    if (interval) memory();
    const result = summary(observations);
    if (result.visibleMs < minutes * 30000)
      result.missing.push("sustained foreground play");
    log({
      type: "end",
      reason: reason ?? "duration",
      ...result,
    });
    if (!interval || reason === "host exited")
      throw Error("Measurement incomplete. Check the tablet and host.");
  } finally {
    clearInterval(interval);
    clearTimeout(limit);
    for (const socket of mappings.reverse()) {
      try {
        device("reverse", "--remove", socket);
      } catch {
        console.error("Could not remove USB mapping " + socket);
      }
    }
    game?.kill();
    receiver.close();
    if (game?.pid && game.exitCode === null && game.signalCode === null)
      await once(game, "exit");
    rmSync(scratch, { recursive: true, force: true });
  }
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  if (process.argv.includes("--help")) console.log(help);
  else await measure(Number(process.argv[2]), Number(process.argv[3] ?? 15));
}

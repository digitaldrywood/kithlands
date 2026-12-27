// Run against the standalone browser package. All practice state lives in memory.
import { residentBytes } from "./expedition-frames.mjs";
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { basename, join, resolve } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const tmp = fileURLToPath(new URL("../tmp/", import.meta.url));
const pkg = resolve(tmp, basename(process.argv[2]));
assert.match(basename(pkg), /^Kithlands-Browser-\w+$/);
const delays = process.argv.includes("--reaction") ? [500, 1000, 1400] : [];
const attempts = delays.length
  ? delays.length + 1
  : Number(
      process.argv
        .find((arg) => arg.startsWith("--attempts="))
        ?.split("=")[1] ?? 2,
    );
assert(Number.isInteger(attempts) && attempts >= 2 && attempts <= 100);
const started = performance.now();
const dir = mkdtempSync(join(tmp, "black-flood-"));
console.log(dir);
const touch = process.argv.includes("--touch");
const save = join(pkg, "flood.json");
const original = readFileSync(save);
const server = spawn(
  join(pkg, "field"),
  [
    "-field",
    "-create",
    "-drill",
    "-shared",
    join(pkg, "shared"),
    "-web",
    join(pkg, "web"),
    "-save",
    save,
    "-port",
    "0",
    "-report-port",
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let browser, page;
const trace = [],
  errors = [];
try {
  const [port] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Server quit");
    }),
  ]);
  assert(Number(port) > 0);
  // A refresh may leave older compressed files in the export directory.
  // Check the actual decoded HTTP responses, including the fallback path.
  for (const name of ["index.js", "index.wasm", "index.pck"]) {
    const expected = readFileSync(join(pkg, "web", name));
    for (const encoding of ["identity", "br", "gzip"]) {
      const response = await fetch("http://127.0.0.1:" + port + "/" + name, {
        headers: { "Accept-Encoding": encoding },
      });
      assert(response.ok);
      const body = Buffer.from(await response.arrayBuffer());
      assert(expected.equals(body), name + " mismatch for " + encoding);
    }
  }
  browser = await chromium.launchPersistentContext(join(dir, "profile"), {
    headless: true,
    hasTouch: touch,
    viewport: touch
      ? { width: 740, height: 1120 }
      : { width: 1280, height: 720 },
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = await browser.newPage();
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      errors.push(m.text().slice(0, 200));
  });
  page.on("response", async (response) => {
    if (!response.ok() || !response.url().includes("/step?")) return;
    const f = await response.json().catch(() => null);
    if (!f?.party?.length) return;
    const target = f.enemies.find((e) => e.id === f.target);
    trace.push({
      attempt: f.drill_attempt,
      level: f.level,
      party: f.party.map((h) => [h.hero_id, h.hp, h.mana, h.tactic.switch]),
      target: f.target,
      bossHP: target?.hp,
      warning: target?.remaining,
      incoming: target?.cast,
      verdict: f.drill_counter,
      ready: f.skills
        .filter((s) => s.learned && !s.reason && !s.locked && s.remaining <= 0)
        .map((s) => s.id),
      counter: f.skills.find((s) => s.counter)?.id,
      cast: f.cast,
      caster: f.caster,
      left: f.remaining,
      events: (f.events ?? []).map((e) => [e.actor, e.kind, e.target]),
    });
  });
  let cursor = 0;
  async function until(test, label) {
    const end = Date.now() + 30000;
    while (Date.now() < end) {
      while (cursor < trace.length) {
        const f = trace[cursor++];
        if (test(f)) return f;
      }
      if (errors.length) throw Error(errors.join("\n"));
      await page.waitForTimeout(10);
    }
    throw Error("Missing " + label);
  }
  const shot = (label) =>
    page.screenshot({ path: join(dir, label + ".jpg"), quality: 90 });
  const skill = (i) =>
    touch
      ? page.touchscreen.tap(54 + 70 * (i - 1), 1040)
      : page.keyboard.press(String(i));
  const study = process.argv.includes("--briefing");
  const downloads = [];
  if (study) {
    const network = await browser.newCDPSession(page);
    await network.send("Network.emulateNetworkConditions", {
      offline: false,
      latency: 60,
      downloadThroughput: 2500000,
      uploadThroughput: 625000,
    });
    page.on("request", (request) =>
      downloads.push(new URL(request.url()).pathname),
    );
  }
  await page.goto("http://127.0.0.1:" + port + "/#flood");
  assert.equal(await page.locator("h1").textContent(), "Black Flood");
  await page.evaluate(() => document.fonts.ready);
  await shot("brief");
  const enter = page.getByRole("button", { name: "Enter the fight" });
  if (study) {
    await page.waitForTimeout(11000);
    assert(await enter.isVisible());
    assert(!downloads.includes("/step"));
    assert(downloads.some((path) => path.endsWith(".wasm")));
    assert(downloads.some((path) => path.endsWith(".pck")));
  }
  const entering = performance.now();
  if (touch) await enter.tap();
  else await enter.click();
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  if (study) {
    console.log("Enter to field ms", Math.round(performance.now() - entering));
    for (const suffix of [".wasm", ".pck"]) {
      assert.equal(downloads.filter((path) => path.endsWith(suffix)).length, 1);
    }
  }
  const start = await until((f) => f.attempt === 1, "drill");
  assert.equal(start.level, 14);
  assert.deepEqual(
    start.party.map((p) => p[0]),
    ["alden", "rook", "mira"],
  );
  const opening = await until(
    (f) =>
      f.warning > 1.1 && f.counter === "interrupt" && f.ready.includes("spark"),
    "opening",
  );
  await skill(3);
  const flame = await until((f) => f.caster === "rook", "Wildfire");
  assert.equal(flame.counter, "interrupt");
  await shot("cast");
  await skill(5);
  const daze = await until(
    (f) =>
      f.events.some(
        ([a, k, t]) => a === "0" && k === "interrupt" && t === opening.target,
      ),
    "Daze",
  );
  assert.deepEqual(daze.verdict, {
    target: opening.target,
    cast: opening.incoming,
    result: "stopped",
  });
  assert.equal(daze.caster, "rook");
  assert(daze.left > 0 && daze.left < flame.left && !daze.warning);
  await shot("counter");
  const release = await until(
    (f) =>
      f.events.some(
        ([a, k, t]) => a === "1" && k === "spark" && t === opening.target,
      ),
    "release",
  );
  assert(!release.cast && release.bossHP < daze.bossHP);
  await page.waitForTimeout(210);
  await shot("hit");
  if (touch) await page.touchscreen.tap(84, 956);
  else await page.keyboard.press("F8");
  await page.waitForTimeout(400);
  await shot("retry");
  const samples = [];
  const processes =
    attempts > 2 ? await browser.browser().newBrowserCDPSession() : null;
  const session = processes ? await browser.newCDPSession(page) : null;
  if (delays.length) {
    await session.send("Network.emulateNetworkConditions", {
      offline: false,
      latency: 60,
      downloadThroughput: 2500000,
      uploadThroughput: 625000,
    });
  }
  for (let attempt = 2; attempt <= attempts; attempt++) {
    if (touch) await page.touchscreen.tap(566, 752);
    else await page.mouse.click(784, 500);
    const again = await until((f) => f.attempt === attempt, "retry");
    for (const key of ["party", "target", "bossHP", "level", "ready"])
      assert.deepEqual(again[key], start[key], key);
    const cue = await until(
      (f) =>
        f.attempt === attempt && f.counter === "interrupt" && f.warning > 1,
      "opening " + attempt,
    );
    const observed = performance.now();
    const delay = delays[attempt - 2];
    if (delay) {
      assert.equal(cue.incoming, opening.incoming);
      await shot("cue-" + delay);
      await page.waitForTimeout(
        Math.max(0, observed + delay - performance.now()),
      );
    }
    const input = performance.now();
    await skill(5);
    const repeat = await until(
      (f) => f.attempt === attempt && f.verdict,
      "Daze " + attempt,
    );
    const replyMs = Math.round(performance.now() - input);
    if (delay)
      console.log(
        "Requested ms, observed cue to input ms, warning remaining, verdict, reply ms",
        delay,
        Math.round(input - observed),
        cue.warning,
        repeat.verdict.result,
        replyMs,
      );
    if (touch) await page.touchscreen.tap(84, 956);
    else await page.keyboard.press("F8");
    await page.waitForTimeout(400);
    if (delay) await shot("reply-" + delay);
    assert.deepEqual(repeat.verdict, daze.verdict);
    assert(
      repeat.events.some(
        ([a, k, t]) => a === "0" && k === "interrupt" && t === opening.target,
      ),
    );
    if (processes) {
      const heap = await session.send("Runtime.getHeapUsage");
      const rss = await residentBytes(processes);
      samples.push({
        attempt,
        elapsed_ms: Math.round(performance.now() - started),
        snapshots: trace.length,
        heap,
        rss,
      });
      writeFileSync(join(dir, "memory.json"), JSON.stringify(samples));
      console.log("Attempt", attempt, "renderer bytes", rss.renderer);
    }
  }
  await shot("comparison");
  assert.deepEqual(readFileSync(save), original);
  assert.deepEqual(errors, []);
  console.log("PASS", flame.left, daze.left, release.bossHP);
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  writeFileSync(join(dir, "trace.json"), JSON.stringify(trace));
  server.kill();
  if (browser) await closeProofBrowser(browser, dir);
}

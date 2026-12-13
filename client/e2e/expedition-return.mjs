// Inspect the actual browser compositor around a cold resume and a reload.
// The save and persistent browser profile are private to this run.
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";
const root = fileURLToPath(new URL("../../", import.meta.url));
const buildPort = Number(process.argv[2]);
assert(Number.isInteger(buildPort) && buildPort > 1023 && buildPort < 65536);
const build = join(root, "client/tmp/expedition-" + buildPort);
const hero = process.argv[3] ?? "fenn";
const career = new Map([
  ["fenn", "barrier"],
  ["rook", "flame"],
]).get(hero);
assert(career, "Supply fenn or rook");
const dir = mkdtempSync(join(root, "client/tmp/return-" + hero + "-"));
console.log(dir);
const server = spawn(
  join(build, "field"),
  [
    "-port",
    "0",
    "-report-port",
    "-field",
    "-create",
    "-save",
    join(dir, "company.json"),
    "-web",
    join(build, "web"),
    "-shared",
    join(root, "shared"),
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let context;
try {
  const [port] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Preview exited");
    }),
  ]);
  assert(Number(port) > 0);
  const base = "http://127.0.0.1:" + port;
  for (const action of ["create:" + hero + ":" + career, "guide:seen"]) {
    const result = await fetch(base + "/step?slot=1", {
      method: "POST",
      body: JSON.stringify({ action }),
    });
    assert(result.ok);
    assert.equal((await result.json()).story.id, hero);
  }
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    headless: true,
    viewport: { width: 1280, height: 720 },
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = context.pages()[0];
  const errors = [];
  const retry = process.argv.includes("--retry");
  // Routing disables Chromium's HTTP cache. Keep timing runs unmodified.
  const timing = process.argv.includes("--timing");
  assert(!(timing && retry), "Use --retry separately from --timing");
  const region = JSON.parse(
    readFileSync(join(build, "game/world_index.json"), "utf8"),
  )[hero];
  const pack = base + "/packs/" + region.hash + ".zip";
  let requests = 0;
  if (timing) {
    await page.addInitScript(() => {
      const observer = new MutationObserver(() => {
        if (document.getElementById("arrival")?.style.opacity !== "0") return;
        performance.mark("field-reveal");
        observer.disconnect();
      });
      observer.observe(document, {
        subtree: true,
        attributes: true,
        attributeFilter: ["style"],
      });
    });
    page.on("request", (r) => {
      if (r.url() === pack) requests++;
    });
  } else {
    await page.route(pack, async (route) => {
      requests++;
      if (requests === 1 && retry)
        return route.fulfill({ status: 200, body: Buffer.alloc(region.bytes) });
      if (requests === 1) {
        // Keep the first response pending beyond the previous 400 ms fade.
        await page.waitForTimeout(750);
        if (!(await page.locator("#arrival").isVisible()))
          errors.push("Shell disappeared during landscape download");
      }
      await route.continue();
    });
  }
  page.on("request", (r) => {
    if (r.url().endsWith("/kingfisher.webp"))
      errors.push("Incorrect startup landscape");
  });
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error") errors.push(m.text());
    if (m.text().includes("Landscape")) console.log(m.text());
  });
  const cdp = await context.newCDPSession(page);
  let frames = [];
  cdp.on("Page.screencastFrame", ({ sessionId, data, metadata }) => {
    frames.push({ stamp: Math.round(metadata.timestamp * 1000), data });
    void cdp.send("Page.screencastFrameAck", { sessionId }).catch(() => {});
  });
  for (const run of ["cold", "reload"]) {
    frames = [];
    if (!timing)
      await cdp.send("Page.startScreencast", {
        format: "jpeg",
        quality: 78,
        maxWidth: 640,
        maxHeight: 360,
        everyNthFrame: 1,
      });
    const started = Date.now();
    const first = page.waitForResponse(
      (r) => r.url().startsWith(base + "/step?") && r.ok(),
      { timeout: 120000 },
    );
    if (run === "cold") await page.goto(base + "/");
    else await page.reload();
    const saved = await (await first).json();
    assert.equal(saved.story.id, hero);
    const resumed = page.waitForResponse(
      (r) => r.url().startsWith(base + "/step?") && r.ok(),
      { timeout: 120000 },
    );
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    const handoff = Date.now() - started;
    if (run === "cold" && retry) {
      await page.screenshot({ path: join(dir, "retry.png") });
      assert.equal(requests, 1);
      await page.mouse.click(640, 390);
    }
    assert.equal((await (await resumed).json()).story.id, hero);
    await page.screenshot({ path: join(dir, run + "-field.png") });
    if (timing) {
      const reveal = await page.evaluate(() =>
        Math.round(performance.getEntriesByName("field-reveal")[0].startTime),
      );
      const resources = await page.evaluate(() =>
        performance.getEntriesByType("resource").map((r) => ({
          path: new URL(r.name).pathname,
          start: Math.round(r.startTime),
          end: Math.round(r.responseEnd),
          transferred: r.transferSize,
          decoded: r.decodedBodySize,
        })),
      );
      writeFileSync(
        join(dir, run + ".json"),
        JSON.stringify({ reveal, handoff, resources }, null, 2),
      );
      for (const ext of [".js", ".wasm", ".pck"]) {
        const core = resources.filter(
          (r) =>
            r.path.startsWith("/kith-") &&
            r.path.endsWith(ext) &&
            !r.path.includes("worklet"),
        );
        assert.equal(core.length, 1, ext);
        assert(core[0].decoded > 0);
        assert.equal(
          core[0].transferred === 0,
          run === "reload",
          ext + " cache",
        );
      }
      console.log(
        run,
        "reveal",
        reveal,
        "ms, arrival removed by",
        handoff,
        "ms",
      );
      continue;
    }
    await cdp.send("Page.stopScreencast");
    assert(frames.length > 0);
    const timeline = frames.map(({ stamp, data }, i) => {
      const file = run + "-" + String(i).padStart(4, "0") + ".jpg";
      writeFileSync(join(dir, file), Buffer.from(data, "base64"));
      return { file, ms: stamp - started };
    });
    writeFileSync(
      join(dir, run + ".json"),
      JSON.stringify({ handoff, timeline }, null, 2),
    );
    console.log(
      run,
      frames.length,
      "frames, arrival removed by",
      handoff,
      "ms",
    );
  }
  assert.equal(requests, retry ? 2 : 1);
  if (retry) {
    const digest = createHash("sha256")
      .update(Buffer.alloc(region.bytes))
      .digest("hex");
    assert.equal(
      errors.shift(),
      `WARNING: Cannot mount landscape ${hero}, received ${digest}`,
    );
    assert.match(
      errors.shift(),
      /^\s*at: push_warning \(core\/variant\/variant_utility\.cpp:\d+\)$/,
    );
  }
  assert.deepEqual(errors, []);
  console.log("PASS · Saved homeland, loading handoff and reload");
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

// Render an out-and-back step on a private in-memory server. The Godot
// stride test checks the angle. Inspect these images for the actual pose.
import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import { createInterface } from "node:readline";
import { mkdtempSync } from "node:fs";
import assert from "node:assert/strict";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const root = fileURLToPath(new URL("../../", import.meta.url));
const build = join(root, "client/tmp", "expedition-" + port);

for (const [hero, skill] of [
  ["alden", "cleave"],
  ["fenn", "barrier"],
]) {
  const dir = mkdtempSync(join(root, "client/tmp", hero + "-turn-"));
  console.log(dir);
  const server = spawn(
    join(build, "field"),
    [
      "-port",
      "0",
      "-report-port",
      "-field",
      "-create",
      "-shared",
      join(root, "shared"),
      "-web",
      join(build, "web"),
    ],
    { stdio: ["ignore", "pipe", "inherit"] },
  );
  let context;
  try {
    const lines = createInterface({ input: server.stdout });
    const bound = Number((await lines[Symbol.asyncIterator]().next()).value);
    assert(bound > 0);
    const base = "http://127.0.0.1:" + bound;
    const command = async (action) =>
      (
        await fetch(base + "/step?slot=1", {
          method: "POST",
          body: JSON.stringify({ action }),
        })
      ).json();
    const first = await command("create:" + hero + ":" + skill);
    assert.equal(first.story.id, hero);
    await command("guide:seen");
    context = await chromium.launchPersistentContext(join(dir, "profile"), {
      headless: true,
      viewport: { width: 1280, height: 720 },
      ...(process.platform === "darwin"
        ? { channel: "chrome", args: ["--use-angle=metal"] }
        : {}),
    });
    const page = context.pages()[0];
    const errors = [];
    page.on("console", (m) => {
      if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
        errors.push(m.text().slice(0, 240));
    });
    page.on("pageerror", (e) => errors.push(e.message));
    const position = async () => {
      const r = await page.waitForResponse(
        (r) => r.url().includes("/step?") && r.ok(),
        { timeout: 30000 },
      );
      const player = (await r.json()).party[0];
      return [player.x, player.z];
    };
    await page.goto(base + "/");
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 90000 });
    await position();
    await page.keyboard.press("h");
    await page.keyboard.press("z");
    await page.mouse.move(684, 290);
    await page.mouse.wheel(0, 101);
    await page.waitForTimeout(1500);
    const shot = (name) => page.screenshot({ path: join(dir, name + ".png") });
    const [x, z] = await position();
    await page.keyboard.down("ArrowDown");
    await page.waitForTimeout(950);
    await page.keyboard.up("ArrowDown");
    await page.waitForTimeout(920);
    const [a, b] = await position();
    assert(Math.hypot(a - x, b - z) > 2);
    await shot("approach");
    await page.keyboard.down("ArrowUp");
    try {
      // Release on the first packet that moves back along the approach.
      for (let n = 0; n < 12; n++) {
        const [u, v] = await position();
        if (Math.hypot(a - u, b - v) > 0.02) break;
      }
    } finally {
      await page.keyboard.up("ArrowUp");
    }
    for (let i = 0; i < 5; i++) await shot("turn-" + i);
    await page.waitForTimeout(850);
    const [u, v] = await position();
    const step = Math.hypot(a - u, b - v);
    console.log(hero, "return distance", step);
    assert(step > 0 && step < 1.6 && (u - a) * (a - x) + (v - b) * (b - z) < 0);
    await shot("rest");
    assert.deepEqual(errors, []);
  } finally {
    server.kill();
    await closeProofBrowser(context, dir);
  }
}

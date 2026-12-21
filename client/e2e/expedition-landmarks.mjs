import { observeWave } from "./expedition-wave.mjs";
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import { join } from "node:path";
import { once } from "node:events";
import { createInterface } from "node:readline";
import {
  mkdtempSync,
  writeFileSync,
  readFileSync,
  copyFileSync,
  readdirSync,
} from "node:fs";
import assert from "node:assert/strict";
import { fileURLToPath } from "node:url";
import { createHash } from "node:crypto";
// Use an exported game with its own server, profile and save per visit.
const root = fileURLToPath(new URL("../../", import.meta.url));
const buildPort = Number(process.argv[2]);
assert(
  Number.isInteger(buildPort) && buildPort > 1023 && buildPort < 65536,
  "Specify the FIELD_PORT of a build-only web export",
);
const build = join(root, "client/tmp/expedition-" + buildPort);
const index = JSON.parse(readFileSync(join(build, "game/world_index.json")));
// The optional directory contains fresh copies exported by TestRenewalJourney.
const battle = process.argv[3] === "--battle";
const restored = !battle && process.argv[3];
for (const [id, role] of battle
  ? [
      ["rook", "flame"],
      ["fenn", "barrier"],
    ]
  : restored
    ? [["rook"], ["fenn"]]
    : [
        ["kest", "chain"],
        ["oren", "bloom"],
      ]) {
  const pack = index[id];
  const file = readFileSync(join(build, "web/packs", pack.hash + ".zip"));
  assert.equal(file.length, pack.bytes);
  assert.equal(createHash("sha256").update(file).digest("hex"), pack.hash);
  const dir = mkdtempSync(join(root, "client/tmp/landmark-" + id + "-"));
  console.log(dir);
  if (restored) {
    const matches = readdirSync(restored).filter((n) => n.startsWith(id + "-"));
    assert.equal(matches.length, 1);
    copyFileSync(
      join(restored, matches[0], "company.json"),
      join(dir, "company.json"),
    );
  }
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
  let ctx;
  try {
    const [port] = await Promise.race([
      once(createInterface({ input: server.stdout }), "line"),
      once(server, "exit").then(() => {
        throw Error("Preview exited during startup");
      }),
    ]);
    assert(Number(port) > 0);
    const base = "http://127.0.0.1:" + port;
    const step = async (c) => {
      const response = await fetch(base + "/step?slot=1", {
        method: "POST",
        body: JSON.stringify(c),
      });
      assert(response.ok);
      return response.json();
    };
    const first = await step(
      restored ? {} : { action: "create:" + id + ":" + role },
    );
    assert.equal(first.story.id, id);
    if (restored) {
      assert.equal(first.renewal, 3);
      assert(first.origin_step >= 3, "Lost chapter progress on return");
    } else await step({ action: "guide:seen" });
    const issues = [];
    ctx = await chromium.launchPersistentContext(join(dir, "profile"), {
      headless: true,
      viewport: { width: 1280, height: 720 },
      ...(process.platform === "darwin"
        ? { channel: "chrome", args: ["--use-angle=metal"] }
        : {}),
    });
    const page = await ctx.newPage();
    page.on("pageerror", (e) => issues.push(e.message));
    page.on("console", (m) => {
      if (m.type() === "error" || /ERROR|WARNING/.test(m.text()))
        issues.push(m.text().slice(0, 310));
      if (m.type() === "error" || /WARN|Godot|OpenGL|SCRIPT/.test(m.text()))
        console.log(m.type(), m.text().slice(0, 220));
    });
    page.on("response", (r) => {
      if (!r.ok() && r.status() !== 304) issues.push([r.status(), r.url()]);
    });
    if (battle) await page.addInitScript(observeWave);
    const shot = async (name) => {
      await page.waitForTimeout(1800);
      await page.screenshot({ path: join(dir, name + ".png") });
      console.log("captured", name);
    };
    const [loaded] = await Promise.all([
      page.waitForResponse(base + "/packs/" + pack.hash + ".zip", {
        timeout: 120000,
      }),
      page.goto(base + "/"),
    ]);
    assert(loaded.ok());
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    const leaderAt = async (x, z) => {
      await page.waitForResponse(
        async (r) => {
          if (!r.ok() || !r.url().includes("/step?")) return false;
          const hero = (await r.json()).party?.[0];
          return hero && Math.hypot(hero.x - x, hero.z - z) < 0.2;
        },
        { timeout: 90000 },
      );
    };
    await leaderAt(first.party[0].x, first.party[0].z);
    await page.waitForTimeout(4200);
    if (battle) {
      if (process.argv.includes("--clean")) await page.keyboard.press("h");
      const foe = "origin_" + id + "_1";
      const waitForStep = (condition) =>
        page.waitForResponse(
          async (r) => {
            if (!r.ok() || !r.url().includes("/step?")) return false;
            return condition(await r.json());
          },
          { timeout: 60000 },
        );
      const warning = waitForStep((frame) =>
        frame.enemies?.some((e) => e.id === foe && e.radius > 0),
      );
      // Fenn starts beyond the server's command range. Walk the path
      // until both founders can legally give the same attack order.
      const target = first.enemies.find((e) => e.id === foe);
      await step({ go: true, x: target.x, z: target.z });
      await waitForStep(
        (frame) =>
          Math.hypot(frame.party[0].x - target.x, frame.party[0].z - target.z) <
          19,
      );
      await step({ action: "engage:" + foe });
      await warning;
      await page.evaluate(() => {
        window.watchWave = true;
      });
      const impact = waitForStep((frame) =>
        frame.events?.some((e) => e.actor === foe && e.kind === "rupture"),
      );
      await page.screenshot({ path: join(dir, "warning.png") });
      await impact;
      await page.waitForTimeout(1150);
      const samples = await page.evaluate(() => window.readWave());
      assert.deepEqual(
        samples.map((f) => f.name),
        ["impact", "crest"],
        "Missed release phase",
      );
      for (const { name, age, png } of samples) {
        console.log(id, name, "phase", age);
        writeFileSync(join(dir, name + ".png"), Buffer.from(png, "base64"));
      }
      await page.screenshot({ path: join(dir, "recovery.png") });
      assert.deepEqual(issues, []);
      continue;
    }
    await shot("arrival");
    await page.keyboard.press("h");
    if (restored) {
      await shot("clean");
      await page.keyboard.press("z");
      await shot("zoom");
      assert.deepEqual(issues, []);
      continue;
    }
    await page.keyboard.press("z");
    await page.mouse.move(684, 290);
    await page.mouse.wheel(0, -101);
    // Approach the return marker and first quest from the same side as the native study.
    for (const i of [-1, 0]) {
      const site = first.world.sites.find(
        (s) => s.id === "origin_" + id + "_" + i,
      );
      const x = site.x + 1.3,
        z = site.z + 0.5;
      await step({ go: true, x, z });
      await leaderAt(x, z);
      await shot(site.prop);
    }
    assert.deepEqual(issues, []);
  } finally {
    server.kill();
    await closeProofBrowser(ctx, dir);
  }
}

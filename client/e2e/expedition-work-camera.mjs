// Run against a build-only expedition folder. Every run earns its own visit.
import assert from "node:assert/strict";
import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { setTimeout as wait } from "node:timers/promises";
import { fileURLToPath } from "node:url";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port > 1023 && port < 65536);
const tall = process.argv.includes("--tall");
const native = process.argv.includes("--native");
const viewport = tall
  ? { width: 540, height: 960 }
  : { width: 1280, height: 720 };
const dir = mkdtempSync(join(root, "client/tmp/survey-"));
console.log(dir);
const build = join(root, "client/tmp/expedition-" + port);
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
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Field server stopped");
    }),
  ]);
  assert(Number(bound) > 0);
  const base = "http://127.0.0.1:" + bound + "/";
  async function step(command = {}) {
    const r = await fetch(base + "step?slot=1", {
      method: "POST",
      body: JSON.stringify(command),
      signal: AbortSignal.timeout(10000),
    });
    assert(r.ok);
    return r.json();
  }
  const first = await step({ action: "create:rook:flame" });
  const site = (n) =>
    first.world.sites.find((s) => s.id === "origin_rook_" + n);
  const bed = site(2),
    foe = site(1);
  const x = bed.x - 3,
    z = bed.z - 3;
  let frame = await step({ action: "guide:seen" });
  for (let i = 0; i < 300; i++) {
    const lead = frame.party[0];
    const target = frame.story.action;
    let command = {};
    if (target === "use:" + site(0).id) {
      if (frame.council) {
        const reply = frame.council.replies[0].id;
        assert.equal(reply, "opening:rook");
        command = { action: "reply:" + reply };
      } else if (!frame.path?.length) {
        const jar = site(0);
        command = frame.nearby?.some((option) => option.id === jar.id)
          ? { action: target }
          : { go: true, x: jar.x, z: jar.z };
      }
    } else if (target === "use:" + foe.id) {
      if (frame.combat) {
        if (i % 4 === 0) {
          const basic = frame.skills.find((s) => s.basic && !s.locked);
          assert(basic);
          command = { action: basic.id };
        }
      } else if (!frame.path?.length)
        command = { go: true, x: foe.x, z: foe.z };
    } else if (target === "use:" + bed.id) {
      if (Math.hypot(lead.x - x, lead.z - z) < 0.1) break;
      if (!frame.path?.length) command = { go: true, x, z };
    } else throw Error("Unexpected story action " + target);
    await wait(140);
    frame = await step(command);
  }
  assert.equal(frame.story.action, "use:" + bed.id);
  assert(Math.hypot(frame.party[0].x - x, frame.party[0].z - z) < 0.1);
  if (native) {
    const app = spawn(
      "godot",
      [
        "--path",
        join(build, "game"),
        "--resolution",
        viewport.width + "x" + viewport.height,
        "--rendering-method",
        "forward_plus",
        "--max-fps",
        "60",
        "--script",
        join(root, "scripts/field_work_camera.gd"),
      ],
      {
        env: {
          ...process.env,
          FIELD_PORT: bound,
          PROFILE_OUT: join(dir, "native"),
        },
        stdio: "inherit",
      },
    );
    const [status] = await once(app, "exit");
    assert.equal(status, 0);
  } else {
    context = await chromium.launchPersistentContext(join(dir, "profile"), {
      headless: true,
      viewport,
      ...(process.platform === "darwin"
        ? { channel: "chrome", args: ["--use-angle=metal"] }
        : {}),
    });
    const page = context.pages()[0],
      errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (m) => {
      if (m.text().includes("SCRIPT ERROR")) errors.push(m.text());
    });
    await page.goto(base, { waitUntil: "commit" });
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    const shot = async (name, ms = 1550) => {
      await page.waitForTimeout(ms);
      await page.screenshot({ path: join(dir, name + ".png") });
    };
    await page.waitForTimeout(1000);
    if (process.argv.includes("--controls")) {
      const point = await step();
      await page.evaluate(() => {
        document.addEventListener("pointerdown", (event) => {
          window.testPointer = event.pointerId;
        });
      });
      const captured = (expected) =>
        page.waitForFunction(
          (active) => {
            const canvas = document.querySelector("canvas");
            return (
              (document.pointerLockElement === canvas ||
                canvas.hasPointerCapture(window.testPointer)) === active
            );
          },
          expected,
          { timeout: 3500 },
        );
      await page.mouse.move(610, 330);
      await page.mouse.down({ button: "left" });
      await page.mouse.move(802, 370, { steps: 12 });
      await captured(true);
      await page.mouse.up({ button: "left" });
      await captured(false);
      for (let i = 0; i < 3; i++) await page.mouse.wheel(0, -160);
      await shot("farther", 550);
      for (let i = 0; i < 6; i++) await page.mouse.wheel(0, 160);
      await shot("around", 550);
      await page.keyboard.press("Home");
      await shot("home", 550);
      await page.mouse.move(500, 325);
      await page.mouse.down({ button: "right" });
      await page.mouse.move(655, 329, { steps: 5 });
      await captured(true);
      await page.mouse.move(viewport.width + 100, 329, { steps: 14 });
      await shot("edge", 240);
      await captured(true);
      await page.keyboard.press("b");
      await captured(false);
      await page.mouse.up({ button: "right" });
      await page.mouse.move(510, 325);
      await shot("interrupted", 350);
      await page.keyboard.press("Escape");
      await page.keyboard.press("Home");
      await page.waitForTimeout(350);
      for (const [key, name] of [
        ["b", "bags"],
        ["k", "craft"],
        ["i", "equipment"],
        ["j", "quests"],
        ["c", "party"],
        ["r", "roster"],
        ["m", "atlas"],
      ]) {
        await page.keyboard.press(key);
        await shot(name, 420);
        await page.keyboard.press("Escape");
        await page.waitForTimeout(220);
      }
      const still = await step();
      assert.equal(still.party[0].x, point.party[0].x);
      assert.equal(still.party[0].z, point.party[0].z);
      assert(!still.path?.length);
      const requests = [];
      page.on("request", (request) => {
        if (request.url().includes("/step?") && request.method() === "POST") {
          const { dx, dz } = request.postDataJSON();
          const sample = [dx, dz].map((v) => v.toFixed(3)).join(",");
          if (sample !== requests.at(-1)) requests.push(sample);
        }
      });
      const motion = async (match) => {
        const event = await page
          .waitForRequest(
            (r) =>
              r.url().includes("/step?") &&
              r.method() === "POST" &&
              match(r.postDataJSON()),
            { timeout: 4000 },
          )
          .catch(async (error) => {
            console.log("Movement requests", requests);
            await shot("movement-failure", 100);
            throw error;
          });
        return event.postDataJSON();
      };
      const moving = ({ dx, dz }) => Math.hypot(dx, dz) > 0.9;
      const stopped = ({ dx, dz }) => dx === 0 && dz === 0;
      await page.mouse.move(502, 336);
      await page.keyboard.press("h");
      await shot("hidden-field", 450);
      await page.keyboard.press("m");
      await shot("hidden-map", 650);
      await page.keyboard.press("Escape");
      await shot("hidden-return", 450);
      await page.keyboard.down("w");
      const axis = await motion(moving);
      await page.keyboard.press("h");
      const dot = ({ dx, dz }) => axis.dx * dx + axis.dz * dz;
      await page.mouse.down({ button: "left" });
      await page.mouse.move(683, 351, { steps: 5 });
      assert(dot(await motion(moving)) > 0.99);
      await page.mouse.up({ button: "left" });
      await page.keyboard.up("w");
      await motion(stopped);
      await page.keyboard.press("Home");
      await page.mouse.down({ button: "right" });
      await page.keyboard.down("w");
      await motion(moving);
      await page.mouse.move(488, 342, { steps: 5 });
      await captured(true);
      await motion((v) => moving(v) && dot(v) < 0.65);
      await page.keyboard.up("w");
      await page.mouse.up({ button: "right" });
      await captured(false);
      await motion(stopped);
      await page.keyboard.press("Home");
      await page.keyboard.down("q");
      const left = await motion(moving);
      await page.keyboard.up("q");
      await page.keyboard.down("e");
      await motion(({ dx, dz }) => dx * left.dx + dz * left.dz < -0.99);
      await page.keyboard.up("e");
      await motion(stopped);
      await page.mouse.click(515, 335, { button: "middle" });
      await motion(moving);
      await page.keyboard.press("Escape");
      await motion(stopped);
      await shot("steered", 350);
    }
    await page.keyboard.press("z");
    await shot("approach");
    await page.keyboard.press("h");
    await shot("clean");
    await page.keyboard.press("h");
    await step({ go: true, x: bed.x, z: bed.z });
    await shot("arrival", 2700);
    await page.keyboard.press("f");
    await shot("trial", 550);
    assert((await step()).trial);
    for (let i = 0; i < 12 && (await step()).trial; i++) {
      await page.keyboard.press("g");
      await page.waitForTimeout(220);
    }
    await shot("study", 380);
    await shot("release", 2050);
    assert.deepEqual(errors, []);
  }
  assert.equal((await step()).story.action, "use:" + site(3).id);
  console.log("PASS · Rook crossed the orchard and solved Coals in the Bloom");
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

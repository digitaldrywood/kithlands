// Takes a build-only export and a TestPartyFixture save. Never use a live server.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import { chromium } from "@playwright/test";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(
  Number.isInteger(port) && port >= 1024 && port <= 65535,
  "Provide the build FIELD_PORT",
);
const build = join(root, "client/tmp", "expedition-" + port);
const read = (path) => JSON.parse(readFileSync(path, "utf8"));
const fixture = read(process.argv[3]);
assert.deepEqual(fixture.Lineup, ["alden", "rook", "mira"]);
assert(fixture.Masteries.alden.Builds.every((mask) => !mask));
const rules = read(join(root, "shared/field_talents.json"));
const threshold = rules.techniques.steps[0];
fixture.Masteries.alden.Training = threshold;
fixture.Progress.XP = Math.max(fixture.Progress.XP, threshold);
const dir = mkdtempSync(join(root, "client/tmp/talent-orders-"));
console.log(dir);
const save = join(dir, "test.json");
writeFileSync(save, JSON.stringify(fixture), { flag: "wx" });
const server = spawn(
  join(build, "field"),
  [
    "-field",
    "-shared",
    join(root, "shared"),
    "-save",
    save,
    "-web",
    join(build, "web"),
    "-port",
    "0",
    "-report-port",
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let context, page;
try {
  const lines = createInterface({ input: server.stdout });
  const [bound] = await Promise.race([
    once(lines, "line"),
    once(server, "exit").then(() => {
      throw Error("Test server did not start");
    }),
  ]);
  assert(Number(bound) > 0);
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: { width: 1280, height: 720 },
    headless: !process.argv.includes("--headed"),
    hasTouch: true,
    ...(process.platform === "darwin"
      ? {
          channel: "chrome",
          args: ["--use-angle=metal", "--window-position=10000,10000"],
        }
      : {}),
  });
  page = await context.newPage();
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  page.on("console", (msg) => {
    if (msg.type() === "error" || msg.text().includes("SCRIPT ERROR"))
      errors.push(msg.text().slice(0, 240));
  });
  // Unchanged roster sections are omitted, including between a click and
  // its next poll. Retain responses by tag so a stale frame cannot pass.
  const rosters = new Map();
  const isStep = (response) =>
    response.ok() && response.url().includes("/step?");
  page.on("response", async (response) => {
    if (!isStep(response)) return;
    const frame = await response.json().catch(() => null);
    if (frame?.roster)
      rosters.set(
        frame.section_tags[2],
        frame.roster.find((h) => h.id === "alden").talents,
      );
  });
  async function talents(test = () => true) {
    const result = await page.waitForResponse(
      async (response) => {
        if (!isStep(response)) return false;
        const frame = await response.json();
        const current = rosters.get(frame.section_tags[2]);
        return current && test(current);
      },
      { timeout: 20000 },
    );
    return rosters.get((await result.json()).section_tags[2]);
  }
  async function shot(name) {
    await talents();
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  }
  async function choose(x, y, touch = false) {
    if (touch) await page.touchscreen.tap(x, y);
    else await page.mouse.click(x, y);
    await talents();
  }
  async function enter() {
    rosters.clear();
    await page.goto("http://127.0.0.1:" + bound + "/");
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    return talents();
  }
  const start = await enter();
  assert.equal(start.available, 4);
  await page.keyboard.press("c");
  await talents();
  await choose(384, 183);
  await shot("open");
  await choose(990, 440);
  await shot("requires");
  for (const [i, [x, y]] of [
    [749, 336],
    [990, 336],
    [749, 389],
    [990, 389],
  ].entries()) {
    await choose(x, y);
    await choose(754, 568);
    const updated = await talents((t) => t.choices[i].learned);
    assert.equal(updated.available, 3 - i);
    console.log(updated.choices[i].name, updated.spent);
  }
  await choose(1023, 290);
  await shot("compare");
  await choose(869, 466);
  await choose(754, 562);
  const picked = await talents((t) => t.techniques[1].learned);
  assert(!picked.techniques[0].learned);
  await shot("chosen");
  await page.setViewportSize({ width: 840, height: 1020 });
  await shot("portrait");
  await choose(604, 859, true);
  await shot("confirm");
  await choose(236, 859, true);
  assert((await talents()).techniques[1].learned);
  await shot("cancel");
  await choose(604, 859, true);
  await choose(604, 859, true);
  const cleared = await talents((t) => t.available === 4);
  assert(!cleared.techniques.some((t) => t.learned));
  await shot("reset");
  await choose(708, 577, true);
  await choose(231, 733, true);
  await choose(236, 864, true);
  await talents((t) => t.choices[4].learned);
  await shot("changed");
  const saved = await enter();
  assert(
    saved.choices[4].learned &&
      saved.available === 3 &&
      !saved.techniques.some((t) => t.learned),
  );
  assert.deepEqual(errors, []);
  console.log("Talent order checks passed");
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

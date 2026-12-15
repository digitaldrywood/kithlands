import assert from "node:assert/strict";
import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { copyFileSync, mkdtempSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port > 1023 && port < 65536);
const viewport = { width: 1280, height: 720 };
const dir = mkdtempSync(join(root, "client/tmp/first-harvest-"));
console.log(dir);
const build = join(root, "client/tmp/expedition-" + port);
const fallen = process.env.KITHLANDS_FALLEN_SAVE;
if (fallen) copyFileSync(fallen, join(dir, "company.json"));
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
let context, page;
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
  if (!fallen) {
    const first = await step({ action: "create:alden:cleave" });
    assert.equal(first.story.id, "alden");
    await step({ action: "guide:seen" });
    const camp = await step({ action: "story:leave" });
    assert(!camp.story?.id);
  }
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    headless: true,
    viewport,
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = context.pages()[0];
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      errors.push(m.text().slice(0, 240));
  });
  const frame = async (predicate, timeout = 8000) => {
    const response = await page.waitForResponse(
      async (r) =>
        r.ok() && r.url().includes("/step?") && predicate(await r.json()),
      { timeout },
    );
    return response.json();
  };
  const shot = async (name) => {
    await page.waitForTimeout(450);
    await page.screenshot({ path: join(dir, name + ".png") });
  };
  await page.goto(base, { waitUntil: "commit" });
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  const start = await frame((f) => f.party?.length === 1, 45000);
  if (fallen) {
    assert.equal(start.recovery.stage, "fallen");
    await shot("fallen");
    await page.mouse.click(516, 401);
    await frame((f) => f.recovery?.stage === "spirit");
    await shot("spirit");
    await page.mouse.click(516, 133);
    await frame((f) => f.recovery?.can_reclaim, 30000);
    await shot("reclaim");
    await page.mouse.click(516, 133);
    await frame((f) => !f.recovery && f.party[0].hp > 0);
    await shot("returned");
    assert.deepEqual(errors, []);
    console.log("PASS · release, spirit walk and reclaim");
  } else {
    assert(start.sky.gather);
    const mint = (f) => f.nearby.find((o) => o.id === "mint");
    assert.equal(mint(start)?.missing_trade, "Herbalism");
    const clickMint = () => page.mouse.click(814, 428);
    await page.waitForTimeout(1250);
    await shot("camp");
    await page.mouse.click(212, 540);
    await shot("talk");
    await page.mouse.click(444, 501);
    await frame((f) => f.sky.mementos?.[start.sky.place] === 1);
    await page.keyboard.press("Escape");
    await shot("field");
    await clickMint();
    await shot("trade");
    await page.mouse.click(861, 582);
    const learned = await frame((f) =>
      f.party[0].primaries.includes("Herbalism"),
    );
    assert(mint(learned) && !mint(learned).missing_trade);
    await page.keyboard.press("Escape");
    await shot("learned");
    await clickMint();
    const harvest = await frame((f) => !f.available.includes("mint"));
    assert(!harvest.nearby.some((o) => o.id === "mint"));
    await shot("done");
    const saved = await step({ init: true });
    assert.equal(saved.inventory.find((i) => i.id === "mint")?.quantity, 1);
    assert.deepEqual(errors, []);
    console.log(
      "PASS · conversation by body click, trade review, training and first harvest",
    );
  }
} catch (error) {
  if (page) await page.screenshot({ path: join(dir, "failed.png") });
  throw error;
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

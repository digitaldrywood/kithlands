// Use the real founder menu against an isolated, empty Go save.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const root = fileURLToPath(new URL("../../", import.meta.url));
const slot = Number(process.argv[2]);
assert(Number.isInteger(slot) && slot > 1023 && slot < 65536);
const build = join(root, "client/tmp/expedition-" + slot);
const dir = mkdtempSync(join(root, "client/tmp/regalia-"));
console.log(dir);
const styles = JSON.parse(
  readFileSync(join(root, "shared/field_headwear.json"), "utf8"),
);
const server = spawn(
  join(build, "field"),
  [
    "-field",
    "-create",
    "-shared",
    join(root, "shared"),
    "-save",
    join(dir, "new.json"),
    "-web",
    join(build, "web"),
    "-port",
    "0",
    "-report-port",
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let ctx;
try {
  const [port] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Preview failed to start");
    }),
  ]);
  assert(Number(port) > 0);
  const touch = process.argv.includes("--touch");
  ctx = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: touch
      ? { width: 840, height: 1020 }
      : { width: 1280, height: 720 },
    hasTouch: touch,
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = await ctx.newPage();
  const issues = [];
  page.on("pageerror", (e) => issues.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      issues.push(m.text());
  });
  async function shot(name) {
    await page.waitForTimeout(650);
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  }
  const press = (x, y) =>
    touch ? page.touchscreen.tap(x, y) : page.mouse.click(x, y);
  const arrival = () =>
    page.locator("#arrival").waitFor({ state: "detached", timeout: 120000 });
  const hero = async () => {
    const reply = await page.waitForResponse(
      async (r) =>
        r.ok() &&
        r.url().includes("/step?") &&
        (await r.json()).party?.[0]?.hero_id === "alden",
      { timeout: 60000 },
    );
    const member = (await reply.json()).party[0];
    assert.equal(member.level, 1);
    assert.equal(member.headwear, styles.at(-1).id);
  };
  await page.goto("http://127.0.0.1:" + port + "/");
  await arrival();
  await shot("ready");
  await press(160, 110);
  await shot("close");
  for (const style of styles) {
    await press(touch ? 736 : 782, 656);
    await shot(style.id);
  }
  await press(touch ? 782 : 831, 408);
  await shot("side");
  await Promise.all([hero(), press(touch ? 620 : 1040, touch ? 903 : 613)]);
  await shot("started");
  // A final frame from the old document loses its body on navigation.
  await page.reload();
  await hero();
  await arrival();
  await shot("restored");
  assert.deepEqual(issues, []);
} finally {
  server.kill();
  await closeProofBrowser(ctx, dir);
}

import { chromium } from "@playwright/test";
import { execFileSync, spawn } from "node:child_process";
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
const dir = mkdtempSync(join(root, "client/tmp", "relay-"));
console.log(dir);
execFileSync(
  "go",
  ["test", "./cmd/mill_preview", "-run", "^TestCrossingFixtures$", "-count=1"],
  {
    cwd: join(root, "server"),
    env: { ...process.env, KITHLANDS_RELAY_SAVES: dir },
    stdio: "inherit",
  },
);
const sites = [
  "relay_tide",
  "relay_grove",
  "relay_coal",
  "relay_coal_note",
  "relay_tide_note",
  "relay_grove_note",
];
const context = await chromium.launchPersistentContext(join(dir, "profile"), {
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
const frame = async (predicate) => {
  const response = await page.waitForResponse(
    async (r) =>
      r.ok() && r.url().includes("/step?") && predicate(await r.json()),
    { timeout: 65000 },
  );
  return response.json();
};
const shot = async (name) => {
  await page.waitForTimeout(440);
  await page.screenshot({ path: join(dir, name + ".png") });
};
try {
  for (const [index, id] of sites.entries()) {
    const server = spawn(
      join(build, "field"),
      [
        "-port",
        "0",
        "-report-port",
        "-field",
        "-create",
        "-save",
        join(dir, id + ".json"),
        "-shared",
        join(root, "shared"),
        "-web",
        join(build, "web"),
      ],
      { stdio: ["ignore", "pipe", "inherit"] },
    );
    try {
      const lines = createInterface({ input: server.stdout });
      const bound = Number((await lines[Symbol.asyncIterator]().next()).value);
      assert(bound > 0);
      await page.goto("http://127.0.0.1:" + bound + "/");
      await page
        .locator("#arrival")
        .waitFor({ state: "detached", timeout: 90000 });
      const before = await frame((f) => f.nearby?.[0]?.id === id);
      assert.deepEqual(before.crossing_lit ?? [], sites.slice(0, index));
      await page.keyboard.press("h");
      await shot(id + "-before");
      const lit = frame((f) => f.crossing_lit?.includes(id));
      await page.keyboard.press("f");
      const after = await lit;
      assert.deepEqual(after.crossing_lit, sites.slice(0, index + 1));
      await shot(id + "-after");
      assert.deepEqual(errors, []);
      console.log("PASS", id, after.crossing_lit);
    } catch (error) {
      await shot(id + "-failure").catch(() => {});
      throw error;
    } finally {
      await page.goto("about:blank").catch(() => {});
      server.kill();
    }
  }
} finally {
  await closeProofBrowser(context, dir);
}

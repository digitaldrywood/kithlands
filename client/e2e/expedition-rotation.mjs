// Run against a local Expedition export. No hero selections or save mutations.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import { chromium } from "@playwright/test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { fileURLToPath } from "node:url";

const port = Number(process.env.FIELD_PORT);
assert(
  Number.isInteger(port) && port > 0 && port <= 65535,
  "Set FIELD_PORT to the local expedition server port",
);
const proof = mkdtempSync(
  fileURLToPath(new URL("../tmp/rotation-", import.meta.url)),
);
console.log(proof);
const portrait = { width: 820, height: 1180 };
const browser = await chromium.launchPersistentContext(proof + "/profile", {
  viewport: portrait,
  hasTouch: true,
  isMobile: true,
  headless: !process.argv.includes("--headed"),
  channel: "chrome",
});
try {
  const page = await browser.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (msg) => {
    if (msg.text().includes("SCRIPT ERROR")) errors.push(msg.text());
  });
  await page.goto(`http://127.0.0.1:${port}/`);
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  for (const [label, size] of Object.entries({
    start: portrait,
    landscape: { width: 1024, height: 768 },
    returned: portrait,
    compact: { width: 768, height: 1024 },
  })) {
    await page.setViewportSize(size);
    // Wait until the engine has updated the backing buffer, not just the CSS.
    await page.waitForFunction(
      ({ width, height }) => {
        const c = document.querySelector("canvas");
        return Math.abs(c.width / c.height - width / height) < 0.003;
      },
      size,
      { timeout: 15000 },
    );
    const metrics = await page.evaluate(() => {
      const { width, height } = document
        .querySelector("canvas")
        .getBoundingClientRect();
      return [width, height, innerWidth, innerHeight, visualViewport.scale];
    });
    console.log(label, metrics);
    await page.screenshot({ path: proof + "/" + label + ".png" });
    assert.deepEqual(metrics, [
      size.width,
      size.height,
      size.width,
      size.height,
      1,
    ]);
  }
  assert.deepEqual(errors, []);
} finally {
  await closeProofBrowser(browser, proof);
}

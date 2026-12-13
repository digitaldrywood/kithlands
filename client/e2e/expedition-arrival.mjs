// Exercise the exported shell independently of WebGL and network speed.
// Actual engine startup and handoff are covered by expedition-party.mjs.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import assert from "node:assert/strict";
import { chromium } from "@playwright/test";
import { mkdtempSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port > 1023 && port <= 65535);
const tmp = fileURLToPath(new URL("../tmp/", import.meta.url));
const root = join(tmp, "expedition-" + port, "web");
const dir = mkdtempSync(join(tmp, "arrival-"));
console.log(dir);
const html = readFileSync(join(root, "index.html"), "utf8");
const context = await chromium.launchPersistentContext(join(dir, "profile"), {
  reducedMotion: "reduce",
  ...(process.platform === "darwin" ? { channel: "chrome" } : {}),
});
try {
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.route("**/*", (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/")
      return route.fulfill({ body: html, contentType: "text/html" });
    if (path === "/index.js")
      return route.fulfill({
        contentType: "text/javascript",
        body: `
class Engine {
 static getMissingFeatures(){return [];}
 startGame({onProgress}) {
   window.stage=onProgress;
   onProgress(42,100);
   return new Promise((resolve,reject)=>{window.loaded=resolve;window.fail=reject;});
 }
}`,
      });
    if (path === "/kingfisher.webp")
      errors.push("Unexpected Kingfisher artwork");
    if (path === "/compass.svg")
      return route.fulfill({ path: join(root, path) });
    return route.abort();
  });
  await page.goto("http://localhost:" + port + "/");
  await page.waitForFunction(() => window.stage);
  const check = async (label) => {
    await page.evaluate(
      () =>
        new Promise((resolve) =>
          requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
        ),
    );
    assert.equal(await page.locator("header").count(), 1);
    assert(
      await page.evaluate(() =>
        [
          ...document.querySelectorAll("header,footer,p,h1,button,progress"),
        ].every((el) => {
          const r = el.getBoundingClientRect();
          return (
            !r.height ||
            (r.left >= 0 &&
              r.top >= 0 &&
              r.right <= innerWidth + 1 &&
              r.bottom <= innerHeight + 1 &&
              el.scrollWidth <= el.clientWidth + 1)
          );
        }),
      ),
      label,
    );
    await page.screenshot({ path: join(dir, label + ".jpg"), quality: 90 });
  };
  for (const [width, height] of [
    [1280, 720],
    [840, 1020],
    [390, 844],
    [844, 390],
    [320, 568],
    [1024, 768],
  ]) {
    await page.setViewportSize({ width, height });
    await check("load-" + width);
  }
  assert.equal(await page.locator("#amount").textContent(), "42%");
  await page.evaluate(() => window.stage(100, 100));
  assert.equal(await page.locator("#download").getAttribute("value"), null);
  await page.evaluate(() => window.loaded());
  await page.getByText("Opening your adventures…").waitFor();
  await check("preparing");
  await page.evaluate(() => window.kithlandsReady());
  await page.locator("#arrival").waitFor({ state: "detached" });
  assert(
    await page
      .locator("canvas")
      .evaluate((el) => el === document.activeElement),
  );
  await page.reload();
  await page.setViewportSize({ width: 320, height: 568 });
  await page.evaluate(() => window.fail("test"));
  await page.getByRole("button", { name: "Try again" }).waitFor();
  await check("recover");
  assert.deepEqual(errors, []);
  console.log(
    "PASS · six viewports, download, preparation, canvas focus and retry",
  );
} finally {
  await closeProofBrowser(context, dir);
}

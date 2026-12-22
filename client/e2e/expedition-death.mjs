import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const slot = Number(process.argv[2]);
assert(Number.isInteger(slot) && slot > 1023 && slot < 65536);
const build = join(root, "client/tmp/expedition-" + slot);
const web = join(build, "web");
assert.match(
  readFileSync(join(web, "index.html"), "utf8"),
  /name="kithlands-run" content="death_study"/,
  "Build with FIELD_DEATH=1",
);
const dir = mkdtempSync(join(root, "client/tmp/flame-fall-"));
console.log(dir);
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
    web,
    "-port",
    "0",
    "-report-port",
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let context;
try {
  const [port] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Preview failed to start");
    }),
  ]);
  assert(Number(port) > 0);
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: { width: 992, height: 800 },
    headless: true,
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (
      m.type() === "error" ||
      /SCRIPT ERROR|PROFILE incomplete/.test(m.text())
    )
      errors.push(m.text());
  });
  await page.addInitScript(() => {
    window.fallCaptured = "";
    window.fallReplay = "";
  });
  await page.goto("http://127.0.0.1:" + port + "/?flame_fall=1");
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  const frames = [
    29, 37, 40, 46, 51, 56, 60, 65, 84, 99, 106, 117, 120, 124, 138,
  ];
  const samples = [];
  for (const id of ["brin", "rook"]) {
    let previous;
    for (const frame of frames) {
      const label = id + "-flame-" + String(frame).padStart(3, "0");
      const handle = await page.waitForFunction(
        () => {
          const value = window.fallReplay && JSON.parse(window.fallReplay);
          return value && value.label !== window.fallCaptured && value;
        },
        null,
        { timeout: previous ? 20000 : 90000 },
      );
      const sample = await handle.jsonValue();
      await handle.dispose();
      assert.deepEqual(errors, []);
      assert.equal(sample.label, label);
      assert.equal(sample.career, "Ember Mage");
      assert(sample.fall >= 0 && sample.fall <= 1);
      if (previous)
        assert(
          frame <= 84
            ? sample.fall >= previous.fall
            : sample.fall <= previous.fall,
        );
      if ([29, 84, 138].includes(frame)) {
        assert.equal(sample.fall, frame === 84 ? 1 : 0);
        assert.equal(sample.armed, frame !== 84);
        if (frame === 84) assert.equal(sample.settled, 1);
      }
      const path = join(dir, label + ".png");
      const shot = await page.screenshot({ path, timeout: 10000 });
      if (previous && previous.fall !== sample.fall)
        assert(!shot.equals(previous.shot), "Frozen replay at " + label);
      samples.push(sample);
      previous = { ...sample, shot };
      await page.evaluate((key) => (window.fallCaptured = key), label);
      console.log(label, sample.fall);
    }
  }
  writeFileSync(join(dir, "poses.json"), JSON.stringify(samples, null, 2));
  assert.deepEqual(errors, []);
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

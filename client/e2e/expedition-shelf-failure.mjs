// Run on a build-only export or a standalone Kithlands-Browser package.
// The server has an ephemeral port, a fresh party and no access to a player save.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const target = process.argv[2] ?? "";
const packaged = /^Kithlands-Browser-[a-zA-Z0-9]+$/.test(target);
const port = Number(target);
assert(
  packaged || (Number.isInteger(port) && port >= 1024 && port <= 65535),
  "Supply FIELD_PORT or the browser package directory name",
);
const build = join(
  root,
  "client/tmp",
  packaged ? target : "expedition-" + port,
);
const dir = mkdtempSync(join(root, "client/tmp/shelf-failure-"));
console.log(dir);
const save = join(dir, "fixture.json");
execFileSync("go", ["test", ".", "-run", "^TestPartyFixture$", "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    KITHLANDS_PARTY_FIXTURE: save,
    KITHLANDS_PACK_FIXTURE: "0",
  },
  stdio: "inherit",
});
const server = spawn(
  join(build, "field"),
  [
    "-field",
    "-create",
    "-shared",
    join(packaged ? build : root, "shared"),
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
let context;
try {
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Server exited during startup");
    }),
  ]);
  assert(Number(bound) > 0);
  const base = "http://127.0.0.1:" + bound;
  const landscape = { width: 1280, height: 720 },
    portrait = { width: 840, height: 1020 };
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: landscape,
    hasTouch: true,
    headless: true,
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = context.pages()[0];
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.text().includes("SCRIPT ERROR")) errors.push(m.text().slice(0, 240));
  });
  const params = (r) => new URL(r.url()).searchParams;
  const step = (r) => r.url().startsWith(base + "/step?");
  const listing = (r) => step(r) && params(r).get("list") === "1";
  const moving = (r) => step(r) && !listing(r);
  const requests = [];
  page.on("request", (r) => {
    if (step(r)) requests.push(new URL(r.url()).search);
  });
  const shot = async (name) => {
    await page.waitForTimeout(550);
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  };
  const active = () =>
    page.waitForResponse(
      async (r) =>
        moving(r) &&
        params(r).get("slot") === "1" &&
        r.ok() &&
        (await r.json()).party?.length === 3,
      { timeout: 60000 },
    );
  const open = async () => {
    const listed = page.waitForResponse(listing);
    await page.keyboard.press("F8");
    const result = await listed;
    assert(result.ok());
    const cards = await result.json();
    assert.equal(cards.length, 9);
    assert.equal(cards[0].party, 3);
    assert(!cards[1].hero && !cards[1].unavailable);
    await page.waitForTimeout(450);
  };
  const resume = async () => {
    const response = active();
    await page.keyboard.press("F8");
    await response;
  };
  const attempt = async (copy, lostReply = false) => {
    const label = lostReply ? "lost" : copy ? "copy" : "save";
    if (copy) {
      await open();
      await page.mouse.click(750, 664);
      await shot("choose-copy");
    }
    const failed = page.waitForResponse(listing);
    await page.route(
      base + "/step?*list=1*",
      async (route) => {
        if (lostReply) {
          // The server commits to slot three but the client loses the reply.
          const committed = await route.fetch();
          assert(committed.ok());
          assert.equal((await committed.json())[2].party, 3);
        }
        await route.fulfill({
          status: 500,
          contentType: "text/plain",
          body: "Simulated " + label + " failure",
        });
      },
      { times: 1 },
    );
    if (copy) await page.mouse.click(lostReply ? 980 : 640, 204);
    else await page.keyboard.press("F8");
    const reply = await failed;
    assert.equal(reply.status(), 500);
    assert.equal(
      params(reply).get("copy"),
      lostReply ? "3" : copy ? "2" : null,
    );
    const checkpoint = requests.length;
    await shot(label + "-failed");
    await page.setViewportSize(portrait);
    await page.waitForTimeout(450);
    await page.mouse.move(420, 145);
    await page.mouse.move(420, 224);
    await shot(label + "-resized");
    await page.touchscreen.tap(420, 224);
    await page.waitForTimeout(1200);
    await shot(label + "-after-tap");
    assert.deepEqual(
      requests.slice(checkpoint),
      [],
      label + " error allowed a stale switch or unpaused the game",
    );
    // Checking a failed copy must never repeat it. Only reload the list.
    const checked = page.waitForResponse(listing);
    await page.touchscreen.tap(420, 546);
    const retry = await checked;
    assert(retry.ok());
    assert(!params(retry).has("copy"));
    const slots = await retry.json();
    assert(!slots[1].hero && !slots[1].unavailable);
    if (lostReply) assert.equal(slots[2].party, 3);
    await shot(label + "-recovered");
    assert.equal(requests.length, checkpoint + 1);
    await resume();
    await page.setViewportSize(landscape);
    await active();
  };
  await page.goto(base + "/", { waitUntil: "commit" });
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  await active();
  await open();
  await shot("warm");
  await resume();
  await attempt(false);
  await attempt(true);
  await attempt(true, true);
  await open();
  await page.setViewportSize(portrait);
  await shot("retry");
  const switched = page.waitForResponse(
    async (r) =>
      moving(r) &&
      params(r).get("slot") === "2" &&
      r.ok() &&
      (await r.json()).creating === true,
    { timeout: 60000 },
  );
  await page.touchscreen.tap(420, 224);
  await switched;
  await shot("slot-two");
  assert.deepEqual(errors, []);
  console.log(
    "PASS · Save and copy failures blocked stale slot changes. Retry created slot 02.",
  );
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

// Run on a build-only export or a standalone Kithlands-Browser package.
// The server has an ephemeral port, a fresh party and no access to a player save.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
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
const dir = mkdtempSync(join(root, "client/tmp/quick-save-"));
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
let context, page;
const requests = [];
try {
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Server exited during startup");
    }),
  ]);
  assert(Number(bound) > 0);
  const base = "http://127.0.0.1:" + bound;
  const landscape = { width: 1280, height: 720 };
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: landscape,
    hasTouch: true,
    headless: true,
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = context.pages()[0];
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.text().includes("SCRIPT ERROR")) errors.push(m.text().slice(0, 240));
  });
  const params = (r) => new URL(r.url()).searchParams;
  const step = (r) => r.url().startsWith(base + "/step?");
  const listing = (r) => step(r) && params(r).get("list") === "1";
  const moving = (r) => step(r) && !listing(r);
  const shot = async (name) => {
    await page.waitForTimeout(450);
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  };
  const active = async (slot, leader) => {
    const response = await page.waitForResponse(
      async (r) => {
        if (!moving(r) || params(r).get("slot") !== slot || !r.ok())
          return false;
        const frame = await r.json();
        return (
          frame.party?.length === 3 &&
          (leader === undefined || frame.leader === leader)
        );
      },
      { timeout: 60000 },
    );
    return response.json();
  };
  await page.goto(base + "/", { waitUntil: "commit" });
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  await active("1", 0);
  // Prove both keys work in the rendered, loaded scene before testing the race.
  for (const leader of [1, 0]) {
    const switched = active("1", leader);
    await page.keyboard.press(leader ? "F2" : "F1");
    await switched;
  }

  // Hold the next ordinary request until both key presses reach Godot.
  // This forces F2 into the unsent intent even on a very fast local server.
  const gate = Promise.withResolvers();
  const held = Promise.withResolvers();
  await page.route(
    (u) =>
      u.pathname === "/step" &&
      u.searchParams.get("slot") === "1" &&
      !u.searchParams.has("list"),
    async (route) => {
      held.resolve();
      await gate.promise;
      await route.continue();
    },
    { times: 1 },
  );
  // A request can begin before page.route() returns. Await the handler
  // itself rather than waiting for another request on a paused connection.
  const deadline = setTimeout(
    () => held.reject(new Error("No ordinary slot 1 step to hold")),
    15000,
  );
  try {
    await held.promise;
    page.on("request", (r) => {
      if (!step(r)) return;
      const p = params(r);
      requests.push({
        slot: p.get("slot"),
        kind: listing(r) ? "list" : "step",
        copy: p.get("copy"),
        leader: r.postDataJSON()?.leader,
      });
    });
    await page.keyboard.press("F2");
    await page.keyboard.press("F8");
    await shot("waiting");
    assert.equal(requests.length, 0, "The menu overtook an in-flight command");
    const listed = page.waitForResponse(listing);
    gate.resolve();
    const saved = await listed;
    assert(saved.ok());
    const cards = await saved.json();
    assert.equal(cards[0].party, 3);
    assert(!cards[1].hero && !cards[1].unavailable);
  } finally {
    clearTimeout(deadline);
    gate.resolve();
  }
  const original = JSON.parse(readFileSync(save, "utf8"));
  await shot("adventures");
  await page.mouse.click(750, 664);
  await shot("choose-copy");
  const copied = page.waitForResponse(
    (r) => listing(r) && params(r).get("copy") === "2",
  );
  await page.mouse.click(640, 204);
  const copyResponse = await copied;
  assert(copyResponse.ok());
  const [source, copy] = await copyResponse.json();
  assert.equal(copy.party, 3);
  assert(source.location);
  for (const key of ["location", "recap", "objective", "chapter"])
    assert.equal(copy[key], source[key]);
  const duplicate = JSON.parse(readFileSync(save + ".company-02.json", "utf8"));
  await shot("copied");
  // A number key previews the slot. Only Enter may load it.
  const beforeFocus = requests.length;
  await page.mouse.move(40, 600);
  await page.keyboard.press("2");
  await shot("slot-focus");
  assert.equal(requests.length, beforeFocus);
  const resumed = active("2");
  await page.keyboard.press("Enter");
  const frame = await resumed;
  await active("2");
  await shot("resumed");
  const firstList = requests.findIndex((r) => r.kind === "list");
  assert(firstList >= 0);
  const handoffs = requests
    .slice(0, firstList)
    .filter((r) => r.leader !== undefined);
  const result = {
    handoffs: handoffs.map((r) => [r.slot, r.leader]),
    saved: original.Leader,
    copied: duplicate.Leader,
    resumed: frame.leader,
    hero: frame.party[frame.leader].hero_id,
  };
  console.log(JSON.stringify(result));
  assert.deepEqual(
    result,
    { handoffs: [["1", 1]], saved: 1, copied: 1, resumed: 1, hero: "rook" },
    "F2 must reach Go once before F8 and survive copying to slot 02",
  );
  const reopened = page.waitForResponse(listing);
  await page.keyboard.press("F8");
  assert((await reopened).ok());
  await page.waitForTimeout(600);
  for (const slot of [6, 9]) {
    await page.mouse.click(750, 664);
    await page.waitForTimeout(360);
    const updated = page.waitForResponse(
      (r) => listing(r) && params(r).get("copy") === String(slot),
    );
    await page.keyboard.press(String(slot));
    await page.keyboard.press("Enter");
    const saved = await (await updated).json();
    assert.equal(saved[slot - 1].location, source.location);
    assert.equal(saved[slot - 1].hero, source.hero);
    await shot("copy-" + slot);
    await page.setViewportSize({ width: 840, height: 1020 });
    await shot("portrait-" + slot);
    await page.setViewportSize(landscape);
    await page.waitForTimeout(450);
  }
  if (process.argv.includes("--full")) {
    const openShelf = async () => {
      const result = page.waitForResponse(listing);
      await page.keyboard.press("F8");
      const reply = await result;
      assert(reply.ok());
      return reply.json();
    };
    await page.keyboard.press("Escape");
    await active("2");
    for (const slot of [3, 4, 5, 7, 8]) {
      const result = await context.request.post(
        base + "/step?slot=2&pages=1&list=1&copy=" + slot,
        { data: {} },
      );
      assert(result.ok(), "Copy failed for " + slot);
    }
    const menu = await openShelf();
    assert(menu.slice(0, 9).every((c) => c.party === 3));
    await shot("full");
    await page.setViewportSize({ width: 1440, height: 900 });
    await shot("full-desktop");
    await page.setViewportSize({ width: 390, height: 844 });
    await shot("full-phone");
    await page.setViewportSize(landscape);
    await page.waitForTimeout(400);
    assert.equal(menu.length, 18);
    const files = Array.from({ length: 9 }, (_, i) =>
      i ? save + ".company-" + String(i + 1).padStart(2, "0") + ".json" : save,
    );
    const before = files.map((file) => readFileSync(file));
    const tenth = save + ".company-10.json";
    await page.mouse.click(528, 664);
    await shot("confirm-new");
    await page.keyboard.press("Escape");
    await shot("cancelled");
    assert(!existsSync(tenth));
    await page.setViewportSize({ width: 390, height: 844 });
    await page.waitForTimeout(500);
    await page.touchscreen.tap(345, 40);
    await shot("second-phone");
    await page.touchscreen.tap(45, 40);
    await shot("first-phone");
    await page.setViewportSize(landscape);
    await page.waitForTimeout(450);
    await page.mouse.click(528, 664);
    await shot("confirm-again");
    const begun = page.waitForResponse(
      async (r) =>
        moving(r) &&
        params(r).get("slot") === "10" &&
        r.ok() &&
        (await r.json()).creating,
      { timeout: 30000 },
    );
    await page.mouse.click(528, 664);
    await begun;
    await page.waitForTimeout(1800);
    await shot("new-creator");
    assert(!existsSync(tenth));
    const freshCards = await openShelf();
    assert.equal(freshCards.length, 18);
    assert(!freshCards[9].hero);
    await shot("empty-tenth");
    await page.keyboard.press("Escape");
    await page.waitForTimeout(500);
    const firstStep = () =>
      page.waitForResponse(
        async (r) =>
          moving(r) &&
          params(r).get("slot") === "10" &&
          r.ok() &&
          (await r.json()).party?.[0]?.level === 1,
        { timeout: 60000 },
      );
    const created = firstStep();
    await page.mouse.click(1040, 641);
    await created;
    await firstStep();
    await shot("tenth-arrival");
    await page.keyboard.press("Enter");
    await firstStep();
    const populated = await openShelf();
    assert.equal(populated[9].level, 1);
    assert.equal(populated[9].party, 1);
    assert.equal(populated[1].party, 3);
    assert(existsSync(tenth));
    await shot("tenth-saved");
    await page.keyboard.press("PageUp");
    await shot("back-to-first");
    await page.keyboard.press("1");
    const resumedFirst = active("1");
    await page.keyboard.press("Enter");
    await resumedFirst;
    await active("1");
    await shot("first-resumed");
    for (const i of [2, 3, 4, 5, 6, 7, 8])
      assert.deepEqual(readFileSync(files[i]), before[i]);
    assert(existsSync(tenth));
    console.log(
      "PASS · Cancel, start a tenth adventure and return to the first company",
    );
  }
  assert.deepEqual(errors, []);
  console.log(
    "PASS · Fast handoff committed before save and resumed in the copied adventure",
  );
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  writeFileSync(join(dir, "requests.json"), JSON.stringify(requests, null, 2));
  server.kill();
  await closeProofBrowser(context, dir);
}

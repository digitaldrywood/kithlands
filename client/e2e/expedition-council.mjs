// Play both halves of a permanent choice with an isolated server and save.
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
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const build = join(root, "client/tmp", "expedition-" + port);
const hero = process.argv[3] ?? "rook";
const visit = process.argv.includes("--visit");
const keyboard = process.argv.includes("--keyboard");
const dir = mkdtempSync(join(root, "client/tmp/council-"));
console.log(dir);
const save = join(dir, "fixture.json");
execFileSync("go", ["test", ".", "-run", "^TestCouncilFixture$", "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    KITHLANDS_COUNCIL_FIXTURE: save,
    KITHLANDS_COUNCIL_HERO: hero,
    KITHLANDS_COUNCIL_VISIT: visit ? "1" : "0",
  },
  stdio: "inherit",
});
let context, page;
const server = spawn(
  join(build, "field"),
  [
    "-field",
    "-create",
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
try {
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Server exited during startup");
    }),
  ]);
  assert(Number(bound) > 0);
  const base = "http://127.0.0.1:" + bound;
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: { width: 1280, height: 720 },
    hasTouch: !keyboard,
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
  const frame = async (matches, timeout = 15000) => {
    const response = await page.waitForResponse(
      async (r) => {
        if (!r.url().startsWith(base + "/step?") || !r.ok()) return false;
        return matches(await r.json());
      },
      { timeout },
    );
    return response.json();
  };
  const shot = async (name) => {
    await page.waitForTimeout(450);
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  };
  const press = async (k) => {
    await page.keyboard.press(k);
    await page.waitForTimeout(240);
  };
  const open = async () => {
    const arrived = frame((f) => f.events?.some((e) => e.kind === "council"));
    await press("f");
    return (await arrived).council;
  };
  await page.goto(base + "/", { waitUntil: "commit" });
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  await frame((f) => f.party?.length, 60000);
  await press("Space");
  await shot("arrival");
  const card = await open();
  assert.equal(card.hero_id, hero);
  if (visit) assert.equal(card.reward, "");
  assert.equal(card.replies.length, 2);
  assert.equal(
    card.dismiss,
    (visit ? "resident:" : "pledge:") + hero + ":decline",
  );
  assert(
    card.replies.every((r) =>
      visit
        ? r.id.startsWith("lesson:")
        : r.preview && r.id.startsWith("pledge:"),
    ),
  );
  await shot("paths");
  await press("ArrowUp");
  await shot("review");
  const dismissed = page.waitForResponse(
    (r) =>
      r.ok() &&
      r.url().includes("/step?") &&
      r.request().postDataJSON()?.action === "reply:" + card.dismiss,
    { timeout: 5000 },
  );
  await press("Escape");
  const closed = await (await dismissed).json();
  assert(!closed.council && !closed.story.promise);
  const stale = await fetch(base + "/step?slot=1", {
    method: "POST",
    body: JSON.stringify({
      action: (visit ? "" : "reply:") + card.replies[1].id,
    }),
  });
  assert(stale.ok);
  const rejected = await stale.json();
  assert(!rejected.council && !rejected.story.promise);
  await shot("dismissed");
  const reopened = await open();
  assert.equal(reopened.solved, visit);
  if (visit) {
    assert.equal(reopened.response, card.response);
    const trained = frame((f) =>
      f.council?.response?.startsWith("Practising "),
    );
    await press("1");
    const lesson = (await trained).council.response;
    assert(
      lesson.startsWith(
        "Practising " + card.replies[0].label.split("   ·   ")[0],
      ),
    );
    await shot("trained");
    assert.deepEqual(errors, []);
    console.log("PASS", hero, lesson);
  } else {
    await press("Enter");
    assert.equal((await frame((f) => f.council)).council.solved, false);
    await page.setViewportSize({ width: 840, height: 1080 });
    await shot("portrait");
    if (keyboard) await press("1");
    else await page.touchscreen.tap(411, 712);
    await shot("selected");
    assert.equal((await frame((f) => f.council)).council.solved, false);
    const done = frame((f) => f.council?.solved);
    if (keyboard) await press("Enter");
    else await page.touchscreen.tap(411, 980);
    const { council: result, story } = await done;
    assert(card.replies[keyboard ? 0 : 1].preview.startsWith(story.promise));
    assert(story.path_reward && story.action);
    assert(card.replies[keyboard ? 0 : 1].label.endsWith(result.reward));
    await shot("answered");
    await press("Enter");
    await shot("returned");
    await page.setViewportSize({ width: 1280, height: 720 });
    await press("j");
    await shot("journal");
    assert.deepEqual(errors, []);
    console.log("PASS", hero, result.reward);
  }
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

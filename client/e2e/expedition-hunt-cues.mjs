import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync, readdirSync, rmSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { setTimeout as wait } from "node:timers/promises";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(
  Number.isInteger(port) && port >= 1024 && port <= 65535,
  "Provide the build’s FIELD_PORT",
);
const serverOnly = process.argv.includes("--server-only");
const build = join(root, "client/tmp", "expedition-" + port);
const data = JSON.parse(
  readFileSync(join(root, "shared/field_hunts.json"), "utf8"),
);
const dir = mkdtempSync(join(root, "client/tmp/hunt-cues-"));
const fixtures = mkdtempSync(join(dir, "saves-"));
console.log(dir);
let browser;
try {
  execFileSync(
    "go",
    ["test", ".", "-run", "^TestHuntCueFixtures$", "-count=1"],
    {
      cwd: join(root, "server/cmd/mill_preview"),
      env: { ...process.env, KITHLANDS_HUNT_CUES: fixtures },
      stdio: "inherit",
    },
  );
  const saves = readdirSync(fixtures).filter((s) => s.endsWith(".json"));
  assert.equal(saves.length, 8);
  if (!serverOnly)
    browser = await chromium.launchPersistentContext(join(dir, "profile"), {
      channel: "chrome",
      args: ["--use-angle=metal"],
      headless: true,
      viewport: { width: 1280, height: 720 },
    });
  const hunts = process.argv.slice(3).filter((arg) => arg !== "--server-only");
  const selected = saves.filter(
    (save) => !hunts.length || hunts.includes(save.split("-")[0]),
  );
  if (hunts.length) assert.equal(selected.length, 2 * hunts.length);
  for (const save of selected) await check(save);
} finally {
  rmSync(fixtures, { recursive: true, force: true });
  await closeProofBrowser(browser, dir);
  if (serverOnly) rmSync(dir, { recursive: true, force: true });
}

async function check(save) {
  const label = save.slice(0, -5);
  const [id, index] = label.split("-");
  const spec =
    data.targets.find((t) => t.id === id) ??
    data.homelands[id.replace(/^rare_/, "")];
  const phase = spec.phases[Number(index) - 1];
  const page = await browser?.newPage();
  const server = spawn(
    join(build, "field"),
    [
      "-field",
      "-create",
      "-shared",
      join(root, "shared"),
      "-save",
      join(fixtures, save),
      "-web",
      join(build, "web"),
      "-port",
      "0",
      "-report-port",
    ],
    { stdio: ["ignore", "pipe", "inherit"] },
  );
  const errors = [];
  const impacts = [];
  let mark, remaining;
  function record(frame) {
    const foe = frame.enemies?.find((e) => e.id === id);
    if (!foe) return;
    if (foe.cast === phase.name && foe.remaining > 0) {
      mark ??= foe;
      remaining = foe.remaining;
    }
    const events = (frame.events ?? []).filter((e) => e.actor === id);
    for (const e of events)
      if (e.kind === "rupture")
        impacts.push({
          event: e,
          hits: events.filter((h) => h.kind === "hit").length,
        });
  }
  try {
    const [bound] = await Promise.race([
      once(createInterface({ input: server.stdout }), "line"),
      once(server, "exit").then(() => {
        throw Error("Field server exited");
      }),
    ]);
    const base = "http://127.0.0.1:" + bound;
    if (page) {
      page.on("console", (m) => {
        if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
          errors.push(m.text().slice(0, 200));
      });
      page.on("pageerror", (e) => errors.push(e.message));
      page.on("response", async (r) => {
        if (!r.url().includes("/step?") || !r.ok()) return;
        const frame = await r.json().catch(() => null);
        if (frame) record(frame);
      });
      await page.goto(base + "/");
      await page
        .locator("#arrival")
        .waitFor({ state: "detached", timeout: 120000 });
    }
    const until = Date.now() + 8000;
    let init = true;
    async function advance(done) {
      while (!done() && Date.now() < until) {
        if (!page) {
          const response = await fetch(base + "/step?slot=1", {
            method: "POST",
            body: JSON.stringify(init ? { init: true } : {}),
          });
          assert(response.ok);
          record(await response.json());
          init = false;
        }
        await wait(page ? 12 : 45);
      }
      assert(done(), label + " timed out");
    }
    const shot = (stage) =>
      page?.screenshot({
        path: join(dir, label + "-" + stage + ".jpg"),
        quality: 88,
      });
    await advance(() => mark !== undefined);
    assert.equal(mark.phase, Number(index));
    assert.equal(mark.windup_cue, phase.release);
    await advance(() => remaining < 0.55 || impacts.length > 0);
    assert.equal(impacts.length, 0, label + " missed warning");
    await shot("warning");
    await advance(() => impacts.length > 0);
    await wait(135);
    await shot("impact");
    assert.equal(impacts.length, 1);
    const [{ event, hits }] = impacts;
    assert.deepEqual(
      [event.label, event.x, event.z, event.radius],
      [phase.release, mark.aoe_x, mark.aoe_z, mark.radius],
    );
    assert(hits > 0);
    assert.deepEqual(errors, []);
    console.log(label, phase.name, event.label, hits);
  } finally {
    await page?.close();
    if (server.pid && server.exitCode === null && server.signalCode === null) {
      const done = once(server, "exit");
      server.kill();
      await done;
    }
  }
}

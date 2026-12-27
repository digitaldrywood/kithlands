// Check HTTP cache recovery with an actual immutable 200. Playwright request
// routing disables Chromium's HTTP cache, so use a disposable copy of the web
// root. No route interception, cache disabling, or writes to the release.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import {
  constants,
  copyFileSync,
  cpSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const root = fileURLToPath(new URL("../../", import.meta.url));
const slot = Number(process.argv[2]);
assert(Number.isInteger(slot) && slot > 1023 && slot < 65536);
const build = join(root, "client/tmp/expedition-" + slot);
const enemy = process.argv.includes("--enemy");
const slots = process.argv.slice(3).filter((arg) => arg !== "--enemy");
assert(slots.length <= 1);
const nextSlot = slots.length ? Number(slots[0]) : undefined;
let nextWeb;
if (nextSlot !== undefined) {
  assert(Number.isInteger(nextSlot) && nextSlot > 1023 && nextSlot <= 65535);
  assert.notEqual(slot, nextSlot);
  const next = join(root, "client/tmp/expedition-" + nextSlot);
  nextWeb = join(next, "web");
  for (const index of ["hero_index.json", "world_index.json"]) {
    const manifest = readFileSync(join(build, "game", index));
    assert(manifest.equals(readFileSync(join(next, "game", index))), index);
    for (const [id, { hash }] of Object.entries(JSON.parse(manifest))) {
      const asset = join("packs", hash + ".zip");
      assert(
        readFileSync(join(build, "web", asset)).equals(
          readFileSync(join(nextWeb, asset)),
        ),
        id,
      );
    }
  }
}
const manifest = JSON.parse(
  readFileSync(join(build, "game/hero_index.json"), "utf8"),
);
const worlds = JSON.parse(
  readFileSync(join(build, "game/world_index.json"), "utf8"),
);
const target = enemy ? manifest.bat : manifest.region;
assert.match(target.hash, /^[a-f0-9]{64}$/);
const file = "packs/" + target.hash + ".zip";
const dir = mkdtempSync(join(root, "client/tmp/pack-retry-"));
console.log(dir);
const web = join(dir, "web");
let ctx;
let server;
try {
  cpSync(join(build, "web"), web, {
    recursive: true,
    mode: constants.COPYFILE_FICLONE,
  });
  const pack = join(web, file);
  writeFileSync(pack, Buffer.alloc(target.bytes));
  server = spawn(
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
  const [port] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Preview failed to start");
    }),
  ]);
  assert(Number(port) > 0);
  ctx = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: { width: 1280, height: 720 },
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = await ctx.newPage();
  const url = "http://127.0.0.1:" + port + "/";
  const network = await ctx.newCDPSession(page);
  await network.send("Network.enable");
  let hits = 0;
  let creates = 0;
  let steps = 0;
  network.on("Network.responseReceived", ({ response }) => {
    if (response.url === url + file) {
      hits++;
      console.log(
        enemy ? "Bat" : "Field",
        hits,
        "HTTP",
        response.status,
        "disk cache",
        response.fromDiskCache,
      );
    }
  });
  page.on("request", (r) => {
    if (r.url().startsWith(url + "step?")) steps++;
    if (
      r.method() === "POST" &&
      r.url().startsWith(url + "step?") &&
      r.postDataJSON()?.action?.startsWith("create:")
    )
      creates++;
  });
  const reply = () => page.waitForResponse((r) => r.url() === url + file);
  const play = () =>
    page.waitForResponse(
      async (r) =>
        r.ok() &&
        r.url().startsWith(url + "step?") &&
        (await r.json()).party?.[0]?.hero_id === "alden",
      { timeout: 60000 },
    );
  const ready = () =>
    page.locator("#arrival").waitFor({ state: "detached", timeout: 120000 });
  async function shot(name) {
    await page.waitForTimeout(900);
    await page.screenshot({ path: join(dir, name + ".png") });
  }
  await page.goto(url);
  await ready();
  assert.equal(hits, 0);
  await network.send("Network.emulateNetworkConditions", {
    offline: false,
    latency: 20,
    downloadThroughput: 3000000,
    uploadThroughput: 1000000,
  });
  const scenery = enemy
    ? Promise.all(
        [manifest.region, worlds.alden].map(async ({ hash }) => {
          const response = await page.waitForResponse(
            (r) => r.url() === url + "packs/" + hash + ".zip",
          );
          assert(response.ok());
          await response.finished();
        }),
      )
    : null;
  const [bad] = await Promise.all([
    reply(),
    play(),
    page.mouse.click(1040, 613),
  ]);
  const paused = steps;
  await shot("loading");
  await bad.finished();
  assert.equal(bad.status(), 200);
  assert.match(bad.headers()["cache-control"], /immutable/);
  assert.equal((await bad.body()).length, target.bytes);
  await scenery;
  await shot("rejected");
  if (enemy) assert.equal(steps, paused, "Game advanced without its enemy rig");
  assert.equal(hits, 1);
  copyFileSync(join(build, "web", file), pack);
  const [second] = await Promise.all([reply(), page.mouse.click(640, 390)]);
  await second.finished();
  assert.equal(second.status(), 200);
  const fresh = (await second.body()).equals(readFileSync(pack));
  console.log("Fresh bytes after retry", fresh);
  if (!fresh) await shot("stale");
  assert(fresh, "Try again reused a corrupt immutable response");
  await play();
  await shot("accepted");
  await page.keyboard.press("Enter");
  await play();
  const saved = page.waitForResponse(
    (r) => r.ok() && new URL(r.url()).searchParams.get("list") === "1",
  );
  await page.keyboard.press("F8");
  await saved;
  if (nextWeb) {
    cpSync(nextWeb, web, { recursive: true, mode: constants.COPYFILE_FICLONE });
    console.log("Switched to independently exported build", nextSlot);
  }
  await page.reload();
  await ready();
  await play();
  await shot("restored");
  assert.equal(hits, 2, "Unexpected extra field download");
  assert.equal(creates, 1, "Unexpected character creation count");
  console.log(
    enemy
      ? "PASS · Immutable enemy retry and reload"
      : "PASS · Immutable field retry and reload",
  );
} finally {
  server?.kill();
  await closeProofBrowser(ctx, dir);
  rmSync(web, { recursive: true, force: true });
}

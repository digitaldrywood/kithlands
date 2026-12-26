import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import {
  copyFileSync,
  existsSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";
import { frameStats, recordDraws } from "./expedition-frames.mjs";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const build = join(root, "client/tmp", "expedition-" + port);
const dir = mkdtempSync(join(root, "client/tmp/expedition-mount-"));
console.log(dir);
const save = join(dir, "company.json");
const fixture = process.argv.slice(3).find((arg) => !arg.startsWith("--"));
if (fixture) copyFileSync(fixture, save);
else
  execFileSync("go", ["test", ".", "-run", "^TestMountFixture$", "-count=1"], {
    cwd: join(root, "server/cmd/mill_preview"),
    env: { ...process.env, KITHLANDS_MOUNT_FIXTURE: save },
    stdio: "inherit",
  });

const bridge = process.argv.includes("--canter-bridge");
const crossingZ = process.argv.includes("--ravenglass") ? 36 : -36;
const seated = process.argv.includes("--seated");
if (bridge || seated) {
  const party = JSON.parse(readFileSync(save, "utf8"));
  party.marks["mount:" + (process.env.KITHLANDS_RIDER || "alden")] = 1;
  if (bridge)
    party.Members.forEach((member, index) => {
      member.x = -7 - index;
      member.z = crossingZ;
    });
  writeFileSync(save, JSON.stringify(party));
}

const errors = [];
const actions = [];
const guardStep = process.argv.includes("--step-guard");
const touch = process.argv.includes("--touch");
const bend = process.argv.includes("--bend-right")
  ? "d"
  : process.argv.includes("--bend-left")
    ? "a"
    : null;
if (bend)
  assert(
    process.argv.includes("--landing-run") &&
      process.argv.includes("--motion-strip"),
  );
const sideJump = process.argv.includes("--side-jump");
const indexPath = join(build, "game/hero_index.json");
const packs = JSON.parse(readFileSync(indexPath, "utf8"));
const mounts = new Map(
  Object.entries(packs)
    .filter(([key]) => key.startsWith("mount_"))
    .map(([key, value]) => [value.hash + ".zip", key]),
);
const downloads = [];
const context = await chromium.launchPersistentContext(join(dir, "profile"), {
  viewport: { width: 1280, height: 720 },
  hasTouch: touch,
  headless: true,
  ...(process.platform === "darwin"
    ? {
        channel: existsSync(chromium.executablePath()) ? "chromium" : "chrome",
        args: ["--use-angle=metal"],
      }
    : {}),
});
let server, page;
async function openAdventure() {
  server = spawn(
    join(build, "field"),
    [
      "-port",
      "0",
      "-report-port",
      "-field",
      "-create",
      "-save",
      save,
      "-shared",
      join(root, "shared"),
      "-web",
      join(build, "web"),
    ],
    { stdio: ["ignore", "pipe", "inherit"] },
  );
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Mount server stopped");
    }),
  ]);
  assert(Number(bound) > 0);
  page = await context.newPage();
  if (guardStep) await recordDraws(page, true);
  page.on("pageerror", (error) => errors.push(error.message));
  page.on("console", (message) => {
    if (message.type() === "error" || message.text().includes("SCRIPT ERROR"))
      errors.push(message.text().slice(0, 220));
  });
  page.on("request", (request) => {
    const file = new URL(request.url()).pathname.split("/").pop();
    if (mounts.has(file)) downloads.push(mounts.get(file));
    if (!request.url().includes("/step?")) return;
    const action = request.postDataJSON()?.action;
    if (action?.startsWith("mount:")) actions.push(action);
  });
  const path = seated ? "/?gesture_study=1" : "/";
  await page.goto("http://127.0.0.1:" + bound + path, { waitUntil: "commit" });
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  return frame(() => true, 30000);
}

async function frame(predicate, timeout = 8000) {
  const response = await page.waitForResponse(
    async (r) => {
      if (!r.ok() || !r.url().includes("/step?")) return false;
      const state = await r.json();
      return state.mount && predicate(state);
    },
    { timeout },
  );
  return response.json();
}
async function rideKeys(label, keys) {
  for (const key of keys) {
    const before = await frame((f) => f.mount.riding);
    const from = before.party[before.leader];
    const canter = label === "turn" && process.argv.includes("--canter-lead");
    if (canter) {
      await page.mouse.move(640, 330);
      await page.mouse.down();
      await page.mouse.move(664, 305, { steps: 5 });
    }
    await page.keyboard.down(key);
    try {
      await shot(label + "-" + key, 460);
      if (canter) {
        await page.waitForTimeout(470);
        for (let i = 0; i < 8; i++) await shot("lead-" + key + i, 0);
      }
      if (label === "strafe" && sideJump) {
        await page.keyboard.press("Space");
        await shot("flight-" + key, 470);
        await shot("touchdown-" + key, 430);
      }
      const after = await frame((f) => f.mount.riding);
      const to = after.party[after.leader];
      assert(Math.hypot(to.x - from.x, to.z - from.z) > 0.5);
    } finally {
      await page.keyboard.up(key);
      if (canter) await page.mouse.up();
    }
  }
}

async function recordMotion() {
  const session = await context.newCDPSession(page);
  const frames = [];
  session.on("Page.screencastFrame", ({ sessionId, data, metadata }) => {
    frames.push({ time: Math.round(metadata.timestamp * 1000), data });
    void session.send("Page.screencastFrameAck", { sessionId }).catch(() => {});
  });
  await session.send("Page.startScreencast", {
    format: "jpeg",
    quality: 90,
    maxWidth: 960,
    maxHeight: 540,
    everyNthFrame: 1,
  });
  return { session, frames };
}

async function captureJump(stopAfter = 0, strafe = false, steer = false) {
  let pivot;
  let start;
  const twist = process.argv.includes("--standing-turn");
  if (twist) assert.equal(stopAfter, 0);
  const { session, frames } = await recordMotion();
  try {
    if (stopAfter) await page.keyboard.down("w");
    await page.waitForTimeout(300);
    start = Date.now();
    if (bend) await page.keyboard.down(bend);
    if (twist) await page.keyboard.down("d");
    await page.keyboard.press("Space");
    if (bend) {
      await page.waitForTimeout(Math.max(0, 530 - (Date.now() - start)));
      await page.keyboard.up(bend);
      const snapshot = await frame((s) => s.mount.riding);
      pivot = snapshot.party[snapshot.leader];
    }
    if (twist) {
      await page.waitForTimeout(Math.max(0, 1190 - (Date.now() - start)));
      await page.keyboard.up("d");
    }
    if (stopAfter) {
      await page.waitForTimeout(Math.max(0, stopAfter - (Date.now() - start)));
      const turning = strafe || steer ? frame((s) => s.mount.riding) : null;
      if (steer) await page.mouse.down({ button: "right" });
      await page.keyboard.up("w");
      if (turning) {
        if (strafe) await page.keyboard.down("e");
        console.log("Turned after", Date.now() - start, "ms");
        await page.waitForTimeout(460);
        if (steer) await page.mouse.up({ button: "right" });
        if (strafe) await page.keyboard.up("e");
        const snapshot = await turning;
        pivot = snapshot.party[snapshot.leader];
      } else console.log("Stopped after", Date.now() - start, "ms");
    }
    await page.waitForTimeout(Math.max(0, 1800 - (Date.now() - start)));
    await session.send("Page.stopScreencast");
  } finally {
    if (steer) await page.mouse.up({ button: "right" });
    if (strafe) await page.keyboard.up("e");
    if (bend) await page.keyboard.up(bend);
    if (twist) await page.keyboard.up("d");
    if (stopAfter) await page.keyboard.up("w");
    await session.detach();
  }
  const times = [];
  for (const { time, data } of frames) {
    const elapsed = time - start;
    if (elapsed < 0) continue;
    const name = "flight-" + String(times.length).padStart(3, "0") + ".jpg";
    writeFileSync(join(dir, name), Buffer.from(data, "base64"));
    times.push(elapsed);
  }
  console.log("Jump frames (ms)", JSON.stringify(times));
  const recovery = steer || strafe ? 1600 : 1300;
  assert(times.at(-1) >= recovery, "Recording ended before recovery");
  let previous = 0;
  for (const time of times) {
    assert(time - previous <= 100, "Capture gap after " + previous + " ms");
    if (time >= recovery) break;
    previous = time;
  }
  return pivot;
}

async function shot(name, delay = 360) {
  await page.waitForTimeout(delay);
  await page.screenshot({ path: join(dir, name + ".png") });
}
const press = (x, y) =>
  touch ? page.touchscreen.tap(x, y) : page.mouse.click(x, y);
const choose = () => press(737, 635);
const toggle = () => (touch ? press(220, 641) : page.keyboard.press("F4"));
async function crossBridge() {
  await toggle();
  await frame((f) => f.mount.riding);
  await shot("approach", 1500);
  await page.keyboard.press("h");
  await page.mouse.move(689, 355);
  await page.mouse.down({ button: "right" });
  await page.mouse.move(891, 355, { steps: 10 });
  await page.waitForTimeout(150);
  await page.mouse.up({ button: "right" });
  await page.keyboard.down("w");
  try {
    await page.waitForTimeout(180);
    await page.mouse.move(815, 335);
    await page.mouse.down();
    await page.mouse.move(553, 260, { steps: 7 });
    let onDeck = false;
    for (let i = 0; i < 20; i++) {
      const state = await frame((f) => f.mount.riding);
      const rider = state.party[state.leader];
      assert(Math.abs(rider.z - crossingZ) < 1.6, "Left the crossing");
      if (Math.abs(rider.x) < 3) onDeck = true;
      await shot("span-" + i, 0);
      if (rider.x > 5) {
        assert(onDeck, "Missed the bridge");
        assert.deepEqual(errors, []);
        console.log("PASS mounted crossing", state.mount.name);
        return;
      }
    }
    assert.fail("Did not reach the far bank");
  } finally {
    await page.keyboard.up("w");
    await page.mouse.up();
  }
}

async function seatedRide() {
  const wait = async (expected) => {
    await page.waitForFunction(
      (keys) => {
        const state = JSON.parse(window.gestureSample || "{}");
        return Object.keys(keys).every((key) => state[key] === keys[key]);
      },
      expected,
      { timeout: 15000 },
    );
  };
  const command = async (name) => {
    await page.keyboard.press("Slash");
    await wait({ entry: true });
    await page.keyboard.type(name, { delay: 35 });
    await page.keyboard.press("Enter");
    await wait({ entry: false });
  };
  await command("sit");
  await wait({ action: "sit", seat: 1 });
  await shot("seated");
  await toggle();
  await wait({ mounting: true, seat: 0, busy: 0 });
  await shot("rising", 0);
  await wait({ mounting: false, mounted: true });
  await command("laugh");
  await wait({ action: "", busy: 0, mounted: true });
  await shot("riding");
  await toggle();
  await wait({ mounted: false, dismounting: false });
  await command("laugh");
  await wait({ action: "laugh" });
  await shot("laugh");
  assert.deepEqual(errors, []);
  console.log("PASS seated mount and dismount");
}

async function exerciseMount() {
  const first = await openAdventure();
  if (seated) {
    assert(first.mount.owned && !first.mount.riding);
    return seatedRide();
  }
  if (bridge) {
    assert(first.mount.owned && !first.mount.riding);
    return crossBridge();
  }
  const { hero, cost, name } = first.mount;
  assert(
    first.mount.at_vendor && !first.mount.owned && !first.mount.buy_blocked,
  );
  assert(first.gold >= cost);
  if (process.argv.includes("--switch-jump")) {
    assert.equal(first.leader, 0);
    assert.equal(first.party.length, 3);
    await page.keyboard.press("z");
    await shot("ready", 900);
    let release;
    const pending = new Promise((resolve) => {
      release = resolve;
    });
    await page.route("**/step?*", async (route) => {
      if (route.request().postDataJSON().leader === 1) await pending;
      await route.continue();
    });
    const sent = page.waitForRequest(
      (r) => r.url().includes("/step?") && r.postDataJSON().leader === 1,
    );
    await page.keyboard.press("F2");
    await sent;
    try {
      await page.keyboard.press("Space");
      await shot("waiting", 320);
    } finally {
      release();
    }
    const leader = await frame((s) => s.leader === 1);
    assert.equal(leader.party[1].hero_id, first.party[1].hero_id);
    await shot("takeoff", 175);
    await shot("flight", 120);
    await shot("landed", 940);
    if (process.argv.includes("--trade")) {
      const shop = frame((s) =>
        s.events?.some((e) => e.kind === "open" && e.target === "market"),
      );
      await page.mouse.click(794, 180, { button: "right" });
      const opened = await shop;
      assert(!opened.path?.length);
      assert.equal(opened.leader, 1);
      await shot("trade");
      if (process.argv.includes("--supplies")) {
        await page.mouse.move(370, 495);
        await page.mouse.wheel(0, 475);
        await page.mouse.click(315, 445);
        await shot("stock");
        await page.keyboard.press("Escape");
        await page.keyboard.press("b");
        await page.waitForTimeout(360);
        await page.mouse.click(918, 146);
        await shot("goods");
        await page.mouse.move(927, 322);
        await page.mouse.wheel(0, 225);
        await shot("bag");
      }
    }
    assert.deepEqual(errors, []);
    console.log("PASS delayed switch to", leader.party[1].hero_id);
    return;
  }
  await shot("vendor");
  assert.deepEqual(downloads, []);
  const model = "mount_" + first.mount.model;
  const pack = packs[model];
  assert(pack, model);
  const archive = "**/packs/" + pack.hash + ".zip";
  const party = process.argv.includes("--party");
  if (party) {
    await page.keyboard.press("m");
    await shot("stable-map");
    await page.keyboard.press("m");
    await page.keyboard.press("c");
    await shot("party");
  }
  const preview = () => (party ? press(925, 127) : toggle());
  if (process.argv.includes("--retry")) {
    await page.route(
      archive,
      (route) =>
        route.fulfill({
          contentType: "application/zip",
          body: Buffer.alloc(pack.bytes),
        }),
      { times: 1 },
    );
    const corrupt = page.waitForResponse(archive);
    await preview();
    await corrupt;
    await shot("retry", 650);
    assert.deepEqual(actions, []);
  }
  const ready = page.waitForResponse(archive);
  if (process.argv.includes("--retry")) await choose();
  else await preview();
  assert((await ready).ok());
  await shot("preview", 680);
  await press(635, 487);
  await shot("running", 360);
  await press(838, 487);
  await shot("airborne", 505);
  await press(635, 487);
  await shot("standing", 850);
  assert.deepEqual(actions, []);
  assert.deepEqual(
    downloads,
    process.argv.includes("--retry") ? [model, model] : [model],
  );
  if (process.argv.includes("--preview-only")) {
    assert.deepEqual(errors, []);
    console.log("PASS", name, "preview", model);
    return;
  }
  await choose();
  await shot("review");
  await press(435, 635);
  await shot("cancelled");
  const cancelled = await frame(() => true);
  assert(!cancelled.mount.owned);
  assert.equal(cancelled.gold, first.gold);
  assert.deepEqual(actions, []);
  await choose();
  await page.waitForTimeout(250);
  await choose();
  const purchased = await frame((f) => f.mount.owned);
  assert.equal(purchased.gold, first.gold - cost);
  assert(!purchased.mount.riding);
  await shot("purchased");
  await choose();
  const mounted = await frame((f) => f.mount.riding);
  if (process.argv.includes("--saddle-jump")) {
    await page.waitForTimeout(1100);
    await toggle();
    await frame((f) => !f.mount.riding);
    await page.waitForTimeout(800);
    const rise = await recordMotion();
    await toggle();
    await frame((f) => f.mount.riding);
    const start = Date.now();
    await page.waitForTimeout(90);
    await page.keyboard.press("Space");
    await page.waitForTimeout(80);
    await page.keyboard.press("Space");
    await page.waitForTimeout(1900);
    await rise.session.detach();
    const times = [];
    for (const { time, data } of rise.frames) {
      if (time < start) continue;
      times.push(time - start);
      const name = "saddle-" + String(time - start).padStart(4, "0") + ".jpg";
      writeFileSync(join(dir, name), Buffer.from(data, "base64"));
    }
    assert(times[0] < 200 && times.at(-1) >= 1800);
    assert((await frame(() => true)).mount.riding);
    assert.deepEqual(actions, [
      "mount:buy:" + hero,
      "mount:ride:" + hero,
      "mount:off",
      "mount:ride:" + hero,
    ]);
    assert.deepEqual(errors, []);
    console.log("Captured", model, "mount and jump", times.length, "frames");
    return;
  }
  if (process.argv.includes("--mount-strip")) {
    for (let i = 0; i < 7; i++)
      await page.screenshot({
        path: join(dir, "mount-" + i + ".png"),
        clip: { x: 490, y: 194, width: 300, height: 300 },
      });
  }
  await shot("mounted", 650);
  const vendor = mounted.party[mounted.leader];
  if (process.argv.includes("--combat-dismount")) {
    const gap = (f, enemy) => {
      const rider = f.party[f.leader];
      return Math.hypot(rider.x - enemy.x, rider.z - enemy.z) - enemy.aggro;
    };
    const foe = mounted.enemies
      .filter((enemy) => enemy.hp > 0 && enemy.aggro > 0)
      .sort((a, b) => gap(mounted, a) - gap(mounted, b))[0];
    assert(foe, "Missing patrol");
    console.log("Approach", foe.id, gap(mounted, foe), foe.aggro);
    const approach = (enemy) =>
      page.route(
        "**/step?*",
        (route) => {
          const cmd = route.request().postDataJSON();
          const { x, z } = enemy;
          return route.continue({
            postData: JSON.stringify({ ...cmd, go: true, x, z }),
          });
        },
        { times: 1 },
      );
    await approach(foe);
    const { session, frames } = await recordMotion();
    const near = await frame(
      (f) =>
        !f.mount.riding ||
        f.enemies.some((e) => e.hp > 0 && e.aggro > 0 && gap(f, e) < 3.5),
      24000,
    );
    assert(near.mount.riding, "Approach ended before jump");
    const patrol = near.enemies
      .filter((e) => e.hp > 0 && e.aggro > 0)
      .sort((a, b) => gap(near, a) - gap(near, b))[0];
    await approach(patrol);
    const launch = Date.now();
    await page.keyboard.press("Space");
    const fight = frame((f) => f.combat && !f.mount.riding);
    await shot("approach", 130);
    const contact = await fight;
    await shot("combat-release", 0);
    await shot("combat-descent", 45);
    await shot("combat-settle", 480);
    await session.detach();
    for (const { time, data } of frames) {
      if (time < launch) continue;
      const name = "combat-" + String(time - launch).padStart(4, "0") + ".jpg";
      writeFileSync(join(dir, name), Buffer.from(data, "base64"));
    }
    assert.deepEqual(actions, ["mount:buy:" + hero, "mount:ride:" + hero]);
    assert.deepEqual(errors, []);
    console.log("PASS combat dismount", contact.target);
    return;
  }
  if (process.argv.includes("--sightlines")) {
    await page.keyboard.press("h");
    await page.mouse.move(640, 415);
    await page.mouse.down();
    try {
      for (let i = 0; i <= 12; i++) {
        await page.mouse.move(1164 - i * 87, 312, { steps: i ? 5 : 18 });
        await shot("orbit-" + i, 250);
      }
    } finally {
      await page.mouse.up();
    }
    if (process.argv.includes("--close")) {
      await page.keyboard.press("Home");
      await page.keyboard.press("z");
      await page.waitForTimeout(850);
      await page.mouse.move(640, 415);
      await page.mouse.down();
      try {
        for (let i = 0; i <= 12; i++) {
          await page.mouse.move(1164 - i * 87, 465, { steps: i ? 5 : 18 });
          await shot("near-" + i, 250);
        }
      } finally {
        await page.mouse.up();
      }
    }
    await page.keyboard.press("h");
    await page.keyboard.press("Home");
    await shot("return");
    const rested = await frame((f) => f.mount.riding);
    const at = rested.party[rested.leader];
    assert(Math.hypot(at.x - vendor.x, at.z - vendor.z) < 0.01);
    assert.deepEqual(errors, []);
    return;
  }
  const runThrough = process.argv.includes("--landing-run");
  await page.keyboard.down("s");
  try {
    await shot("reverse", 420);
    await frame((f) => {
      const rider = f.party[f.leader];
      return (
        f.mount.riding &&
        Math.hypot(rider.x - vendor.x, rider.z - vendor.z) >= 9
      );
    });
  } finally {
    await page.keyboard.up("s");
  }
  if (runThrough) {
    await page.keyboard.press("[");
    await page.keyboard.press("[");
    await page.keyboard.press("[");
  }
  await page.mouse.move(820, 350);
  for (let i = 0; i < 4; i++) await page.mouse.wheel(0, -100);
  await page.waitForTimeout(650);
  const walkingReversal = process.argv.includes("--walk-strafe");
  if (walkingReversal || process.argv.includes("--reverse-strafe")) {
    await page.keyboard.press("h");
    await page.keyboard.press("z");
    await page.waitForTimeout(400);
    await page.keyboard.down("e");
    await page.waitForTimeout(450);
    await page.keyboard.up("e");
    await page.waitForTimeout(550);
    const origin = await frame((f) => f.mount.riding);
    const from = origin.party[origin.leader];
    if (walkingReversal) await page.keyboard.down("Shift");
    await page.keyboard.down("q");
    await page.waitForTimeout(walkingReversal ? 900 : 550);
    const left = await frame((f) => {
      const at = f.party[f.leader];
      return f.mount.riding && Math.hypot(at.x - from.x, at.z - from.z) > 1.25;
    });
    const turn = left.party[left.leader];
    await page.keyboard.up("q");
    await page.keyboard.down("e");
    const start = performance.now();
    const times = [];
    try {
      while (performance.now() - start < (walkingReversal ? 1500 : 680)) {
        times.push(Math.round(performance.now() - start));
        await page.screenshot({
          path: join(dir, "reverse-" + times.length + ".jpg"),
          clip: { x: 350, y: 70, width: 580, height: 580 },
          quality: 95,
        });
      }
    } finally {
      await page.keyboard.up("e");
      if (walkingReversal) await page.keyboard.up("Shift");
    }
    const right = await frame((f) => f.mount.riding);
    const to = right.party[right.leader];
    console.log(
      "Reversal positions",
      [from, turn, to].map(({ x, z }) => [x, z]),
    );
    const outbound = Math.hypot(turn.x - from.x, turn.z - from.z);
    const inbound = Math.hypot(to.x - turn.x, to.z - turn.z);
    const dot =
      (turn.x - from.x) * (to.x - turn.x) + (turn.z - from.z) * (to.z - turn.z);
    assert(inbound > 1 && dot < -0.85 * outbound * inbound);
    assert(times.length >= 5);
    console.log("Reversal", model, times.join(" "));
    await page.keyboard.press("z");
    await page.keyboard.press("h");
  }
  const standingJump =
    process.argv.includes("--standing-jump") ||
    process.argv.includes("--motion-strip");
  const pivot = process.argv.includes("--pivot");
  const close = (standingJump || pivot) && process.argv.includes("--close");
  const steer = process.argv.includes("--landing-turn");
  const strafe = process.argv.includes("--landing-strafe");
  if (steer || strafe || runThrough) {
    assert(
      process.argv.includes("--motion-strip"),
      "Use --motion-strip for landing direction checks",
    );
    assert(
      [
        steer,
        strafe,
        runThrough,
        process.argv.includes("--landing-stop"),
      ].filter(Boolean).length === 1,
      "Choose one landing input",
    );
  }
  if (close || steer) {
    if (close) {
      await page.keyboard.press("h");
      await page.keyboard.press("z");
    }
    await page.mouse.down();
    if (steer) await page.mouse.move(558, close ? 276 : 350, { steps: 12 });
    else if (process.argv.includes("--profile"))
      await page.mouse.move(455, 276, { steps: 12 });
    else await page.mouse.move(675, 370, { steps: 8 });
    await page.waitForTimeout(900);
  }
  if (standingJump) {
    const idle = await frame((f) => f.mount.riding);
    const from = idle.party[idle.leader];
    await shot("ready", 350);
    const moving =
      process.argv.includes("--motion-strip") &&
      (strafe ||
        steer ||
        runThrough ||
        process.argv.includes("--landing-stop"));
    let pivot;
    if (process.argv.includes("--motion-strip")) {
      pivot = await captureJump(
        runThrough ? 1480 : moving ? 940 : 0,
        strafe,
        steer,
      );
    } else {
      await page.keyboard.press("Space");
      await shot("push", 115);
      await shot("rise", 190);
      await shot("extend", 185);
      await shot("recover", 230);
    }
    await shot("settle", 650);
    const settled = await frame((f) => f.mount.riding);
    const at = settled.party[settled.leader];
    const travel = Math.hypot(at.x - from.x, at.z - from.z);
    assert(moving ? travel > 1 : travel < 0.001);
    if (runThrough) {
      console.log("Running jump travel", travel.toFixed(2));
      const path = bend
        ? Math.hypot(pivot.x - from.x, pivot.z - from.z) +
          Math.hypot(at.x - pivot.x, at.z - pivot.z)
        : travel;
      assert(path > 8, "Mount stopped before the recovery stride");
    }
    if (strafe || steer || bend) {
      const distance = Math.hypot(pivot.x - from.x, pivot.z - from.z);
      const across =
        ((pivot.x - from.x) * (at.z - pivot.z) -
          (pivot.z - from.z) * (at.x - pivot.x)) /
        distance;
      assert(distance > 1 && Math.abs(across) > 0.5, "Missing lateral landing");
      if (bend)
        assert.equal(Math.sign(across), bend === "d" ? 1 : -1, "Wrong turn");
      console.log("Landing travel", distance.toFixed(2), across.toFixed(2));
    }
  }
  if (pivot) {
    if (close) await shot("before-pivot", 0);
    const still = await frame((f) => f.mount.riding);
    const from = still.party[still.leader];
    if (process.argv.includes("--small-turn")) {
      await page.keyboard.down("d");
      try {
        await page.waitForTimeout(52);
      } finally {
        await page.keyboard.up("d");
      }
      await shot("small-turn", 95);
      await shot("small-rest", 800);
      const stopped = await frame((f) => f.mount.riding);
      const at = stopped.party[stopped.leader];
      assert(Math.hypot(at.x - from.x, at.z - from.z) < 0.001);
    }
    if (process.argv.includes("--reverse")) {
      for (const [index, key] of ["a", "d", "a", "d"].entries()) {
        await page.keyboard.down(key);
        try {
          await shot("reverse-" + index, 175);
        } finally {
          await page.keyboard.up(key);
        }
      }
      await shot("settled", 800);
      const stopped = await frame((f) => f.mount.riding);
      const at = stopped.party[stopped.leader];
      assert(Math.hypot(at.x - from.x, at.z - from.z) < 0.001);
    }
    for (const key of ["a", "d"]) {
      await page.keyboard.down(key);
      try {
        for (let i = 0; i < 4; i++) await shot("pivot-" + key + i, 95);
      } finally {
        await page.keyboard.up(key);
      }
      await shot("halt-" + key, 800);
      const halted = await frame((f) => f.mount.riding);
      const to = halted.party[halted.leader];
      assert(Math.hypot(to.x - from.x, to.z - from.z) < 0.001);
    }
  }
  if (close || steer) await page.mouse.up();
  if (close) {
    await page.mouse.move(820, 350);
    await page.keyboard.press("z");
    await page.keyboard.press("h");
  }
  if (sideJump || process.argv.includes("--strafe"))
    await rideKeys("strafe", ["q", "e"]);
  if (process.argv.includes("--walk-jump")) {
    const before = await frame((f) => f.mount.riding);
    const origin = before.party[before.leader];
    await page.keyboard.down("Shift");
    await page.keyboard.down("e");
    try {
      await page.waitForRequest((request) => {
        if (!request.url().includes("/step?")) return false;
        const { dx, dz } = request.postDataJSON();
        return Math.abs(Math.hypot(dx, dz) - 0.22) < 0.001;
      });
      await shot("sidestep", 450);
      await page.keyboard.press("Space");
      await shot("walk-rise", 350);
      await shot("walk-reach", 220);
      await shot("walk-recover", 230);
      await shot("walk-resume", 240);
      const after = await frame((f) => f.mount.riding);
      const at = after.party[after.leader];
      assert(Math.hypot(at.x - origin.x, at.z - origin.z) > 1);
    } finally {
      await page.keyboard.up("e");
      await page.keyboard.up("Shift");
    }
  }
  const road = await frame((f) => f.mount.riding);
  const start = road.party[road.leader];
  let turnPoint = start;
  await page.mouse.down();
  const stride = process.argv.includes("--stride");
  if (stride) {
    await page.keyboard.press("h");
    await page.keyboard.press("z");
  }
  await page.mouse.move(stride ? 455 : 558, 265, { steps: 16 });
  if (stride) await shot("rest", 250);
  await page.keyboard.down("w");
  try {
    if (stride && !process.argv.includes("--walk")) {
      await frame((f) => {
        const at = f.party[f.leader];
        return (
          f.mount.riding && Math.hypot(at.x - start.x, at.z - start.z) > 0.01
        );
      });
      for (let i = 0; i < 4; i++) await shot("start-" + i, 0);
    }
    if (process.argv.includes("--walk")) {
      await page.keyboard.down("Shift");
      try {
        await page.waitForRequest((request) => {
          if (!request.url().includes("/step?")) return false;
          const { dx, dz } = request.postDataJSON();
          return Math.abs(Math.hypot(dx, dz) - 0.22) < 0.001;
        });
        await shot("walk-start", 600);
        await shot("walk-pass", 210);
        await shot("walk-step", 210);
        if (process.argv.includes("--interrupt-turn")) {
          await page.keyboard.down("a");
          try {
            await shot("approach", 490);
          } finally {
            await page.keyboard.up("a");
            await page.keyboard.up("w");
          }
          await page.waitForRequest((request) => {
            if (!request.url().includes("/step?")) return false;
            const { dx, dz } = request.postDataJSON();
            return !dx && !dz;
          });
          const stop = await frame((f) => f.mount.riding);
          await shot("pause", 115);
          const idle = await frame((f) => f.mount.riding);
          const at = idle.party[idle.leader];
          const prior = stop.party[stop.leader];
          assert(Math.hypot(at.x - prior.x, at.z - prior.z) < 0.01);
          await page.keyboard.down("w");
          await page.keyboard.down("d");
          try {
            await shot("restart", 90);
            await shot("depart", 360);
            const resumed = await frame((f) => f.mount.riding);
            const last = resumed.party[resumed.leader];
            assert(Math.hypot(last.x - at.x, last.z - at.z) > 0.25);
          } finally {
            await page.keyboard.up("d");
          }
        }
        if (process.argv.includes("--walk-turns")) {
          await rideKeys("walk-turn", ["a", "d"]);
          await shot("walk-straight", 350);
        }
      } finally {
        await page.keyboard.up("Shift");
      }
    }
    await shot("side", 380);
    if (stride) {
      for (let i = 0; i < 6; i++) await shot("stride-" + i, 40);
      await page.keyboard.press("z");
      await page.keyboard.press("h");
    }
    await page.keyboard.press("Space");
    const launched = performance.now();
    await shot("jump", 495);
    if (process.argv.includes("--landing-stop")) {
      await page.waitForTimeout(
        Math.max(0, 920 - (performance.now() - launched)),
      );
      await page.keyboard.up("w");
      for (let i = 0; i < 7; i++)
        await page.screenshot({
          path: join(dir, "landing-stop-" + i + ".jpg"),
          quality: 90,
        });
    } else if (process.argv.includes("--steer-jump")) {
      const apex = await frame((f) => f.mount.riding);
      turnPoint = apex.party[apex.leader];
      await page.keyboard.up("w");
      await page.keyboard.down("s");
      try {
        await shot("reach", 155);
        await shot("reverse-landing", 170);
        await shot("reverse-settle", 330);
        const reversed = await frame((f) => f.mount.riding);
        const at = reversed.party[reversed.leader];
        const dot =
          (turnPoint.x - start.x) * (at.x - turnPoint.x) +
          (turnPoint.z - start.z) * (at.z - turnPoint.z);
        const forward = Math.hypot(
          turnPoint.x - start.x,
          turnPoint.z - start.z,
        );
        const back = Math.hypot(at.x - turnPoint.x, at.z - turnPoint.z);
        assert(
          forward > 0.5 && back > 0.5,
          "Missing travel before or after turn",
        );
        assert(dot < 0, "Mount did not reverse after jump");
        console.log("Forward and reverse travel", forward, back);
      } finally {
        await page.keyboard.up("s");
      }
    } else await shot("reach", 155);
  } finally {
    await page.keyboard.up("w");
    await page.mouse.up();
  }
  await shot("landed", 900);
  const moved = await frame(() => true);
  const end = moved.party[moved.leader];
  assert(
    moved.mount.riding,
    "Dismounted at " +
      [end.x, end.z].join(", ") +
      " after jump. " +
      (moved.mount.ride_blocked || moved.message || ""),
  );
  const distance =
    Math.hypot(turnPoint.x - start.x, turnPoint.z - start.z) +
    Math.hypot(end.x - turnPoint.x, end.z - turnPoint.z);
  assert(distance > 0.5, "Mounted hero did not move");
  if (process.argv.includes("--turn")) {
    await page.keyboard.down("w");
    try {
      await rideKeys("turn", ["a", "d"]);
    } finally {
      await page.keyboard.up("w");
    }
  }
  if (process.argv.includes("--brake-turn")) {
    await page.keyboard.down("w");
    await page.waitForTimeout(520);
    await page.keyboard.up("w");
    await page.keyboard.down("a");
    try {
      await shot("braking-turn", 165);
      await shot("stepping-turn", 245);
    } finally {
      await page.keyboard.up("a");
    }
    await shot("finished-turn", 850);
  }
  if (process.argv.includes("--brake")) {
    await page.keyboard.down("w");
    await page.waitForTimeout(520);
    await page.keyboard.up("w");
    await shot("braking", 115);
    await rideKeys("restart", ["s"]);
    await shot("halt", 650);
    const stopped = await frame((f) => f.mount.riding);
    const at = stopped.party[stopped.leader];
    await page.waitForTimeout(350);
    const idle = await frame((f) => f.mount.riding);
    const last = idle.party[idle.leader];
    assert(Math.hypot(last.x - at.x, last.z - at.z) < 0.01);
  }
  const landing = process.argv.includes("--switch-in-air");
  if (landing) {
    await page.waitForTimeout(1500);
    await page.keyboard.press("Space");
    await page.waitForTimeout(160);
    await toggle();
    await page.waitForTimeout(120);
    await toggle();
    await shot("cancelled", 200);
    await page.waitForTimeout(1550);
    assert.equal(actions.length, 2, "Cancelled switch reached server");
    await page.keyboard.press("Space");
    await page.waitForTimeout(230);
  }
  const step =
    guardStep || process.argv.includes("--step-down")
      ? await recordMotion()
      : null;
  await toggle();
  if (landing) {
    await shot("waiting", 180);
    assert.equal(actions.length, 2, "Dismounted before landing");
  }
  await frame((f) => !f.mount.riding);
  if (step) {
    const start = Date.now();
    if (guardStep) {
      await page.evaluate(() => {
        window.shaderCalls.length = 0;
        window.sceneFrames.length = 0;
      });
      await page.waitForTimeout(250);
      await page.keyboard.press("2");
      await frame((f) =>
        f.skills.some((skill) => skill.id === "guard" && skill.remaining > 0),
      );
      const elapsed = Date.now() - start;
      assert(elapsed < 940, "Guard missed the dismount");
      console.log("Guard active after", elapsed, "ms");
    }
    await page.waitForTimeout(1250);
    await step.session.send("Page.stopScreencast");
    await step.session.detach();
    if (guardStep) {
      const trace = await page.evaluate(() => ({
        stamps: window.sceneFrames,
        calls: window.shaderCalls,
      }));
      writeFileSync(join(dir, "guard.json"), JSON.stringify(trace));
      console.log("Guard draws", frameStats(trace.stamps), trace.calls.length);
    }
    for (const { time, data } of step.frames) {
      if (time < start) continue;
      const name = "step-" + String(time - start).padStart(4, "0") + ".jpg";
      writeFileSync(join(dir, name), Buffer.from(data, "base64"));
    }
    assert(step.frames.some(({ time }) => time >= start + 950));
  }
  if (process.argv.includes("--dismount-strip")) {
    await shot("release", 0);
    await shot("drop", 45);
  }
  await shot("dismounted");
  assert.deepEqual(actions, [
    "mount:buy:" + hero,
    "mount:ride:" + hero,
    "mount:off",
  ]);
  await page.close();
  const stopped = once(server, "exit");
  server.kill();
  await stopped;
  const resumed = await openAdventure();
  assert(resumed.mount.owned && !resumed.mount.riding);
  assert.equal(resumed.mount.hero, hero);
  assert.equal(resumed.gold, first.gold - cost);
  if (landing) {
    await page.keyboard.press("Space");
    await page.waitForTimeout(145);
  }
  await toggle();
  if (landing) {
    await shot("waiting-ride", 110);
    assert.equal(actions.length, 3, "Mounted before landing");
  }
  await frame((f) => f.mount.riding);
  await shot("remounted", 650);
  assert(downloads.every((key) => key === model));
  assert.deepEqual(errors, []);
  console.log(
    "PASS",
    name,
    "cost",
    cost,
    "distance",
    distance.toFixed(2),
    actions,
  );
}

try {
  await exerciseMount();
} catch (error) {
  if (page && !page.isClosed()) await shot("failed", 0);
  console.error(errors, actions);
  throw error;
} finally {
  server?.kill();
  await closeProofBrowser(context, dir);
}

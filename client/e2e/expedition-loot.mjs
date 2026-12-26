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
import { meter } from "./expedition-audio.mjs";
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import { watchTownPacks } from "./expedition-town-packs.mjs";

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
const dir = mkdtempSync(join(root, "client/tmp/loot-"));
console.log(dir);
const fitting = process.argv.includes("--fitting");
const routed = process.argv.includes("--routed");
const upgradeSlot = process.argv.includes("--upgrade-slot");
const swap = process.argv.includes("--swap");
const charm = process.argv.includes("--charm");
const camp = process.argv.includes("--camp");
const forged = process.argv.includes("--forged");
const pending = process.argv.includes("--pending-weapon");
const battle = pending || forged || process.argv.includes("--battle");
const supplies = process.argv.includes("--supplies");
const engineer = process.argv.includes("--engineer");
const reefglass = process.argv.includes("--reefglass");
const save = join(dir, "fixture.json");
const [fixture, fixtureKey] = engineer
  ? ["TestFieldEngineerFixture", "KITHLANDS_ENGINEER_FIXTURE"]
  : reefglass
    ? ["TestFieldArchiveAftermath", "KITHLANDS_REEFGLASS_FIXTURE"]
    : ["TestLootFixture", "KITHLANDS_LOOT_FIXTURE"];
execFileSync("go", ["test", ".", "-run", "^" + fixture + "$", "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    [fixtureKey]: save,
    KITHLANDS_LOOT_ROUTE: routed ? "1" : "0",
    KITHLANDS_LOOT_SUPPLIES: supplies ? "1" : "0",
    KITHLANDS_LOOT_ARMOR: charm
      ? "charm"
      : upgradeSlot
        ? "upgrade"
        : swap
          ? "swap"
          : routed || fitting || process.argv.includes("--armor")
            ? "1"
            : "0",
    KITHLANDS_LOOT_BATTLE: camp ? "camp" : battle ? "1" : "0",
    KITHLANDS_LOOT_PENDING: pending ? "1" : "0",
    KITHLANDS_LOOT_FORGED: forged ? "1" : "0",
  },
  stdio: "inherit",
});
assert(existsSync(save), fixture + " did not produce a save");
const levelUp = battle && process.argv.includes("--level-up");
if (levelUp) {
  const sample = JSON.parse(readFileSync(save, "utf8"));
  sample.Progress.XP = 23;
  for (const id of sample.Lineup) {
    sample.Masteries[id] = {
      ...sample.Masteries[id],
      Training: sample.Progress.XP,
      Trained: true,
    };
  }
  writeFileSync(save, JSON.stringify(sample));
}
if (!camp && !battle && process.argv.includes("--long-name")) {
  // Stretch only the generated test item's suffix. This save is disposable.
  const sample = JSON.parse(readFileSync(save, "utf8"));
  const item = sample.loot[0].items[0];
  item.affix = "Glasshouse Tidekeepers";
  item.name = "Stonecut edge of the " + item.affix;
  writeFileSync(save, JSON.stringify(sample));
}
const space = process.argv.includes("--bag-space");
const touchSpace = space && process.argv.includes("--touch");
const rebound = process.argv.includes("--rebound");
const lootKey = rebound ? "1" : "y";
const reviewGear =
  routed || upgradeSlot || process.argv.includes("--review-gear");
const clickLoot =
  pending || fitting || reviewGear || process.argv.includes("--click-loot");
if (clickLoot) {
  const sample = JSON.parse(readFileSync(save, "utf8"));
  sample.auto_loot = true;
  writeFileSync(save, JSON.stringify(sample));
}
let context, page, server, base;
async function launch() {
  server = spawn(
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

  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Server exited during startup");
    }),
  ]);
  assert(Number(bound) > 0);
  base = "http://127.0.0.1:" + bound;
}
try {
  await launch();
  const landscape = { width: 1280, height: 720 },
    portrait = { width: 840, height: 1020 };
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: landscape,
    hasTouch:
      reefglass || engineer
        ? process.argv.includes("--touch")
        : space
          ? touchSpace
          : !rebound,
    headless: true,
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = context.pages()[0];
  const checkTown =
    engineer && !packaged && (await watchTownPacks(page, build));
  if (rebound) {
    const prefs = await fetch(base + "/preferences", {
      method: "POST",
      body: JSON.stringify({ action_0: 13, action_1: 9 }),
    });
    assert(prefs.ok);
  }
  const audio = clickLoot && process.argv.includes("--audio");
  if (audio) {
    const prefs = await fetch(base + "/preferences", {
      method: "POST",
      body: JSON.stringify({ Music: 0, Ambience: 0, Effects: 100 }),
    });
    assert(prefs.ok);
    await meter(page);
  }
  async function peak(label) {
    const value = await page.evaluate(() => {
      const tap = window.gameMeter;
      if (tap.context.state !== "running") throw Error(tap.context.state);
      const samples = new Float32Array(tap.fftSize);
      tap.getFloatTimeDomainData(samples);
      return samples.reduce((a, b) => Math.max(a, Math.abs(b)), 0);
    });
    console.log(label, value);
    return value;
  }
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.text().includes("SCRIPT ERROR")) errors.push(m.text().slice(0, 240));
  });

  async function frame(matches, timeout = 15000) {
    const response = await page.waitForResponse(
      async (r) => {
        if (!r.url().startsWith(base + "/step?") || !r.ok()) return false;
        const f = await r.json();
        return f.party?.length && matches(f);
      },
      { timeout },
    );
    return response.json();
  }

  async function enter() {
    await page.goto(base + "/", { waitUntil: "commit" });
    const [initial] = await Promise.all([
      frame((f) => Array.isArray(f.inventory), 120000),
      page.locator("#arrival").waitFor({ state: "detached", timeout: 120000 }),
    ]);
    // Terrain can still be loading after the first snapshot and HTML handoff.
    await frame((f) => Array.isArray(f.loot), 120000);
    await page.waitForTimeout(550);
    return initial;
  }

  async function shot(name) {
    await page.waitForTimeout(550);
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  }

  // LootWindow uses a centered 410 × 396 panel, scaling up in portrait.
  async function choose(x, y, matches) {
    const { width, height } = page.viewportSize();
    const touch = height > width;
    const canvas = Math.min(width / landscape.width, height / landscape.height);
    const scale = Math.min(
      width / 434,
      height / 420,
      canvas * (touch ? 2.62 : 1),
    );
    const device = touch ? page.touchscreen : page.mouse;
    const [result] = await Promise.all([
      frame(matches),
      device[touch ? "tap" : "click"](
        width / 2 + (x - 205) * scale,
        height / 2 + (y - 198) * scale,
      ),
    ]);
    return result;
  }

  async function restart() {
    // Flush via the real adventure shelf, then start a fresh server on disk.
    const [listing] = await Promise.all([
      page.waitForResponse(
        (r) =>
          r.url().startsWith(base + "/step?") &&
          r.url().includes("list=1") &&
          r.ok(),
      ),
      page.keyboard.press("F8"),
    ]);
    assert.equal((await listing.json()).length, 9);
    await page.goto("about:blank");
    const stopped = once(server, "exit");
    server.kill();
    await stopped;
    await launch();
    await page.setViewportSize(landscape);
    return enter();
  }

  const start = await enter();
  if (!reefglass && !engineer) assert.equal(start.auto_loot, clickLoot);
  const walking = supplies || process.argv.includes("--walking");
  if (engineer) {
    if (checkTown) checkTown();
    assert.equal(start.frontier.next_site, "cf07");
    assert.deepEqual(start.frontier.rescued, ["cf03"]);
    function checkCrew({ frontier }, stage) {
      assert.equal(frontier.stage, stage);
      assert.deepEqual(frontier.rescued, ["cf03", "cf07"]);
      assert.equal(!!frontier.crew, stage === 8);
      assert.equal(frontier.escort, stage === 8 ? "Cragborn engineers" : "");
    }
    await shot("cage");
    await Promise.all([
      frame((f) => f.gathering === "cf07"),
      page.keyboard.press("f"),
    ]);
    await shot("raising");
    const joined = await frame((f) => f.frontier?.next_site === "cf08");
    checkCrew(joined, 8);
    assert(joined.frontier.crew.range < 3);
    await shot("freed");
    await page.mouse.move(750, 400);
    await page.mouse.down({ button: "right" });
    await page.mouse.move(690, 400);
    await page.mouse.up({ button: "right" });
    await page.keyboard.down("q");
    try {
      for (const x of [555, 520, 488, 481.7]) {
        const along = await frame((f) => f.party[0].x < x, 25000);
        checkCrew(along, 8);
        assert(along.frontier.crew.range < 3);
        assert(Math.abs(along.party[0].z + 40) < 1);
        if (x === 481.7) break;
        await page.screenshot({ path: join(dir, "road-" + x + ".png") });
      }
    } finally {
      await page.keyboard.up("q");
    }
    const arrived = await frame((f) => f.frontier?.crew?.range <= 2.31);
    checkCrew(arrived, 8);
    const crew = arrived.frontier.crew;
    const distance = Math.hypot(crew.x - 480, crew.z + 40);
    console.log("Arrival", arrived.party[0].x, arrived.party[0].z, distance);
    assert(distance > 3 && distance <= 5);
    await shot("halt");
    const [safe] = await Promise.all([
      frame((f) => f.frontier?.next_site === "cf09"),
      page.keyboard.press("f"),
    ]);
    checkCrew(safe, 9);
    const begin = performance.now();
    for (const ms of [0, 200, 400, 650, 1000, 1500, 2000]) {
      await page.waitForTimeout(Math.max(0, begin + ms - performance.now()));
      await page.screenshot({ path: join(dir, "arrival-" + ms + ".png") });
    }
    const restored = await restart();
    assert.equal(restored.frontier.next_site, "cf09");
    checkCrew(restored, 9);
    await shot("restored");
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Engineer reached Caravan halt and stayed rescued on reload.",
    );
  } else if (reefglass) {
    assert.equal(start.frontier.next_site, "cf16");
    assert.equal(start.frontier.aftermath, true);
    const touch = process.argv.includes("--touch");
    if (touch) await page.setViewportSize(portrait);
    await shot("reefglass");
    const [next] = await Promise.all([
      frame((f) => f.frontier?.next_site === "cf17"),
      touch
        ? page.touchscreen.tap(490, 440)
        : page.mouse.click(700, 310, { button: "right" }),
    ]);
    assert(!next.frontier.aftermath);
    await shot("collected");
    const restored = await restart();
    assert.equal(restored.frontier.next_site, "cf17");
    assert(!restored.frontier.aftermath);
    await shot("restored");
    assert.deepEqual(errors, []);
    console.log("PASS · Reefglass collection survived a restart.");
  } else if (space) {
    const bag = start.storage.packs.company;
    const slots = start.skills
      .slice(0, 9)
      .filter((s) => s.learned !== false).length;
    const x = 641 + 36 * slots;
    const inspect = async (label, point = { x, y: 648 }) => {
      if (touchSpace) {
        const session = await context.newCDPSession(page);
        await session.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [point],
        });
        await page.waitForTimeout(680);
        await session.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
        await session.detach();
      } else {
        await page.mouse.move(x - 28, 622);
        await page.mouse.move(x, 648, { steps: 6 });
      }
      await shot(label);
    };
    await shot("space-before");
    await inspect("space-info");
    assert.deepEqual((await frame(() => true)).loot, start.loot);
    await page.mouse.move(850, 300);
    const [wolf] = start.loot;
    assert.equal(wolf.items.length, 1);
    const [taken] = await Promise.all([
      frame((f) => f.loot?.length === 1 && f.storage?.packs?.company),
      page.keyboard.press("Shift+" + lootKey),
    ]);
    assert.equal(taken.storage.packs.company.used, bag.used + 1);
    assert.equal(taken.storage.packs.company.capacity, bag.capacity);
    assert.equal(taken.gold, start.gold + wolf.gold);
    await shot("space-gain");
    await page.waitForTimeout(3000);
    await inspect("space-after");
    if (touchSpace) {
      await page.setViewportSize({ width: 740, height: 1120 });
      await page.waitForTimeout(700);
      const point = { x: 370 + (36 * slots * 1.86 * 740) / 1280, y: 1044 };
      await inspect("space-portrait", point);
      await page.touchscreen.tap(point.x, point.y);
    } else await page.mouse.click(x, 648);
    await shot("space-open");
    if (process.argv.includes("--bag-map")) {
      assert(!touchSpace);
      const bagTitle = () =>
        page.screenshot({ clip: { x: 742, y: 28, width: 62, height: 26 } });
      const title = await bagTitle();
      await page.mouse.click(910, 655);
      await page.mouse.move(620, 405);
      await shot("map-capacity");
      assert((await bagTitle()).equals(title));
      await page.keyboard.press("m");
      await shot("map-open");
      assert(!(await bagTitle()).equals(title), "Bags still cover the map");
      await page.keyboard.press("Escape");
      await shot("map-field");
      assert(!(await bagTitle()).equals(title), "Bags returned after Escape");
      await page.keyboard.press("b");
      await shot("map-reopened");
      assert((await bagTitle()).equals(title), "B did not reopen Bags");
    }
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Company gear slots",
      bag.used,
      taken.storage.packs.company.used,
      bag.capacity,
    );
  } else if (process.argv.includes("--bearing")) {
    const [wolf, bat] = start.loot;
    assert(wolf.near && bat.near && !start.auto_loot);
    const gap = (f, drop) => {
      const hero = f.party[f.leader];
      return Math.hypot(hero.x - drop.x, hero.z - drop.z);
    };
    await shot("beside");
    await page.keyboard.down("w");
    try {
      await frame((f) => gap(f, wolf) > 6, 7000);
    } finally {
      await page.keyboard.up("w");
    }
    await shot("behind");
    const away = await frame(() => true);
    assert(!away.loot.some((p) => p.near));
    assert(gap(away, wolf) < 12 && gap(away, wolf) < gap(away, bat));
    assert.equal(away.gold, start.gold);
    await page.keyboard.press(lootKey);
    await frame((f) => f.loot.some((p) => p.id === wolf.id && p.near), 9000);
    await shot("inspecting");
    const taken = await choose(310, 352, (f) => f.loot.length === 1);
    assert.equal(taken.loot[0].id, bat.id);
    assert.equal(taken.gold, start.gold + wolf.gold);
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Return to the indicated drop and leave the other intact.",
    );
  } else if (walking || process.argv.includes("--auto-run")) {
    const position = (f) => [f.party[f.leader].x, f.party[f.leader].z];
    const distance = (f, g) => {
      const [x, z] = position(f);
      const [u, v] = position(g);
      return Math.hypot(x - u, z - v);
    };
    assert(!start.auto_loot && start.loot[0].near);
    if (walking) await page.mouse.click(820, 525);
    else await page.mouse.click(620, 350, { button: "middle" });
    const running = await frame((f) => distance(f, start) > 0.02, 5000);
    if (walking) assert(running.path.length > 0);
    assert(running.loot[0].near);
    await page.keyboard.press(lootKey);
    await shot("opened");
    const opened = await frame(() => true);
    await page.waitForTimeout(1100);
    await shot("reading");
    const reading = await frame(() => true);
    assert.equal(opened.path.length, 0);
    assert(distance(reading, opened) < 0.01, "Ran past manual loot");
    assert.equal(reading.gold, start.gold);
    assert.deepEqual(reading.loot[0], start.loot[0]);
    assert.deepEqual(reading.loot, opened.loot);
    assert.equal(reading.loot.length, start.loot.length);
    const [taken] = await Promise.all([
      frame((f) => f.loot.length === start.loot.length - 1, 5000),
      page.keyboard.press("Shift+" + lootKey),
    ]);
    assert.equal(taken.gold, start.gold + start.loot[0].gold);
    if (supplies) {
      const count = (s, id) =>
        s.inventory.find((item) => item.id === id)?.quantity ?? 0;
      assert.equal(start.loot[0].items.length, 3);
      for (const item of start.loot[0].items)
        assert.equal(
          count(taken, item.id),
          count(start, item.id) + item.quantity,
        );
      await shot("collected");
    }
    assert.deepEqual(errors, []);
    console.log("PASS · Manual loot stops travel and waits for collection");
  } else if (camp) {
    assert.equal(start.loot.length, 1);
    const [pouch] = start.loot;
    assert(pouch.near && !pouch.gold);
    assert.equal(pouch.items.length, 1);
    const [ash] = pouch.items;
    const count = (f) =>
      f.inventory.find((item) => item.id === ash.id)?.quantity ?? 0;
    assert.equal(count(start), 0);
    await shot("camp-return");
    await page.keyboard.press(lootKey);
    await shot("camp-loot");
    const inspect = process.argv.includes("--inspect");
    if (inspect) {
      assert(start.recipes.some((recipe) => recipe.needs?.[ash.id]));
      await choose(356, 100, (f) => f.loot?.length === 1);
      await shot("camp-review");
      await page.keyboard.press("Escape");
      await page.setViewportSize(portrait);
      await shot("camp-list");
      const untouched = await choose(356, 100, (f) => f.loot?.length === 1);
      await shot("camp-touch");
      assert.deepEqual(untouched.loot, start.loot);
      assert(start.section_tags[0]);
      assert.equal(untouched.section_tags[0], start.section_tags[0]);
    }
    const taken = await choose(
      inspect ? 310 : 205,
      inspect ? 352 : 101,
      (f) => !f.loot.length,
    );
    assert.equal(count(taken), ash.quantity);
    assert.equal(taken.gold, start.gold);
    await shot("camp-taken");
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Champion loot waited at camp through reload and manual pickup.",
    );
  } else if (pending) {
    assert.equal(start.loot.length, 1);
    const original = start.loot[0];
    assert.equal(original.items[0].role, "Tank");
    const killed = await frame((f) => f.loot?.length === 2, 45000);
    const bat = killed.enemies.find((e) => e.id === "mill_bat");
    const second = killed.loot.find((p) => p.id === bat.loot_id);
    assert.equal(second.items[0].role, "DPS");
    assert.equal(second.items[0].slot, "main_hand");
    assert.notEqual(second.items[0].id, original.items[0].id);
    assert.equal(killed.gold, start.gold);
    await shot("two-weapons");
    const [picked] = await Promise.all([
      frame((f) => f.loot?.length === 1 && f.loot_receipt?.length),
      page.touchscreen.tap(728, 367),
    ]);
    assert.equal(picked.loot[0].id, original.id);
    assert.equal(picked.loot[0].items[0].id, original.items[0].id);
    assert(picked.inventory.some((item) => item.id === second.items[0].id));
    assert.equal(picked.gold, start.gold + second.gold);
    await shot("second-weapon");
    assert.deepEqual(errors, []);
    console.log("PASS · The bat supplied a second party member.");
  } else if (battle) {
    assert.equal(start.loot.length, 0);
    await shot("live-combat");
    const killed = await frame((f) => f.loot?.length > 0, 45000);
    assert(killed.xp > start.xp);
    if (levelUp) {
      assert.equal(start.level, 1);
      assert.equal(killed.level, 2);
      for (const index of [0, 2, 3]) {
        assert.notEqual(killed.skills[index].name, start.skills[index].name);
      }
      assert(killed.skills[1].learned);
    }
    assert.equal(killed.gold, start.gold);
    assert.match(killed.message, /Loot the body/);
    assert(!killed.message.includes("[Y]"));
    const pile = killed.loot[0];
    assert.equal(pile.gold, 6);
    assert.equal(pile.items.length, 1);
    assert.match(pile.items[0].id, /^gear-/);
    assert.equal(pile.items[0].slot, "main_hand");
    assert.equal(pile.items[0].role, forged ? "DPS" : "Tank");
    const linked = (f) => f.enemies.find((e) => e.id === "mill_bat")?.loot_id;
    assert.equal(linked(killed), pile.id);
    const returning = process.argv.includes("--return");
    // Let the bat reach its resting pose before tapping its near wing.
    await page.waitForTimeout(650);
    await shot("live-drop");
    if (levelUp) {
      await page.waitForTimeout(4300);
      await shot("level-up-companions");
    }
    let picked;
    if (clickLoot) {
      const waiting = await frame((f) => linked(f) === pile.id);
      assert.equal(waiting.gold, start.gold);
      [picked] = await Promise.all([
        frame((f) => !f.loot.length && f.loot_receipt?.length),
        page.touchscreen.tap(728, 367),
      ]);
      assert(
        picked.loot_receipt.some((line) => line.includes(pile.items[0].name)),
      );
    } else {
      if (process.argv.includes("--prompt"))
        await page.touchscreen.tap(640, 577);
      else if (returning) await page.touchscreen.tap(728, 367);
      else await page.keyboard.press(lootKey);
      await frame((f) => f.loot.some((p) => p.near));
      await shot("live-panel");
      if (returning) {
        const partial = await choose(205, 101, (f) => f.gold > start.gold);
        assert.equal(linked(partial), pile.id);
        assert.equal(partial.loot[0].gold, 0);
        await page.keyboard.press("Escape");
        await shot("live-partial");
        const resumed = await restart();
        assert.equal(resumed.gold, partial.gold);
        assert.equal(resumed.loot[0].id, pile.id);
        assert.deepEqual(resumed.loot[0].items, pile.items);
        // The initial snapshot can arrive while Godot is still preparing terrain.
        // Wait for a playable step before capturing the pouch and sending input.
        await frame((f) => f.loot.some((p) => p.id === pile.id && p.near));
        await shot("live-pouch");
        if (process.argv.includes("--prompt"))
          await page.touchscreen.tap(640, 577);
        else await page.keyboard.press(lootKey);
        await shot("live-returned");
      }
      picked = await choose(310, 352, (f) => !f.loot.length);
    }
    assert.equal(linked(picked), undefined);
    assert.equal(picked.gold, start.gold + killed.loot[0].gold);
    assert(
      picked.inventory.some((item) => item.id === killed.loot[0].items[0].id),
    );
    await shot("live-cleared");
    assert.deepEqual(errors, []);
    console.log("PASS · Live combat and selected corpse pickup.");
  } else if (clickLoot && process.argv.includes("--moving-prompt")) {
    const [wolf, bat] = start.loot;
    assert(wolf.near && bat.near);
    await shot("wolf");
    await page.mouse.move(640, 577);
    await page.mouse.down();
    await page.keyboard.down("q");
    try {
      await frame((f) => f.party[f.leader].x < bat.x + 0.9, 4000);
    } finally {
      await page.keyboard.up("q");
    }
    await shot("bat");
    await page.mouse.up();
    await shot("released");
    const untouched = await frame(() => true);
    assert.equal(untouched.gold, start.gold);
    assert.deepEqual(
      untouched.loot.map((drop) => drop.id),
      [wolf.id, bat.id],
    );
    const [picked] = await Promise.all([
      frame((f) => f.loot_receipt?.length),
      page.mouse.click(640, 577),
    ]);
    assert.deepEqual(
      picked.loot.map((drop) => drop.id),
      [wolf.id],
    );
    assert.equal(picked.gold, start.gold + bat.gold);
    assert.deepEqual(picked.loot_receipt, ["+" + bat.gold + " gold"]);
    await shot("fresh");
    assert.deepEqual(errors, []);
    console.log("PASS · A held prompt never collects a replacement drop.");
  } else if (clickLoot) {
    const [wolf, bat] = start.loot;
    assert(wolf.near && bat.near && wolf.items.length === 1);
    if (audio) {
      await page.keyboard.press("Shift");
      await page.evaluate(() => {
        window.gameMeter.fftSize = 32768;
      });
      await page.waitForTimeout(1100);
      assert((await peak("Before pickup")) < 0.0001);
    }
    await shot("waiting");
    const untouched = await frame((f) => f.loot?.length === 2);
    assert.equal(untouched.gold, start.gold);
    const [one] = await Promise.all([
      frame((f) => f.loot_receipt?.length),
      page.mouse.click(717, 385, { button: "right" }),
    ]);
    assert.deepEqual(
      one.loot.map((pile) => pile.id),
      [bat.id],
    );
    assert.equal(one.gold, start.gold + wolf.gold);
    if (process.argv.includes("--pickup-motion")) {
      const reach = one.events.filter((event) => event.kind === "pickup");
      assert.equal(reach.length, 1);
      assert.equal(reach[0].target, wolf.id);
      assert.equal(reach[0].actor, one.party[one.leader].id);
      assert.equal(reach[0].x, wolf.x);
      assert.equal(reach[0].z, wolf.z);
      const startTime = performance.now();
      for (const ms of [160, 350, 610, 1100]) {
        await page.waitForTimeout(
          Math.max(0, ms + startTime - performance.now()),
        );
        await page.screenshot({ path: join(dir, "reach-" + ms + ".png") });
      }
    }
    assert.deepEqual(one.loot_receipt, [
      "+" + wolf.gold + " gold",
      wolf.items[0].name,
    ]);
    if (audio) {
      await page.waitForTimeout(280);
      const level = await peak("Pickup");
      assert(level > 0.0001 && level < 1);
    }
    await shot("receipt");
    const openGear = async (label) => {
      await page.touchscreen.tap(1013, 281);
      await shot(label);
      return page.screenshot({
        clip: { x: 810, y: 410, width: 350, height: 55 },
      });
    };
    let featured;
    if (reviewGear) {
      assert.equal(one.last_loot_gear, wolf.items[0].id);
      if (routed) {
        const piece = one.inventory.find((i) => i.id === one.last_loot_gear);
        assert.equal(piece.pack_id, "alden");
      }
      featured = await openGear("view-pickup");
      if (upgradeSlot) {
        const worn = start.inventory.find(
          (i) => i.equipped && i.slot === "body",
        );
        assert(worn && wolf.items[0].change.armor > 0);
        await page.touchscreen.tap(1110, 600);
        await shot("inspect-upgrade");
        const heading = () =>
          page.screenshot({ clip: { x: 875, y: 207, width: 310, height: 75 } });
        const upgrade = await heading();
        await page.touchscreen.tap(810, 175);
        await shot("worn-body");
        const equipped = await heading();
        assert(!equipped.equals(upgrade), "Previous did not select worn gear");
        await page.touchscreen.tap(135, 295);
        await shot("slot-upgrade");
        assert((await heading()).equals(upgrade), "Slot did not open upgrade");
        await page.mouse.click(810, 175);
        await shot("previous");
        assert((await heading()).equals(equipped), "Worn gear moved");
        await page.mouse.click(135, 295);
        await shot("mouse-upgrade");
        assert((await heading()).equals(upgrade), "Mouse did not open upgrade");
        const drop = wolf.items[0].id;
        const transfer = async (x, y, id, owner) => {
          const [result] = await Promise.all([
            frame((f) =>
              f.inventory?.some(
                (g) => g.id === id && (g.pack_id ?? "") === owner,
              ),
            ),
            page.touchscreen.tap(x, y),
          ]);
          await page.waitForTimeout(360);
          return result;
        };
        await transfer(910, 595, drop, "alden");
        await page.touchscreen.tap(412, 615);
        await shot("review-kit");
        await page.touchscreen.tap(870, 553);
        await shot("cancel-kit");
        await page.touchscreen.tap(412, 615);
        await shot("confirm-kit");
        const changed = await transfer(1090, 553, worn.id, "alden");
        assert(changed.inventory.some((g) => g.id === drop && g.equipped));
        await shot("kit-swapped");
        await page.touchscreen.tap(412, 615);
        await shot("reverse-kit");
        const reversed = await transfer(1090, 553, drop, "alden");
        assert(reversed.inventory.some((g) => g.id === worn.id && g.equipped));
        await page.touchscreen.tap(135, 295);
        await shot("packed-upgrade");
        await transfer(910, 595, drop, "");
      }
      await page.keyboard.press("Escape");
    }
    if (fitting) {
      const item = wolf.items[0];
      const actions = [];
      let delay = 480;
      await page.route("**/step?*", async (route) => {
        const action = route.request().postDataJSON()?.action ?? "";
        if (/^(equip|outfit):/.test(action)) {
          actions.push(action);
          if (delay) await new Promise((resolve) => setTimeout(resolve, delay));
        }
        await route.continue();
      });
      const twice = async (x, y, verb) => {
        actions.length = 0;
        await page.touchscreen.tap(x, y);
        await page.waitForTimeout(delay ? 85 : 210);
        await page.touchscreen.tap(x, y);
        await frame(() => actions.length > 0);
        const latest = await frame(() => true);
        const command = "outfit:alden:" + verb + ":" + item.id;
        console.log(verb, actions, latest.party[0].armor);
        assert.deepEqual(actions, [command]);
        assert.notEqual(latest.message, "That item is unavailable.");
        return latest.party[0].armor;
      };
      await page.keyboard.press("b");
      await shot("bag");
      const armor = await twice(870, 615, "wear");
      assert(armor > start.party[0].armor);
      await shot("twice");
      const panelTitle = () =>
        page.screenshot({ clip: { x: 750, y: 135, width: 156, height: 28 } });
      const filters = await panelTitle();
      actions.length = 0;
      await page.touchscreen.tap(910, 655);
      await shot("capacity");
      assert(!(await panelTitle()).equals(filters));
      await page.keyboard.press("Escape");
      await shot("items");
      assert((await panelTitle()).equals(filters));
      await page.setViewportSize(portrait);
      await page.waitForTimeout(650);
      await page.touchscreen.tap(305, 947);
      await shot("portrait-capacity");
      await page.touchscreen.tap(305, 947);
      await shot("portrait-items");
      await page.setViewportSize(landscape);
      await page.waitForTimeout(650);
      assert((await panelTitle()).equals(filters));
      assert.deepEqual(actions, []);
      await page.touchscreen.tap(1110, 615);
      await shot("wearer");
      const surface = await context.newCDPSession(page);
      const fingers = async (type, xs) => {
        await surface.send("Input.dispatchTouchEvent", {
          type,
          touchPoints: xs.map((x, id) => ({ x, y: 361, id })),
        });
        await page.waitForTimeout(90);
      };
      const zoom = () =>
        page.screenshot({ clip: { x: 492, y: 606, width: 90, height: 24 } });
      const full = await zoom();
      await fingers("touchStart", [365]);
      await fingers("touchStart", [365, 455]);
      await fingers("touchMove", [312, 508]);
      await fingers("touchEnd", []);
      await shot("pinched");
      assert(!full.equals(await zoom()), "Spread did not zoom in");
      await fingers("touchStart", [312]);
      await fingers("touchStart", [312, 508]);
      await fingers("touchMove", [365, 455]);
      await fingers("touchEnd", []);
      await shot("restored");
      assert(full.equals(await zoom()), "Pinch did not restore full view");
      await surface.detach();
      assert.equal(await twice(1095, 470, "remove"), start.party[0].armor);
      await shot("removed");
      delay = 0;
      assert.equal(await twice(1095, 470, "wear"), armor);
      await shot("reworn");
      await page.keyboard.press("Escape");
      await page.waitForTimeout(300);
    }
    if (process.argv.includes("--handoff")) {
      assert.equal(one.leader, 0);
      const [changed] = await Promise.all([
        frame((f) => f.leader === 1),
        page.keyboard.press("F2"),
      ]);
      assert.equal(changed.gold, one.gold);
      assert.deepEqual(
        changed.loot.map((pile) => pile.id),
        [bat.id],
      );
      assert(!changed.loot_receipt);
      await shot("handoff");
    }
    if (process.argv.includes("--consecutive")) {
      const [both] = await Promise.all([
        frame((f) => !f.loot?.length && f.loot_receipt?.length),
        page.keyboard.press(lootKey),
      ]);
      assert.equal(both.gold, one.gold + bat.gold);
      assert.deepEqual(both.loot_receipt, ["+" + bat.gold + " gold"]);
      await shot("combined");
    }
    await page.waitForTimeout(4500);
    await shot("cleared");
    if (audio) assert((await peak("After pickup")) < 0.0001);
    const consecutive = process.argv.includes("--consecutive");
    const still = await frame(
      (f) => (f.loot?.length ?? 0) === (consecutive ? 0 : 1),
    );
    assert(!still.loot_receipt);
    assert.equal(still.gold, one.gold + (consecutive ? bat.gold : 0));
    const resumed = await restart();
    if (fitting) {
      const worn = resumed.inventory.find((i) => i.id === wolf.items[0].id);
      assert(worn?.equipped && worn.owner_id === "alden");
    }
    assert.equal(resumed.gold, still.gold);
    assert.equal(resumed.auto_loot, true);
    assert(!resumed.loot_receipt);
    assert.deepEqual(
      (resumed.loot ?? []).map((pile) => pile.id),
      (still.loot ?? []).map((pile) => pile.id),
    );
    await shot("reconnected");
    if (reviewGear) {
      assert.equal(resumed.last_loot_gear, one.last_loot_gear);
      await page.keyboard.press("b");
      await shot("bag-return");
      await page.touchscreen.tap(1190, 669);
      await shot("review");
      const replay = await openGear("view-replay");
      assert(replay.equals(featured), "Last loot opened different gear");
      await page.keyboard.press("Escape");
      const after = await restart();
      assert.equal(after.gold, one.gold);
      assert.deepEqual(after.inventory, resumed.inventory);
      assert(!after.loot_receipt);
    }
    assert.deepEqual(errors, []);
    console.log("PASS · One click collected only the selected drop.");
  } else if (rebound || process.argv.includes("--quick")) {
    const [wolf, bat] = start.loot;
    assert(wolf.near && bat.near && wolf.items.length === 1);
    if (rebound) {
      await shot("rebound-field");
      const [cast] = await Promise.all([
        page.waitForRequest(
          (r) =>
            r.url().startsWith(base + "/step?") &&
            r.postDataJSON().action === start.skills[0].id,
          { timeout: 5000 },
        ),
        page.keyboard.press("y"),
      ]);
      assert.equal(cast.postDataJSON().action, start.skills[0].id);
      const untouched = await frame(() => true);
      assert.deepEqual(untouched.loot, start.loot);
      assert.equal(untouched.gold, start.gold);
    }
    await page.keyboard.press(lootKey);
    await shot("inspect-wolf");
    await page.keyboard.press(lootKey);
    await shot("inspect-bat");
    const [single] = await Promise.all([
      frame((f) => f.loot?.length === 1),
      page.keyboard.press("Shift+" + lootKey),
    ]);
    assert.equal(single.loot[0].id, wolf.id);
    assert.equal(single.gold, start.gold + bat.gold);
    assert.equal(single.auto_loot, false);
    await shot("bat-only");
    await page.keyboard.down("Shift");
    const [both] = await Promise.all([
      frame((f) => !f.loot?.length),
      page.mouse.click(717, 385, { button: "right" }),
    ]);
    await page.keyboard.up("Shift");
    assert.equal(both.gold, single.gold + wolf.gold);
    assert.equal(both.auto_loot, false);
    assert.equal(
      both.inventory.filter((item) => item.id === wolf.items[0].id).length,
      1,
    );
    await shot("quick-pickup");
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Shift+" + lootKey + " and Shift-click each took one pile.",
    );
  } else {
    assert.equal(start.loot.length, 2);
    assert(start.loot.every((p) => p.near && p.gold > 0));
    const first = start.loot.find((p) => p.items?.length);
    assert.equal(first.items.length, 1);
    const other = start.loot.find((p) => p.id !== first.id);
    const gear = first.items[0];
    if (charm) {
      assert.equal(gear.slot, "charm");
      assert.equal(gear.change.loss, "Ally heal up to 6 HP on dodge");
      assert(gear.change.power > 0 || gear.change.armor > 0);
    }
    if (swap) {
      const worn = start.inventory.find(
        (item) =>
          item.equipped && item.slot === gear.slot && item.role === gear.role,
      );
      assert.equal(gear.loot_replaces, worn.name);
      assert.equal(gear.change.loss, "Weirguard 2pc");
      assert.equal(gear.change.gain, "Crag 2pc");
      assert.match(gear.set_summary, /^1 worn/);
    }
    if (process.argv.includes("--armor")) {
      assert(!gear.loot_replaces);
      assert(gear.change.armor > 0);
      assert.match(gear.change.protection, /absorbed|armor to next point/);
    }
    if (process.argv.includes("--long-name"))
      assert.match(gear.name, /Tidekeepers$/);
    const copies = (f) =>
      f.inventory.filter((item) => item.id === gear.id).length;
    assert.equal(copies(start), 0);
    await shot("desktop-piles");
    if (process.argv.includes("--click")) await page.mouse.click(717, 385);
    else await page.keyboard.press("y");
    await shot("desktop-loot");
    if (process.argv.includes("--cycle")) {
      await page.keyboard.press("y");
      await shot("next-pile");
      await page.keyboard.press("y");
      await shot("first-again");
      const unchanged = await frame(() => true);
      assert.equal(unchanged.gold, start.gold);
      assert.deepEqual(unchanged.loot, start.loot);
    }

    const gold = await choose(205, 101, (f) => f.gold > start.gold);
    assert.equal(gold.gold, start.gold + first.gold);
    assert.equal(gold.loot.length, 2);
    const left = gold.loot.find((p) => p.id === first.id);
    assert.equal(left.gold, 0);
    assert.equal(left.items[0].id, gear.id);
    await shot("desktop-gear");
    const inspect = process.argv.includes("--inspect");
    if (inspect) {
      assert(gear.requirement || (gear.loot_wearer && gear.change));
      await page.mouse.move(580, 260);
      await page.waitForTimeout(850);
      await shot("desktop-hint");
      await choose(356, 100, (f) => f.loot.length === 2);
      await shot("desktop-inspect");
      await page.keyboard.press("Escape");
      await shot("desktop-back");
      const still = await frame(() => true);
      assert.deepEqual(still.loot, gold.loot);
      assert.equal(still.gold, gold.gold);
    }
    if (process.argv.includes("--return")) {
      await page.keyboard.press("Escape");
      await shot("closed");
      await page.keyboard.down("e");
      try {
        await frame((f) => f.loot.length === 2 && f.loot.every((p) => !p.near));
      } finally {
        await page.keyboard.up("e");
      }
      await shot("away");
      const resumed = await restart();
      assert.equal(resumed.gold, gold.gold);
      assert.equal(copies(resumed), 0);
      const remaining = resumed.loot.find((p) => p.id === first.id);
      assert(remaining && !remaining.near);
      assert.equal(remaining.gold, 0);
      // Distant piles omit transient comparison fields. Verify the complete
      // projected item once it is reachable again, without rerolling.
      assert.equal(remaining.items[0].id, gear.id);
      assert.equal(remaining.items[0].change, undefined);
      await frame((f) => f.loot.some((p) => p.id === first.id));
      await page.keyboard.press("y");
      const near = await frame((f) =>
        f.loot.some((p) => p.id === first.id && p.near),
      );
      assert.deepEqual(
        near.loot.find((p) => p.id === first.id).items,
        left.items,
      );
      await shot("reopened");
    }

    await page.setViewportSize(portrait);
    await shot("portrait-gear");
    if (process.argv.includes("--cycle")) {
      for (const name of ["portrait-next", "portrait-back"]) {
        await choose(179, 352, (f) => f.loot.length === 2);
        await shot(name);
      }
    }
    if (inspect) {
      await choose(356, 100, (f) => f.loot.length === 2);
      await shot("portrait-inspect");
      await choose(98, 352, (f) => f.loot.length === 2);
      await shot("portrait-list");
      await choose(356, 100, (f) => f.loot.length === 2);
      await shot("portrait-review");
    }
    const taken = await choose(
      inspect ? 310 : 205,
      inspect ? 352 : 101,
      (f) => f.loot?.length === 1,
    );
    assert.equal(taken.gold, gold.gold);
    assert.equal(taken.loot[0].id, other.id);
    assert.equal(copies(taken), 1);
    const received = taken.inventory.find((item) => item.id === gear.id);
    for (const key of ["name", "form", "power", "armor", "rarity", "level"]) {
      assert.equal(received[key], gear[key], key);
    }
    if (inspect) {
      assert(!received.loot_replaces);
      for (const key of ["combat_effect", "modifiers", "set_summary"])
        assert.equal(received[key], gear[key], key);
      assert.deepEqual(received.change, gear.change);
      assert.equal(received.requirement, gear.requirement);
    }
    await shot("portrait-collected");

    await page.keyboard.press("y");
    const beside = await frame((f) =>
      f.loot.some((p) => p.id === other.id && p.near),
    );
    assert.deepEqual(beside.loot, [{ ...taken.loot[0], near: true }]);
    assert.equal(beside.gold, taken.gold);
    await shot("portrait-second");
    const enabled = await choose(95, 352, (f) => f.auto_loot);
    assert.deepEqual(enabled.loot, beside.loot);
    assert.equal(enabled.gold, taken.gold);
    await page.keyboard.press("Escape");
    await shot("portrait-waiting");
    const [automatic] = await Promise.all([
      frame((f) => f.auto_loot && !f.loot?.length && f.loot_receipt?.length),
      page.keyboard.press("y"),
    ]);
    assert.equal(automatic.gold, gold.gold + other.gold);
    await shot("portrait-auto");

    const restored = await restart();
    assert.equal(restored.auto_loot, true);
    assert.equal(restored.gold, automatic.gold);
    assert(!restored.loot?.length);
    assert.equal(copies(restored), 1);
    await shot("desktop-restored");
    await page.keyboard.press("b");
    await shot("desktop-bag");
    await Promise.all([
      frame((f) => f.auto_loot === false),
      page.mouse.click(798, 99),
    ]);
    await shot("desktop-disabled");
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Gold, equipment and auto-loot survived a server restart.",
    );
  }
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  server?.kill();
  await closeProofBrowser(context, dir);
}

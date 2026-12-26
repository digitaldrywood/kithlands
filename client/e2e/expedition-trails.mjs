// Run with FIELD_PORT and optional --touch or --lesson. Exercise a map walk and a
// separate trip to the hidden chest, with no position overrides.
import { chromium } from "@playwright/test";
import { execFileSync, spawn } from "node:child_process";
import { createInterface } from "node:readline";
import { copyFileSync, mkdtempSync, readFileSync } from "node:fs";
import assert from "node:assert/strict";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const root = fileURLToPath(new URL("../../", import.meta.url));
const build = join(root, "client/tmp", "expedition-" + port);

const touch = process.argv.includes("--touch");
const hero =
  process.argv.slice(3).find((s) => !s.startsWith("--")) ??
  (touch ? "alden" : "sol");
if (touch)
  assert(["alden", "brin"].includes(hero), "Touch routes cover Alden and Brin");
const roster = JSON.parse(readFileSync(join(root, "shared/field_roster.json")));
const skill = roster.find((h) => h.id === hero)?.trait;
assert(skill, "Supply a founder ID");
const dir = mkdtempSync(join(root, "client/tmp", hero + "-trail-"));
console.log(dir);
const ferry = process.argv.find((arg) => arg.startsWith("--ferry="))?.slice(8);
const save = join(dir, "passage.json");
const pedestal = process.argv.includes("--pedestal");
if (pedestal) {
  assert(process.env.KITHLANDS_PEDESTAL_SAVES && !touch && !ferry);
  copyFileSync(
    join(process.env.KITHLANDS_PEDESTAL_SAVES, hero + ".json"),
    save,
  );
}
const gallery = process.argv
  .find((arg) => arg.startsWith("--gallery="))
  ?.slice(10);
if (gallery) {
  assert(["cave", "mine", "vault"].includes(gallery) && !touch && !ferry);
  execFileSync(
    "go",
    [
      "test",
      "./cmd/mill_preview",
      "-run",
      "^TestFarRoadsExitFixture$",
      "-count=1",
    ],
    {
      cwd: join(root, "server"),
      env: {
        ...process.env,
        KITHLANDS_EXIT_FIXTURE: save,
        KITHLANDS_EXIT_SITE: gallery + "_inscription",
      },
    },
  );
}
if (ferry) {
  assert(["closed", "stitched", "hunt", "shore", "open"].includes(ferry));
  assert(
    process.env.KITHLANDS_FERRY_FIXTURES,
    "Run TestSoloFerryJourney with KITHLANDS_FERRY_FIXTURES first",
  );
  copyFileSync(
    join(process.env.KITHLANDS_FERRY_FIXTURES, ferry + ".json"),
    save,
  );
}
const server = spawn(
  join(build, "field"),
  [
    "-port",
    "0",
    "-report-port",
    "-field",
    "-create",
    ...(pedestal || ferry || gallery ? ["-save", save] : []),
    "-shared",
    join(root, "shared"),
    "-web",
    join(build, "web"),
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let context;
async function run() {
  const lines = createInterface({ input: server.stdout });
  const bound = Number((await lines[Symbol.asyncIterator]().next()).value);
  assert(bound > 0);
  const base = "http://127.0.0.1:" + bound;
  const step = async (command) => {
    const response = await fetch(base + "/step?slot=1", {
      method: "POST",
      body: JSON.stringify(command),
    });
    assert(response.ok);
    return response.json();
  };
  const first = await step({
    ...(pedestal || ferry || gallery
      ? {}
      : { action: "create:" + hero + ":" + skill }),
    init: true,
  });
  if (!pedestal && !ferry && !gallery) assert.equal(first.story.id, hero);
  await step({ action: "guide:seen" });
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    headless: true,
    hasTouch: touch,
    viewport: touch
      ? { width: 720, height: 1280 }
      : { width: 1280, height: 720 },
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = context.pages()[0];
  const errors = [];
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      errors.push(m.text().slice(0, 240));
  });
  page.on("pageerror", (e) => errors.push(e.message));
  const frame = async (predicate) => {
    const r = await page.waitForResponse(
      async (r) =>
        r.ok() && r.url().includes("/step?") && predicate(await r.json()),
      { timeout: 65000 },
    );
    return r.json();
  };
  const press = ([x, y]) =>
    touch ? page.touchscreen.tap(x, y) : page.mouse.click(x, y);
  const shot = async (name) => {
    await page.waitForTimeout(440);
    await page.screenshot({ path: join(dir, name + ".png") });
  };
  const chart = async (name) => {
    if (touch) await press([586, 61]);
    else await page.keyboard.press("m");
    await shot(name);
  };
  if (pedestal) {
    const id = "legacy_" + hero + "_1";
    const rear = first.world.sites.find((s) => s.id === id);
    assert(rear.handle);
    await page.goto(base + "/");
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 90000 });
    const stopped = await frame((f) => f.nearby?.some((s) => s.id === id));
    const leader = stopped.party[stopped.leader];
    assert(
      Math.hypot(leader.x - rear.handle.x, leader.z - rear.handle.z) > 2.3,
    );
    await shot("recovered");
    await step({ go: true, x: rear.handle.x, z: rear.handle.z });
    await page.waitForTimeout(900);
    const after = await frame((f) => !f.path?.length);
    const next = after.party[after.leader];
    assert(Math.hypot(next.x - rear.handle.x, next.z - rear.handle.z) > 2.3);
    assert(after.nearby.some((s) => s.id === id));
    await shot("blocked");
    await page.keyboard.press("h");
    await shot("hidden");
    if (hero === "brin") {
      const activated = frame((f) => f.legacy.values[1] === 1);
      await press([589, 264]);
      await activated;
      await shot("hidden-chain");
    }
    await page.keyboard.press("h");
    await shot(hero === "brin" ? "chain" : "restored");
    assert.deepEqual(errors, []);
    console.log("PASS", hero, after.legacy);
    return;
  }
  if (gallery) {
    const inscription = gallery + "_inscription";
    const id = gallery + "_hoard";
    const chest = first.world.sites.find((s) => s.id === id);
    assert(chest && !first.available.includes(id));
    await page.goto(base + "/");
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 90000 });
    await frame((f) => f.nearby?.[0]?.id === inscription);
    await shot("inscription");
    const unlocked = frame((f) => f.available.includes(id));
    await page.keyboard.press("f");
    await unlocked;
    await shot("directions");
    await step({ go: true, x: chest.x, z: chest.z });
    await frame(
      (f) => f.path?.length && Math.abs(f.party[f.leader].x - chest.x) < 8,
    );
    await shot("bend");
    await frame((f) => !f.path?.length && f.nearby?.[0]?.id === id);
    await shot("hoard");
    const opened = frame(
      (f) => !f.available.includes(id) && f.loot_receipt?.length === 2,
    );
    await page.keyboard.press("f");
    const received = await opened;
    await shot("receipt");
    assert.deepEqual(errors, []);
    console.log("PASS", gallery, received.loot_receipt);
    return;
  }
  if (ferry) {
    const open = ferry === "open";
    if (open) assert(first.open_ferries.includes("weir_boat"));
    else if (ferry === "hunt" || ferry === "shore") {
      const lead = first.ferry_leads.passage_roosts;
      assert.equal(lead.id, "ferry_roost");
      assert.match(lead.bank_route.bridge, /Ravenglass Bridge/);
      assert.match(lead.bank_route.shore, /shore/);
      assert(lead.bank_route.via.length >= 2);
      assert.match(lead.preview, /Lv 4 .*0\/2/);
    } else assert.equal(first.ferry_leads.passage_roosts.id, "farmer");
    if (!open)
      assert.equal(
        first.quests.some((q) => q.id === "cloth" && q.done),
        ferry !== "closed",
      );
    await page.goto(base + "/");
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 90000 });
    await frame(
      (f) => f.party?.length === 1 && f.available.includes("weir_boat"),
    );
    await page.waitForTimeout(900);
    await shot("landing");
    await chart("map");
    const moves = [];
    page.on("request", (request) => {
      if (!request.url().includes("/step?") || !request.postData()) return;
      const cmd = request.postDataJSON();
      if (cmd.go || cmd.action?.startsWith("use:")) moves.push(cmd);
    });
    const desktop = {
      closed: [565, 381],
      stitched: [549, 407],
      hunt: [565, 381],
      shore: [549, 407],
      open: [528, 407],
    };
    const [x, y] = desktop[ferry];
    const marker = touch ? [x - 171, y + 123] : [x, y];
    const clip = {
      x: marker[0] - 105,
      y: marker[1] + (ferry === "stitched" ? 30 : -103),
      width: 210,
      height: 58,
    };
    const before = await page.screenshot({ clip });
    if (touch) await press(marker);
    else await page.mouse.move(...marker);
    await shot("details");
    assert(
      !before.equals(await page.screenshot({ clip })),
      "Ferry details did not appear",
    );
    assert.deepEqual(moves, [], "Reading a ferry pin moved the party");
    assert.deepEqual(errors, []);
    console.log("PASS", ferry);
    return;
  }
  const box = "relic_" + hero;
  const { origins, areas, sites } = first.world;
  const home = origins.find((s) => s.id === hero);
  const gate = areas.findIndex((a) => a.story === hero && a.trail_label);
  const approach = areas[gate - 2];
  const chest = sites.find((s) => s.id === box);
  // Pin the test to 1280x720 or 720x1280 and check the real movement request.
  // The final click lands beside the chest, outside direct interaction range of the trail.
  const unit = (touch ? 599.46 : 656) / home.d;
  const trail = [
    (touch ? 360 : 530) + (approach.x - home.x) * unit,
    (touch ? 485 : 360) + (approach.z - home.z) * unit,
  ];
  const end = touch
    ? [hero === "brin" ? 234 : 486, 238]
    : hero === "sol"
      ? [654, 645]
      : [
          530 + (chest.x - home.x) * unit,
          360 + (chest.z - home.z + 1.4) * unit,
        ];
  const branch = "byway_" + hero;
  const node = "upland_" + hero;
  await page.goto(base + "/");
  await page.locator("#arrival").waitFor({ state: "detached", timeout: 90000 });
  const start = await frame(
    (f) => f.party?.length === 1 && f.available.includes(box),
  );
  await page.waitForTimeout(900);
  const mapCloseIcon = () =>
    page.screenshot({
      clip: touch
        ? { x: 652, y: 128, width: 24, height: 26 }
        : { x: 1101, y: 39, width: 20, height: 20 },
    });
  await chart("unexplored");
  const mapIcon = await mapCloseIcon();
  const moves = [];
  const captureMove = (request) => {
    if (!request.url().includes("/step?") || !request.postData()) return;
    const command = request.postDataJSON();
    if (command.go || command.action?.startsWith("use:")) moves.push(command);
  };
  page.on("request", captureMove);
  if (process.argv.includes("--inspect-map")) {
    assert(touch && hero === "alden");
    const header = () =>
      page.screenshot({ clip: { x: 168, y: 148, width: 384, height: 28 } });
    const original = await header();
    await press([280, 500]);
    await shot("warden");
    const warden = await header();
    await press([221, 441]);
    await shot("oven");
    assert(!warden.equals(original), "The quest marker had no details");
    assert(!warden.equals(await header()), "The workshop kept the quest label");
    assert.deepEqual(moves, []);
    assert.deepEqual(errors, []);
    return;
  }
  await press(trail);
  await shot("fog-click");
  await frame(() => true);
  page.off("request", captureMove);
  assert.deepEqual(moves, [], "An undiscovered trail accepted a click");
  if (touch) await press([665, 142]);
  else await page.keyboard.press("m");

  const fight = async (state) => {
    let engaged = "";
    while (state.combat && state.party[0].hp > 0) {
      if (state.target && engaged !== state.target) {
        engaged = state.target;
        await step({ action: "engage:" + engaged });
      }
      const slot = state.skills.findIndex(
        (s) => s.basic && s.learned && !s.locked && !s.remaining,
      );
      if (slot >= 0) await page.keyboard.press(String(slot + 1));
      await page.waitForTimeout(340);
      state = await frame(() => true);
    }
    assert(state.party[0].hp > 0, "Fell while scouting the trail");
  };
  const scout = async ({ x, z }) => {
    for (let attempt = 0; attempt < 3; attempt++) {
      await step({ go: true, x, z });
      const state = await frame(
        (f) =>
          f.combat ||
          (!f.path?.length &&
            Math.hypot(f.party[0].x - x, f.party[0].z - z) < 0.4),
      );
      if (!state.combat) return state;
      await fight(state);
    }
    assert.fail("Could not scout the trail");
  };
  const lookout = areas.slice(gate + 1).find((area) => {
    const distance = Math.hypot(area.x - chest.x, area.z - chest.z);
    return (
      area.story === hero &&
      area.name === areas[gate].name &&
      distance >= 11 &&
      distance <= 14
    );
  });
  assert(lookout, "Need a trail stop outside chest discovery distance");
  await scout(approach);
  const explored = await scout(lookout);
  assert(explored.survey_rev > start.survey_rev, "Exploration did not advance");
  assert(explored.available.includes(box));
  await chart("map");
  const [request] = await Promise.all([
    page.waitForRequest(
      (r) => r.url().includes("/step?") && r.postData() && r.postDataJSON().go,
      { timeout: 5000 },
    ),
    press(trail),
  ]);
  const cmd = request.postDataJSON();
  console.log("trail", cmd.x, cmd.z);
  assert(!cmd.action);
  assert(Math.hypot(cmd.x - approach.x, cmd.z - approach.z) < 0.5);
  const dist = (f) => Math.hypot(f.party[0].x - cmd.x, f.party[0].z - cmd.z);
  await frame((f) => f.path?.length > 0);
  await chart("route");
  if (touch) await press([665, 142]);
  else await page.keyboard.press("m");
  let arrived = await frame(
    (f) => f.combat || (dist(f) < 0.4 && !f.path?.length),
  );
  if (arrived.combat) {
    await shot("combat");
    await fight(arrived);
    await chart("resume");
    await press(trail);
    arrived = await frame((f) => dist(f) < 0.4 && !f.path?.length);
  }
  assert.equal(arrived.gold, start.gold);
  for (const id of [box, branch, node])
    assert(arrived.available.includes(id), id);
  await shot("trail");
  await chart("explore");
  await press(end);
  const near = await frame((f) => f.nearby?.[0]?.id === box);
  assert.equal(near.gold, start.gold);
  await shot("chest");
  if (touch) await press([560, 1016]);
  else await page.keyboard.press("f");
  const receipt = await frame(
    (f) => f.gold === start.gold + 18 && !f.available.includes(box),
  );
  const openings = receipt.events.filter((e) => e.kind === "unseal");
  assert.equal(openings.length, 1);
  assert.equal(openings[0].target, box);
  assert.equal(openings[0].actor, near.party[near.leader].id);
  assert.equal(receipt.loot_receipt[0], "+18 gold");
  assert(receipt.loot_receipt[1]?.length);
  assert(receipt.message.includes(receipt.loot_receipt[1]));
  console.log("loot", receipt.loot_receipt);
  await shot("reach");
  await shot("reward");
  if (process.argv.includes("--cover-receipt")) {
    await chart("reward-covered");
    assert((await mapCloseIcon()).equals(mapIcon));
    await page.waitForTimeout(4900);
    if (touch) await press([664, 142]);
    else await page.keyboard.press("m");
    await shot("reward-resumed");
    assert(!(await frame(() => true)).loot_receipt);
  }
  if (receipt.loot_receipt.length > 4) {
    await page.waitForTimeout(4300);
    await shot("reward-next");
  }
  if (process.argv.includes("--review-loot")) {
    await page.waitForTimeout(5200);
    await page.keyboard.press("b");
    await shot("loot-bags");
    await press(touch ? [610, 1228] : [1190, 680]);
    await shot("loot-review");
    const reviewed = await frame(() => true);
    assert.equal(reviewed.gold, receipt.gold);
    assert(!reviewed.loot_receipt);
    await page.waitForTimeout(4400);
    await shot("loot-review-next");
  }
  if (process.argv.includes("--lesson")) {
    const lesson = receipt.recipes.find((r) => r.lesson_source);
    assert(lesson?.stocked && !lesson.can_make);
    const trade = (f) =>
      f.professions.find((t) => t.name === lesson.profession);
    const initial = trade(receipt);
    if (touch) {
      await press([475, 1200]);
      await shot("satchel");
      await press([546, 59]);
      await shot("menus");
      await press([114, 185]);
    } else await page.keyboard.press("k");
    await shot("recipe");
    if (!initial.learned) {
      assert(initial.editable && initial.primary);
      await press(touch ? [202, 1108] : [755, 578]);
      await shot("review");
      assert(!trade(await frame(() => true)).learned);
      const [trained] = await Promise.all([
        frame((f) => trade(f).learned),
        press(touch ? [202, 1108] : [755, 578]),
      ]);
      assert.deepEqual(trained.party[0].primaries, [initial.name]);
      await shot("learned");
      await press(touch ? [512, 1108] : [972, 579]);
      await shot("return");
    }
    const bench = sites.find((s) => s.id === receipt.workshop.bench);
    assert(bench);
    const previewService = async (name, before) => {
      page.on("request", captureMove);
      await press(touch ? [512, 1108] : [972, 579]);
      await shot(name);
      assert((await mapCloseIcon()).equals(mapIcon), name + " did not open");
      const preview = await frame(() => true);
      assert(!preview.path?.length);
      assert.equal(preview.pinned, before.pinned);
      assert.equal(preview.survey_rev, before.survey_rev);
      if (touch) await press([665, 142]);
      else await page.keyboard.press("Escape");
      await frame(() => true);
      page.off("request", captureMove);
      assert.deepEqual(moves, [], name + " started travel");
      assert(!(await mapCloseIcon()).equals(mapIcon), name + " stayed open");
    };
    await previewService("bench-map", receipt);
    const station = await scout(bench);
    assert.equal(station.nearby?.[0]?.id, bench.id);
    assert.equal(station.station, lesson.station);
    await Promise.all([
      page.waitForRequest(
        (r) =>
          r.url().includes("/step?") &&
          r.postDataJSON()?.action === "use:" + bench.id,
        { timeout: 6000 },
      ),
      touch ? press([560, 1016]) : page.keyboard.press("f"),
    ]);
    await shot("bench");
    const [made] = await Promise.all([
      frame((f) =>
        f.message?.includes(
          "+1 " + initial.name + " XP from " + lesson.lesson_source,
        ),
      ),
      page.waitForRequest(
        (r) =>
          r.url().includes("/step?") &&
          r.postDataJSON()?.action === "make:" + lesson.id,
        { timeout: 6000 },
      ),
      press(touch ? [362, 1108] : [860, 578]),
    ]);
    assert(
      trade(made).xp > trade(station).xp ||
        trade(made).level > trade(station).level,
    );
    assert.equal(made.gold, receipt.gold);
    console.log("crafted", made.message);
    await shot("crafted");
    if (
      !made.nearby.some((site) => site.id === made.workshop.shop) &&
      !made.recipes.find((recipe) => recipe.id === lesson.id).stocked &&
      Object.keys(lesson.needs).every((id) => made.workshop.prices[id])
    ) {
      await previewService("merchant-map", made);
    }
  } else if (hero === "sol") {
    // The last map destination was directly above Recall on the hotbar.
    // A real movement inside that button should now reveal the skill.
    await page.mouse.move(660, 650, { steps: 3 });
    await shot("hover");
    await page.mouse.move(855, 445);
    await shot("leave");
  }
  if (!process.argv.includes("--lesson")) await chart("after");
  assert.deepEqual(errors, []);
  console.log("PASS", hero);
}
try {
  await run();
} catch (err) {
  await context
    ?.pages()[0]
    ?.screenshot({ path: join(dir, "failure.png") })
    .catch(() => {});
  console.error("Trail check failed", err);
  throw err;
} finally {
  await context
    ?.pages()[0]
    ?.goto("about:blank")
    .catch(() => {});
  server.kill();
  await closeProofBrowser(context, dir);
}

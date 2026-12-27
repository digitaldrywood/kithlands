// Use a build-only export. This test never contacts an existing company server.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import { meter, checkAudio } from "./expedition-audio.mjs";
import { chromium } from "@playwright/test";
import { execFileSync, spawn } from "node:child_process";
import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { once } from "node:events";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(
  Number.isInteger(port) && port >= 1024 && port <= 65535,
  "Provide the build's FIELD_PORT",
);
const build = join(root, "client/tmp", "expedition-" + port);
const dir = mkdtempSync(join(root, "client/tmp/party-orders-"));
console.log(dir);
const save = join(dir, "fixture.json");
const trainer = process.argv
  .find((arg) => arg.startsWith("--trainer="))
  ?.slice(10);
const instructor = process.argv.includes("--instructor");
const mountedCrossing = instructor && process.argv.includes("--mounted");
const recruit = process.argv.includes("--recruit");
const reserve = process.argv.includes("--reserve");
const supplies = process.argv.includes("--bag-supplies");
const tight = process.argv.includes("--tight");
const helmet = process.argv.includes("--helmet");
const laurel = process.argv.includes("--laurel");
const workshop =
  tight || reserve || helmet || laurel || process.argv.includes("--workshop");
const garden = process.argv.includes("--garden");
const hintAudit = process.argv.includes("--hint-audit");
const phoneProfiles = process.argv.includes("--phone-profiles");
execFileSync("go", ["test", ".", "-run", "^TestPartyFixture$", "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    KITHLANDS_PARTY_FIXTURE: save,
    KITHLANDS_TRAINER_FIXTURE: trainer ?? "",
    KITHLANDS_TRAINED_GUARD: process.argv.includes("--trained-guard")
      ? "1"
      : "0",
    KITHLANDS_ROUND_FIXTURE: instructor ? "1" : "0",
    KITHLANDS_RECRUIT_FIXTURE: recruit ? "brin" : "",
    KITHLANDS_PACK_FIXTURE: supplies
      ? "supplies"
      : tight
        ? "tight"
        : workshop
          ? "1"
          : "0",
  },
  stdio: "inherit",
});
if (mountedCrossing) {
  const fixture = JSON.parse(readFileSync(save, "utf8"));
  fixture.marks = { ...fixture.marks, "mount:alden": 1 };
  writeFileSync(save, JSON.stringify(fixture));
}
if (workshop) {
  const fixture = JSON.parse(readFileSync(save, "utf8"));
  fixture.rested_at = Math.floor(Date.now() / 1000) - 86400;
  fixture.Progress.Crops = 7;
  fixture.Progress.Herbs = 5;
  fixture.Goods = { ...fixture.Goods, iron: 9 };
  if (helmet || laurel) {
    const hero = fixture.Lineup[0];
    assert.equal(hero, "alden");
    if (fixture.founder === hero) fixture.founder_headwear = "laurel";
    else
      fixture.styles = {
        ...fixture.styles,
        [hero]: { look: "", hat: "laurel" },
      };
    if (helmet) {
      const item = fixture.Equipment[0];
      assert.equal(item.slot, "head");
      item.equipped = true;
      item.owner_id = hero;
    }
  }
  if (reserve) {
    // Two compatible tanks, only one in the active party. Leave a single
    // loose helmet so we can see which pack won after a save and reload.
    const world = JSON.parse(
      readFileSync(join(root, "shared", "field_world.json"), "utf8"),
    );
    const storage = JSON.parse(
      readFileSync(join(root, "shared", "field_storage.json"), "utf8"),
    );
    const vault = world.sites.find((site) =>
      storage.vault_sites.includes(site.id),
    );
    assert(vault);
    const leader = fixture.Members[fixture.Leader];
    const dx = vault.x - leader.x;
    const dz = vault.z - leader.z;
    for (const member of fixture.Members) {
      member.x += dx;
      member.z += dz;
    }
    fixture.Unlocked.brin = true;
    fixture.pack_filters = { brin: "armor" };
    fixture.Equipment = fixture.Equipment.slice(0, 1);
  }
  writeFileSync(save, JSON.stringify(fixture));
}
const recovery = process.argv.includes("--settings-recovery");
const preferences = save + ".preferences.json";
const truncated = '{"Music":';
if (recovery) writeFileSync(preferences, truncated);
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
let context, page;
try {
  const lines = createInterface({ input: server.stdout });
  const [bound] = await Promise.race([
    once(lines, "line"),
    once(server, "exit").then(() => {
      throw Error("Preview exited during startup");
    }),
  ]);
  assert(Number(bound) > 0);
  const errors = [];
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: phoneProfiles
      ? { width: 390, height: 844 }
      : { width: 1280, height: 720 },
    headless: !process.argv.includes("--headed"),
    hasTouch: !hintAudit && !process.argv.includes("--mouse"),
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = await context.newPage();
  if (process.argv.includes("--audio")) await meter(page);
  page.on("requestfailed", (request) =>
    console.log(
      "Request failed",
      new URL(request.url()).pathname,
      request.failure()?.errorText,
    ),
  );
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (msg) => {
    // Chrome reports the deliberate failed read even though Godot handles it.
    if (
      recovery &&
      msg.location().url.endsWith("/preferences") &&
      msg
        .text()
        .startsWith(
          "Failed to load resource: the server responded with a status of 503",
        )
    )
      return;
    if (msg.type() === "error" || msg.text().includes("SCRIPT ERROR"))
      errors.push(msg.text().slice(0, 240));
  });
  async function snapshot(ready = () => true, timeout = 15000) {
    const r = await page.waitForResponse(
      async (response) => {
        if (!response.url().includes("/step?") || !response.ok()) return false;
        const frame = await response.json();
        return (
          (trainer || recruit || supplies
            ? frame.party?.length > 0
            : frame.party?.length === 3) && ready(frame)
        );
      },
      { timeout },
    );
    return r.json();
  }
  async function shot(name) {
    // Allow the client to draw the latest authoritative frame.
    await snapshot();
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  }
  async function click(x, y) {
    await page.mouse.click(x, y);
    await snapshot();
  }
  const openPacks = () => click(115, 604);
  async function enter() {
    // A previous adventure can still send a step during navigation. Wait
    // for the new document before listening for its first inventory frame.
    await page.goto("http://127.0.0.1:" + bound + "/", { waitUntil: "commit" });
    if (trainer) {
      await page
        .locator("#arrival")
        .waitFor({ state: "detached", timeout: 120000 });
      return snapshot((frame) => frame.sky?.instructor, 60000);
    }
    const initial = supplies
      ? snapshot((f) => !!f.storage, 120000)
      : recruit
        ? snapshot((f) => !!f.roster?.length, 120000)
        : workshop || garden
          ? snapshot(
              (f) => (garden ? !!f.seeds?.length : !!f.inventory),
              120000,
            )
          : null;
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    if (recruit || supplies) {
      const frame = await initial;
      await shot("camp-" + frame.party.length);
      return frame;
    }
    const f = initial
      ? await initial
      : await snapshot((f) => f.party[2].tactic?.normal, 60000);
    await shot("camp-" + f.party[2].tactic.switch);
    return f;
  }
  async function reloadAdventure() {
    const list = page.waitForResponse(
      (r) => r.url().includes("list=1") && r.ok(),
    );
    await page.keyboard.press("F8");
    const slots = await (await list).json();
    assert.equal(slots.length, 9);
    await page.waitForTimeout(500);
    await page.screenshot({ path: join(dir, "adventures.png") });
    // The shelf drains the last step before listing saved adventures.
    // Keep the link paused until the new document owns it.
    return enter();
  }
  const failedRead = recovery
    ? page.waitForResponse("**/preferences", { timeout: 120000 })
    : null;
  const prepare = async (slot, action) => {
    const response = await fetch(
      `http://127.0.0.1:${bound}/step?slot=${slot}`,
      {
        method: "POST",
        body: JSON.stringify({ action }),
      },
    );
    assert(response.ok);
    return response.json();
  };
  if (hintAudit) {
    const founder = await prepare(2, "create:alden:cleave:Rowan");
    assert.equal(founder.story.id, "alden");
    const planted = await prepare(1, "seed:apple");
    assert(
      planted.channels.some((c) => c.id === "plot" && c.board && c.command),
    );
  }
  const start = await enter();
  if (failedRead) {
    const response = await failedRead;
    assert.equal(response.status(), 503);
    assert.deepEqual(response.request().postDataJSON(), {});
    assert.equal(readFileSync(preferences, "utf8"), truncated);
    // Repair the disposable file without restarting the game or its server.
    writeFileSync(
      preferences,
      JSON.stringify({ Music: 37, action_0: 1, action_1: 0, map_party: 0 }),
    );
  }
  if (process.argv.includes("--wardrobe")) {
    const wearing = (f) =>
      f.inventory?.find((g) => g.slot === "head" && g.equipped);
    assert(!wearing(start));
    await page.keyboard.press("c");
    await shot("character");
    await click(115, 183);
    await shot("head");
    await click(888, 541);
    await shot("try");
    assert(!wearing(await prepare(1, "")));
    const equipped = snapshot(wearing);
    await page.mouse.click(1095, 541);
    const piece = wearing(await equipped);
    await page.waitForTimeout(600);
    await shot("wear");
    await page.keyboard.press("b");
    await shot("bags");
    const remove = snapshot((f) => f.inventory && !wearing(f));
    await page.mouse.click(783, 176, { button: "right" });
    await remove;
    await shot("remove");
    await page.keyboard.press("k");
    await shot("craft");
    await page.keyboard.press("o");
    await shot("party");
    await page.keyboard.press("i");
    await shot("inspect");
    assert.deepEqual(errors, []);
    console.log("PASS · Preview, equip and remove", piece.name);
  } else if (trainer) {
    assert.equal(start.sky.place, trainer);
    assert(start.sky.instructor.can);
    await page.waitForTimeout(900);
    await shot("town");
    for (let i = 0; i < 3; i++) await page.mouse.wheel(0, 130);
    await page.waitForTimeout(1400);
    await shot("trainer");
    if (trainer === "fenn") {
      await click(744, 280);
      await page.waitForTimeout(600);
      await shot("lesson");
      const joining = snapshot((f) => f.sky?.instructor?.active);
      await page.mouse.click(340, 513);
      const joined = await joining;
      assert.equal(joined.sky.instructor.name, start.sky.instructor.name);
      assert.equal(joined.sky.instructor.trade, start.sky.instructor.trade);
      await shot("joined");
    }
    assert.deepEqual(errors, []);
  } else if (hintAudit) {
    const hover = async (name, x, y) => {
      await page.mouse.move(8, 8);
      await page.waitForTimeout(320);
      await page.mouse.move(x, y);
      await page.waitForTimeout(1100);
      await page.screenshot({ path: join(dir, name + ".png") });
      console.log(name);
      await page.mouse.move(8, 8);
      await page.waitForTimeout(200);
    };
    const close = async () => {
      await page.keyboard.press("Escape");
      await snapshot();
    };
    const openShelf = async () => {
      const list = page.waitForResponse(
        (r) => r.url().includes("list=1") && r.ok(),
      );
      await page.keyboard.press("F8");
      return (await list).json();
    };
    const cards = await openShelf();
    assert.equal(cards[1].name, "Rowan");
    assert(cards[1].recap.endsWith("…") && cards[1].objective);
    await hover("save-recap", 632, 206);
    await close();
    const extra = await prepare(7, "create:kest:chain:Wren");
    assert.equal(extra.story.id, "kest");
    const crowded = await openShelf();
    assert.equal(crowded[6].name, "Wren");
    assert.equal(crowded[1].recap, cards[1].recap);
    await hover("save-recap-compact", 632, 206);
    await close();
    await page.keyboard.press("F9");
    await hover("music-button", 703, 428);
    await hover("music-slider", 849, 428);
    await close();
    await page.keyboard.press("o");
    await snapshot();
    await click(886, 61);
    await hover("talent", 217, 199);
    await hover("talent-locked", 217, 264);
    await close();
    await page.keyboard.press("b");
    await snapshot();
    await click(1139, 46);
    await click(929, 145);
    await click(500, 183);
    await hover("garden-gate", 678, 313);
    await close();
    const after = await snapshot();
    assert.equal(after.party[0].name, start.party[0].name);
    assert.equal(after.gold, start.gold);
    assert.deepEqual(errors, []);
  } else if (supplies) {
    await page.keyboard.press("i");
    await shot("bench");
    await openPacks();
    const frame = await snapshot((f) => f.storage?.fitting === "alden");
    const { next, capacity } = frame.storage.packs.alden;
    assert.match(next.warning, /Cloth for the ferryman/);
    await shot("personal");
    await click(934, 258);
    await click(1142, 209);
    await shot("warning");
    await click(1070, 512);
    await shot("confirm");
    assert.equal((await snapshot()).storage.packs.alden.capacity, capacity);
    await click(1070, 512);
    await snapshot((f) => f.storage.packs.alden.capacity === next.capacity);
    await shot("expanded");
    assert.deepEqual(errors, []);
    console.log("PASS · Reviewed quest supplies before expanding a pack");
  } else if (phoneProfiles) {
    const [tank, damage, healer] = start.party;
    assert.equal(start.leader, 0);
    assert.equal(tank.role, "Tank");
    assert.equal(healer.role, "Healer");
    assert.equal(healer.tactic.switch, "preset");
    assert.deepEqual(tank.tactic.boss.moves, ["interrupt", "guard", "slash"]);
    const { width, height } = page.viewportSize();
    const scale = width / 610;
    const tap = async (x, y) => {
      await page.touchscreen.tap(
        Math.round(width / 2 + (x - 285) * scale),
        Math.round(height / 2 + (y - 468) * scale),
      );
      await snapshot();
    };
    const writes = [];
    page.on("request", (request) => {
      if (!request.url().includes("/step?")) return;
      const order = request.postDataJSON()?.order;
      if (order?.mode === "profile") writes.push([order.hero, order.slot]);
    });
    const saveProfile = async (member, slot, profile) => {
      const saved = snapshot(
        (frame) =>
          frame.party.find((m) => m.hero_id === member.hero_id)?.tactic
            .switch === "auto",
      );
      await tap(475, 894);
      const frame = await saved;
      const updated = frame.party.find((m) => m.hero_id === member.hero_id);
      assert.deepEqual(updated.tactic[slot], profile);
      assert.equal(updated.tactic.active, "normal");
      await shot("phone-saved-" + slot);
    };
    const normal = {
      ...healer.tactic.normal,
      target: "nearest",
      heal: healer.tactic.normal.heal + 5,
      cooldowns: "burst",
    };
    const boss = {
      ...tank.tactic.boss,
      heal: tank.tactic.boss.heal + 5,
      moves: ["guard", "interrupt", "slash"],
    };
    const stacked =
      start.skills.filter((skill) => skill.learned !== false).length > 4;
    const bar = stacked ? 150 : 22;
    await page.touchscreen.tap(
      134,
      Math.round(height - ((bar + 116) * width) / 672 - 22),
    );
    await shot("phone-orders");
    await tap(475, 96);
    await tap(75, 26);
    await shot("phone-healer-tactics");
    await tap(242, 360);
    await tap(95, 894);
    await shot("phone-canceled");
    assert.deepEqual(writes, []);
    await tap(75, 26);
    await tap(420, 38);
    await tap(532, 360);
    await tap(430, 126);
    await tap(215, 220);
    await shot("phone-healer-skills");
    await saveProfile(healer, "normal", normal);
    await tap(95, 96);
    await tap(285, 397);
    await tap(532, 360);
    await shot("phone-tank-tactics");
    await tap(430, 126);
    await tap(510, 519);
    await shot("phone-tank-priority");
    await saveProfile(tank, "boss", boss);
    await tap(430, 900);
    const restored = await reloadAdventure();
    assert.deepEqual(writes, [
      [healer.hero_id, "normal"],
      [tank.hero_id, "boss"],
    ]);
    const profiles = JSON.parse(readFileSync(save, "utf8")).Profiles;
    for (const [index, member, expected] of [
      [0, tank, { normal: tank.tactic.normal, boss }],
      [2, healer, { normal, boss: healer.tactic.boss }],
    ]) {
      assert.deepEqual(profiles[member.hero_id], {
        ...expected,
        switch: "auto",
      });
      const tactic = restored.party[index].tactic;
      assert.equal(tactic.switch, "auto");
      assert.deepEqual(tactic.normal, expected.normal);
      assert.deepEqual(tactic.boss, expected.boss);
    }
    assert.equal(restored.party[2].priority, "nearest");
    assert.equal(restored.party[1].tactic.switch, damage.tactic.switch);
    assert.equal(restored.leader, start.leader);
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Phone profile cancel, healer targets, tank skill priority and reload",
    );
  } else if (process.argv.includes("--handoff-orders")) {
    for (const [index, mode, key, sequence] of [
      [2, "boss", "b", "in-flight"],
      [0, "normal", "n", "order-first"],
      [1, "auto", "t", "leader-first"],
    ]) {
      const change = "F" + (index + 1);
      const pin = "Shift+" + key;
      const combined = sequence !== "in-flight";
      const sent = page.waitForResponse(
        (r) =>
          r.url().includes("/step?") &&
          r.request().postDataJSON()?.order?.mode === "party_profiles",
        { timeout: 12000 },
      );
      let unblock;
      const gate = new Promise((resolve) => {
        unblock = resolve;
      });
      const match = (request) =>
        request.url().includes("/step?") &&
        (combined || request.postDataJSON()?.leader === index);
      const delay = async (route) => {
        if (match(route.request())) await gate;
        await route.continue();
      };
      await page.route("**/step?*", delay);
      try {
        const blocked = page.waitForRequest(match, { timeout: 6000 });
        if (!combined) await page.keyboard.press(change);
        await blocked;
        if (sequence === "leader-first") await page.keyboard.press(change);
        await page.keyboard.press(pin);
        if (sequence === "order-first") await page.keyboard.press(change);
        await page.waitForTimeout(180);
      } finally {
        unblock();
      }
      const response = await sent;
      await page.unroute("**/step?*", delay);
      const payload = response.request().postDataJSON();
      const result = await response.json();
      assert.equal(payload.leader, combined ? index : undefined);
      assert.equal(result.leader, index);
      assert.equal(payload.order.hero, start.party[index].hero_id);
      assert(result.party.every((m) => m.tactic.switch === mode));
      await shot(sequence);
    }
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--reopen-profile")) {
    if (process.argv.includes("--mouse")) await page.keyboard.press("t");
    else await page.touchscreen.tap(271, 688);
    await shot("orders");
    await click(310, 483);
    await snapshot((f) => f.party.every((h) => h.tactic.switch === "auto"));
    await click(966, 120);
    await shot("healer");
    await click(875, 468);
    await click(950, 47);
    await shot("changed");
    let release;
    const gate = new Promise((resolve) => {
      release = resolve;
    });
    const saving = (r) =>
      r.url().includes("/step?") && r.postDataJSON()?.order?.mode === "profile";
    const delay = async (route) => {
      if (saving(route.request())) await gate;
      await route.continue();
    };
    await page.route("**/step?*", delay);
    const requested = page.waitForRequest(saving, { timeout: 8000 });
    try {
      await page.mouse.click(970, 668);
      await requested;
      await page.waitForTimeout(250);
      await page.mouse.click(875, 468);
      await page.waitForTimeout(250);
      await page.screenshot({ path: join(dir, "saving.png") });
    } finally {
      release();
    }
    const saved = await snapshot(
      (f) => f.party[2].tactic.boss.target === "nearest",
    );
    await page.unroute("**/step?*", delay);
    assert.equal(saved.party[2].tactic.active, "normal");
    await shot("saved");
    await click(875, 468);
    await shot("reopened");
    const limits = () =>
      page.screenshot({ clip: { x: 190, y: 374, width: 900, height: 28 } });
    const savedLimits = await limits();
    await click(675, 213);
    await shot("lower-threshold");
    assert(!savedLimits.equals(await limits()), "Healing preview stayed fixed");
    await click(1103, 213);
    await shot("restored-threshold");
    assert(savedLimits.equals(await limits()), "Healing preview did not reset");
    await page.setViewportSize({ width: 790, height: 1120 });
    await shot("threshold-portrait");
    await page.setViewportSize({ width: 1280, height: 720 });
    await snapshot();
    await click(612, 213);
    await click(970, 668);
    const boss = saved.party[2].tactic.boss;
    const updated = await snapshot(
      (f) => f.party[2].tactic.boss.mana === boss.mana + 5,
    );
    assert.deepEqual(updated.party[2].tactic.boss, {
      ...boss,
      mana: boss.mana + 5,
    });
    assert.deepEqual(
      updated.party[2].tactic.normal,
      saved.party[2].tactic.normal,
    );
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--quick-lead")) {
    assert.equal(start.party[2].hero_id, "mira");
    assert.equal(start.skills[8].id, "rally");
    await page.keyboard.press("t");
    await shot("orders");
    const change = page.waitForRequest(
      (r) => r.url().includes("/step?") && r.postDataJSON()?.leader === 2,
      { timeout: 10000 },
    );
    await page.route(
      "**/step?*",
      async (route) => {
        try {
          await page.keyboard.press("F3");
          await page.keyboard.press("9");
        } finally {
          await route.continue();
        }
      },
      { times: 1 },
    );
    assert.equal((await change).postDataJSON().action, "moonwell");
    const lead = await snapshot((f) => f.leader === 2);
    assert.equal(lead.skills[8].id, "moonwell");
    assert(lead.skills[8].remaining > 0);
    await shot("moonwell");
    assert.deepEqual(errors, []);
  } else if (recruit) {
    assert.equal(start.new_recruit, "brin");
    const brin = start.roster.find((hero) => hero.id === "brin");
    assert.deepEqual(brin.join_preview.slots, ["alden", "brin", ""]);
    const press = async (x, y) => {
      if (process.argv.includes("--mouse")) await page.mouse.click(x, y);
      else await page.touchscreen.tap(x, y);
      await page.waitForTimeout(550);
    };
    await press(155, 325);
    await page.screenshot({ path: join(dir, "review.png") });
    const joining = snapshot((f) => f.party.length === 2 && !!f.roster?.length);
    await press(987, 600);
    const joined = await joining;
    await press(1093, 68);
    await shot("joined");
    const pair = joined.quests.find((q) => q.id === "second_lamp");
    assert(pair.recommended && pair.offer);
    assert.equal(pair.alternate_quest.id, "letter");
    const bond = joined.quests.find((q) => q.companion === "brin" && q.offer);
    assert.equal(bond.level, 4);
    assert.equal(bond.objective, "Speak to Miner Linn");
    assert.match(bond.description, /level 4 .*patrols the road/i);
    await press(146, 367);
    await page.screenshot({ path: join(dir, "bond.png") });
    const pin = snapshot((f) => f.pinned === bond.id);
    await press(978, 598);
    await pin;
    await press(1093, 68);
    await shot("tracked");
    const resumed = await reloadAdventure();
    assert.equal(resumed.pinned, bond.id);
    assert(resumed.quests.find((q) => q.id === bond.id).offer);
    for (const f of [joined, resumed]) {
      assert.deepEqual(
        f.party.map((m) => m.hero_id),
        ["alden", "brin"],
      );
      assert.equal(f.party[f.leader].hero_id, "alden");
      assert.equal(
        f.roster.find((h) => h.id === "brin").class_id,
        brin.open_class,
      );
    }
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--presets")) {
    assert.equal(start.party[2].tactic.switch, "preset");
    await page.keyboard.press("t");
    await snapshot();
    await click(966, 120);
    await page.mouse.move(262, 449);
    await page.waitForTimeout(850);
    await shot("manual");
    await click(1000, 449);
    await snapshot((f) => f.party[2].tactic.label === "Lifeline");
    await page.mouse.move(15, 15);
    await shot("evade");
    if (!process.argv.includes("--mouse")) {
      await page.setViewportSize({ width: 768, height: 1024 });
      await snapshot();
      await page.touchscreen.tap(384, 232);
      await snapshot((f) => !!f.party[2].post);
      await shot("held");
      await page.touchscreen.tap(384, 232);
      await snapshot((f) => !f.party[2].post);
      await page.touchscreen.tap(380, 138);
      await snapshot();
      await page.touchscreen.tap(550, 628);
      await snapshot((f) => f.party[1].tactic.label === "Skirmish");
      await shot("skirmish");
    }
    assert.deepEqual(errors, []);
  } else if (garden) {
    const close = process.argv.includes("--close");
    if (close) await page.keyboard.press("z");
    const crop = (f) => f.crops?.find((c) => c.plot === "plot");
    const apples = (f) =>
      f.inventory?.find((item) => item.id === "apple")?.quantity ?? 0;
    async function openGarden(crops = false) {
      await page.keyboard.press("b");
      await snapshot();
      await click(1139, 46);
      await click(929, 145);
      if (crops) await click(272, 183);
    }
    async function walk(x, z) {
      const response = await fetch(
        "http://127.0.0.1:" + bound + "/step?slot=1",
        {
          method: "POST",
          body: JSON.stringify({ go: true, x, z }),
        },
      );
      assert(response.ok);
      return snapshot((f) => {
        const hero = f.party[f.leader];
        return !f.path?.length && Math.hypot(hero.x - x, hero.z - z) < 0.35;
      });
    }
    const mapCloseIcon = () =>
      page.screenshot({ clip: { x: 1101, y: 39, width: 20, height: 20 } });
    assert.equal(start.plot, "plot");
    await page.keyboard.press("m");
    await shot("garden-map");
    const mapIcon = await mapCloseIcon();
    await page.keyboard.press("Escape");
    await snapshot();
    assert(!(await mapCloseIcon()).equals(mapIcon));
    const index = start.seeds.findIndex((s) => s.id === "apple");
    assert(index >= 0 && start.seeds[index].can_plant);
    await shot("empty");
    await openGarden();
    await click(316, 251 + index * 74);
    await shot("apple-seed");
    await click(760, 580);
    const dry = await snapshot((f) => crop(f)?.id === "apple");
    assert(!crop(dry).ripe && !crop(dry).watered);
    await page.keyboard.press("Escape");
    if (close) await page.waitForTimeout(480);
    await shot("dry");
    const origin = start.party[start.leader];
    const away = await walk(origin.x - 5, origin.z);
    assert.equal(crop(away)?.landmark, "camp");
    assert(!crop(away).tend);
    await openGarden(true);
    await shot("remote-crop");
    const orders = [];
    const watch = (request) => {
      if (!request.url().includes("/step?") || !request.postData()) return;
      const cmd = request.postDataJSON();
      if (cmd.go || cmd.action || cmd.dx || cmd.dz) orders.push(cmd);
    };
    page.on("request", watch);
    await click(760, 580);
    await shot("plot-landmark");
    assert((await mapCloseIcon()).equals(mapIcon), "Missing landmark map");
    await page.keyboard.press("Escape");
    const preview = await snapshot();
    page.off("request", watch);
    assert(!(await mapCloseIcon()).equals(mapIcon), "Map stayed open");
    assert.deepEqual(orders, []);
    assert(!preview.path?.length);
    assert.equal(preview.pinned, away.pinned);
    assert.equal(preview.survey_rev, away.survey_rev);
    assert.equal(preview.party[away.leader].x, away.party[away.leader].x);
    assert.equal(preview.party[away.leader].z, away.party[away.leader].z);
    assert.equal(crop(preview)?.id, "apple");
    assert(!crop(preview).watered);
    const returned = await walk(origin.x, origin.z);
    assert.equal(crop(returned)?.tend, "water:plot:apple");
    await openGarden(true);
    await shot("water-action");
    await click(760, 580);
    const wet = await snapshot((f) => crop(f)?.watered);
    assert(crop(wet).remaining < crop(dry).remaining);
    if (close) await page.waitForTimeout(480);
    await shot("wet");

    const shelf = page.waitForResponse(
      (r) => r.url().includes("list=1") && r.ok(),
    );
    await page.keyboard.press("F8");
    assert.equal((await (await shelf).json()).length, 9);
    // Godot disables closing the shelf while it decodes the response.
    await page.waitForTimeout(500);
    await page.screenshot({ path: join(dir, "garden-save.png") });
    const saved = JSON.parse(readFileSync(save, "utf8")).Beds.plot;
    assert.equal(saved.ID, "apple");
    assert(saved.Watered);
    await page.keyboard.press("F8");
    await snapshot();
    const back = await enter();
    assert.equal(crop(back).id, "apple");
    assert(crop(back).watered && crop(back).remaining <= crop(wet).remaining);
    await shot("reloaded");

    // Wait for the server's crop clock. The inventory table is sent only
    // on change, so start listening before pressing the harvest button.
    await snapshot((f) => crop(f)?.ripe, 90000);
    if (close) await page.keyboard.press("z");
    await shot("ripe");
    await openGarden(true);
    await shot("harvest-action");
    const collected = snapshot((f) => !crop(f) && apples(f) > apples(start));
    await page.mouse.click(760, 580);
    const after = await collected;
    assert.equal(after.plot, "plot");
    if (close) await page.waitForTimeout(480);
    await shot("harvested");
    assert.deepEqual(errors, []);
    console.log("PASS · Apple planted, watered, saved, reloaded and harvested");
  } else if (helmet || laurel) {
    assert.equal(start.party[0].headwear, "laurel");
    assert.equal(
      start.inventory.some(
        (i) => i.slot === "head" && i.owner_id === "alden" && i.equipped,
      ),
      helmet,
    );
    await page.waitForTimeout(750);
    await shot(helmet ? "helmet" : "laurel");
    assert.deepEqual(errors, []);
    console.log("PASS · Alden portrait", helmet ? "helmet" : "laurel");
  } else if (tight) {
    const { packs } = start.storage;
    assert.equal(packs.company.used, 2);
    assert.equal(packs.brin.used, 3);
    assert.equal(packs.alden.used, 1);
    await page.keyboard.press("i");
    await shot("equipment");
    await openPacks();
    await click(1043, 260);
    await shot("two-spares");
    await click(841, 610);
    const packed = await snapshot((f) => f.storage?.packs?.company.used === 0);
    assert.equal(packed.storage.packs.brin.used, 4);
    assert.equal(packed.storage.packs.alden.used, 2);
    await shot("both-packed");
    await page.keyboard.press("Escape");
    const restored = await reloadAdventure();
    const slots = (hero) =>
      restored.inventory
        .filter((g) => g.pack_id === hero)
        .map((g) => g.slot)
        .sort();
    assert.deepEqual(slots("alden"), ["feet", "head"]);
    assert.deepEqual(slots("brin"), ["body", "feet", "hands", "waist"]);
    await page.keyboard.press("b");
    await shot("packed-after-reload");
    assert.deepEqual(errors, []);
    console.log("PASS · Alden took the helmet, Brin took the boots");
  } else if (reserve) {
    async function closePacksAndEquipment() {
      await page.keyboard.press("Escape");
      await snapshot();
      await page.keyboard.press("Escape");
      await snapshot();
    }
    assert(start.storage.accessible, "Start at a kingdom vault");
    const packs = start.storage.packs;
    assert.equal(packs.company.used, 1);
    assert.equal(packs.alden.filter, "any");
    assert.equal(packs.brin.filter, "armor");
    assert(!start.party.some((hero) => hero.hero_id === "brin"));
    await page.keyboard.press("i");
    await shot("equipped");
    await openPacks();
    await click(1043, 260);
    await shot("loose");
    await click(841, 610);
    const packed = await snapshot((f) => f.storage?.packs?.brin?.used === 1);
    assert.equal(packed.storage.packs.alden.used, 0);
    assert.equal(packed.storage.packs.company.used, 0);
    await shot("reserved");
    await closePacksAndEquipment();
    const restored = await reloadAdventure();
    assert.equal(restored.storage.packs.brin.used, 1);
    assert.equal(restored.storage.packs.alden.used, 0);
    assert.equal(restored.storage.packs.company.used, 0);
    // Open the reserve's personal pack in the live fitting room too.
    await page.keyboard.press("i");
    await shot("reloaded");
    await openPacks();
    await click(937, 260);
    await click(935, 210);
    await shot("picker");
    const selected = snapshot((f) => f.storage?.fitting === "brin");
    await page.mouse.click(912, 362);
    await selected;
    await shot("recovered");
    await click(1154, 322);
    const stored = await snapshot((f) => f.storage?.count === 1);
    assert.equal(stored.storage.packs.brin.used, 0);
    await click(1143, 260);
    await shot("vault");
    await click(1154, 322);
    const returned = await snapshot(
      (f) => f.storage?.packs?.company?.used === 1,
    );
    assert.equal(returned.storage.count, 0);
    assert.equal(returned.storage.packs.brin.used, 0);
    await click(1043, 260);
    await shot("returned");
    // Carry that same helmet beyond the camp boundary. Reserve gear
    // should no longer be a candidate, even with a matching filter.
    await closePacksAndEquipment();
    await page.keyboard.down("e");
    try {
      await snapshot(
        (f) => f.storage && !f.storage.accessible && !f.can_swap && !f.combat,
      );
    } finally {
      await page.keyboard.up("e");
    }
    await shot("trail");
    await page.keyboard.press("i");
    await shot("trail-gear");
    await openPacks();
    await click(1043, 260);
    await shot("trail-bag");
    await click(841, 610);
    const field = await snapshot((f) => f.storage?.packs?.alden?.used === 1);
    assert.equal(field.storage.packs.brin.used, 0);
    assert.equal(field.storage.packs.company.used, 0);
    await shot("trail-packed");
    assert.deepEqual(errors, []);
    console.log("PASS · Reserve armor assignment survives reload");
  } else if (workshop) {
    assert.equal(start.party[0].rested_xp, 80);
    assert(start.rest_area);
    function checkMaterialStacks(inventory) {
      for (const [id, quantity] of [
        ["flax", 7],
        ["mint", 5],
        ["iron", 9],
      ]) {
        const stacks = inventory.filter((item) => item.id === id);
        assert.equal(stacks.length, 1);
        assert.equal(stacks[0].quantity, quantity);
      }
    }
    checkMaterialStacks(start.inventory);
    await page.keyboard.press("k");
    await shot("crafting");
    await click(405, 184);
    await shot("trades");
    await click(303, 545);
    await shot("alchemy");
    await click(875, 579);
    const learned = await snapshot((f) =>
      f.party[0].primaries.includes("Alchemy"),
    );
    assert(
      learned.survey_filters.some((t) => t.name === "Herbalism" && t.learned),
    );
    assert(!learned.can_track_enemies);
    await shot("learned");
    await click(1055, 183);
    await shot("patterns");
    await page.setViewportSize({ width: 840, height: 1020 });
    await shot("patterns-tablet");
    await page.setViewportSize({ width: 1280, height: 720 });
    await snapshot();
    await page.keyboard.press("Escape");
    await page.keyboard.press("b");
    const toggleOrganize = () => click(1177, 97);
    await shot("supplies");
    await toggleOrganize();
    for (const enabled of [true, false]) {
      const routed = snapshot((f) => !!f.storage?.route_loot === enabled);
      await click(916, 99);
      const current = await routed;
      assert.equal(current.storage.packs.company.used, 2);
      await shot(enabled ? "packs-first" : "bag-first");
    }
    await toggleOrganize();
    for (const mode of [
      "newest",
      "name",
      "rarity",
      "value",
      "stacks",
      "auto",
    ]) {
      const applied = snapshot((f) => f.storage?.bag_order === mode);
      await click(1009, 97);
      await applied;
      await shot("sort-" + mode);
    }
    const selectMint = async (frame) => {
      const items = [...frame.inventory];
      const last = items.findIndex((item) => item.id === frame.last_loot_gear);
      if (last > 0) items.unshift(...items.splice(last, 1));
      const cell = items.findIndex((item) => item.id === "mint");
      assert(cell >= 0 && cell < 21);
      await click(784 + (cell % 7) * 70, 166 + Math.floor(cell / 7) * 69);
    };
    const newest = snapshot((f) => f.storage?.bag_order === "newest");
    await click(1009, 97);
    await newest;
    await selectMint(start);
    await shot("shelf-auto");
    await click(980, 613);
    await shot("shelf-choices");
    const assigned = snapshot((f) => f.storage?.shelves?.mint === "Weaving");
    await click(850, 693);
    await assigned;
    await shot("shelf-weaving");
    await page.keyboard.press("Escape");
    await page.keyboard.press("i");
    await shot("worn");
    await openPacks();
    await shot("packs");
    const chooseFilter = async (id) => {
      await click(937, 260);
      const { storage } = await snapshot(
        (f) => f.storage?.fitting === "alden" && f.storage.filters?.length,
      );
      await click(1015, 165);
      await shot("filter-before-" + id);
      if (id === "armor") {
        await page.setViewportSize({ width: 840, height: 1020 });
        await shot("filter-portrait");
        await page.setViewportSize({ width: 1280, height: 720 });
        await snapshot();
      }
      const row = storage.filters.findIndex((r) => r.id === id);
      assert(row >= 0);
      const changed = snapshot((f) => f.storage?.packs?.alden?.filter === id);
      await click(841, 322 + row * 55);
      await changed;
      await shot("filter-" + id);
    };
    await chooseFilter("manual");
    await click(1043, 260);
    await shot("company");
    await click(1015, 165);
    await snapshot((f) => f.storage?.route_loot);
    await shot("routing");
    const before = await snapshot((f) => f.storage?.packs?.company?.used === 2);
    assert.equal(before.storage.packs.alden.used, 0);
    await click(841, 610);
    const held = await snapshot(
      (f) => f.storage?.packs?.alden?.filter === "manual",
    );
    assert.match(held.message, /pack filter kept gear/);
    assert.equal(held.storage.packs.company.used, 2);
    assert.equal(held.storage.packs.alden.used, 0);
    await shot("filter-held");
    await chooseFilter("armor");
    await page.keyboard.press("Escape");
    await page.keyboard.press("b");
    await toggleOrganize();
    await shot("before-auto-pack");
    const moved = snapshot(
      (f) => f.storage?.packs?.alden?.used === 1 && !!f.inventory,
    );
    await click(1032, 99);
    const packed = await moved;
    assert.equal(packed.storage.packs.company.used, 1);
    checkMaterialStacks(packed.inventory);
    assert.equal(packed.storage.bag_order, "newest");
    await shot("packed");
    await click(1032, 99);
    await shot("packed-twice");
    await toggleOrganize();
    await page.keyboard.press("Escape");
    await page.setViewportSize({ width: 840, height: 1020 });
    await snapshot();
    const back = await reloadAdventure();
    assert.deepEqual(back.party[0].primaries, ["Alchemy"]);
    assert.equal(back.party[0].rested_xp, 80);
    checkMaterialStacks(back.inventory);
    assert.equal(back.storage.shelves.mint, "Weaving");
    assert.equal(back.storage.route_loot, true);
    assert.equal(back.storage.bag_order, "newest");
    assert.equal(back.storage.packs.alden.filter, "armor");
    await page.keyboard.press("b");
    await shot("sort-reloaded");
    await page.setViewportSize({ width: 1280, height: 720 });
    await snapshot();
    await selectMint(back);
    await click(980, 613);
    await shot("shelf-reset-menu");
    const resetShelf = snapshot((f) => f.storage && !f.storage.shelves?.mint);
    await click(854, 484);
    const reset = await resetShelf;
    assert.equal(reset.storage.bag_order, "newest");
    await shot("shelf-reset");
    assert.equal(back.storage.packs.company.used, 1);
    assert.equal(back.storage.packs.alden.used, 1);
    assert.deepEqual(errors, []);
    console.log("PASS · Camp rest, trade, gathering, patterns and F8 reload");
  } else if (process.argv.includes("--settings") || recovery) {
    const { checkSettings } = await import("./expedition-settings.mjs");
    await checkSettings(page, dir, snapshot, recovery);
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--resume")) {
    for (const [key, mode] of [
      ["t", "auto"],
      ["b", "boss"],
    ]) {
      await page.keyboard.press("Shift+" + key);
      await snapshot((f) => f.party.every((h) => h.tactic.switch === mode));
      await page.mouse.move(610, 369);
      await page.mouse.move(100, 47);
      if (!process.argv.includes("--mouse"))
        await page.touchscreen.tap(100, 47);
      await page.waitForTimeout(900);
      await shot("tank-" + mode);
      assert.equal((await snapshot()).leader, 0);
    }
    await page.keyboard.press("F3");
    await snapshot(
      (f) => f.leader === 2 && f.party[0].tactic.active === "boss",
    );
    await shot("tank-resumed");
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--powers")) {
    await page.keyboard.press("o");
    await click(391, 138);
    await shot("powers");
    await page.touchscreen.tap(310, 448);
    await shot("heal");
    await page.setViewportSize({ width: 790, height: 1120 });
    await shot("portrait-heal");
    await page.setViewportSize({ width: 840, height: 1020 });
    await shot("square-heal");
    await page.keyboard.press("Escape");
    await shot("return");
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--journal")) {
    await page.keyboard.press("j");
    await shot("journal");
    await click(330, 326);
    await shot("second");
    await page.touchscreen.tap(980, 585);
    const pinned = await snapshot((f) => !!f.pinned);
    await shot("pinned");
    await click(817, 70);
    await snapshot((f) => f.hide_objective);
    await shot("hidden");
    await click(817, 70);
    await snapshot((f) => !f.hide_objective);
    await page.keyboard.press("Escape");
    await shot("hud");
    const after = await enter();
    assert.equal(after.pinned, pinned.pinned);
    await page.keyboard.press("j");
    await shot("reopened");
    await page.setViewportSize({ width: 790, height: 1120 });
    await shot("portrait-journal");
    await page.setViewportSize({ width: 1280, height: 720 });
    await snapshot();
    await click(980, 585);
    await snapshot((f) => !f.pinned);
    await shot("unpinned");
    await click(321, 184);
    await shot("done");
    await click(580, 184);
    await shot("trails");
    assert.deepEqual(errors, []);
  } else if (instructor) {
    const prior = start.sky.instructor;
    assert(
      start.sky.watch === 2 && prior.active && prior.can && prior.watch === 1,
    );
    const crossing = process.argv.includes("--crossing");
    await page.keyboard.press("h");
    if (crossing && process.argv.includes("--close")) {
      await page.mouse.move(640, 310);
      await page.mouse.down();
      await page.mouse.move(1164, 352, { steps: 12 });
      await page.mouse.up();
      await page.keyboard.press("z");
      await page.waitForTimeout(350);
      for (let i = 0; i < 3; i++) await page.mouse.wheel(0, 100);
    } else if (crossing) {
      await page.mouse.move(640, 310);
      await page.mouse.down();
      await page.mouse.move(640, 473, { steps: 12 });
      await page.mouse.up();
      for (let i = 0; i < 7; i++) await page.mouse.wheel(0, 160);
      await page.keyboard.press("z");
    }
    await page.waitForTimeout(800);
    await shot("worksite");
    const response = await fetch("http://127.0.0.1:" + bound + "/step?slot=1", {
      method: "POST",
      body: JSON.stringify({ action: "sky:round:vale:1:train" }),
    });
    assert(response.ok);
    const distance = (p) => Math.hypot(p.x - prior.x, p.z - prior.z);
    const next = (await response.json()).sky.instructor;
    assert(next.watch === 2 && !next.active && next.count === prior.count + 1);
    assert(distance(next) < 0.01 && next.heading);
    if (mountedCrossing) {
      const ride = await fetch("http://127.0.0.1:" + bound + "/step?slot=1", {
        method: "POST",
        body: JSON.stringify({ action: "mount:ride:alden" }),
      });
      assert(ride.ok);
      const mounted = await ride.json();
      assert(mounted.mount.riding, mounted.message);
    }
    await shot("handoff");
    if (crossing) {
      const gaps = [];
      for (let i = 0; i < 60; i++) {
        const frame = await snapshot((f) => !f.sky.instructor.heading);
        const p = frame.sky.instructor;
        const gap = Math.min(
          ...frame.party.map((member) =>
            Math.hypot(member.x - p.x, member.z - p.z),
          ),
        );
        gaps.push(gap);
        await page.screenshot({
          path: join(dir, "crossing-" + i + ".jpg"),
          quality: 90,
        });
        console.log("Crossing", i, distance(p), gap);
        if (distance(p) > 7) break;
      }
      assert(gaps.length >= 6);
      assert(Math.min(...gaps) >= 0.94, "Instructor crossed the party");
    } else {
      for (let i = 0; i < 18; i++) {
        await page.waitForTimeout(235);
        await shot("return-" + i);
      }
    }
    const home = (await snapshot()).sky.instructor;
    console.log("Instructor displacement", distance(home));
    assert(distance(home) > 3);
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--position")) {
    await page.keyboard.press("t");
    await shot("orders");
    await click(966, 120);
    await shot("companion");
    await click(960, 244);
    await shot("choose-ground");
    await page.mouse.click(818, 388);
    const marked = await snapshot((f) => f.party[2].post);
    assert(!marked.party[0].post && !marked.party[1].post);
    await shot("guarding");
    await page.keyboard.press("t");
    await shot("posted");
    await click(640, 244);
    await snapshot((f) => !f.party[2].post);
    await shot("following");
    assert.deepEqual(errors, []);
  } else if (process.argv.includes("--actions")) {
    const mouse = process.argv.includes("--mouse");
    await page.locator("#canvas").focus();
    const hold = async (x, y, name) => {
      // Cross the button boundary even when returning to the same action.
      if (mouse) await page.mouse.move(x, y - 56);
      await page.mouse.move(x, y, { steps: mouse ? 6 : 1 });
      if (!mouse) await page.mouse.down();
      await page.waitForTimeout(750);
      await shot(name);
      if (!mouse) await page.mouse.up();
    };
    const guard = (f) => f.skills.find((s) => s.id === "guard");
    assert.equal(guard(start).remaining, 0);
    if (process.argv.includes("--trained-guard")) {
      assert.match(guard(start).description, /4\.6s/);
    }
    await hold(530, 648, "healer");
    await hold(388, 648, "guard");
    assert.equal(guard(await snapshot()).remaining, 0);
    if (mouse) await click(388, 648);
    else await page.touchscreen.tap(388, 648);
    await snapshot((f) => guard(f).remaining > 0);
    await shot("activated");
    await hold(388, 648, "cooldown");
    await page.mouse.move(680, 350);
    await page.waitForTimeout(3100);
    await shot("released");
    if (!mouse) {
      await page.setViewportSize({ width: 840, height: 1020 });
      await shot("portrait");
      await hold(354, 971, "portrait-healer");
    }
    assert.deepEqual(errors, []);
  } else {
    if (process.argv.includes("--audio"))
      await checkAudio(page, async (name) => {
        // Opening preferences deliberately suspends the field link.
        await page.waitForTimeout(500);
        await page.screenshot({ path: join(dir, name + ".png") });
      });
    assert.equal(start.leader, 0);
    assert.deepEqual(
      start.party.map((h) => h.role),
      ["Tank", "DPS", "Healer"],
    );
    const mana = start.party[2].tactic.normal.mana;
    await page.keyboard.press("t");
    await shot("orders");
    await page.touchscreen.tap(1040, 50);
    await page.waitForTimeout(720);
    await shot("cheer");
    await page.keyboard.press("t");
    await snapshot();
    await click(966, 120);
    await click(240, 55);
    await shot("before-edit");
    await click(950, 47); // Normal targets nearest threat.
    await click(612, 213);
    await page.touchscreen.tap(515, 475); // Save burst, retain defensive casts.
    await shot("reserve");
    await page.touchscreen.tap(640, 668);
    await shot("copy-boss");
    await click(640, 668);
    await shot("undo");
    await click(970, 668);
    await snapshot(
      (f) =>
        f.party[2].tactic.normal.mana === mana + 5 &&
        f.party[2].tactic.normal.cooldowns === "burst" &&
        f.party[2].priority === "nearest",
    );
    await shot("target-normal");
    await click(885, 346); // Pin Casting first, even through a slot switch.
    await snapshot((f) => f.party[2].tactic.target_override === "caster");
    await click(1020, 408); // Boss
    await snapshot(
      (f) =>
        f.party[2].tactic.active === "boss" && f.party[2].priority === "caster",
    );
    await shot("target-pinned");
    await click(245, 346); // Release the persistent order with Use profile.
    await snapshot(
      (f) =>
        !f.party[2].tactic.target_override && f.party[2].priority === "focus",
    );
    await shot("target-resumed");
    await click(300, 121);
    for (const [x, mode] of [
      [964, "boss"],
      [638, "normal"],
      [310, "auto"],
    ]) {
      await click(x, 483);
      await snapshot((f) => f.party.every((h) => h.tactic.switch === mode));
      await shot(mode);
      if (mode === "boss") {
        const viewport = page.viewportSize();
        await page.setViewportSize({ width: 840, height: 1020 });
        await shot("portrait-pinned");
        await page.setViewportSize(viewport);
        await snapshot();
      }
    }
    await page.keyboard.press("Escape");
    await snapshot();
    for (const [key, mode] of [
      ["b", "boss"],
      ["n", "normal"],
      ["t", "auto"],
    ]) {
      await page.keyboard.press("Shift+" + key);
      const confirmed = await snapshot((f) =>
        f.party.every((h) => h.tactic.switch === mode),
      );
      assert.equal(confirmed.leader, 0);
      assert.match(confirmed.message, /Party orders/);
      await shot("quick-" + mode);
    }
    await page.keyboard.press("t");
    await snapshot();
    await page.setViewportSize({ width: 840, height: 1020 });
    await shot("portrait");
    await page.keyboard.press("Escape");
    for (const index of [2, 1, 0]) {
      await page.keyboard.press("F" + (index + 1));
      const switched = await snapshot((f) => f.leader === index);
      assert.equal(
        switched.party[2].priority,
        index === 2 ? "focus" : "nearest",
      );
      await shot("leader-" + index);
    }
    const end = await reloadAdventure();
    assert(end.party.every((h) => h.tactic.switch === "auto"));
    assert.equal(end.party[2].tactic.normal.mana, mana + 5);
    assert.equal(end.party[2].tactic.normal.target, "nearest");
    assert.equal(end.party[2].priority, "nearest");
    assert.deepEqual(end.party[2].tactic.boss, start.party[2].tactic.boss);
    // Copy the newly saved Normal into Boss without changing the active mode.
    await page.setViewportSize({ width: 1280, height: 720 });
    await snapshot();
    await page.keyboard.press("t");
    await snapshot();
    await click(966, 120);
    await click(875, 468);
    await shot("edit-boss");
    await click(640, 668);
    await shot("copy-normal");
    await click(970, 668);
    const copied = await snapshot(
      (f) => f.party[2].tactic.boss.mana === mana + 5,
    );
    assert.deepEqual(copied.party[2].tactic.boss, end.party[2].tactic.normal);
    assert.equal(copied.party[2].tactic.switch, "auto");
    await shot("saved-pair");
    await page.setViewportSize({ width: 840, height: 1020 });
    await shot("saved-pair-portrait");
    await page.setViewportSize({ width: 1280, height: 720 });
    await snapshot();
    // F8 pauses the normal step loop. Wait on the shelf response instead.
    async function shelf() {
      const listed = page.waitForResponse(
        (r) => r.url().includes("&list=1") && r.ok(),
      );
      await page.keyboard.press("F8");
      const cards = await (await listed).json();
      assert.equal(cards[0].party, 3);
      assert.equal(cards[1].hero, undefined);
      await page.waitForTimeout(550);
    }
    async function capture(name) {
      await page.waitForTimeout(460);
      await page.screenshot({ path: join(dir, name + ".png") });
      console.log(name);
    }
    await page.keyboard.press("Escape");
    await snapshot();
    await shelf();
    await page.mouse.click(530, 664);
    await capture("fresh-confirm");
    await page.keyboard.press("Escape");
    await capture("fresh-cancel");
    await page.setViewportSize({ width: 840, height: 1020 });
    await capture("fresh-portrait");
    await page.setViewportSize({ width: 1280, height: 720 });
    await page.waitForTimeout(600);
    await page.mouse.click(530, 664);
    await page.waitForTimeout(350);
    const creation = page.waitForResponse(
      async (r) =>
        r.url().includes("/step?slot=2") &&
        r.ok() &&
        (await r.json()).creating === true,
      { timeout: 60000 },
    );
    await page.mouse.click(530, 664);
    await creation;
    await page.waitForTimeout(2600);
    await capture("fresh-founder");
    await shelf();
    await page.mouse.click(330, 204);
    const restored = await snapshot((f) => f.party[2].tactic?.boss, 60000);
    assert.deepEqual(
      restored.party.map((h) => h.tactic),
      copied.party.map((h) => h.tactic),
    );
    await shot("fresh-return");
    assert.deepEqual(errors, []);
  }
} catch (e) {
  if (page)
    await page.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw e;
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

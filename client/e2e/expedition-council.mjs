// Play both halves of a permanent choice with an isolated server and save.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium, webkit } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const engine = process.argv.includes("--webkit") ? webkit : chromium;
const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const build = join(root, "client/tmp", "expedition-" + port);
const hero = process.argv[3] ?? "rook";
const splitGuide = ["guide", "story"].find((s) =>
  process.argv.includes("--opening-" + s),
);
const bells = process.argv.includes("--bells");
const vaultDoor = process.argv.includes("--vault-door");
const choir = process.argv.includes("--choir");
const retryBell = process.argv.includes("--retry-bell");
const ledger = process.argv.includes("--ledger");
const shrine = process.argv
  .find((arg) => arg.startsWith("--shrine="))
  ?.slice(9);
const carving = process.argv.includes("--carving");
const carvingStage = process.argv.includes("--nearby")
  ? "nearby"
  : process.argv.includes("--rematch")
    ? "rematch"
    : "shared";
const merchant = process.argv.includes("--merchant");
const spring = process.argv.includes("--spring");
const supply = process.argv.includes("--route-supply");
const retrySequence = process.argv.includes("--retry-sequence");
const sequence = retrySequence || process.argv.includes("--sequence");
const garden = process.argv.includes("--garden");
const directions = process.argv.includes("--directions");
const cable = directions || process.argv.includes("--cable");
const shipment = process.argv.includes("--shipment");
const crafter = shipment || process.argv.includes("--crafter");
const commission = crafter || process.argv.includes("--commission");
const benched = process.argv.includes("--benched");
const relic = process.argv.includes("--relic");
const reward = process.argv.includes("--reward");
const seal = process.argv.includes("--seal");
const supper = process.argv.includes("--supper");
const crossing = process.argv
  .find((arg) => arg.startsWith("--crossing="))
  ?.split("=")[1];
const acceptAll = process.argv.includes("--accept-all");
const turnInAll = process.argv.includes("--turn-in-all");
const letters = process.argv.includes("--letters");
const watchSupper =
  turnInAll || letters || process.argv.includes("--watch-ready")
    ? "ready"
    : process.argv.includes("--watch-active")
      ? "active"
      : "";
const paired = process.argv.includes("--paired");
const vaultLead = process.argv.includes("--vault-lead");
const hoist = process.argv.includes("--hoist");
const quarryReturn =
  hoist || vaultLead || process.argv.includes("--quarry-return");
const ferryReturn = process.argv.includes("--ferry-return");
const ferryIntro = process.argv.includes("--ferry-intro");
const pairPractice = process.argv.includes("--pair-practice");
const pairReturn = process.argv.includes("--pair-return");
const latePair = process.argv.includes("--late-pair");
const pairHunt = process.argv.includes("--pair-hunt");
const firstPair =
  pairHunt ||
  latePair ||
  pairPractice ||
  pairReturn ||
  process.argv.includes("--first-pair");
const pairLink = process.argv.includes("--brace") ? "Brace" : "Breach";
const firstParty = process.argv.includes("--first-party");
const shore = ["solo", "duo"].find((size) =>
  process.argv.includes("--shore-" + size),
);
const nightFerry =
  shore ||
  firstParty ||
  ferryIntro ||
  ferryReturn ||
  process.argv.includes("--night-ferry");
const patrol = nightFerry || process.argv.includes("--patrol");
const risk = process.argv.includes("--risk");
const gatheringCheck = ["sprigs", "banks", "watch-chest", "fish-order"].find(
  (id) => process.argv.includes("--" + id),
);
const nettle = process.argv.includes("--nettle");
const earlyPatrol = process.argv.includes("--early-patrol");
const localStop = process.argv.includes("--local-stop")
  ? Number(process.argv.find((arg) => arg.startsWith("--stop="))?.slice(7) ?? 3)
  : 0;
assert([0, 1, 2, 3].includes(localStop));
const firstOffer = process.argv.includes("--first-offer");
const mounted = process.argv.includes("--mounted");
const veteran = process.argv.includes("--veteran");
const valeReturn = process.argv.includes("--vale-return");
const homecoming =
  veteran || valeReturn || process.argv.includes("--homecoming");
const bench = process.argv.includes("--bench");
const hints = process.argv.includes("--hints");
const promise = ["waiting", "reunion"].find((s) =>
  process.argv.includes("--" + s),
);
const visit = Boolean(promise) || process.argv.includes("--visit");
const kept = process.argv.includes("--kept");
const skip = process.argv.includes("--unpledged");
const mapRoute = ["rescue", "pledge"].find((route) =>
  process.argv.includes("--map-" + route),
);
const undecided = process.argv.includes("--undecided");
const rescueReminder = process.argv.includes("--rescue-reminder");
const checkpointStage = ["pledge", "rescue"].find((stage) =>
  process.argv.includes("--resume-" + stage),
);
const approach = process.argv.includes("--approach");
const journalReview = process.argv.find((arg) =>
  arg.startsWith("--journal-review="),
);
const family = visit ? "resident" : approach ? "approach" : "pledge";
const phone = process.argv.includes("--phone");
const portrait = phone || process.argv.includes("--portrait");
const keyboard =
  pairHunt || process.argv.includes("--keyboard") || (risk && !portrait);
if (pairHunt)
  assert(!pairPractice && !pairReturn && !latePair && pairLink === "Breach");
const dir = mkdtempSync(join(root, "client/tmp/council-"));
console.log(dir);
const save = join(dir, "fixture.json");
const test = latePair
  ? "TestFirstPartyPairs$/^rook-mira"
  : firstPair
    ? "TestSecondLanternRecruitment$/^" + pairLink
    : firstParty
      ? "TestFirstPartyCrossing"
      : "TestCouncilFixture";
execFileSync("go", ["test", ".", "-run", `^${test}$`, "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    KITHLANDS_COUNCIL_FIXTURE: save,
    KITHLANDS_FIRST_PAIRS: latePair ? "1" : "",
    KITHLANDS_FIRST_PAIR: firstPair && !pairReturn && !pairPractice ? save : "",
    KITHLANDS_PAIR_PRACTICE: pairPractice ? save : "",
    KITHLANDS_PAIR_RETURN: pairReturn ? save : "",
    KITHLANDS_PAIR_LINK: pairLink,
    KITHLANDS_FIRST_PARTY: firstParty ? save : "",
    KITHLANDS_COUNCIL_BELLS: vaultDoor
      ? "seal"
      : choir
        ? "choir"
        : retryBell
          ? "retry"
          : bells
            ? "1"
            : "",
    KITHLANDS_COUNCIL_SPLIT_GUIDE: splitGuide ? "1" : "",
    KITHLANDS_COUNCIL_CROSSING: crossing ?? "",
    KITHLANDS_COUNCIL_ROUTE: mapRoute ?? "",
    KITHLANDS_COUNCIL_ARCHIVE: process.argv.includes("--archive") ? "1" : "",
    KITHLANDS_COUNCIL_SUPPER: supper ? "1" : "0",
    KITHLANDS_COUNCIL_WATCH_SUPPER: watchSupper,
    KITHLANDS_COUNCIL_TREE: shrine ?? "",
    KITHLANDS_COUNCIL_SAP: process.argv.includes("--sap") ? "1" : "",
    KITHLANDS_COUNCIL_CARVING: carving ? carvingStage : "",
    KITHLANDS_COUNCIL_MERCHANT: merchant ? "1" : "0",
    KITHLANDS_COUNCIL_SPRING: spring ? "1" : "0",
    KITHLANDS_COUNCIL_SUPPLY: supply ? "1" : "0",
    KITHLANDS_COUNCIL_SEQUENCE: retrySequence ? "retry" : sequence ? "1" : "",
    KITHLANDS_COUNCIL_GARDEN: garden ? "1" : "",
    KITHLANDS_COUNCIL_CABLE: directions ? "directions" : cable ? "1" : "0",
    KITHLANDS_COUNCIL_CRAFTER: shipment ? "shipment" : crafter ? "1" : "0",
    KITHLANDS_COUNCIL_COMMISSION: commission ? "1" : "0",
    KITHLANDS_COUNCIL_LEDGER: ledger ? "1" : "0",
    KITHLANDS_COUNCIL_HERO: hero,
    KITHLANDS_COUNCIL_BENCHED: benched ? "1" : "0",
    KITHLANDS_COUNCIL_RELIC: relic ? "1" : "0",
    KITHLANDS_COUNCIL_REWARD: reward ? "1" : "0",
    KITHLANDS_COUNCIL_LOCAL: localStop ? String(localStop) : "",
    KITHLANDS_COUNCIL_FIRST: firstOffer ? "1" : "0",
    KITHLANDS_COUNCIL_FERRY: process.argv.includes("--ferry") ? "1" : "0",
    KITHLANDS_COUNCIL_ROLL_CALL: process.argv.includes("--roll-call")
      ? "1"
      : "",
    KITHLANDS_COUNCIL_KEEPSAKE: process.argv.includes("--keepsake") ? "1" : "0",
    KITHLANDS_COUNCIL_SEAL: seal ? "1" : "0",
    KITHLANDS_COUNCIL_UNCLAIMED: process.argv.includes("--unclaimed")
      ? "1"
      : "0",
    KITHLANDS_COUNCIL_PATROL: patrol ? "1" : "0",
    KITHLANDS_COUNCIL_FERRY_INTRO: ferryIntro ? "1" : "0",
    KITHLANDS_COUNCIL_SHORE: shore ?? "",
    KITHLANDS_COUNCIL_NIGHT_FERRY: nightFerry ? "1" : "0",
    KITHLANDS_COUNCIL_PAIRED: paired ? "1" : "0",
    KITHLANDS_COUNCIL_QUARRY_RETURN: quarryReturn ? "1" : "0",
    KITHLANDS_COUNCIL_FERRY_RETURN: ferryReturn ? "1" : "0",
    KITHLANDS_COUNCIL_EARLY:
      gatheringCheck ??
      (risk
        ? "risk"
        : nettle
          ? "nettle"
          : earlyPatrol
            ? patrol
              ? "patrol"
              : "opening"
            : ""),
    KITHLANDS_COUNCIL_MOUNTED: mounted || acceptAll ? "1" : "0",
    KITHLANDS_COUNCIL_VETERAN: veteran ? "1" : "0",
    KITHLANDS_COUNCIL_HOMECOMING: homecoming ? "1" : "0",
    KITHLANDS_COUNCIL_BENCH: bench ? "1" : "0",
    KITHLANDS_COUNCIL_HINTS: hints ? "1" : "0",
    KITHLANDS_COUNCIL_PROMISE: promise ?? "",
    KITHLANDS_COUNCIL_VISIT: visit ? "1" : "0",
    KITHLANDS_COUNCIL_CLEARED: process.argv.includes("--cleared") ? "1" : "0",
    KITHLANDS_COUNCIL_KEPT: kept ? "1" : "0",
    KITHLANDS_COUNCIL_SKIP: skip ? "1" : "0",
    KITHLANDS_COUNCIL_CHECKPOINT: undecided
      ? "undecided"
      : rescueReminder
        ? "reminder"
        : (checkpointStage ?? ""),
    KITHLANDS_COUNCIL_APPROACH: approach ? "1" : "0",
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
async function run() {
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Server exited during startup");
    }),
  ]);
  assert(Number(bound) > 0);
  const base = "http://127.0.0.1:" + bound;
  context = await engine.launchPersistentContext(join(dir, "profile"), {
    viewport: phone
      ? { width: 390, height: 844 }
      : portrait
        ? { width: 820, height: 1180 }
        : { width: 1280, height: 720 },
    hasTouch: !keyboard,
    headless: true,
    ...(engine === chromium && process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = context.pages()[0];
  const errors = [];
  let valleyRequests = 0;
  if (valeReturn) {
    const { vale } = JSON.parse(
      readFileSync(join(build, "game/hero_index.json"), "utf8"),
    );
    page.on("request", (request) => {
      if (request.url() === base + "/packs/" + vale.hash + ".zip")
        valleyRequests++;
    });
  }
  page.on("pageerror", (e) => {
    if (!errors.length) console.error((e.stack ?? e.message).slice(0, 800));
    errors.push(e.message);
  });
  page.on("console", (m) => {
    if (m.text().includes("SCRIPT ERROR")) {
      if (!errors.length) console.error(m.text().slice(0, 500));
      errors.push(m.text().slice(0, 240));
    }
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
  const walkTo = async (target, arrived) => {
    for (let i = 0; i < 60; i++) {
      const state = await frame((f) => f.party?.length);
      if (arrived(state)) return state;
      const at = state.party[state.leader];
      const angle = Math.atan2(target.z - at.z, target.x - at.x);
      const index = Math.round((angle - 0.361) / (Math.PI / 4));
      const keys = ["e", "es", "s", "qs", "q", "qw", "w", "ew"][
        (index + 8) % 8
      ];
      for (const k of keys) await page.keyboard.down(k);
      await page.waitForTimeout(160);
      for (const k of keys) await page.keyboard.up(k);
    }
    assert.fail("Could not reach " + target.id);
  };
  const open = async (click = false) => {
    const arrived = frame((f) => f.events?.some((e) => e.kind === "council"));
    if (click) await page.mouse.click(...click);
    else await press("f");
    return (await arrived).council;
  };
  const resumeChapter =
    checkpointStage || process.argv.includes("--resume-chapter");
  let checkpoint;
  if (resumeChapter) {
    const step = async (action) => {
      const response = await fetch(base + "/step?slot=1", {
        method: "POST",
        body: JSON.stringify({ action }),
      });
      assert(response.ok);
      return response.json();
    };
    const previous = await step("guide:seen");
    assert.equal(previous.story.id, hero);
    const camp = await step("story:leave");
    assert(camp.can_swap && !camp.story?.id);
    checkpoint = camp.roster.find((entry) => entry.id === hero).checkpoint;
    assert.equal(checkpoint.story, previous.story.name);
    assert.equal(checkpoint.progress, previous.story.progress);
    assert.equal(checkpoint.objective, previous.story.objective);
  }
  const archive = process.argv.includes("--archive")
    ? frame((f) => f.inventory?.length, 120000)
    : null;
  await page.goto(base + "/", { waitUntil: "commit" });
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  const arrival = await frame((f) => f.party?.length, 60000);
  if (acceptAll || turnInAll) {
    const card = await open();
    const status = turnInAll ? "ready" : "offer";
    const topics = card.topics.filter((t) => t.status === status);
    assert.deepEqual(
      topics.map((t) => t.id).sort(),
      turnInAll ? ["soup", "watch"] : ["letter", "soup"],
    );
    await shot(status);
    const label = turnInAll ? "Turn in all (2)" : "Accept all (2)";
    const batch = card.batch.find((action) => action.label === label);
    assert(batch);
    assert.equal(
      batch.id.split(":")[0],
      turnInAll ? "turn_in_all" : "accept_all",
    );
    const response = page.waitForResponse(
      (r) =>
        r.url().startsWith(base + "/step?") &&
        r.request().postDataJSON()?.action === "reply:" + batch.id,
      { timeout: 8000 },
    );
    await page.mouse.click(230, turnInAll ? 305 : 208);
    const result = await (await response).json();
    assert(!result.path?.length);
    const visitor = arrival.party[arrival.leader];
    const current = result.party[result.leader];
    assert.equal(current.x, visitor.x);
    assert.equal(current.z, visitor.z);
    for (const { id } of topics) {
      const entry = result.quests.find((q) => q.id === id);
      assert(entry && !entry.offer && entry.done === turnInAll);
    }
    if (turnInAll) {
      assert.deepEqual(
        result.recent
          .slice(0, 2)
          .map((q) => q.name)
          .sort(),
        topics.map((t) => t.name).sort(),
      );
      const reward = result.council.errand;
      assert.equal(reward.gold, result.recent[0].gold + result.recent[1].gold);
      assert.equal(reward.xp, result.recent[0].xp + result.recent[1].xp);
      assert.equal(result.gold, arrival.gold + reward.gold);
    } else {
      assert.equal(
        result.council.topics.filter((t) => t.status === "active").length,
        2,
      );
      assert.equal(result.gold, arrival.gold);
    }
    await shot(turnInAll ? "paid" : "accepted");
    assert.deepEqual(errors, []);
    console.log(
      "PASS",
      label,
      topics.map((t) => t.name),
    );
    return;
  }
  if (vaultDoor) {
    assert.deepEqual([...arrival.rung_bells].sort(), ["dawn", "dusk"]);
    assert(arrival.party[0].x < 285);
    await shot("silent-door");
    const crossing = frame((f) => f.party?.[0]?.x > 285);
    await press("f");
    const entered = await crossing;
    assert.deepEqual(entered.rung_bells, arrival.rung_bells);
    await shot("belfry");
    assert.deepEqual(errors, []);
    console.log("PASS restored both bell lights and entered the belfry");
    return;
  }
  if (splitGuide) {
    assert.equal(hero, "rook");
    await press("r");
    await page.waitForTimeout(400);
    await page.mouse.click(382, 261);
    await shot("choices");
    const guide = splitGuide === "guide";
    const action = guide ? "story:guide:rook" : "story:chapter:rook";
    const request = page.waitForRequest(
      (r) => r.url().includes("/step?") && r.postDataJSON()?.action === action,
      { timeout: 7000 },
    );
    const arrival = frame((f) => f.story?.id === hero);
    await page.mouse.click(guide ? 980 : 750, 580);
    const [state] = await Promise.all([arrival, request]);
    assert.equal(state.story.name === "The Ember Tax", guide);
    assert.equal(state.party[0].hero_id, hero);
    await page.waitForTimeout(2300);
    await shot("arrival");
    assert.deepEqual(errors, []);
    console.log("PASS independent opening", state.story.name);
    return;
  }
  if (choir) {
    const card = await open();
    assert.match(card.response, /Two voices rise/);
    await shot("choir");
    assert.deepEqual(errors, []);
    console.log("PASS choir at the bell");
    return;
  }
  if (retryBell) {
    const cleared = await frame((f) =>
      f.message?.includes("Try the bell again"),
    );
    assert(!cleared.loot?.length);
    assert.doesNotMatch(cleared.message, /XP|Loot the body/);
    await shot("sentry");
    assert.deepEqual(errors, []);
    console.log("PASS sentry retry without extra loot");
    return;
  }
  if (bells) {
    assert.deepEqual(arrival.rung_bells, ["dusk"]);
    const ready = frame((f) =>
      f.quests?.some((q) => q.id === "bells" && q.ready),
    );
    await press("f");
    const state = await ready;
    assert.deepEqual([...state.rung_bells].sort(), ["dawn", "dusk"]);
    const quest = state.quests.find((q) => q.id === "bells");
    assert.equal(quest.action, "use:vault_exit");
    assert.match(quest.description, /scouts see us/);
    assert.equal(quest.turn_in, "Miner Linn");
    assert.match(quest.turn_in_effect, /Dusk warning.*Shattered chime \+0\.4s/);
    await shot("second-bell");
    await press("j");
    await shot("rescue");
    assert.deepEqual(errors, []);
    console.log("PASS bell crew reminder");
    return;
  }
  if (process.argv.includes("--ferry")) {
    await frame((f) => f.ferry_lights === 4 && !f.ferry_lit);
    await shot("moored");
    const lit = frame((f) => f.ferry_lit && f.ferry_lights === 4);
    await press("f");
    await lit;
    await page.waitForTimeout(1300);
    await shot("lit");
    assert.deepEqual(errors, []);
    console.log("PASS ferry lights");
    return;
  }
  if (crossing) {
    const state = await frame((f) => f.pinned === "letter");
    const hunt = state.quests.find((q) => q.id === "letter");
    assert(hunt.ready && hunt.optional_loot);
    assert(hunt.description.includes("Both crossings are clear"));
    assert(
      hunt.description.includes(
        crossing === "bank" ? "Lower spring" : "Barley ford",
      ),
    );
    await press("j");
    await shot("crossings");
    await press("Escape");
    const card = await open();
    assert.equal(card.selected, "letter");
    assert.equal(card.errand.optional_loot.id, hunt.optional_loot.id);
    assert.equal(card.replies[0].label, "Finish without clue");
    await shot("brass");
    await press("m");
    await shot("clue-map");
    await press("Escape");
    const after = await frame((f) => f.pinned === "letter");
    assert.equal(after.gold, state.gold);
    assert.equal(
      after.quests.find((q) => q.id === "letter").optional_loot.id,
      hunt.optional_loot.id,
    );
    assert(!after.path?.length);
    assert.deepEqual(errors, []);
    assert.equal(after.party[after.leader].x, state.party[state.leader].x);
    assert.equal(after.party[after.leader].z, state.party[state.leader].z);
    console.log("PASS crossing", crossing);
    return;
  }
  if (process.argv.includes("--roll-call")) {
    const id = "bond_brin_3";
    let card = await open();
    assert.equal(card.selected, id);
    for (const [stage, beats] of [1, 3].entries()) {
      assert.equal(card.replies.length, 1);
      assert.equal(card.replies[0].id, "signal:" + id + ":" + stage);
      assert(!card.errand.choices?.length);
      assert.equal(card.errand.status, "active");
      await shot(stage ? "answer" : "ring");
      const heard = frame((f) =>
        f.events?.some(
          (e) =>
            e.kind === "chime" &&
            e.target === "shaft" &&
            e.amount === beats &&
            e.label === "signal",
        ),
      );
      await press("Enter");
      card = (await heard).council;
      assert.equal(card.selected, id);
    }
    assert.equal(card.errand.choices.length, 2);
    await page.waitForTimeout(800);
    await shot("rescued");
    await press("1");
    const paid = frame((f) => f.quests?.some((q) => q.id === id && q.done));
    await press("Enter");
    await paid;
    await shot("receipt");
    assert.deepEqual(errors, []);
    console.log("PASS roll call");
    return;
  }
  if (resumeChapter) {
    await press("j");
    await shot("journal");
    if (portrait) await page.touchscreen.tap(315, 265);
    else await page.mouse.click(315, 248);
    await shot("paused");
    const resumed = frame((f) => f.story?.id === hero);
    const request = page.waitForRequest(
      (r) =>
        r.url().includes("/step?") &&
        r.postDataJSON()?.action === "story:chapter:" + hero,
      { timeout: 7000 },
    );
    if (portrait) await page.touchscreen.tap(230, 1044);
    else await page.mouse.click(755, 580);
    const [story] = await Promise.all([resumed, request]);
    assert.equal(story.party.length, 1);
    assert.equal(story.party[0].hero_id, hero);
    assert.equal(story.story.name, checkpoint.story);
    assert.equal(story.story.progress, checkpoint.progress);
    assert.equal(story.story.objective, checkpoint.objective);
    assert.equal(story.guidance, "@story");
    await page.waitForTimeout(2600);
    await shot("resumed");
    if (process.argv.includes("--map-decision")) {
      assert(story.story.choice_site && story.story.choice_name);
      let openedShelf = false;
      page.on("request", (request) => {
        if (request.url().includes("list=1")) openedShelf = true;
      });
      if (portrait) await page.touchscreen.tap(600, 800);
      else await page.mouse.click(990, 486);
      await shot("mapped-decision");
      const current = await frame((f) => f.story?.id === hero);
      assert.equal(current.story.choice_site, story.story.choice_site);
      assert.equal(current.story.objective, checkpoint.objective);
      assert.equal(current.guidance, "@story");
      assert(!current.council && !current.path?.length);
      if (process.argv.includes("--pin-decision")) {
        const pin = async () => {
          if (portrait) await page.touchscreen.tap(410, 750);
          else await page.mouse.click(1020, 195);
        };
        await pin();
        await shot("pinned");
        if (portrait) await page.touchscreen.tap(215, 288);
        else await page.mouse.click(174, 248);
        await shot("main-objective");
        await press("Escape");
        await press("m");
        await shot("pinned-map");
        await pin();
        await shot("unpinned");
        const after = await frame((f) => f.story?.id === hero);
        assert.equal(after.story.choice_site, story.story.choice_site);
        assert.equal(after.guidance, "@story");
        assert.equal(after.story.objective, checkpoint.objective);
        assert(!after.council && !after.path?.length);
        assert.equal(after.party[0].x, current.party[0].x);
        assert.equal(after.party[0].z, current.party[0].z);
        await press("m");
      }
      await press("Escape");
      await shot("back-in-world");
      assert(
        !openedShelf,
        "Escape should close the map, not open the save menu",
      );
    }
    assert.deepEqual(errors, []);
    console.log("PASS", hero, checkpoint.progress, checkpoint.objective);
    return;
  }
  if (cable) {
    const job = (f) => f.quests?.find((q) => q.id === "smith");
    const start = await frame((f) => job(f)?.action === "use:quarry_road");
    assert.equal(start.pinned, "smith");
    assert.equal(start.gold, 7);
    if (directions) {
      const card = await open();
      assert.equal(card.selected, "smith");
      assert.equal(card.errand.status, "active");
      assert.match(card.clue, /loose end/);
      assert.doesNotMatch(card.clue, /3 gold/);
      await shot("directions");
      assert.deepEqual(errors, []);
      return;
    }
    await shot("cable");
    const cut = frame((f) => job(f)?.ready);
    if (process.argv.includes("--mouse")) await page.mouse.click(594, 306);
    else await press("f");
    assert.equal(job(await cut).action, "use:shaft");
    await shot("strand");
    await page.waitForTimeout(800);
    await shot("free");
    const { sites } = JSON.parse(
      readFileSync(join(root, "shared/field_world.json"), "utf8"),
    );
    const target = sites.find((s) => s.id === "shaft");
    await walkTo(target, (f) => f.nearby?.[0]?.id === target.id);
    await shot("linn");
    const offer = await open();
    assert.equal(offer.selected, "smith");
    assert.equal(offer.errand.status, "ready");
    await shot("loose-end");
    const payment = frame((f) => f.council?.errand?.status === "done");
    await press("1");
    const receipt = await payment;
    assert.equal(receipt.gold, 37);
    const elin = sites.find((s) => s.id === "warden");
    const leader = receipt.party[receipt.leader];
    const meters = Math.ceil(Math.hypot(elin.x - leader.x, elin.z - leader.z));
    assert(receipt.council.errand.work.includes(`Warden Elin · ${meters} m `));
    assert.equal(receipt.council.question, "");
    await shot("paid");
    const tracking = frame((f) => !f.council && f.pinned === "letter");
    await press("1");
    const tracked = await tracking;
    assert.equal(tracked.gold, receipt.gold);
    assert.equal(tracked.quests.find((q) => q.id === "letter").offer, true);
    await shot("lead");
    assert.deepEqual(errors, []);
    return;
  }
  if (archive) {
    const state = await archive;
    assert.equal(state.recent.length, 8);
    const watch = state.quests.find((q) => q.id === "watch");
    assert(watch.done && watch.gear_id);
    assert.equal(watch.gear_hero_id, "alden");
    assert(!state.recent.some((q) => q.gear_id === watch.gear_id));
    assert.equal(state.party[state.leader].hero_id, "brin");
    await press("j");
    await shot("journal");
    assert(state.inventory.some((piece) => piece.id === watch.gear_id));
    await page.mouse.click(354, 184);
    await shot("done");
    await page.mouse.click(344, 399);
    await shot("entry");
    await page.mouse.click(733, 288);
    await page.mouse.move(40, 40);
    await shot("gloves");
    const fitted = frame((f) =>
      f.inventory?.some(
        (piece) => piece.id === watch.gear_id && piece.owner_id === "alden",
      ),
    );
    await page.mouse.click(1092, 472);
    const result = await fitted;
    assert.equal(result.party[result.leader].hero_id, "brin");
    await page.mouse.move(40, 40);
    await shot("equipped");
    assert.deepEqual(errors, []);
    return;
  }
  if (process.argv.includes("--keepsake")) {
    const state = await frame((f) => f.recent?.length);
    assert.equal(state.recent[0].gear_hero_id, "alden");
    await press("j");
    await page.mouse.click(355, 184);
    await shot("journal");
    await page.mouse.click(734, 428);
    await shot("inspect");
    assert.deepEqual(errors, []);
    return;
  }
  if (shrine) {
    const site = shrine + "_key";
    const initial = await frame((f) => f.nearby?.some((s) => s.id === site));
    assert.equal(initial.pinned, "orchard");
    if (process.argv.includes("--sap")) {
      assert.equal(initial.lights, 7);
      const sample = initial.nearby.find((s) => s.id === site);
      assert.equal(sample.label, "Sample Elm");
      await shot("sample");
      const next = frame(
        (f) =>
          f.quests?.some(
            (q) => q.id === "orchard" && q.action === "use:ash_key",
          ),
        6000,
      );
      await page.mouse.click(130, 232);
      assert.equal((await next).lights, 7);
      await shot("sampled");
      assert.deepEqual(errors, []);
      return;
    }
    assert(!initial.lights);
    const orchard = (state) => state.quests.find((q) => q.id === "orchard");
    assert.equal(orchard(initial).progress, "0 / 3");
    const guide = process.argv.includes("--court-guide");
    if (guide) {
      await page.waitForTimeout(1500);
      await shot("guide");
      await press("m");
      await shot("map");
      await press("m");
    }
    await shot("dormant");
    const turned = frame((f) => f.lights > 0, 6000);
    await press("f");
    const active = await turned;
    const bit = ["elm", "ash", "yew"].indexOf(shrine);
    assert(bit >= 0 && active.lights & (1 << bit));
    assert.equal(active.party[0].x, initial.party[0].x);
    assert.equal(active.party[0].z, initial.party[0].z);
    const count = active.lights.toString(2).replaceAll("0", "").length;
    assert.equal(orchard(active).progress, `${count} / 3`);
    await shot("lit");
    if (process.argv.includes("--tree-journal")) {
      await press("j");
      await shot("tree-journal");
      assert.deepEqual(errors, []);
      return;
    }
    if (guide) {
      await page.waitForTimeout(6900);
      await shot("result");
      await press("m");
      await shot("map-after");
      assert.deepEqual(errors, []);
      return;
    }
    await press("z");
    await page.waitForTimeout(900);
    await shot("detail");
    assert.deepEqual(errors, []);
    return;
  }
  if (carving) {
    const chapter = "bond_" + hero + "_3";
    const initial = await frame((f) => f.party?.length);
    const hunt = initial.quests.find((q) => q.id === chapter);
    const handIn = carvingStage === "rematch";
    if (carvingStage === "nearby") {
      assert.equal(hunt.action, "use:yew_key");
      assert(initial.nearby.some((site) => site.id === "yew_key"));
      await shot("nearby");
      const read = frame(
        (f) =>
          f.quests?.some(
            (q) => q.id === chapter && q.action === "use:amber_arch",
          ),
        6000,
      );
      await page.mouse.click(140, 308);
      const after = await read;
      assert.equal(after.pinned, chapter);
      const row = after.quests.find((q) => q.id === chapter);
      assert(row.lessons.some((l) => l.id === "lesson:yew_key:" + chapter));
      assert(!after.path?.length);
      await shot("read");
      assert.deepEqual(errors, []);
      return;
    }
    const prepare = "lesson:elm_key:" + chapter;
    const track = "lesson:track:yew_key:" + chapter;
    assert.equal(initial.pinned, chapter);
    assert(hunt.lessons.some((lesson) => lesson.id === prepare));
    assert(hunt.lessons.some((lesson) => lesson.id === track));
    const choose = async (id, y) => {
      const response = page.waitForResponse(
        (r) =>
          r.url().startsWith(base + "/step?") &&
          r.ok() &&
          r.request().postDataJSON()?.action === id,
        { timeout: 6000 },
      );
      await page.mouse.click(780, y);
      const state = await (await response).json();
      assert.equal(state.pinned, chapter);
      return state.quests.find((q) => q.id === chapter);
    };
    await press("j");
    await page.mouse.move(854, 453);
    await page.mouse.wheel(0, 110);
    await shot("carvings");
    const prepared = await choose(prepare, handIn ? 348 : 404);
    assert(prepared.lessons.some((l) => l.label.startsWith("Prepared · Elm")));
    await shot("prepared");
    const tracked = await choose(track, handIn ? 404 : 460);
    assert.match(tracked.objective, /Yew/);
    assert(
      tracked.lessons.some((l) => l.label === "Stop tracking Yew carving"),
    );
    await shot("tracking-yew");
    await page.reload({ waitUntil: "commit" });
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    const restored = await frame((f) => f.party?.length, 60000);
    assert.equal(restored.pinned, chapter);
    const resumed = restored.quests.find((q) => q.id === chapter);
    assert.match(resumed.objective, /Yew/);
    assert(resumed.lessons.some((l) => l.label.startsWith("Prepared · Elm")));
    await shot("restored");
    assert.deepEqual(errors, []);
    return;
  }
  if (merchant && mounted) {
    const first = await frame((f) => f.mount?.owned);
    assert.equal(first.nearby[0].id, "market");
    await press("z");
    const unobstructed = async (label) => {
      await press("h");
      await shot(label);
      await press("h");
    };
    await unobstructed("standing");
    const riding = frame((f) => f.mount?.riding);
    await press("F4");
    await riding;
    await page.waitForTimeout(900);
    await unobstructed("mounted");
    const trade = frame((f) =>
      f.events?.some((e) => e.kind === "open" && e.target === "market"),
    );
    await press("f");
    const opened = await trade;
    assert.equal(opened.mount.riding, false);
    assert(!opened.path?.length);
    await shot("trade");
    await press("Escape");
    await unobstructed("farewell");
    await shot("tracker");
    const reopened = frame((f) =>
      f.events?.some((e) => e.kind === "open" && e.target === "market"),
    );
    await page.mouse.move(235, 202);
    await page.mouse.down({ button: "right" });
    await shot("held");
    await page.mouse.up({ button: "right" });
    const clicked = await reopened;
    assert(!clicked.path?.length);
    await shot("clicked");
    await press("Escape");
    await page.mouse.click(92, 326);
    await shot("moved-journal");
    await press("Escape");
    await press("z");
    await page.waitForTimeout(1100);
    await shot("normal");
    await page.mouse.move(760, 390);
    await page.mouse.down();
    await page.mouse.move(530, 390, { steps: 8 });
    await page.mouse.up();
    await shot("orbit");
    await page.mouse.move(720, 380);
    await page.mouse.down({ button: "right" });
    await shot("pending");
    await page.mouse.move(670, 380, { steps: 4 });
    await shot("steering");
    await page.mouse.up({ button: "right" });
    assert.deepEqual(errors, []);
    console.log("PASS trade through the cleared tracker");
    return;
  }
  if (merchant) {
    await page.waitForTimeout(1400);
    await shot("counter");
    const point = portrait ? [270, 698] : [552, 428];
    await page.mouse.move(...point);
    await shot("services");
    const opened = frame((f) =>
      f.events?.some((e) => e.kind === "open" && e.target === "shop_" + hero),
    );
    if (portrait) await page.touchscreen.tap(...point);
    else await page.mouse.click(...point, { button: "right" });
    await opened;
    await page.mouse.move(10, 10);
    await shot("shop");
    if (keyboard && hero === "fenn" && !portrait) {
      await press("Escape");
      await shot("beside");
      const status = await frame((f) => f.nearby?.length);
      assert.equal(status.nearby[0].id, "shop_fenn");
      const trades = [];
      const track = (request) => {
        if (
          request.url().startsWith(base + "/step?") &&
          request.postData()?.includes("use:shop_fenn")
        ) {
          trades.push(request);
        }
      };
      page.on("request", track);
      await page.mouse.click(610, 26, { button: "right" });
      await shot("distant");
      await press("f");
      await shot("early");
      assert.equal(trades.length, 0);
      await press("Escape");
      await shot("cancelled");
      const reopened = frame((f) =>
        f.events?.some((e) => e.kind === "open" && e.target === "shop_fenn"),
      );
      await press("f");
      await reopened;
      page.off("request", track);
      assert.equal(trades.length, 1);
      await shot("reopened");
    }
    const use = (x, y) =>
      portrait ? page.touchscreen.tap(x, y) : page.mouse.click(x, y);
    const fitting = frame((f) => f.storage?.mailbox && f.storage.fitting);
    await use(...(portrait ? [464, 59] : [840, 70]));
    const { storage } = await fitting;
    await shot("mailbox");
    if (hero === "fenn") {
      assert(storage.mail["gear-1"].includes("brin"));
      await use(...(portrait ? [582, 786] : [1130, 323]));
      await shot("recipient");
      const delivered = frame((f) => f.storage?.packs.brin?.used === 1);
      await use(...(portrait ? [410, 925] : [960, 472]));
      await delivered;
      await shot("delivered");
      const gear = JSON.parse(readFileSync(save, "utf8")).Equipment;
      assert.equal(gear.find((g) => g.id === "gear-1").pack_id, "brin");
    }
    assert.deepEqual(errors, []);
    console.log("PASS workshop vendor", hero);
    return;
  }
  if (supply || spring) {
    const site = spring ? "sun_spring" : "brine_2";
    const card = await open();
    assert.equal(card.dismiss, "keep:" + site);
    assert.match(card.question, spring ? /1 to 0/ : /4 to 3/);
    await shot("supplies");
    const declined = frame((f) => !f.council && f.available.includes(site));
    await press("1");
    await declined;
    assert.deepEqual((await open()).replies, card.replies);
    const spent = frame(
      (f) =>
        !f.council &&
        (spring
          ? !f.available.includes(site)
          : f.available.includes("brine_3")),
    );
    await press("2");
    await spent;
    assert.deepEqual(errors, []);
    console.log("PASS route supply review");
    return;
  }
  if (kept) {
    const card = await open();
    assert(card.solved);
    assert.match(
      card.follow_up,
      /\nPledge kept  ·  .+\nAfter the guardian  ·  .+/,
    );
    await shot("kept");
    assert.deepEqual(errors, []);
    console.log("PASS", hero, card.follow_up);
    return;
  }
  if (skip) {
    const card = await open();
    await shot("before-finishing");
    const paths = JSON.parse(
      readFileSync(join(root, "shared/field_memories.json"), "utf8"),
    ).find((entry) => entry.companion === hero).openings;
    const bond = (q) => "Lv " + q.level + " · " + q.name;
    assert(card.question.includes(bond(paths[0])));
    for (const path of paths) assert(card.response.includes(bond(path)));
    assert.equal(card.dismiss, "unpledged:" + hero + ":decline");
    const submitted = [];
    page.on("request", (r) => {
      if (!r.url().includes("/step?") || r.method() !== "POST") return;
      if (r.postDataJSON()?.action === "reply:" + card.replies[1].id)
        submitted.push(r);
    });
    await press("2");
    await shot("review-skip");
    assert.equal(submitted.length, 0);
    for (const cancel of ["Escape", "1"]) {
      const closed = frame((f) => !f.council);
      await press(cancel);
      await closed;
      assert.equal((await open()).question, card.question);
      await page.waitForTimeout(500);
      await press("2");
      assert.equal(submitted.length, 0);
    }
    const next = frame((f) => f.council?.approach);
    await press("Enter");
    assert(!(await next).story.promise);
    await shot("guardian-choice");
    assert.equal(submitted.length, 1);
    assert.deepEqual(errors, []);
    console.log("PASS", hero, "unpledged");
    return;
  }
  if (sequence) {
    const card = await open();
    if (retrySequence) {
      const task = JSON.parse(
        readFileSync(join(root, "shared/field_detours.json"), "utf8"),
      )[hero];
      const first = task.stops[task.sequence[0]].name;
      const missed = "Missed step " + task.sequence.length + " • ";
      assert(card.clue.startsWith("Start again • " + first + "\n" + missed));
      await shot("restart");
      const help = frame((f) => f.council?.errand?.work?.includes("Try next"));
      await press("Enter");
      const answer = (await help).council;
      assert.equal(answer.errand.work, "Try next • " + first);
      assert(answer.clue.startsWith("Start again\n" + missed));
      await shot("advice");
      await press("Escape");
      await press("j");
      await shot("journal");
      assert.deepEqual(errors, []);
      return;
    }
    const record = card.errand.work;
    assert(record && !record.includes("Try next"));
    assert.equal(card.replies[0].id, "detour:" + hero + ":hint");
    await shot("history");
    const clue = frame((f) => f.council?.errand?.work?.includes("Try next"));
    await press("Enter");
    const updated = (await clue).council.errand.work;
    assert(updated.startsWith(record + "\nTry next • "));
    await shot("clue");
    await press("Escape");
    assert.equal((await open()).errand.work, updated);
    await shot("reopened");
    assert.deepEqual(errors, []);
    return;
  }
  if (garden) {
    const order = await frame((f) => f.pinned === "brew");
    const brew = order.quests.find((q) => q.id === "brew");
    assert.match(brew.objective, /Harvest Wild sage/);
    assert.match(brew.description, /Kingfisher Camp/);
    await press("j");
    await shot("garden");
    assert.deepEqual(errors, []);
    return;
  }
  if (commission) {
    await shot("tracking");
    const arrival = frame((f) => f.council);
    if (crafter && portrait) await page.touchscreen.tap(136, 364);
    else await page.mouse.click(132, crafter ? 302 : 231);
    const result = await arrival;
    await shot("order");
    const order = shipment ? "bond_fenn_2" : "brew";
    const artisan = shipment ? "fenn" : "mira";
    assert.equal(result.council.selected, order);
    assert(
      result.council.replies.some((r) =>
        r.id.startsWith("commission:" + order + ":0"),
      ),
    );
    if (shipment) assert.match(result.council.errand.work, /4g fees/);
    if (crafter) {
      assert.equal(
        result.council.replies[1].id,
        "crafter:" + order + ":" + artisan,
      );
      if (process.argv.includes("--pay")) {
        const paid = frame(
          (f) =>
            f.council?.errand?.status === "ready" &&
            f.council.selected === order,
        );
        await press("1");
        const after = await paid;
        assert.equal(after.leader, result.leader);
        assert.equal(after.gold, result.gold - 2);
        await shot("paid");
        assert.deepEqual(errors, []);
        console.log("PASS paid commission");
        return;
      }
      const switchLead = frame(
        (f) => !f.council && f.party[f.leader].hero_id === artisan,
      );
      if (keyboard || shipment) await press("2");
      else if (portrait) await page.touchscreen.tap(374, 990);
      else await page.mouse.click(905, 542);
      const after = await switchLead;
      assert.equal(after.gold, result.gold);
      assert.equal(after.pinned, order);
      assert(!after.path?.length);
      assert.equal(after.quests.find((q) => q.id === order).recipe, "brew");
      await shot("craft");
      assert.deepEqual(errors, []);
      console.log("PASS manual craft handoff");
      return;
    }
    await press("Escape");
    assert.equal((await open()).selected, "cloth");
    await shot("patch");
    assert.deepEqual(errors, []);
    console.log("PASS commission and reward");
    return;
  }
  if (bench) {
    const before = await frame((f) => f.nearby?.length);
    await shot("bench");
    assert.equal(before.nearby[0].id, "story:project:" + hero + ":bench");
    const work = await open();
    assert.equal(work.replies.length, 2);
    await shot("payment");
    const paid = frame((f) => f.council?.solved);
    const choice = process.argv.includes("--materials") ? 2 : 1;
    await press(String(choice));
    const result = await paid;
    assert(result.council.reward.includes(work.replies[choice - 1].label));
    assert(!result.town_work.tasks?.length);
    await shot("receipt");
    await press("Escape");
    const closed = await frame((f) => !f.council);
    assert(!closed.nearby.some((o) => o.id === before.nearby[0].id));
    assert.deepEqual(errors, []);
    console.log("PASS", hero, result.council.reward);
    return;
  }
  if (visit || hints) await shot("instructor");
  if (visit && hints) {
    const { nearby, story } = await frame((f) => f.nearby?.length >= 2);
    assert.equal("use:" + nearby[0].id, story.instructor);
    assert.equal(nearby[1].id, "story:project:" + hero + ":hall");
    const project = JSON.parse(
      readFileSync(join(root, "shared/field_town_projects.json"), "utf8"),
    ).towns[hero];
    const task = project.tasks.find((entry) => entry.at === "hall");
    const offered = frame((f) => f.council?.question === task.clue);
    const [x, y] = portrait ? [680, 880] : [1140, 630];
    if (keyboard) await page.mouse.click(x, y);
    else await page.touchscreen.tap(x, y);
    const work = (await offered).council;
    assert.equal(work.name, project.title);
    assert.deepEqual(
      work.replies.map((r) => r.label),
      task.options,
    );
    await shot("project");
    const retry = frame((f) => f.council?.response === task.retry);
    await press(String(3 - task.correct));
    assert(!(await retry).council.solved);
    await shot("retry");
    const done = frame((f) => f.council?.solved);
    await press(String(task.correct));
    const result = (await done).council;
    assert(result.response.includes(task.result) && result.follow_up);
    await shot("work-result");
    const pin = frame((f) => !f.council && f.guidance === "@work");
    await press("1");
    const marked = await pin;
    const route = marked.town_work.route;
    assert(route.next_site && result.follow_up.includes(route.objective));
    assert(!marked.path?.length);
    await shot("tracked");
    await press("m");
    await shot("work-map");
    await press("Escape");
    await press("r");
    await shot("project-roster");
    if (hero === "alden" && !portrait && !keyboard) {
      const changed = frame(
        (f) =>
          f.guidance === "@work" &&
          f.town_work.route.next_site !== route.next_site,
      );
      await page.touchscreen.tap(704, 409);
      const other = await changed;
      assert.equal(other.town_work.route.progress, "Healer");
      assert(!other.path?.length);
      await shot("switched");
      await press("r");
      await shot("roster-switched");
    }
    await press("Escape");
  }
  if (hints) {
    const { council } = JSON.parse(
      readFileSync(join(root, "shared/field_origins.json"), "utf8"),
    ).stories.find((d) => d.id === hero);
    let card = await open();
    assert.equal(card.replies.length, 3);
    for (const attempt of [1, 2]) {
      const index = (council.correct + 3 - attempt) % 3;
      const slot = card.replies.findIndex((r) => r.id === hero + "-" + index);
      assert(slot >= 0);
      const updated = frame(
        (f) => f.council?.response === council.hints[index],
      );
      await press(String(slot + 1));
      card = (await updated).council;
      assert.equal(card.replies.length, 3 - attempt);
      await shot("hint-" + attempt);
      await press("Escape");
      await frame((f) => !f.council);
      card = await open();
      assert.equal(card.response, council.hints[index]);
    }
    const taught = frame((f) => f.council?.solved);
    await press("1");
    const { council: result, recent } = await taught;
    assert(result.reward && result.replies.length === 2);
    assert.equal(result.clue, council.response);
    assert.equal(result.reward, card.reward);
    assert.equal(recent[0].loot, result.reward);
    assert(!recent[0].gear_id);
    await shot("training");
    await press("Escape");
    await frame((f) => !f.council);
    const again = await open();
    assert(again.solved && !again.reward);
    assert.deepEqual((await frame((f) => f.council)).recent, recent);
    assert.deepEqual(errors, []);
    console.log("PASS", hero, result.reward);
    return;
  }
  if (ledger) {
    const { reprise } = JSON.parse(
      readFileSync(join(root, "shared/field_vault.json"), "utf8"),
    );
    const offer = await open();
    assert(offer.question.includes("Level " + reprise.level));
    assert.equal(offer.replies.length, reprise.routes.length);
    for (const [i, route] of reprise.routes.entries()) {
      assert(offer.replies[i].label.startsWith("Accept " + route.name));
      assert(offer.replies[i].preview.includes("Reward"));
    }
    await shot("offer");
    await press("Escape");
    assert.notEqual((await frame(() => true)).pinned, "bell_diver");
    const second = await open();
    assert.deepEqual(second.replies, offer.replies);
    await press(portrait ? "2" : "1");
    await frame((f) => f.pinned === "bell_diver");
    await shot("accepted");
    assert.deepEqual(errors, []);
    return;
  }
  if (localStop) {
    const id = "detour_" + hero + "_" + localStop;
    const mask = 1 << (localStop - 1);
    const following = "detour_" + hero + (localStop === 1 ? "_2" : "_1");
    const plan = JSON.parse(
      readFileSync(join(root, "shared/field_detours.json"), "utf8"),
    )[hero];
    const stop = plan.stops[localStop];
    const here = await frame((f) => f.nearby?.some((o) => o.id === id));
    if (process.argv.includes("--station-map")) {
      assert.equal(here.guidance, "detour_" + hero);
      assert(here.detour.stations.includes(id));
      await press("m");
      await shot("stations");
      const point = portrait ? [230, 865] : [1020, 261];
      const row = () =>
        page.screenshot({
          clip: {
            x: point[0] - 72,
            y: point[1] - 16,
            width: 144,
            height: 32,
          },
        });
      const select = () =>
        portrait ? page.touchscreen.tap(...point) : page.mouse.click(...point);
      await select();
      await shot("station-selected");
      const focused = await row();
      await select();
      await shot("station-cleared");
      assert(!(await row()).equals(focused), "Station row did not toggle");
      await select();
      await shot("station-restored");
      assert((await row()).equals(focused), "Station selection did not return");
      await press("Escape");
      const back = await frame(() => true);
      assert.equal(back.guidance, here.guidance);
      assert.equal(back.party[0].x, here.party[0].x);
      assert.equal(back.party[0].z, here.party[0].z);
      assert(!back.path?.length);
      assert.deepEqual(back.detour, here.detour);
      assert.deepEqual(errors, []);
      console.log("PASS", hero, stop.name);
      return;
    }
    if (plan.mode === "links") {
      const changed = plan.links[localStop - 1];
      const preview = (state, label) => {
        assert(!state.detour.destination);
        const affected = plan.stops
          .slice(1)
          .filter((_, i) => changed & (1 << i))
          .map((s) => s.name + " → " + label);
        assert.equal(
          state.nearby.find((o) => o.id === id).preview,
          affected.join("\n"),
        );
      };
      preview(here, plan.litLabel);
      const inspectValve = process.argv.includes("--inspect-valve");
      if (inspectValve) {
        assert.equal(id, "detour_rook_1");
        await page.mouse.move(650, 355);
        for (let i = 0; i < 5; i++) await page.mouse.wheel(0, 100);
        await page.waitForTimeout(550);
      }
      await shot("before");
      for (const lit of [changed, 0]) {
        const change = frame((f) => f.detour?.lit === lit);
        if (inspectValve)
          await page.mouse.click(lit ? 512 : 445, lit ? 169 : 64, {
            button: "right",
          });
        else if (portrait) await page.touchscreen.tap(640, 866);
        else await press("f");
        const result = await change;
        preview(result, lit ? plan.darkLabel : plan.litLabel);
        assert.equal(result.party[0].x, here.party[0].x);
        assert.equal(result.party[0].z, here.party[0].z);
        assert(!result.path?.length);
        await shot(lit ? "switched" : "restored");
        await shot(lit ? "open" : "closed");
      }
      assert.deepEqual(errors, []);
      return;
    }
    assert.equal(here.detour.destination, id);
    if (stop.firstBasket) {
      const delivery = here.nearby.find((o) => o.id === id);
      assert(delivery.preview.startsWith(stop.name + "\nAt turn-in · "));
      await shot("delivery");
      await press("j");
      await shot("first-basket");
      assert(here.quests[0].description.includes(stop.firstBasket.tip));
      const choices = here.quests[0].other_stops;
      assert.equal(choices.length, 2);
      assert(choices.every((s) => s.preview));
      if (keyboard !== portrait) {
        const changed = frame((f) => f.detour?.destination === choices[0].id);
        if (portrait) await page.touchscreen.tap(167, 697);
        else await page.mouse.click(714, 316);
        const result = await changed;
        assert(!result.detour.lit);
        assert.equal(result.detour.cargo, hero);
        assert(!result.path?.length);
        assert(result.quests[0].description.includes(choices[0].preview));
        assert(!result.quests[0].description.includes(stop.firstBasket.tip));
        await shot("new-stop");
        assert.equal(
          result.nearby.find((o) => o.id === id).preview,
          delivery.preview,
        );
        await press("j");
        await shot("off-route");
        const delivered = frame((f) => f.detour?.lit === mask);
        if (keyboard) await press("f");
        else await page.touchscreen.tap(640, 866);
        const after = await delivered;
        assert(!after.detour.cargo);
        assert(after.quests[0].description.includes(stop.firstBasket.line));
        await shot("delivered");
      }
      assert.deepEqual(errors, []);
      return;
    }
    const option = here.nearby.find((o) => o.id === id);
    assert(here.quests[0].objective.startsWith(option.label));
    if (process.argv.includes("--close")) {
      await page.mouse.move(600, 370);
      for (let n = 0; n < 4; n++) await page.mouse.wheel(0, -100);
    }
    const interact = async () => {
      if (!process.argv.includes("--pointer")) return press("f");
      assert.equal(localStop, 3);
      assert(!process.argv.includes("--close"));
      const [x, y] = portrait
        ? [548, hero === "mira" ? 225 : 235]
        : [724, hero === "mira" ? 84 : 135];
      if (keyboard) await page.mouse.click(x, y, { button: "right" });
      else await page.touchscreen.tap(x, y);
    };
    await shot("local");
    const working = frame((f) =>
      hero === "mira" ? f.council?.brush : f.detour?.lit === mask,
    );
    await interact();
    const next = await working;
    assert.equal(next.detour.destination, id);
    await shot("choice");
    if (hero === "mira") {
      const brushed = frame((f) => f.detour?.work?.includes("Collect pollen"));
      if (keyboard || localStop !== 3)
        await press(String(stop.brush.correct + 1));
      else if (portrait)
        await page.touchscreen.tap(380, 655 + 91 * stop.brush.correct);
      else await page.touchscreen.tap(285, 410 + 70 * stop.brush.correct);
      await brushed;
      await shot("collect");
    } else {
      assert(!next.detour.cargo);
    }
    const resume = frame(
      (f) => f.detour?.lit === mask && f.detour.destination === following,
    );
    await interact();
    const result = await resume;
    if (hero === "oren") assert.equal(result.detour.cargo, hero);
    assert.equal(result.quests[0].progress, "1 / 3");
    await page.waitForTimeout(650);
    await shot("resume");
    if (process.argv.includes("--reload")) {
      await page.reload({ waitUntil: "commit" });
      await page
        .locator("#arrival")
        .waitFor({ state: "detached", timeout: 120000 });
      const restored = await frame((f) => f.party?.length, 60000);
      assert.equal(restored.detour.lit, mask);
      assert.equal(restored.detour.destination, following);
      await shot("restored");
    }
    if (keyboard) await press("j");
    else if (portrait) await page.touchscreen.tap(130, 220);
    else await page.touchscreen.tap(130, 184);
    await shot("journal");
    assert.deepEqual(errors, []);
    return;
  }
  if (firstOffer) {
    await frame((f) => f.first_steps);
    await shot("before");
    const offer = await open(!keyboard && [710, 312]);
    assert.equal(offer.errand.status, "offer");
    assert.equal(offer.replies[0].id, "detour:alden:accept");
    await shot("offer");
    const accepted = frame((f) => f.council?.errand?.status === "active");
    if (keyboard) await press("Enter");
    else await page.touchscreen.tap(620, 624);
    const active = await accepted;
    assert(!active.first_steps);
    assert.equal(active.pinned, "detour_alden");
    await press("Escape");
    await shot("tracking");
    if (process.argv.includes("--bearing")) {
      await page.mouse.move(620, 370);
      await page.mouse.down();
      await page.mouse.move(1000, 370, { steps: 12 });
      await page.mouse.up();
      await shot("rotated");
      await press("Home");
      await shot("reset");
      await page.mouse.click(1085, 187);
      await page.waitForTimeout(300);
      await page.mouse.click(850, 337);
      await shot("disabled");
      await press("Escape");
      const still = await frame((f) => f.pinned === active.pinned);
      assert.equal(still.party[0].x, active.party[0].x);
      assert.equal(still.party[0].z, active.party[0].z);
      assert.deepEqual(errors, []);
      return;
    }
    assert.match(active.quests[0].description, /sickle/);
    if (keyboard) {
      await press("j");
      await shot("work-journal");
      await press("Escape");
    }
    const reopened = await open([710, 220]);
    assert.equal(reopened.errand.status, "active");
    assert.match(reopened.clue, /sickle/);
    await shot("reopened");
    if (keyboard) {
      await press("Escape");
      const bed = active.detour.destination;
      const { alden } = JSON.parse(
        readFileSync(join(root, "shared/field_detours.json"), "utf8"),
      );
      const offset = active.party[active.leader].x + 1.1;
      const walk = async ({ x, z }, arrival = 1.1) => {
        const held = new Set();
        try {
          for (let step = 0; step < 200; step++) {
            const state = await frame((f) => f.party?.length);
            const at = state.party[state.leader];
            const dx = x + offset - at.x;
            const dz = z - at.z;
            const gap = Math.hypot(dx, dz);
            if (gap < arrival) return;
            const a = Math.round((Math.atan2(dz, dx) - 0.361) / (Math.PI / 4));
            const keys = ["e", "es", "s", "qs", "q", "qw", "w", "ew"][
              (a + 8) % 8
            ];
            for (const key of held) {
              if (!keys.includes(key)) {
                await page.keyboard.up(key);
                held.delete(key);
              }
            }
            for (const key of keys) {
              if (!held.has(key)) {
                await page.keyboard.down(key);
                held.add(key);
              }
            }
          }
          await shot("blocked");
          assert.fail("Could not reach " + JSON.stringify({ x, z }));
        } finally {
          for (const key of held) await page.keyboard.up(key);
        }
      };
      const wheat = alden.bakery.sites.find(
        (_, i) => bed === "detour_alden_work_" + i,
      );
      assert.ok(wheat);
      await walk(wheat);
      await frame(
        (f) => !f.path?.length && f.nearby?.some((s) => s.id === bed),
      );
      await shot("approach-bed");
      if (process.argv.includes("--interrupt")) {
        const started = frame((f) => f.gathering === bed);
        await press("f");
        await started;
        const stopped = frame(
          (f) => !f.gathering && f.message?.includes("Stand still"),
        );
        await page.keyboard.down("w");
        try {
          const result = await stopped;
          assert.equal(result.detour.harvest?.[bed] ?? 0, 0);
        } finally {
          await page.keyboard.up("w");
        }
        await shot("interrupted");
      }
      for (let count = 1; count <= 3; count++) {
        const gathered = frame((f) => f.detour?.harvest?.[bed] === count);
        if (count === 1 && process.argv.includes("--jump-harvest")) {
          await press("Space");
          const working = frame((f) => f.gathering === bed);
          await page.keyboard.press("f");
          await working;
          await page.screenshot({ path: join(dir, "airborne.png") });
        } else {
          await press("f");
        }
        if (count === 1) await shot("cutting");
        const next = await gathered;
        if (count === 3) {
          assert.match(next.quests[0].objective, /Grind flour/);
          await shot("mill");
        }
      }
      if (process.argv.includes("--bread")) {
        const job = async (site, name) => {
          await walk(site);
          if (name === "baking") {
            const atOven = await frame((f) =>
              f.nearby?.some((o) => o.id === f.detour?.destination),
            );
            const oven = atOven.nearby.find(
              (o) => o.id === atOven.detour.destination,
            );
            assert.match(oven.preview, /First basket bonus/);
            for (const stop of alden.stops.slice(1)) {
              assert.ok(oven.preview.includes(stop.name));
            }
          }
          await shot(name + "-arrival");
          const started = frame((f) => f.gathering === f.detour.destination);
          await press("f");
          const work = await started;
          const done = frame((f) => f.detour.destination !== work.gathering);
          await shot(name);
          return done;
        };
        const flour = await job(alden.bakery.sites[2], "grinding");
        assert.match(flour.quests[0].objective, /Bake bread/);
        const bread = await job(alden.bakery.sites[3], "baking");
        assert.equal(bread.detour.cargo, "alden");
        assert.match(
          bread.message,
          /Deliver to Gull oven or choose another island/,
        );
        await shot("basket");
        const kitchen = alden.stops[2];
        assert.equal(bread.detour.destination, "detour_alden_1");
        for (const [x, z] of alden.paths[1]) {
          const host = alden.stops[0];
          const atKit = x === host.x && z === host.z;
          await walk({ x, z }, atKit ? 1.65 : 1.1);
        }
        await walk(kitchen);
        await shot("island");
        const local = await frame(
          (f) => f.detour?.destination === "detour_alden_2",
        );
        assert.equal(local.quests[0].objective, "Deliver to " + kitchen.name);
        const delivered = frame((f) => f.detour?.lit === 2);
        await press("f");
        const receipt = await delivered;
        assert(!receipt.detour.cargo);
        assert.match(receipt.message, /Cut wheat/);
        assert.equal(receipt.quests[0].progress, "1 / 3");
        assert(
          receipt.quests[0].description.includes(
            "Delivered to " + kitchen.name,
          ),
        );
        await shot("delivered");
        await press("j");
        await shot("delivery-journal");
        await press("Escape");
        const listing = page.waitForResponse(
          (r) => r.url().includes("list=1") && r.ok(),
        );
        await press("F8");
        const [adventure] = await (await listing).json();
        assert.equal(adventure.location, kitchen.name);
        assert.equal(adventure.recap, kitchen.firstBasket.line);
        assert.match(adventure.objective, /Cut wheat/);
        await shot("delivery-saved");
        await page.setViewportSize({ width: 840, height: 1020 });
        await shot("delivery-portrait");
        await press("F8");
        await frame((f) => f.detour?.lit === 2 && !f.detour?.cargo);
      }
    }
    assert.deepEqual(errors, []);
    console.log("PASS first offer", active.detour.work);
    return;
  }
  if (benched) {
    const { errand } = await open();
    await shot("benched");
    console.log(errand.item, errand.bonus);
    assert.equal(errand.status, "ready");
    assert.match(errand.bonus, /Brin .*\+1 power.*-\d+ ward/);
    assert.deepEqual(errors, []);
    return;
  }
  if (relic) {
    const resume = async (key) => {
      const resumed = page.waitForResponse(
        (r) =>
          r.url().startsWith(base + "/step?") &&
          r.ok() &&
          r.request().postDataJSON()?.resume_menu,
      );
      await press(key);
      await resumed;
    };
    const adventure = async (label) => {
      const listing = page.waitForResponse(
        (r) => r.ok() && new URL(r.url()).searchParams.has("list"),
      );
      await press("F8");
      const [saved] = await (await listing).json();
      await shot(label);
      await resume("F8");
      return saved;
    };
    if (hero === "brin" && keyboard && !portrait) {
      const saved = await adventure("reward-save");
      assert.match(saved.recap, /Choose a relic/);
      await press("F9");
      await page.waitForTimeout(600);
      await resume("Escape");
      await press("j");
      await shot("pouch-journal");
      const review = frame((f) => f.council?.dismiss === "contract:stay");
      await page.mouse.click(980, 578);
      const exit = (await review).council;
      assert.match(exit.clue, /Bell ash · \d+ m northeast/);
      assert.match(exit.clue, /battlefield/);
      await shot("pouch-exit");
      await press("Escape");
    }
    const card = await open();
    assert.match(card.question, /Choose a relic.*Next contract · Lv 8/);
    assert.match(card.question, /glowing pouch/);
    assert.equal(card.errand.choices.length, 2);
    for (const choice of card.errand.choices) assert(choice.next_hunt);
    await shot("relics");
    await press("2");
    await shot("alternative");
    const home = frame((f) => !f.contract_id && f.contracts?.length);
    await press("Enter");
    const camp = await home;
    assert(camp.contracts.some((c) => c.id === hero && c.clears === 1));
    await shot("camp");
    if (hero === "brin" && !portrait) {
      assert(
        camp.loot.some(
          (p) => p.near && p.items.some((i) => i.name === "Bell ash"),
        ),
      );
      const route = card.errand.choices[1].next_hunt;
      const offer = camp.contracts.find((c) => c.id === hero);
      assert.equal(offer.objective, route);
      assert(!offer.description.includes(route));
      await press("r");
      await page.mouse.click(328, 183);
      await shot("offer");
      const booked = frame((f) =>
        f.contracts?.some((c) => c.id === hero && c.booked),
      );
      await page.mouse.click(865, 578);
      const booking = (await booked).contracts.find((c) => c.id === hero);
      assert.equal(booking.objective, "Ready to depart · " + route);
      await shot("booked");
      if (keyboard) {
        await press("Escape");
        const saved = await adventure("booked-save");
        assert.equal(saved.objective, booking.objective);
        assert.match(saved.recap, /Open Roster/);
        await press("r");
        await page.mouse.click(328, 183);
        await page.waitForTimeout(450);
      }
      const arrival = frame((f) => f.contract_id === hero);
      await page.mouse.click(760, 580);
      assert.equal((await arrival).story.objective, route);
      await shot("arrival");
      await press("Enter");
      await shot("tracker");
    }
    assert.deepEqual(errors, []);
    console.log("PASS", hero, card.errand.choices[1].next_hunt);
    return;
  }
  if (reward) {
    if (keyboard) {
      await frame((f) => f.quests?.[0]?.turn_in_place);
      await shot("return-giver");
      await press("j");
      await shot("return-journal");
      await press("Escape");
    }
    const card = await open();
    assert.equal(card.errand.status, "ready");
    assert.equal(card.errand.choices.length, 2);
    await shot("rewards");
    await page.setViewportSize({ width: 844, height: 390 });
    await shot("wide");
    const choose = async (key, x, y) => {
      if (keyboard || hero !== "alden") await press(key);
      else await page.touchscreen.tap(x, y);
    };
    await choose("1", 516, 198);
    await shot("picked");
    await page.setViewportSize({ width: 390, height: 844 });
    await shot("portrait");
    await choose("2", 185, 628);
    await shot("changed");
    assert.equal(
      (await frame((f) => f.council)).council.errand.status,
      "ready",
    );
    const paid = frame((f) => f.council?.errand?.status === "done");
    await choose("Enter", 125, 703);
    const { council } = await paid;
    assert.equal(council.errand.received, card.errand.choices[1].name);
    await shot("paid");
    assert.deepEqual(errors, []);
    console.log("PASS", hero, council.errand.received);
    return;
  }
  if (seal) {
    const card = await open();
    await shot("seal");
    assert.equal(card.selected, "levy");
    assert.equal(card.errand.status, "ready");
    if (process.argv.includes("--unclaimed")) {
      if (paired) assert.match(card.clue, /caught them together/);
      assert.equal(card.replies[0].id, "review_clue:levy");
      assert.equal(card.errand.optional_loot.name, "Stolen toll seal");
      const review = frame(
        (f) => f.council?.replies?.[0]?.id === "forfeit:levy",
      );
      await press("1");
      const choice = (await review).council;
      assert.match(choice.errand.work, /8 bonus gold.*saving 3 gold/);
      await shot("review");
      if (portrait) {
        await press("m");
        await shot("map");
      } else {
        const paid = frame((f) => f.council?.errand?.status === "done");
        await press("Enter");
        assert.equal((await paid).council.errand.gold, 36);
        await shot("declined");
      }
      assert.deepEqual(errors, []);
      return;
    }
    assert.match(card.clue, /3 gold less for each single coach ride/);
    assert.doesNotMatch(card.clue, /bring me/i);
    const paid = frame((f) => f.council?.errand?.status === "done");
    await press("1");
    const { council } = await paid;
    assert.match(council.clue, /Single coach rides now cost 3 gold less/);
    if (paired) {
      assert.equal(council.errand.gold, 44);
      assert.match(council.clue, /single pass for both posts/);
    }
    assert.equal(council.replies[0].id, "topic:bells");
    assert.match(council.clue, /Guard the first strike/);
    await shot("discount");
    const next = frame((f) => f.council?.selected === "bells");
    await press("1");
    assert.equal((await next).council.errand.status, "offer");
    await shot("chord");
    assert.deepEqual(errors, []);
    console.log("PASS recovered toll seal");
    return;
  }
  if (supper || watchSupper) {
    const card = await open();
    await shot("supper");
    assert.equal(card.selected, "soup");
    assert.equal(card.errand.status, "ready");
    const paid = frame((f) => f.council?.errand?.status === "done");
    await press("1");
    const { council } = await paid;
    if (watchSupper) {
      const ready = watchSupper === "ready";
      assert.match(council.clue, ready ? /Lamps bob/ : /Keep a bowl/);
      assert.doesNotMatch(council.clue, /still on the far bank/);
      await shot("receipt");
      const review = frame(
        (f) =>
          f.council?.selected === "watch" &&
          f.council.errand?.status === watchSupper,
      );
      await press("1");
      await review;
      await shot("watch");
      if (letters) {
        const delivery = frame(
          (f) =>
            f.council?.selected === "watch" &&
            f.council.errand?.status === "done",
        );
        await press("1");
        const receipt = await delivery;
        const choices = receipt.council.replies;
        await shot("letters");
        assert.deepEqual(
          choices.map((choice) => choice.id),
          ["track:waterline", "track:mine", "track:orchard"],
        );
        assert.match(
          choices[0].preview,
          /^Lv 2 · Tess the Weaver · \d+ m northwest\n“/,
        );
        assert.match(
          choices[1].preview,
          /^Lv 4 · Miner Linn · \d+ m northeast\nRoad patrol · Lv 4 Hoist Rigger\n“/,
        );
        assert.match(
          choices[2].preview,
          /^Lv 6 · Old Tor · \d+ m north\nRoad patrol · Lv 3 Briar Wolf\n“/,
        );
        const track = frame((f) => !f.council && f.pinned === "waterline");
        if (portrait && !keyboard) await page.touchscreen.tap(380, 730);
        else await press("1");
        const tracked = await track;
        assert.equal(tracked.gold, receipt.gold);
        const leader = receipt.party[receipt.leader];
        assert.equal(tracked.party[tracked.leader].x, leader.x);
        assert.equal(tracked.party[tracked.leader].z, leader.z);
        assert(!tracked.path?.length);
        for (const id of ["waterline", "mine", "orchard"]) {
          assert.equal(tracked.quests.find((q) => q.id === id).offer, true);
        }
        await shot("tracked");
      }
      assert.deepEqual(errors, []);
      return;
    }
    await shot("quarry");
    assert.match(council.clue, /empty stools/);
    assert.match(council.clue, /quarry/);
    assert.deepEqual(errors, []);
    return;
  }
  if (risk) {
    const controls = phone
      ? {
          talk: [300, 680],
          ArrowDown: [190, 360],
          ArrowUp: [190, 310],
          Enter: [125, 780],
          Escape: [190, 780],
        }
      : {
          talk: [654, 874],
          ArrowDown: [420, 534],
          ArrowUp: [420, 486],
          Enter: [330, 1101],
          Escape: [410, 1101],
        };
    const choose = async (key) => {
      if (keyboard) return press(key);
      await page.touchscreen.tap(...controls[key]);
      await page.waitForTimeout(240);
    };
    const talk = async () => {
      if (keyboard) return open();
      const reply = frame((f) => f.events?.some((e) => e.kind === "council"));
      await choose("talk");
      return (await reply).council;
    };
    await shot("before");
    const first = await talk();
    assert.deepEqual(
      first.topics.map((topic) => topic.level),
      [3, 5],
    );
    assert.equal(first.selected, "nettle");
    await shot("offers");
    const higher = frame((f) => f.council?.selected === "cache");
    await choose("ArrowDown");
    const offer = await higher;
    assert.equal(offer.council.errand.status, "offer");
    assert(!offer.path?.length);
    await shot("risk");
    const lower = frame((f) => f.council?.selected === "nettle");
    await choose("ArrowUp");
    assert.equal((await lower).council.errand.status, "offer");
    const confirmed = frame((f) => f.council?.selected === "cache");
    await choose("ArrowDown");
    assert.equal((await confirmed).council.errand.status, "offer");
    const pinned = frame((f) => f.pinned === "cache");
    await choose("Enter");
    const accepted = await pinned;
    if (accepted.council) {
      assert.equal(accepted.council.errand.status, "active");
      await shot("in-progress");
      await choose("Escape");
      const tracked = await frame((f) => f.pinned === "cache");
      assert(!tracked.path?.length);
    }
    assert(!accepted.path?.length);
    assert.equal(accepted.party[0].x, offer.party[0].x);
    assert.equal(accepted.party[0].z, offer.party[0].z);
    await shot("accepted");
    const reopened = await talk();
    assert.equal(reopened.selected, "cache");
    assert.equal(reopened.errand.status, "active");
    assert.deepEqual(errors, []);
    console.log(
      "PASS review both offers and accept higher quest without moving",
    );
    return;
  }
  if (gatheringCheck === "banks") {
    const state = await frame((f) => f.pinned === "brine_watch");
    const hunt = state.quests.find((q) => q.id === state.pinned);
    assert.equal(hunt.steps_done, 2);
    assert.equal(hunt.ready, false);
    assert.equal(hunt.action, "use:brine_pack2_ground");
    assert(!state.path?.length);
    await shot("east-bank");
    const host = await open();
    assert.equal(host.errand.status, "active");
    assert.equal(host.question, "Brine Wolves 1/2 · Tide Bats 1/2");
    assert.equal(host.errand.item, "Brown trout ×2");
    assert.equal(host.errand.icon, "fish");
    assert.match(hunt.reward, /Brown trout ×2/);
    assert(!hunt.prize);
    await shot("banks");
    assert.deepEqual(errors, []);
    console.log("PASS west bank cleared and east bank outstanding");
    return;
  }
  if (gatheringCheck) {
    const [quest, site, x, y, label] = {
      sprigs: ["nettle", "moss_east", 942, 299, "east"],
      "fish-order": ["brew", "millrace", 1027, 307, "bank"],
      "watch-chest": ["cache", "abbey", 942, 326, "chest"],
    }[gatheringCheck];
    const first = await frame((f) => f.quests?.some((q) => q.id === quest));
    const order = first.quests.find((q) => q.id === quest);
    assert(order.manual_sites.includes(site));
    if (quest === "nettle")
      assert.deepEqual(order.manual_sites, ["moss", "moss_east"]);
    if (quest === "cache") assert.equal(order.action, "use:crown");
    if (quest === "brew") {
      assert.equal(order.next_site, "camp");
      assert(order.search_nearby);
    }
    const actions = [];
    page.on("request", (r) => {
      if (r.url().includes("/step?") && r.postData()) {
        const cmd = r.postDataJSON();
        if (cmd.action || cmd.go) actions.push(cmd.action || "travel");
      }
    });
    await page.mouse.move(x, y);
    if (quest === "brew") await shot("ripples");
    await page.mouse.click(x, y, { button: "right" });
    await shot(label);
    const stopped = await frame((f) => f.party?.length);
    assert(!stopped.path?.length && !stopped.gathering);
    assert.equal(stopped.party[0].x, first.party[0].x);
    assert.equal(stopped.party[0].z, first.party[0].z);
    if (quest === "brew") {
      await page.mouse.click(134, 239);
      await shot("camp-map");
      await press("m");
      await shot("back-at-bank");
    }
    assert.deepEqual(actions, []);
    assert.deepEqual(errors, []);
    console.log("PASS manual approach", site);
    return;
  }
  if (nettle) {
    const objective = (f) =>
      f.quests?.find((q) => q.id === "nettle")?.objective;
    const waiting = await frame((f) => /returns in [1-9]s/.test(objective(f)));
    assert(!waiting.path?.length);
    await shot("nettle-return");
    const live = await frame(
      (f) => /^Hunt the moss jelly/i.test(objective(f)),
      30000,
    );
    assert(!live.path?.length);
    await shot("nettle-hunt");
    assert.deepEqual(errors, []);
    console.log("PASS lantern patrol return");
    return;
  }
  if (earlyPatrol && !patrol) {
    const first = await frame((f) => f.story?.offer);
    const offer = await open();
    assert.equal(offer.replies[0].id, "opening:" + hero);
    assert.match(offer.question, /Returns within \d+s of accepting/);
    await shot("return-offer");
    await press("Escape");
    const declined = await frame((f) => f.story?.offer && !f.council);
    assert.equal(declined.story.progress, first.story.progress);
    await open();
    const accepted = frame((f) => f.story?.id === hero && !f.story.offer);
    await press("Enter");
    const active = await accepted;
    assert.match(active.story.objective, /returns in \d+s/);
    assert(!active.path?.length);
    await shot("return-active");
    await frame(
      (f) => f.story?.objective === offer.question.split("\n")[0],
      20000,
    );
    await shot("return-live");
    assert.deepEqual(errors, []);
    console.log("PASS early patrol", hero);
    return;
  }
  if (quarryReturn) {
    await frame((f) => f.party?.length === 3, 30000);
    const card = await open();
    assert.equal(card.selected, "mine");
    assert.equal(card.errand.status, "ready");
    if (paired) await shot("hoist-ready");
    const paid = frame((f) => f.council?.errand?.status === "done");
    await press("Enter");
    const receipt = await paid;
    if (paired) {
      assert.match(card.clue, /rope held/);
      assert.match(receipt.council.clue, /cage reaches the rail/);
    }
    await shot("toll-lead");
    if (hoist) {
      await press("Escape");
      await page.screenshot({ path: join(dir, "start.png") });
      await shot("moving");
      await shot("mid");
      await page.waitForTimeout(2300);
      await shot("raised");
      await page.waitForTimeout(3200);
      await shot("crew");
      await page.reload({ waitUntil: "commit" });
      await page
        .locator("#arrival")
        .waitFor({ state: "detached", timeout: 120000 });
      const resumed = await frame((f) => f.party?.length === 3, 60000);
      assert(resumed.quests.some((q) => q.id === "mine" && q.done));
      await shot("resume");
      assert.deepEqual(errors, []);
      console.log("PASS quarry rescue and reload");
      return;
    }
    const leads = receipt.council.replies.map((r) => r.id);
    assert.deepEqual([...leads].sort(), ["track:bells", "track:levy"]);
    assert.equal(
      receipt.council.replies[leads.indexOf("track:bells")].preview,
      "Lv 5 · Party advised · The Sunken Vault",
    );
    assert.equal(
      receipt.council.replies[leads.indexOf("track:levy")].preview,
      "Lv 5 · Solo if split · Copper turn",
    );
    const next = vaultLead ? "bells" : "levy";
    const pin = frame((f) => !f.council && f.pinned === next);
    await press(String(leads.indexOf("track:" + next) + 1));
    const tracked = await pin;
    assert(!tracked.path?.length);
    const leader = receipt.party[receipt.leader];
    assert.equal(tracked.party[tracked.leader].x, leader.x);
    assert.equal(tracked.party[tracked.leader].z, leader.z);
    for (const id of ["bells", "levy", "watch"]) {
      assert.equal(tracked.quests.find((q) => q.id === id).offer, true);
    }
    await shot(vaultLead ? "vault-pin" : "toll-pin");
    const offer = await open();
    assert.equal(offer.selected, next);
    assert.equal(offer.errand.status, "offer");
    if (vaultLead) assert.match(offer.clue, /ringer at the gate/);
    await shot(vaultLead ? "vault-offer" : "toll-offer");
    assert.deepEqual(errors, []);
    console.log("PASS quarry to " + (vaultLead ? "vault" : "toll"));
    return;
  }
  if (firstPair) {
    const start = await frame((f) => f.party?.length === 2, 30000);
    const offer = start.quests.find((q) => q.id === "second_lamp");
    if (pairPractice) {
      assert.equal(start.pinned, offer.id);
      assert(!start.path?.length);
      assert(!offer.ready);
      assert.equal(offer.progress, "1 / 2");
      assert.equal(offer.action, "use:east_cut");
      assert.match(offer.description, /East road bend or fight any foe/);
      assert.match(offer.objective, /within 5s in combat/);
      await shot("practice-route");
      await press("j");
      await shot("practice-journal");
      assert.deepEqual(errors, []);
      return;
    }
    if (pairReturn) {
      assert(offer.ready);
      const ready = await open();
      assert.equal(ready.selected, offer.id);
      const paid = frame((f) => f.council?.errand?.status === "done");
      await press("Enter");
      const receipt = await paid;
      await shot("shore-lead");
      assert.equal(receipt.council.replies[0].id, "track:night_ferry");
      const next = receipt.quests.find((q) => q.id === "night_ferry");
      assert(next.offer && next.recommended);
      assert.equal(next.party_guide, "Shore route");
      assert.equal(next.alternate_quest.id, "letter");
      const preview = frame((f) => f.council?.selected === next.id);
      await press("Enter");
      const tracked = await preview;
      assert(!tracked.path?.length);
      const shoreOffer = tracked.council;
      await shot("shore-offer");
      assert.equal(shoreOffer.selected, next.id);
      assert.equal(shoreOffer.errand.status, "offer");
      assert.match(shoreOffer.errand.work, /Ravenglass Bridge/);
      const accepted = frame((f) => f.pinned === next.id);
      await press("Enter");
      const active = await accepted;
      assert(!active.path?.length);
      assert.equal(active.council.errand.status, "active");
      assert.deepEqual(errors, []);
      console.log("PASS pair to shore");
      return;
    }
    assert(offer.recommended && offer.offer);
    assert.equal(offer.alternate_quest.id, "letter");
    const card = await open();
    await shot("pair-offer");
    if (latePair) {
      assert.equal(start.level, 3);
      assert.equal(offer.level, 2);
    }
    if (latePair || pairLink === "Brace")
      assert.match(card.errand.work, /heal must restore missing health/);
    else assert.doesNotMatch(card.errand.work, /heal must restore/);
    assert.equal(card.selected, offer.id);
    assert.equal(card.topics[0].id, offer.id);
    assert.equal(card.topics[0].party_start, true);
    assert.equal(card.topics[0].party_guide, "Pair");
    assert(card.topics.some((topic) => topic.id === "letter"));
    assert.equal(card.errand.status, "offer");
    const active = frame((f) => f.council?.errand?.status === "active");
    await press("Enter");
    const accepted = await active;
    assert.equal(accepted.pinned, offer.id);
    assert(!accepted.path?.length);
    await shot("pair-active");
    await press("Escape");
    await shot("pair-route");
    if (pairHunt) {
      const { sites } = JSON.parse(
        readFileSync(join(root, "shared/field_world.json"), "utf8"),
      );
      const wolf = (f) => f.enemies.find((e) => e.id === "wood_wolf");
      const quest = (f) => f.quests.find((q) => q.id === offer.id);
      const skill = (f, id) => f.skills.find((s) => s.id === id);
      const cast = async (f, id) => {
        const action = skill(f, id);
        assert(action.learned && !action.reason && !action.remaining);
        await page.keyboard.press(String(f.skills.indexOf(action) + 1));
      };
      for (const id of ["camp", "river_lights"]) {
        const stop = sites.find((s) => s.id === id);
        await walkTo(stop, (f) => {
          const at = f.party[f.leader];
          return Math.hypot(at.x - stop.x, at.z - stop.z) < 1.4;
        });
      }
      const melee = await walkTo(
        sites.find((s) => s.id === "wolf_rise"),
        (f) =>
          f.combat && f.target === "wood_wolf" && !skill(f, "slash").reason,
      );
      assert.equal(quest(melee).progress, "0 / 2");
      await cast(melee, "slash");
      const linked = await frame((f) => {
        const spark = skill(f, "spark");
        return spark.link_name === "Breach" && !spark.reason;
      }, 5000);
      assert.equal(linked.target, "wood_wolf");
      const impact = frame((f) => quest(f).progress !== "0 / 2", 6000);
      await cast(linked, "spark");
      const hit = await impact;
      console.log("Breach", wolf(hit)?.hp, wolf(hit)?.stun_left);
      await shot("pair-breach");
      assert.equal(quest(hit).progress, "1 / 2");
      assert(wolf(hit).hp > 0 && wolf(hit).stun_left > 0);
      assert(
        hit.events.some(
          (e) => e.kind === "link" && e.target === "wood_wolf" && e.amount > 0,
        ),
      );
      assert(
        hit.events.some(
          (e) =>
            e.kind === "technique" &&
            e.target === "wood_wolf" &&
            e.label === "Staggered",
        ),
      );
      const clear = await frame((f) => quest(f).ready, 30000);
      assert.equal(quest(clear).progress, "2 / 2");
      assert.equal(wolf(clear)?.hp ?? 0, 0);
      await shot("pair-clear");
    }
    assert.deepEqual(errors, []);
    console.log("PASS first pair");
    return;
  }
  if (nightFerry) {
    const size = shore === "solo" ? 1 : shore === "duo" ? 2 : 3;
    await frame((f) => f.party?.length === size, 30000);
    if (firstParty && (keyboard || (portrait && !phone))) {
      const choose = async (pin = false) => {
        if (portrait)
          await page.touchscreen.tap(...(pin ? [590, 1043] : [175, 728]));
        else await page.mouse.click(...(pin ? [975, 580] : [730, 343]));
        await page.waitForTimeout(300);
      };
      await press("j");
      await choose();
      const pinned = frame((f) => f.pinned === "letter");
      await choose(true);
      const solo = await pinned;
      assert.equal(
        solo.quests.find((q) => q.id === "letter").alternate_quest.id,
        "night_ferry",
      );
      await shot("solo-pin");
      await choose();
      await shot("journal-preview");
      await choose();
      await press("Escape");
      await shot("pinned-tracker");
      if (portrait) await page.touchscreen.tap(165, 741);
      else await page.mouse.click(155, 431);
      await shot("party-preview");
      const preview = await frame((f) => f.pinned === "letter");
      assert(!preview.path?.length && !preview.council);
      assert(preview.quests.find((q) => q.id === "night_ferry").offer);
      await choose();
      const automatic = frame((f) => !f.pinned && f.guidance === "night_ferry");
      await choose(true);
      await automatic;
      await press("Escape");
    }
    if (ferryIntro) {
      const letter = await open();
      assert.equal(letter.selected, "letter");
      assert.equal(letter.errand.status, "ready");
      const paid = frame((f) => f.council?.errand?.status === "done");
      await press("Enter");
      const receipt = await paid;
      assert.equal(receipt.council.replies[0].id, "track:night_ferry");
      assert.equal(
        receipt.council.replies[0].preview,
        "Lv 3 · Party advised · Ferry Bank",
      );
      assert.equal(
        receipt.council.replies.find((a) => a.id === "track:watch").preview,
        "Lv 1 · Solo · Mill bridge",
      );
      await shot("party-lead");
      const pin = frame((f) => !f.council && f.pinned === "night_ferry");
      await press("1");
      const tracked = await pin;
      assert(!tracked.path?.length);
      assert(tracked.quests.find((q) => q.id === "night_ferry").offer);
    }
    const card = await open();
    await shot("choices");
    assert.equal(card.selected, "night_ferry");
    assert.equal(card.topics[0].id, "night_ferry");
    const alternative = firstParty ? "letter" : "watch";
    assert(card.topics.some((topic) => topic.id === alternative));
    if (firstParty) {
      assert(!card.topics.some((topic) => topic.id === "watch"));
      assert.equal(card.topics[0].party_start, true);
      assert.equal(card.topics[0].party_guide, "Party advised");
      assert.equal(
        card.topics.find((topic) => topic.id === alternative).party_guide,
        "Solo",
      );
    }
    if (ferryReturn) {
      assert.equal(card.errand.status, "ready");
      if (paired) await shot("landing-ready");
      const paid = frame((f) => f.council?.errand?.status === "done");
      await press("Enter");
      const receipt = await paid;
      if (paired) {
        assert.match(card.clue, /Both at once/);
        assert.match(receipt.council.clue, /Linn’s signal/);
      }
      await shot("quarry-lead");
      assert.deepEqual(
        receipt.council.replies.map((reply) => reply.id),
        ["track:mine"],
      );
      const track = frame((f) => !f.council && f.pinned === "mine");
      await press("1");
      const tracked = await track;
      const leader = receipt.party[receipt.leader];
      assert.equal(tracked.party[tracked.leader].x, leader.x);
      assert.equal(tracked.party[tracked.leader].z, leader.z);
      assert(!tracked.path?.length);
      for (const id of ["mine", "watch"]) {
        assert.equal(tracked.quests.find((q) => q.id === id).offer, true);
      }
      await shot("quarry-pin");
      assert.deepEqual(errors, []);
      console.log("PASS ferry to quarry");
      return;
    }
    assert.equal(card.errand.status, "offer");
    assert.match(card.question, /Lv 3 · Ferry Bank 0\/2/);
    assert.match(card.question, /Lv 4 · Ferry Landing 0\/2/);
    await shot("ferry-offer");
    const active = frame((f) => f.council?.errand?.status === "active");
    await press("Enter");
    const accepted = await active;
    assert.equal(accepted.pinned, "night_ferry");
    assert(!accepted.path?.length);
    await shot("ferry-active");
    await press("Escape");
    await shot("ferry-route");
    if (shore) {
      const quest = accepted.quests.find((q) => q.id === "night_ferry");
      assert.equal(quest.party_guide, "Shore route");
      for (const text of [
        card.errand.work,
        accepted.council.errand.work,
        quest.description,
      ]) {
        assert.match(
          text,
          size === 1 ? /Missing DPS and Healer/ : /Missing Healer/,
        );
        assert.match(text, /Ravenglass Bridge/);
        assert.doesNotMatch(text, /Spread/);
      }
      assert.deepEqual(errors, []);
      console.log("PASS shore", shore);
      return;
    }
    for (const advice of [card.errand.work, accepted.council.errand.work]) {
      assert.match(advice, /Move outside every circle, even if they overlap\./);
    }
    if (!ferryIntro) {
      const hint = (state) =>
        state.quests.find((q) => q.id === "night_ferry").party_guide;
      const start = accepted.formation;
      assert.equal(
        hint(accepted),
        start === "spread" ? "Exit all circles" : "Use Spread",
      );
      for (let i = 0; i < 3; i++) {
        const previous = await frame((f) => f.formation);
        const changed = frame(
          (state) => state.formation !== previous.formation,
        );
        if (!keyboard && !portrait) await page.touchscreen.tap(75, 248);
        else await press("Shift+f");
        const next = await changed;
        assert.equal(
          hint(next),
          next.formation === "spread" ? "Exit all circles" : "Use Spread",
        );
        await shot("route-" + next.formation);
      }
      assert.equal((await frame((f) => f.formation)).formation, start);
      if (firstParty) {
        if (start !== "wedge") {
          const wedge = frame((state) => state.formation === "wedge");
          await press("Shift+f");
          if (start === "column") await press("Shift+f");
          await wedge;
        }
        await press("j");
        await shot("journal-wedge");
        const spread = frame((state) => state.formation === "spread");
        if (portrait) await page.touchscreen.tap(115, 660);
        else await page.mouse.click(690, 286);
        const spaced = await spread;
        assert.equal(hint(spaced), "Exit all circles");
        assert.equal(spaced.pinned, "night_ferry");
        assert(!spaced.path?.length);
        await shot("journal-spread");
        assert.equal(
          JSON.parse(readFileSync(save, "utf8")).Formation,
          "spread",
        );
      }
    }
    assert.deepEqual(errors, []);
    console.log("PASS night ferry");
    return;
  }
  if (patrol) {
    const first = await frame((f) => f.party?.length);
    const hero = first.party[first.leader];
    const offer = await open();
    assert.equal(offer.selected, "watch");
    assert.equal(offer.errand.status, "offer");
    assert.match(
      offer.question,
      /Lv 1 · Mill bridge 0\/1\nLv 2 · East road bend 0\/1/,
    );
    await shot("patrol");
    const accepted = frame((f) => f.council?.errand?.status === "active");
    if (portrait) await page.mouse.click(151, 663);
    else await page.mouse.click(830, 621);
    const active = await accepted;
    if (earlyPatrol) {
      assert.match(active.council.question, /Mill bridge 0\/1 · Back in \d+s/);
    } else {
      assert.equal(active.council.question, offer.question);
    }
    const watch = active.quests.find((q) => q.id === "watch");
    assert.equal(watch.patrol_progress, active.council.question);
    assert(!watch.description.includes(watch.patrol_progress));
    assert.equal(active.party[active.leader].x, hero.x);
    assert.equal(active.party[active.leader].z, hero.z);
    assert(!active.path?.length);
    await page.setViewportSize({ width: 390, height: 844 });
    await shot("patrol-active");
    await press("Escape");
    await page.setViewportSize({ width: 1280, height: 720 });
    await shot("patrol-hud");
    await press("j");
    await shot("patrol-journal");
    assert.deepEqual(errors, []);
    console.log("PASS patrol levels");
    return;
  }
  if (mounted) {
    const first = await frame((f) => f.mount?.owned);
    const visitor = first.party[first.leader];
    assert(first.nearby.some((o) => o.id === "warden"));
    await press("z");
    await page.mouse.move(820, 350);
    await page.mouse.down();
    await page.mouse.move(700, 276, { steps: 10 });
    await page.mouse.up();
    if (process.argv.includes("--marker")) {
      await shot("near");
      for (let i = 0; i < 16; i++) await page.mouse.wheel(0, -100);
      await page.waitForTimeout(900);
      await shot("far");
      await page.mouse.move(728, 255);
      await shot("marker-hover");
      const arrived = frame((f) => f.council?.selected === "letter");
      if (keyboard) await page.mouse.click(728, 255);
      else await page.touchscreen.tap(728, 255);
      const offer = (await arrived).council;
      assert.equal(offer.selected, "letter");
      await shot("marker-talk");
      const current = await frame((f) => f.council?.selected === "letter");
      assert.equal(current.party[current.leader].x, visitor.x);
      assert.equal(current.party[current.leader].z, visitor.z);
      assert.deepEqual(errors, []);
      console.log("PASS distant quest marker");
      return;
    }
    for (const riding of [true, false]) {
      const mode = riding ? "mounted" : "standing";
      const changed = frame((f) => f.mount?.riding === riding);
      await press("F4");
      await changed;
      await shot(mode);
      const offer = await open(riding && [901, 390]);
      assert.equal(offer.selected, "letter");
      await page.waitForTimeout(850);
      await shot(mode + "-talk");
      const current = await frame((f) => f.council?.selected === "letter");
      assert.equal(current.mount.riding, riding);
      assert.equal(current.party[current.leader].x, visitor.x);
      assert.equal(current.party[current.leader].z, visitor.z);
      await press("Escape");
      await shot(mode + "-closed");
      assert.equal((await frame((f) => f.mount)).mount.riding, riding);
    }
    await press("F4");
    await frame((f) => f.mount?.riding);
    await open();
    await page.waitForTimeout(550);
    const accepted = frame((f) => f.council?.errand?.status === "active");
    await page.mouse.click(151, 663);
    const progress = await accepted;
    assert(progress.mount.riding);
    assert.equal(progress.council.selected, "letter");
    await shot("mounted-accepted");
    assert.deepEqual(errors, []);
    console.log("PASS mounted conversation");
    return;
  }
  await press("Space");
  await shot("arrival");
  if (homecoming) {
    if (veteran) {
      const card = await open();
      assert.equal(card.errand.status, "ready");
      assert.equal(card.errand.training, "Brin 12 XP");
      assert.equal(card.errand.xp, 2);
      await shot("offer");
      const home = frame((f) => f.new_recruit === hero);
      await press("1");
      const result = await home;
      assert.equal(result.recent[0].training, card.errand.training);
      assert(result.message.includes(card.errand.training));
      assert(result.message.includes("2 company XP"));
      assert(result.camp_pouch.includes("Quarry Howler"));
      assert(result.message.includes(result.camp_pouch));
      assert(result.loot.some((p) => p.near && p.name === "Quarry Howler"));
      await frame(
        (f) =>
          !f.story?.id &&
          f.loot?.some((p) => p.near && p.name === "Quarry Howler"),
        30000,
      );
      await shot("payout");
      await page.waitForTimeout(1000);
      await shot("pouch");
      const pickup = frame((f) => f.loot_receipt?.length);
      await press("Shift+y");
      const collected = await pickup;
      assert(collected.loot_receipt.includes("+10 gold"));
      assert(!collected.loot?.some((p) => p.name === "Quarry Howler"));
      await shot("collected");
      assert.deepEqual(errors, []);
      console.log("PASS veteran homecoming", hero);
      return;
    }
    for (const stage of ["resumed", "reopened"]) {
      const state = await frame((f) => f.story?.id === hero && !f.council);
      const site = state.story.action.slice(4);
      assert.equal(state.quest_hosts?.[site], "ready");
      assert(state.nearby.some((option) => option.id === site));
      const arrived = frame((f) => f.council?.hero_id === hero);
      if (keyboard) await page.mouse.click(132, 231);
      else await page.touchscreen.tap(132, 231);
      const { council } = await arrived;
      assert.equal(council.errand.status, "ready");
      assert.equal(council.replies[0].id, "homecoming:" + hero);
      assert.match(council.errand.item, /^uncommon /);
      await shot(stage);
      if (stage === "resumed") {
        await press("Escape");
        await shot("dismissed");
      }
    }
    if (valeReturn) {
      assert.equal(valleyRequests, 0);
      const home = frame(
        (f) => !f.story?.id && Math.abs(f.party[f.leader].x) < 100,
        30000,
      );
      await press("1");
      await home;
      await frame(
        (f) => !f.story?.id && Math.abs(f.party[f.leader].x) < 100,
        30000,
      );
      await shot("vale");
      const heirlooms = JSON.parse(readFileSync(save, "utf8")).Equipment.filter(
        (item) => item.heirloom === hero,
      );
      assert.equal(heirlooms.length, 1);
      assert.equal(heirlooms[0].rarity, "uncommon");
      assert.equal(valleyRequests, 1);
    }
    assert.deepEqual(errors, []);
    console.log("PASS", hero, "homecoming");
    return;
  }
  if (process.argv.includes("--handoff")) {
    assert.equal(family, "pledge");
    const origin = JSON.parse(
      readFileSync(join(root, "shared/field_origins.json"), "utf8"),
    ).stories.find((entry) => entry.id === hero);
    const next = JSON.parse(
      readFileSync(join(root, "shared/field_chronicles.json"), "utf8"),
    )[hero];
    const { story } = await frame((f) => f.story?.id === hero);
    assert(story.description.includes(origin.steps.at(-1)[2]));
    assert.equal(story.objective, next.steps[0][0]);
    assert.equal(story.name, next.title);
    assert(!story.promise);
    await press("j");
    await shot("handoff");
    await press("Escape");
  }
  if (mapRoute) {
    const initial = await frame((f) => f.story?.id === hero);
    await press("m");
    await shot("chart");
    const point = process.argv.find((arg) => arg.startsWith("--marker="));
    if (point) {
      await page.mouse.move(...point.slice(9).split(",").map(Number));
      await shot("hover");
    }
    const current = await frame((f) => f.story?.id === hero);
    assert.equal(current.story.action, initial.story.action);
    assert.equal(current.story.objective, initial.story.objective);
    assert.deepEqual(errors, []);
    console.log("PASS chart", mapRoute, current.story.objective);
    return;
  }
  if (rescueReminder || undecided) {
    const speaker = await open();
    if (speaker.reminder) await press("r");
    const current = await frame((f) => f.council?.errand?.status === "active");
    const accord = JSON.parse(
      readFileSync(join(root, "shared/field_accords.json"), "utf8"),
    )[hero];
    if (undecided) {
      assert(current.council.clue.includes(accord.clue));
      assert(current.council.clue.includes(accord.voice));
      assert.equal(current.council.question, accord.choice);
      assert.equal(current.story.choice_name, accord.voice);
    } else {
      assert.equal(current.council.clue, accord.trial.task);
      assert.equal(current.council.question, accord.offer);
    }
    await shot(undecided ? "undecided" : "rescue-reminder");
    await press("Escape");
    await frame((f) => !f.council);
    assert.deepEqual(errors, []);
    console.log("PASS guardian reminder", hero, current.council.question);
    return;
  }
  if (process.argv.includes("--speaker-step")) {
    const before = await frame((f) => f.party?.length);
    const visitor = before.party[before.leader];
    await shot("before");
    await page.waitForTimeout(1800);
    await shot("greeting");
    const waiting = await frame((f) => f.party?.length && !f.council);
    assert.equal(waiting.party[waiting.leader].x, visitor.x);
    assert.equal(waiting.party[waiting.leader].z, visitor.z);
    assert.equal((await open()).hero_id, hero);
    await shot("step");
    await page.waitForTimeout(2000);
    await shot("beside");
    await press("Escape");
    await shot("return");
    await page.waitForTimeout(2000);
    await shot("home");
    const after = await frame((f) => !f.council);
    assert.equal(after.party[after.leader].x, visitor.x);
    assert.equal(after.party[after.leader].z, visitor.z);
    assert.deepEqual(errors, []);
    console.log("PASS speaker step", hero);
    return;
  }
  if (process.argv.includes("--speaker-orbit")) {
    const initial = await frame((f) => f.party?.length);
    const visitor = initial.party[initial.leader];
    for (let i = 0; i < 8; i++) {
      await page.mouse.move(600, 370);
      await page.mouse.down();
      await page.mouse.move(731, i === 0 ? 270 : 370, { steps: 10 });
      await page.mouse.up();
      await shot("approach-" + i);
      assert.equal(errors.length, 0, errors[0]);
      const speaker = await open();
      assert.equal(speaker.hero_id, hero);
      await shot("conversation-" + i);
      await press("Escape");
      const back = await frame((f) => !f.council);
      assert.equal(back.party[back.leader].x, visitor.x);
      assert.equal(back.party[back.leader].z, visitor.z);
    }
    assert.deepEqual(errors, []);
    console.log("PASS speaker orbit", hero);
    return;
  }
  const priorPromise = promise
    ? (await frame((f) => f.story?.id === hero)).story.promise
    : undefined;
  if (promise === "waiting") assert(priorPromise);
  const card = await open();
  assert.equal(card.hero_id, hero);
  if (promise) {
    const { stories } = JSON.parse(
      readFileSync(join(root, "shared/field_origins.json")),
    );
    const cfg = stories.find((s) => s.id === hero).council;
    assert.equal(card.clue, cfg[promise][0]);
  }
  if (visit) assert.equal(card.reward, "");
  assert.equal(card.replies.length, 2);
  assert.equal(card.dismiss, family + ":" + hero + ":decline");
  assert(
    card.replies.every((r) =>
      visit
        ? r.id.startsWith("lesson:")
        : approach
          ? r.id.startsWith("approach:")
          : r.preview && r.id.startsWith("pledge:"),
    ),
  );
  await shot("paths");
  if (process.argv.includes("--cleared")) {
    assert(card.replies.every((r) => !r.preview.includes("First contract")));
    assert(card.replies.every((r) => r.preview.includes("After the guardian")));
  }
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
  assert(!closed.council);
  assert.equal(closed.story.promise, priorPromise);
  const stale = await fetch(base + "/step?slot=1", {
    method: "POST",
    body: JSON.stringify({
      action: (visit ? "" : "reply:") + card.replies[1].id,
    }),
  });
  assert(stale.ok);
  const rejected = await stale.json();
  assert(!rejected.council);
  assert.equal(rejected.story.promise, priorPromise);
  await shot("dismissed");
  const reviewSite = Object.keys(rejected.quest_hosts ?? {}).find(
    (key) => rejected.quest_hosts[key] === family,
  );
  if (!visit) {
    assert(reviewSite);
    assert.equal(rejected.story.choice_site, reviewSite);
    assert.equal(rejected.story.choice_name, card.name);
    assert.notEqual(rejected.story.action, "use:" + reviewSite);
    await press("j");
    await shot("decision");
    const locate = process.argv.find((a) => a.startsWith("--locate="));
    if (locate) {
      await page.mouse.click(...locate.slice(9).split(",").map(Number));
      await shot("location");
      const mapped = await frame((f) => f.story?.choice_site === reviewSite);
      assert.equal(mapped.story.action, rejected.story.action);
      assert(!mapped.council && !mapped.path?.length);
    }
    if (!journalReview) await press("Escape");
  }
  async function fieldwork(story, undecided = false) {
    const step = async (input) => {
      const response = await fetch(base + "/step?slot=1", {
        method: "POST",
        body: JSON.stringify(input),
      });
      assert(response.ok);
      return response.json();
    };
    const { world, path } = await step({ init: true });
    assert(!path?.length);
    const site = world.sites.find((s) => story.action === "use:" + s.id);
    assert(site, story.action);
    if (process.argv.includes("--walk-work")) {
      await press("Home");
      const move = async (keys, ms) => {
        for (const key of keys) await page.keyboard.down(key);
        await page.waitForTimeout(ms);
        for (const key of keys) await page.keyboard.up(key);
        await page.waitForTimeout(180);
        const state = await step({});
        assert(!state.path?.length && !state.gathering);
        assert.equal(state.story.action, story.action);
        return state;
      };
      const start = await step({});
      const from = start.party[start.leader];
      let current = await move("w", 500);
      const ahead = current.party[current.leader];
      const heading = Math.atan2(ahead.x - from.x, from.z - ahead.z);
      assert(Math.hypot(ahead.x - from.x, ahead.z - from.z) > 0.2);
      for (let n = 0; n < 24; n++) {
        if (current.nearby?.some((s) => s.id === site.id)) break;
        const actor = current.party[current.leader];
        const dx = site.x - actor.x;
        const crossBoardwalk = hero === "oren" && Math.abs(dx) > 3.5;
        const dz = site.z + (crossBoardwalk ? 5.5 : 0) - actor.z;
        const angle = Math.atan2(dx, -dz) - heading;
        const index = (Math.round((angle * 4) / Math.PI) + 8) % 8;
        const directions = ["w", "we", "e", "se", "s", "sq", "q", "wq"];
        const keys = directions[index];
        const distance = Math.hypot(dx, dz);
        console.log("Walking", keys, distance.toFixed(1));
        if (n === 2) await shot("approach");
        current = await move(keys, Math.min(900, distance * 125));
        const next = current.party[current.leader];
        if (Math.hypot(next.x - actor.x, next.z - actor.z) < 0.25) {
          const strafe = directions[(index + 2) % 8];
          console.log("Sidestep", strafe, next.x, next.z, site.x, site.z);
          await shot("obstacle-" + n);
          current = await move(strafe, 500);
        }
      }
      assert(current.nearby?.some((s) => s.id === site.id));
    } else await step({ go: true, x: site.x - 1.25, z: site.z + 1.1 });
    await frame(
      (f) => !f.path?.length && f.nearby?.some((s) => s.id === site.id),
      45000,
    );
    if (process.argv.includes("--side-view")) {
      await page.mouse.move(540, 370);
      await page.mouse.down();
      await page.mouse.move(295, 370, { steps: 12 });
      await page.mouse.up();
      await press("z");
    }
    await shot("work");
    await press("h");
    await shot("clear");
    await press("h");
    if (process.argv.includes("--interrupt-net")) {
      assert(["fenn", "alden"].includes(hero));
      const pulling = frame(
        (f) => f.gathering === site.id && f.remaining <= f.duration * 0.4,
      );
      await press("f");
      await pulling;
      const stopped = frame((f) => !f.gathering);
      await page.keyboard.down("w");
      try {
        const result = await stopped;
        assert.equal(result.origin_step, 6);
        assert.equal(result.story.action, story.action);
        assert.equal(result.story.promise, story.promise);
      } finally {
        await page.keyboard.up("w");
      }
      await shot("released");
    }
    const completed = frame((f) =>
      undecided
        ? f.council?.dismiss?.startsWith("unpledged:")
        : f.story?.action && f.story.action !== story.action,
    );
    const lifting = frame((f) => f.gathering === site.id && f.remaining > 0);
    if (process.argv.includes("--click-work")) {
      await page.mouse.click(157, 235);
    } else if (process.argv.includes("--click-net")) {
      assert.equal(hero, "alden");
      await page.mouse.click(685, 250, { button: "right" });
    } else await press("f");
    const active = await lifting;
    if (process.argv.includes("--interrupt-net"))
      assert(!active.message?.includes("Interrupted by movement"));
    if (["ore", "flower"].includes(site.prop)) {
      const worker = active.party[active.leader];
      assert.equal(worker.x, site.x);
      assert.equal(worker.z, site.z + (site.prop === "ore" ? 0.75 : 0.34));
      assert(!active.path?.length);
      await page.waitForTimeout(140);
    }
    await shot("lifting");
    if (process.argv.includes("--side-view")) await shot("draw");
    const after = await completed;
    if (undecided) {
      assert.equal(after.story.action, story.action);
      assert.equal(after.story.choice_site, story.choice_site);
      await shot("warning");
      const dismissed = frame((f) => !f.council);
      await press("Escape");
      const kept = await dismissed;
      assert.equal(kept.story.action, story.action);
      assert.equal(kept.story.choice_site, story.choice_site);
      assert(!kept.gathering && !kept.path?.length && !kept.story.promise);
      await shot("kept");
      return;
    }
    assert.equal(after.origin_step, 7);
    assert(!after.path?.length);
    assert.equal(after.story.promise, story.promise);
    await shot("finished");
  }
  if (process.argv.includes("--unpledged-work")) {
    assert.equal(family, "pledge");
    await fieldwork(rejected.story, true);
    assert.deepEqual(errors, []);
    console.log("PASS", hero, "kept both options");
    return;
  }
  const click = process.argv.find((a) => a.startsWith("--click="));
  const coords = journalReview?.split("=")[1] ?? click?.slice(8);
  const reopened = await open(coords?.split(",").map(Number));
  if (journalReview) {
    assert.equal(reopened.name, card.name);
    assert.deepEqual(reopened.replies, card.replies);
    const viewing = await frame((f) => f.council?.name === card.name);
    assert.equal(viewing.story.action, rejected.story.action);
    assert.equal(viewing.story.choice_site, reviewSite);
    assert(!viewing.path?.length);
  }
  assert.equal(reopened.solved, visit);
  if (approach) {
    assert(reopened.approach);
    assert.equal(
      reopened.replies.map((r) => r.payout).join("\n"),
      reopened.response,
    );
    assert(reopened.replies.every((r) => r.task && r.preview));
    if (process.argv.includes("--compact-plan")) {
      await page.setViewportSize({ width: 940, height: 540 });
      await shot("compact");
      await press("2");
      await shot("combat");
      await page.setViewportSize({ width: 390, height: 844 });
      await press("1");
      await shot("trial");
      await press("1");
      await shot("undecided");
      await page.setViewportSize({ width: 1280, height: 720 });
    }
    await shot("reopened");
    const watch = process.argv.includes("--watch");
    const mouse = click && !process.argv.includes("--key-answer");
    if (mouse) await page.mouse.click(232, watch ? 530 : 420);
    else await press(watch ? "2" : "1");
    await shot("plan");
    const pending = await frame((f) => f.council);
    assert(!pending.council.solved && !pending.envoy);
    const done = frame((f) => f.council?.solved);
    if (mouse) await page.mouse.click(235, 650);
    else await press("Enter");
    const result = await done;
    assert.equal(Boolean(result.envoy), !watch);
    assert.equal(
      result.council.reward,
      reopened.replies[watch ? 1 : 0].preview,
    );
    assert(!result.quest_hosts?.[reviewSite]);
    assert(!result.story.choice_site);
    assert.equal(result.story.contract_bonus, result.council.reward);
    await shot("agreed");
    await press("Escape");
    await shot("returned");
    await press("j");
    await shot("contract");
    assert.deepEqual(errors, []);
    console.log("PASS", hero, result.council.reward);
  } else if (visit) {
    assert.equal(reopened.response, card.response);
    assert(reopened.replies.every((r) => !r.active && r.preview));
    const active = (index) => frame((f) => f.council?.replies?.[index]?.active);
    await shot("training");
    const trained = active(0);
    if (process.argv.includes("--tap-training")) {
      await page.touchscreen.tap(330, 796);
    } else await press("1");
    const first = (await trained).council;
    assert(!first.replies[1].active);
    assert.equal(first.replies[0].label, card.replies[0].label);
    await shot("trained");
    await press("ArrowDown");
    const switched = active(1);
    await press("Enter");
    const second = (await switched).council;
    assert(!second.replies[0].active);
    await shot("switched");
    await press("Escape");
    await page.waitForTimeout(500);
    const saved = await open();
    assert.deepEqual(saved.replies, second.replies);
    await shot("remembered");
    assert.deepEqual(errors, []);
    console.log("PASS", hero, ...saved.replies.map((r) => r.label));
  } else {
    await press("Enter");
    assert.equal((await frame((f) => f.council)).council.solved, false);
    await page.setViewportSize({ width: 840, height: 1080 });
    await shot("portrait");
    if (keyboard) await press("1");
    else await page.touchscreen.tap(411, 890);
    await shot("selected");
    assert.equal((await frame((f) => f.council)).council.solved, false);
    const done = frame((f) => f.council?.solved);
    if (keyboard) await press("Enter");
    else await page.touchscreen.tap(411, 1004);
    const { council: result, story, recent } = await done;
    assert.equal(recent[0].name, result.question);
    assert.equal(recent[0].loot, result.reward + " ×1");
    const [promise, followUp] =
      card.replies[keyboard ? 0 : 1].preview.split("\n");
    assert(story.promise && followUp);
    assert.equal(promise, "After the guardian  ·  " + story.promise);
    assert.equal(
      result.follow_up,
      "Next  ·  " + story.objective + "\n" + promise + "\n" + followUp,
    );
    assert(story.path_reward && story.action && !story.choice_site);
    assert(card.replies[keyboard ? 0 : 1].label.endsWith(result.reward));
    await shot("answered");
    await press("Enter");
    await shot("returned");
    await page.setViewportSize({ width: 1280, height: 720 });
    await press("j");
    await shot("journal");
    await page.mouse.click(695, 285);
    await shot("pledge-history");
    await page.mouse.click(352, 181);
    await shot("pledge-receipt");
    if (process.argv.includes("--fieldwork")) {
      await press("Escape");
      await fieldwork(story);
    }
    assert.deepEqual(errors, []);
    console.log("PASS", hero, result.reward);
  }
}
try {
  await run();
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

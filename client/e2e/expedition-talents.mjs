// Takes a build-only export and a TestPartyFixture save. Never use a live server.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import { chromium } from "@playwright/test";
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(
  Number.isInteger(port) && port >= 1024 && port <= 65535,
  "Provide the build FIELD_PORT",
);
const build = join(root, "client/tmp", "expedition-" + port);
const read = (path) => JSON.parse(readFileSync(path, "utf8"));
const fixture = read(process.argv[3]);
const chorus = process.argv.includes("--chorus");
const finisher = chorus || process.argv.includes("--finisher");
const starter = process.argv.includes("--starter");
const directions = process.argv.includes("--directions");
if (directions) {
  assert(starter);
  fixture.surveyed.push([-85, 0]);
}
if (finisher) {
  assert.equal(fixture.Lineup[fixture.Leader], "rook");
} else if (starter) {
  assert.deepEqual(fixture.Lineup, ["alden", "", ""]);
  assert.equal(fixture.Progress.XP, 0);
} else {
  assert.deepEqual(fixture.Lineup, ["alden", "rook", "mira"]);
  assert.equal(fixture.Leader, 0, "Use a party fixture led by Alden");
  assert(fixture.Masteries.alden.Builds.every((mask) => !mask));
}
const combined = process.argv.includes("--combined");
if (combined) {
  assert(process.argv.includes("--percent") && !finisher && !starter);
  const rules = read(join(root, "shared/field_talents.json"));
  const lesson = rules.lessons.cleave.findIndex((n) => n.name === "Broad arc");
  assert(lesson >= 0);
  fixture.Masteries.alden.Lessons[rules.classes.cleave.slot] = lesson + 1;
}
const fork = process.argv.includes("--fork");
const opening = process.argv.includes("--opening");
const ambush = process.argv.includes("--ambush");
if (ambush) {
  assert(
    process.argv.includes("--percent") &&
      !combined &&
      !opening &&
      !finisher &&
      !starter,
  );
  fixture.Leader = fixture.Lineup.indexOf("rook");
}
const trainee = ambush ? "rook" : "alden";
const progression = starter || process.argv.includes("--progression");
const fifth = process.argv.includes("--level-five");
if (fifth) {
  assert(
    process.argv.includes("--percent") && !combined && !opening && !ambush,
  );
  assert.equal(
    fixture.Masteries.alden.Training,
    read(join(root, "shared/field_combat.json")).levels[4],
  );
} else if (!progression && !finisher) {
  const rules = read(join(root, "shared/field_talents.json"));
  const threshold = fork
    ? rules.steps.at(-1)
    : opening
      ? rules.steps[9]
      : rules.techniques.steps[0];
  fixture.Gold = 5;
  fixture.Masteries[trainee].Training = threshold;
  fixture.Progress.XP = Math.max(fixture.Progress.XP, threshold);
}
const dir = mkdtempSync(join(root, "client/tmp/talent-orders-"));
console.log(dir);
const save = join(dir, "test.json");
writeFileSync(save, JSON.stringify(fixture), { flag: "wx" });
const server = spawn(
  join(build, "field"),
  [
    "-field",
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
      throw Error("Test server did not start");
    }),
  ]);
  assert(Number(bound) > 0);
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: { width: 1280, height: 720 },
    headless: !process.argv.includes("--headed"),
    hasTouch: true,
    ...(process.platform === "darwin"
      ? {
          channel: "chrome",
          args: ["--use-angle=metal", "--window-position=10000,10000"],
        }
      : {}),
  });
  page = await context.newPage();
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  page.on("console", (msg) => {
    if (msg.type() === "error" || msg.text().includes("SCRIPT ERROR"))
      errors.push(msg.text().slice(0, 240));
  });
  // Unchanged roster sections are omitted, including between a click and
  // its next poll. Retain responses by tag so a stale frame cannot pass.
  const rosters = new Map();
  const leaders = new Set();
  const isStep = (response) =>
    response.ok() && response.url().includes("/step?");
  page.on("response", async (response) => {
    if (!isStep(response)) return;
    const frame = await response.json().catch(() => null);
    if (Number.isInteger(frame?.leader)) leaders.add(frame.leader);
    if (frame?.roster) rosters.set(frame.section_tags[2], frame.roster);
  });
  async function roster(test) {
    const result = await page.waitForResponse(
      async (response) => {
        if (!isStep(response)) return false;
        const frame = await response.json();
        const current = rosters.get(frame.section_tags[2]);
        return current && test(current);
      },
      { timeout: 20000 },
    );
    return rosters.get((await result.json()).section_tags[2]);
  }
  const selectedTalents = (members) =>
    members.find((hero) => hero.id === trainee).talents;
  async function talents(test = () => true) {
    return selectedTalents(
      await roster((members) => test(selectedTalents(members))),
    );
  }
  async function shot(name) {
    await talents();
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  }
  async function choose(x, y, touch = false) {
    if (touch) await page.touchscreen.tap(x, y);
    else await page.mouse.click(x, y);
    await talents();
  }
  async function enter() {
    rosters.clear();
    await page.goto("http://127.0.0.1:" + bound + "/");
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    if (!finisher) return talents();
  }
  const changed = (before, after, crop) => {
    const fraction = execFileSync(
      "magick",
      [
        join(dir, before + ".png"),
        join(dir, after + ".png"),
        "-crop",
        crop,
        "+repage",
        "-compose",
        "difference",
        "-composite",
        "-grayscale",
        "Rec709Luma",
        "-threshold",
        "18%",
        "-format",
        "%[fx:mean]",
        "info:",
      ],
      { encoding: "utf8" },
    );
    assert(
      Number(fraction) > 0.005,
      "No visible change from " + before + " to " + after,
    );
  };
  const retryArt = process.argv.includes("--retry-art");
  const artPack = retryArt || process.argv.includes("--art-pack");
  let archive,
    held,
    downloads = 0;
  if (artPack) {
    assert(process.argv.includes("--percent") && !finisher);
    const art = read(join(build, "game/hero_index.json")).talent_art;
    archive = "http://127.0.0.1:" + bound + "/packs/" + art.hash + ".zip";
    page.on("request", (request) => {
      if (request.url() === archive) downloads++;
    });
    await page.route(
      archive,
      (route) => {
        held = route;
      },
      { times: 1 },
    );
  }
  const start = await enter();
  if (finisher) {
    const effects = [];
    page.on("response", async (response) => {
      if (!isStep(response)) return;
      const frame = await response.json().catch(() => null);
      for (const hit of frame?.events ?? []) {
        if (hit.finisher) effects.push(hit);
      }
    });
    await page.screenshot({ path: join(dir, "ready.png") });
    await page.keyboard.press("3");
    for (let i = 0; !effects.length && i < 160; i++)
      await page.waitForTimeout(50);
    assert.equal(effects[0]?.finisher, chorus ? "chorus" : "echo");
    assert.equal(effects[0].recipients ?? 0, chorus ? 4 : 0);
    assert.equal(effects[0].actor, "1");
    assert.equal(effects[0].target, "1");
    await page.waitForTimeout(235);
    await page.screenshot({
      path: join(dir, chorus ? "chorus.png" : "echo.png"),
    });
    await page.waitForTimeout(740);
    await page.screenshot({ path: join(dir, "after.png") });
    assert.equal(effects.length, 1);
    assert.deepEqual(errors, []);
    console.log("Steward finisher passed");
  } else if (process.argv.includes("--percent")) {
    assert.equal(downloads, 0, "Talent art requested before opening talents");
    const requested = artPack ? page.waitForRequest(archive) : null;
    await page.keyboard.press("n");
    if (artPack) {
      await requested;
      await shot("art-pending");
      assert.equal(downloads, 1);
      if (retryArt) {
        const damaged = await held.fetch();
        const body = await damaged.body();
        body[0] ^= 1;
        await held.fulfill({ response: damaged, body });
        await choose(412, 654);
        await shot("art-rejected");
        assert.equal(downloads, 1);
        await page.keyboard.press("n");
        await talents();
      }
      const ready = page.waitForResponse(archive);
      if (retryArt) await page.keyboard.press("n");
      else await held.continue();
      const response = await ready;
      assert(response.ok());
      await response.finished();
      await talents();
    }
    await shot("initial");
    if (artPack) changed("art-pending", "initial", "530x420+145+187");
    await choose(412, 654);
    await page.mouse.move(598, 199);
    const skill = ambush ? "first-blood" : "vanguard";
    await shot(skill);
    const ranks = ["2%", "4%", "6%", "8%", "10%"];
    assert.deepEqual(start.choices[2].rank_values, ranks);
    if (combined) assert.equal(start.choices[2].combined, "5% → 7%");
    const budget = fifth ? 4 : ranks.length;
    if (fifth) assert.equal(start.available, budget);
    for (let rank = 1; rank <= budget; rank++) {
      await choose(598, 199);
      const view = await talents((t) => t.choices[2].rank === rank);
      const node = view.choices[2];
      assert(node.detail.includes(ranks[rank - 1]));
      if (combined) {
        const total = 5 + 2 * rank;
        const next = rank < ranks.length ? " → " + (total + 2) + "%" : "";
        assert.equal(node.combined, total + "%" + next);
      }
      assert.equal(view.spent, rank);
      if (rank < ranks.length) assert(node.next_detail.includes(ranks[rank]));
      if (ambush)
        assert.equal(
          node.detail,
          "Deal " + ranks[rank - 1] + " more damage to foes above 75% health.",
        );
      await shot(skill + "-" + rank);
    }
    const saved = await enter();
    assert.equal(saved.choices[2].rank, budget);
    assert(saved.choices[2].detail.includes(ranks[budget - 1]));
    if (fifth) assert.equal(saved.available, 0);
    if (combined) assert.equal(saved.choices[2].combined, "15%");
    if (opening) {
      assert(!artPack);
      const index = saved.choices.findIndex((n) => n.name === "Head rush");
      assert(index >= 0);
      await page.keyboard.press("n");
      await talents();
      await choose(603, 654);
      for (let rank = 1; rank <= 5; rank++) {
        await choose(598, 199);
        const view = await talents((t) => t.choices[index].rank === rank);
        assert.equal(
          view.choices[index].detail,
          "Deal " + rank + "% more damage to foes above two thirds health.",
        );
        if (rank === 1 || rank === 5) await shot("head-rush-" + rank);
      }
      assert.equal((await enter()).choices[index].rank, 5);
    }
    if (artPack) {
      await page.keyboard.press("n");
      await talents();
      await choose(221, 654);
      await shot("art-cached");
      assert.equal(downloads, retryArt ? 2 : 1, "Repeated talent art request");
      changed("art-pending", "art-cached", "530x420+145+187");
      console.log("Talent artwork reused through rank changes and reload");
    }
    assert.deepEqual(errors, []);
    console.log("Percentage ranks and reload passed");
  } else if (fork) {
    assert.equal(start.available, 51);
    await page.keyboard.press("n");
    await shot("unspent");
    for (let spent = 1; spent <= 15; spent++) {
      await choose(217, spent <= 5 ? 199 : spent <= 10 ? 264 : 329);
      await talents((t) => t.spent === spent);
    }
    await choose(345, 394);
    await page.mouse.move(471, 394, { steps: 8 });
    await shot("fork");
    assert.equal((await talents()).spent, 15);
    await choose(926, 575);
    const committed = await talents((t) => t.spent === 16);
    const path = committed.choices.find((c) => c.tier === 3 && c.rank);
    assert.equal(path.column, 1);
    assert.equal(path.excludes.length, 3);
    for (const index of path.excludes) {
      assert(!committed.choices[index].action);
      assert(committed.choices[index].reason.includes(path.name));
    }
    await shot("chosen-branch");
    let points = committed.spent;
    for (const [column, tier, ranks] of [
      [1, 3, 4],
      [0, 4, 3],
      [1, 0, 3],
      [2, 0, 2],
      [1, 1, 1],
      [1, 5, 1],
    ]) {
      for (let i = 0; i < ranks; i++) {
        await choose(217 + column * 127, 199 + tier * 65);
        points++;
        await talents((t) => t.spent === points);
      }
    }
    const finalTalent = (t) =>
      t.choices.find((c) => c.tree === 0 && c.tier === 6);
    assert.equal(points, 30);
    assert(finalTalent(await talents()).action);
    await choose(345, 589);
    const trained = await talents((t) => t.spent === 31);
    assert(finalTalent(trained).learned);
    assert(finalTalent(trained).detail.includes(" hit · "));
    await shot("final-talent");
    const restored = await enter();
    assert.deepEqual(restored.tree_spent, [31, 0, 0]);
    assert(finalTalent(restored).learned);
    assert.deepEqual(errors, []);
    console.log("Branch confirmation and reload passed");
  } else if (progression) {
    const ranks = Object.values(
      read(join(root, "shared/field_combat.json")).apprentice,
    );
    const checkBook = async (id, name) => {
      const members = await roster((heroes) =>
        id
          ? heroes.some(
              (hero) => hero.id === id && hero.talents?.roadmap?.length,
            )
          : heroes.every((hero) => !hero.talents?.roadmap),
      );
      assert.deepEqual(
        members.filter((h) => h.talents?.roadmap).map((h) => h.id),
        id ? [id] : [],
      );
      if (id) {
        const map = members.find((h) => h.id === id).talents.roadmap;
        assert(map.some((item) => item.learned));
        assert(map.some((item) => !item.learned && item.xp > start.xp));
        assert(map.every((item) => item.name && item.detail));
        const skill = map.find((item) => item.kind === "apprentice");
        const rank = ranks.find((entry) => entry.name === skill?.name);
        assert(rank && !skill.detail.includes("#%"));
        if (rank.percent) assert(skill.detail.includes(rank.percent + "%"));
        const followUp = map.find((item) => item.kind === "rhythm");
        assert(followUp && !followUp.detail.includes("#"));
        if (["Reap", "Ember", "Ripple"].includes(followUp.name)) {
          assert.match(followUp.detail, /[0-9]+%/);
        }
      }
      if (name) await shot(name);
    };
    assert.equal(start.xp, fixture.Masteries.alden?.Training ?? 0);
    await checkBook("");
    await page.keyboard.press("p");
    await checkBook("alden", "book-alden");
    await choose(234, 402);
    await checkBook("alden", "book-detail");
    await page.mouse.move(360, 344);
    await page.mouse.wheel(0, 750);
    await shot("book-later");
    const desktop = "445x405+695+216";
    changed("book-detail", "book-later", "486x384+156+237");
    if (!starter) {
      await choose(441, 553);
      await checkBook("alden", "book-follow-up");
      changed("book-later", "book-follow-up", desktop);
    }
    await choose(886, 61);
    await checkBook("", "book-talents");
    await choose(1018, 61);
    await checkBook("", "party-tab");
    changed("book-talents", "party-tab", desktop);
    await choose(733, 61);
    if (directions) {
      assert(!start.at_camp);
      await choose(886, 61);
      await shot("away");
      await choose(926, 634);
      await shot("directions");
      changed("away", "directions", desktop);
      assert.deepEqual(errors, []);
      console.log("Training directions passed");
    } else {
      await checkBook("alden", "book-back");
      changed("book-talents", "book-back", desktop);
      await choose(769, 137);
      await checkBook("alden", "book-training");
      await choose(1027, 137);
      await checkBook("alden", "book-lessons");
      await choose(512, 137);
      await checkBook("alden", "book-class");
      changed("book-training", "book-class", desktop);
      changed("book-alden", "book-detail", desktop);
      await choose(530, 524);
      await checkBook("", "book-technique");
      await choose(733, 61);
      await checkBook("alden");
      if (starter) {
        await choose(512, 137);
        await checkBook("alden", "starter-tree");
        await choose(403, 344);
        await checkBook("alden", "starter-upgrade");
        changed("starter-tree", "starter-upgrade", desktop);
        assert.equal(read(save).Progress.XP, 0);
      } else {
        await choose(216, 61);
        await checkBook("rook", "book-rook");
        await page.keyboard.press("c");
        await checkBook("", "party-rook");
        await page.keyboard.press("p");
        await checkBook("rook", "return-rook");
        changed("book-back", "book-rook", desktop);
        await page.setViewportSize({ width: 840, height: 1020 });
        await shot("portrait-rook");
        await choose(274, 59, true);
        await checkBook("mira", "portrait-mira");
        changed("portrait-rook", "portrait-mira", "528x265+155+675");
        await choose(699, 53, true);
        await checkBook("");
        await page.keyboard.press("n");
        await checkBook("", "portrait-talents");
        await page.keyboard.press("Escape");
        await talents();
        await page.keyboard.press("p");
        await checkBook("alden", "portrait-alden");
        changed("portrait-talents", "portrait-alden", "528x265+155+675");
        for (const id of fixture.Lineup) {
          assert.deepEqual(
            read(save).Masteries[id].Builds,
            fixture.Masteries[id].Builds,
          );
        }
      }
    }
    assert.deepEqual([...leaders], [0]);
    assert.equal((await talents()).spent, start.spent);
    assert.deepEqual(errors, []);
    console.log("Progression map checks passed");
  } else {
    assert.equal(start.max_points, 51);
    assert.equal(start.choices.length, 54);
    assert.equal(start.trees.length, 3);
    assert(start.at_camp && start.available >= 7);
    await page.keyboard.press("c");
    await shot("party");
    await choose(884, 642);
    await shot("open");
    const tree = "530x420+145+187";
    const inspect = "380x375+736+175";
    const first = [217, 199];
    const second = [217, 264];
    await choose(412, 654);
    await shot("second-tree");
    changed("open", "second-tree", tree);
    await choose(603, 654);
    await shot("third-tree");
    changed("second-tree", "third-tree", tree);
    await choose(221, 654);
    await page.mouse.move(...second);
    await shot("requires");
    await page.mouse.move(...first);
    await shot("hover-ready");
    changed("requires", "hover-ready", inspect);
    assert.equal((await talents()).spent, 0);
    for (let spent = 1; spent <= 7; spent++) {
      const index = spent <= 5 ? 0 : 7;
      const before = await talents();
      const node = before.choices[index];
      assert(node.action && node.next_detail);
      if (spent < 6) assert(!before.choices[7].action);
      await choose(...(spent <= 5 ? first : second));
      const updated = await talents((t) => t.spent === spent);
      assert.equal(updated.choices[index].rank, node.rank + 1);
      assert.equal(updated.choices[index].detail, node.next_detail);
      assert.equal(updated.available, start.available - spent);
      assert.deepEqual(updated.tree_spent, [spent, 0, 0]);
      if (spent === 2 || spent === 5 || spent === 7)
        await shot("rank-" + spent);
    }
    await choose(1018, 61);
    await shot("trained-party");
    await choose(886, 61);
    await choose(597, 139);
    await shot("compare");
    await choose(555, 423);
    await choose(926, 575);
    const picked = await talents((t) => t.techniques[1].learned);
    assert(!picked.techniques[0].learned);
    assert(picked.reset);
    assert.equal(picked.gold, fixture.Gold);
    assert.equal(picked.reset_cost, 1);
    assert.equal(picked.next_reset_cost, 5);
    await shot("chosen");
    await page.setViewportSize({ width: 840, height: 1020 });
    await shot("portrait");
    await choose(420, 936, true);
    await shot("confirm");
    await choose(420, 876, true);
    const cancelled = await talents();
    assert(cancelled.techniques[1].learned);
    assert.equal(cancelled.gold, picked.gold);
    assert.equal(cancelled.reset_cost, picked.reset_cost);
    await shot("cancel");
    await choose(420, 936, true);
    await choose(420, 936, true);
    const cleared = await talents((t) => t.available === start.available);
    assert(!cleared.techniques.some((t) => t.learned));
    assert.equal(cleared.gold, picked.gold - picked.reset_cost);
    assert.equal(cleared.reset_cost, picked.next_reset_cost);
    assert(!cleared.reset);
    await shot("reset");
    await choose(625, 197, true);
    await shot("portrait-tree");
    await choose(618, 654, true);
    await shot("portrait-third-tree");
    changed("portrait-tree", "portrait-third-tree", "550x330+139+298");
    await choose(217, 253, true);
    await shot("portrait-inspect");
    assert.equal((await talents()).spent, 0);
    await choose(276, 936, true);
    const trained = await talents((t) => t.choices[4].learned);
    assert.equal(trained.choices[4].rank, 1);
    assert.deepEqual(trained.tree_spent, [0, 0, 1]);
    await choose(276, 936, true);
    const retrained = await talents((t) => t.choices[4].rank === 2);
    assert(retrained.gold < retrained.reset_cost && !retrained.reset);
    await choose(568, 936, true);
    await choose(568, 936, true);
    await shot("changed");
    const saved = await enter();
    assert.equal(saved.gold, cleared.gold);
    assert.equal(read(save).Gold, cleared.gold);
    assert.equal(saved.reset_cost, picked.next_reset_cost);
    assert.equal(saved.next_reset_cost, 10);
    assert(!saved.reset);
    assert(
      saved.choices[4].rank === 2 &&
        saved.available === start.available - 2 &&
        !saved.techniques.some((t) => t.learned),
    );
    assert.deepEqual(errors, []);
    console.log("Talent order checks passed");
  }
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

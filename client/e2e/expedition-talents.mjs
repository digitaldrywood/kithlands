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
const starter = process.argv.includes("--starter");
const directions = process.argv.includes("--directions");
if (directions) {
  assert(starter);
  fixture.surveyed.push([-85, 0]);
}
if (starter) {
  assert.deepEqual(fixture.Lineup, ["alden", "", ""]);
  assert.equal(fixture.Progress.XP, 0);
} else {
  assert.deepEqual(fixture.Lineup, ["alden", "rook", "mira"]);
  assert.equal(fixture.Leader, 0, "Use a party fixture led by Alden");
  assert(fixture.Masteries.alden.Builds.every((mask) => !mask));
}
const progression = starter || process.argv.includes("--progression");
if (!progression) {
  const rules = read(join(root, "shared/field_talents.json"));
  const threshold = rules.techniques.steps[0];
  fixture.Gold = 5;
  fixture.Masteries.alden.Training = threshold;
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
  const alden = (members) =>
    members.find((hero) => hero.id === "alden").talents;
  async function talents(test = () => true) {
    return alden(await roster((members) => test(alden(members))));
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
    return talents();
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
  const start = await enter();
  if (progression) {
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
      }
      if (name) await shot(name);
    };
    assert.equal(start.xp, fixture.Masteries.alden?.Training ?? 0);
    await checkBook("");
    await page.keyboard.press("p");
    await checkBook("alden", "book-alden");
    await choose(521, 256);
    await checkBook("alden", "book-detail");
    await page.mouse.move(360, 344);
    await page.mouse.wheel(0, 750);
    await shot("book-later");
    const desktop = "445x405+695+216";
    changed("book-detail", "book-later", "486x384+156+237");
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
      await choose(966, 634);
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
    assert.equal(start.choices.length, 36);
    assert.equal(start.trees.length, 3);
    assert(start.at_camp && start.available >= 7);
    await page.keyboard.press("c");
    await shot("party");
    await choose(884, 642);
    await shot("open");
    const tree = "616x420+150+260";
    await choose(459, 207);
    await shot("second-tree");
    changed("open", "second-tree", tree);
    await choose(681, 207);
    await shot("third-tree");
    changed("second-tree", "third-tree", tree);
    await choose(237, 207);
    await choose(459, 652);
    await shot("requires");
    assert.equal((await talents()).spent, 0);
    for (let spent = 1; spent <= 7; spent++) {
      const index = spent <= 5 ? 0 : 6;
      const before = await talents();
      const node = before.choices[index];
      assert(node.action && node.next_detail);
      if (spent < 6) assert(!before.choices[6].action);
      await choose(293, spent <= 5 ? 270 : 334);
      await choose(966, 575);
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
    await choose(674, 149);
    await shot("compare");
    await choose(614, 423);
    await choose(966, 575);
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
    await choose(615, 205, true);
    await shot("portrait-tree");
    await choose(618, 266, true);
    await shot("portrait-third-tree");
    changed("portrait-tree", "portrait-third-tree", "550x330+139+298");
    await choose(271, 322, true);
    await choose(276, 936, true);
    await talents((t) => t.choices[4].learned);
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

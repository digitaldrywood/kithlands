import assert from "node:assert/strict";
import { chromium } from "@playwright/test";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { copyFileSync, mkdtempSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port > 1023 && port < 65536);
const viewport = { width: 1280, height: 720 };
const dir = mkdtempSync(join(root, "client/tmp/first-harvest-"));
console.log(dir);
const build = join(root, "client/tmp/expedition-" + port);
const craft = process.argv.includes("--craft");
const roster = process.argv.includes("--roster");
const fallen = process.env.KITHLANDS_FALLEN_SAVE;
const fishing = process.argv.includes("--fishing");
const touchFishing = fishing && process.argv.includes("--touch");
if (fishing) {
  execFileSync(
    "go",
    [
      "test",
      "./cmd/mill_preview",
      "-run",
      "^TestFishingBankFixture$",
      "-count=1",
    ],
    {
      cwd: join(root, "server"),
      env: {
        ...process.env,
        KITHLANDS_FISHING_FIXTURE: join(dir, "company.json"),
      },
      stdio: "inherit",
    },
  );
}
if (fallen) copyFileSync(fallen, join(dir, "company.json"));
const server = spawn(
  join(build, "field"),
  [
    "-port",
    "0",
    "-report-port",
    "-field",
    ...(fishing ? [] : ["-create"]),
    "-save",
    join(dir, "company.json"),
    "-web",
    join(build, "web"),
    "-shared",
    join(root, "shared"),
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let context, page;
try {
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Field server stopped");
    }),
  ]);
  assert(Number(bound) > 0);
  const base = "http://127.0.0.1:" + bound + "/";
  async function step(command = {}) {
    const r = await fetch(base + "step?slot=1", {
      method: "POST",
      body: JSON.stringify(command),
      signal: AbortSignal.timeout(10000),
    });
    assert(r.ok);
    return r.json();
  }
  if (!fallen && !fishing) {
    const first = await step({
      action: craft ? "create:alden:spring" : "create:alden:cleave",
    });
    assert.equal(first.story.id, "alden");
    await step({ action: "guide:seen" });
    const camp = await step({ action: "story:leave" });
    assert(!camp.story?.id);
  }
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    headless: true,
    hasTouch: roster || touchFishing,
    viewport,
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = context.pages()[0];
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      errors.push(m.text().slice(0, 240));
  });
  const frame = async (predicate, timeout = 8000) => {
    const response = await page.waitForResponse(
      async (r) =>
        r.ok() && r.url().includes("/step?") && predicate(await r.json()),
      { timeout },
    );
    return response.json();
  };
  const shot = async (name) => {
    await page.waitForTimeout(450);
    await page.screenshot({ path: join(dir, name + ".png") });
  };
  const samples = process.argv.includes("--samples");
  let requests = 0;
  if (samples) {
    const index = JSON.parse(readFileSync(join(build, "game/hero_index.json")));
    await page.route(
      "**/packs/" + index.specimen_art.hash + ".zip",
      (route) => {
        requests++;
        if (requests === 1) return route.fulfill({ status: 200, body: "bad" });
        return route.continue();
      },
    );
  }
  await page.goto(base, { waitUntil: "commit" });
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  const start = await frame((f) => f.party?.length === 1, 45000);
  if (samples) {
    assert.equal(requests, 0);
    await page.keyboard.press("k");
    await shot("recipes");
    assert.equal(requests, 1);
    await Promise.all([
      page.waitForResponse((r) => r.url().endsWith(".zip") && r.ok(), {
        timeout: 8000,
      }),
      page.mouse.click(736, 462),
    ]);
    await shot("restored");
    await page.mouse.click(913, 126);
    await shot("samples");
    assert.equal(requests, 2);
    assert.deepEqual(errors, []);
  } else if (fallen) {
    assert.equal(start.recovery.stage, "fallen");
    await shot("fallen");
    await page.mouse.click(516, 401);
    await frame((f) => f.recovery?.stage === "spirit");
    await shot("spirit");
    const saves = page.waitForResponse(
      (r) => r.ok() && r.url().includes("list=1"),
    );
    await page.keyboard.press("F8");
    await saves;
    await shot("spirit-saves");
    await page.keyboard.press("Escape");
    await frame((f) => f.recovery?.stage === "spirit");
    await page.mouse.click(516, 133);
    await frame((f) => f.recovery?.can_reclaim, 30000);
    await shot("reclaim");
    await page.mouse.click(516, 133);
    await frame((f) => !f.recovery && f.party[0].hp > 0);
    await shot("returned");
    assert.deepEqual(errors, []);
    console.log("PASS · release, spirit walk and reclaim");
  } else if (roster) {
    assert(start.can_swap);
    await shot("camp");
    await page.mouse.click(84, 104);
    await shot("companions");
    await page.keyboard.press("Escape");
    await shot("closed");
    await page.setViewportSize({ width: 800, height: 1100 });
    await shot("portrait");
    await page.touchscreen.tap(88, 126);
    await shot("touch-roster");
    const end = await frame((f) => f.party?.length === 1);
    assert.equal(end.formation, start.formation);
    assert(!end.story?.id);
    await page.touchscreen.tap(410, 961);
    const recruited = await frame((f) => !!f.story?.id, 30000);
    assert.equal(recruited.story.id, start.recruit_pick);
    await shot("recruitment");
    assert.deepEqual(errors, []);
    console.log("PASS · solo shortcut and deliberate story start");
  } else if (fishing) {
    assert(start.available.includes("crossing"));
    assert(Math.hypot(start.party[0].x + 2.5, start.party[0].z + 33) > 9);
    await page.waitForTimeout(900);
    for (let i = 0; i < 11; i++) await page.keyboard.press("]");
    await page.waitForTimeout(1200);
    const cursor = () =>
      page
        .locator("#canvas")
        .evaluate((canvas) => getComputedStyle(canvas).cursor);
    if (!touchFishing) await page.mouse.move(493, 125);
    await shot("shoal");
    if (!touchFishing) assert.equal(await cursor(), "pointer");
    const action = page.waitForRequest(
      (r) =>
        r.url().includes("/step?") &&
        (r.postDataJSON()?.action || r.postDataJSON()?.go),
    );
    if (touchFishing) await page.touchscreen.tap(493, 125);
    else await page.mouse.click(493, 125, { button: "right" });
    const command = (await action).postDataJSON();
    assert.equal(command.action, "use:crossing");
    await frame((f) => f.gathering === "crossing", 15000);
    await shot("fishing");
    const hooked = await frame((f) =>
      f.angling?.some((line) => line.id === "crossing" && line.command),
    );
    assert(hooked.available.includes("crossing"));
    await shot("catch");
    const opened = frame((f) =>
      f.events?.some(
        (event) => event.kind === "angle" && event.target === "crossing",
      ),
    );
    if (touchFishing) await page.touchscreen.tap(1140, 677);
    else await page.keyboard.press("f");
    await opened;
    await shot("second-bite");
    const saved = await step({ init: true });
    assert.equal(saved.inventory.find((i) => i.id === "trout")?.quantity, 1);
    assert.deepEqual(errors, []);
    console.log(
      "PASS · shoal approach, Brown trout in bags and second bite controls",
    );
  } else if (craft) {
    const click = async (x, y) => {
      await page.mouse.click(x, y);
      await page.waitForTimeout(360);
    };
    const key = async (name) => {
      await page.keyboard.press(name);
      await page.waitForTimeout(360);
    };
    const plot = (f) => f.crops?.find((c) => c.plot === "plot");
    const inventory = async () => (await step({ init: true })).inventory;
    assert.equal(start.party[0].role, "Healer");
    assert.deepEqual(start.party[0].primaries, []);
    assert(
      !(await inventory()).some((i) => i.id === "flax" || i.slot === "wrists"),
    );
    await page.waitForTimeout(1500);
    await key("k");
    const inspectRecipe = async (count) => {
      await page.mouse.move(336, 322);
      await page.waitForTimeout(850);
      await shot("bindings-" + count);
      await page.mouse.move(1120, 625);
    };
    await shot("sources");
    const catalog = await step({ init: true });
    const binding = catalog.recipes.find((r) => r.id === "makeriverwrap");
    assert.equal(binding.quality_range, "uncommon");
    assert.equal(binding.higher_recipe, "bind_moondrop_shoulders");
    await click(336, 322);
    await shot("bindings-limit");
    await click(885, 398);
    await shot("higher-recipe");
    await click(740, 342);
    await shot("bindings-return");
    const inspected = await step({ init: true });
    assert.equal(inspected.recipe_pin, catalog.recipe_pin);
    assert(!inspected.path?.length);
    await click(336, 253);
    assert(start.services.merchant.id && start.merchant_prices.flax > 0);
    await click(884, 427);
    await shot("flax-merchant");
    const mapped = await step({ init: true });
    assert(!mapped.path?.length && !mapped.vendor);
    assert.equal(mapped.gold, start.gold);
    await key("Escape");
    await key("k");
    await shot("back-from-market");
    await inspectRecipe(0);
    await page.setViewportSize({ width: 800, height: 1100 });
    await shot("supplies-portrait");
    await page.setViewportSize(viewport);
    await page.waitForTimeout(450);
    await click(775, 427);
    await shot("seed");
    await click(290, 132);
    await shot("back-from-seed");
    await click(775, 427);
    await click(865, 583);
    await frame((f) => plot(f)?.id === "flax");
    await key("Escape");
    await key("k");
    await click(747, 578);
    await click(761, 576);
    await frame((f) => f.party[0].primaries.includes("Weaving"));
    await shot("weaving");
    await click(703, 455);
    await frame((f) => f.survey && f.survey_icons?.mint === "herb");
    await shot("tracking-herbs");
    await click(703, 455);
    await frame(
      (f) =>
        f.survey &&
        f.muted_trades?.includes("Herbalism") &&
        !f.survey_icons?.mint,
    );
    await click(952, 582);
    await shot("after-weaving");
    await click(775, 427);
    await shot("growing");
    await click(860, 580);
    for (const n of [1, 2]) {
      if (n === 2) {
        assert.equal((await step({ init: true })).nearby[0]?.id, "plot");
        await key("f");
        await frame(
          (f) => plot(f)?.id === "flax" && f.nearby[0]?.id === "plot",
        );
        await key("f");
      }
      await frame((f) => plot(f)?.watered);
      await frame((f) => plot(f)?.ripe && f.nearby[0]?.id === "plot", 65000);
      if (n === 1) await shot("harvest");
      await key("f");
      await frame((f) => !plot(f));
      assert.equal(
        (await inventory()).find((i) => i.id === "flax")?.quantity,
        n,
      );
      await key("k");
      await inspectRecipe(n);
      if (n === 1) await key("Escape");
    }
    await click(706, 183);
    await shot("stocked");
    await click(965, 580);
    await shot("station-map");
    await key("Escape");
    await shot("workshop");
    await click(475, 365);
    await frame((f) => f.station === "craft" && !f.path?.length);
    await page.waitForTimeout(500);
    await shot("bench");
    await Promise.all([
      frame((f) => f.inventory?.some((i) => i.template_id === "riverwrap")),
      click(859, 580),
    ]);
    const gear = (await inventory()).find((i) => i.template_id === "riverwrap");
    assert(gear && !gear.equipped && gear.power + gear.armor > 0);
    await shot("craft-receipt");
    await click(645, 650);
    await shot("crafted");
    await Promise.all([
      frame((f) => f.inventory?.some((i) => i.id === gear.id && i.equipped)),
      click(857, 609),
    ]);
    const equipped = await inventory();
    assert(
      equipped.some(
        (i) => i.id === gear.id && i.equipped && i.slot === "wrists",
      ),
    );
    assert(!equipped.some((i) => i.id === "flax"));
    await shot("worn");
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Grow two flax, weave River bindings and equip the first wrist upgrade",
    );
  } else {
    assert(start.sky.gather);
    const mint = (f) => f.nearby.find((o) => o.id === "mint");
    assert(start.available.includes("mint") && !mint(start));
    await page.waitForTimeout(1250);
    const cursor = () =>
      page
        .locator("#canvas")
        .evaluate((canvas) => getComputedStyle(canvas).cursor);
    await shot("camp");
    await page.mouse.move(212, 540);
    await page.waitForTimeout(350);
    assert.equal(await cursor(), "pointer");
    await page.mouse.click(212, 540);
    await shot("talk");
    await page.mouse.click(1024, 443);
    await frame((f) => f.sky.mementos?.[start.sky.place] === 1);
    await shot("return-watch");
    if (process.argv.includes("--keepsake")) {
      await page.mouse.click(942, 495);
      await shot("rest-options");
      const [dusk] = await Promise.all([
        frame((f) => f.sky.watch === 2),
        page.mouse.click(712, 325),
      ]);
      assert.equal(dusk.sky.mementos[start.sky.place], 1);
      assert.equal(dusk.gold, start.gold);
      await shot("collect");
      await page.mouse.move(212, 540);
      await page.waitForTimeout(350);
      assert.equal(await cursor(), "pointer");
      await page.mouse.click(212, 540);
      await shot("reply");
      const [paid] = await Promise.all([
        frame((f) => f.sky.mementos?.[start.sky.place] === -1),
        page.keyboard.press("1"),
      ]);
      assert.equal(paid.gold, start.gold + 3);
      await shot("keepsake");
      await page.keyboard.press("1");
      await page.keyboard.press("Escape");
      await shot("claimed");
      assert.equal((await step({ init: true })).gold, paid.gold);
      assert.deepEqual(errors, []);
      console.log("PASS · rest at camp, return at dusk and collect once");
    } else {
      await page.keyboard.press("Escape");
      await shot("field");
      await page.mouse.move(210, 415);
      await page.waitForTimeout(350);
      assert.equal(await cursor(), "pointer");
      await page.mouse.click(210, 415);
      await shot("mentor");
      await page.keyboard.press("Escape");
      await page.keyboard.press("l");
      await shot("almanac");
      await page.keyboard.press("Escape");
      await page.mouse.move(814, 428);
      await shot("discover");
      assert.equal(await cursor(), "pointer");
      await page.mouse.move(636, 480);
      await page.waitForTimeout(350);
      assert.equal(await cursor(), "default");
      assert((await step({ init: true })).available.includes("mint"));
      const [arrival] = await Promise.all([
        frame((f) =>
          f.events?.some(
            (e) => e.kind === "review_trade" && e.target === "mint",
          ),
        ),
        page.mouse.click(814, 428),
      ]);
      assert.equal(mint(arrival)?.missing_trade, "Herbalism");
      assert.deepEqual(arrival.party[0].primaries, []);
      await shot("trade");
      await page.mouse.click(861, 582);
      const learned = await frame((f) =>
        f.party[0].primaries.includes("Herbalism"),
      );
      assert(mint(learned) && !mint(learned).missing_trade);
      const returnKey = process.argv.includes("--return-key");
      const fromTraining =
        returnKey || process.argv.includes("--return-gather");
      const uses = [];
      if (fromTraining) {
        page.on("request", (request) => {
          if (!request.url().includes("/step?")) return;
          const action = request.postDataJSON()?.action;
          if (action?.startsWith("use:")) uses.push(action);
        });
        assert(learned.available.includes("mint") && !learned.gathering);
        await page.waitForTimeout(700);
        await shot("trained");
        if (returnKey) {
          await page.keyboard.press("Escape");
          await shot("return-key");
        }
        const ready = await step({ init: true });
        assert(ready.available.includes("mint") && !ready.gathering);
        assert.deepEqual(uses, []);
      } else {
        await page.keyboard.press("Escape");
        await shot("learned");
        await page.keyboard.press("k");
        await page.waitForTimeout(450);
        await page.mouse.click(913, 126);
        await shot("field-guide");
        if (process.argv.includes("--release")) {
          await page.mouse.dblclick(960, 582, { delay: 90 });
          await shot("repeat-click");
          assert.deepEqual((await step({ init: true })).party[0].primaries, [
            "Herbalism",
          ]);
          await page.mouse.click(861, 582);
          await shot("review-release");
          await page.mouse.click(745, 582);
          await shot("kept");
          assert.deepEqual((await step({ init: true })).party[0].primaries, [
            "Herbalism",
          ]);
          await page.mouse.click(861, 582);
          await page.waitForTimeout(450);
          await page.mouse.click(960, 527);
          const released = await frame(
            (f) => f.party[0].primaries.length === 0,
          );
          assert.equal(mint(released)?.missing_trade, "Herbalism");
          await shot("released");
          await page.mouse.click(861, 582);
          await frame((f) => f.party[0].primaries.includes("Herbalism"));
        }
        await page.keyboard.press("Escape");
        await page.waitForTimeout(450);
        await page.mouse.move(770, 410);
        await shot("gather");
        assert.equal(await cursor(), "pointer");
      }
      const [harvest] = await Promise.all([
        frame((f) => !f.available.includes("mint")),
        returnKey
          ? page.keyboard.press("f")
          : fromTraining
            ? page.mouse.click(861, 582)
            : page.mouse.click(770, 410, { button: "right" }),
      ]);
      assert(!harvest.nearby.some((o) => o.id === "mint"));
      await shot("done");
      if (fromTraining) assert.deepEqual(uses, ["use:mint"]);
      else assert.equal(await cursor(), "default");
      const saved = await step({ init: true });
      assert.equal(saved.inventory.find((i) => i.id === "mint")?.quantity, 1);
      assert.deepEqual(errors, []);
      console.log(
        "PASS · conversation by body click, trade review, training and first harvest",
      );
    }
  }
} catch (error) {
  if (page) await page.screenshot({ path: join(dir, "failed.png") });
  throw error;
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

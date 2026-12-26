import { closeProofBrowser } from "./expedition-cleanup.mjs";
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
const joint = process.argv.includes("--joint");
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const build = join(root, "client/tmp", "expedition-" + port);
const dir = mkdtempSync(join(root, "client/tmp/expedition-mail-"));
console.log(dir);
const save = join(dir, "fixture.json");
const load = () => JSON.parse(readFileSync(save, "utf8"));
const { sites } = JSON.parse(
  readFileSync(join(root, "shared/field_world.json"), "utf8"),
);
execFileSync("go", ["test", ".", "-run", "^TestPartyFixture$", "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    KITHLANDS_PARTY_FIXTURE: save,
    KITHLANDS_PACK_FIXTURE: joint ? "joint" : "1",
  },
  stdio: "inherit",
});
const fixture = load();
if (!joint) fixture.Unlocked.brin = true;
const errors = [];
const context = await chromium.launchPersistentContext(join(dir, "profile"), {
  viewport: { width: 1280, height: 720 },
  headless: true,
  hasTouch: joint,
  ...(process.platform === "darwin"
    ? { channel: "chrome", args: ["--use-angle=metal"] }
    : {}),
});
async function visit(company, siteID, run) {
  const { x, z } = sites.find((site) => site.id === siteID);
  company.Members = company.Members.map(() => ({ x, z }));
  writeFileSync(save, JSON.stringify(company));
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
  let page;
  try {
    const lines = createInterface({ input: server.stdout });
    const [bound] = await Promise.race([
      once(lines, "line"),
      once(server, "exit").then(() => {
        throw Error("Server failed");
      }),
    ]);
    assert(Number(bound) > 0);
    page = await context.newPage();
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (m) => {
      if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
        errors.push(m.text().slice(0, 240));
    });
    async function frame(test = () => true, timeout = 7000) {
      return (
        await page.waitForResponse(
          async (r) =>
            r.ok() && r.url().includes("/step?") && test(await r.json()),
          { timeout },
        )
      ).json();
    }
    async function shot(name) {
      await frame();
      await page.screenshot({ path: join(dir, name + ".png") });
      console.log(name);
    }
    async function click(x, y) {
      await page.mouse.click(x, y);
      await frame();
    }
    const [initial] = await Promise.all([
      joint ? frame((state) => state.recipes?.length, 120000) : null,
      page.goto("http://127.0.0.1:" + bound + "/", { waitUntil: "commit" }),
    ]);
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    await frame((f) => f.storage, 90000);
    await shot(siteID);
    if (joint) {
      await run({ page, frame, click, shot, recipes: initial.recipes });
      assert.deepEqual(errors, []);
      return;
    }
    await page.keyboard.press("b");
    await shot(siteID + "-bags");
    if (siteID === "market") {
      await page.mouse.move(905, 280);
      await page.waitForTimeout(950);
      await shot("inspection");
      for (const locked of [true, false]) {
        await page.route(
          "**/step?*",
          (route) =>
            route.continue({
              postData: JSON.stringify({
                ...route.request().postDataJSON(),
                action: "lock:gear-2:" + Number(locked),
              }),
            }),
          { times: 1 },
        );
        await frame((f) =>
          f.inventory?.some(
            (item) => item.id === "gear-2" && !!item.locked === locked,
          ),
        );
        await shot(locked ? "protected" : "released");
      }
      await click(905, 280);
      await shot("selected");
      const actions = [];
      page.on("request", (request) => {
        if (!request.url().includes("/step?")) return;
        const action = request.postDataJSON()?.action;
        if (action) actions.push(action);
      });
      async function tabs(count) {
        for (let i = 0; i < count; i++) await page.keyboard.press("Tab");
      }
      await page.keyboard.press("Escape");
      await page.keyboard.press("b");
      await tabs(2);
      await page.keyboard.press("Enter");
      await tabs(9);
      await shot("inspect-key");
      await page.keyboard.press("Enter");
      await tabs(1);
      await shot("try-key");
      await page.keyboard.press("Enter");
      await tabs(1);
      await shot("equip-key");
      await tabs(1);
      await shot("lock-key");
      assert.deepEqual(actions, []);
      await page.keyboard.press("Enter");
      const protectedGear = await frame((f) =>
        f.inventory?.some((item) => item.locked),
      );
      const locked = protectedGear.inventory.find((item) => item.locked);
      assert.equal(locked.slot, "head");
      await shot("unlock-key");
      await page.keyboard.press("Enter");
      await frame((f) =>
        f.inventory?.some((item) => item.id === locked.id && !item.locked),
      );
      assert.deepEqual(actions, [
        "lock:" + locked.id + ":1",
        "lock:" + locked.id + ":0",
      ]);
      await tabs(6);
      await page.keyboard.press("Enter");
      await shot("salvage-back");
      await page.keyboard.press("Escape");
      await shot("salvage-cancel");
      for (let i = 0; i < 7; i++) await page.keyboard.press("Shift+Tab");
      await page.keyboard.press("Enter");
      await frame((f) =>
        f.inventory?.some((item) => item.id === locked.id && item.equipped),
      );
      await shot("worn-key");
      await page.waitForTimeout(400);
      await page.keyboard.press("Enter");
      await frame((f) =>
        f.inventory?.some((item) => item.id === locked.id && !item.equipped),
      );
      assert.deepEqual(actions.slice(2), [
        "outfit:alden:wear:" + locked.id,
        "outfit:alden:remove:" + locked.id,
      ]);
      await page.keyboard.press("b");
      await frame();
    }
    if (siteID === "smith") {
      await click(905, 280);
      await click(1116, 596);
      await shot("forge-selection");
      await run({ frame, click, shot });
      assert.deepEqual(errors, []);
      return;
    }
    await click(1010, 46);
    const opened = await frame((f) => f.storage?.fitting === "alden");
    await shot(siteID + "-open");
    await run({ opened, frame, click, shot });
    assert.deepEqual(errors, []);
  } catch (e) {
    console.log(errors);
    if (page)
      await page
        .screenshot({ path: join(dir, siteID + "-failure.png") })
        .catch(() => {});
    throw e;
  } finally {
    await page?.close();
    server.kill();
    if (server.exitCode === null && !server.signalCode)
      await once(server, "exit");
  }
}

async function projects() {
  await visit(
    fixture,
    "hearth",
    async ({ page, frame, click, shot, recipes }) => {
      await page.keyboard.press("k");
      await frame();
      await click(820, 184);
      await click(650, 69);
      await page.keyboard.type("vint");
      const project = recipes.find((recipe) => recipe.id === "project_cooking");
      assert.equal(project.quality_range, "epic or legendary");
      assert.match(project.project.finish, /^legendary or artifact/);
      await shot("project");
      await click(976, 581);
      await shot("review");
      await page.setViewportSize({ width: 800, height: 1100 });
      await page.waitForTimeout(500);
      await shot("portrait");
      await page.touchscreen.tap(570, 970);
      await shot("cancel");
      assert.equal((await frame()).gold, fixture.Gold);
      assert.equal(load().Goods.honey, fixture.Goods.honey);
      await page.setViewportSize({ width: 1280, height: 720 });
      await page.waitForTimeout(500);
      await click(976, 581);
      await click(749, 583);
      await frame((f) => f.gold === fixture.Gold - 45);
      await shot("crafted");
    },
  );
  const result = load();
  const crafted = result.Equipment.filter((g) => g.design === "Cooking");
  assert.equal(crafted.length, 1);
  assert(["legendary", "artifact"].includes(crafted[0].rarity));
  assert.equal(result.Gold, fixture.Gold - 45);
  for (const id of ["honey", "ironink", "sunfibre", "pike"]) {
    assert.equal(result.Goods[id], fixture.Goods[id] - 1);
  }
  console.log("PASS · joint project review, cancellation and confirmed charge");
}

async function storage() {
  const forge = structuredClone(fixture);
  forge.Gold = 20;
  forge.Goods = { ...forge.Goods, iron: 4, filings: 1 };
  forge.marks = { ...forge.marks, "accepted:bond_rook_1": 1 };
  await visit(forge, "smith", async ({ click, shot, frame }) => {
    await click(826, 532);
    await shot("forge-review");
    await click(887, 558);
    assert.equal((await frame()).gold, forge.Gold);
    await click(826, 532);
    await click(1080, 558);
    await frame((f) => f.inventory?.some((item) => item.upgrade === 1));
    await shot("forge-improved");
  });
  await visit(fixture, "market", async ({ opened, click, shot, frame }) => {
    assert(opened.storage.mailbox && !opened.storage.accessible);
    assert.deepEqual(opened.storage.mail["gear-1"], ["brin"]);
    await click(1130, 323);
    await shot("recipient");
    await click(960, 417);
    await frame((f) => f.storage.packs.brin.used === 1);
    await shot("delivered");
  });
  const delivered = load();
  assert.equal(
    delivered.Equipment.find((g) => g.id === "gear-1").pack_id,
    "brin",
  );
  await visit(delivered, "inn", async ({ opened, click, shot, frame }) => {
    assert(opened.storage.accessible && !opened.storage.mailbox);
    assert.equal(opened.storage.packs.brin.used, 1);
    await click(1043, 260);
    await shot("company");
    await click(1130, 323);
    await frame((f) => f.storage.count === 1);
    await click(1140, 260);
    await shot("deposited");
    assert.equal((await frame()).storage.vault[0].id, "gear-2");
    await click(1130, 323);
    await frame((f) => f.storage.count === 0);
    await shot("withdrawn");
  });
  const result = load();
  assert.equal(result.Equipment.length, 2);
  assert.equal(
    result.Equipment.find((g) => g.id === "gear-2").pack_id,
    undefined,
  );
  assert.equal(result.Equipment.find((g) => g.id === "gear-1").pack_id, "brin");
  console.log("PASS · merchant mail, reserve persistence and vault round trip");
}

try {
  if (joint) await projects();
  else await storage();
} finally {
  await closeProofBrowser(context, dir);
}

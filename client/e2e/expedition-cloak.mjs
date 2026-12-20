// Use the exported game and a separate, disposable founder. --stock keeps
// the rolled cloak in the bag to exercise the imported mantle instead.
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
assert(
  Number.isInteger(port) && port >= 1024 && port <= 65535,
  "Provide the build's FIELD_PORT",
);
const hero =
  process.argv.find((arg) => arg.startsWith("--hero="))?.slice(7) ?? "alden";
const stock = process.argv.includes("--stock");
const shared = join(root, "shared");
const load = (name) => JSON.parse(readFileSync(join(shared, name), "utf8"));
const founder = load("field_roster.json").find((row) => row.id === hero);
assert(founder, "Choose a playable hero");
const build = join(root, "client/tmp", "expedition-" + port);
const dir = mkdtempSync(join(root, "client/tmp/cloak-"));
console.log(dir);
const save = join(dir, "fixture.json");
execFileSync("go", ["test", ".", "-run", "^TestCloakFixture$", "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    KITHLANDS_CLOAK_FIXTURE: save,
    KITHLANDS_CLOAK_HERO: hero,
    KITHLANDS_CLOAK_STOCK: stock ? "1" : "0",
  },
  stdio: "inherit",
});
const server = spawn(
  join(build, "field"),
  [
    "-field",
    "-create",
    "-shared",
    shared,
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
      throw Error("Server exited");
    }),
  ]);
  assert(Number(bound) > 0);
  context = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: { width: 1280, height: 720 },
    headless: !process.argv.includes("--headed"),
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      errors.push(m.text().slice(0, 160));
  });
  async function frame(check = () => true, timeout = 15000) {
    const response = await page.waitForResponse(
      async (r) =>
        r.url().includes("/step?") && r.ok() && check(await r.json()),
      { timeout },
    );
    return response.json();
  }
  const initial = frame((f) => f.inventory?.length, 120000);
  await page.goto("http://127.0.0.1:" + bound + "/");
  const start = await initial;
  assert.equal(start.party.length, 1);
  assert.equal(start.party[0].hero_id, hero);
  const cloak = start.inventory.find(
    (i) => i.slot === "cloak" && !!i.equipped === !stock,
  );
  assert(
    cloak,
    JSON.stringify(start.inventory.map((i) => [i.slot, i.name, i.equipped])),
  );
  const template = load("field_economy.json").equipment.find(
    (i) => i.id === cloak.template_id,
  );
  assert(template?.slot === "cloak" && cloak.set_name === template.set_name);
  if (!stock) assert.equal(cloak.owner_id, hero);
  else assert(!start.inventory.some((i) => i.slot === "cloak" && i.equipped));
  console.log(hero, cloak.name, stock ? "stored" : "equipped");
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  await frame();
  const shots = [];
  async function shot(label) {
    const f = await frame();
    assert(!f.combat, "Combat interrupted the route");
    const { x, z } = f.party[0];
    await page.screenshot({ path: join(dir, label + ".png") });
    console.log(label, x, z);
    shots.push({ label, x, z });
    return x;
  }
  await page.keyboard.press("z");
  await page.keyboard.press("h");
  await page.mouse.move(450, 420);
  await page.mouse.down({ button: "middle" });
  await page.mouse.move(652, 461, { steps: 6 });
  await page.mouse.up({ button: "middle" });
  await page.mouse.move(26, 52);
  await page.keyboard.down("Shift");
  await page.keyboard.down("w");
  await frame((f) => f.party[0].x > start.party[0].x + 0.45);
  await page.keyboard.up("w");
  await page.keyboard.up("Shift");
  await page.waitForTimeout(1200);
  const rest = await shot("idle");
  await page.keyboard.down("w");
  await frame((f) => f.party[0].x > rest + 1.2);
  for (let i = 0; i < 4; i++) await shot("run-" + i);
  await page.keyboard.up("w");
  await shot("stop");
  await page.waitForTimeout(1100);
  await shot("settled");
  assert(shots[4].x > shots[1].x + 0.3, "No forward progress");
  if (process.argv.includes("--swim")) {
    assert.equal(hero, "fenn");
    let previous = 0;
    for (const key of ["e", "q", "s"]) {
      const from = (await frame()).party[0];
      const axis = key === "s" ? "x" : "z";
      await page.keyboard.down(key);
      try {
        const moving = await frame(
          (f) => Math.abs(f.party[0][axis] - from[axis]) > 1.15,
        );
        const delta = moving.party[0][axis] - from[axis];
        if (key === "q") assert(delta * previous < 0);
        if (key === "s") assert(delta < 0);
        previous = delta;
        for (let i = 0; i < 3; i++) await shot(key + "-" + i);
      } finally {
        await page.keyboard.up(key);
      }
    }
    await page.waitForTimeout(950);
    await shot("rest");
  }
  writeFileSync(
    join(dir, "route.json"),
    JSON.stringify({ hero, stock, cloak, shots }, null, 2),
  );
  assert.deepEqual(errors, []);
  console.log("PASS · Rear view, sprint and stop");
} catch (error) {
  await page?.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  try {
    await closeProofBrowser(context, dir);
  } finally {
    server.kill();
  }
}

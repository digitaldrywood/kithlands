// Use the real founder menu against an isolated, empty Go save.
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { existsSync, mkdtempSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";

const root = fileURLToPath(new URL("../../", import.meta.url));
const slot = Number(process.argv[2]);
assert(Number.isInteger(slot) && slot > 1023 && slot < 65536);
const build = join(root, "client/tmp/expedition-" + slot);
const dir = mkdtempSync(join(root, "client/tmp/regalia-"));
console.log(dir);
const styles = JSON.parse(
  readFileSync(join(root, "shared/field_headwear.json"), "utf8"),
);
const server = spawn(
  join(build, "field"),
  [
    "-field",
    "-create",
    "-shared",
    join(root, "shared"),
    "-save",
    join(dir, "new.json"),
    "-web",
    join(build, "web"),
    "-port",
    "0",
    "-report-port",
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let ctx;
try {
  const [port] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Preview failed to start");
    }),
  ]);
  assert(Number(port) > 0);
  const touch = process.argv.includes("--touch");
  const phoneClasses = process.argv.includes("--phone-classes");
  if (phoneClasses) assert(touch);
  const finder = process.argv.includes("--finder");
  ctx = await chromium.launchPersistentContext(join(dir, "profile"), {
    viewport: touch
      ? { width: 840, height: 1020 }
      : { width: 1280, height: 720 },
    hasTouch: touch,
    headless: !process.argv.includes("--headed"),
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = await ctx.newPage();
  const issues = [];
  page.on("requestfailed", (r) =>
    console.log(
      "Request failed",
      new URL(r.url()).pathname,
      r.failure()?.errorText,
    ),
  );
  page.on("pageerror", (e) => issues.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      issues.push(m.text());
  });
  async function shot(name, delay = 650) {
    await page.waitForTimeout(delay);
    await page.screenshot({ path: join(dir, name + ".png") });
    console.log(name);
  }
  const press = (x, y) =>
    touch ? page.touchscreen.tap(x, y) : page.mouse.click(x, y);
  // Measure handoff from navigation including the shell's 400 ms fade.
  const arrival = async (label) => {
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    const elapsed = await page.evaluate(() => Math.round(performance.now()));
    console.log("Arrival", label, elapsed, "ms");
  };
  const heritage = process.argv.includes("--heritage");
  const homelands = process.argv.includes("--homelands");
  const releases = process.argv.includes("--releases");
  const practice = releases || process.argv.includes("--practice");
  const outfits = process.argv.includes("--outfits");
  const compare = outfits || process.argv.includes("--compare");
  const allPaths = process.argv.includes("--paths");
  const crests = process.argv.includes("--crests");
  const faces = crests || process.argv.includes("--faces");
  const draft =
    phoneClasses ||
    finder ||
    allPaths ||
    practice ||
    compare ||
    homelands ||
    heritage ||
    process.argv.includes("--draft");
  const crestHero = crests && !draft ? (touch ? "rook" : "fenn") : null;
  const complexion = process.argv
    .find((arg) => arg.startsWith("--complexion="))
    ?.split("=")[1];
  const fins = process.argv.includes("--fins");
  if (fins) assert.equal(complexion, "fenn");
  if (complexion)
    assert(!draft && !faces && ["rook", "oren", "fenn"].includes(complexion));
  const creations = [];
  if (finder || practice || compare || heritage || phoneClasses) {
    page.on("request", (r) => {
      if (r.method() !== "POST" || new URL(r.url()).pathname !== "/step")
        return;
      const action = r.postDataJSON()?.action;
      if (action?.startsWith("create:")) creations.push(action);
    });
  }
  let chosen;
  const hero = async () => {
    const reply = await page.waitForResponse(
      async (r) =>
        r.ok() &&
        r.url().includes("/step?") &&
        (await r.json()).party?.[0]?.hero_id ===
          (complexion ?? crestHero ?? "alden"),
      { timeout: 60000 },
    );
    const member = (await reply.json()).party[0];
    assert.equal(member.level, 1);
    assert.equal(member.headwear, styles.at(-1).id);
    if (complexion) assert.equal(member.appearance, fins ? "003005" : "003000");
    if (crestHero) assert.equal(member.appearance, touch ? "000200" : "000100");
    if (draft) {
      assert.equal(member.name, "Rowan");
      assert.equal(member.appearance, phoneClasses ? "010011" : "010010");
      assert.equal(member.class_name, chosen.title);
      assert.equal(member.starter_armor, chosen.starter_armor);
      assert.equal(member.starter_prop, chosen.starter_prop);
      assert.equal(member.starter_weapon, chosen.lesson.weapon);
      for (const stat of ["max_hp", "power", "armor"])
        assert.equal(member[stat], chosen.lesson[stat]);
    }
  };
  const first = draft
    ? page.waitForResponse(
        async (r) =>
          r.ok() &&
          r.url().includes("/step?") &&
          (await r.json()).roster?.[0]?.classes?.length >= 3,
        { timeout: 120000 },
      )
    : null;
  const rigFile = join(build, "game/hero_index.json");
  const rigIndex = existsSync(rigFile)
    ? JSON.parse(readFileSync(rigFile, "utf8"))
    : {};
  const retryField = process.argv.includes("--retry-field");
  let fieldRequests = 0;
  let fieldPath;
  if (retryField) {
    assert(!touch, "This recovery test uses the desktop retry button");
    const field = rigIndex.region;
    fieldPath = "/packs/" + field.hash + ".zip";
    await page.route("**" + fieldPath, async (route) => {
      fieldRequests++;
      if (fieldRequests === 1) {
        // Correct length, wrong digest. A size check alone would accept it.
        await route.fulfill({ status: 200, body: Buffer.alloc(field.bytes) });
      } else await route.continue();
    });
  }
  const founderPath =
    rigIndex.alden && "/packs/" + rigIndex.alden.hash + ".zip";
  const retryFounder = process.argv.includes("--retry-founder");
  if (retryFounder) {
    assert(founderPath);
    await page.route(
      "**" + founderPath,
      (route) =>
        route.fulfill({
          status: 200,
          body: Buffer.alloc(rigIndex.alden.bytes),
        }),
      { times: 1 },
    );
  }
  const founderRequests = [];
  page.on("request", (r) => {
    if (new URL(r.url()).pathname === founderPath) founderRequests.push(r);
  });
  await page.goto("http://127.0.0.1:" + port + "/");
  await arrival("creator");
  await shot("ready");
  if (founderPath) {
    assert.equal(
      founderRequests.length,
      1,
      "Load Alden exactly once for preview",
    );
    const response = await founderRequests[0].response();
    assert(response?.ok());
    const timing = await page.evaluate((path) => {
      const entries = performance.getEntriesByType("resource");
      const rig = entries.find((r) => new URL(r.name).pathname === path);
      const core = entries.find((r) =>
        new URL(r.name).pathname.endsWith(".pck"),
      );
      return [rig?.startTime, core?.responseEnd];
    }, founderPath);
    assert(timing[0] < timing[1], "Alden loaded after the core");
    if (retryFounder) {
      const reload = page.waitForResponse(
        (r) => new URL(r.url()).pathname === founderPath && r.ok(),
        { timeout: 10000 },
      );
      await press(touch ? 595 : 640, 280);
      assert.equal((await (await reload).body()).length, rigIndex.alden.bytes);
      await shot("restored-preview");
      assert.equal(founderRequests.length, 2);
    }
  }
  async function pinch(prefix) {
    const input = await ctx.newCDPSession(page);
    const gesture = async (type, radius) => {
      const touchPoints = radius
        ? [
            { x: 580 - radius, y: 338, id: 0 },
            { x: 580 + radius, y: 338, id: 1 },
          ]
        : [];
      await input.send("Input.dispatchTouchEvent", { type, touchPoints });
      await page.waitForTimeout(65);
    };
    for (const opening of [true, false]) {
      await gesture("touchStart", opening ? 43 : 113);
      for (let i = 1; i <= 7; i++)
        await gesture("touchMove", opening ? 43 + i * 10 : 113 - i * 10);
      await gesture("touchEnd", 0);
      await shot(prefix + (opening ? "pinch-armor" : "pinch-return"));
    }
    await input.detach();
  }
  if (touch) await pinch("");
  const choosePath = (index, count) => {
    const fraction = (index + 0.5) / count;
    return press(
      touch ? 20 + fraction * 800 : 1065,
      touch ? 790 : 151 + fraction * 273,
    );
  };
  if (heritage) {
    const { roster } = await (await first).json();
    assert.equal(roster.length, 9);
    await press(touch ? 175 : 203, 555);
    for (const [i, founder] of roster.entries()) {
      assert(founder.lineage_preview.description);
      await press(
        (touch ? 74 : 101) + 112 * (i % 3),
        196 + 111 * Math.floor(i / 3),
      );
      await shot("heritage-" + founder.id);
    }
    await press(touch ? 74 : 101, 196);
    await press(touch ? 175 : 203, 657);
    await shot("culture");
    if (touch) await press(691, 905);
    else {
      await page.keyboard.press("Escape");
      await shot("back");
      const count = roster[0].classes.length;
      await choosePath(0, count);
      await shot("selected");
      const comparison = () =>
        page.screenshot({ clip: { x: 905, y: 500, width: 320, height: 98 } });
      const selected = await comparison();
      await page.mouse.move(1065, 151 + (1.5 * 273) / count);
      await shot("pointer");
      const hunter = await comparison();
      await page.keyboard.press("Tab");
      await shot("first-tab");
      await page.keyboard.press("Tab");
      await shot("keyboard");
      assert(!hunter.equals(await comparison()), "Tab kept the hover preview");
      await page.mouse.move(1075, 151 + (1.5 * 273) / count);
      await shot("pointer-return");
      assert(hunter.equals(await comparison()), "Mouse did not regain preview");
      await page.mouse.move(640, 80);
      await shot("pointer-exit");
      assert(
        selected.equals(await comparison()),
        "Leaving the list restored a stale keyboard comparison",
      );
    }
    assert.deepEqual(creations, [], "Inspection created a hero");
  }
  if (releases) {
    const { roster } = await (await first).json();
    for (const [hero, path] of [
      [0, "chain"],
      [0, "spring"],
      [1, "flame"],
    ]) {
      const options = roster[hero].classes;
      const index = options.findIndex((c) => c.id === path);
      assert(index >= 0);
      await press((touch ? 74 : 101) + 112 * hero, 196);
      await page.waitForTimeout(1100);
      await choosePath(index, options.length);
      await page.waitForTimeout(350);
      await press(touch ? 225 : 1065, touch ? 896 : 465);
      await page.waitForTimeout(path === "chain" ? 400 : 190);
      for (let i = 0; i < 9; i++) {
        await page.screenshot({
          path: join(dir, path + i + ".jpg"),
          quality: 92,
          clip: { x: touch ? 375 : 415, y: 105, width: 435, height: 545 },
        });
      }
      await choosePath((index + 1) % options.length, options.length);
      await shot(path + "-switched", 250);
      assert.deepEqual(creations, []);
      assert.deepEqual(issues, []);
    }
    console.log("PASS · Preview shots without creation");
    await press(touch ? 74 : 101, 196);
    await page.waitForTimeout(650);
  }
  if (faces || allPaths) {
    const roster = JSON.parse(
      readFileSync(join(root, "shared/field_roster.json"), "utf8"),
    );
    const packs = rigIndex;
    const offered = allPaths ? (await (await first).json()).roster : [];
    for (const [i, { id, paths }] of roster.entries()) {
      if (crests && !["rook", "fenn"].includes(id)) continue;
      const downloaded =
        id !== "alden" && packs[id]
          ? page.waitForResponse(
              (r) =>
                r.url().endsWith("/packs/" + packs[id].hash + ".zip") && r.ok(),
            )
          : null;
      await press(
        (touch ? 74 : 101) + 112 * (i % 3),
        196 + 111 * Math.floor(i / 3),
      );
      await downloaded;
      await page.waitForTimeout(650);
      if (allPaths) {
        const choices = offered[i].classes;
        assert.equal(offered[i].id, id);
        assert.deepEqual(
          choices.map((c) => c.id),
          paths,
        );
        for (const [index, choice] of choices.entries()) {
          assert(
            choice.title &&
              choice.role &&
              choice.starter_armor &&
              choice.playstyle,
          );
          await choosePath(index, choices.length);
          await shot(id + "-" + choice.id, 400);
        }
        await choosePath(0, choices.length);
      }
      if (faces) {
        await press(160, 603);
        if (crests) {
          for (const cut of ["swept", "high", "braids", "natural"]) {
            await press(touch ? 329 : 356, 434);
            await shot(id + "-" + cut);
            await press(touch ? 782 : 831, 408);
            await shot(id + "-" + cut + "-angle");
            await press(touch ? 398 : 443, 408);
          }
        }
        await shot(id + "-front");
        await press(touch ? 782 : 831, 408);
        await shot(id + "-profile");
        await press(160, 110);
      }
    }
    if (crestHero) {
      const i = roster.findIndex(({ id }) => id === crestHero);
      await press(
        (touch ? 74 : 101) + 112 * (i % 3),
        196 + 111 * Math.floor(i / 3),
      );
    } else await press(101, 196);
    await page.waitForTimeout(650);
  }
  if (complexion) {
    const roster = JSON.parse(
      readFileSync(join(root, "shared/field_roster.json"), "utf8"),
    );
    const index = roster.findIndex(({ id }) => id === complexion);
    assert(index >= 0);
    const pack = rigIndex[complexion];
    const ready = page.waitForResponse(
      (r) => r.ok() && r.url().endsWith("/packs/" + pack.hash + ".zip"),
    );
    await press(
      (touch ? 74 : 101) + 112 * (index % 3),
      196 + 111 * Math.floor(index / 3),
    );
    await ready;
    await shot("natural", 800);
  }
  await press(160, 603);
  if (complexion) {
    for (let i = 0; i < 3; i++) await press(touch ? 329 : 356, 353);
    if (fins) {
      for (let i = 0; i < 4; i++) await press(touch ? 329 : 356, 596);
      await shot("fin-blue");
      await press(touch ? 329 : 356, 596);
      await shot("fin-coral");
    }
  }
  if (crestHero) {
    await press(touch ? 329 : 356, 434);
    if (touch) await press(329, 434);
  }
  await shot("close");
  for (const style of styles) {
    await press(touch ? 736 : 782, 656);
    await shot(style.id);
  }
  if (draft) {
    const paths = (await (await first).json()).roster[0].classes;
    chosen = paths.at(-1);
    const plus = touch ? 329 : 356;
    await press(plus, 272);
    await press(plus, 515);
    await press(160, 110);
    await press(touch ? 594 : 640, 598);
    if (practice) {
      await page.keyboard.type("RiverwatcherFox");
      await press(touch ? 620 : 1040, touch ? 903 : 641);
      await shot("name-too-long");
      assert.deepEqual(creations, [], "Truncated a name and created the hero");
    }
    // Click the next class immediately to exercise buffered Web keystrokes.
    await page.keyboard.type("Rowan");
    await page.keyboard.press("Enter");
    // Aim at the middle of each class card, including extra ancestry paths.
    for (const [i, path] of paths.entries()) {
      await choosePath(i, paths.length);
      await shot("class-" + path.id);
      if (practice) {
        await press(touch ? 225 : 1065, touch ? 896 : 465);
        await shot("practice-" + path.id, 330);
        await shot("recovered-" + path.id, 1250);
        if (i === 0) {
          await press(touch ? 225 : 1065, touch ? 896 : 465);
          await page.waitForTimeout(280);
          await press(touch ? 414 : 459, 110);
          await shot("interrupt-armor", 150);
          await shot("interrupt-settled", 1250);
          await press(touch ? 414 : 459, 110);
        }
        assert.deepEqual(creations, [], "Practice submitted a character");
      }
    }
    if (compare) {
      const toggle = () => press(touch ? 755 : 1178, touch ? 722 : 99);
      await toggle();
      await shot("compare-alden");
      await press(touch ? 770 : 815, 102);
      await shot("skills-alden");
      await press(touch ? 565 : 611, 151);
      await shot("upgrade-alden");
      await press(touch ? 720 : 771, 151);
      await shot("party-alden");
      assert.deepEqual(creations, []);
      await press(touch ? 74 : 101, 307);
      await shot("skills-brin");
      await press(touch ? 672 : 715, 102);
      await shot("compare-brin");
      await press(touch ? 74 : 101, 196);
      chosen = paths[1];
      await press(touch ? 595 : 640, 151 + (1.5 * 382) / paths.length);
      await shot("compare-choice");
      if (touch) await toggle();
      else await page.keyboard.press("Escape");
      await shot("compare-model");
      if (outfits) {
        await choosePath(0, paths.length);
        await toggle();
        await press(touch ? 579 : 624, 101);
        const caption = (selected) =>
          page.screenshot({
            clip: {
              x: (touch ? 376 : 421) + (selected ? 0 : 220),
              y: 448,
              width: 218,
              height: 36,
            },
          });
        await shot("outfits");
        const warden = await caption(true);
        const hunter = await caption(false);
        const inspect = () => press(touch ? 543 : 588, 149);
        const flip = () => press(touch ? 647 : 692, 149);
        if (touch) await pinch("pair-");
        else {
          await page.mouse.move(520, 245);
          for (const delta of [120, -120]) {
            for (let i = 0; i < 5; i++) {
              await page.mouse.wheel(0, delta);
              await page.waitForTimeout(90);
            }
            await shot(delta > 0 ? "pair-wheel" : "pair-return");
          }
        }
        await inspect();
        await shot("inspect-alden");
        await flip();
        await shot("back-alden", 950);
        assert(warden.equals(await caption(true)));
        assert(hunter.equals(await caption(false)));
        await flip();
        await shot("front-alden", 950);
        assert(warden.equals(await caption(true)));
        assert(hunter.equals(await caption(false)));
        const previewPair = async (name) => {
          const right = await caption(false);
          await press(touch ? 225 : 1065, touch ? 896 : 465);
          await shot(name, 345);
          assert(warden.equals(await caption(true)), "Lost selected outfit");
          assert(right.equals(await caption(false)), "Lost alternate outfit");
          assert.deepEqual(creations, [], "Preview submitted a character");
        };
        const zoomButton = () =>
          page.screenshot({
            clip: { x: touch ? 505 : 550, y: 138, width: 74, height: 22 },
          });
        const inspecting = await zoomButton();
        await previewPair("duet");
        assert(!inspecting.equals(await zoomButton()), "Skill view too close");
        await shot("duet-return", 2000);
        assert(inspecting.equals(await zoomButton()), "Lost inspection zoom");
        await press(touch ? 482 : 525, 511);
        await shot("robe");
        await previewPair("duet-heal");
        assert(warden.equals(await caption(true)), "Preview changed class");
        assert(!hunter.equals(await caption(false)), "Preview did not advance");
        await press(touch ? 482 : 525, 511);
        await shot("plate");
        assert(
          inspecting.equals(await zoomButton()),
          "Lost zoom on class change",
        );
        await inspect();
        if (!touch) {
          await page.mouse.move(530, 310);
          await page.mouse.down();
          await page.mouse.move(738, 310, { steps: 12 });
          await page.mouse.up();
          await shot("reverse");
        }
        for (const [i, founder] of (
          await (await first).json()
        ).roster.entries()) {
          if (i === 0) continue;
          await press(
            (touch ? 74 : 101) + 112 * (i % 3),
            196 + 111 * Math.floor(i / 3),
          );
          await shot("pair-" + founder.id, 1100);
          await inspect();
          await shot("inspect-" + founder.id);
          await inspect();
          if (!touch) {
            const previews = new Set();
            const current = await caption(true);
            for (let next = 1; next < founder.classes.length; next++) {
              previews.add((await caption(false)).toString("base64"));
              await press(525, 511);
              await page.waitForTimeout(240);
              assert(current.equals(await caption(true)), founder.id);
            }
            assert.equal(previews.size, founder.classes.length - 1, founder.id);
          }
        }
        await press(touch ? 74 : 101, 196);
        await shot("revisit");
        await choosePath(0, paths.length);
        await press(touch ? 482 : 525, 511);
        await shot("choice");
        assert(hunter.equals(await caption(false)), "Wrong outfit on return");
        await press(touch ? 705 : 747, 511);
        await shot("swapped");
      }
    }
    if (finder) {
      const { roster } = await (await first).json();
      const roles = ["Tank", "Healer", "DPS"];
      const choices = [
        ...new Map(
          roster.flatMap((h) => h.classes.map((c) => [c.id, c])),
        ).values(),
      ].sort(
        (a, b) =>
          roles.indexOf(a.role) - roles.indexOf(b.role) ||
          a.title.localeCompare(b.title),
      );
      assert.equal(choices.length, 12);
      const lookup = async (id) => {
        const i = choices.findIndex((c) => c.id === id);
        assert(i >= 0);
        await press(touch ? 270 : 298, 93);
        await shot("finder-" + id);
        await press(
          (touch ? 480 : 525) + 223 * (i % 2),
          186 + 63 * Math.floor(i / 2),
        );
        await shot("matches-" + id);
      };
      await choosePath(1, paths.length);
      const draftPanel = () =>
        page.screenshot({ clip: { x: 895, y: 80, width: 363, height: 345 } });
      await shot("hunter-draft");
      const priorClass = !touch && (await draftPanel());
      if (touch) {
        for (const c of choices) {
          if (["anchor", "oath"].includes(c.id)) continue;
          await lookup(c.id);
          await press(420, 951);
          await page.waitForTimeout(460);
        }
      }
      await lookup("anchor");
      if (!touch) {
        await press(101, 196);
        await shot("ineligible", 1200);
        await page.keyboard.press("Escape");
        await shot("back-to-catalog");
        await page.keyboard.press("Escape");
        await shot("draft-retained");
        assert(
          priorClass.equals(await draftPanel()),
          "Escape must return from the catalog to the original class and Compare button",
        );
        await lookup("anchor");
        await press(213, 307);
      } else await press(590, 258);
      await shot("other-origin", 1450);
      chosen = paths.find((c) => c.id === "oath");
      await lookup(chosen.id);
      if (touch) await press(74, 196);
      else await press(630, 258);
      await shot("matched", 1250);
      assert.deepEqual(creations, []);
    }
    if (homelands) {
      const roster = (await (await first).json()).roster;
      assert.equal(roster.length, 9);
      await press(touch ? 175 : 203, 657);
      for (const [i, founder] of roster.entries()) {
        assert(founder.culture && founder.homeland);
        await press(
          (touch ? 74 : 101) + 112 * (i % 3),
          196 + 111 * Math.floor(i / 3),
        );
        await shot("home-" + founder.id);
      }
      await press(touch ? 74 : 101, 196);
      await shot("home-return");
      for (let tap = 0; tap < 2; tap++)
        await press(touch ? 691 : 1065, touch ? 905 : 633);
      await shot("class-return");
    }
    await press(touch ? 186 : 213, 196);
    await shot("away");
    await press(touch ? 74 : 101, 196);
    await shot("returned");
  }
  await press(touch ? 782 : 831, 408);
  await shot("side");
  if (phoneClasses) {
    const { roster } = await (await first).json();
    assert.equal(roster[3].classes.length, 5);
    await page.setViewportSize({ width: 390, height: 844 });
    await shot("phone-classes");
    const listing = page.waitForResponse(
      (r) => r.ok() && new URL(r.url()).searchParams.get("list") === "1",
      { timeout: 8000 },
    );
    await press(75, 35);
    assert.equal((await (await listing).json()).length, 9);
    await shot("phone-saves");
    await page.keyboard.press("Escape");
    await page.waitForTimeout(400);
    await press(34, 200);
    await shot("phone-brin", 1250);
    await press(196, 96);
    await shot("phone-armor");
    await press(196, 96);
    await press(360, 329);
    await shot("phone-headwear");
    await press(192, 329);
    await press(118, 471);
    await shot("phone-ancestry");
    await press(300, 471);
    await shot("phone-homeland");
    await press(195, 751);
    await shot("phone-back");
    await press(195, 676);
    await shot("phone-fifth");
    await press(110, 747);
    await shot("phone-preview", 340);
    await press(34, 134);
    await page.waitForTimeout(900);
    await press(288, 586);
    chosen = roster[0].classes[1];
    await shot("phone-selected");
    await press(82, 326);
    await shot("phone-customize");
    await press(358, 414);
    await shot("phone-detail");
    await press(320, 471);
    await shot("phone-reset");
    await press(195, 471);
    await shot("phone-undo");
    await press(82, 96);
    await shot("phone-ready");
    assert.deepEqual(creations, []);
  }
  if (retryField)
    assert.equal(fieldRequests, 0, "Field data downloaded during creation");
  const rejected = retryField
    ? page.waitForResponse((r) => r.url().endsWith(fieldPath))
    : null;
  if (finder || practice || compare)
    assert.deepEqual(creations, [], "Created before confirmation");
  const begin = performance.now();
  const enter = () =>
    phoneClasses
      ? press(302, 747)
      : press(touch ? 620 : 1040, touch ? 903 : 641);
  if (process.argv.includes("--slow-create")) {
    assert(compare);
    let release;
    const hold = new Promise((resolve) => {
      release = resolve;
    });
    await page.route("**/step?*", async (route) => {
      if (route.request().postDataJSON()?.action?.startsWith("create:"))
        await hold;
      await route.continue();
    });
    const sent = page.waitForRequest(
      (request) =>
        request.url().includes("/step?") &&
        request.postDataJSON()?.action?.startsWith("create:"),
    );
    await enter();
    await sent;
    await shot("entering", 400);
    const selected = () =>
      page.screenshot({
        clip: touch
          ? { x: 30, y: 752, width: 740, height: 68 }
          : { x: 905, y: 156, width: 300, height: 244 },
      });
    const before = await selected();
    await page.waitForTimeout(1800);
    await press(touch ? 110 : 1040, touch ? 782 : 176);
    await press(touch ? 186 : 213, 196);
    await enter();
    await shot("still-entering");
    const stable = before.equals(await selected());
    release();
    assert(stable, "Changed hero during creation");
    await hero();
  } else await Promise.all([hero(), enter()]);
  if (finder || practice || compare || phoneClasses) {
    assert.equal(creations.length, 1);
    assert(creations[0].startsWith("create:alden:" + chosen.id + ":"));
  }
  if (rejected) {
    await (await rejected).finished();
    await shot("retry-field");
    assert.equal(fieldRequests, 1);
    await press(640, 390);
  }
  // A second field snapshot requires the main thread to finish processing
  // creation and return to the input loop. Include any first-use loading.
  await hero();
  console.log("Arrival field", Math.round(performance.now() - begin), "ms");
  await shot("started");
  if (retryField) assert.equal(fieldRequests, 2);
  // Normal exit waits for the server to save and stop the old document's
  // step requests. Keep abrupt navigation available for transport diagnostics.
  if (!process.argv.includes("--abrupt")) {
    // The origin story consumes the first key. Wait for a game tick
    // so the Adventures shortcut is visible before pressing F8.
    await page.keyboard.press("Enter");
    await hero();
    if (phoneClasses) {
      await shot("phone-field");
      await press(130, 730);
      await shot("phone-orders");
      await press(285, 525);
      await shot("phone-boss-orders");
      await page.keyboard.press("Escape");
      await page.waitForTimeout(320);
      await press(195, 687);
      await hero();
    }
    const saved = page.waitForResponse(
      (r) => r.ok() && new URL(r.url()).searchParams.get("list") === "1",
    );
    if (phoneClasses) await press(45, 730);
    else await page.keyboard.press("F8");
    const cards = await (await saved).json();
    assert.equal(cards.length, 9);
    if (draft) {
      assert.equal(cards[0].name, "Rowan");
      assert.equal(cards[0].career, chosen.title);
      assert.equal(cards[0].appearance, phoneClasses ? "010011" : "010010");
      assert.equal(cards[0].headwear, styles.at(-1).id);
      assert.equal(cards[0].level, 1);
    }
    await shot("saved");
  } else {
    // Start the reload at the next field update instead of hoping the
    // arbitrary screenshot delay lands during a request.
    await page.waitForRequest(
      (r) => r.method() === "POST" && new URL(r.url()).pathname === "/step",
    );
  }
  console.log("Reloading");
  await page.reload();
  await hero();
  await arrival("resume");
  await shot("restored");
  if (retryField)
    assert.equal(fieldRequests, 2, "Field cache missed on reload");
  assert.deepEqual(issues, []);
} finally {
  server.kill();
  await closeProofBrowser(ctx, dir);
}

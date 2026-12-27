// Render an out-and-back step on a private in-memory server. The Godot
// stride test checks the angle. Inspect these images for the actual pose.
import { frameStats, recordDraws } from "./expedition-frames.mjs";
import { chromium } from "@playwright/test";
import { execFileSync, spawn } from "node:child_process";
import { createInterface } from "node:readline";
import {
  copyFileSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  writeFileSync,
} from "node:fs";
import assert from "node:assert/strict";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
const root = fileURLToPath(new URL("../../", import.meta.url));
const build = join(root, "client/tmp", "expedition-" + port);

const inputLag = process.argv.includes("--input-lag");
const liveFrames = inputLag || process.argv.includes("--live-frames");
const steerTarget = process.argv.includes("--steer-target");
const combatClick = steerTarget || process.argv.includes("--combat-click");
const combatFrames = process.argv.includes("--combat-frames");
const wildGuardian = combatFrames || process.argv.includes("--wild-guardian");
const tabletFight =
  (combatClick || wildGuardian) && process.argv.includes("--tablet");
if (steerTarget) assert(!tabletFight, "Steering requires desktop mouse input");
const analog = process.argv.includes("--analog");
const jump = process.argv.includes("--jump");
const walk = process.argv.includes("--walk");
const occupied = process.argv.includes("--occupied");
const casterStudy = process.argv.includes("--caster-study");
const targetTurn = casterStudy || process.argv.includes("--target-turn");
const boat = process.argv.find((arg) => arg.startsWith("--boat="))?.slice(7);
const landing = process.argv
  .find((arg) => arg.startsWith("--landing="))
  ?.slice(10);
const exitSite =
  landing || process.argv.find((arg) => arg.startsWith("--exit="))?.slice(7);
const guardian = !!exitSite || !!boat || wildGuardian;
if (combatFrames) {
  assert(
    !liveFrames &&
      !combatClick &&
      !exitSite &&
      !boat &&
      !process.argv.includes("--orders-heal"),
  );
}
const bellLedger = process.argv.includes("--bell-ledger");
const keepsakeCamp = process.argv.includes("--keepsake-camp");
const directedMend = process.argv.includes("--directed-mend");
const guideSupply = process.argv.includes("--guide-supply");
const watchLead = process.argv.includes("--watch-lead");
const pasture = process.argv
  .find((arg) => arg.startsWith("--pasture="))
  ?.slice(10);
const turnIns = process.argv.includes("--turn-ins");
const firstSteps = process.argv.includes("--first-steps");
const touchRecovery = process.argv.includes("--touch-recovery");
const belfryRecap = process.argv.includes("--belfry-recap");
const recoverySave =
  belfryRecap || touchRecovery || process.argv.includes("--recovery-save");
const fromCamp =
  combatClick ||
  pasture ||
  recoverySave ||
  watchLead ||
  turnIns ||
  guideSupply ||
  directedMend ||
  guardian ||
  targetTurn ||
  bellLedger ||
  keepsakeCamp ||
  process.argv.includes("--from-camp");
const veteranGuide = process.argv.includes("--veteran-guide");
const visitParty =
  veteranGuide || fromCamp || process.argv.includes("--visit-party");
const keepsake = process.argv.includes("--keepsake");
const phoneMend = directedMend && process.argv.includes("--phone");
const phoneOffer =
  process.argv.includes("--opening") && process.argv.includes("--phone");
const phone = phoneMend || phoneOffer;
const upright =
  phone ||
  ((process.argv.includes("--gestures") ||
    belfryRecap ||
    targetTurn ||
    keepsake ||
    directedMend ||
    process.argv.includes("--patrol-tracker") ||
    process.argv.includes("--resident-reminder")) &&
    process.argv.includes("--portrait"));
const returning =
  keepsake || occupied || process.argv.includes("--return-guide");
const ankleFit = process.argv.includes("--ankle-fit");
const jumpStudy = process.argv.includes("--jump-study");
const gestures = process.argv.includes("--gestures");
const roster =
  gestures || jumpStudy || ankleFit || process.argv.includes("--roster");
const crossStrike = process.argv.includes("--cross-strike");
const founder =
  process.argv.find((arg) => arg.startsWith("--hero="))?.slice(7) ??
  (crossStrike ? "alden" : undefined);
if (crossStrike) assert(!process.argv.includes("--retarget"));
const frostStrike = process.argv.includes("--frost-strike");
if (frostStrike) {
  assert(crossStrike || process.argv.includes("--strike-turn"));
  assert(["fenn", "vara", "kest"].includes(founder));
}
const strikeHeight = process.argv
  .find((arg) => arg.startsWith("--strike-height="))
  ?.slice("--strike-height=".length);
if (strikeHeight) assert(frostStrike && ["low", "high"].includes(strikeHeight));
const gripStudy = process.argv.includes("--grip-study");
if (gripStudy) assert(process.argv.includes("--strike-turn"));
const cuff = process.argv.find((arg) => arg.startsWith("--cuff="))?.slice(7);
if (cuff) assert(["rigid", "flex"].includes(cuff));
const wristStudy = Boolean(cuff) || process.argv.includes("--draw-wrist");
if (wristStudy) {
  assert(process.argv.includes("--strike-turn"));
  assert.equal(founder, "alden");
}
const subjects = liveFrames
  ? [
      ["fenn", "barrier"],
      ["rook", "flame"],
    ]
  : combatClick ||
      pasture ||
      recoverySave ||
      directedMend ||
      guardian ||
      targetTurn ||
      bellLedger ||
      keepsake ||
      keepsakeCamp
    ? [
        [
          recoverySave || directedMend || guardian || keepsake || keepsakeCamp
            ? "alden"
            : "rook",
        ],
      ]
    : roster || founder
      ? JSON.parse(readFileSync(join(root, "shared/field_roster.json"), "utf8"))
          .filter(({ id }) =>
            founder
              ? id === founder
              : !ankleFit || ["sol", "vara", "rook", "mira"].includes(id),
          )
          .map(({ id, trait }) => [id, trait])
      : returning
        ? [["brin"]]
        : analog
          ? [
              ["alden", "cleave"],
              ["rook", "flame"],
            ]
          : [
              ["alden", "cleave"],
              ["fenn", "barrier"],
            ];
assert(subjects.length);
if (ankleFit) assert(founder !== "fenn", "Fenn wears a fluke");
for (const [hero, skill] of subjects) {
  const dir = mkdtempSync(join(root, "client/tmp", hero + "-turn-"));
  console.log(dir);
  const save = join(dir, "company.json");
  if (combatClick) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestCombatClickFixture$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: { ...process.env, KITHLANDS_COMBAT_CLICK_FIXTURE: save },
        stdio: "inherit",
      },
    );
    if (steerTarget) {
      const fixture = JSON.parse(readFileSync(save, "utf8"));
      const enemy = fixture.Foes.find((e) => e.id === fixture.Target);
      enemy.duration = enemy.remaining = 30;
      fixture.Attack[fixture.Leader] = 30;
      writeFileSync(save, JSON.stringify(fixture));
    }
  } else if (pasture) {
    assert(["dry", "waterline", "drovers", "levy"].includes(pasture));
    copyFileSync(
      join(process.env.KITHLANDS_PASTURE_DIR, pasture + ".json"),
      save,
    );
  } else if (belfryRecap) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestGraveyardBelfryRecap$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: { ...process.env, KITHLANDS_BELFRY_RECAP: save },
        stdio: "inherit",
      },
    );
  } else if (recoverySave) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestGraveyardWalk$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: { ...process.env, KITHLANDS_FALLEN_DIR: dir },
        stdio: "inherit",
      },
    );
    const fixture = readdirSync(dir).find((file) => file.startsWith("fallen-"));
    copyFileSync(join(dir, fixture, "fallen.json"), save);
  } else if (directedMend) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestDirectedMendFixture$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: { ...process.env, KITHLANDS_MEND_FIXTURE: save },
        stdio: "inherit",
      },
    );
  } else if (keepsake) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestKeepsakeReturn$/^alden$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: { ...process.env, KITHLANDS_RETURN_KEEPSAKE: save },
        stdio: "inherit",
      },
    );
    if (process.argv.includes("--camp-map")) {
      const company = JSON.parse(readFileSync(save, "utf8"));
      for (const member of company.Members) {
        member.x = -272;
        member.z = -2;
      }
      company.surveyed.push([-83, 0], [-81, -3]);
      writeFileSync(save, JSON.stringify(company));
    }
  } else if (guardian) {
    execFileSync(
      "go",
      [
        "test",
        ".",
        "-run",
        exitSite
          ? "^TestFarRoadsExitFixture$"
          : boat
            ? "^TestPacketBoatFixture$"
            : "^TestWildGuardianFixture$",
        "-count=1",
      ],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: exitSite
          ? {
              ...process.env,
              KITHLANDS_EXIT_FIXTURE: save,
              KITHLANDS_EXIT_SITE: exitSite,
            }
          : boat
            ? {
                ...process.env,
                KITHLANDS_PACKET_FIXTURE: save,
                KITHLANDS_PACKET_DOCK: boat,
              }
            : { ...process.env, KITHLANDS_GUARDIAN_FIXTURE: save },
        stdio: "inherit",
      },
    );
    if (process.argv.includes("--orders-heal")) {
      const fixture = JSON.parse(readFileSync(save, "utf8"));
      fixture.Progress.HP[0] -= 16;
      fixture.Leader = 2;
      writeFileSync(save, JSON.stringify(fixture));
    }
  } else if (targetTurn) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestScoutTurnFixture$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: { ...process.env, KITHLANDS_SCOUT_FIXTURE: save },
        stdio: "inherit",
      },
    );
  } else if (
    bellLedger ||
    keepsakeCamp ||
    veteranGuide ||
    watchLead ||
    turnIns ||
    guideSupply ||
    (fromCamp && process.argv.includes("--pause-guide"))
  ) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestPartyFixture$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: {
          ...process.env,
          KITHLANDS_PARTY_FIXTURE: save,
          KITHLANDS_VISIT_FIXTURE: watchLead || turnIns ? "" : hero,
          KITHLANDS_PACK_FIXTURE: bellLedger
            ? "ledger"
            : keepsakeCamp
              ? "keepsake"
              : guideSupply
                ? "guide-supply"
                : watchLead
                  ? "watch-lead"
                  : turnIns
                    ? "turn-ins"
                    : "",
        },
        stdio: "inherit",
      },
    );
    if (veteranGuide) {
      const company = JSON.parse(readFileSync(save, "utf8"));
      const { levels } = JSON.parse(
        readFileSync(join(root, "shared/field_combat.json"), "utf8"),
      );
      company.Progress.XP = levels[14];
      for (const [id, track] of Object.entries(company.Masteries))
        track.Training = levels[id === hero ? 9 : 14];
      writeFileSync(save, JSON.stringify(company));
    }
  } else if (gestures && fromCamp) {
    execFileSync(
      "go",
      ["test", ".", "-run", "^TestPartyFixture$", "-count=1"],
      {
        cwd: join(root, "server/cmd/mill_preview"),
        env: { ...process.env, KITHLANDS_PARTY_FIXTURE: save },
      },
    );
  } else if (visitParty) copyFileSync(join(build, "visit.json"), save);
  else if (returning)
    copyFileSync(
      join(build, "arrival", occupied ? "occupied.json" : "return.json"),
      save,
    );
  const server = spawn(
    join(build, "field"),
    [
      "-port",
      "0",
      "-report-port",
      "-field",
      ...(returning || visitParty ? ["-save", save] : ["-create"]),
      "-shared",
      join(root, "shared"),
      "-web",
      join(build, "web"),
    ],
    { stdio: ["ignore", "pipe", "inherit"] },
  );
  let context;
  try {
    const lines = createInterface({ input: server.stdout });
    const bound = Number((await lines[Symbol.asyncIterator]().next()).value);
    assert(bound > 0);
    const base = "http://127.0.0.1:" + bound;
    const command = async (action) =>
      (
        await fetch(base + "/step?slot=1", {
          method: "POST",
          body: JSON.stringify({ action }),
        })
      ).json();
    let first = await command(
      fromCamp
        ? ""
        : visitParty
          ? "story:visit:" + hero + ":aid_" + hero + "_0"
          : returning
            ? ""
            : "create:" +
              hero +
              ":" +
              (wristStudy ? "chain" : frostStrike ? "frost" : skill),
    );
    if (!fromCamp) assert.equal(first.story.id, hero);
    if (visitParty && !fromCamp) {
      assert.equal(first.visiting, hero);
      assert.equal(first.party.length, 3);
    }
    if (gestures || targetTurn || keepsake || phoneOffer) {
      const motion = Number(process.argv.includes("--reduced"));
      const prefs = await fetch(base + "/preferences", {
        method: "POST",
        body: JSON.stringify({ motion }),
      });
      assert.equal((await prefs.json()).motion, motion);
    }
    if (!firstSteps) await command("guide:seen");
    context = await chromium.launchPersistentContext(join(dir, "profile"), {
      headless: true,
      hasTouch:
        analog ||
        upright ||
        touchRecovery ||
        tabletFight ||
        ((gestures || firstSteps) && process.argv.includes("--touch")),
      ...(phone ? { deviceScaleFactor: 2 } : {}),
      viewport: phone
        ? { width: 390, height: 844 }
        : tabletFight
          ? { width: 1024, height: 640 }
          : upright || firstSteps
            ? { width: 720, height: 1152 }
            : process.argv.includes("--narrow-trial")
              ? { width: 940, height: 540 }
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
    const position = async () => {
      const r = await page.waitForResponse(
        (r) => r.url().includes("/step?") && r.ok(),
        { timeout: 30000 },
      );
      const player = (await r.json()).party[0];
      return [player.x, player.z];
    };
    if (casterStudy) {
      assert(first.scout_id && first.party.length === 3);
      await page.addInitScript(() => {
        window.benchmarkCaptured = "";
      });
      await page.goto(base + "/?caster_study=1");
      await page
        .locator("#arrival")
        .waitFor({ state: "detached", timeout: 120000 });
      const samples = [];
      for (const school of [
        "mend",
        "springkeeper",
        "field_alchemist",
        "fen_druid",
        "oathkeeper",
      ]) {
        for (let i = 0; i < 3; i++) {
          const label = school + "-" + i;
          await page.waitForFunction(
            (id) => JSON.parse(window.casterSample || "{}").label === id,
            label,
          );
          const shot = await page.evaluate(() =>
            JSON.parse(window.casterSample),
          );
          assert(Math.abs(shot.age - (0.24 + i * 0.18)) < 0.001);
          assert.equal(shot.quiet, process.argv.includes("--reduced"));
          if (samples.length) assert.deepEqual(shot.camera, samples[0].camera);
          await page.screenshot({ path: join(dir, label + ".png") });
          samples.push(shot);
          await page.evaluate((id) => (window.benchmarkCaptured = id), label);
        }
      }
      await page.waitForFunction(() => window.casterSample === "done");
      writeFileSync(join(dir, "casts.json"), JSON.stringify(samples));
      assert.deepEqual(errors, []);
      console.log("PASS caster flights", samples.length);
      continue;
    }
    if (gestures) {
      const wait = async (expected, time = 0) => {
        await page.waitForFunction(
          ({ expected, time }) => {
            const state = JSON.parse(window.gestureSample || "{}");
            return (
              Object.keys(expected).every((k) => state[k] === expected[k]) &&
              state.time >= time
            );
          },
          { expected, time },
          { timeout: 15000 },
        );
        return page.evaluate(() => JSON.parse(window.gestureSample));
      };
      const shot = (name) =>
        page.screenshot({ path: join(dir, name + ".png") });
      const type = async (command) => {
        await page.keyboard.press("Slash");
        await wait({ entry: true });
        await page.keyboard.type(command, { delay: 35 });
        await page.keyboard.press("Enter");
      };
      try {
        await page.goto(base + "/?gesture_study=1");
        await page
          .locator("#arrival")
          .waitFor({ state: "detached", timeout: 120000 });
        await wait({ action: "", reduced: process.argv.includes("--reduced") });
        if (targetTurn) {
          assert(first.scout_id && !first.combat);
          assert.equal(first.leader, 1);
          const touch = process.argv.includes("--touch");
          if (touch) {
            await type("emotes");
            const picker = await wait({ picker: true });
            const { width, height } = page.viewportSize();
            const scale = Math.min(width / 1280, height / 720);
            const [x, y] = picker.sit;
            await page.touchscreen.tap(x * scale, y * scale);
          } else await type("sit");
          await wait({ action: "sit", seat: 1 });
          await shot("at-rest");
          if (touch) {
            await type("emotes");
            await wait({ picker: true });
          } else {
            await page.keyboard.press("Slash");
            await wait({ entry: true });
            await page.keyboard.type("wa");
          }
          await shot("before-aggro");
          await command("engage:" + first.scout_id);
          await wait({
            action: "",
            busy: 0,
            combat: true,
            entry: false,
            picker: false,
            seat: 0,
            recovering: false,
          });
          await shot("combat");
          if (touch) await page.touchscreen.tap(45, 45);
          else await page.keyboard.press("F1");
          await wait({ leader: 0, action: "", busy: 0, recovering: false });
          await shot("combat-switch");
          assert.deepEqual(errors, []);
          console.log("PASS", hero, "combat interrupted gesture and input");
          continue;
        }
        if (fromCamp) {
          assert.equal(first.party.length, 3);
          for (const leader of [1, 2, 0]) {
            await type("sit");
            await wait({ action: "sit", seat: 1 });
            const changed = page.waitForResponse(
              async (response) =>
                response.url().includes("/step?") &&
                response.ok() &&
                (await response.json()).leader === leader,
            );
            await page.keyboard.press("F" + (leader + 1));
            await changed;
            await wait({
              action: "",
              seat: 0,
              leader,
              busy: 0,
              recovering: false,
            });
            await page.waitForTimeout(600);
            await shot("switch-" + leader);
          }
          await type("sit");
          await wait({ action: "sit", seat: 1 });
          await type("emotes");
          await wait({ picker: true });
          const handoff = await fetch(base + "/step?slot=1", {
            method: "POST",
            body: JSON.stringify({ leader: 1 }),
          });
          assert.equal((await handoff.json()).leader, 1);
          await wait({
            leader: 1,
            action: "",
            busy: 0,
            recovering: false,
            picker: false,
            entry: false,
          });
          await shot("handoff-picker");
          assert.deepEqual(errors, []);
          console.log("PASS", hero, "gesture handoffs");
          continue;
        }
        const before = await position();
        await page.keyboard.press("z");
        const { width, height } = page.viewportSize();
        await page.mouse.move(width / 2 + 230, height / 2 + 5);
        await page.mouse.down();
        await page.mouse.move(width / 2 - 290, height / 2 - 90, { steps: 14 });
        await page.mouse.up();
        await page.keyboard.press("Slash");
        await wait({ entry: true });
        await page.keyboard.type("wasd1bmj", { delay: 55 });
        await page.keyboard.press("F8");
        await shot("entry");
        await page.keyboard.press("Escape");
        await wait({ entry: false, action: "" });
        assert.deepEqual(await position(), before);
        await page.keyboard.press("Shift+Slash");
        const guide = await wait({ guide: true });
        await shot("guide");
        const scale = Math.min(width / 1280, height / 720);
        const click = async ([x, y]) =>
          process.argv.includes("--touch")
            ? page.touchscreen.tap(x * scale, y * scale)
            : page.mouse.click(x * scale, y * scale);
        await click(guide.trigger);
        const picker = await wait({ picker: true, guide: false });
        await shot("picker");
        await click(picker.sit);
        await wait({ action: "sit", seat: 1 });
        await shot("sit");
        await type("stand");
        await wait({ action: "", seat: 0 });
        await type("emotes");
        await wait({ picker: true });
        await page.keyboard.press("Escape");
        await wait({ picker: false });
        for (const action of ["laugh", "wave", "bow", "cheer", "dance"]) {
          await type(action);
          await wait({ action }, 0.67);
          await shot(action);
        }
        await page.keyboard.press("Space");
        await wait({ action: "", jump: true });
        await wait({ jump: false });
        await type("sit");
        await wait({ action: "sit", seat: 1 });
        await page.keyboard.press("Space");
        await wait({ action: "", seat: 0, jump: true });
        await shot("seat-jump");
        await wait({ jump: false });
        await type("sit");
        await wait({ action: "sit", seat: 1 });
        await page.keyboard.down("w");
        await page.waitForFunction(() => {
          const pose = JSON.parse(window.gestureSample);
          return pose.action === "" && pose.seat > 0 && pose.seat < 1;
        });
        await shot("rising");
        await wait({ action: "", seat: 0 });
        await page.keyboard.up("w");
        assert.notDeepEqual(await position(), before);
        assert.deepEqual(errors, []);
        console.log("PASS", hero, "gestures and input");
      } catch (error) {
        await shot("failure");
        console.log(
          errors.slice(0, 3),
          await page.evaluate(() => window.gestureSample),
        );
        throw error;
      }
      continue;
    }
    if (jumpStudy) {
      const selection = (key, values) => {
        const flag = process.argv.find((arg) =>
          arg.startsWith("--" + key + "="),
        );
        if (!flag) return values;
        const value = flag.slice(key.length + 3);
        assert(values.includes(value), "Unknown " + flag);
        return [value];
      };
      const aspects = selection("aspect", ["side", "rear", "play"]);
      const modes = selection("motion", ["standing", "moving"]);
      const params = new URLSearchParams({ jump_study: "1" });
      if (aspects.length === 1) params.set("aspect", aspects[0]);
      if (modes.length === 1) params.set("motion", modes[0]);
      const origins = JSON.parse(
        readFileSync(join(root, "shared/field_origins.json"), "utf8"),
      );
      const profile = origins.stories.find(({ id }) => id === hero).jump;
      const phases = {
        prep: 0,
        load: 0.08,
        takeoff: 0.145,
        apex: 0.485,
        reach: 0.74,
        touchdown: 0.825,
        compress: 0.89,
        planted: 1.16,
      };
      await page.addInitScript(() => {
        window.benchmarkCaptured = "";
      });
      const frames = [];
      const samples = [];
      page.on("console", (message) => {
        if (message.text().includes("PROFILE jump-"))
          frames.push(message.text());
      });
      await page.goto(base + "/?" + params);
      for (const mode of modes) {
        let previous = -1;
        for (const [phase, fraction] of Object.entries(phases)) {
          let pose;
          for (const aspect of aspects) {
            const label = ["jump", hero, mode, aspect, phase].join("-");
            const deadline = Date.now() + (samples.length ? 15000 : 120000);
            while (!frames.length && !errors.length && Date.now() < deadline)
              await page.waitForTimeout(50);
            assert.deepEqual(errors, []);
            const line = frames.shift();
            assert(line?.includes("PROFILE " + label + " "), label);
            const { camera, ...sample } = JSON.parse(
              line.slice(line.indexOf("{")),
            );
            assert(camera.length >= 15 && camera.every(Number.isFinite), label);
            assert.equal(sample.hero, hero);
            assert.equal(sample.home, hero);
            assert.equal(sample.mode, mode);
            assert.equal(sample.phase, phase);
            assert(
              Math.abs(sample.seconds - profile.duration * fraction) < 1e-6,
              label,
            );
            assert.deepEqual(
              sample.events,
              phase === "takeoff" || phase === "touchdown" ? [phase] : [],
              label,
            );
            assert.equal(sample.jumping, phase !== "planted", label);
            if (phase === "apex")
              assert(Math.abs(sample.lift - profile.height) < 0.001, label);
            if (["takeoff", "touchdown", "planted"].includes(phase))
              assert(Math.abs(sample.lift) < 0.001, label);
            if (mode === "standing") assert(sample.distance < 0.001, label);
            if (pose) assert.deepEqual(sample, pose, label);
            else {
              if (mode === "moving") assert(sample.distance > previous, label);
              previous = sample.distance;
              pose = sample;
            }
            await page.screenshot({ path: join(dir, label + ".png") });
            samples.push({ label, aspect, camera, ...sample });
            await page.evaluate((name) => {
              window.benchmarkCaptured = name;
            }, label);
          }
        }
      }
      assert.deepEqual(errors, []);
      writeFileSync(join(dir, "jumps.json"), JSON.stringify(samples, null, 2));
      console.log("PASS", hero, "jump study", samples.length, "frames");
      continue;
    }
    const brake = ankleFit || process.argv.includes("--brake-turn");
    const gather = process.argv.includes("--gather-turn");
    if (
      brake ||
      gather ||
      crossStrike ||
      process.argv.includes("--strike-turn")
    ) {
      const prefix = ankleFit
        ? "ankle"
        : brake
          ? "brake"
          : gather
            ? "gather"
            : "strike";
      await page.addInitScript(() => {
        window.benchmarkCaptured = "";
      });
      const frames = [];
      page.on("console", (message) => {
        if (message.text().includes("PROFILE " + prefix))
          frames.push(message.text());
      });
      const retarget = process.argv.includes("--retarget");
      const rearDraw = process.argv.includes("--rear-draw");
      const closeDraw = process.argv.includes("--close-draw");
      await page.goto(
        base +
          "/?" +
          prefix +
          "_turn=1" +
          (retarget ? "&retarget=1" : "") +
          (crossStrike ? "&cross_strike=1" : "") +
          (closeDraw ? "&close_draw=1" : "") +
          (rearDraw ? "&rear_draw=1" : wristStudy ? "&wrist_study=1" : "") +
          (gripStudy ? "&grip_study=1" : "") +
          (cuff ? "&cuff=" + cuff : "") +
          (strikeHeight ? "&strike_" + strikeHeight + "=1" : ""),
      );
      for (let i = 0; i < (ankleFit ? 4 : brake ? 21 : 13); i++) {
        const label = prefix + i;
        for (let j = 0; j < 650 && !frames[i] && !errors.length; j++)
          await page.waitForTimeout(150);
        assert.deepEqual(errors, []);
        assert(frames[i]?.includes("PROFILE " + label + " "), label);
        console.log(frames[i]);
        await page.screenshot({ path: join(dir, label + ".png") });
        await page.evaluate((name) => {
          window.benchmarkCaptured = name;
        }, label);
      }
      assert.deepEqual(errors, []);
      if (ankleFit) {
        const poses = frames.map((line) =>
          JSON.parse(line.slice(line.indexOf("{"))),
        );
        assert.equal(poses.length, 4);
        for (const i of [0, 2]) {
          const { live, ...held } = poses[i];
          assert.equal(live, false);
          assert.equal(held.armor, first.party[0].starter_armor);
          assert(held.width > 0 && held.camera.every(Number.isFinite));
          assert.deepEqual(poses[i + 1], { ...held, live: true });
        }
        assert.equal(poses[0].tick, 29);
        assert(poses[2].angle > poses[0].angle + 0.1, "Missing flexed ankle");
        writeFileSync(join(dir, "ankles.json"), JSON.stringify(poses, null, 2));
      } else if (brake) {
        const poses = frames.map((line) =>
          JSON.parse(line.slice(line.indexOf("{"))),
        );
        const planted = Math.min(...poses[0].ankles);
        for (const { ankles, tick } of poses)
          assert(
            Math.min(...ankles) <= planted + 0.008,
            "Lost footing at " + tick,
          );
        assert(Math.abs(poses.at(-1).yaw - Math.PI / 2) < 0.002);
      } else if (gather) {
        const end = JSON.parse(frames.at(-1).slice(frames.at(-1).indexOf("{")));
        assert.equal(end.tick, 120);
        assert(end.peak <= 10.01, "Excessive rotation before gathering");
        assert(end.aligned, "Reached before facing the gather spot");
        assert(
          end.max_weight >= 0.99 && end.reach >= 0.96,
          "Missed the gather",
        );
        assert.equal(end.weight, 0, "Gather did not return to rest");
        assert(Math.cos(end.yaw - (170 * Math.PI) / 180) >= Math.cos(0.1));
      } else if (retarget) {
        const end = JSON.parse(frames.at(-1).slice(frames.at(-1).indexOf("{")));
        assert.equal(end.contacts, 1);
        assert(end.aligned, "Strike missed its original target");
        assert(end.peak <= 12.01, "Excessive rotation during recovery");
        assert(Math.cos(end.yaw + 0.08) < -0.995, "Did not face new target");
      } else if (frostStrike || crossStrike) {
        const poses = frames.map((line) =>
          JSON.parse(line.slice(line.indexOf("{"))),
        );
        const contact = poses.find(({ fired }) => fired);
        assert(contact?.gap < 0.001, "Flash detached from blade");
        if (crossStrike) {
          assert(Number.isFinite(contact.target_gap));
          assert(contact.flash_gap <= 0.2);
          assert(contact.flash_gap <= contact.tip_gap + 0.0001);
          assert(Number.isFinite(contact.vertex_gap));
          assert(contact.target_gap <= contact.vertex_gap + 0.0001);
          assert(contact.cross_x > 0);
          assert(Math.abs(poses.at(-1).cross_x - 1.5) < 0.001);
          writeFileSync(
            join(dir, "cross.json"),
            JSON.stringify(poses, null, 2),
          );
        }
        if (strikeHeight) {
          const expected = (strikeHeight === "low" ? 1.12 : 3.36) * 0.57;
          assert(Math.abs(contact.target_height - expected) < 0.001);
          assert(Math.abs(contact.hit_height - expected) < 0.2);
        }
        if (hero === "kest" && frostStrike) assert(contact.offset > 0.18);
      } else if (closeDraw) {
        const poses = frames.map((line) =>
          JSON.parse(line.slice(line.indexOf("{"))),
        );
        const release = poses.findIndex((pose) => pose.released);
        assert(release > 0);
        assert(poses.every((pose) => !pose.fired));
        assert(poses.slice(release).every((pose) => pose.contacts === 1));
      } else if (rearDraw) {
        const poses = frames.map((line) =>
          JSON.parse(line.slice(line.indexOf("{"))),
        );
        const angles = poses.map(({ yaw }) => Math.abs(yaw));
        assert(angles[0] > 3, "Expected a shot behind the archer");
        assert(angles[0] - angles[1] < 0.33, "Abrupt first step");
        assert.equal(
          poses.findIndex(({ fired }) => fired),
          8,
        );
        assert(angles[8] < 0.002, "Archer fired before completing the turn");
      } else if (wristStudy) {
        if (cuff) {
          const poses = frames.map((line) =>
            JSON.parse(line.slice(line.indexOf("{"))),
          );
          assert(poses.every((pose) => pose.cuff === cuff));
          const bends = poses.map((pose) => pose.rotation[3]);
          assert(
            Math.max(...bends) - Math.min(...bends) > 0.05,
            "Static sleeve during draw",
          );
        }
        assert(frames.at(-1).includes('"fired":true'), "Missing release");
      }
      continue;
    }
    if (liveFrames || combatFrames) {
      await recordDraws(page, combatFrames);
    }
    await page.goto(base + "/");
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 90000 });
    const arrivalMs = combatFrames
      ? await page.evaluate(() => performance.now())
      : 0;
    const arrival = await position().catch(async (error) => {
      await page.screenshot({ path: join(dir, "arrival-error.png") });
      console.error(errors.slice(0, 5));
      throw error;
    });
    if (process.argv.includes("--winter-grove")) {
      assert.equal(hero, "vara");
      await page.keyboard.press("h");
      for (const [label, x, z] of [
        ["road", -927, -20],
        ["branches", -928.35, -17.02],
        ["stone", -929.4, -17.02],
      ]) {
        const move = await fetch(base + "/step?slot=1", {
          method: "POST",
          body: JSON.stringify({ go: true, x, z }),
        });
        assert(move.ok);
        await page.waitForResponse(
          async (r) => {
            if (!r.url().includes("/step?") || !r.ok()) return false;
            const { party } = await r.json();
            return Math.hypot(party[0].x - x, party[0].z - z) < 0.18;
          },
          { timeout: 12000 },
        );
        await page.waitForTimeout(900);
        const at = await position();
        assert(Math.hypot(at[0] - x, at[1] - z) < 0.03);
        const shot = await page.screenshot({ path: join(dir, label + ".png") });
        const flecks = await page.evaluate(async (data) => {
          const bytes = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
          const bitmap = await createImageBitmap(new Blob([bytes]));
          const ctx = new OffscreenCanvas(1000, 565).getContext("2d");
          ctx.drawImage(bitmap, -136, -124);
          bitmap.close();
          const pixels = ctx.getImageData(0, 0, 1000, 565).data;
          const values = new Uint8Array(565000);
          for (let i = 0; i < values.length; i++) {
            const j = i * 4;
            values[i] =
              pixels[j] * 0.2126 +
              pixels[j + 1] * 0.7152 +
              pixels[j + 2] * 0.0722;
          }
          let count = 0;
          for (let i = 1000; i < values.length - 1000; i++) {
            if (i % 1000 === 0 || i % 1000 === 999) continue;
            const v = values[i];
            if (
              Math.abs(v - values[i - 1]) > 36 &&
              Math.abs(v - values[i + 1]) > 36 &&
              Math.abs(v - values[i - 1000]) > 36 &&
              Math.abs(v - values[i + 1000]) > 36
            )
              count++;
          }
          return count;
        }, shot.toString("base64"));
        console.log(label, at, flecks);
        assert(flecks < 10000, "Stippled foreground at " + label);
      }
      await page.keyboard.press("z");
      await page.waitForTimeout(950);
      await page.screenshot({ path: join(dir, "close.png") });
      assert.deepEqual(errors, []);
      console.log("PASS winter grove");
      continue;
    }
    if (process.argv.includes("--snow-tracks")) {
      assert.equal(hero, "vara");
      const shot = (name) =>
        page.screenshot({ path: join(dir, name + ".png") });
      await page.keyboard.press("h");
      await page.waitForTimeout(850);
      await shot("start");
      await page.keyboard.down("s");
      try {
        await page.waitForTimeout(2600);
      } finally {
        await page.keyboard.up("s");
      }
      await page.waitForTimeout(520);
      const stop = await position();
      assert(Math.hypot(stop[0] - arrival[0], stop[1] - arrival[1]) > 2);
      await shot("track");
      await page.keyboard.press("z");
      await page.waitForTimeout(850);
      await shot("close");
      await page.waitForTimeout(6400);
      await shot("melt");
      assert.deepEqual(await position(), stop);
      assert.deepEqual(errors, []);
      console.log("PASS snow crossing and stop", arrival, stop);
      continue;
    }
    if (process.argv.includes("--pitch-reversal")) {
      const sample = async (label, delay = 300) => {
        await page.waitForTimeout(delay);
        const image = await page.screenshot({
          path: join(dir, label + ".png"),
        });
        return page.evaluate(async (data) => {
          const bytes = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
          const bitmap = await createImageBitmap(
            new Blob([bytes], { type: "image/png" }),
          );
          const ctx = new OffscreenCanvas(96, 54).getContext("2d");
          ctx.imageSmoothingQuality = "high";
          ctx.drawImage(bitmap, 0, 0, 96, 54);
          bitmap.close();
          return Array.from(ctx.getImageData(0, 0, 96, 54).data);
        }, image.toString("base64"));
      };
      const difference = (a, b) =>
        a.reduce((sum, value, i) => sum + Math.abs(value - b[i]), 0) / a.length;
      await page.keyboard.press("h");
      await page.mouse.move(640, 420);
      const baseline = await sample("pitch-start", 850);
      await page.keyboard.press("z");
      const close = await sample("pitch-close", 850);
      await page.mouse.down({ button: "right" });
      let low, held, reversed;
      try {
        await page.mouse.move(640, 400, { steps: 2 });
        await page.waitForTimeout(180);
        await page.mouse.move(640, 240, { steps: 10 });
        low = await sample("pitch-limit");
        held = await sample("pitch-held");
        await page.mouse.move(640, 260, { steps: 4 });
        reversed = await sample("pitch-reverse");
      } finally {
        await page.mouse.up({ button: "right" });
      }
      await page.keyboard.press("Home");
      const home = await sample("pitch-home", 1000);
      const idle = difference(low, held);
      const response = difference(held, reversed);
      const zoom = difference(baseline, close);
      const reset = difference(baseline, home);
      console.log("Pitch reversal", { idle, response, zoom, reset });
      assert(response > idle * 1.5 + 1, "Reverse drag stalled at lower limit");
      assert(reset < zoom * 0.5, "Home did not restore the original view");
      assert.deepEqual(await position(), arrival);
      assert.deepEqual(errors, []);
      continue;
    }
    if (firstSteps) {
      assert(first.first_steps && first.story.offer);
      await page.screenshot({ path: join(dir, "arrival.png") });
      for (const [width, height] of [
        [1087, 843],
        [940, 540],
        [720, 1152],
      ]) {
        await page.setViewportSize({ width, height });
        await page.waitForTimeout(900);
        await page.screenshot({ path: join(dir, "start-" + width + ".png") });
      }
      if (process.argv.includes("--opening-orbit")) {
        await page.keyboard.down("a");
        await page.waitForTimeout(320);
        await page.keyboard.up("a");
        await page.waitForTimeout(1000);
        await page.screenshot({ path: join(dir, "turned.png") });
        await page.keyboard.press("Home");
        await page.waitForTimeout(1000);
        await page.screenshot({ path: join(dir, "reset.png") });
      }
      if (process.argv.includes("--view-offer")) {
        await page.touchscreen.tap(150, 252);
        await page.waitForTimeout(1000);
        await page.screenshot({ path: join(dir, "face-opening.png") });
        if (process.argv.includes("--trainer-overlap")) {
          assert.equal(hero, "alden");
          const visits = [];
          page.on("request", (request) => {
            if (
              request.url().includes("/step?") &&
              request.postDataJSON()?.talk_place
            )
              visits.push(request.postDataJSON().talk_place);
          });
          await page.touchscreen.tap(426, 505);
          await page.waitForTimeout(800);
          await page.screenshot({ path: join(dir, "warden.png") });
          assert.equal(visits.length, 0);
          await page.touchscreen.tap(500, 505);
          await page.waitForTimeout(900);
          await page.screenshot({ path: join(dir, "trainer.png") });
          assert.equal(visits.length, 1);
          await page.keyboard.press("Escape");
        }
      }
      assert.deepEqual(await position(), arrival);
      const still = await command("");
      assert(still.story.offer && !still.path?.length && !still.council);
      assert.equal(still.story.action, first.story.action);
      assert.deepEqual(errors, []);
      continue;
    }
    if (liveFrames) {
      await page.waitForTimeout(1600);
      await page.screenshot({ path: join(dir, "start.png") });
      const path = [];
      const track = async (response) => {
        if (response.ok() && response.url().includes("/step?")) {
          const { party } = await response.json();
          const { x, z } = party[0];
          path.push([x, z]);
        }
      };
      page.on("response", track);
      await page.evaluate(() => {
        window.sceneFrames.length = 0;
      });
      const latencies = [];
      const change = async (key, down) => {
        const sent = page.waitForRequest(
          (request) => {
            if (!request.url().includes("/step?") || !request.postData())
              return false;
            const { dz } = request.postDataJSON();
            return down ? (key === "s" ? dz > 0 : dz < 0) : dz === 0;
          },
          { timeout: 2000 },
        );
        const before = performance.now();
        await page.keyboard[down ? "down" : "up"](key);
        await sent;
        latencies.push(Math.round(performance.now() - before));
      };
      if (inputLag) {
        const until = performance.now() + 5000;
        for (const hold of [220, 310, 400, 490]) {
          for (const key of ["s", "w"]) {
            await change(key, true);
            await page.waitForTimeout(hold);
            await change(key, false);
            await page.waitForTimeout(80);
          }
        }
        assert.equal(latencies.length, 16);
        await page.waitForTimeout(Math.max(0, until - performance.now()));
      } else {
        for (const key of ["s", "w", "s", "w"]) {
          await page.keyboard.down(key);
          await page.waitForTimeout(1250);
          await page.keyboard.up(key);
        }
      }
      const stamps = await page.evaluate(() => window.sceneFrames);
      page.off("response", track);
      await page.screenshot({ path: join(dir, "finish.png") });
      const distance = Math.max(
        ...path.map(([x, z]) => Math.hypot(x - arrival[0], z - arrival[1])),
      );
      const stats = {
        hero,
        latencies,
        ...frameStats(stamps),
        snapshots: path.length,
        distance,
      };
      console.log(stats);
      writeFileSync(
        join(dir, "live.json"),
        JSON.stringify({ stats, stamps, path }),
      );
      assert.deepEqual(errors, []);
      assert(stats.elapsed > 4400 && path.length > 20 && distance > 1);
      continue;
    }
    if (combatClick) {
      assert(first.combat && first.target === "origin_rook_1");
      if (steerTarget) {
        const capture = async (name) => {
          await page.waitForTimeout(850);
          const state = await command("");
          const enemy = state.enemies.find((e) => e.id === state.target);
          assert(state.combat && state.target === first.target);
          assert(enemy.remaining > 0 && enemy.hp === enemy.max_hp);
          const player = state.party[state.leader];
          assert.deepEqual([player.x, player.z], arrival);
          const frame = await page.screenshot({
            path: join(dir, name + ".png"),
          });
          const crystal = await page.evaluate(async (data) => {
            const bytes = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
            const image = await createImageBitmap(
              new Blob([bytes], { type: "image/png" }),
            );
            const ctx = new OffscreenCanvas(110, 70).getContext("2d");
            ctx.drawImage(image, -510, -280);
            image.close();
            const pixels = ctx.getImageData(0, 0, 110, 70).data;
            let sum = 0,
              count = 0;
            for (let i = 0; i < pixels.length; i += 4) {
              const r = pixels[i],
                g = pixels[i + 1],
                b = pixels[i + 2];
              if (b > 135 && b > g + 24 && r > g + 15) {
                sum += (i / 4) % 110;
                count++;
              }
            }
            return { count, x: sum / count };
          }, frame.toString("base64"));
          console.log(name, "Rook staff crystal", crystal);
          assert(crystal.count > 30, "Lost Rook's staff crystal");
          return crystal.x;
        };
        await page.mouse.move(850, 350);
        const aimed = await capture("target");
        await page.mouse.down({ button: "right" });
        let held;
        try {
          await page.mouse.move(858, 350);
          held = await capture("steered");
        } finally {
          await page.mouse.up({ button: "right" });
        }
        const released = await capture("released");
        assert(
          aimed - held > 18,
          "Hero stayed locked to enemy during manual turn",
        );
        assert(
          Math.abs(aimed - released) < 10,
          "Hero failed to face the target again",
        );
        assert.deepEqual(errors, []);
        continue;
      }
      const aim = tabletFight ? [570, 302] : [705, 340];
      if (!tabletFight) await page.mouse.move(...aim);
      await page.screenshot({ path: join(dir, "windup.png") });
      if (tabletFight && process.argv.includes("--stick-tap")) {
        const input = await context.newCDPSession(page);
        const stick = { x: 85, y: 536, id: 0 };
        const send = (type, touchPoints) =>
          input.send("Input.dispatchTouchEvent", { type, touchPoints });
        const commands = [];
        page.on("request", (r) => {
          if (!r.url().includes("/step?") || !r.postData()) return;
          const { action, go, target } = r.postDataJSON();
          if (go || action || target) commands.push({ action, go, target });
        });
        for (const [x, y] of [aim, [638, 334]]) {
          await send("touchStart", [stick]);
          await send("touchStart", [stick, { x, y, id: 1 }]);
          await page.waitForTimeout(80);
          await send("touchEnd", []);
          await page.waitForTimeout(250);
          if (x === aim[0]) assert.deepEqual(commands, []);
        }
        await page.screenshot({ path: join(dir, "tapped.png") });
        assert.equal(commands.length, 1);
        assert.equal(commands[0].action, "engage:" + first.target);
        assert.equal(commands[0].target, first.target);
        assert(!commands[0].go);
        assert.deepEqual(errors, []);
        console.log("PASS stick tap", commands);
        continue;
      }
      const [request] = await Promise.all([
        page.waitForRequest(
          (r) => r.url().includes("/step?") && r.postDataJSON().go,
          { timeout: 4000 },
        ),
        tabletFight ? page.touchscreen.tap(...aim) : page.mouse.click(...aim),
      ]);
      const { x, z } = request.postDataJSON();
      assert(Math.hypot(x - arrival[0], z - arrival[1]) > 1);
      await page.waitForTimeout(600);
      const [a, b] = await position();
      const distance = Math.hypot(a - arrival[0], b - arrival[1]);
      console.log("Ground movement", distance, "m");
      assert(distance > 0.5);
      assert(
        Math.hypot(x - a, z - b) < Math.hypot(x - arrival[0], z - arrival[1]),
      );
      await page.screenshot({ path: join(dir, "movement.png") });
      assert.deepEqual(errors, []);
      continue;
    }
    if (recoverySave) {
      const review = async (label, expected) => {
        const listing = page.waitForResponse(
          (r) => new URL(r.url()).searchParams.get("list") === "1" && r.ok(),
          { timeout: 8000 },
        );
        await page.keyboard.press("F8");
        const [card] = await (await listing).json();
        assert.match(card.objective, expected);
        await page.waitForTimeout(800);
        await page.screenshot({ path: join(dir, label + ".png") });
        await page.keyboard.press("Escape");
        await position();
      };
      await page.waitForTimeout(600);
      await page.screenshot({ path: join(dir, "defeat.png") });
      if (belfryRecap) {
        assert.equal(first.recovery.hits.length, 3);
        const last = first.recovery.hits.at(-1);
        assert(
          last.same_cast && last.enemy_hp === Math.floor(last.enemy_max_hp / 8),
        );
        assert.deepEqual(errors, []);
        continue;
      }
      await review("fallen", /^Release spirit$/);
      await command("recovery:release");
      await position();
      await review("spirit", /^Walk to body · [1-9][0-9]* m$/);
      const capture = async (name) => {
        await page.waitForTimeout(750);
        await page.screenshot({ path: join(dir, name + ".png") });
      };
      const start = await position();
      await capture("spirit-choices");
      if (touchRecovery) await page.touchscreen.tap(442, 141);
      else await page.keyboard.press("m");
      await capture("spirit-map");
      if (touchRecovery) await page.touchscreen.tap(805, 408);
      await page.setViewportSize({ width: 720, height: 1152 });
      await capture("spirit-portrait");
      if (touchRecovery) await page.touchscreen.tap(679, 236);
      else await page.keyboard.press("Escape");
      await capture("spirit-closed");
      await page.setViewportSize({ width: 1280, height: 720 });
      await page.waitForTimeout(650);
      assert.deepEqual(await position(), start);
      if (touchRecovery) {
        const input = await context.newCDPSession(page);
        const steer = async () => {
          await input.send("Input.dispatchTouchEvent", {
            type: "touchStart",
            touchPoints: [{ x: 66, y: 562 }],
          });
          await page.waitForTimeout(650);
        };
        const release = async () => {
          await input.send("Input.dispatchTouchEvent", {
            type: "touchEnd",
            touchPoints: [],
          });
          await page.waitForTimeout(650);
        };
        const stationary = async () => {
          const stopped = await position();
          await page.waitForTimeout(450);
          assert.deepEqual(await position(), stopped);
          return stopped;
        };
        await steer();
        await capture("steering");
        await release();
        const moved = await stationary();
        assert.notDeepEqual(moved, start);
        await steer();
        await page.keyboard.press("m");
        await capture("steering-map");
        await release();
        await page.touchscreen.tap(1044, 44);
        await page.waitForTimeout(700);
        assert.notDeepEqual(await stationary(), moved);
        await page.touchscreen.tap(564, 141);
      } else await command("recovery:walk");
      await page.waitForResponse(
        async (r) =>
          r.url().includes("/step?") &&
          r.ok() &&
          (await r.json()).recovery?.can_reclaim,
        { timeout: 30000 },
      );
      await review("reclaim", /^Reclaim body$/);
      await page.mouse.click(442, 135);
      await capture("reclaim-map");
      await page.keyboard.press("m");
      await position();
      if (touchRecovery) await page.touchscreen.tap(564, 141);
      else await page.keyboard.press("f");
      await capture("alive");
      const alive = await command("");
      assert(!alive.recovery);
      await page.keyboard.press("m");
      await capture("living-map");
      assert.deepEqual(errors, []);
      continue;
    }
    if (pasture) {
      const steps = ["waterline", "drovers", "levy"];
      for (const [i, id] of steps.entries())
        assert.equal(
          first.quests.some((q) => q.id === id && q.done),
          i <= steps.indexOf(pasture),
          id,
        );
      for (const label of ["arrival", "drink", "rest"]) {
        await page.waitForTimeout(label === "arrival" ? 200 : 3100);
        await page.screenshot({ path: join(dir, label + ".png") });
      }
      assert.deepEqual(errors, []);
      continue;
    }
    if (watchLead) {
      const quest = (state) => state.quests.find((q) => q.id === "cache");
      assert.equal(first.guidance, "cache");
      assert.equal(quest(first).action, "use:altar");
      assert.match(quest(first).discovery.finding, /silver reed/);
      const start = await position();
      await page.keyboard.press("j");
      await page.waitForTimeout(800);
      await page.screenshot({ path: join(dir, "lead.png") });
      const reroute = page.waitForResponse(
        (r) =>
          r.url().includes("/step?") &&
          r.request().postDataJSON()?.action === "chest:track:crown" &&
          r.ok(),
        { timeout: 8000 },
      );
      await page.mouse.click(786, 455);
      const chosen = await (await reroute).json();
      assert.equal(quest(chosen).action, "use:crown");
      assert.deepEqual(quest(chosen).discovery, quest(first).discovery);
      await page.waitForTimeout(800);
      await page.screenshot({ path: join(dir, "override.png") });
      await page.keyboard.press("Escape");
      assert.deepEqual(await position(), start);
      assert.deepEqual(errors, []);
      continue;
    }
    if (turnIns) {
      const distances = first.quests
        .filter((q) => q.turn_in_distance)
        .sort((a, b) => a.turn_in_distance - b.turn_in_distance);
      assert.equal(distances.length, 3);
      assert.equal(first.guidance, distances[0].id);
      for (const [key, label] of [
        ["j", "journal"],
        ["m", "map"],
        ["F8", "adventures"],
      ]) {
        await page.keyboard.press(key);
        await page.waitForTimeout(900);
        await page.screenshot({ path: join(dir, label + ".png") });
        await page.keyboard.press("Escape");
        await page.waitForTimeout(400);
      }
      assert.deepEqual(errors, []);
      console.log(distances.map((q) => q.label));
      continue;
    }
    if (guideSupply) {
      assert.equal(first.guidance, "@work");
      const shot = async (name) => {
        await page.waitForTimeout(650);
        await page.screenshot({ path: join(dir, name + ".png") });
      };
      await shot("town");
      await page.keyboard.press("j");
      await shot("journal");
      const before = await command("");
      const source = before.fellow.sources[1];
      const selected = page.waitForResponse(
        (response) =>
          response.url().includes("/step?") &&
          response.request().postDataJSON()?.action ===
            "guide:track:" + source.id,
        { timeout: 5000 },
      );
      await page.mouse.click(711, 361);
      const next = await (await selected).json();
      assert.equal(next.guidance, "@story");
      assert.equal(next.story.action, "use:" + source.id);
      assert.deepEqual(
        next.party.map(({ x, z }) => [x, z]),
        before.party.map(({ x, z }) => [x, z]),
      );
      await shot("selected");
      await page.keyboard.press("Escape");
      await shot("supply");
      await page.keyboard.press("m");
      await shot("map");
      assert.deepEqual(errors, []);
      continue;
    }
    if (directedMend) {
      const actions = [];
      page.on("request", (r) => {
        if (r.method() === "POST" && r.url().includes("/step?")) {
          const { action, leader } = r.postDataJSON();
          if (action) actions.push(action);
          if (leader != null) actions.push({ leader });
        }
      });
      const patient = first.party[1];
      console.log(first.leader, patient.mend_preview);
      assert.match(patient.mend_preview, /\+5 HP/);
      assert.equal(patient.mend_gain, 5);
      assert.equal(first.leader, 2);
      const point = phoneMend ? { x: 177, y: 87 } : { x: 307, y: 143 };
      const input = await context.newCDPSession(page);
      if (upright) {
        await input.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [point],
        });
      } else await page.mouse.move(116, 109);
      await page.waitForTimeout(1100);
      await page.screenshot({ path: join(dir, "inspect.png") });
      if (upright) {
        await input.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
      }
      await page.waitForTimeout(450);
      assert.deepEqual(actions, []);
      const before = await command("");
      assert.equal(before.leader, 2);
      assert.equal(before.party[1].hp, patient.hp);
      assert.equal(before.party[1].mend_preview, patient.mend_preview);
      assert.equal(before.skills.find((s) => s.id === "mend").remaining, 0);
      const cast = page.waitForResponse(
        (r) =>
          r.url().includes("/step?") &&
          r.request().postDataJSON()?.action === "mend:rook",
        { timeout: 8000 },
      );
      if (upright) await page.touchscreen.tap(point.x, point.y);
      else {
        await page.keyboard.down("Shift");
        await page.waitForTimeout(200);
        await page.screenshot({ path: join(dir, "shift.png") });
        await page.mouse.click(116, 109);
        await page.keyboard.up("Shift");
      }
      const after = await (await cast).json();
      assert.deepEqual(actions, ["mend:rook"]);
      assert.equal(after.leader, 2);
      assert.equal(after.party[1].hp, patient.max_hp);
      assert(
        after.events.some(
          (event) =>
            event.kind === "mend" &&
            event.target === "1" &&
            event.amount === -5,
        ),
      );
      assert(after.party[2].mana < before.party[2].mana);
      await page.waitForTimeout(400);
      await page.screenshot({ path: join(dir, "healed.png") });
      const alden = after.party[0];
      assert.equal(alden.hero_id, "alden");
      assert.equal(alden.mend_preview, "Mend is recharging.");
      assert.equal(alden.mend_gain, undefined);
      if (upright) await page.touchscreen.tap(point.x, phoneMend ? 33 : 68);
      else {
        await page.keyboard.down("Shift");
        await page.mouse.click(116, 39);
        await page.keyboard.up("Shift");
      }
      await page.waitForTimeout(450);
      await page.screenshot({ path: join(dir, "recharging.png") });
      const blocked = await command("");
      assert.equal(blocked.leader, 2);
      assert.equal(blocked.party[0].mend_preview, alden.mend_preview);
      assert.deepEqual(actions, ["mend:rook"]);
      assert.deepEqual(errors, []);
      console.log("PASS directed heal");
      continue;
    }
    if (keepsakeCamp) {
      const pending = first.roster.find((h) => h.id === hero).pending_errand;
      assert.equal(pending.id, "keepsake_alden");
      assert.equal(pending.turn_in, "Kit");
      await page.keyboard.press("j");
      await page.waitForTimeout(900);
      await page.screenshot({ path: join(dir, "camp.png") });
      await page.mouse.click(260, 174);
      await page.waitForTimeout(500);
      await page.screenshot({ path: join(dir, "selected.png") });
      const travel = page.waitForResponse(
        (r) =>
          r.url().includes("/step?") &&
          r.request().postDataJSON()?.action ===
            "story:visit:" + hero + ":" + pending.id,
        { timeout: 8000 },
      );
      await page.mouse.click(980, 580);
      const back = await (await travel).json();
      await position();
      await page.waitForTimeout(1200);
      await page.screenshot({ path: join(dir, "arrived.png") });
      assert.equal(back.guidance, pending.id);
      assert.equal(back.detour.reminder, pending.description);
      assert.equal(back.visiting, hero);
      assert.equal(back.party.length, 3);
      assert(!back.path?.length);
      assert.deepEqual(errors, []);
      continue;
    }
    if (keepsake) {
      const entry = first.quests.find((q) => q.id === "keepsake_alden");
      assert.equal(first.guidance, entry.id);
      assert.equal(entry.turn_in, "Kit");
      const capture = async (name) => {
        await page.waitForTimeout(900);
        await page.screenshot({ path: join(dir, name + ".png") });
      };
      if (process.argv.includes("--camp-map")) {
        const at = await position();
        assert.deepEqual(at, [-272, -2]);
        await page.mouse.move(850, 595);
        await page.keyboard.press("m");
        await capture("tower-region");
        const services = () =>
          page.screenshot({ clip: { x: 925, y: 285, width: 190, height: 94 } });
        const chart = () =>
          page.screenshot({ clip: { x: 192, y: 89, width: 650, height: 515 } });
        const rows = await services();
        const region = await chart();
        await page.mouse.click(1020, 402);
        await page.mouse.move(850, 595);
        await capture("tower-nearby");
        assert(!(await chart()).equals(region), "Region view unchanged");
        assert(rows.equals(await services()), "Lost a discovered shortcut");
        await page.mouse.click(1020, 402);
        await page.mouse.move(850, 595);
        await capture("tower-return");
        assert(region.equals(await chart()), "Map switch moved");
        const focus = async (y, name) => {
          await page.mouse.click(1020, y);
          await page.mouse.move(850, 595);
          await capture(name);
          const view = await command("");
          assert.equal(view.guidance, entry.id);
          assert(!view.path?.length);
        };
        await page.mouse.click(1020, 402);
        await page.waitForTimeout(500);
        await focus(308, "camp-focus");
        const camp = await services();
        assert(!rows.equals(camp), "Camp bearing missing");
        await focus(356, "trainer-focus");
        assert(!camp.equals(await services()), "Trainer bearing missing");
        await focus(356, "clear-focus");
        assert(rows.equals(await services()), "Directions still selected");
        assert(region.equals(await chart()), "Region map did not return");
        assert.deepEqual(await position(), at);
        assert.deepEqual(errors, []);
        continue;
      }
      await capture("pinned");
      await page.keyboard.press("j");
      await capture("journal");
      if (upright) {
        const track = async (x, action, guidance) => {
          const reply = page.waitForResponse(
            (r) =>
              r.url().includes("/step?") &&
              r.request().postDataJSON()?.action === action,
            { timeout: 8000 },
          );
          await page.touchscreen.tap(x, 1030);
          const view = await (await reply).json();
          assert.equal(view.guidance, guidance);
          assert.equal(view.story.offer, true);
          assert(!view.path?.length);
          assert.equal(view.gold, first.gold);
        };
        await page.touchscreen.tap(228, 232);
        await capture("main");
        await track(188, "pin:story:alden", "@story");
        await capture("tracked");
        await page.touchscreen.tap(228, 310);
        await capture("resume");
        await track(496, "pin:" + entry.id, entry.id);
      }
      await page.keyboard.press("Escape");
      await page.waitForTimeout(500);
      const strafe = process.argv.includes("--speaker-left") ? "e" : "q";
      const [x, z] = await position();
      await page.keyboard.down(strafe);
      for (let i = 0; i < 12; i++) {
        const [px, pz] = await position();
        if (Math.hypot(px - x, pz - z) >= 1.35) break;
      }
      await page.keyboard.up(strafe);
      await page.keyboard.press("z");
      const aligned = process.argv.includes("--speaker-front");
      if (aligned) {
        await page.mouse.move(590, 342);
        await page.mouse.down();
        await page.mouse.move(329, 342, { steps: 12 });
        await page.mouse.up();
      }
      await capture("approach");
      if (aligned && !upright) await page.mouse.click(1140, 676);
      else await page.keyboard.press("f");
      await capture("offer");
      const offered = await command("");
      assert.equal(offered.council.quest, entry.name);
      const reply = page.waitForResponse(
        (r) =>
          r.url().includes("/step?") &&
          r.request().postDataJSON()?.action === "reply:detour:alden:return",
        { timeout: 8000 },
      );
      if (upright) await page.touchscreen.tap(225, 1060);
      else await page.keyboard.press("1");
      await reply;
      await page.waitForTimeout(190);
      await page.screenshot({ path: join(dir, "nod.png") });
      await capture("returned");
      const paid = await command("");
      assert.equal(paid.gold, offered.gold + offered.council.errand.gold);
      assert.notEqual(paid.guidance, entry.id);
      assert(!paid.path?.length);
      await page.keyboard.press("Escape");
      await capture("farewell");
      if (upright) {
        const history = paid.quests.filter((q) => q.id === entry.id);
        assert.equal(history.length, 1);
        assert(history[0].done && !history[0].ready && !history[0].action);
        assert.equal(history[0].previous, "detour_alden");
        assert(history[0].reward.includes(entry.reward));
        await page.keyboard.press("j");
        await page.waitForTimeout(600);
        await page.touchscreen.tap(318, 165);
        await capture("done");
        await page.touchscreen.tap(218, 385);
        await capture("history");
        assert.deepEqual(errors, []);
        continue;
      }
      const images = ["approach", "offer", "farewell"].map((name) =>
        readFileSync(join(dir, name + ".png")).toString("base64"),
      );
      const [during, after] = await page.evaluate(async (frames) => {
        const ctx = new OffscreenCanvas(32, 18).getContext("2d");
        const samples = [];
        for (const data of frames) {
          const bytes = Uint8Array.from(atob(data), (c) => c.charCodeAt(0));
          const bitmap = await createImageBitmap(
            new Blob([bytes], { type: "image/png" }),
          );
          ctx.imageSmoothingQuality = "high";
          ctx.drawImage(bitmap, 490, 56, 300, 90, 0, 0, 32, 18);
          bitmap.close();
          samples.push(ctx.getImageData(0, 0, 32, 18).data);
        }
        return samples
          .slice(1)
          .map(
            (pixels) =>
              pixels.reduce(
                (sum, value, i) => sum + Math.abs(value - samples[0][i]),
                0,
              ) / pixels.length,
          );
      }, images);
      console.log("Scene difference during dialogue and after", during, after);
      assert(after < 9, "Camera did not return after Escape");
      if (process.argv.includes("--reduced"))
        assert(during < 9, "Conversation moved the reduced motion view");
      else if (aligned || strafe === "e")
        assert(during > 12, "Speaker stayed behind the quest panel");
      assert.deepEqual(errors, []);
      continue;
    }
    if (bellLedger) {
      await page.keyboard.press("f");
      await page.waitForTimeout(1000);
      const offer = await command("");
      assert.match(
        offer.council.reward,
        /company XP.*\nTraining · .* XP\nBoth verses/,
      );
      await page.screenshot({ path: join(dir, "ledger.png") });
      await page.setViewportSize({ width: 430, height: 860 });
      await page.waitForTimeout(900);
      await page.screenshot({ path: join(dir, "ledger-portrait.png") });
      const accepted = page.waitForResponse(
        async (r) =>
          r.ok() &&
          r.url().includes("/step?") &&
          (await r.json()).quests?.some(
            (q) => q.id === "bell_diver" && q.route_choices?.length === 2,
          ),
        { timeout: 15000 },
      );
      await page.keyboard.press("1");
      const route = (await (await accepted).json()).quests.find(
        (q) => q.id === "bell_diver",
      );
      assert.equal(route.route_choices[0].id, "");
      assert.match(route.route_choices[1].label, /Bonus/);
      await page.keyboard.press("Escape");
      await page.waitForTimeout(500);
      await page.keyboard.press("j");
      await page.waitForTimeout(1000);
      await page.screenshot({ path: join(dir, "ledger-choices.png") });
      await page.keyboard.press("Escape");
      await page.waitForTimeout(500);
      const detour = await command(route.route_choices[1].id);
      const bonus = detour.quests.find((q) => q.id === "bell_diver");
      assert.notEqual(bonus.action, route.action);
      assert.match(bonus.label, /guard$/);
      assert(!detour.path?.length);
      await page.waitForTimeout(500);
      await page.keyboard.press("m");
      await page.waitForTimeout(1000);
      await page.screenshot({ path: join(dir, "ledger-map.png") });
      assert.deepEqual(errors, []);
      console.log(offer.council.reward);
      continue;
    }
    if (guardian) {
      const watch = async (test) =>
        (
          await page.waitForResponse(
            async (r) =>
              r.url().includes("/step?") && r.ok() && test(await r.json()),
            { timeout: 40000 },
          )
        ).json();
      if (landing) {
        const atDock = await watch((f) =>
          f.nearby?.some((s) => s.id === landing),
        );
        assert.equal(atDock.guidance, "brine_watch");
        await page.waitForTimeout(550);
        await page.screenshot({ path: join(dir, "boarding.png") });
        const crossing = page.waitForResponse(
          (r) =>
            r.url().includes("/step?") &&
            r.request().postDataJSON()?.action === "use:" + landing,
          { timeout: 7000 },
        );
        await page.keyboard.press("f");
        const arrival = await (await crossing).json();
        assert(arrival.nearby.some((s) => s.id === "roads"));
        assert.equal(arrival.guidance, atDock.guidance);
        await page.waitForTimeout(850);
        await page.screenshot({ path: join(dir, "vale.png") });
        assert.deepEqual(errors, []);
        console.log("PASS", landing, arrival.guidance);
        continue;
      }
      if (exitSite) {
        const start = await watch((f) => !!f.guidance);
        const pinned = start.quests.find((q) => q.id === start.guidance);
        console.log(exitSite, start.guidance, pinned?.action, pinned?.turn_in);
        assert.equal(start.guidance, "brine_watch");
        assert.equal(pinned.action, "use:" + exitSite);
        await page.screenshot({ path: join(dir, "waypoint.png") });
        for (const key of ["j", "Escape", "m"]) {
          await page.keyboard.press(key);
          await page.waitForTimeout(450);
          if (key !== "Escape")
            await page.screenshot({ path: join(dir, key + ".png") });
        }
        assert.deepEqual(errors, []);
        console.log("PASS", exitSite);
        continue;
      }
      if (boat) {
        const start = await watch((f) => f.nearby?.some((s) => s.id === boat));
        const pinned = start.quests.find((q) => q.id === start.guidance);
        console.log("Boat", boat, start.guidance, pinned?.action);
        await page.screenshot({ path: join(dir, "boat.png") });
        assert.equal(pinned.action, "use:" + boat);
        assert(start.nearby.find((s) => s.id === boat).travel);
        const crossing = page.waitForResponse(
          (r) =>
            r.url().includes("/step?") &&
            r.request().postDataJSON()?.action === pinned.action,
          { timeout: 5000 },
        );
        await page.mouse.click(132, 382);
        const arrival = await (await crossing).json();
        const goal = arrival.quests.find((q) => q.id === pinned.id);
        assert.equal(goal.action, "use:" + pinned.id + "_home");
        assert.equal(arrival.guidance, pinned.id);
        await page.waitForTimeout(800);
        await page.screenshot({ path: join(dir, "landed.png") });
        assert.deepEqual(errors, []);
        console.log("PASS", boat, goal.action);
        continue;
      }
      const boss = await watch((f) => f.combat && f.target === "brine_boss");
      if (process.argv.includes("--orders-heal")) {
        assert.equal(boss.leader, 2);
        await page.keyboard.press("t");
        await page.waitForTimeout(450);
        const wounded = await watch(() => true);
        console.log("Before", wounded.party[0].hp, wounded.party[2].mana);
        assert(wounded.combat);
        assert(wounded.party[0].hp < wounded.party[0].max_hp);
        await page.screenshot({ path: join(dir, "orders.png") });
        const result = page.waitForResponse(
          async (r) =>
            r.url().includes("/step?") &&
            r.ok() &&
            (r.request().postDataJSON()?.action === "mend:alden" ||
              (await r.json()).leader !== 2),
        );
        await page.keyboard.press("Shift+F1");
        const reply = await result;
        const healed = await reply.json();
        console.log("Mend", healed.leader, healed.message, healed.events);
        assert.equal(healed.leader, 2);
        assert(healed.party[2].mana < wounded.party[2].mana);
        assert.equal(reply.request().postDataJSON().action, "mend:alden");
        assert(
          healed.events.some((e) => e.kind === "mend" && e.target === "0"),
        );
        await page.waitForTimeout(350);
        await page.screenshot({ path: join(dir, "mend.png") });
        const returned = watch((f) => f.leader === 0);
        await page.keyboard.press("F1");
        await returned;
        await page.waitForTimeout(450);
        await page.screenshot({ path: join(dir, "tank.png") });
        assert.deepEqual(errors, []);
        console.log("PASS heal and transfer");
        continue;
      }
      if (combatFrames) {
        await page.evaluate(() => {
          window.sceneFrames.length = 0;
          window.preCombatShaderCalls = window.shaderCalls.length;
          window.shaderCalls.length = 0;
        });
      } else {
        await page.screenshot({ path: join(dir, "guardian.png") });
      }
      console.log("Guardian", boss.focus?.quest, boss.nearby);
      assert(boss.available.includes("brine_3"));
      assert(!boss.nearby?.some((o) => o.id === "brine_3"));
      assert.deepEqual(boss.focus.quest, {
        name: "Night of the Lanterns",
        count: 0,
        goal: 1,
      });
      let combatSnapshots = 0;
      await watch((f) => {
        if (f.combat) combatSnapshots++;
        return (
          !f.combat &&
          f.nearby?.some(
            (o) => o.id === "brine_3" && o.label === "Ring the chapel bell",
          )
        );
      });
      if (combatFrames) {
        const { stamps, shaderCalls, preCombatShaderCalls } =
          await page.evaluate(() => ({
            stamps: window.sceneFrames,
            preCombatShaderCalls: window.preCombatShaderCalls,
            shaderCalls: window.shaderCalls.map(({ source, ...call }) => ({
              depthFog: source?.includes("#define USE_DEPTH_FOG"),
              omniDisabled: source?.includes("#define DISABLE_LIGHT_OMNI"),
              ...call,
              uniforms: source
                ? [...new Set(source.match(/\bm_[a-zA-Z0-9_]+/g))]
                : undefined,
            })),
          }));
        const stats = {
          hero,
          target: boss.target,
          viewport: page.viewportSize(),
          arrivalMs,
          combatSnapshots,
          preCombatShaderCalls,
          shaderCalls: shaderCalls.length,
          ...frameStats(stamps),
        };
        console.log(stats);
        writeFileSync(
          join(dir, "combat.json"),
          JSON.stringify({ stats, stamps, shaderCalls }),
        );
        assert(combatSnapshots > 1, "Expected sustained combat");
      }
      await page.waitForTimeout(500);
      await page.screenshot({ path: join(dir, "bell.png") });
      await page.keyboard.press("f");
      await watch((f) => f.quests?.some((q) => q.id === "brine" && q.ready));
      await page.waitForTimeout(500);
      await page.screenshot({ path: join(dir, "return.png") });
      assert.deepEqual(errors, []);
      console.log("PASS guardian, bell and return");
      continue;
    }
    if (targetTurn) {
      const samples = [];
      let bearing;
      page.on("request", (r) => {
        if (!r.url().includes("/step?") || r.method() !== "POST") return;
        const { dx, dz } = r.postDataJSON();
        if (Math.hypot(dx, dz) > 0.1) {
          bearing = Math.atan2(dx, dz);
          samples.push(bearing);
        }
      });
      const view = async (label, delay = 700) => {
        await page.waitForTimeout(delay);
        await page.screenshot({ path: join(dir, label + ".png") });
        assert(Number.isFinite(bearing));
        console.log(label, bearing);
        return bearing;
      };
      if (process.argv.includes("--right-strafe")) {
        const aim = [890, 353];
        const clicks = [];
        const step = (r) => r.url().includes("/step?") && r.method() === "POST";
        const clicked = (r) => {
          if (!step(r)) return false;
          const { go, action, target } = r.postDataJSON();
          return Boolean(go || action || target);
        };
        page.on("request", (r) => {
          if (clicked(r)) clicks.push(r.postDataJSON());
        });
        await page.mouse.move(...aim);
        const headings = [];
        for (const key of ["a", "d"]) {
          await page.mouse.down({ button: "right" });
          const moving = (r) => {
            const { dx, dz } = r.postDataJSON();
            return Math.hypot(dx, dz) > 0.1;
          };
          const waitForMovement = (active) =>
            page.waitForRequest((r) => step(r) && moving(r) === active, {
              timeout: 4000,
            });
          const [start] = await Promise.all([
            waitForMovement(true),
            page.keyboard.down(key),
          ]);
          const { dx, dz } = start.postDataJSON();
          headings.push(Math.atan2(dx, dz));
          await Promise.all([waitForMovement(false), page.keyboard.up(key)]);
          await page.mouse.up({ button: "right" });
          await position();
          await position();
          assert.deepEqual(clicks, [], "Strafing triggered a world click");
        }
        assert(Math.cos(headings[0] - headings[1]) < -0.99);
        await page.screenshot({ path: join(dir, "strafe-released.png") });
        await Promise.all([
          page.waitForRequest(clicked, { timeout: 4000 }),
          page.mouse.click(...aim, { button: "right" }),
        ]);
        assert.equal(clicks.length, 1);
        assert.deepEqual(errors, []);
        console.log("PASS stationary right-button strafing and click", clicks);
        continue;
      }
      if (process.argv.includes("--reset-course")) {
        const auto = process.argv.includes("--autorun");
        const toggle = () => page.mouse.click(890, 353, { button: "middle" });
        if (auto) await toggle();
        else await page.keyboard.down("w");
        try {
          const initial = await view("initial", 300);
          await page.mouse.move(890, 353);
          await page.mouse.down({ button: "right" });
          await page.mouse.move(681, 402, { steps: 8 });
          await page.mouse.up({ button: "right" });
          const turned = await view("steered", 250);
          assert(Math.cos(turned - initial) < 0.5);
          await page.mouse.move(890, 353);
          await page.mouse.down();
          await page.mouse.move(366, 305, { steps: 8 });
          assert.equal(await view("behind", 200), turned);
          samples.length = 0;
          bearing = undefined;
          await page.keyboard.press(auto ? "Backslash" : "Home");
          const reset = await view("reset", 250);
          await page.mouse.move(487, 330, { steps: 5 });
          await page.mouse.up();
          bearing = undefined;
          const resumed = await view("released", 400);
          assert(
            samples.length > 1 &&
              samples.every((v) => Math.cos(v - turned) > 0.999),
          );
          assert(Math.cos(reset - turned) > 0.999, "Reset changed route");
          assert(Math.cos(resumed - turned) > 0.999, "Release changed route");
        } finally {
          await page.mouse.up();
          if (auto) await toggle();
          else await page.keyboard.up("w");
        }
        assert.deepEqual(errors, []);
        console.log("PASS reset during free look");
        continue;
      }
      if (process.argv.includes("--rear-view")) {
        await page.keyboard.down("w");
        try {
          const start = await view("forward", 350);
          await page.mouse.move(890, 353);
          await page.mouse.down();
          await page.mouse.move(366, 353, { steps: 8 });
          assert.equal(await view("rear", 250), start);
          const panel = process.argv.includes("--map-turn") ? "m" : "t";
          const stop = process.argv.includes("--stop-in-panel");
          await page.keyboard.press(panel);
          await view("panel", 350);
          await page.mouse.up();
          if (stop) await page.keyboard.up("w");
          bearing = undefined;
          await page.waitForTimeout(250);
          assert.equal(bearing, undefined);
          await page.keyboard.press(panel);
          if (stop) {
            await page.waitForTimeout(250);
            assert.equal(bearing, undefined);
            await page.keyboard.down("w");
          }
          const resumed = await view("resumed", 700);
          assert(Math.cos(resumed - start) * (stop ? -1 : 1) > 0.999);
        } finally {
          await page.mouse.up();
          await page.keyboard.up("w");
        }
        assert.deepEqual(errors, []);
        console.log("PASS rear view and party orders");
        continue;
      }
      await page.keyboard.press("Tab");
      await page.waitForTimeout(500);
      if (process.argv.includes("--cancel-attack")) {
        const selected = await command("");
        assert(selected.target && !selected.combat);
        const shot = (name) =>
          page.screenshot({ path: join(dir, name + ".png") });
        const bat = () => page.mouse.click(1025, 270, { button: "right" });
        const inputs = [];
        const record = () =>
          writeFileSync(
            join(dir, "inputs.json"),
            JSON.stringify(inputs, null, 2),
          );
        const at = (frame) => {
          const { x, z } = frame.party[frame.leader];
          return [x, z];
        };
        const step = (request) =>
          request.method() === "POST" &&
          request.url().includes("/step?") &&
          !request.url().includes("list=");
        page.on("request", (request) => {
          if (!step(request)) return;
          const { action, target, go, resume_menu } = request.postDataJSON();
          if (action || target || go || resume_menu)
            inputs.push({ action, target, go, resume_menu });
        });
        await shot("selected");
        for (const phase of ["selected", "unselected"]) {
          const poll = Promise.withResolvers();
          const release = Promise.withResolvers();
          const listed = page.waitForResponse(
            (r) =>
              r.url().includes("/step?") &&
              r.url().includes("list=1") &&
              r.ok(),
            { timeout: 9000 },
          );
          await page.route(
            "**/step?*",
            async (route) => {
              poll.resolve();
              await release.promise;
              await route.continue();
            },
            { times: 1 },
          );
          try {
            await Promise.race([poll.promise, listed]);
            await bat();
            await page.waitForTimeout(100);
            await page.keyboard.press("Escape");
            await page.waitForTimeout(100);
            await page.keyboard.press("F8");
            await page.waitForTimeout(100);
          } finally {
            release.resolve();
          }
          await listed;
          await page.waitForTimeout(300);
          await shot(phase + "-adventures");
          const resumed = page.waitForResponse(
            (r) => step(r.request()) && r.request().postDataJSON().resume_menu,
            { timeout: 5000 },
          );
          await page.keyboard.press("F8");
          const state = await (await resumed).json();
          record();
          assert(
            inputs.every((input) => !input.action && !input.go),
            "Canceled attack reached the server during F8 save",
          );
          assert(!state.target && !state.combat && !state.path?.length);
          assert.equal(state.leader, selected.leader);
          assert.deepEqual(at(state), at(selected));
          await position();
          await shot(phase + "-resumed");
          assert.equal(inputs.at(-2).target, "clear");
          assert(inputs.at(-1).resume_menu);
        }
        const engaged = page.waitForResponse(
          (r) =>
            step(r.request()) &&
            r.request().postDataJSON().action === "engage:" + selected.target,
          { timeout: 5000 },
        );
        await bat();
        const response = await engaged;
        assert.equal(response.request().postDataJSON().target, selected.target);
        assert.equal((await response.json()).target, selected.target);
        await position();
        await shot("engaged");
        record();
        assert.deepEqual(errors, []);
        console.log("PASS queued attack cancellation", inputs);
        continue;
      }
      if (process.argv.includes("--scout-actions")) {
        const selected = await command("");
        assert(selected.target);
        const toggle = async () => {
          if (upright) await page.touchscreen.tap(662, 883);
          else await page.mouse.click(886, 496);
          await page.waitForTimeout(450);
        };
        const capture = async (name) => {
          const frame = await command("");
          assert.equal(frame.target, selected.target);
          assert(!frame.combat);
          assert.equal(samples.length, 0);
          await page.screenshot({ path: join(dir, name + ".png") });
        };
        await capture("scouting");
        await toggle();
        await capture("expanded");
        await toggle();
        await capture("folded");
        await page.keyboard.press("Escape");
        await page.waitForTimeout(550);
        assert(!(await command("")).target);
        await page.screenshot({ path: join(dir, "clear.png") });
        assert.deepEqual(errors, []);
        console.log("PASS nearby actions during scouting");
        continue;
      }
      if (process.argv.includes("--scout-edge")) {
        const selected = await command("");
        assert(selected.target);
        await page.keyboard.press("End");
        await page.waitForTimeout(950);
        for (let turn = 0; turn <= 44; turn++) {
          if (turn) await page.keyboard.press("BracketRight");
          if (turn % 2) continue;
          await page.waitForTimeout(175);
          await page.screenshot({
            path: join(dir, "edge-" + String(turn).padStart(2, "0") + ".png"),
          });
        }
        if (upright || process.argv.includes("--narrow-trial")) {
          await page.keyboard.press("End");
          await page.waitForTimeout(950);
          for (let i = 0; i < 18; i++)
            await page.keyboard.press("BracketRight");
          await page.waitForTimeout(350);
          await page.screenshot({ path: join(dir, "before-look.png") });
          if (upright) await page.touchscreen.tap(108, 605);
          else await page.mouse.click(271, 469);
          await page.waitForTimeout(950);
          await page.screenshot({ path: join(dir, "after-look.png") });
        }
        const after = await command("");
        assert.equal(after.target, selected.target);
        assert(!after.combat);
        assert.equal(samples.length, 0);
        assert.deepEqual(errors, []);
        console.log("PASS scouting around the party");
        continue;
      }
      if (process.argv.includes("--scout-swap")) {
        const selected = await command("");
        assert(selected.target);
        const checkView = async (label, leader) => {
          await page.waitForTimeout(950);
          const frame = await command("");
          assert.equal(frame.leader, leader);
          assert.equal(frame.target, selected.target);
          assert(!frame.combat);
          await page.screenshot({ path: join(dir, label + ".png") });
        };
        const course = async () => {
          await page.keyboard.down("Shift");
          try {
            const step = page.waitForRequest((request) => {
              if (!request.url().includes("/step?") || !request.postData())
                return false;
              const { dx, dz } = request.postDataJSON();
              return Math.abs(Math.hypot(dx, dz) - 0.22) < 0.001;
            });
            await page.keyboard.down("w");
            const { dx, dz } = (await step).postDataJSON();
            return Math.atan2(dx, dz);
          } finally {
            await page.keyboard.up("w");
            await page.keyboard.up("Shift");
          }
        };
        await page.keyboard.press("End");
        await checkView("scout", selected.leader);
        const wide = await course();
        await page.setViewportSize({ width: 720, height: 1060 });
        await checkView("portrait", selected.leader);
        const tall = await course();
        assert(Math.cos(tall - wide) < 0.95, "Stale landscape angle");
        await page.keyboard.press("F1");
        await checkView("tank", 0);
        await page.keyboard.press("F3");
        await checkView("healer", 2);
        const healer = await course();
        assert(Math.cos(tall - healer) < 0.999, "Stale leader angle");
        await page.setViewportSize({ width: 1280, height: 720 });
        await checkView("landscape", 2);
        await page.keyboard.press("End");
        await checkView("refocused", 2);
        await page.keyboard.press("BracketLeft");
        const manual = await course();
        await page.keyboard.press("F1");
        await checkView("manual", 0);
        assert(Math.cos(manual - (await course())) > 0.999, "Lost manual turn");
        assert.deepEqual(errors, []);
        console.log("PASS scouting through resize and handoff");
        continue;
      }
      if (walk) await page.keyboard.down("Shift");
      await page.keyboard.down("w");
      try {
        const initial = await view("walk", 200);
        await page.keyboard.press("End");
        const scan = await view("look");
        assert.equal(scan, initial);
        assert((await command("")).target);
        await page.keyboard.press("BracketLeft");
        const left = await view("left");
        await page.keyboard.press("BracketRight");
        const right = await view("right");
        assert(
          Math.abs(Math.sin(left - scan)) > 0.05,
          "Manual turn reverted to the pre-scan course",
        );
        assert(
          Math.abs(
            Math.atan2(Math.sin(left - right), Math.cos(left - right)) - 0.14,
          ) < 0.005,
          "Second turn did not persist",
        );
      } finally {
        await page.keyboard.up("w");
        if (walk) await page.keyboard.up("Shift");
      }
      assert.deepEqual(errors, []);
      continue;
    }
    if (process.argv.includes("--panel-keys")) {
      const sent = [];
      page.on("request", (request) => {
        if (!request.url().includes("/step?") || request.method() !== "POST")
          return;
        const { action, target } = request.postDataJSON();
        if (action || target) sent.push(action || target);
      });
      await page.waitForTimeout(1250);
      for (const modifier of ["Control", "Meta", "Alt"]) {
        for (const key of ["8", "7", "f"]) {
          await page.keyboard.press(modifier + "+" + key);
          await position();
        }
        for (const key of ["s", "ArrowDown"]) {
          const start = await position();
          await page.keyboard.down(modifier);
          await page.keyboard.down(key);
          await page.waitForTimeout(350);
          await page.keyboard.up(key);
          await page.keyboard.up(modifier);
          assert.deepEqual(
            await position(),
            start,
            "Movement through " + modifier + "+" + key,
          );
        }
        assert.deepEqual(sent, [], "Field commands through " + modifier);
      }
      const beforeArrow = await position();
      await page.keyboard.down("ArrowDown");
      await page.waitForTimeout(350);
      await page.keyboard.up("ArrowDown");
      assert.notDeepEqual(await position(), beforeArrow, "ArrowDown blocked");
      for (const panel of ["m", "j", "b", "k"]) {
        await page.keyboard.press(panel);
        await page.waitForTimeout(500);
        sent.length = 0;
        for (const key of ["8", "f", "Shift+f", "1"]) {
          await page.keyboard.press(key);
          await position();
        }
        await page.waitForTimeout(500);
        await page.screenshot({ path: join(dir, panel + ".jpg") });
        assert.deepEqual(sent, [], "Field commands through " + panel);
      }
      await page.keyboard.press("Escape");
      await page.waitForTimeout(500);
      await page.screenshot({ path: join(dir, "field.jpg") });
      await page.keyboard.press("8");
      await page.waitForTimeout(850);
      assert.deepEqual(sent, ["retreat"]);
      assert.deepEqual(errors, []);
      continue;
    }
    const travelFromCamp = async (label) => {
      await page.keyboard.press("r");
      await page.waitForTimeout(750);
      await page.mouse.click(552, 182);
      await page.waitForTimeout(750);
      await page.screenshot({ path: join(dir, label + "-homelands.png") });
      const trip = page.waitForResponse(
        (r) =>
          r.ok() &&
          r.url().includes("/step?") &&
          r.request().postDataJSON()?.action ===
            "story:visit:" + hero + ":aid_" + hero + "_0",
        { timeout: 8000 },
      );
      await page.mouse.click(980, 580);
      const state = await (await trip).json();
      assert.equal(state.visiting, hero);
      assert.equal(state.guidance, state.fellow.visit);
      assert.equal(state.party.length, 3);
      assert(!state.fellow.active && !state.path?.length);
      await page.waitForTimeout(2500);
      await page.screenshot({ path: join(dir, label + "-arrival.png") });
      return state;
    };
    if (fromCamp) first = await travelFromCamp("offer");
    if (process.argv.includes("--opening")) {
      const shot = async (label) => {
        await page.waitForTimeout(800);
        await page.screenshot({ path: join(dir, label + ".png") });
      };
      assert(first.story.offer && first.story.completion_reward);
      const firstSite = first.world.sites.find(
        (s) => "use:" + s.id === first.story.action,
      );
      const pressTracker = () =>
        upright
          ? page.touchscreen.tap(150, 252)
          : page.mouse.click(
              120,
              process.argv.includes("--narrow-trial") ? 175 : 235,
            );
      await shot("start");
      if (process.argv.includes("--solo-powers")) {
        assert.equal(first.party.length, 1);
        const missing = first.skills.filter(
          (s) => s.owner >= first.party.length,
        );
        assert(
          missing.length &&
            missing.every(
              (s) => s.solo_locked && !s.reason.includes("Recruit"),
            ),
        );
        await page.keyboard.press("c");
        await page.waitForTimeout(500);
        await page.mouse.click(391, 138);
        await shot("solo-powers");
        await page.mouse.click(310, 448);
        await shot("solo-role");
        await page.keyboard.press("Escape");
      }
      if (phoneOffer) {
        const before = await position();
        assert(["fenn", "rook"].includes(hero));
        if (process.argv.includes("--reduced"))
          await page.touchscreen.tap(375, hero === "fenn" ? 313 : 336);
        else await page.touchscreen.tap(332, hero === "fenn" ? 417 : 434);
        await shot("distant-tap");
        assert.deepEqual(await position(), before);
        const prompt = await command("");
        assert(!prompt.council && !prompt.path?.length && prompt.story.offer);
      }
      const sideOffer = process.argv.includes("--side-offer");
      if (sideOffer) {
        const before = await position();
        const pin = "detour_" + hero;
        const pinned = await command("pin:" + pin);
        assert.equal(pinned.guidance, pin);
        assert.equal(pinned.quest_hosts[firstSite.id], "offer");
        await shot("side-offer");
        assert.deepEqual(await position(), before);
      }
      if (process.argv.includes("--view-offer")) {
        const before = await position();
        assert.equal(first.quest_hosts[firstSite.id], "offer");
        await pressTracker();
        await shot("look-at-offer");
        const viewed = await command("");
        assert.deepEqual(await position(), before);
        assert(!viewed.council && !viewed.target && !viewed.path?.length);
        assert(
          viewed.story.offer && viewed.story.action === first.story.action,
        );
      }
      if (process.argv.includes("--vials")) {
        const from = await position();
        await page.mouse.click(962, 354, { button: "right" });
        await shot("distant");
        assert.deepEqual(await position(), from);
        const distant = await command("");
        assert(
          distant.story.offer && !distant.path?.length && !distant.council,
        );
      }
      if (process.argv.includes("--arrival-pair")) {
        await page.keyboard.press("h");
        await shot("start-clean");
        if (process.argv.includes("--workshop-orbit")) {
          assert(["fenn", "rook"].includes(hero));
          const origin = await position();
          const orbit = async (x, y) => {
            await page.mouse.move(600, 380);
            await page.mouse.down({ button: "middle" });
            await page.mouse.move(600 + x, 380 + y, { steps: 9 });
            await page.mouse.up({ button: "middle" });
            await page.mouse.move(10, 25);
          };
          await orbit(hero === "fenn" ? 464 : -322, 2);
          await page.mouse.wheel(0, -655);
          await shot("facade");
          await orbit(85, 40);
          await shot("tiles");
          await orbit(360, -48);
          await shot("near");
          assert.deepEqual(await position(), origin);
          assert.deepEqual(errors, []);
          console.log("PASS workshop orbit", hero);
          continue;
        }
        if (process.argv.includes("--school-orbit")) {
          const period = (2000 * Math.PI) / 0.39;
          const start = performance.now();
          for (let i = 0; i < 24; i++) {
            const wait = start + (i * period) / 24 - performance.now();
            if (wait > 0) await page.waitForTimeout(wait);
            await page.screenshot({ path: join(dir, "orbit-" + i + ".png") });
          }
        }
        await page.keyboard.press("h");
        await shot("start-restored");
        await page.keyboard.press("m");
        await shot("start-map");
        await page.keyboard.press("m");
      }
      await page.keyboard.press("j");
      await shot("offer");
      await page.keyboard.press("Escape");
      const bracken = process.argv.includes("--bracken");
      const jar = process.argv.includes("--jar");
      if (process.argv.includes("--vials") || jar || bracken) {
        const x = firstSite.x - (jar ? 2.3 : bracken ? 1.6 : 1.15);
        const z = firstSite.z + (jar || bracken ? 0.3 : 1.25);
        const walk = await fetch(base + "/step?slot=1", {
          method: "POST",
          body: JSON.stringify({ go: true, x, z }),
        });
        assert(walk.ok);
        await page.waitForResponse(async (r) => {
          if (!r.url().includes("/step?") || !r.ok()) return false;
          const f = await r.json();
          return Math.hypot(f.party[0].x - x, f.party[0].z - z) < 0.2;
        });
        await page.keyboard.press("h");
        await shot("evidence");
        if (jar) {
          assert.equal(hero, "rook");
          await page.mouse.move(650, 340);
          await page.mouse.wheel(0, 685);
          await shot("jar");
        }
        if (bracken) {
          assert.equal(hero, "kest");
          await page.mouse.move(650, 340);
          await page.keyboard.press("h");
          await page.mouse.wheel(0, 685);
          await shot("bracken");
          await page.keyboard.press("h");
          await shot("bracken-clean");
          await page.mouse.wheel(0, -685);
        }
        await page.keyboard.press("h");
      }
      if (process.argv.includes("--around-prop")) {
        const block = firstSite.solid;
        assert(block);
        for (const side of [-1, 1]) {
          const x = block.x + side * 1.5;
          const z = block.z;
          const walk = await fetch(base + "/step?slot=1", {
            method: "POST",
            body: JSON.stringify({ go: true, x, z }),
          });
          assert(walk.ok);
          const route = await walk.json();
          if (side === 1) assert(route.path.length >= 2);
          const samples = [];
          await page.waitForResponse(async (r) => {
            if (!r.url().includes("/step?") || !r.ok()) return false;
            const frame = await r.json();
            const leader = frame.party[0];
            samples.push(leader);
            return (
              !frame.path?.length &&
              Math.hypot(leader.x - x, leader.z - z) < 0.1 &&
              frame.nearby?.some((s) => s.id === firstSite.id)
            );
          });
          for (const at of samples)
            assert(
              Math.abs(at.x - block.x) >= block.w / 2 - 0.001 ||
                Math.abs(at.z - block.z) >= block.d / 2 - 0.001,
            );
          await shot(side === -1 ? "left" : "right");
          assert((await command("")).story.offer);
        }
        await page.keyboard.press("f");
      } else if (bracken) {
        await shot("near");
        await page.mouse.click(680, 330, { button: "right" });
      } else {
        const atOffer = async (r) => {
          if (!r.url().includes("/step?") || !r.ok()) return false;
          const f = await r.json();
          return (
            !f.path?.length && f.nearby?.some((s) => s.id === firstSite.id)
          );
        };
        if (phoneOffer) {
          const touch = await context.newCDPSession(page);
          await touch.send("Input.dispatchTouchEvent", {
            type: "touchStart",
            touchPoints: [{ x: 87, y: 682, id: 0 }],
          });
          try {
            await page.waitForResponse(atOffer, { timeout: 6000 });
          } finally {
            await touch.send("Input.dispatchTouchEvent", {
              type: "touchEnd",
              touchPoints: [],
            });
            await touch.detach();
          }
        } else {
          const route = await fetch(base + "/step?slot=1", {
            method: "POST",
            body: JSON.stringify({ go: true, x: firstSite.x, z: firstSite.z }),
          });
          assert(route.ok);
          await page.waitForResponse(atOffer);
        }
        if (phoneOffer) {
          await shot("close");
          await page.touchscreen.tap(246, 676);
        } else if (process.argv.includes("--vials")) {
          assert.equal(hero, "fenn");
          await shot("near");
          await page.mouse.click(604, 324, { button: "right" });
        } else await page.keyboard.press("f");
      }
      await shot("details");
      const council = (await command("")).council;
      assert.equal(council?.replies[0].id, "opening:" + hero);
      if (process.argv.includes("--offer-click")) {
        assert.equal(hero, "alden");
        await page.keyboard.press("1");
        await shot("after-number");
        const waiting = await command("");
        assert(waiting.story.offer, "Combat key accepted the quest");
        assert.equal(waiting.council?.replies[0].id, "opening:" + hero);
        await page.keyboard.press("Escape");
        await shot("postponed");
        const declined = await command("");
        assert(declined.story.offer && !declined.council);
        await page.keyboard.press("f");
        await shot("reopened");
        assert.equal(
          (await command("")).council?.replies[0].id,
          "opening:" + hero,
        );
        assert.equal(page.viewportSize().width, 940);
        await page.mouse.click(120, 468);
      } else if (phoneOffer) await page.touchscreen.tap(130, 627);
      else await page.keyboard.press("Enter");
      await shot("accepted");
      const accepted = await command("");
      const active = accepted.story;
      assert(!active.offer);
      if (sideOffer) {
        assert.notEqual(accepted.quest_hosts?.[firstSite.id], "offer");
        assert.equal(accepted.guidance, "@story");
      }
      assert.equal(active.completion_reward, first.story.completion_reward);
      if (process.argv.includes("--resident-reminder")) {
        const speaker =
          firstSite.prop === "npc" ? "use:" + firstSite.id : active.instructor;
        assert.equal("use:" + active.reminder_site, speaker);
        if (process.argv.includes("--speaker-map")) {
          await page.keyboard.press("j");
          await shot("speaker-journal");
          const at = await position();
          const heading = () =>
            page.screenshot({
              clip: {
                x: upright ? 80 : 215,
                y: upright ? 30 : 50,
                width: 115,
                height: 24,
              },
            });
          const title = await heading();
          if (upright) await page.touchscreen.tap(245, 850);
          else await page.mouse.click(780, 436);
          await shot("speaker-map");
          assert(
            !(await heading()).equals(title),
            "Journal still covers the map",
          );
          if (process.argv.includes("--nearby-map")) {
            const switchMap = () =>
              upright
                ? page.touchscreen.tap(360, 922)
                : page.mouse.click(1022, 356);
            const chart = () =>
              page.screenshot({
                clip: upright
                  ? { x: 80, y: 175, width: 540, height: 445 }
                  : { x: 220, y: 120, width: 590, height: 455 },
              });
            const region = await chart();
            await switchMap();
            await shot("nearby-map");
            assert(!(await chart()).equals(region), "Region view unchanged");
            assert.deepEqual(await position(), at);
            await switchMap();
            await shot("region-return");
            assert((await chart()).equals(region), "Region map did not return");
          }
          const viewed = await command("");
          assert.equal(viewed.guidance, "@story");
          assert.equal(viewed.story.reminder_site, active.reminder_site);
          assert.deepEqual(await position(), at);
          assert(!viewed.path?.length && !viewed.council);
          await page.keyboard.press("Escape");
          await shot("speaker-return");
        }
        const pin = "detour_" + hero;
        const trackGiver = process.argv.includes("--track-giver");
        if (trackGiver) {
          const before = await position();
          await page.keyboard.press("j");
          await page.waitForTimeout(450);
          if (upright) await page.touchscreen.tap(240, 300);
          else await page.mouse.click(350, 310);
          await shot("local-offer");
          if (upright) await page.touchscreen.tap(510, 1030);
          else await page.mouse.click(945, 580);
          await shot("local-tracked");
          assert.deepEqual(await position(), before);
          await page.keyboard.press("Escape");
        }
        const pinned = await command(trackGiver ? "" : "pin:" + pin);
        assert.equal(pinned.guidance, pin);
        if (trackGiver) {
          assert.equal(pinned.detour.status, "offer");
          assert(!pinned.path?.length && !pinned.council);
        }
        if (firstSite.prop === "npc")
          assert.equal(pinned.quest_hosts[firstSite.id], "active");
        else assert(!pinned.quest_hosts[firstSite.id]);
        if (process.argv.includes("--visit-giver")) {
          assert(trackGiver);
          await shot("giver-route");
          await page.keyboard.press("m");
          await shot("giver-map");
          await page.keyboard.press("Escape");
          await page.waitForTimeout(350);
          const host = first.world.sites.find(
            (s) => s.id === pinned.detour.host,
          );
          assert(host);
          const approachHost = async () => {
            const response = await fetch(base + "/step?slot=1", {
              method: "POST",
              body: JSON.stringify({ go: true, x: host.x, z: host.z }),
            });
            assert(response.ok);
            const arrival = await page.waitForResponse(async (r) => {
              if (!r.url().includes("/step?") || !r.ok()) return false;
              const f = await r.json();
              return (
                f.combat ||
                (!f.path?.length && f.nearby?.some((s) => s.id === host.id))
              );
            });
            return arrival.json();
          };
          let arrival = await approachHost();
          if (arrival.combat) {
            assert.equal("use:" + arrival.target, active.action);
            await shot("giver-interrupted");
            await page.keyboard.press("1");
            await page.waitForResponse(async (r) => {
              if (!r.url().includes("/step?") || !r.ok()) return false;
              const f = await r.json();
              return (
                !f.combat && f.story?.action && f.story.action !== active.action
              );
            });
            const clear = await command("");
            assert.equal(clear.detour.status, "offer");
            assert.equal(clear.guidance, pin);
            assert(!clear.path?.length);
            await shot("giver-clear");
            arrival = await approachHost();
          }
          assert(!arrival.combat && arrival.detour.status === "offer");
          await shot("giver-arrival");
          const atHost = await position();
          await page.keyboard.press("f");
          await shot("giver-offer");
          const speakerTitle = () =>
            page.screenshot({
              clip: { x: 142, y: 82, width: 240, height: 28 },
            });
          const title = await speakerTitle();
          const offered = await command("");
          assert.equal(offered.council?.errand?.status, "offer");
          assert.equal(offered.council.name, pinned.detour.speaker);
          await page.keyboard.press("Escape");
          await shot("giver-declined");
          const declined = await command("");
          assert(!(await speakerTitle()).equals(title));
          assert.equal(declined.detour.status, "offer");
          assert.equal(declined.guidance, pin);
          if (upright) await page.keyboard.press("f");
          else await page.mouse.click(122, 236);
          await shot("giver-reopened");
          if (!upright) assert((await speakerTitle()).equals(title));
          assert.deepEqual(
            (await command("")).council.replies,
            offered.council.replies,
          );
          await page.keyboard.press("Enter");
          await shot("giver-accepted");
          const accepted = await command("");
          assert.equal(accepted.detour.status, "active");
          assert.equal(accepted.guidance, pin);
          assert.equal(accepted.story.progress, arrival.story.progress);
          assert(!accepted.path?.length);
          assert.deepEqual(await position(), atHost);
          if (accepted.council) await page.keyboard.press("Escape");
          await shot("giver-objective");
          await page.keyboard.press("m");
          await shot("giver-search");
          const search = await command("");
          assert.deepEqual(search.detour, accepted.detour);
          assert.equal(search.guidance, pin);
          assert.deepEqual(await position(), atHost);
          assert(!search.path?.length);
          assert.deepEqual(errors, []);
          console.log("PASS", hero, offered.council.name);
          continue;
        }
        const site = first.world.sites.find((s) => "use:" + s.id === speaker);
        assert.equal(pinned.quest_hosts[site.id], "active");
        const response = await fetch(base + "/step?slot=1", {
          method: "POST",
          body: JSON.stringify({ go: true, x: site.x, z: site.z }),
        });
        assert(response.ok);
        await page.waitForResponse(async (r) => {
          if (!r.url().includes("/step?") || !r.ok()) return false;
          const f = await r.json();
          return !f.path?.length && f.nearby?.some((s) => s.id === site.id);
        });
        await page.keyboard.press("f");
        await shot("resident");
        const start = await command("");
        assert.equal(start.council?.reminder, "reminder:" + hero);
        const here = await position();
        if (upright) await page.touchscreen.tap(240, 1052);
        else if (hero === "fenn") await page.mouse.click(154, 626);
        else await page.keyboard.press("r");
        await shot("reminder");
        const repeat = await command("");
        assert.equal(repeat.council?.name, start.council.name);
        assert.equal(repeat.council?.question, active.objective);
        assert.equal(repeat.council?.errand.status, "active");
        assert.equal(repeat.guidance, pin);
        await page.keyboard.press("Escape");
        await shot("dismissed");
        assert.equal((await command("")).guidance, pin);
        await page.keyboard.press("f");
        await shot("reopened");
        assert.deepEqual(
          (await command("")).council.replies,
          start.council.replies,
        );
        await page.keyboard.press("r");
        await shot("review");
        await page.keyboard.press("Enter");
        await shot("tracking");
        const result = await command("");
        assert.equal(result.guidance, "@story");
        assert.equal(result.story.progress, active.progress);
        assert.deepEqual(await position(), here);
        assert(!result.council && !result.path?.length);
        assert.deepEqual(errors, []);
        console.log("PASS", hero, repeat.council.clue);
        continue;
      }
      if (process.argv.includes("--recap")) {
        const pin = "detour_" + hero;
        const pinned = await command("pin:" + pin);
        assert.equal(pinned.guidance, pin);
        assert.equal(pinned.quest_hosts[firstSite.id], "active");
        await shot("pinned");
        await page.keyboard.press("f");
        await shot("recap");
        const repeat = await command("");
        assert.equal(repeat.council?.errand.status, "active");
        assert.equal(repeat.council.question, active.objective);
        assert.ok(repeat.council.clue);
        assert.notEqual(repeat.council.clue, active.description);
        assert.equal(repeat.story.description, active.description);
        assert.equal(repeat.guidance, pin);
        await page.keyboard.press("Escape");
        await shot("dismissed");
        assert.equal((await command("")).guidance, pin);
        await page.reload();
        await page
          .locator("#arrival")
          .waitFor({ state: "detached", timeout: 90000 });
        await position();
        await shot("restored");
        await page.mouse.click(hero === "alden" ? 812 : 786, 350, {
          button: "right",
        });
        await shot("clicked");
        assert.equal(
          (await command("")).council?.replies[0].id,
          "recap:" + hero,
        );
        await page.keyboard.press("Enter");
        await shot("tracking");
        const tracked = await command("");
        assert.equal(tracked.guidance, "@story");
        assert.equal(tracked.story.action, active.action);
        assert.equal(tracked.story.progress, active.progress);
        assert(!tracked.council && !tracked.path?.length);
        assert.deepEqual(errors, []);
        console.log("PASS", hero, active.objective);
        continue;
      }
      if (process.argv.includes("--attack-range")) {
        const id = active.action.slice(4);
        const waitForFrame = async (matches) => {
          const response = await page.waitForResponse(
            async (r) =>
              r.url().includes("/step?") && r.ok() && matches(await r.json()),
          );
          return response.json();
        };
        const playSignal = async (goal, label) => {
          await page.keyboard.press("2");
          let frame = await waitForFrame((f) => f.trial?.manual);
          for (let i = 0; i < goal.length; i++) {
            const steps = (7 + Number(goal[i]) - frame.trial.needle) % 7;
            for (let j = 0; j < steps; j++) {
              const next = (frame.trial.needle + 1) % 7;
              await page.keyboard.press("3");
              frame = await waitForFrame((f) => f.trial?.needle === next);
            }
            await page.keyboard.press("1");
            if (i + 1 < goal.length) {
              frame = await waitForFrame((f) => f.trial?.count === i + 1);
              if (i === 0) await shot(label);
            }
          }
        };
        const walk = async ({ x, z }) => {
          const response = await fetch(base + "/step?slot=1", {
            method: "POST",
            body: JSON.stringify({ go: true, x, z }),
          });
          assert(response.ok);
        };
        await walk(first.world.sites.find((s) => s.id === id));
        const spotted = await waitForFrame((f) => {
          const foe = f.enemies.find((e) => e.id === id);
          const actor = f.party[0];
          return (
            f.scout_id === id &&
            Math.hypot(actor.x - foe.x, actor.z - foe.z) < 12
          );
        });
        await walk(spotted.party[0]);
        const ready = await waitForFrame(
          (f) => !f.path?.length && f.scout_id === id,
        );
        assert(!ready.combat);
        const tracker = process.argv.includes("--patrol-tracker");
        if (tracker) {
          await shot("patrol");
          await pressTracker();
        } else await page.keyboard.press("Tab");
        const selected = await waitForFrame((f) => f.focus?.scouting);
        assert.equal(selected.target, id);
        assert(selected.focus.distance > selected.focus.reach);
        await shot("selected");
        if (process.argv.includes("--patrol-journal")) {
          await page.keyboard.press("j");
          await shot("patrol-journal");
          await page.keyboard.press("Escape");
          await shot("return-to-patrol");
          const returned = await command("");
          assert.equal(returned.target, id);
          assert(returned.focus.scouting && !returned.path?.length);
          assert.deepEqual(await position(), [
            ready.party[0].x,
            ready.party[0].z,
          ]);
        }
        if (tracker) await pressTracker();
        else await page.keyboard.press("End");
        await shot("framed");
        const framed = await command("");
        assert.equal(framed.target, id);
        assert(framed.focus.scouting && !framed.combat && !framed.path?.length);
        assert.deepEqual(await position(), [
          ready.party[0].x,
          ready.party[0].z,
        ]);
        await page.keyboard.press("Enter");
        const engaging = waitForFrame((f) => f.focus?.auto_action);
        if (process.argv.includes("--map-contact")) {
          await page.keyboard.press("m");
          await shot("map-before-contact");
        }
        const contact = await engaging;
        const { distance, reach, auto_action, clear } = contact.focus;
        const ranged = reach > 3;
        assert(clear && distance <= reach && distance > reach - 1.5);
        assert.equal(auto_action, ranged ? "shot" : "strike");
        assert.equal(contact.target, id);
        await shot("contact");
        const later = await command("");
        const displacement = Math.hypot(
          later.party[0].x - contact.party[0].x,
          later.party[0].z - contact.party[0].z,
        );
        assert.equal(later.target, id);
        assert(!later.focus.closing);
        assert(displacement < 0.25);
        if (ranged) assert(later.focus.distance < distance);
        console.log(hero, auto_action, {
          reach,
          distance,
          later: later.focus.distance,
          displacement,
        });
        await shot("closing");
        if (process.argv.includes("--first-victory")) {
          const won = await waitForFrame(
            (f) =>
              !f.combat && f.story?.action && f.story.action !== active.action,
          );
          const note = won.story.notes.at(-1);
          assert.equal(note.title, active.objective);
          assert(won.message.includes(note.text));
          assert.equal(won.loot.length, 1);
          assert(!won.path?.length);
          const [drop] = won.loot;
          await shot("victory");
          if (!drop.near) {
            await page.keyboard.press("y");
            await waitForFrame((f) =>
              f.loot?.some((p) => p.id === drop.id && p.near),
            );
            await page.waitForTimeout(400);
          }
          await page.keyboard.press("Shift+y");
          const looted = await waitForFrame((f) => f.gold > won.gold);
          assert.equal(looted.gold, won.gold + drop.gold);
          assert(!looted.loot?.some((p) => p.id === drop.id));
          assert(looted.loot_receipt.includes("+" + drop.gold + " gold"));
          assert.equal(looted.story.action, won.story.action);
          assert.deepEqual(looted.story.notes.at(-1), note);
          await shot("pickup");
          await page.waitForTimeout(3400);
          await shot("next-step");
          if (process.argv.includes("--first-trial")) {
            const site = first.world.sites.find(
              (s) => "use:" + s.id === won.story.action,
            );
            assert(site);
            await page.keyboard.press("Home");
            await walk({ x: site.x - 1.25, z: site.z + 1.1 });
            await waitForFrame(
              (f) => !f.path?.length && f.nearby?.some((s) => s.id === site.id),
            );
            await shot("trial-site");
            await page.keyboard.press("h");
            await shot("trial-clean");
            await page.keyboard.press("h");
            assert(!(await command("")).trial);
            await page.keyboard.press("f");
            const started = await waitForFrame((f) => f.trial);
            const { start, goal, kind } = started.trial;
            await shot("trial");
            if (["push", "lamps", "trail", "pour"].includes(kind)) {
              const route = {
                rook: "2368",
                mira: "14",
                kest: "14112122334323",
                brin: "12321",
                vara: "41214341",
                sol: "21443411",
              }[hero];
              assert(route);
              if (kind === "push") assert(started.trial.cargo);
              let resumed = false;
              for (let i = 0; i < route.length; i++) {
                await page.keyboard.press(route[i]);
                if (i === route.length - 1) break;
                const moved = await waitForFrame(
                  (f) => f.trial?.count === i + 1,
                );
                if (
                  !resumed &&
                  (kind !== "push" ||
                    moved.trial.board.indexOf("*") !== start.indexOf("*"))
                ) {
                  await page.keyboard.press("Escape");
                  await waitForFrame((f) => !f.trial);
                  await page.keyboard.press("f");
                  await waitForFrame(
                    (f) => f.trial?.board === moved.trial.board,
                  );
                  await shot("moved");
                  resumed = true;
                }
              }
              assert(resumed);
            } else if (kind === "signal") {
              await playSignal(goal, "caught");
            } else {
              assert.equal(kind, "gears");
              assert.equal(started.gear_board, start);
              let board = start;
              let paused = false;
              for (let i = 0; i < goal.length; i++) {
                const turns = (4 + Number(goal[i]) - Number(board[i])) % 4;
                for (let j = 0; j < turns; j++) {
                  const digits = [...board];
                  for (let k = i; k < Math.min(i + 2, digits.length); k++) {
                    digits[k] = String((Number(digits[k]) + 1) % 4);
                  }
                  board = digits.join("");
                  await page.keyboard.press(String(i + 1));
                  await waitForFrame((f) => f.gear_board === board);
                  if (!paused && board !== goal) {
                    await page.keyboard.press("Escape");
                    const closed = await waitForFrame((f) => !f.trial);
                    assert.equal(closed.gear_board, board);
                    await shot("paused");
                    await page.keyboard.press("f");
                    await waitForFrame((f) => f.trial?.board === board);
                    paused = true;
                  }
                }
              }
              assert(paused);
            }
            const solved = await waitForFrame(
              (f) => !f.trial && f.story?.action !== won.story.action,
            );
            if (kind === "gears") assert.equal(solved.gear_board, goal);
            assert(!solved.path?.length);
            await shot("solved");
            console.log("Trial", site.id, start, goal, solved.story?.action);
            if (process.argv.includes("--second-trial")) {
              const clue = solved.story.notes.at(-1).text;
              assert(solved.story.description.startsWith(clue));
              assert(solved.message.includes(clue));
              await page.keyboard.press("j");
              await shot("second-journal");
              await page.keyboard.press("Escape");
              assert.deepEqual(await position(), [
                solved.party[0].x,
                solved.party[0].z,
              ]);
              const enemy = solved.story.action.slice(4);
              const post = first.world.sites.find((s) => s.id === enemy);
              assert(post);
              page.on("request", (req) => {
                if (!req.url().includes("/step?") || !req.postData()) return;
                const { target, action } = req.postDataJSON();
                if (target || action) console.log("Input", target, action);
              });
              await walk(post);
              const sight = await waitForFrame((f) => f.scout_id === enemy);
              await walk(sight.party[0]);
              await waitForFrame(
                (f) => !f.path?.length && f.scout_id === enemy,
              );
              if (tracker) {
                await shot("second-patrol");
                await pressTracker();
              } else await page.keyboard.press("Tab");
              const next = await waitForFrame((f) => f.target === enemy);
              if (tracker) {
                assert(next.focus.scouting && !next.combat);
                await shot("second-selected");
                await pressTracker();
                await shot("second-framed");
                assert.deepEqual(await position(), [
                  next.party[0].x,
                  next.party[0].z,
                ]);
              }
              await page.keyboard.press("Enter");
              await waitForFrame((f) => f.combat && f.target === enemy).catch(
                async (error) => {
                  const missed = await command("");
                  console.log(
                    "Approach failed",
                    missed.target,
                    missed.focus,
                    missed.message,
                  );
                  await shot("approach-failure");
                  throw error;
                },
              );
              await shot("second-fight");
              const clear = await waitForFrame(
                (f) =>
                  !f.combat &&
                  f.story?.action?.startsWith("use:") &&
                  f.story.action !== solved.story.action,
              );
              assert.equal(
                clear.story.notes.at(-1).title,
                solved.story.objective,
              );
              assert.equal(clear.loot.length, 1);
              assert(!clear.path?.length);
              await shot("second-victory");
              const lab = first.world.sites.find(
                (s) => "use:" + s.id === clear.story.action,
              );
              assert(lab);
              await walk({ x: lab.x - 1.25, z: lab.z + 1.1 });
              await waitForFrame(
                (f) =>
                  !f.path?.length && f.nearby?.some((s) => s.id === lab.id),
              );
              const pouring = hero === "fenn" || hero === "rook";
              await shot(pouring ? "pour-site" : "second-site");
              await page.keyboard.press("f");
              const opened = await waitForFrame((f) => f.trial);
              const puzzle = opened.trial;
              assert.equal(puzzle.mastery, 5);
              await shot(pouring ? "pour" : "second-trial");
              if (puzzle.kind === "signal") {
                await playSignal(puzzle.goal, "second-caught");
              } else {
                const moves = {
                  fenn: "145",
                  rook: "1454145",
                  mira: "222344432222334143",
                  oren: "3321122323334441221",
                  brin: "1112234",
                  vara: "3469",
                  sol: "24678",
                }[hero];
                assert(moves);
                for (let i = 0; i < moves.length; i++) {
                  await page.keyboard.press(moves[i]);
                  if (i + 1 < moves.length)
                    await waitForFrame((f) => f.trial?.count === i + 1);
                }
              }
              const result = await waitForFrame(
                (f) =>
                  !f.trial &&
                  f.story?.action &&
                  f.story.action !== clear.story.action,
              );
              assert(!result.path?.length);
              assert(result.message.includes(result.story.notes.at(-1).text));
              assert(
                result.message.includes("+" + puzzle.mastery + " mastery"),
              );
              await shot("turn-in-clue");
              console.log("Return", result.story.action, result.message);
              if (process.argv.includes("--review-council")) {
                const host = first.world.sites.find(
                  (s) => "use:" + s.id === result.story.action,
                );
                assert(host);
                await walk({ x: host.x - 1.25, z: host.z + 1.1 });
                await waitForFrame(
                  (f) =>
                    !f.path?.length && f.nearby?.some((s) => s.id === host.id),
                );
                await page.keyboard.press("f");
                const meeting = await waitForFrame(
                  (f) => f.council?.hero_id === hero,
                );
                const { name, clue, question } = meeting.council;
                await shot("council");
                await page.keyboard.press("Escape");
                const left = await waitForFrame((f) => !f.council);
                assert(!left.path?.length);
                assert.equal(
                  left.story.notes.length,
                  result.story.notes.length + 1,
                );
                const entry = left.story.notes.at(-1);
                assert(
                  entry.text.includes(name + " · " + clue + "\n" + question),
                );
                await page.keyboard.press("j");
                await shot("council-task");
                if (process.argv.includes("--narrow-trial")) {
                  await page.mouse.click(523, 216);
                  await shot("council-history");
                }
                await page.keyboard.press("Escape");
                const reviewed = await command("");
                assert.equal(reviewed.story.action, left.story.action);
                assert.deepEqual(reviewed.story.notes, left.story.notes);
                assert(!reviewed.path?.length && !reviewed.council);
              }
            }
          }
          console.log(
            "Next",
            won.story.objective,
            drop.near,
            looted.loot_receipt,
          );
        }
        assert.deepEqual(errors, []);
        console.log("PASS", hero, active.objective);
        continue;
      }
      if (process.argv.includes("--fight-prompt")) {
        const enemy = first.world.sites.find(
          (s) => "use:" + s.id === active.action,
        );
        const inspect = process.argv.includes("--inspect-hatchling");
        const surgeContact = process.argv.includes("--surge-contact");
        const offset = inspect ? 2.65 : 0;
        const angle = Math.atan2(firstSite.z - enemy.z, firstSite.x - enemy.x);
        const walk = async (
          x = enemy.x + offset * Math.cos(angle),
          z = enemy.z + offset * Math.sin(angle),
        ) => {
          const r = await fetch(base + "/step?slot=1", {
            method: "POST",
            body: JSON.stringify({ go: true, x, z }),
          });
          assert(r.ok);
        };
        let observed = Infinity;
        let lastWalk = 0;
        const reached = page.waitForResponse(
          async (response) => {
            if (!response.url().includes("/step?") || !response.ok())
              return false;
            const f = await response.json();
            const hero = f.party[0];
            const gap = Math.hypot(hero.x - enemy.x, hero.z - enemy.z);
            if (Math.floor(gap) < observed) {
              observed = Math.floor(gap);
              console.log("Distance", observed, f.combat, f.story.objective);
            }
            if (surgeContact) {
              return f.enemies.some(
                (e) => e.id === enemy.id && e.opener_travel > 0,
              );
            }
            if (f.combat && gap < (inspect ? 2.85 : 1.8)) return true;
            if (f.combat && Date.now() - lastWalk > 400) {
              lastWalk = Date.now();
              await walk();
            }
            return false;
          },
          { timeout: 30000 },
        );
        await walk();
        const encounter = await (await reached).json();
        if (surgeContact) {
          const foe = (f) => f.enemies.find((e) => e.id === enemy.id);
          const { x, z, aoe_x, aoe_z } = foe(encounter);
          const scale = 0.85 / Math.hypot(x - aoe_x, z - aoe_z);
          const approach = [
            aoe_x + (x - aoe_x) * scale,
            aoe_z + (z - aoe_z) * scale,
          ];
          const impact = page.waitForResponse(async (r) => {
            if (!r.url().includes("/step?") || !r.ok()) return false;
            const f = await r.json();
            return f.events?.some(
              (e) => e.kind === "rupture" && e.actor === enemy.id,
            );
          });
          await walk(...approach);
          await page.keyboard.press("End");
          await page.keyboard.press("z");
          await shot("approach");
          const after = await (await impact).json();
          const actor = after.party[0];
          const gap = Math.hypot(
            actor.x - foe(after).x,
            actor.z - foe(after).z,
          );
          console.log("Contact gap", gap);
          await page.waitForTimeout(170);
          await page.screenshot({ path: join(dir, "impact.png") });
          assert(
            Math.hypot(actor.x - approach[0], actor.z - approach[1]) < 0.01,
          );
          assert(gap > 0.849 && gap < 0.851);
          const damage = encounter.party[0].hp - actor.hp;
          assert(damage > 0);
          assert.equal(
            after.message,
            `${foe(encounter).cast} • ${damage} damage`,
          );
          assert.deepEqual(errors, []);
          continue;
        }
        if (inspect) {
          assert(encounter.enemies.some((e) => e.variant === "hatchling"));
          await page.keyboard.press("End");
          await page.keyboard.press("z");
          await page.keyboard.press("h");
          await page.waitForTimeout(520);
          await page.mouse.move(550, 295);
          await page.mouse.down();
          await page.mouse.move(835, 284, { steps: 8 });
          await page.mouse.up();
          await page.waitForTimeout(170);
          await page.screenshot({ path: join(dir, "hatchling.png") });
          await page.mouse.down();
          await page.mouse.move(675, 324, { steps: 7 });
          await page.mouse.up();
          await page.waitForTimeout(200);
          await page.screenshot({ path: join(dir, "profile.png") });
          await page.mouse.down();
          await page.mouse.move(387, 292, { steps: 9 });
          await page.mouse.up();
          await page.waitForTimeout(170);
          await page.screenshot({ path: join(dir, "jaw.png") });
          await page.keyboard.press("h");
        }
        await shot("fight");
        assert.equal(encounter.story.action, active.action);
        assert(encounter.available.includes(enemy.id));
        assert(!encounter.nearby?.some((o) => o.id === enemy.id));
        assert.deepEqual(errors, []);
        console.log("PASS", hero, active.objective);
        continue;
      }
      await page.keyboard.press("j");
      await shot("journal");
      if (hero === "rook" && !analog) {
        await page.mouse.click(724, 486);
        await shot("homeland");
        await page.mouse.click(724, 286);
        await shot("back");
        const restored = await command("");
        assert.equal(restored.story.action, active.action);
        assert.equal(restored.story.progress, active.progress);
      }
      assert.deepEqual(errors, []);
      console.log("PASS", hero, active.completion_reward);
      continue;
    }
    if (returning) {
      assert(first.fellow.returning && first.fellow.result);
      const start = first.fellow.guide;
      let last = start;
      let count = 0;
      let steppedAside = false;
      const home = first.party[0];
      for (let i = 0; i < 50; i++) {
        const { fellow } = await command("");
        assert(!fellow.active && fellow.result === first.fellow.result);
        await page.screenshot({ path: join(dir, "home-" + i + ".png") });
        if (occupied && !steppedAside) {
          const { x, z } = fellow.guide;
          const gap = Math.hypot(x - home.x, z - home.z);
          assert(gap >= 1.09);
          if (gap < 1.3 && Math.hypot(x - last.x, z - last.z) < 0.001) {
            await page.waitForTimeout(900);
            await page.screenshot({ path: join(dir, "waiting.png") });
            assert.deepEqual((await command("")).fellow.guide, fellow.guide);
            const move = await fetch(base + "/step?slot=1", {
              method: "POST",
              body: JSON.stringify({ go: true, x: home.x, z: home.z + 1.65 }),
            });
            assert(move.ok);
            steppedAside = true;
          }
        }
        last = fellow.guide;
        console.log(i, last.x, last.z, Boolean(fellow.returning));
        if (!fellow.returning) break;
        count++;
        await page.waitForTimeout(80);
      }
      assert(count > 1 && count < 50);
      if (occupied) {
        assert(steppedAside);
        assert(Math.hypot(last.x - home.x, last.z - home.z) < 0.001);
      }
      assert(Math.hypot(last.x - start.x, last.z - start.z) > 1);
      await page.waitForTimeout(330);
      await page.screenshot({ path: join(dir, "stopping.png") });
      await page.waitForTimeout(900);
      assert.deepEqual((await command("")).fellow.guide, last);
      await page.screenshot({ path: join(dir, "home.png") });
      assert.deepEqual(errors, []);
      continue;
    }
    if (process.argv.includes("--guide")) {
      const shot = async (name) => {
        await page.waitForTimeout(550);
        await page.screenshot({ path: join(dir, name + ".png") });
      };
      const { guide, visit } = first.fellow;
      const move = await fetch(base + "/step?slot=1", {
        method: "POST",
        body: JSON.stringify({ go: true, x: guide.x, z: guide.z }),
      });
      assert(move.ok);
      const arrived = await page.waitForResponse(
        async (r) => {
          if (!r.ok() || !r.url().includes("/step?")) return false;
          const f = await r.json();
          return !f.path?.length && f.nearby?.[0]?.id === visit;
        },
        { timeout: 30000 },
      );
      const arrival = await arrived.json();
      assert(!arrival.council);
      const at = arrival.party[arrival.leader];
      assert(Math.hypot(at.x - guide.x, at.z - guide.z) >= 1.2);
      await shot("nearby");
      await page.keyboard.press("f");
      await shot("talk");
      if (veteranGuide) {
        const offer = await command("");
        assert.match(offer.council.reward, /Training · /);
      }
      await page.keyboard.press("1");
      await shot("preview");
      assert(!(await command("")).fellow.active);
      const dismissed = page.waitForResponse(
        (r) =>
          r.ok() &&
          r.url().includes("/step?") &&
          r.request().postDataJSON()?.action ===
            "reply:aid:" + hero + ":decline",
        { timeout: 5000 },
      );
      await page.keyboard.press("Escape");
      const closed = await (await dismissed).json();
      assert(!closed.council && !closed.fellow.active);
      await shot("declined");
      const stale = await command("reply:aid:" + hero + ":0");
      assert(!stale.council && !stale.fellow.active);
      await page.keyboard.press("f");
      await page.waitForTimeout(600);
      await page.keyboard.press("2");
      await shot("second");
      await page.keyboard.press("Enter");
      await shot("confirmed");
      const accepted = await command("");
      assert(accepted.fellow.active);
      if (veteranGuide) {
        assert.match(accepted.fellow.reward, /Training · /);
        const held = await command("story:pause");
        assert(held.fellow.paused);
        await page.keyboard.press("j");
        await page.waitForTimeout(550);
        await page.mouse.click(342, 401);
        await shot("paused-journal");
        await page.mouse.move(889, 457);
        await page.mouse.wheel(0, 520);
        await shot("paused-reward");
        console.log("PASS · guide training before acceptance and on the route");
        continue;
      }
      if (visitParty) {
        assert.equal(accepted.visiting, hero);
        assert.equal(accepted.party.length, 3);
      }
      if (process.argv.includes("--escort")) {
        const start = accepted.fellow.guide;
        if (process.argv.includes("--delayed")) {
          const gap = process.argv.includes("--long-gap") ? 10 : 5;
          let last = -Infinity;
          let report = -1;
          const samples = new Set();
          await page.route("**/step?*", async (route) => {
            const response = await route.fetch();
            const state = await response.json();
            const now = performance.now();
            if (now - last >= (report === 10 ? gap * 100 : 90)) {
              report = report === 10 ? 10 + gap : Math.min(report + 1, 25);
              last = now;
            }
            const guide = state.fellow.guide;
            guide.x = start.x + (5 - Math.abs(report - 10)) * 0.485;
            guide.z = start.z;
            samples.add(report);
            await route.fulfill({ response, json: state });
          });
          await position();
          while (!samples.has(10)) await position();
          await page.waitForTimeout(gap * 100 - 200);
          for (let n = 0; n < 15; n++) {
            await page.screenshot({ path: join(dir, "delay" + n + ".png") });
            await page.waitForTimeout(50);
          }
          while (!samples.has(25)) await position();
          await shot("settled");
          await page.unrouteAll({ behavior: "wait" });
          console.log(hero, "guide reports", [...samples]);
          assert(samples.has(10) && samples.has(10 + gap) && samples.has(25));
          assert.deepEqual(errors, []);
          continue;
        }
        const reverse = process.argv.includes("--reverse");
        if (reverse || process.argv.includes("--bend")) {
          const points = [start];
          for (const key of reverse ? ["w", "e", "q"] : ["w", "e"]) {
            await page.keyboard.down(key);
            try {
              for (let i = 0; i < (key === "q" ? 12 : 6); i++) {
                await page.waitForTimeout(key === "q" ? 75 : 125);
                await page.screenshot({ path: join(dir, key + i + ".png") });
              }
              points.push((await command("")).fellow.guide);
            } finally {
              await page.keyboard.up(key);
            }
          }
          await shot("landed");
          const stopped = (await command("")).fellow.guide;
          await shot("waiting");
          const waiting = (await command("")).fellow.guide;
          console.log(
            hero,
            "bend",
            [...points, stopped, waiting].map(({ x, z }) => [x, z]),
          );
          const [a, b, c] = points;
          const area = (b.x - a.x) * (c.z - b.z) - (b.z - a.z) * (c.x - b.x);
          assert(Math.abs(area) > 1);
          if (reverse) {
            const d = points[3];
            const dot = (c.x - b.x) * (d.x - c.x) + (c.z - b.z) * (d.z - c.z);
            assert(dot < -1, "escort did not reverse direction");
          }
          assert(
            Math.hypot(stopped.x - waiting.x, stopped.z - waiting.z) < 0.05,
          );
          assert.deepEqual(errors, []);
          continue;
        }
        const goal = process.argv.includes("--pause-guide")
          ? { x: start.x + 5, z: start.z + 5 }
          : first.party[0];
        const walkBack = await fetch(base + "/step?slot=1", {
          method: "POST",
          body: JSON.stringify({ go: true, x: goal.x, z: goal.z }),
        });
        assert(walkBack.ok);
        let farthest = 0;
        for (let i = 0; i < 12; i++) {
          await page.waitForTimeout(110);
          const state = await command("");
          const { x, z } = state.fellow.guide;
          farthest = Math.max(farthest, Math.hypot(start.x - x, start.z - z));
          await page.screenshot({ path: join(dir, "follow-" + i + ".png") });
        }
        await shot("stopped");
        console.log(hero, "escort travelled", farthest);
        assert(farthest > 1);
        if (process.argv.includes("--pause-guide")) {
          await page.waitForTimeout(950);
          const paused = await command("story:pause");
          assert(paused.fellow.paused);
          const parked = paused.fellow.guide;
          assert(Math.hypot(parked.x - start.x, parked.z - start.z) > 3);
          await shot("parked");
          const waiting = await command("");
          assert.deepEqual(waiting.fellow.guide, parked);
          assert(waiting.nearby?.some((choice) => choice.id === visit));
          if (fromCamp) {
            const camp = await command("story:leave");
            assert(!camp.visiting && camp.party.length === 3);
            await page.waitForTimeout(2500);
            await page.reload();
            await page
              .locator("#arrival")
              .waitFor({ state: "detached", timeout: 90000 });
            await position();
            const back = await travelFromCamp("parked");
            assert(back.fellow.paused);
            assert.deepEqual(back.fellow.guide, parked);
            assert.equal(
              back.quests.find((q) => q.id === back.guidance).action,
              "use:" + visit,
            );
            const spawn = back.party[back.leader];
            const walk = await fetch(base + "/step?slot=1", {
              method: "POST",
              body: JSON.stringify({ go: true, x: spawn.x - 5, z: spawn.z }),
            });
            assert(walk.ok);
            const distant = await page.waitForResponse(
              async (r) => {
                if (!r.ok() || !r.url().includes("/step?")) return false;
                const f = await r.json();
                return (
                  !f.path?.length &&
                  !f.nearby?.some((choice) => choice.id === visit)
                );
              },
              { timeout: 30000 },
            );
            const away = await distant.json();
            assert.deepEqual(away.fellow.guide, parked);
            const leader = away.party[away.leader];
            await shot("parked-bearing");
            const distance = (p) =>
              Math.ceil(Math.hypot(p.x - leader.x, p.z - leader.z));
            console.log("Home", distance(start), "parked", distance(parked));
            assert.notEqual(distance(start), distance(parked));
            if (process.argv.includes("--guide-click")) {
              assert.equal(hero, "alden");
              await page.mouse.click(1068, 278);
              await shot("parked-click");
              const clicked = await command("");
              assert(!clicked.path?.length && !clicked.council);
              assert.deepEqual(clicked.fellow.guide, parked);
              assert.equal(clicked.party[clicked.leader].x, leader.x);
              assert.equal(clicked.party[clicked.leader].z, leader.z);
            }
            await page.keyboard.press("j");
            await shot("parked-journal");
            await page.keyboard.press("Escape");
            await page.waitForTimeout(400);
            await page.keyboard.press("m");
            await shot("parked-map");
            await page.keyboard.press("Escape");
            await page.waitForTimeout(450);
            const approach = await fetch(base + "/step?slot=1", {
              method: "POST",
              body: JSON.stringify({ go: true, x: parked.x, z: parked.z }),
            });
            assert(approach.ok);
            await page.waitForResponse(
              async (r) => {
                if (!r.ok() || !r.url().includes("/step?")) return false;
                const f = await r.json();
                return (
                  !f.path?.length &&
                  f.nearby?.some((choice) => choice.id === visit)
                );
              },
              { timeout: 30000 },
            );
            await shot("parked-nearby");
            await page.waitForTimeout(1650);
            const settled = await command("");
            assert.deepEqual(settled.fellow.guide, parked);
            assert(settled.nearby.some((choice) => choice.id === visit));
            await shot("parked-clearance");
          }
          const guideResponse = (action) =>
            page.waitForResponse(
              (r) =>
                r.ok() &&
                r.url().includes("/step?") &&
                r.request().postDataJSON()?.action === action,
              { timeout: 8000 },
            );
          const contact = guideResponse("use:" + visit);
          if (fromCamp && process.argv.includes("--guide-click"))
            await page.keyboard.press("f");
          else if (fromCamp) await page.mouse.click(132, 382);
          else if (hero === "alden") await page.mouse.click(560, 340);
          else await page.keyboard.press("f");
          const meeting = await (await contact).json();
          assert(meeting.council);
          assert(meeting.fellow.paused);
          assert.deepEqual(meeting.fellow.guide, parked);
          await shot("resume-offer");
          const reply = guideResponse("reply:aid:resume:" + hero);
          await page.keyboard.press("1");
          const resumed = await (await reply).json();
          assert(resumed.fellow.active);
          const step = Math.hypot(
            resumed.fellow.guide.x - parked.x,
            resumed.fellow.guide.z - parked.z,
          );
          assert(step <= 4.85 * resumed.step_limit + 0.001);
          console.log("Resumed escort first step", step);
          await shot("rejoined");
          if (fromCamp) {
            assert.deepEqual(errors, []);
            continue;
          }
        }
      }
      if (fromCamp) {
        const camp = await command("story:leave");
        assert(!camp.visiting && camp.party.length === 3);
        await page.waitForTimeout(2500);
        const back = await travelFromCamp("resume");
        assert(back.fellow.paused);
        assert.equal(
          back.quests.find((q) => q.id === back.guidance).action,
          "use:" + back.fellow.visit,
        );
      }
      assert.deepEqual(errors, []);
      console.log(hero, "guide journey accepted only on confirmation");
      continue;
    }
    const profileView = async () => {
      await page.mouse.move(820, 356);
      await page.mouse.down();
      await page.mouse.move(558, 277, { steps: 10 });
    };
    if (process.argv.includes("--gait")) {
      if (!process.argv.includes("--hud")) await page.keyboard.press("h");
      const playing = process.argv.includes("--play-view");
      if (!playing) await page.keyboard.press("z");
      await page.waitForTimeout(1000);
      const rear = playing || process.argv.includes("--rear-view");
      if (process.argv.includes("--front-view")) {
        assert(!rear);
        await page.mouse.move(940, 356);
        await page.mouse.down();
        await page.mouse.move(416, 277, { steps: 20 });
      } else if (!rear) await profileView();
      const record = process.argv.includes("--realtime");
      const realtime = record || process.argv.includes("--frame-times");
      const timeline = [];
      let recordingStart;
      if (realtime) {
        await page.evaluate((record) => {
          const started = performance.now();
          const frames = [];
          let handle;
          const tick = (time) => {
            frames.push(Math.round(time - started));
            handle = requestAnimationFrame(tick);
          };
          handle = requestAnimationFrame(tick);
          if (!record) {
            window.finishGait = () => {
              cancelAnimationFrame(handle);
              return { frames };
            };
            return;
          }
          const stream = document.querySelector("canvas").captureStream(30);
          const recorder = new MediaRecorder(stream, {
            mimeType: "video/webm;codecs=vp8",
            videoBitsPerSecond: 6000000,
          });
          const chunks = [];
          recorder.ondataavailable = (event) => chunks.push(event.data);
          window.finishGait = () =>
            new Promise((resolve, reject) => {
              recorder.onstop = () => {
                stream.getTracks().forEach((track) => track.stop());
                const reader = new FileReader();
                reader.onload = () =>
                  resolve({ video: reader.result.split(",")[1], frames });
                reader.onerror = () => reject(reader.error);
                reader.readAsDataURL(new Blob(chunks));
              };
              cancelAnimationFrame(handle);
              recorder.stop();
            });
          recorder.start();
        }, record);
        recordingStart = performance.now();
        if (process.argv.includes("--delayed-start"))
          await page.waitForTimeout(2200);
      }
      const capture = async (label, times) => {
        if (realtime) {
          timeline.push([
            label,
            Math.round(performance.now() - recordingStart),
          ]);
          await page.waitForTimeout(times.at(-1));
          return;
        }
        const start = performance.now();
        const marks = [];
        for (const t of times) {
          await page.waitForTimeout(Math.max(0, t - performance.now() + start));
          marks.push(Math.round(performance.now() - start));
          await page.screenshot({
            path: join(dir, label + "-" + t + ".jpg"),
            quality: 92,
          });
        }
        console.log(hero, label, marks.join(" "));
      };
      const contact = process.argv.includes("--contact");
      const wallStop = process.argv.includes("--wall-stop");
      if (contact) {
        assert(!wallStop && !rear && !process.argv.includes("--front-view"));
        const [x, z] = await position();
        await page.keyboard.down("w");
        let pivot;
        try {
          await capture("approach", [370, 530]);
          pivot = await position();
        } finally {
          await page.keyboard.up("w");
        }
        await page.keyboard.down("s");
        try {
          await capture("reversal", [0, 75, 150, 225, 320, 450, 620]);
        } finally {
          await page.keyboard.up("s");
        }
        await page.waitForTimeout(650);
        const [u, v] = await position();
        const [a, b] = pivot;
        const forward = Math.hypot(a - x, b - z);
        assert(forward > 0.5, hero + " failed to approach");
        assert(
          (u - a) * (a - x) + (v - b) * (b - z) < -0.3 * forward,
          hero + " failed to reverse directly",
        );
      }
      const origin = await position();
      const arc = contact
        ? [45, 140, 245, 350, 420, 490, 545, 600, 650, 720, 800, 1050]
        : [45, 140, 245, 350, 490, 650, 800, 1050];
      if (!wallStop) {
        await page.keyboard.press("Space");
        await capture("standing", arc);
        assert.deepEqual(await position(), origin);
      }
      await page.keyboard.down("Shift");
      await page.keyboard.down("w");
      try {
        if (wallStop) await page.waitForTimeout(1040);
        else await capture("walk", [340, 480, 620, 760, 900, 1040]);
        await page.keyboard.up("Shift");
        if (wallStop) await page.waitForTimeout(700);
        else await capture("run", [260, 370, 480, 590, 700]);
        if (process.argv.includes("--run-through")) {
          await capture("running", arc);
        } else {
          await page.keyboard.press("Space");
          await capture("moving", wallStop ? [650, 800, 1050] : arc);
        }
      } finally {
        await page.keyboard.up("w");
        await page.keyboard.up("Shift");
      }
      await capture("stop", [150, 620]);
      const end = await position();
      assert(Math.hypot(end[0] - origin[0], end[1] - origin[1]) > 1);
      await page.keyboard.down("s");
      try {
        await capture("reverse", wallStop ? [320, 710] : [320, 450, 580, 710]);
      } finally {
        await page.keyboard.up("s");
        if (!rear) await page.mouse.up();
      }
      const back = await position();
      assert(Math.hypot(end[0] - back[0], end[1] - back[1]) > 0.3);
      assert.deepEqual(errors, []);
      if (realtime) {
        await capture("rest", [500]);
        const { video, frames } = await page.evaluate(() =>
          window.finishGait(),
        );
        assert((!record || video.length > 0) && frames.length > 1);
        const stalls = frames.filter((time, i) => time - frames[i - 1] > 50);
        writeFileSync(
          join(dir, "gait.json"),
          JSON.stringify({ hero, timeline, frames, origin, end, back }),
        );
        if (record)
          writeFileSync(join(dir, "gait.webm"), Buffer.from(video, "base64"));
        console.log(
          hero,
          JSON.stringify({ origin, end, back, timeline, stalls }),
        );
      }
      console.log("PASS", hero, "gait");
      continue;
    }
    if (process.argv.includes("--backpedal")) {
      await page.keyboard.press("h");
      await page.keyboard.press("z");
      await page.waitForTimeout(1200);
      const [x, z] = await position();
      await profileView();
      await page.keyboard.down("s");
      try {
        await page.waitForTimeout(370);
        for (let frame = 0; frame < 8; frame++)
          await page.screenshot({ path: join(dir, "back-" + frame + ".png") });
      } finally {
        await page.keyboard.up("s");
        await page.mouse.up();
      }
      const [a, b] = await position();
      assert(Math.hypot(a - x, b - z) > 0.5);
      assert.deepEqual(errors, []);
      console.log("PASS", hero, "backpedal");
      continue;
    }
    if (process.argv.includes("--switchback")) {
      const side = process.argv.includes("--side-view");
      if (side) {
        await page.keyboard.press("h");
        await page.keyboard.press("z");
        await page.waitForTimeout(1000);
        await profileView();
      }
      let packets = 0;
      await page.route("**/step?*", async (route) => {
        const response = await route.fetch();
        if (++packets % 2 === 0) await page.waitForTimeout(60);
        await route.fulfill({ response });
      });
      const start = await position();
      await page.keyboard.down("q");
      await page.waitForTimeout(580);
      const pivot = await position();
      await page.keyboard.up("q");
      await page.keyboard.down("e");
      try {
        const begin = performance.now();
        for (const t of [0, 120, 240, 360, 480, 600]) {
          await page.waitForTimeout(Math.max(0, begin + t - performance.now()));
          await page.screenshot({ path: join(dir, "turn-" + t + ".jpg") });
        }
      } finally {
        await page.keyboard.up("e");
        if (side) await page.mouse.up();
      }
      await page.waitForTimeout(750);
      const end = await position();
      assert.deepEqual(await position(), end);
      await page.unrouteAll({ behavior: "wait" });
      const dot =
        (pivot[0] - start[0]) * (end[0] - pivot[0]) +
        (pivot[1] - start[1]) * (end[1] - pivot[1]);
      assert(dot < -0.5 && packets >= 6, "Expected opposite strafes");
      await page.screenshot({ path: join(dir, "settled.jpg") });
      assert.deepEqual(errors, []);
      console.log("PASS", hero, packets, start, pivot, end);
      continue;
    }
    if (process.argv.includes("--brake")) {
      await page.keyboard.press("h");
      await page.keyboard.press("z");
      await page.waitForTimeout(1200);
      for (const key of ["s", "e", "q"]) {
        const [x, z] = await position();
        await page.keyboard.down(key);
        try {
          await page.waitForTimeout(490);
          await page.screenshot({ path: join(dir, key + "-moving.png") });
          await position();
        } finally {
          await page.keyboard.up(key);
        }
        await page.waitForTimeout(900);
        const [a, b] = await position();
        await page.screenshot({ path: join(dir, key + "-stopped.png") });
        const distance = Math.hypot(a - x, b - z);
        console.log(hero, key, "travel", distance);
        assert(distance > 0.15);
        assert.deepEqual(await position(), [a, b]);
      }
      assert.deepEqual(errors, []);
      continue;
    }
    if (jump) {
      const shot = (name) =>
        page.screenshot({ path: join(dir, name + ".png") });
      await page.waitForTimeout(850);
      if (process.argv.includes("--trail")) await shot("approach");
      await page.keyboard.press("z");
      await page.waitForTimeout(850);
      const front = process.argv.includes("--front-view");
      if (front || process.argv.includes("--profile-view")) {
        if (front) {
          await page.mouse.move(940, 360);
          await page.mouse.down();
          await page.mouse.move(505, 292, { steps: 16 });
        } else await profileView();
        await page.mouse.up();
        await page.waitForTimeout(400);
      }
      await shot("ground");
      const start = await position();
      await page.keyboard.press("Space");
      if (process.argv.includes("--jump-turn")) {
        const times = [];
        const launched = performance.now();
        await page.keyboard.down("a");
        try {
          while (performance.now() - launched < 940) {
            times.push(Math.round(performance.now() - launched));
            await page.screenshot({
              path: join(dir, "pivot-" + times.length + ".jpg"),
              clip: { x: 420, y: 80, width: 440, height: 540 },
              quality: 92,
            });
          }
        } finally {
          await page.keyboard.up("a");
        }
        assert(times.length >= 5);
        console.log(hero, "standing turn samples ms", times.join(" "));
      } else if (process.argv.includes("--arc")) {
        for (let frame = 0; frame < 12; frame++) {
          await shot("arc-" + frame);
          await page.waitForTimeout(16);
        }
      } else {
        await page.waitForTimeout(300);
        await shot("airborne");
      }
      await page.waitForTimeout(850);
      await shot("land");
      assert.deepEqual(await position(), start);
      if (process.argv.includes("--trail")) {
        await page.keyboard.press("h");
        await page.waitForTimeout(1300);
        await shot("clean");
        const launched = performance.now();
        await page.keyboard.press("Space");
        for (const [name, ms] of [
          ["takeoff", 145],
          ["touchdown", 790],
          ["settling", 970],
        ]) {
          await page.waitForTimeout(
            Math.max(0, launched + ms - performance.now()),
          );
          await shot(name);
        }
        await page.waitForTimeout(1250);
        await shot("clear");
        await page.keyboard.press("h");
        assert.deepEqual(await position(), start);
      }
      const lookBack = front && process.argv.includes("--look-back");
      await page.keyboard.down("w");
      try {
        if (lookBack) {
          await page.mouse.move(505, 292);
          await page.mouse.down();
          await page.mouse.move(1028, 292, { steps: 8 });
        }
        await page.waitForTimeout(250);
        await page.keyboard.press("Space");
        if (front) {
          const startJump = performance.now();
          const times = [];
          let steering = false;
          try {
            while (performance.now() - startJump < 1100) {
              const elapsed = performance.now() - startJump;
              if (!steering && elapsed >= 340) {
                await page.keyboard.down("q");
                steering = true;
              }
              await page.screenshot({
                path: join(dir, "moving-" + times.length + ".jpg"),
                clip: { x: 420, y: 80, width: 440, height: 480 },
                quality: 92,
              });
              times.push(Math.round(elapsed));
            }
          } finally {
            if (steering) await page.keyboard.up("q");
          }
          assert(steering && times.length >= 6);
          console.log(hero, "moving samples ms", times.join(" "));
        } else {
          await page.waitForTimeout(320);
          await shot("leap");
        }
        if (!front && process.argv.includes("--arc")) {
          await page.keyboard.down("q");
          await page.waitForTimeout(140);
          await shot("steer");
          await page.keyboard.up("q");
        }
      } finally {
        await page.keyboard.up("w");
        if (lookBack) await page.mouse.up();
      }
      await page.waitForTimeout(900);
      if (process.argv.includes("--arc")) await shot("settled");
      const [x, z] = await position();
      assert(Math.hypot(x - start[0], z - start[1]) > 0.5);
      assert.deepEqual(errors, []);
      console.log("PASS", hero, "jump and travel");
      continue;
    }
    if (walk) {
      const key = hero === "alden" ? "s" : "ArrowDown";
      const side = hero === "alden" ? "e" : "ArrowRight";
      const shot = (name) =>
        page.screenshot({ path: join(dir, name + ".png") });
      const axis = async (value) => {
        const r = await page.waitForRequest(
          (r) => {
            if (!r.url().includes("/step?") || !r.postData()) return false;
            const { dx, dz } = r.postDataJSON();
            return Math.abs(Math.hypot(dx, dz) - value) < 0.001;
          },
          { timeout: 10000 },
        );
        return r.postDataJSON();
      };
      await page.keyboard.press("Shift+Slash");
      await page.waitForTimeout(600);
      await shot("guide");
      await page.keyboard.press("Escape");
      await page.keyboard.press("z");
      await page.waitForTimeout(700);
      const [x, z] = await position();
      await page.keyboard.down("Shift");
      await page.keyboard.down(key);
      try {
        const straight = await axis(0.22);
        await shot("walk");
        await page.keyboard.down(side);
        let diagonal;
        for (let i = 0; i < 5; i++) {
          diagonal = await axis(0.22);
          if (
            Math.hypot(diagonal.dx - straight.dx, diagonal.dz - straight.dz) >
            0.1
          )
            break;
        }
        const cosine =
          (diagonal.dx * straight.dx + diagonal.dz * straight.dz) / 0.22 ** 2;
        assert(Math.abs(cosine - Math.SQRT1_2) < 0.002);
        assert(diagonal.dx * straight.dz - diagonal.dz * straight.dx > 0);
        await shot("diagonal");
        await page.keyboard.up(side);
        await page.keyboard.up("Shift");
        await axis(1);
        await shot("run");
      } finally {
        await page.keyboard.up(side);
        await page.keyboard.up(key);
        await page.keyboard.up("Shift");
      }
      await axis(0);
      await page.waitForTimeout(850);
      const [a, b] = await position();
      await shot("rest");
      const [u, v] = await position();
      assert(Math.hypot(a - x, b - z) > 0.05);
      assert(Math.hypot(a - u, b - v) < 0.001);
      assert.deepEqual(errors, []);
      console.log(hero, "walk, diagonal, run and stop passed");
      continue;
    }
    if (analog) {
      // Hold just outside the nine-unit dead zone. Use the real touch HUD,
      // not a keyboard command or a synthetic server position.
      const touch = await context.newCDPSession(page);
      const shot = (name) =>
        page.screenshot({ path: join(dir, name + ".png") });
      await page.keyboard.press("z");
      await page.waitForTimeout(700);
      await shot("idle");
      const [x, z] = await position();
      const samples = [];
      const headings = [];
      const moves = [];
      const stick = { x: 106, y: 601, id: 0 };
      const orbit = async (holding) => {
        const send = (type, x, y) =>
          touch.send("Input.dispatchTouchEvent", {
            type,
            touchPoints: [
              ...(holding ? [stick] : []),
              { x, y, id: holding ? 1 : 0 },
            ],
          });
        await send("touchStart", 550, 350);
        for (let i = 1; i <= 8; i++) {
          await send("touchMove", 550 + i * 18, 350 - i * 8);
          await page.waitForTimeout(65);
        }
      };
      const listen = (request) => {
        if (!request.url().includes("/step?") || !request.postData()) return;
        const { dx, dz, go } = request.postDataJSON();
        if (go) moves.push(go);
        if (dx || dz) headings.push(Math.atan2(dx, dz));
        samples.push(Math.hypot(dx, dz));
      };
      page.on("request", listen);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchStart",
        touchPoints: [stick],
      });
      try {
        for (let i = 0; i < 6; i++) {
          await page.waitForTimeout(145);
          await shot("step-" + i);
        }
        await orbit(true);
        await shot("scan");
      } finally {
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
      }
      await page.waitForTimeout(850);
      const [a, b] = await position();
      await shot("rest");
      await orbit(false);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchEnd",
        touchPoints: [],
      });
      await page.waitForTimeout(450);
      await shot("orbit");
      const pinch = async (type, radius) => {
        await touch.send("Input.dispatchTouchEvent", {
          type,
          touchPoints: radius
            ? [
                { x: 620 - radius, y: 346, id: 0 },
                { x: 620 + radius, y: 346, id: 1 },
              ]
            : [],
        });
        await page.waitForTimeout(60);
      };
      for (const wide of [true, false]) {
        await pinch("touchStart", wide ? 180 : 60);
        for (let i = 1; i <= 8; i++)
          await pinch("touchMove", wide ? 180 - i * 15 : 60 + i * 15);
        await pinch("touchEnd", 0);
        await page.waitForTimeout(700);
        await shot(wide ? "pinch-wide" : "pinch-close");
      }
      await page.evaluate(async () => {
        const canvas = document.querySelector("#canvas");
        const point = (identifier, clientX) =>
          new Touch({ identifier, target: canvas, clientX, clientY: 346 });
        const send = async (type, touches, changedTouches) => {
          canvas.dispatchEvent(
            new TouchEvent(type, {
              touches,
              targetTouches: touches,
              changedTouches,
              bubbles: true,
              cancelable: true,
            }),
          );
          await new Promise((done) => requestAnimationFrame(done));
        };
        const left = point(0, 440);
        let right = point(1, 800);
        await send("touchstart", [left], [left]);
        await send("touchstart", [left, right], [right]);
        await send("touchend", [right], [left]);
        for (let i = 1; i <= 10; i++) {
          right = point(1, 800 - i * 22);
          await send("touchmove", [right], [right]);
        }
        await send("touchend", [], [right]);
      });
      await page.waitForTimeout(500);
      await shot("remaining-finger");
      const [u, v] = await position();
      assert.deepEqual(moves, []);
      assert(Math.max(...headings) - Math.min(...headings) < 0.01);
      page.off("request", listen);
      const distance = Math.hypot(a - x, b - z);
      console.log(hero, "travel", distance, "input", Math.max(...samples));
      assert(samples.filter((s) => s > 0.2 && s < 0.24).length >= 2);
      assert(distance > 0.18);
      assert(Math.hypot(a - u, b - v) < 0.001);
      assert.equal(samples.at(-1), 0);
      const speed = (matches) =>
        page.waitForRequest(
          (r) => {
            if (!r.url().includes("/step?") || !r.postData()) return false;
            const { dx, dz } = r.postDataJSON();
            return matches(Math.hypot(dx, dz));
          },
          { timeout: 6000 },
        );
      const running = speed((s) => s > 0.99);
      await page.mouse.click(680, 380, { button: "middle" });
      await running;
      const walking = speed((s) => s > 0.2 && s < 0.24);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchStart",
        touchPoints: [stick],
      });
      try {
        await walking;
        await shot("takeover");
      } finally {
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
      }
      await speed((s) => s === 0);
      const stopped = await position();
      await page.waitForTimeout(500);
      assert.deepEqual(await position(), stopped);
      await shot("stopped");
      for (const cancel of [true, false]) {
        const held = Promise.withResolvers();
        const release = Promise.withResolvers();
        await page.route(
          "**/step?*",
          async (route) => {
            held.resolve();
            await release.promise;
            await route.continue();
          },
          { times: 1 },
        );
        const timer = setTimeout(
          () => held.reject(new Error("No movement poll to delay")),
          6000,
        );
        await held.promise.finally(() => clearTimeout(timer));
        samples.length = 0;
        page.on("request", listen);
        const send = (type, touchPoints) =>
          touch.send("Input.dispatchTouchEvent", { type, touchPoints });
        try {
          await send("touchStart", [{ ...stick, y: 590 }]);
          await send("touchMove", [{ ...stick, x: 166, y: 590 }]);
          await page.waitForTimeout(130);
          await send(cancel ? "touchCancel" : "touchEnd", []);
          await page.waitForTimeout(150);
          assert.deepEqual(samples, []);
        } finally {
          release.resolve();
        }
        await speed((s) => s === 0);
        await page.waitForTimeout(350);
        page.off("request", listen);
        assert.equal(samples.filter((s) => s > 0).length, cancel ? 0 : 1);
        assert.equal(samples.at(-1), 0);
        const moved = await position();
        if (cancel) assert.deepEqual(moved, stopped);
        else assert.notDeepEqual(moved, stopped);
        console.log(hero, cancel ? "canceled" : "brief swipe", samples, moved);
        await shot(cancel ? "cancel" : "swipe");
      }
      assert.deepEqual(errors, []);
      continue;
    }
    if (!process.argv.includes("--hud")) await page.keyboard.press("h");
    await page.keyboard.press("z");
    await page.mouse.move(684, 290);
    await page.mouse.wheel(0, -101);
    await page.waitForTimeout(1500);
    const shot = (name) => page.screenshot({ path: join(dir, name + ".png") });
    const [x, z] = await position();
    await page.keyboard.down("ArrowDown");
    await page.waitForTimeout(950);
    await page.keyboard.up("ArrowDown");
    await page.waitForTimeout(920);
    const [a, b] = await position();
    assert(Math.hypot(a - x, b - z) > 2);
    await shot("approach");
    await page.keyboard.down("ArrowUp");
    try {
      // Release on the first packet that moves back along the approach.
      for (let n = 0; n < 12; n++) {
        const [u, v] = await position();
        if (Math.hypot(a - u, b - v) > 0.02) break;
      }
    } finally {
      await page.keyboard.up("ArrowUp");
    }
    for (let i = 0; i < 5; i++) await shot("turn-" + i);
    await page.waitForTimeout(850);
    const [u, v] = await position();
    const step = Math.hypot(a - u, b - v);
    console.log(hero, "return distance", step);
    assert(step > 0 && step < 1.6 && (u - a) * (a - x) + (v - b) * (b - z) < 0);
    await shot("rest");
    await page.mouse.move(902, 330);
    await page.mouse.down({ button: "right" });
    try {
      await page.mouse.move(378, 330, { steps: 12 });
      await shot("pivot");
    } finally {
      await page.mouse.up({ button: "right" });
    }
    await page.waitForTimeout(700);
    const [stillX, stillZ] = await position();
    assert(Math.hypot(stillX - u, stillZ - v) < 0.001);
    await shot("facing");
    await page.keyboard.down("ArrowUp");
    try {
      const request = await page.waitForRequest((r) => {
        if (!r.url().includes("/step?") || !r.postData()) return false;
        const { dx, dz } = r.postDataJSON();
        return Math.hypot(dx, dz) > 0.99;
      });
      const { dx, dz } = request.postDataJSON();
      const alignment =
        (dx * (a - x) + dz * (b - z)) / Math.hypot(a - x, b - z);
      assert(alignment > 0.98, "Forward did not follow the half turn");
    } finally {
      await page.keyboard.up("ArrowUp");
    }
    assert.deepEqual(errors, []);
  } finally {
    server.kill();
    await closeProofBrowser(context, dir);
  }
}

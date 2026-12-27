// Run after a build-only export. This server receives a new, disposable save.
// The browser drives every tick and handoff. No fixture API runs in the game.
import {
  frameStats,
  recordDraws,
  residentBytes,
} from "./expedition-frames.mjs";
import { closeProofBrowser } from "./expedition-cleanup.mjs";
import { watchTownPacks } from "./expedition-town-packs.mjs";
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { chromium, webkit } from "@playwright/test";

const engine = process.argv.includes("--webkit") ? webkit : chromium;

const root = fileURLToPath(new URL("../../", import.meta.url));
const port = Number(process.argv[2]);
assert(
  Number.isInteger(port) && port >= 1024 && port <= 65535,
  "Provide the build's FIELD_PORT",
);
const doubleCircle = process.argv.includes("--double-circle");
const arrow = process.argv.includes("--arrow");
const escapeRings = arrow || process.argv.includes("--escape");
if (escapeRings) assert(doubleCircle, "Use --escape with --double-circle");
const chain = doubleCircle || process.argv.includes("--chain");
const ripple = process.argv.includes("--ripple");
const refund = process.argv.includes("--refund");
if (refund) assert(chain && ripple);
const melee = process.argv.includes("--melee");
const flank = process.argv.includes("--flank");
const guardianOpeners = [
  { flag: "well", hero: "mira", kind: "bat", label: "dive" },
  { flag: "ambush", hero: "kest", kind: "wolf", label: "howl" },
  { flag: "lantern", hero: "sol", kind: "goblin", label: "lantern" },
  { flag: "rail", hero: "brin", kind: "wolf", label: "howl" },
  { flag: "swoop", hero: "oren", kind: "bat", label: "dive" },
  { flag: "seals", hero: "vara", kind: "goblin", label: "rockfall" },
  { flag: "wash", hero: "alden", kind: "slime", label: "acid" },
  { flag: "surge", hero: "fenn", kind: "slime", label: "surge" },
  { flag: "vent", hero: "rook", kind: "goblin", label: "vent" },
];
const rushFixture = ["TestTunnelRushFixture", "KITHLANDS_RUSH_FIXTURE"];
const districtFixture = ["TestWildPatrolFixture", "KITHLANDS_PATROL_WARNING"];
const groundSpells = [
  {
    fixture: districtFixture,
    kind: "bat",
    actor: "quarry",
    cast: "Scree dive",
    label: "dive",
    flag: "scree",
  },
  {
    fixture: districtFixture,
    kind: "slime",
    actor: "saddle",
    cast: "Silver seep",
    spill: "Vitriol spill",
    label: "acid",
    flag: "seep",
  },
  {
    fixture: districtFixture,
    kind: "wolf",
    actor: "rowan_pack3",
    cast: "Thorn rush",
    label: "howl",
    flag: "thorn",
  },
  {
    fixture: districtFixture,
    kind: "goblin",
    actor: "clinker_pack3",
    cast: "Kiln shot",
    label: "bolt",
    flag: "kiln-shot",
  },
  {
    fixture: districtFixture,
    kind: "bat",
    actor: "rime_pack0",
    cast: "Glacier dive",
    label: "dive",
    flag: "glacier",
  },
  {
    fixture: ["TestLockjawDrill", "KITHLANDS_LOCKJAW_FIXTURE"],
    kind: "sun_lockjaw",
    actor: "sun_lockjaw",
    label: "lockjaw",
  },
  {
    fixture: ["TestHabitatPartyWarning", "KITHLANDS_PARTY_VENT"],
    kind: "slime",
    label: "party-vent",
    actor: "origin_rook_1",
  },
  ...guardianOpeners
    .filter(({ flag }) => process.argv.includes("--" + flag))
    .map((entry) => {
      const { stories } = JSON.parse(
        readFileSync(join(root, "shared/field_origins.json"), "utf8"),
      );
      const story = stories.find((story) => story.id === entry.hero);
      const habitat = story.habitat;
      const opener = habitat ?? story.openers[7];
      return {
        ...entry,
        fixture: rushFixture,
        opener,
        habitat,
        cast: habitat
          ? habitat.encounters.find((e) => e.step === 7).cast
          : opener.name,
        actor: "origin_" + entry.hero + "_7",
      };
    }),
  {
    fixture: rushFixture,
    kind: "wolf",
    cast: "Tunnel rush",
    label: "howl",
    flag: "rush",
  },
  {
    fixture: flank
      ? ["TestRockfallFlank", "KITHLANDS_FLANK_FIXTURE"]
      : ["TestRockfallFixture", "KITHLANDS_ROCKFALL_FIXTURE"],
    kind: "goblin",
    cast: "Rockfall",
    label: "rockfall",
  },
  {
    fixture: process.argv.includes("--stacked")
      ? ["TestStackedSpillFixture", "KITHLANDS_STACKED_SPILL_SAVE"]
      : ["TestSpillFixture", "KITHLANDS_SPILL_FIXTURE"],
    kind: "slime",
    actor: "ruin",
    cast: "Caustic bloom",
    spill: "Acid spill",
    label: "acid",
    flag: "spill",
  },
  {
    fixture: ["TestAcidFixture", "KITHLANDS_ACID_FIXTURE"],
    kind: "slime",
    cast: "Acid surge",
    label: "acid",
  },
  {
    fixture: process.argv.includes("--stacked")
      ? ["TestRiggingEchoSpread", "KITHLANDS_STACKED_ECHO_SAVE"]
      : ["TestRiggingEcho", "KITHLANDS_ECHO_SAVE"],
    kind: "bat",
    actor: "ferry",
    cast: "Rigging echo",
    label: "rigging_echo",
    flag: "rigging-echo",
  },
  {
    fixture: ["TestDiveFixture", "KITHLANDS_DIVE_FIXTURE"],
    kind: "bat",
    cast: "Diving strike",
    label: "dive",
  },
  {
    fixture: ["TestHowlFixture", "KITHLANDS_HOWL_FIXTURE"],
    kind: "wolf",
    cast: "Howling leap",
    label: "howl",
  },
].filter(({ label, flag }) => process.argv.includes("--" + (flag ?? label)));
const [groundSpell] = groundSpells;
if (flank) {
  assert.equal(groundSpell?.label, "rockfall");
  assert(!process.argv.includes("--dodge"), "Keep the tank still for --flank");
}
const dusk = process.argv.includes("--dusk");
const relay = process.argv.includes("--relay");
const cinders = process.argv.includes("--cinders");
const linkedShot = cinders || relay || process.argv.includes("--ricochet");
const lane = linkedShot || process.argv.includes("--lane");
const starters = process.argv.includes("--starter-regalia");
const regalia = starters || process.argv.includes("--regalia");
const hybrids = regalia || process.argv.includes("--hybrids");
const heritageCounter = process.argv.includes("--heritage-counter");
const court = heritageCounter || process.argv.includes("--court");
const preview = process.argv.includes("--preview");
if (preview) assert(court, "Use --preview with --court");
const belfry = process.argv.includes("--belfry");
const steward = process.argv.includes("--steward");
if (belfry || steward) assert(preview && belfry !== steward);
const previewTarget = belfry
  ? "vault_belfry"
  : steward
    ? "lock_captain"
    : "vault_hound";
const briar = process.argv.includes("--briar");
const wildfire = process.argv.includes("--wildfire");
if (wildfire) assert(briar, "Use --wildfire with --court --briar");
if (briar)
  assert(
    court && !process.argv.includes("--rewards"),
    "Use --briar with --court and without --rewards",
  );
const detour = process.argv.includes("--detour");
const reckoning = process.argv.includes("--reckoning");
assert(
  [
    melee,
    lane,
    hybrids,
    court,
    detour,
    reckoning,
    dusk,
    ...groundSpells,
  ].filter(Boolean).length <= 1,
  "Choose one encounter fixture",
);
const guardianKind = process.env.FIELD_RECKONING_BOSS || "wake_lord";
const guardian =
  reckoning &&
  JSON.parse(readFileSync(join(root, "shared/field_reckoning.json"), "utf8"))
    .foes[guardianKind];
if (reckoning)
  assert(guardian?.release, "Choose a Reckoning boss with a ground release");
const diveStudy = process.argv.includes("--dive-study");
const combatFrames = process.argv.includes("--combat-frames");
const partyFrames = combatFrames && !groundSpell;
const measureRSS = process.argv.includes("--rss");
if (measureRSS)
  assert(
    partyFrames && engine === chromium,
    "Use Chrome with --combat-frames for --rss",
  );

const scoreDelay = Number(process.env.FIELD_SCORE_DELAY_MS ?? 0);
if (process.env.FIELD_SCORE_DELAY_MS !== undefined)
  assert(
    combatFrames &&
      groundSpell &&
      Number.isInteger(scoreDelay) &&
      scoreDelay > 0,
    "Use a positive score delay with --combat-frames",
  );
const measureShaders = process.env.FIELD_SHADER_TIMING === "1";
const phone = process.argv.includes("--phone");
const lastChance = process.argv.includes("--last-chance");
const lockjaw = groundSpell?.label === "lockjaw";
if (phone && !hybrids && !lastChance && !lockjaw)
  throw Error("Use --phone with --lockjaw, --hybrids or --chain --last-chance");
const tall = phone || process.argv.includes("--tall");
if (
  tall &&
  !lockjaw &&
  !lane &&
  !chain &&
  !hybrids &&
  !court &&
  !reckoning &&
  !process.argv.includes("--cycle")
)
  throw Error(
    "Use --tall with --lockjaw, --chain, --lane, --hybrids, --cycle, --reckoning or --court for portrait targeting",
  );
const portrait = tall || process.argv.includes("--touch");
if (escapeRings && portrait) assert(tall, "Use --tall for touch escape");
if (regalia) assert(!portrait, "Use desktop controls with --regalia");
if (
  engine === webkit &&
  portrait &&
  (lastChance ||
    (reckoning && process.argv.includes("--evade")) ||
    (groundSpell && process.argv.includes("--dodge")))
)
  throw Error("The portrait dodge test uses Chrome touch events");
const build = join(root, "client/tmp", "expedition-" + port);
const dir = mkdtempSync(join(root, "client/tmp/party-battle-"));
console.log(dir);
const save = join(dir, "fixture.json");
const kiln = process.argv.includes("--kiln");
const fallback = kiln
  ? ["TestKilnFixture", "KITHLANDS_KILN_FIXTURE"]
  : dusk
    ? ["TestDuskDrawDrill", "KITHLANDS_DUSK_FIXTURE"]
    : ["TestPartyBattleFixture", "KITHLANDS_BATTLE_FIXTURE"];
const [fixture, destination] = reckoning
  ? ["TestReckoningDrillSave", "FIELD_RECKONING_SAVE"]
  : detour
    ? ["TestStormbreakInterception", "KITHLANDS_DETOUR_FIXTURE"]
    : court
      ? ["TestCourtFixture", "KITHLANDS_COURT_FIXTURE"]
      : hybrids
        ? ["TestHybridDrill", "KITHLANDS_HYBRID_FIXTURE"]
        : linkedShot
          ? [
              cinders
                ? "TestCinderDrill"
                : relay
                  ? "TestRicochetRelay"
                  : "TestRicochetDrill",
              "KITHLANDS_RICOCHET_FIXTURE",
            ]
          : lane
            ? ["TestRangedExchange", "KITHLANDS_LANE_FIXTURE"]
            : melee
              ? ["TestMeleeFixture", "KITHLANDS_MELEE_FIXTURE"]
              : refund
                ? ["TestImpactRefundFixture", "KITHLANDS_REFUND_FIXTURE"]
                : chain
                  ? ["TestImpactChainFixture", "KITHLANDS_CHAIN_FIXTURE"]
                  : (groundSpell?.fixture ?? fallback);
if (partyFrames)
  assert.equal(
    fixture,
    "TestPartyBattleFixture",
    "Choose a ground spell or the Steward fight for timing",
  );
execFileSync("go", ["test", ".", "-run", `^${fixture}$`, "-count=1"], {
  cwd: join(root, "server/cmd/mill_preview"),
  env: {
    ...process.env,
    [destination]: save,
    ...(regalia &&
      !starters && { KITHLANDS_REGALIA: "1", KITHLANDS_BULWARK: "1" }),
    KITHLANDS_GUARDIAN_RUSH: groundSpell?.hero ?? "",
    KITHLANDS_PATROL_ACTOR: groundSpell?.actor ?? "",
    KITHLANDS_PREVIEW_TARGET: preview ? previewTarget : "",
    KITHLANDS_COURT_HERITAGE: heritageCounter ? "1" : "",
  },
  stdio: "inherit",
});
const reaction = process.argv.includes("--reaction");
if (doubleCircle) {
  assert.equal(fixture, "TestImpactChainFixture");
  assert(!lastChance && !ripple && !reaction && !combatFrames);
  assert(!process.argv.includes("--break-chain"));
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Foes.find((e) => e.id === "lock_captain").aoe_x -= 0.8;
  state.Foes.find((e) => e.id === "lock_scribe").aoe_x += 0.8;
  writeFileSync(save, JSON.stringify(state));
}
if (reaction) {
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Leader = 1;
  state.Profiles.alden.boss.evade = false;
  const captain = state.Foes.find((e) => e.id === "lock_captain");
  captain.Timer = 2;
  captain.Hits = 1;
  captain.x = state.Members[0].x - 1;
  captain.z = state.Members[0].z;
  state.Foes.find((e) => e.id === "lock_scribe").Timer = 10;
  writeFileSync(save, JSON.stringify(state));
}
const phaseArg = process.argv.find((arg) => arg.startsWith("--lockjaw-phase="));
const lockjawPhase = phaseArg ? Number(phaseArg.split("=")[1]) : 1;
if (phaseArg) assert(lockjaw, "Use --lockjaw-phase with --lockjaw");
let surge;
if (lockjaw) {
  const { foes } = JSON.parse(
    readFileSync(join(root, "shared/field_sunwash.json"), "utf8"),
  );
  surge = foes[groundSpell.kind].phases[lockjawPhase - 1];
  assert(surge, "Choose a valid Lockjaw phase");
  if (lockjawPhase > 1) {
    const state = JSON.parse(readFileSync(save, "utf8"));
    const boss = state.Foes.find((e) => e.id === groundSpell.actor);
    boss.hp = Math.floor((boss.max_hp * surge.threshold) / 100);
    assert(boss.hp > 0);
    writeFileSync(save, JSON.stringify(state));
  }
}
if (lastChance) {
  assert(chain);
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Cooldowns.interrupt = 8;
  state.Progress.HP[1] = 1;
  state.Members[1].z += 3;
  for (const id of ["mira", "rook"]) {
    state.Profiles[id].boss.evade = false;
    state.Profiles[id].boss.moves = [];
  }
  const captain = state.Foes.find((enemy) => enemy.id === "lock_captain");
  captain.aoe_z -= 7;
  const scribe = state.Foes.find((enemy) => enemy.id === "lock_scribe");
  scribe.aoe_z = state.Members[1].z;
  scribe.radius = 2;
  writeFileSync(save, JSON.stringify(state));
}
if (ripple && !refund) {
  assert(chain && !lastChance);
  const state = JSON.parse(readFileSync(save, "utf8"));
  assert.equal(state.Lineup[2], "mira");
  state.Cooldowns["follow:mira:spring"] = 5;
  writeFileSync(save, JSON.stringify(state));
}
const healDeadline = process.argv.includes("--heal-deadline");
if (healDeadline) {
  assert(chain && process.argv.includes("--break-chain"));
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Attack[2] = 4.5;
  state.Profiles.mira.boss.heal = 100;
  state.Profiles.mira.boss.moves = [];
  writeFileSync(save, JSON.stringify(state));
}
const rescue = process.argv.includes("--rescue");
const groupChain = rescue || process.argv.includes("--group-chain");
if (groupChain) {
  assert(chain && (rescue || process.argv.includes("--break-chain")));
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Progress.HP[1] = rescue ? 60 : 64;
  if (rescue) {
    state.Progress.HP[0] = 89;
    state.Leader = 2;
    state.Members[2].z += 6;
  }
  for (const id of ["rook", rescue ? "alden" : "mira"]) {
    state.Profiles[id].boss.evade = false;
    state.Profiles[id].boss.moves = [];
  }
  for (const foe of state.Foes)
    if (["lock_captain", "lock_scribe"].includes(foe.id))
      foe.radius = rescue ? 4.5 : 9;
  writeFileSync(save, JSON.stringify(state));
}
const marker = process.argv.includes("--target-marker");
const afterGuard = process.argv.includes("--after-guard");
const enemyAim = afterGuard || process.argv.includes("--enemy-aim");
if (enemyAim) {
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Attack.fill(12);
  const scribe = state.Foes.find((e) => e.id === "lock_scribe");
  scribe.Threat[1] = afterGuard ? 510 : 390;
  if (afterGuard) {
    state.Shield = 4;
    scribe.Timer = 9;
  }
  state.Foes.find((e) => e.id === "lock_captain").Timer = afterGuard ? 9 : 3;
  writeFileSync(save, JSON.stringify(state));
}
const hoverRival = process.argv.includes("--hover-rival");
const splitCast = process.argv.includes("--split-cast");
if (hoverRival) assert(splitCast && !portrait);
if (splitCast) {
  assert(!lane && !hybrids && !court && !detour && !reckoning);
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Profiles.rook.boss.moves = ["spark"];
  state.Cooldowns.spark = 2.5;
  const captain = state.Foes.find((e) => e.id === "lock_captain");
  captain.Threat[0] = 500;
  if (hoverRival) {
    captain.Timer = 4;
    captain.Hits = 1;
  }
  writeFileSync(save, JSON.stringify(state));
}
const splitThreat = process.argv.includes("--split-threat");
if (splitThreat) {
  assert(!court && !detour && !reckoning);
  // In this disposable save the tank has only tagged the moth. Scrip
  // remains the most wounded enemy and the Boss profile stays in force.
  const state = JSON.parse(readFileSync(save, "utf8"));
  const boss = state.Foes.find((e) => e.id === "lock_captain");
  boss.Threat = [0, 0, 0];
  writeFileSync(save, JSON.stringify(state));
}
const healReserve = process.argv.includes("--heal-reserve");
const basicHeal = healReserve || process.argv.includes("--basic-heal");
const potionCast = process.argv.includes("--potion-cast");
const potion = potionCast || process.argv.includes("--potion");
const lowMana = process.argv.includes("--low-mana");
const expiringWound = process.argv.includes("--expiring-wound");
const trainedMend = expiringWound || process.argv.includes("--trained-mend");
if (trainedMend) assert(!lowMana && !basicHeal && !potion);
const healSlot = trainedMend ? 1 : potion && portrait ? 2 : 0;
const incoming =
  trainedMend ||
  lowMana ||
  basicHeal ||
  potion ||
  process.argv.includes("--incoming");
if (lowMana) assert(!portrait && !potion && !basicHeal);
if (incoming || marker) {
  assert(!court && !detour && !reckoning && !splitThreat);
  // Isolate a single ordered Springwell. Keep other damage and automatic
  // healing out of the measurement window in this private save.
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.Progress.HP[healSlot] -= healReserve ? 1 : 42;
  if (healReserve) state.Mana[2] = 23;
  if (expiringWound)
    state.Cooldowns["wound:" + state.Lineup[healSlot]] = portrait ? 6 : 3;
  if (trainedMend) {
    const rules = JSON.parse(
      readFileSync(join(root, "shared/field_talents.json"), "utf8"),
    );
    const track = state.Masteries.mira;
    assert(track.Training >= rules.steps[0]);
    track.Builds[rules.classes.spring.slot] = 1;
  }
  if (potion) state.Progress.Potions = portrait ? 1 : 12;
  state.Attack.fill(12);
  if (lowMana) state.Mana[2] = 0;
  state.Profiles.mira.boss.moves = [];
  if (basicHeal) state.Attack[2] = 3.2;
  for (const foe of state.Foes) if (foe.Chasing) foe.Timer = 12;
  writeFileSync(save, JSON.stringify(state));
}
const release = process.argv.includes("--release");
if (release) {
  const state = JSON.parse(readFileSync(save, "utf8"));
  state.auto_loot = true;
  writeFileSync(save, JSON.stringify(state));
}
const replay = process.argv.includes("--retry");
const pauseClock = process.argv.includes("--pause-clock");
if (pauseClock) assert(replay && !portrait);
const original = replay && readFileSync(save);
if (replay) assert(reckoning && process.argv.includes("--guard"));
const server = spawn(
  join(build, "field"),
  [
    "-field",
    "-create",
    ...(replay || hybrids || lane || lockjaw ? ["-drill"] : []),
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
const recipes = { frames: 0, received: 0 };
const trace = [],
  errors = [];
let browser, page;
try {
  const [bound] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Fixture server exited");
    }),
  ]);
  assert(
    Number.isInteger(Number(bound)) &&
      Number(bound) > 0 &&
      Number(bound) <= 65535,
  );
  const settings = {};
  if (
    (kiln ||
      groundSpell ||
      hybrids ||
      linkedShot ||
      reckoning ||
      diveStudy ||
      dusk) &&
    process.argv.includes("--reduced")
  )
    settings.motion = 1;
  if (hybrids && process.argv.includes("--performance")) settings.graphics = 0;
  if (Object.keys(settings).length) {
    const prefs = await fetch("http://127.0.0.1:" + bound + "/preferences", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(settings),
    });
    assert.equal(prefs.status, 200);
    const saved = await prefs.json();
    for (const [key, value] of Object.entries(settings))
      assert.equal(saved[key], value);
  }
  browser = await engine.launchPersistentContext(join(dir, "profile"), {
    viewport: phone
      ? { width: 390, height: 844 }
      : portrait
        ? tall
          ? { width: 740, height: 1120 }
          : { width: 840, height: 1020 }
        : { width: 1280, height: 720 },
    headless: !process.argv.includes("--headed"),
    hasTouch: portrait,
    ...(phone && process.argv.includes("--retina")
      ? { deviceScaleFactor: 2 }
      : {}),
    ...(engine === chromium && process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  page = await browser.newPage();
  const checkTown = lockjaw && (await watchTownPacks(page, build));
  const processes = measureRSS
    ? await browser.browser().newBrowserCDPSession()
    : null;
  const checkpoints = [];
  async function sampleParty(stage, frameCount) {
    if (!partyFrames) return;
    const frames =
      frameCount ?? (await page.evaluate(() => window.sceneFrames.length));
    const rss_bytes = processes ? await residentBytes(processes) : undefined;
    checkpoints.push({ stage, frames, rss_bytes });
  }
  const fullBlock = process.argv.includes("--full-block");
  if (fullBlock) {
    assert(hybrids && process.argv.includes("--ward"));
    await page.route("**/step?*", async (route) => {
      const response = await route.fetch();
      const json = await response.json();
      for (const event of json.events ?? []) {
        if (event.kind === "hit" && event.absorbed > 0) {
          event.amount = 0;
          event.absorbed = 1;
        }
      }
      await route.fulfill({ response, json });
    });
  }
  if (combatFrames) await recordDraws(page, true);
  let scoreURL;
  if (scoreDelay) {
    const { score } = JSON.parse(
      readFileSync(join(build, "game/world_index.json"), "utf8"),
    );
    scoreURL = "http://127.0.0.1:" + bound + "/packs/" + score.hash + ".zip";
    await page.route(scoreURL, async (route) => {
      await new Promise((resolve) => setTimeout(resolve, scoreDelay));
      await route.continue();
    });
  }
  // Diagnostics only. Observe existing link-status queries without forcing
  // a driver sync. The markers refer to Godot Compatibility uniform names.
  if (measureShaders) {
    await page.addInitScript(() => {
      const gl = WebGL2RenderingContext.prototype;
      const sources = new WeakMap();
      const kinds = new WeakMap();
      const { shaderSource, attachShader, getProgramParameter } = gl;
      const probe = (window.combatProbe = {
        frames: [],
        links: [],
        draws: { trail: 0, projectile: 0, ground: 0 },
      });
      const { useProgram, drawElements } = gl;
      let active;
      gl.useProgram = function (program) {
        active = kinds.get(program);
        return useProgram.call(this, program);
      };
      gl.drawElements = function (...args) {
        if (probe.arrival && Object.hasOwn(probe.draws, active))
          probe.draws[active]++;
        return drawElements.apply(this, args);
      };
      function frame(t) {
        probe.frames.push(Math.round(t));
        requestAnimationFrame(frame);
      }
      requestAnimationFrame(frame);
      gl.shaderSource = function (shader, code) {
        let kind;
        if (code.includes("m_travel") && code.includes("m_lift"))
          kind = code.includes("m_contact") ? "trail" : "projectile";
        else if (
          code.includes("m_age") &&
          code.includes("m_reduced") &&
          code.includes("m_shelf") &&
          code.includes("m_bounds")
        )
          kind = "ground";
        else if (code.includes("m_guarded")) kind = "support";
        else if (code.includes("m_hostile")) kind = "selection";
        else if (code.includes("m_charge")) kind = "warning";
        else if (code.includes("m_style") && code.includes("m_still"))
          kind = "impact";
        else if (code.includes("m_progress") && code.includes("m_front"))
          kind = "release";
        else if (code.includes("m_tone") && code.includes("m_phase"))
          kind = "weave";
        if (kind) sources.set(shader, kind);
        return shaderSource.call(this, shader, code);
      };
      gl.attachShader = function (program, shader) {
        if (sources.has(shader)) kinds.set(program, sources.get(shader));
        return attachShader.call(this, program, shader);
      };
      gl.getProgramParameter = function (program, parameter) {
        if (parameter !== this.LINK_STATUS)
          return getProgramParameter.call(this, program, parameter);
        const time = performance.now();
        const value = getProgramParameter.call(this, program, parameter);
        probe.links.push({
          time,
          effect: kinds.get(program) ?? "other",
          wait: performance.now() - time,
        });
        return value;
      };
    });
  }
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("SCRIPT ERROR"))
      errors.push(m.text().slice(0, 220));
  });
  page.on("response", async (r) => {
    if (!r.url().includes("/step?") || !r.ok()) return;
    const f = await r.json().catch(() => null);
    if (kiln && f?.party?.length) {
      trace.push({ events: f.events ?? [], leader: f.leader });
      return;
    }
    if (groundSpell && f?.enemies) {
      const attacker = f.enemies.find(
        (e) =>
          e.kind === groundSpell.kind &&
          (groundSpell.actor ? e.id === groundSpell.actor : e.remaining > 0),
      );
      const caster = attacker?.remaining > 0 ? attacker : null;
      trace.push({
        received: Date.now(),
        ...(lockjaw && {
          interrupted: f.events?.some(
            (e) => e.kind === "interrupt" && e.target === groundSpell.actor,
          ),
          target: f.target,
          party: f.party.map((member) => [member.x, member.z, member.hp]),
        }),
        ...(groundSpell.actor && {
          spillOrigin: attacker?.spill_origin_radius,
          stunLeft: attacker?.stun_left ?? 0,
          status: attacker?.status,
          enemyHP: attacker?.hp,
          enemyPosition: attacker && [attacker.x, attacker.z],
        }),
        hp: f.party[0].hp,
        predicted: f.party[0].impact_damage ?? 0,
        position: [f.party[0].x, f.party[0].z],
        healer: flank && [f.party[2].x, f.party[2].z],
        range:
          flank &&
          caster &&
          Math.hypot(f.party[2].x - caster.x, f.party[2].z - caster.z),
        warning: caster && {
          phase: caster.phase,
          actor: caster.id,
          cast: caster.cast,
          effect: caster.windup_cue,
          pulseRadius: caster.pulse_radius,
          pulseRisk: caster.pulse_risk,
          leader: f.leader,
          travel: caster.opener_travel,
          cue: caster.cast_warning,
          clear: caster.opening_clear,
          x: caster.aoe_x,
          z: caster.aoe_z,
          radius: caster.radius,
          remaining: caster.remaining,
          followUp: caster.follow_up ?? false,
        },
        waves: (f.events ?? []).filter((e) => e.kind === "rupture"),
      });
      return;
    }
    if (dusk && f?.party?.[0]) {
      trace.push({
        hero: f.party[0].hero_id,
        hp: f.party[0].hp,
        target: f.target,
        events: f.events ?? [],
      });
      return;
    }
    if (linkedShot && f?.focus) {
      trace.push({
        leader: f.leader,
        position: [f.party[f.leader].x, f.party[f.leader].z],
        flight: (f.events ?? [])
          .filter(
            (e) =>
              e.actor === "1" && e.projectile === (cinders ? "ember" : "arrow"),
          )
          .map((e) => [e.bounce_from ?? e.actor, e.target]),
      });
      return;
    }
    if (lane && f?.focus) {
      for (const hit of f.events ?? [])
        if (hit.projectile)
          trace.push({
            shot: hit.projectile,
            position: [f.party[f.leader].x, f.party[f.leader].z],
            attempt: f.drill_attempt,
            distance: f.focus.distance,
            reach: f.focus.shot_reach,
          });
      return;
    }
    if (!f?.party?.[1]?.tactic) return;
    if (f.section_tags) {
      recipes.frames++;
      if (Object.hasOwn(f, "recipes")) recipes.received++;
    }
    if (melee) {
      const [tank, striker, healer] = f.party;
      const enemy = f.enemies.find((e) => e.id === f.target);
      if (!enemy) return;
      const distance = (a, b) => Math.hypot(a.x - b.x, a.z - b.z);
      trace.push({
        leader: f.leader,
        party: f.party.map((m) => m.hero_id),
        gap: distance(tank, striker),
        tank: distance(tank, enemy),
        striker: distance(striker, enemy),
        healer: distance(healer, enemy),
        combat: f.combat,
      });
      return;
    }
    if (preview) {
      const next = f.enemies.find((enemy) => enemy.id === f.scout_id);
      const hero = f.party[f.leader];
      trace.push({
        scout: f.scout_id,
        name: next?.name,
        level: next?.level,
        distance: next && Math.hypot(hero.x - next.x, hero.z - next.z),
        position: [hero.x, hero.z],
        focus: f.target,
        scouting: f.focus?.scouting,
        closing: f.focus?.closing,
        combat: f.combat,
      });
      return;
    }
    const striker = f.party[1];
    const entry = {
      ...(partyFrames && { combat: f.combat }),
      ...(release && {
        nearby: f.nearby?.map((site) => [site.id, site.label]),
        loot: f.loot?.map((pile) => pile.name),
        drops: f.loot
          ?.filter((p) => p.near)
          .map((p) => ({
            name: p.name,
            distance: Math.hypot(
              p.x - f.party[f.leader].x,
              p.z - f.party[f.leader].z,
            ),
            gold: p.gold,
            expected: [
              ...(p.gold > 0 ? ["+" + p.gold + " gold"] : []),
              ...(p.items ?? []).map(
                (item) =>
                  (item.name || item.id) +
                  (item.quantity > 1 ? " ×" + item.quantity : ""),
              ),
            ],
          }))
          .sort((a, b) => a.distance - b.distance),
        combat: f.combat,
        gold: f.gold,
        receipt: f.loot_receipt,
      }),
      ...(regalia &&
        f.inventory && {
          fittings: f.inventory
            .filter((item) => item.equipped && item.regalia)
            .map(({ owner_id, slot, form, regalia }) => [
              owner_id,
              slot,
              form,
              regalia,
            ]),
        }),
      ...(hybrids && {
        ward: f.events?.find((e) => e.kind === "hit" && e.absorbed > 0),
        sun: (f.events ?? []).some(
          (e) => e.actor === f.party[2].id && e.projectile === "leaf",
        ),
        skills: f.skills.map((s) => s.name),
        commands: f.skills.map((s) => s.id),
        icons: f.skills.map((s) => s.icon),
        releases: (f.events ?? [])
          .filter((e) => e.kind === "signature")
          .map((e) => e.label),
        protected: f.party.filter((m) => m.intercede > 0).map((m) => m.hero_id),
        fast: f.party.filter((m) => m.quickstep > 0).length,
        pinned: f.enemies.filter((m) => m.lockdown > 0).map((m) => m.id),
        party: f.party.map((h) => h.hero_id),
      }),
      attempt: f.drill_attempt,
      counter: f.skills?.find((s) => s.counter)?.id,
      ...(court && {
        gold: f.gold,
        drop: f.loot?.find((p) => p.name.startsWith("Vesper")),
        bag:
          f.inventory &&
          Object.fromEntries(
            f.inventory.map((item) => [item.id, item.quantity]),
          ),
      }),
      cast: f.cast,
      caster: f.caster,
      striker: striker.hero_id,
      channel: striker.tactic.channel?.cast,
      castTarget: striker.tactic.cast_target,
      leader: f.leader,
      active: striker.tactic.active,
      priority: striker.priority,
      focus: f.target,
      stunLeft: f.enemies.find((e) => e.id === f.target)?.stun_left ?? 0,
      elite: f.focus?.elite ?? false,
      objective: f.quests?.find(
        (q) => q.id === (court ? "vesper" : "ninth_lock"),
      )?.objective,
      hp: f.party.map((h) => h.hp),
      foes: f.enemies
        .filter((e) =>
          court
            ? e.id === "vault_hound"
            : ["lock_captain", "lock_scribe"].includes(e.id),
        )
        .map((e) => [e.id, e.hp]),
      hits: (f.events ?? [])
        .filter((e) => e.amount)
        .map((e) => [e.actor, e.kind, e.target, e.amount]),
    };
    if (chain) {
      const hero = f.party[0];
      if (doubleCircle) {
        entry.rings = f.enemies
          .filter((e) => e.remaining > 0 && e.impact_slots & (1 << f.leader))
          .map(({ id, aoe_x, aoe_z, radius }) => [id, aoe_x, aoe_z, radius]);
        entry.impact = hero.impact;
        entry.position = [hero.x, hero.z];
        entry.dodgeExit = hero.dodge_exit;
        entry.exposed = f.incoming?.exposed_slots;
        if (escapeRings) {
          entry.timers = ["lock_captain", "lock_scribe"].map(
            (id) => f.enemies.find((e) => e.id === id).remaining,
          );
          const input = r.request().postDataJSON();
          if (input.go) entry.walkTo = [input.x, input.z];
        }
      }
      if (healDeadline) entry.autoHeal = hero.auto_heal_in;
      if (lastChance) {
        entry.dodgeExit = f.party[f.leader].dodge_exit;
        entry.fatalHit = striker.impact_lethal;
        entry.rookPosition = [striker.x, striker.z];
        entry.blot = f.enemies.find((e) => e.id === "lock_scribe")?.remaining;
        entry.guarding = f.skills.some(
          (s) => s.id === "guard" && s.remaining > 0,
        );
        entry.guardReady = f.skills.some(
          (s) => s.id === "guard" && s.learned && !s.reason && !s.remaining,
        );
      }
      if (groupChain) {
        entry.exposed = f.incoming?.exposed_slots;
        if (rescue) {
          const { active, reason, label, channel } = f.party[2].tactic;
          entry.mira = {
            active,
            reason,
            label,
            channel,
            switch: f.party[2].tactic.switch,
          };
        }
        entry.totals = f.party.map((m) =>
          m.chain_lethal ? m.impact_total : 0,
        );
      }
      entry.incoming = f.incoming?.id;
      entry.walk = f.path?.length;
      entry.chain = {
        hp: hero.hp,
        next: hero.impact_damage,
        total: hero.impact_total,
        lethal: hero.impact_lethal,
        fatal: hero.chain_lethal,
      };
    }
    if (reaction) {
      const captain = f.enemies.find((e) => e.id === "lock_captain");
      entry.message = f.message;
      entry.windup = captain.cast;
      entry.remaining = captain.remaining;
      entry.duration = captain.duration;
    }
    if (hoverRival) {
      const rival = f.enemies.find((e) => e.id === "lock_captain");
      entry.rival = rival?.victim;
      entry.windup = rival?.cast;
    }
    if (enemyAim) {
      entry.pressure = f.focus;
      entry.threat = f.party.map((h) => h.tactic.threat);
      entry.readings = f.party.map((h) => h.tactic.threats);
      for (const readings of entry.readings) {
        for (const row of readings ?? []) {
          assert.equal(row.name, f.enemies.find((e) => e.id === row.id)?.name);
        }
      }
      entry.victim = f.enemies.find((e) => e.id === "lock_captain")?.victim;
      entry.swing = f.events?.find(
        (e) => e.actor === "lock_captain" && e.kind === "hit",
      );
    }
    if (incoming) {
      const healing = f.skills?.find(
        (s) => s.id === (potion ? "potion" : "mend"),
      );
      entry.forecast = healing?.forecast;
      entry.healCost = healing?.cost;
      if (lowMana) {
        entry.healLocked = healing?.locked;
        entry.manaIn = healing?.mana_in ?? 0;
      }
      entry.healOwner = healing?.owner;
      entry.mana = f.party.map((member) => member.mana);
      if (healReserve) {
        entry.basic = f.focus?.auto_action;
        entry.nextBasic = f.focus?.auto_in;
      }
      entry.potion = healing?.potion;
      if (potion) entry.result = f.message;
      const patient = f.party[healSlot];
      if (expiringWound) entry.wound = patient.wound ?? 0;
      entry.recipient = patient.name;
      entry.maximum = patient.max_hp;
      entry.projection = f.party.map((h) => h.incoming_heal ?? 0);
      entry.autoHeal = f.party.map((h) => h.auto_heal_in ?? null);
      entry.support = f.party[2].tactic.channel?.cast;
    }
    if (reckoning || briar) {
      const boss = f.enemies.find((e) =>
        briar ? e.id === "vault_hound" : e.kind === guardianKind,
      );
      if (briar) entry.received = Date.now();
      if (reckoning) {
        entry.guarded = f.party.map((m) => m.impact_guarded ?? false);
        entry.predicted = f.party.map((m) => m.impact_damage ?? 0);
      }
      if (boss?.remaining > 0) {
        entry.warning = {
          actor: boss.id,
          ...(briar && { cast: boss.cast, level: boss.level }),
          followUp: boss.follow_up ?? false,
          x: boss.aoe_x,
          z: boss.aoe_z,
          radius: boss.radius,
          remaining: boss.remaining,
        };
      }
      entry.position = [f.party[0].x, f.party[0].z];
      entry.wounds = f.party.map((m) => [m.wound ?? 0, m.heal_loss ?? 0]);
      entry.waves = (f.events ?? []).filter((e) => e.kind === "rupture");
    }
    if (detour) {
      const tank = f.party[0];
      const boss = f.enemies.find((e) => e.id === "lock_captain");
      if (!boss) return;
      entry.intercept = {
        time: boss.remaining,
        gap: Math.hypot(tank.x - boss.x, tank.z - boss.z),
        clearance:
          Math.hypot(tank.x - boss.aoe_x, tank.z - boss.aoe_z) - boss.radius,
        exposed: !!tank.impact,
      };
    }
    const last = trace.at(-1);
    if (
      hybrids ||
      detour ||
      reckoning ||
      briar ||
      incoming ||
      chain ||
      entry.hits.length ||
      !last ||
      last.leader !== entry.leader ||
      last.drop?.id !== entry.drop?.id ||
      last.drop?.near !== entry.drop?.near ||
      last.counter !== entry.counter ||
      Boolean(last.stunLeft) !== Boolean(entry.stunLeft) ||
      last.cast !== entry.cast ||
      last.channel !== entry.channel ||
      last.windup !== entry.windup ||
      last.castTarget !== entry.castTarget ||
      last.focus !== entry.focus ||
      (afterGuard && last.pressure?.pursued !== entry.pressure?.pursued) ||
      (partyFrames && last.combat !== entry.combat) ||
      (release &&
        (last.objective !== entry.objective ||
          last.gold !== entry.gold ||
          last.loot.length !== entry.loot.length ||
          last.nearby.some(([id]) => id === "amber_lock_steward") !==
            entry.nearby.some(([id]) => id === "amber_lock_steward"))) ||
      last.active !== entry.active
    ) {
      trace.push(entry);
      if (
        !briar ||
        entry.hits.length ||
        entry.waves.length ||
        entry.warning?.cast !== last?.warning?.cast
      )
        console.log(JSON.stringify(entry));
    }
  });
  let cursor = 0;
  async function waitFor(condition) {
    const until = Date.now() + 90000;
    while (Date.now() < until) {
      while (cursor < trace.length) {
        const f = trace[cursor++];
        if (condition(f)) return f;
      }
      if (errors.length) throw Error(errors.join("\n"));
      await page.waitForTimeout(20);
    }
    throw Error("Missing " + condition);
  }
  async function shot(name) {
    if (combatFrames) return;
    await page.screenshot({ path: join(dir, name + ".jpg"), quality: 88 });
  }
  async function lead(index) {
    if (portrait) await page.touchscreen.tap(43, 30 + index * 47);
    else await page.keyboard.press("F" + (index + 1));
    const f = await waitFor((f) => f.leader === index);
    assert.equal(f.focus, "lock_scribe");
    assert.equal(f.active, "boss");
    assert.equal(f.priority, index === 1 ? "focus" : "wounded");
    return f;
  }
  async function strike(leader, target, profile) {
    const f = await waitFor(
      (f) =>
        f.leader === leader &&
        f.hits.some(([actor, kind]) => actor === "1" && kind === "spark"),
    );
    assert.equal(f.focus, "lock_scribe");
    assert.equal(f.active, profile);
    assert.equal(
      f.priority,
      leader === 1 || profile === "normal" ? "focus" : "wounded",
    );
    assert.equal(
      f.hits.find(([actor, kind]) => actor === "1" && kind === "spark")[2],
      target,
    );
  }
  const brief =
    hybrids ||
    (court && !belfry && !steward) ||
    process.argv.includes("--brief");
  let fragment = "";
  if (brief)
    fragment = hybrids
      ? "#hybrids"
      : court
        ? "#vesper"
        : reckoning
          ? "#aftershock"
          : "#drill";
  const diveFrames = new Map();
  if (diveStudy) {
    assert.equal(fixture, "TestPartyBattleFixture");
    fragment = "?dive_study=1";
    await page.addInitScript(() => {
      window.benchmarkCaptured = "";
    });
    page.on("console", (message) => {
      const frame = message.text().match(/^PROFILE (dive-[06]) (.+)$/);
      if (frame) diveFrames.set(frame[1], JSON.parse(frame[2]));
    });
  }
  await page.goto("http://127.0.0.1:" + bound + "/" + fragment);
  if (brief) {
    const enter = page.getByRole("button", { name: "Enter the fight" });
    await enter.waitFor();
    if (reckoning) {
      assert.equal(await page.locator("h1").textContent(), "Aftershock");
      assert.match(
        await page.locator("#briefing").innerText(),
        /Daze[\s\S]*double arrows/i,
      );
    }
    if (court)
      assert.match(await page.locator("#briefing").innerText(), /Bulwark/);
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({ path: join(dir, "brief.png") });
    assert.equal(trace.length, 0);
    if (portrait) await enter.tap();
    else {
      await enter.focus();
      await page.keyboard.press("Enter");
    }
  }
  await page
    .locator("#arrival")
    .waitFor({ state: "detached", timeout: 120000 });
  if (combatFrames)
    await page.evaluate(() => {
      window.sceneFrames.length = 0;
      window.arrivalMs = performance.now();
      window.shaderCalls.length = 0;
    });
  if (measureShaders)
    await page.evaluate(() => {
      window.combatProbe.arrival = performance.now();
    });
  if (
    !reaction &&
    !kiln &&
    !melee &&
    !dusk &&
    !groundSpell &&
    !lane &&
    !hybrids &&
    !court &&
    !detour &&
    !reckoning
  )
    await waitFor((f) => f.active === "boss" && f.leader === (rescue ? 2 : 0));
  const useSkill = async (key) => {
    if (phone) {
      const index = Number(key) - 1;
      await page.touchscreen.tap(80 + 57 * (index % 5), index < 5 ? 727 : 799);
    } else if (tall)
      await page.touchscreen.tap(54 + 70 * (Number(key) - 1), 1040);
    else await page.keyboard.press(key);
  };
  async function enterCourt() {
    // Start on the arch landing. All actions go through the live HUD.
    const opening = await waitFor((f) => f.foes[0]?.[1] > 0);
    assert.equal(opening.striker, "kest");
    assert.equal(opening.active, "normal");
    // The first snapshot precedes on-demand scene loading. Input resumes
    // when the renderer starts requesting subsequent field frames.
    const readyBy = Date.now() + 60000;
    while (recipes.frames < 4 && Date.now() < readyBy)
      await page.waitForTimeout(50);
    assert(recipes.frames >= 4, "Court did not resume after scene loading");
    if (tall) {
      await shot("landing");
      await page.touchscreen.tap(675, 184);
    } else await page.keyboard.press("Tab");
    await waitFor((f) => f.focus === "vault_hound");
    if (process.argv.includes("--focus-view")) {
      await page.keyboard.press("End");
      await page.waitForTimeout(900);
      assert.equal(trace.at(-1).focus, "vault_hound");
    }
    await shot("target");
    if (tall) await page.touchscreen.tap(420, 183);
    else await page.mouse.click(522, 180, { button: "right" });
    await waitFor((f) => f.active === "boss");
    await shot("engaged");
    if (process.argv.includes("--profile-view")) {
      const low = process.argv.includes("--low");
      await page.mouse.move(low ? 820 : 450, low ? 350 : 320);
      await page.mouse.down();
      await page.mouse.move(low ? 500 : 730, low ? 270 : 358, { steps: 10 });
      await page.mouse.up();
      for (let i = 0; i < 4; i++) await page.mouse.wheel(0, -100);
    }
    return opening;
  }
  async function openingWarning() {
    // The initial snapshot starts the field download. Wait for the next
    // playable step before taking a screenshot or sending a counter.
    const { warning } = await waitFor((f) => f.warning);
    const ready = await waitFor((f) => f.warning);
    if (replay) {
      assert.equal(ready.attempt, 1);
      assert.deepEqual(ready.warning, warning);
    }
    assert.equal(ready.warning.followUp, false);
    assert.equal(ready.warning.actor, warning.actor);
    return ready.warning;
  }
  const defend = process.argv.includes("--guard");
  const interrupt = process.argv.includes("--interrupt");
  if (reaction) {
    const first = await waitFor((f) => f.windup === "Call in the debt");
    assert.equal(first.leader, 1);
    assert(first.remaining > first.duration - 0.4);
    await shot("warning");
    const stopped = await waitFor((f) =>
      f.hits.some(
        ([actor, kind, target]) =>
          actor === "0" && kind === "interrupt" && target === "lock_captain",
      ),
    );
    assert.equal(stopped.focus, "lock_scribe");
    assert.equal(stopped.leader, 1);
    assert(!stopped.windup);
    assert.equal(stopped.message, "Interrupted • " + first.windup);
    await page.waitForTimeout(150);
    await shot("stopped");
    console.log("PASS companion interrupt after visible warning");
  } else if (kiln) {
    const first = await waitFor(() => true);
    const marker = first.events.find((e) => e.kind === "caldera");
    assert.equal(first.leader, 0);
    assert.equal(marker?.passive, true);
    assert.equal(marker.age, 0.5);
    assert.equal(marker.duration, 5);
    const pulse = (e) =>
      e.actor === marker.actor &&
      e.kind === "attack" &&
      e.passive &&
      e.amount > 0;
    const tick = await waitFor((f) => f.events.some(pulse));
    assert(tick.events.filter(pulse).every((e) => !e.projectile));
    await shot("kiln");
    await page.waitForTimeout(4600);
    await shot("cooled");
    assert.equal(
      trace.flatMap((f) => f.events).filter((e) => e.kind === "caldera").length,
      1,
    );
    assert.deepEqual(errors, []);
    console.log("PASS · Rook’s fire resumes without another projectile");
  } else if (diveStudy) {
    for (const name of ["dive-0", "dive-6"]) {
      const deadline = Date.now() + 24000;
      while (!diveFrames.has(name) && !errors.length && Date.now() < deadline)
        await page.waitForTimeout(50);
      assert.deepEqual(errors, []);
      assert(diveFrames.has(name), "Missing " + name);
      const pose = diveFrames.get(name);
      assert(pose.charge >= 0.42 && pose.charge <= 0.68 && pose.radius > 0);
      assert.deepEqual(pose, diveFrames.get("dive-0"));
      await page.evaluate(
        () =>
          new Promise((resolve) =>
            requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
          ),
      );
      await page.screenshot({ path: join(dir, name + ".png") });
      await page.evaluate((label) => {
        window.benchmarkCaptured = label;
      }, name);
    }
    const difference = execFileSync(
      "magick",
      [
        join(dir, "dive-0.png"),
        join(dir, "dive-6.png"),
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
      Number(difference) > 0.004,
      "Missing visible warning change " + difference,
    );
    console.log("PASS matched dive", JSON.stringify(diveFrames.get("dive-6")));
  } else if (process.argv.includes("--handoff-run")) {
    await waitFor(() => recipes.frames >= 4);
    const step = (match) =>
      page.waitForRequest(
        (r) => r.url().includes("/step?") && match(r.postDataJSON()),
        { timeout: 8000 },
      );
    const moving = ({ dx, dz }) => Math.hypot(dx, dz) > 0.9;
    const started = step(moving);
    await page.mouse.click(620, 350, { button: "middle" });
    await started;
    await shot("running");
    const switching = step((r) => r.leader === 2);
    await page.keyboard.press("F3");
    const handoff = (await switching).postDataJSON();
    assert.equal(Math.hypot(handoff.dx, handoff.dz), 0, "Inherited auto-run");
    await waitFor((f) => f.leader === 2);
    for (let i = 0; i < 3; i++) {
      const next = (await step(() => true)).postDataJSON();
      assert.equal(Math.hypot(next.dx, next.dz), 0);
    }
    await shot("healer");
    let transferred = false;
    const transfer = async (route) => {
      const request = route.request().postDataJSON();
      if (transferred || !moving(request)) return route.continue();
      transferred = true;
      await route.continue({
        postData: JSON.stringify({ ...request, leader: 0 }),
      });
    };
    await page.route("**/step?*", transfer);
    await page.mouse.click(620, 350, { button: "middle" });
    await waitFor((f) => transferred && f.leader === 0);
    const returned = (await step(() => true)).postDataJSON();
    assert.equal(Math.hypot(returned.dx, returned.dz), 0, "Server handoff");
    await page.unroute("**/step?*", transfer);
    await shot("returned");
    const resumed = step(moving);
    await page.keyboard.down("w");
    await resumed;
    await page.keyboard.up("w");
    assert.deepEqual(errors, []);
    console.log("PASS · Handoff stops auto-run and preserves manual movement");
  } else if (process.argv.includes("--fallen-receipt")) {
    await waitFor(() => recipes.frames >= 4);
    let updates = 0;
    await page.route("**/step?*", async (route) => {
      const response = await route.fetch();
      const json = await response.json();
      if (updates === 0) json.loot_receipt = ["+6 gold", "Bread ×2"];
      if (updates >= 2) {
        json.party[0].hp = 0;
        json.leader = 1;
      }
      await route.fulfill({ response, json });
      updates++;
    });
    await waitFor((f) => f.leader === 1);
    await page.waitForTimeout(350);
    await shot("control");
    await page.waitForTimeout(2950);
    await shot("resumed");
    assert(updates >= 4);
    assert.deepEqual(errors, []);
    console.log("PASS · Injected a leader loss during a loot receipt");
  } else if (process.argv.includes("--handoff-race")) {
    let fallen = false;
    let delivered = 0;
    const commands = [];
    await page.route("**/step?*", async (route) => {
      const request = route.request().postDataJSON();
      if (request.action || request.leader === 1) commands.push(request);
      const response = await route.fetch();
      const json = await response.json();
      const ally = json.party[1];
      if (fallen) {
        ally.hp = 0;
        ally.help_up = "Help up";
        ally.aid = { state: "help", detail: "Help up" };
      } else {
        ally.hp = ally.max_hp;
        delete ally.help_up;
        delete ally.aid;
      }
      await route.fulfill({ response, json });
      delivered++;
    });
    const settle = async () => {
      const start = delivered;
      for (let i = 0; i < 200 && delivered < start + 3; i++)
        await page.waitForTimeout(40);
      assert(delivered >= start + 3);
    };
    await settle();
    await page.mouse.move(55, 115);
    for (const down of [true, false]) {
      await page.mouse.down();
      fallen = down;
      await settle();
      await shot(down ? "fallen" : "revived");
      await page.mouse.up();
      await settle();
      assert.deepEqual(commands, []);
    }
    await page.mouse.click(55, 115);
    await waitFor((f) => f.leader === 1);
    assert.equal(commands.length, 1);
    assert.equal(commands[0].leader, 1);
    assert.deepEqual(errors, []);
    console.log("PASS · Fresh click required after a fall or revival");
  } else if (lastChance) {
    const opening = await waitFor((f) => f.fatalHit);
    assert.equal(opening.leader, 0);
    assert.equal(opening.hp[1], 1);
    assert(opening.guardReady);
    assert.equal(opening.counter, undefined);
    await waitFor(() => recipes.frames >= 4);
    await page.waitForTimeout(250);
    await shot("last-chance");
    assert(trace.at(-1).fatalHit);
    if (portrait) await page.touchscreen.tap(46, phone ? 86 : tall ? 130 : 77);
    else await page.keyboard.press("F2");
    const takeover = await waitFor((f) => f.leader === 1);
    assert(takeover.fatalHit);
    assert(takeover.dodgeExit);
    await page.waitForTimeout(120);
    await shot("way-out");
    const stick = portrait ? await browser.newCDPSession(page) : null;
    try {
      if (stick) {
        const [x, y] = phone ? [62, 612] : tall ? [117, 845] : [70, 935];
        await stick.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [{ x, y }],
        });
        await stick.send("Input.dispatchTouchEvent", {
          type: "touchMove",
          touchPoints: [{ x, y: y - 60 }],
        });
      } else await page.keyboard.down("w");
      const escaped = await waitFor((f) => !f.fatalHit);
      assert(escaped.blot > 0);
      assert.notDeepEqual(escaped.rookPosition, takeover.rookPosition);
    } finally {
      if (stick) {
        await stick.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
        await stick.detach();
      } else await page.keyboard.up("w");
    }
    assert.equal(trace.at(-1).hp[1], 1);
    await shot("clear");
    const safe = await waitFor((f) => !f.blot);
    assert.equal(safe.hp[1], 1);
    assert.deepEqual(safe.rookPosition, trace.at(-3).rookPosition);
    assert(!trace.some((f) => f.guarding));
    assert.deepEqual(errors, []);
    console.log("PASS handoff and escape at 1 HP");
  } else if (rescue) {
    const opening = await waitFor((f) => f.totals?.[1] > 0);
    assert.equal(opening.leader, 2);
    assert.equal(opening.mira.reason, "Direct control");
    assert.equal(opening.exposed, 3);
    assert.deepEqual(opening.totals, [0, 76, 0]);
    await waitFor(() => recipes.frames >= 4);
    await page.waitForTimeout(300);
    await shot("rescue");
    assert.equal(trace.at(-1).exposed, 3);
    if (tall) await page.touchscreen.tap(60, 130);
    else await page.keyboard.press("F2");
    const switched = await waitFor((f) => f.leader === 1);
    assert.equal(switched.mira.switch, "auto");
    assert.equal(switched.mira.active, "boss");
    assert.equal(switched.walk, 0);
    await waitFor(
      (f) => f.leader === 1 && f.mira.channel?.cast === "Springwell",
    );
    await page.waitForTimeout(250);
    await shot("transferred");
    const healed = await waitFor((f) => f.hp[1] !== opening.hp[1]);
    assert.equal(healed.leader, 1);
    assert(
      healed.hits.some(
        ([actor, kind, target, amount]) =>
          actor === "2" && kind === "mend" && target === "1" && amount < 0,
      ),
    );
    assert(healed.hp[1] >= opening.totals[1] + 1);
    assert.deepEqual(healed.totals, [0, 0, 0]);
    await shot("rescued");
    const survived = await waitFor((f) =>
      f.hits.some(
        ([actor, , target, amount]) =>
          actor === opening.focus && target === "1" && amount > 0,
      ),
    );
    assert.equal(survived.leader, 1);
    assert(survived.hp[1] > 0);
    await shot("survived");
    assert.deepEqual(errors, []);
    console.log("PASS rescue", switched.mira.label);
  } else if (ripple) {
    const opening = await waitFor((f) => f.chain?.total);
    const { hp, next = 0, total } = opening.chain;
    assert(refund ? next === 0 : next > 0);
    assert(next < total && total < hp);
    assert(!opening.chain.lethal && !opening.chain.fatal);
    await page.mouse.move(75, 36);
    await page.waitForTimeout(420);
    await shot(refund ? "refund" : "ripple");
    const second = await waitFor((f) => f.chain?.next && !f.chain.total);
    assert.equal(second.chain.hp, hp - next);
    assert.equal(second.chain.next, total - next);
    assert(!second.chain.lethal);
    await page.waitForTimeout(180);
    await shot("rippling");
    const survived = await waitFor((f) => f.chain?.hp < hp - next);
    assert.equal(survived.chain.hp, hp - total);
    await shot("survived");
    assert.deepEqual(errors, []);
    console.log(
      refund ? "PASS Ripple refund" : "PASS Ripple",
      opening.chain,
      survived.chain,
    );
  } else if (chain) {
    const opening = await waitFor((f) => f.chain?.fatal);
    if (healDeadline) assert.equal(opening.autoHeal, undefined);
    assert.equal(opening.chain.total, opening.chain.hp);
    assert(opening.chain.next > 0 && opening.chain.next < opening.chain.hp);
    assert(!opening.chain.lethal);
    if (doubleCircle) {
      const frame = await waitFor((f) => f.impact < 1.8);
      assert.equal(frame.leader, 0);
      assert.equal(frame.incoming, "lock_captain");
      assert(frame.exposed & 1);
      assert.equal(frame.rings.length, 2);
      assert.notEqual(frame.rings[0][1], frame.rings[1][1]);
      const { x, z } = frame.dodgeExit;
      const [px, pz] = frame.position;
      for (const [, cx, cz, radius] of frame.rings) {
        assert(Math.hypot(px - cx, pz - cz) < radius);
        assert(Math.hypot(x - cx, z - cz) > radius);
      }
      const distance = Math.hypot(x - px, z - pz).toFixed(1);
      await page.screenshot({ path: join(dir, "overlap.png") });
      const captured = trace.at(-1);
      await waitFor(() => trace.at(-1) !== captured);
      assert.deepEqual(trace.at(-1).rings, frame.rings);
      assert.deepEqual(trace.at(-1).dodgeExit, frame.dodgeExit);
      if (escapeRings) {
        const outside = ([a, b]) =>
          frame.rings.every(
            ([, cx, cz, radius]) => Math.hypot(a - cx, b - cz) > radius,
          );
        if (arrow) {
          if (tall) await page.touchscreen.tap(516, 661);
          else await page.mouse.click(673, 444);
        } else if (tall) await page.touchscreen.tap(603, 845);
        else await page.mouse.click(769, 574);
        const walked = await waitFor((f) => f.walkTo || !f.timers[0]);
        assert(walked.walkTo, "Ground input never reached the field");
        const [gx, gz] = walked.walkTo;
        if (arrow)
          assert(Math.hypot(gx - x, gz - z) < 0.01, "Missed the escape marker");
        const alignment =
          ((gx - px) * (x - px) + (gz - pz) * (z - pz)) /
          (Math.hypot(gx - px, gz - pz) * Math.hypot(x - px, z - pz));
        assert(alignment > 0.97 && outside(walked.walkTo), walked.walkTo);
        const clear = await waitFor((f) => outside(f.position) || !f.timers[0]);
        assert(
          clear.timers.every((time) => time > 0),
          "First blast landed",
        );
        assert.deepEqual(clear.rings, []);
        await shot("outside");
        const first = await waitFor((f) => !f.timers[0]);
        assert(first.timers[1] > 0);
        const second = await waitFor((f) => !f.timers[1]);
        for (const f of trace.slice(0, trace.indexOf(second) + 1)) {
          assert.equal(f.leader, 0);
          assert.equal(f.hp[0], opening.hp[0]);
        }
        assert(outside(first.position) && outside(second.position));
        await shot("survived");
        console.log("PASS escaped", walked.walkTo, clear.timers, second.hp[0]);
      } else {
        const late = await waitFor((f) => !f.dodgeExit);
        assert(late.impact > 0 && late.impact < frame.impact);
        assert.equal(late.leader, frame.leader);
        assert.deepEqual(late.rings, frame.rings);
        await waitFor((f) => f !== late);
        await shot("route-withdrawn");
        const current = trace.at(-1);
        assert(current.impact > 0 && !current.dodgeExit);
        assert.deepEqual(current.rings, late.rings);
        assert.equal(current.counter, "interrupt");
        assert.equal(current.focus, "lock_scribe");
        await useSkill("5");
        const stopped = await waitFor((f) => f.stunLeft > 0 || !f.chain.hp);
        assert(stopped.stunLeft > 0 && !stopped.chain.fatal);
        assert(
          stopped.hits.some(
            ([, kind, target]) =>
              kind === "interrupt" && target === current.focus,
          ),
        );
        const survivor = await waitFor((f) => f.chain.hp < frame.chain.hp);
        assert(survivor.chain.hp > 0);
        await shot("countered");
        console.log("PASS route withdrawn before impact", current.impact);
      }
      assert.deepEqual(errors, []);
      console.log(`PASS · inspect Clear both circles ${distance} m`);
    } else if (process.argv.includes("--break-chain")) {
      assert.equal(opening.focus, "lock_scribe");
      assert.equal(opening.incoming, "lock_captain");
      const readyBy = Date.now() + 60000;
      while (recipes.frames < 4 && Date.now() < readyBy)
        await page.waitForTimeout(25);
      assert(recipes.frames >= 4);
      await page.waitForTimeout(350);
      await shot("warning");
      if (groupChain) {
        const view = trace.at(-1);
        assert.equal(view.exposed, 7);
        assert.deepEqual(view.totals, [74, 76, 0]);
      }
      if (tall) await page.touchscreen.tap(527, 318);
      else if (process.argv.includes("--hold-warning")) {
        await page.mouse.move(1100, 296);
        await page.waitForTimeout(120);
        await shot("hover");
        await page.mouse.down();
        await page.waitForTimeout(60);
        await page.mouse.up();
      } else await page.mouse.click(1100, 296);
      const selected = await waitFor(
        (f) => f.focus === opening.incoming || f.chain.hp < opening.chain.hp,
      );
      assert.equal(selected.focus, opening.incoming);
      assert.equal(selected.counter, "interrupt");
      await useSkill("5");
      const broken = await waitFor(
        (f) => f.stunLeft > 0 || f.chain.hp < opening.chain.hp,
      );
      assert(broken.stunLeft > 0);
      assert(
        broken.hits.some(
          ([actor, kind, target]) =>
            actor === "0" &&
            kind === "interrupt" &&
            target === opening.incoming,
        ),
      );
      assert.equal(broken.chain.hp, opening.chain.hp);
      assert(!broken.chain.fatal);
      if (healDeadline) {
        assert(broken.autoHeal > 0);
        await page.waitForTimeout(180);
      }
      if (groupChain) assert.deepEqual(broken.totals, [0, 0, 0]);
      await shot("stopped");
      assert.equal(broken.walk, 0);
      assert.equal(broken.chain.next, opening.chain.hp - opening.chain.next);
      const survivor = await waitFor(
        (f) =>
          f.chain.hp === 0 ||
          f.hits.some(
            ([actor, , target, amount]) =>
              actor === opening.focus &&
              target === "0" &&
              amount === broken.chain.next,
          ),
      );
      assert(survivor.chain.hp > 0);
      assert.equal(survivor.walk, 0);
      assert.deepEqual(errors, []);
      console.log("PASS interrupted chain", survivor.chain.hp);
    } else {
      const touch = portrait ? await browser.newCDPSession(page) : null;
      if (touch)
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [{ x: 55, y: 44 }],
        });
      else await page.mouse.move(75, 36);
      await page.waitForTimeout(750);
      await shot("chain");
      if (touch)
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
      const second = await waitFor((f) => f.chain?.lethal && !f.chain.total);
      assert.equal(second.chain.hp, opening.chain.hp - opening.chain.next);
      assert.equal(second.chain.next, second.chain.hp);
      await shot("follow-up");
      const fallen = await waitFor((f) => f.chain?.hp === 0);
      assert(!fallen.chain.total && !fallen.chain.fatal);
      assert.deepEqual(errors, []);
      console.log("PASS chain", opening.chain, second.chain);
    }
  } else if (melee) {
    await waitFor((f) => f.leader === 1 && trace.length >= 5);
    await page.waitForTimeout(650);
    await shot("vara");
    const settled = trace.length - 1;
    await page.keyboard.press("F3");
    await waitFor((f) => f.leader === 2);
    await page.waitForTimeout(650);
    await shot("mira");
    const samples = trace.slice(settled);
    assert.equal(samples[0].leader, 1);
    assert.equal(samples.at(-1).leader, 2);
    for (const f of samples) {
      assert.deepEqual(f.party, ["alden", "vara", "mira"]);
      assert(f.combat && f.tank < 2.3 && f.striker < 2.55 && f.healer > 4.5);
      assert(f.gap >= 1.1, "Melee companions overlap");
    }
    assert.deepEqual(errors, []);
    console.log(
      "PASS · melee handoff",
      samples.length,
      "samples",
      samples.at(-1),
    );
  } else if (lockjaw) {
    const start = await waitFor((f) => f.warning);
    assert.equal(start.target, groundSpell.actor);
    assert.equal(start.party.length, 3);
    checkTown();
    assert.equal(start.warning.phase, lockjawPhase);
    assert.equal(start.warning.cast, surge.name);
    assert.equal(start.warning.radius, surge.radius);
    await shot("surge");
    const peak = await waitFor((f) => !f.warning || f.warning.remaining < 0.65);
    assert(peak.warning && peak.warning.remaining > 0);
    await shot("peak");
    if (lockjawPhase === 3) {
      const echo = await waitFor((f) => !f.warning || f.warning.followUp);
      assert(echo.warning?.followUp);
      await shot("aftershock");
      await useSkill("5");
    }
    const after = await waitFor((f) => !f.warning);
    if (lockjawPhase === 3) assert(after.interrupted);
    assert(after.party.every(([, , hp]) => hp > 0));
    assert.equal(after.target, groundSpell.actor);
    await page.waitForTimeout(180);
    await shot("after");
    assert.deepEqual(errors, []);
    console.log("PASS · Party held Lockjaw through " + surge.name);
  } else if (groundSpell?.label === "party-vent") {
    const first = await openingWarning();
    assert(first.clear && first.pulseRisk && first.pulseRadius > 0);
    assert.equal(first.leader, 0);
    await page.waitForTimeout(250);
    await shot("next-blast");
    if (portrait) await page.touchscreen.tap(43, 124);
    else await page.keyboard.press("F3");
    const switched = await waitFor(
      (f) => !f.warning || f.warning.leader === 2 || f.waves.length,
    );
    assert.equal(switched.warning?.cast, first.cast);
    assert(switched.warning.pulseRisk && switched.warning.cue !== first.cue);
    await shot("companion");
    const safe = await waitFor((f) => !f.warning?.pulseRisk);
    assert(safe.warning?.clear && safe.warning.cast === first.cast);
    await page.waitForTimeout(120);
    await shot("both-clear");
    assert.deepEqual(errors, []);
    console.log("PASS", first.cue, switched.warning.cue, safe.warning.cue);
  } else if (groundSpell) {
    const warning = await openingWarning();
    assert.equal(warning.cast, groundSpell.cast);
    assert.equal(warning.pulseRadius, groundSpell.habitat?.pulse?.radius);
    assert(warning.radius > 0);
    const dodge = process.argv.includes("--dodge");
    const catchPulse = process.argv.includes("--catch-pulse");
    if (catchPulse) assert(dodge && portrait && warning.pulseRadius);
    const strafe =
      groundSpell.habitat?.pulse || groundSpell.opener?.travel === 0
        ? "q"
        : "e";
    const outside = ({ position: [x, z] }, ring = warning) =>
      Math.hypot(x - ring.x, z - ring.z) > ring.radius;
    assert.equal(trace[0].predicted > 0, !flank);
    const stick = dodge && portrait ? await browser.newCDPSession(page) : null;
    if (stick) {
      await stick.send("Input.dispatchTouchEvent", {
        type: "touchStart",
        touchPoints: [
          { x: warning.pulseRadius && !catchPulse ? 36 : 104, y: 936 },
        ],
      });
    } else if (dodge) await page.keyboard.down(strafe);
    await shot("warning");
    if (process.argv.includes("--windup")) {
      assert(!flank && !dodge);
      for (const [fraction, stage] of [
        [0.5, "windup"],
        [0.22, "peak"],
      ]) {
        const sample = await waitFor(
          (f) =>
            !f.warning || f.warning.remaining <= warning.remaining * fraction,
        );
        assert(sample.warning && sample.warning.remaining > 0);
        await shot(stage);
      }
    }
    if (groundSpell.flag === "rush") assert.equal(warning.travel, 0.64);
    if (groundSpell.flag === "spill" && process.argv.includes("--stacked"))
      assert.equal(warning.cue, "Spread · 3 inside · +4 power");
    if (groundSpell.flag === "rigging-echo") {
      assert.equal(warning.effect, groundSpell.label);
      assert.equal(warning.radius, 3.1);
      if (process.argv.includes("--stacked"))
        assert.equal(warning.cue, "Spread · 3 inside · +6 power");
    }
    if (groundSpell.opener) {
      assert.equal(warning.actor, groundSpell.actor);
      if (groundSpell.habitat)
        assert.equal(warning.effect, groundSpell.habitat.motion);
      else assert.equal(warning.travel ?? 0, groundSpell.opener.travel);
      assert.equal(warning.cue, groundSpell.opener.warning);
    }
    if (["rush", "rail"].includes(groundSpell.flag) && !dodge) {
      for (const [left, stage] of [
        [1.05, "brace"],
        [0.45, "charge"],
      ]) {
        const frame = await waitFor(
          (f) => !f.warning || f.warning.remaining <= left,
        );
        assert(frame.warning);
        await shot(stage);
      }
    }
    if (groundSpell.label === "dive" && !dodge) {
      const rise = await waitFor(
        (f) => !f.warning || f.warning.remaining <= warning.remaining * 0.48,
      );
      assert(rise.warning && rise.warning.remaining > 0);
      await shot("rise");
    }
    if (flank) {
      assert(trace[0].range > 7);
      const flanked = await waitFor((f) => f.range < 7 || !f.warning);
      assert(flanked.warning && flanked.range >= 4.5);
      console.log(
        "Healer range",
        trace[0].range,
        flanked.range,
        flanked.warning.remaining,
      );
      await shot("flank");
    }
    if (dodge) {
      const safe = await waitFor((f) => outside(f) || !f.warning);
      if (stick)
        await stick.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
      else await page.keyboard.up(strafe);
      assert.equal(safe.predicted, 0);
      assert(
        safe.warning && outside(safe),
        `did not clear the ${warning.cast} warning`,
      );
      if (groundSpell.opener) assert.equal(safe.warning.clear, true);
      else await page.waitForTimeout(75);
      await shot("outside");
    }
    const released = await waitFor((f) => f.waves.length || !f.warning);
    assert.equal(released.waves.length, 1);
    const [wave] = released.waves;
    assert.equal(wave.label, groundSpell.label);
    if (flank) {
      for (const frame of trace) {
        assert(outside({ position: frame.healer }));
        assert.deepEqual(frame.position, trace[0].position);
        if (frame === released) break;
      }
    }
    assert.equal(outside(released), dodge || flank);
    assert.equal(released.hp < trace[0].hp, !dodge && !flank);
    if (!dodge && !flank)
      assert.equal(released.hp, Math.max(0, trace[0].hp - trace[0].predicted));
    for (const key of ["actor", "x", "z", "radius"])
      assert.equal(wave[key], warning[key]);
    let impact = released;
    if (groundSpell.spill && !dodge) {
      const spill = released.warning;
      assert.equal(trace[0].spillOrigin, undefined);
      assert.equal(released.spillOrigin, warning.radius);
      assert.equal(spill.cast, groundSpell.spill);
      assert.equal(spill.effect, "acid");
      assert(spill.radius > warning.radius);
      for (const key of ["actor", "x", "z"])
        assert.equal(spill[key], warning[key]);
      const middle = await waitFor(
        (f) => !f.warning || f.warning.remaining <= spill.remaining * 0.55,
      );
      assert.equal(middle.spillOrigin, warning.radius);
      await shot("spill");
      impact = await waitFor((f) => f.waves.length || !f.warning);
      assert.equal(impact.warning, null);
      assert.equal(impact.spillOrigin, undefined);
      assert(middle.predicted > 0);
      assert.equal(impact.hp, Math.max(0, middle.hp - middle.predicted));
      assert.equal(impact.waves.length, 1);
      assert.equal(impact.waves[0].label, "acid");
      for (const key of ["actor", "x", "z", "radius"])
        assert.equal(impact.waves[0][key], spill[key]);
    } else if (groundSpell.habitat?.pulse) {
      const pulse = released.warning;
      assert.equal(released.stunLeft, 0);
      assert.equal(pulse.cast, groundSpell.habitat.pulse.name);
      assert.equal(pulse.radius, groundSpell.habitat.pulse.radius);
      assert.equal(pulse.effect, "vent_pulse");
      assert.equal(pulse.pulseRadius, undefined);
      assert.deepEqual([pulse.x, pulse.z], released.enemyPosition);
      if (catchPulse) {
        assert(!pulse.clear && !outside(released, pulse));
        assert(released.predicted > 0);
      } else if (dodge) {
        assert.equal(pulse.clear, true);
        assert(outside(released, pulse));
      }
      await shot("pulse");
      if (process.argv.includes("--windup")) {
        for (const [fraction, stage] of [
          [0.4, "pulse-brace"],
          [0.16, "pulse-release"],
        ]) {
          const sample = await waitFor(
            (f) =>
              !f.warning || f.warning.remaining <= pulse.remaining * fraction,
          );
          assert.equal(sample.warning?.effect, "vent_pulse");
          assert(sample.warning.remaining > 0);
          await shot(stage);
        }
      }
      impact = await waitFor((f) => f.waves.length || !f.warning);
      assert.equal(impact.waves.length, 1);
      assert.equal(impact.waves[0].label, pulse.effect);
      for (const key of ["actor", "x", "z", "radius"])
        assert.equal(impact.waves[0][key], pulse[key]);
      if (catchPulse) {
        assert(!outside(impact, pulse));
        assert.equal(impact.hp, released.hp - released.predicted);
        assert.equal(impact.stunLeft, 0);
      } else if (dodge) {
        assert(outside(impact, pulse));
        assert.equal(impact.hp, trace[0].hp);
      }
    }
    if (groundSpell.opener && dodge && !catchPulse) {
      assert.equal(impact.status, "Stunned");
      assert(
        impact.stunLeft > 0 && impact.stunLeft <= groundSpell.opener.recovery,
      );
      for (const [elapsed, stage] of [
        [0.2, "release"],
        [0.55, "stunned"],
        [0.85, "settled"],
      ]) {
        if (stage === "settled" && elapsed >= impact.stunLeft) continue;
        const state = await waitFor(
          (f) => impact.stunLeft - f.stunLeft >= elapsed,
        );
        assert(
          state.enemyHP > 0 && state.stunLeft > 0,
          "Stun ended before " + stage,
        );
        assert.equal(state.status, "Stunned");
        await shot(stage);
      }
      const recovered = await waitFor(
        (f) => !f.stunLeft && f.status !== "Stunned",
      );
      assert(recovered.enemyHP > 0, "Guardian vanished during recovery");
      await shot("recovery");
    } else {
      for (const [ms, name] of [
        [200, "release"],
        [850, "settled"],
      ]) {
        await page.waitForTimeout(
          Math.max(0, impact.received + ms - Date.now()),
        );
        await shot(name);
      }
      assert.equal(
        trace.flatMap((f) => f.waves).length,
        impact === released ? 1 : 2,
      );
    }
    assert.deepEqual(errors, []);
    if (measureShaders && groundSpell.label === "rockfall" && !flank) {
      const draws = await page.evaluate(() => window.combatProbe.draws);
      console.log("Rockfall draws", draws);
      assert(draws.ground > 0);
      assert.equal(draws.trail, 0);
      assert.equal(draws.projectile, 0);
    }
    if (combatFrames) {
      const { stamps, calls, arrivalMs } = await page.evaluate(() => ({
        stamps: window.sceneFrames,
        calls: window.shaderCalls,
        arrivalMs: window.arrivalMs,
      }));
      const stats = frameStats(stamps);
      let scoreWindow;
      if (scoreDelay) {
        const end = await page.evaluate(
          (url) => performance.getEntriesByName(url)[0]?.responseEnd,
          scoreURL,
        );
        assert(
          end > arrivalMs && end + 500 <= stamps.at(-1),
          "Score must arrive during combat with 500 ms of draws remaining",
        );
        const start = stamps.findLastIndex((t) => t <= end);
        assert(start >= 0, "No draw before score transfer finished");
        const stop = stamps.findIndex((t) => t >= end + 500);
        scoreWindow = {
          delay: scoreDelay,
          responseMs: end - arrivalMs,
          ...frameStats(stamps.slice(start, stop + 1)),
        };
        console.log("Score window", JSON.stringify(scoreWindow));
      }
      console.log("Draws", JSON.stringify({ ...stats, calls: calls.length }));
      writeFileSync(
        join(dir, "frames.json"),
        JSON.stringify({ stats, stamps, calls, arrivalMs, scoreWindow }),
      );
      await page.screenshot({ path: join(dir, "after.jpg"), quality: 88 });
    }
    console.log("PASS", warning.cast, wave);
  } else if (dusk) {
    const ready = await waitFor((f) => trace.length >= 4 && f.target);
    assert.equal(ready.hero, "sol");
    assert.equal(ready.hp, 12);
    await page.keyboard.press("z");
    await shot("ready");
    await useSkill("1");
    const impact = await waitFor((f) =>
      f.events.some((e) => e.kind === "slash"),
    );
    const strike = impact.events.find((e) => e.kind === "slash");
    const drains = impact.events.filter((e) => e.drained_from);
    assert.equal(strike.target, ready.target);
    assert.equal(strike.amount, 8);
    assert.equal(drains.length, 1);
    const [heal] = drains;
    assert.equal(heal.drained_from, strike.target);
    assert.equal(heal.target, strike.actor);
    assert.equal(heal.kind, "mend");
    assert.equal(heal.amount, -2);
    assert.equal(impact.hp, ready.hp - heal.amount);
    const start = Date.now();
    const timings = [];
    for (let i = 0; i < 14; i++) {
      timings.push(Date.now() - start);
      await shot("dusk-" + i);
      await page.waitForTimeout(24);
    }
    assert.deepEqual(errors, []);
    console.log("PASS Dusk Draw", heal, timings);
  } else if (linkedShot) {
    await waitFor((f) => f.leader === 1);
    if (process.argv.includes("--spread")) {
      await page.keyboard.press("h");
      await page.mouse.move(690, 340);
      await page.mouse.down();
      await page.mouse.move(398, 373, { steps: 12 });
      await page.mouse.up();
      await page.waitForTimeout(500);
    } else if (process.argv.includes("--draw")) {
      await page.keyboard.press("h");
      await page.keyboard.press("z");
      await page.mouse.move(400, 350);
      await page.mouse.down();
      await page.mouse.move(812, 312, { steps: 14 });
      await page.mouse.up();
      await page.waitForTimeout(850);
    }
    await shot("ready");
    const moving = process.argv.includes("--strafe");
    if (moving) {
      const [x, z] = trace.at(-1).position;
      await page.keyboard.down("q");
      await waitFor(
        (f) =>
          f.position && Math.hypot(f.position[0] - x, f.position[1] - z) > 0.2,
      );
    }
    await useSkill("3");
    const event = await waitFor((f) => f.flight?.length === 3);
    assert.deepEqual(event.flight, [
      ["1", "watch"],
      ["watch", "archer"],
      [cinders ? "watch" : "archer", cinders || relay ? "briar" : "watch"],
    ]);
    for (let i = 0; i < 17; i++) {
      await shot("bounce-" + i);
      if (moving && i === 3) {
        await page.keyboard.up("q");
        const [x, z] = trace.at(-1).position;
        assert(Math.hypot(x - event.position[0], z - event.position[1]) > 0.5);
      }
      await page.waitForTimeout(40);
    }
    assert.deepEqual(errors, []);
    console.log(cinders ? "PASS Cinder Rain" : "PASS Ricochet", event.flight);
  } else if (lane) {
    const crossing = process.argv.includes("--crossing");
    const throwing = crossing || process.argv.includes("--throw");
    let origin;
    if (throwing) await page.keyboard.press("z");
    for (const style of ["stone", "arrow"]) {
      const event = await waitFor((f) => f.shot === style);
      assert.equal(event.attempt, 1);
      assert(
        event.distance >= 5 && event.distance <= event.reach,
        JSON.stringify(event),
      );
      if (crossing && style === "arrow") {
        const [x, z] = event.position;
        assert(
          Math.abs(z - origin[1]) > 0.35,
          JSON.stringify({ x, z, origin }),
        );
      }
      if (throwing && style === "stone") {
        origin = event.position;
        if (crossing) await page.keyboard.down("w");
        const stop = crossing
          ? page.waitForTimeout(230).then(() => page.keyboard.up("w"))
          : Promise.resolve();
        for (let i = 0; i < 9; i++) {
          await shot("throw-" + i);
          await page.waitForTimeout(28);
        }
        await stop;
      } else await page.waitForTimeout(115);
      await shot(style);
      // The first response is authoritative. A short sequence records
      // the local hand release, contact and recoil on slower frames too.
      if (process.argv.includes("--contacts")) {
        for (let i = 0; i < 5; i++) {
          await page.waitForTimeout(38);
          await shot(style + "-contact-" + i);
        }
      }
    }
    if (measureShaders) {
      const draws = await page.evaluate(() => window.combatProbe.draws);
      console.log("Lane draws", draws);
      assert(draws.projectile > 0);
    }
    if (portrait) await page.touchscreen.tap(72, tall ? 956 : 990);
    else await page.keyboard.press("F8");
    await page.waitForTimeout(420);
    await shot("review");
    if (portrait)
      await page.touchscreen.tap(tall ? 566 : 641, tall ? 752 : 735);
    else await page.mouse.click(784, 500);
    const retry = await waitFor((f) => f.attempt === 2 && f.shot === "stone");
    assert(retry.distance >= 5 && retry.distance <= retry.reach);
    assert.deepEqual(errors, []);
    console.log("PASS · Exchanged shots across an open lane", trace);
  } else if (hybrids) {
    const opening = await waitFor((f) => f.leader === 0);
    assert.deepEqual(opening.party, ["kest", "brin", "alden"]);
    for (const name of ["Lockdown", "Quickstep", "Intercede"])
      assert(opening.skills.includes(name), name);
    assert.deepEqual(
      [opening.icons[0], opening.icons[2], opening.icons[3]],
      ["anchor", "song", "oath"],
    );
    const close = process.argv.includes("--reduced");
    if (close) {
      await page.waitForTimeout(1100);
      await shot("party-wide");
      await page.keyboard.press("z");
    }
    for (const [index, key] of [
      [0, "1"],
      [1, "3"],
      [2, "4"],
      [0, "2"],
    ]) {
      if (phone) await page.touchscreen.tap(46, 33 + index * 53);
      else if (tall) await page.touchscreen.tap(52, 47 + index * 74);
      else if (portrait) await page.touchscreen.tap(43, 30 + index * 47);
      else await page.keyboard.press("F" + (index + 1));
      if (index !== 0 || key === "2") await waitFor((f) => f.leader === index);
      const tapped =
        phone && key === "1"
          ? page.waitForRequest(
              (r) =>
                r.url().includes("/step?") &&
                r.postDataJSON()?.action === opening.commands[0],
              { timeout: 5000 },
            )
          : null;
      if (portrait && !tall)
        await page.touchscreen.tap(211 + 46 * (Number(key) - 1), 973);
      else await useSkill(key);
      if (tapped) await tapped;
      await page.waitForTimeout(650);
      await shot("hybrids-" + key);
    }
    assert.deepEqual(errors, []);
    for (const move of ["anchor", "song", "oath"])
      assert(
        trace.some((f) => f.releases.includes(move)),
        move,
      );
    assert(
      trace.some(
        (f) =>
          f.fast === 3 &&
          f.protected.length === 1 &&
          f.pinned.includes("lock_captain"),
      ),
      "missing simultaneous effects",
    );
    if (process.argv.includes("--ward")) {
      const { ward } = await waitFor((f) => f.ward);
      if (fullBlock) assert(ward.amount === 0 && ward.absorbed === 1);
      else assert(ward.amount > 0 && ward.absorbed > 0);
      assert.equal(ward.target, "0");
      for (const frame of ["contact", "crest", "fade"]) {
        await page.waitForTimeout(70);
        await shot("ward-" + frame);
      }
      assert.deepEqual(errors, []);
    }
    if (process.argv.includes("--sun")) {
      // Wait for a fresh healer shot after handing the front line back to Kest.
      cursor = trace.length;
      await waitFor((f) => f.sun);
      for (const phase of ["lift", "release", "flight", "arrival"]) {
        await page.waitForTimeout(65);
        await shot("sun-" + phase);
      }
      assert.deepEqual(errors, []);
    }
    if (phone) {
      if (process.argv.includes("--inspect-skill")) {
        const input = await page.context().newCDPSession(page);
        const commands = [];
        const record = (request) => {
          if (
            request.url().includes("/step?") &&
            request.postDataJSON()?.action
          )
            commands.push(request.postDataJSON().action);
        };
        page.on("request", record);
        await input.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [{ x: 80, y: 727 }],
        });
        await page.waitForTimeout(780);
        await shot("phone-skill");
        await input.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
        await page.waitForTimeout(250);
        page.off("request", record);
        assert.deepEqual(commands, []);
        await input.detach();
      }
      await page.touchscreen.tap(310, 799);
      await page.waitForTimeout(460);
      await shot("phone-bags");
    }
    if (regalia) {
      const fittings = trace.find((f) => f.fittings)?.fittings;
      assert(fittings, "Missing inventory snapshot");
      const expected = [
        ["kest", "main_hand", "Craghammer", "anchor"],
        ["kest", "off_hand", "Craghammer", "anchor"],
        ["brin", "main_hand", "Longbow", "song"],
        ["alden", "main_hand", "Stonecut", "oath"],
      ];
      if (starters) assert.deepEqual(fittings, []);
      for (const [owner, slot, form, career] of starters ? [] : expected) {
        assert.deepEqual(
          fittings.find(([id, key]) => id === owner && key === slot),
          [owner, slot, form, career],
        );
      }
      for (const [index, owner] of opening.party.entries()) {
        const selected = page.waitForRequest(
          (r) =>
            r.url().includes("/step?") && r.postDataJSON()?.fitting === owner,
          { timeout: 6000 },
        );
        if (index === 0) await page.keyboard.press("i");
        else await page.mouse.click(577, 172);
        await selected;
        await page.mouse.click(670, 240);
        await page.mouse.move(20, 350);
        await page.waitForTimeout(650);
        await shot("regalia-" + owner);
      }
      assert.deepEqual(errors, []);
      console.log("PASS · Equipment portraits", { starters, fittings });
    }
    console.log("PASS · Three signatures and party handoffs");
  } else if (reckoning && (defend || interrupt)) {
    assert(defend !== interrupt && !process.argv.includes("--evade"));
    assert(!portrait || tall, "Use --tall for touch counters");
    const warning = await openingWarning();
    const breakEcho = process.argv.includes("--break-echo");
    if (breakEcho) {
      assert(defend && !replay);
      await shot("primary");
    }
    if (defend) assert(trace.at(-1).guarded.every((covered) => !covered));
    await useSkill(defend ? "2" : "5");
    let covered;
    if (defend) {
      covered = await waitFor((f) => f.guarded.every(Boolean));
      assert(
        covered.predicted.every(
          (loss, i) => loss > 0 && loss < trace[0].predicted[i],
        ),
      );
      await page.waitForTimeout(140);
      await shot("covered");
    }
    const resolved = await waitFor(
      (f) => f.waves.length || f.hits.some(([, kind]) => kind === "interrupt"),
    );
    assert(resolved.wounds.every(([duration]) => !duration));
    if (defend) {
      assert.equal(resolved.waves[0]?.actor, warning.actor);
      assert.deepEqual(
        resolved.hp,
        covered.hp.map((hp, i) => hp - covered.predicted[i]),
      );
      assert(
        resolved.hp.every(
          (hp, i) => hp < trace[0].hp[i] && hp >= trace[0].hp[i] * 0.8,
        ),
      );
      assert(resolved.warning, "Guard still allows an aftershock");
      assert.equal(resolved.warning.followUp, true);
    } else {
      assert(!resolved.warning && !resolved.waves.length);
      assert(resolved.predicted.every((loss) => loss === 0));
      assert.deepEqual(resolved.hp, trace[0].hp);
    }
    await page.waitForTimeout(180);
    await shot(defend ? "guarded" : "interrupted");
    if (breakEcho) {
      await useSkill("5");
      const stopped = await waitFor((f) =>
        f.hits.some(([, kind]) => kind === "interrupt"),
      );
      assert(!stopped.warning && !stopped.waves.length);
      // The healer may already have restored lost health during the cast.
      assert(stopped.hp.every((hp, i) => hp >= resolved.hp[i]));
      const between = trace.slice(trace.indexOf(resolved) + 1, cursor);
      assert(between.every((f) => !f.waves.length));
      assert(
        stopped.hits.some(
          ([, kind, target]) =>
            kind === "interrupt" && target === warning.actor,
        ),
      );
      await page.waitForTimeout(250);
      await shot("broken");
    }
    if (replay) {
      assert.equal(resolved.attempt, 1);
      if (tall) await page.touchscreen.tap(72, 985);
      else await page.keyboard.press("F8");
      await page.waitForTimeout(420);
      await shot("review");
      // The opaque centre of the cast bar excludes the animated background.
      const timer = { clip: { x: 500, y: 104, width: 275, height: 15 } };
      const clock = pauseClock ? await page.screenshot(timer) : null;
      const paused = trace.length;
      await page.waitForTimeout(500);
      assert.equal(trace.length, paused, "Practice menu left combat running");
      if (!tall) {
        const frozen = trace.at(-1).warning;
        assert(frozen, "Expected the second warning behind the menu");
        const panel = { clip: { x: 435, y: 210, width: 410, height: 300 } };
        const review = await page.screenshot(panel);
        await page.keyboard.press("F9");
        await page.waitForTimeout(440);
        assert(
          !review.equals(await page.screenshot(panel)),
          "F9 did not open settings",
        );
        await shot("settings");
        await page.keyboard.press("Escape");
        await page.waitForTimeout(320);
        assert.equal(trace.length, paused, "Settings released practice early");
        await shot("return");
        if (pauseClock) {
          await page.waitForTimeout(2800);
          assert.equal(trace.length, paused);
          await shot("paused");
          assert(
            clock.equals(await page.screenshot(timer)),
            "Paused cast bar changed",
          );
          await page.route(
            "**/step?*",
            async (route) => {
              assert.equal(route.request().postDataJSON().resume_drill, true);
              await page.waitForTimeout(700);
              await shot("pending");
              await route.continue();
            },
            { times: 1 },
          );
        }
        await page.keyboard.press("Escape");
        await waitFor((f) => f === trace[paused]);
        assert.deepEqual(trace[paused].warning, frozen);
        await page.keyboard.press("F8");
        await page.waitForTimeout(300);
      }
      if (tall) await page.touchscreen.tap(566, 752);
      else await page.mouse.click(784, 500);
      const reset = await waitFor((f) => f.attempt === 2);
      assert.deepEqual(reset.hp, trace[0].hp);
      assert.deepEqual(reset.warning, trace[0].warning);
      assert.equal(reset.leader, trace[0].leader);
      const readyAgain = await waitFor((f) => f.attempt === 2 && f.warning);
      assert.deepEqual(readyAgain.warning, reset.warning);
      await useSkill("5");
      const second = await waitFor(
        (f) =>
          f.attempt === 2 && f.hits.some(([, kind]) => kind === "interrupt"),
      );
      assert.deepEqual(second.hp, trace[0].hp);
      assert(!second.warning);
      await page.waitForTimeout(230);
      await shot("second");
      assert.deepEqual(readFileSync(save), original);
      console.log("PASS · Replayed the same cast and interrupted it");
    }
    assert.deepEqual(errors, []);
    console.log("PASS", defend ? "Bulwark" : "Daze", resolved.hp);
  } else if (reckoning) {
    // The disposable save starts in an active cast. Observe the real warning
    // and release over the live transport without advancing combat from JS.
    const warning = await openingWarning();
    assert(warning.radius > 0);
    if (process.argv.includes("--close")) await page.keyboard.press("z");
    await shot("warning");
    const {
      waves,
      warning: echo,
      wounds,
    } = await waitFor((f) => f.waves.some((e) => e.actor === warning.actor));
    const { resonance } = JSON.parse(
      readFileSync(join(root, "shared/field_combat.json"), "utf8"),
    );
    assert(wounds[0][0] > 0 && wounds[0][0] <= resonance.woundSeconds);
    assert.equal(wounds[0][1], resonance.woundPercent);
    const matching = waves.filter((e) => e.actor === warning.actor);
    assert.equal(matching.length, 1);
    assert.equal(matching[0].label, guardian.release);
    for (const key of ["x", "z", "radius"])
      assert.equal(matching[0][key], warning[key]);
    assert.equal(echo?.followUp, true);
    const start = Date.now();
    await page.waitForTimeout(65);
    await shot("release");
    const evade = process.argv.includes("--evade");
    const touch = evade && portrait ? await browser.newCDPSession(page) : null;
    if (evade) {
      assert.equal(echo?.actor, warning.actor);
      if (touch) {
        assert(tall, "Use --tall for the portrait joystick");
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [{ x: 151, y: 860 }],
        });
      } else await page.keyboard.down("ArrowRight");
    }
    try {
      for (const [name, ms] of [
        ["crest", 200],
        ["fade", 395],
        ["cleared", 850],
      ]) {
        await page.waitForTimeout(Math.max(0, ms - (Date.now() - start)));
        await shot(name);
      }
      if (evade) {
        const frame = await waitFor((f) =>
          f.waves.some((e) => e.actor === echo.actor),
        );
        assert.equal(frame.waves.length, 1);
        for (const key of ["x", "z", "radius"])
          assert.equal(frame.waves[0][key], echo[key]);
        assert.equal(frame.waves[0].label, guardian.release);
        const [x, z] = frame.position;
        const gap = Math.hypot(x - echo.x, z - echo.z) - echo.radius;
        assert(gap > 0, "Leader remained inside the aftershock");
        assert(
          !frame.hits.some(
            ([actor, , target]) => actor === echo.actor && target === "0",
          ),
        );
        assert(frame.wounds[0][0] > 0 && frame.wounds[0][0] < wounds[0][0]);
        await shot("evaded");
        console.log("Leader clearance", gap.toFixed(2));
      }
    } finally {
      if (touch)
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
      else if (evade) await page.keyboard.up("ArrowRight");
    }
    assert.deepEqual(errors, []);
    console.log(
      "PASS ·",
      guardian.name,
      "released",
      guardian.release,
      "on the marked ground",
    );
  } else if (afterGuard) {
    const warning = await lead(2);
    assert.equal(warning.pressure.pursued, "0");
    assert.equal(warning.pressure.after_guard, "1");
    assert(warning.pressure.guard_left > 0 && warning.pressure.guard_left <= 4);
    await shot("guarded");
    const exposed = await waitFor((f) => f.pressure?.pursued === "1");
    assert.equal(exposed.pressure.after_guard, undefined);
    assert.equal(exposed.pressure.guard_left, undefined);
    await shot("exposed");
    console.log("PASS Guard expired and the scribe switched to Rook");
  } else if (enemyAim) {
    const striker = await lead(1);
    assert.equal(striker.pressure.challenger, "1");
    assert.equal(striker.threat[1], striker.pressure.threat_pct);
    if (process.argv.includes("--show-orders")) await shot("striker");
    const swap = await lead(2);
    assert.equal(swap.victim, "0");
    assert.equal(swap.pressure.pursued, "0");
    assert.equal(swap.pressure.challenger, "1");
    assert(swap.pressure.threat_pct >= 80 && swap.pressure.threat_pct < 100);
    assert.equal(swap.threat[0], 100);
    const scores = new Map(
      swap.readings[1].map((row) => [row.id, row.percent]),
    );
    assert.equal(scores.size, 2);
    assert.equal(scores.get("lock_scribe"), swap.pressure.threat_pct);
    assert.ok(scores.has("lock_captain"));
    if (!portrait) {
      await page.mouse.move(
        55,
        process.argv.includes("--watch-dps") ? 102 : 32,
      );
      await page.waitForTimeout(400);
    } else if (process.argv.includes("--watch-dps")) {
      const touch = await browser.newCDPSession(page);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchStart",
        touchPoints: [{ x: 43, y: 77 }],
      });
      await page.waitForTimeout(850);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchEnd",
        touchPoints: [],
      });
      await page.waitForTimeout(120);
      assert.equal(trace.at(-1).leader, 2);
    }
    await shot("healer");
    const hit = await waitFor((f) => f.swing);
    assert.equal(hit.leader, 2);
    assert.equal(hit.victim, "0");
    assert.equal(hit.swing.target, hit.victim);
    assert.equal(hit.swing.melee, true);
    assert(!hit.swing.projectile);
    await shot("impact");
    await lead(0);
    if (process.argv.includes("--show-orders")) await shot("tank");
    assert.deepEqual(errors, []);
    console.log("PASS · Scrip struck the tank while the healer led");
  } else if (splitCast) {
    if (hoverRival) {
      assert.equal(trace.at(-1).rival, "0");
      await page.mouse.move(497, 279);
      await page.waitForTimeout(350);
      await shot("rival");
    }
    const casting = await waitFor((f) => !!f.channel);
    assert.equal(casting.castTarget, "lock_captain");
    assert.equal(casting.focus, "lock_scribe");
    await page.waitForTimeout(180);
    await shot("split");
    const impact = await waitFor((f) =>
      f.hits.some(([actor, kind]) => actor === "1" && kind === "spark"),
    );
    assert.equal(impact.castTarget, undefined);
    assert.equal(impact.focus, casting.focus);
    assert(
      impact.hits.some(
        ([actor, kind, target]) =>
          actor === "1" && kind === "spark" && target === casting.castTarget,
      ),
    );
    await page.waitForTimeout(180);
    await shot("resolved");
    if (hoverRival) {
      const windup = await waitFor((f) => !!f.windup);
      assert.equal(windup.focus, casting.focus);
      assert.equal(windup.rival, undefined);
      await page.waitForTimeout(240);
      await shot("windup");
      await page.waitForTimeout(380);
      await shot("countdown");
      const settled = await waitFor((f) => !f.windup);
      assert.equal(settled.focus, casting.focus);
      await page.waitForTimeout(190);
      await shot("released");
    }
    assert.deepEqual(errors, []);
    console.log("PASS · Rook struck the marked enemy without changing focus");
  } else if (splitThreat) {
    await strike(0, "lock_scribe", "boss");
    await shot("secured");
    if (portrait) await page.touchscreen.tap(510, 35);
    else await page.keyboard.press("Tab");
    const onBoss = (f, slot) =>
      f.hits.some(
        ([actor, , target]) => actor === slot && target === "lock_captain",
      );
    const tag = await waitFor((f) => onBoss(f, "0") || onBoss(f, "1"));
    assert(onBoss(tag, "0"), "Rook hit Scrip before the tank");
    const resumed = onBoss(tag, "1")
      ? tag
      : await waitFor((f) => onBoss(f, "1"));
    assert.equal(resumed.focus, "lock_captain");
    assert.equal(resumed.leader, 0);
    assert.equal(resumed.active, "boss");
    assert.equal(resumed.priority, "wounded");
    await shot("claimed");
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Rook hit the secured moth and resumed on Scrip after the tank",
    );
  } else if (detour) {
    const first = await waitFor((f) => f.intercept.time > 0);
    assert(first.intercept.gap > 6);
    await waitFor((f) => f.intercept.time < first.intercept.time - 0.35);
    await shot("passing");
    const arrived = await waitFor(
      (f) => f.intercept.gap < 2.3 || !f.intercept.time,
    );
    assert(arrived.intercept.time > 0, "Tank waited for Stormbreak to expire");
    await shot("intercept");
    await waitFor((f) => !f.intercept.time);
    for (const f of trace.filter((frame) => frame.intercept.time > 0)) {
      assert.equal(f.leader, 1);
      assert.equal(f.focus, "lock_captain");
      assert(!f.intercept.exposed && f.intercept.clearance > 0);
    }
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Alden reached Scrip during Stormbreak with Rook leading",
    );
  } else if (briar) {
    await enterCourt();
    // Let Vesper's live casts resolve without driving any damage skills.
    // Matching on cast name matters when the HP phase changes mid-cast.
    const { foes, resonance } = JSON.parse(
      readFileSync(join(root, "shared/field_combat.json"), "utf8"),
    );
    const spec = foes.warden_hound;
    const labels = new Map(
      spec.phases.map((p) => [p.name, p.release ?? spec.release]),
    );
    const seen = new Set();
    const stop = wildfire || process.argv.includes("--counter");
    let interrupted = false;
    const deadline = Date.now() + 70000;
    while (Date.now() < deadline && seen.size < labels.size) {
      const opening = await waitFor((f) => f.warning || !f.foes[0]?.[1]);
      const warning = opening.warning;
      assert(warning, "Vesper fell before all phases were observed");
      assert(
        !warning.followUp && warning.level < resonance.level,
        "The level-seven court does not trigger a resonance",
      );
      const label = labels.get(warning.cast);
      assert(label && warning.radius > 0);
      if (!seen.has(label)) await shot(label + "-warning");
      if (stop && (!wildfire || label === "briar_fire")) {
        const from = cursor - 1;
        const prompt = wildfire
          ? await waitFor(
              (f) =>
                f.warning?.cast !== warning.cast || f.warning.remaining <= 0.7,
            )
          : opening;
        assert.equal(prompt.warning?.cast, warning.cast);
        assert.equal(prompt.counter, "interrupt");
        console.log("Daze", warning.cast, prompt.warning.remaining, "s left");
        await useSkill("5");
        const broken = await waitFor((f) =>
          f.hits.some(
            ([, kind, target]) =>
              kind === "interrupt" && target === warning.actor,
          ),
        );
        assert(!broken.warning);
        await shot("briar-broken");
        await waitFor(
          (f) => f.received > opening.received + warning.remaining * 1000 + 350,
        );
        assert(
          trace.slice(from, cursor).every((f) => !f.waves.length),
          "Interrupted warning released a wave",
        );
        await shot("briar-suppressed");
        console.log(`PASS · Interrupted ${warning.cast} without a release`);
        interrupted = true;
        break;
      }
      // Aid the tank without interrupting the warning.
      await useSkill("2");
      const resolved = await waitFor((f) => f.waves.length || !f.warning);
      assert.equal(resolved.waves.length, 1);
      const wave = resolved.waves[0];
      assert.equal(wave.actor, warning.actor);
      assert.equal(wave.label, label);
      for (const key of ["x", "z", "radius"])
        assert.equal(wave[key], warning[key]);
      assert(!resolved.warning, "Unexpected follow-up warning");
      assert(
        resolved.hits.some(
          ([actor, kind, , loss]) =>
            actor === warning.actor && kind === "hit" && loss > 0,
        ),
        "No impact on the standing party",
      );
      if (seen.has(label)) continue;
      seen.add(label);
      for (const [name, ms] of [
        ["start", 65],
        ["crest", 210],
        ["fade", 410],
        ["clear", 850],
      ]) {
        await page.waitForTimeout(
          Math.max(0, ms - (Date.now() - resolved.received)),
        );
        await shot(label + "-" + name);
        console.log(
          label,
          name,
          Date.now() - resolved.received,
          "ms after event reception",
        );
      }
    }
    if (stop) assert(interrupted, "Missing requested counter");
    else {
      assert.deepEqual(seen, new Set(labels.values()));
      console.log(
        "PASS · Vesper released all three announced marks on the live party",
      );
    }
    assert.deepEqual(errors, []);
  } else if (preview) {
    await waitFor(() => recipes.frames >= 4);
    const before = trace.at(-1);
    assert.equal(before.scout, previewTarget);
    assert(!before.combat && !before.focus);
    assert(before.name && before.level > 0 && before.distance > 0);
    console.log("Preview", before);
    if (steward && !tall) {
      const { width, height } = page.viewportSize();
      const x = Math.round(width * 0.84);
      const y = Math.round(height * 0.54);
      await page.mouse.move(x, y);
      await page.mouse.down();
      await page.mouse.move(x - 524, y - 47, { steps: 16 });
      await page.mouse.up();
    }
    await page.waitForTimeout(200);
    await shot("preview");
    const hovering = process.argv.includes("--hover-target");
    if (hovering) {
      assert(!tall && !steward && !belfry);
      const start = trace.length;
      await page.mouse.move(639, 158);
      await page.waitForTimeout(500);
      await shot("hover");
      await page.mouse.move(910, 408);
      await page.waitForTimeout(240);
      await shot("clear");
      await page.mouse.move(639, 158);
      await page.waitForTimeout(300);
      assert(trace.length > start + 1);
      for (const frame of trace.slice(start)) {
        assert(!frame.focus && !frame.closing && !frame.combat);
        assert.deepEqual(frame.position, before.position);
      }
      await page.mouse.click(639, 158);
    } else if (tall) await page.touchscreen.tap(550, 184);
    else await page.keyboard.press("Tab");
    const selected = await waitFor((f) => !!f.focus);
    assert.equal(selected.focus, before.scout);
    const start = cursor - 1;
    if (steward && tall) await page.keyboard.press("End");
    await page.waitForTimeout(900);
    assert(trace.length > start + 2);
    for (const frame of trace.slice(start)) {
      assert.equal(frame.focus, before.scout);
      assert.equal(Boolean(frame.scouting), !hovering);
      assert(!frame.scout && !frame.closing && !frame.combat);
      assert.deepEqual(frame.position, before.position);
    }
    await shot("selected");
    if (hovering) {
      await page.mouse.click(639, 158, { button: "right" });
      const attack = await waitFor((f) => f.closing || f.combat);
      assert.equal(attack.focus, before.scout);
      await shot("attack");
    } else if (process.argv.includes("--inspect-skill")) {
      const orders = [];
      const collect = (request) => {
        if (request.method() === "POST" && request.url().includes("/step?")) {
          const { action, target } = request.postDataJSON();
          if (action || target) orders.push({ action, target });
        }
      };
      page.on("request", collect);
      if (tall) {
        const touch = await browser.newCDPSession(page);
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [{ x: 331, y: 1036 }],
        });
        await page.waitForTimeout(700);
        await shot("skill");
        await touch.send("Input.dispatchTouchEvent", {
          type: "touchEnd",
          touchPoints: [],
        });
      } else {
        await page.mouse.move(595, 646);
        await page.mouse.move(601, 650, { steps: 3 });
        await page.waitForTimeout(380);
        await shot("skill");
      }
      await page.waitForTimeout(300);
      page.off("request", collect);
      assert.deepEqual(orders, []);
      assert.equal(trace.at(-1).focus, before.scout);
    }
    assert.deepEqual(errors, []);
    console.log(
      hovering
        ? "PASS · Hover, select and attack"
        : "PASS · Preview matched selection without pursuit",
    );
  } else if (heritageCounter) {
    await enterCourt();
    const prompt = await waitFor((f) => f.counter === "quake");
    assert.equal(prompt.focus, "vault_hound");
    await shot("bell");
    await useSkill("9");
    const broken = await waitFor((f) => f.stunLeft > 0);
    assert.equal(broken.focus, "vault_hound");
    assert(!broken.counter && !broken.warning);
    await shot("broken");
    assert.deepEqual(errors, []);
    console.log("PASS · Sol interrupted Vesper with Cloister Bell");
  } else if (court) {
    const opening = await enterCourt();
    if (process.argv.includes("--inspect-party")) {
      assert(tall && engine === chromium);
      const touch = await browser.newCDPSession(page);
      const orders = [];
      const collect = (request) => {
        if (request.method() === "POST" && request.url().includes("/step?")) {
          const { action } = request.postDataJSON();
          if (action) orders.push(action);
        }
      };
      page.on("request", collect);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchStart",
        touchPoints: [{ x: 118, y: 195 }],
      });
      await page.waitForTimeout(630);
      await waitFor((f) => f.counter === "interrupt");
      await page.waitForTimeout(120);
      await shot("member");
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchEnd",
        touchPoints: [],
      });
      await page.waitForTimeout(400);
      await shot("released");
      page.off("request", collect);
      assert.deepEqual(orders, []);
      assert.equal(trace.at(-1).leader, opening.leader);
      assert.equal(trace.at(-1).focus, "vault_hound");
    }
    if (process.argv.includes("--counter")) {
      await waitFor((f) => f.counter === "interrupt");
      await page.waitForTimeout(120);
      await shot("counter");
      await useSkill("5");
      const stunned = await waitFor((f) =>
        f.hits.some(
          ([actor, kind, target]) =>
            actor === "0" && kind === "interrupt" && target === "vault_hound",
        ),
      );
      assert.equal(stunned.focus, "vault_hound");
      assert(!stunned.counter && stunned.stunLeft > 0);
      await page.waitForTimeout(150);
      await shot("broken");
      if (process.argv.includes("--profile-view")) {
        await page.waitForTimeout(460);
        await shot("stagger");
      }
      await waitFor((f) => f.focus === stunned.focus && !f.stunLeft);
      await page.waitForTimeout(150);
      await shot("recovered");
    }
    const keys = ["1", "3", "2", "5", "1", "4"];
    const deadline = Date.now() + 70000;
    let turn = 0;
    while (Date.now() < deadline && trace.at(-1).foes[0]?.[1] > 0) {
      await useSkill(keys[turn++ % keys.length]);
      if (process.argv.includes("--melee-view")) {
        if (turn === 4) {
          await shot("wide");
          await page.mouse.move(tall ? 390 : 640, 410);
          await page.keyboard.press("z");
        }
        if (turn === 7) await shot("close");
        if (turn === 8) {
          await page.mouse.down();
          await page.mouse.move(tall ? 550 : 800, 320, { steps: 10 });
          await page.mouse.up();
        }
        if (turn === 10) {
          await shot("manual");
          await page.keyboard.press("Home");
        }
      }
      if (turn === 12) await shot("fight");
      await page.waitForTimeout(740);
    }
    await shot("result");
    assert.equal(trace.at(-1).foes[0]?.[1], 0);
    assert(
      trace.some((f) =>
        f.hits.some(
          ([actor, kind, target]) =>
            actor === "0" && target === "vault_hound" && kind === "slash",
        ),
      ),
    );
    if (process.argv.includes("--rewards")) {
      const defeated = await waitFor((f) => f.drop && !f.foes[0]?.[1]);
      assert.equal(defeated.gold, opening.gold);
      const { id, gold, items } = defeated.drop;
      assert(gold > 0 && items?.some((i) => i.slot));
      assert(items.some((i) => i.id === "bell_ash"));
      await page.waitForTimeout(700);
      if (tall) await page.touchscreen.tap(370, 755);
      else await page.keyboard.press("y");
      if (!trace.at(-1).drop.near) {
        cursor = trace.length;
        await waitFor((f) => f.drop?.near);
      }
      await page.waitForTimeout(350);
      await shot("rewards");
      if (tall) await page.touchscreen.tap(530, 793);
      else await page.mouse.click(745, 514);
      const collected = await waitFor(
        (f) => !f.foes[0]?.[1] && f.drop?.id !== id,
      );
      assert.equal(collected.gold, defeated.gold + gold);
      for (const item of items) {
        assert.equal(
          collected.bag[item.id],
          (opening.bag[item.id] ?? 0) + item.quantity,
        );
      }
      await page.waitForTimeout(250);
      await shot("collected");
    }
    assert.deepEqual(errors, []);
    console.log("PASS · Vesper defeated through browser controls");
  } else if (process.argv.includes("--heritage")) {
    const overlap = process.argv.includes("--overlap");
    if (overlap) assert(portrait && engine === chromium && !tall);
    const input = overlap ? await browser.newCDPSession(page) : null;
    // Delay Mira's handoff in flight. On return, delay the preceding poll
    // so that the handoff and the cast leave in a single command.
    await page.waitForTimeout(500);
    for (const [slot, skill] of [
      [2, "moonwell"],
      [0, "rally"],
    ]) {
      let release;
      const gate = new Promise((resolve) => {
        release = resolve;
      });
      const match = (r) =>
        r.url().includes("/step?") &&
        (slot === 0 || r.postDataJSON()?.leader === slot);
      const delay = async (route) => {
        if (match(route.request())) await gate;
        await route.continue();
      };
      await page.route("**/step?*", delay);
      const switching = page.waitForRequest(match, { timeout: 6000 });
      const orders = [];
      const record = (request) => {
        if (request.url().includes("/step?") && request.postDataJSON()?.action)
          orders.push(request.postDataJSON().action);
      };
      if (input) page.on("request", record);
      const cast = page.waitForResponse(
        (r) =>
          r.url().includes("/step?") && !!r.request().postDataJSON()?.action,
        { timeout: 9000 },
      );
      try {
        if (slot === 0) await switching;
        if (input) {
          await input.send("Input.dispatchTouchEvent", {
            type: "touchStart",
            touchPoints: [{ x: 580, y: 973 }],
          });
          await page.keyboard.press("F" + (slot + 1));
        } else if (portrait) await page.touchscreen.tap(43, 30 + slot * 47);
        else await page.keyboard.press("F" + (slot + 1));
        if (slot !== 0) await switching;
        if (input) {
          await input.send("Input.dispatchTouchEvent", {
            type: "touchEnd",
            touchPoints: [],
          });
          await page.waitForTimeout(80);
        }
        if (!input && portrait) await page.touchscreen.tap(580, 973);
        else if (!input) await page.keyboard.press("9");
        await page.waitForTimeout(120);
      } finally {
        release();
      }
      if (input) {
        cursor = trace.length;
        await waitFor((f) => f.leader === slot);
        await waitFor((f) => f.leader === slot);
        page.off("request", record);
        assert.deepEqual(
          orders,
          [],
          "Releasing a held ability after switching sent an order",
        );
        await page.touchscreen.tap(580, 973);
      }
      const response = await cast;
      await page.unroute("**/step?*", delay);
      const state = await response.json();
      assert.equal(state.leader, slot);
      const command = response.request().postDataJSON();
      assert.equal(command.action, skill);
      assert.equal(command.leader, slot === 0 && !input ? 0 : undefined);
      assert.equal(state.skills.at(-1).id, skill);
      assert(
        state.skills.at(-1).remaining > 0,
        JSON.stringify(state.skills.at(-1)),
      );
      assert.equal(
        state.events.filter((e) => e.kind === skill && e.actor === String(slot))
          .length,
        1,
      );
      await page.waitForTimeout(220);
      await shot(skill);
    }
    assert.deepEqual(errors, []);
    console.log("PASS · Handoff uses the incoming hero’s heritage power");
  } else if (marker) {
    const opening = trace.at(-1);
    assert.equal(opening.focus, "lock_scribe");
    await page.waitForTimeout(1350);
    const [x, y] = portrait ? [312, 220] : [655, 219];
    if (!portrait) await page.mouse.move(x, y);
    await page.waitForTimeout(150);
    await shot("marker");
    const selected = page.waitForRequest(
      (r) => {
        if (!r.url().includes("/step?")) return false;
        const command = r.postDataJSON();
        return Boolean(command.target || command.go || command.action);
      },
      { timeout: 5000 },
    );
    if (portrait) await page.touchscreen.tap(x, y);
    else await page.mouse.click(x, y, { button: "right" });
    const command = (await selected).postDataJSON();
    assert.equal(
      command.action,
      "engage:" + opening.focus,
      JSON.stringify(command),
    );
    assert(!command.go);
    assert.deepEqual(errors, []);
    console.log("PASS · Health marker issued", command.action);
  } else if (healReserve) {
    const start = await lead(2);
    assert.equal(start.maximum - start.hp[0], 1);
    assert.equal(start.basic, "shot");
    assert.deepEqual(start.autoHeal, [null, null, null]);
    await shot("reserve");
    await waitFor((f) => f.nextBasic < 0.6);
    const fired = await waitFor((f) => f.nextBasic > 0.8);
    assert.deepEqual(fired.hp, start.hp);
    assert(fired.mana[2] >= start.mana[2]);
    assert.equal(fired.basic, "shot");
    await shot("fired");
    assert.deepEqual(errors, []);
    console.log("PASS · Mira kept her mana", start.mana[2], fired.mana[2]);
  } else if (basicHeal) {
    const start = await waitFor((f) => f.autoHeal[0] > 0);
    await page.waitForTimeout(180);
    await shot("priority");
    const later = await waitFor(
      (f) => f.autoHeal[0] > 0 && f.autoHeal[0] < start.autoHeal[0] - 0.4,
    );
    assert.deepEqual(later.autoHeal.slice(1), [null, null]);
    assert.deepEqual(later.projection, [0, 0, 0]);
    assert.deepEqual(later.hp, start.hp);
    const resolved = await waitFor((f) => f.hp[0] > start.hp[0]);
    assert.deepEqual(resolved.hp.slice(1), start.hp.slice(1));
    await shot("restored");
    assert.deepEqual(errors, []);
    console.log("PASS · Basic heal reached Alden", start.hp, resolved.hp);
  } else if (potionCast) {
    const slot = portrait ? 2 : 0;
    const before = trace.at(-1);
    const count = before.potion.count;
    if (portrait) await page.touchscreen.tap(349, 973);
    else await page.keyboard.press("4");
    const ordered = await waitFor((f) => !!f.cast);
    assert.equal(ordered.potion.recipient, slot);
    assert(ordered.projection[slot] > 0);
    if (portrait) await page.touchscreen.tap(487, 973);
    else await page.keyboard.press("7");
    const saved = await waitFor((f) => f.potion.count < count);
    assert.equal(saved.cast, ordered.cast);
    assert.equal(saved.leader, ordered.leader);
    assert.equal(saved.potion.count, count - 1);
    assert(saved.hp[slot] > before.hp[slot]);
    assert(saved.projection[slot] > 0);
    await shot("drink");
    const resolved = await waitFor((f) => !f.cast);
    assert.equal(resolved.hp[slot], saved.hp[slot] + saved.projection[slot]);
    assert.equal(resolved.potion.count, saved.potion.count);
    assert.equal(resolved.leader, saved.leader);
    await shot("healed");
    console.log("PASS potion during Mend", before.hp, saved.hp, resolved.hp);
  } else if (potion) {
    const slot = portrait ? 2 : 0;
    const count = portrait ? 1 : 12;
    await page.waitForTimeout(200);
    const tap = { x: 487, y: 973 };
    if (portrait) {
      const touch = await browser.newCDPSession(page);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchStart",
        touchPoints: [tap],
      });
      await page.waitForTimeout(700);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchEnd",
        touchPoints: [],
      });
      await page.waitForTimeout(120);
    } else {
      await page.mouse.move(703, 620);
      await page.mouse.move(740, 650, { steps: 6 });
      await page.waitForTimeout(450);
    }
    await shot("potion");
    const before = trace.at(-1);
    assert.deepEqual(before.potion, { count, recipient: slot });
    if (portrait) await page.touchscreen.tap(tap.x, tap.y);
    else await page.mouse.click(740, 650);
    const after = await waitFor((f) => f.hp[slot] > before.hp[slot]);
    assert.deepEqual(after.potion, { count: count - 1, recipient: -1 });
    const gain = after.hp[slot] - before.hp[slot];
    assert.equal(
      after.result,
      `${before.recipient} +${gain} HP • ${portrait ? "Last potion used" : "11 left"}`,
    );
    assert.equal(
      before.forecast?.replace(/\s+/g, " "),
      `${before.recipient} +${gain} HP · ${before.hp[slot]} → ${after.hp[slot]} / ${before.maximum}`,
    );
    await page.waitForTimeout(250);
    await shot("restored");
    console.log("PASS · Potion matched preview", gain);
  } else if (incoming) {
    await page.waitForTimeout(150);
    await shot("wounded");
    if (portrait && engine === chromium) {
      const actions = [];
      const collect = (request) => {
        if (request.method() === "POST" && request.url().includes("/step?")) {
          const action = request.postDataJSON().action;
          if (action) actions.push(action);
        }
      };
      page.on("request", collect);
      const touch = await browser.newCDPSession(page);
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchStart",
        touchPoints: [{ x: 349, y: 973 }],
      });
      await page.waitForTimeout(700);
      await shot("inspecting");
      await page.waitForTimeout(2800);
      await shot("still-reading");
      await touch.send("Input.dispatchTouchEvent", {
        type: "touchEnd",
        touchPoints: [],
      });
      await page.waitForTimeout(250);
      await shot("released");
      page.off("request", collect);
      assert.deepEqual(actions, [], "Inspecting a skill issued a command");
    } else if (!portrait) {
      await page.mouse.move(515, 640);
      await page.mouse.move(526, 650, { steps: 4 });
      await page.waitForTimeout(250);
      await shot("inspecting");
      if (lowMana) {
        const before = trace.at(-1);
        assert(before.healLocked && before.mana[2] < before.healCost);
        assert(before.manaIn > 0, "Missing healer mana countdown");
        await waitFor((f) => !f.healLocked && f.mana[2] >= f.healCost);
        assert.equal(trace.at(-1).manaIn, 0);
        await page.waitForTimeout(150);
        await shot("affordable");
        assert(!trace.some((f) => f.cast || f.support));
      }
      if (expiringWound) {
        await waitFor((f) => f.wound <= 1.1);
        await shot("forecast");
      }
      await page.mouse.move(600, 480);
    }
    if (expiringWound) await waitFor((f) => f.wound <= 0.95);
    const initial = trace.at(-1);
    const start = trace.length;
    if (portrait) await page.touchscreen.tap(349, 973);
    else await page.keyboard.press("4");
    const ordered = await waitFor((f) => !!f.cast);
    if (!portrait && process.argv.includes("--inspect-skill")) {
      await page.mouse.move(595, 646);
      await page.mouse.move(601, 650, { steps: 3 });
    }
    await page.waitForTimeout(110);
    await shot("casting");
    assert.equal(trace.at(-1).cast, ordered.cast);
    const transferred = await lead(1);
    await page.waitForTimeout(110);
    await shot("support");
    const resolved = await waitFor((f) => !f.support);
    await page.waitForTimeout(240);
    await shot("healed");

    const empty = [0, 0, 0];
    assert.deepEqual(initial.projection, empty);
    assert.equal(ordered.caster, "mira");
    assert.equal(ordered.leader, 0);
    assert.equal(initial.healOwner, 2);
    assert(initial.healCost > 0);
    const projected = initial.mana[2] - initial.healCost;
    assert(ordered.mana[2] >= projected && ordered.mana[2] <= projected + 1);
    assert.equal(ordered.mana[0], initial.mana[0]);
    assert.equal(transferred.support, ordered.cast);
    assert.equal(transferred.caster, undefined);
    const amount = ordered.projection[healSlot];
    assert(amount > 0, "Missing incoming healing on the wounded hero");
    if (trainedMend) assert.equal(amount, 37);
    if (expiringWound) {
      assert(
        trace.some((f) => f.wound > 1.2 && f.forecast?.includes("+26 HP")),
      );
      assert(initial.wound > 0 && initial.forecast.includes("+37 HP"));
      assert(ordered.wound > 0 && transferred.wound > 0);
      assert.equal(resolved.wound, 0);
    }
    const gains = [...empty];
    gains[healSlot] = amount;
    const frames = trace.slice(start);
    for (const f of frames) {
      const pending = f.cast || f.support;
      assert.deepEqual(f.projection, pending ? gains : empty);
      if (pending) assert.deepEqual(f.autoHeal, [null, null, null]);
      if (pending) assert.deepEqual(f.hp, initial.hp);
    }
    assert.equal(resolved.leader, 1);
    assert.deepEqual(resolved.projection, empty);
    assert.equal(resolved.hp[healSlot], initial.hp[healSlot] + amount);
    assert.equal(
      initial.forecast?.replace(/\s+/g, " "),
      `${initial.recipient} +${amount} HP · ${initial.hp[healSlot]} → ${resolved.hp[healSlot]} / ${initial.maximum}`,
    );
    const heals = frames.flatMap((f) =>
      f.hits.filter(([, kind]) => kind === "mend"),
    );
    assert.deepEqual(heals, [["2", "mend", String(healSlot), -amount]]);
    assert.deepEqual(errors, []);
    console.log(
      "PASS · One projected heal through handoff, cleared on resolution",
    );
  } else if (process.argv.includes("--channel")) {
    if (portrait) await page.touchscreen.tap(308, 973);
    else await page.keyboard.press("3");
    const ordered = await waitFor((f) => !!f.cast);
    await page.waitForTimeout(150);
    await shot("ordered");
    const transferred = await lead(2);
    await page.waitForTimeout(80);
    await shot("handoff");
    assert.equal(ordered.leader, 0);
    assert.equal(ordered.caster, ordered.striker);
    assert.equal(transferred.channel, ordered.cast);
    assert.equal(ordered.castTarget, "lock_scribe");
    assert.equal(transferred.castTarget, ordered.castTarget);
    assert.equal(transferred.caster, undefined);
    const resolved = await waitFor((f) => !f.channel);
    const impacts = resolved.hits.filter(
      ([actor, kind, target]) =>
        actor === "1" && kind === "spark" && target === "lock_scribe",
    );
    assert.equal(impacts.length, 1);
    assert.equal(resolved.leader, 2);
    assert.deepEqual(errors, []);
    console.log("PASS · Ordered a companion spell from the tank");
  } else if (process.argv.includes("--cycle")) {
    const select = async (id) => {
      if (tall) await page.touchscreen.tap(675, 179);
      else if (portrait) await page.touchscreen.tap(510, 35);
      else await page.keyboard.press("Tab");
      const next = await waitFor((f) => f.focus === id);
      assert.equal(next.leader, 0);
      assert.equal(next.elite, id === "lock_captain");
      assert.equal(next.active, "boss");
      await page.waitForTimeout(180);
      await shot(id);
    };
    await select("lock_captain");
    await select("lock_scribe");
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Changed enemy focus twice without changing party control",
    );
  } else {
    await sampleParty("opening");
    await lead(2);
    await shot("healer");
    await lead(0);
    await strike(0, "lock_captain", "boss");
    await sampleParty("boss");
    await lead(1);
    await shot("direct");
    await strike(1, "lock_scribe", "boss");
    await lead(0);
    await shot("resumed");
    await strike(0, "lock_captain", "boss");
    await sampleParty("resumed");
    const finished = await waitFor(
      (f) =>
        f.active === "normal" &&
        f.foes.some(([id, hp]) => id === "lock_captain" && hp === 0) &&
        f.foes.some(([id, hp]) => id === "lock_scribe" && hp > 0),
    );
    assert.equal(finished.objective, "Defeat Ink moth");
    await shot("normal");
    await sampleParty("normal");
    await strike(0, "lock_scribe", "normal");
    const clear =
      (partyFrames || release) &&
      (await waitFor((f) => f.objective === "Release the counterweight"));
    if (partyFrames) {
      assert.equal(clear.combat, false);
      const { stamps, calls } = await page.evaluate(() => ({
        stamps: window.sceneFrames,
        calls: window.shaderCalls.length,
      }));
      await sampleParty("clear", stamps.length);
      const stats = { ...frameStats(stamps), calls, checkpoints };
      writeFileSync(
        join(dir, "battle.json"),
        JSON.stringify({ stats, stamps }, null, 2),
      );
      console.log("Party draws", JSON.stringify(stats));
    }
    if (release) {
      await page.waitForTimeout(400);
      await shot("clear");
      assert.equal(clear.combat, false);
      assert(clear.loot.includes("Scrip, the Iron Steward"));
      assert.equal(clear.gold, 0);
      const inReach = (f) =>
        f.nearby.some(([id]) => id === "amber_lock_steward");
      let wheel = clear;
      if (!inReach(wheel)) {
        await page.keyboard.down("q");
        await page.keyboard.down("w");
        try {
          wheel = await waitFor(inReach);
        } finally {
          await page.keyboard.up("w");
          await page.keyboard.up("q");
        }
      }
      assert.deepEqual(wheel.nearby, [
        ["amber_lock_steward", "Release the counterweight"],
      ]);
      assert.deepEqual(wheel.loot, clear.loot);
      assert.equal(wheel.gold, 0);
      const [nearest] = wheel.drops;
      assert(nearest);
      await page.keyboard.press("y");
      const collected = await waitFor((f) => f.loot.length < wheel.loot.length);
      await page.waitForTimeout(250);
      await shot("receipt");
      assert.deepEqual(
        collected.loot,
        clear.loot.filter((name) => name !== nearest.name),
      );
      assert.equal(collected.gold, nearest.gold);
      assert(nearest.expected.length);
      assert.deepEqual(collected.receipt, nearest.expected);
      await page.keyboard.press("f");
      const home = await waitFor(
        (f) => f.objective === "Return to Quaymaster Senn",
      );
      assert.deepEqual(home.loot, collected.loot);
      assert.equal(home.gold, collected.gold);
      assert(!home.nearby.some(([id]) => id === "amber_lock_steward"));
      await page.waitForTimeout(450);
      await shot("after");
      if (home.loot.length) {
        const [remaining] = home.drops;
        assert(remaining);
        await page.keyboard.press("y");
        const last = await waitFor((f) => f.loot.length === 0);
        assert.equal(last.gold, nearest.gold + remaining.gold);
        assert(remaining.expected.length);
        assert.deepEqual(last.receipt, remaining.expected);
        await shot("second");
      }
    }
    assert.deepEqual(errors, []);
    console.log(
      "PASS · Rook followed Boss, direct control, Boss again, then Normal",
    );
  }
} catch (error) {
  if (page)
    await page.screenshot({ path: join(dir, "failure.png") }).catch(() => {});
  throw error;
} finally {
  if (measureShaders && page) {
    const data = await page
      .evaluate(() => window.combatProbe)
      .catch(() => null);
    if (data) writeFileSync(join(dir, "shaders.json"), JSON.stringify(data));
  }
  console.log("Recipe tables", JSON.stringify(recipes));
  writeFileSync(join(dir, "events.json"), JSON.stringify(trace, null, 2));
  try {
    if (
      page &&
      (scoreDelay ||
        process.argv.includes("--full-block") ||
        process.argv.includes("--handoff-race") ||
        process.argv.includes("--fallen-receipt"))
    )
      await page.unrouteAll({ behavior: "wait" });
    await closeProofBrowser(browser, dir);
  } finally {
    server.kill();
  }
}

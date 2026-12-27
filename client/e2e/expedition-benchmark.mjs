// Use FIELD_PROFILE=1 or FIELD_DEATH=1 with scripts/expedition.command web.
// For the death study set FIELD_DEATH=1 on this capture as well.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { chromium } from "@playwright/test";
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { markProofCaptures } from "./expedition-cleanup.mjs";

const quarry = process.env.FIELD_DEATH_TARGET || "";
const family = process.env.FIELD_DEATH_KIND || "";
if (quarry && (!/^[a-z0-9_]+$/.test(quarry) || !/^[a-z_]+$/.test(family)))
  throw Error("Expected a target ID and enemy family");
const partyStudy = !!quarry || process.env.FIELD_DEATH_PARTY === "1";
const death = partyStudy || process.env.FIELD_DEATH === "1";
const tour = death ? "death_study" : "profile";
const air = process.env.FIELD_AIR === "1";
const bankJump = process.env.FIELD_BANK_JUMP === "1";
const bridgeAngles = bankJump || process.env.FIELD_BRIDGE_ANGLES === "1";
const footBridge = process.env.FIELD_FOOT_BRIDGE === "1";
const bridgeTurn = process.env.FIELD_BRIDGE_TURN === "1";
const bridgeJump =
  bridgeTurn ||
  footBridge ||
  bridgeAngles ||
  process.env.FIELD_BRIDGE_JUMP === "1";
const riderGrade = process.env.FIELD_RIDER_GRADE === "1";
const localLunge = process.env.FIELD_LOCAL_LUNGE === "1";
const braking = process.env.FIELD_PREDATOR_STOP === "1";
const pursuit = process.env.FIELD_PREDATOR_CHASE === "1";
const slowPivot = process.env.FIELD_PREDATOR_PIVOT === "1";
const standingLunge =
  pursuit || slowPivot || braking || process.env.FIELD_STANDING_LUNGE === "1";
const newtBite = process.env.FIELD_GUARDIAN_LUNGE === "newt";
const lockjawBite = process.env.FIELD_GUARDIAN_LUNGE === "lockjaw";
const mantisStrike = process.env.FIELD_GUARDIAN_LUNGE === "mantis";
const guardianContact =
  !localLunge &&
  !standingLunge &&
  (lockjawBite ||
    mantisStrike ||
    newtBite ||
    process.env.FIELD_GUARDIAN_LUNGE === "contact");
const guardianLunge =
  guardianContact ||
  standingLunge ||
  localLunge ||
  process.env.FIELD_GUARDIAN_LUNGE === "1";
const guardianTurn = guardianLunge || process.env.FIELD_GUARDIAN_TURN === "1";
const guardianStride =
  guardianTurn || process.env.FIELD_GUARDIAN_STRIDE === "1";
const slowGoblin = process.env.FIELD_GOBLIN_TURN === "12";
const goblinTurn = slowGoblin || process.env.FIELD_GOBLIN_TURN === "1";
const pivot = goblinTurn || process.env.FIELD_PIVOT === "1";
const lensPass = process.env.FIELD_LENS_PASS === "1";
const schoolShadows = process.env.FIELD_SCHOOL_SHADOWS === "1";
const schoolViews = ["fenn-casting", "fenn-unshadowed"];
const shoal = process.env.FIELD_SHOAL === "1";
const roost = process.env.FIELD_ROOST === "1";
const crossSlope = process.env.FIELD_CROSS_SLOPE === "1";
const quivers = process.env.FIELD_QUIVERS === "1";
const blockedTrail = process.env.FIELD_TRAIL_FEET === "blocked";
const trailFeet = blockedTrail || process.env.FIELD_TRAIL_FEET === "1";
const forage = process.env.FIELD_FORAGE === "1";
const courtFlight = process.env.FIELD_COURT_FLIGHT === "1";
const escapePath = process.env.FIELD_ESCAPE_PATH === "1";
const lockjawFit = process.env.FIELD_LOCKJAW_FIT === "1";
const newtFace = process.env.FIELD_NEWT_FACE === "1";
const newtKnees = process.env.FIELD_NEWT_FIT === "knees";
const newtFit = newtFace || newtKnees || process.env.FIELD_NEWT_FIT === "1";
const wolfFit = process.env.FIELD_WOLF_FIT === "1";
const kneeFit = process.env.FIELD_GOBLIN_FIT === "knees";
const goblinFit = kneeFit || process.env.FIELD_GOBLIN_FIT === "1";
const mistStudy = process.env.FIELD_MIST_STUDY === "1";
const pulseStudy = process.env.FIELD_PULSE_STUDY === "1";
const sigils = process.env.FIELD_SIGILS === "1";
const flameStudy = process.env.FIELD_FLAME_STUDY === "1";
const tideFlight = process.env.FIELD_TIDE_FLIGHT === "1";
const stoneFlight = process.env.FIELD_STONE_FLIGHT === "1";
const tones = process.env.FIELD_TONES === "1";
const toneKeys = ["rook", "fenn", "oren"].flatMap((hero) =>
  ["body", "head", "hands", "feet"].flatMap((slot) =>
    ["000000", "003000"].map((code) => hero + "-tone-" + slot + "-" + code),
  ),
);
const neckRoster =
  process.env.FIELD_NECK_FIT === "1"
    ? JSON.parse(
        await readFile(
          new URL("../../shared/field_roster.json", import.meta.url),
          "utf8",
        ),
      ).map((row) => row.id)
    : [];
const archiveFrames =
  process.env.FIELD_ARCHIVE_PHASES === "1" ||
  process.argv[2] === "--compare-archive"
    ? await (await import("./expedition-enemy-forms.mjs")).archiveEncounter()
    : [];
const archiveKeys = Array.from(
  { length: archiveFrames.length * 4 },
  (_, index) => "fenn-archive" + index,
);
const enemyRoster =
  process.env.FIELD_ENEMY_FORMS === "1"
    ? await (await import("./expedition-enemy-forms.mjs")).enemyForms()
    : [];
const formViews = ["front", "side", "rear", "strike"];
const stagedFrames = courtFlight
  ? 36
  : quivers
    ? 34
    : trailFeet
      ? 60
      : neckRoster.length
        ? neckRoster.length * 4
        : archiveFrames.length
          ? archiveFrames.length * 4
          : enemyRoster.length
            ? Math.ceil(enemyRoster.length / 6) * formViews.length
            : tideFlight || flameStudy || mistStudy || sigils
              ? 9
              : stoneFlight
                ? 17
                : wolfFit || goblinFit || newtFit || lockjawFit
                  ? wolfFit
                    ? 22
                    : 16
                  : escapePath
                    ? 39
                    : crossSlope || forage
                      ? 9
                      : roost
                        ? 22
                        : tones
                          ? toneKeys.length
                          : pulseStudy
                            ? 8
                            : 0;
const flight = process.env.FIELD_FLIGHT === "1";
const wings = process.env.FIELD_WILDLIFE === "wings";
const orchardViews = ["rook-bend", "fenn-bend", "rook-graft"];
const coalViews = ["rook-coals2", "rook-coals3"];
const ashTrail = process.env.FIELD_ASH_TRAIL === "1";
const shift = process.env.FIELD_SQUARE === "shift";
const square = shift || process.env.FIELD_SQUARE === "1";
const sweep = process.env.FIELD_REEF_SWEEP === "1";
const conversation = process.env.FIELD_CONVERSATION === "1";
const doorways = process.env.FIELD_DOORWAYS === "1";
const crowns = process.env.FIELD_CROWNS === "1";
const glass = doorways || crowns || process.env.FIELD_GLASS === "1";
const bounce = process.env.FIELD_LAVA_BOUNCE === "1";
const recordCoast = process.env.FIELD_COAST_RECORD === "1";
const coast = recordCoast || process.env.FIELD_COAST_MOTION === "1";
const geology = process.env.FIELD_GEOLOGY === "1" || sweep || bounce || coast;
const orbit = process.env.FIELD_ORBIT === "1";
const exposures = process.env.FIELD_EXPOSURES === "1";
const patrolSites = process.env.FIELD_PATROL_SITES === "1";
const farPlanes = process.env.FIELD_FAR_PLANES === "1";
const shopFronts = process.env.FIELD_SHOP_FRONTS === "1";
const shopRoofs = shopFronts || process.env.FIELD_SHOP_ROOFS === "1";
const foundations = shopRoofs || process.env.FIELD_FOUNDATIONS === "1";
const roots = process.env.FIELD_ROOTS === "1";
const rails = process.env.FIELD_RAILS === "1";
const banks = process.env.FIELD_BANKS === "1";
const deckStride = process.env.FIELD_DECK_STRIDE === "1";
const landings = deckStride || process.env.FIELD_LANDINGS === "1";
const deckWalk = deckStride || process.env.FIELD_DECK_WALK === "1";
const paving = deckWalk || landings || process.env.FIELD_PAVING === "1";
const roadDoors = process.env.FIELD_ROAD_DOORS === "1";
const quay = process.env.FIELD_QUAY === "1";
const roadSeams = process.env.FIELD_ROAD_SEAMS === "1";
const trackWeather =
  quay ||
  roadSeams ||
  paving ||
  roadDoors ||
  process.env.FIELD_TRACK_WEATHER === "1";
const tracks = trackWeather || process.env.FIELD_TRACKS === "1";
const causeways = process.env.FIELD_CAUSEWAYS === "1";
const confluence = causeways || process.env.FIELD_CONFLUENCE === "1";
const tideClock = Number(process.env.FIELD_TIDE_CLOCK ?? -1);
if (
  !Number.isSafeInteger(tideClock) ||
  tideClock < -1 ||
  (tideClock >= 0 && (!confluence || causeways))
)
  throw Error("FIELD_TIDE_CLOCK requires a Confluence run and whole seconds");
const galleries = process.env.FIELD_GALLERIES === "1";
const works = process.env.FIELD_CAVERNS === "works";
const wards = process.env.FIELD_CAVERNS === "wards";
const caverns = works || wards || process.env.FIELD_CAVERNS === "1";
const hearths = process.env.FIELD_HEARTHS === "1";
const foothills = process.env.FIELD_FOOTHILLS === "1";
const beyond =
  hearths ||
  foothills ||
  confluence ||
  galleries ||
  caverns ||
  tracks ||
  process.env.FIELD_BEYOND === "1";
if (confluence && (galleries || caverns || tracks))
  throw Error("Run FIELD_CONFLUENCE separately from other regional studies");
const slopes = process.env.FIELD_SLOPES === "1";
const pairedClimate =
  slopes || roots || rails || banks || foundations || beyond;
const axles = process.env.FIELD_AXLES === "1";
const interiors = axles || process.env.FIELD_INTERIORS === "1";
const outcrops = process.env.FIELD_OUTCROPS === "1";
const climate =
  outcrops || pairedClimate || interiors || process.env.FIELD_CLIMATE === "1";
if (
  [slopes, roots, rails, banks, foundations, beyond].filter(Boolean).length > 1
)
  throw Error(
    "Run FIELD_SLOPES, FIELD_ROOTS, FIELD_RAILS, FIELD_BANKS, FIELD_FOUNDATIONS and FIELD_BEYOND separately",
  );
const climateViews = roadDoors
  ? ["near", "moon", "weather"]
  : paving
    ? ["near", "weather"]
    : slopes
      ? ["sun", "skyline", "moon", "weather"]
      : trackWeather || caverns || galleries
        ? ["wide", "near", caverns || galleries ? "wall" : "weather"]
        : roots
          ? ["roots", "border"]
          : rails
            ? ["verge", "crossing"]
            : beyond
              ? ["wide", "near"]
              : banks
                ? ["bank", "basin"]
                : foundations
                  ? ["house", "hall"]
                  : ["sun", "moon", "weather"];
if (axles)
  climateViews.splice(
    0,
    climateViews.length,
    "rest",
    "turn",
    "moon",
    "cutaway",
  );
if (deckStride)
  climateViews.splice(
    1,
    1,
    ...Array.from({ length: 12 }, (_, i) => "step" + i),
  );
if (
  pairedClimate &&
  (process.env.FIELD_RIDGES === "1" || process.env.FIELD_BOOTH_WALK === "1")
)
  throw Error(
    "Run paired climate studies separately from ridge and booth captures",
  );
const booths =
  process.env.FIELD_BOOTH_WALK === "1" &&
  (climate ||
    ["--compare-climate", "--verify-native-climate"].includes(process.argv[2]));
const landscapeAudit = climate || farPlanes;
if (climate && farPlanes)
  throw Error("Run FIELD_CLIMATE and FIELD_FAR_PLANES separately");
const garden = process.env.FIELD_GARDEN === "1";
const allArrivals = process.env.FIELD_ALL_ARRIVALS === "1";
const arrivalPlaces = allArrivals
  ? JSON.parse(
      await readFile(
        new URL("../../shared/field_origins.json", import.meta.url),
        "utf8",
      ),
    ).stories.map((story) => story.id)
  : ["fenn", "rook"];
const arrivals = arrivalPlaces.flatMap((place) => [place, place + "-clean"]);
const lensViews = Array.from({ length: 7 }, (_, i) => "fenn-lens0" + i);
const geologyViews = ["fenn-atoll", "rook-basalt", "rook-caldera"];
const buildingViews = [
  "fenn-glasshouse",
  "fenn-dispensary",
  "rook-kiln",
].flatMap((prefix) =>
  [
    "entry",
    "roof",
    "threshold",
    ...(crowns ? ["crown"] : []),
    ...(doorways ? ["unlit", "lit"] : []),
  ].map((key) => prefix + "-" + key),
);
const arcs = ["fenn-coast", "rook-coast", "rook-vent"];
const arcViews = arcs.flatMap((prefix) =>
  Array.from({ length: 9 }, (_, i) => prefix + "0" + i),
);

function checkView(key, sample, requireFog = true, checkHud = true) {
  const camera = sample?.camera;
  if (
    !Array.isArray(camera) ||
    (camera.length !== 17 && (requireFog || camera.length !== 15)) ||
    (camera.length === 17 && (camera[15] < 0 || camera[16] <= camera[15])) ||
    !camera.every(Number.isFinite) ||
    camera[0] <= 0 ||
    camera[0] >= 180 ||
    camera[1] <= 0 ||
    camera[2] <= 0 ||
    (checkHud && sample.hud !== arrivalPlaces.includes(key)) ||
    (arcViews.includes(key) && sample.frame !== Number(key.slice(-2)) * 18)
  )
    throw Error("Invalid benchmark pose for " + key);
  return camera;
}

const islandClimates = new Map();
async function climateFronts() {
  if (confluence) {
    const { areas } = JSON.parse(
      await readFile(
        new URL("../../shared/field_frontier.json", import.meta.url),
        "utf8",
      ),
    );
    const palettes = {
      reef: "fenn",
      grove: "oren",
      ember: "rook",
      archive: "brin",
    };
    const fronts = {};
    for (const { id, district, x, z, w, d } of areas) {
      const crossing = id.startsWith("causeway") && d > w;
      if (!crossing && !id.startsWith("isle")) continue;
      const from = crossing
        ? areas.find(
            (a) => a.id.startsWith("isle") && a.x === x && a.z === z - d / 2,
          )
        : null;
      const wide = palettes[district];
      const near = crossing ? palettes[from?.district] : wide;
      if (!wide || !near || (crossing && near === wide))
        throw Error("Missing Confluence district change at " + id);
      islandClimates.set(id, { wide, near });
      fronts[id] = wide === "fenn" ? "Clear tide" : "Fair";
    }
    if (Object.keys(fronts).length !== 19)
      throw Error("Incomplete Confluence itinerary");
    if (causeways) {
      for (const id of Object.keys(fronts))
        if (!id.startsWith("causeway")) delete fronts[id];
      if (Object.keys(fronts).length !== 3)
        throw Error("Missing Confluence crossing");
    }
    if (tideClock >= 0) {
      for (const id of Object.keys(fronts))
        if (!id.startsWith("isle") || islandClimates.get(id).wide !== "fenn")
          delete fronts[id];
      if (Object.keys(fronts).length !== 4)
        throw Error("Incomplete reef route");
    }
    return fronts;
  }
  if (galleries) return { rowan: "Fair", clinker: "Fair", rime: "Fair" };
  if (wards)
    return {
      rootstep: "",
      kiln: "",
      elm: "",
      ash: "",
      yew: "",
      amber_lock_pier: "",
      amber_lock_sill: "",
      amber_lock_clinic: "",
      amber_lock_clinic_path: "",
      amber_lock_foundry: "",
      amber_lock_foundry_path: "",
      amber_lock_records: "",
      amber_lock_records_path: "",
    };
  if (works)
    return {
      foyer: "",
      nave: "",
      loom: "",
      pool: "",
      flood: "",
      seal: "",
      dawn: "",
      dusk: "",
      toll: "",
      choir: "",
    };
  if (caverns) return { hound: "", belfry: "", lock: "" };
  if (roadDoors)
    return {
      fenn_glass_west: "Swell",
      fenn_kiln_mid: "Swell",
      fenn_kiln_east: "Swell",
      fenn_glass_east: "Swell",
      rook_kiln_west: "Storm",
      rook_kiln_east: "Storm",
      brin_glass_east: "Storm",
      brin_glass_mid: "Storm",
      clinker_kiln: "Ash",
      rime_glass: "Snow",
    };
  if (landings)
    return { brine: "Storm", rowan: "Rain", clinker: "Ash", rime: "Snow" };
  if (paving)
    return {
      vale: "Storm",
      clinker: "Ash",
      rime: "Snow",
      oren: "Storm",
      brin: "Storm",
    };
  if (roadSeams)
    return {
      brine_200: "Breeze",
      rowan_200: "Rain",
      rowan_280: "Rain",
      clinker_280: "Ash",
      clinker_360: "Ash",
      rime_360: "Snow",
      rime_448: "Snow",
      delta_448: "Storm",
    };
  if (quay) return { delta_quay: "Storm", delta_palm: "Storm" };
  if (trackWeather)
    return {
      brine: "Storm",
      rowan: "Rain",
      clinker: "Ash",
      rime: "Snow",
      delta: "Storm",
      fenn: "Swell",
      oren: "Storm",
      rook: "Storm",
      brin: "Storm",
    };
  if (tracks)
    return {
      brine: "Fair",
      rowan: "Fair",
      clinker: "Fair",
      rime: "Fair",
      delta: "Fair",
      fenn: "Clear tide",
      oren: "Fair",
      rook: "Fair",
      brin: "Fair",
    };
  if (hearths)
    return {
      brine: "Fair",
      rowan: "Fair",
      clinker: "Fair",
      rime: "Fair",
      delta: "Fair",
    };
  if (beyond)
    return {
      vale: "Fair",
      delta: "Fair",
      brine: "Fair",
      rowan: "Fair",
      clinker: "Fair",
      rime: "Fair",
      vault: "",
      court: "",
    };
  const data = async (name) =>
    JSON.parse(
      await readFile(
        new URL("../../shared/field_" + name + ".json", import.meta.url),
        "utf8",
      ),
    );
  const { places } = await data("almanac");
  const { stories } = await data("origins");
  const fronts = {};
  for (const { id } of stories) {
    const choices = places[id].weather;
    fronts[id] = ["Swell", "Snow", "Ash", "Storm", "Rain", "Mist"].find(
      (front) => choices.includes(front),
    );
    if (!fronts[id]) throw Error("Missing regional weather for " + id);
  }
  if (Object.keys(fronts).length < 9) throw Error("Missing starter climates");
  if (banks) {
    const shores = {};
    for (const id of ["alden", "rook", "oren", "sol"]) {
      if (!fronts[id]) throw Error("Missing bank region " + id);
      shores[id] = fronts[id];
    }
    return shores;
  }
  return fronts;
}

function climateLuma(file) {
  const pixels = execFileSync("magick", [
    file,
    "-resize",
    "417x235!",
    "-grayscale",
    "Rec709Luma",
    "-depth",
    "8",
    "gray:-",
  ]);
  if (pixels.length !== 417 * 235) throw Error("Invalid luma plane " + file);
  return pixels;
}

function exposureStats(pixels) {
  pixels.sort();
  const percent = (predicate) =>
    (100 * pixels.filter(predicate).length) / pixels.length;
  return {
    median: pixels[Math.floor(pixels.length / 2)],
    dark: percent((y) => y <= 5),
    bright: percent((y) => y >= 250),
  };
}

function doorwayLuma(file, glass) {
  const pixels = execFileSync("magick", [
    file,
    "-resize",
    "340x191!",
    "-crop",
    glass ? "44x25+148+39" : "35x34+132+132",
    "+repage",
    "-grayscale",
    "Rec709Luma",
    "-depth",
    "8",
    "gray:-",
  ]);
  if (pixels.length !== (glass ? 44 * 25 : 35 * 34))
    throw Error("Missing doorway sample in " + file);
  return pixels;
}

function deckContact(key, browserFile, nativeFile) {
  const pose = landings ? key.slice(key.indexOf("-") + 1) : key;
  const flatDeck = [
    [484, 506, 383, 496],
    [714, 534, 871, 549],
  ];
  const marks = {
    "climate-near": flatDeck,
    "climate-weather": [
      [624, 474, 496, 470],
      [890, 550, 588, 547],
    ],
    "brin-climate-near": [
      [484, 496, 383, 486],
      [714, 524, 835, 536],
    ],
    "oren-climate-near": flatDeck,
    "brin-climate-weather": [
      [624, 464, 496, 460],
      [890, 532, 748, 517],
    ],
    "oren-climate-weather": [
      [624, 474, 496, 470],
      [890, 542, 748, 527],
    ],
  }[pose];
  if (!marks) return;
  const samples = (file) => {
    const pixels = execFileSync("magick", [
      file,
      "-resize",
      "1280x720!",
      "-grayscale",
      "Rec709Luma",
      "-depth",
      "8",
      "gray:-",
    ]);
    if (pixels.length !== 1280 * 720)
      throw Error("Invalid contact plane " + file);
    const mean = (x, y) => {
      let sum = 0;
      for (let row = y; row < y + 10; row++)
        for (let col = x; col < x + 28; col++) sum += pixels[row * 1280 + col];
      return sum / 280;
    };
    return marks.map(([x, y, rx, ry]) => ({
      shadow: mean(x, y),
      deck: mean(rx, ry),
    }));
  };
  return { web: samples(browserFile), metal: samples(nativeFile) };
}

function pavingSample(key, browserFile, nativeFile) {
  const site = key.split("-")[0];
  const crop =
    site === "vale"
      ? [186, 86, 130, 146]
      : ["rime", "clinker"].includes(site)
        ? [96, 42, 227, 234]
        : [80, 32, 273, 166];
  const floor = surfaceLuma(crop, browserFile, nativeFile);
  if (!deckWalk && key === "brin-climate-weather")
    floor.reflection = surfaceLuma([374, 128, 46, 53], browserFile, nativeFile);
  return floor;
}

function surfaceLuma([width, height, x, y], browserFile, nativeFile) {
  const sample = (file) => {
    const pixels = execFileSync("magick", [
      file,
      "-resize",
      "640x360!",
      "-grayscale",
      "Rec709Luma",
      "-crop",
      `${width}x${height}+${x}+${y}`,
      "+repage",
      "-depth",
      "8",
      "gray:-",
    ]);
    if (pixels.length !== width * height)
      throw Error("Missing floor sample in " + file);
    return pixels;
  };
  const web = sample(browserFile);
  const metal = sample(nativeFile);
  const mean = (pixels) =>
    pixels.reduce((sum, p) => sum + p, 0) / pixels.length;
  const error = mean(web.map((p, i) => Math.abs(p - metal[i])));
  web.sort();
  metal.sort();
  const middle = Math.floor(web.length * 0.5);
  const peak = Math.floor(web.length * 0.95);
  return {
    web: mean(web),
    metal: mean(metal),
    error,
    median: { web: web[middle], metal: metal[middle] },
    p95: { web: web[peak], metal: metal[peak] },
  };
}

function compareExposure(keys, report, prefix) {
  const roadLight = new Map();
  const failures = [];
  const starterViews =
    !pairedClimate && !booths && process.env.FIELD_RIDGES !== "1";
  const medianLimit = foundations ? 25 : starterViews ? 15 : Infinity;
  for (const key of keys) {
    const browserFile = join(dirname(report), key + ".png");
    const nativeFile = prefix + "-" + key + ".png";
    const browserPixels = climateLuma(browserFile);
    const nativePixels = climateLuma(nativeFile);
    if (roadSeams && !key.endsWith("-weather")) {
      const boundary = key.split("_")[1];
      for (const [renderer, pixels] of [
        ["Chrome", browserPixels],
        ["Metal", nativePixels],
      ]) {
        const name = renderer + " " + boundary;
        const mean =
          pixels.reduce((total, pixel) => total + pixel, 0) / pixels.length;
        if (roadLight.has(name)) {
          const shift = Math.abs(roadLight.get(name) - mean);
          if (shift > 5)
            failures.push(name + " brightness changed by " + shift.toFixed(2));
          roadLight.delete(name);
        } else roadLight.set(name, mean);
      }
    }
    const pixelError =
      browserPixels.reduce(
        (sum, value, i) => sum + Math.abs(value - nativePixels[i]),
        0,
      ) / browserPixels.length;
    const web = exposureStats(browserPixels);
    const metal = exposureStats(nativePixels);
    if (roadDoors) {
      const glass = key.includes("_glass");
      const pane = doorwayLuma(browserFile, glass);
      const reference = doorwayLuma(nativeFile, glass);
      const error =
        pane.reduce(
          (sum, value, i) => sum + Math.abs(value - reference[i]),
          0,
        ) / pane.length;
      console.log("Doorway luma", key, error.toFixed(2));
      if (error > 36)
        failures.push(key + " pane error " + error.toFixed(2) + " exceeds 36");
    }
    const floor =
      paving && !landings
        ? pavingSample(key, browserFile, nativeFile)
        : undefined;
    const shore =
      outcrops && key.startsWith("sol-climate-")
        ? {
            bank: surfaceLuma([108, 136, 18, 198], browserFile, nativeFile),
            rightWater: surfaceLuma(
              [70, 240, 556, 92],
              browserFile,
              nativeFile,
            ),
            upperWater: surfaceLuma(
              [220, 66, 260, 14],
              browserFile,
              nativeFile,
            ),
          }
        : undefined;
    const contact = deckWalk
      ? deckContact(key, browserFile, nativeFile)
      : undefined;
    if (landings && deckWalk && !key.includes("-climate-step")) {
      if (!contact) throw Error("Missing boot samples for " + key);
      for (const [renderer, pair] of Object.entries(contact)) {
        if (pair.every((patch) => patch.shadow >= patch.deck))
          failures.push(key + " missing both boot shadows in " + renderer);
      }
    }
    console.log(
      JSON.stringify({ key, web, metal, pixelError, floor, contact, shore }),
    );
    if (outcrops && key === "kest-climate-moon") {
      for (const [renderer, sample] of Object.entries({ web, metal })) {
        if (sample.dark > 6 || sample.median < 11)
          failures.push(key + " lost forest detail in " + renderer);
      }
    }
    if (web.dark > metal.dark + 8 || web.bright > metal.bright + 5)
      failures.push(key + " clipping");
    const gap = Math.abs(web.median - metal.median);
    if (gap > medianLimit)
      failures.push(key + " median gap " + gap + " exceeds " + medianLimit);
  }
  if (roadLight.size) failures.push("unpaired road lights");
  if (failures.length)
    throw Error("Check browser exposure in " + failures.join(", "));
}

function climateKeys(fronts) {
  return Object.keys(fronts).flatMap((place) => [
    ...climateViews.map((view) => place + "-climate-" + view),
    ...(booths ? [0, 1, 2].map((i) => place + "-booth" + i) : []),
  ]);
}

function checkClimate(views, fronts) {
  const roadCameras = new Map();
  for (const [place, front] of Object.entries(fronts)) {
    let baseline;
    for (const view of climateViews) {
      const key = place + "-climate-" + view;
      const sample = views.get(key);
      if (!sample) throw Error("Missing climate view " + key);
      if (confluence && (sample.tide_clock ?? -1) !== tideClock)
        throw Error("Mismatched tide clock at " + key);
      const pose = JSON.stringify(checkView(key, sample, sample.layered));
      if (roadSeams) {
        const boundary = key.split("_")[1];
        if (roadCameras.has(boundary) && roadCameras.get(boundary) !== pose)
          throw Error("Camera moved across road boundary " + boundary);
        roadCameras.set(boundary, pose);
      }
      baseline ??= pose;
      const district =
        roadDoors || roadSeams || quay
          ? place.split("_")[0]
          : confluence
            ? islandClimates.get(place)[view]
            : caverns
              ? place === "hound" || (wards && !place.startsWith("amber_lock_"))
                ? "court"
                : "vault"
              : place;
      const clear = district === "fenn" ? "Clear tide" : "Fair";
      if (
        ((pairedClimate && !paving && !roadDoors) ||
        view.startsWith("step") ||
        (axles && view === "cutaway")
          ? view !== climateViews[0] && pose === baseline
          : pose !== baseline) ||
        sample.layered !== (sample.camera.length === 17) ||
        !Number.isFinite(sample.density) ||
        sample.density <= 0 ||
        !Number.isFinite(sample.curve) ||
        (sample.layered ? sample.curve <= 0 : sample.curve !== 0) ||
        sample.active !== district ||
        sample.front !==
          (view === "weather" || (beyond && !trackWeather && !confluence)
            ? front
            : clear) ||
        sample.hour !==
          (view === "moon" ? 22 : roadSeams && view === "weather" ? 8 : 12) ||
        sample.far !== 42 ||
        !(sample.calls > 0) ||
        !(sample.sun > 0)
      )
        throw Error("Unmatched climate view " + key);
    }
  }
  if (booths) {
    for (const place of Object.keys(fronts)) {
      const sun = views.get(place + "-climate-sun");
      let previous = Infinity;
      for (const frame of [0, 1, 2]) {
        const key = place + "-booth" + frame;
        const sample = views.get(key);
        const camera = checkView(key, sample, sun.layered);
        if (
          sample.layered !== sun.layered ||
          camera.length !== sun.camera.length ||
          sample.far !== sun.far ||
          sample.density !== sun.density ||
          sample.curve !== sun.curve
        )
          throw Error("Unmatched booth fog at " + key);
        if (
          sample.host !== "detour_" + place + "_0" ||
          !(sample.distance < previous && sample.distance > 0.8)
        )
          throw Error("Invalid approach to " + place);
        if (
          !Number.isFinite(sample.facing_error) ||
          sample.facing_error < 0 ||
          (frame === 2 && sample.facing_error >= 0.72)
        )
          throw Error("Invalid host facing at " + key);
        previous = sample.distance;
      }
      if (previous > 1.5) throw Error("Stopped short of " + place);
    }
  }
}

function checkTone(key, sample) {
  const [hero, , , code] = key.split("-");
  if (sample?.model !== hero || sample.style !== code + "/")
    throw Error("Missing inspection appearance for " + key);
}

function checkFarPlanes(views) {
  for (const place of ["rook", "mira", "kest", "vara"]) {
    for (const level of ["performance", "high"]) {
      if (place === "rook" && level === "high") continue;
      for (const angle of [0, 180]) {
        let baseline;
        for (const view of ["normal", "baseline", "repeat"]) {
          const key = [place, level, angle, view].join("-");
          const sample = views.get(key);
          const pose = JSON.stringify(checkView(key, sample));
          baseline ??= pose;
          const far = view !== "baseline" ? 112 : level === "high" ? 42 : 36;
          if (
            pose !== baseline ||
            sample.far !== far ||
            sample.active !== place ||
            !(sample.arm > 20.5 && sample.arm < 20.8) ||
            !(sample.calls > 0)
          )
            throw Error("Unmatched far-plane view " + key);
        }
      }
    }
  }
}

function coastName(index) {
  const frame = String(index % 145).padStart(3, "0");
  return arcs[Math.floor(index / 145)] + "-" + frame + ".jpg";
}

async function checkRecording(lines, folder) {
  const summaries = lines.filter((line) =>
    line.startsWith("PROFILE coast recording "),
  );
  if (summaries.length !== 1)
    throw Error("Expected a single coast recording in " + folder);
  const digests = new Set();
  let bytes = 0;
  for (let i = 0; i < arcs.length * 145; i++) {
    const path = join(folder, coastName(i));
    const image = await readFile(path);
    bytes += image.length;
    if (bytes > 192 * 1024 * 1024)
      throw Error("Oversize recording in " + folder);
    const sof = image.indexOf(Buffer.from([0xff, 0xc0]));
    if (
      image.length < 100 ||
      image.readUInt16BE(0) !== 0xffd8 ||
      sof < 2 ||
      sof + 10 > image.length ||
      image.readUInt16BE(sof + 5) !== 720 ||
      image.readUInt16BE(sof + 7) !== 1280 ||
      image.readUInt16BE(image.length - 2) !== 0xffd9
    )
      throw Error("Invalid 1280x720 JPEG " + path);
    const digest = createHash("sha256").update(image).digest("hex");
    if (digests.has(digest)) throw Error("Duplicate coast frame " + path);
    digests.add(digest);
  }
  if (
    !summaries[0].startsWith(
      "PROFILE coast recording " +
        digests.size +
        " frames " +
        bytes +
        " bytes ",
    )
  )
    throw Error("Incorrect coast recording totals in " + folder);
  console.log("Verified", digests.size, "coast frames,", bytes, "bytes");
}

function checkDeckStride(lines, place) {
  const prefix = "PROFILE steps " + place + " ";
  const frames = lines.filter((line) => line.startsWith(prefix));
  if (frames.length !== 48) throw Error("Incomplete stride at " + place);
  const swings = [0, 0];
  const plants = [0, 0];
  for (const [index, frame] of frames.entries()) {
    const label = prefix + index + " ";
    if (!frame.startsWith(label)) throw Error("Expected " + label);
    const feet = JSON.parse(frame.slice(label.length));
    if (feet.length !== 2) throw Error("Missing boot at " + label);
    for (const [side, [fixed, x, gap]] of feet.entries()) {
      if (
        typeof fixed !== "boolean" ||
        !Number.isFinite(x) ||
        !Number.isFinite(gap) ||
        gap < -0.003
      )
        throw Error("Invalid sole contact at " + label);
      if (fixed && gap < 0.012) plants[side]++;
      if (!fixed && gap > 0.05) swings[side]++;
    }
    if (!feet.some(([fixed, , gap]) => fixed && gap < 0.012))
      throw Error("Unsupported walk at " + label);
  }
  if (Math.min(...plants, ...swings) < 4)
    throw Error("Incomplete weight transfer at " + place);
}

function checkArchive(views, errors) {
  archiveFrames.forEach((frame, i) => {
    const angles = new Set();
    for (let step = 0; step < 4; step++) {
      const key = archiveKeys[4 * i + step];
      const shot = views.get(key);
      if (
        !shot ||
        shot.stage !== frame.phase ||
        !(shot.mark > 0) ||
        shot.mantle !== (frame.phase === 1 ? 0 : frame.phase) ||
        !shot.badge?.includes(frame.cast) ||
        !Number.isFinite(shot.yaw)
      )
        errors.push("Wrong Archivist display " + key);
      else {
        checkView(key, shot);
        angles.add(shot.yaw);
      }
    }
    if (angles.size !== 4) errors.push("Frozen Archivist orbit " + i);
  });
}

async function readViews(
  path,
  expected,
  platform,
  prefix,
  pair,
  fronts,
  motion,
) {
  const text = await readFile(path, "utf8");
  const report = text.trimStart().startsWith("{") ? JSON.parse(text) : null;
  const lines = report ? report.evidence : text.split(/\r?\n/);
  if (pair || process.env.FIELD_PAIR_REVISION) {
    const revisions = lines.filter((line) =>
      line.startsWith("PROFILE revision "),
    );
    const revision = revisions[0]?.slice("PROFILE revision ".length).trim();
    if (revisions.length !== 1 || !/^[a-f0-9]{40}$/.test(revision ?? ""))
      throw Error("Expected one clean benchmark revision in " + path);
    const expectedRevision = process.env.FIELD_PAIR_REVISION || pair?.revision;
    if (expectedRevision && revision !== expectedRevision)
      throw Error("Mismatched benchmark revision in " + path);
    if (pair) pair.revision = revision;
  }
  if (platform) {
    const native = platform === "mac";
    const driver = native ? "metal forward_plus" : "opengl3 gl_compatibility";
    const renderers = lines.filter((line) =>
      line.includes("PROFILE renderer "),
    );
    if (
      native === Boolean(report) ||
      lines.some((line) =>
        /SCRIPT ERROR:|SHADER ERROR:|^\s*ERROR:|WARNING: .*([Ll]eaked|still in use at exit)|Expedition QA failed/.test(
          line.replace(/\u001b\[[0-9;]*m/g, ""),
        ),
      ) ||
      renderers.length !== 1 ||
      renderers[0].trim() !== "PROFILE renderer " + driver
    )
      throw Error("Expected a " + driver + " capture in " + path);
  }
  const views = new Map();
  const samples = (fronts || expected === archiveKeys) && new Map();
  if (
    report?.errors.length ||
    lines.filter((line) => line.trim() === "PROFILE finished").length !== 1 ||
    lines.some((line) => line.includes("PROFILE incomplete"))
  )
    throw Error("Incomplete benchmark run in " + path);
  if (
    !report &&
    !lines.some((line) => line.includes("PROFILE renderer metal forward_plus"))
  )
    throw Error("Expected a Metal Forward+ log in " + path);
  for (const line of lines) {
    const match = line.match(/PROFILE ([\w-]+) (\{.*\})/);
    if (!match || !expected.includes(match[1])) continue;
    const [, key, json] = match;
    if (views.has(key)) throw Error("Duplicate pose " + key);
    const sample = JSON.parse(json);
    const pose = checkView(
      key,
      sample,
      fronts ? sample.layered : Boolean(platform) && expected !== toneKeys,
      !motion,
    );
    if (expected === toneKeys) checkTone(key, sample);
    if (allArrivals && arrivals.includes(key)) {
      if (
        typeof sample.layered !== "boolean" ||
        !Number.isFinite(sample.density) ||
        sample.density <= 0 ||
        !Number.isFinite(sample.curve) ||
        (sample.layered ? sample.curve <= 0 : sample.curve !== 0)
      )
        throw Error("Invalid arrival fog for " + key);
      const camera = sample.layered ? pose : pose.slice(0, 15);
      views.set(key, [...camera, sample.density, sample.curve]);
    } else {
      views.set(key, fronts ? [...pose, sample.density, sample.curve] : pose);
    }
    samples?.set(key, sample);
    motion?.set(key, sample);
  }
  if (expected === archiveKeys) {
    const errors = [];
    checkArchive(samples, errors);
    if (errors.length) throw Error(errors.join(", ") + " in " + path);
  }
  if (fronts) checkClimate(samples, fronts);
  if (fronts && deckStride)
    for (const place of Object.keys(fronts)) checkDeckStride(lines, place);
  if (expected === toneKeys) {
    for (const key of toneKeys) {
      const neutral = key.replace("003000", "000000");
      if (JSON.stringify(views.get(key)) !== JSON.stringify(views.get(neutral)))
        throw Error("Changed tone camera at " + key);
    }
  }
  for (const key of expected) {
    if (!views.has(key) || (report && !report.shots.includes(key)))
      throw Error("Missing " + key + " in " + path);
  }
  if (platform) {
    const images = new Set();
    if (report && new Set(report.shots).size !== report.shots.length)
      throw Error("Repeated browser shot in " + path);
    for (const key of expected) {
      const camera = views.get(key);
      if (camera[1] !== 1280 || camera[2] !== 720)
        throw Error("Expected a 1280x720 view for " + key);
      if (
        arrivals.includes(key) &&
        !key.endsWith("-clean") &&
        JSON.stringify(camera) !== JSON.stringify(views.get(key + "-clean"))
      )
        throw Error("Mismatched HUD pair for " + key);
      const file = report
        ? join(dirname(path), key + ".png")
        : prefix + "-" + key + ".png";
      const image = await readFile(file);
      if (
        image.length < 45 ||
        image.toString("hex", 0, 8) !== "89504e470d0a1a0a" ||
        image.readUInt32BE(16) !== camera[1] ||
        image.readUInt32BE(20) !== camera[2] ||
        image.subarray(-8, -4).toString("ascii") !== "IEND"
      )
        throw Error("Invalid benchmark PNG " + file);
      const digest = createHash("sha256").update(image).digest("hex");
      if (images.has(digest)) throw Error("Duplicate benchmark image " + file);
      images.add(digest);
    }
    if (expected.includes(arcViews[0])) {
      if (recordCoast)
        await checkRecording(
          lines,
          report ? join(dirname(path), "coast") : prefix + "-coast",
        );
      for (const arc of arcs) {
        const start = "PROFILE path " + arc + " ";
        const samples = lines.filter((line) => line.startsWith(start));
        if (samples.length !== 145)
          throw Error("Incomplete camera path " + arc);
        let previous;
        for (const [i, sample] of samples.entries()) {
          const label = start + i + " ";
          if (!sample.startsWith(label))
            throw Error("Out of sequence " + label);
          const camera = checkView(
            label,
            JSON.parse(sample.slice(label.length)),
          );
          const wave = Math.sin((i * Math.PI) / 144);
          const reef = arc === "fenn-coast";
          const vent = arc === "rook-vent";
          const radius = (reef ? 3.8 : 5.3) - (vent ? 2.9 : 1.2) * wave;
          const height = 0.54 + (vent ? 0.97 * wave : 0);
          const distance = radius * Math.hypot(1, height);
          const clear = Math.max(0.2, distance - (reef ? 2.5 : 4));
          if (
            Math.abs(camera[15] - clear) > 0.026 ||
            Math.abs(camera[16] - clear - (reef ? 25.5 : 23)) > 0.026
          )
            throw Error("Stale fog depth " + label);
          if (
            camera[1] !== 1280 ||
            camera[2] !== 720 ||
            (previous &&
              (camera[0] !== previous[0] ||
                camera
                  .slice(3, 15)
                  .every((value, k) => value === previous[k + 3])))
          )
            throw Error("Invalid camera movement " + label);
          if (
            i % 18 === 0 &&
            JSON.stringify(camera) !==
              JSON.stringify(views.get(arc + String(i / 18).padStart(2, "0")))
          )
            throw Error("Capture differs from path " + label);
          views.set(arc + "/" + i, camera);
          previous = camera;
        }
      }
    }
  }
  return views;
}

const route = [...arrivals, ...buildingViews, ...geologyViews, ...arcViews];
if (process.argv[2] === "--compare-bridge") {
  const [, , , first, second] = process.argv;
  if (!first || !second || first === second)
    throw Error("Supply two different Mac capture prefixes");
  const frames = new Map();
  for (const slope of ["climb", "descend"])
    for (let i = 0; i <= 12; i++)
      for (const angle of ["", "-rear", "-play"])
        frames.set("kest-" + slope + String(i).padStart(2, "0") + angle, i * 9);
  let previous;
  for (const prefix of [first, second]) {
    const motion = new Map();
    await readViews(
      prefix + ".log",
      [...frames.keys()],
      "mac",
      prefix,
      null,
      null,
      motion,
    );
    for (const [key, frame] of frames) {
      const sample = motion.get(key);
      const front = motion.get(key.split(/-(?:play|rear)$/)[0]);
      if (
        sample.frame !== frame ||
        !sample.hero ||
        sample.hero !== motion.get("kest-climb00").hero ||
        sample.mount !== "" ||
        !sample.rider ||
        sample.rider !== front.rider
      )
        throw Error("Inconsistent on-foot jump at " + key);
      if (!previous) continue;
      const base = previous.get(key);
      if (
        sample.hero !== base.hero ||
        sample.rider !== base.rider ||
        sample.camera.some((v, i) => Math.abs(v - base.camera[i]) > 0.001)
      )
        throw Error("Bridge pose changed at " + key);
    }
    previous = motion;
  }
  console.log(
    "Matched",
    frames.size,
    "bridge poses and verified both sets of captures",
  );
  process.exit(0);
}
if (process.argv[2] === "--climate-fronts") {
  console.log(JSON.stringify(await climateFronts()));
  process.exit(0);
}
if (process.argv[2] === "--verify-native-climate") {
  const fronts = await climateFronts();
  const keys = climateKeys(fronts);
  const [, , , path, prefix] = process.argv;
  await readViews(path, keys, "mac", prefix, null, fronts);
  console.log("Verified", keys.length, "native climate views");
  process.exit(0);
}
if (process.argv[2] === "--verify-route") {
  await readViews(process.argv[3], route, "web");
  console.log(
    "Verified",
    route.length,
    "browser views and",
    arcs.length * 145,
    "camera samples",
  );
  process.exit(0);
}
if (
  [
    "--compare-archive",
    "--compare-tones",
    "--compare-climate",
    "--compare-route",
    "--compare-arrivals",
    "--compare-geology",
    "--compare-buildings",
    "--compare-lens",
  ].includes(process.argv[2])
) {
  const survey = process.argv[2].slice("--compare-".length);
  const fronts = survey === "climate" ? await climateFronts() : null;
  const expected = fronts
    ? climateKeys(fronts)
    : survey === "route"
      ? route
      : survey === "arrivals"
        ? arrivals
        : survey === "buildings"
          ? [...arrivals, ...buildingViews, ...(ashTrail ? orchardViews : [])]
          : survey === "lens"
            ? [...arrivals, ...lensViews]
            : survey === "tones"
              ? toneKeys
              : survey === "archive"
                ? archiveKeys
                : [...arrivals, ...geologyViews, ...arcViews];
  const strict =
    survey === "archive" ||
    survey === "tones" ||
    Boolean(fronts) ||
    survey === "arrivals" ||
    survey === "route";
  if (strict && !process.argv[5])
    throw Error(
      "Expected browser report.json, Metal log and native PROFILE_OUT prefix",
    );
  const pair = strict ? {} : null;
  const first = await readViews(
    process.argv[3],
    expected,
    strict ? "web" : null,
    undefined,
    pair,
    fronts,
  );
  const second = await readViews(
    process.argv[4],
    expected,
    strict ? "mac" : null,
    process.argv[5],
    pair,
    fronts,
  );
  for (const [key, camera] of first) {
    const other = second.get(key);
    if (
      camera.length !== other.length ||
      camera.some(
        (value, i) =>
          Math.abs(value - other[i]) > (i < 3 ? 0 : i < 6 ? 0.001 : 0.0001),
      )
    )
      throw Error("Mismatched camera for " + key);
  }
  console.log("Matched", expected.length, survey, "camera poses");
  if (fronts && process.env.FIELD_LUMA === "1")
    compareExposure(
      expected.filter((key) => key.includes("-climate-")),
      process.argv[3],
      process.argv[5],
    );
  if (survey === "route")
    console.log("Matched", first.size - expected.length, "camera path samples");
  process.exit(0);
}

const port = Number(process.argv[2]);
if (!Number.isInteger(port) || port < 1024 || port > 65535)
  throw Error("Usage: node client/e2e/expedition-benchmark.mjs PORT");
// Check the static shell before any game code can start ticking a save.
// A failed bind can otherwise leave a player's preview on the expected port.
const origin = "http://127.0.0.1:" + port;
const shell = await fetch(origin, {
  redirect: "error",
  signal: AbortSignal.timeout(5000),
});
if (
  !shell.ok ||
  !(await shell.text()).includes(
    `<meta name="kithlands-run" content="${tour}">`,
  )
)
  throw Error("Expected an isolated " + tour + " export on port " + port);
const root = fileURLToPath(new URL("../tmp/", import.meta.url));
await mkdir(root, { recursive: true });
const dir = await mkdtemp(join(root, "expedition-benchmark-"));
console.log(dir);
const profile = join(dir, "state");
try {
  await capture(dir);
  if (process.env.FIELD_RETURNING === "1") {
    const second = join(dir, "returning");
    await mkdir(second);
    // Relaunch on the same isolated disk profile, without retaining the game
    // process or its in-memory shader, resource and world state.
    await capture(second);
  }
} finally {
  await rm(profile, { recursive: true, force: true, maxRetries: 3 });
}

function lavaSummary(samples, evidence) {
  if (!samples?.length)
    throw Error("GPU timing unavailable or no valid lava samples");
  const lit = [1, 2, 4, 7];
  const windows = Array.from({ length: 8 }, (_, index) => {
    const prefix = "PROFILE rook-heat" + index + " ";
    const line = evidence.find((row) => row.startsWith(prefix));
    if (!line) throw Error("Missing lava window " + index);
    const { frames, calls, primitives } = JSON.parse(line.slice(prefix.length));
    const rows = samples.filter((sample) => sample.index === index);
    if (rows.length < frames * 0.95 || rows.length > frames || rows.length < 2)
      throw Error(
        "Insufficient GPU coverage for lava window " +
          index +
          " (" +
          rows.length +
          "/" +
          frames +
          ")",
      );
    if (
      rows.some(
        (row) =>
          row.lit !== lit.includes(index) ||
          !Number.isFinite(row.ns) ||
          row.ns <= 0,
      )
    )
      throw Error("Invalid GPU reading in lava window " + index);
    const ms = rows.map((row) => row.ns / 1e6).sort((a, b) => a - b);
    return {
      index,
      lit: lit.includes(index),
      frames,
      calls,
      primitives,
      missing: frames - ms.length,
      mean_ms: ms.reduce((sum, t) => sum + t, 0) / ms.length,
      p95_ms: ms[Math.floor(0.95 * ms.length)],
    };
  });
  if (
    windows.reduce((sum, w) => sum + w.frames - w.missing, 0) !== samples.length
  )
    throw Error("Unexpected lava samples");
  const paired_ms = [0, 2, 4, 6].map((i) => {
    const a = windows[i],
      b = windows[i + 1];
    if (a.calls !== b.calls || a.primitives !== b.primitives)
      throw Error("Lava geometry changed during comparison");
    return a.lit ? a.mean_ms - b.mean_ms : b.mean_ms - a.mean_ms;
  });
  return { windows, paired_ms };
}

async function capture(dir) {
  const tablet = process.env.FIELD_TABLET === "1";
  const browser = await chromium.launchPersistentContext(profile, {
    viewport: tablet
      ? { width: 1024, height: 640 }
      : { width: 1280, height: 720 },
    hasTouch: tablet,
    deviceScaleFactor: 1,
    headless:
      !!stagedFrames || landscapeAudit || !process.argv.includes("--headed"),
    ...(process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const evidence = [];
  const errors = [];
  const shots = new Map();
  const traceBuffers = process.env.FIELD_BUFFERS === "1";
  const buffers = {};
  const triangles = process.env.FIELD_TRIANGLES === "1" ? {} : null;
  const paired =
    !death && !garden && !patrolSites && !riderGrade && !bridgeJump;
  const views = new Map();
  const landscapes = [];
  let timing = {};
  try {
    const page = browser.pages()[0] || (await browser.newPage());
    if (triangles) {
      await page.addInitScript(() => {
        let count = 0;
        const api = WebGL2RenderingContext.prototype;
        for (const method of [
          "drawArrays",
          "drawElements",
          "drawArraysInstanced",
          "drawElementsInstanced",
        ]) {
          const draw = api[method];
          const index = method.startsWith("drawArrays") ? 2 : 1;
          const instanced = method.endsWith("Instanced");
          api[method] = function (...args) {
            if (args[0] === this.TRIANGLES && this.canvas.id === "canvas") {
              count +=
                Math.floor(args[index] / 3) * (instanced ? args.at(-1) : 1);
            }
            return draw.apply(this, args);
          };
        }
        function sample() {
          if (count) window.submittedTriangles = count;
          count = 0;
          requestAnimationFrame(sample);
        }
        requestAnimationFrame(sample);
      });
    }
    if (recordCoast) {
      const folder = join(dir, "coast");
      await mkdir(folder);
      let next = 0;
      await page.exposeFunction("saveCoastFrame", async (name, data) => {
        if (next >= arcs.length * 145 || name !== coastName(next))
          throw Error("Unexpected coast frame " + name);
        await writeFile(join(folder, name), Buffer.from(data, "base64"), {
          flag: "wx",
        });
        next++;
      });
      await page.addInitScript(() => {
        window.recordCoastFrame = async (name, data) => {
          await window.saveCoastFrame(name, data);
          window.benchmarkCaptured = name;
        };
      });
    }
    if (traceBuffers)
      await page.addInitScript(() => {
        const api = WebGL2RenderingContext.prototype;
        const bindings = new Map();
        for (const name of [
          "ARRAY_BUFFER",
          "ELEMENT_ARRAY_BUFFER",
          "UNIFORM_BUFFER",
          "TRANSFORM_FEEDBACK_BUFFER",
          "COPY_READ_BUFFER",
          "COPY_WRITE_BUFFER",
          "PIXEL_PACK_BUFFER",
          "PIXEL_UNPACK_BUFFER",
        ])
          bindings.set(api[name], [name, api[name + "_BINDING"]]);
        const allocations = new WeakMap();
        const groups = new Map();
        const failures = [];
        const remove = (buffer) => {
          const group = allocations.get(buffer);
          if (!group) return;
          group.count--;
          allocations.delete(buffer);
        };
        const upload = api.bufferData;
        api.bufferData = function (...args) {
          upload.apply(this, args);
          const [target, source, usage, start = 0, length = 0] = args;
          const [name, binding] = bindings.get(target);
          const buffer = this.getParameter(binding);
          if (!buffer) {
            failures.push("No bound " + name);
            return;
          }
          const stride = source?.BYTES_PER_ELEMENT ?? 1;
          const bytes =
            typeof source === "number"
              ? source
              : length
                ? length * stride
                : (source?.byteLength ?? 0) - start * stride;
          remove(buffer);
          const key = [name, usage, bytes].join("/");
          if (!groups.has(key))
            groups.set(key, { name, usage, bytes, count: 0 });
          const group = groups.get(key);
          group.count++;
          allocations.set(buffer, group);
        };
        const release = api.deleteBuffer;
        api.deleteBuffer = function (buffer) {
          release.call(this, buffer);
          remove(buffer);
        };
        window.liveBuffers = () => {
          const sizes = [...groups.values()]
            .filter((g) => g.count > 0)
            .sort((a, b) => b.count * b.bytes - a.count * a.bytes);
          return {
            total: sizes.reduce((sum, g) => sum + g.count * g.bytes, 0),
            sizes,
            failures,
          };
        };
      });
    const fronts = climate ? await climateFronts() : {};
    if (climate)
      await page.addInitScript((data) => {
        window.climateFronts = JSON.stringify(data);
      }, fronts);
    if (neckRoster.length)
      await page.addInitScript((roster) => {
        window.neckRoster = JSON.stringify(roster);
      }, neckRoster);
    if (archiveFrames.length)
      await page.addInitScript((frames) => {
        window.archiveFrames = JSON.stringify(frames);
      }, archiveFrames);
    if (enemyRoster.length)
      await page.addInitScript((rows) => {
        window.enemyForms = JSON.stringify(rows);
      }, enemyRoster);
    if (paired || landscapeAudit || bridgeJump || enemyRoster.length)
      await page.addInitScript(() => {
        window.benchmarkCaptured = "";
      });
    await page.addInitScript(() => {
      const stalls = [];
      if (PerformanceObserver.supportedEntryTypes.includes("longtask")) {
        new PerformanceObserver((list) => {
          for (const entry of list.getEntries())
            stalls.push([
              Math.round(entry.startTime),
              Math.round(entry.duration),
            ]);
        }).observe({ type: "longtask", buffered: true });
      }
      window.expeditionStalls = stalls;
    });
    // Diagnostic runs only. Timing WebGL status calls can itself perturb compilation.
    if (process.env.FIELD_SHADER_TIMING === "1") {
      await page.addInitScript(() => {
        const waits = (window.shaderWaits = []);
        const gl = WebGL2RenderingContext.prototype;
        for (const [name, status] of [
          ["getShaderParameter", gl.COMPILE_STATUS],
          ["getProgramParameter", gl.LINK_STATUS],
        ]) {
          // Include sub-millisecond queries in totals. A fast driver cache hit
          // can hide hundreds of program variants from the detailed log.
          window.shaderTotals ??= {};
          const total = (window.shaderTotals[name] = { count: 0, wait_ms: 0 });
          const query = gl[name];
          gl[name] = function (object, parameter) {
            if (parameter !== status)
              return query.call(this, object, parameter);
            const start = performance.now();
            const value = query.call(this, object, parameter);
            const duration = performance.now() - start;
            total.count++;
            total.wait_ms += duration;
            if (duration >= 1)
              waits.push([Math.round(start), Math.round(duration), name]);
            return value;
          };
        }
      });
    }
    if (bounce && process.env.FIELD_GPU_TIMING === "1") {
      await page.addInitScript(() => {
        const pending = [];
        const samples = [];
        let gl, timer, active;
        function drain() {
          const ready = [];
          while (
            pending.length &&
            gl.getQueryParameter(pending[0].query, gl.QUERY_RESULT_AVAILABLE)
          ) {
            ready.push(pending.shift());
          }
          if (gl.getParameter(timer.GPU_DISJOINT_EXT)) {
            for (const entry of [...ready, ...pending])
              gl.deleteQuery(entry.query);
            pending.length = 0;
            return;
          }
          for (const { query, index, lit } of ready) {
            const ns = gl.getQueryParameter(query, gl.QUERY_RESULT);
            gl.deleteQuery(query);
            samples.push({ index, lit, ns });
          }
        }
        window.lavaTimer = {
          begin() {
            if (!gl) {
              gl = document.getElementById("canvas").getContext("webgl2");
              timer = gl?.getExtension("EXT_disjoint_timer_query_webgl2");
            }
            if (!timer) return;
            drain();
            if (
              pending.length >= 16 ||
              gl.getQuery(timer.TIME_ELAPSED_EXT, gl.CURRENT_QUERY)
            )
              return;
            active = gl.createQuery();
            if (active) gl.beginQuery(timer.TIME_ELAPSED_EXT, active);
          },
          end() {
            if (!active) return;
            gl.endQuery(timer.TIME_ELAPSED_EXT);
            pending.push({
              query: active,
              index: this.windowIndex,
              lit: this.lit,
            });
            active = null;
          },
          finish() {
            if (timer) drain();
            for (const entry of pending) gl.deleteQuery(entry.query);
            return samples;
          },
        };
      });
    }
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (msg) => {
      const line = msg.text();
      if (msg.type() === "error" || /SCRIPT ERROR|SHADER ERROR/.test(line)) {
        errors.push(line);
        console.error(line);
      }
      if (/^(Landscape |Hero pack )/.test(line)) landscapes.push(line);
      if (line.startsWith("GRADE ")) evidence.push(line);
      if (!line.includes("PROFILE ")) return;
      evidence.push(line);
      console.log(line);
      if (partyStudy && line.startsWith("PROFILE pickup ")) {
        const { kind, id, x, y, margin } = JSON.parse(
          line.slice("PROFILE pickup ".length),
        );
        if (kind === "wolf" && margin <= 0)
          errors.push("Wolf click must clear the old loot marker");
        shots.set(
          kind + "pickup",
          (async () => {
            const rect = await page.locator("canvas#canvas").boundingBox();
            const px = rect.x + x * rect.width;
            const py = rect.y + y * rect.height;
            await page.mouse.move(px, py);
            await page.screenshot({ path: join(dir, kind + "pickup.png") });
            await page.mouse.click(px, py, { button: "right" });
            await page.evaluate((drop) => {
              window.pickupClicked = drop;
            }, id);
          })().catch((error) => errors.push(error.message)),
        );
        return;
      }
      const match = landscapeAudit
        ? line.match(
            /PROFILE ([a-z0-9_]+-(?:climate|(?:performance|high)-(?:0|180)|booth))(-(?:normal|baseline|repeat|sun|rest|turn|cutaway|skyline|moon|weather|house|hall|bank|basin|wide|near|wall|roots|border|verge|crossing|step\d+)|[012]) (\{.*\})/,
          )
        : patrolSites
          ? line.match(/PROFILE (origin_[a-z]+_[137]) \{/)
          : death
            ? line.match(
                /PROFILE (bat|slime|wolf|goblin|reef_mantis|kiln_newt|lockjaw|archivist|tollkeeper|boss)(field|0|22|39|51|62|72|84|100) (\{.*\})/,
              )
            : line.match(
                /PROFILE (fenn|rook|kest|alden|brin|sol|mira|vara|oren|sprout|apple|squash|terrace|choir|forge|keel|pulse)(-[01]-(?:rise|crest|fade|still)|-release[0-2]|-clean|-casting|-unshadowed|-front|-rear|-uphill|-downhill|-(?:climb|descend)\d+(?:-rear|-play)?|-(?:glasshouse|dispensary|kiln)-(?:entry|roof|threshold|crown|unlit|lit)|-atoll|-speaker\d+|-stride\d+|-flap\d+|-pivot\d+|-lens\d+|-shoal\d+|-flight\d+|-landing\d+|-takeoff\d+|-pass(?:side|front)\d+|-neck\d+|-tone-(?:body|head|hands|feet)-\d{6}|-archive\d+|-forms(?:front|side|rear|strike)\d+|-(?:flame|mist)[0-8]|-throw(?:near|wide)\d+|-(?:wolf|goblin|newt|lockjaw)(?:fit|rigid)\d+|-bite\d+|-escape\d+|-crab\d+|-quiver|-hands|-wrists|-shoulders|-trail(?:side|rear|play)\d+|-forage\d+|-trader\d+|-bend|-coals[23]|-graft|-prints\d+|-sill|-square\d+|-sweep\d+|-coast\d+|-vent\d+|-caldera|-basalt|-heat[0-7]|-axis|-side|-noon|-night|-weather|-orbit-?\d+)? (\{.*\})/,
              );
      if (!match) return;
      const key = match[1] + (match[2] || "");
      const tracked =
        bridgeJump ||
        !!stagedFrames ||
        landscapeAudit ||
        (paired &&
          (arrivals.includes(key) ||
            geologyViews.includes(key) ||
            buildingViews.includes(key) ||
            orchardViews.includes(key) ||
            coalViews.includes(key) ||
            schoolViews.includes(key) ||
            lensViews.includes(key) ||
            arcViews.includes(key)));
      if (tracked) views.set(key, JSON.parse(match[3]));
      if (shots.has(key)) errors.push("Duplicate benchmark window " + key);
      shots.set(
        key,
        page
          .screenshot({ path: join(dir, key + ".png") })
          .then(async () => {
            if (triangles) {
              const count = await page.evaluate(
                () => window.submittedTriangles,
              );
              if (!Number.isSafeInteger(count) || count <= 0)
                throw Error("Missing triangle sample for " + key);
              triangles[key] = count;
            }
            if (traceBuffers) {
              const snapshot = await page.evaluate(() => window.liveBuffers());
              if (!snapshot.total || snapshot.failures.length)
                throw Error("Invalid buffer sample for " + key);
              buffers[key] = snapshot;
            }
            if (
              tracked ||
              key.includes("-stride") ||
              key.includes("-flap") ||
              key.includes("-speaker")
            ) {
              await page.evaluate((label) => {
                window.benchmarkCaptured = label;
              }, key);
            } else if (key.includes("-pivot")) {
              await page.evaluate((label) => {
                window.pivotCaptured = label;
              }, key);
            }
          })
          .catch((err) => errors.push(err.message)),
      );
    });
    const hollow = process.env.FIELD_HOLLOW === "1" ? "&hollow=1" : "";
    const crossing = process.env.FIELD_CROSSING === "1" ? "&crossing=1" : "";
    const exhibit = guardianStride ? "pack" : process.env.FIELD_WILDLIFE;
    const wildlife = ["1", "pack", "footing", "wings"].includes(exhibit)
      ? `&wildlife=${exhibit}`
      : "";
    await page.goto(
      origin +
        "/?benchmark=1" +
        (process.env.FIELD_PLAZA_CENTER === "1" ? "&plaza_center=1" : "") +
        (partyStudy ? "&death_party=1" : "") +
        (quarry ? "&death_target=" + quarry : "") +
        (farPlanes ? "&far_planes=1" : "") +
        (climate ? "&climate=1" : "") +
        (outcrops ? "&outcrops=1" : "") +
        (foundations ? "&foundations=1" : "") +
        (shopRoofs ? "&shop_roofs=1" : "") +
        (shopFronts ? "&shop_fronts=1" : "") +
        (axles ? "&axles=1" : "") +
        (interiors ? "&interiors=1" : "") +
        (banks ? "&banks=1" : "") +
        (slopes ? "&slopes=1" : "") +
        (roots ? "&roots=1" : "") +
        (rails ? "&rails=1" : "") +
        (beyond ? "&beyond=1" : "") +
        (hearths ? "&hearths=1" : "") +
        (foothills ? "&foothills=1" : "") +
        (roadSeams ? "&road_seams=1" : "") +
        (quay ? "&quay=1" : "") +
        (tracks ? "&tracks=1" : "") +
        (caverns ? "&caverns=" + process.env.FIELD_CAVERNS : "") +
        (confluence ? "&confluence=1" : "") +
        (causeways ? "&causeways=1" : "") +
        (tideClock >= 0 ? "&tide_clock=" + tideClock : "") +
        (galleries ? "&galleries=1" : "") +
        (landings ? "&landings=1" : paving ? "&paving=1" : "") +
        (deckWalk ? "&deck_walk=1" : "") +
        (deckStride ? "&deck_stride=1" : "") +
        (roadDoors ? "&road_doors=1" : "") +
        (trackWeather ? "&track_weather=1" : "") +
        (climate && (booths || process.env.FIELD_RIDGES === "1")
          ? "&ridges=1"
          : "") +
        (booths ? "&booth_walk=1" : "") +
        (patrolSites ? "&patrol_sites=1" : "") +
        (air ? "&air=1" : "") +
        (conversation ? "&conversation=1" : "") +
        (glass ? "&glass=1" : "") +
        (doorways ? "&doorways=1" : "") +
        (crowns ? "&crowns=1" : "") +
        (geology ? "&geology=1" : "") +
        (bounce ? "&lava_bounce=1" : "") +
        (sweep ? "&reef_sweep=1" : "") +
        (coast ? "&coast_motion=1" : "") +
        (recordCoast ? "&coast_record=1" : "") +
        (guardianStride ? "&guardian_stride=1" : "") +
        (guardianTurn ? "&guardian_turn=1" : "") +
        (guardianLunge ? "&guardian_lunge=1" : "") +
        (guardianContact ? "&guardian_contact=1" : "") +
        (guardianContact && mantisStrike ? "&mantis_strike=1" : "") +
        (guardianContact && lockjawBite ? "&lockjaw_bite=1" : "") +
        (guardianContact && newtBite ? "&newt_bite=1" : "") +
        (pursuit ? "&predator_chase=1" : "") +
        (slowPivot ? "&predator_pivot=1" : "") +
        (braking ? "&predator_stop=1" : "") +
        (standingLunge ? "&standing_lunge=1" : "") +
        (localLunge && !standingLunge ? "&local_lunge=1" : "") +
        (pivot ? "&pivot=1" : "") +
        (goblinTurn ? "&goblin_turn=1" : "") +
        (slowGoblin ? "&slow_goblin=1" : "") +
        (lensPass ? "&lens_pass=1" : "") +
        (schoolShadows ? "&school_shadows=1" : "") +
        (shoal ? "&shoal=1" : "") +
        (roost ? "&roost=1" : "") +
        (tones ? "&tones=1" : "") +
        (neckRoster.length ? "&neck_fit=1" : "") +
        (archiveFrames.length ? "&archive_phases=1" : "") +
        (enemyRoster.length ? "&enemy_forms=1" : "") +
        (stoneFlight ? "&stone_flight=1" : "") +
        (mistStudy ? "&mist_study=1" : "") +
        (sigils ? "&sigils=1" : "") +
        (pulseStudy ? "&pulse_study=1" : "") +
        (flameStudy ? "&flame_study=1" : "") +
        (tideFlight ? "&tide_flight=1" : "") +
        (goblinFit ? "&goblin_fit=1" : "") +
        (kneeFit || newtKnees ? "&knee_fit=1" : "") +
        (newtFit ? "&newt_fit=1" : "") +
        (newtFace ? "&newt_face=1" : "") +
        (lockjawFit ? "&lockjaw_fit=1" : "") +
        (wolfFit ? "&wolf_fit=1" : "") +
        (courtFlight ? "&court_flight=1" : "") +
        (escapePath ? "&escape_path=1" : "") +
        (quivers ? "&quivers=1" : "") +
        (blockedTrail
          ? "&trail_feet=blocked"
          : trailFeet
            ? "&trail_feet=1"
            : "") +
        (forage ? "&forage=1" : "") +
        (crossSlope ? "&cross_slope=1" : "") +
        (flight ? "&flight=1" : "") +
        (ashTrail ? "&ash_trail=1" : "") +
        (shift ? "&square=shift" : square ? "&square=1" : "") +
        (riderGrade ? "&rider_grade=1" : "") +
        (bridgeJump ? "&bridge_jump=1" : "") +
        (bridgeTurn ? "&bridge_turn=1" : "") +
        (bankJump ? "&bank_jump=1" : "") +
        (footBridge ? "&foot_bridge=1" : "") +
        (bridgeAngles ? "&bridge_angles=1" : "") +
        (orbit ? "&orbit=1" : "") +
        (exposures ? "&exposures=1" : "") +
        crossing +
        wildlife +
        hollow +
        (allArrivals ? "&all_arrivals=1" : "") +
        (garden ? "&garden=1" : ""),
    );
    const finish = await page.waitForEvent("console", {
      predicate: (m) => /PROFILE (finished|incomplete)/.test(m.text()),
      timeout:
        allArrivals ||
        patrolSites ||
        landscapeAudit ||
        recordCoast ||
        enemyRoster.length
          ? 600000
          : death
            ? 300000
            : 120000,
    });
    await Promise.all(shots.values());
    if (recordCoast) await checkRecording(evidence, join(dir, "coast"));
    if (partyStudy) {
      const expected = quarry
        ? [[quarry, family]]
        : [
            ["wood_wolf", "wolf"],
            ["archer", "goblin"],
          ];
      for (const [actor, kind] of expected) {
        const held = evidence.find((line) =>
          line.startsWith("PROFILE held " + actor + " "),
        );
        if (
          !shots.has(kind + "pickup") ||
          !held ||
          !evidence.includes(
            held.replace("PROFILE held ", "PROFILE collected "),
          )
        )
          errors.push("Missing linked pickup for " + actor);
      }
    }
    if (climate) {
      checkClimate(views, fronts);
    } else if (farPlanes) {
      checkFarPlanes(views);
    } else if (tones) {
      for (const key of toneKeys) checkTone(key, views.get(key));
    } else if (neckRoster.length) {
      neckRoster.forEach((hero, index) => {
        for (let angle = 0; angle < 2; angle++) {
          const pair = [0, 1].map((n) =>
            views.get(
              "rook-neck" + String(4 * index + angle * 2 + n).padStart(2, "0"),
            ),
          );
          if (
            !pair.every(
              (shot, n) =>
                shot?.hero === hero &&
                shot.angle === angle &&
                shot.fitted === Boolean(n),
            ) ||
            JSON.stringify(pair[0].camera) !== JSON.stringify(pair[1].camera)
          )
            errors.push(
              "Missing matched neck comparison " + hero + " " + angle,
            );
        }
      });
    } else if (archiveFrames.length) {
      checkArchive(views, errors);
    } else if (enemyRoster.length) {
      for (const view of formViews) {
        for (let start = 0; start < enemyRoster.length; start += 6) {
          const key = "rook-forms" + view + String(start / 6).padStart(2, "0");
          const rows = views.get(key)?.subjects;
          const expected = enemyRoster.slice(start, start + 6);
          if (rows?.length !== expected.length) {
            errors.push("Wrong number of enemies in " + key);
            continue;
          }
          expected.forEach((form, i) => {
            const row = rows[i];
            if (
              row.key !== form.key ||
              row.model !== (form.model ?? form.kind) ||
              row.attachments > 0 !== form.regalia ||
              (form.attachments && row.attachments !== form.attachments) ||
              ![row.width, row.height].every((n) => Number.isFinite(n) && n > 0)
            )
              errors.push(
                key + " invalid " + form.key + " " + JSON.stringify(row),
              );
          });
        }
      }
    } else if (mistStudy) {
      for (let i = 0; i < 9; i++) {
        const shot = views.get("brin-mist" + i);
        const first = views.get("brin-mist" + (i - (i % 3)));
        if (
          !shot ||
          shot.mode !== i % 3 ||
          shot.daylight !== 1 ||
          JSON.stringify(shot.camera) !== JSON.stringify(first?.camera)
        )
          errors.push("Incorrect quarry mist " + i);
      }
      if (!errors.length) {
        for (let view = 0; view < 3; view++) {
          const [clear, lit, shaded] = [0, 1, 2].map((mode) =>
            climateLuma(join(dir, "brin-mist" + (view * 3 + mode) + ".png")),
          );
          let visible = 0;
          let shadow = 0;
          for (let i = 0; i < lit.length; i++) {
            if (lit[i] - clear[i] < 6) continue;
            visible++;
            if (lit[i] - shaded[i] >= 3) shadow++;
          }
          console.log("Quarry mist", view, { visible, shadow });
          if (visible < 1000 || (view === 2 && shadow < 500))
            errors.push("Missing illuminated or shaded mist in view " + view);
        }
      }
    } else if (pulseStudy) {
      for (const school of [12, 13]) {
        for (const [stage, age] of Object.entries({
          rise: 0.24,
          crest: 0.48,
          fade: 0.72,
          still: 0.32,
        })) {
          const key = "pulse-" + (school - 12) + "-" + stage;
          const sample = views.get(key);
          if (sample?.school !== school || Math.abs(sample.age - age) > 0.001)
            errors.push("Incorrect pulse " + key);
        }
      }
    } else if (sigils) {
      for (const [sigil, name] of ["choir", "forge", "keel"].entries()) {
        for (let step = 0; step < 3; step++) {
          const key = name + "-release" + step;
          const shot = views.get(key);
          if (
            !shot ||
            shot.site !== ["isle13", "isle8", "isle2"][sigil] ||
            shot.sigil !== sigil ||
            shot.reduced !== (step === 2) ||
            !(Math.abs(shot.age - (step === 0 ? 0.21 : 0.42)) < 0.001)
          )
            errors.push("Incorrect release " + key);
        }
      }
    } else if (flameStudy) {
      for (let i = 0; i < 9; i++) {
        const shot = views.get("rook-flame" + i);
        const split = i >= 3 && i < 6;
        if (
          !shot ||
          shot.shape !== (split ? 0 : 7) ||
          shot.quiet !== i >= 6 ||
          shot.split !== split ||
          !(Math.abs(shot.age - (0.22 + 0.15 * (i % 3))) < 0.001)
        )
          errors.push("Incorrect flame " + i);
      }
    } else if (tideFlight) {
      for (let step = 0; step <= 8; step++) {
        const shot = views.get("fenn-throwwide" + step);
        if (
          !shot ||
          shot.step !== step ||
          shot.shape !== 6 ||
          !(
            shot.release < 0.001 &&
            shot.gap < 0.001 &&
            Math.abs(shot.progress - step / 8) < 0.01
          )
        )
          errors.push("Incorrect tide flight " + step);
      }
    } else if (stoneFlight) {
      for (let step = 0; step <= 8; step++) {
        for (const aspect of step === 8 ? ["wide"] : ["near", "wide"]) {
          const key = "rook-throw" + aspect + step;
          const shot = views.get(key);
          if (
            !shot ||
            shot.step !== step ||
            !shot.same ||
            shot.held ||
            shot.visible !== step < 8 ||
            (step === 0 && !shot.aligned) ||
            Math.abs(shot.progress - step / 8) > 0.01 ||
            (step === 8 && shot.gap > 0.001)
          )
            errors.push("Incorrect stone flight " + key);
        }
      }
    } else if (wolfFit || goblinFit || newtFit || lockjawFit) {
      if (wolfFit) {
        const frames = [0, 1, 2].map((i) => views.get("fenn-bite" + i));
        if (
          frames[0]?.contacts !== 0 ||
          frames[1]?.contacts !== 1 ||
          frames[2]?.contacts !== 1 ||
          !(frames[0].tick < frames[1].tick && frames[1].tick < frames[2].tick)
        )
          errors.push("Expected one wolf bite between windup and recovery");
        const muzzle = [3, 4, 5].map((i) => views.get("fenn-bite" + i));
        if (
          !muzzle.every((shot, i) => shot?.tick === frames[i]?.tick) ||
          !(muzzle[1]?.curl > muzzle[0]?.curl && muzzle[2]?.curl === 0)
        )
          errors.push("Expected lip lift on contact and release on recovery");
      }
      const prefix = lockjawFit
        ? "fenn-lockjaw"
        : newtFit
          ? "rook-newt"
          : goblinFit
            ? "rook-goblin"
            : "fenn-wolf";
      for (const tick of [8, 16, 24, 32, 40, 48, 56, 60]) {
        const frame = String(tick).padStart(2, "0");
        const rigid = views.get(prefix + "rigid" + frame);
        const fitted = views.get(prefix + "fit" + frame);
        if (
          rigid?.tick !== tick ||
          fitted?.tick !== tick ||
          (goblinFit &&
            !kneeFit &&
            (rigid.holding !== tick < 21 || fitted.holding !== tick < 21)) ||
          rigid.fitted !== false ||
          fitted.fitted !== true ||
          JSON.stringify(rigid.camera) !== JSON.stringify(fitted.camera)
        )
          errors.push("Unmatched " + prefix + " pose " + tick);
        if (newtFace) {
          const expected = {
            8: 0,
            16: 0.55,
            24: 1,
            32: 0.68,
            40: 0.06,
            48: 0,
            56: 0.82,
            60: 0,
          };
          if (
            rigid?.lid !== 0 ||
            !Number.isFinite(fitted?.lid) ||
            Math.abs(fitted.lid - expected[tick]) > 0.03
          )
            errors.push("Unexpected kiln newt eyelid pose " + tick);
        }
      }
    } else if (courtFlight) {
      for (const place of [
        "alden",
        "rook",
        "mira",
        "brin",
        "kest",
        "fenn",
        "vara",
        "oren",
        "sol",
      ]) {
        for (const tick of [0, 10, 60, 240]) {
          const key = place + "-flight" + String(tick).padStart(3, "0");
          const sample = views.get(key);
          if (
            sample?.tick !== tick ||
            !Number.isFinite(sample.pitch) ||
            (tick === 60 && sample.lift < 0.95) ||
            (tick === 240 &&
              Math.abs(sample.lift - (place === "fenn" ? 0 : -1)) > 0.01)
          )
            errors.push("Incorrect plaza pose " + key);
        }
      }
    } else if (escapePath) {
      for (const place of ["alden", "fenn"]) {
        const get = (tick) =>
          views.get(place + "-escape" + String(tick).padStart(3, "0"));
        for (const tick of [0, 10, 20, 40, 60, 70, 80, 100, 120])
          if (get(tick)?.tick !== tick)
            errors.push("Missing escape frame " + place + tick);
        if (!(
          get(60)?.lift > 0.95 &&
          get(120)?.lift < 0.02 &&
          get(10)?.pitch < 0 &&
          get(70)?.pitch > 0
        ))
          errors.push("Incomplete escape " + place);
      }
      for (const tick of [100, 120, 190, 220]) {
        const front = views.get("fenn-passfront" + tick);
        const side = views.get("fenn-passside" + tick);
        if (!(
          front?.tick === tick &&
          side?.tick === tick &&
          side.height === front.height &&
          side.height > 0.8
        ))
          errors.push("Missing overhead swim at " + tick);
      }
      for (let tick = 0; tick <= 48; tick += 6) {
        if (
          views.get("fenn-crab" + String(tick).padStart(3, "0"))?.tick !== tick
        )
          errors.push("Missing crab frame " + tick);
      }
      if (!(
        views.get("fenn-crab018")?.u > views.get("fenn-crab000")?.u &&
        views.get("fenn-crab048")?.u < views.get("fenn-crab024")?.u
      ))
        errors.push("Missing crab reversal");
      for (const tick of [120, 180, 240])
        if (views.get("fenn-crab" + tick)?.u !== -1)
          errors.push("Crab returned through the visitor at " + tick);
      if (!(views.get("fenn-crab300")?.u > -0.8))
        errors.push("Crab failed to resume after the visitor left");
    } else if (quivers) {
      for (const zone of [
        "alden",
        "rook",
        "mira",
        "brin",
        "kest",
        "fenn",
        "vara",
        "oren",
        "sol",
      ]) {
        for (const slot of ["hands", "wrists", "shoulders"]) {
          const limit = slot === "shoulders" ? 1.28 : 0.55;
          const pose = views.get(zone + "-" + slot);
          if (!pose?.tracked || !(pose.span > 0 && pose.span <= limit))
            errors.push("Unframed " + slot + " on " + zone);
        }
      }
      for (const zone of [
        "alden",
        "mira",
        "brin",
        "kest",
        "fenn",
        "vara",
        "oren",
      ]) {
        const pose = views.get(zone + "-quiver");
        if (!pose?.tracked || !pose.back)
          errors.push("Hidden accessory on " + zone);
      }
    } else if (trailFeet) {
      for (const [zone, species] of Object.entries({
        alden: "Hare",
        rook: "Newt",
        fenn: "Crab",
        kest: "Fox",
      })) {
        let last = -1;
        const ticks = blockedTrail ? [0, 12, 30, 60, 165] : [0, 6, 12, 18, 24];
        for (const tick of ticks) {
          const poses = ["side", "rear", "play"].map((angle) =>
            views.get(zone + "-trail" + angle + String(tick).padStart(2, "0")),
          );
          if (
            poses.some(
              (pose) =>
                pose?.tick !== tick ||
                pose.species !== species ||
                pose.u !== poses[0]?.u ||
                !pose.camera,
            )
          )
            errors.push("Missing trail pose " + zone + tick);
          if (tick === 24 && !(poses[0]?.u > last))
            errors.push("Stationary trail " + zone);
          if (blockedTrail && tick === 12 && !(poses[0]?.u > 0))
            errors.push("Missing approach " + zone);
          if (tick === 165 && !(poses[0]?.u < -0.75))
            errors.push("Animal ran into visitor " + zone);
          last = poses[0]?.u;
        }
      }
    } else if (forage) {
      let previous = null;
      for (let i = 0; i < stagedFrames; ++i) {
        const key = "kest-forage0" + i;
        const pose = views.get(key);
        if (pose?.tick !== 44 + 2 * i || !Number.isFinite(pose.dip))
          errors.push("Missing pine fox pose " + key);
        else if (previous && Math.abs(pose.dip - previous.dip) > 0.4)
          errors.push("Fox snapped out of digging at " + key);
        previous = pose;
      }
      if (!(views.get("kest-forage00")?.dip > 0.7 && previous?.u > 0.2))
        errors.push("Fox did not dig and flee");
    } else if (crossSlope) {
      for (let i = 0; i < stagedFrames; ++i) {
        const key = "brin-trader0" + i;
        const pose = views.get(key);
        if (pose?.tick !== 29 + 11 * i || !(pose.slope > 0.1))
          errors.push("Missing sloped trader pose " + key);
      }
      if (!(Math.abs(views.get("brin-trader08")?.yaw) > 3))
        errors.push("Trader did not finish the turn");
    } else if (roost) {
      for (const action of ["landing", "takeoff"]) {
        const crossing = action === "landing" ? 31 : 12;
        for (const tick of [0, crossing - 1, crossing, crossing + 1, 43]) {
          const key = "alden-" + action + String(tick).padStart(2, "0");
          if (views.get(key)?.tick !== tick) errors.push("Missing " + key);
        }
      }
    } else if (paired) {
      for (const key of [
        ...arrivals,
        ...(geology ? geologyViews : []),
        ...(glass ? buildingViews : []),
        ...(ashTrail ? [...orchardViews, ...coalViews] : []),
        ...(schoolShadows ? schoolViews : []),
        ...(lensPass ? lensViews : []),
        ...(coast ? arcViews : []),
      ])
        checkView(key, views.get(key));
      if (ashTrail) {
        const bend = JSON.stringify(views.get("rook-bend").camera);
        for (const key of coalViews)
          if (JSON.stringify(views.get(key).camera) !== bend)
            errors.push("Orchard camera moved for " + key);
      }
      if (schoolShadows) {
        const casting = views.get("fenn-casting");
        const unshadowed = views.get("fenn-unshadowed");
        if (
          !(casting.calls > unshadowed.calls) ||
          !(casting.primitives > unshadowed.primitives)
        )
          errors.push("Missing swimming shadow geometry");
        const reference = JSON.stringify(views.get("fenn-clean").camera);
        for (const key of schoolViews)
          if (JSON.stringify(views.get(key).camera) !== reference)
            errors.push("Mismatched swimming view for " + key);
      }
      for (const place of arrivalPlaces) {
        const on = views.get(place);
        const off = views.get(place + "-clean");
        if (JSON.stringify(on.camera) !== JSON.stringify(off.camera))
          errors.push("Mismatched HUD pair for " + place);
      }
    }
    if (bridgeJump) {
      const { mounts } = JSON.parse(
        await readFile(
          new URL("../../shared/field_economy.json", import.meta.url),
          "utf8",
        ),
      );
      const rider =
        process.env.KITHLANDS_RIDER || views.get("kest-climb00")?.hero;
      const expectedMount = footBridge ? "" : mounts[rider]?.model;
      for (const direction of ["climb", "descend"]) {
        for (let i = 0; i < 13; i++) {
          const key = "kest-" + direction + String(i).padStart(2, "0");
          const angles = new Set();
          for (const suffix of bridgeAngles ? ["", "-rear", "-play"] : [""]) {
            const sample = views.get(key + suffix);
            if (!shots.has(key + suffix) || sample?.frame !== i * 9)
              errors.push("Missing bridge jump " + key + suffix);
            else if (
              !mounts[rider] ||
              sample.hero !== rider ||
              sample.mount !== expectedMount
            )
              errors.push("Wrong rider or mount at " + key + suffix);
            else if (
              !Array.isArray(sample.camera) ||
              sample.camera.length !== 17 ||
              !sample.camera.every(Number.isFinite) ||
              !sample.rider ||
              Boolean(sample.saddle) === footBridge
            )
              errors.push("Missing bridge pose at " + key + suffix);
            else {
              angles.add(JSON.stringify(sample.camera.slice(3, 15)));
              if (!footBridge && i === 12) {
                if (!(sample.seat_mm >= 0 && sample.seat_mm < 2))
                  errors.push("Saddle separation at " + key + suffix);
                if (!(sample.planted > 0 && sample.slip_mm >= 0))
                  errors.push("Missing hoof measurements at " + key + suffix);
                else if (sample.slip_mm * 60 >= 80)
                  errors.push("Planted hoof slid at " + key + suffix);
              }
            }
          }
          if (angles.size !== (bridgeAngles ? 3 : 1)) {
            errors.push("Missing distinct camera angles for " + key);
          }
        }
      }
    } else if (riderGrade) {
      for (const angle of ["front", "rear", "uphill", "downhill"]) {
        if (!shots.has("kest-" + angle))
          errors.push("Missing mounted grade view " + angle);
      }
    }
    timing = await page.evaluate(() => ({
      // Includes bootstrap, transfers, fixed sampling windows and transitions.
      // Compare identical tours so shifting work between phases stays visible.
      elapsed_ms: Math.round(performance.now()),
      viewport: [innerWidth, innerHeight],
      touch_points: navigator.maxTouchPoints,
      // Durations include cache lookup and network, not Godot resource parsing.
      downloads: performance
        .getEntriesByType("resource")
        .concat(window.kithlandsRegionTiming ?? [])
        .filter((r) => /\.(zip|pck|wasm)$/.test(r.name))
        .map((r) => ({
          file: new URL(r.name).pathname,
          start_ms: Math.round(r.startTime),
          end_ms: Math.round(r.responseEnd),
          transfer_bytes: r.transferSize,
          decoded_bytes: r.decodedBodySize,
        })),
      // Pairs of page-relative start time and duration in milliseconds.
      long_tasks_ms: window.expeditionStalls,
      shader_waits_ms: window.shaderWaits,
      shader_totals: window.shaderTotals,
      lava_gpu: window.lavaTimer?.finish(),
    }));
    if (bounce && process.env.FIELD_GPU_TIMING === "1") {
      try {
        timing.lava_summary = lavaSummary(timing.lava_gpu, evidence);
      } catch (error) {
        errors.push(error.message);
      }
    }
    if (
      !finish.text().includes("finished") ||
      shots.size !==
        (stagedFrames || landscapeAudit
          ? stagedFrames
            ? stagedFrames
            : climate
              ? climateKeys(fronts).length
              : 42
          : patrolSites
            ? 27
            : death
              ? partyStudy
                ? quarry
                  ? 10
                  : 20
                : 18
              : garden
                ? 8
                : (bridgeAngles
                    ? 78
                    : bridgeJump
                      ? 26
                      : orbit
                        ? 12
                        : arrivals.length) +
                  (conversation ? 18 : 0) +
                  (glass ? buildingViews.length : 0) +
                  (geology ? 3 : 0) +
                  (bounce ? 8 : 0) +
                  (sweep ? 16 : 0) +
                  (coast ? 27 : 0) +
                  (localLunge && !standingLunge
                    ? 80
                    : guardianStride
                      ? 40
                      : 0) +
                  (guardianLunge && !localLunge && !standingLunge ? 14 : 0) +
                  (guardianContact && (mantisStrike || lockjawBite) ? 14 : 0) +
                  (pivot ? 14 : 0) +
                  (lensPass ? lensViews.length : 0) +
                  (schoolShadows ? 2 : 0) +
                  (shoal ? 7 : 0) +
                  (flight ? 35 : 0) +
                  (wings ? 26 : 0) +
                  (ashTrail ? 6 + coalViews.length : 0) +
                  (shift ? 33 : square ? 32 : 0) +
                  (exposures ? 6 : 0) +
                  (air ? 4 : 0))
    )
      errors.push("Missing complete benchmark windows");
    if (errors.length) throw Error(errors.join("\n"));
  } finally {
    await browser.close();
    await writeFile(
      join(dir, "report.json"),
      JSON.stringify(
        {
          evidence,
          landscapes,
          timing,
          errors,
          shots: [...shots.keys()],
          buffers: traceBuffers ? buffers : undefined,
          triangles: triangles ?? undefined,
        },
        null,
        2,
      ),
    );
    if (recordCoast) await markProofCaptures(join(dir, "coast"));
    await markProofCaptures(dir);
  }
}

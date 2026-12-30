// Inspect the actual browser compositor around a cold resume and a reload.
// The save and persistent browser profile are private to this run.
import { frameStats, recordDraws } from "./expedition-frames.mjs";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { spawn } from "node:child_process";
import { once } from "node:events";
import {
  copyFileSync,
  existsSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { brotliDecompressSync, gunzipSync } from "node:zlib";
import { chromium, expect, webkit } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";
const root = fileURLToPath(new URL("../../", import.meta.url));
const buildPort = Number(process.argv[2]);
assert(Number.isInteger(buildPort) && buildPort > 1023 && buildPort < 65536);
const build = join(root, "client/tmp/expedition-" + buildPort);
const enginePath = join(build, "web/index.js");
const bundle = readFileSync(enginePath);
if (bundle.includes("window.kithlandsShaderCache =")) {
  const cache = readFileSync(join(root, "scripts/expedition_shader_cache.js"));
  assert(
    bundle.subarray(-cache.length).equals(cache),
    "Staged index.js has a stale shader cache. Rebuild from current scripts.",
  );
}
for (const [extension, decode] of [
  [".gz", gunzipSync],
  [".br", brotliDecompressSync],
]) {
  if (existsSync(enginePath + extension)) {
    assert(
      decode(readFileSync(enginePath + extension)).equals(bundle),
      "Stale compressed browser engine " + extension,
    );
  }
}
const content = existsSync(join(build, "shared"))
  ? join(build, "shared")
  : join(root, "shared");
const company = process.argv.includes("--company");
const vale = company || process.argv.includes("--vale");
const visit = process.argv.includes("--visit");
const battle = process.argv.includes("--battle");
assert(!(visit && vale));
if (battle) {
  assert(
    !visit && !vale && process.argv.length === 5,
    "Use PORT HERO --battle",
  );
  assert(process.env.KITHLANDS_BATTLE_FIXTURE, "Supply a saved battle");
}
const hero = process.argv[3] ?? "fenn";
const {
  region: shared,
  alden,
  ambience,
  vale: valley,
  boss,
  archivist,
  sovereigns,
  sentinels,
  river_crowns,
} = JSON.parse(readFileSync(join(build, "game/hero_index.json"), "utf8"));
assert.match(valley.hash, /^[a-f0-9]{64}$/);
assert.notEqual(valley.hash, shared.hash);
const ambientRetry = process.argv.includes("--ambience-retry");
const music = process.argv.includes("--score-retry") || ambientRetry;
const engine = process.argv.includes("--webkit") ? webkit : chromium;
if (engine === webkit) assert(music, "Use --webkit with --score-retry");
const tablet = process.argv.includes("--tablet");
const network = tablet
  ? {
      offline: false,
      latency: 60,
      downloadThroughput: 2500000,
      uploadThroughput: 625000,
    }
  : null;
const roster = JSON.parse(
  readFileSync(join(content, "field_roster.json"), "utf8"),
);
const career = roster.find((founder) => founder.id === hero)?.trait;
assert(career, "Supply a playable founder from field_roster.json");
const capture = process.argv[4] === "--capture-shaders";
const scratch = capture ? process.argv[5] : join(root, "client/tmp");
const dir = mkdtempSync(join(scratch, "return-" + hero + "-"));
console.log(dir);
if (battle) {
  copyFileSync(process.env.KITHLANDS_BATTLE_FIXTURE, join(dir, "company.json"));
} else if (visit) {
  assert(
    process.env.KITHLANDS_PARTY_FIXTURE,
    "Run TestPartyFixture with a homeland visit first",
  );
  copyFileSync(process.env.KITHLANDS_PARTY_FIXTURE, join(dir, "company.json"));
} else if (company) {
  assert.equal(hero, "rook");
  assert(
    process.env.KITHLANDS_THIRD_RECRUIT,
    "Run TestSecondLanternCompany first",
  );
  const path = join(dir, "company.json");
  copyFileSync(process.env.KITHLANDS_THIRD_RECRUIT, path);
  if (capture) {
    const fixture = JSON.parse(readFileSync(path, "utf8"));
    fixture.marks["mount:" + hero] = 1;
    writeFileSync(path, JSON.stringify(fixture));
  }
} else if (vale) {
  assert.equal(hero, "alden", "The ferry save uses Alden");
  assert(
    process.env.KITHLANDS_FERRY_FIXTURES,
    "Run TestSoloFerryJourney with KITHLANDS_FERRY_FIXTURES first",
  );
  copyFileSync(
    join(process.env.KITHLANDS_FERRY_FIXTURES, "closed.json"),
    join(dir, "company.json"),
  );
}
const server = spawn(
  join(build, "field"),
  [
    "-port",
    "0",
    "-report-port",
    "-field",
    "-create",
    "-save",
    join(dir, "company.json"),
    "-web",
    join(build, "web"),
    "-shared",
    content,
  ],
  { stdio: ["ignore", "pipe", "inherit"] },
);
let context;
try {
  const [port] = await Promise.race([
    once(createInterface({ input: server.stdout }), "line"),
    once(server, "exit").then(() => {
      throw Error("Preview exited");
    }),
  ]);
  assert(Number(port) > 0);
  const base = "http://127.0.0.1:" + port;
  for (const action of battle || vale || visit
    ? []
    : ["create:" + hero + ":" + career, "guide:seen"]) {
    const result = await fetch(base + "/step?slot=1", {
      method: "POST",
      body: JSON.stringify({ action }),
    });
    assert(result.ok);
    assert.equal((await result.json()).story.id, hero);
  }
  context = await engine.launchPersistentContext(join(dir, "profile"), {
    headless: true,
    hasTouch: tablet,
    viewport: tablet
      ? { width: 1024, height: 640 }
      : { width: 1280, height: 720 },
    ...(engine === chromium && process.platform === "darwin"
      ? { channel: "chrome", args: ["--use-angle=metal"] }
      : {}),
  });
  const page = context.pages()[0] ?? (await context.newPage());
  const errors = [];
  const retry = process.argv.includes("--retry");
  // Routing disables Chromium's HTTP cache. Keep timing runs unmodified.
  const fieldFrames = process.argv.includes("--field-frames");
  const graphics = process.argv.includes("--graphics");
  const timing =
    capture ||
    tablet ||
    fieldFrames ||
    graphics ||
    process.argv.includes("--timing");
  if (fieldFrames) await recordDraws(page, false);
  if (capture && company) await page.addInitScript(observePool);
  assert(!(timing && retry), "Use --retry separately from --timing");
  const worlds = JSON.parse(
    readFileSync(join(build, "game/world_index.json"), "utf8"),
  );
  let musicRequests = 0;
  if (music) {
    assert(!timing && !retry, "Run --score-retry separately");
    const audio = ambientRetry ? ambience : worlds.score;
    await page.route(base + "/packs/" + audio.hash + ".zip", (route) => {
      musicRequests++;
      if (musicRequests === 1)
        return route.fulfill({
          status: 200,
          body: Buffer.alloc(audio.bytes),
        });
      return route.continue();
    });
  }
  const region = vale ? valley : worlds[hero];
  const valeURL = base + "/packs/" + valley.hash + ".zip";
  const pack = base + "/packs/" + region.hash + ".zip";
  let requests = 0;
  if (timing) {
    if (graphics) {
      await page.addInitScript(() => {
        const api = WebGL2RenderingContext.prototype;
        window.arrivalCalls = { linkChecks: 0 };
        const original = {};
        window.restoreGraphics = () => Object.assign(api, original);
        for (const name of [
          "getBufferSubData",
          "getShaderParameter",
          "getProgramParameter",
          "compileShader",
          "linkProgram",
        ]) {
          const method = api[name];
          original[name] = method;
          const sample = { calls: 0, ms: 0 };
          window.arrivalCalls[name] = sample;
          api[name] = function () {
            if (
              name === "getProgramParameter" &&
              arguments[1] === this.LINK_STATUS
            )
              window.arrivalCalls.linkChecks++;
            if (name === "linkProgram" && sample.calls === 0)
              queueMicrotask(() => {
                window.arrivalCalls.earlyLinks = sample.calls;
              });
            const start = performance.now();
            const result = method.apply(this, arguments);
            sample.calls++;
            sample.ms += performance.now() - start;
            return result;
          };
        }
      });
    }
    await page.addInitScript(() => {
      performance.setResourceTimingBufferSize(1000);
      const observer = new MutationObserver(() => {
        if (document.getElementById("arrival")?.style.opacity !== "0") return;
        performance.mark("field-reveal");
        if (window.arrivalCalls) {
          window.graphicsAtReveal = window.arrivalCalls;
          window.restoreGraphics();
          delete window.restoreGraphics;
          delete window.arrivalCalls;
        }
        observer.disconnect();
      });
      observer.observe(document, {
        subtree: true,
        attributes: true,
        attributeFilter: ["style"],
      });
    });
    page.on("request", (r) => {
      if (r.url() === pack) requests++;
    });
  } else if (!battle) {
    await page.route(pack, async (route) => {
      requests++;
      if (requests === 1 && retry)
        return route.fulfill({ status: 200, body: Buffer.alloc(region.bytes) });
      if (requests === 1) {
        // Keep the first response pending beyond the previous 400 ms fade.
        await page.waitForTimeout(750);
        if (!(await page.locator("#arrival").isVisible()))
          errors.push("Shell disappeared during landscape download");
      }
      await route.continue();
    });
  }
  let battleSteps = 0;
  page.on("request", (r) => {
    if (battle) {
      if (r.url().startsWith(base + "/step?"))
        battleSteps = r.postDataJSON()?.init ? 0 : battleSteps + 1;
      return;
    }
    if (
      !vale &&
      [boss, archivist, sovereigns, sentinels, river_crowns].some(
        (rig) => r.url() === base + "/packs/" + rig.hash + ".zip",
      )
    )
      errors.push("Distant encounter requested in the starter homeland");
    if (
      !vale &&
      hero !== "alden" &&
      alden &&
      r.url() === base + "/packs/" + alden.hash + ".zip"
    )
      errors.push("Alden requested in another hero’s homeland");
    if (!vale && r.url() === valeURL)
      errors.push("Vale pack requested in the starter homeland");
    if (r.url().endsWith("/kingfisher.webp"))
      errors.push("Incorrect startup landscape");
  });
  page.on("pageerror", (e) => errors.push(e.message));
  if (tablet)
    page.on("requestfailed", (r) =>
      console.log("Request failed", new URL(r.url()).pathname, r.failure()),
    );
  page.on("console", (m) => {
    if (m.type() === "error") errors.push(m.text());
    if (m.text().includes("Landscape")) console.log(m.text());
  });
  const cdp = music ? null : await context.newCDPSession(page);
  if (network) await cdp.send("Network.emulateNetworkConditions", network);
  let frames = [];
  cdp?.on("Page.screencastFrame", ({ sessionId, data, metadata }) => {
    frames.push({ stamp: Math.round(metadata.timestamp * 1000), data });
    void cdp.send("Page.screencastFrameAck", { sessionId }).catch(() => {});
  });
  for (const run of ["cold", "reload"]) {
    frames = [];
    if (!timing && !music && !battle)
      await cdp.send("Page.startScreencast", {
        format: "jpeg",
        quality: 78,
        maxWidth: 640,
        maxHeight: 360,
        everyNthFrame: 1,
      });
    if (vale && retry && run === "reload") await page.waitForTimeout(6000);
    if (tablet && run === "reload") {
      const menu = page.waitForResponse(
        (r) => r.ok() && new URL(r.url()).searchParams.get("list") === "1",
      );
      await page.keyboard.press("F8");
      await (await menu).finished();
    }
    const layers = music
      ? page.waitForEvent("console", {
          predicate: (m) =>
            m
              .text()
              .includes(
                ambientRetry
                  ? "Expedition ambience ready"
                  : "Expedition music ready • 8 layers",
              ),
          timeout: 120000,
        })
      : null;
    const started = Date.now();
    const first = page.waitForResponse(
      (r) =>
        r.url().startsWith(base + "/step?") &&
        r.ok() &&
        r.request().postDataJSON()?.init === true,
      { timeout: 120000 },
    );
    if (run === "cold") await page.goto(base + "/");
    else await page.reload();
    const saved = await (await first).json();
    if (battle) {
      assert.equal(saved.combat, true, "Expected an active fight");
      await page
        .locator("#arrival")
        .waitFor({ state: "detached", timeout: 120000 });
      await page.waitForTimeout(6000);
      await page.screenshot({ path: join(dir, run + "-held.png") });
      assert.equal(battleSteps, 0, "Combat advanced before input");
      const state = (v) => ({
        hp: v.party.map((member) => member.hp),
        casts: v.enemies
          .filter((e) => e.remaining > 0)
          .map((e) => [e.id, e.cast, e.remaining]),
      });
      const resumed = page.waitForResponse(
        (r) => r.url().startsWith(base + "/step?") && r.ok(),
        { timeout: 10000 },
      );
      if (run === "cold") {
        const box = await page.locator("#canvas").boundingBox();
        assert(box);
        await page.mouse.click(
          box.x + box.width / 2,
          box.y + box.height * 0.67,
        );
      } else await page.keyboard.down("w");
      const response = await resumed;
      const input = response.request().postDataJSON();
      assert.equal(input.resume_menu, true);
      if (run === "reload") {
        await page.keyboard.up("w");
        assert(input.dx || input.dz);
      }
      const active = await response.json();
      assert.deepEqual(state(active), state(saved));
      console.log(run, "battle held for 6s", state(saved));
      continue;
    }
    if (vale) {
      assert.equal(saved.party[saved.leader].hero_id, hero);
      if (company) {
        assert.equal(saved.party.length, 3);
        assert.equal(saved.pinned, "second_lamp");
      } else assert(saved.available.includes("weir_boat"));
    } else assert.equal(saved.story.id, hero);
    if (visit) {
      assert.equal(saved.visiting, hero);
      assert.equal(saved.party.length, 3);
    }
    const resumed = page.waitForResponse(
      (r) => r.url().startsWith(base + "/step?") && r.ok(),
      { timeout: 120000 },
    );
    await page
      .locator("#arrival")
      .waitFor({ state: "detached", timeout: 120000 });
    const handoff = Date.now() - started;
    if (run === "cold" && retry) {
      await page.screenshot({ path: join(dir, "retry.png") });
      assert.equal(requests, 1);
      await page.mouse.click(640, 390);
    }
    const active = await (await resumed).json();
    if (vale) assert.equal(active.party[active.leader].hero_id, hero);
    else assert.equal(active.story.id, hero);
    if (visit) {
      assert.equal(active.visiting, hero);
      assert.deepEqual(
        active.party.map((member) => member.hero_id),
        saved.party.map((member) => member.hero_id),
      );
    }
    if (capture) {
      const sample = await page.waitForFunction(
        async () => {
          const cache = await caches.open("kithlands-shaders");
          const response = await cache.match("/kithlands-arrival-shaders");
          return response?.text();
        },
        undefined,
        { polling: 100, timeout: 10000 },
      );
      writeFileSync(
        join(scratch, company ? "vale.json" : hero + ".json"),
        await sample.jsonValue(),
        {
          flag: "wx",
        },
      );
      if (company) await captureMount(page, scratch);
      break;
    }
    if (vale) assert.equal(requests, retry ? 2 : 1, run + " Vale downloads");
    if (layers) {
      console.log(run, (await layers).text(), musicRequests);
      assert.equal(musicRequests, 2, "Expected one retry and a cached reload");
    }
    await page.screenshot({ path: join(dir, run + "-field.png") });
    if (run === "cold" && ambience)
      await expect
        .poll(() => page.evaluate(persistedAmbience, ambience.hash), {
          timeout: 30000,
        })
        .toBe(ambience.hash);
    if (timing) {
      const reveal = await page.evaluate(() =>
        Math.round(performance.getEntriesByName("field-reveal")[0].startTime),
      );
      if (tablet && run === "cold")
        await page.waitForFunction(
          (url) =>
            performance.getEntriesByName(url).some((r) => r.responseEnd > 0),
          base + "/packs/" + worlds.score.hash + ".zip",
          { timeout: 30000 },
        );
      const resources = await page.evaluate(() =>
        [
          ...performance.getEntriesByType("navigation"),
          ...performance.getEntriesByType("resource"),
          ...(window.kithlandsRegionTiming
            ? [window.kithlandsRegionTiming]
            : []),
        ]
          .filter((r) => new URL(r.name).origin === location.origin)
          .map((r) => ({
            path: new URL(r.name).pathname,
            start: Math.round(r.startTime),
            end: Math.round(r.responseEnd),
            transferred: r.transferSize,
            encoded: r.encodedBodySize,
            decoded: r.decodedBodySize,
          })),
      );
      const totals = { transferred: 0, encoded: 0, decoded: 0 };
      for (const entry of resources)
        for (const key of Object.keys(totals)) totals[key] += entry[key];
      const atReveal = resources
        .filter((r) => r.end <= reveal)
        .reduce((sum, r) => sum + r.transferred, 0);
      console.log(run, "bytes", totals, "by reveal", atReveal);
      const graphicsAtReveal = graphics
        ? await page.evaluate(() => window.graphicsAtReveal)
        : undefined;
      if (graphics) {
        assert(graphicsAtReveal?.getBufferSubData.calls > 0);
        assert(graphicsAtReveal.compileShader.calls > 0);
        if (process.argv.includes("--verify-seed")) {
          const seeds = resources.filter((r) => r.path === "/arrival.bin");
          assert.equal(seeds.length, run === "cold" ? 1 : 0);
          if (run === "cold") {
            const archive = readFileSync(join(build, "web/arrival.bin"));
            const data = JSON.parse(gunzipSync(archive));
            const origin = await page.evaluate(() => arrivalOrigin);
            assert.equal(origin, vale ? "vale" : hero);
            const expected = data.origins[origin] ?? data.pairs;
            assert.equal(seeds[0].decoded, archive.length);
            const generated = origin === "alden" ? 8 : 0;
            assert.equal(
              graphicsAtReveal.earlyLinks,
              expected.length + generated,
            );
          }
        }
        console.log(run, "graphics", JSON.stringify(graphicsAtReveal));
        assert(
          graphicsAtReveal.linkProgram.calls <=
            Math.ceil(graphicsAtReveal.linkChecks * 1.1),
          "Check shader batching against the current Godot pass headers",
        );
      }
      let draws;
      if (fieldFrames) {
        await page.evaluate(() => (window.sceneFrames.length = 0));
        await page.waitForFunction(() => window.sceneFrames.length >= 181);
        draws = frameStats(
          await page.evaluate(() => window.sceneFrames.slice(0, 181)),
        );
        console.log(run, "draws", JSON.stringify(draws));
      }
      writeFileSync(
        join(dir, run + ".json"),
        JSON.stringify(
          {
            hero,
            network,
            reveal,
            handoff,
            atReveal,
            totals,
            resources,
            draws,
            graphicsAtReveal,
          },
          null,
          2,
        ),
      );
      if (tablet) {
        const snapshots = resources.filter(
          (r) => r.path === "/step" && r.decoded > 8192,
        );
        assert(snapshots.length >= 2, "missing initial or resumed field state");
        for (const snapshot of snapshots)
          assert(
            snapshot.encoded > 0 && snapshot.encoded < snapshot.decoded / 2,
            "uncompressed game state",
          );
        const scenery = resources.filter(
          (r) => r.path === "/packs/" + shared.hash + ".zip",
        );
        assert.equal(scenery.length, run === "cold" ? 1 : 0);
        if (run === "cold") {
          assert.equal(scenery[0].decoded, shared.bytes);
          assert(scenery[0].start < snapshots[0].start, "late scenery request");
        }
        const originPack = resources.filter(
          (r) => r.path === new URL(pack).pathname,
        );
        if (run === "cold") {
          assert.equal(originPack.length, 1);
          assert.equal(originPack[0].decoded, region.bytes);
        }
        const archives = resources.filter((r) => r.path.startsWith("/packs/"));
        if (ambience) {
          const loops = archives.filter(
            (r) => r.path === "/packs/" + ambience.hash + ".zip",
          );
          assert.equal(loops.length, run === "cold" ? 1 : 0);
          if (loops.length) {
            assert.equal(loops[0].decoded, ambience.bytes);
            assert(loops[0].start >= reveal, "Ambience blocked field arrival");
          }
        }
        assert.equal(
          archives.some((r) => r.transferred > 0),
          run === "cold",
        );
      }
      for (const ext of [".js", ".wasm", ".pck"]) {
        const core = resources.filter(
          (r) =>
            r.path.startsWith("/kith-") &&
            r.path.endsWith(ext) &&
            !r.path.includes("worklet"),
        );
        assert.equal(core.length, 1, ext);
        assert(core[0].decoded > 0);
        assert.equal(
          core[0].transferred === 0,
          run === "reload",
          ext + " cache",
        );
      }
      console.log(
        run,
        "reveal",
        reveal,
        "ms, arrival removed by",
        handoff,
        "ms",
      );
      continue;
    }
    if (music) continue;
    await cdp.send("Page.stopScreencast");
    assert(frames.length > 0);
    const timeline = frames.map(({ stamp, data }, i) => {
      const file = run + "-" + String(i).padStart(4, "0") + ".jpg";
      writeFileSync(join(dir, file), Buffer.from(data, "base64"));
      return { file, ms: stamp - started };
    });
    writeFileSync(
      join(dir, run + ".json"),
      JSON.stringify({ handoff, timeline }, null, 2),
    );
    console.log(
      run,
      frames.length,
      "frames, arrival removed by",
      handoff,
      "ms",
    );
  }
  if (!battle) assert.equal(requests, retry ? 2 : 1);
  if (retry && !vale) {
    const digest = createHash("sha256")
      .update(Buffer.alloc(region.bytes))
      .digest("hex");
    assert.equal(
      errors.shift(),
      `WARNING: Cannot mount landscape ${hero}, received ${digest}`,
    );
    assert.match(
      errors.shift(),
      /^\s*at: push_warning \(core\/variant\/variant_utility\.cpp:\d+\)$/,
    );
  }
  if (music) {
    assert.equal(
      errors.shift(),
      ambientRetry
        ? "WARNING: Ambience pack unavailable. Retrying in the background."
        : "WARNING: Music pack unavailable (checksum mismatch). Continuing the opening theme.",
    );
    assert.match(
      errors.shift(),
      /^\s*at: push_warning \(core\/variant\/variant_utility\.cpp:\d+\)$/,
    );
  }
  assert.deepEqual(errors, []);
  if (!capture)
    console.log(
      "PASS · Saved",
      battle ? "battle" : vale ? "Vale" : "homeland",
      "loading handoff and reload",
    );
} finally {
  server.kill();
  await closeProofBrowser(context, dir);
}

function observePool() {
  const api = WebGL2RenderingContext.prototype;
  const link = api.linkProgram;
  const source = api.shaderSource;
  const attach = api.attachShader;
  const stages = new WeakMap();
  const attached = new WeakMap();
  window.poolPrograms = [];
  api.shaderSource = function (shader, code) {
    stages.set(shader, code);
    return source.call(this, shader, code);
  };
  api.attachShader = function (program, shader) {
    const pair = attached.get(program) ?? [];
    pair.push(stages.get(shader));
    attached.set(program, pair);
    return attach.call(this, program, shader);
  };
  api.linkProgram = function (program) {
    const pair = attached.get(program) ?? [];
    const fragment = pair.find((code) => code?.includes("float m_wake("));
    if (fragment && pair.length === 2)
      window.poolPrograms.push([
        fragment,
        pair.find((code) => code !== fragment),
      ]);
    attached.delete(program);
    return link.call(this, program);
  };
}

async function captureMount(page, scratch) {
  await page.evaluate(() => {
    const api = WebGL2RenderingContext.prototype;
    const query = api.getProgramParameter;
    const seen = new WeakSet();
    window.mountPrograms = [];
    api.getProgramParameter = function (program, key) {
      const value = query.call(this, program, key);
      if (key === this.LINK_STATUS && value && !seen.has(program)) {
        seen.add(program);
        const pair = [];
        for (const shader of this.getAttachedShaders(program)) {
          const type = this.getShaderParameter(shader, this.SHADER_TYPE);
          pair[type === this.FRAGMENT_SHADER ? 0 : 1] =
            this.getShaderSource(shader);
        }
        const code = pair[0] || "";
        if (
          code.includes("m_departure") ||
          (code.includes("m_presence") && code.includes("m_hoof0")) ||
          (code.includes("m_density") && code.includes("m_dapple"))
        )
          window.mountPrograms.push(pair);
      }
      return value;
    };
  });
  await page.keyboard.press("F4");
  await page.waitForFunction(
    () => window.mountPrograms.some(([code]) => code.includes("m_dapple")),
    undefined,
    { timeout: 10000 },
  );
  const pools = await page.evaluate(() => window.poolPrograms);
  writeFileSync(join(scratch, "pool.json"), JSON.stringify(pools), {
    flag: "wx",
  });
  const pairs = await page.evaluate(() => window.mountPrograms);
  writeFileSync(join(scratch, "mount.json"), JSON.stringify(pairs), {
    flag: "wx",
  });
}

async function persistedAmbience(hash) {
  const read = (request) =>
    new Promise((resolve, reject) => {
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => reject(request.error);
    });
  const open = indexedDB.open("/userfs");
  open.onupgradeneeded = () => open.transaction.abort();
  const db = await read(open);
  try {
    const files = () => db.transaction("FILE_DATA").objectStore("FILE_DATA");
    const keys = await read(files().getAllKeys());
    const key = keys.find((k) => k.endsWith("/hero_packs/" + hash + ".zip"));
    if (!key) return null;
    const file = await read(files().get(key));
    if (!file?.contents) return null;
    const digest = await crypto.subtle.digest("SHA-256", file.contents);
    return Array.from(new Uint8Array(digest), (byte) =>
      byte.toString(16).padStart(2, "0"),
    ).join("");
  } finally {
    db.close();
  }
}

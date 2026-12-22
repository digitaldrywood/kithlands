// Sample the renderer, including JS heap and backing stores, on a private
// profile server. Never run the disconnected snapshot tour on a player save.
import { meter } from "./expedition-audio.mjs";
import { chromium } from "@playwright/test";
import { execFileSync } from "node:child_process";
import {
  appendFileSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

async function residentBytes(browser) {
  const { processInfo } = await browser.send("SystemInfo.getProcessInfo");
  const roles = new Map(processInfo.map(({ id, type }) => [id, type]));
  const output = execFileSync(
    "ps",
    ["-p", [...roles.keys()].join(","), "-o", "pid=,rss="],
    { encoding: "utf8" },
  );
  const byRole = {};
  for (const line of output.trim().split("\n")) {
    const [pid, kb] = line.trim().split(/\s+/).map(Number);
    const role = roles.get(pid);
    assert(role && kb > 0);
    byRole[role] = (byRole[role] ?? 0) + 1024 * kb;
  }
  assert(byRole.browser && byRole.renderer, "Missing Chrome processes");
  return byRole;
}

async function startRecording(page) {
  await page.waitForFunction(() => {
    const tap = window.gameMeter;
    const samples = new Float32Array(tap.fftSize);
    tap.getFloatTimeDomainData(samples);
    return samples.some((value) => Math.abs(value) > 0.0001);
  });
  await page.evaluate(() => {
    const tap = window.gameMeter;
    const audio = tap.context;
    const output = audio.createMediaStreamDestination();
    tap.connect(output);
    const chunks = [];
    const visits = [];
    const recorder = new MediaRecorder(output.stream, {
      mimeType: "audio/webm;codecs=opus",
      audioBitsPerSecond: 128000,
    });
    recorder.ondataavailable = (event) => chunks.push(event.data);
    const start = audio.currentTime;
    const seconds = () => Number((audio.currentTime - start).toFixed(3));
    const samples = new Float32Array(tap.fftSize);
    const timer = setInterval(() => {
      const visit = visits.at(-1);
      if (!visit || visit.end || seconds() - visit.start < 5) return;
      tap.getFloatTimeDomainData(samples);
      for (const value of samples)
        visit.peak = Math.max(visit.peak, Math.abs(value));
    }, 250);
    window.recordArrival = (id) =>
      visits.push({ id, start: seconds(), peak: 0 });
    window.recordDeparture = (region, lead, loaded) => {
      Object.assign(visits.at(-1), { region, lead, loaded, end: seconds() });
    };
    window.finishRecording = async () => {
      clearInterval(timer);
      const stopped = new Promise((resolve, reject) => {
        recorder.onstop = resolve;
        recorder.onerror = (event) => reject(event.error);
      });
      recorder.stop();
      await stopped;
      tap.disconnect(output);
      for (const track of output.stream.getTracks()) track.stop();
      const reader = new FileReader();
      const encoded = new Promise((resolve, reject) => {
        reader.onload = () => resolve(reader.result.split(",")[1]);
        reader.onerror = () => reject(reader.error);
      });
      reader.readAsDataURL(new Blob(chunks));
      return { visits, encoded: await encoded };
    };
    recorder.start();
    window.travelAudioReady = true;
  });
}

async function saveRecording(page, dir, ids) {
  const { visits, encoded } = await page.evaluate(() =>
    window.finishRecording(),
  );
  const file = join(dir, "travel.webm");
  writeFileSync(file, Buffer.from(encoded, "base64"));
  writeFileSync(
    join(dir, "visits.json"),
    JSON.stringify(visits, null, 2) + "\n",
  );
  console.log("Recorded", file, visits);
  assert(encoded.length > 0);
  assert.deepEqual(
    visits.map((visit) => visit.id),
    ids,
  );
  for (const visit of visits) {
    assert.equal(visit.region, visit.id);
    assert(visit.loaded, "Missing score pack in " + visit.id);
    assert(visit.end - visit.start >= 16, "Short capture in " + visit.id);
    assert(visit.peak > 0.0001, "Silent mix in " + visit.id);
  }
}

const recordAudio = process.argv.includes("--record-audio");
const port = Number(process.argv[2]);
const laps = Number(process.argv[3] ?? 8);
assert(Number.isInteger(port) && port >= 1024 && port <= 65535);
assert(Number.isInteger(laps) && laps >= 1 && laps <= 100);
if (recordAudio) assert.equal(laps, 1, "Record one lap at a time");
const origin = "http://127.0.0.1:" + port;
const check = await fetch(origin, {
  redirect: "error",
  signal: AbortSignal.timeout(5000),
});
assert(
  check.ok &&
    (await check.text()).includes(
      '<meta name="kithlands-run" content="profile">',
    ),
  "Requires FIELD_PROFILE=1",
);
const ids = JSON.parse(
  readFileSync(
    new URL("../../shared/field_origins.json", import.meta.url),
    "utf8",
  ),
).stories.map((s) => s.id);
const dir = mkdtempSync(
  fileURLToPath(new URL("../tmp/travel-web-", import.meta.url)),
);
console.log(dir);
const context = await chromium.launchPersistentContext(join(dir, "profile"), {
  viewport: { width: 1280, height: 720 },
  headless: true,
  ...(process.platform === "darwin"
    ? { channel: "chrome", args: ["--use-angle=metal"] }
    : {}),
});
try {
  const page = context.pages()[0];
  const measureRSS = process.argv.includes("--rss");
  const checkpoint = measureRSS || process.argv.includes("--checkpoint");
  const browser = measureRSS
    ? await context.browser().newBrowserCDPSession()
    : null;
  if (checkpoint)
    await page.addInitScript(() => {
      window.completedLap = 0;
    });
  const audio = recordAudio || process.argv.includes("--audio");
  if (audio) await meter(page);
  const session = await context.newCDPSession(page);
  const errors = [];
  const samples = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("crash", () => errors.push("Renderer crashed"));
  page.on("console", (msg) => {
    const line = msg.text();
    if (msg.type() === "error" || line.includes("SCRIPT ERROR"))
      errors.push(line.slice(0, 300));
    if (!line.startsWith("TRAVEL ")) return;
    const data = JSON.parse(line.slice(7));
    const atStop = checkpoint && data.id === ids.at(-1);
    const sample = (async () => {
      if (atStop) {
        // The console retains each diagnostic line, including its chain of
        // per-byte strings from the engine. Samples are already on disk or
        // held in Node. Exclude that history from the page's retained heap.
        await session.send("Runtime.discardConsoleEntries");
        await session.send("HeapProfiler.collectGarbage");
      }
      const heap = await session.send("Runtime.getHeapUsage");
      const entry = {
        ...data,
        collected: atStop,
        rss_bytes: atStop && browser ? await residentBytes(browser) : undefined,
        js_bytes: heap.usedSize,
        backing_bytes: heap.backingStorageSize,
      };
      appendFileSync(join(dir, "samples.jsonl"), JSON.stringify(entry) + "\n");
      if (data.id === ids.at(-1))
        console.log("Lap", data.lap, entry.js_bytes, entry.backing_bytes);
      if (atStop)
        await page.evaluate((lap) => {
          window.completedLap = lap;
        }, data.lap);
      return entry;
    })().catch((e) => {
      errors.push(e.message);
    });
    samples.push(sample);
  });
  const [finish] = await Promise.all([
    page.waitForEvent("console", {
      predicate: (m) => /PROFILE (finished|incomplete)/.test(m.text()),
      timeout: 120000 + laps * 60000 + (recordAudio ? 240000 : 0),
    }),
    (async () => {
      await page.goto(
        origin +
          "/?travel=1&laps=" +
          laps +
          (checkpoint ? "&checkpoint=1" : "") +
          (recordAudio ? "&recordAudio=1" : ""),
      );
      if (!audio) return;
      await page.waitForFunction(() => window.gameMeter);
      console.log(
        "Before input",
        await page.evaluate(() => window.gameMeter.context.state),
      );
      await page.keyboard.press("Shift");
      await page.waitForFunction(
        () => window.gameMeter.context.state === "running",
      );
      if (recordAudio) await startRecording(page);
    })(),
  ]);
  const rows = await Promise.all(samples);
  if (recordAudio) await saveRecording(page, dir, ids);
  assert.deepEqual(errors, []);
  assert.match(finish.text(), /PROFILE finished/);
  assert.equal(rows.length, laps * ids.length);
  for (const [i, row] of rows.entries()) {
    assert.equal(row.lap, 1 + Math.floor(i / ids.length));
    assert.equal(row.id, ids[i % ids.length]);
    assert.equal(row.orphans, 0);
    if (measureRSS) {
      assert(row.texture_bytes > 0 && row.buffer_bytes > 0);
      assert.equal(row.texture_bytes + row.buffer_bytes, row.gpu_bytes);
    }
    assert.equal(row.distant_foes, 0);
    assert(row.resident_foes >= 0);
    assert(row.js_bytes > 0 && row.backing_bytes > 0 && row.gpu_bytes > 0);
  }
  if (audio) {
    assert.equal(
      await page.evaluate(() => window.gameMeter.context.state),
      "running",
    );
  }
  const peak = Math.max(...rows.map((row) => row.voices));
  console.log("Peak voices", peak);
  assert(peak < 12, "Voice budget exhausted during travel");
  // Normal timing runs collect only at the end. The optional memory
  // run also collected at every lap boundary, outside transition timing.
  await session.send("HeapProfiler.collectGarbage");
  console.log(
    "Settled",
    JSON.stringify(await session.send("Runtime.getHeapUsage")),
  );
  console.log("PASS", rows.length, "visits");
} finally {
  await closeProofBrowser(context, dir);
}

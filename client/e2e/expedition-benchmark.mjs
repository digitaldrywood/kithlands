// Start an isolated FIELD_PROFILE=1 web export before running this capture.
import { chromium } from "@playwright/test";
import { mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const port = Number(process.argv[2]);
if (!Number.isInteger(port) || port < 1024 || port > 65535)
  throw Error("Usage: node client/e2e/expedition-benchmark.mjs PORT");
const root = fileURLToPath(new URL("../tmp/", import.meta.url));
await mkdir(root, { recursive: true });
const dir = await mkdtemp(join(root, "expedition-benchmark-"));
console.log(dir);
const browser = await chromium.launchPersistentContext(join(dir, "state"), {
  viewport: { width: 1280, height: 720 },
  deviceScaleFactor: 1,
  headless: false,
  ...(process.platform === "darwin"
    ? { channel: "chrome", args: ["--use-angle=metal"] }
    : {}),
});
const evidence = [];
const errors = [];
const shots = new Map();
try {
  const page = browser.pages()[0] || (await browser.newPage());
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (msg) => {
    const line = msg.text();
    if (msg.type() === "error" || /SCRIPT ERROR|SHADER ERROR/.test(line))
      errors.push(line);
    if (!line.includes("PROFILE ")) return;
    evidence.push(line);
    console.log(line);
    const match = line.match(/PROFILE (fenn|rook)(-clean)? (\{.*\})/);
    if (!match) return;
    const key = match[1] + (match[2] || "");
    if (shots.has(key)) errors.push("Duplicate benchmark window " + key);
    shots.set(
      key,
      page
        .screenshot({ path: join(dir, key + ".png") })
        .catch((err) => errors.push(err.message)),
    );
  });
  await page.goto("http://127.0.0.1:" + port + "/?benchmark=1");
  const finish = await page.waitForEvent("console", {
    predicate: (m) => /PROFILE (finished|incomplete)/.test(m.text()),
    timeout: 120000,
  });
  await Promise.all(shots.values());
  if (!finish.text().includes("finished") || shots.size !== 4)
    errors.push("Expected four complete benchmark windows");
  if (errors.length) throw Error(errors.join("\n"));
} finally {
  await browser.close();
  await writeFile(
    join(dir, "report.json"),
    JSON.stringify({ evidence, errors, shots: [...shots.keys()] }, null, 2),
  );
}

// Hold the response past navigation. DevTools may drop the old page's
// network entry either way, so check the server side of the connection.
import { createServer } from "node:http";
import { once } from "node:events";
import { mkdtempSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { gzipSync } from "node:zlib";
import assert from "node:assert/strict";
import { chromium } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const tmp = fileURLToPath(new URL("../tmp/", import.meta.url));
const dir = mkdtempSync(join(tmp, "departure-"));
const port = Number(process.argv[2]);
assert(Number.isInteger(port) && port > 1023 && port <= 65535);
const html = readFileSync(join(tmp, "expedition-" + port, "web/index.html"));
const pending = new Map();
const server = createServer(async (req, res) => {
  if (req.url === "/") {
    res.writeHead(200, { "Content-Type": "text/html" });
    res.end(html);
  } else if (req.url === "/index.js") {
    res.writeHead(200, { "Content-Type": "text/javascript" });
    res.end(
      "class Engine {static getMissingFeatures(){return []} startGame(){return Promise.resolve()}}",
    );
  } else if (req.method === "POST") {
    let body = "";
    for await (const data of req) body += data;
    if (req.url === "/step?slot=2") {
      res.writeHead(200, { "Content-Encoding": "gzip" });
      res.end(gzipSync("step received"));
      return;
    }
    pending.set(req.url, { body, res });
    server.emit("received");
  } else res.end("done");
});
let context;
try {
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  const root = "http://127.0.0.1:" + server.address().port;
  context = await chromium.launchPersistentContext(
    join(dir, "profile"),
    process.platform === "darwin" ? { channel: "chrome" } : {},
  );
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.goto(root);
  const requests = new Map();
  page.on("request", (r) => {
    if (r.method() === "POST") requests.set(r.url(), r);
  });
  const poll = root + "/step?slot=2";
  const result = await page.evaluate(
    (url) =>
      new Promise((resolve) => {
        window.kithlandsStep(
          url,
          JSON.stringify({ init: false, dx: 1, dz: 0 }),
          "5/abc",
          5000,
          (code, text) => resolve([code, text]),
        );
      }),
    poll,
  );
  assert.deepEqual(result, [200, "step received"]);
  assert.equal(requests.get(poll).resourceType(), "xhr");
  assert.equal(requests.get(poll).headers()["x-field-sections"], "5/abc");
  assert.equal(requests.get(poll).headers()["x-field-compression"], "gzip");
  for (const path of ["/step?slot=1", "/step?slot=3", "/other"]) {
    const received = once(server, "received", {
      signal: AbortSignal.timeout(5000),
    });
    await page.evaluate((url) => {
      if (url.endsWith("/step?slot=3")) {
        window.kithlandsStep(
          url,
          JSON.stringify({ init: false, action: "spark" }),
          "5/abc",
          5000,
          () => {},
        );
        return;
      }
      void fetch(url, {
        method: "POST",
        body: new TextEncoder().encode('{"init":false}'),
      }).catch(() => {});
    }, root + path);
    await received;
  }
  await page.goto(root + "/next");
  const other = pending.get("/other").res;
  if (!other.destroyed)
    await once(other, "close", { signal: AbortSignal.timeout(5000) });
  assert.equal(requests.get(root + "/step?slot=3").resourceType(), "fetch");
  const command = pending.get("/step?slot=3");
  assert.deepEqual(JSON.parse(command.body), { init: false, action: "spark" });
  assert.equal(command.res.destroyed, false);
  const completed = once(command.res, "finish");
  command.res.end("{}");
  await completed;
  const { body, res } = pending.get("/step?slot=1");
  assert.equal(body, '{"init":false}');
  assert.equal(res.destroyed, false, "server lost field request on navigation");
  const sent = once(res, "finish");
  res.end("{}");
  await sent;
  assert.deepEqual(errors, []);
  console.log(
    "Server completed the field POST after navigation. Ordinary requests still cancelled.",
  );
} finally {
  for (const { res } of pending.values()) res.destroy();
  server.close();
  await closeProofBrowser(context, dir);
}

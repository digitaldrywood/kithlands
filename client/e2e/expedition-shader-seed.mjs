import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  existsSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { gunzipSync, gzipSync } from "node:zlib";

import { addFirstWalks, addFishingPools } from "./expedition-paths.mjs";

const port = Number(process.argv[2]);
assert(
  Number.isInteger(port) && port > 1023 && port < 65536,
  "Supply the staged web build port",
);
const tmp = fileURLToPath(new URL("../tmp/", import.meta.url));
const web = join(tmp, "expedition-" + port, "web");
const index = join(web, "index.html");
const archive = join(web, "arrival.bin");
const marker = "const shaderSeed = '';";
const html = readFileSync(index, "utf8");
assert.equal(
  html.split(marker).length,
  2,
  "Expected exactly one empty shaderSeed in the staged shell",
);
assert(!existsSync(archive), "Expected an unseeded web build");

function collect(hero, scratch) {
  const runner = fileURLToPath(
    new URL("expedition-return.mjs", import.meta.url),
  );
  const company = hero === "vale";
  const env = { ...process.env };
  if (company) {
    env.KITHLANDS_THIRD_RECRUIT = join(scratch, "company.json");
    execFileSync(
      "go",
      [
        "test",
        "./cmd/mill_preview",
        "-count=1",
        "-run",
        "^TestSecondLanternCompany$",
      ],
      { cwd: new URL("../../server/", import.meta.url), env, stdio: "inherit" },
    );
  }
  const args = [
    runner,
    String(port),
    company ? "rook" : hero,
    "--capture-shaders",
    scratch,
  ];
  if (company) args.push("--company");
  execFileSync(process.execPath, args, { env, stdio: "inherit" });
  const text = readFileSync(join(scratch, hero + ".json"), "utf8");
  assert(
    Buffer.byteLength(text) <= 2 * 1024 * 1024,
    "Shader capture exceeds cache budget",
  );
  const { blocks, pairs } = JSON.parse(text);
  assert(
    Array.isArray(blocks) &&
      Array.isArray(pairs) &&
      pairs.length > 0 &&
      pairs.length <= 320,
    "Invalid shader capture for " + hero,
  );
  console.log(hero, pairs.length, "arrival programs");
  let total = 0;
  return pairs.map((pair) => {
    assert(Array.isArray(pair) && pair.length === 2);
    return pair.map((indices) => {
      assert(Array.isArray(indices) && indices.length <= 1024);
      const source = indices
        .map((i) => {
          assert(Number.isInteger(i) && typeof blocks[i] === "string");
          return blocks[i];
        })
        .join("\n\n");
      const size = Buffer.byteLength(source) + 2;
      assert(
        source.startsWith("#version 300 es\n") && size <= 256 * 1024,
        "Invalid shader stage",
      );
      total += size;
      assert(total <= 48 * 1024 * 1024, "Shader budget exceeded for " + hero);
      return source;
    });
  });
}

function arrivalSeed(scratch) {
  const fenn = collect("fenn", scratch);
  const rook = collect("rook", scratch);
  const remaining = new Map();
  for (const [vertex, fragment] of rook) {
    if (!remaining.has(vertex)) remaining.set(vertex, new Map());
    const variants = remaining.get(vertex);
    variants.set(fragment, (variants.get(fragment) ?? 0) + 1);
  }
  const blocks = new Map();
  const pairs = [];
  const programs = [];
  const identifiers = new Map();
  function identify(pair) {
    const encoded = pair.map(encode);
    const key = JSON.stringify(encoded);
    if (!identifiers.has(key)) {
      identifiers.set(key, programs.length);
      programs.push(encoded);
    }
    return identifiers.get(key);
  }
  function encode(stage) {
    return stage.split("\n\n").map((block) => {
      if (!blocks.has(block)) blocks.set(block, blocks.size);
      return blocks.get(block);
    });
  }
  for (const [vertex, fragment] of fenn) {
    const variants = remaining.get(vertex);
    const count = variants?.get(fragment);
    if (!count) continue;
    variants.set(fragment, count - 1);
    pairs.push(identify([vertex, fragment]));
  }
  assert(pairs.length, "No common shader pairs across Fenn and Rook");
  const origins = {
    fenn: fenn.map(identify),
    rook: rook.map(identify),
  };
  const { stories } = JSON.parse(
    readFileSync(
      new URL("../../shared/field_origins.json", import.meta.url),
      "utf8",
    ),
  );
  for (const { id } of stories) {
    if (!Object.hasOwn(origins, id))
      origins[id] = collect(id, scratch).map(identify);
  }
  origins.vale = collect("vale", scratch).map(identify);
  const mount = JSON.parse(readFileSync(join(scratch, "mount.json"), "utf8"));
  assert(Array.isArray(mount) && mount.length > 0 && mount.length <= 12);
  for (const pair of mount) {
    assert(Array.isArray(pair) && pair.length === 2);
    for (const stage of pair) {
      assert(
        stage.startsWith("#version 300 es\n") &&
          Buffer.byteLength(stage) <= 256 * 1024,
      );
    }
  }
  const saddle = mount.map(identify);
  return addFishingPools(
    { blocks: [...blocks.keys()], programs, pairs, origins, saddle },
    JSON.parse(readFileSync(join(scratch, "pool.json"), "utf8")),
  );
}

const scratch = mkdtempSync(join(tmp, "shader-samples-"));
try {
  const seed = addFirstWalks(
    process.argv[3] === "--reuse-archive"
      ? JSON.parse(
          gunzipSync(readFileSync(process.argv[4]), {
            maxOutputLength: 2 * 1024 * 1024,
          }),
        )
      : arrivalSeed(scratch),
  );
  const raw = Buffer.from(JSON.stringify(seed));
  assert(raw.length <= 2 * 1024 * 1024, "Seed exceeds cache budget");
  const compressed = gzipSync(raw, { level: 9 });
  const digest = createHash("sha256").update(compressed).digest("hex");
  const patched = html.replace(marker, "const shaderSeed = '" + digest + "';");
  assert.equal(
    readFileSync(index, "utf8"),
    html,
    "Web shell changed during shader collection",
  );
  writeFileSync(archive, compressed, { flag: "wx" });
  writeFileSync(index, patched);
  console.log(
    "Shared arrival shaders:",
    seed.pairs.length,
    "pairs,",
    compressed.length,
    "bytes,",
    digest,
  );
} finally {
  rmSync(scratch, { recursive: true, force: true, maxRetries: 3 });
}

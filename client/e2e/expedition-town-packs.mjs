import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";

export async function watchTownPacks(page, build) {
  const manifest = JSON.parse(
    readFileSync(join(build, "game/hero_index.json"), "utf8"),
  );
  const names = new Map(
    Object.entries(manifest).map(([id, entry]) => [
      "/packs/" + entry.hash + ".zip",
      id,
    ]),
  );
  const requested = [];
  page.on("request", (request) => {
    const id = names.get(new URL(request.url()).pathname);
    if (id) requested.push(id);
  });
  const panels = ["talent_art", "specimen_art"];
  if (process.argv.includes("--offline-art")) {
    for (const id of panels)
      await page.route("**/packs/" + manifest[id].hash + ".zip", (route) =>
        route.abort(),
      );
  }
  return () => {
    const bytes = requested.reduce((sum, id) => sum + manifest[id].bytes, 0);
    console.log("Town packs", bytes, requested.join(","));
    assert(requested.includes("region"));
    assert.deepEqual(
      requested.filter((id) => panels.includes(id)),
      [],
    );
  };
}

import assert from "node:assert/strict";

export function addFirstWalks(seed) {
  const { blocks, programs, origins } = seed;
  const paths = { alden: [], rook: [], mira: [] };
  for (const hero of Object.keys(paths)) {
    const count = seed.walks?.[hero] ?? 0;
    assert(
      Number.isInteger(count) &&
        count >= 0 &&
        count <= 10 &&
        count <= origins[hero].length,
    );
    if (count) origins[hero].splice(-count);
  }
  const combined =
    "#define DISABLE_LIGHT_DIRECTIONAL\n#define DISABLE_LIGHT_AREA\n";
  const spot =
    "#define DISABLE_LIGHT_DIRECTIONAL\n#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_AREA\n";
  for (const [id, pair] of programs.slice().entries()) {
    const code = pair[0].map((i) => blocks[i]).join("\n\n");
    const flags = code.slice(0, 900);
    const base = flags.includes("#define APPLY_TONEMAPPING");
    const shaded = flags.includes("#define USE_ADDITIVE_LIGHTING");
    const fog = flags.includes("#define USE_DEPTH_FOG");
    const direct =
      flags.includes("#define DISABLE_LIGHT_OMNI") &&
      flags.includes("#define DISABLE_LIGHT_SPOT");

    const instanced = flags.includes("#define USE_INSTANCING");
    const colored = flags.includes("#define COLOR_USED");
    const footprint =
      code.includes("m_shelf;") &&
      code.includes("m_footprint;") &&
      !code.includes("m_age;");
    const trail = base && footprint;
    const waterShadow =
      flags.includes("#define RENDER_SHADOWS") &&
      code.includes("m_tide_drift") &&
      code.includes("m_texture_field;");
    const glow =
      (base || (shaded && direct && !fog && !instanced)) &&
      flags.includes("#define DO_SIDE_CHECK") &&
      colored &&
      code.includes("m_texture_emission;") &&
      code.includes("m_roughness_texture_channel");
    if (trail || waterShadow || glow) paths.alden.push(id);
    if (trail || (footprint && fog && direct) || waterShadow)
      paths.mira.push(id);
    if (
      code.includes("m_spirit;") &&
      code.includes("m_still;") &&
      (base || (fog && direct && instanced))
    )
      paths.rook.push(id);
    if (shaded && fog && code.includes("m_natural_rock;")) {
      if (direct && !instanced && colored) {
        paths.rook.push(id);
        paths.mira.push(id);
      }
      if (flags.includes(spot) && (instanced || colored)) paths.mira.push(id);
    }
    if (
      origins.rook.includes(id) &&
      flags.includes(combined) &&
      fog &&
      code.includes("m_grain;") &&
      (code.includes("m_vent;") || code.includes("m_river;"))
    ) {
      const headers = pair.map((stage) => blocks[stage[0]]);
      if (!headers.every((header) => header.includes(combined))) continue;
      const lit = pair.map(([header, ...rest]) => {
        const text = blocks[header].replace(combined, spot);
        let index = blocks.indexOf(text);
        if (index < 0) index = blocks.push(text) - 1;
        return [index, ...rest];
      });
      const key = JSON.stringify(lit);
      const known = programs.findIndex(
        (candidate) => JSON.stringify(candidate) === key,
      );
      paths.rook.push(known < 0 ? programs.push(lit) - 1 : known);
    }
  }

  seed.walks = {};
  for (const [hero, path] of Object.entries(paths)) {
    const extra = [...new Set(path)].filter(
      (id) => !origins[hero].includes(id),
    );
    assert(
      extra.length <= 10 && origins[hero].length + extra.length <= 320,
      "First walk exceeds budget for " + hero,
    );
    origins[hero].push(...extra);
    seed.walks[hero] = extra.length;
  }
  return seed;
}

export function addFishingPools(seed, pools) {
  const { blocks, programs, pairs } = seed;
  const index = new Map(blocks.map((text, i) => [text, i]));
  assert(Array.isArray(pools) && pools.length > 0 && pools.length <= 10);
  for (const pair of pools) {
    assert(pair.length === 2 && pair[0].includes("float m_wake("));
    const encoded = pair.map((stage) => {
      assert(
        stage.startsWith("#version 300 es\n") &&
          Buffer.byteLength(stage) <= 256 * 1024,
      );
      const direct = stage.replace(
        "#define DISABLE_LIGHT_DIRECTIONAL\n#define DISABLE_LIGHT_SPOT\n",
        "#define DISABLE_LIGHT_DIRECTIONAL\n#define DISABLE_LIGHT_OMNI\n#define DISABLE_LIGHT_SPOT\n",
      );
      return direct.split("\n\n").map((block) => {
        if (!index.has(block)) {
          index.set(block, blocks.length);
          blocks.push(block);
        }
        return index.get(block);
      });
    });
    const key = JSON.stringify(encoded);
    let id = programs.findIndex((item) => JSON.stringify(item) === key);
    if (id < 0) id = programs.push(encoded) - 1;
    if (!pairs.includes(id)) pairs.push(id);
  }
  assert(pairs.length <= 320, "Fishing shaders exceed arrival budget");
  return seed;
}

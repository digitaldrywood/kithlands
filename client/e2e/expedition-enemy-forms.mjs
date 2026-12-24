import { readFile } from "node:fs/promises";

async function field(name) {
  return JSON.parse(
    await readFile(
      new URL(`../../shared/field_${name}.json`, import.meta.url),
      "utf8",
    ),
  );
}

async function outfits() {
  const phases = new Map();
  const permanent = new Set();
  const attachments = new Map();
  for (const library of [
    "menagerie",
    "sovereigns",
    "sentinels",
    "river_crowns",
    "crownwater",
  ]) {
    const glb = await readFile(
      new URL(`../../godot/assets/${library}.glb`, import.meta.url),
    );
    const { nodes } = JSON.parse(glb.subarray(20, 20 + glb.readUInt32LE(12)));
    for (const { name, mesh } of nodes) {
      if (mesh == null) continue;
      const [id, , style] = name.split(library === "menagerie" ? "_" : "__");
      if (id.startsWith("origin-") || id.startsWith("rare-"))
        attachments.set(id, (attachments.get(id) ?? 0) + 1);
      if (!style.startsWith("Phase")) permanent.add(id);
      const phase = Number(/^Phase(\d+)/.exec(style)?.[1] ?? 1);
      phases.set(id, Math.max(phases.get(id) ?? 1, phase));
    }
  }
  return { phases, attachments, permanent };
}

export async function archiveEncounter() {
  const { patrols } = await field("frontier");
  const patrol = patrols.find((p) => p.id === "cf_boss");
  const { name, hp, phases } = (await field("combat")).foes[patrol.kind];
  return [...phases, phases[0]].map((phase) => ({
    ...patrol,
    name,
    hp,
    phase: phases.indexOf(phase) + 1,
    cast: phase.name,
    remaining: phase.windup,
  }));
}

export async function enemyForms() {
  const { phases: kits, attachments, permanent } = await outfits();
  const forms = [];
  const used = new Set();
  function add(id, kind, { model, livery, variant, phases } = {}, kit = null) {
    if (kit && !kits.has(kit)) throw new Error(`Missing enemy outfit ${kit}`);
    if (kit) used.add(kit);
    const count = kits.get(kit) ?? (phases?.length || 1);
    if (phases?.length && phases.length !== count)
      throw new Error("Incomplete phase coverage for " + id);
    for (let phase = 1; phase <= count; phase++) {
      const key = count > 1 ? `${id}_p${phase}` : id;
      const form = {
        key,
        id,
        kind,
        phase,
        regalia: permanent.has(kit) || (Boolean(kit) && phase > 1),
      };
      if (attachments.has(kit)) form.attachments = attachments.get(kit);
      if (model) form.model = model;
      if (livery) form.livery = livery;
      if (variant) form.variant = variant;
      forms.push(form);
    }
  }

  const combat = await field("combat");
  const wilderness = await field("wilderness");
  const reckoning = await field("reckoning");
  for (const [kind, spec] of Object.entries({
    ...combat.foes,
    ...wilderness.foes,
    ...reckoning.foes,
  })) {
    add(kind, kind, spec, kits.has(kind) ? kind : null);
  }
  const { tale } = await field("crossing");
  add(tale.guardian, tale.guardian, tale.keeper, tale.guardian);
  const sunwash = await field("sunwash");
  add("sun_lockjaw", "sun_lockjaw", sunwash.foes.sun_lockjaw, "sun_lockjaw");
  const chronicles = await field("chronicles");
  const world = await field("world");
  const patrols = [...world.patrols, ...wilderness.patrols];
  const patrolKind = (id) => patrols.find((p) => p.id === id).kind;
  for (const { id, kind } of (await field("frontier")).patrols) {
    const stages = combat.foes[kind]?.phases?.length ?? 1;
    if (stages > 1 && kits.get(id) !== stages)
      throw new Error(`${id} needs ${stages} visual phases for ${kind}`);
    add(id, kind, {}, id);
  }
  const vault = await field("vault");
  add("drowned", vault.sentinel, {}, "drowned");
  const amber = await field("amber");
  for (const room of [
    ...vault.spine,
    ...vault.branches.flat(),
    ...amber.wings,
  ]) {
    const id = `vault_${room.id}`;
    if (kits.has(id)) add(id, room.enemy, {}, id);
  }
  const lock = await field("ninth_lock");
  add("lock_captain", "lock_steward", lock.foes.lock_steward, "lock_captain");
  for (const [kind, spec] of Object.entries(lock.foes)) {
    if (kind !== "lock_steward") add(kind, kind, spec, "E" + spec.livery);
  }

  for (const { id, stages } of await field("contracts")) {
    for (const { kind, livery } of stages) {
      if (livery)
        add(
          `contract_${id}`,
          kind,
          { livery, variant: "guardian" },
          "E" + livery,
        );
    }
  }
  for (const { id, livery } of (await field("hunts")).targets) {
    add(id, patrolKind(id), { livery }, "E" + livery);
  }
  for (const { hunt } of wilderness.regions) {
    for (const { kind, livery, grounds } of hunt.targets) {
      add(grounds[0], kind, { livery, variant: "regional" }, "E" + livery);
    }
  }
  const { homelands } = await field("hunts");
  const { stories } = await field("origins");
  for (const { id, habitat, steps, openers } of stories) {
    const { foe, livery } = chronicles[id];
    const encounters =
      habitat?.encounters ??
      Object.keys(openers)
        .map(Number)
        .map((step) => ({ step }));
    for (const { step, variant } of encounters) {
      const key = `origin_${id}_${step}`;
      const kind = steps[step]?.[0] ?? foe;
      const coat = steps[step] ? {} : { livery };
      if (habitat) {
        add(key, kind, { ...coat, model: habitat.model, variant });
      } else {
        const kit = key.replaceAll("_", "-");
        add(key, kind, coat, kits.has(kit) ? kit : "E" + coat.livery);
      }
    }
  }
  for (const { id, habitat } of stories) {
    const { kind, livery } = homelands[id];
    const kit = "rare-" + id;
    const model = habitat ? { model: habitat.model, variant: "guardian" } : {};
    add(`rare_${id}`, kind, { livery, ...model }, kit);
  }
  const missing = [...kits.keys()].filter((id) => !used.has(id));
  if (missing.length)
    throw new Error(`Unmapped enemy outfits: ${missing.join(", ")}`);
  if (new Set(forms.map((f) => f.key)).size !== forms.length)
    throw new Error("Duplicate enemy form key");
  return forms;
}

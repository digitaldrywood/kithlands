# ADR 006 · Authored 3D expedition

Accepted 2026-12-11. This decision updates the demo cut in ADR 001 for new
development. The Phaser campaign and Old Mill prototype remain playable
independently. ADR 005 still describes the Phaser inventory.

## Decision

Build an original fantasy region for a single player leading a company. Keep
the village, river crossings, mine and major landmarks authored. Seed the
arrangement of dungeon rooms, treasure and variations in encounters. Geography
imports and personal location data are optional legacy features.

Use Go for movement, navigation, time, combat, crafting, quests, inventory and
saves. Clients send intent and interpolate authoritative snapshots. Separate
the walkable surface from detailed scenery so path searches remain small and
deterministic. Use [Godot's navigation guidance](https://docs.godotengine.org/en/stable/tutorials/navigation/navigation_optimizing_performance.html)
and [3D performance guidance](https://docs.godotengine.org/en/stable/tutorials/performance/optimizing_3d_performance.html)
when evaluating scene and navigation complexity.

Use Godot 4, GDScript, Blender source and portable GLBs. Target Mac and WebGL 2
with the Compatibility renderer. Budget effects, touch targets and memory for
Android. Keep content in shared JSON and gameplay independent of AI services.
Own the artwork and audio. Use only free tools. The three approved lighting
targets are After the Rain, Autumn in Cadott and Enchanted Twilight. Balance
grounded wilderness, hand-painted materials and restrained magic at 40/40/20.

## Release gate

A continuous half-hour expedition should involve choices in exploration,
combat, equipment and professions. Test real controls, group navigation,
target clarity, combat pacing, recovery, and save restoration on a separate
instance. Review moving footage as well as stills on both Mac and web. Keep
the previous launchers, data and save files intact. Never hot-swap the
player's running server or run tests against their save.

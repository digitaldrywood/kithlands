# Kingfisher Vale development ledger

Work lives on `codex/old-mill-3d`. The original Old Mill web preview uses
18767. See [ADR 006](decisions/ADR-006-authored-expedition.md) for scope.
The Phaser game remains in place.

## Play from this checkout

Use Godot 4.7.2 with matching web templates, Go as specified by server/go.mod
and the checked-in models. Blender is needed only to regenerate assets.

- On Mac, double-click [expedition.command](../scripts/expedition.command) or run
  `./scripts/expedition.command mac`. It runs a local Go service on 18769
  and closes it when the Godot window exits.
- Run `./scripts/expedition.command web`, then open
  [the local expedition](http://127.0.0.1:18768/). Keep the server running.
  The client requires WebGL 2 and uses the same origin for Go requests.
  A static export alone cannot run the simulation.
- Each local version has one company. Web saves in
  `~/Library/Application Support/Kithlands/expedition.json`. Mac uses
  `expedition-mac.json` in the same directory to prevent concurrent writers.
  On first launch each receives a copy of the Old Mill save if present.
  For an independent adventure supply a new FIELD_SAVE path. Use FIELD_PORT
  to isolate simultaneous instances. Never direct automation at a player save.

## First journey

1. Walk east across the bridge with WASD or click on the ground. Patrols
   detect you. Click or Tab to select an opponent. Right-click to approach.
   Use 1–8 for company abilities and 9 for your leader's ancestry power.
   The red circle is a warning. Move out, guard or interrupt before impact.
2. Return to camp and press R. Choose a portrait and play that character's
   origin. J shows the current objective and can route you there. Leaving
   retains completed steps. Alden is playable at the start.
3. Complete a damage dealer and a healer story. The first recruit in each
   role joins automatically. At camp or an inn, swap any unlocked character
   into that role. F1–F3 or the portraits change who leads. F switches
   formation. For a return visit with the company, try R → Contracts.
4. M opens the travel atlas. Click a landmark or a walkable destination.
   Combat can interrupt travel. E uses the first nearby action. Click a
   different interaction by name. Open B for the bag and C for the company.
5. Gather mint, plant flax and return when it ripens. Use K to review
   recipes. Visit the matching station before crafting. Trade with Bram.
   Talk to Warden Elin west of the mill for the village story.
6. Visit the mine and enter the Sunken Vault. Ring Dawn and Dusk to open
   the belfry. Bring a full company, equipment and potions.

Use the mouse wheel to zoom, L to cycle outdoor light, V to mute and H
to hide the HUD. Escape backs out of panels or clears targeting.

## Progress and checks

| Play loop | Current evidence | Next check |
| --- | --- | --- |
| Movement and combat | Browser bridge encounter, cooldown and equip inspected. Go navigation, pursuit, recovery and phase tests | Longer tablet sessions |
| Party and origins | Nine sequential Mac prologues completed on an isolated save. Independent first-unlock and restore tests | Validate revised rigs, handoffs and portrait-scale readability |
| Contracts | Nine staged return visits simulated, with repeat tiers and home-hero rewards | Play several party compositions |
| Crafting and trade | Per-plot growth, recipes, gear rolls, equipment and shop operations covered in Go | Review production pacing during uninterrupted play |
| Vault | Sixteen generated layouts tested for reachability, gate rules and restoration. Boss tested active and idle | Inspect against live combat and camera |
| Presentation | Blender source, Godot assets, regional climates and synthesized environmental loops | Capture and inspect the integrated recording |

## Reproduce local proof

Run `go test ./cmd/mill_preview` from server. From the project root run
`make test`, `make validate-data` and `make balance-sim`. The balance simulator
covers the original Go battle system. Field tests exercise the new clock.

```sh
mkdir -p client/tmp
prefix="$PWD/client/tmp/tour-$(uuidgen)"
FIELD_PORT=18948 FIELD_PROOF="$prefix" FIELD_ORIGINS=rook,fenn \
  ./scripts/expedition.command mac --max-fps 36
```

The tour creates a disposable save, sends ordinary player commands to the
server, and writes local PNGs. Omit FIELD_ORIGINS for the bridge tour.
Add FIELD_FILM=1 for timed JPEG captures. Proof media stays out of Git.

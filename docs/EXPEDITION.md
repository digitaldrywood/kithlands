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
  [the local expedition](http://127.0.0.1:18771/). Keep the server running.
  The client requires WebGL 2 and uses the same origin for Go requests.
  A static export alone cannot run the simulation.
- Each local version has one company. Web saves in
  `~/Library/Application Support/Kithlands/crownwater.json`. Mac uses
  `expedition-mac.json` in the same directory to prevent concurrent writers.
  The browser initially copies the earlier expedition.json when available.
  Otherwise each new slot starts from a copy of old-mill.json if present.
  Existing files stay independent. The previous 18768 release is separate.
  For an independent adventure supply a new FIELD_SAVE path. Use FIELD_PORT
  to isolate simultaneous instances. Never direct automation at a player save.

## First journey

1. Walk east across the bridge with WASD or click on the ground. Patrols
   detect you. Click or Tab to select an opponent. Right-click to approach.
   Use 1–8 for company abilities and 9 for your leader's ancestry power.
   The red circle is a warning. Move out, guard or interrupt before impact.
2. Return to camp and press R. Choose a portrait, open Classes, pick a class
   and play that character’s origin. J shows the current objective and can route you there. Leaving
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
7. After the Queen, return to camp with all three roles. Press J and choose
   Crownwater Rescue. Track the signals, escort three crews, recover parts
   and repair the bridge. Defeat both wardens to break the Archivist’s shield.
   Finish the compass and bring it home for permanent mana recovery.

Use the mouse wheel to zoom, L to cycle outdoor light, V to mute and H
to hide the HUD. Escape backs out of panels or clears targeting.

## Choose a class

Each origin belongs to one named hero. The class can change freely at camp
or an inn. Class determines combat role, signature, stats and maximum armor.
Equipment belongs to a role. Within that role, the class can wear its listed
material and lighter ones in the order cloth, leather, mail, plate. Switching
can send a teammate to the reserve and put incompatible body gear in the bag.
If an unlocked reserve can fill the empty role, that hero joins automatically.

| Hero and ancestry | Passive while active | Classes, default first |
| --- | --- | --- |
| Alden · Riverfolk Human | +1 Farming XP per task | Mill Warden, Pine Hunter, Springkeeper |
| Rook · Lava Cinderkin | +1 power | Ember Mage, Stonebreaker, Dusk Knight |
| Mira · Brightleaf Elf | +1 healing per target | Springkeeper, Pine Hunter, Fen Druid |
| Brin · Cragborn Dwarf | +1 Mining XP per task | Stonebreaker, Mill Warden, Ember Mage |
| Kest · Skyrill Birdfolk | +1 Fishing XP per task | Pine Hunter, Frostblade, Fen Druid |
| Fenn · Tideglass Merfolk | +1 Alchemy XP per task | Field Alchemist, Springkeeper, Frostblade |
| Vara · Rime Elf | +1 mana per second | Frostblade, Dusk Knight, Field Alchemist |
| Oren · Reedhart Treant | +1 Herbalism XP per task | Fen Druid, Mill Warden, Stonebreaker |
| Sol · Nightforged Ogre | +1 armor | Dusk Knight, Stonebreaker, Ember Mage |

| Heaviest body armor | Classes |
| --- | --- |
| Cloth | Ember Mage, Springkeeper |
| Leather | Field Alchemist, Frostblade, Fen Druid |
| Mail | Mill Warden, Pine Hunter |
| Plate | Stonebreaker, Dusk Knight |

Level is shared by the company. Each recruit also gains personal mastery.
Press Powers under XP to see the leader's current skill and upcoming upgrade.
At level one use Strike, Ember or Mend according to role, plus automatic
attacks, Potion and Recall. Bulwark arrives at level 2 and Daze at 3.
With three heroes at level 4, basic role skills become class signatures
including area attacks and group healing. Rush unlocks at 5 and the leader's
ancestry ability at 6 with a full company. Solo stories keep the basic forms.

## December 11 playtest and next goal

Two scripted Go campaigns took 30m48s and 33m21s through all origins,
first contracts, the Vale, Vault and Confluence. Repeating harder contracts
brought the faster route to 43m50s. These are simulation timings. A player
can reach the Queen with fewer stories. All 27 allowed origin builds passed
the solo checks and the original 27 balanced parties beat the Queen. The
larger space of mixed class parties has not been exhaustively tested.

Native Godot runs covered all origins, alternate class recruitment, gear,
farming, cooking, gathering, treasure, both bosses and returning the compass.
WebGL tests covered targeting, movement, cooldowns, the satchel and changing
Rook to Stonebreaker before entering Ashfall. The Mac OpenGL driver logged a
one-time sampler warning without an identified missing texture.

1. Observe uninterrupted player sessions. Check whether people discover
   class choice, understand role replacement and recognize group upgrades.
   Tune the hardest party combinations and reduce repetitive travel.
2. Improve close combat readability when a large enemy covers the party.
   Add authored cover and collision for smaller props, more enemy families,
   branching side routes and escort decisions. Escort movement is cosmetic.
3. Test on physical Android tablets. Profile touch targeting, sustained
   frame time, memory and WebGL startup. Package the Mac client with its
   local server. Current launchers need the development tools installed.
4. Expand the nine short origin maps into returnable settlements with longer
   trade and faction quests. Preserve old saves and the independent clients.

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

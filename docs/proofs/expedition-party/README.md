# A live handoff in the Ninth Lock

Chrome ran the exported game at 1280×720 with the keyboard and 840×1020 with touch emulation. Both sessions used new disposable saves with a level 10 party. The server started the fight in progress with Scrip at 124 HP, an Ink moth at 214 HP, established tank threat and staggered attack timers. This isolates targeting. It cannot establish the difficulty of the full encounter or physical tablet performance.

The party kept the moth selected throughout. The browser took control of Mira, returned to Alden, took control of Rook and returned to Alden again. Each handoff used F3, F1, F2, F1 or the corresponding party frames. All input after loading the fixture came through the game UI.

| Rook’s state | First recorded hit in that state |
| --- | --- |
| Boss profile, lowest health percentage | Scrip for 28 |
| Direct control, selected target | Ink moth for 28 |
| Boss profile restored | Scrip for 28 |
| Scrip defeated and Normal restored | Ink moth for 28 |

The [keyboard trace](keyboard.json) and [touch trace](touch.json) record server responses on changes of leader, profile or damage. The leader and actor IDs 0, 1 and 2 mean Alden, Rook and Mira. The active profile and priority belong to Rook. `lock_captain` is Scrip and `lock_scribe` is the moth. The killing hit is in the first Normal frame because the server has already resolved the attack. Alden also interrupted the moth while Rook led. Mira restored 37 HP to Alden.

[Direct control on touch](touch-direct.jpg) · [Normal after the boss on desktop](keyboard-normal.jpg)

The first [portrait capture](touch-direct.jpg) caught a 28-point hit crossing Scrip’s name. The revised placement reserves the visible name or cast at its projected size before assigning the ascent of a damage number. Compare the [repeat touch run](touch-clear.jpg) and [keyboard run](keyboard-clear.jpg). Both replays kept the same enemy focus and passed the same handoff assertions. Captions are measured at impact. A sudden camera move during the ascent can still move a later caption into that space.

The first run exposed a stale objective. The tracker asked the party to defeat Scrip after he had fallen. The corrected journal and counterweight now name the surviving guard. Both runs checked that the objective changed when Scrip fell. The Go test also keeps the counterweight locked for each living escort.

## Repeat

Use a free port and the build-only export from the repository root. The two browser runs use the port sequentially. Each prints a fresh directory under `client/tmp/` containing screenshots and `events.json`.

```sh
FIELD_PORT=19621 bash scripts/expedition.command build
godot --headless --path client/tmp/expedition-19621/game --quit-after 100 --script "$PWD/scripts/combat_text_test.gd"
node client/e2e/expedition-party-battle.mjs 19621
node client/e2e/expedition-party-battle.mjs 19621 --touch
cd server/cmd/mill_preview
go test . -run '^Test(NinthLock|PartyBattleFixture|ProfileTarget)' -count=1
```

## Before the fight

[Desktop briefing](briefing.webp) and [portrait briefing](briefing-touch.webp) on the December 12 browser export. The launcher adds `#drill` to the boss URL. Campaign and practice keep their direct launch. The briefing defers engine startup and the loading timeout until the player is ready. It does not pause an already running fight.

Replayed `node client/e2e/expedition-party-battle.mjs 19732 --brief` and again with `--touch`. The test checks for an empty game response trace before pressing Enter or tapping, then follows the same handoff sequence through the boss defeat and Normal switch. Inspected client/tmp/party-battle-NhISPU/brief.png and client/tmp/party-battle-s0dPMs/brief.png. Both runs passed. The in-app tab at 19733 uses its own copy of the fixture.

## Compare saved orders

Choose a hero in Party orders. The lines under Edit Normal and Edit Boss show the saved thresholds, mana reserve for offensive skills and cooldown policy. The role determines the first value. For a tank this is guard health, for a healer it is healing priority, and for a damage dealer it is the threat cap or the disabled action. Tap either summary to open its editor.

[Normal and Boss on Mira](target-normal.webp) · [After copying Normal to Boss](saved-pair-portrait.webp) · [Rook on Metal](compare-rook.webp)

- `godot --headless --path godot --script "$PWD/scripts/field_profile_summary_test.gd" --quit-after 4` measured 263 units at the widest against a 280-unit portrait column. Draft changes do not change the preview.
- `node client/e2e/expedition-party.mjs 19735` used client/tmp/party-orders-8Du5ke. Confirmed both summaries show 60%, 40 MP and Save burst after copying while the healer remained on Auto. Checked undo, reload and rotation.
- A Metal trial during the native export logged texture UID fallback warnings. Repeated after export with a private copy of practice.json. The clean run produced client/tmp/breaker-1797105349812/final/orders-{alden,rook,mira}.png with no warnings. The app tour used a separate level-one character.

## Inspect before switching

Hover over the hero you control, or tap their own frame. **On handoff** identifies the orders they would use if you handed over control right now. With Auto enabled this can change as a boss engages. A pin holds until you change orders.

[Hover at camp](inspect-auto.webp) · [Tap after pinning Boss](tank-boss.webp) · [Mira takes control](tank-resumed.webp)

December 12 Chrome check at 1280 × 720. Used Shift+T and Shift+B, verified that inspecting Alden left him in control, pressed F3 and confirmed that Mira led with Alden on Boss. The first review showed the old inspection notice still claiming control of Alden. The corrected touch capture clears it as soon as Mira takes over. Solo heroes get no handoff prompt.

```sh
godot --headless --path godot --script "$PWD/scripts/field_resume_test.gd" --quit-after 4
node client/e2e/expedition-party.mjs 19752 --resume --mouse
node client/e2e/expedition-party.mjs 19752 --resume
```

Local runs in client/tmp/party-orders-hHmw1b and client/tmp/party-orders-ZwDKhr. Touch was emulated. The final switch used F3 in both runs.

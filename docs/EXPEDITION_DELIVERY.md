# Play the December 12 expedition

This local test build on `codex/old-mill-3d` includes companion targeting, career profiles and weather visibility through `bf7bf03d`. The files below are relative to this checkout. Local binaries and practice saves stay out of Git.

## Ways to start

- [Open the practice party](http://127.0.0.1:19697/). If the server has stopped, double-click `client/tmp/Play Kithlands.command`. The launcher reuses this party's own save. Alden leads, Rook deals damage and Mira heals. **F8 → Start fresh** uses a vacant slot for a level-one founder. The practice party skips recruitment.
- [Start a new company](http://127.0.0.1:19698/) in a separate browser save. Relaunch with `client/tmp/Start Kithlands.command`. This export and the Mac app include the pivot, regional windup effects and Ninth Lock tracker correction through `eae512c8`. The practice panel and Android build predate those three changes.
- Launch `client/tmp/expedition-19696/Kithlands.app` for the standalone local Mac game. Its local ad hoc signature passed verification. It has a separate save location. No Godot editor is required. The [Android debug build](EXPEDITION_ANDROID.md) needs a Go host.

## First fight

1. Press **T**, choose Mira and edit **Normal**. Try healing at 60%, reserving 35 mana and enabling **Deal damage** and **Avoid aggro**. She can use that reserve to heal. Give Rook **Lowest health %** for ordinary packs and **Leader’s target** for bosses. Save each plan.
2. Use **Shift+T** to let the party change plans automatically. Click a foe or use **Tab**. Move into range and watch the target's cast bar. Step outside the marked circle before the cast finishes.
3. Press **F3** or select Mira's portrait to take over during a cast. Watch Alden use his own plan. Return with **F1**. Abilities keep their cooldowns through the handoff. **Shift+B** and **Shift+N** force the entire party onto Boss or Normal. A personal target order remains in effect until **Use profile**.
4. For the campaign, follow **J** through the first homeland. Finish a second origin to recruit another hero. [Party guide](EXPEDITION_PARTY_PLAY.md) · [Field guide](EXPEDITION.md) · [Equipment](EQUIPMENT_RATINGS.md)

## Evidence and limits

- The browser panel reached the three live party frames after two tool timeouts. The startup files (JS, WASM and PCK) totalled 65,201,881 bytes raw and 32,476,326 bytes Brotli. Regional packs load separately. The new company export totals 65,206,081 raw and 32,465,954 Brotli bytes. The Mac bundle occupied 170 MiB on disk.
- The earlier Mac app at 19589 completed all nine homeland arrivals and camera orbits. See `client/tmp/company-gallery-x6rbcoro/index.html` for the regional views and 27 browser class previews, and `client/tmp/field-comparison-2r2h130x/index.html` for matched comparisons. Class previews were captured before the last boot adjustment. The [tailoring study](proofs/expedition-tailoring/README.md) covers that adjustment.
- Earlier short three-hero samples reached 113.4 fps Metal and 54.3 fps Chrome. [Frame and startup measurements](EXPEDITION_RENDER_AUDIT.md) cover specific scenes. Cold browser startup under load and Android emulation remain slow. A physical tablet and sustained frame pacing are unverified.
- [Campaign results](SUPPORT_AND_HYBRID.md) include a 289-encounter Normal run without a down. [Stormbreak](STORMBREAK.md) rewarded spreading and evading with 27 clears in 27 tests versus 18 in column. These are simulated runs. Normal may be too forgiving for an experienced player.
- The new Mac package passed signature verification and the two benchmark tours (local counterweight-1797101495437 captures). The [boss combat proof](proofs/expedition-party/README.md) includes keyboard and touch-emulated handoffs. A repeat on the updated browser export passed with the surviving Ink moth correctly named in client/tmp/party-battle-Digo5k/normal.jpg.
- The full Go suite passed with the final target selection and Ninth Lock fixture (431.939 s for mill_preview, client/tmp/counterweight-1797101495437-suite.log). The earlier suite had caught a work-in-progress test that still pointed to the quarry. Data validation and balance simulation passed in client/tmp/surge-1797101106944-gate.log. The client passed 880 tests and the production build. Browser tests for profile editing, save recovery and handoffs are documented in the party guide.
- Next priorities are reducing cold WebGL stalls, testing sustained play on hardware, checking how often experienced players need to intervene on Normal and improving close-up faces and clothing movement. See the [open acceptance checklist](EXPEDITION_GOAL.md).

The later [floating number clearance](proofs/expedition-party/README.md) and [Alden head study](EXPEDITION_CHARACTER_REVIEW.md) are committed after the playable packages.

## Reproduction

- For the reference web export use `FIELD_PORT=19591 bash scripts/expedition.command build`. It stages the files and exits. Use `bash scripts/expedition.command web` for the normal founder server on 18772. The isolated practice launcher above pins its own build and port 19697 so later exports leave the player's current session alone.
- For the local app run `FIELD_PORT=19696 bash scripts/expedition.command app` and `codesign --verify --deep --strict client/tmp/expedition-19696/Kithlands.app`. See [distribution and signing](EXPEDITION_SIGNING.md) for the separate Developer ID and notarization requirements.
- From the root use `GOMAXPROCS=4 GOFLAGS=-timeout=30m make validate-data balance-sim test`. From client use `npm test && npm run build`. Run `node client/e2e/expedition-party.mjs 19591` from the root after the reference web export. Use disposable fixtures for the separate boss test.

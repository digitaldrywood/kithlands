# Two first hunts

The first opponent in each origin casts at the place the player occupied. The mantis surges toward it. The newt follows with a second ring around itself. The server sends the resolved position and radius once per cast even when the party dodges. An interrupt before release never reaches this step. No added damage or save fields.

![Chrome warning, impact and recovery](chrome.webp)

Chrome at the default gameplay camera. Read each row from left to right. In the orchard the gold eruption is over Rook while the next red warning appears under the newt. In the hollow the splash clears before the reward. The warning, targeting ring, hero health and hotbar remain visible. These are live fights on separate level-one saves.

![Metal close view at three points in the release](native.webp)

Metal close orbit, early, middle and late in the 620 ms effect. The mesh follows the same slope as the warning. The brief crest crosses the hero silhouette at close zoom. Reduced motion holds the shape low and fades it in place. The native and browser images here show different gameplay distances. See the [production ledger](../../EXPEDITION_PROGRESS.md) for fixed-camera landscape comparisons.

## Reproduce

- Run `cd server && go test ./cmd/mill_preview -run TestHabitat` for contact, dodge, pulse, resume and identity checks.
- Run `FIELD_PORT=19728 bash scripts/expedition.command build` then `node client/e2e/expedition-landmarks.mjs 19728 --battle`. The harness waits for warning and impact snapshots. It fails on browser errors and missing packs.
- Chrome files came from `client/tmp/landmark-rook-4sgq0P` and `client/tmp/landmark-fenn-xXwwYM`. Metal used the local capture script `client/tmp/breaker-1797105349812/look.gd` on the isolated 19726 stage with the updated Go server and rendering files. Indices 1 and 5 select Rook and Fenn.

## Hearing a dodge

The mantis clack and newt hiss still announce a cast. On release, a low crack or a rising stream of bubbles plays **at the marked ground** through Effects, even on a miss. A separate contact cue plays only when the hero is hit. This lets the player tell when an avoided cast is over without relying on the cooldown display. The pulse uses the same basalt cue at the creature's location.

Both 24 kHz mono samples are original. Regenerate with `uv run art/field_foley.py`. The pair totals 60,568 bytes before packaging. `scripts/field_audio_test.gd` verifies the routing, source position and cleanup. `scripts/field_audio_mix_test.gd` measured individual vent and surge peaks of 0.1721 and 0.1718 on the Effects bus. The test uses the engine mixer and does not capture other applications. The browser build on port 19730 predates the release sounds.

## The third coal

The flower at the center of the kiln is the Last Bloom, a story clue at `origin_rook_2`. It used to emerge directly from a solid slab. The stems now sit in a brass-edged pocket of hot clinker. The geometry shares the existing paving and kiln heat batches. The plant rendering moves 30 cm toward the site center. The server position, interaction distance, route and reward are unchanged.

![Fixed view at the kiln before and after](bloom.webp)

[Collecting the third coal in a level-one story](third-coal.webp) shows Rook beside the flower after the trial. The step counter reached 3/10 and the guide advanced to the Bellows Newt. The earlier ledger observation of a stray plant was a misidentification based on the camera test, resolved by tracing the site and playing its story.

The modified local camera fixture in client/tmp/paving-1797106647529 moves Alden 2.6 m to one side in both images. Metal reported 521 calls with HUD and 293 without in both versions. The added shapes cost 492 submitted triangles. The terrain check covered 291,741 positions, 36,648 paving faces, 22 bridge openings and 26 wayside clues across nine homelands. Reproduce with scripts/field_terrain_test.gd on a disposable init frame. For the quest use FIELD_FOUNDER=1, FIELD_ORIGINS=rook and a new FIELD_PROOF prefix with scripts/expedition.command mac.

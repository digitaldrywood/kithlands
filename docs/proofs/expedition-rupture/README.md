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

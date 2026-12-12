# Party orders after retraining

At camp, Alden can train as a Mill Warden, switch to Spring Keeper, then return to Mill Warden. Each career remembers its own preset and its two custom profiles. That includes the Normal or Boss pin, automatic selection, cooldown policy, resource thresholds, evasion, threat limits, offense and ordered moves.

- A new career starts with its own role defaults. It can acquire the usual automatic standby behavior when control changes.
- Choosing Manual counts as an explicit choice. Switching heroes leaves Manual intact. Removing every move also survives a reload.
- The saved target preference belongs to each profile. A direct target order stays pinned across career changes until you choose **Use profile**. See [Party orders](EXPEDITION_PARTY_PLAY.md).
- Retraining on the bench works the same way. A substitute keeps their own settings.

## Older saves

Active orders still live in the existing profiles and doctrine maps. Only inactive settings use the optional `career_orders` archive, keyed by hero and career.

An older save can contain a tank's orders on a hero who switched to healing before career archives existed. The loader sets that incompatible pair aside, so the healer can safely edit their own orders. When the hero first retrains into a compatible career with no saved pair, the server restores the earlier orders. Older saves did not record which previous career owned the pair. A pair already valid for the current role stays on that career.

The editor and simulation check both slots together. A pair with an incompatible Boss list and an empty Normal list can no longer run hidden custom behavior while the editor displays Presets.

## Reproduce

From `server/cmd/mill_preview`, run `go test . -run '^TestProfile(CareerRoundTrip|LegacyCareer|ReserveCareer)$' -count=1 -v`. The tests use disposable saves and exercise camp retraining, switching back after reload, independent healer edits, an explicit Manual preset, reversed priorities, an empty list, legacy fallback and a reserve changing careers.

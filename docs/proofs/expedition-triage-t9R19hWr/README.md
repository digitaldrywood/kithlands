# Healing during a handoff

[Compare Mac, desktop Chrome and emulated touch Chrome](party.webp). Each row shows Alden wounded, Mira casting, Rook taking control, then the heal landing. Alden stays at 47/89 until Springwell finishes. A striped section and +37 show the amount expected at that moment. The blue number beside Springwell is Mira’s remaining mana. After one heal Alden has 84/89 and the stripes disappear.

The server recalculates the estimate from the current party every snapshot. Walking behind cover, receiving a wound or taking another hit can change the result. An instant basic heal has no waiting period. The estimate is never persisted. Go tests cover basic triage with an artificial cast duration, group healing, manual and Auto casts, ownership changes, invalid or expired casts, line of sight, healing penalties, maximum HP and Nectar.

The browser fixture delays attacks and disables Mira's other automated moves in a disposable fight to isolate one heal. It verifies each frame while the cast changes hands, and checks that a single event accounts for the exact gain. The Mac capture used the same fixture edits from the browser script with a local field server, the final Godot scripts staged in build 20302 and the final party HUD. Touch was emulated rather than tested on a physical device.

```sh
FIELD_PORT=20303 scripts/expedition.command build
node client/e2e/expedition-party-battle.mjs 20303 --headless --incoming
node client/e2e/expedition-party-battle.mjs 20303 --headless --incoming --touch
node client/e2e/expedition-party-battle.mjs 20303 --headless --channel
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
(cd server && go test -race ./cmd/mill_preview -run '^Test(IncomingMend|AidGeometry|HybridBloom|SupportShield|ProfileMend|GuardianWound|TechniqueSignatures|CareerSoloMend)' -count=1 && go vet ./cmd/mill_preview)
make balance-sim
make test
for test in field_resume party_lesson; do
  godot --headless --path client/tmp/expedition-20302/game --script "$PWD/scripts/${test}_test.gd"
done
# With the private battle server running and FIELD_PORT and STUDIO_OUT exported
godot --resolution 1280x720 --max-fps 60 --path client/tmp/expedition-20302/game --rendering-method forward_plus --rendering-driver metal --script "$PWD/scripts/field_incoming_capture.gd"
```

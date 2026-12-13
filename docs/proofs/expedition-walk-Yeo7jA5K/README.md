# Walking at the edge of the stick

Hold **Shift** with WASD or arrows to walk. Release Shift while moving to run again. The [in-game guide](guide.webp) has the shortcut. With a touch stick, use a short drag just beyond the dead zone. Keyboard input is normalized before applying 22% deflection so diagonals stay at the same pace. The Go server still controls speed and collision.

## Matched Mac renders

[Alden before](before.webp) and [after](after.webp) show the same camera, outfit, snapshots and animation times. Read left to right, then down. The studio moved each hero at 0.48 m/s. Frames were sampled every eight ticks from tick 141 to 197 at 60 Hz. The camera is stationary. Follow a planted heel against the frame edge.

- [Alden, Rook, Mira and Brin](alden-all.webp)
- [Oren, Sol, Kest and Vara](oren-all.webp)

On the previous build (df2217b4), small inputs reduced the swing but still advanced a long gait cycle. The weight often never reached the threshold for support. Shorter steps now transfer weight over about a tenth of a second. The first trial restored step events but still dragged some boots. A second trial snapped the lifted boot ahead on departure. The final blend limits that first movement and carries support into the stop. Fenn keeps the swimming rig.

## Contact measurements

[96 paired cases](contacts.csv) cover eight walking founders at 0.44, 0.48, 0.62 and 1 m/s, with 10 updates per second and animation sampled at 30, 60 and 120 Hz. These are simulated rates. Test the actual ankle bone against the beginning of each continuous low contact (at most 0.121 times the rig's vertical scale), independent of the solver's planted flag. The stop column includes displacement since the beginning of a contact that spans arrival.

- Before the change, 75 cases exceeded 16 mm of displacement during travel or arrival and 72 produced no footfall events after the warmup.
- All revised cases stayed within 12.49 mm during travel and 8.20 mm through stopping. Contacts alternated. Alden at 0.48 m/s and 60 Hz went from 420.33 mm to 4.98 mm during travel, with seven footfalls instead of zero.
- The same revised readings were obtained headless and using Metal. The flat studio measures ankle movement. It cannot establish exact toe contact over every field surface.

## Chrome

[Short reversals](reversal.webp) still finish facing the return direction. [Keyboard route](shift.webp) shows Alden and Fenn during straight, diagonal, normal-speed and stopped input. The first capture can precede the visible response. The check observes normalized input sent to Go as well as movement and rest. [Alden](alden-final.webp) and [Rook](rook-final.webp) took a short drag on the actual touch control at 1280 × 720. Chrome emulated touch on a Mac. The server received a magnitude of 0.21739 and then zero. A physical Android tablet remains untested.

## Repeat

Run from the expedition checkout. Keep a shared directory beside the staged game for tests that load the class roster. Use a scratch directory for Godot imports and proof images.

```sh
FIELD_PORT=20177 scripts/expedition.command build
scratch=$(mktemp -d "$PWD/client/tmp/walk-XXXXXXXX")
cp -R client/tmp/expedition-20177/game "$scratch/game"
ln -s "$PWD/shared" "$scratch/shared"
for t in pivot stride motion outfit_motion support swim knockdown; do
  godot --headless --path "$scratch/game" --script "$PWD/scripts/field_${t}_test.gd"
done
STUDIO_AMBLE=1 STUDIO_OUT="$scratch/render" godot --path "$scratch/game" --script "$PWD/scripts/field_pivot_test.gd" --rendering-method forward_plus --rendering-driver metal
node client/e2e/expedition-turn.mjs 20177 --analog
node client/e2e/expedition-turn.mjs 20177 --walk
node client/e2e/expedition-turn.mjs 20177
(cd client && npx prettier --check e2e/expedition-turn.mjs && npm test -- --maxWorkers=2 && npm run build)
```

For the old measurements use the same new test script with the original field_skeleton.gd in the scratch game. The baseline fails the new assertions as expected. The client suite passed 880 tests and built with the existing chunk size warning.

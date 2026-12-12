# Party damage spells at contact

In an isolated level 10 Stormbreak save, the browser reported 75 and 38 spark damage and 8 link damage to origin_alden_1 in the same step. Each number was visible, but the enemy was hard to distinguish under the selection marker. The new response uses the same arrival callback as damage text. One burst marks that recipient. A second target gets an independent burst only when its own hit lands.

![Chrome from left to right, original contact, revised contact and later contact on origin_alden_3](web-sequence-IadK3r.webp)

[Chrome WebGL](web-IadK3r.webp) and [Godot Metal](metal-snnEFw.webp) show Wildfire at 1280 × 720. Both floor warnings and the selection ring remain visible. These are separate runs of the same party encounter. Timing varies with frame delivery.

![Metal from left to right, Kest hitting two bats, Vara hitting one and two frames of Rook with reduced motion](classes-wKLajl.webp)

For the alternate casts the disposable save changed the DPS slot, its unlock and the matching queued cast owner and title. Kest's first bat was 0.290 seconds into its reaction when the second was at 0.160 seconds. Vara produced ice facets on the stunned bat. Reduced motion held the shape fixed relative to the target and omitted the travelling particles. The art fades out within 0.58 seconds. Each affected actor reuses one mesh instance with 248 triangles shared across targets. The effects do not select targets or alter combat.

## Verification

Used Godot 4.7.2 with isolated stages on ports 19787–19789. The captures used disposable local scripts, Chrome profiles and fixture copies under client/tmp. The alternate Metal runs preceded extraction of the shared mesh builder. Rechecked Wildfire in both renderers after extraction. No physical tablet test in this pass.

```sh
for test in field_cast_impact_test field_bloom_test combat_text_test
do
  godot --headless --path client/tmp/expedition-19788/game --script "$PWD/scripts/$test.gd"
done
cd client
npm test -- --maxWorkers=2
npm run build
```

All three Godot checks and 880 client tests passed. The client production build passed with a chunk size advisory. The Godot Web release export and both final combat captures completed without shader errors.

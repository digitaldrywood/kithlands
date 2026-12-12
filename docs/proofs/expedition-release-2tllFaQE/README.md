# December 12 release checks on 5a7064de

Compared the 1,943 tracked input digests before and after staging.
The four outstanding Godot changes at build time matched the landed
targeting commit byte for byte. The local logs and source digests are
in `client/tmp/lowtide-2tllFaQE`.

## Mac

`FIELD_PORT=19842 scripts/expedition.command app` produced a 170 MiB
ad hoc signed application. Verified with `codesign --verify --deep --strict`.
Launched Contents/MacOS/Kithlands with FIELD_FOUNDER=1 and a fresh
FIELD_PROOF prefix. The launcher used a disposable profile. Inspected
the 14 captures and checked the renderer log through desktop shutdown.

![From creation to the High Pines, camp, combat, loot and journal](review.jpg)

## Browser

Built with `FIELD_PORT=19841 scripts/expedition.command build` followed
by `bash scripts/expedition_browser.sh 19841`. The packaged server and
web tree matched the build used for testing aside from release.txt.
Each of the three private preview servers returned that release ID.
The panel reached a level-one Alden with no adventure started.

- `FIELD_SHADER_TIMING=1 node client/e2e/expedition-party-battle.mjs 19841 --touch`
  confirmed switching control to Rook, resuming Boss orders and reverting
  to Normal. At 840 × 1020 with touch emulation, arrival took 8.09 seconds.
  The next 816 browser frame intervals over 12.6 seconds had a 16 ms
  median, 25 ms 95th percentile and 51 ms maximum. Screenshot overhead
  and concurrent host work are included. These are callback intervals.
- `node client/e2e/expedition-headwear.mjs 19841 --touch` confirmed
  the new level-one character's headwear before and after reload.

![Party handoff, level-one creator and restored campaign](review-web.jpg)

Browser compression totals cover the initial game pack, engine and JS.
Regional and additional hero packs load separately. These captures do
not verify sustained performance or all devices.

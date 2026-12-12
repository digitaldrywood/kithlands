# Repeated travel and Mac shutdown

With a disposable profile, run
`FIELD_TRAVEL_LAPS=8 FIELD_PROFILE=1 scripts/expedition.command mac --resolution 960x540 --audio-driver Dummy`.
For Chrome run `FIELD_PROFILE=1 scripts/expedition.command web` and open
`/?travel=1` on the printed port. Capture the TRAVEL lines from the console.
This exercises rendering from controlled snapshots, excluding server travel,
save writes and player input.

## December 12 sample

Eight circuits of nine lands in each client. The native run used the
diagnostic loop before integration into field_profile.gd. Values are
per-circuit maxima. These measurements predate the split interior assets.

| Client | Circuit | Nodes | Resources | Static bytes | GPU bytes |
| --- | ---: | ---: | ---: | ---: | ---: |
| Mac Metal 960×540 | 1 | 5475 | 2488 | 191268605 | 383549440 |
| Mac Metal 960×540 | 8 | 5482 | 2492 | 191418621 | 385892352 |
| Chrome 1280×720 | 1 | 5495 | 1222 | unavailable | 216677052 |
| Chrome 1280×720 | 8 | 5507 | 1232 | unavailable | 217986358 |

All 144 samples recorded zero orphan nodes. Chrome reported zero for
static memory so this test cannot establish browser heap stability.
Median first frame in Chrome took 1113 ms then 738 ms on circuits one
and eight. The slowest first visit took 3681 ms.

A simulated Mac window close with two sounds active drained both players
and suppressed a delayed cue. The completed native run exited without
the WAV playback leak seen before the change. Recheck with
`scripts/field_audio_test.gd` and `scripts/field_audio_mix_test.gd`
against the imported project.

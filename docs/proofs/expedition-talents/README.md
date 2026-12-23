# Original party talents and techniques

This records the earlier interface. See [ranked talents](../../EXPEDITION_PROGRESS.md#december-23--ranked-talents) for the current controls, point budget and class trees.

Open **Party → Talents** at camp. Select a hero and a talent. The first
available choice is selected when changing builds. The learn button names
the selected choice. The XP meter uses that hero’s training progress. The
party’s level and XP can be higher.

![Desktop talent and technique decisions](choices.webp)

The top row shows Mill wheel’s prerequisite, then the same branch after
learning Mill rush. At 157 training XP, the next point is 193 XP away. The
bottom row shows a separate build at 510 training XP with all four points
spent. Both signature bonuses show their current effect and rank 2 value.
The final panel shows refund confirmation after choosing Rallying cry.

## Playback checks

I used Godot 4.7.2 Metal and the local Go game with separate copies of QA
saves. The fixtures set training XP and builds for specific milestones.
Inputs went through the live satchel and edits through the Go action tokens.
No player saves or gameplay rules changed.

- At 1280×720 with mouse events and 840×1020 with simulated screen touches,
  I picked the second technique, verified the server selected Rallying cry,
  canceled a refund, then confirmed a refund. All four points returned
  and learning Mill rush left three points. The technique pane fit without
  scrolling in both layouts.
- At 720×1280 with simulated touches, the final rank replaced the XP meter
  with a maximum rank label. The preview disappeared and the current effect
  showed the final value.
- These are native input checks. A physical tablet remains a separate
  verification target.

[840×1020 after specialization](selected.webp) · [720×1280 at maximum rank](mastered.webp)

From the repository root, run the panel regression with imported assets.

```sh
godot --headless --path godot --script "$PWD/scripts/field_talents_test.gd" --quit-after 240
```

The success line confirms both pane sizes, XP thresholds, comparison text,
command forwarding, disabled actions, canceling a refund directly and by
leaving the menu, and the maximum rank state.

## WebGL gameplay

Tested the existing 19752 browser export in Chrome on macOS using Metal.
The compressed pack SHA-256 was
`81ea646f8464aed9b5a03fa041cae48c456344ae286e7b03fb23a17312ab5c12`.
The harness uses an ephemeral loopback port, a new browser profile and a
copy of a three-hero QA save. It sets Alden’s training to the first technique
threshold in the shared data. Every purchase and refund goes through the
game canvas. The test checks the authoritative roster using the server’s
section tags, since unchanged frames omit the roster.

At 1280×720, the mouse selected the locked Mill wheel, then bought Iron
watch, Stand fast, Vanguard and Riposte. After comparing the two techniques,
the player chose Rallying cry. Each core purchase reduced available points
by one and learning a technique left the other technique unselected.

![Desktop WebGL talent decisions](web-mouse.webp)

After resizing to [840×1020](web-portrait.webp), simulated touches opened
the refund prompt and canceled it. Rallying cry stayed equipped. Confirming
a second refund cleared the technique and restored four points. A touch
purchase of Mill rush left three. Reloading the game returned that same
build from the server. The disposable save also contained only Mill rush
for Alden. No page, console or Godot script errors appeared during the pass.

![WebGL touch confirmation, cancel, refund and new purchase](web-touch.webp)

To repeat from the project root, supply the export number and a fresh
`TestPartyFixture` save. A previous unused QA fixture also works. The test
reads that file once, then writes only under a unique `client/tmp/talent-orders-*`
directory. The existing playable server does not need to stop.

```sh
qa=$(mktemp -d "$PWD/client/tmp/talent-source-XXXXXX")
(cd server/cmd/mill_preview && KITHLANDS_PARTY_FIXTURE="$qa/party.json" go test . -run '^TestPartyFixture$' -count=1)
node client/e2e/expedition-talents.mjs 19752 "$qa/party.json"
```

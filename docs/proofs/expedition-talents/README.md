# Party talents and techniques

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
- These are native input checks. A physical tablet and WebGL remain separate
  verification targets.

[840×1020 after specialization](selected.webp) · [720×1280 at maximum rank](mastered.webp)

From the repository root, run the panel regression with imported assets.

```sh
godot --headless --path godot --script "$PWD/scripts/field_talents_test.gd" --quit-after 240
```

The success line confirms both pane sizes, XP thresholds, comparison text,
command forwarding, disabled actions, canceling a refund directly and by
leaving the menu, and the maximum rank state.

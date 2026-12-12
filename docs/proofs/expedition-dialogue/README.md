# Resident conversations and route choices

At a permanent story pledge or fellowship fork, tap a reply or press its number to preview that path. The selected row lights up and the confirmation names the reward. Pick another line to change the selection. Use **Confirm path** or Enter to commit, or close the dialogue to leave undecided. Ordinary questions and training still take one reply. The server owns all dialogue outcomes and rewards.

The panel measures each clue, question, correction and answer before placing the next one. Replies can wrap, with route rewards in a separate column. The panel scales to the available height and uses the portrait layout on near-square tablets.

## Chrome walkthrough

Playwright ran on an isolated Web export on port 19767. Each run used a fresh temporary copy of a synthetic save positioned beside the named NPC. No player save was touched. These were browser viewports with touch emulation where indicated.

- At 1280 × 720, Alden spoke with [Ferryman Ivo](ivo-talk.webp). Reply 2 produced [a retry with the wrong option removed](ivo-second.webp). Reply 1 answered the question. Reply 2 then trained [Broad arc](ivo-lesson.webp). The server confirmed the lesson.
- At 740 × 1120, Kest spoke with Scout Yara. Tapping [path 1](yara-chosen.webp) and then [path 2](yara-other.webp) left the quest undecided after both taps. Resizing to [840 × 1020](yara-tablet.webp) preserved the preview. Tapping Confirm completed the pledge and [awarded Dewheart](yara-done.webp).
- On a separate copy of the same quest, pressing 2, then 1, then Enter awarded Sunfibre instead.

## Checks

Run from the repository root.

```sh
GOMAXPROCS=2 FIELD_PORT=19767 bash scripts/expedition.command build
godot --headless --path client/tmp/expedition-19767/game --script "$PWD/scripts/field_dialogue_test.gd"
(cd server/cmd/mill_preview && GOMAXPROCS=2 go test -count=1 -run '^Test(Residents|ChronicleChoices|FellowshipRoutes)$')
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

Godot 4.7.2 passed the checks for wrapping, control bounds, changing and abandoning a path, repeated confirmation, combat interruption, direct replies, lessons and farewell. The client passed 880 tests. The Web export and Vite build passed with the existing bundle-size warning.

The Go resident, chronicle choice and fellowship route tests passed in 21.243 seconds.

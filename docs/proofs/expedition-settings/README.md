# Settings and action keys

Press F9 or choose Settings in Adventures. Tap a gold arrow to step backward or forward, or select the row to advance. You can preview changes across both tabs. **Save & return** stores them for all adventures. **Cancel** and closing the panel with Escape, F8 or F9 discard unsaved changes. With no changes, the exit reads **Back**.

**Reset settings** affects the displayed graphics, input, map and audio options. It preserves custom action keys and map-only filters. **Reset keys** restores the number row without changing the other settings. Both resets can be canceled.

## Chrome verification

The matched frames use the same disposable party encounter and the same Web build assets. The browser was resized with Settings open. Portrait used emulated touch input. A physical tablet was not tested.

| View | Before | After |
| --- | --- | --- |
| 1280 × 720 | [Desktop](desk-prefs-tKxwlu.webp) | [Desktop](desk-prefs-UVX7AZ.webp) |
| 740 × 1120 | [Portrait](tablet-prefs-tKxwlu.webp) | [Portrait](tablet-prefs-UVX7AZ.webp) |

The automated run used a separate disposable camp save. It assigned Q, reset the main page, moved the map background back from 75% to 50%, wrapped detail from Full to 70% and checked the server's saved values. Escape discarded a music mute. In portrait, Reset keys kept 70% detail and the newly selected 75% map background. A deliberately invalid save response left the player free to cancel by touch. Reopening and saving again returned exactly the previous settings.

![Failed save at Full detail and recovery to 70% after Cancel](recovery-VN2czs.webp)

## Repeat

Use a local Godot Web release export with its field binary under client/tmp/expedition-19812. The test binds a fresh loopback port and creates a temporary save and Chrome profile under client/tmp. The Go test fixture generates only the new save.

```sh
node client/e2e/expedition-party.mjs 19812 --settings
cd client
npx prettier --check --ignore-path .gitignore e2e/expedition-{party,settings}.mjs
npm test -- --maxWorkers=2
npm run build
```

The browser checks, formatting and all 880 client tests passed. The Godot Web export and client production build succeeded. Vite reported the existing large chunk advisory.

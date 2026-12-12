# Action keys

Open **Settings → Action keys**. Select an action by its artwork or with the arrow keys. The highlighted key is its current assignment. Press or tap any key in the grid. A **Free** key is available. A key labeled with an action exchanges the two bindings. **Undo** reverses the last assignment and keeps earlier edits. **Reset keys** returns all nine slots to their defaults and clears Undo. Save or cancel the preview as usual.

Previously the key palette showed only letters and numbers. Reassigning an occupied key could move another power without a visible indication of which action would change. Each tile now names its owner and both the selected action and current key have a gold border. The palette uses three columns in portrait. Before founding a company the labels fall back to slot numbers.

| Chrome | Before | After |
| --- | --- | --- |
| 1280 × 720 with Q assigned | [Desktop](party-orders-VN2czs-custom-key.webp) | [Desktop](party-orders-j9iV69-custom-key.webp) |
| 740 × 1120 after resetting | [Portrait](party-orders-VN2czs-key-reset.webp) | [Portrait](party-orders-j9iV69-key-reset.webp) |

## Observed checks

- Chrome assigned Q to Crescent, moved to Bulwark with the right arrow and pressed Q to [swap](party-orders-j9iV69-keyboard-swap.webp). [Undo](party-orders-j9iV69-keyboard-undo.webp) restored Q to Crescent and 2 to Bulwark. The save response confirmed both assignments.
- In portrait, after resetting the keys, emulated touch selected Wildfire then the occupied key 1. [Wildfire moved to 1 and Crescent to 3](party-orders-j9iV69-touch-swap.webp). The server confirmed both values. No physical tablet or screen reader test.
- [Godot Metal at 1280 × 720](native-Na2BMB.webp) used a temporary copy of the level-six camp fixture. Right arrow selected Bulwark. Pressing 1 changed the HUD map to `213456789`. Undo returned `123456789`. Q produced `1Q3456789` and Escape discarded that preview.
- The isolated control check alternated landscape and portrait with Glasshouse Tide in every slot. It initially caught overlapping rows after rotation. The revised layout resets wrapped text before measuring. The same check passed for the final layout.

## Repeat

```sh
GOMAXPROCS=2 FIELD_PORT=19821 bash scripts/expedition.command build
godot --headless --path client/tmp/expedition-19821/game --script "$PWD/scripts/field_action_keys_test.gd"
node client/e2e/expedition-party.mjs 19821 --settings
cd client
npx prettier --check e2e/expedition-settings.mjs
npm test -- --maxWorkers=2
npm run build
```

Both Godot stages used 4.7.2. The Web release, Chrome checks, native Metal flow, headless check, formatting and 880 client tests passed. Vite built with its existing chunk size advisory. Temporary exports and Chrome profiles were retired after capture.

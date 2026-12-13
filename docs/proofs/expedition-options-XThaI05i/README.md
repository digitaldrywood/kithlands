# Keep the player’s settings through a failed load

Open Settings with F9 or from Adventures. If the game cannot read the shared settings, use **Back** to keep playing or **Retry load** to read again. Editing unlocks once the saved choices arrive. A successful read of an empty object is valid for a new player.

## Chrome

The test uses a disposable camp and a fresh Chrome profile. A truncated preferences file triggers a real HTTP 503. The test checks the file is unchanged, then repairs it with 37% music, hidden party markers and two swapped action keys before the player retries.

1. [Desktop after the failed read](load-failed.webp). Back returns to camp.
2. [Set the map background to 25%](queued-map.webp). No preferences request goes out while the original choices are unknown.
3. [Reopen on simulated touch](retry.webp). Tap the disabled detail row, then Retry load. The first request reads the profile. The second sends only the new opacity.
4. [Music returns to 37%](loaded.webp). The server confirms the key swap, party visibility and map change after a full save. Detail stays at Full.

The ordinary settings test also exercises [touch key swapping](touch-swap.webp), a [failed save](failed-save.webp) after a successful read, and [Cancel returning to 70% detail](restored.webp). The browser test uses emulated touch on Mac.

## Metal

[Open settings](preferences.webp), [preview reduced motion](motion-preview.webp), then press Escape. The tour compares every value to its original state before reopening. Apply the same edit, save and [check the reopened menu](motion-saved.webp). The test uses an isolated QA save. The [packaged app](packaged.webp) passed the same sequence after creating a founder.

## Disk recovery

A Go test attempts to read and update truncated JSON, a null document and a null field. The server rejects both requests, preserves the original bytes, then accepts a repaired file without a restart. This protects a failed initial read. It does not repair a damaged file or synchronize external changes after a successful load.

## Repeat from the repository root

```sh
make test
(cd server && go test ./cmd/mill_preview -run 'Test(PresentationPreferences|PreferencesRetryAfterUnreadableFile)$' -count=1)
(cd client && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20155 scripts/expedition.command build
node client/e2e/expedition-party.mjs 20155 --headless --settings-recovery
node client/e2e/expedition-party.mjs 20155 --headless --settings
FIELD_SETTINGS=1 FIELD_PROOF="$(mktemp -d)/native" FIELD_PORT=20156 scripts/expedition.command mac
FIELD_PORT=20157 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20157/Kithlands.app
FIELD_FOUNDER=1 FIELD_SETTINGS=1 FIELD_PROOF="$(mktemp -d)/release" client/tmp/expedition-20157/Kithlands.app/Contents/MacOS/Kithlands
bash scripts/expedition_browser.sh 20155
```

The Go suite passed across 22 tested packages, including mill_preview in 496.468 seconds. All 880 client tests passed. The client build passed with its existing Vite chunk warning.

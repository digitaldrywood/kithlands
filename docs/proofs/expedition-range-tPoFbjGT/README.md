# Ranged handoff · December 13

User request on `codex/old-mill-3d` following d6fa4626. No issue number.

[Portrait comparison](party.webp) shows Brin with the old camera on the
left, then Brin and Alden with the revised camera. The old view loses the
boss beyond the left edge. The new view shares the frame between the
controlled hero and target. [Desktop](desktop.webp) shows the same switches.
These are separate live runs, so movement and distance vary.

[Native angles](angles.webp) cover four rotations at 4.0 and 6.2 m on an
840×1020 viewport. Both actors' torsos stayed inside the tested margins.
[Close zoom](close.webp) checks 3.12 m with Alden starting at (248.4, −104)
in a disposable fixture. Switching after a fixed delay proved unreliable
during loading, so the regression test waits for distance. A third character
can still cross the edge, and foreground actors can overlap at some angles.
Reduced motion skips the new camera movement.

```sh
FIELD_PORT=20308 scripts/expedition.command build
bash scripts/expedition_browser.sh 20308
node client/e2e/expedition-party-battle.mjs 20308 --hybrids --headless --touch
node client/e2e/expedition-party-battle.mjs 20308 --hybrids --headless
FIELD_PORT=20309 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20309/Kithlands.app
```

To repeat the native check, set pkg to the browser package directory. The
local run used the identical camera code in the 20307 staging tree.

```sh
out=$(mktemp -d "$PWD/client/tmp/ranged-XXXXXXXX")
cp "$pkg/hybrids.json" "$out/party.json"
client/tmp/expedition-20308/field -field -drill -port 20319 -shared "$PWD/shared" -save "$out/party.json" &
host=$!
FIELD_PORT=20319 STUDIO_OUT="$out" godot --resolution 840x1020 --max-fps 60 --path client/tmp/expedition-20308/game --script "$PWD/scripts/field_ranged_camera.gd"
kill "$host"
```

Repeat with `EARLY_HANDOFF=1` for the shorter exchange.

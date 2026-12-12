#!/bin/bash
# Called from expedition.command after mesh staging and native imports.
set -euo pipefail
out=$1
app="$out/Kithlands.app"
preset="$out/game/export_presets.cfg"
cat > "$out/game/desktop.options" <<'CONFIG'
[preset.0.options]
application/bundle_identifier="com.digitaldrywood.kithlands"
application/icon="res://icons/compass.svg"
application/short_version="0.1.0"
application/version="1"
codesign/codesign=0
notarization/notarization=0
CONFIG
sed -i '' -e 's/name="Web"/name="macOS"/' -e 's/platform="Web"/platform="macOS"/' \
  -e '/^\[preset.0.options\]/,$d' "$preset"
cat "$out/game/desktop.options" >> "$preset"
godot --headless --path "$out/game" --export-release macOS "$app"
bin="$app/Contents/MacOS"
resources="$app/Contents/Resources"
cp godot/type/OFL.txt "$resources/Cinzel-OFL.txt"
test -s "$resources/Kithlands.pck"
test -x "$bin/Kithlands"
mv "$resources/Kithlands.pck" "$resources/KithlandsRenderer.pck"
lipo -thin "$(uname -m)" "$bin/Kithlands" -output "$bin/KithlandsRenderer"
(cd server && go build -trimpath -ldflags '-s -w -X main.desktopBuild=yes' -o "$out/launcher" ./cmd/mill_preview)
mv "$out/launcher" "$bin/Kithlands"
# The local server consumes the JSON definitions, including layouts, but
# the older Phaser dungeon artwork has no consumers in the expedition.
rsync -a --include='*/' --include='*.json' --exclude='*' shared/ "$resources/shared/"
codesign --force --sign - "$bin/KithlandsRenderer"
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
du -sh "$app"

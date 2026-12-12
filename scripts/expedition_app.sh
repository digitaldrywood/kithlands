#!/bin/bash
# Called from expedition.command after mesh staging and native imports.
set -euo pipefail
identity="${KITHLANDS_DEVELOPER_ID-}"
if [[ "${KITHLANDS_DEVELOPER_ID+x}" && "$identity" != "Developer ID Application: "?* ]]; then
  echo 'Set KITHLANDS_DEVELOPER_ID to the full Developer ID Application certificate name or unset it for local play.' >&2
  exit 2
fi

sign_bundle() {
  local bundle=$1 renderer="$1/Contents/MacOS/KithlandsRenderer"
  local options=(--force --sign -)
  if [[ -n "$identity" ]]; then
    options=(--force --timestamp --options runtime --sign "$identity")
  fi

  # Sign inside out. No --deep on signing and no relaxed entitlements.
  /usr/bin/codesign "${options[@]}" "$renderer"
  /usr/bin/codesign "${options[@]}" "$bundle"
  /usr/bin/codesign --verify --deep --strict "$bundle"
  if [[ -z "$identity" ]]; then
    echo 'Local ad hoc signature verified. This app is for local play only.'
    return
  fi

  # Refuse a locally issued namesake. Both binaries need Apple Developer
  # ID Application signatures before archiving for an external notary.
  local requirement='anchor apple generic and certificate 1[field.1.2.840.113635.100.6.2.6] exists and certificate leaf[field.1.2.840.113635.100.6.1.13] exists'
  /usr/bin/codesign --verify --strict -R="$requirement" "$renderer"
  /usr/bin/codesign --verify --strict -R="$requirement" "$bundle"
  local staging
  staging=$(mktemp -d "$out/notary-XXXXXXXX")
  /usr/bin/ditto -c -k --keepParent "$bundle" "$staging/Kithlands.zip"
  /usr/bin/unzip -tq "$staging/Kithlands.zip"
  echo "Prepared $staging/Kithlands.zip for notarization. No submission was made."
  echo 'Follow docs/EXPEDITION_SIGNING.md before distribution.'
}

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
sign_bundle "$app"
du -sh "$app"

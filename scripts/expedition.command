#!/bin/bash
# Run the new field independently of the original Old Mill and Phaser clients.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin"
tools=${KITHLANDS_TOOLS-"$HOME/Library/Application Support/Kithlands/Tools/current"}
if [[ -n "$tools" && -x "$tools/bin/godot" ]]; then
  export PATH="$tools/bin:$PATH"
fi
mode=${1:-mac}
if [[ $# -gt 0 ]]; then shift; fi
case "$mode" in
  mac|web|build|app) ;;
  *) echo "Usage: $0 [mac|web|build|app] [Godot options]" >&2; exit 2 ;;
esac
if [[ "$mode" == app && "$(uname -s)" != Darwin ]]; then
  echo "Building the local Mac application requires macOS." >&2
  exit 1
fi
port=18772
if [[ "$mode" == app ]]; then port=18768; fi
slot=founders
if [[ "$mode" == mac ]]; then port=18769; slot=founders-mac; fi
export FIELD_PORT=${FIELD_PORT:-$port}
if [[ ! "$FIELD_PORT" =~ ^[1-9][0-9]{3,4}$ ]] || (( FIELD_PORT > 65535 )); then exit 2; fi
if [[ "$FIELD_PORT" == 18767 ]]; then echo "Reserved for the Old Mill." >&2; exit 1; fi
out="$PWD/client/tmp/expedition-$FIELD_PORT"
managed=0
if [[ "$mode" == build && ( ! -e "$out" || -f "$out/.expedition-build" ) ]]; then managed=1; fi
if [[ "$mode" == app && "${FIELD_TEMP_APP:-0}" == 1 && ! -e "$out" && -z "${KITHLANDS_DEVELOPER_ID:-}" ]]; then managed=1; fi
python3 scripts/expedition_storage.py prepare "$FIELD_PORT"
destination=$out
if [[ "$mode" == app ]]; then
  mkdir -p "$destination"
  app_stage=$(mktemp -d "$destination/expedition-stage-XXXXXXXX")
  trap 'rm -rf -- "$app_stage"' EXIT
  out=$app_stage
else
  mkdir -p "$out/web"
fi
mkdir -p "$out/game"
save="${FIELD_SAVE:-$HOME/Library/Application Support/Kithlands/$slot.json}"
legacy="$HOME/Library/Application Support/Kithlands/old-mill.json"
tour=profile
qa_save_dir=""
cleanup_qa_save() {
  if [[ -n "$qa_save_dir" && "$qa_save_dir" == "$PWD/client/tmp/qa-save-"???????? ]]; then
    rm -rf -- "$qa_save_dir"
  fi
}
motion_study=0
if [[ "${FIELD_JUMP_STUDY:-}" == 1 || "${FIELD_STRIDE_STUDY:-}" == 1 ]]; then motion_study=1; fi
if [[ "$mode" == mac && "$motion_study" == 1 ]]; then
  if [[ "${FIELD_DEATH:-}" == 1 || -n "${FIELD_SCENARIO:-}" || -n "${FIELD_PROOF:-}" ]]; then
    echo "The native motion study needs empty QA slots and its own profile." >&2
    exit 2
  fi
  FIELD_PROFILE=1
  export FIELD_JUMP_ROSTER="$PWD/shared/field_roster.json"
  if [[ -z "${PROFILE_OUT:-}" ]]; then
    PROFILE_OUT="$(mktemp -d "$PWD/client/tmp/field-jumps-XXXXXXXX")/native"
    export PROFILE_OUT
  fi
  echo "Motion study capture prefix: $PROFILE_OUT"
fi
if [[ "${FIELD_DEATH:-}" == 1 ]]; then
  if [[ "$mode" == app ]]; then echo "Use mac or web for the death study." >&2; exit 2; fi
  FIELD_PROFILE=1
  tour=death_study
  if [[ "$mode" == mac && -z "${PROFILE_OUT:-}" ]]; then
    PROFILE_OUT="$(mktemp -d "$PWD/client/tmp/field-death-XXXXXXXX")/death"
    export PROFILE_OUT
    echo "Death study capture prefix: $PROFILE_OUT"
  fi
fi
if [[ -n "${FIELD_PROFILE:-}" && -n "${FIELD_PROOF:-}" ]]; then
  echo "Run the timing profile separately from the visual proof tour." >&2
  exit 2
fi
qa="${FIELD_PROFILE:-}${FIELD_PROOF:-}"
if [[ "$mode" == app || "$mode" == build ]]; then
  save=""
elif [[ "$mode" == mac && -n "$qa" ]]; then
  qa_save_dir=$(mktemp -d "$PWD/client/tmp/qa-save-XXXXXXXX")
  trap cleanup_qa_save EXIT
  save="$qa_save_dir/qa.json"
  if [[ -n "${FIELD_SCENARIO:-}" ]]; then
    cp "$FIELD_SCENARIO" "$save"
  fi
elif [[ -n "$qa" ]]; then
  save=$(mktemp -d)/qa.json
  if [[ -n "${FIELD_SCENARIO:-}" ]]; then
    cp "$FIELD_SCENARIO" "$save"
  fi
elif [[ "$save" == "$legacy" || "$save" -ef "$legacy" ]]; then
  echo "Choose a separate expedition save." >&2
  exit 1
else
  mkdir -p "$(dirname "$save")"
fi
# Isolate import cache, main scene, QA recordings and HTTP root per instance.
rsync -a --delete --exclude=.godot/ godot/ "$out/game/"
sed -i '' 's@res://mill.tscn@res://expedition.tscn@;s/Kithlands • The Old Mill/Kithlands • Expedition/' "$out/game/project.godot"
if [[ "$mode" != app ]]; then (cd server && go build -o "$out/field" ./cmd/mill_preview); fi
python3 scripts/expedition_mesh.py "$out/game" "$mode"
if [[ -n "${FIELD_PROFILE:-}" ]]; then
  cp "scripts/field_$tour.gd" "$out/game/field_profile.gd"
  if revision=$(git rev-parse --verify HEAD 2>/dev/null); then
    if [[ -n "$(git status --porcelain -- godot shared server scripts client/e2e)" ]]; then
      revision="$revision-dirty"
    fi
    printf '\n[kithlands]\nbenchmark_revision="%s"\n' "$revision" >> "$out/game/project.godot"
  fi
  sed -i '' '/func _ready() -> void:/a\
	add_child(preload("res://field_profile.gd").new())
' "$out/game/expedition.gd"
fi
if [[ "$mode" != mac && "$mode" != app ]]; then
  # Keep shadow casting. In WebGL the full surface can draw its own depth
  # pass, saving a second position and index buffer per imported mesh.
  sed -i '' 's@meshes/create_shadow_meshes=true@meshes/create_shadow_meshes=false@' "$out/game/assets/"*.glb.import
  # WebP discards RGB wherever the caustic mask has zero alpha. Those
  # channels hold independent rock fractures, stone and dune data. Basis
  # retains the detail at comparable size (scripts/field_codec_probe.py).
  sed -i '' -e 's@compress/mode=0@compress/mode=4@' -e 's@compress/lossy_quality=.*@compress/lossy_quality=0.92@' "$out/game/surfaces/geology.png.import"
  for surface in sward swell cleft pelt; do
    sed -i '' -e 's@compress/mode=0@compress/mode=4@' -e 's@compress/uastc_level=0@compress/uastc_level=3@' -e 's@compress/lossy_quality=.*@compress/lossy_quality=0.92@' "$out/game/surfaces/$surface.png.import"
  done
  for surface in oak moraine; do
    sed -i '' -e 's@compress/mode=0@compress/mode=1@' -e 's@compress/lossy_quality=.*@compress/lossy_quality=0.92@' "$out/game/surfaces/$surface.png.import"
  done
fi
if [[ "$mode" == app ]]; then
  sed -i '' 's/^config\/name=.*/config\/name="Kithlands"/' "$out/game/project.godot"
  # Shader globals follow rendering, so appending this key would define a malformed global.
  sed -i '' '/^\[rendering\]$/a\
textures/vram_compression/import_etc2_astc=true
' "$out/game/project.godot"

fi
godot --headless --path "$out/game" --import
if [[ "$mode" == mac || "$mode" == app ]]; then
  # Load just the current homeland's two interiors. Keep the combined
  # source GLBs out of the app and the split scenes out of web builds.
  godot --headless --path "$out/game" --script "$PWD/scripts/world_export.gd" -- --native-houses 2>&1 | LC_ALL=C awk -f scripts/expedition_qa.awk
  sed -i '' 's@exclude_filter="@exclude_filter="assets/heritage_houses.glb,assets/council_halls.glb,@' "$out/game/export_presets.cfg"
elif [[ "${FIELD_PACKS:-1}" == 1 ]]; then
  godot --headless --path "$out/game" --script "$PWD/scripts/field_tailor_export.gd" 2>&1 | LC_ALL=C awk -f scripts/expedition_qa.awk
  sed -i '' 's@assets/wardrobe.glb@assets/tailor_body.scn@;s@assets/career_mantles.glb@assets/tailor_caps.scn@' "$out/game/field_costume.gd"
  sed -i '' 's@assets/civic.glb@assets/tailor_civic.scn@' "$out/game/region_residents.gd"
  sed -i '' 's@exclude_filter="@exclude_filter="assets/wardrobe.glb,assets/career_mantles.glb,assets/civic.glb,@' "$out/game/export_presets.cfg"
fi
godot --headless --path "$out/game" --script "$PWD/scripts/terrain_export.gd"
sed -i '' 's@assets/region_ground.glb@assets/valley_tiles.scn@' "$out/game/region.gd"
# Godot 4.7 may exit successfully even when a nested preload failed.
# Check the staged entry point before launching a server or signing an app.
for script in expedition region frontier wilderness; do
  godot --headless --path "$out/game" --check-only --script "res://$script.gd"
done 2>&1 | tee "$destination/compile.log"
if ! awk '/^(SCRIPT ERROR|ERROR):/ { exit 1 }' "$destination/compile.log"; then
  echo "Expedition script check failed. See $destination/compile.log" >&2
  exit 1
fi
# Only touch the staged imports. The archive hashes below must cover the
# final scene bytes, including any streamed character models.
if [[ "$mode" != mac && "${FIELD_COMPACT:-1}" == 1 ]]; then
  scene_args=("$out/game")
  if [[ "$mode" != app && "${FIELD_PACKS:-1}" == 1 ]]; then
    scene_args+=(shared/field_origins.json)
  fi
  python3 scripts/expedition_scenes.py "${scene_args[@]}"
  printf '\n[compression]\nformats/zstd/compression_level=19\n' >> "$out/game/project.godot"
fi
if [[ "$mode" == app ]]; then
  bash scripts/expedition_app.sh "$out" "$destination"
  if [[ "$managed" == 1 ]]; then
    rm -rf -- "$app_stage"
    trap - EXIT
    python3 scripts/expedition_storage.py stamp-app "$FIELD_PORT"
  fi
  exit 0
fi
args=(-field -shared "$PWD/shared" -port "$FIELD_PORT" -save "$save")
# QA tours may opt into the same blank creation flow as an ordinary launch.
if [[ -z "$qa" || ( -z "${FIELD_PROFILE:-}" && -n "${FIELD_FOUNDER:-}" ) || ( "$mode" == mac && "$motion_study" == 1 ) ]]; then args+=(-create); fi
if [[ "$mode" != mac ]]; then
  if [[ -f "$out/web/arrival.bin" && -f "$out/web/index.html" && ! -L "$out/web/arrival.bin" ]]; then
    previous=$(shasum -a 256 "$out/web/arrival.bin" | cut -d' ' -f1)
    if rg -Fq "const shaderSeed = '$previous';" "$out/web/index.html"; then
      rm "$out/web/arrival.bin"
    fi
  fi
  cp scripts/expedition.html "$out/game/expedition.html"
  if [[ "${FIELD_PACKS:-1}" == 1 ]]; then
    world_args=("$out")
    if [[ "${FIELD_COMPACT:-1}" == 1 ]]; then world_args+=(--compact); fi
    TZ=UTC godot --headless --path "$out/game" --script "$PWD/scripts/world_export.gd" -- "${world_args[@]}"
    if [[ "${FIELD_COMPACT:-1}" == 1 ]]; then
      python3 scripts/expedition_homelands.py "$out/game"
    fi
    sed -i '' 's@include_filter=""@include_filter="world_index.json"@;s@exclude_filter="@exclude_filter="audio/pursuit.ogg,audio/crown.ogg,audio/saltglass.ogg,audio/basalt.ogg,audio/lamplighter.ogg,audio/longland.ogg,audio/watchfires.ogg,assets/region_origins.glb,assets/frontier_salvage.glb,assets/council_halls.glb,assets/heritage_houses.glb,assets/sunwash.glb,assets/tollkeeper.glb,assets/lockjaw.glb,assets/crownwater.glb,@' "$out/game/export_presets.cfg"
    python3 scripts/expedition_heroes.py "$out" shared/field_origins.json
  fi
  if [[ -n "${FIELD_PROFILE:-}" ]]; then
    sed -i '' 's@<head>@<head><meta name="kithlands-run" content="'"$tour"'">@' "$out/game/expedition.html"
  fi
  cp godot/type/OFL.txt "$out/web/Cinzel-OFL.txt"
  cp godot/icons/compass.svg "$out/web/compass.svg"
  printf '\nhtml/custom_html_shell="res://expedition.html"\n' >> "$out/game/export_presets.cfg"
  godot --headless --path "$out/game" --export-release Web "$out/web/index.html"
  if [[ "${FIELD_GL_REUSE:-1}" == 1 ]]; then
    python3 scripts/expedition_webgl.py "$out/web/index.js"
  fi
  # Keep the original bytes available for clients making range requests.
  for asset in "$out/web/index.wasm" "$out/web/index.pck" "$out/web/index.js"; do
    gzip -nc "$asset" > "$asset.gz.tmp"
    mv "$asset.gz.tmp" "$asset.gz"
    rm -f "$asset.br"
    if command -v brotli >/dev/null && bash scripts/expedition_brotli.sh "$asset" > "$asset.br.tmp"; then
      if (( $(wc -c < "$asset.br.tmp") < $(wc -c < "$asset.gz") )); then
        mv "$asset.br.tmp" "$asset.br"
      fi
    fi
    rm -f "$asset.br.tmp"
  done
  if [[ "${FIELD_SHADER_SEED:-0}" == 1 ]]; then
    node client/e2e/expedition-shader-seed.mjs "$FIELD_PORT"
  fi
  if [[ "$mode" == build ]]; then
    if [[ "$managed" == 1 ]]; then python3 scripts/expedition_storage.py stamp "$FIELD_PORT"; fi
    exit 0
  fi
  exec "$out/field" "${args[@]}" -web "$out/web"
fi
# A process may still be reading a save when a fixed delay expires.
# QA gets a private OS-assigned port even if another checkout uses FIELD_PORT.
if [[ -n "$qa" ]]; then args+=(-port 0); fi
ready=$(mktemp)
"$out/field" "${args[@]}" -report-port >"$ready" &
pid=$!
cleanup_field() {
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  rm -f "$ready"
  cleanup_qa_save
}
trap cleanup_field EXIT
for ((i=0; i<600; i++)); do
  if [[ -s "$ready" ]]; then break; fi
  if ! kill -0 "$pid" 2>/dev/null; then echo "Expedition server exited before launch." >&2; exit 1; fi
  sleep .05
done
if ! read -r FIELD_PORT <"$ready" || [[ ! "$FIELD_PORT" =~ ^[0-9]{1,5}$ ]]; then
  echo "Expedition server did not report a port." >&2
  exit 1
fi
kill -0 "$pid"
if [[ "$(uname -s)" == Darwin && "${FIELD_QUALITY:-high}" == high ]]; then
  if [[ -n "${FIELD_PROFILE:-}" && ( "${FIELD_BENCHMARK:-}" == 1 || "$motion_study" == 1 ) ]]; then
    case " $* " in
      *" --display-driver "*|*" --headless "*|*" --embedded "*|*" --position "*|*" --screen "*|*" --fullscreen "*|*" --windowed "*) ;;
      *) set -- --embedded --debug --display-driver embedded "$@" ;;
    esac
    if [[ " $* " == *" --embedded "* && " $* " != *" --wid "* && " $* " != *" --editor-pid "* && "$(godot --version)" == 4.8.* ]]; then
      set -- --editor-pid "$$" --wid 1 "$@"
    fi
  fi
  set -- --rendering-method forward_plus --rendering-driver metal "$@"
fi
if [[ -n "$qa" ]]; then
  # Godot can return success after script errors or leaked resources. Keep
  # pipefail active so a failing native process also fails the QA command.
  godot --path "$out/game" "$@" 2>&1 | LC_ALL=C awk -f scripts/expedition_qa.awk
else
  godot --path "$out/game" "$@"
fi

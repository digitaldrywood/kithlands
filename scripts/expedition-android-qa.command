#!/bin/bash
# Local ARM64 Android debug export. Only boot a fresh disposable emulator.
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
mode="${1:-build}"
renderer="${QA_RENDERER:-gl_compatibility}"
case "$renderer" in
  gl_compatibility|mobile) ;;
  *) echo 'QA_RENDERER must be gl_compatibility or mobile' >&2; exit 2 ;;
esac
if [[ $# -gt 1 || ( "$mode" != build && "$mode" != play && "$mode" != check-editor ) ]]; then
  echo 'Usage: scripts/expedition-android-qa.command [build|play|check-editor]' >&2
  exit 2
fi
# Keep the bundle intact. A loose executable named app/godot or a link to
# the editor is not a signed application bundle and must never be staged.
toolchain=${KITHLANDS_TOOLS-"$HOME/Library/Application Support/Kithlands/Tools/current"}
app="${GODOT_APP:-/Applications/Godot.app}"
if [[ -z "${GODOT_APP:-}" && -n "$toolchain" && -d "$toolchain/Godot.app" ]]; then
  app="$toolchain/Godot.app"
fi
verify_editor() {
  local bundle=$1 executable="$1/Contents/MacOS/Godot"
  local requirement='identifier "org.godotengine.godot" and anchor apple generic and certificate leaf[subject.OU] = "6K46PWY5DM"'
  if [[ ! -d "$bundle" || -L "$bundle" || ! -f "$executable" || -L "$executable" || ! -x "$executable" ]] ||
     ! /usr/bin/codesign --verify --strict --deep -R="$requirement" "$bundle" ||
     ! /usr/sbin/spctl --assess --type execute "$bundle"; then
    echo "Expected a complete, signed, Gatekeeper-accepted official Godot.app at $bundle" >&2
    exit 1
  fi
}
stage_editor() {
  local target=$1
  cp -cR "$app" "$target/Godot.app"
  verify_editor "$target/Godot.app"
  # Godot's self-contained mode reads this beside the app on macOS.
  touch "$target/_sc_"
}
remove_work() {
  python3 -c 'import shutil,sys; shutil.rmtree(sys.argv[1])' "$work"
}
umask 077
verify_editor "$app"
version=$("$app/Contents/MacOS/Godot" --version)
case "$version" in
  4.8.stable.*)
    release=4.8
    settings=4.8
    revision=36.1.0
    sha=b8469c093e25fab3b78c8e3e12474cd962550116ba363eac7bb83adc9c730c78
    ;;
  4.7.2.stable.*)
    release=4.7.2
    settings=4.7
    revision=36.0.0
    sha=f298490b8d44d934be425a5a65a51bf15f422428b229a06a6e11d9ffea248011
    ;;
  *)
    echo 'Use Godot 4.8 or 4.7.2 stable' >&2
    exit 1
    ;;
esac
if [[ "$mode" == check-editor ]]; then
  work=$(mktemp -d /private/tmp/kithlands-android.XXXXXXXX)
  trap remove_work EXIT
  stage_editor "$work"
  echo 'The installed editor and private copy passed signature and Gatekeeper checks.'
  exit 0
fi
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Android/Sdk}"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
: "${JAVA_HOME:?Point JAVA_HOME at an OpenJDK 17 home}"
: "${GODOT_TPZ:?Point GODOT_TPZ at the official Godot $release .tpz file}"
sdk="$ANDROID_HOME"
adb="$sdk/platform-tools/adb"
tools="$sdk/build-tools/$revision"
if [[ ! -d "$tools" ]]; then
  echo "Godot $release requires Android SDK Build Tools $revision in $sdk/build-tools" >&2
  exit 1
fi
if [[ "$release" == 4.8 && ! -d "$sdk/cmdline-tools/latest" ]]; then
  echo "Godot $release requires Android SDK Command-line Tools in $sdk/cmdline-tools/latest" >&2
  exit 1
fi
signer="$tools/apksigner"
for tool in "$app/Contents/MacOS/Godot" "$JAVA_HOME/bin/keytool" "$signer" "$tools/zipalign" "$tools/aapt2" "$adb"; do
  if [[ ! -x "$tool" ]]; then echo "Missing $tool" >&2; exit 1; fi
done
if [[ "$mode" == play && ! -d "$sdk/system-images/android-36/default/arm64-v8a" ]]; then
  echo 'Install the API 36 default arm64-v8a emulator image first' >&2
  exit 1
fi
# Verify the official non-Mono archive before extracting its template.
if [[ $(shasum -a 256 "$GODOT_TPZ" | cut -d' ' -f1) != "$sha" ]]; then
  echo "Expected the $release stable export templates archive" >&2; exit 1
fi
mkdir -p client/tmp
out="$(mktemp -d "$root/client/tmp/expedition-android-XXXXXXXX")"
echo "QA output $out"
printf '%s\n' "$renderer" > "$out/renderer.txt"
(cd server && go build -o "$out/field" ./cmd/mill_preview)
mkdir "$out/shared"
rsync -a --include='*/' --include='*.json' --exclude='*' shared/ "$out/shared/"
if [[ "$mode" == play ]]; then
  if [[ "${QA_AFTERSHOCK:-0}" == 1 ]]; then
    [[ "${QA_PARTY:-0}" != 1 ]] || { echo 'Select only one QA party.' >&2; exit 1; }
    (cd server && FIELD_RECKONING_SAVE="$out/qa.json" go test -count=1 ./cmd/mill_preview -run '^TestReckoningDrillSave$')
    [[ -s "$out/qa.json" ]] || { echo 'Missing guardian fight.' >&2; exit 1; }
    echo 'Starting at the first guardian warning.'
  elif [[ "${QA_PARTY:-0}" == 1 ]]; then
    # The fixture publishes only to a fresh path and validates it by reloading.
    (cd server && KITHLANDS_PARTY_FIXTURE="$out/qa.json" go test -count=1 ./cmd/mill_preview -run '^TestPartyFixture$')
    [[ -s "$out/qa.json" ]] || { echo 'Party fixture was not created.' >&2; exit 1; }
    echo 'Starting a level-six QA party in Kingfisher Vale.'
  fi
fi
# Use a canonical, private path outside the checkout. Keep the debug key,
# keystore and temporary editor settings out of the project and its exports.
work=$(mktemp -d /private/tmp/kithlands-android.XXXXXXXX)
host="" emulator="" started=""
cleanup() {
  trap - EXIT INT TERM
  if [[ -n "$emulator" ]]; then kill "$emulator" 2>/dev/null || true; wait "$emulator" || true; fi
  if [[ -n "$host" ]]; then kill "$host" 2>/dev/null || true; wait "$host" 2>/dev/null || true; fi
  if [[ -n "$started" ]]; then "$adb" kill-server || true; fi
  remove_work
}
trap cleanup EXIT
trap 'exit 130' INT TERM
export HOME="$work/home" ANDROID_USER_HOME="$work/home/.android"
export ANDROID_EMULATOR_HOME="$ANDROID_USER_HOME" ANDROID_AVD_HOME="$work/avd"
export PATH="$JAVA_HOME/bin:$sdk/platform-tools:$PATH"
unset ADB_VENDOR_KEYS ANDROID_SERIAL
export ADB_MDNS_AUTO_CONNECT=0 ADB_MDNS=0
# Private ADB daemon and loopback host. Fail before use if any port is taken.
read -r port ANDROID_ADB_SERVER_PORT console < <(python3 - <<'PY'
import socket
from contextlib import ExitStack
with ExitStack() as stack:
    def reserve(port=0):
        sock = stack.enter_context(socket.socket())
        sock.bind(("127.0.0.1", port))
        return sock.getsockname()[1]
    for even in range(5584, 5553, -2):
        try:
            reserve(even)
            reserve(even+1)
        except OSError:
            continue
        print(reserve(), reserve(), even)
        break
PY
)
export ANDROID_ADB_SERVER_PORT
export ADB_SERVER_SOCKET="tcp:localhost:$ANDROID_ADB_SERVER_PORT"
serial="emulator-$console"
mkdir -p "$ANDROID_USER_HOME" "$work/editor_data" "$work/expedition-android/game"
stage_editor "$work"
godot="$work/Godot.app/Contents/MacOS/Godot"
if [[ $("$godot" --version) != "$version" ]]; then echo 'Staged editor version changed' >&2; exit 1; fi
unzip -p "$GODOT_TPZ" templates/android_debug.apk >"$work/android_debug.apk"
cat >"$work/editor_data/editor_settings-$settings.tres" <<EOF
[gd_resource type="EditorSettings" format=3]
[resource]
export/android/java_sdk_path = "$JAVA_HOME"
export/android/android_sdk_path = "$sdk"
export/android/shutdown_adb_on_exit = false
EOF
game="$work/expedition-android/game"
rsync -a --exclude=.godot/ godot/ "$game/"
python3 scripts/expedition_mesh.py "$game"
sed -i '' 's@res://mill.tscn@res://expedition.tscn@;s/Kithlands • The Old Mill/Kithlands QA/;s/msaa_3d=1/msaa_3d=0/' "$game/project.godot"
sed -i '' '/^\[application\]$/a\
config/icon="res://icons/compass.svg"
 /^\[display\]$/a\
window/handheld/orientation=6
 /^\[rendering\]$/a\
textures/vram_compression/import_etc2_astc=true
' "$game/project.godot"
if [[ "$renderer" == mobile ]]; then
  sed -i '' 's@^renderer/rendering_method\.mobile=.*@renderer/rendering_method.mobile="mobile"@' "$game/project.godot"
  [[ $(<"$game/project.godot") == *'renderer/rendering_method.mobile="mobile"'* ]] || exit 1
else
  # gfxstream on Apple reports a binary format but fails GLES program reads.
  sed -i '' '/^\[rendering\]$/a\
shader_compiler/shader_cache/enabled=false
' "$game/project.godot"
fi
sed -i '' 's@meshes/create_shadow_meshes=true@meshes/create_shadow_meshes=false@' "$game"/assets/*.glb.import
cat >"$game/export_presets.cfg" <<EOF
[preset.0]
name="Android"
platform="Android"
runnable=false
export_filter="all_resources"
include_filter="type/OFL.txt"
exclude_filter=""
export_path=""
script_export_mode=2

[preset.0.options]
custom_template/debug="$work/android_debug.apk"
gradle_build/use_gradle_build=false
architectures/armeabi-v7a=false
architectures/arm64-v8a=true
architectures/x86=false
architectures/x86_64=false
package/unique_name="org.kithlands.fieldqa"
package/name="Kithlands QA"
package/signed=false
permissions/internet=true
EOF
stage() {
  local log="$out/$1.log"
  shift
  if ! "$godot" --headless --path "$game" "$@" >"$log" 2>&1 || grep -Eq '^(SCRIPT ERROR|ERROR):' "$log"; then
    echo "Godot failed. See $log" >&2
    grep -E '^(SCRIPT ERROR|ERROR):' "$log" | head -10 >&2 || true
    exit 1
  fi
}
stage import --import
stage terrain --script "$root/scripts/terrain_export.gd"
sed -i '' 's@assets/region_ground.glb@assets/valley_tiles.scn@' "$game/region.gd"
stage compile --check-only --script res://expedition.gd
stage export --export-debug Android "$work/client.apk"
verify_editor "$work/Godot.app"

# Godot 4.7 skips themed_icon.xml during template export even though
# resources.arsc still references it. Restore the verified template's
# compiled resource to the unsigned staging APK before alignment/signing.
python3 - "$work/android_debug.apk" "$work/client.apk" <<'PYTHON'
import sys
from zipfile import ZIP_DEFLATED, ZipFile

icon = "res/mipmap-anydpi-v26/themed_icon.xml"
with ZipFile(sys.argv[1]) as template, ZipFile(sys.argv[2], "a") as client:
    if icon not in client.namelist():
        client.writestr(icon, template.read(icon), compress_type=ZIP_DEFLATED)
PYTHON
"$tools/zipalign" -P 16 4 "$work/client.apk" "$work/aligned.apk"
# One temporary QA identity per invocation, removed by the existing trap.
python3 -c 'import secrets; print(secrets.token_hex(24))' >"$work/qa.pass"
"$JAVA_HOME/bin/keytool" -genkeypair -keystore "$work/qa.p12" -storetype PKCS12 \
  -alias androiddebugkey -dname "CN=Kithlands QA" -keyalg RSA -keysize 2048 \
  -validity 365 -storepass:file "$work/qa.pass" -noprompt
"$signer" sign --ks "$work/qa.p12" --ks-pass "file:$work/qa.pass" \
  --out "$work/signed.apk" "$work/aligned.apk"
"$signer" verify --verbose "$work/signed.apk"
"$tools/zipalign" -c -P 16 4 "$work/signed.apk"
"$tools/aapt2" dump badging "$work/signed.apk" >"$out/badging.log" 2>&1
"$tools/aapt2" dump xmltree "$work/signed.apk" --file AndroidManifest.xml >"$out/manifest.log"
if ! awk '/:screenOrientation\(/ && /[=]13$/ { found=1 } END { exit !found }' "$out/manifest.log"; then
  echo 'Android export must support full user rotation' >&2
  exit 1
fi
if grep -F 'but no such path exists' "$out/badging.log" >&2; then
  echo 'Android package has a missing resource' >&2
  exit 1
fi
unzip -p "$work/signed.apk" assets/type/OFL.txt | cmp - godot/type/OFL.txt
mv "$work/signed.apk" "$out/field.apk"
echo "Signed debug export $out/field.apk"
[[ "$mode" == play ]] || exit 0

# A clean AVD for every run. Never import device state, accounts or user AVDs.
mkdir -p "$ANDROID_AVD_HOME/expedition.avd"
cat >"$ANDROID_AVD_HOME/expedition.ini" <<EOF
avd.ini.encoding=UTF-8
path=$ANDROID_AVD_HOME/expedition.avd
target=android-36
EOF
cat >"$ANDROID_AVD_HOME/expedition.avd/config.ini" <<EOF
AvdId=expedition
avd.ini.displayname=Kithlands native QA
abi.type=arm64-v8a
image.sysdir.1=system-images/android-36/default/arm64-v8a/
tag.id=default
tag.display=Default
hw.cpu.arch=arm64
hw.cpu.ncore=3
hw.ramSize=3072
hw.gpu.enabled=yes
hw.gpu.mode=host
hw.lcd.width=1280
hw.lcd.height=800
hw.lcd.density=160
hw.initialOrientation=landscape
hw.keyboard=yes
hw.audioInput=no
hw.camera.back=none
hw.camera.front=none
disk.dataPartition.size=6442450944
skin.name=1280x800
skin.path=1280x800
EOF
"$out/field" -field -create -shared "$out/shared" -port "$port" -save "$out/qa.json" >"$out/server.log" 2>&1 &
host=$!
"$adb" --one-device "$serial" start-server
started=yes
# The API 36 guest ANGLE driver exposes ES 3.1 and avoids the host GLD
# shader compilation stalls on Apple silicon.
flags=(-feature GuestAngle -no-snapshot -no-boot-anim -no-audio -no-metrics)
if [[ "${QA_HEADLESS:-0}" == 1 ]]; then flags+=(-no-window); fi
"$sdk/emulator/emulator" -avd expedition -port "$console" -gpu host "${flags[@]}" >"$out/emulator.log" 2>&1 &
emulator=$!
device() { "$adb" -s "$serial" "$@"; }
echo "Starting private $serial, adb port $ANDROID_ADB_SERVER_PORT, game port $port"
for ((n=0; n<180; n++)); do
  kill -0 "$host" "$emulator"
  if [[ $(device shell getprop sys.boot_completed 2>/dev/null) == 1 ]]; then break; fi
  sleep 1
done
if [[ $n -ge 180 || $(device shell getprop ro.kernel.qemu) != 1 || $(device emu avd name | head -1 | tr -d '\r') != expedition ]]; then
  echo "No private emulator. See $out/emulator.log" >&2
  exit 1
fi
device reverse --no-rebind tcp:18772 "tcp:$port"
# Some images announce sys.boot_completed before finishing the default launcher.
device shell am wait-for-broadcast-idle >/dev/null
device install --no-incremental -t "$out/field.apk"
device shell am start -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -p org.kithlands.fieldqa
echo 'Close the emulator or press Ctrl+C to finish this local run.'
wait "$emulator"
emulator=""

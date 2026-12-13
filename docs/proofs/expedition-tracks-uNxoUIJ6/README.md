# Reef mantis and kiln newt

The reef mantis has pale growth bands over blue shell plates. Its eyes
keep their own smooth finish and small reflective points. The kiln newt
has darker skin between raised scales, with broken copper markings.
Both use existing texture maps and patterns in each moving part's local
coordinates. Fine markings fade at a distance.

Each animal still uses a single shadow plane. Six narrow contacts follow
the mantis tips. Four broad contacts follow the newt's webbed feet, with
a tapered shadow toward the last moving tail joint. Contacts soften during
swing and disappear as the animal collapses. The body shadow takes over
until revival. One plane can approximate a slope but cannot span an abrupt
ledge accurately.

## Camera comparison

These held guardian poses use the same 1280 × 720 bridge views before and
after. The review script temporarily hides the hero during detached
rendering. Its HUD still reflects the hero's state. Fish, particles and
water vary between runs. The baseline uses d7fa18dc with the same camera
script. Ashfall's raised deck now lifts the entire creature by 12.5 mm.

| View | Before | After | HUD |
| --- | --- | --- | --- |
| mac fenn | ![Before](mac-base-fenn-clean.webp) | ![After](mac-final-fenn-clean.webp) | [Before](mac-base-fenn.webp) · [After](mac-final-fenn.webp) |
| mac rook | ![Before](mac-base-rook-clean.webp) | ![After](mac-final-rook-clean.webp) | [Before](mac-base-rook.webp) · [After](mac-final-rook.webp) |
| web fenn | ![Before](web-base-fenn-clean.webp) | ![After](web-final-fenn-clean.webp) | [Before](web-base-fenn.webp) · [After](web-final-fenn.webp) |
| web rook | ![Before](web-base-rook-clean.webp) | ![After](web-final-rook-clean.webp) | [Before](web-base-rook.webp) · [After](web-final-rook.webp) |

## Live encounters

Chrome loaded both regional packs into new adventures with separate saves.
The battle rehearsal waited for server warning and impact events. From
left to right, each row shows the warning, impact and the following
800 milliseconds. Rook faces the Cinderling above. Fenn defeats the
Tideglass Nymph and finds a Tideflask below.

![Two starter encounters at gameplay scale](encounters.webp)

## Frame pacing

95th percentile interval in milliseconds for each view with the HUD.
One sample per view. Native rendering capped at 60 fps. Browser callbacks
do not measure display frame rate. Neither test represents an Android device.

| Location | [Mac before](mac-base.txt) | [Mac after](mac-final.txt) | [Chrome before](web-base.txt) | [Chrome after](web-final.txt) |
| --- | ---: | ---: | ---: | ---: |
| Glasshouse Hollow | 17.044 | 17.097 | 10.8 | 9.9 |
| Ashfall Orchard | 17.057 | 17.043 | 9.8 | 10.2 |

## Reproduction

Use a fresh capture directory for d. Start the web profile in a separate
terminal after the native run and wait until it reports the port.

```sh
FIELD_WILDLIFE=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19921 PROFILE_OUT="$d/final" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_WILDLIFE=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19922 scripts/expedition.command web
FIELD_WILDLIFE=1 node client/e2e/expedition-benchmark.mjs 19922
for t in highlight bank landing patrol stride; do
  godot --headless --path client/tmp/expedition-19921/game --script "$PWD/scripts/field_${t}_test.gd"
done
FIELD_PORT=19923 scripts/expedition.command build
bash scripts/expedition_browser.sh 19923
node client/e2e/expedition-landmarks.mjs 19923 --battle
FIELD_PORT=19924 scripts/expedition.command app
app=client/tmp/expedition-19924/Kithlands.app
codesign --verify --strict --deep "$app"
FIELD_FOUNDER=1 FIELD_PROOF="$d/mac" "$app/Contents/MacOS/Kithlands"
cd client
npm test
npm run build
./node_modules/.bin/prettier --check e2e/expedition-benchmark.mjs
```

# Sorting the same haul two ways

![Largest stacks on the left and total trade value on the right](orders.jpg)

Press **B** and click the sort button. The left list counts units across
all trades. The right list compares gold for everything in each row. Nine
pieces of iron ore at three gold each outrank either helmet by one gold.
Seven flax at the same unit price fall below both helmets.

Sorting changes the list. **Auto-pack** changes who carries loose gear.
In the workshop check, Manual kept both helmets in the shared bag.
Armor allowed one helmet into Alden’s pack. Pressing Auto-pack again
left one in each bag. After F8 and reload the company kept the sort,
routing, filter, mint shelf and all three gathered stacks.

## Reproduce

From the branch root with a disposable save created by the test harness.

```sh
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run '^TestStorage' -count=1)
FIELD_PORT=20026 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20026/field ./cmd/mill_preview)
godot --headless --path client/tmp/expedition-20026/game --script "$PWD/scripts/field_bag_order_test.gd"
(cd client && node e2e/expedition-party.mjs 20026 --workshop)
(cd client && npm test && npm run build)
```

The Godot test includes a single remaining ingredient and verifies the
source order survives. The browser test starts with a developed party
to exercise professions. The comparison crops the list from
`client/tmp/party-orders-1OCOLe/sort-stacks.png` and `sort-value.png`.
Also inspected `packed-twice.png` and the portrait `sort-reloaded.png`.

## Mac and browser builds

The packaged browser release is `client/tmp/Kithlands-Browser-i1Xh3GlG`.
A separate practice fixture on port 20027 starts with the three stacks,
two helmets, Alden's Armor filter and Packs first. The practice screenshot
is `client/tmp/travel-64ivS2UX/practice.png`. The normal preview on port
20026 starts a fresh adventure.

Built the Mac app from 1db07d5a. Verified its local signature and
inspected the 14 captures under `client/tmp/travel-64ivS2UX/final-*.png`.
The native tour opens the default satchel with one loose reward. The
stacked haul and sorting were exercised in Chrome and headless Godot.

```sh
bash scripts/expedition_browser.sh 20026
FIELD_PORT=20028 scripts/expedition.command app
app=client/tmp/expedition-20028/Kithlands.app
codesign --verify --deep --strict "$app"
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/final" "$app/Contents/MacOS/Kithlands"
```

The full `GOFLAGS=-timeout=30m make test` run passed with 22 packages
reporting success. The expedition package took 582.571 seconds.
See `client/tmp/travel-64ivS2UX/test.log`.

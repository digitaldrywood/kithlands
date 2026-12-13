# Loot a defeated enemy

A Mill Bat died in a live browser fight. The XP bar advanced to 12/24
while the bag still read zero gold. The pouch held six gold and one item.
After Loot all the pouch disappeared, the bag read six gold and the new
item appeared in the comparison prompt.

![Live fight, glowing pouch, inspection and pickup](fight.jpg)

[Full size browser panel](mill-bat.jpg)

## Leave something for later

The two-pouch practice save starts with a free bag and manual pickup.
A click opened the nearer pouch. Taking just the gold left the same
equipment ID in place. Portrait touch collected that item, then Auto-loot
cleared the second pouch. After saving and restarting the server, the
bag held exactly one copy and 18 gold. B switched Auto-loot back off.

![Desktop and portrait checks](choice.jpg)

The return check took 11 gold and closed the window. The leader walked
out of reach. After an F8 save and a fresh server process, Y walked back
to the same pile. Its gold stayed gone. The remaining item kept its exact
ID and attributes. Original screenshots are in client/tmp/loot-AiDEO3.

![Closing a partial pile and returning after restarting](return.jpg)

## Mac

The native tour creates a fresh hero, fights, presses Y, invokes Loot all
through the window and checks the Satchel. An earlier run showed a
generic staff before pickup and the hunter's longbow afterwards. Now
the loot preview uses the same class-specific name and portrait as the
bag. A Go regression compares the name, form, power and armor before
and after pickup across every founder and career.

![Native hunter pickup](mac.jpg)

## Reproduce

From the repository root on the Mac used for these checks, with the
toolchain in the [README](../../../README.md) and client dependencies
installed, use free local ports. The tests create disposable profiles.

```sh
FIELD_PORT=20045 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20045/field ./cmd/mill_preview)
pkg=$(bash scripts/expedition_browser.sh 20045)
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --battle
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --click
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --return
FIELD_PORT=20046 scripts/expedition.command app
app=client/tmp/expedition-20046/Kithlands.app
codesign --verify --deep --strict "$app"
proof=$(mktemp -d "$PWD/client/tmp/loot-XXXXXXXX")
FIELD_FOUNDER=1 FIELD_PROOF="$proof/fitted" "$app/Contents/MacOS/Kithlands"
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run 'Test(Loot|FieldAdventure$|Hunt|TravelForRareHunts|TempestPressure|HomelandQuarr)' -count=1)
make balance-sim
(cd client && npm test && npm run build)
```

Portrait testing used Chrome touch emulation on Mac. No physical tablet
was used. This checks ordinary enemy drops. Contract payments, quest
rewards and chest interactions retain their separate rules.

The final visual comparisons used client/tmp/loot-NLPzS6 (live battle),
loot-94WfXZ (two drops) and loot-vDg2eOYN/fitted-* (native tour).
The focused race test, balance simulation, Go vet, client build and
880 client tests passed. Additional pickup checks cover changing bag
routing after the fight, a full bag, a second kill of the same enemy
and returning to an older pile with Auto-loot enabled.

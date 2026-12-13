# One sort order per adventure

![Newest first after F8 and reload](sort-reloaded.webp)

Chrome at 840 × 1020 after returning to the same adventure. The three
material stacks contain five mint, seven flax and nine ore. One helmet is
in Alden’s pack and one remains in the shared bag. The sort button reads
**Newest first**. This is a browser viewport check on Mac.

![Automatic grouping on desktop](sort-auto.webp)

The run started on Auto, learned Alchemy and cycled through all five modes.
It selected Newest again, enabled Packs first and clicked Auto-pack twice
before saving. The second pass left the extra helmet in the shared bag.
The test checks the quantities on both sides of the reload and verifies
the saved order, routing setting and pack occupancy independently.

~~~sh
make test
(cd server/cmd/mill_preview && go test . -run '^TestStorage' -count=1)
FIELD_PORT=19956 scripts/expedition.command build
godot --headless --path client/tmp/expedition-19956/game --script "$PWD/scripts/field_storage_test.gd"
node client/e2e/expedition-party.mjs 19956 --workshop
FIELD_PORT=19957 scripts/expedition.command app
codesign --verify --strict --deep client/tmp/expedition-19957/Kithlands.app
~~~

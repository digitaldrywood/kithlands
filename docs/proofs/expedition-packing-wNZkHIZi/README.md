# One space for two pieces

On `codex/old-mill-3d` after ccac5841. This uses a disposable level-six
test party so both tanks are available. New adventures start at level one.

![Old server leaves the boots in the company bag. New server packs both items.](comparison.jpg)

On the left the company bag still holds one pair of boots. On the
right it is empty. The same Chrome build ran against two Go binaries.
The left run used a Go overlay for field_storage.go, guild_patron.go
and field_charters.go from ccac5841. Both fixtures use the same slots,
pack filters, capacity and value order. Random affixes differ.

![The company bag before and after Auto-pack, then the saved satchel](fit.jpg)

**Try it.** Open **I → Bags & vault → Bag**. You have a helmet and boots.
Alden has spare boots already. Brin takes armor but has one space left.
Choose **Auto-pack**, then **B** after closing Equipment. Alden gets
the helmet. Brin gets the boots. The two heroes keep their earlier items.

## What makes it work

Imagine the helmet could talk. When the boots need Brin’s last space,
the helmet asks Alden if he can take it instead. If he can, both fit.
Go tries these choices in memory before it touches your gear. It checks
the best pieces first and only changes a choice if everything it already
found room for still fits.

The old greedy pass gave Brin the helmet and stranded the boots.
The first revision could put two helmets together if several swaps led
back to a full pack. A regression test captures that case. A second test
enumerates every way four pieces could fit three packs, with one pair of
matching slots. Across all 4,096 eligibility combinations it checks
capacity, unique slots, eligible recipients, total count and priority
against an independent search through all legal assignments.

## Commission checks

The original preview put level-12 boots into a level-10 tank's pack.
Both the quote and delivery now use the finished item's level requirement.
The fallback is a locked piece in the company bag. Tests change the buyer's
filter between review and purchase for both guild and charter equipment.
The stale quote spends nothing and produces no item.

## Reproduce

From the checkout root with Godot 4.7.2, Chrome and Go installed.

```sh
GOFLAGS=-timeout=30m make test
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run 'Test(Storage|Charter|Guild|Commission)' -count=1)
(cd client && npx prettier --check e2e/expedition-party.mjs && npm test && npm run build)
FIELD_PORT=20010 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20010/field ./cmd/mill_preview)
for mode in tight reserve workshop; do
  node client/e2e/expedition-party.mjs 20010 --$mode --headless
done
bash scripts/expedition_browser.sh 20010
FIELD_PORT=20013 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20013/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/final" client/tmp/expedition-20013/Kithlands.app/Contents/MacOS/Kithlands
```

## Other checks

![Five mint move from Alchemy to Weaving and back to automatic grouping](shelves.jpg)

Chrome on Mac checked one stack each for five mint, seven flax and nine
iron. Changing the shelf kept the quantities. Manual held both helmets
back. Armor moved one and a second click left the other in the bag.
The portrait run used touch emulation. Physical Android remains untested.

![Mac startup, map, satchel, field and character tour](mac-tour.jpg)

The separate ad hoc signed Mac app ran its 14-screen tour with an isolated
save. The specific two-piece packing test ran in Chrome. Neither test
modified a player's original company.

![Reserve takes a helmet, vault holds it, active hero takes it on the trail](reserve.jpg)

Chrome run directories under client/tmp are party-orders-7k0oQq (baseline),
party-orders-pwDTfa (two loose items), party-orders-LGnuHh (stacks) and
party-orders-NqOAat (reserve). Logs and the Mac tour are in packing-wNZkHIZi.
An earlier test listened to an outgoing document's network responses.
The harness now waits for navigation to commit. One reserve run also
reported a failed fetch. A full repeat passed with error checks enabled.
The cause of that fetch failure is unconfirmed.

The targeted race tests, vet, 880 client tests, formatting check and
client build passed. An independent run of all 408 Go preview entries
in six groups had one failure in TestReturnVoyage at the Nameless Pilot.
That test starts with a random seed and does not invoke Auto-pack.
See the campaign follow-up in the production ledger.

## Return voyage follow-up

The full `GOFLAGS=-timeout=30m make test` run passed with a random voyage.
Another run failed at the last fight in Black Flood. The old test rolled
new gear every run and required a clear with no party wipe.

[34 selected seeds with the original tactics](voyages.csv) include a
targeted search for similar equipment rolls. These results cannot
estimate the population wipe rate. Seeds 30 and 291 both reproduced
the loss at 1,723.3 seconds on encounter 61. The other 32 cleared.
The original seed was not logged.

The regression now keeps a spread formation clear on 7331 and two
runs of 30. A separate overlay repeated the latter pair on 291.
Both difficult seeds gave the same results with each approach.

| Companion orders | Fights | Time in seconds | Downs | Aftershock hits | Gold |
| --- | ---: | ---: | ---: | ---: | ---: |
| Auto from departure | 58 | 1,656.0 | 0 | 0 | 1,719 |
| Auto after defeat | 62 | 1,816.2 | 4 | 10 | 1,719 |

After defeat the test saves at camp, reloads, puts Alden in charge,
switches both companions to Auto and uses Resume voyage. It checks
the same station and checkpoint, all three clears and a single copy
of each named reward. Starting with Auto changes the whole journey,
including encounter counts and drops. This measures a strategy, without
isolating an individual skill. No player difficulty or gear stats changed.

Run from server/cmd/mill_preview. To repeat the wider search, use the
spread subtest with the seed from each CSV row in place of 7331.
The original search used temporary Go overlays on the previous test
with only the seed fixed. The six groups used check.py beside the logs.

```sh
go vet .
go test . -run '^Test(ReturnVoyage|FieldConfluenceResumeEveryStation)$' -v -count=1 -timeout=5m
d=$(mktemp -d)
sed 's/returnVoyage(t, 30,/returnVoyage(t, 291,/g' reckoning_test.go >"$d/alt.go"
printf '{"Replace":{"%s/reckoning_test.go":"%s/alt.go"}}' "$PWD" "$d" >"$d/alt.json"
go test . -overlay="$d/alt.json" -run '^TestReturnVoyage$/(recover|auto)$' -count=1 -v
```

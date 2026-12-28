package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCookingCuts(t *testing.T) {
	for patrol, item := range map[string]string{"mill_bat": "bat_wing", "wood_wolf": "wolf_haunch"} {
		t.Run(patrol, func(t *testing.T) {
			f := fresh(t)
			f.Seed = 713
			e := f.foe(patrol)
			f.warp(e.point)
			f.AutoLoot = true
			spec := f.rules.Foes[e.Kind]
			cut := f.economy.Drops.CookingCuts[e.Kind]
			if cut.Item != item {
				t.Fatal("unexpected ingredient", cut)
			}
			found, eligible, first := 0, 0, 0
			for n := 1; n <= 10000; n++ {
				f.Progress.Wins = n
				p := lootPile{Gold: f.corpseGold(e, spec)}
				f.rollCookingCut(e, &p)
				if p.Gold > 0 {
					eligible++
				}
				if len(p.Items) == 0 {
					continue
				}
				if p.Gold == 0 || len(p.Items) != 1 || p.Items[0].ID != item || p.Items[0].Quantity != 1 {
					t.Fatal("unexpected cooking drop", p)
				}
				if first == 0 {
					first = n
				}
				found++
			}
			if found == 0 || found >= eligible || math.Abs(float64(100*found)/float64(eligible)-float64(cut.Percent)) > 4 {
				t.Fatal("unexpected cooking rate", found, eligible)
			}
			f.Progress.Wins = first - 1
			f.Progress.Battles = first - 1
			before := f.count(item)
			f.hit(e, tank, e.HP, "link")
			if e.LootID == "" || f.count(item) != before {
				t.Fatal("ingredient requires corpse click")
			}
			id := e.LootID
			f = reloadOrders(t, f)
			receipt := f.takeLoot(id + ":all")
			if !slices.Contains(receipt, f.material(item).Name) || f.count(item) != before+1 || len(f.takeLoot(id+":all")) > 0 {
				t.Fatal("expected one ingredient after reload and pickup", receipt)
			}
		})
	}
}

func TestLootFixture(t *testing.T) {
	path := os.Getenv("KITHLANDS_LOOT_FIXTURE")
	if path == "" {
		t.Skip("set KITHLANDS_LOOT_FIXTURE")
	}
	f := marchingTrio(t)
	if battle := os.Getenv("KITHLANDS_LOOT_BATTLE"); battle == "evidence" || battle == "archive" {
		f.warp(f.place("warden").point)
		if !f.questAction("quest:accept:letter") {
			t.Fatal("missing ford patrol")
		}
		f.AutoLoot = true
		foe := f.foe("barley")
		f.warp(foe.add(point{-1.5, 0}))
		f.hit(foe, 0, foe.HP, "link")
		if battle == "archive" {
			f.takeLoot(foe.LootID + ":all")
			other := f.foe("bank")
			f.warp(other.point)
			f.hit(other, 0, other.HP, "link")
			f.warp(f.place("warden").point)
			if !f.questAction("quest:letter") {
				t.Fatal("missing patrol handoff")
			}
		}
	} else if battle == "camp" {
		f = finishLootContract(t, "alden", false)
	} else if battle == "1" {
		probe := marchingTrio(t)
		probe.Progress.Wins = f.Progress.Wins + 1
		bat := probe.foe("mill_bat")
		for probe.Seed = 1; probe.Seed <= 10000; probe.Seed++ {
			if probe.corpseGold(bat, probe.rules.Foes[bat.Kind]) == 0 {
				continue
			}
			var pile lootPile
			probe.rollCorpse(bat, &pile)
			if len(pile.Items) == 1 && strings.HasPrefix(pile.Items[0].ID, "gear-") {
				break
			}
		}
		if probe.Seed > 10000 {
			t.Fatal("no opening bat with both coins and gear")
		}
		f.Seed = probe.Seed
		if os.Getenv("KITHLANDS_LOOT_FORGED") == "1" {
			f.openSchool()
			pulse(f, fieldCommand{Action: "trade:learn:Blacksmithing"})
			f.give("iron", 2)
			f.warp(f.place("smith").point)
			pulse(f, fieldCommand{Action: "make:oreblade"})
			if len(f.Equipment) != 1 || f.Equipment[0].TemplateID != "stonecut" {
				t.Fatal("missing forged weapon", f.Progress.Message)
			}
			f.commerce("equip:" + f.Equipment[0].ID)
			if !f.Equipment[0].Equipped || f.OpeningRolls != 0 {
				t.Fatal("forging spent an opening drop")
			}
		}
		f.warp(f.foe("mill_bat").add(point{-1.5, 0}))
		if os.Getenv("KITHLANDS_LOOT_PENDING") == "1" {
			weapon := f.rollLimitedItem(f.classPiece(f.hero(f.Lineup[tank]), "main_hand").ID, 1, 1, 1)
			f.drop(lootPile{point: f.anchor().add(point{-1, 0}), Name: "Moss wolf", Items: []fieldItem{weapon}})
		}
	} else {
		f.warp(f.rules.Spawn)
		base := ""
		switch os.Getenv("KITHLANDS_LOOT_ARMOR") {
		case "charm":
			base = "sunrise"
			worn := f.rollLimitedItem(base, 0, 0, f.activeLevel())
			gem := f.economy.Artifice.Socket["craft"]
			enchant := f.economy.Artifice.Enchant["craft"]
			worn.Gem, worn.Enchant = gem.Name, enchant.Name
			worn.Power += gem.Power + enchant.Power
			worn.Armor += gem.Armor + enchant.Armor
			worn.Mana += gem.Mana + enchant.Mana
			f.Equipment = append(f.Equipment, worn)
			f.commerce("equip:" + worn.ID)
		case "swap":
			prepareLootSwap(f)
			if f.Lineup[tank] != "brin" || len(f.Equipment) != 3 || !f.Equipment[0].Equipped {
				t.Fatal("missing equipped helm")
			}
			base = "crag_head"
		case "1", "upgrade":
			base = f.classPiece(f.hero(f.Lineup[tank]), "body").ID
			if os.Getenv("KITHLANDS_LOOT_ARMOR") == "upgrade" {
				worn := f.rollLimitedItem(base, 0, 0, f.activeLevel())
				f.Equipment = append(f.Equipment, worn)
				f.commerce("equip:" + worn.ID)
			}
		}
		if os.Getenv("KITHLANDS_LOOT_ROUTE") == "1" {
			f.commerce("bag:route:on")
		}
		items := []fieldItem{f.rollItem(base, 2)}
		if os.Getenv("KITHLANDS_LOOT_SUPPLIES") == "1" {
			items = []fieldItem{f.lootMaterial("mint", 2), f.lootMaterial("sage", 1), f.lootMaterial("fern", 1)}
		}
		f.drop(lootPile{point: f.anchor().add(point{1, 0}), Name: "Moss wolf", Gold: 11, Items: items})
		f.drop(lootPile{point: f.anchor().add(point{-2, 0}), Name: "Cave bat", Gold: 7})
		if v := f.frame(true); len(v.Loot) != 2 || !v.Loot[0].Near || !v.Loot[1].Near {
			t.Fatal(v.Loot)
		}
	}
	dir, err := os.MkdirTemp(filepath.Dir(path), ".loot-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "fixture.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(file, path); err != nil {
		t.Fatal(err)
	}
}

func checkLootLink(t *testing.T, f *fieldSession, enemy, want string) {
	t.Helper()
	raw, err := json.Marshal(f.frame(true).Enemies)
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		ID   string  `json:"id"`
		Drop *string `json:"loot_id"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.ID == enemy {
			if want == "" {
				if row.Drop != nil {
					t.Fatalf("expected omitted loot_id for %s, got %q", enemy, *row.Drop)
				}
			} else if row.Drop == nil || *row.Drop != want {
				t.Fatalf("wrong link for %s, want %q", enemy, want)
			}
			return
		}
	}
	t.Fatal("enemy missing", enemy)
}

func TestSharedJellyEvidence(t *testing.T) {
	f := fresh(t)
	f.unlock("alden")
	f.swap("alden")
	f.Chapters = map[string]int{"alden": len(f.story("alden").Steps)}
	f.openSchool()
	f.warp(f.place("farmer").point)
	if !f.questAction("quest:accept:bond_alden_0") {
		t.Fatal("missing water test")
	}
	f.warp(f.place("warden").point)
	if !f.questAction("quest:accept:letter") {
		t.Fatal("missing patrol")
	}
	for _, id := range []string{"barley", "bank"} {
		e := f.foe(id)
		f.warp(e.point)
		f.hit(e, 0, e.HP, "link")
	}
	f.warp(f.place("warden").point)
	if !f.questAction("quest:letter") {
		t.Fatal("missing turn-in")
	}
	for _, q := range f.memories {
		if q.ID == "bond_alden_0" {
			p := f.salvageLoot(q)
			if p == nil || slices.ContainsFunc(p.Items, func(item fieldItem) bool { return item.Delivery == "letter" }) {
				t.Fatal("skipping evidence must preserve the unclaimed sage", p)
			}
			f.warp(p.point)
			f.takeLoot(p.ID + ":all")
			if f.progress(q) != 1 {
				t.Fatal("missing sage credit")
			}
			return
		}
	}
	t.Fatal("missing companion quest")
}

func TestPatrolEvidence(t *testing.T) {
	for _, mode := range []string{"skip", "take", "all"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			path := filepath.Join(t.TempDir(), "patrol.json")
			reload := func() {
				t.Helper()
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				next, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				f = next
			}
			for _, q := range f.questBook {
				if q.ID == "letter" && q.Evidence == nil {
					t.Fatal("missing optional brass")
				}
				if q.Evidence == nil {
					continue
				}
				f.questItem("done:"+q.After, 1)
				f.warp(f.place(q.NPC).point)
				if !f.questAction("quest:accept:" + q.ID) {
					t.Fatal("could not take patrol", q.ID)
				}
				f.AutoLoot = mode == "all"
				patrols := slices.Clone(q.Patrols)
				site := q.To
				if mode == "all" {
					slices.Reverse(patrols)
					site = q.Alternate
				}
				for _, id := range patrols {
					foe := f.foe(id)
					f.warp(foe.point)
					f.hit(foe, 0, foe.HP, "link")
				}
				reload()
				pile := f.sourcePile(q, questSource{Site: evidenceSource})
				if pile == nil || f.questDirections(q).Gold != q.Gold {
					t.Fatal("missing physical evidence or automatic credit", q.ID)
				}
				f.warp(pile.point)
				drop := pile.ID
				itemID := "evidence-" + q.ID
				found := 0
				for _, p := range f.Drops {
					for _, item := range p.Items {
						if item.ID == itemID {
							found += item.Quantity
						}
					}
				}
				if found != 1 || !strings.Contains(f.questDirections(q).Description, f.place(site).Name) {
					t.Fatal("expected a single recoverable clue near", site, found, f.questDirections(q).Description)
				}
				if f.neededLoot(pile.Items, f.openBook())[itemID] != q.Name {
					t.Fatal("missing quest label", q.ID)
				}
				want := q.Gold
				if mode != "all" {
					if slices.Contains(f.takeLoot(drop+":gold"), q.Evidence.Finding) {
						t.Fatal("taking coins revealed evidence")
					}
					if f.questDirections(q).Gold != q.Gold {
						t.Fatal("taking coins credited evidence")
					}
				}
				if mode != "skip" {
					what := itemID
					if mode == "all" {
						what = "all"
					}
					receipt := f.takeLoot(drop + ":" + what)
					if len(receipt) < 2 || receipt[0] != q.Evidence.Name || receipt[1] != q.Evidence.Finding {
						t.Fatal("missing loot receipt", q.ID)
					}
					want += q.Evidence.Gold
				}
				reload()
				for i, id := range q.Patrols {
					for n := 1; n < (q.Goal+1-i)/2; n++ {
						for j := range f.Foes {
							if f.Foes[j].ID == id {
								f.advanceFoe(j, f.rules.PatrolRelief)
								f.advanceFoe(j, 0.1)
							}
						}
						foe := f.foe(id)
						if foe == nil {
							t.Fatal("missing patrol", id)
						}
						f.hit(foe, 0, foe.HP, "link")
					}
				}
				f.warp(f.place(q.NPC).point)
				gold := f.Gold
				story := f.questDirections(q)
				if discount := q.Evidence.CoachDiscount; discount > 0 {
					if strings.Contains(story.ReadyLine, strconv.Itoa(discount)+" gold less") != (mode != "skip") {
						t.Fatal("incorrect coach discount at turn-in", story.ReadyLine)
					}
				}
				if story.Gold != want || strings.HasPrefix(story.ReadyLine, q.Evidence.Ready) != (mode != "skip") || !f.questAction("quest:"+q.ID) {
					t.Fatal("incorrect outcome", q.ID, story.ReadyLine, story.Gold)
				}
				if f.Gold != gold+want || f.Recent[0].Gold != want || f.questAction("quest:"+q.ID) || f.sourcePile(q, questSource{Site: evidenceSource}) != nil {
					t.Fatal("incorrect payment or stale evidence", q.ID, f.Gold-gold)
				}
				reload()
				var frame fieldFrame
				f.questRows(&frame)
				i := slices.IndexFunc(frame.Quests, func(row journalEntry) bool { return row.ID == q.ID && row.Done })
				if i < 0 {
					t.Fatal("missing completed patrol", q.ID)
				}
				discovery := frame.Quests[i].Discovery
				if mode == "skip" {
					if discovery != nil {
						t.Fatal("revealed uncollected evidence", q.ID)
					}
				} else if discovery == nil || discovery.Source != q.Evidence.Name || discovery.Finding != q.Evidence.Finding {
					t.Fatal("lost patrol evidence after handoff", q.ID, discovery)
				}
				if q.ID == "letter" || q.ID == "mine" {
					next := slices.IndexFunc(f.questBook, func(n questDef) bool { return n.After == q.ID })
					if next < 0 || f.questBook[next].AfterEvidence == "" {
						t.Fatal("missing story continuation", q.ID)
					}
					follow := f.questBook[next]
					if (f.questDirections(follow).Description == follow.AfterEvidence) != (mode != "skip") {
						t.Fatal("follow-up ignored evidence decision", q.ID)
					}
				}
			}
		})
	}
}

func TestPickupMotion(t *testing.T) {
	f := fresh(t)
	at := f.anchor().add(point{.6, .2})
	id := f.drop(lootPile{point: at, Gold: 3, Items: []fieldItem{{ID: "flax", Quantity: 1}}})
	check := func(choice string, want int) {
		t.Helper()
		frame := pulse(f, fieldCommand{Action: "loot:" + id + ":" + choice})
		count := 0
		for _, event := range frame.Events {
			if event.Kind != "pickup" {
				continue
			}
			count++
			if event.Target != id || event.Actor != "0" || event.X != at.X || event.Z != at.Z {
				t.Fatal("wrong pickup location", event)
			}
		}
		if count != want {
			t.Fatalf("%s got %d pickup gestures, want %d", choice, count, want)
		}
	}
	f.Drops[0].point = at.add(point{8, 0})
	check("all", 0)
	f.Drops[0].point = at
	check("missing", 0)
	check("gold", 1)
	check("gold", 0)
	f.AutoLoot = true
	check("all", 1)
	check("all", 0)
}

func guaranteeCoins(f *fieldSession, kind string) {
	spec := f.rules.Foes[kind]
	spec.GoldEvery = 1
	f.rules.Foes[kind] = spec
}

func TestLootLifecycle(t *testing.T) {
	f := fresh(t)
	guaranteeCoins(f, "bat")
	f.economy.Drops.Ordinary = corpseOdds{Gear: 10000}
	f.economy.Drops.Starter = f.economy.Drops.Ordinary
	bat := f.foe("mill_bat")
	cut := f.economy.Drops.CookingCuts[bat.Kind]
	cut.Percent = 100
	f.economy.Drops.CookingCuts[bat.Kind] = cut
	wings := f.count(cut.Item)
	start, xp, n := f.Gold, f.Progress.XP, len(f.Equipment)
	bat.point = f.anchor().add(point{8, 0})
	f.hit(bat, 0, bat.HP, "link")
	if f.AutoLoot || f.Gold != start || f.Progress.XP <= xp || len(f.Equipment) != n || len(f.Drops) != 1 {
		t.Fatal("kill should give XP only")
	}
	p := f.Drops[0]
	if p.Gold <= 0 || len(p.Items) != 2 || p.Items[1].ID != cut.Item || p.Items[1].Quantity != 1 {
		t.Fatal(p)
	}
	item := p.Items[0]
	checkLootLink(t, f, bat.ID, p.ID)
	act := func(choice string) { f.step(fieldCommand{Action: "loot:" + p.ID + ":" + choice}, f.last) }
	act("all")
	if f.Gold != start || len(f.Drops) != 1 {
		t.Fatal("remote pickup")
	}
	f.Drops[0].point = f.anchor()
	act("unknown")
	act("gold")
	act("gold")
	if f.Gold != start+p.Gold || len(f.Equipment) != n || len(f.Drops) != 1 {
		t.Fatal("duplicate payout")
	}
	path := filepath.Join(t.TempDir(), "loot.json")
	reload := func() {
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
	}
	reload()
	if len(f.Drops) != 1 || f.Drops[0].Gold != 0 || len(f.Drops[0].Items) != 2 || f.Drops[0].Items[0].ID != item.ID || f.Drops[0].Items[1].ID != cut.Item {
		t.Fatal("lost partial pile")
	}
	checkLootLink(t, f, bat.ID, p.ID)
	act(item.ID)
	if f.count(cut.Item) != wings || len(f.Drops) != 1 || len(f.Drops[0].Items) != 1 || f.Drops[0].Items[0].ID != cut.Item {
		t.Fatal("gear pickup took the cooking ingredient")
	}
	checkLootLink(t, f, bat.ID, p.ID)
	act(cut.Item)
	checkLootLink(t, f, bat.ID, "")
	act("all")
	if f.Gold != start+p.Gold || len(f.Equipment) != n+1 || f.Equipment[n].ID != item.ID || f.count(cut.Item) != wings+1 || len(f.Drops) != 0 {
		t.Fatal("lost or duplicated gear")
	}
	near := f.drop(lootPile{point: f.anchor(), Gold: 4})
	f.step(fieldCommand{Action: "loot-auto:on"}, f.last)
	reload()
	if !f.AutoLoot || len(f.Drops) != 1 || f.Gold != start+p.Gold {
		t.Fatal("toggling or loading took unselected loot")
	}
	f.step(fieldCommand{Action: "loot:" + near + ":all"}, f.last)
	id := f.drop(lootPile{point: bat.point, Gold: 9})
	if id == "" || f.Gold != start+p.Gold+4 || len(f.Drops) != 1 {
		t.Fatal("ranged drop paid before approach")
	}
	f.warp(bat.point)
	f.step(fieldCommand{}, f.last)
	if f.Gold != start+p.Gold+4 || len(f.Drops) != 1 {
		t.Fatal("approach took unselected loot")
	}
	f.step(fieldCommand{Action: "loot:" + id + ":all"}, f.last)
	if f.Gold != start+p.Gold+13 || len(f.Drops) != 0 {
		t.Fatal("selected loot was not collected")
	}
	f.step(fieldCommand{Action: "loot-auto:off"}, f.last)
	reload()
	f.drop(lootPile{point: f.anchor(), Gold: 4})
	act("all")
	if len(f.Drops) != 1 || f.AutoLoot {
		t.Fatal("stale request took new pile")
	}
}
func TestLootOverflow(t *testing.T) {
	f := fresh(t)
	for i := 0; i < 100 && !f.bagFull(companyBag); i++ {
		f.rollGear("", 1)
	}
	if !f.bagFull(companyBag) {
		t.Fatal("fixture bag not full")
	}
	n, potions := len(f.Equipment), f.count("potion")
	f.drop(lootPile{point: f.anchor(), Items: []fieldItem{f.lootMaterial("potion", 2), f.rollItem("", 1)}})
	f.takeLoot(f.Drops[0].ID + ":all")
	if len(f.Drops) != 0 || len(f.Equipment) != n+1 || f.count("potion") != potions+2 {
		t.Fatal("lost overflow or stack")
	}
}

func TestLootAutoFullBagsReload(t *testing.T) {
	f := marchingTrio(t)
	for _, id := range f.Lineup[:f.Progress.Size] {
		for range f.freeSpaces(id) {
			g := f.rollItem("", 1)
			g.PackID = id
			f.Equipment = append(f.Equipment, g)
		}
	}
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	for id, bag := range f.frame(false).Storage.Packs {
		if bag.Used != bag.Capacity {
			t.Fatalf("expected a full %s bag, got %+v", id, bag)
		}
	}

	gold, potions := f.Gold, f.count("potion")
	old, next := f.rollItem("", 1), f.rollItem("", 2)
	want := append(slices.Clone(f.Equipment), old, next)
	id := f.drop(lootPile{point: f.anchor(), Gold: 7, Items: []fieldItem{old, f.lootMaterial("potion", 2)}})
	f.step(fieldCommand{Action: "loot:" + id + ":gold"}, f.last)
	if len(f.Drops) != 1 || f.Drops[0].Gold != 0 || len(f.Drops[0].Items) != 2 {
		t.Fatal("expected only the gold to be taken")
	}
	f.step(fieldCommand{Action: "loot-auto:on"}, f.last)
	second := f.drop(lootPile{point: f.anchor(), Name: "Scout", Gold: 4, Items: []fieldItem{next, f.lootMaterial("potion", 1)}})
	if len(f.Drops) != 2 || f.Gold != gold+7 || f.count("potion") != potions {
		t.Fatal("toggle or nearby drop took unselected loot")
	}
	path := filepath.Join(t.TempDir(), "full.json")
	reload := func() {
		t.Helper()
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		loaded, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		if delta := archiveDelta(f, loaded); delta != "" {
			t.Fatal("reload changed", delta)
		}
		if v := loaded.step(fieldCommand{Init: true}, loaded.last); len(v.LootReceipt) != 0 {
			t.Fatal("save retained receipt", v.LootReceipt)
		}
		f = loaded
	}
	reload()
	choice := fieldCommand{Action: "loot:" + id + ":all"}
	partial := f.step(choice, f.last)
	if !slices.Equal(partial.LootReceipt, []string{f.fitted(old).Name, f.material("potion").Name + " ×2"}) || strings.Contains(f.Progress.Message, "gold") {
		t.Fatal("partial pile receipt", f.Progress.Message)
	}
	if replay := f.step(choice, f.last); len(replay.LootReceipt) != 0 {
		t.Fatal("replayed receipt", replay.LootReceipt)
	}
	if len(f.Drops) != 1 || f.Drops[0].ID != second || f.Gold != gold+7 || f.count("potion") != potions+2 {
		t.Fatal("selection or replay affected another pile")
	}
	all := f.step(fieldCommand{Action: "loot:" + second + ":all"}, f.last)
	lines := []string{"+4 gold", f.fitted(next).Name, f.material("potion").Name}
	if all.LastLootGear != next.ID || !slices.Equal(all.LootReceipt, lines) || f.Progress.Message != "Looted Scout • "+strings.Join(lines, " • ") {
		t.Fatal("combined loot receipt", f.Progress.Message)
	}
	check := func(g *fieldSession) {
		t.Helper()
		if v := g.frame(true); v.LastLootGear != next.ID || !slices.Equal(v.LastLoot, lines) || len(v.LootReceipt) != 0 {
			t.Fatal("expected only the latest pickup in loot history", v.LastLoot, v.LootReceipt)
		}
		if v := g.frame(false); v.LastLootGear != "" || len(v.LastLoot) != 0 || len(v.LootReceipt) != 0 {
			t.Fatal("ordinary frame repeated pickup history or receipt", v.LastLoot, v.LootReceipt)
		}
		if !g.AutoLoot || len(g.Drops) != 0 || g.Gold != gold+11 || g.count("potion") != potions+3 {
			t.Fatal("wrong auto-loot state, gold or potion count")
		}
		if !slices.Equal(g.Equipment, want) || g.freeSpaces(companyBag) != -2 {
			t.Fatal("overflow gear lost, duplicated or routed into a full pack")
		}
	}
	check(f)
	if v := f.step(fieldCommand{Init: true}, f.last); len(v.LootReceipt) != 0 {
		t.Fatal("reconnect repeated receipt", v.LootReceipt)
	}
	reload()
	check(f)
}

func TestLootReceiptVaultReturn(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("inn").point)
	for range f.freeSpaces(companyBag) {
		f.rollGear("", 1)
	}
	piece := f.rollItem("weirguard_head", 1)
	id := f.drop(lootPile{point: f.anchor(), Items: []fieldItem{piece}})
	frame := f.step(fieldCommand{Action: "loot:" + id + ":all"}, f.last)
	if frame.LastLootGear != piece.ID || f.Equipment[len(f.Equipment)-1].PackID != "alden" {
		t.Fatal("expected full company bag to route the helm to Alden")
	}
	f.commerce("vault:deposit:" + piece.ID + ":alden")
	f = reloadOrders(t, f)
	if len(f.Vault) != 1 || f.frame(true).LastLootGear != piece.ID {
		t.Fatal("lost the receipt while the helm was in the vault")
	}
	f.commerce("vault:withdraw:" + piece.ID + ":alden")
	if len(f.Vault) != 0 || f.frame(true).LastLootGear != piece.ID || f.freeSpaces(companyBag) != 0 {
		t.Fatal("lost the receipt or overfilled the company bag on withdrawal")
	}
}

func TestLootReceiptIdentity(t *testing.T) {
	f := fresh(t)
	first, second := f.rollItem("", 1), f.rollItem("", 1)
	second.Name = first.Name
	f.storeGear(first)
	id := f.drop(lootPile{point: f.anchor(), Items: []fieldItem{second}})
	if v := f.step(fieldCommand{Action: "loot:" + id + ":all"}, f.last); v.LastLootGear != second.ID {
		t.Fatal("wrong item on receipt", v.LastLootGear)
	}
	f.Equipment = f.Equipment[:1]
	if v := f.frame(true); v.LastLootGear != "" || len(v.LastLoot) == 0 {
		t.Fatal("missing item should leave a text-only receipt", v.LastLootGear)
	}
	f.storeGear(second)
	id = f.drop(lootPile{point: f.anchor(), Gold: 1})
	if v := f.step(fieldCommand{Action: "loot:" + id + ":all"}, f.last); v.LastLootGear != "" || f.LastLootGear != "" || !slices.Equal(v.LootReceipt, []string{"+1 gold"}) {
		t.Fatal("gold kept previous item", v.LastLootGear, v.LootReceipt)
	}
}

func TestLootClassPreview(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	for _, lineage := range fresh(t).heroes {
		for _, career := range lineage.Paths {
			f, err := game.newField(fieldShared, "")
			if err != nil {
				t.Fatal(err)
			}
			pulse(f, fieldCommand{Action: "create:" + lineage.ID + ":" + career})
			item := f.rollItem("", 1)
			f.drop(lootPile{point: f.anchor(), Items: []fieldItem{item}})
			shown := f.frame(false).Loot[0].Items[0]
			h := f.hero(lineage.ID)
			want := ""
			if _, ok := f.economy.Regalia["class:"+h.ClassID]; ok {
				want = h.ClassID
			}
			if shown.Form != h.StarterProp || shown.Regalia != want || f.Drops[0].Items[0] != item {
				t.Fatal("wrong preview or mutated template", career, shown)
			}
			f.takeLoot(f.Drops[0].ID + ":all")
			if f.Progress.Message != "Picked up "+shown.Name {
				t.Fatal("wrong fitted name in receipt", career, f.Progress.Message)
			}
			found := false
			for _, got := range f.frame(false).Inventory {
				if got.ID == shown.ID {
					found = true
					if got.Name != shown.Name || got.Form != shown.Form || got.Regalia != shown.Regalia || got.Power != shown.Power || got.Armor != shown.Armor {
						t.Fatal(career, shown, got)
					}
				}
			}
			if !found {
				t.Fatal("missing pickup", career)
			}
		}
	}
}

func TestLootWaitsForPickupToRoute(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	p := lootPile{point: f.anchor(), Items: []fieldItem{f.rollItem("weirguard_head", 1)}}
	f.drop(p)
	if len(f.Equipment) != 0 {
		t.Fatal("unclaimed gear took a slot")
	}
	f.commerce("bag:route:on")
	f.takeLoot(f.Drops[0].ID + ":all")
	if len(f.Equipment) != 1 || f.Equipment[0].PackID != "alden" {
		t.Fatal("pickup ignored the new destination")
	}
	f.drop(lootPile{point: f.anchor(), Items: []fieldItem{f.rollItem("weirguard_head", 1)}})
	f.step(fieldCommand{Action: "loot-auto:on"}, f.last)
	if len(f.Drops) != 1 || len(f.Equipment) != 1 {
		t.Fatal("toggle moved unselected gear")
	}
	f.takeLoot(f.Drops[0].ID + ":all")
	if len(f.Equipment) != 2 || f.Equipment[1].PackID != "" {
		t.Fatal("duplicate took a dedicated slot")
	}
}

func TestBossRoomLoot(t *testing.T) {
	for _, tc := range []struct{ boss, door, exit string }{
		{"vault_belfry", "vault_seal", "vault_return"},
		{"vault_hound", "amber_arch", "amber_return"},
	} {
		t.Run(tc.boss, func(t *testing.T) {
			f := fresh(t)
			door, exit := f.place(tc.door), f.place(tc.exit)
			label := func(s fieldSite) string {
				opt, ok := f.siteAction(s)
				if !ok {
					t.Fatal("missing action", s.ID)
				}
				return opt.Label
			}
			f.questItem("bells", 2)
			f.questItem("amber:opened", 1)
			e := f.foe(tc.boss)
			at := e.point
			f.drop(lootPile{point: door.point, Gold: 2})
			if label(exit) != exit.Name || !strings.Contains(label(door), "Lv 7 boss") {
				t.Fatal("other room affected exit", label(exit), label(door))
			}
			f.warp(at)
			f.hit(e, 0, e.HP+100, "attack")
			id := e.LootID
			f.takeLoot(id + ":gold")
			f = reloadOrders(t, f)
			if label(exit) != "Exit · Loot remains" || !strings.HasPrefix(label(door), "Loot inside · Boss in ") {
				t.Fatal("lost partial loot warning", label(exit), label(door))
			}
			f.questSite(exit)
			f.questSite(door)
			if !strings.Contains(f.Progress.Message, "returns in") {
				t.Fatal("announced defeated boss", f.Progress.Message)
			}
			f.warp(at)
			if len(f.takeLoot(id+":all")) == 0 || label(exit) != exit.Name || !strings.HasPrefix(label(door), "Enter · Boss in ") {
				t.Fatal("stale warning", label(exit), label(door))
			}
		})
	}
}

func TestLootDoesNotFollowRespawn(t *testing.T) {
	f := fresh(t)
	guaranteeCoins(f, "bat")
	bat := f.foe("mill_bat")
	bat.point = f.anchor()
	f.hit(bat, 0, bat.HP, "link")
	first := f.Drops[0]
	for i := range f.Foes {
		if &f.Foes[i] == bat {
			f.advanceFoe(i, bat.Respawn+1)
			f.advanceFoe(i, 0.1) // Resume patrol at the spawn point.
			break
		}
	}
	if bat.HP <= 0 || bat.LootID != "" {
		t.Fatal("respawn kept the old link")
	}
	bat.point = f.anchor().add(point{50, 0})
	f.hit(bat, 0, bat.HP, "link")
	if len(f.Drops) != 2 || f.Drops[1].ID == first.ID || len(f.frame(false).Loot) != 1 {
		t.Fatal("piles moved, merged or leaked from another area")
	}
	f.step(fieldCommand{Action: "loot-auto:on"}, f.last)
	f.takeLoot(first.ID + ":all")
	if len(f.Drops) != 1 || f.Drops[0].ID == first.ID || f.Gold != first.Gold || bat.LootID != f.Drops[0].ID {
		t.Fatal("remote pile collected on toggle")
	}
	f.warp(bat.point)
	f.step(fieldCommand{}, f.last)
	if len(f.Drops) != 1 || bat.LootID != f.Drops[0].ID {
		t.Fatal("returning removed unselected loot")
	}
	f.takeLoot(bat.LootID + ":all")
	if len(f.Drops) != 0 || bat.LootID != "" {
		t.Fatal("pickup did not clear the remaining gold and link")
	}
}

func TestInspectLootDuringTravel(t *testing.T) {
	f := fresh(t)
	dest := f.foe("mill_bat").point
	f.Foes = nil
	near := f.drop(lootPile{point: f.anchor(), Gold: 4})
	far := f.drop(lootPile{point: dest, Gold: 7})
	pulse(f, fieldCommand{Go: true, point: dest, InspectLoot: near})
	if len(f.path) == 0 {
		t.Fatal("inspection overrode a new destination")
	}
	for _, id := range []string{"expired", far} {
		pulse(f, fieldCommand{InspectLoot: id})
		if len(f.path) == 0 {
			t.Fatal("invalid inspection cancelled travel", id)
		}
	}
	at, gold := f.anchor(), f.Gold
	pulse(f, fieldCommand{InspectLoot: near})
	pulse(f, fieldCommand{})
	if f.anchor() != at || len(f.path) != 0 || len(f.Drops) != 2 || f.Gold != gold {
		t.Fatal("inspection continued travel or collected loot", at, f.anchor())
	}
}

func TestLootWalkCancellation(t *testing.T) {
	f := fresh(t)
	at := f.foe("mill_bat").point
	f.Foes = nil
	id := f.drop(lootPile{point: at, Gold: 7})
	start := f.anchor()
	pulse(f, fieldCommand{Action: "approach-loot:" + id})
	stop := f.anchor()
	pulse(f, fieldCommand{StopLoot: id})
	if stop == start || f.anchor() != stop || len(f.path) != 0 || len(f.Drops) != 1 {
		t.Fatal("cancelled loot walk continued", start, stop, f.anchor())
	}
	pulse(f, fieldCommand{Action: "approach-loot:" + id})
	pulse(f, fieldCommand{StopLoot: "stale"})
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	if !f.inReach(at) || f.anchor().dist(at) < 2 || len(f.Drops) != 1 {
		t.Fatal("walk failed to stop on entering reach", f.anchor(), at)
	}
	pulse(f, fieldCommand{Go: true, point: start})
	pulse(f, fieldCommand{StopLoot: id})
	if len(f.path) == 0 {
		t.Fatal("stale cancellation stopped a subsequent walk")
	}
}

func TestLootWalkPatrolInterruption(t *testing.T) {
	f := fresh(t)
	guaranteeCoins(f, "bat")
	bat := f.foe("mill_bat")
	id := f.drop(lootPile{point: bat.point, Gold: 7})
	v := pulse(f, fieldCommand{Action: "approach-loot:" + id})
	if len(v.Path) == 0 || f.lootWalk == nil {
		t.Fatal("missing initial loot route")
	}
	waitFor(t, f, func() bool { return bat.Chasing })
	v = pulse(f, fieldCommand{})
	if !v.Combat || len(v.Path) != 0 || f.lootWalk != nil || len(v.Loot) != 1 || v.Loot[0].ID != id || v.Loot[0].Near {
		t.Fatal("expected an interrupted route with the original pile still visible", v.Path, v.Loot)
	}
	waitFor(t, f, func() bool { return f.inReach(bat.point) })
	f.hit(bat, tank, bat.HP, "link")
	v = pulse(f, fieldCommand{})
	if v.Combat || len(v.Path) != 0 || len(v.Loot) != 2 || !slices.ContainsFunc(v.Loot, func(p lootView) bool { return p.ID != id && p.Near }) {
		t.Fatal("expected nearby loot without resuming the interrupted walk", v.Path, v.Loot)
	}
}

func TestLootAutoRangedKill(t *testing.T) {
	f := fresh(t)
	guaranteeCoins(f, "bat")
	f.economy.Drops.Ordinary = corpseOdds{Gear: 10000}
	f.economy.Drops.Starter = f.economy.Drops.Ordinary
	f.AutoLoot = true
	bat := f.foe("mill_bat")
	gold, gear := f.Gold, len(f.Equipment)
	f.hit(bat, tank, bat.HP, "link")
	if len(f.Drops) != 1 || f.Gold != gold || len(f.Equipment) != gear {
		t.Fatal("auto-loot collected out of reach")
	}
	p := f.Drops[0]
	checkLootLink(t, f, bat.ID, p.ID)
	if !strings.Contains(f.Progress.Message, "Loot the body") || strings.Contains(f.Progress.Message, "[Y]") || strings.Contains(f.Progress.Message, " gold") {
		t.Fatal(f.Progress.Message)
	}
	pulse(f, fieldCommand{Action: "approach-loot:" + p.ID})
	waitFor(t, f, func() bool { return f.inReach(p.point) })
	pulse(f, fieldCommand{})
	if len(f.Drops) != 1 || f.Gold != gold || len(f.Equipment) != gear {
		t.Fatal("walking into range collected unselected loot")
	}
	pulse(f, fieldCommand{Action: "loot:" + p.ID + ":all"})
	if !f.inReach(p.point) || f.Gold != gold+p.Gold || len(f.Equipment) != gear+1 {
		t.Fatal("expected one gold and gear payout on selection")
	}
	checkLootLink(t, f, bat.ID, "")
}

func TestLootAutoMeleeKill(t *testing.T) {
	f := fresh(t)
	guaranteeCoins(f, "bat")
	if id := f.drop(lootPile{}); id != "" {
		t.Fatal("empty pile got an ID", id)
	}
	f.AutoLoot = true
	f.economy.Drops.Ordinary = corpseOdds{Potion: 10000, Gear: 10000}
	f.economy.Drops.Starter = f.economy.Drops.Ordinary
	potions := f.count("potion")
	bat := f.foe("mill_bat")
	f.warp(bat.point)
	f.hit(bat, tank, bat.HP, "link")
	if len(f.Drops) != 1 || f.Gold != 0 {
		t.Fatal("melee kill collected unselected loot")
	}
	checkLootLink(t, f, bat.ID, f.Drops[0].ID)
	if f.count("potion") != potions || strings.Contains(f.Progress.Message, "Potion") {
		t.Fatal("premature potion payout", f.Progress.Message)
	}
	receipt := f.takeLoot(bat.LootID + ":all")
	if f.count("potion") != potions+1 || !slices.Contains(receipt, f.material("potion").Name) {
		t.Fatal("missing potion receipt", receipt)
	}
	checkLootLink(t, f, bat.ID, "")
	if len(f.Drops) != 0 || f.Gold == 0 {
		t.Fatal("selected loot left a pile or missed the payout")
	}
}

func TestLootSerialRecovery(t *testing.T) {
	f := fresh(t)
	save := filepath.Join(t.TempDir(), "piles.json")
	reload := func() {
		t.Helper()
		if err := f.save(save); err != nil {
			t.Fatal(err)
		}
		var err error
		f, err = testGame(t).newField(fieldShared, save)
		if err != nil {
			t.Fatal(err)
		}
	}
	pile := lootPile{point: f.anchor(), Gold: 2}
	for _, id := range []string{"drop-1", "drop-9", "drop-3", "gear-55", "drop-+23", "drop-098", "drop-9999999999999999999999"} {
		p := pile
		p.ID = id
		f.Drops = append(f.Drops, p)
	}
	f.LootSerial = 0
	reload()
	if got := f.drop(pile); got != "drop-10" {
		t.Fatal("missing counter", got)
	}
	f.LootSerial = 2
	reload()
	if got := f.drop(pile); got != "drop-11" {
		t.Fatal("stale counter", got)
	}
	f.LootSerial = math.MaxInt - 1
	reload()
	last := "drop-" + strconv.Itoa(math.MaxInt)
	if got := f.drop(pile); got != last {
		t.Fatal("advanced counter", got)
	}
	saved := slices.Clone(f.Drops)
	f.LootSerial = -1
	reload()
	if got := f.drop(pile); got != "drop-2" {
		t.Fatal("first free ID", got)
	}
	reload()
	if got := f.drop(pile); got != "drop-4" || len(f.Drops) != len(saved)+2 || !slices.EqualFunc(saved, f.Drops[:len(saved)], func(a, b lootPile) bool { return a.ID == b.ID }) {
		t.Fatal("lost saved IDs or order", got)
	}
}

func TestLootReleasesCollectedItems(t *testing.T) {
	f := fresh(t)
	here := f.anchor()
	away := here.add(point{8, 0})
	first := f.drop(lootPile{point: here, Items: []fieldItem{f.lootMaterial("potion", 1), f.rollItem("stonecut", 1)}})
	second := f.drop(lootPile{point: away, Gold: 3})
	third := f.drop(lootPile{point: here, Gold: 5})
	fourth := f.drop(lootPile{point: away, Gold: 7})
	fifth := f.drop(lootPile{point: here, Gold: 11})
	items, piles := f.Drops[0].Items, f.Drops
	gear := items[1]
	f.takeLoot(first + ":potion")
	if len(f.Drops[0].Items) != 1 || items[0] != gear || items[1] != (fieldItem{}) {
		t.Fatal("partial collection retained the discarded item or changed the gear")
	}
	f.takeLoot(first + ":all")
	if len(f.Drops) != 4 || piles[4].ID != "" || items[0] != (fieldItem{}) {
		t.Fatal("single collection retained references")
	}
	gold := f.Gold
	f.AutoLoot = true
	f.takeLoot(third + ":all")
	f.takeLoot(fifth + ":all")
	if len(f.Drops) != 2 || f.Drops[0].ID != second || f.Drops[1].ID != fourth || f.Gold != gold+16 {
		t.Fatal("automatic collection changed order or payout")
	}
	for _, p := range piles[len(f.Drops):] {
		if p.ID != "" || p.Items != nil {
			t.Fatal("automatic collection retained a pile")
		}
	}
}

func TestLootLegacyPile(t *testing.T) {
	f := fresh(t)
	guaranteeCoins(f, "bat")
	bat := f.foe("mill_bat")
	bat.point = f.anchor()
	f.hit(bat, tank, bat.HP, "link")
	bat.LootID = "" // Saves written before the link have no loot_id.
	path := filepath.Join(t.TempDir(), "legacy.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	checkLootLink(t, g, bat.ID, "")
	g.takeLoot(f.Drops[0].ID + ":all")
	if len(g.Drops) != 0 || g.Gold != f.Gold+f.Drops[0].Gold {
		t.Fatal("unlinked pile no longer collectible")
	}
}

func TestLootContractLink(t *testing.T) {
	f := contractParty(t, "mira")
	f.contractAction("mira")
	for i, stage := range f.contract("mira").Stages {
		if stage.Elite == "" {
			continue
		}
		f.Contract.Index = i
		f.spawnWave()
		for _, enemy := range f.contractEnemies() {
			if enemy.HP <= 0 {
				continue
			}
			name, at := enemy.Name, enemy.point
			f.hit(enemy, tank, enemy.HP, "link")
			if len(f.Drops) == 0 {
				continue
			}
			p := f.Drops[0]
			if p.Name != name || p.point != at {
				t.Fatal("champion loot moved to the restored patrol")
			}
			if f.Contract != nil {
				checkLootLink(t, f, enemy.ID, p.ID)
				f.leaveContract(false)
			}
			checkLootLink(t, f, enemy.ID, "")
			return
		}
	}
	t.Fatal("no champion loot")
}

func TestLootAbandonedWave(t *testing.T) {
	f := contractParty(t, "vara")
	f.AutoLoot = false
	f.contractAction("vara")
	f.Contract.Index = slices.IndexFunc(f.contract("vara").Stages, func(s contractStage) bool { return s.Elite != "" })
	f.spawnWave()
	champion := f.contractEnemies()[0]
	at := champion.point
	f.hit(champion, tank, champion.HP, "link")
	f.spawnWave()
	if len(f.Drops) != 1 || !f.Drops[0].ContractDrop {
		t.Fatal("missing previous wave loot")
	}
	f.leaveContract(false)
	if len(f.Drops) != 1 || f.Drops[0].ContractDrop || f.Drops[0].point != at {
		t.Fatal("abandoning should leave the pouch behind")
	}
	f.contractAction("vara")
	f.leaveContract(true)
	if f.Drops[0].point != at {
		t.Fatal("a later run moved an abandoned pouch")
	}
}

func TestLootContractBackupPickup(t *testing.T) {
	f := contractParty(t, "alden")
	id := f.story("alden").stepID(1)
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == id {
			e.HP = 0
			e.LootID = f.drop(lootPile{point: f.story("alden").Start, Gold: 2})
			break
		}
	}
	f.contractAction("alden")
	if f.Contract == nil || f.Contract.Backup[0].LootID == "" {
		t.Fatal("expected a pending patrol drop")
	}
	checkLootLink(t, f, id, "")
	f.takeLoot(f.Contract.Backup[0].LootID + ":all")
	if len(f.Drops) != 0 {
		t.Fatal("patrol drop unavailable")
	}
	f.leaveContract(false)
	checkLootLink(t, f, id, "")
}

func TestLootPreviewFollowsParty(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	item := f.rollItem("cragplate", 3)
	f.drop(lootPile{point: f.anchor(), Items: []fieldItem{item, f.lootMaterial("potion", 2)}})
	preview := func() fieldItem {
		t.Helper()
		v := f.frame(false)
		if len(v.Loot) != 1 || !v.Loot[0].Near || v.Loot[0].Items[0].GearDetails == nil || v.Loot[0].Items[1].GearDetails != nil {
			t.Fatalf("missing preview or compared a material: %+v", v.Loot)
		}
		if f.Drops[0].Items[0] != item {
			t.Fatal("preview changed the saved roll")
		}
		return v.Loot[0].Items[0]
	}
	blocked := preview()
	if blocked.Requirement == "" || blocked.Change != nil || blocked.LootWearer != "" || blocked.LootReplaces != "" {
		t.Fatal("armor proficiency was ignored", blocked)
	}
	f.unlock("brin")
	f.swap("brin")
	g := preview()
	if g.Requirement != "" || g.Change == nil || g.Change.Protection == "" || g.LootWearer != f.hero("brin").Name || g.LootReplaces != "" {
		t.Fatal("wrong replacement tank", g)
	}
	other := healer
	f.Members[other] = f.anchor()
	pulse(f, fieldCommand{Leader: &other})
	after := preview()
	if f.Leader != other || after.LootWearer != g.LootWearer || after.Change == nil || *after.Change != *g.Change {
		t.Fatal("changing leader redirected tank armor", after)
	}
	f.Members[other] = f.Drops[0].add(point{6, 0})
	v := f.frame(false)
	if len(v.Loot) != 1 || v.Loot[0].Near || v.Loot[0].Items[0].GearDetails != nil {
		t.Fatal("out of reach pile exposed comparison")
	}
}

func TestLootPreviewCharm(t *testing.T) {
	f := fresh(t)
	item := f.rollItem("sunrise", 2)
	f.drop(lootPile{point: f.anchor(), Items: []fieldItem{item}})
	g := f.frame(false).Loot[0].Items[0]
	if g.GearDetails == nil || g.CombatEffect == "" || g.CombatEffect != f.trinketDetail(item) || g.SocketHint != "" || g.EnchantHint != "" {
		t.Fatalf("wrong charm details %+v", g.GearDetails)
	}
}

func prepareLootSwap(f *fieldSession) {
	f.unlock("brin")
	f.swap("brin")
	for _, base := range []string{"weirguard_head", "bracken", "crag_legs"} {
		f.rollGear(base, 4)
		f.commerce("equip:" + f.Equipment[len(f.Equipment)-1].ID)
	}
}

func TestLootPreviewSetSwap(t *testing.T) {
	f := fresh(t)
	prepareLootSwap(f)
	item := f.rollItem("crag_head", 4)
	id := f.drop(lootPile{point: f.anchor(), Items: []fieldItem{item}})
	g := f.frame(false).Loot[0].Items[0]
	if g.GearDetails == nil || g.Change == nil || g.Change.Loss != "Weirguard 2pc" || g.Change.Gain != "Crag 2pc" {
		t.Fatalf("missing set thresholds %+v", g.GearDetails)
	}
	if g.LootReplaces != f.Equipment[0].Name || !strings.HasPrefix(g.SetSummary, "1 worn") || g.Modifiers == "" || g.SalvageHint != "" || g.UpgradeHint != "" {
		t.Fatalf("wrong comparison details %+v", g.GearDetails)
	}
	f.takeLoot(id + ":all")
	v := f.frame(false)
	got := v.Inventory[len(v.Inventory)-1]
	if got.LootReplaces != "" || got.SetSummary != g.SetSummary || got.Modifiers != g.Modifiers {
		t.Fatal("inventory details disagree", g.GearDetails, got.GearDetails)
	}
	if got.ID != g.ID || got.Change == nil || *got.Change != *g.Change || got.Attributes != g.Attributes || got.AttributeHint != g.AttributeHint {
		t.Fatal("satchel and drop disagree", g.GearDetails, got.GearDetails)
	}
	if f.Equipment[len(f.Equipment)-1].GearDetails != nil {
		t.Fatal("pickup persisted comparison data")
	}
}

func lootContractAtReturn(t *testing.T, id string, auto bool) *fieldSession {
	t.Helper()
	f := contractParty(t, id)
	f.AutoLoot = auto
	f.contractAction(id)
	stages := f.contract(id).Stages
	start := slices.IndexFunc(stages, func(s contractStage) bool { return s.Elite != "" })
	if start < 0 {
		t.Fatal("no champion")
	}
	f.Contract.Index = start
	for i, stage := range stages[start:] {
		if f.Contract.Index != start+i {
			t.Fatal("failed to reach", stage.Objective)
		}
		f.warp(f.contractGoal().point)
		if stage.Seconds > 0 {
			f.contractSite(f.contractGoal())
			f.contractTick(stage.Seconds)
			continue
		}
		for range max(1, stage.Waves) {
			f.spawnWave()
			for _, e := range f.contractEnemies() {
				if e.HP > 0 {
					f.hit(e, tank, e.HP, "link")
				}
			}
		}
		if i == 0 && (len(f.Drops) != 1 || !f.inReach(f.Drops[0].point)) {
			t.Fatal("missing champion drop at the kill site")
		}
	}
	if f.Contract == nil || !f.Contract.Ready || f.anchor() == f.rules.Spawn {
		t.Fatal("expected to stay in the region until turn-in")
	}
	if !auto {
		path := filepath.Join(t.TempDir(), "contract.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		resumed, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = resumed
	}
	return f
}

func finishLootContract(t *testing.T, id string, auto bool) *fieldSession {
	t.Helper()
	f := lootContractAtReturn(t, id, auto)
	v := f.frame(false)
	for range 550 {
		if f.Contract == nil {
			break
		}
		if v.Council != nil {
			for _, hint := range []string{"Choose a relic", "Next contract · Lv 8", "glowing pouch", "Juniper Apothecary", "Alchemy 2", "1 Bell ash", "1 Wild sage"} {
				if !strings.Contains(v.Council.Question, hint) {
					t.Fatalf("missing %q in %q", hint, v.Council.Question)
				}
			}
		}
		v = pulse(f, contractTurnIn(t, f, v))
	}
	if f.Contract != nil || f.anchor() != f.rules.Spawn || f.Marks["contract:"+id] != 1 {
		t.Fatal("expected return to camp after turn-in")
	}
	return f
}

func TestLootReturningChampions(t *testing.T) {
	f := contractParty(t, "brin")
	f.AutoLoot = true
	ash := f.economy.Hunts.Ash.ID
	for i := range 8 {
		f.contractAction("brin")
		if f.Contract == nil {
			t.Fatal("contract unavailable")
		}
		d := f.contract("brin")
		f.Contract.Index = len(d.Stages) - 1
		f.nextContractStage()
		host := f.contractGoal()
		f.warp(host.point)
		f.contractSite(host)
		if strings.Contains(f.contractCard().Question, "pouch") {
			t.Fatal("promised a pouch from another run")
		}
		enemy := f.contractEnemies()[0]
		enemy.LootID = f.drop(lootPile{point: host.point, Name: d.Stages[f.Contract.Index].Elite, Items: []fieldItem{f.lootMaterial(ash, 1)}})
		f.leaveContract(true)
		if len(f.Drops) != i+1 || f.count(ash) != 0 {
			t.Fatal("unrequested loot collection")
		}
		p := f.Drops[i]
		if !f.inReach(p.point) {
			t.Fatal("pouch out of reach", p)
		}
		for _, prior := range f.Drops[:i] {
			if p.dist(prior.point) < 1. {
				t.Fatal("crowded camp pouches", p.point, prior.point)
			}
		}
	}
	id := f.Drops[3].ID
	f.takeLoot(id + ":all")
	f.takeLoot(id + ":all")
	if len(f.Drops) != 7 || f.count(ash) != 1 {
		t.Fatal("pickup must take the selected pouch once")
	}
}

func TestLootChampionReturnsToCamp(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		champion := slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
		t.Run(d.ID, func(t *testing.T) {
			f := finishLootContract(t, d.ID, false)
			ash := f.economy.Hunts.Ash.ID
			if len(f.Drops) != 1 || !f.inReach(f.Drops[0].point) || f.count(ash) != 0 {
				t.Fatal("expected a sealed pouch in reach at camp", f.Drops)
			}
			p := f.Drops[0]
			if p.Name != d.Stages[champion].Elite || len(p.Items) != 1 || p.Items[0].ID != ash {
				t.Fatal(p)
			}
			f.takeLoot(p.ID + ":" + ash)
			f.takeLoot(p.ID + ":all")
			if len(f.Drops) != 0 || f.count(ash) != 1 {
				t.Fatal("manual pickup failed")
			}
			g := finishLootContract(t, d.ID, true)
			if len(g.Drops) != 1 || g.count(ash) != 0 {
				t.Fatal("champion pouch was collected without selection")
			}
			g.takeLoot(g.Drops[0].ID + ":all")
			if len(g.Drops) != 0 || g.count(ash) != 1 {
				t.Fatal("automatic pickup failed")
			}
		})
	}
}

func TestLootGuardianHomecoming(t *testing.T) {
	for _, mode := range []string{"manual", "auto", "partial", "claimed", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			f := fresh(t)
			f.AutoLoot = mode == "auto"
			d := f.story("rook")
			pulse(f, fieldCommand{Action: "story:" + d.ID})
			for step := range sentinel {
				playChapter(t, f, d, step)
				for _, pile := range slices.Clone(f.Drops) {
					f.warp(pile.point)
					f.takeLoot(pile.ID + ":all")
				}
			}
			pulse(f, fieldCommand{Action: "reply:approach:" + d.ID + ":watch"})
			e := f.foe(d.stepID(sentinel))
			if e == nil {
				t.Fatal("missing guardian")
			}
			f.warp(e.point)
			f.economy.Drops.Ordinary.Potion = 10000
			f.economy.Drops.Starter.Potion = f.economy.Drops.Ordinary.Potion
			f.economy.Drops.Elite.Potion = 10000
			f.hit(e, 0, e.MaxHP*10, "link")
			id := e.LootID
			if id == "" || len(f.Drops) != 1 || f.Drops[0].ID != id || f.Chapters[d.ID] != restoration {
				t.Fatal("missing guardian pile", f.Drops)
			}
			switch mode {
			case "claimed":
				f.takeLoot(id + ":all")
				if len(f.Drops) != 0 {
					t.Fatal("could not empty the original pile")
				}
			case "partial":
				f.takeLoot(id + ":gold")
				if len(f.Drops) != 1 || f.Drops[0].Gold != 0 || len(f.Drops[0].Items) == 0 {
					t.Fatal("expected items only")
				}
			}
			other := f.drop(lootPile{point: e.point, Name: e.Name, Gold: 1})
			before := slices.Clone(f.Drops)
			if !f.storyAction("story:leave") || !reflect.DeepEqual(f.Drops, before) {
				t.Fatal("leaving early must preserve loot at the fight")
			}
			f = reloadOrders(t, f)
			if !f.storyAction("story:" + d.ID) {
				t.Fatal("could not resume the story")
			}
			playChapter(t, f, d, restoration)
			f.warp(f.place(d.stepID(homecoming)).point)
			use(t, f, d.stepID(homecoming))
			if !reflect.DeepEqual(f.Drops, before) || f.Chapters[d.ID] != homecoming {
				t.Fatal("opening the homecoming card moved the loot", f.Drops)
			}
			if mode == "legacy" {
				f.Chapters[d.ID] = len(d.Steps)
				xp, gold := f.Progress.XP, f.Gold
				f = reloadOrders(t, f)
				if f.Progress.XP != xp || f.Gold != gold || !strings.Contains(f.Progress.Message, d.Chronicle.Guard+"’s pouch at camp") {
					t.Fatal("restoring the last chapter should return the pouch without paying again", f.Progress.Message)
				}
				atCamp := slices.Clone(f.Drops)
				f = reloadOrders(t, f)
				if !reflect.DeepEqual(f.Drops, atCamp) || f.Progress.XP != xp || f.Gold != gold {
					t.Fatal("a second reload repeated the homecoming")
				}
			} else {
				arrival := pulse(f, fieldCommand{Action: "reply:homecoming:" + d.ID})
				notice := strings.Contains(f.Progress.Message, "pouch at camp")
				if notice != (arrival.CampPouch != "") || !strings.Contains(arrival.Message, arrival.CampPouch) {
					t.Fatal("camp pouch notice differs from arrival", arrival.CampPouch, arrival.Message)
				}
				if mode != "claimed" && (!notice || !strings.Contains(f.Progress.Message, d.Chronicle.Guard)) {
					t.Fatal("missing camp pickup directions", f.Progress.Message)
				}
			}
			if f.anchor() != f.rules.Spawn || !f.completedOrigin(d.ID) || len(f.Drops) != len(before) {
				t.Fatal("homecoming lost or duplicated loot", f.Drops)
			}
			if !slices.ContainsFunc(f.Drops, func(p lootPile) bool {
				return p.ID == other && reflect.DeepEqual(p, before[len(before)-1])
			}) {
				t.Fatal("homecoming changed a different pile at the same spot")
			}
			if mode == "claimed" {
				if strings.Contains(f.Progress.Message, "pouch at camp") {
					t.Fatal("promised an empty pouch", f.Progress.Message)
				}
				return
			}
			if slices.ContainsFunc(f.Foes, func(foe foeState) bool { return foe.LootID == id }) {
				t.Fatal("guardian still owns the camp pouch")
			}
			want := before[0]
			index := slices.IndexFunc(f.Drops, func(p lootPile) bool { return p.ID == id })
			if index < 0 || !f.canLootFrom(f.rules.Spawn, f.Drops[index].point) {
				t.Fatal("guardian loot missing or out of reach at camp")
			}
			want.point = f.Drops[index].point
			if !reflect.DeepEqual(f.Drops[index], want) {
				t.Fatal("expected the same unclaimed loot within reach at camp", f.Drops)
			}
			coins, potions := f.Gold, f.count("potion")
			if len(f.takeLoot(id+":all")) == 0 || len(f.takeLoot(id+":all")) != 0 {
				t.Fatal("expected exactly one successful pickup")
			}
			if f.Gold != coins+want.Gold || f.count("potion") != potions+1 || len(f.Drops) != 1 || f.Drops[0].ID != other {
				t.Fatal("incorrect pickup or unrelated pile consumed", f.Drops)
			}
		})
	}
}

package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func (f *fieldSession) rollGear(base string, quality int) string {
	return f.rewardGear(base, quality, f.activeLevel())
}

func TestQuestGearOffer(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hermit").point)
	serial := f.Serial
	if !f.openQuestTopic("nettle") {
		t.Fatal("no nettle offer")
	}
	piece := f.questPiece("nettle", "")
	for _, status := range []string{"offer", "active"} {
		d := f.conversation().Errand
		if d.Status != status || !strings.Contains(d.Bonus, f.hero(f.Lineup[f.Leader]).Name) || !strings.Contains(d.Bonus, f.slotLabel(piece.Slot)) || f.Serial != serial {
			t.Fatal("expected a fitted preview without rolling a reward", d, piece.Name)
		}
		if status == "offer" {
			f.reply("reply:accept:nettle")
		}
	}
	if hint := f.questGearFit(piece, "", 15); !strings.Contains(hint, fmt.Sprintf("Requires Lv %d", f.wearTier(15).Minimum)) {
		t.Fatal("missing level", hint)
	}
}

func TestCareerRewards(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	for _, lineage := range fresh(t).heroes {
		for _, path := range lineage.Paths {
			t.Run(lineage.ID+"/"+path, func(t *testing.T) {
				f, err := game.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				f.Seed = 2048
				pulse(f, fieldCommand{Action: "create:" + lineage.ID + ":" + path})
				h := f.hero(lineage.ID)
				f.questGear("watch", "", 1, 1)
				for i := range 36 {
					if i == 1 {
						f.questGear("waterline", "", 1, 2)
					}
					f.rollGear("", 1)
					item := f.Equipment[len(f.Equipment)-1]
					if f.proficiency(h, item) != "" {
						t.Fatal("solo drop unusable", item)
					}
					if i == 0 && (item.Slot != "main_hand" || f.fitted(item).Form != h.StarterProp) {
						t.Fatal("opening weapon", item)
					}
					if i == 1 && (item.Slot != "body" || item.ArmorType != h.StarterArmor) {
						t.Fatal("opening armor", item, h)
					}
				}
				for quest, slot := range f.economy.Drops.QuestSlots {
					shown := f.questPiece(quest, "")
					row := journalEntry{ID: quest, Level: 1}
					serial := f.Serial
					f.previewQuestGear(&row, 1)
					if f.Serial != serial || row.Prize == nil || row.Prize.Name != shown.Name || row.Prize.Wearer != h.Name || row.Prize.Slot != slot || row.Prize.Rarity != "uncommon" || row.Prize.Minimum != 1 {
						t.Fatal("incorrect journal preview", quest, h.Title, row.Prize)
					}
					name := f.questGear(quest, "", 1, 1).Name
					item := f.Equipment[len(f.Equipment)-1]
					if item.Slot != slot || item.Rarity != "uncommon" || item.TemplateID != shown.ID || !strings.HasPrefix(name, shown.Name) || f.proficiency(h, item) != "" {
						t.Fatal("class quest reward mismatch", quest, h.Title, shown.Name, item)
					}
				}
				story := f.story(h.ID)
				offer := f.originDetails(story, "offer")
				if !strings.Contains(offer.Bonus, h.Name) || !strings.Contains(offer.Bonus, f.slotLabel(story.Chronicle.Reward)) || !strings.Contains(offer.Bonus, f.economy.StarterRewards.Heirloom) {
					t.Fatal("missing heirloom fit", offer)
				}
				ready := f.originDetails(story, "ready")
				n := len(f.Equipment)
				if f.chronicleReward(story).ID == "" || len(f.Equipment) != n+1 || f.chronicleReward(story).ID != "" {
					t.Fatal("expected exactly one heirloom")
				}
				heirloom := f.Equipment[n]
				if heirloom.Slot != story.Chronicle.Reward || heirloom.Rarity != "uncommon" || ready.Item != heirloom.Rarity+" "+f.fittedFor(heirloom, h).Name || f.proficiency(h, heirloom) != "" {
					t.Fatal("wrong heirloom", heirloom)
				}
				for _, id := range []string{f.contract(h.ID).Relic, f.contract(h.ID).Alternative} {
					shown := f.heroPrize(h.ID, id)
					got := f.awardHeroPrize(h.ID, id, 1)
					item := f.Equipment[len(f.Equipment)-1]
					if item.Rarity != f.economy.Rarities[1] || !strings.HasPrefix(got, shown.Name) || item.TemplateID != shown.ID || f.proficiency(h, item) != "" || item.OwnerID != "" {
						t.Fatal("class reward mismatch", id, got, item)
					}
				}
				f.Equipment = []fieldItem{heirloom}
				want := "neck"
				if heirloom.Slot == "neck" {
					want = "off_hand"
				}
				lamp := journalEntry{ID: "nettle", Level: 3}
				f.previewQuestGear(&lamp, 1)
				if lamp.Prize == nil || lamp.Prize.Slot != want || !strings.HasPrefix(f.questGearLabel(lamp.ID, 1), f.slotLabel(want)) {
					t.Fatal("wrong preview", lamp.Prize)
				}
				if want == "off_hand" && (lamp.Prize.Name != f.regalia(h).Off || lamp.Prize.Form != h.StarterProp) {
					t.Fatal("off-hand does not match main weapon", lamp.Prize)
				}
				f.questGear("bells", "", 1, 1)
				if f.questPiece(lamp.ID, "").Slot != "neck" {
					t.Fatal("already owns a usable off-hand")
				}
			})
		}
	}
}

func TestErrandGearAcrossCareers(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	for _, lineage := range fresh(t).heroes {
		for _, path := range lineage.Paths {
			t.Run(lineage.ID+"/"+path, func(t *testing.T) {
				f, err := game.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: "create:" + lineage.ID + ":" + path})
				h := f.hero(lineage.ID)
				for _, d := range f.storyDefs {
					choices := f.errandChoices(d)
					if len(choices) != 2 || choices[0].Comparison == choices[1].Comparison {
						t.Fatal("expected two distinct starter upgrades", d.ID, choices)
					}
					for i, option := range d.Detour.Rewards {
						g := f.errandGear(d, h, option)
						if choices[i].Slot != g.Slot || choices[i].ArmorType != g.ArmorType || choices[i].Role != g.Role || choices[i].Form != g.Form {
							t.Fatal("wrong reward artwork", d.ID, choices[i])
						}
						if g.Name != choices[i].Name || g.Icon != choices[i].Icon || g.Level != d.Detour.Level || g.Rarity != "uncommon" || g.Slot != option.Slot || g.Affix != option.Affix || f.proficiency(h, g) != "" || !strings.Contains(choices[i].Comparison, "+") {
							t.Fatal("bad reward", d.ID, g, choices[i])
						}
					}
				}
				d := f.story(h.ID)
				key := detourID(h.ID)
				host := f.place(stopID(h.ID, 0))
				f.warp(host.point)
				f.visitDetour(host)
				offer := f.conversation().Errand.Choices
				f.reply("reply:detour:" + h.ID + ":accept")
				f.Marks["lit:"+key] = 7
				if d.Detour.Mode == "order" {
					f.Marks["order:"+key] = len(d.Detour.Sequence)
				}
				ready := f.conversation()
				if !slices.Equal(ready.Errand.Choices, offer) || f.Serial != 0 {
					t.Fatal("offer changed", ready)
				}
				f.reply("reply:" + ready.Replies[0].ID)
				if f.Serial != 0 || len(f.Equipment) != 1 || f.Equipment[0].Name != offer[0].Name {
					t.Fatal("payout mismatch", f.Equipment)
				}
				f.commerce("equip:" + f.Equipment[0].ID)
				if !f.Equipment[0].Equipped || f.Equipment[0].OwnerID != h.ID || f.errandChoices(d)[0].Comparison != "No stat change" {
					t.Fatal("equip failed", f.Progress.Message)
				}
				file := filepath.Join(t.TempDir(), "errand.json")
				if err := f.save(file); err != nil {
					t.Fatal(err)
				}
				g, err := game.newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				if !g.done(key) || len(g.Equipment) != 1 || !g.Equipment[0].Equipped || g.Equipment[0].Name != offer[0].Name {
					t.Fatal("lost reward on reload")
				}
				g.rollGear("", 1)
				if g.Equipment[1].Slot != "main_hand" || g.Equipment[1].ID == g.Equipment[0].ID {
					t.Fatal("changed opening drop")
				}
			})
		}
	}
}

func TestWatchRewardAfterGloves(t *testing.T) {
	f := fresh(t)
	h := f.hero("alden")
	d := f.story(h.ID)
	if f.questPiece("watch", "").Slot != "hands" {
		t.Fatal("lost ordinary gloves")
	}
	for _, prize := range d.Detour.Rewards {
		if prize.Slot == "hands" {
			f.storeGear(f.errandGear(d, h, prize))
		}
	}
	expect := func(slot string) {
		t.Helper()
		piece := f.questPiece("watch", "")
		if piece.Slot != slot || !strings.HasPrefix(f.questGearLabel("watch", 1), f.slotLabel(slot)+" (") {
			t.Fatal("watch preview", slot, piece.Name, piece.Slot)
		}
	}
	expect("waist")
	f.commerce("equip:" + errandGearID(h.ID))
	f = reloadOrders(t, f)
	expect("waist")
	f.unlock("rook")
	f.Leader = striker
	expect("hands")
	f.Leader = tank
	item := f.questGear("watch", "", 1, 1)
	if item.Slot != "waist" || f.proficiency(h, item) != "" {
		t.Fatal("missing usable second slot", item.Name)
	}
	expect("hands")
}

func TestNettleHeirloomTerms(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(f.rules.Levels[5])
	f.Leader = healer
	h := f.hero(f.Lineup[f.Leader])
	gift := f.chronicleReward(f.story(h.ID))
	f.warp(f.place("hermit").point)
	f.commerce("equip:" + gift.ID)
	if !f.Equipment[0].Equipped || !f.openQuestTopic("nettle") {
		t.Fatal("expected a worn heirloom at Tor")
	}
	card := f.conversation()
	if card.Errand.Slot != "off_hand" {
		t.Fatal("off-hand missing on offer")
	}
	i := slices.IndexFunc(card.Batch, func(a answer) bool { return strings.HasPrefix(a.ID, "accept_all:") && strings.Contains(a.ID, "nettle") })
	if i < 0 {
		t.Fatal("missing group of offers", card.Batch)
	}
	f.reply("reply:" + card.Batch[i].ID)
	if f.Marks["accepted:nettle"] != 1 || f.Marks["heirloom_fit:nettle"] != 1 {
		t.Fatal("missing off-hand promise")
	}
	f = reloadOrders(t, f)
	f.questGear("bells", "", 2, 5)
	f.Leader = tank
	if piece := f.questPiece("nettle", ""); piece.Slot != "off_hand" || piece.Role != f.hero(f.Lineup[tank]).Role {
		t.Fatal("switching heroes changed the promised slot", piece)
	}
	f.Leader = healer
	if f.questPiece("nettle", "").Slot != "off_hand" {
		t.Fatal("a later reward changed the promised slot")
	}
	f.Equipment = f.Equipment[:1]
	delete(f.Marks, "heirloom_fit:nettle")
	for _, version := range []int{0, 1} {
		f.Marks["terms:nettle"] = version
		if f.questPiece("nettle", "").Slot != "neck" {
			t.Fatal("altered a previously accepted reward", version)
		}
	}
}

func TestQuestRewardSlots(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[10])
	for leader, id := range f.Lineup {
		f.Leader = leader
		for quest, slot := range f.economy.Drops.QuestSlots {
			for _, companion := range []string{"", f.Lineup[(leader+1)%len(f.Lineup)]} {
				wearer := id
				if companion != "" {
					wearer = companion
				}
				shown := f.questPiece(quest, companion)
				row := journalEntry{ID: quest, Companion: companion, Level: 8}
				f.previewQuestGear(&row, 1)
				if row.Prize == nil || row.Prize.Wearer != f.hero(wearer).Name || row.Prize.Name != shown.Name || row.Prize.Minimum != 6 {
					t.Fatal("wrong recipient or level", row.Prize)
				}
				before := len(f.Equipment)
				name := f.questGear(quest, companion, 1, 1).Name
				g := f.Equipment[before]
				if g.Rarity != f.economy.Rarities[1] || g.Level != 1 || g.Slot != slot || g.TemplateID != shown.ID || !strings.HasPrefix(name, shown.Name) || f.proficiency(f.hero(wearer), g) != "" {
					t.Fatal("quest reward mismatch", quest, wearer, name, g)
				}
				f.Equipment = f.Equipment[:before]
			}
		}
	}
	delete(f.economy.Drops.QuestSlots, "watch")
	if f.checkQuestRewards() == nil {
		t.Fatal("missing quest slot accepted")
	}
}

func TestReadyQuestGearPreview(t *testing.T) {
	for _, id := range []string{"watch", "waterline"} {
		t.Run(id, func(t *testing.T) {
			f := fresh(t)
			f.Seed, f.Serial = 2048, 12
			index := slices.IndexFunc(f.questBook, func(q questDef) bool { return q.ID == id })
			if index < 0 {
				t.Fatal("missing patrol quest")
			}
			q := f.questBook[index]
			f.questItem("done:"+q.After, 1)
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:accept:" + id) {
				t.Fatal("cannot accept patrol", f.Progress.Message)
			}
			for _, patrol := range q.Patrols {
				for range q.Goal / len(q.Patrols) {
					f.questKill(f.foe(patrol))
				}
			}
			wearingMatch := id == "waterline"
			if wearingMatch {
				delete(f.Marks, "terms:"+id)
				piece := f.questPiece(id, "")
				quality := f.questQuality(q)
				current := f.gearAtSerial(piece.ID, quality, quality, q.Level, f.Serial+1)
				current.ID = "matching-piece"
				f.storeGear(current)
				f.commerce("equip:" + current.ID)
				if !f.Equipment[0].Equipped {
					t.Fatal("cannot equip matching piece", f.Progress.Message)
				}
			}
			serial, count := f.Serial, len(f.Equipment)
			if !f.openQuestTopic(id) {
				t.Fatal("cannot open quest host")
			}
			c := f.conversation()
			if c == nil || c.Selected != id || c.Errand == nil || c.Errand.Status != "ready" {
				t.Fatal("missing ready preview", c)
			}
			name, bonus := c.Errand.Item, c.Errand.Bonus
			again := f.conversation()
			if again == nil || again.Errand == nil || again.Errand.Item != name || again.Errand.Bonus != bonus || f.Serial != serial || len(f.Equipment) != count {
				t.Fatal("reading the preview changed the reward")
			}
			if !strings.Contains(bonus, f.hero(f.Lineup[f.Leader]).Name) {
				t.Fatal("missing wearer", bonus)
			}
			f.reply("reply:complete:" + id)
			if !f.done(id) || len(f.Equipment) != count+1 || f.Serial != serial+1 {
				t.Fatal("expected one reward roll", f.Progress.Message)
			}
			g := f.Equipment[count]
			if receipt := f.conversation().Errand; receipt.GearID != g.ID || receipt.GearBag != "Company bag" {
				t.Fatal("missing quest gear destination", receipt)
			}
			if g.Affix == "" || name != g.Rarity+" "+f.fitted(g).Name {
				t.Fatal("preview differs from awarded gear", name, g)
			}
			p, a, m, h, w := f.memberBonuses(f.Leader)
			f.commerce("equip:" + g.ID)
			if !f.Equipment[count].Equipped {
				t.Fatal("cannot equip reward", f.Progress.Message)
			}
			p2, a2, m2, h2, w2 := f.memberBonuses(f.Leader)
			for stat, delta := range map[string]int{"power": p2 - p, "armor": a2 - a, "mana/s": m2 - m, "haste": h2 - h, "ward": w2 - w} {
				if delta != 0 && !strings.Contains(bonus, fmt.Sprintf("%+d %s", delta, stat)) {
					t.Fatalf("preview %q missing %d %s", bonus, delta, stat)
				}
			}
			if strings.Contains(bonus, "No stat change") != wearingMatch {
				t.Fatal("wrong comparison for current loadout", bonus)
			}
		})
	}
}

func TestFieldLootDistribution(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.Seed = 2048
	incompatible := 0
	for i := range 1000 {
		f.rollGear("", 0)
		if f.requirement(f.Equipment[i]) != "" {
			incompatible++
		}
	}
	if incompatible < 20 || incompatible > 150 {
		t.Fatalf("expected mostly usable gear and some trading stock, blocked %d", incompatible)
	}
	f.rollGear("cragplate", 2)
	if f.Equipment[1000].TemplateID != "cragplate" {
		t.Fatal("explicit craft redirected")
	}
	t.Logf("%d of 1000 unusable by starting party", incompatible)
}

func TestArmorPreview(t *testing.T) {
	for _, tc := range []struct {
		armor, delta int
		want         string
	}{
		{5, 1, "Normal hit · 1 → 2 absorbed"},
		{6, -1, "Normal hit · 2 → 1 absorbed"},
		{6, 1, "Absorb 2 · 2 armor to next point"},
		{7, 1, "Absorb 2 · 1 armor to next point"},
	} {
		if got := protectionPreview(tc.armor, tc.delta); got != tc.want {
			t.Fatalf("%+v got %q", tc, got)
		}
	}
}

func TestGearChangeMatchesActualStats(t *testing.T) {
	f := fresh(t)
	f.unlock("brin")
	f.swap("brin")
	f.Seed = 12
	for _, base := range []string{"weirguard_head", "bracken", "crag_legs", "crag_head", "cragplate", "stonecut", "weirguard_feet", "weirguard_legs", "weirguard_shoulders", "weirguard_waist", "weirguard_hands"} {
		f.rollGear(base, 4)
		item := f.Equipment[len(f.Equipment)-1]
		if item.TemplateID != base {
			t.Fatal("unknown template", base)
		}
		v := f.frame(false)
		g := v.Inventory[len(v.Inventory)-1]
		if g.Change == nil {
			t.Fatal("no comparison", base, g.Requirement)
		}
		d := g.Change
		if base == "crag_head" && (d.Loss != "Weirguard 2pc" || d.Gain != "Crag 2pc") {
			t.Fatal("wrong set comparison", d)
		}
		p, a, m := f.bonus(0)
		foe := f.foe("mill_bat")
		before := 100 - f.incomingDamage(foe, 0, 100, false, false)
		f.commerce("equip:" + item.ID)
		after := 100 - f.incomingDamage(foe, 0, 100, false, false)
		if d.Armor != 0 && d.Protection != protectionPreview(v.Party[0].Armor, d.Armor) {
			t.Fatalf("missing armor preview for %s: %+v", base, d)
		}
		if before != after && d.Protection != fmt.Sprintf("Normal hit · %d → %d absorbed", before, after) {
			t.Fatalf("%s promised %q but blocked %d then %d", base, d.Protection, before, after)
		}
		x, y, z := f.bonus(0)
		if d.Power != x-p || d.Armor != y-a || d.Mana != z-m {
			t.Fatalf("%s change=%+v actual=%d/%d/%d", base, d, x-p, y-a, z-m)
		}
		if f.Equipment[len(f.Equipment)-1].GearDetails != nil {
			t.Fatal("frame comparison persisted")
		}
	}
	f.swap("alden")
	f.rollGear("cragplate", 3)
	v := f.frame(false)
	for _, g := range v.Inventory {
		if g.Slot != "" && (g.OwnerID != "" || g.Requirement != "") && g.Change != nil {
			t.Fatal("invalid comparison for unavailable gear", g.Name)
		}
	}
}

func TestDropFillsPartyGapBeforeDuplicate(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.rollGear("stonecut", 1)
	f.rollGear("bracken", 1)
	template := f.classPiece(f.hero("alden"), "main_hand")
	f.rollGear("lantern", 1)
	redirected := f.partyDrop(template, 0)
	if redirected.Slot != "main_hand" || redirected.Role != "DPS" {
		t.Fatalf("did not cover an empty slot: %s", redirected.ID)
	}
	if f.partyDrop(template, 99).ID != template.ID {
		t.Fatal("lost unfiltered trade drops")
	}
	f.rollGear("starfall", 1)
	f.rollGear("linden", 1)
	if f.partyDrop(template, 0).ID != template.ID {
		t.Fatal("fully supplied party should receive upgrades")
	}
}

func TestOriginPatrolCoins(t *testing.T) {
	f := fresh(t)
	checked := 0
	for _, d := range f.storyDefs {
		for step, row := range d.Steps {
			if step != sentinel && !f.earlyStoryPatrol(d, step) {
				continue
			}
			e := foeState{fieldEnemy: fieldEnemy{ID: d.stepID(step), Kind: row[0], Level: 1}}
			spec := f.rules.Foes[e.Kind]
			ordinary := e
			ordinary.ID = "road"
			if step != sentinel {
				checked++
			}
			for n := 1; n <= spec.GoldEvery; n++ {
				f.Progress.Wins = n
				want := spec.Gold
				if step != sentinel {
					want = f.corpseGold(&ordinary, spec)
				}
				if got := f.corpseGold(&e, spec); got != want {
					t.Fatalf("%s win %d paid %d, want %d", e.ID, n, got, want)
				}
			}
		}
	}
	if checked != 2*len(f.storyDefs) {
		t.Fatal("expected two early patrols per origin", checked)
	}
}

func TestReplaySentinelCoins(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		e := foeState{fieldEnemy: fieldEnemy{ID: d.stepID(sentinel), Kind: d.Steps[sentinel][0], Level: 1}}
		spec := f.rules.Foes[e.Kind]
		ordinary := e
		ordinary.ID = "road"
		f.questItem("completed_origin:"+d.ID, 1)
		total := 0
		for win := 1; win <= spec.GoldEvery; win++ {
			f.Progress.Wins = win
			got := f.corpseGold(&e, spec)
			if want := f.corpseGold(&ordinary, spec); got != want {
				t.Fatalf("%s replay win %d paid %d, ordinary paid %d", e.ID, win, got, want)
			}
			total += got
		}
		if total != spec.Gold || spec.GoldEvery <= 1 {
			t.Fatal("expected a single ordinary coin payout across the replay cycle", d.ID, total)
		}
	}
}

func TestPartyDropsBeforeLooting(t *testing.T) {
	f := marchingTrio(t)
	tankWeapon := f.classPiece(f.hero(f.Lineup[tank]), "main_hand")
	first := f.rollLimitedItem(tankWeapon.ID, 1, 1, 1)
	id := f.drop(lootPile{point: f.anchor(), Items: []fieldItem{first}})
	check := func(member int) {
		t.Helper()
		h := f.hero(f.Lineup[member])
		opening := f.gearAtSerial("", 1, 1, 1, f.Serial+1)
		draw := f.partyDrop(tankWeapon, 0)
		for _, item := range []fieldItem{opening, draw} {
			if item.Slot != tankWeapon.Slot || item.Role != h.Role || f.proficiency(h, item) != "" {
				t.Fatalf("expected a weapon for %s, got %s", h.ID, item.Name)
			}
		}
	}
	check(striker)
	if f.partyDrop(tankWeapon, 99).ID != tankWeapon.ID || f.OpeningRolls != 0 || len(f.Equipment) != 0 || f.Drops[0].ID != id || f.Drops[0].Items[0] != first {
		t.Fatal("unfiltered trade drop, opening sequence or unclaimed item changed")
	}
	f = reloadOrders(t, f)
	check(striker)
	f.Drops[0].Items[0].Minimum = f.heroLevel(f.Lineup[tank]) + 1
	check(tank)
	f.Drops[0].Items[0] = first
	f.Drops[0].X += 4
	check(tank)
	f.Drops[0].point = f.anchor()
	if len(f.takeLoot(id+":all")) == 0 || len(f.Drops) != 0 || len(f.Equipment) != 1 || f.Equipment[0].ID != first.ID {
		t.Fatal("original weapon lost or duplicated on pickup")
	}
	check(striker)
}

func TestStarterCreatureRewards(t *testing.T) {
	f := fresh(t)
	f.Seed = 42
	bat := f.foe("mill_bat")
	for _, level := range []int{1, 2, 3, 4} {
		bat.Level = level
		f.Serial, f.OpeningRolls = 0, 0
		counts := map[string]int{}
		peak := 0
		for i := range 2000 {
			opening := f.OpeningRolls
			item := f.creatureGear(bat, i%3)
			counts[item.Rarity]++
			peak = max(peak, item.Power, item.Armor)
			if level <= 3 && item.Rarity != "common" && item.Rarity != "uncommon" {
				t.Fatal("excessive starter rarity", level, item)
			}
			if level <= 2 && peak > 3 {
				t.Fatal("excessive starter stats", level, item)
			}
			if level == 4 {
				f.Serial--
				f.OpeningRolls = opening
				if item != f.rollLimitedItem("", i%3, i%3, level) || item.Level != level {
					t.Fatal("higher level drop changed")
				}
			}
		}
		if counts["common"] == 0 || counts["uncommon"] == 0 || level == 4 && counts["rare"] == 0 || level >= 3 && peak <= 3 {
			t.Fatal("missing reward tier", level, counts, peak)
		}
		t.Logf("level %d peak %d %v", level, peak, counts)
	}
	bat.Level = 1
	f.Hunting = map[string]int{bat.ID: 1}
	for i := range 100 {
		item := f.creatureGear(bat, i%3)
		f.Serial--
		if item != f.rollLimitedItem("", i%3, i%3, bat.Level) {
			t.Fatal("elite drop changed")
		}
	}
}

func TestOpeningAlternatives(t *testing.T) {
	game := testGame(t)
	game.chooseFounder = true
	for _, origin := range fresh(t).heroes {
		for _, path := range origin.Paths {
			t.Run(origin.ID+"/"+path, func(t *testing.T) {
				f, err := game.newField(fieldShared, "")
				if err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: "create:" + origin.ID + ":" + path})
				h := f.hero(origin.ID)
				for _, slot := range []string{"main_hand", "body"} {
					f.rollGear(f.classPiece(h, slot).ID, 2)
					f.commerce("equip:" + f.Equipment[len(f.Equipment)-1].ID)
				}
				for _, slot := range []string{"off_hand", "legs"} {
					g := f.rollLimitedItem("", 0, 0, 1)
					f.storeGear(g)
					v := f.frame(false)
					index := slices.IndexFunc(v.Inventory, func(item fieldItem) bool { return item.ID == g.ID })
					if index < 0 || g.Slot != slot || v.Inventory[index].Change == nil {
						t.Fatal("missing wearable alternative", slot, g)
					}
					d := v.Inventory[index].Change
					if min(d.Power, d.Armor, d.Mana, d.Haste, d.Ward) < 0 || max(d.Power, d.Armor, d.Mana, d.Haste, d.Ward) == 0 {
						t.Fatal("not an upgrade", g.Name, d)
					}
					f.commerce("equip:" + g.ID)
				}
				for _, item := range f.Equipment {
					if !item.Equipped || item.OwnerID != origin.ID {
						t.Fatal("lost equipment", item.Name)
					}
				}
			})
		}
	}
}

func TestOpeningWearer(t *testing.T) {
	f := marchingTrio(t)
	f.Leader = healer
	h := f.hero(f.Lineup[f.Leader])
	check := func(role string) {
		t.Helper()
		item := f.gearAtSerial("", 0, 0, 1, f.Serial+1)
		if item.Role != role || item.Slot != "main_hand" || f.OpeningRolls != 0 {
			t.Fatal("unexpected weapon preview", role, item.Role, item.Slot)
		}
	}
	check(h.Role)
	f.rollGear(f.classPiece(h, "main_hand").ID, 1)
	check(f.hero(f.Lineup[tank]).Role)
	f.Equipment[0].PackID = f.Lineup[tank]
	check(h.Role)
	f.Equipment[0].PackID = h.ID
	check(f.hero(f.Lineup[tank]).Role)
	f.Equipment[0].Minimum = f.heroLevel(h.ID) + 1
	check(h.Role)
}

func TestOpeningLoadout(t *testing.T) {
	f := marchingTrio(t)
	for _, trial := range []struct{ slot, alternative string }{
		{"main_hand", "off_hand"},
		{"body", "legs"},
	} {
		preview := func(id, slot string) {
			t.Helper()
			h := f.hero(id)
			item := f.gearAtSerial("", 1, 1, 1, f.Serial+1)
			if item.Slot != slot || item.Role != h.Role || f.proficiency(h, item) != "" {
				t.Fatalf("wanted %s %s, got %s %s", id, slot, item.Role, item.Slot)
			}
		}
		for _, slot := range []string{trial.slot, trial.alternative} {
			for _, id := range f.Lineup[:3] {
				preview(id, slot)
				f.rollGear(f.classPiece(f.hero(id), slot).ID, 1)
			}
		}
		preview("alden", trial.slot)
		f.rollGear("", 1)
	}
	if f.OpeningRolls != 2 {
		t.Fatal("opening rolls changed on preview or fixed gear")
	}
}

func TestOpeningGear(t *testing.T) {
	f := fresh(t)
	f.Seed = 2048
	f.questGear("watch", "", 1, 1)
	f = reloadOrders(t, f)
	bat := f.foe("mill_bat")
	f.economy.Drops.Starter = corpseOdds{}
	f.rollCorpse(bat, &lootPile{})
	preview := f.gearAtSerial("", 1, 1, 1, f.Serial+1)
	if f.Serial != 1 || f.OpeningRolls != 0 || preview.Slot != "main_hand" {
		t.Fatal("quest gear, missed roll or preview spent the opening weapon", f.Serial, f.OpeningRolls, preview)
	}
	if item := f.rollLimitedItem("", 1, 1, 1); item != preview {
		t.Fatal("opening weapon changed", item, preview)
	}
	f.questGear("waterline", "", 1, 2)
	f = reloadOrders(t, f)
	f.economy.Drops.Starter = corpseOdds{Gear: 10000}
	var pile lootPile
	f.rollCorpse(f.foe("mill_bat"), &pile)
	if len(pile.Items) != 1 || pile.Items[0].Slot != "body" || f.OpeningRolls != 2 || f.Serial != 4 {
		t.Fatal("lost opening armor", pile.Items, f.OpeningRolls, f.Serial)
	}
	f.rollItem("", 0)
	if f.OpeningRolls != 2 {
		t.Fatal("opening progress did not stop")
	}
}

func TestOpeningGearMigration(t *testing.T) {
	f := fresh(t)
	for _, serial := range []int{0, 1, 2, 35} {
		var s expedition
		data := fmt.Appendf(nil, `{"Serial":%d}`, serial)
		if err := f.decodeExpedition(data, &s); err != nil || s.OpeningRolls != min(serial, 2) {
			t.Fatal("changed legacy opening progress", serial, s.OpeningRolls, err)
		}
	}
	for _, raw := range []string{`{"Serial":1,"opening_rolls":2}`, `{"Serial":3,"opening_rolls":-1}`, `{"Serial":4,"opening_rolls":3}`} {
		if f.decodeExpedition([]byte(raw), &expedition{}) == nil {
			t.Fatal("accepted invalid progress", raw)
		}
	}
}

func TestStarterKillReward(t *testing.T) {
	f := fresh(t)
	f.economy.Drops.Ordinary = corpseOdds{Gear: 10000, Uncommon: 10000}
	f.economy.Drops.Starter = f.economy.Drops.Ordinary
	f.Seed = 42
	f.Serial = 1
	bat := f.foe("mill_bat")
	f.hit(bat, 0, bat.HP, "link")
	item := f.Drops[0].Items[0]
	if item.Rarity != "uncommon" || max(item.Power, item.Armor) > 3 || item.Value != f.gearValue(1) {
		t.Fatal("opening kill reward", item)
	}
}

func TestVeteranCannotUpscaleValeGear(t *testing.T) {
	f := fresh(t)
	f.Seed = 42
	f.Serial = 1
	bat := f.foe("mill_bat")
	original := f.creatureGear(bat, 1)
	f.awardXP(f.rules.Levels[14])
	f.Serial, f.OpeningRolls = 1, 0
	if got := f.creatureGear(bat, 1); got != original || got.Level != 1 {
		t.Fatal("starter loot changed with company level", original, got)
	}
	f.questItem("done:letter", 1)
	f.questItem("accepted:watch", 1)
	f.questKill(bat)
	f.questKill(f.foe("stalker"))
	f.warp(f.place("warden").point)
	if !f.questAction("quest:watch") {
		t.Fatal("quest turn-in")
	}
	item := f.Equipment[len(f.Equipment)-1]
	if item.Level != 1 || item.Minimum != 1 {
		t.Fatal("starter reward scaled to veteran", item)
	}
}

func TestFirstClearPartyGear(t *testing.T) {
	f := marchingTrio(t)
	f.Seed = 2048
	f.OpeningRolls = len(f.economy.Drops.Opening)
	e := f.foe("vault_belfry")
	spec := f.rules.Foes[e.Kind]
	quality := f.siteQuality(e.ID, 2, spec.ClearEpicPercent)
	for serial := 10; serial <= 500; serial++ {
		f.Serial = serial - 1
		ordinary := f.gearAtSerial("", quality, quality, e.Level, serial)
		prize := f.bossGear(e, spec, 0)
		if f.Serial != serial || prize.ID != ordinary.ID || prize.Slot != ordinary.Slot || prize.Affix != ordinary.Affix || prize.Rarity != ordinary.Rarity || prize.Minimum != ordinary.Minimum {
			t.Fatal("changed the original roll", serial, ordinary, prize)
		}
		check := prize
		check.Minimum = 0
		if reason := f.requirement(check); reason != "" {
			t.Fatal("first clear incompatible", serial, reason, prize)
		}
		f.questItem("kill:"+e.Kind, 1)
		f.Serial = serial - 1
		if repeat := f.bossGear(e, spec, 0); repeat != ordinary {
			t.Fatal("rematch lost normal party odds", serial, repeat, ordinary)
		}
		delete(f.Marks, "kill:"+e.Kind)
	}
}

func TestValeBossGear(t *testing.T) {
	for _, id := range []string{"vault_belfry", "vault_hound"} {
		f := marchingTrio(t)
		e := f.foe(id)
		spec := f.rules.Foes[e.Kind]
		if spec.ClearEpicPercent != 10 {
			t.Fatal("missing normal clear odds", id)
		}
		epics := 0
		for seed := int64(1); seed <= 10000; seed++ {
			f.Seed = seed
			item := f.bossGear(e, spec, 0)
			if item.Level != e.Level || item.Rarity != "rare" && item.Rarity != "epic" {
				t.Fatal("unexpected boss item", id, item)
			}
			if item.Rarity == "epic" {
				epics++
			}
			if seed <= 100 && f.bossGear(e, spec, 0).Rarity != item.Rarity {
				t.Fatal("changing item order rerolled the boss tier", id)
			}
		}
		t.Logf("%s across 10000 seeds: %d rare, %d epic", id, 10000-epics, epics)
		if epics < 880 || epics > 1120 {
			t.Fatal("unexpected epic frequency", id, epics)
		}
		f.Tempest = true
		if item := f.bossGear(e, spec, f.rules.Tempest.Rarity); slices.Index(f.economy.Rarities, item.Rarity) < 3+f.rules.Tempest.Rarity {
			t.Fatal("tempest reward lost", id, item)
		}
	}
}

func TestBossRespawnRewards(t *testing.T) {
	for _, id := range []string{"vault_belfry", "vault_hound"} {
		f := fresh(t)
		f.Seed = 2048
		f.questItem("bells", 2)
		f.questItem("amber:opened", 1)
		baseGold := f.rules.Foes[f.foe(id).Kind].Gold
		f.warp(f.foe(id).point)
		kill := func() lootPile {
			t.Helper()
			i := slices.IndexFunc(f.Foes, func(a foeState) bool { return a.ID == id })
			e := &f.Foes[i]
			if e.HP == 0 {
				f.advanceFoe(i, e.Respawn+0.1)
				f.advanceFoe(i, 0.1)
			}
			f.hit(e, 0, e.HP, "attack")
			if len(f.Drops) != 1 || e.LootID == "" || e.LootID != f.Drops[0].ID {
				t.Fatal("missing boss loot", id, e.HP)
			}
			pile := f.Drops[0]
			f.Drops = nil
			return pile
		}
		first := kill()
		if first.Gold != baseGold || len(first.Items) == 0 || first.Items[0].Rarity != f.economy.Rarities[f.siteQuality(id, 2, 10)] {
			t.Fatal("first clear", id, first)
		}
		f = reloadOrders(t, f)
		gold, gear, rare, epic := 0, 0, 0, 0
		for range 100 {
			pile := kill()
			gold += pile.Gold
			for _, item := range pile.Items {
				if item.Slot == "" {
					continue
				}
				gear++
				if item.Rarity == "rare" {
					rare++
				}
				if slices.Index(f.economy.Rarities, item.Rarity) >= 3 {
					epic++
				}
			}
		}
		t.Logf("%s 100 repeats gold=%d gear=%d rare=%d epic or higher=%d", id, gold, gear, rare, epic)
		if gold != first.Gold*25 || gear == 0 || gear >= 100 || rare == 0 || epic != 0 {
			t.Error("repeat rewards", id)
		}
	}
}

func TestBossRewardObjectives(t *testing.T) {
	for _, test := range []struct{ id, quest, previous, npc string }{
		{"vault_belfry", "queen", "bells", "warden"},
		{"vault_hound", "vesper", "orchard", "hermit"},
	} {
		f := marchingTrio(t)
		e := f.foe(test.id)
		f.questItem("done:"+test.previous, 1)
		f.questItem("kill:"+e.Kind, 1)
		f.warp(f.place(test.npc).point)
		if f.fullBossReward(e) || !f.questAction("quest:accept:"+test.quest) || !f.fullBossReward(e) {
			t.Fatal("rematch terms", test.quest)
		}
		f = reloadOrders(t, f)
		e = f.foe(test.id)
		f.warp(e.point)
		f.hit(e, 0, e.HP, "attack")
		if f.fullBossReward(e) || len(f.Drops) != 1 || f.Drops[0].Gold != f.rules.Foes[e.Kind].Gold || f.Drops[0].Items[0].Rarity != f.economy.Rarities[f.siteQuality(test.id, 2, 10)] {
			t.Fatal("rematch should pay once before turn-in", test.quest)
		}
		f = reloadOrders(t, f)
		f.warp(f.place(test.npc).point)
		before := len(f.Equipment)
		if !f.questAction("quest:"+test.quest) || len(f.Equipment) != before+1 || f.Equipment[before].Rarity != "epic" || f.questAction("quest:"+test.quest) {
			t.Fatal("expected one guaranteed epic on turn-in", test.quest)
		}
	}
	f := diverCrew(t)
	e := f.foe(f.reprise.Boss)
	f.Replay = &bellRun{}
	if f.fullBossReward(e) {
		t.Fatal("untuned bells paid a full reward")
	}
	f.Replay.Tuned = true
	f.warp(e.point)
	f.hit(e, 0, e.HP, "attack")
	if !f.Replay.Ready || f.fullBossReward(e) || f.Drops[0].Gold != f.rules.Foes[e.Kind].Gold || slices.Index(f.economy.Rarities, f.Drops[0].Items[0].Rarity) < 3 {
		t.Fatal("reprise should pay once after tuning")
	}
}

func TestTempestRepeatRewards(t *testing.T) {
	f := diverCrew(t)
	f.Tempest = true
	f.economy.Drops.RepeatBoss.corpseOdds = corpseOdds{Gear: 10000, Uncommon: 10000, Rare: 10000}
	e := f.foe(f.reprise.Boss)
	f.warp(e.point)
	f.hit(e, 0, e.HP, "attack")
	p := f.Drops[0]
	if p.Gold != f.tempestGold(f.rules.Foes[e.Kind].Gold/4) || len(p.Items) < 2 || p.Items[1].Rarity != "epic" {
		t.Fatal("tempest repeat", p)
	}
	f.takeLoot(e.LootID + ":all")
	if f.count(f.rules.Tempest.Material) != f.rules.Tempest.Amount {
		t.Fatal("lost tempest materials")
	}
}

func TestDungeonPatrolLoot(t *testing.T) {
	f := fresh(t)
	f.Seed = 85481
	seen := map[string]bool{}
	for i := range f.Foes {
		e := &f.Foes[i]
		if seen[e.Kind] || !strings.HasPrefix(e.Kind, "lock_") && !strings.HasPrefix(e.Kind, "wake_") || f.elite(e) {
			continue
		}
		seen[e.Kind] = true
		spec := f.rules.Foes[e.Kind]
		base := f.rules.Foes[spec.Model]
		const kills = 10000
		coins, gold, piles, gear := 0, 0, 0, 0
		for win := 1; win <= kills; win++ {
			f.Progress.Wins = win
			p := lootPile{Gold: f.corpseGold(e, spec)}
			f.rollCorpse(e, &p)
			if p.Gold > 0 {
				coins++
				gold += p.Gold
			}
			if p.Gold > 0 || len(p.Items) > 0 {
				piles++
			}
			for _, item := range p.Items {
				if item.ID != "potion" {
					gear++
				}
			}
		}
		t.Logf("%s level %d per %d kills: %d piles, %d coin drops, %d gold, %d gear", e.Kind, e.Level, kills, piles, coins, gold, gear)
		if coins != kills/4 || gold != spec.Gold*kills || piles > kills*30/100 {
			t.Error("unexpected coin or loot frequency", e.Kind)
		}
		if base.Name == "" || base.OrdinaryGearPercent != spec.OrdinaryGearPercent {
			t.Error("gear rate differs from", spec.Model, e.Kind)
		}
	}
	if len(seen) < 7 {
		t.Fatal("missing patrols", seen)
	}
}

func TestCorpseOdds(t *testing.T) {
	f := fresh(t)
	f.Seed = 85481
	enemy := *f.foe("mill_bat")
	for _, trial := range []struct {
		kind     string
		level    int
		elite    bool
		expected corpseOdds
	}{
		{"bat", 1, false, corpseOdds{Gear: 150, Uncommon: 15, Potion: 100}},
		{"bat", 3, false, corpseOdds{Gear: 150, Uncommon: 15, Potion: 100}},
		{"bat", 4, false, corpseOdds{Gear: 150, Uncommon: 30, Rare: 2, Potion: 150}},
		{"slime", 5, false, corpseOdds{Gear: 150, Uncommon: 30, Rare: 2, Potion: 150}},
		{"wolf", 6, false, corpseOdds{Gear: 150, Uncommon: 30, Rare: 2, Potion: 150}},
		{"goblin", 4, false, corpseOdds{Gear: 300, Uncommon: 60, Rare: 4, Potion: 150}},
		{"wolf", 6, true, corpseOdds{Gear: 2000, Uncommon: 1000, Rare: 150, Potion: 500}},
		{"bat", 3, true, corpseOdds{Gear: 2000, Uncommon: 1000, Rare: 150, Potion: 500}},
	} {
		enemy.Kind, enemy.Level = trial.kind, trial.level
		expected := trial.expected
		if trial.elite {
			f.Hunting = map[string]int{enemy.ID: 1}
		} else {
			delete(f.Hunting, enemy.ID)
		}
		var counts corpseOdds
		piles, coinsOnly := 0, 0
		rule := f.rules.Foes[enemy.Kind]
		for n := 1; n <= 100000; n++ {
			f.Progress.Wins = n
			p := lootPile{Gold: f.corpseGold(&enemy, rule)}
			f.rollCorpse(&enemy, &p)
			if len(p.Items) > 0 || p.Gold > 0 {
				piles++
				if len(p.Items) == 0 {
					coinsOnly++
				}
			}
			for _, item := range p.Items {
				if item.ID == "potion" {
					counts.Potion++
					continue
				}
				counts.Gear++
				switch item.Rarity {
				case "rare":
					counts.Rare++
					counts.Uncommon++
				case "uncommon":
					counts.Uncommon++
				case "common":
				default:
					t.Fatal("unexpected gear", item)
				}
			}
		}
		t.Logf("100000 kills kind=%s level=%d elite=%v piles=%d coinsOnly=%d gear=%d uncommon=%d rare=%d potions=%d", trial.kind, trial.level, trial.elite, piles, coinsOnly, counts.Gear, counts.Uncommon-counts.Rare, counts.Rare, counts.Potion)
		if !trial.elite && trial.level <= 3 && (piles < 50000 || piles > 53000) {
			t.Fatal("starter piles should include coins on half of kills plus occasional items", piles)
		}
		for _, pair := range [][2]int{{counts.Gear, expected.Gear}, {counts.Uncommon, expected.Uncommon}, {counts.Rare, expected.Rare}, {counts.Potion, expected.Potion}} {
			delta := pair[0] - 10*pair[1]
			if delta*delta > 36*10*pair[1] {
				t.Fatalf("observed %d, expected %d", pair[0], 10*pair[1])
			}
		}
	}
}

func TestWildlifeCoins(t *testing.T) {
	f := fresh(t)
	f.Seed = 85481
	bat := f.foe("mill_bat")
	spec := f.rules.Foes[bat.Kind]
	for _, trial := range []struct {
		kind              string
		every, multiplier int
	}{
		{"bat", 8, 3}, {"slime", 8, 3}, {"wolf", 8, 3}, {"goblin", 4, 2},
	} {
		enemy := *bat
		enemy.Kind = trial.kind
		rule := f.rules.Foes[trial.kind]
		for _, level := range []int{1, 3, 4, 5} {
			enemy.Level = level
			multiplier := min(trial.multiplier, 1+max(0, level-3))
			budget := rule.Gold * multiplier
			paid, total, dry := 0, 0, 0
			const kills = 10000
			for n := 1; n <= kills; n++ {
				f.Progress.Wins = n
				gold := f.corpseGold(&enemy, rule)
				if gold != f.corpseGold(&enemy, rule) {
					t.Fatal("coin roll changed on replay", trial.kind)
				}
				if gold == 0 {
					dry++
					if dry > 2 {
						t.Fatal("too long between coin drops", trial.kind, n)
					}
				} else {
					if gold < budget/(trial.every/2) || gold > (budget+trial.every/2-1)/(trial.every/2) {
						t.Fatal("unexpected coin pile", trial.kind, level, gold)
					}
					paid++
					total += gold
					dry = 0
				}
				if n%2 == 0 && paid != n/2 {
					t.Fatal("expected one payout per pair", trial.kind, n, paid)
				}
				if n%trial.every == 0 && total != (n/trial.every)*budget {
					t.Fatal("changed total gold", trial.kind, level, n, total)
				}
			}
			t.Logf("%s level %d: %d payouts and %d gold in %d kills", trial.kind, level, paid, total, kills)
		}
	}
	f.Hunting = map[string]int{bat.ID: 1}
	if f.corpseGold(bat, spec) != spec.Gold {
		t.Fatal("named hunt payout changed")
	}
	delete(f.Hunting, bat.ID)
	f.economy.Drops.Ordinary = corpseOdds{}
	f.economy.Drops.Starter = f.economy.Drops.Ordinary
	f.Progress.Wins = 1
	for f.corpseGold(bat, spec) != 0 && f.Progress.Wins < 100 {
		f.Progress.Wins++
	}
	f.Progress.Wins--
	xp, serial := f.Progress.XP, f.LootSerial
	f.hit(bat, 0, bat.HP, "link")
	if bat.HP > 0 || f.Progress.XP <= xp || bat.LootID != "" || f.LootSerial != serial || len(f.Drops) != 0 || strings.Contains(f.Progress.Message, "Loot the body") || !strings.Contains(f.Progress.Message, "No loot") {
		t.Fatalf("empty kill gave wrong credit or loot: %s, %v", f.Progress.Message, f.Drops)
	}
}

func TestGatheringRewardTerms(t *testing.T) {
	for _, test := range []struct {
		id, npc, slot, current, previous string
	}{
		{"cloth", "farmer", "cloak", "", "uncommon"},
		{"nettle", "hermit", "neck", "uncommon", "rare"},
	} {
		for _, legacy := range []bool{false, true} {
			f := fresh(t)
			f.warp(f.place(test.npc).point)
			if !f.questAction("quest:accept:" + test.id) {
				t.Fatal("missing offer", test.id)
			}
			want := test.current
			if legacy {
				delete(f.Marks, "terms:"+test.id)
				want = test.previous
			}
			f = reloadOrders(t, f)
			rows := f.frame(false).Quests
			i := slices.IndexFunc(rows, func(q journalEntry) bool { return q.ID == test.id })
			if i < 0 || (rows[i].Prize == nil) != (want == "") || want != "" && rows[i].Prize.Rarity != want {
				t.Fatal("journal reward", test.id, want)
			}
			if test.id == "cloth" {
				f.give("flax", 2)
				weavePatch(t, f)
			} else {
				f.schoolAction("learn:Herbalism")
				for _, id := range []string{"moss", "moss_east"} {
					site := f.place(id)
					f.warp(site.point)
					if !f.useFacility(site, id) {
						t.Fatal("missing sprig", id)
					}
				}
				f.warp(f.place(test.npc).point)
			}
			before, serial := len(f.Equipment), f.Serial
			if !f.openQuestTopic(test.id) || f.conversation().Errand.Status != "ready" {
				t.Fatal("missing turn-in", test.id)
			}
			offer := f.conversation().Errand
			if (offer.Item == "") != (want == "") || !strings.HasPrefix(offer.Item, want) {
				t.Fatal("preview", test.id, offer.Item, want)
			}
			f.reply("reply:complete:" + test.id)
			f = reloadOrders(t, f)
			receipt := f.PaidQuests[test.id]
			if !f.done(test.id) || receipt.XP != offer.XP || receipt.Gold != offer.Gold {
				t.Fatal("receipt", test.id, receipt)
			}
			if want == "" {
				if len(f.Equipment) != before || f.Serial != serial || receipt.GearID != "" {
					t.Fatal("unexpected gear", receipt)
				}
			} else if len(f.Equipment) != before+1 || f.Equipment[before].Slot != test.slot || f.Equipment[before].Rarity != want || f.Equipment[before].ID != receipt.GearID {
				t.Fatal("gear", test.id, want, receipt)
			}
		}
	}
}

func TestDroverRewardTerms(t *testing.T) {
	for _, terms := range []struct {
		quest                         string
		level, kills, coins, rewardXP int
		slot, rarity                  string
	}{
		{"waterline", 2, 4, 14, 22, "feet", "uncommon"},
		{"drovers", 3, 5, 21, 34, "legs", "rare"},
	} {
		t.Run(terms.quest, func(t *testing.T) {
			quest := terms.quest
			for _, legacy := range []bool{false, true} {
				f := fresh(t)
				f.awardXP(f.rules.Levels[terms.level-1])
				for _, id := range []string{"letter", "watch", "waterline"} {
					if id == quest {
						break
					}
					f.questItem("done:"+id, 1)
				}
				f.warp(f.place("farmer").point)
				if !f.openQuestTopic(quest) || f.conversation().Errand.Bonus != "" {
					t.Fatal("new offer promises gear")
				}
				if legacy {
					f.questItem("accepted:"+quest, 1)
				} else if !f.questAction("quest:accept:" + quest) {
					t.Fatal("missing offer")
				}
				f = reloadOrders(t, f)
				rows := f.frame(false).Quests
				i := slices.IndexFunc(rows, func(q journalEntry) bool { return q.ID == quest })
				if i < 0 || (rows[i].Prize != nil) != legacy {
					t.Fatal("journal reward", legacy)
				}
				f.questItem("patrol:"+quest, terms.kills)
				if !f.openQuestTopic(quest) {
					t.Fatal("missing turn-in")
				}
				offer := f.conversation().Errand
				if offer.Status != "ready" || (offer.Bonus != "") != legacy || offer.Gold != terms.coins || offer.XP != terms.rewardXP {
					t.Fatal("wrong turn-in", legacy, offer)
				}
				before, serial, gold, xp := len(f.Equipment), f.Serial, f.Gold, f.Progress.XP
				f.reply("reply:complete:" + quest)
				f = reloadOrders(t, f)
				receipt := f.PaidQuests[quest]
				if !f.done(quest) || f.Gold != gold+terms.coins || f.Progress.XP != xp+terms.rewardXP || (receipt.GearID != "") != legacy {
					t.Fatal("payout", legacy, receipt)
				}
				if legacy {
					if len(f.Equipment) != before+1 || f.Equipment[before].Slot != terms.slot || f.Equipment[before].Rarity != terms.rarity || f.Equipment[before].ID != receipt.GearID {
						t.Fatal("lost promised gear", f.Equipment)
					}
				} else if len(f.Equipment) != before || f.Serial != serial {
					t.Fatal("new contract rolled gear")
				}
			}
		})
	}
}

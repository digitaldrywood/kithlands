package main

import (
	"os"
	"strings"
	"testing"
)

func TestMintRecut(t *testing.T) {
	f := mintPilot(t, true).f
	d := &f.secondToll.mint.Order
	r := &d.Recut
	f.questItem("done:salt_wages", 1)
	f.questItem(mintOrdered, 1)
	g := f.mintWeapon(d.affixes[0])
	g.Locked = true
	g.Upgrade = 1
	g.Power += f.economy.Artifice.Upgrades[0].Power
	for _, s := range f.economy.Artifice.Socket {
		g.Gem = s.Name
		g.Power += s.Power
		g.Armor += s.Armor
		g.Mana += s.Mana
		break
	}
	for _, s := range f.economy.Artifice.Enchant {
		g.Enchant = s.Name
		g.Power += s.Power
		g.Armor += s.Armor
		g.Mana += s.Mana
		break
	}
	f.storeGear(g)
	f.commerce("equip:" + g.ID)
	f.warpInFormation(f.place(d.Site).point)
	f.detourHost = d.Site
	f.questItem("done:shoal_light", 1)
	if f.mintRecutOpen() {
		t.Fatal("public band refit")
	}
	proposeTwenty(t, f)
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.Gold = r.Commission
	f.setCount("amber", 1)
	f.setCount("crystal", 0)
	original := f.mintOriginal()
	if original == nil || !original.Equipped || original.Gem == "" || original.Enchant == "" {
		t.Fatal("missing equipped original", original)
	}
	before := *original
	if err := f.restoreItems([]fieldItem{before}); err != nil {
		t.Fatal(err)
	}
	card := f.tollCard()
	if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Replies[0].Label, "225g") || card.Replies[0].Preview == "" {
		t.Fatal("missing price", card, f.heroLevel("alden"))
	}
	ticket := "reply:" + card.Replies[0].ID
	f.reply("reply:" + card.Replies[1].ID)
	f.reply(ticket)
	if f.Gold != r.Commission || *original != before || f.count("amber") != 1 {
		t.Fatal("charged for leaving")
	}
	f.detourHost = d.Site
	f.memories = append(f.memories, questDef{ID: "pending_stone", Item: "amber", Goal: 1})
	f.questItem("accepted:pending_stone", 1)
	f.reply(ticket)
	if f.Gold != r.Commission || len(f.tollCard().Replies) != 1 {
		t.Fatal("spent promised amber")
	}
	f.questItem("done:pending_stone", 1)
	f.Gold--
	f.reply(ticket)
	if f.count("amber") != 1 {
		t.Fatal("spent without funds")
	}
	f.Gold++
	f.Pinned = "salt_temper"
	f.reply(ticket)
	f.reply(ticket)
	if f.Gold != 0 || f.count("amber") != 0 || f.Pinned != "" || f.mintRecutOpen() || f.mintStampOpen() || original.Level != 20 || original.Power <= before.Power || original.Gem != before.Gem || original.Enchant != before.Enchant || original.Upgrade != before.Upgrade || original.OwnerID != before.OwnerID || !original.Equipped || !original.Locked || original.Haste != 2 || original.Affix != before.Affix {
		t.Fatal("lost improvements", before, *original)
	}
	if err := f.restoreItems([]fieldItem{*original}); err != nil {
		t.Fatal(err)
	}
	for i, w := range r.Watch {
		f.questItem(w.Mark, 1)
		if !f.mintStampOpen() {
			t.Fatal("watch recognition missing")
		}
		f.detourHost = d.Site
		card = f.tollCard()
		if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Replies[0].Label, w.Name) {
			t.Fatal("missing stamp", card)
		}
		ticket = "reply:" + card.Replies[0].ID
		f.reply(ticket)
		f.detourHost = d.Site
		f.reply(ticket)
		if f.mintStampOpen() || original.Upgrade != i+2 || f.Gold != 0 || f.Marks[w.receipt()] != 1 {
			t.Fatal("repeat stamp", original)
		}
	}
	if original.Haste != 2 || original.Ward != 1 || !strings.HasPrefix(f.fitted(*original).Name, r.Both) {
		t.Fatal("joint stamp lost")
	}
}

func TestTwinFinish(t *testing.T) {
	f := mintPilot(t, true).f
	proposeTwenty(t, f)
	d := &f.secondToll.mint.Order
	f.questItem(mintRecut, 1)
	for _, w := range d.Recut.Watch {
		f.questItem(w.Mark, 1)
		f.questItem(w.receipt(), 1)
	}
	for _, a := range d.affixes {
		g := f.mintWeapon(a)
		base, ok := f.equipmentTemplate(g)
		if !ok {
			t.Fatal("no weapon")
		}
		legacy := f.recutWeapon(g, base)
		gear := []fieldItem{legacy}
		for range 2 {
			if err := f.restoreItems(gear); err != nil {
				t.Fatal(err)
			}
			if gear[0].Haste+gear[0].Ward != 3 || min(gear[0].Haste, gear[0].Ward) != 1 || (gear[0].Haste == 2) != (a.Name == d.Haste) {
				t.Fatal("unexpected finish", gear[0])
			}
		}
		forged := gear[0]
		forged.ID = "gear-other"
		if f.validAttributes(forged, base) {
			t.Fatal("unearned bonus")
		}
	}
}

func TestMintRecutTrades(t *testing.T) {
	f := mintPilot(t, true).f
	d := &f.secondToll.mint.Order
	r := &d.Recut
	f.questItem("done:salt_wages", 1)
	f.questItem(mintOrdered, 1)
	proposeTwenty(t, f)
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.warpInFormation(f.place(d.Site).point)
	f.Gold = r.Personal
	f.setCount("crystal", 1)
	f.setCount("amber", 0)
	g := f.mintWeapon(d.affixes[1])
	f.storeGear(g)
	if f.mintRecutOpen() {
		t.Fatal("premature recut")
	}
	f.questItem("done:coal_interval", 1)
	all := f.Equipment
	f.Equipment = nil
	if f.mintRecutOpen() {
		t.Fatal("no original")
	}
	f.Equipment = all
	alternative := g
	alternative.ID = "gear-fitted"
	alternative.Level = 20
	alternative.Power += 3
	alternative.OwnerID = f.Lineup[f.Leader]
	alternative.Equipped = true
	base, _ := f.equipmentTemplate(alternative)
	f.assignAttributes(&alternative, base.Power > 0, false)
	f.Equipment = append(f.Equipment, alternative)
	h := f.Lineup[f.Leader]
	for _, trade := range r.Trades {
		s := f.Studies[h]
		s.Primaries = []string{trade}
		s.Practice = map[string]int{trade: 5}
		f.Studies[h] = s
		f.detourHost = d.Site
		card := f.tollCard()
		if card == nil || len(card.Replies) != 2 || !strings.Contains(card.Replies[0].Label, trade) || !strings.Contains(card.Replies[0].Label, "80g") || !strings.Contains(card.Replies[0].Label, "No upgrade") {
			t.Fatal(trade, card)
		}
		f.reply("reply:" + card.Replies[0].ID)
		if f.Gold != 0 || f.count("crystal") != 0 || f.tradeXP(trade) <= 5 || f.mintOriginal().Ward != 2 || f.mintOriginal().Equipped {
			t.Fatal("wrong artisan payoff", trade)
		}
		f.Gold = r.Personal
		f.setCount("crystal", 1)
		*f.mintOriginal() = g
		delete(f.Marks, mintRecut)
	}
}

func TestEarnedMintRecut(t *testing.T) {
	path := os.Getenv("KITHLANDS_MINT_RECUT")
	if path == "" {
		t.Skip("private reserve trial after Haul on the drydock or Orr at the Choir or camp, Rook or Mira wearing the fitted weapon")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, path, "mint")
	f := p.f
	d := &f.secondToll.mint.Order
	start := f.Elapsed
	choice := 0
	if f.shoalIsland(f.anchor()) == 4 {
		pierChoice(p.campaign, lightReturn, ":cross")
		p.route("salt_out", "salt_camp")
	} else if f.inChoir(f.anchor()) {
		choice = 1
		id := ""
		for _, e := range f.Foes {
			if e.ID == choirKeeper {
				id = e.LootID
				break
			}
		}
		if id == "" {
			t.Fatal("expected uncollected Orr loot")
		}
		stock := f.count("crystal")
		p.turn("approach-loot:" + id)
		for k := 0; k < 80 && f.lootWalk != nil; k++ {
			p.turn("")
		}
		p.turn("loot:" + id + ":all")
		if f.count("crystal") < stock+2 {
			t.Fatal("Orr's crystals missing")
		}
		pierChoice(p.campaign, choirReturn, ":home")
		pierChoice(p.campaign, coalHome, ":back")
	} else {
		choice = 1
		p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	}
	pierChoice(p.campaign, mintLift, ":descend")
	slot := choice + 1
	p.input(fieldCommand{Leader: &slot})
	hero := f.Lineup[f.Leader]
	kit := f.rewardLoadout(f.hero(hero))
	old := kit.worn[d.Slot]
	if f.Leader != slot || old.Level < 18 {
		t.Fatal("missing fitted comparison", hero, old)
	}
	t.Log("Prior", hero, old.Name, old.Level, kit.raw, old.Ward, old.Haste)
	for _, a := range d.affixes {
		g := f.mintWeapon(a)
		offers, clue := f.mintRefits(g)
		if len(offers) == 0 {
			t.Fatal("no comparison", clue)
		}
		t.Logf("Projected %s initial %s · recut %s", a.Name, rewardComparison(f.comparison(g, &kit)), rewardComparison(f.comparison(offers[0].item, &kit)))
	}
	p.visit(d.Site)
	if f.mintOrderOpen() {
		if p.v.Council == nil || len(p.v.Council.Replies) != 3 || !strings.Contains(p.v.Council.Replies[choice].Preview, "Recut") {
			t.Fatal("initial order missing", p.v.Council)
		}
		save("order")
		t.Log("Original", p.v.Council.Replies[choice])
		p.turn("reply:" + p.v.Council.Replies[choice].ID)
		p.visit(d.Site)
	}
	card := p.v.Council
	if card == nil || len(card.Replies) != 3 || !f.mintRecutOpen() {
		t.Fatal("missing recut", card)
	}
	save("pan")
	t.Log("Offer", card.Question, card.Clue, card.Replies)
	gold, stone := f.Gold, d.Recut.Stones[choice]
	held := f.count(stone)
	before := f.gearBonus(f.Lineup[f.Leader])
	p.turn("reply:" + card.Replies[choice].ID)
	if f.Gold != gold-d.Recut.Commission || f.count(stone) != held-1 || f.mintRecutOpen() {
		t.Fatal("no recut", p.v.Message)
	}
	if f.mintStampOpen() {
		p.visit(d.Site)
		save("watch")
		t.Log("Stamp", p.v.Council)
		p.turn("reply:" + p.v.Council.Replies[0].ID)
	}
	proposed := *f.mintOriginal()
	projected := f.comparison(proposed, &kit)
	p.turn("equip:" + mintWeaponID)
	if !f.mintOriginal().Equipped || f.mintStampOpen() {
		t.Fatal("equip failed")
	}
	after := f.gearBonus(f.Lineup[f.Leader])
	if after.Power-before.Power != projected.Power || after.Armor-before.Armor != projected.Armor || after.Mana-before.Mana != projected.Mana {
		t.Fatal("stale comparison", projected, before, after)
	}
	if max(projected.Power, projected.Armor, projected.Mana, projected.Haste, projected.Ward) <= 0 {
		t.Fatal("no upgrade", projected)
	}
	t.Logf("Mint %.1fs %dg→%dg %s %d→%d worn %+v → %+v %s", f.Elapsed-start, gold, f.Gold, stone, held, f.count(stone), before, after, f.fitted(*f.mintOriginal()).Name)
	trialCheckpoint(p, dir)
	save("worn")
}

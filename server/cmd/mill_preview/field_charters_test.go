package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCharterFreight(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
	f.Marks = map[string]int{}
	x := &f.economy.Exchange
	for _, path := range []int{1, 2} {
		for _, name := range f.economy.Professions {
			f.Trades[name] = 5 * (x.MasterLevel - 1)
			f.Marks["path:"+name] = path
		}
		fitted, freight := 0, 0
		for _, q := range x.Orders {
			if q.Level != x.MasterLevel {
				continue
			}
			f.warp(f.place(q.Merchant).point)
			f.Marks["route:"+x.Markets[q.Merchant].Region] = 6
			key := "order:" + q.ID
			delete(f.Refill, key)
			standard := 0
			for item, n := range q.Needs {
				f.give(item, 2*n)
				rate, _ := f.delivery(x.exports[item])
				standard += n * rate
			}
			card := f.orderQuote(q)
			offer := card.Charter
			_, seals := f.delivery(q)
			if !card.Ready || offer == nil || 2*offer.Gold < standard || offer.Gold != offer.GearGold+gearPrice(3, f.activeLevel())+1 || offer.GearGold < 0 {
				t.Fatal("freight underpriced", card, standard)
			}
			fitted += offer.GearGold
			freight += offer.Gold
			before, marks := f.Gold, f.Marks["seals"]
			f.commerce(offer.Freight.Command + ":stale")
			if f.Gold != before || f.Refill[key] != 0 {
				t.Fatal("invalid quote")
			}
			f.commerce(offer.Freight.Command)
			f.commerce(offer.Gear.Command)
			f.commerce(key)
			if f.Gold != before+offer.Gold || f.Marks["seals"] != marks+seals || len(f.Equipment) != 0 || f.Refill[key] != f.Elapsed+float64(q.Interval) {
				t.Fatal("freight payment or replay", card.ID)
			}
			for item, n := range q.Needs {
				if f.count(item) < n {
					t.Fatal("double consumption", item)
				}
			}
		}
		t.Logf("Level %d, path %d: per circuit %dg + %d epic pieces or %dg freight", f.level(), path, fitted, len(f.economy.Professions), freight)
	}
}

func TestCharterFitting(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.Foes = nil
	f.Marks = map[string]int{}
	x := &f.economy.Exchange
	count := 0
	for _, q := range x.Orders {
		if q.Level != x.MasterLevel {
			continue
		}
		for _, hero := range f.heroes {
			for _, path := range hero.Paths {
				h := f.specialize(hero, path)
				piece := f.classPiece(h, q.Slot)
				if piece.ID == "" || f.proficiency(h, piece) != "" {
					t.Fatal("unwearable reward", hero.ID, path, q.ID)
				}
			}
		}
		f.warp(f.place(q.Merchant).point)
		f.Marks["route:"+x.Markets[q.Merchant].Region] = 6
		f.Trades[q.Profession] = 45
		for id, n := range q.Needs {
			f.give(id, n)
		}
		signed := f.orderQuote(q).Charter
		if count == 0 {
			buyer := f.Lineup[f.Leader]
			f.commerce("bag:filter:" + buyer + ":manual")
			cash, marks := f.Gold, f.Marks["seals"]
			f.commerce(signed.Gear.Command)
			if len(f.Equipment) != 0 || f.Gold != cash || f.Marks["seals"] != marks {
				t.Fatal("accepted a stale pack destination")
			}
			f.commerce("bag:filter:" + buyer + ":any")
		}
		f.Leader = 1 - f.Leader
		f.commerce(signed.Gear.Command)
		if len(f.Equipment) != count {
			t.Fatal("stale leader")
		}
		wantPack := expectedDelivery(f, f.Lineup[f.Leader], q.Slot)
		current := f.orderQuote(q).Charter
		f.commerce(current.Gear.Command)
		count++
		if len(f.Equipment) != count {
			t.Fatal("missing gear", f.Progress.Message)
		}
		piece := f.Equipment[count-1]
		if piece.Slot != q.Slot || piece.PackID != wantPack || piece.Locked != (wantPack == "") || piece.Rarity != "rare" || f.requirement(piece) != "" {
			t.Fatal("wrong gear", q.ID, piece)
		}
	}
	file := filepath.Join(t.TempDir(), "charters.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	next, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range x.Orders {
		if q.Level == x.MasterLevel && next.Refill["order:"+q.ID] <= next.Elapsed {
			t.Fatal("lost deadline", q.ID)
		}
	}
	for i, g := range f.Equipment {
		if next.Equipment[i].PackID != g.PackID {
			t.Fatal("lost pack")
		}
	}
}

func TestCharterDuplicateStaysProtected(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.RouteLoot = true
	f.Marks = map[string]int{}
	x := &f.economy.Exchange
	for _, q := range x.Orders {
		if q.Level != x.MasterLevel {
			continue
		}
		f.warp(f.place(q.Merchant).point)
		f.Marks["route:"+x.Markets[q.Merchant].Region] = 6
		f.Trades[q.Profession] = 45
		for id, n := range q.Needs {
			f.give(id, n)
		}
		owner := f.Lineup[f.Leader]
		f.rollGear(f.classPiece(f.hero(owner), q.Slot).ID, 1)
		original := f.Equipment[0]
		if original.PackID != owner {
			t.Fatal("first spare did not reach the buyer")
		}
		card := f.orderQuote(q)
		if !card.Ready || card.Charter == nil || !strings.Contains(card.Charter.Gear.Detail, "company bag (locked)") {
			t.Fatal("missing overflow warning", q.ID)
		}
		f.commerce(card.Charter.Gear.Command)
		if len(f.Equipment) != 2 || f.Equipment[0] != original {
			t.Fatal("lost charter reward or displaced original")
		}
		reward := f.Equipment[1]
		if bagOwner(reward) != companyBag || !reward.Locked || reward.Slot != q.Slot || reward.Rarity != "rare" {
			t.Fatal("incorrect charter fallback", reward)
		}
		f.commerce("bag:sort")
		f.commerce("sell:" + reward.ID)
		f.commerce("salvage:" + reward.ID)
		if len(f.Equipment) != 2 || f.Equipment[1] != reward {
			t.Fatal("locked reward lost")
		}
		return
	}
	t.Fatal("no master charter to test")
}

type charterResult struct{ gold, xp, seals int }

func (r *charterResult) add(delta charterResult) {
	r.gold += delta.gold
	r.xp += delta.xp
	r.seals += delta.seals
}
func settleCharter(t *testing.T, f *fieldSession, order commission, mode string, n int) charterResult {
	t.Helper()
	f.warp(f.place(order.Merchant).point)
	f.Gold = 0
	before, seals := f.tradeXP(order.Profession), f.Marks["seals"]
	for k, count := range order.Needs {
		f.give(k, count*n)
	}
	for range n {
		card := f.orderQuote(order)
		if !card.Ready {
			t.Fatal(order.ID, card.Progress)
		}
		cmd := "order:" + order.ID
		switch mode {
		case "freight":
			cmd = card.Charter.Freight.Command
		case "gear":
			cmd = card.Charter.Gear.Command
		}
		f.commerce(cmd)
		if f.orderQuote(order).Ready {
			t.Fatal("missing cooldown", order.ID)
		}
		if mode == "gear" {
			if len(f.Equipment) != 1 {
				t.Fatal(order.ID, f.Progress.Message)
			}
			piece := f.Equipment[0]
			if piece.Rarity != "epic" || piece.Slot != order.Slot || piece.Value != gearPrice(3, 15) {
				t.Fatal(order.ID, piece)
			}
			if piece.Locked {
				f.commerce("lock:" + piece.ID + ":0")
			} else {
				f.commerce("unpack:" + piece.PackID + ":" + piece.ID)
			}
			f.commerce("sell:" + piece.ID)
			if len(f.Equipment) != 0 {
				t.Fatal(order.ID, f.Progress.Message)
			}
		}
		f.Elapsed += float64(order.Interval)
	}
	return charterResult{f.Gold, f.tradeXP(order.Profession) - before, f.Marks["seals"] - seals}
}

func TestCharterSettlement(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Progress.XP = f.rules.Levels[14]
	f.Marks = map[string]int{}
	x := &f.economy.Exchange
	for _, path := range []int{1, 2} {
		for _, name := range f.economy.Professions {
			f.Trades[name] = 45
			f.Marks["path:"+name] = path
		}
		for _, market := range x.Markets {
			f.Marks["route:"+market.Region] = 6
		}
		var regular, freight, resold charterResult
		cargo := 0
		for _, q := range x.Orders {
			if q.Level != x.MasterLevel {
				continue
			}
			export := charterResult{}
			for k, count := range q.Needs {
				cargo += 2 * count * f.localBid(f.material(k), q.Merchant)
				export.add(settleCharter(t, f, x.exports[k], "ordinary", count))
			}
			cash, gear := settleCharter(t, f, q, "freight", 2), settleCharter(t, f, q, "gear", 2)
			if cash.gold*100 < export.gold*105 || gear.gold != cash.gold-2 || gear.gold <= export.gold || cash.xp <= 0 || cash.xp >= export.xp || cash.xp != gear.xp || cash.seals != gear.seals || cash.seals != export.seals {
				t.Fatal(q.ID, path, export, cash, gear)
			}
			regular.add(export)
			freight.add(cash)
			resold.add(gear)
		}
		t.Logf("path %d, two circuits, 0g upfront, cargo sale %dg. Net gold / skill XP / seals: export %+v, freight %+v, resold %+v", path, cargo, charterResult{regular.gold - cargo, regular.xp, regular.seals}, charterResult{freight.gold - cargo, freight.xp, freight.seals}, charterResult{resold.gold - cargo, resold.xp, resold.seals})
	}
}

func TestCharterPatronFunding(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Marks = map[string]int{}
	w := &f.economy.Exchange.Works
	for _, y := range w.Yards {
		f.warp(f.place(y.Merchant).point)
		f.Gold = y.Gold
		f.Marks["seals"] = 0
		for item, n := range y.Build {
			f.give(item, n)
		}
		f.commerce(f.yardCard(y, y.Merchant, false).Options[0].Command)
		if f.Gold != 0 {
			t.Fatal(y.Name, "unpaid opening")
		}
		for range w.MasterPairs {
			for i, job := range []yardJob{y.Process, y.Export} {
				f.Trades[job.Profession] = 45
				for item, n := range job.Needs {
					f.give(item, n)
				}
				f.commerce(f.yardCard(y, y.Merchant, false).Options[i].Command)
				f.Elapsed += float64(y.Interval)
			}
		}
		shifts := 0
		for f.Gold < y.Patron.Gold && shifts < 2 {
			for item, n := range y.Export.Needs {
				f.give(item, n)
			}
			f.commerce(f.yardCard(y, y.Merchant, false).Options[1].Command)
			f.Elapsed += float64(y.Interval)
			shifts++
		}
		card := f.patronCard(y, y.Patron.Slots[0], false)
		if !card.Ready || !strings.Contains(card.Reward, "rare") {
			t.Fatal(y.Name, f.Gold, card)
		}
		before := f.Gold
		f.commerce(card.Lot.Command)
		if f.Gold != before-y.Patron.Gold || y.Patron.Gold <= gearPrice(3, 60) {
			t.Fatal(y.Name, "unpriced or profitable buyback")
		}
		t.Logf("%s opens %dg, %dg earned, %d extra shifts after mastery, first commission %dg, %dg left", y.Name, y.Gold, before, shifts, y.Patron.Gold, f.Gold)
	}
}

func TestCharterMiningJourney(t *testing.T) {
	if testing.Short() {
		t.Skip("full mining journey")
	}
	p := pilgrimage{campaign: miningJourney(t), path: filepath.Join(t.TempDir(), "charter.json")}
	f := p.f
	start, gold := f.Elapsed, f.Gold
	p.route("clinker_back", "market", "order:market_barter0")
	p.supply("flax", 10)
	p.supply("mint", 10)
	p.visit("bench")
	for range 10 {
		if f.tradeLevel("Weaving") >= 5 {
			break
		}
		p.turn("make:field_blotter")
	}
	p.supply("blossom", 2)
	p.route("bench", "make:press_cargo_blue_sailcloth")
	if f.count("cargo_blue_sailcloth") == 0 {
		p.fail("missing partner cargo")
	}
	for range 10 {
		if f.tradeLevel("Mining") >= 10 {
			break
		}
		p.route("iron", "silver", "crystal", "barrow")
	}
	p.route("smith", "make:press_cargo_sky_alloy")
	if f.count("cargo_sky_alloy") < 3 {
		p.fail("missing master cargo")
	}
	p.route("roads", "brine_down", "rowan_down", "clinker_trade")
	p.checkpoint("Return with master cargo")
	f = p.f
	for _, card := range p.v.Orders {
		if card.ID != "master_cargo_sky_alloy" || !card.Ready || card.Charter == nil {
			continue
		}
		cash, gear := card.Charter.Gold, card.Charter.GearGold
		before, items, skill := f.Gold, len(f.Equipment), f.tradeXP("Mining")
		p.turn(card.Charter.Gear.Command)
		if len(f.Equipment) != items+1 || f.Gold != before+gear || f.tradeXP("Mining") <= skill || f.count("cargo_sky_alloy") != 0 || f.count("cargo_blue_sailcloth") != 0 {
			p.fail("wrong charter payout")
		}
		g := f.Equipment[items]
		if g.Value+gear >= cash || g.Rarity != f.economy.Rarities[f.commissionQuality()] || f.requirement(g) != "" {
			t.Fatal(g, gear, cash)
		}
		p.turn("equip:" + g.ID)
		if !f.Equipment[items].Equipped {
			p.fail("could not equip commission")
		}
		t.Logf("master mining %.1fs beyond first export, %dg to %dg, training %d to %d. %dg freight or %dg + %s %s worth %dg", f.Elapsed-start, gold, f.Gold, skill, f.tradeXP("Mining"), cash, gear, g.Rarity, g.Name, g.Value)
		p.report("Charter equipped")
		return
	}
	p.fail("missing sky alloy charter")
}

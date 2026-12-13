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
		below, old, freight := 0, 0, 0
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
			gold, seals := f.delivery(q)
			if !card.Ready || offer == nil || 2*offer.Gold < standard || offer.Gold <= gold+f.gearValue(len(f.economy.Rarities)-1) {
				t.Fatal("freight underpriced", card, standard)
			}
			if 2*gold < standard {
				below++
			}
			old += gold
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
		t.Logf("Level %d, path %d: %d below regular export, per circuit %dg + 11 artifacts or %dg freight", f.level(), path, below, old, freight)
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
			t.Fatal("missing artifact", f.Progress.Message)
		}
		piece := f.Equipment[count-1]
		if piece.Slot != q.Slot || piece.PackID != wantPack || piece.Locked != (wantPack == "") || piece.Rarity != "artifact" || f.requirement(piece) != "" {
			t.Fatal("wrong artifact", q.ID, piece)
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
		if bagOwner(reward) != companyBag || !reward.Locked || reward.Slot != q.Slot || reward.Rarity != "artifact" {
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

package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGuildLots(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("market").point)
	f.Gold = 18
	quote := func(sell bool) *guildLot {
		t.Helper()
		var v fieldFrame
		f.economyFrame(&v)
		items := v.Shop
		if sell {
			items = v.Inventory
		}
		for _, g := range items {
			if g.ID == "mint" {
				return g.Lot
			}
		}
		t.Fatal("mint missing")
		return nil
	}
	buy := quote(false)
	if buy == nil || buy.quantity != 3 || !strings.Contains(buy.Detail, "-15 gold") {
		t.Fatal("over budget", buy)
	}
	f.warp(f.place("rime_trade").point)
	f.commerce(buy.Command)
	f.warp(f.place("market").point)
	f.Gold = 10
	f.commerce(buy.Command)
	if f.Gold != 10 || f.count("mint") != 0 {
		t.Fatal("stale purchase")
	}
	f.Gold = 18
	f.commerce(buy.Command)
	f.commerce(buy.Command)
	if f.Gold != 3 || f.count("mint") != 3 || f.Marks["buy"] != 3 || quote(false) != nil || len(f.events) != 1 {
		t.Fatal("purchase replay")
	}
	sale := quote(true)
	if sale == nil || sale.quantity != 3 {
		t.Fatal("sale quote", sale)
	}
	f.commerce(sale.Command)
	f.commerce(sale.Command)
	if f.Gold != 9 || f.count("mint") != 0 || f.Marks["sell"] != 3 || len(f.events) != 2 {
		t.Fatal("sale replay")
	}
	f.warp(f.place("bench").point)
	f.give("mint", 9)
	f.give("flax", 9)
	recipe := func() *guildLot {
		t.Helper()
		var v fieldFrame
		f.economyFrame(&v)
		for _, r := range v.Recipes {
			if r.ID == "guild_flaxlinen" {
				return r.Lot
			}
		}
		t.Fatal("missing linen")
		return nil
	}
	lot := recipe()
	if lot == nil || lot.quantity != 5 {
		t.Fatal("unexpected lot", lot)
	}
	f.take("flax", 1)
	f.commerce(lot.Command)
	if f.count("flaxlinen") != 0 {
		t.Fatal("stale ingredient count")
	}
	cmd := recipe().Command
	f.warp(f.place("market").point)
	f.commerce(cmd)
	f.warp(f.place("bench").point)
	f.commerce(cmd)
	f.commerce(cmd)
	if f.count("flax") != 3 || f.count("mint") != 4 || f.count("flaxlinen") != 5 || recipe().quantity != 3 || f.Trades["Tailoring"] != 10 || f.Marks["craft:guild_flaxlinen"] != 5 || len(f.events) != 3 {
		t.Fatal("batch mismatch")
	}
}
func TestGuildPatrons(t *testing.T) {
	f := marchingTrio(t)
	f.Foes = nil
	f.Gold = 30000
	f.Marks = map[string]int{"seals": 200}
	for _, y := range f.economy.Exchange.Works.Yards {
		f.warp(f.place(y.Merchant).point)
		f.give(y.Process.Output, 12)
		f.give(y.Process.Extra, 12)
		if f.patronCard(y, y.Patron.Slots[0], false).Ready {
			t.Fatal("missing mastery gate")
		}
		f.Marks[y.key()] = 7
		f.Marks[y.key()+":process"] = 3
		f.Marks[y.key()+":export"] = 3
		for lead := range f.Progress.Size {
			f.Leader = lead
			owner := f.Lineup[lead]
			f.warp(f.place(y.Merchant).point)
			for _, slot := range y.Patron.Slots {
				v := fieldFrame{}
				f.economyFrame(&v)
				i := slices.IndexFunc(v.Orders, func(o orderCard) bool { return o.PatronSlot == slot })
				if i < 0 || v.Orders[i].Lot == nil {
					t.Fatal("no commission", y.Name, slot)
				}
				cmd := v.Orders[i].Lot.Command
				before := len(f.Equipment)
				gold, seals := f.Gold, f.Marks["seals"]
				f.Leader = (lead + 1) % f.Progress.Size
				f.commerce(cmd)
				f.Leader = lead
				f.Gold = 0
				f.commerce(cmd)
				f.Gold = gold
				f.warp(f.place("camp").point)
				f.commerce(cmd)
				if len(f.Equipment) != before || f.Marks["seals"] != seals {
					t.Fatal("unauthorized order")
				}
				f.warp(f.place(y.Merchant).point)
				f.commerce(cmd)
				f.commerce(cmd)
				if len(f.Equipment) != before+1 || f.Gold != gold-y.Patron.Gold || f.Marks["seals"] != seals-y.Patron.Seals {
					t.Fatal("commission replay", slot)
				}
				got := f.Equipment[before]
				if got.Equipped || got.PackID != owner || got.Slot != slot || got.Affix == "" || got.Rarity != "artifact" || f.proficiency(f.hero(owner), got) != "" {
					t.Fatal("unusable delivery", got)
				}
				f.commerce("sell:" + got.ID)
				f.commerce("salvage:" + got.ID)
				f.commerce("lot:sell:" + got.ID + ":any")
				if len(f.Equipment) != before+1 {
					t.Fatal("protected equipment lost")
				}
			}
		}
	}
	file := filepath.Join(t.TempDir(), "delivery.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil || !slices.Equal(g.Equipment, f.Equipment) {
		t.Fatal("lost commission", err)
	}
}

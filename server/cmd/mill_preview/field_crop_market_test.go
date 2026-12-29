package main

import (
	"strings"
	"testing"
)

func TestCropMarket(t *testing.T) {
	f := marchingTrio(t)
	f.give("sunroot", 16)
	f = reloadOrders(t, f)
	f.Foes = nil
	f.warpInFormation(f.place("market").point)
	quote := func() fieldItem {
		t.Helper()
		var v fieldFrame
		f.economyFrame(&v)
		for _, m := range v.Inventory {
			if m.ID == "sunroot" {
				return m
			}
		}
		t.Fatal("missing crop")
		return fieldItem{}
	}
	full := quote()
	if full.Value != 9 || full.SaleCommand == "" || full.Lot == nil || full.Lot.quantity != 4 || !strings.Contains(full.PriceTip, "2g each") {
		t.Fatal("changed existing stock or unclear quote", full)
	}
	if tip := f.priceTip(f.material("sunroot_seed"), true); !strings.Contains(tip, "4 left") || !strings.Contains(tip, "2g each") {
		t.Fatal("seed margin not shown", tip)
	}
	gold := f.Gold
	f.commerce("sell:sunroot")
	f.commerce(full.SaleCommand)
	f.commerce(full.Lot.Command)
	single := quote()
	if f.Gold != gold+9 || single.Lot == nil || single.Lot.quantity != 3 {
		t.Fatal("stale sale after legacy sale", single)
	}
	f.commerce(single.SaleCommand)
	f.commerce(single.SaleCommand)
	last := quote()
	if f.Gold != gold+18 || last.Lot == nil || last.Lot.quantity != 2 {
		t.Fatal("single replay", last)
	}
	f.commerce(last.Lot.Command)
	f.commerce(last.Lot.Command)
	f.commerce("sell:sunroot")
	if f.Gold != gold+36 || f.count("sunroot") != 12 || f.material("sunroot").Value != 9 {
		t.Fatal("sold below expected price", f.Gold-gold, f.count("sunroot"))
	}
	f = reloadOrders(t, f)
	f.Foes = nil
	next := 1
	pulse(f, fieldCommand{Leader: &next})
	f.warpInFormation(f.place("brine_trade").point)
	surplus := quote()
	if f.Leader != next || surplus.Value != 2 || surplus.Lot == nil || surplus.Lot.quantity != 5 || !strings.Contains(surplus.PriceTip, "surplus") || strings.Contains(surplus.PriceTip, "14 gold") {
		t.Fatal("market hop", surplus)
	}
	f.commerce(surplus.Lot.Command)
	f.commerce(surplus.Lot.Command)
	f.commerce(surplus.SaleCommand)
	if f.Gold != gold+46 || f.count("sunroot") != 7 {
		t.Fatal("surplus lot replay")
	}
	surplus = quote()
	f.commerce(surplus.SaleCommand)
	f.commerce(surplus.SaleCommand)
	if f.Gold != gold+48 || f.count("sunroot") != 6 {
		t.Fatal("surplus single replay")
	}
	surplus = quote()
	first := f.Refill["demand:sunroot"] - 270
	f.Elapsed = first - 0.1
	if quote().Value != 2 {
		t.Fatal("early full price")
	}
	f.Elapsed = first
	f.commerce(surplus.SaleCommand)
	f.commerce(surplus.Lot.Command)
	restored := quote()
	if restored.Value != 14 || restored.Lot != nil || f.Gold != gold+48 {
		t.Fatal("partial demand", restored)
	}
	f.commerce(restored.SaleCommand)
	f.commerce("sell:sunroot")
	if f.Gold != gold+62 || quote().Value != 2 {
		t.Fatal("legacy discount crossing")
	}
	f.Elapsed += 360
	if q := quote(); q.Value != 14 || q.Lot == nil || q.Lot.quantity != 4 {
		t.Fatal("full recovery", q)
	}
}

func TestCropMarketStaples(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("market").point)
	for _, id := range []string{"pumpkin", "blossom", "sunroot"} {
		f.give(id, 6)
		for range 6 {
			f.commerce("sell:" + id)
		}
		if f.count(id) != 2 || f.localBid(f.material(id), "market") != 2 {
			t.Fatal("legacy customer received wholesale price", id)
		}
	}
	for _, id := range []string{"flax", "mint", "apple"} {
		f.give(id, 7)
		gold := f.Gold
		for range 7 {
			f.commerce("sell:" + id)
		}
		if f.Gold != gold+7*f.material(id).Value {
			t.Fatal("ordinary stock changed", id)
		}
	}
	for _, id := range []string{"water", "ration"} {
		before, gold := f.count(id), f.Gold
		f.commerce("buy:" + id)
		if f.count(id) != before+1 || f.Gold != gold-1 {
			t.Fatal("basic supplies changed", id)
		}
	}
}

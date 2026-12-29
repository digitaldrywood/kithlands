package main

import (
	"strings"
	"testing"
)

func TestHeirloomRestoration(t *testing.T) {
	f := mintPilot(t, true).f
	id := f.Lineup[f.Leader]
	f.chronicleReward(f.story(id))
	d := f.secondToll.freight.Restoration
	dock := f.secondToll.freight.Jobs[2].Steps[0].Site
	wheel := f.secondToll.mint.Jobs[0].Steps[1].Site
	open := func(site string) *councilCard {
		t.Helper()
		f.warpInFormation(f.place(site).point)
		f.detourHost = site
		return f.tollCard()
	}
	f.Gold = d.Mint.Price
	f.setCount(d.Quay.Item, 1)
	f.setCount(d.Mint.Item, 1)
	for _, site := range []string{dock, wheel} {
		if c := open(site); c != nil && c.Quest == d.Name {
			t.Fatal("opened before wages", site)
		}
	}
	f.questItem("done:"+passBill, 1)
	f.questItem("done:salt_wages", 1)
	a := f.heirloomQuote(false)
	if a.reason != "" || a.price != d.Quay.Price {
		t.Fatalf("unexpected first quote %+v", a)
	}
	g := a.piece
	for _, treatment := range f.economy.Artifice.Socket {
		g.Gem = treatment.Name
		break
	}
	for _, treatment := range f.economy.Artifice.Enchant {
		g.Enchant = treatment.Name
		break
	}
	g.Upgrade = 1
	initial := *g
	card := open(dock)
	if card == nil || len(card.Replies) != 3 || !strings.Contains(card.Replies[0].Preview, "haste") {
		t.Fatal("missing preview", card)
	}
	kit := f.rewardLoadout(f.hero(id))
	delta := f.comparison(f.restoredHeirloom(a, true), &kit)
	if delta.Armor == 0 || !strings.Contains(card.Clue, protectionPreview(f.frame(false).Party[f.Leader].Armor, delta.Armor)) {
		t.Fatal("missing actual armor comparison", card.Clue, delta)
	}
	f.setCount(d.Mint.Item, 4)
	offer := open(wheel)
	if offer == nil || !strings.Contains(offer.Clue, "You have 210g and 4 Starfall crystals.") || strings.Contains(offer.Clue, "Cost ·") {
		t.Fatal("unclear stock", offer)
	}
	f.setCount(d.Mint.Item, 1)
	open(dock)
	ticket := "reply:" + card.Replies[0].ID
	f.reply("reply:" + card.Replies[2].ID)
	if f.Gold != d.Mint.Price || *g != initial {
		t.Fatal("charged on decline")
	}
	reject := func() {
		t.Helper()
		c := open(dock)
		if c == nil || len(c.Replies) != 1 || !strings.Contains(c.Clue, "Cost · 90g + 1 Iron ore") {
			t.Fatal("expected refusal with cost", c)
		}
		f.reply(ticket)
		if f.count(d.Quay.Item) != 1 || g.Level != initial.Level {
			t.Fatal("stale purchase")
		}
	}
	f.Gold = 0
	reject()
	f.Gold = d.Mint.Price
	g.Locked = true
	reject()
	g.Locked = false
	g.PackID = f.Lineup[1]
	reject()
	g.PackID = ""
	f.memories = append(f.memories, questDef{ID: "pledged_ore", Item: d.Quay.Item, Goal: 1})
	f.questItem("accepted:pledged_ore", 1)
	reject()
	f.questItem("done:pledged_ore", 1)
	record := f.Studies[id]
	record.Primaries = []string{d.Trades[0]}
	f.Studies[id] = record
	if f.heirloomQuote(false).price != d.Quay.Price-d.Quay.Discount {
		t.Fatal("missing trade credit")
	}
	f.reply(ticket)
	if *g != initial || f.Gold != d.Mint.Price {
		t.Fatal("stale terms")
	}
	record.Primaries = nil
	f.Studies[id] = record
	open(dock)
	f.reply(ticket)
	rejectAgain := open(dock)
	if rejectAgain == nil || len(rejectAgain.Replies) != 1 || g.Level != d.Quay.Level || g.Haste != 1 || f.Gold != d.Mint.Price-d.Quay.Price || f.count(d.Quay.Item) != 0 {
		t.Fatal("first cut", *g, f.Gold)
	}
	f = reloadOrders(t, f)
	c := open(wheel)
	last := f.heirloomQuote(true)
	if c == nil || len(c.Replies) != 3 || last.price != f.Gold || !strings.Contains(c.Replies[1].Preview, "ward") {
		t.Fatal("missing credit", c, last)
	}
	finish := "reply:" + c.Replies[1].ID
	f.reply(finish)
	f = reloadOrders(t, f)
	restored := f.heirloomQuote(true).piece
	if restored == nil || restored.Level != d.Mint.Level || restored.Ward != 1 || restored.Haste != 0 || f.count(d.Mint.Item) != 0 || f.Gold != 0 {
		t.Fatal("final cut", restored)
	}
	initial.Level, initial.itemAttributes = restored.Level, restored.itemAttributes
	if *restored != initial {
		t.Fatalf("lost original identity or finish %+v vs %+v", *restored, initial)
	}
	f.Gold = d.Mint.Price
	f.setCount(d.Mint.Item, 1)
	for _, site := range []string{dock, wheel} {
		if c := open(site); c == nil || len(c.Replies) != 1 {
			t.Fatal("repeat offer", site)
		}
		f.reply(ticket)
		f.reply(finish)
	}
	if f.Gold != d.Mint.Price || f.count(d.Mint.Item) != 1 || f.chronicleReward(f.story(id)).ID != "" {
		t.Fatal("repeat restoration")
	}
}

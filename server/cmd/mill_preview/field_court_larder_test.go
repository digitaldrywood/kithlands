package main

import "testing"

func pilotCourtLarder(p *pilgrimage) {
	c := p.campaign
	c.visit(courtLarder)
	card := c.v.Council
	if card == nil || len(card.Replies) != 3 {
		c.fail("missing court larder")
	}
	gold, stock := c.f.Gold, c.f.count("ration")
	p.report("Court larder")
	c.turn("reply:" + card.Replies[1].ID)
	if c.f.Gold != gold-18 || c.f.count("ration") != stock+12 {
		c.fail("wrong court ration bundle")
	}
	c.provisioned = true
	p.checkpoint("Packed for the mint")
}

func TestCourtLarder(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	site := f.place(courtLarder)
	f.warp(site.point)
	if _, ok := f.tollOption(site); ok {
		t.Fatal("larder opened before recovering the book")
	}
	f.questItem("done:salt_flask", 1)
	f.Gold = 17
	f.detourHost = site.ID
	card := f.tollCard()
	if card == nil || len(card.Replies) != 3 {
		t.Fatal("missing offers")
	}
	before, water := f.count("ration"), f.count("water")
	f.pierReply("reply:" + card.Replies[1].ID)
	if f.Gold != 17 || f.count("ration") != before {
		t.Fatal("unpaid provisions")
	}
	f.detourHost = site.ID
	buy := "reply:" + card.Replies[0].ID
	f.Foes[0].Chasing = true
	f.pierReply(buy)
	if f.Gold != 17 || f.count("ration") != before || f.tollCard() != nil {
		t.Fatal("served supplies under attack")
	}
	f.Foes[0].Chasing = false
	wear := gearWearLog{gold: f.Gold}
	f.pierReply(buy)
	wear.balance(f, buy)
	f.detourHost = site.ID
	f.pierReply(buy)
	if wear.bought != 6 || f.Gold != 11 || f.count("ration") != before+4 {
		t.Fatal("repeated or missing payment")
	}
	drink := "reply:" + f.tollCard().Replies[2].ID
	f.warp(f.place("salt_jessa").point)
	f.pierReply(drink)
	if f.Gold != 11 || f.count("water") != water {
		t.Fatal("remote water purchase")
	}
	f.warp(site.point)
	f.detourHost = site.ID
	f.pierReply(drink)
	f = reloadOrders(t, f)
	if f.Gold != 8 || f.count("ration") != before+4 || f.count("water") != water+2 {
		t.Fatal("missing bag supplies on reload")
	}
}

func TestCourtLarderLinkedPull(t *testing.T) {
	p := pressFixture(t, false)
	f := p.f
	f.questItem("done:salt_flask", 1)
	f.Gold = 18
	f.warp(f.place(courtLarder).point)
	f.detourHost = courtLarder
	stock := f.count("ration")
	f.pierReply("reply:" + f.tollCard().Replies[1].ID)
	if f.Gold != 0 || f.count("ration") != stock+12 {
		t.Fatal("missing supply run")
	}
	f.warp(f.place("salt_linn").point)
	p.provisioned = true
	pilotPress(p, "solo")
	if p.wipes != 1 || f.count("ration") != stock+12 {
		t.Fatal("rations bypassed linked patrol")
	}
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	check := func(card *councilCard, food, drinks int) {
		t.Helper()
		want := []string{
			fmt.Sprintf("Trail ration ×4 · 6g · In bags %d → %d", food, food+4),
			fmt.Sprintf("Trail ration ×12 · 18g · In bags %d → %d", food, food+12),
			fmt.Sprintf("Spring water ×2 · 3g · In bags %d → %d", drinks, drinks+2),
		}
		for i, label := range want {
			if got := card.Replies[i].Label; got != label {
				t.Fatalf("bundle %d showed %q, want %q", i, got, label)
			}
		}
	}
	check(card, before, water)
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
	wear.captureStock(f)
	f.pierReply(buy)
	wear.balance(f, buy)
	f.detourHost = site.ID
	f.pierReply(buy)
	if wear.bought != 6 || wear.supplies != 6 || f.Gold != 11 || f.count("ration") != before+4 {
		t.Fatal("repeated or missing payment")
	}
	card = f.tollCard()
	check(card, before+4, water)
	drink := "reply:" + card.Replies[2].ID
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
	f.detourHost = site.ID
	check(f.tollCard(), before+4, water+2)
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

func TestEarnedPacketProvisions(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" || os.Getenv("KITHLANDS_ISLAND_RECOVERY") != "1" {
		t.Skip("set KITHLANDS_ISLAND_RECOVERY=1 and KITHLANDS_RESERVE_DIR to the solo183.json directory")
	}
	dir := trialBandDir(t)
	p, _ := reservePilot(t, filepath.Join(root, "solo183.json"), dir)
	c := p.campaign
	p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
	c.visit(shoalFerry)
	if c.v.Council == nil || c.v.Council.Clue != c.f.secondToll.shoals.Need {
		c.fail("missing ferry prerequisites")
	}
	if c.v.Level < 15 {
		j := c.f.secondToll.shoals.Jobs[10]
		c.acceptQuest(j.Quest.ID)
		for n := range j.Steps {
			s := c.f.shoalStep(10, n)
			pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:0", n, s.Correct))
		}
		p.claim(j.Quest.ID)
	}
	c.acceptQuest(shoalPass)
	check := func() {
		c.visit(shoalFerry)
		card := c.v.Council
		if card == nil || !strings.Contains(card.Clue, "Court larder · 68 m south") || !strings.Contains(card.Clue, fmt.Sprintf("Trail ration ×4 · 6g · %d in bags", c.f.count("ration"))) || !strings.Contains(card.Clue, fmt.Sprintf("Spring water ×2 · 3g · %d in bags", c.f.count("water"))) {
			c.fail("missing packet directions or stale prices")
		}
	}
	check()
	yardProof(t, c.f, "packet.json")
	gold, food, water := c.f.Gold, c.f.count("ration"), c.f.count("water")
	for _, item := range []string{"ration", "water"} {
		c.visit(courtLarder)
		if c.v.Council == nil {
			c.fail("no larder")
		}
		for _, reply := range c.v.Council.Replies {
			if strings.Contains(reply.ID, ":buy:"+item+":") {
				c.turn("reply:" + reply.ID)
				break
			}
		}
	}
	trialCheckpoint(p, dir)
	if c.f.Gold != gold-9 || c.f.count("ration") != food+4 || c.f.count("water") != water+2 {
		c.fail("purchase or save mismatch")
	}
	check()
	pierChoice(c, shoalFerry, ":cross")
	if !c.f.near(c.f.place(shoalReturn)) || c.wipes != 0 {
		c.fail("stranded before crossing")
	}
}

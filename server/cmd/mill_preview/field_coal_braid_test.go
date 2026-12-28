package main

import (
	"slices"
	"strings"
	"testing"
)

func pilotBraid(p *pilgrimage, id string) {
	c := p.campaign
	d := c.f.secondToll.coal.Meadow
	gold, stock, lead := c.f.Gold, c.f.count(d.Prize), c.f.Leader
	c.visit(d.Jobs[4].Steps[0].Site)
	card := c.v.Council
	if card == nil {
		c.fail("missing keeper’s pack")
	}
	pick := slices.IndexFunc(card.Replies, func(a answer) bool { return strings.HasSuffix(a.ID, ":"+id) })
	if pick < 0 {
		c.fail("missing cuff offer for " + id)
	}
	a := card.Replies[pick]
	c.turn("reply:" + a.ID)
	cost := d.Braid.Price
	if strings.Contains(a.ID, ":stitch:") {
		cost = 0
	}
	if c.f.Gold != gold-cost || c.f.count(d.Prize) != stock || c.f.Leader != lead || c.f.Marks[braidMade] != 1 {
		c.fail("wrong cuff payment")
	}
	gear := c.f.Equipment[len(c.f.Equipment)-1]
	for _, g := range c.v.Inventory {
		if g.ID != gear.ID {
			continue
		}
		if g.GearDetails == nil || g.Change == nil || rewardComparison(g.Change) != a.Preview || g.Requirement != "" || g.Equipped || c.f.wearer(g) != id {
			c.fail("misleading cuff comparison")
		}
		c.t.Logf("Cuffs for %s cost %d gold, %s", id, cost, a.Preview)
		if bandImprovement(g.Change) {
			c.turn("equip:" + g.ID)
			if c.f.rewardLoadout(c.f.hero(id)).worn[g.Slot].ID != g.ID {
				c.fail("cannot wear cuffs")
			}
		}
		p.checkpoint("Drover’s cuffs")
		return
	}
	c.fail("missing cuffs")
}

func TestCoalBraid(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal.Meadow
	site := d.Jobs[4].Steps[0].Site
	b := d.Braid
	f.warpInFormation(f.place(site).point)
	if f.pierCard(f.place(site)) != nil {
		t.Fatal("early craft")
	}
	f.questItem("done:coal_stray", 1)
	f.questItem("done:coal_ragtooth", 1)
	f.Gold = 0
	use(t, f, site)
	if len(f.tollCard().Replies) != 1 {
		t.Fatal("unfunded order")
	}
	f.reply("reply:toll:" + site + ":leave")
	f.Gold = b.Price
	use(t, f, site)
	old := f.tollCard().Replies[0]
	f.reply("reply:toll:" + site + ":leave")
	if f.Marks[braidMade] != 0 || f.Gold != b.Price {
		t.Fatal("decline spent braid")
	}
	f.warp(f.place("camp").point)
	pulse(f, fieldCommand{Action: "trade:learn:" + b.Trade})
	f.gainTrade(b.Trade, 5)
	f.warpInFormation(f.place(site).point)
	use(t, f, site)
	count, xp := len(f.Equipment), f.tradeXP(b.Trade)
	f.reply("reply:" + old.ID)
	if len(f.Equipment) != count || f.Gold != b.Price {
		t.Fatal("accepted stale commission")
	}
	cmd := "reply:toll:" + site + ":stitch:rook"
	f.reply(cmd)
	if len(f.Equipment) != count+1 || f.Gold != b.Price || f.tradeXP(b.Trade) <= xp || f.wearer(f.Equipment[count]) != "rook" || f.Equipment[count].Equipped {
		t.Fatal("craft failed", f.Progress.Message)
	}
	f = reloadOrders(t, f)
	f.visitToll(f.place(site))
	f.reply(cmd)
	if len(f.Equipment) != count+1 || f.Marks[braidMade] != 1 || f.pierCard(f.place(site)) != nil {
		t.Fatal("duplicate cuff")
	}
}

func TestCoalBraidFullParty(t *testing.T) {
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.coal.Meadow
	site := d.Jobs[4].Steps[0].Site
	f.questItem("done:coal_stray", 1)
	f.questItem("done:coal_ragtooth", 1)
	f.Gold = d.Braid.Price
	f.warpInFormation(f.place(site).point)
	use(t, f, site)
	c := f.tollCard()
	if c == nil || len(c.Replies) != 3 || c.Replies[2].Preview == "" {
		t.Fatal("missing three fittings")
	}
	claim := "reply:" + c.Replies[2].ID
	for _, owner := range []string{companyBag, "alden", "rook", "mira"} {
		for range f.freeSpaces(owner) {
			g := f.braidPiece("mira")
			if owner != companyBag {
				g.PackID = owner
			}
			f.Equipment = append(f.Equipment, g)
		}
	}
	f.reply(claim)
	if f.tollCard() == nil || f.tollCard().Question != d.Braid.Full || f.Gold != d.Braid.Price || f.Marks[braidMade] != 0 {
		t.Fatal("charged into a full bag")
	}
	f.Equipment = nil
	f.reply(claim)
	if f.Gold != 0 || len(f.Equipment) != 1 || f.wearer(f.Equipment[0]) != "mira" || f.Equipment[0].Value >= d.Braid.Price {
		t.Fatal("bad price or recipient")
	}
}

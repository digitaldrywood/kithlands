package main

import (
	"os"
	"strings"
	"testing"
)

func TestEarnedTwinmarked(t *testing.T) {
	src := os.Getenv("KITHLANDS_TWO_WATCHES")
	if src == "" {
		t.Skip("requires a paid both-watches victory from TestReserveHelmWatch")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, src, "twin")
	c := p.campaign
	f := p.f
	if p.v.Level != 20 || f.Progress.Size != 3 || f.shoalIsland(f.anchor()) != 4 || !f.done("shoal_master") || !f.done("shoal_light") || f.Marks[watchWon] != 1 || f.done("coal_wind") || f.Marks[choirRescueWon] != 0 || f.Marks[mintRecut] != 0 {
		t.Fatal("expected a crew starting its second road at the drydock")
	}
	p.continuous, p.skipBunks = true, true
	p.budget = &journeyBudget{}
	p.pressure = &partyPressure{}
	p.roles = &roadRoles{}
	p.roadAid = &roadRecovery{packed: true}
	p.fittings = &trialFittings{compare: true, wearers: roadWearers(false)}
	start := f.Elapsed
	d := f.secondToll.mint.Order
	r := d.Recut
	visitPan := func() {
		c.visit("salt_camp")
		pierChoice(c, mintLift, ":descend")
		mintGuide(p, temperRoute, d.Site, true)
		slot := striker
		c.input(fieldCommand{Leader: &slot})
		c.visit(d.Site)
	}
	leavePan := func() {
		slot := tank
		c.input(fieldCommand{Leader: &slot})
		pierChoice(c, mintReturn, ":ascend")
	}
	first := func() {
		if c.v.Council == nil || len(c.v.Council.Replies) < 2 {
			c.fail("missing pan offer")
		}
		c.turn("reply:" + c.v.Council.Replies[0].ID)
	}
	stamp := func(n int, title string) {
		if !f.mintStampOpen() || c.v.Council == nil || len(c.v.Council.Replies) != 2 || !strings.Contains(c.v.Council.Replies[0].Label, r.Watch[n].Name) {
			c.fail("missing stamp")
		}
		action := "reply:" + c.v.Council.Replies[0].ID
		gold, amber := f.Gold, f.count(r.Stones[0])
		first()
		item := *f.mintOriginal()
		c.tick(action)
		if f.Marks[r.Watch[n].receipt()] != 1 || f.mintStampOpen() || f.mintStampName() != title || !strings.HasPrefix(f.fitted(item).Name, title+" ") || gold != f.Gold || amber != f.count(r.Stones[0]) || f.mintOriginal().Upgrade != item.Upgrade {
			c.fail("wrong stamp")
		}
	}
	pierChoice(c, lightReturn, ":cross")
	c.turn("pin:" + temperRoute)
	mintGuide(p, temperRoute, "salt_out", false)
	c.visit("salt_out")
	mintGuide(p, temperRoute, mintLift, false)
	visitPan()
	if f.mintOrderOpen() {
		first()
		c.visit(d.Site)
	}
	if !f.mintRecutOpen() {
		c.fail("missing recut")
	}
	amber, gold := f.count(r.Stones[0]), f.Gold
	first()
	if f.Marks[mintRecut] != 1 || f.count(r.Stones[0]) != amber-1 || f.Gold != gold-r.Commission {
		c.fail("missing amber receipt")
	}
	c.visit(d.Site)
	stamp(0, r.Watch[0].Name)
	c.turn("equip:" + mintWeaponID)
	if !f.mintOriginal().Equipped {
		c.fail("Keelmarked gear not equipped")
	}
	save("keel")
	leavePan()
	t.Logf("Keelmarked %.1fs %d gold, %d amber left", f.Elapsed-start, f.Gold, f.count(r.Stones[0]))
	orchardApproach(p, 1, 1, true)
	pilotYard(p, dir, false, 4)
	pilotSounding(p, dir, true)
	pilotChoirRoute(p, dir, 2, true, 0, nil, func(site string) {
		c.visit(site)
		replyPier(c, site, ":rescue")
		save("plan")
		replyPier(c, site, ":launch")
		if c.f.Marks[choirCall] != choirRescue {
			c.fail("no rescue order")
		}
	})
	if c.f != f || f.Marks[choirRescueWon] != 1 || !f.done("coal_orr") || !f.done("coal_interval") || c.wipes != 0 {
		c.fail("unfinished second road")
	}
	save("rescued")
	pierChoice(c, coalHome, ":back")
	visitPan()
	save("offer")
	stamp(1, r.Both)
	if !f.mintOriginal().Equipped {
		c.turn("equip:" + mintWeaponID)
	}
	save("marked")
	before := *f.mintOriginal()
	p.continuous = false
	trialCheckpoint(p, dir)
	f = c.f
	g := f.mintOriginal()
	if g == nil || g.ID != mintWeaponID || !g.Equipped || g.Level != 20 || g.Upgrade != before.Upgrade || !strings.HasPrefix(f.fitted(*g).Name, r.Both+" ") || f.mintStampOpen() || f.mintRecutOpen() || !f.done("coal_orr") || !f.done("shoal_master") || f.Marks[watchWon] != 1 || f.Marks[choirRescueWon] != 1 || f.Marks[mintRecut] != 1 {
		c.fail("lost Twinmarked after reload")
	}
	save("reloaded")
	t.Logf("Twinmarked %.1fs %d fights %d downs %d wipes, %s level %d upgrade %d", f.Elapsed-start, c.encounters, c.downs, c.wipes, f.fitted(*g).Name, g.Level, g.Upgrade)
}

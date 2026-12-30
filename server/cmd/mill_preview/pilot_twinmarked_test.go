package main

import (
	"os"
	"path/filepath"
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
	f := p.f
	if p.v.Level != 20 || f.Progress.Size != 3 || f.shoalIsland(f.anchor()) != 4 || !f.done("shoal_master") || !f.done("shoal_light") || f.Marks[watchWon] != 1 || f.done("coal_wind") || f.Marks[choirRescueWon] != 0 || f.Marks[mintRecut] != 0 {
		t.Fatal("expected a crew starting its second road at the drydock")
	}
	pilotTwinmarked(p, dir, false, save)
}

func TestReserveTwinmarked(t *testing.T) {
	src := os.Getenv("KITHLANDS_TWIN_MINT")
	crew := os.Getenv("KITHLANDS_TWIN_CREW")
	if src == "" && crew == "" {
		t.Skip("requires an earned Mint trio before either road")
	}
	dir := trialBandDir(t)
	var p *pilgrimage
	if crew != "" {
		p = trialMintRoad(t, crew, dir, 3)
	} else {
		p, _ = reservePilot(t, src, dir)
	}
	f := p.f
	if p.v.Level != 15 || f.Progress.Size != 3 || !f.done("salt_wages") || f.done(shoalPass) || f.done("coal_wind") || f.Marks[mintRecut] != 0 {
		t.Fatal("expected an uncommitted Mint crew")
	}
	pilotTwinmarked(p, dir, true, func(stage string) {
		if dest := os.Getenv("KITHLANDS_DRILL_SAVES"); dest != "" {
			path := filepath.Join(dest, "reverse-"+stage+".json")
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal(path)
			}
			if err := p.f.save(path); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func pilotTwinmarked(p *pilgrimage, dir string, orrFirst bool, save func(string)) {
	c := p.campaign
	f := p.f
	t := c.t
	p.continuous, p.skipBunks = true, true
	p.budget = &journeyBudget{}
	p.pressure = &partyPressure{}
	p.roles = &roadRoles{}
	p.roadAid = &roadRecovery{packed: true}
	crew := orrFirst && os.Getenv("KITHLANDS_TWIN_CREW") != ""
	fitRoad := func(islands bool) *trialFittings {
		if crew {
			return &trialFittings{compare: true, suggest: true, wearers: map[string]string{}}
		}
		return &trialFittings{compare: true, wearers: roadWearers(islands)}
	}
	p.fittings = fitRoad(false)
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
		expected := 2
		for i, id := range f.Lineup[:f.Progress.Size] {
			if _, ok := f.crewStamp(id, r.Watch[n]); i != f.Leader && ok {
				expected++
			}
		}
		if !f.mintStampOpen() || c.v.Council == nil || len(c.v.Council.Replies) != expected || !strings.Contains(c.v.Council.Replies[0].Label, r.Watch[n].Name) {
			c.fail("missing stamp")
		}
		choice := c.v.Council.Replies[0]
		if crew {
			if expected < 3 {
				c.fail("no companion received an upgrade option")
			}
			for i, option := range c.v.Council.Replies[:expected-1] {
				t.Logf("STAMP option %d %s %s", i, option.Label, option.Preview)
				if i == 1 {
					choice = option
				}
			}
		}
		action := "reply:" + choice.ID
		t.Logf("STAMP chosen %.1fs %s %s", f.Elapsed-start, choice.Label, choice.Preview)
		gold, amber, crystal := f.Gold, f.count(r.Stones[0]), f.count(r.Stones[1])
		var id string
		var prior fieldItem
		if crew {
			for _, g := range f.Equipment {
				if g.OwnerID != "" && strings.Contains(action, ":"+g.OwnerID+":"+g.ID+":") {
					id, prior = g.ID, g
					break
				}
			}
			if id == "" {
				c.fail("missing companion item in stamp")
			}
		}
		c.turn(action)
		if crew {
			kit := f.rewardLoadout(f.hero(prior.OwnerID))
			upgraded := kit.worn[prior.Slot]
			if upgraded.ID != id || upgraded.Upgrade != prior.Upgrade+1 {
				c.fail("companion lost a stamp")
			}
			t.Logf("STAMP wearer %s %s rank %d→%d Ward %d→%d", prior.OwnerID, id, prior.Upgrade, upgraded.Upgrade, prior.Ward, upgraded.Ward)
		}
		item := *f.mintOriginal()
		c.tick(action)
		if f.Marks[r.Watch[n].receipt()] != 1 || f.mintStampOpen() || f.mintStampName() != title || !strings.HasPrefix(f.fitted(item).Name, title+" ") || gold != f.Gold || amber != f.count(r.Stones[0]) || crystal != f.count(r.Stones[1]) || f.mintOriginal().Upgrade != item.Upgrade {
			c.fail("wrong stamp")
		}
	}
	fromQuay := func() {
		c.turn("pin:" + temperRoute)
		mintGuide(p, temperRoute, "salt_out", false)
		c.visit("salt_out")
		mintGuide(p, temperRoute, mintLift, false)
	}
	rescue := func() {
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
			c.fail("unfinished Orchard")
		}
		save("rescued")
		if crew && os.Getenv("KITHLANDS_TWIN_ROOTS") == "1" {
			pilotGardenStop(c, 0, save)
		}
		pierChoice(c, coalHome, ":back")
	}
	initial, stage := 0, "keel"
	if orrFirst {
		initial, stage = 1, "bell"
		p.roadOrders("preset")
		rescue()
	} else {
		pierChoice(c, lightReturn, ":cross")
		fromQuay()
	}
	visitPan()
	if f.mintOrderOpen() {
		first()
		c.visit(d.Site)
	}
	if !f.mintRecutOpen() {
		c.fail("missing recut")
	}
	stoneCount := func() int { return f.count(r.Stones[0]) + f.count(r.Stones[1]) }
	stones, gold, amber := stoneCount(), f.Gold, f.count(r.Stones[0])
	first()
	if f.Marks[mintRecut] != 1 || stoneCount() != stones-1 || f.Gold != gold-r.Commission {
		c.fail("missing recut receipt")
	}
	spent := r.Stones[0]
	if f.count(r.Stones[0]) == amber {
		spent = r.Stones[1]
	}
	c.visit(d.Site)
	if crew {
		save("first")
	}
	stamp(initial, r.Watch[initial].Name)
	c.turn("equip:" + mintWeaponID)
	if !f.mintOriginal().Equipped {
		c.fail("first stamped weapon not equipped")
	}
	save(stage)
	leavePan()
	t.Logf("%s %.1fs %d gold, paid one %s", r.Watch[initial].Name, f.Elapsed-start, f.Gold, spent)

	if orrFirst {
		p.fittings = fitRoad(true)
		pilotShoals(p, dir, 1)
		pilotLightshipEnd(p, dir, 1, func() {
			pilotHelmWatch(p, dir, "mint", save)
		})
		fromQuay()
	} else {
		rescue()
	}
	if c.f != f || c.wipes != 0 || !f.done("shoal_master") || !f.done("shoal_light") || f.Marks[watchWon] != 1 {
		c.fail("incomplete lightship route")
	}
	visitPan()
	save("offer")
	stamp(1-initial, r.Both)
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

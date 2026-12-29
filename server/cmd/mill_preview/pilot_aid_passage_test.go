package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAidPassage(t *testing.T) {
	source := os.Getenv("KITHLANDS_AID_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_AID_REPLAY to the solo183.json handoff after the Mint")
	}
	dir := trialBandDir(t)
	p, _ := reservePilot(t, source, dir)
	c := p.campaign
	if p.v.Level != 14 || c.f.Progress.Size != 1 || !c.f.done("salt_wages") {
		t.Fatal("expected a solo post-Mint founder")
	}
	c.collectNearby = true
	p.prepared = true
	proof := func(label string) {
		t.Helper()
		trialCheckpoint(p, dir)
		if root := os.Getenv("KITHLANDS_AID_PROOF"); root != "" {
			if err := c.f.save(filepath.Join(root, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
	j := c.f.secondToll.shoals.Jobs[10]
	c.acceptQuest(j.Quest.ID)
	for n := range j.Steps {
		s := c.f.shoalStep(10, n)
		pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:%d", n, s.Correct, c.f.Marks[shoalClicks]+c.f.Marks[shoalSignal]))
	}
	p.claim(j.Quest.ID)
	p.route("salt_back", "sun_back", "camp")
	proof("handoff")
	if p.v.Level != 15 || c.f.count("flax") != 3 {
		t.Fatal("missing earned handoff", p.v.Level, c.f.count("flax"))
	}
	start, gold, skill := c.f.Elapsed, c.f.Gold, c.f.secondarySkill("First Aid")
	p.route("bench", "make:bandage", "make:bandage", "make:bandage", "recipe-pin:bandage")
	proof("cloth")
	if plan := c.v.RecipePlan; plan == nil || !strings.Contains(strings.Join(plan.Lines, " "), "Grow Flax") {
		t.Fatal("missing flax route", plan)
	}
	t.Log(c.v.RecipePlan.Lines)
	p.visit("market")
	purse := c.f.Gold
	p.turn("buy:flax")
	paid := purse - c.f.Gold
	if c.f.count("flax") != 1 || paid <= 0 {
		c.fail("could not buy flax")
	}
	pilotReliefCrop(c, "flax", 8)
	p.supply("honey", 2)
	p.visit("bench")
	proof("bench")
	for range 6 {
		p.turn("make:bandage")
	}
	for range 2 {
		p.turn("make:honey_wrap")
	}
	if c.f.secondarySkill("First Aid") < 50 || c.f.training("First Aid").Cap != 75 {
		c.fail("missing practice")
	}
	proof("apprentice")
	before := c.f.Gold
	for _, trade := range c.v.Professions {
		if trade.Name == "First Aid" && trade.Train != "" {
			p.turn(trade.Train)
			break
		}
	}
	if c.f.training("First Aid").Cap != 150 || c.f.Gold >= before {
		c.fail("missing training")
	}
	t.Logf("Prepared %.1fs skill %d to %d, flax %dg, training %dg, net %+dg, bandages %d, honey wraps %d", c.f.Elapsed-start, skill, c.f.secondarySkill("First Aid"), paid, before-c.f.Gold, c.f.Gold-gold, c.f.count("bandage"), c.f.count("honey_wrap"))
	proof("journeyman")
	p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
	p.refit()
	start = c.f.Elapsed
	for _, id := range []string{"shore_mite", "shore_clerk"} {
		kills, hp := c.kills, c.f.Progress.HP[0]
		for range 240 {
			e := c.f.foe(id)
			switch {
			case c.v.Combat:
				c.fight()
			case e == nil:
			case len(c.f.path) > 0 || c.f.channeling(c.f.Leader):
				c.turn("")
			case e.dist(c.f.anchor()) <= engageRange:
				c.turn("engage:" + id)
			default:
				c.input(fieldCommand{Go: true, point: e.point})
			}
			if !c.v.Combat && c.f.foe(id) == nil {
				break
			}
		}
		if c.kills != kills+1 || c.wipes != 0 {
			c.fail("failed consecutive pull " + id)
		}
		t.Logf("%s +%.1fs HP %d to %d", id, c.f.Elapsed-start, hp, c.f.Progress.HP[0])
	}
	proof("wounded")
	hp := c.f.Progress.HP[0]
	pilotConsume(c, "honey_wrap")
	proof("treated")
	spare := c.f.count("bandage")
	c.tick("consume:bandage")
	if c.f.count("bandage") != spare || !strings.Contains(c.v.Message, "Recently bandaged") || !slices.ContainsFunc(c.v.Party[0].Effects, func(e memberEffect) bool { return e.Name == "Recently bandaged" && e.Seconds > 0 }) {
		t.Fatal("missing cooldown", c.v.Message, c.v.Party[0].Effects)
	}
	t.Logf("After pulls HP %d to %d of %d, %s", hp, c.f.Progress.HP[0], c.v.Party[0].MaxHP, c.v.Message)
	pilotShoals(p, dir, 0)
	pilotLightship(p, dir, 0)
	proof("return")
	if p.v.Level != 20 || c.wipes != 0 || c.f.Cooldowns["bandage:alden"] > 0 {
		c.fail("missing level or cooldown expiry")
	}
}

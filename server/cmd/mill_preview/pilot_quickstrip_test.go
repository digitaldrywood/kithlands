package main

import (
	"os"
	"testing"
)

func TestPilotQuickstrip(t *testing.T) {
	source := os.Getenv("KITHLANDS_STRIP_REPLAY")
	if source == "" {
		t.Skip("requires an earned Saltglass save after Tess’s first order")
	}
	p, save := earnedDrillFrom(t, fieldShared, source, "strip")
	c := p.campaign
	recallDrillPilot(c)
	c.turn("class:mira:cleave")
	c.turn("class:fenn:anchor")
	c.turn("class:rook:leech")
	c.turn("swap:alden")
	if c.f.Lineup[0] != "alden" || c.f.Progress.Size != 1 || !c.f.done("weavers_wrap_alden") {
		t.Fatal("need solo founder", c.f.Lineup, c.f.Progress.Size, c.v.Message)
	}
	const item = "quickstrip"
	const id = "short_stop_alden"
	start, gold := p.f.Elapsed, p.f.Gold
	c.turn("recipe-pin:" + item)
	if c.v.RecipePlan == nil || len(c.v.RecipePlan.Lines) != 3 {
		c.fail("no training lead")
	}
	save("pin")
	p.visit("market")
	for range 5 - p.f.count("flax") {
		p.turn("buy:flax")
	}
	p.visit("bench")
	for range 4 {
		p.turn("make:bandage")
	}
	if p.f.secondarySkill("First Aid") < 25 {
		c.fail("insufficient training")
	}
	p.turn("make:honey_wrap")
	if p.f.count("flax") != 0 || p.f.count("honey") != 0 {
		c.fail("expected training to exhaust both materials")
	}
	p.acceptQuest(id)
	if row := c.utilityRow(id); row.Action != "use:apiary" {
		t.Fatal("no honey direction", row.Action, row.Objective)
	}
	save("honey")
	p.visit("apiary")
	if p.f.count("honey") == 0 {
		c.fail("no honey at Honeyhill")
	}
	save("order")
	if row := c.utilityRow(id); row.Action != "use:market" {
		t.Fatal("no flax direction", row.Action, row.Objective)
	}
	p.route("market", "buy:flax", "bench", "make:honey_wrap")
	if p.f.Marks["supply_lesson:"+id] != 1 {
		c.fail("no dressing")
	}
	pilotSkirmish(c, "scoria")
	pilotConsume(c, "honey_wrap")
	p.visit("farmer")
	xp := p.f.Progress.XP
	p.claim(id)
	p.checkpoint("Quickstrip learned")
	if p.f.Progress.XP != xp || !p.f.done(id) {
		c.fail("incorrect teaching reward")
	}
	save("learned")
	p.route("market", "buy:flax", "bench")
	save("bench")
	sage := c.f.count("sage")
	c.turn("make:" + item)
	if c.f.count(item) != 1 || c.f.count("sage") != sage-1 || c.f.count("flax") != 0 {
		c.fail("wrong cost")
	}
	t.Logf("Quickstrip training L%d %.1fs %d→%d gold skill %d", p.v.Level, p.f.Elapsed-start, gold, p.f.Gold, p.f.secondarySkill("First Aid"))
	p.route("camp", "roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out", "salt_camp")
	p.checkpoint("Ready for the cutter")
	save("road")
	for _, target := range []string{"dive_bailiff", "dive_spill"} {
		var hpBefore, hpHalf, hpEnd int
		for _, choice := range []string{"bandage", item} {
			t.Run(target+"/"+choice, func(t *testing.T) {
				path := restSaveCopy(t, p.path)
				c := restReplay(t, path)
				c.dodgeWarnings = true
				restPull(c, "dive_bailiff")
				if target != "dive_bailiff" {
					restPull(c, target)
				}
				if c.downs != 0 || c.v.Combat {
					c.fail("unsafe pulls")
				}
				hp := c.f.Progress.HP[0]
				start := c.f.Elapsed
				c.tick("consume:" + choice)
				if c.f.supply.id != choice {
					c.fail("unavailable dressing")
				}
				for c.f.Elapsed-start < 3.01 {
					c.tick("")
				}
				after := c.f.Progress.HP[0]
				if choice == "bandage" {
					hpBefore, hpHalf = hp, after
					if c.f.supply.id == "" {
						c.fail("flax finished early")
					}
				} else if hp != hpBefore || after < hpHalf || after == hpHalf && after < c.v.Party[0].MaxHP || c.f.supply.id != "" {
					c.fail("no early recovery")
				}
				for c.f.supply.id != "" {
					c.tick("")
				}
				if choice == "bandage" {
					hpEnd = c.f.Progress.HP[0]
				} else if c.f.Progress.HP[0] > hpEnd {
					c.fail("shorter strip restored too much")
				}
				t.Logf("%s %d→%d after three seconds, %d at %.1f", choice, hp, after, c.f.Progress.HP[0], c.f.Elapsed-start)
			})
		}
	}
}

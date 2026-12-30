package main

import (
	"fmt"
	"path/filepath"
	"testing"
)

func pilotLinen(c *campaign, mode string) {
	f, t := c.f, c.t
	d := &f.secondToll.shoals.linen
	hatch := f.secondToll.shoals.Names.Site
	start, skill := f.Elapsed, f.secondarySkill(d.Recipe.Profession)
	c.visit(hatch)
	yardProof(t, f, mode+"-lesson.json")
	replyPier(c, hatch, ":names:linen")
	pierChoice(c, hatch, ":names:fetch")
	if f.namesBook(nil)[0].To != d.Stretcher {
		c.fail("missing stretcher lead")
	}
	c.visit(d.Stretcher)
	yardProof(t, f, mode+"-seam.json")
	stock := f.count("sunfibre")
	replyPier(c, d.Stretcher, fmt.Sprintf(":names:cut:%d", d.Correct))
	if f.count("sunfibre") != stock+1 || f.namesBook(nil)[0].To != d.Bench {
		c.fail("stretcher failed")
	}
	c.visit(d.Bench)
	if !f.hasProfession(d.Recipe.Profession) {
		c.turn("trade:train:First Aid:75:" + f.Lineup[f.Leader])
	}
	for f.tradeLevel(d.Recipe.Profession) < d.Recipe.Level || f.spareDressings() == 0 {
		last := f.count("bandage")
		c.turn("make:bandage")
		if f.count("bandage") <= last {
			c.fail("bandage practice failed")
		}
	}
	yardProof(t, f, mode+"-bench.json")
	c.turn("make:" + linenRecipe)
	if f.count(linenRecipe) != 1 || f.count("sunfibre") != stock || f.namesBook(nil)[0].To != hatch {
		c.fail("sling unavailable")
	}
	c.visit(hatch)
	yardProof(t, f, mode+"-bind.json")
	replyPier(c, hatch, ":names:bind")
	for i := 0; i < 50 && f.supply.patient; i++ {
		c.tick("")
	}
	if f.Marks[linenBound] != 1 || f.count(linenRecipe) != 0 || !f.knowsPattern(d.Recipe) {
		c.fail("cold sling failed")
	}
	t.Logf("Sling %.1fs skill %d to %d", f.Elapsed-start, skill, f.secondarySkill(d.Recipe.Profession))
}

func TestLinenTreatment(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "ida.json")}
	trialCheckpoint(p, dir)
	f = p.f
	f.awardXP(f.rules.Levels[18] - f.Progress.XP)
	f.rest(&f.Progress)
	h := &f.secondToll.shoals.Names
	d := &f.secondToll.shoals.linen
	f.warp(f.place(h.Site).point)
	f.questItem("done:"+h.Quest.After, 1)
	f.questItem("accepted:"+holdRescue, 1)
	f.shoalReply(h.Site, "names:linen")
	if f.Marks[linenPlan] != 0 || f.knowsPattern(d.Recipe) {
		t.Fatal("early lesson")
	}
	f.questItem(h.Quest.Event, 1)
	f.shoalReply(h.Site, "names:linen")
	f.shoalReply(h.Site, "names:fetch")
	f.shoalReply(h.Site, "names:back")
	if f.Marks[linenPlan] != 0 || f.namesBook(nil)[0].To != h.Site {
		t.Fatal("lost dry and wet options")
	}
	f.shoalReply(h.Site, "names:linen")
	f.shoalReply(h.Site, "names:fetch")
	f.warp(f.place(d.Stretcher).point)
	f.shoalReply(d.Stretcher, fmt.Sprintf("names:cut:%d", 1-d.Correct))
	if f.Marks[linenFound] != 0 || f.Marks[linenRetry] != 1 {
		t.Fatal("wrong seam")
	}
	stock := f.count("sunfibre")
	for range 2 {
		f.shoalReply(d.Stretcher, fmt.Sprintf("names:cut:%d", d.Correct))
	}
	if f.count("sunfibre") != stock+1 {
		t.Fatal("repeated seam")
	}
	f.warp(f.place(h.Site).point)
	f.saveTraining("First Aid", tradeTraining{Skill: 25, Cap: 75})
	f.give(linenRecipe, 1)
	f.shoalReply(h.Site, "names:bind")
	f.Members[f.Leader].X += .2
	f.advanceSupply(1)
	if f.count(linenRecipe) != 1 || f.Marks[linenBound] != 0 || f.supply.patient {
		t.Fatal("interruption")
	}
	f.shoalReply(h.Site, "names:bind")
	f.advanceSupply(.5)
	trialCheckpoint(p, dir)
	f = p.f
	if !f.supply.patient {
		t.Fatal("lost patient")
	}
	f.advanceSupply(1.6)
	if f.Marks[linenBound] != 1 || f.count(linenRecipe) != 0 || !f.knowsPattern(d.Recipe) {
		t.Fatal("failed treatment")
	}
	f.Leader = healer
	if f.knowsPattern(d.Recipe) {
		t.Fatal("taught bystander")
	}
	f.Leader = tank
	f.shoalReply(h.Site, "names:water")
	f.shoalReply(h.Site, "names:run")
	i, e := f.liveFoe(namesFlame)
	if e == nil || f.Marks[namesCanvas] != 0 {
		t.Fatal("lost dry fight")
	}
	patrol := f.currentPatrol(i)
	if patrol.Opener.VolleyBeyond == 0 {
		t.Fatal("earlier throws disabled")
	}
	e.HP, e.Hits, e.Timer = e.MaxHP/2, 1, 0
	if !f.lastTorch(e, patrol) || e.Remaining > 0 || f.Progress.Message != d.Caught || f.lastTorch(e, patrol) {
		t.Fatal("last torch")
	}
	f.resetHoldThreat()
	f.Progress.HP[tank], f.Mana[tank] = 1, 5
	f.give(linenRecipe, 1)
	f.startSupply(linenRecipe)
	f.advanceSupply(2)
	if f.Progress.HP[tank] != 1+(f.member(f.Progress, tank).MaxHP*30+50)/100 || f.Mana[tank] != 15 || f.bandageSeconds(f.Lineup[tank]) != 60 {
		t.Fatal("field use", f.Progress.HP[tank], f.Mana[tank])
	}
}

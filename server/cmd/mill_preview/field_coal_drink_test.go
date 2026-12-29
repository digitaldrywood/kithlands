package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedCage(t *testing.T) {
	root := os.Getenv("KITHLANDS_CAGE_REPLAY")
	if root == "" {
		t.Skip("requires preset-07-yard_clinker.json from an earned L17 party")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillFrom(t, dir, filepath.Join(root, "preset-07-yard_clinker.json"), "rest")
	c, f := p.campaign, p.f
	p.continuous, p.skipBunks = true, true
	c.companionsOnly = true
	c.dodgeWarnings = false
	c.pressure = &partyPressure{}
	j := &f.secondToll.coal.Yard.Jobs[3]
	s := f.hoistStep(j, 1)
	c.visit(s.Site)
	if c.wipes != 0 || c.v.Combat || f.progress(j.Quest) != 1 || f.Progress.Size != 3 || f.Leader != tank {
		c.fail("missing ballast")
	}
	save("cage")
	healerID := f.Lineup[healer]
	item := f.secondToll.coal.Yard.Cage.Water
	before := f.count(item)
	mana := f.Mana[healer]
	card := c.v.Council
	if card == nil || len(card.Replies) != 3 || !strings.HasSuffix(card.Replies[2].ID, ":drink:"+healerID) || !strings.Contains(card.Replies[2].Label, f.Company[healer].Name) {
		c.fail("missing healer option")
	}
	t.Log(card.Clue, card.Replies[2].Label)
	c.tick("reply:" + card.Replies[2].ID)
	if f.Leader != healer || f.count(item) != before-1 || f.supply.id != item || f.progress(j.Quest) != 1 {
		c.fail("drink failed")
	}
	save("sip")
	for k := 0; k < 110 && f.supply.id != ""; k++ {
		c.tick("")
	}
	h := tank
	c.input(fieldCommand{Leader: &h})
	if f.Leader != tank || f.Mana[healer] <= mana || f.supply.id != "" {
		c.fail("failed to resume tank")
	}
	t.Logf("After drinking %.1f → %.1f mana", mana, f.Mana[healer])
	for n := 1; n < 4; n++ {
		s = f.hoistStep(j, n)
		pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
	}
	c.visit(j.Quest.NPC)
	if c.wipes != 0 || c.downs != 0 || f.count(item) != before-1 {
		c.fail("failed to return")
	}
	save("back")
	t.Logf("Back with Myra HP=%v mana=%.1f", f.Progress.HP, f.Mana[healer])
	p.turnInFitting(j.Quest, 0)
	c.equipFitting(j.Quest)
	pierChoice(c, coalHome, ":back")
	pilotSounding(p, dir, false)
	pilotKilnChoir(p, dir, 1, false)
	if f != p.f || !f.done("coal_roof") || c.wipes != 0 || c.downs != 0 || c.v.Level != 20 {
		c.fail("failed mandatory route")
	}
	save("roof")
	t.Logf("L%d kills=%d downs=%d wipes=%d HP=%v", c.v.Level, c.kills, c.downs, c.wipes, f.Progress.HP)
}

func TestCageDrink(t *testing.T) {
	dir := trialBandDir(t)
	initial := marchingTrio(t)
	initial.openSchool()
	initial.awardXP(initial.rules.Levels[14] - initial.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: initial, low: 100}, path: filepath.Join(t.TempDir(), "preparation.json")}
	trialCheckpoint(p, dir)
	f := p.f
	f.awardXP(f.rules.Levels[16] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.coal.Yard
	for _, j := range d.Jobs[:3] {
		f.questItem("done:"+j.Quest.ID, 1)
	}
	j := d.Jobs[3]
	f.questItem("accepted:"+j.Quest.ID, 1)
	f.questItem(j.Quest.Event, 1)
	site := j.Steps[1].Site
	item := d.Cage.Water
	f.warpInFormation(f.place(site).point)
	h := f.roleIndex(healer)
	if h < 0 {
		t.Fatal("no healer")
	}
	f.setCount(item, 2)
	check := func(want bool) {
		t.Helper()
		_, ready := f.cageHealer(3, 1)
		if ready != want {
			t.Fatal("offer", ready, f.Mana[h], f.count(item))
		}
	}
	check(false)
	f.Mana[h] = 25
	check(true)
	f.setCount(item, 0)
	check(false)
	f.setCount(item, 2)
	down := f.Progress.HP[h]
	f.Progress.HP[h] = 0
	check(false)
	f.Progress.HP[h] = down
	if _, ready := f.cageHealer(3, 2); ready {
		t.Fatal("water at kiln")
	}
	if _, ready := f.cageHealer(2, 1); ready {
		t.Fatal("water at earlier job")
	}
	f.hoistReply(site, "drink:"+f.Lineup[tank])
	if f.count(item) != 2 || f.Leader != tank || f.progress(j.Quest) != 1 {
		t.Fatal("changed recipient")
	}
	f.hoistReply(site, "drink:"+f.Lineup[h])
	if f.count(item) != 1 || f.Leader != h || f.supply.id != item || f.progress(j.Quest) != 1 {
		t.Fatal("failed to drink", f.Progress.Message)
	}
	check(false)
	f.hoistReply(site, "drink:"+f.Lineup[h])
	if f.count(item) != 1 || f.progress(j.Quest) != 1 {
		t.Fatal("repeat charged")
	}
	trialCheckpoint(p, dir)
	f = p.f
	if f.count(item) != 1 || f.Leader != h || f.supply.id != item || f.progress(j.Quest) != 1 {
		t.Fatal("lost drink on reload", f.Progress.Message)
	}
	p.input(fieldCommand{DX: 1})
	if f.supply.id != "" || f.count(item) != 1 || f.progress(j.Quest) != 1 {
		t.Fatal("movement did not interrupt")
	}
}

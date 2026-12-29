package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func tradePassage(t *testing.T, source, dest string) (*pilgrimage, func(string)) {
	t.Helper()
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	dir := trialBandDir(t)
	path := filepath.Join(t.TempDir(), "vintner.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100, collectNearby: true}
	p := &pilgrimage{campaign: c, path: path, prepared: true, trialDir: dir}
	proof := func(label string) {
		t.Helper()
		trialCheckpoint(p, dir)
		if dest != "" {
			if err := c.f.save(filepath.Join(dest, label+".json")); err != nil {
				t.Fatal(err)
			}
		}
	}
	return p, proof
}

func TestVintner(t *testing.T) {
	source := os.Getenv("KITHLANDS_VINTNER_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_VINTNER_REPLAY to the level 15 company save from TestGlyphPassage")
	}
	p, proof := tradePassage(t, source, os.Getenv("KITHLANDS_VINTNER_PROOF"))
	c, f, dir := p.campaign, p.f, p.trialDir
	start, gold, skill := f.Elapsed, f.Gold, f.secondarySkill("Cooking")
	cook, enchanter := tank, striker
	p.visit("camp")
	p.input(fieldCommand{Leader: &enchanter})
	p.route("bench", "make:guild_ironink", "camp")
	p.input(fieldCommand{Leader: &cook})
	if f.count("ironink") < 1 || f.Leader != tank || !f.completedProject(f.economy.Projects["Enchanting"]) {
		c.fail("need a partner enchanter and fresh ink")
	}
	p.turn("recipe-pin:project_cooking")
	pilotReliefCrop(c, "apple", 4)
	p.route("market", "buy:pumpkin_seed", "buy:sage")
	pilotReliefCrop(c, "pumpkin", 1)
	p.route("apiary", "hearth")
	if plan := c.v.RecipePlan; plan == nil || len(plan.Lines) != 1 || plan.Lines[0] != "Cooking skill 6/25" {
		t.Fatal("missing Cooking skill goal", plan)
	}
	proof("training")
	for range 4 {
		p.turn("make:ration")
	}
	if c.f.tradeLevel("Cooking") < 2 {
		c.fail("four rations did not unlock Cooking rank 2")
	}
	t.Logf("Prepared %.1fs skill %d to %d, gold %+d", c.f.Elapsed-start, skill, c.f.secondarySkill("Cooking"), c.f.Gold-gold)
	proof("offer")
	project := c.f.economy.Projects["Cooking"]
	ink, coins := c.f.count(project.Catalyst), c.f.Gold
	id := p.project("Cooking", true)
	if c.f.Gold != coins-project.Fee || c.f.count(project.Catalyst) != ink-1 {
		t.Fatal("wrong cooking fee")
	}
	p.turn("equip:" + id)
	proof("fitted")
	if w := c.wear.items[id]; c.f.RecipePin != "" || w == nil || w.wearer != c.f.Lineup[tank] {
		c.fail("missing fitted chain or stale pin")
	}
	compost := c.f.count(project.Grant)
	p.turn("make:" + project.Trigger)
	if c.f.count(project.Grant) != compost+1 {
		c.fail("stew did not grant compost")
	}
	proof("meal")
	t.Logf("Vintner %.1fs skill %d to %d, gold %+d", c.f.Elapsed-start, skill, c.f.secondarySkill("Cooking"), c.f.Gold-gold)
	p.visit("camp")
	departure := c.f.Elapsed
	pilotShoals(p, dir, 1)
	pilotLightship(p, dir, 1)
	proof("return")
	w := c.wear.items[id]
	if w == nil || w.worn < c.f.Elapsed-departure || w.wearer != c.f.Lineup[tank] || p.v.Level != 20 || c.wipes != 0 {
		c.fail("missing chain or passage")
	}
	t.Logf("%s equipped %.1fs%s", w.name, w.worn, w.replacement)
}

func TestVintnerSupper(t *testing.T) {
	source := os.Getenv("KITHLANDS_SUPPER_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_SUPPER_REPLAY to the level 20 return save from TestVintner")
	}
	p, proof := tradePassage(t, source, os.Getenv("KITHLANDS_SUPPER_PROOF"))
	c := p.campaign
	start, gold, skill := c.f.Elapsed, c.f.Gold, c.f.secondarySkill("Cooking")
	p.turn("retreat")
	p.visit("market")
	p.supply("brook", 6)
	p.supply("market_spice", 1)
	p.visit("hearth")
	for range 4 {
		p.turn("make:brook_skewer")
	}
	l := c.f.studiesB.supper
	q, ok := c.f.tradeOrderQuest(&l.tradeOrder)
	if !ok || !c.f.needsRank(&l.reliefOrder) {
		t.Fatal("missing supper", c.f.secondarySkill("Cooking"), c.f.Goods)
	}
	c.acceptQuest(q.ID)
	proof("assignment")
	p.route("hearth", "trade:train:Cooking:150:alden")
	if c.f.needsRank(&l.reliefOrder) {
		c.fail("missing journeyman training")
	}
	dish := l.Dishes[0]
	before := c.f.count(dish.Item)
	pierChoice(c, l.Post, ":pot:0")
	if card := c.v.Council; card == nil || len(card.Replies) != 2 {
		c.fail("no choice of pots")
	}
	c.turn("reply:" + c.v.Council.Replies[0].ID)
	if c.f.count(dish.Item) != before-1 || c.f.count(dish.Sample) != 1 || c.f.count(l.Spice) != 0 {
		c.fail("missing supper")
	}
	proof("pot")
	c.visit(q.NPC)
	c.claim(q.ID)
	p.route("hearth", "make:brook_skewer", "make:brook_skewer")
	if c.f.count(l.Spice) != 1 {
		c.fail("missing daily spice or repeat award")
	}
	c.tick("consume:" + dish.Sample)
	for range 120 {
		if c.f.supply.id == "" {
			break
		}
		c.tick("")
	}
	buff := c.f.rules.Supplies[dish.Sample].Buff
	proof("meal")
	if c.f.Buffs[buff] <= c.f.Elapsed || !c.f.done(q.ID) || c.f.count(dish.Sample) != 0 {
		c.fail("missing meal bonus")
	}
	t.Logf("Supper %.1fs Cooking %d to %d, net %+dg, %s %.1fs", c.f.Elapsed-start, skill, c.f.secondarySkill("Cooking"), c.f.Gold-gold, buff, c.f.Buffs[buff]-c.f.Elapsed)
}

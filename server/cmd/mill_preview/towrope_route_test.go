package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTowropeRoute(t *testing.T) {
	const id = "alden"
	const pattern = "pattern_towrope"
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	c := campaign{t: t, f: f, low: 100, walkQuests: true}
	act := c.tick
	act("create:alden:cleave")
	if c.v.Creating || c.v.Level != 1 || f.soloID() != id || f.hasProfession("Herbalism") {
		c.fail("expected a level one founder without trades")
	}
	flax, trout := f.count("flax"), f.count("trout")
	work := pilotBakery(&c)
	center := f.almanac.Places[id].center
	c.input(fieldCommand{Go: true, point: center})
	waitFor(t, f, func() bool { return len(f.path) == 0 })
	act("trade:learn:Weaving")
	if !f.hasProfession("Herbalism") {
		t.Fatal("missing herbalism", f.Progress.Message)
	}
	act("recipe-pin:" + pattern)
	checkPlan := func(want string) {
		t.Helper()
		v := f.frame(false)
		if v.RecipePlan == nil || !strings.Contains(strings.Join(v.RecipePlan.Lines, " "), want) {
			t.Fatalf("expected %q in %+v", want, v.RecipePlan)
		}
	}
	checkPlan("Pella Reed")
	act("sky:Dusk")
	checkPlan("Join Pella Reed")
	act("sky:round:alden:2:join")
	checkPlan("Meet Pella Reed")
	walkToLesson(t, f)
	waitFor(t, f, func() bool { return f.skyReport().Instructor.Can })
	checkPlan("Choose a guild reward")
	act("sky:round:alden:2:supply")
	if f.count("flax") != flax+2 || !hollowRecipe(t, f, pattern).Learned {
		t.Fatal("missing weaving lesson or second flax", f.Progress.Message)
	}
	checkPlan("Pilots’ Graveyard")
	work(hollowNode(id))
	checkPlan("Return to camp")
	reed := f.count("reed")
	if reed < 1 {
		t.Fatal("no reed", f.Progress.Message)
	}
	act("story:leave")
	if f.soloID() != "" || f.Lineup[f.Leader] != id {
		t.Fatal("Alden did not return to camp", f.Progress.Message)
	}
	checkPlan("Camp workbench")
	c.visit("bench")
	checkPlan("Ready to craft")
	before := len(f.Equipment)
	act("make:" + pattern)
	if len(f.Equipment) != before+1 || f.count("flax") != flax || f.count("trout") != trout+1 || f.count("reed") != reed-1 {
		t.Fatal("craft failed", f.Progress.Message, f.Goods)
	}
	if f.frame(false).RecipePlan != nil {
		t.Fatal("finished necklace still tracked")
	}
	piece := f.Equipment[before]
	if !strings.HasPrefix(piece.Name, "Towrope knot") {
		t.Fatal("wrong necklace", piece.Name)
	}
	_, base, _, _, _ := f.memberBonuses(f.Leader)
	act("equip:" + piece.ID)
	_, armor, _, _, _ := f.memberBonuses(f.Leader)
	if armor <= base {
		t.Fatal("no armor increase", f.Progress.Message)
	}
	path := filepath.Join(t.TempDir(), "towrope.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	_, restored, _, _, _ := loaded.memberBonuses(loaded.Leader)
	if restored != armor || !hollowRecipe(t, loaded, pattern).Learned {
		t.Fatal("lost necklace armor or lesson on reload", restored, armor)
	}
	c.f = loaded
	act("story:" + id)
	d := loaded.story(id)
	c.visit(d.stepID(0))
	if card := c.v.Council; card == nil || card.Clue != d.Detour.Stops[2].FirstBasket.Request {
		c.fail("missing Driftwood handoff after return to the mill")
	}
	act("reply:opening:" + id)
	if loaded.Chapters[id] != 1 {
		c.fail("could not start the mill story")
	}
	enemy := loaded.foe(d.stepID(1))
	if enemy == nil {
		c.fail("missing sluice bat")
	}
	power := loaded.combatSpec(enemy.fieldEnemy).Power + enemy.Level
	damage := func() int { return loaded.incomingDamage(enemy, loaded.Leader, power, false, false) }
	with := damage()
	act("equip:" + piece.ID)
	without := damage()
	act("equip:" + piece.ID)
	if damage() != with || with >= without {
		c.fail("inconsistent necklace protection")
	}
	t.Logf("Sluice attack damage without necklace %d, with necklace %d", without, with)
	beforeFight := c.encounters
	for range 150 {
		if loaded.Chapters[id] > 1 && !c.v.Combat {
			break
		}
		switch {
		case c.v.Combat:
			c.fight()
		case len(loaded.path) == 0:
			c.input(fieldCommand{Go: true, point: loaded.place(d.stepID(1)).point})
		default:
			c.turn("")
		}
	}
	if loaded.Chapters[id] < 2 || c.encounters == beforeFight || c.wipes != 0 {
		c.fail("failed to clear the sluice")
	}
	_, active, _, _, _ := loaded.memberBonuses(loaded.Leader)
	if active != armor {
		c.fail("lost crafted armor on returning to the story")
	}
	t.Logf("Tracked movement %.1f m, encounters %d, wipes %d, armor %d to %d, chapter %d", c.walked, c.encounters, c.wipes, base, active, loaded.Chapters[id])
}

func pilotBakery(c *campaign) func(string) {
	flax := c.f.count("flax")
	work := pilotBreadOrder(c, [3]int{2, 1, 3})
	if c.f.count("flax") != flax+1 {
		c.fail("missing Driftwood flax")
	}
	return work
}
func pilotBreadOrder(c *campaign, order [3]int) func(string) {
	const id = "alden"
	t, f, act := c.t, c.f, c.tick
	host := stopID(id, 0)
	c.visit(host)
	act("reply:detour:alden:accept")
	work := func(site string) {
		t.Helper()
		c.approachQuest("use:" + site)
		act("use:" + site)
		if f.gathering != site {
			t.Fatalf("could not work at %s: %s", site, f.Progress.Message)
		}
		for i := 0; i < 300 && f.gathering != ""; i++ {
			act("")
		}
		if f.gathering != "" {
			t.Fatalf("harvest timed out at %s", site)
		}
	}
	trout := f.count("trout")
	for _, island := range order {
		for range 3 {
			bed, _ := f.bakeryProgress(f.story(id))
			work(workID(id, bed))
		}
		work(workID(id, 2))
		work(workID(id, 3))
		c.visit(stopID(id, island))
	}
	c.visit(host)
	card := f.detourCard()
	if card == nil || len(card.Errand.Choices) == 0 {
		t.Fatal("missing turn-in", f.Progress.Message)
	}
	act("reply:detour:alden:complete:" + card.Errand.Choices[0].ID)
	if f.count("trout") != trout+2 || f.Marks["first_basket:"+detourID(id)] != order[0] {
		t.Fatal("missing basket supplies", f.Goods)
	}
	return work
}

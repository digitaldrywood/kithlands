package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLastSlice(t *testing.T) {
	if fresh(t).secondToll.coal.slice != nil {
		t.Fatal("trial service on starter route")
	}
	dir := trialBandDir(t)
	for crew := 1; crew <= 2; crew++ {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.step(fieldCommand{}, time.Unix(1, 0))
		f.openSchool()
		f.awardXP(f.rules.Levels[15] - f.Progress.XP)
		f.rest(&f.Progress)
		d := f.secondToll.coal.slice
		if f.sliceBook(nil) != nil || f.knowsPattern(d.Recipe) {
			t.Fatal("early recipe")
		}
		f.questItem("done:coal_water", 1)
		f.questItem("accepted:"+sliceQuest, 1)
		f.warpInFormation(f.place(d.Grate).point)
		f.sliceReply(d.Grate, "pick:1")
		if f.sliceStage() != 0 {
			t.Fatal("guard bypassed")
		}
		_, guard := f.liveFoe(d.Guard)
		guard.HP = 0
		f.sliceReply(d.Grate, "pick:1")
		if !f.knowsPattern(d.Recipe) {
			t.Fatal("missing crust")
		}
		if crew == 1 {
			f.warpInFormation(f.place(d.Pan).point)
			f.setCount(d.Fruit, d.Apples)
			f.setCount(d.Herb, 1)
			f.setCount(d.Crust, 0)
			f.Gold = 0
			if f.hasProfession(d.Recipe.Profession) || d.needs(f, f.ingredientClaims()) {
				t.Fatal("expected a self-sufficient apprentice")
			}
			pulse(f, fieldCommand{Action: "trade:train:Cooking:75:" + f.Lineup[f.Leader]})
			if !f.hasProfession(d.Recipe.Profession) {
				t.Fatal("Cooking lesson failed", f.Progress.Message)
			}
			for range 5 {
				pulse(f, fieldCommand{Action: "make:" + d.Crust})
			}
			if n := f.count(d.Fruit); n != 1 || f.secondarySkill(d.Recipe.Profession) < 25 || f.ingredientClaims().needed(d.Fruit) != 1 {
				t.Fatalf("practice failed, %d apples remain, %s", n, f.Progress.Message)
			}
			pulse(f, fieldCommand{Action: "make:" + d.Crust})
			if f.count(d.Fruit) != 1 {
				t.Fatal("dried the reserved apple")
			}
			pulse(f, fieldCommand{Action: "make:" + sliceRecipe})
			if f.sliceStage() != 2 || f.ingredientClaims().needed(d.Recipe.Output) != 1 {
				t.Fatal("missing dinner", f.Progress.Message)
			}
			f.warpInFormation(f.place(d.Basket).point)
			f.sliceReply(d.Basket, "eat:1")
			if f.Marks[sliceCrew] != crew || f.ingredientClaims().needed(d.Recipe.Output) != 0 {
				t.Fatal("lost dinner")
			}
		} else {
			f.warpInFormation(f.place(d.Basket).point)
			f.setCount(d.Herb, 0)
			f.Gold = d.Replace - 1
			f.sliceReply(d.Basket, fmt.Sprintf("buy:%d", f.Gold))
			if f.count(d.Herb) != 0 || f.Gold != d.Replace-1 {
				t.Fatal("underpaid")
			}
			f.Gold = 2 * d.Replace
			buy := fmt.Sprintf("buy:%d", f.Gold)
			f.sliceReply(d.Basket, buy)
			f.sliceReply(d.Basket, buy)
			if f.count(d.Herb) != 1 || f.Gold != d.Replace {
				t.Fatal("replacement receipt")
			}
			f.questItem(sliceCrew, crew)
		}
		f.questItem("done:"+sliceQuest, 1)
		i, e := f.liveFoe(yardClinker)
		cage := f.place(f.secondToll.coal.Yard.Jobs[3].Steps[1].Site).point
		e.point = cage
		strike := f.currentPatrol(i).FollowUp
		f.dropBallast(e, strike, point{}, 4, crew == 2)
		if f.Marks[sliceSpent] != 0 {
			t.Fatal("crew wasted away from cage")
		}
		hp := e.HP
		f.dropBallast(e, strike, cage, 4, crew == 2)
		if f.Marks[sliceSpent] != 1 || f.sliceHelp(crew) != nil || crew == 1 && liveBlast(e) || crew == 2 && hp-e.HP != e.MaxHP*(f.secondToll.coal.Yard.Cage.Fracture+d.Bonus)/100 {
			t.Fatalf("crew %d did not help once", crew)
		}
	}
}

func TestEarnedLastSlice(t *testing.T) {
	root := os.Getenv("KITHLANDS_SLICE_REPLAY")
	if root == "" {
		t.Skip("needs an earned Orchard arrival")
	}
	dir := trialBandDir(t)
	p, save := earnedDrillWithGame(t, trialGame20(t), dir, filepath.Join(root, "orchard-rail.json"), "pie")
	p.continuous = true
	c := p.campaign
	p.previous = c.f.Elapsed
	pierChoice(c, coalHome, ":back")
	pilotSpill(p, 1, 2)
	pierChoice(c, coalTram, ":out")
	p.continuous = false
	pies := pilotBakeSlice(p, save)
	d := c.f.secondToll.coal.slice
	for _, crew := range []int{1, 2} {
		t.Run(fmt.Sprint(crew), func(t *testing.T) {
			q, snap := earnedDrillWithGame(t, trialGame20(t), dir, p.path, fmt.Sprintf("crew%d", crew))
			b := q.campaign
			q.previous = b.f.Elapsed
			choice := fmt.Sprintf(":slice:eat:%d", crew)
			pierChoice(b, d.Basket, choice)
			b.turn("reply:toll:" + d.Basket + choice)
			b.visit(d.Quest.NPC)
			b.claim(sliceQuest)
			q.checkpoint("Fed crew")
			if b.f.count(d.Recipe.Output) != pies || !b.f.done(sliceQuest) || b.f.Marks[sliceCrew] != crew || !b.f.knowsPattern(d.Recipe) {
				b.fail("lost dinner choice")
			}
			snap("paid")
		})
	}
}

func TestEarnedSliceCage(t *testing.T) {
	root := os.Getenv("KITHLANDS_SLICE_CREWS")
	if root == "" {
		t.Skip("needs the paid basket saves from TestEarnedLastSlice")
	}
	dir := trialBandDir(t)
	for _, crew := range []int{1, 2} {
		t.Run(fmt.Sprint(crew), func(t *testing.T) {
			name := fmt.Sprintf("crew%d", crew)
			p, save := earnedDrillWithGame(t, trialGame20(t), dir, filepath.Join(root, name+"-paid.json"), name)
			c := p.campaign
			if !c.f.done(sliceQuest) || c.f.Marks[sliceCrew] != crew || c.f.Marks[sliceSpent] != 0 {
				t.Fatal("wrong starting crew")
			}
			p.continuous = true
			p.previous = c.f.Elapsed
			pilotYard(p, dir, false, 3)
			pierChoice(c, coalTram, ":out")
			p.bunk("coal_bay")
			j := c.f.secondToll.coal.Yard.Jobs[3]
			c.acceptQuest(j.Quest.ID)
			pierChoice(c, j.Steps[0].Site, ":0:0")
			p.bunk("coal_dorm")
			save("approach")
			checkSliceCrab(c, crew, save)
		})
	}
}

func checkSliceCrab(c *campaign, crew int, save func(string)) {
	cage := c.f.place(c.f.secondToll.coal.Yard.Jobs[3].Steps[1].Site).point
	c.input(fieldCommand{Go: true, point: cage})
	for range 400 {
		if c.v.Combat {
			break
		}
		c.tick("")
	}
	i, e := c.f.liveFoe(yardClinker)
	if !c.v.Combat || e == nil || c.v.Target != e.ID {
		c.fail("no crab")
	}
	opener := c.f.currentPatrol(i).Opener
	for range 50 {
		if e.Cast == opener.Name {
			break
		}
		c.tick("")
	}
	c.t.Logf("Cage throw at %.2f from rig, crab %.2f at warning", cage.dist(point{e.AOEX, e.AOEZ}), cage.dist(e.point))
	save("cast")
	if cue := c.f.sliceWarning(e, c.f.currentPatrol(i).FollowUp); cue == "" {
		c.fail("missing crew cue")
	}
	if crew == 1 {
		c.tick("engage:" + e.ID)
	} else {
		exit := c.v.Party[c.f.Leader].DodgeExit
		if exit == nil {
			c.fail("missing dodge exit")
		}
		c.input(fieldCommand{Go: true, point: *exit})
	}
	for range 40 {
		if e.Cast != opener.Name || e.Remaining <= 0 {
			break
		}
		c.tick("")
	}
	c.t.Logf("After Loose bricks %.2f from rig HP %d crab %d cast %s", cage.dist(e.point), c.v.Party[0].HP, e.HP, e.Cast)
	if c.f.Marks[sliceSpent] != 1 {
		c.fail("crew missed the throw")
	}
	for range 480 {
		if !c.v.Combat {
			break
		}
		c.fight()
	}
	if c.v.Combat || c.wipes != 0 || c.f.foe(yardClinker) != nil {
		c.fail("cage not cleared")
	}
	save("clear")
}

func pilotBakeSlice(p *pilgrimage, save func(string)) int {
	t, c := p.t, p.campaign
	start, kills := c.f.Elapsed, c.kills
	d := c.f.secondToll.coal.slice
	c.acceptQuest(sliceQuest)
	coalGuide(p, d.Quest, d.Grate, true)
	save("start")
	c.visit(d.Grate)
	save("grate")
	replyPier(c, d.Grate, ":slice:pick:0")
	if c.f.sliceStage() != 0 {
		c.fail("dusty apples")
	}
	replyPier(c, d.Grate, ":slice:pick:1")
	p.checkpoint("Neve’s crust")
	coalGuide(p, d.Quest, d.Pan, true)
	c.visit(d.Pan)
	save("pan")
	checkRecipe := func(id string) {
		t.Helper()
		if !slices.ContainsFunc(c.v.Quests, func(row journalEntry) bool { return row.ID == sliceQuest && row.Recipe == id }) {
			c.fail("missing recipe lead " + id)
		}
		if !slices.ContainsFunc(c.v.Recipes, func(r fieldRecipe) bool { return r.ID == sliceRecipe && r.Learned && r.LessonSource == d.Quest.Name }) {
			c.fail("hidden griddle lesson")
		}
	}

	skill := func() int { return c.f.secondarySkill(d.Recipe.Profession) }
	if skill() == 0 {
		c.turn("trade:train:Cooking:75:" + c.f.Lineup[c.f.Leader])
	}
	for skill() < secondaryRequirement(d.Recipe.Level) {
		checkRecipe(d.Crust)
		before := skill()
		c.turn("make:" + d.Crust)
		if skill() <= before {
			c.fail("no training")
		}
	}
	checkRecipe(sliceRecipe)
	save("ready")
	pies := c.f.count(d.Recipe.Output)
	c.turn("make:" + sliceRecipe)
	if c.f.count(d.Recipe.Output) != pies+1 || c.f.sliceStage() != 2 {
		c.fail("no pie")
	}
	coalGuide(p, d.Quest, d.Basket, true)
	c.visit(d.Basket)
	save("basket")
	p.checkpoint("Dinner baskets")
	t.Logf("Harvest and bake %.1fs kills %d Cooking %d", c.f.Elapsed-start, c.kills-kills, skill())

	return pies
}
func pilotSliceDelivery(p *pilgrimage, crew int) {
	c := p.campaign
	if !c.f.inCoal(c.f.anchor()) {
		pierChoice(c, coalTram, ":out")
	}
	pilotBakeSlice(p, func(string) {})
	d := c.f.secondToll.coal.slice
	pierChoice(c, d.Basket, fmt.Sprintf(":slice:eat:%d", crew))
	c.visit(d.Quest.NPC)
	c.claim(sliceQuest)
	p.checkpoint("Fed crew")
	if !c.f.done(sliceQuest) || c.f.Marks[sliceCrew] != crew {
		c.fail("missing dinner")
	}
}

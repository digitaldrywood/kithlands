package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSailSupply(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	d := &f.secondToll.works.rescue
	f.awardXP(f.rules.Levels[11] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place(d.Stores).point)
	f.Gold = 50
	if f.stitchBook(nil) != nil || f.knowsPattern(d.Recipe) || !f.encounterDormant(stitchWing) || !f.encounterDormant(stitchWolf) {
		t.Fatal("early rescue")
	}
	f.questItem("done:"+d.Quest.After, 1)
	f.stitchReply(d.Stores, "buy:0:50")
	if f.Gold != 50 || !f.encounterDormant(stitchWolf) || f.foe(stitchWolf) != nil || f.foe(stitchWing) != nil {
		t.Fatal("started on skipped route")
	}
	f.questItem("accepted:"+stitchQuest, 1)
	f.Gold = d.Price - 1
	f.stitchReply(d.Stores, fmt.Sprintf("buy:0:%d", f.Gold))
	if f.stitchStep() != 0 {
		t.Fatal("underpaid")
	}
	f.Gold = 2 * d.Price
	buy := fmt.Sprintf("buy:0:%d", f.Gold)
	before := f.count(d.Cloth)
	f.stitchReply(d.Stores, buy)
	f.stitchReply(d.Stores, buy)
	if f.Gold != d.Price || f.count(d.Cloth) != before+d.Stock || f.stitchStep() != 1 {
		t.Fatal("wrong purchase")
	}
	f.warpInFormation(f.place(d.Bench).point)
	f.setCount(d.Item, 0)
	pulse(f, fieldCommand{Action: "trade:train:First Aid:75:" + f.Lineup[f.Leader]})
	for range 5 {
		pulse(f, fieldCommand{Action: "make:" + d.Item})
	}
	if f.stitchStep() != 2 || !f.stitchReady() || f.count(d.Item) != 5 || f.ingredientClaims().needed(d.Item) != 1 {
		t.Fatal("novice failed", f.Progress.Message)
	}
	f.warpInFormation(f.place(d.Line).point)
	f.setCount(d.Item, 1)
	f.stitchReply(d.Line, "split")
	if f.count(d.Item) != 1 || f.stitchStep() != 2 {
		t.Fatal("spent last bandage")
	}
	f.stitchReply(d.Line, "pair")
	if f.foe(stitchWolf) == nil || f.foe(stitchWing) == nil || f.encounterDormant(stitchWolf) || f.encounterDormant(stitchWing) || f.count(d.Item) != 1 {
		t.Fatal("missing pair")
	}
	wolf := f.foe(stitchWolf)
	f.hit(wolf, f.Leader, wolf.HP*2, "attack")
	f.warpInFormation(f.place(d.Lookout).point)
	index, wing := f.liveFoe(stitchWing)
	if wing == nil {
		t.Fatal("missing remaining guard")
	}
	wing.point = point{92, 665}
	wing.Chasing = false
	f.advanceFoe(index, 0.1)
	if !wing.Chasing {
		t.Fatal("the surviving guard ignored the lookout")
	}

}

func TestEarnedTideStitch(t *testing.T) {
	root := os.Getenv("KITHLANDS_STITCH")
	if root == "" {
		t.Skip("needs solo.json and trio.json before Ren")
	}
	for _, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, fieldShared, filepath.Join(root, name+".json"), "stitch-"+name)
			c := p.campaign
			p.previous = c.f.Elapsed
			pilotSaltWorks(p, false, 2)
			p.sharesRecovery()
			pilotTideStitch(p, save)
			pilotSaltWorks(p, false, 3)
			if !c.f.done("salt_glare") {
				c.fail("lost the Shares route")
			}
		})
	}
}

func TestTideStitchUse(t *testing.T) {
	for _, combat := range []bool{false, true} {
		t.Run(fmt.Sprint(combat), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.setCount(stitchRecipe, 3)
			f.setCount("dawn_bandage", 1)
			f.Mana[0] = 4
			f.Progress.HP[0] = 1
			f.Foes[0].Chasing = combat
			f.startSupply(stitchRecipe)
			if f.count(stitchRecipe) != 3 || f.supply.Cast != "" {
				t.Fatal("untrained use")
			}
			f.saveTraining("First Aid", tradeTraining{Skill: 25, Cap: 75})
			f.startSupply(stitchRecipe)
			if f.supply.Duration != 4 || f.count(stitchRecipe) != 2 || f.bandageSeconds(f.Lineup[0]) != 60 {
				t.Fatal("stitch failed", f.Progress.Message)
			}
			f.advanceSupply(4)
			if f.Mana[0] != 24 || f.Progress.HP[0] != 1+(f.member(f.Progress, 0).MaxHP*32+50)/100 {
				t.Fatal("unexpected mixed recovery", f.Mana[0], f.Progress.HP[0])
			}
			f.saveTraining("First Aid", tradeTraining{Skill: 300, Cap: 300})
			f.startSupply("dawn_bandage")
			if f.supply.Cast != "" || f.count("dawn_bandage") != 1 {
				t.Fatal("no shared cooldown")
			}
			f.Cooldowns["bandage:"+f.Lineup[0]] = 0
			f.startSupply(stitchRecipe)
			f.advanceSupply(1)
			f.applyHit(&f.Foes[0], 0, 2, false, "", 0)
			if f.supply.Cast != "" || f.count(stitchRecipe) != 1 || f.Mana[0] != 29 {
				t.Fatal("interruption missed")
			}
			f.Cooldowns["bandage:"+f.Lineup[0]] = 0
			f.startSupply("dawn_bandage")
			f.advanceSupply(4)
			if f.Progress.HP[0] != f.member(f.Progress, 0).MaxHP {
				t.Fatal("late recipe lost")
			}
		})
	}
}

func pilotTideStitch(p *pilgrimage, save func(string)) {
	c, t := p.campaign, p.t
	d := c.f.secondToll.works.rescue
	if c.v.Level < d.Quest.Level || c.f.stitchReady() {
		t.Fatal("expected a novice after Rain for a dry mouth", c.v.Level, c.f.secondarySkill(d.Recipe.Profession))
	}
	start, gold, kills, battle := c.f.Elapsed, c.f.Gold, c.kills, c.combat
	c.acceptQuest(stitchQuest)
	p.saltDirection(stitchQuest, d.Stores, true, false)
	c.visit(d.Stores)
	save("bolt")
	split := c.f.Progress.Size == 1
	if split {
		replyPier(c, d.Stores, ":rescue:net")
		p.saltDirection(stitchQuest, d.Net, true, false)
		pierChoice(c, d.Net, ":rescue:pick:0")
		if c.f.stitchStep() != 0 {
			c.fail("brittle flax accepted")
		}
		replyPier(c, d.Net, ":rescue:pick:1")
	} else {
		replyPier(c, d.Stores, fmt.Sprintf(":rescue:buy:0:%d", gold))
		if c.f.Gold != gold-d.Price {
			c.fail("wrong charge")
		}
	}
	if p.saltDirection(stitchQuest, d.Bench, true, false).Recipe != d.Item {
		c.fail("no bench lead")
	}
	c.visit(d.Bench)
	if !c.f.hasProfession(d.Recipe.Profession) {
		c.turn("trade:train:First Aid:75:" + c.f.Lineup[c.f.Leader])
	}
	for !c.f.stitchReady() {
		skill := c.f.secondarySkill(d.Recipe.Profession)
		c.turn("make:" + d.Item)
		if c.f.secondarySkill(d.Recipe.Profession) <= skill {
			c.fail("untrained")
		}
	}
	if c.f.stitchStep() == 1 {
		c.turn("make:" + d.Item)
	}
	p.saltDirection(stitchQuest, d.Line, true, false)
	c.visit(d.Line)
	save("runner")
	bandages := c.f.count(d.Item)
	if split {
		replyPier(c, d.Line, ":rescue:split")
		bandages--
	} else {
		replyPier(c, d.Line, ":rescue:pair")
	}
	p.checkpoint("Kite line")
	if c.f.foe(stitchWolf) == nil || (c.f.foe(stitchWing) == nil) != split || c.f.encounterDormant(stitchWolf) || c.f.encounterDormant(stitchWing) != split || c.f.count(d.Item) != bandages {
		c.fail("wrong split")
	}
	p.saltDirection(stitchQuest, d.Lookout, true, false)
	save("approach")
	before := c.kills
	c.input(fieldCommand{Go: true, point: c.f.place(d.Lookout).point})
	overlap := false
	for i := 0; i < 780 && !c.f.stitchClear(); i++ {
		a, b := c.f.foe(stitchWolf), c.f.foe(stitchWing)
		if a != nil && b != nil && a.Chasing && b.Chasing {
			overlap = true
		}
		if c.v.Combat {
			c.fight()
		} else if len(c.f.path) == 0 {
			c.input(fieldCommand{Go: true, point: c.f.place(d.Lookout).point})
		} else {
			c.tick("")
		}
	}
	if overlap == split {
		c.fail("wrong pressure in rescue")
	}
	c.visit(d.Lookout)
	if !c.f.stitchClear() || c.kills != before+2 || c.wipes != 0 {
		c.fail("missing rescue fight")
	}
	save("lookout")
	replyPier(c, d.Lookout, ":rescue:dress")
	if !c.f.supply.patient {
		c.fail("no rescue channel")
	}
	if split {
		c.input(fieldCommand{DX: -1})
		if c.f.supply.patient || c.f.count(d.Item) != bandages || c.f.stitchStep() != 3 {
			c.fail("movement lost a roll")
		}
		c.tick("")
		pierChoice(c, d.Lookout, ":rescue:dress")
	}
	p.checkpoint("A sail for two")
	if !c.f.supply.patient {
		c.fail("rescue lost on reload")
	}
	for i := 0; i < 75 && c.f.supply.patient; i++ {
		c.tick("")
	}
	if c.f.count(d.Item) != bandages-1 || c.f.stitchStep() != 4 {
		c.fail("unfinished dressing")
	}
	p.saltDirection(stitchQuest, d.Quest.NPC, true, true)
	c.visit(d.Quest.NPC)
	c.claim(stitchQuest)
	p.checkpoint("Olsa teaches the stitch")
	c.visit(d.Bench)
	if !slices.ContainsFunc(c.v.Recipes, func(r fieldRecipe) bool {
		return r.ID == stitchRecipe && r.Learned && r.CanMake && r.LessonSource == d.Quest.Name
	}) {
		c.fail("no usable reward")
	}
	save("unlocked")
	held := c.f.count(stitchRecipe)
	c.turn("make:" + stitchRecipe)
	if c.f.count(stitchRecipe) != held+1 {
		c.fail("failed to make Tide stitch")
	}
	save("paid")
	t.Logf("Sail rescue %.1fs controlled %.1fs combat %d kills %d downs %d gold net %d bandages spent First Aid %d", c.f.Elapsed-start, float64(c.combat-battle)*fieldPulse.Seconds(), c.kills-kills, c.downs, c.f.Gold-gold, 1+c.f.Marks[stitchSplit], c.f.secondarySkill(d.Recipe.Profession))
	if c.v.Party[c.f.Leader].HP < c.v.Party[c.f.Leader].MaxHP {
		pilotConsume(c, stitchRecipe)
		if c.f.bandageSeconds(c.f.Lineup[c.f.Leader]) <= 0 {
			c.fail("lost cooldown")
		}
	}
}

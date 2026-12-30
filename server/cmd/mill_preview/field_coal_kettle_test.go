package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEarnedKettle(t *testing.T) {
	root := os.Getenv("KITHLANDS_KETTLE_SLIPS")
	if root == "" {
		t.Skip("needs the earned solo and trio Beryl fitting slips")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p := wireCrewPilot(t, dir, filepath.Join(root, name+"-beryl-slip.json"), side)
			c := p.campaign
			q := p.f.secondToll.coal.Yard.Jobs[3].Quest
			j := p.f.secondToll.coal.Sounding.Jobs[0]
			q.NPC = j.Quest.NPC
			p.visit(q.NPC)
			p.turnInFitting(q, 0)
			p.equipRoadFitting(q)
			p.acceptQuest(j.Quest.ID)
			for n := range j.Steps {
				s := c.f.sowStep(&j, n)
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
			}
			p.visit(q.NPC)
			p.claim(j.Quest.ID)
			start, kills := c.f.Elapsed, c.kills
			d := c.f.secondToll.coal.Sounding.Kettle
			p.saveMintGuide(name + "-kettle-beryl")
			p.acceptQuest(kettleQuest)
			coalGuide(p, d.Quest, d.Wheel, true)
			c.visit(d.Wheel)
			p.saveMintGuide(name + "-kettle-choice")
			replyPier(c, d.Wheel, fmt.Sprintf(":kettle:vent:%d", side+1))
			bed := []string{d.Cool, d.Hot}[side]
			coalGuide(p, d.Quest, bed, true)
			c.visit(bed)
			p.saveMintGuide(name + "-kettle-bed")
			if c.kills-kills != side {
				c.fail("wrong flue patrol")
			}
			replyPier(c, bed, fmt.Sprintf(":kettle:dig:%d", side))
			if c.f.kettleStage() != 1 {
				c.fail("bad cut accepted")
			}
			replyPier(c, bed, fmt.Sprintf(":kettle:dig:%d", 1-side))
			coalGuide(p, d.Quest, d.Pan, true)
			c.visit(d.Pan)
			if !c.f.hasProfession("Cooking") {
				c.turn("trade:train:Cooking:75:" + c.f.Lineup[c.f.Leader])
			}
			p.saveMintGuide(name + "-kettle-pot")
			if !slices.ContainsFunc(c.v.Quests, func(r journalEntry) bool { return r.ID == kettleQuest && r.Recipe == brothRecipe }) || !slices.ContainsFunc(c.v.Recipes, func(r fieldRecipe) bool { return r.ID == brothRecipe && r.Learned && r.LessonSource == d.Quest.Name }) {
				c.fail("missing Steam broth lesson")
			}
			skill := c.f.training("Cooking")
			_, gain := skill.grade(d.Recipe.Level)
			c.turn("make:" + brothRecipe)
			if c.f.kettleStage() != 3 || c.f.secondarySkill("Cooking") != min(skill.Skill+gain, skill.Cap) {
				c.fail("broth practice failed")
			}
			coalGuide(p, d.Quest, d.Wheel, true)
			pierChoice(c, d.Wheel, ":kettle:serve")
			p.visit(q.NPC)
			p.claim(kettleQuest)
			p.continuous = false
			trialCheckpoint(p, dir)
			p.continuous = true
			if !p.f.done(kettleQuest) || !p.f.knowsPattern(d.Recipe) || p.f.Marks[kettleBed] != side+1 {
				c.fail("lost kitchen")
			}
			t.Logf("Beryl %s %.1fs %d fights Cooking %d→%d mana %.1f", name, c.f.Elapsed-start, c.kills-kills, skill.Skill, c.f.secondarySkill("Cooking"), c.f.Mana[0])
			if side == 1 {
				c.visit(d.Pan)
				c.turn("make:" + brothRecipe)
				if c.f.count(brothRecipe) < 1 || c.f.kettlePots() != 0 {
					c.fail("no second batch")
				}
				p.saveMintGuide(name + "-kettle-meal")
				begin, mp, stock := c.f.Elapsed, c.f.Mana[c.f.Leader], c.f.count(brothRecipe)
				c.tick("consume:" + brothRecipe)
				for range 100 {
					if c.f.supply.id == "" {
						break
					}
					c.tick("")
				}
				if c.f.count(brothRecipe) != stock-1 || c.f.Mana[c.f.Leader] <= mp {
					c.fail("second batch not usable between pulls")
				}
				t.Logf("Tuning House %.1fs mana %.1f→%.1f", c.f.Elapsed-begin, mp, c.f.Mana[c.f.Leader])
			}
			pilotSounding(p, dir, false)
			if side == 0 {
				c.visit(d.Wheel)
				p.saveMintGuide(name + "-kettle-paid")
				replyPier(c, d.Wheel, ":kettle:pot:0")
				if c.f.kettlePots() != 1 || c.f.count(brothRecipe) == 0 {
					c.fail("missing saved pot")
				}
			}
			if c.wipes > 0 || !c.f.done(sowFinish) {
				c.fail("lost west gate")
			}
		})
	}
}

func TestBankedFire(t *testing.T) {
	if fresh(t).secondToll.coal.Sounding.Kettle.Quest.Goal != 0 {
		t.Fatal("starter recipe")
	}
	dir := trialBandDir(t)
	for _, full := range []bool{false, true} {
		t.Run(fmt.Sprint(full), func(t *testing.T) {
			p := choirPilot(t, dir, false)
			c, f := p.campaign, p.f
			d := f.secondToll.coal.Sounding.Kettle
			if full {
				for range f.freeSpaces(companyBag) {
					f.rollGear("", 1)
				}
			}
			before := len(f.Equipment)
			f.questItem("done:"+d.Quest.After, 1)
			f.questItem("accepted:"+kettleQuest, 1)
			f.warpInFormation(f.place(d.Wheel).point)
			f.kettleReply(d.Wheel, "vent:2")
			f.warpInFormation(f.place(d.Hot).point)
			f.kettleReply(d.Hot, "dig:0")
			if f.kettleStage() != 1 || f.knowsPattern(d.Recipe) {
				t.Fatal("hot bed unguarded")
			}
			f.warpInFormation(f.place(d.Wheel).point)
			f.kettleReply(d.Wheel, "vent:1")
			f.warpInFormation(f.place(d.Cool).point)
			f.kettleReply(d.Cool, "dig:1")
			f.kettleReply(d.Cool, "dig:1")
			if f.count("mint") != 1 || f.count("sunroot") != 1 || f.ingredientClaims().needed("mint") != 1 {
				t.Fatal("wrong harvest")
			}
			if full {
				f.warpInFormation(f.place(d.Wheel).point)
				f.setCount("sunroot", 0)
				f.Gold = d.Price - 1
				order := fmt.Sprintf("buy:%d", d.Price)
				f.kettleReply(d.Wheel, order)
				if f.count("sunroot") != 0 || f.Gold != d.Price-1 {
					t.Fatal("short payment")
				}
				f.Gold = d.Price
				f.kettleReply(d.Wheel, order)
				f.kettleReply(d.Wheel, order)
				if f.count("sunroot") != 1 || f.Gold != 0 || f.count("mint") != 2 {
					t.Fatal("spare set replay")
				}
			}
			f.warpInFormation(f.place(d.Pan).point)
			f.Gold = 0
			c.tick("make:" + brothRecipe)
			if f.kettleStage() != 2 || f.count(brothRecipe) != 0 {
				t.Fatal("untrained cook")
			}
			c.tick("trade:train:Cooking:75:" + f.Lineup[f.Leader])
			c.tick("make:" + brothRecipe)
			if f.kettleStage() != 3 || f.ingredientClaims().needed(brothRecipe) != 1 || f.count(brothRecipe) != 1 {
				c.fail("unprotected dinner")
			}
			f.warpInFormation(f.place(d.Wheel).point)
			f.kettleReply(d.Wheel, "serve")
			f.kettleReply(d.Wheel, "serve")
			if f.kettleStage() != 4 || f.count(brothRecipe) != 0 {
				t.Fatal("dinner replay")
			}
			f.questItem("done:"+kettleQuest, 1)
			f.questItem("done:"+draftQuest, 1)
			f.kettleReply(d.Wheel, "pot:0")
			trialCheckpoint(p, dir)
			f = c.f
			f.kettleReply(d.Wheel, "pot:0")
			if f.kettlePots() != 1 || f.count(brothRecipe) != 1 || len(f.Equipment) != before || f.bagFull(companyBag) != full || !f.knowsPattern(d.Recipe) {
				c.fail("lost or duplicated delivery")
			}
			f.Progress.HP[0], f.Mana[0] = 1, 0
			c.tick("consume:" + brothRecipe)
			for range 100 {
				if f.supply.id == "" {
					break
				}
				c.tick("")
			}
			if f.Progress.HP[0] < f.member(f.Progress, 0).MaxHP*3/10 || f.Mana[0] < 69 || f.count(brothRecipe) != 0 {
				c.fail("broth did not restore health and mana")
			}
		})
	}
}

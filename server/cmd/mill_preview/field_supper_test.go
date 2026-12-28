package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestFerrySupper(t *testing.T) {
	for i := range 2 {
		f := fresh(t)
		l := &f.studiesB.supper
		q := orderTrial(t, f, "supper", l, &l.tradeOrder)
		f.Gold = 0
		post := f.place(l.Post)
		visit := func() { f.warp(post.point); f.visitWorkshop(post) }
		f.setCount(l.Fruit, 2)
		visit()
		act := trialReply(t, f, 0)
		f.kilnReply(act)
		f.kilnReply(act)
		if f.Gold != 3 || f.count(l.Fruit) != 0 {
			t.Fatal("unfunded training")
		}
		f.warp(f.place(q.To).point)
		train := "trade:train:Cooking:150:alden"
		f.commerce(train)
		f.commerce(train)
		if f.Gold != 0 || f.needsRank(&l.reliefOrder) {
			t.Fatal(f.Progress.Message)
		}
		d := l.Dishes[i]
		f.setCount(d.Item, 1)
		f.setCount(l.Spice, 1)
		visit()
		f.kilnReply(trialReply(t, f, 0))
		f.kilnReply(trialReply(t, f, 1-i))
		if f.Marks[q.Event] != 1 || f.count(l.Spice) != 1 || f.count(d.Item) != 1 {
			t.Fatal("wrong pot served")
		}
		act = trialReply(t, f, i)
		f.take(l.Spice, 1)
		f.kilnReply(act)
		if f.Marks[q.Event] != 1 {
			t.Fatal("missing spice")
		}
		f.give(l.Spice, 1)
		skill := f.secondarySkill("Cooking")
		f.kilnReply(act)
		f.kilnReply(act)
		if f.Marks[q.Event] != 2 || f.count(l.Spice) != 0 || f.count(d.Item) != 0 || f.count(d.Sample) != 1 || f.secondarySkill("Cooking") != skill {
			t.Fatal("unearned skill or duplicate meal")
		}
		f.warp(f.place(q.NPC).point)
		if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
			t.Fatal("turn in")
		}
		f.give(d.Sample, 1)
		f.startSupply(d.Sample)
		pulse(f, fieldCommand{DX: 1})
		pulse(f, fieldCommand{})
		buff := f.rules.Supplies[d.Sample].Buff
		if f.supply.Cast != "" || f.Buffs[buff] > f.Elapsed {
			t.Fatal("interrupted bonus")
		}
		prior := f.rules.Supplies[l.Dishes[1-i].Sample].Buff
		f.Buffs[prior] = f.Elapsed + 100
		f.Progress.HP[0] = 1
		f.startSupply(d.Sample)
		waitFor(t, f, func() bool { return f.supply.Cast == "" })
		if f.Buffs[buff] <= f.Elapsed || f.Buffs[prior] > f.Elapsed || f.Progress.HP[0] <= 1 {
			t.Fatal("meal replacement", f.Buffs, f.Progress.Message)
		}
		f.warp(f.place(q.To).point)
		for _, r := range f.economy.Recipes {
			if r.Output != d.Item {
				continue
			}
			for k, n := range r.Needs {
				f.give(k, n*2)
			}
			f.commerce("make:" + r.ID)
			f.commerce("make:" + r.ID)
		}
		if f.count(l.Spice) != 1 {
			t.Fatal("daily spice", f.Progress.Message)
		}
	}
}

func pilotReliefCrop(c *campaign, crop string, goal int) {
	c.t.Helper()
	for range 18 {
		if c.f.count(crop) >= goal {
			return
		}
		c.approachQuest("use:plot")
		c.turn("seed:" + crop)
		for range 10 {
			if c.f.Beds["plot"].Due <= c.f.Elapsed {
				break
			}
			i := slices.IndexFunc(c.v.Channels, func(card farmPlay) bool { return card.ID == "plot" })
			if i < 0 || c.v.Channels[i].Command == "" {
				c.fail("no channels for " + crop)
			}
			card := c.v.Channels[i]
			if card.Board {
				c.turn(card.Command + strconv.Itoa(plotChoice(card.Wet)))
			} else {
				c.turn(card.Command + "a")
			}
		}
		c.visit("plot")
	}
	c.fail("insufficient " + crop)
}
func TestFounderSupper(t *testing.T) {
	if os.Getenv("KITHLANDS_SUPPER") != "1" {
		t.Skip("set KITHLANDS_SUPPER=1 for Cooking 50")
	}
	c := pilotFounder(t, "cleave")
	p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "supper.json")}
	c.collectNearby = true
	pilotSupply(c)
	p.checkpoint("Before cooking practice")
	pilotReliefCrop(c, "apple", 6)
	p.route("market", "sell:apple", "sell:apple")
	p.supply("brook", 6)
	p.supply("market_spice", 1)
	p.visit("hearth")
	for range 4 {
		p.turn("make:ration")
	}
	for range 6 {
		p.turn("make:brook_skewer")
	}
	p.turn("trade:train:Cooking:150:alden")
	f := c.f
	if f.secondarySkill("Cooking") < 50 || f.training("Cooking").Cap != 150 || len(f.Studies["alden"].Primaries) != 0 || !f.done("apple_watch_alden") {
		t.Fatal(f.training("Cooking"), f.Progress.Message)
	}
	pilotSkirmish(c, "hedge")
	pilotConsume(c, "brook_skewer")
	p.checkpoint("TR12 Journeyman cooking")
	if len(f.rules.Levels) < 20 && len(f.appendSupper(nil)) != 0 {
		t.Fatal("early supper")
	}
}

func TestReliefRankGates(t *testing.T) {
	for _, name := range []string{"Cooking", "First Aid"} {
		f := fresh(t)
		f.openSchool()
		f.Foes = nil
		hero := f.Lineup[f.Leader]
		other := f.school.Secondary[map[string]string{"Cooking": "First Aid", "First Aid": "Cooking"}[name]]
		lesson := f.school.Secondary[name]
		f.warp(f.place("market").point)
		for _, step := range f.school.Ranks[1:] {
			before := tradeTraining{Skill: step.Skill - 1, Cap: step.Cap - 75}
			f.saveTraining(name, before)
			f.Gold = step.Cost
			f.setCount(lesson.Manual, step.Books)
			f.setCount(lesson.Exam, step.Samples)
			cmd := fmt.Sprintf("trade:train:%s:%d:", name, step.Cap)
			f = reloadOrders(t, f)
			f.commerce(cmd + hero)
			if f.training(name) != before || f.Gold != step.Cost {
				t.Fatal(name, "premature", before)
			}
			before.Skill++
			f.saveTraining(name, before)
			f = reloadOrders(t, f)
			f.commerce(cmd + "rook")
			if step.Cost > 0 {
				f.Gold--
				f.commerce(cmd + hero)
				f.Gold++
			}
			if step.Books > 0 {
				f.setCount(lesson.Manual, 0)
				f.setCount(other.Manual, step.Books)
				f.commerce(cmd + hero)
				f.setCount(lesson.Manual, step.Books)
			}
			if step.Samples > 0 {
				f.setCount(lesson.Exam, step.Samples-1)
				f.commerce(cmd + hero)
				f.setCount(lesson.Exam, step.Samples)
			}
			if f.training(name) != before {
				t.Fatal(name, "unearned rank", step)
			}
			f.commerce(cmd + hero)
			f.commerce(cmd + hero)
			if f.training(name) != (tradeTraining{Skill: step.Skill, Cap: step.Cap}) || f.Gold != 0 || f.count(lesson.Manual) != 0 || f.count(lesson.Exam) != 0 {
				t.Fatal(name, step, f.training(name), f.Progress.Message)
			}
		}
		for _, band := range []struct {
			skill, gain int
			label       string
		}{{1, 5, "Orange"}, {26, 3, "Yellow"}, {41, 1, "Green"}, {51, 0, "Gray"}} {
			f.saveTraining(name, tradeTraining{Skill: band.skill, Cap: 75})
			recipe := fieldRecipe{Level: 1, Profession: name}
			f.describeDifficulty(&recipe)
			f.practiceSecondary(recipe)
			if recipe.Difficulty != band.label || f.secondarySkill(name) != band.skill+band.gain {
				t.Fatal(name, band)
			}
		}
	}
}

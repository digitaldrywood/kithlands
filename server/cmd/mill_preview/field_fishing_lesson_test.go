package main

import (
	"slices"
	"testing"
)

func TestFishingLesson(t *testing.T) {
	for _, bank := range []string{"millrace", "crossing"} {
		t.Run(bank, func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.Progress.XP = f.rules.Levels[1]
			f.rest(&f.Progress)
			if _, ok := f.fishingQuest(); ok {
				t.Fatal("early fishing offer")
			}
			f.Progress.XP = f.rules.Levels[2]
			f.rest(&f.Progress)
			do := func(action string) { pulse(f, fieldCommand{Action: action}) }
			if bank == "crossing" {
				do("trade:learn:Mining")
				do("trade:learn:Logging")
			}
			hero := f.Lineup[f.Leader]
			slots := f.primaries(hero)
			if bank == "crossing" && len(slots) != 2 || bank == "millrace" && len(slots) != 0 {
				t.Fatal("unexpected starting primary count", slots)
			}
			q, ok := f.fishingQuest()
			f.warp(f.place(q.NPC).point)
			if !ok || !f.questAction("quest:accept:"+q.ID) {
				t.Fatal("no fishing lesson", f.Progress.Message)
			}
			f.Gold = 40
			f.warp(f.place("market").point)
			do("buy:brook")
			for _, item := range []string{"flax", "sage"} {
				if f.ingredientClaims().needed(item) != 1 {
					t.Fatal("missing fly reservation", item)
				}
				do("buy:" + item)
			}
			if f.progress(q) != 0 {
				t.Fatal("purchase counted as fishing")
			}
			f.warp(f.place("bench").point)
			do("make:field_fly")
			if f.progress(q) != 1 || f.ingredientClaims().needed("fly") != 1 {
				t.Fatal("missing fly credit", f.Progress.Message)
			}
			do("prepare:Fishing:pack")
			if !f.Prepared["Fishing"] {
				t.Fatal("fly not packed")
			}
			other := "crossing"
			item, herb, meal := "brook", "mint", "broth"
			if bank == "crossing" {
				other = "millrace"
				item, herb, meal = "trout", "sage", "fish"
			}
			cast := func(site string) {
				t.Helper()
				f.warp(f.place(site).point)
				use(t, f, site)
				if f.Lines[site].Lesson != q.ID || f.progress(q) != 2 {
					t.Fatal("missing second bite", f.Progress.Message)
				}
			}
			cast(other)
			if f.Prepared["Fishing"] || f.count("opalscale") == 0 {
				t.Fatal("prepared first cast failed")
			}
			for range 6 {
				if f.Lines[other].Turn == 0 {
					break
				}
				for _, card := range f.frame(false).Angling {
					if card.ID == other && card.Tension != 0 {
						do(card.Command + "a")
						break
					}
				}
			}
			if f.Lines[other].Turn != 0 || f.progress(q) != 2 || f.done(q.ID) {
				t.Fatal("failed cast delivered a fish")
			}
			f = reloadOrders(t, f)
			catch := f.count(item)
			cast(bank)
			first := f.count(item)
			if first <= catch {
				t.Fatal("missing first fish")
			}
			for step := 0; step < 8 && f.progress(q) != q.Goal; step++ {
				cmd := troutPull(f.frame(false), bank)
				if cmd == "" {
					t.Fatal("unavailable line", f.Progress.Message)
				}
				if step == 1 {
					f = reloadOrders(t, f)
					f.warp(f.place("market").point)
					do(cmd)
					if f.Lines[bank].Step != step {
						t.Fatal("distant tug")
					}
					f.warp(f.place(bank).point)
				}
				do(cmd)
				after := f.Lines[bank]
				do(cmd)
				if f.Lines[bank] != after {
					t.Fatal("duplicate tug")
				}
			}
			kept := f.count(item)
			if kept <= first || f.progress(q) != q.Goal {
				t.Fatal("missing landed fish", f.Progress.Message)
			}
			f.warp(f.place(q.NPC).point)
			if !f.questAction("quest:"+q.ID) || !f.done(q.ID) || f.count(item) != kept {
				t.Fatal("reward consumed the catch")
			}
			f.warp(f.place("market").point)
			do("buy:" + herb)
			f.warp(f.place("hearth").point)
			do("trade:train:Cooking:75:" + hero)
			do("make:" + meal)
			if f.count(item) != kept-1 || f.secondarySkill("Cooking") <= 1 || !slices.Equal(f.primaries(hero), slots) {
				t.Fatal("could not cook catch without a primary slot", f.Progress.Message)
			}
		})
	}
}

func TestSecondBiteInteraction(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	for id := range f.economy.Husbandry.Waters {
		site := f.place(id)
		f.warp(site.point)
		f.hook(id)
		line := f.Lines[id]
		f.Refill[id] = f.Elapsed + 5
		if _, ok := f.siteAction(site); !ok {
			t.Fatal("second bite unavailable", id)
		}
		f.events = nil
		f.pending = id
		f.interact()
		if len(f.events) != 1 || f.events[0].Kind != "angle" || f.events[0].Target != id || f.Lines[id] != line {
			t.Fatal("second bite should reopen without recasting", id, f.events, f.Progress.Message)
		}
		f.Refill[id] = f.Elapsed
		if f.fishingLineReady(id) {
			t.Fatal("ordinary fishing should allow another cast", id)
		}
	}
}

func TestChimeLesson(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.Progress.XP = f.rules.Levels[10]
	f.rest(&f.Progress)
	first, _ := f.fishingQuest()
	f.questItem("done:"+first.ID, 1)
	if _, ok := f.releaseQuest(); ok {
		t.Fatal("early offer")
	}
	f.Progress.XP = f.rules.Levels[11]
	if _, ok := f.releaseQuest(); ok {
		t.Fatal("no rank gate")
	}
	f.gainTrade("Fishing", 5)
	q, ok := f.releaseQuest()
	if !ok || f.knowsPattern(f.fishingLesson.Release.unlock) {
		t.Fatal("missing challenge")
	}
	f.hook(q.To)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("accept", f.Progress.Message)
	}
	w := f.economy.Husbandry.Waters[q.To]
	finish := func(owner string, marks int, choice string) {
		t.Helper()
		r := f.Lines[q.To]
		r.ReleaseFor, r.Step, r.Marks = owner, len(w.Pulls), marks
		f.Lines[q.To] = r
		f.drawLine(q.To, r.Turn, choice)
		if f.progress(q) != 0 {
			t.Fatal("unexpected credit", owner, marks, choice)
		}
	}
	finish(f.Lines[q.To].ReleaseFor, w.Marks, "b")
	f.hook(q.To)
	finish("other", w.Marks, "b")
	f.hook(q.To)
	finish(q.ID, w.Marks-1, "b")
	f.hook(q.To)
	before := f.count("pike")
	finish(q.ID, w.Marks, "a")
	if f.count("pike") != before+w.Land {
		t.Fatal("lost catch")
	}
	r := f.fishingLesson.Release.unlock
	f.warp(f.place("bench").point)
	pulse(f, fieldCommand{Action: "make:" + r.ID})
	if f.count(r.Output) != 0 {
		t.Fatal("crafted before learning")
	}
	f.warp(f.place(q.To).point)
	for offset := range w.Pulls {
		f.hook(q.To)
		line := f.Lines[q.To]
		line.Offset = offset
		f.Lines[q.To] = line
		for step := range w.Pulls {
			cmd := troutPull(f.frame(false), q.To)
			if cmd == "" {
				t.Fatal("missing tension control", offset, step)
			}
			pulse(f, fieldCommand{Action: cmd})
		}
		line = f.Lines[q.To]
		if line.Marks < w.Marks {
			t.Fatal("unsteady sequence", offset, line)
		}
	}
	f = reloadOrders(t, f)
	line := f.Lines[q.To]
	if line.ReleaseFor != q.ID {
		t.Fatal("lost release")
	}
	f.drawLine(q.To, line.Turn, "b")
	f.drawLine(q.To, line.Turn, "b")
	if f.progress(q) != 1 || f.knowsPattern(r) {
		t.Fatal("invalid release")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || !f.knowsPattern(r) {
		t.Fatal("no pattern", f.Progress.Message)
	}
}

func TestChimeParty(t *testing.T) {
	f := marchingTrio(t)
	l := &f.fishingLesson.Release
	q := l.forHero(f.Lineup[0])
	f.questItem("done:"+q.ID, 1)
	if !f.knowsPattern(l.unlock) {
		t.Fatal("missing lesson")
	}
	f.Leader = 1
	if f.knowsPattern(l.unlock) {
		t.Fatal("shared lesson")
	}
	chime := l.unlock.Output
	f.give(chime, 2)
	self, ally, other := "disease:"+f.Lineup[1], "disease:"+f.Lineup[0], "poison:"+f.Lineup[0]
	f.Cooldowns[other] = 9
	f.startSupply(chime)
	if f.count(chime) != 2 {
		t.Fatal("healthy use")
	}
	f.Cooldowns[self], f.Cooldowns[ally] = 5, afflictionDuration
	f.Members[1] = f.Members[0]
	f.startSupply(chime)
	if f.count(chime) != 1 || f.Cooldowns[self] != 5 || f.Cooldowns[ally] != 0 || f.Cooldowns[other] != 9 {
		t.Fatal("incorrect ally treatment", f.Progress.Message)
	}
}

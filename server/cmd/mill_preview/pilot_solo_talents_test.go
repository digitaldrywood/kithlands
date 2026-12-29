package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func firstTalentCamp(t *testing.T) *pilgrimage {
	start, _ := pilgrimWorld(t, 101, "alden")
	c := &campaign{t: t, f: start, v: start.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true, provisioned: true}
	pilotFirstWatch(c)
	p := pilotWinterLoads(c, "solo")
	p.visit("camp")
	p.turn("story:visit:alden:shift_signs")
	pilotVote(c, 1)
	if c.v.Level != 10 || c.downs != 0 || len(c.v.Party) != 1 {
		c.fail("expected a clean solo route to level ten")
	}
	t.Logf("level ten after ferry at %.1fs travel %.1fs combat %.1fs rations %d", c.f.Elapsed, float64(c.travel)/10, float64(c.combat)/10, c.meals)
	p.turn("story:leave")
	p.turn("story:visit:alden:side_alarm")
	s := newHomelandPilot(c, "H01", "alden", "side_alarm_", "sella", false)
	s.offer("side_alarm", 8)
	p.turn("story:leave")
	p.turn("pin:side_alarm")
	s.say("wreck", 0)
	s.say("reeds", 1)
	p.visit("camp")
	p.turn("story:visit:alden:side_alarm")
	s.say("jig", 0)
	s.say("crew", 0)
	s.say("mast", 1)
	s.finish("side_alarm")
	p.turn("story:leave")
	p.refit()
	p.visit("camp")
	p.checkpoint("Alden solo")
	t.Logf("out-of-combat travel %.1fs combat %.1fs other %.1fs rations %d talent points %d", float64(p.travel)/10, float64(p.combat)/10, p.f.Elapsed-float64(p.travel+p.combat)/10, p.meals, p.f.talentFrame("alden").Available)
	if p.v.Level != 10 || p.f.heroLevel("alden") != 10 || len(p.v.Party) != 1 || p.f.talentFrame("alden").Spent != 0 {
		p.fail("expected solo level ten with unspent points")
	}

	return p
}

func TestPilotFirstPoint(t *testing.T) {
	dir := os.Getenv("KITHLANDS_FIRST_POINT")
	if dir == "" {
		t.Skip("set KITHLANDS_FIRST_POINT to a fresh proof directory")
	}
	p := firstTalentCamp(t)
	save := func(f *fieldSession, label string) {
		if err := f.save(filepath.Join(dir, label+".json")); err != nil {
			t.Fatal(err)
		}
	}
	save(p.f, "unspent")
	for _, schedule := range []string{"live", "prototype"} {
		for path, name := range p.f.talentFrame("alden").Trees {
			t.Run(schedule+"/"+name, func(t *testing.T) {
				c := earnedTalentCamp(t, p.path, schedule)
				c.dodgeWarnings, c.provisioned = true, true
				before := c.f.talentFrame("alden")
				index := talentIndex(path, 0)
				open := before.Choices[index]
				c.turn(open.Action)
				after := c.f.talentFrame("alden")
				if before.Available < 1 || after.Spent != 1 || after.Available != before.Available-1 || after.Choices[index].Rank != 1 {
					c.fail("first purchase rejected")
				}
				t.Logf("first pick %s · %d → %d points · %s", open.Name, before.Available, after.Available, open.Detail)
				if schedule == "live" {
					save(c.f, name)
					c = earnedTalentCamp(t, filepath.Join(dir, name+".json"), schedule)
					c.dodgeWarnings, c.provisioned = true, true
					if c.f.talentFrame("alden").Choices[index].Rank != 1 {
						c.fail("lost first point")
					}
				}
				soloTalentHook(c, true)
			})
		}
	}
}

func TestPilotSoloTalents(t *testing.T) {
	if os.Getenv("KITHLANDS_SOLO_TALENTS") != "1" {
		t.Skip("set KITHLANDS_SOLO_TALENTS=1 for the earned solo talent comparison")
	}
	p := firstTalentCamp(t)
	for path, name := range append(p.f.talentFrame("alden").Trees, "hybrid") {
		for _, schedule := range []string{"live", "prototype", "early"} {
			for _, reaction := range []string{"dodge", "miss"} {
				t.Run(name+"/"+schedule+"/"+reaction, func(t *testing.T) {
					c := earnedTalentCamp(t, p.path, schedule)
					c.dodgeWarnings, c.provisioned = true, true
					earnedTalentBuild(c, "alden", path)
					v := c.f.talentFrame("alden")
					if schedule != "live" && (v.Spent != 1 || v.TechniqueRank != 0) || schedule == "live" && (v.Spent != 21 || v.TechniqueRank != 2) {
						c.fail("unexpected level ten budget or technique rank")
					}
					soloTalentHook(c, reaction == "miss")
				})
			}
		}
	}
}

func earnedTalentCamp(t *testing.T, path, schedule string) *campaign {
	t.Helper()
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if schedule != "live" {
		levels := f.rules.Levels
		prototypeTalentLevels(t, f)
		if schedule == "early" {
			b := &f.rules.Mastery.Trees
			b.Techniques.Steps[0] = levels[13]
			if err := b.checkTechniques(f.heroes); err != nil {
				t.Fatal(err)
			}
		}
		f.rules.Levels = levels
	}
	return &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100}
}

func earnedTalentBuild(c *campaign, id string, path int) {
	view := c.f.masteryView(id).Talents
	budget := view.Available
	if !view.AtCamp || budget < 1 || view.Spent != 0 {
		c.fail("cannot allocate earned talents")
	}
	for spent := range budget {
		choice := view.Choices[journeyTalentNode(path, spent)]
		if choice.Action == "" {
			c.fail("locked " + choice.Name + " " + choice.Reason)
		}
		c.turn(choice.Action)
		view = c.f.masteryView(id).Talents
		if view.Spent != spent+1 {
			c.fail("failed to purchase " + choice.Name)
		}
		if view.Spent == techniquePoints && view.TechniqueRank > 0 {
			c.turn(view.Techniques[path%2].Action)
			view = c.f.masteryView(id).Talents
			if !view.Techniques[path%2].Learned {
				c.fail("failed to learn technique")
			}
		}
	}
	if _, rank := c.f.activeTechnique(0); len(c.v.Party) == 1 && rank != 0 {
		c.fail("group technique active on solo hero")
	}
	var learned []string
	for _, row := range c.f.abilityRoadmap(id) {
		if row.Learned && row.Kind != "talent" {
			learned = append(learned, row.Name)
		}
	}
	c.t.Logf("%s level %d training %d points %d technique rank %d skills %v", id, c.f.heroLevel(id), view.XP, view.Spent, view.TechniqueRank, learned)
}

func soloTalentHook(c *campaign, miss bool) {
	c.turn("story:visit:alden:side_hook")
	s := newHomelandPilot(c, "H01", "alden", "side_hook_", "tully", false)
	s.offer("side_hook", 10)
	s.say("plank", 0)
	const id = "hook_venn"
	start, combat := c.f.Elapsed, c.combat
	hp := c.v.Party[0].HP
	potions := c.f.count("potion")
	windows := 0
	delayed := false
	for range 1400 {
		if c.f.Marks[id] == 1 {
			break
		}
		e := c.f.foe(id)
		if e == nil || e.Level != c.v.Level || len(c.v.Party) != 1 {
			c.fail("expected matched solo elite")
		}
		switch {
		case e.Trial != nil && e.Trial.Open > 0:
			windows = max(windows, e.Trial.Hits)
			if c.v.Target != id || c.f.anchor().dist(e.point) > 1.1 {
				c.turn("engage:" + id)
			} else {
				c.fight()
			}
		case e.Remaining > 0:
			center := point{e.AOEX, e.AOEZ}
			target := e.point
			if miss && !delayed {
				target = center
				delayed = e.Remaining <= fieldPulse.Seconds()+1e-6
			} else if target.dist(center) < e.Radius+.5 {
				target.X += e.Radius + 1
			}
			eliteWalk(c, target)
		case e.Trial != nil && e.Trial.Last == 1:
			eliteWalk(c, c.f.place("side_hook_east").point)
		default:
			eliteWalk(c, c.f.place("side_hook_west").point)
		}
	}
	if c.f.Marks[id] != 1 || windows == 0 || c.downs != 0 || miss && c.low == 100 {
		c.fail("failed equal-level elite pressure check")
	}
	c.t.Logf("Hookmaster %.1fs combat %.1fs windows %d starting HP %d low %d%% final HP %d mana %.1f potions %d", c.f.Elapsed-start, float64(c.combat-combat)/10, windows, hp, c.low, c.v.Party[0].HP, c.f.Mana[0], potions-c.f.count("potion"))
	if len(c.f.Drops) == 0 {
		c.fail("missing elite loot")
	}
	pile := c.f.Drops[len(c.f.Drops)-1]
	for range 80 {
		if c.f.inReach(pile.point) {
			break
		}
		eliteWalk(c, pile.point)
	}
	c.turn("loot:" + pile.ID + ":all")
	for _, drop := range c.f.Drops {
		if drop.ID == pile.ID {
			c.fail("missing elite pickup")
		}
	}
	s.say("chain", 0)
	s.finish("side_hook")
}

func TestFirstPointRoles(t *testing.T) {
	for _, hero := range trainingCareers(fresh(t)) {
		t.Run(hero.ClassID, func(t *testing.T) {
			f := marchingTrio(t)
			for _, h := range f.heroes {
				f.unlock(h.ID)
			}
			f.changeClass(hero.ID + ":" + hero.ClassID)
			f.swap(hero.ID)
			member := f.roleIndex(f.roleOrder(hero.Role))
			if member < 0 || f.Lineup[member] != hero.ID || f.hero(hero.ID).ClassID != hero.ClassID {
				t.Fatal("wrong class")
			}
			f.awardXP(f.rules.Levels[9] - f.Progress.XP)
			live := f.talentFrame(hero.ID)
			if live.Available != 21 || live.Spent != 0 {
				t.Fatal("public schedule", live.Available)
			}
			prototypeTalentLevels(t, f)
			before := f.Masteries[hero.ID]
			type outcome struct {
				damage, healing         int
				guard, threat, recovery float64
			}
			resolve := func() outcome {
				e := f.Foes[0]
				e.HP, e.MaxHP = 9000, 9000
				e.point = f.Members[member].add(point{X: 1})
				e.Threat[member] = 0
				v := outcome{guard: f.guardDuration(member), recovery: f.trainedValues(f.tacticSkill("mend")).Cooldown}
				for range 32 {
					if member == healer {
						v.healing += f.healingImpact(member, 0, 13, nil)
					} else {
						v.damage += f.attackImpact(&e, member, 13, [2]string{"slash", "spark"}[member])
					}
				}
				v.threat = e.Threat[member]
				return v
			}
			base := resolve()
			for path := range 2 {
				f.Masteries[hero.ID] = before
				index := talentIndex(path, 0)
				if member == healer && path == 1 {
					index = talentIndex(path, 1)
				}
				if f.talentFrame(hero.ID).Available != 1 {
					t.Fatal("first point missing")
				}
				trainNode(t, f, hero.ID, index)
				view := f.talentFrame(hero.ID)
				if view.Spent != 1 || view.Available != 0 {
					t.Fatal("incorrect spend")
				}
				got := resolve()
				changed := got.damage > base.damage
				if path == 0 {
					switch member {
					case tank:
						changed = got.guard > base.guard
					case striker:
						changed = got.threat < base.threat && got.damage == base.damage
					case healer:
						changed = got.healing > base.healing
					}
				} else if member == healer {
					changed = got.recovery < base.recovery
				}
				if !changed {
					t.Fatalf("%s had no effect: %+v → %+v", view.Choices[index].Name, base, got)
				}
				t.Logf("%s: %+v → %+v", view.Choices[index].Name, base, got)
			}
		})
	}
}

func TestFirstPointSolo(t *testing.T) {
	f := fresh(t)
	f.changeClass("alden:chain")
	f.awardXP(23)
	if f.talentFrame("alden").Available != 0 {
		t.Fatal("point before level two")
	}
	f.awardXP(1)
	first := f.talentFrame("alden")
	if f.heroLevel("alden") != 2 || first.Available != 1 || !first.AtCamp {
		t.Fatal("missing public first point")
	}
	group, solo := first.Choices[0], first.Choices[1]
	if group.Kind != "threat" || group.Requirement == "" || solo.Requirement != "" || group.Action == "" || solo.Action == "" {
		t.Fatal("missing solo context")
	}
	before := f.trainedSkill(f.ability(f.tacticSkill("spark")))
	trainNode(t, f, "alden", 1)
	after := f.trainedSkill(f.ability(f.tacticSkill("spark")))
	if after.Cooldown >= before.Cooldown || f.talentFrame("alden").Available != 0 {
		t.Fatal("first rank had no effect", before.Cooldown, after.Cooldown)
	}
}

func TestFirstPointOrigin(t *testing.T) {
	f, path := pilgrimWorld(t, 101, "alden")
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, low: 100, dodgeWarnings: true, provisioned: true}
	p := &pilgrimage{campaign: c, path: path}
	pilotBakery(c)
	check := func(label string, camp bool) {
		t.Helper()
		for _, h := range p.v.Roster {
			if h.ID != "alden" {
				continue
			}
			v := h.Talents
			if v == nil || v.AtCamp != camp || (v.TrainingHint == "") != camp || v.Available != p.v.Level-1 || (v.Choices[0].Action != "") != camp {
				t.Fatal("missing point or wrong camp instructions", label, p.v.Level, f.talentFrame(h.ID).Available)
			}
			t.Logf("%s %.1fs level %d, %d points, training enabled %t · %s", label, f.Elapsed, p.v.Level, v.Available, v.AtCamp, v.TrainingHint)
			if dir := os.Getenv("KITHLANDS_FIRST_POINT"); dir != "" {
				if err := f.save(filepath.Join(dir, label+".json")); err != nil {
					t.Fatal(err)
				}
			}
			return
		}
		t.Fatal("founder missing from roster")
	}
	check("bakery", false)
	p.recruit("alden")
	p.visit("camp")
	check("home", true)
	trainNode(t, f, "alden", 0)
}

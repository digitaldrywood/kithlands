package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pilotLeni(p *pilgrimage, q questDef) {
	c := p.campaign
	f := c.f
	d := &f.secondToll.coal.Spill.Rescue
	start, kills, combat, xp, fights := f.Elapsed, c.kills, c.combat, f.Progress.XP, c.encounters
	before := f.count(d.Item)
	paired := f.Progress.Size > 1
	switch os.Getenv("KITHLANDS_LEAT") {
	case "split":
		paired = false
	case "pair", "rinse":
		paired = true
	}
	wrap := false
	for range 5 {
		n := f.Marks[leatStep]
		if n == leatClear {
			break
		}
		s := f.leatStop()
		coalGuide(p, q, s.Site, true)
		if n == leatFind {
			if dir := os.Getenv("KITHLANDS_LEAT_SAVES"); dir != "" {
				if err := f.writeSave(filepath.Join(dir, fmt.Sprintf("rake%d.json", f.Progress.Size)), os.Link); err != nil {
					c.t.Fatal(err)
				}
			}
		}
		c.visit(s.Site)
		if c.v.Council == nil || f.Marks[leatPack] != 0 {
			c.fail("no Leni at " + s.Site)
		}
		if dir := os.Getenv("KITHLANDS_LEAT_SAVES"); dir != "" {
			path := filepath.Join(dir, fmt.Sprintf("party%d-%d.json", f.Progress.Size, n))
			if err := f.writeSave(path, os.Link); err != nil {
				c.t.Fatal(err)
			}
		}
		k := 0
		if n == leatFind {
			wrap = !paired && strings.HasSuffix(c.v.Council.Replies[0].ID, ":rescue:1:0")
			if !wrap {
				k = 1
			}
		}
		if n == leatRefuge && paired {
			k = 1
		}
		water := f.secondToll.coal.Yard.Cage.Water
		drinks := f.count(water)
		marked := f.Marks[leatSmoke] != 0
		if n == leatNest && marked && os.Getenv("KITHLANDS_LEAT") == "rinse" {
			k = 1
		}
		replyPier(c, s.Site, fmt.Sprintf(":rescue:%d:%d", n, k))
		if n == leatNest {
			expected := 0
			if paired && marked && k == 0 {
				expected = 3
			}
			if f.Marks[leatBrood] != expected || f.count(water) != drinks-k {
				c.fail("wrong response to Leni's pitch warning")
			}
		}
		if f.Marks[leatStep] == n || f.progress(q) != 1 {
			c.fail("failed Leni step")
		}
	}
	if f.Marks[leatStep] != leatClear || f.Marks[leatBell] != 1 && !paired || f.Marks[leatBell] != 2 && paired || (before > f.count(d.Item)) != wrap {
		c.fail("lost fire door")
	}
	if c.encounters-fights < 2 {
		c.fail("skipped fire door guards")
	}
	c.t.Logf("Leni pair=%t wrap=%t elapsed %.1fs combat %.1fs encounters %d ordinary kills %d extra XP %d", paired, wrap, f.Elapsed-start, float64(c.combat-combat)*fieldPulse.Seconds(), c.encounters-fights, c.kills-kills, f.Progress.XP-xp)
}

func TestEarnedLeat(t *testing.T) {
	root := os.Getenv("KITHLANDS_LEAT_MINT")
	if root == "" {
		t.Skip("Set KITHLANDS_LEAT_MINT to fresh Mint saves")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, _ := earnedDrillWithGame(t, trialGame20(t), dir, filepath.Join(root, name+"183.json"), name)
			p.continuous, p.provisioned, p.budget = true, true, &journeyBudget{}
			f := p.f
			if p.v.Level != 15 || f.Progress.Size != 1+2*side || !f.done("salt_wages") || f.done("coal_wind") {
				t.Fatal("wrong Mint source")
			}
			if side == 1 {
				p.roadOrders("auto")
				p.roadAid = &roadRecovery{packed: true}
			}
			approachYard(p, side)
			if p.f != f || !f.done("coal_water") || f.Marks[leatStep] != leatClear || p.wipes != 0 {
				t.Fatal("lost Leni")
			}
			g, err := trialGame20(t).newField(dir, p.path)
			if err != nil {
				t.Fatal(err)
			}
			if g.Marks[leatBrood] != f.Marks[leatBrood] || g.Marks[leatBell] != f.Marks[leatBell] || g.Marks[leatStep] != leatClear || g.Marks[leatPack] != 0 {
				t.Fatal("lost outcome on reload")
			}
		})
	}
}

func TestLeatLegacy(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{})
	f.openSchool()
	f.awardXP(f.rules.Levels[15] - f.Progress.XP)
	f.rest(&f.Progress)
	q := f.secondToll.coal.Jobs[6].Quest
	for _, id := range []string{diveFinal, "coal_wind", "coal_flue", "coal_brake", "coal_short", "coal_prime", "coal_lining"} {
		f.questItem("done:"+id, 1)
	}
	f.questItem("accepted:"+q.ID, 1)
	path := filepath.Join(t.TempDir(), "fire.json")
	reopen := func(from *fieldSession) *fieldSession {
		t.Helper()
		if err := from.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	t.Run("soaked before update", func(t *testing.T) {
		old := reopen(f)
		old.questItem(q.Event, 1)
		old = reopen(old)
		s := old.coalStep(6, 1)
		old.warp(old.place(s.Site).point)
		old.coalReply(s.Site, fmt.Sprintf("1:%d", s.Correct))
		if old.progress(q) != q.Goal || old.Marks[leatStep] != 0 || old.foe("leat_stoker") != nil {
			t.Fatal("interrupted old burn")
		}
	})
	s := f.coalStep(6, 0)
	f.warp(f.place(s.Site).point)
	f.coalReply(s.Site, fmt.Sprintf("0:%d", s.Correct))
	f = reopen(f)
	if f.progress(q) != 1 || f.foe("leat_stoker") == nil || f.foe("leat_matron") != nil {
		t.Fatal("lost live pack on reload")
	}
	d := f.secondToll.coal.Spill.Rescue
	rescue := d.Stops[0].Site
	f.warp(f.place(rescue).point)
	t.Run("rake", func(t *testing.T) {
		g := reopen(f)
		i, e := g.liveFoe(leatStoker)
		b := g.foe(pearBorer)
		if e == nil || b == nil {
			t.Fatal("missing trough patrols")
		}
		cast := g.world.Patrols[i].Opener.Name
		g.sowImpact(e, cast, g.anchor(), 1)
		g.sowImpact(e, "", g.anchor(), 2)
		if b.Chasing {
			t.Fatal("called by a lone target or a later attack")
		}
		b.HP = 0
		g.sowImpact(e, cast, g.anchor(), 2)
		if b.Chasing || b.HP != 0 {
			t.Fatal("recalled a dead borer")
		}
		b.HP, b.Returning = b.MaxHP, true
		g.sowImpact(e, cast, g.anchor(), 2)
		if b.Chasing || !b.Returning {
			t.Fatal("recalled a retreating borer")
		}
		b.Returning = false
		g.sowImpact(e, cast, g.anchor(), 2)
		if !b.Chasing || b.Muster != rescue || g.Progress.Message != d.Alarm {
			t.Fatal("missing borer")
		}
		g.leatAdvance(leatFind, 0)
		if g.leatStop().Task != d.Alarm {
			t.Fatal("sent to Leni while under attack")
		}
		b.HP, b.Chasing = 0, false
		g.prepareSow()
		g.coalReply(rescue, "rescue:1:1")
		if g.leatStop().Task != d.Clear {
			t.Fatal("warned of a dead borer")
		}
		linen := g.leatStop().Site
		g.warp(g.place(linen).point)
		g.coalReply(linen, "rescue:2:0")
		if g.Marks[leatStep] != leatRefuge {
			t.Fatal("lost linen after defeating borer")
		}
	})
	f.give(d.Item, 1)
	start := f.count(d.Item)
	f.coalReply(rescue, "rescue:1:0")
	if f.count(d.Item) != start || f.Marks[leatStep] != leatFind {
		t.Fatal("paid before clearing guard")
	}
	f.leatAdvance(leatFind, 0)
	f.prepareSow()
	f.warp(f.place(coalScales).point)
	f.coalReply(rescue, "rescue:1:0")
	if f.count(d.Item) != start {
		t.Fatal("paid at range")
	}
	f.warp(f.place(rescue).point)
	f.coalReply(rescue, "rescue:1:0")
	f.coalReply(rescue, "rescue:1:0")
	f = reopen(f)
	if f.count(d.Item) != start-1 || f.Marks[leatStep] != leatRefuge || f.foe("leat_stoker") != nil {
		t.Fatal("lost wrap or duplicate charge")
	}
	f.warp(f.place(coalScales).point)
	f.coalReply(coalScales, "rescue:3:1")
	f.coalReply(coalScales, "rescue:3:0")
	f = reopen(f)
	if f.Marks[leatBell] != 2 || f.foe("leat_sentry") == nil || f.foe("leat_matron") == nil || f.foe("leat_scout") != nil {
		t.Fatal("changed bell decision")
	}
	if f.Marks[leatSmoke] != 0 {
		t.Fatal("marked before a hit")
	}
	for _, mode := range []string{"split", "interrupt", "guard", "dodge", "hit"} {
		t.Run(mode, func(t *testing.T) {
			g := reopen(f)
			if mode == "split" {
				g.Marks[leatBell] = 1
				g.leatAdvance(leatNest, 8)
				g.prepareSow()
			}
			i, e := g.liveFoe(leatMatron)
			g.warp(e.add(point{Z: -4}))
			g.advanceFoe(i, .1)
			if !liveBlast(e) || (g.frame(false).Enemies[i].CastWarning == d.Trail.Warning) != (mode != "split") {
				t.Fatal("wrong pitch forecast", e.Cast)
			}
			hp := g.Progress.HP[0]
			switch mode {
			case "interrupt":
				g.stopCast(e)
			case "guard":
				g.Shield = 2
			case "dodge":
				g.Members[0].Z -= 5
			}
			g.advanceFoe(i, e.Remaining+.01)
			hurt := mode != "dodge" && mode != "interrupt"
			if (g.Progress.HP[0] < hp) != hurt || (g.Marks[leatSmoke] > 0) != (hurt && mode != "split") {
				t.Fatal("wrong contamination", hp, g.Progress.HP, g.Marks[leatSmoke])
			}
			g.leatAdvance(leatNest, 0)
			g.prepareSow()
			g = reopen(g)
			if !hurt && g.leatStop().Line != d.Trail.Clean {
				t.Fatal("missing clean outcome")
			}
			if (len(g.leatStop().Choices) == 2) != (hurt && mode != "split") {
				t.Fatal("wrong latch options")
			}
		})
	}
	f.Marks[leatSmoke] = 1
	f.leatAdvance(leatNest, 0)
	f.prepareSow()
	latch := f.leatStop().Site
	f.warp(f.place(latch).point)
	water := f.secondToll.coal.Yard.Cage.Water
	f.setCount(water, 2)
	f = reopen(f)
	if s := f.leatStop(); s.Line != d.Trail.Line || len(s.Choices) != 2 || s.Choices[1] != d.Trail.Wet {
		t.Fatal("lost pitch trail preview at latch")
	}
	t.Run("legacy latch", func(t *testing.T) {
		g := reopen(f)
		delete(g.Marks, leatSmoke)
		g = reopen(g)
		if len(g.leatStop().Choices) != 1 {
			t.Fatal("forced a new choice after an old decision")
		}
		g.coalReply(latch, "rescue:5:0")
		if g.Marks[leatStep] != leatClear || g.Marks[leatBrood] != 0 {
			t.Fatal("brood appeared on an old save")
		}
	})
	t.Run("rinse", func(t *testing.T) {
		g := reopen(f)
		g.coalReply(latch, "rescue:5:1")
		g = reopen(g)
		g.coalReply(latch, "rescue:5:1")
		if g.count(water) != 1 || g.Marks[leatStep] != leatClear || g.Marks[leatBrood] != 0 || g.foe(paneKite) != nil || g.foe(chainKite) != nil {
			t.Fatal("lost rinse or double charge")
		}
	})
	f.setCount(water, 0)
	f.coalReply(latch, "rescue:5:1")
	if f.Marks[leatStep] != leatNest || f.Marks[leatSmoke] == 0 {
		t.Fatal("rinsed without water")
	}
	f.coalReply(latch, "rescue:5:0")
	f = reopen(f)
	if f.Marks[leatStep] != leatClear || f.Marks[leatBrood] != 3 || f.foe(paneKite) == nil || f.foe(chainKite) == nil {
		t.Fatal("lost pitch wings on reload")
	}
	before := f.Progress.XP
	for i, wing := range []string{paneKite, chainKite} {
		j := &f.secondToll.coal.Yard.Jobs[i]
		if f.hoistStep(j, 2).Task != []string{d.Trail.Glass, d.Trail.Hook}[i] {
			t.Fatal("no advance warning", wing)
		}
		f.warp(f.place(j.Steps[2].Site).point)
		ally := []string{"yard_glint", yardChewer}[i]
		guard, _ := f.liveFoe(ally)
		if guard < 0 {
			t.Fatal("no ally", ally)
		}
		ids, _ := f.patrolAssistIDs(guard)
		if len(ids) != 1 || ids[0] != wing {
			t.Fatal("unlinked pair", ids)
		}
		f.hit(f.foe(wing), tank, 10000, "attack")
		f = reopen(f)
		if f.Progress.XP != before || f.foe(wing) != nil || !f.sowDormant(wing) || f.hoistStep(j, 2).Task != j.Steps[2].Task {
			t.Fatal("repeated pitch wing or stale warning", wing)
		}
	}
}

func TestEarnedEmberRake(t *testing.T) {
	root := os.Getenv("KITHLANDS_RAKE")
	if root == "" {
		t.Skip("requires earned Leni approaches before Cinderback")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"idle", "active", "auto", "guard", "retreat", "solo"} {
		t.Run(mode, func(t *testing.T) {
			side := 1
			if mode == "solo" {
				side = 0
			}
			p := wireCrewPilot(t, dir, filepath.Join(root, fmt.Sprintf("rake%d.json", 1+2*side)), side)
			c := p.campaign
			f := p.f
			if f.Marks[leatStep] != leatFind || f.Marks[leatPack] != 1 {
				c.fail("missing Cinderback")
			}
			if side == 1 && mode != "auto" {
				for i := 1; i < 3; i++ {
					plan := f.profilePair(i).Normal
					plan.Evade = false
					c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[i], Slot: "normal", Switch: "auto", Profile: &plan}})
					if _, assigned := f.plan(i); assigned.Evade {
						c.fail("failed to change evade")
					}
				}
			}
			c.patrolImpacts = map[string]int{}
			target := f.leatStop().Site
			if (f.leatStop().Task == f.secondToll.coal.Spill.Rescue.Rake) != (side == 1) {
				c.fail("wrong trough warning")
			}
			begin := f.Elapsed
			c.input(fieldCommand{Go: true, point: f.place(target).point})
			joined, seen := false, false
			for range 1200 {
				e := f.foe(leatStoker)
				borer := f.foe(pearBorer)
				if borer != nil && borer.Chasing {
					if !joined {
						c.t.Logf("Borer joins at %.1f, distance %.1f", f.Elapsed-begin, borer.dist(f.anchor()))
					}
					if !joined && mode == "idle" {
						p.saveMintGuide("borer")
					}
					joined = true
					if mode == "retreat" {
						p.continuous = false
						trialCheckpoint(p, dir)
						f = p.f
						b := f.foe(pearBorer)
						if b == nil || b.Muster != target || !b.Chasing {
							c.fail("lost rescue pursuit on reload")
						}
						c.input(fieldCommand{Go: true, point: f.place(f.secondToll.coal.Spill.Rescue.Stops[leatRefuge-1].Site).point})
						for range 300 {
							if b.Muster == "" && !b.Returning && !b.Chasing && !c.v.Combat {
								break
							}
							c.tick("")
						}
						if b.Muster != "" || b.Chasing || b.Returning || c.v.Combat {
							c.fail("lost retreat")
						}
						c.visit(target)
						c.tick("close")
						break
					}
				}
				if !c.v.Combat && f.Marks[leatPack] == 0 {
					break
				}
				if e != nil && liveBlast(e) && !seen {
					seen = true
					if mode == "idle" {
						p.saveMintGuide("rake")
					}
					if mode == "guard" {
						c.tick("guard")
						continue
					}
					c.t.Logf("Rake marked %b formation %v", e.Marked, f.Formation)
				}
				if !c.v.Combat || mode != "active" && mode != "solo" {
					if c.v.Combat && e == nil && borer != nil && borer.Chasing && f.anchor().dist(borer.point) > 3 {
						c.tick("engage:" + borer.ID)
					} else if c.v.Combat && f.Target == "" && e != nil {
						c.tick("engage:" + e.ID)
					} else {
						c.tick("")
					}
				} else {
					c.fight()
				}
			}
			c.t.Logf("Rake %s joined=%t combat %.1f low=%d healer mana=%.1f downs=%d", mode, joined, float64(c.combat)*fieldPulse.Seconds(), c.low, f.Mana[healer], c.downs)
			c.t.Logf("Rake impacts %v tank %d heal %d", c.patrolImpacts, c.tankHits, c.tankHeals)
			if joined != (mode == "idle" || mode == "guard" || mode == "retreat") {
				c.fail("wrong response to Ember rake")
			}
			if !seen || c.v.Combat || f.Marks[leatPack] != 0 || c.wipes != 0 {
				c.fail("lost rescue")
			}
			pierChoice(c, target, ":rescue:1:1")
			pierChoice(c, f.leatStop().Site, ":rescue:2:0")
			if f.Marks[leatStep] != leatRefuge {
				c.fail("lost linen")
			}
			c.t.Logf("Linen %s elapsed %.1f combat %.1f low %d XP %d", mode, f.Elapsed-begin, float64(c.combat)*fieldPulse.Seconds(), c.low, f.Progress.XP)
		})
	}
}

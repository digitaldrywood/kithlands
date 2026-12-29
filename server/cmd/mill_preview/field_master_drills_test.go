package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMasterDrillRoute(t *testing.T) {
	masterRoutes(t, "cleave", []string{"alden", "mira", "brin", "oren"}, pilotGangplank)
}

func TestMasterStoneTwins(t *testing.T) {
	masterRoutes(t, "ward", []string{"rook", "brin", "oren", "sol"}, pilotTwins)
}

func masterRoutes(t *testing.T, class string, homes []string, pilot func(*campaign)) {
	dir := trialBandDir(t)
	for _, home := range homes {
		t.Run(home, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			f, err := g.newField(dir, founderCamp(t, g, home))
			if err != nil {
				t.Fatal(err)
			}
			f.changeClass(home + ":" + class)
			f.awardXP(f.rules.Levels[19] - f.Progress.XP - 1)
			if f.drillBook(nil) != nil || f.foe(f.drills[class].Steps[0].ID) != nil {
				t.Fatal("early offer")
			}
			f.awardXP(1)
			for _, slot := range []string{"body", "main_hand", "off_hand", "feet"} {
				piece := f.classPiece(f.hero(home), slot)
				if piece.ID == "" {
					continue
				}
				gear := f.rollLimitedItem(piece.ID, 0, 0, 15)
				f.storeGear(gear)
				f.commerce("equip:" + gear.ID)
			}
			f.rest(&f.Progress)
			c := &campaign{f: f, t: t, v: f.frame(false), walkQuests: true, dodgeWarnings: true, low: 100}
			pilot(c)
			path := filepath.Join(t.TempDir(), "after.json")
			if err = f.save(path); err != nil {
				t.Fatal(err)
			}
			f, err = g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			if v := f.learnedDrill(home); v == nil || !v.Chosen || v.Switch == "" || f.foe(f.drills[class].Steps[0].ID) != nil {
				t.Fatal("missing saved stance", v)
			}
		})
	}
}

func pilotGangplank(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "single_file_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	if v := f.masteryView(home).Talents.Drill; v == nil || v.Status != "active" || f.Pinned != id {
		c.fail("missing active drill")
	}
	bank := f.place("drill_plank")
	if bank.Kind != "search" || bank.X >= 0 {
		c.fail("no west bank marker")
	}
	checkGuide := func(site string) {
		c.t.Helper()
		for _, row := range c.v.Quests {
			if row.ID == id && row.Action == "use:"+site {
				return
			}
		}
		c.fail("missing drill guide " + site)
	}
	checkGuide(bank.ID)
	c.input(fieldCommand{Go: true, point: bank.point})
	for range 600 {
		if f.anchor().dist(bank.point) < .3 || f.Target == "plank_hound" {
			break
		}
		if c.v.Combat {
			c.fight()
			if !c.v.Combat {
				c.input(fieldCommand{Go: true, point: bank.point})
			}
		} else {
			c.tick("")
		}
	}
	for n, target := range []string{"plank_hound", "plank_slinger"} {
		if n == 1 {
			checkGuide("drill_hook")
			c.catchBreath()
			for range 150 {
				if f.Cooldowns["guard"] <= 0 && f.Cooldowns["slash"] <= 0 && f.Mana[0] >= 60 {
					break
				}
				c.tick("")
			}
		}
		c.t.Log("approach", target, f.anchor(), f.Progress.HP[0], f.Mana[0], c.v.Message)
		if n == 0 && f.signatures() {
			for range 35 {
				e := f.foe(target)
				if e == nil || e.X <= 0 {
					break
				}
				c.tick("")
			}
		}
		c.turn("engage:" + target)
		for range 240 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[0] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id {
				c.fight()
				continue
			}
			if n == 1 && f.Shield == 0 && e.dist(f.anchor()) <= 3.4 && f.Cooldowns["guard"] <= 0 {
				c.turn("guard")
			} else if e.dist(f.anchor()) <= 2.4 && f.Cooldowns["slash"] <= 0 && (n == 0 || f.Shield > 0) {
				c.turn("slash")
			} else if e.dist(f.anchor()) > 2.4 && len(f.path) == 0 {
				c.turn("engage:" + target)
			} else {
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned drill step " + target)
		}
	}
	if v := f.masteryView(home).Talents.Drill; v == nil || v.Status != "ready" {
		c.fail("missing trainer direction")
	}
	c.visit("warden")
	c.claim(id)
	c.input(fieldCommand{Go: true, point: f.place("camp").point})
	for range 300 {
		if c.v.CanSwap {
			break
		}
		if c.v.Combat {
			c.fight()
		} else {
			c.tick("")
		}
	}
	v := f.masteryView(home).Talents.Stance
	if v == nil || v.Switch == "" || v.Chosen {
		c.fail("no alternate stance")
	}
	c.tick(v.Switch)
	c.tick(v.Switch)
	if !f.learnedDrill(home).Chosen {
		c.fail("stale switch replayed")
	}
	c.t.Logf("CL01.3 %s elapsed=%.1f encounters=%d low=%d", home, f.Elapsed-start, c.encounters, c.low)
}

func TestMasterBoardingHook(t *testing.T) {
	dir := trialBandDir(t)
	for _, move := range []string{"alone", "spread", "guard", "crowd"} {
		t.Run(move, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			if move != "alone" {
				f.unlock("rook")
				f.unlock("mira")
			}
			f.openSchool()
			f.awardXP(f.rules.Levels[19])
			f.rest(&f.Progress)
			d, q := f.masterDrill("alden")
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(q.Event, 1)
			for i := range f.Foes {
				f.holdDrill(&f.Foes[i])
			}
			i, e := f.liveFoe(d.Steps[1].ID)
			if e == nil {
				t.Fatal("missing slinger")
			}
			f.warp(e.add(point{X: -3}))
			for j := range f.Progress.Size {
				f.Members[j] = f.anchor()
				if move == "spread" && j != 0 {
					f.Members[j].X -= 4
				}
			}
			f.Target = e.ID
			f.advanceFoe(i, .05)
			f.advanceFoe(i, .2)
			p := f.currentPatrol(i)
			if !liveBlast(e) || e.Cast != p.Opener.Name || p.FollowUp == nil {
				t.Fatal("missing hook warning", e.fieldCast)
			}
			if move == "guard" {
				f.Shield = 4
			}
			f.advanceFoe(i, e.Remaining+.01)
			if (e.Cast == p.FollowUp.Name) != (move == "crowd") {
				t.Fatal("wrong net response", e.fieldCast)
			}
		})
	}
}

func TestMasterDrillParty(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	f.unlock("rook")
	f.unlock("mira")
	f.unlock("brin")
	f.awardXP(f.rules.Levels[19])
	f.openSchool()
	f.rest(&f.Progress)
	d, q := f.masterDrill("alden")
	if d == nil || !f.signatures() {
		t.Fatal("missing full party trial")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("not offered")
	}
	for i := range f.Foes {
		f.holdDrill(&f.Foes[i])
	}
	hound, slinger := f.foe(d.Steps[0].ID), f.foe(d.Steps[1].ID)
	f.warp(point{-2, -36})
	hound.point = point{-1, -36}
	hound.Chasing = true
	slinger.Chasing = true
	f.resolveCast("slash", hound)
	if hound.Drill != "" {
		t.Fatal("failed to separate")
	}
	slinger.Chasing = false
	f.resolveOrderedCast("slash", hound, true, "")
	if hound.Drill != "" {
		t.Fatal("automatic practice")
	}
	f.handoff(striker)
	f.resolveCast("slash", hound)
	if hound.Drill != "" {
		t.Fatal("wrong controller")
	}
	f.handoff(tank)
	xp, gold, drops := f.Progress.XP, f.Gold, len(f.Drops)
	f.hit(hound, tank, 10000, "attack")
	if f.progress(q) != 0 || f.Progress.Message != d.Steps[0].Retry || f.Progress.XP != xp || f.Gold != gold || len(f.Drops) != drops {
		t.Fatal("failed drill should explain retry without loot", f.Progress.Message)
	}
	f.revivePatrol(hound.ID)
	hound.point = point{-1, -36}
	f.resolveCast("slash", hound)
	f.hit(hound, tank, 10000, "attack")
	if f.progress(q) != 1 {
		t.Fatal("no retry")
	}
	f.warp(point{8, -36})
	f.Shield = 0
	f.resolveCast("slash", slinger)
	if slinger.Drill != "" {
		t.Fatal("no shield")
	}
	f.Shield = 3
	f.resolveCast("slash", slinger)
	f.hit(slinger, tank, 10000, "attack")
	f.warp(f.place(q.NPC).point)
	f.handoff(striker)
	if f.questAction("quest:" + q.ID) {
		t.Fatal("mentor taught wrong leader")
	}
	f.handoff(tank)
	if !f.questAction("quest:"+q.ID) || f.questAction("quest:"+q.ID) {
		t.Fatal("claim")
	}
	f.warp(f.rules.Spawn)
	offer := f.learnedDrill("alden")
	if offer == nil || offer.Switch == "" || f.learnedDrill("brin") != nil {
		t.Fatal("missing or shared stance")
	}
	pulse(f, fieldCommand{Action: offer.Switch})
	skill := f.ability(f.tacticSkill("slash"))
	if skill.AOE || skill.Name != d.Name {
		t.Fatal("wrong hotbar", skill)
	}
	undo := f.learnedDrill("alden").Switch
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 30, D: 30}}, nil)
	f.Foes = f.Foes[:2]
	for i := range f.Foes {
		e := &f.Foes[i]
		e.point = point{X: 1, Z: float64(i)}
		e.HP, e.MaxHP = 2000, 2000
	}
	a, b := &f.Foes[0], &f.Foes[1]
	damage, threat := f.projectAttack(tank, a, f.crescentPower(), "slash")
	f.castSlash(a)
	if b.HP != 2000 || a.HP != 2000-damage || a.Threat[0] != threat || threat != 2*f.damageThreat(0, damage) || f.collateralRisk(0, skill) {
		t.Fatal("focused prediction", a.HP, b.HP, a.Threat, damage, threat)
	}
	f.chooseMastery(undo[len("mastery:"):])
	if !f.learnedDrill("alden").Chosen {
		t.Fatal("switched in combat")
	}
	a.Chasing = false
	f.warp(f.rules.Spawn)
	f.chooseMastery(undo[len("mastery:"):])
	if f.learnedDrill("alden").Chosen || !f.ability(f.tacticSkill("slash")).AOE {
		t.Fatal("failed camp restore")
	}
	f.warp(point{})
	f.castSlash(a)
	if b.HP == 2000 {
		t.Fatal("restored arc failed")
	}
}

func pilotTwins(c *campaign) { runTwins(c, nil) }
func runTwins(c *campaign, save func(string)) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "dust_twins_" + home
	start := f.Elapsed
	c.visit("shaft")
	c.acceptQuest(id)
	for n, target := range []string{"twin_slate", "twin_chalk"} {
		s := f.drills["ward"].Steps[n]
		guided := false
		for _, row := range c.v.Quests {
			if row.ID == id && row.Action == "use:"+s.Site && !strings.Contains(row.Objective, "{skill}") {
				guided = true
			}
		}
		if !guided || f.place(s.Site).point.dist(f.foe(target).point) > 4 {
			c.fail("twin marker " + target)
		}
		waited := false
		c.catchBreath()
		for range 150 {
			if f.Cooldowns["interrupt"] <= 0 && f.Cooldowns["slash"] <= 0 && f.Mana[0] >= 60 {
				break
			}
			c.tick("")
		}
		c.t.Log("approach", target, f.anchor(), f.Progress.HP[0], f.Mana[0], c.v.Message)
		c.turn("engage:" + target)
		for range 210 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[0] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id {
				c.fight()
				continue
			}
			counter, hint := "", ""
			if c.v.Target == target && liveBlast(e) {
				for _, foe := range c.v.Enemies {
					if foe.ID == target {
						hint = foe.DrillHint
					}
				}
				for _, skill := range c.v.Skills {
					if skill.Counter {
						counter = skill.ID
					}
				}
				if n == 1 && counter == "interrupt" {
					c.fail("Daze recommended on Chalk")
				}
				if n == 1 && e.Remaining > s.Window && !waited && strings.Contains(hint, "0.7") {
					waited = true
					if save != nil {
						save("hold")
					}
				}
			}
			if e.dist(f.anchor()) > 2.5 && len(f.path) == 0 {
				c.tick("engage:" + target)
			} else if counter != "" {
				if hint == "" || n == 0 && counter != "interrupt" || n == 1 && (counter != "slash" || e.Remaining > s.Window+impactTolerance) {
					c.fail("bad counter " + counter + " " + hint)
				}
				if save != nil {
					save(target)
				}
				c.tick(counter)
			} else if n == 0 && e.Stun > 0 {
				c.tick("slash")
			} else {
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned twin step " + target)
		}
	}
	c.visit("shaft")
	c.claim(id)
	c.visit("camp")
	v := f.masteryView(home).Talents.Stance
	if v == nil || v.Switch == "" || v.Chosen {
		c.fail("no alternate stance")
	}
	c.tick(v.Switch)
	c.t.Logf("CL02.3 %s elapsed=%.1f encounters=%d low=%d", home, f.Elapsed-start, c.encounters, c.low)
}

func TestMasterStoneTrade(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rook", "mira", "brin"} {
		f.unlock(id)
	}
	f.openSchool()
	f.swap("brin")
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	d, q := f.masterDrill("brin")
	if d == nil || d.Class != "ward" {
		t.Fatal("missing Stonebreaker", f.Lineup, f.Progress.Message)
	}
	f.questItem("done:"+q.ID, 1)
	v := f.learnedDrill("brin")
	if v == nil || v.Switch == "" {
		t.Fatal("missing stance")
	}
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
	e := &f.Foes[0]
	e.point = point{X: 1}
	e.HP, e.MaxHP = 1000, 1000
	initial, _ := f.projectAttack(tank, e, 8+f.power(), "slash")
	f.warp(f.rules.Spawn)
	f.chooseMastery(v.Switch[len("mastery:"):])
	f.warp(point{})
	damage, _ := f.projectAttack(tank, e, 8+f.power(), "slash")
	if damage != (initial*75+50)/100 {
		t.Fatal("expected damage trade", initial, damage)
	}
	e.Remaining = 2
	f.castSlash(e)
	if e.Stun != 1 || e.HP != 1000-damage || e.Remaining != 2 || f.Shield <= 0 {
		t.Fatal("stagger", e.Stun, e.HP, damage, e.Remaining)
	}
	f.advanceFoe(0, .1)
	if e.Stun >= 1 || e.Remaining != 2 {
		t.Fatal("did not delay windup")
	}
	e.Kind = "boss"
	e.Stun = 0
	f.castSlash(e)
	if e.Stun > 0 {
		t.Fatal("elite staggered")
	}
}

package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMasterDivers(t *testing.T) {
	masterRoutes(t, "spring", []string{"alden", "mira", "fenn"}, pilotDivers)
}

func pilotDivers(c *campaign) { runDivers(c, nil) }

func runDivers(c *campaign, save func(string)) {
	runPatient(c, save, "CL09", 500)
}

func TestMasterCurrent(t *testing.T) {
	f, d, q := trialMaster(t, "mira", "spring", healer)
	e := f.foe(d.Steps[0].ID)
	f.warp(f.place(d.Steps[0].Site).point)
	f.castMend(20, false)
	if e.Drill != "" {
		t.Fatal("early rescue")
	}
	e.Chasing = true
	e.Remaining, e.Radius = 3, 2
	f.CastID, f.CastTarget = "mend", e.ID
	f.finishCast()
	if e.Drill != q.ID {
		t.Fatal("hostile target replaced patient")
	}
	e.Chasing = false
	e.endWindup()
	armMaster(t, f, q)
	f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, []fieldRect{{point: point{3, 0}, W: 1, D: 8}})
	f.Members = [3]point{{6, 0}, {10, 0}, {0, 0}}
	if f.aidVisible(healer, tank) || f.mendLane(healer, striker) {
		t.Fatal("bad cover")
	}
	amount := f.mendAmounts(healer, 20, true, false)
	if amount != [3]int{42, 0, 42} {
		t.Fatal("wrong reach", amount)
	}
	f.Progress.HP[tank] = 50
	preview := f.projectMend(healer, false, "")
	f.castMend(20, false)
	if preview[tank] == 0 || f.Progress.HP[tank] != 50+preview[tank] {
		t.Fatal("forecast", preview, f.Progress.HP)
	}
	delete(f.Marks, q.Event+":stance")
	if restored := f.mendAmounts(healer, 20, true, false); restored != [3]int{0, 0, 56} {
		t.Fatal("retained after switch", restored)
	}
}

func TestEarnedDivers(t *testing.T) {
	source := os.Getenv("KITHLANDS_CISTERN_SAVES")
	if source == "" {
		t.Skip("requires earned trio Coal Orchard save")
	}
	earnedHealerDrill(t, filepath.Join(source, "trio", "roof.json"), "mira", "spring", runDivers)
}

func earnedHealerDrill(t *testing.T, src, hero, class string, pilot func(*campaign, func(string))) {
	t.Helper()
	dir := trialBandDir(t)
	for _, variant := range []string{"solo", "trio"} {
		t.Run(variant, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, src, class+"-"+variant)
			c := p.campaign
			if !c.f.done("coal_roof") || !c.f.completedOrigin(hero) || c.f.heroLevel(hero) != 20 {
				c.fail("expected earned " + hero)
			}
			recallDrillPilot(c)
			if c.f.hero(hero).ClassID != class {
				c.turn("class:" + hero + ":" + class)
			}
			if variant == "solo" {
				if hero != "rook" {
					c.turn("class:rook:oath")
				}
				c.turn("class:alden:spring")
				c.turn("swap:" + hero)
			} else {
				if hero == "rook" {
					c.turn("class:mira:chain")
					c.turn("swap:mira")
				}
				i := c.f.roleIndex(healer)
				c.input(fieldCommand{Leader: &i})
				c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: hero, Switch: "auto"}})
			}
			c.visit("camp")
			trialCheckpoint(p, dir)
			d, q := c.f.masterDrill(hero)
			if d == nil || d.Class != class || c.f.Lineup[c.f.Leader] != hero || variant == "solo" && c.f.Progress.Size != 1 || variant == "trio" && (!c.f.signatures() || !c.f.allAutomatic()) {
				t.Fatalf("formation %s %v, leader %d", variant, c.f.Lineup, c.f.Leader)
			}
			if v := c.f.masterLesson(hero); v == nil || v.Status != "offered" || v.ID != q.ID {
				c.fail("no lesson offer")
			}
			c.provisioned = true
			save("offer")
			pilot(c, save)
			trialCheckpoint(p, dir)
			save("stance")
			var amounts [3]int
			for n := range 3 {
				f := c.f
				v := f.masteryView(hero).Talents.Stance
				active := variant == "trio" && n != 1
				if v == nil || v.Chosen != (n != 1) || v.Active != active || v.Switch == "" || v.Effect != d.Description {
					c.fail("invalid stance")
				}
				skill := f.trainedSkill(f.ability(f.tacticSkill(d.Skill)))
				if skill.Owner != f.Leader || (skill.Name == d.Name) != active || skill.AOE != (variant == "trio") {
					c.fail("wrong healing skill " + skill.Name)
				}
				if class == "barrier" || class == "oath" {
					amounts[n] = int(math.Round(100 * f.veilDuration(f.Leader)))
				} else {
					amounts[n] = f.mendAmounts(f.Leader, 20, true, false)[f.Leader]
				}
				if n < 2 {
					c.tick(v.Switch)
					trialCheckpoint(p, dir)
					if n == 0 {
						save("original")
					}
				}
			}
			want := amounts[1]
			if variant == "trio" {
				if class == "barrier" || class == "oath" {
					want -= int(d.Seconds * 100)
				} else {
					want = (want*(100-d.Percent) + 50) / 100
				}
			}
			if want <= 0 || amounts[0] != want || amounts[2] != want {
				t.Fatalf("stance %s %v want %d", class, amounts, want)
			}
			if c.wipes > 0 || !c.f.done(q.ID) || c.f.PaidQuests[q.ID].XP != q.XP {
				c.fail("unearned lesson")
			}
		})
	}
}

func checkPatientGuide(c *campaign, id string, step drillStep) {
	c.t.Helper()
	f := c.f
	guided := false
	for _, row := range c.v.Quests {
		if row.ID == id && row.Action == "use:"+step.Site && strings.Contains(row.Objective, f.ability(f.tacticSkill("mend")).Name) {
			guided = true
		}
	}
	if !guided {
		c.fail("missing patient directions")
	}
}

func runPatient(c *campaign, save func(string), code string, ticks int) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	d, q := f.masterDrill(home)
	start := f.Elapsed
	c.visit(q.NPC)
	c.acceptQuest(q.ID)
	if d.Class == "spring" || d.Class == "bloom" {
		c.visit("mill_span")
	}
	for n, step := range d.Steps {
		c.tick("")
		checkPatientGuide(c, q.ID, step)
		at := f.place(step.Site).point
		if d.Class == "oath" {
			if n == 0 {
				at.Z += 1.5
			} else {
				at.X -= 1.5
			}
		}
		captured, cast := false, false
		for j := range ticks {
			e := f.foe(step.ID)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[f.Leader] == 0 {
				c.fail("wipe")
			}
			if save != nil && !captured && liveBlast(e) {
				save(step.ID)
				captured = true
			}
			if e.Drill == q.ID || c.v.Combat && !e.Chasing && f.Target != e.ID {
				c.fight()
				continue
			}
			if j%24 == 0 {
				c.t.Log(j, e.ID, e.HP, e.Remaining, e.Drill, f.anchor(), f.Target, c.v.Message, c.v.LessonActor)
			}
			if step.Speed > 0 && liveBlast(e) {
				at = step.Actor.point
			}
			positioned := (d.Class != "bloom" || f.anchor().dist(at) < 1.75) && (d.Class != "oath" || f.anchor().dist(at) < .35)
			switch {
			case step.After > 0 && liveBlast(e):
				c.input(fieldCommand{Go: true, point: point{at.X, e.AOEZ - 3}})
			case positioned && c.v.LessonActor != nil && c.v.LessonActor.CanTend && f.Cooldowns["mend"] <= 0:
				if save != nil && !cast {
					save(step.ID + "-tend")
					cast = true
				}
				c.tick("mend")
			case f.anchor().dist(at) > .3 && len(f.path) == 0:
				c.input(fieldCommand{Go: true, point: at})
			default:
				c.tick("")
			}
		}
		if f.Marks[q.Event] != n+1 {
			c.fail("no earned rescue " + step.ID)
		}
	}
	finishDrill(c, home, q.ID, q.NPC, code, start)
}

func TestPatientDrillDaze(t *testing.T) {
	f, d, q := trialMaster(t, "fenn", "barrier", healer)
	step := d.Steps[0]
	e := f.foe(step.ID)
	f.warpInFormation(f.place(step.Site).point)
	f.Target = e.ID
	e.Chasing = true
	f.markCast(e, "Slow fuse", 5.5, 3, f.anchor())
	skill := f.ability(f.tacticSkill("interrupt"))
	if f.interruptTarget(tank, e, skill, false) != nil {
		t.Fatal("Auto stopped Slow fuse")
	}
	check := func(ready bool) {
		t.Helper()
		frame := f.frame(false)
		seen := false
		for _, s := range frame.Skills {
			if s.Counter && s.ID != "mend" {
				t.Fatal("wrong healer cue", s.ID)
			}
			if s.ID == "mend" {
				seen = true
				if s.Counter != ready {
					t.Fatal("counter mismatch", s.Name, s.Reason, s.Remaining, s.Duration, frame.LessonActor)
				}
			}
		}
		if !seen {
			t.Fatal("missing healer skill")
		}
	}
	check(false)
	e.Remaining = 2.5
	check(true)
	hp := f.Progress.HP[healer]
	f.Progress.HP[healer] = 1
	if f.interruptTarget(tank, e, skill, false) != e {
		t.Fatal("ignored lethal impact")
	}
	f.Progress.HP[healer] = hp
	f.Cooldowns["mend"] = 4
	check(false)
	delete(f.Cooldowns, "mend")
	e.Drill = q.ID
	if f.interruptTarget(tank, e, skill, false) != e {
		t.Fatal("hold survived successful shield")
	}
	e.Drill = ""
	f.cast("interrupt")
	if e.Stun <= 0 || e.Remaining > 0 || f.Cooldowns["interrupt"] == 0 || e.Drill == q.ID || f.Marks[q.Event] != 0 {
		t.Fatal("manual Daze or practice credit changed", f.Progress.Message)
	}
}

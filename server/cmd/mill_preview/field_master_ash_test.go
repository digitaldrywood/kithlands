package main

import (
	"strings"
	"testing"
)

func TestMasterAsh(t *testing.T) {
	masterRoutes(t, "flame", []string{"rook", "brin", "sol"}, pilotAsh)
}

func pilotAsh(c *campaign) { runAsh(c, nil) }
func runAsh(c *campaign, save func(string)) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "dry_straw_" + home
	start := f.Elapsed
	c.visit("farmer")
	c.acceptQuest(id)
	d := f.drills["flame"]
	for n, target := range []string{"ash_hound", "ash_thrower"} {
		step := d.Steps[n]
		guided := false
		for _, row := range c.v.Quests {
			if row.ID == id && row.Action == "use:"+step.Site && strings.Contains(row.Objective, f.ability(f.tacticSkill(d.Skill)).Name) {
				guided = true
			}
		}
		if !guided {
			c.fail("missing guide " + target)
		}
		captured := false
		c.t.Log("start", target, f.anchor(), f.Target, f.Leader, c.v.Message)
		c.tick("engage:" + target)
		for range 300 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[f.Leader] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id {
				c.fight()
				continue
			}
			if e.Chasing && n == 0 && f.anchor().dist(f.place("farmer").point) > 2 {
				c.input(fieldCommand{Go: true, point: f.place("farmer").point})
			} else if n == 0 && c.v.Focus != nil && strings.HasPrefix(c.v.Focus.CampCue, "Clear of grain") || n == 1 && liveBlast(e) && drillSpellCue(c, target) {
				if !captured && save != nil {
					save(target)
				}
				captured = true
				c.tick("spark")
			} else if n == 1 && len(f.path) == 0 && e.dist(f.anchor()) > 2.5 {
				c.input(fieldCommand{Go: true, point: e.point})
			} else {
				c.tick("")
			}
		}
		if !captured || f.Marks["drill:"+id] != n+1 {
			c.fail("no earned fire " + target)
		}
	}
	finishDrill(c, home, id, "farmer", "CL05", start)
}

func finishDrill(c *campaign, home, id, npc, code string, start float64) {
	c.t.Helper()
	c.visit(npc)
	c.claim(id)
	c.visit("camp")
	v := c.f.masteryView(home).Talents.Stance
	if v == nil || v.Switch == "" || v.Chosen {
		c.fail("no stance")
	}
	c.tick(v.Switch)
	c.t.Logf("%s.3 %s elapsed=%.1f encounters=%d low=%d", code, home, c.f.Elapsed-start, c.encounters, c.low)
}

func trialMaster(t *testing.T, home, class string, role int) (*fieldSession, *masterDrill, questDef) {
	t.Helper()
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rook", "mira", home} {
		f.unlock(id)
	}
	f.openSchool()
	f.changeClass(home + ":" + class)
	f.swap(home)
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	f.handoff(role)
	d, q := f.masterDrill(home)
	if d == nil || d.Class != class || f.Lineup[role] != home || !f.signatures() {
		t.Fatal("wrong class", f.Lineup)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no offer")
	}
	for i := range f.Foes {
		f.holdDrill(&f.Foes[i])
	}
	return f, d, q
}

func armMaster(t *testing.T, f *fieldSession, q questDef) {
	t.Helper()
	home := f.Lineup[f.Leader]
	f.questItem(q.Event, q.Goal)
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("no turn-in", f.Progress.Message)
	}
	f.warp(f.rules.Spawn)
	v := f.learnedDrill(home)
	if v == nil || v.Switch == "" {
		t.Fatal("no stance")
	}
	f.chooseMastery(v.Switch[len("mastery:"):])
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 40, D: 40}}, nil)
	f.Foes = f.Foes[:2]
	for i := range f.Foes {
		e := &f.Foes[i]
		e.point = point{X: float64(i + 1)}
		e.HP, e.MaxHP = 500, 500
	}
}

func TestMasterKiln(t *testing.T) {
	f, d, q := trialMaster(t, "rook", "flame", striker)
	hound := f.foe(d.Steps[0].ID)
	f.practiceStrike("spark", hound)
	if hound.Drill != "" {
		t.Fatal("grain burnt")
	}
	if !f.drawingHound(hound) {
		t.Fatal("guard intercepted at the grain")
	}
	hound.point = f.place(q.NPC).point
	if f.drawingHound(hound) {
		t.Fatal("guard did not return to combat")
	}
	armMaster(t, f, q)
	e := &f.Foes[0]
	if s := f.ability(f.tacticSkill("spark")); s.Range != 6 || s.AOE || s.Name != "Kiln flame" {
		t.Fatal("wrong reach", s)
	}
	e.point = point{X: 8.5}
	f.castSpark(e, 20, false)
	if e.HP != 500 {
		t.Fatal("landed beyond range grace")
	}
	e.point = point{X: 5}
	damage, _ := f.projectAttack(striker, e, f.sparkPower(striker, 20), "spark")
	f.castSpark(e, 20, false)
	delete(f.Marks, q.Event+":stance")
	initial, _ := f.projectAttack(striker, e, f.sparkPower(striker, 20), "spark")
	if e.HP != 500-damage || damage != (initial*120+50)/100 || f.ability(f.tacticSkill("spark")).Range != 9 {
		t.Fatal("wrong trade", initial, damage, e.HP)
	}
}

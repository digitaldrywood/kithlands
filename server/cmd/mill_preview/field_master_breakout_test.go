package main

import (
	"strings"
	"testing"
)

func TestMasterBreakout(t *testing.T) {
	masterRoutes(t, "anchor", []string{"kest", "fenn"}, pilotBreakout)
}

func pilotBreakout(c *campaign) {
	c.t.Helper()
	f := c.f
	home := f.Lineup[f.Leader]
	id := "two_ports_" + home
	start := f.Elapsed
	c.visit("warden")
	c.acceptQuest(id)
	c.visit("toll_gap")
	for n, target := range []string{"iron_key", "iron_sapper"} {
		c.t.Log("approach", target, f.anchor(), f.Progress.HP[0], f.Mana[0], c.v.Message)
		c.turn("engage:" + target)
		for range 200 {
			e := f.foe(target)
			if e == nil {
				break
			}
			if c.v.Afterlife != nil || f.Progress.HP[0] == 0 {
				c.fail("wipe")
			}
			if e.Drill == id || c.v.Combat && f.Target != target {
				c.fight()
				continue
			}
			if c.v.Focus != nil && strings.HasPrefix(c.v.Focus.CampCue, "Pin now") && f.Cooldowns["slash"] <= 0 {
				c.tick("slash")
			} else if len(f.path) == 0 && e.dist(f.anchor()) > 2.3 {
				c.tick("engage:" + target)
			} else {
				c.tick("")
			}
		}
		if f.Marks["drill:"+id] != n+1 {
			c.fail("no earned arrest " + target)
		}
	}
	c.visit("warden")
	c.claim(id)
	c.visit("camp")
	v := f.masteryView(home).Talents.Stance
	if v == nil || v.Switch == "" || v.Chosen {
		c.fail("no alternate stance")
	}
	c.tick(v.Switch)
	c.t.Logf("CL04.3 %s elapsed=%.1f encounters=%d low=%d", home, f.Elapsed-start, c.encounters, c.low)
}

func TestMasterShortChain(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rook", "mira", "kest"} {
		f.unlock(id)
	}
	f.openSchool()
	f.changeClass("kest:anchor")
	f.swap("kest")
	f.awardXP(f.rules.Levels[19])
	f.rest(&f.Progress)
	d, q := f.masterDrill("kest")
	if d == nil || d.Class != "anchor" || f.Lineup[0] != "kest" {
		t.Fatal("missing Ironbound", f.Lineup, f.Progress.Message)
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:accept:" + q.ID) {
		t.Fatal("no offer")
	}
	for i := range f.Foes {
		f.holdDrill(&f.Foes[i])
	}
	e := f.foe(d.Steps[0].ID)
	if e == nil {
		t.Fatal("no runner")
	}
	f.Target = e.ID
	if focus := f.focusReadout(); focus.KillXP != 0 || focus.Quest == nil {
		t.Fatal("misleading XP", focus)
	}
	e.point = f.place(d.Steps[0].Site).point
	e.Chasing = true
	if !f.breakout(e, .1) || f.Target != "" || e.HP != 0 || f.progress(q) != 0 || f.Progress.Message != d.Steps[0].Retry {
		t.Fatal("escape did not reset")
	}
	f.questItem(q.Event, q.Goal)
	if !f.questAction("quest:" + q.ID) {
		t.Fatal("claim")
	}
	f.warp(f.rules.Spawn)
	v := f.learnedDrill("kest")
	if v == nil || v.Switch == "" {
		t.Fatal("missing alternate")
	}
	f.chooseMastery(v.Switch[len("mastery:"):])
	f.warp(point{})
	f.mesh = makeMesh([]fieldRect{{W: 30, D: 30}}, nil)
	f.Foes = f.Foes[:3]
	for i := range f.Foes {
		other := &f.Foes[i]
		other.point = point{X: []float64{1, 2.7, 3}[i]}
		other.HP, other.Chasing = 500, true
	}
	f.castSlash(&f.Foes[0])
	if f.Foes[0].Lockdown != 3.5 || f.Foes[1].Lockdown != 3.5 || f.Foes[2].Bind != 0 || !f.ability(f.tacticSkill("slash")).AOE {
		t.Fatal("wrong radius or duration", f.classEffect(0), f.Foes[0].Lockdown, f.Foes[1].Lockdown, f.Foes[2].Bind)
	}
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func saveCopperLeaf(p *pilgrimage, stage string) {
	if dest := os.Getenv("KITHLANDS_LEAF_PROOF"); dest != "" && p.continuous {
		path := filepath.Join(dest, fmt.Sprintf("%d-%s.json", p.f.Progress.Size, stage))
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			p.t.Fatal(path)
		}
		if err := p.f.save(path); err != nil {
			p.t.Fatal(err)
		}
	}
}

func pilotLeafChoice(p *pilgrimage, i, n int, s riverStep, k, leaf int) int {
	switch {
	case i == 0:
		p.visit(s.Site)
		saveCopperLeaf(p, []string{"bowl", "east", "west", "gong"}[n])
		if n == 0 {
			return leaf - 1
		}
	case i == 3 && leaf == leafWhistle && n == 1:
		p.visit(s.Site)
		saveCopperLeaf(p, "cart")
		right := 1 + p.f.leafReading()
		pierChoice(p.campaign, s.Site, fmt.Sprintf(":1:%d", 3-right))
		if p.f.foe(graftHound) == nil || p.f.Marks["retry:"+s.Site] == 0 {
			p.fail("wrong supper call")
		}
		return right
	case i == 3 && leaf == leafWhistle && n == 2:
		before := p.kills
		p.visit(s.Site)
		saveCopperLeaf(p, "stile")
		if p.kills != before || p.f.foe(graftHound) != nil {
			p.fail("hound still at stile")
		}
	}
	return k
}

func pilotWindfall(p *pilgrimage, s riverStep, fight bool) {
	c := p.campaign
	c.visit(s.Site)
	if c.v.Council == nil {
		c.fail("missing Windfall rescue")
	}
	if !c.v.WindfallSnare {
		c.fail("missing Windfall piglet")
	}
	if c.v.Council.Question == s.Task {
		c.fail("cart still gives arrival directions")
	}
	saveCopperLeaf(p, "snare")
	xp, start := c.f.Progress.XP, c.f.Elapsed
	expected := pigletQuiet
	if fight {
		expected = pigletCoil
		replyPier(c, s.Site, ":3:2")
		saveCopperLeaf(p, "flask")
		for tick := 0; tick < 420 && c.f.Marks[graftPack] != 0; tick++ {
			c.fight()
		}
	} else {
		k := 0
		if strings.Contains(c.v.Council.Clue, c.f.secondToll.coal.Sounding.Tone[0]) {
			k = 1
		}
		replyPier(c, s.Site, fmt.Sprintf(":3:%d", k))
	}
	if c.v.WindfallSnare || c.f.Marks[pigletWire] != expected || c.f.Marks[graftPack] != 0 || c.f.Progress.XP != xp || c.f.Marks[graftDouble] != 0 || c.f.progress(c.f.secondToll.coal.Sounding.Frame.Quest) != 0 {
		c.fail("piglet still caught or winter frame changed")
	}
	c.t.Logf("Windfall fight=%t %.1fs HP %v diversion %ds", fight, c.f.Elapsed-start, c.f.Progress.HP, c.f.signalSeconds())
}

func TestEarnedWindfall(t *testing.T) {
	root := os.Getenv("KITHLANDS_WINDFALL_SLIPS")
	if root == "" {
		t.Skip("requires earned solo and trio fitting slips at Beryl")
	}
	dir := trialBandDir(t)
	for side, team := range []string{"solo", "trio"} {
		t.Run(team, func(t *testing.T) {
			p := wireCrewPilot(t, dir, filepath.Join(root, team+"-beryl-slip.json"), side)
			q := p.f.secondToll.coal.Yard.Jobs[3].Quest
			q.NPC = p.f.secondToll.coal.Sounding.Jobs[0].Quest.NPC
			p.visit(q.NPC)
			p.turnInFitting(q, 0)
			p.equipRoadFitting(q)
			pilotLeaf(p, dir, false, leafWhistle)
			p.continuous = false
			trialCheckpoint(p, dir)
			p.continuous = true
			pilotKilnChoir(p, dir, side+1, false)
			if !p.f.done("coal_roof") || p.wipes != 0 {
				p.fail("no roof after Windfall")
			}
		})
	}
}

func TestWindfallReturn(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"quiet", "fight", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			p := choirPilot(t, dir, false)
			c, f := p.campaign, p.f
			j := f.secondToll.coal.Sounding.Jobs[3]
			delete(f.Marks, "done:"+sowFinish)
			for _, job := range f.secondToll.coal.Sounding.Jobs {
				f.questItem("done:"+job.Quest.After, 1)
			}
			f.questItem("accepted:"+sowFinish, 1)
			f.questItem(sowRoute, 1)
			f.questItem(leafCalled, 1)
			f.questItem(leafBlank, leafWhistle)
			f.prepareSow()
			f.questItem(j.Quest.Event, 2)
			f.warpInFormation(f.place(j.Steps[2].Site).point)
			c.tick("")
			if mode == "legacy" {
				f.questItem(j.Quest.Event, 1)
				trialCheckpoint(p, dir)
				coalGuide(p, j.Quest, sowDoor, true)
			} else {
				pierChoice(c, j.Steps[2].Site, ":2:0")
				trialCheckpoint(p, dir)
				s := c.f.sowStep(&j, 3)
				coalGuide(p, j.Quest, j.Steps[1].Site, true)
				c.f.emberSowReply(sowDoor, "3:0")
				pierChoice(c, s.Site, fmt.Sprintf(":3:%d", 1-s.Correct))
				if c.f.progress(j.Quest) != 3 || c.f.Marks["retry:"+s.Site] == 0 {
					c.fail("wrong pipe did not retry")
				}
				pierChoice(c, s.Site, ":3:2")
				trialCheckpoint(p, dir)
				if c.f.Marks[graftPack] == 0 {
					c.fail("lost Naisil")
				}
				c.input(fieldCommand{Go: true, point: c.f.place(sowDoor).point})
				for range 180 {
					if c.f.Marks[graftPack] == 0 {
						break
					}
					c.tick("")
				}
				if c.f.Marks[graftPack] != 0 || c.f.Marks[pigletWire] != pigletTrapped {
					c.fail("lost retreat")
				}
				trialCheckpoint(p, dir)
				pilotWindfall(p, s, mode == "fight")
				trialCheckpoint(p, dir)
				coalGuide(p, j.Quest, sowDoor, true)
			}
			pierChoice(c, sowDoor, ":3:0")
			if c.f.progress(j.Quest) != 4 || c.f.Marks[leafCalled] != 2 || c.f.foe(graftHound) == nil {
				c.fail("lost hound")
			}
		})
	}
}

func TestEarnedCopperLeaf(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("requires earned post-Mint solo183 and trio183")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			start, f := p.f.Elapsed, p.f
			p.continuous, p.provisioned = true, true
			orchardApproach(p, side, 2-side, false)
			reserveGear(p, hold)
			pilotYard(p, dir, false, 4)
			pilotLeaf(p, dir, side == 1, side+1)
			if f.Marks[leafBlank] != side+1 || side == 0 && (f.foe(graftHound) == nil || f.Marks[leafCalled] != 2) {
				p.fail("lost supper outcome")
			}
			reserveGear(p, hold)
			pilotKilnChoir(p, dir, side+1, side == 1)
			if f != p.f || p.v.Level != 20 || p.wipes > 0 || !f.done("coal_roof") {
				p.fail("incomplete Orchard")
			}
			p.continuous = false
			trialCheckpoint(p, dir)
			if p.f.Marks[leafAnswered] != side || p.f.Marks[leafMounted] != 0 {
				p.fail("lost reed outcome")
			}
			t.Logf("Orchard %.1fs combat %.1fs %d kills %d downs", f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.kills, p.downs)
		})
	}
}

func TestCopperLeafChord(t *testing.T) {
	dir := trialBandDir(t)
	for tone := range 2 {
		p := choirPilot(t, dir, false)
		f := p.f
		f.Seed = f.Seed&^1 | int64(tone)
		f.awardXP(f.rules.Levels[18] - f.Progress.XP)
		j := f.secondToll.coal.Choir.Jobs[2]
		f.questItem("done:coal_breath", 1)
		q := j.Quest
		f.questItem("done:"+q.After, 1)
		f.questItem("accepted:"+q.ID, 1)
		f.questItem(q.Event, 1)
		f.warpInFormation(f.place(f.choirStep(2, 1).Site).point)
		if len(f.choirStep(2, 1).Choices) != 1 {
			t.Fatal("legacy reed")
		}
		f.questItem(leafBlank, leafReed)
		trialCheckpoint(p, dir)
		low := p.f.choirStep(2, 1).Site
		pierChoice(p.campaign, low, ":1:1")
		trialCheckpoint(p, dir)
		pipe := j.Steps[0].Site
		mintGuide(p, q.ID, pipe, true)
		task := mintGuideEntry(t, p.v, q.ID).Objective
		if !strings.Contains(task, p.f.secondToll.coal.Sounding.Leaf.High) || strings.Contains(task, "opposite end") {
			t.Fatal("wrong timed reed destination", task)
		}
		if p.f.choirStep(2, 2).Correct != 1-tone || p.f.choirTime() == 0 {
			t.Fatal("lost note")
		}
		p.f.Elapsed += float64(p.f.secondToll.coal.Choir.Seconds + 1)
		pierChoice(p.campaign, pipe, ":2:0")
		if p.f.progress(q) != 1 || p.f.Marks[leafMounted] != 0 {
			t.Fatal("reed bypassed expiry")
		}
		pierChoice(p.campaign, low, ":1:0")
		if p.f.choirStep(2, 2).Site == pipe {
			t.Fatal("cannot run original crossing")
		}
	}
}

func TestCopperLeafCall(t *testing.T) {
	dir := trialBandDir(t)
	f, err := testGame(t).newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	d := &f.secondToll.coal.Sounding
	j := &d.Jobs[3]
	q := j.Quest
	site := j.Steps[1].Site
	f.warpInFormation(f.place(site).point)
	f.questItem("done:"+d.Jobs[0].Quest.After, 1)
	for _, prior := range d.Jobs[:3] {
		f.questItem("done:"+prior.Quest.ID, 1)
	}
	f.questItem("accepted:"+q.ID, 1)
	for leaf, hint := range []string{d.Leaf.Guard, d.Leaf.Paths[0], d.Leaf.Paths[1]} {
		f.Marks[leafBlank] = leaf
		f.Marks[q.Event] = 0
		f.Marks[sowRoute] = 0
		if !strings.Contains(mintGuideEntry(t, f.frame(false), q.ID).Description, hint) {
			t.Fatal("unexplained route", leaf)
		}
		for n := range 3 {
			f.Marks[q.Event] = n
			if n > 0 {
				f.Marks[sowRoute] = n
			}
			card := f.emberSowCard(j.Steps[0].Site, &councilCard{}, func(string, string) {})
			if card == nil || !strings.Contains(card.Clue, hint) || !strings.Contains(card.Clue, d.Choose) {
				t.Fatal("missing decision at returning board", leaf, n, card)
			}
		}
	}
	delete(f.Marks, leafBlank)
	f.Marks[q.Event] = 1
	f.Marks[sowRoute] = 1
	for i := range 2 {
		f.Seed = f.Seed&^16 | int64(i<<4)
		for n := 1; n <= 3; n++ {
			if strings.Contains(f.sowStep(&d.Jobs[0], n).Line, d.Tone[i]) != (n == 3) {
				t.Fatal("wrong comparison")
			}
		}
	}
	if len(f.sowStep(j, 1).Choices) != 1 {
		t.Fatal("legacy cart")
	}
	f.questItem(leafBlank, leafWhistle)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.frame(false), low: 100, walkQuests: true, dodgeWarnings: true}, path: filepath.Join(t.TempDir(), "whistle.json"), trialDir: dir}
	pierChoice(p.campaign, site, ":1:2")
	trialCheckpoint(p, dir)
	if p.f.foe(graftHound) != nil || p.f.progress(q) != 2 {
		t.Fatal("hound returned early")
	}
	pierChoice(p.campaign, j.Steps[0].Site, ":2:1")
	if p.f.foe(graftHound) == nil || p.f.Marks[leafCalled] != 0 {
		t.Fatal("missing hound on route change")
	}
}

func TestGraftHound(t *testing.T) {
	dir := trialBandDir(t)
	g := testGame(t)
	f, err := g.newField(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	f.openSchool()
	f.awardXP(f.rules.Levels[17] - f.Progress.XP)
	f.rest(&f.Progress)
	i, e := f.liveFoe(graftHound)
	if e == nil {
		t.Fatal("missing graft hound")
	}
	p := f.currentPatrol(i)
	start := e.point
	mark := start.add(point{X: 4})
	f.warp(mark)
	f.advanceFoe(i, combatStep)
	if p.FollowUp == nil || !liveBlast(e) || e.Cast != p.Opener.Name || f.frame(false).Enemies[i].OpenerTravel <= 0 {
		t.Fatal("missing lunge", e.Cast)
	}
	path := filepath.Join(t.TempDir(), "leap.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	for _, reply := range []string{"evade", "guard", "interrupt", "late", "stand"} {
		t.Run(reply, func(t *testing.T) {
			f, err := g.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			f.graveyards = true
			e := &f.Foes[i]
			if cue := f.frame(false).Enemies[i]; cue.CastWarning != p.Opener.Warning || cue.Remaining <= p.Opener.Travel {
				t.Fatal("lost bite warning", cue.CastWarning)
			}
			hp := f.Progress.HP[0]
			switch reply {
			case "guard":
				f.resolveCast("guard", e)
			case "interrupt":
				f.resolveCast("interrupt", e)
			}
			for liveBlast(e) && e.Cast == p.Opener.Name {
				if reply == "evade" && e.Duration-e.Remaining >= .5 {
					f.direction = point{Z: -1}
					f.walkLeader(combatStep)
				}
				f.advanceFoe(i, combatStep)
			}
			if reply != "interrupt" && e.dist(mark) >= start.dist(mark) {
				t.Fatal("hound stayed put")
			}
			if reply != "late" && reply != "stand" {
				if liveBlast(e) || reply != "guard" && hp != f.Progress.HP[0] {
					t.Fatal("failed to prevent sweep", e.Cast, hp, f.Progress.HP[0])
				}
				return
			}
			if cue := f.frame(false).Enemies[i]; cue.Cast != p.FollowUp.Name || cue.CastWarning != p.FollowUp.Warning || cue.Remaining != p.FollowUp.Windup || hp <= f.Progress.HP[0] {
				t.Fatal("missing second chance", cue.Cast, cue.CastWarning)
			}
			hp = f.Progress.HP[0]
			for liveBlast(e) && e.Cast == p.FollowUp.Name {
				if reply == "late" && e.Duration-e.Remaining >= .5 {
					f.direction = point{Z: -1}
					f.walkLeader(combatStep)
				}
				f.advanceFoe(i, combatStep)
			}
			if reply == "late" && (f.Afterlife != nil || hp != f.Progress.HP[0]) {
				t.Fatal("could not escape after the bite", hp, f.Progress.HP[0], f.anchor())
			}
			if reply == "stand" && f.Afterlife == nil && hp <= f.Progress.HP[0] {
				t.Fatal("missed sweep did no damage")
			}
		})
	}
}

func TestListeningPipes(t *testing.T) {
	dir := trialBandDir(t)
	for tone := range 2 {
		f, err := testGame(t).newField(dir, "")
		if err != nil {
			t.Fatal(err)
		}
		f.openSchool()
		f.Seed = f.Seed&^16 | int64(tone<<4)
		f.awardXP(f.rules.Levels[16] - f.Progress.XP)
		j := f.secondToll.coal.Sounding.Jobs[0]
		f.questItem("done:"+j.Quest.After, 1)
		f.questItem("accepted:"+j.Quest.ID, 1)
		for n, want := range []int{0, 1 + tone*2, 2, 0} {
			f.Marks[j.Quest.Event] = n
			site := j.Steps[n].Site
			f.warpInFormation(f.place(site).point)
			card := f.emberSowCard(site, &councilCard{}, func(string, string) {})
			if card == nil || card.Knocks != want {
				t.Fatalf("tone %d site %s expected %d knocks, got %+v", tone, site, want, card)
			}
			if n == 3 && f.sowStep(&j, n).Correct != tone {
				t.Fatal("gong answer disagrees with pipe count")
			}
		}
	}
}

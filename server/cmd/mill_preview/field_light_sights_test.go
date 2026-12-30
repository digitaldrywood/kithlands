package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pilotSight(p *pilgrimage, dir string, first int) {
	c := p.campaign
	start := c.f.Elapsed
	q := c.f.secondToll.shoals.Jobs[15].Quest
	d := c.f.secondToll.shoals.Lightship.Sights
	lens := c.f.shoalIndex(lightLens)
	save := func(name string) {
		if dest := os.Getenv("KITHLANDS_SIGHT_PROOF"); dest != "" && p.continuous {
			path := filepath.Join(dest, fmt.Sprintf("%d-%s.json", c.f.Progress.Size, name))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				c.t.Fatal(path)
			}
			if err := c.f.save(path); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	save("pins")
	if os.Getenv("KITHLANDS_CRANE_COUNTER") == "1" {
		first = c.f.craneHands() - 1
	}
	if c.v.ShoalSights == nil || c.v.ShoalSights.Lens != lens+1 || c.v.ShoalSights.Checked != 0 || c.f.pierCard(c.f.place(c.f.secondToll.shoals.Jobs[15].Steps[3].Site)) != nil {
		c.fail("unchecked shutters")
	}
	for n, side := range []int{first, 1 - first} {
		c.beforeRoadFight()
		pending := c.f.Marks[lightPending]
		active := 0
		if pending == 2 || pending == 3 && c.f.Marks[lightGuards] == 3 && c.f.craneHands() == 2 && c.f.Marks[craneLine] == 0 {
			active = 1
		}
		if n == 0 && c.f.Marks[lightWedge] != 0 {
			active = c.f.Marks[lightWedge] - 1
		}
		mintGuide(p, q.ID, d.Pegs[2*active+1-lens], true)
		good := d.Pegs[2*side+1-lens]
		wrong := d.Pegs[2*side+lens]
		for i, id := range d.Pegs {
			if c.v.ShoalSights.Points[i] != c.f.place(id).point {
				c.fail("wrong sight alignment")
			}
		}
		if !p.continuous {
			c.visit(wrong)
			if c.v.Council == nil || c.v.Council.Clue != d.Miss[lens] || len(c.v.Council.Replies) != 1 {
				c.fail("wrong peg gave no warning")
			}
			pierChoice(c, good, fmt.Sprintf(":sight:%d:%d", pending, side))
			if c.f.Marks[lightPending] != pending || c.f.Progress.Message != d.Retry {
				c.fail("wrong aim advanced sight")
			}
			trialCheckpoint(p, dir)
		}
		if n == 0 && os.Getenv("KITHLANDS_CRANE_COUNTER") == "1" {
			pilotCraneGuard(c, side)
		}
		before, hp := c.f.Elapsed, c.f.Progress.HP
		c.visit(good)
		if n == 0 && os.Getenv("KITHLANDS_WEDGE_REPLAY") != "" {
			c.t.Logf("First glass %d, %.1fs, HP %v to %v, wedge=%d", side, c.f.Elapsed-before, hp, c.f.Progress.HP, c.f.Marks[wedgeSpent])
		}
		save(fmt.Sprintf("sight%d", side))
		if c.v.Council == nil || c.v.Council.Clue != d.Readings[side] {
			c.fail("missing bearing")
		}
		cmd := "reply:" + c.v.Council.Replies[1-side].ID
		c.turn(cmd)
		if n == 0 {
			trialCheckpoint(p, dir)
			c.tick(cmd)
			if c.v.ShoalSights == nil || c.v.ShoalSights.Checked != 1<<side {
				c.fail("lost sight")
			}
			save("one")
			if !p.continuous && c.v.Party[0].HP < c.v.Party[0].MaxHP {
				c.t.Logf("Rest at the bunk between glasses with %d/%d HP", c.v.Party[0].HP, c.v.Party[0].MaxHP)
				p.islandBunk("shoal_bunk")
			}
		} else if c.v.ShoalSights != nil || c.f.Marks[lightPending] != 0 {
			c.fail("sight still pending")
		}
		if c.f.progress(q) != 3 {
			c.fail("sight bypassed return to steps")
		}
	}
	c.t.Logf("Crosswalk lens=%d first=%d %.1fs", lens+1, first, c.f.Elapsed-start)
}

func TestLightSightLegacy(t *testing.T) {
	dir := trialBandDir(t)
	for _, old := range []int{2, 3, 4} {
		t.Run(fmt.Sprint(old), func(t *testing.T) {
			f := fresh(t)
			f.openSchool()
			f.awardXP(f.rules.Levels[14] - f.Progress.XP)
			c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
			p := &pilgrimage{campaign: c, path: filepath.Join(t.TempDir(), "sights.json"), trialDir: dir}
			trialCheckpoint(p, dir)
			f = c.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			j := f.secondToll.shoals.Jobs[15]
			q := j.Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.questItem(lightLens, 2)
			f.questItem(q.Event, old)
			f.warpInFormation(f.place(j.Steps[2].Site).point)
			trialCheckpoint(p, dir)
			if old == 2 {
				pierChoice(c, j.Steps[2].Site, ":2:0:0")
				pilotSight(p, dir, 1)
			}
			if old < 4 {
				mintGuide(p, q.ID, j.Steps[3].Site, true)
				pierChoice(c, j.Steps[3].Site, ":3:0:0")
			}
			c.visit(q.NPC)
			xp := c.f.Progress.XP
			credit := c.f.roadCredit(q.ID)
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			if c.wipes != 0 || !c.f.done(q.ID) || c.f.Progress.XP-xp != q.XP-credit || c.v.ShoalSights != nil || c.f.Marks[lightLens] != 2 {
				c.fail("lost old handoff")
			}
		})
	}
}

func TestEarnedSightWedge(t *testing.T) {
	root := os.Getenv("KITHLANDS_WEDGE_REPLAY")
	if root == "" {
		t.Skip("requires earned winch turns from TestEarnedManualRig")
	}
	dir := trialBandDir(t)
	for first, size := range []string{"1", "3"} {
		for _, fit := range []string{"1", "0"} {
			t.Run(size+"-"+fit, func(t *testing.T) {
				t.Setenv("KITHLANDS_WEDGE", fit)
				p, _ := earnedDrillFrom(t, dir, filepath.Join(root, size+"-turn.json"), size)
				p.continuous = true
				if fit == "0" {
					t.Setenv("KITHLANDS_RIG_PROOF", "")
					t.Setenv("KITHLANDS_SIGHT_PROOF", "")
				}
				d := &p.f.secondToll.shoals
				pilotDockRig(p.campaign, d.Jobs[12].Steps[2].Site)
				for i := 0; i < d.Lightship.Tension; i++ {
					for _, k := range []int{1 - first, first} {
						pierChoice(p.campaign, d.Jobs[12].Steps[2].Site, fmt.Sprintf(":2:%d:%d", k, p.f.shoalToken()))
					}
				}
				p.visit(d.Jobs[12].Quest.NPC)
				p.claim(d.Jobs[12].Quest.ID)
				pilotLightshipEnd(p, dir, first, func() {})
				p.continuous = false
				trialCheckpoint(p, dir)
				if (p.f.Marks[wedgeSpent] == 1) != (fit == "1") || p.wipes != 0 || !p.f.done("shoal_light") {
					p.fail("missing intervention")
				}
			})
		}
	}
}

func TestSightWedge(t *testing.T) {
	f, err := testGame(t).newField(trialBandDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	d := &f.secondToll.shoals.Lightship.Sights
	s := f.shoalStep(13, 2)
	if len(s.Choices) != 3 || s.Line != d.wedge.Offer || len(f.secondToll.shoals.Jobs[13].Steps[2].Choices) != 1 {
		t.Fatal("missing offer or mutated base")
	}
	for i, id := range []string{westMastiff, eastSlinger} {
		guard := i + 1
		e := &foeState{}
		e.ID = id
		a := &storyStrike{Reach: 4, Recovery: 1}
		a.Name, a.Windup = "First strike", 2
		f.Marks = map[string]int{lightWedge: guard}
		f.Marks[lightPending], f.Marks[lightGuards] = 3, 3
		if f.sightStep().Site != d.Pegs[2*i+1] {
			t.Fatal("wrong approach", id)
		}
		f.Marks[lightGuards] = guard
		if f.catchSightWedge(e, a) {
			t.Fatal("jam after approaching from the other side", id)
		}
		f.Marks[lightGuards] = 3
		f.Marks[flashStage] = 1
		if f.catchSightWedge(e, a) {
			t.Fatal("jam during paired flash")
		}
		delete(f.Marks, flashStage)
		if !f.catchSightWedge(e, a) || e.Stun != 3 || f.catchSightWedge(e, a) || f.Marks[wedgeSpent] != 1 {
			t.Fatal("jam not single use", id)
		}
		delete(f.Marks, wedgeSpent)
	}
}

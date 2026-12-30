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
		c.visit(good)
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
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			if c.wipes != 0 || !c.f.done(q.ID) || c.f.Progress.XP-xp != q.XP || c.v.ShoalSights != nil || c.f.Marks[lightLens] != 2 {
				c.fail("lost old handoff")
			}
		})
	}
}

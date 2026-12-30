package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pilotSignal(c *campaign) {
	c.t.Helper()
	pierChoice(c, cartStart, ":divert:0")
	site := c.f.choirStep(4, 1).Site
	if site != []string{hoodEast, hoodWest}[c.f.shoalIndex(choirRoof)] {
		c.fail("loaded siding selected")
	}
	pierChoice(c, site, ":divert:ring")
	window := float64(c.f.Marks[cartUntil])/1000 - c.f.Elapsed
	want := c.f.secondToll.coal.Choir.Trolley.Signal.Seconds
	if c.f.Marks[pigletWire] == pigletCoil {
		want += c.f.secondToll.coal.Sounding.Leaf.Snare.Seconds
	}
	if window < float64(want)-1 || window > float64(want)+0.01 {
		c.fail(fmt.Sprintf("diversion received %.1fs, wanted %ds", window, want))
	}
	if _, ok := c.f.tollOption(c.f.place(cartStart)); !ok {
		c.fail("timed return cannot be clicked")
	}
	start := c.f.Elapsed
	c.visit(cartStart)
	if c.f.Marks[cartSignal] != 0 || c.f.Marks[cartUntil] != 0 || c.f.foe(cartThief) != nil {
		c.fail("missed the trolley")
	}
	c.t.Logf("Ringing key at %s, returned in %.1fs of %ds", site, c.f.Elapsed-start, c.f.signalSeconds())
}

func TestSlateSignal(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"timeout", "retreat", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			p := choirPilot(t, dir, false)
			c := p.campaign
			f := p.f
			f.awardXP(f.rules.Levels[18] - f.Progress.XP)
			f.rest(&f.Progress)
			j := f.secondToll.coal.Choir.Jobs[4]
			q := j.Quest
			f.questItem("done:"+q.After, 1)
			f.questItem("accepted:"+q.ID, 1)
			f.warpInFormation(f.place(j.Steps[0].Site).point)
			c.tick("")
			pierChoice(c, j.Steps[0].Site, ":0:1")
			if c.f.Marks[cartSignal] != cartChoose {
				c.fail("missing brake choice")
			}
			switch mode {
			case "legacy":
				delete(f.Marks, cartSignal)
				trialCheckpoint(p, dir)
			case "timeout":
				pierChoice(c, cartStart, ":divert:0")
				pierChoice(c, hoodWest, ":divert:ring")
				trialCheckpoint(p, dir)
				if c.f.Marks[cartSignal] != cartQuiet {
					c.fail("lost signal on reload")
				}
				for range 200 {
					if c.f.Marks[cartSignal] != cartQuiet {
						break
					}
					c.tick("")
				}
				if c.f.Marks[cartSignal] != cartRetry || c.f.Marks[cartUntil] != 0 || c.f.progress(q) != 1 {
					c.fail("signal never expired")
				}
			case "retreat":
				pierChoice(c, cartStart, ":divert:1")
				if c.f.foe(cartThief) == nil {
					c.fail("missing thief")
				}
				c.input(fieldCommand{Go: true, point: c.f.place(choirReturn).point})
				for range 170 {
					if c.f.Marks[cartSignal] != cartDefend {
						break
					}
					c.tick("")
				}
				if c.f.Marks[cartSignal] != cartChoose || c.f.foe(cartThief) != nil || c.kills != 0 || c.f.Marks[cartShoe] != 0 {
					c.fail("retreat left a live thief or brake")
				}
			}
			trialCheckpoint(p, dir)
			pilotSlate(p, dir, q, false)
			pierChoice(c, j.Steps[1].Site, ":1:0")
			if c.f.progress(q) != 2 || c.f.Marks[choirRoof] != 2 {
				c.fail("incorrect destination")
			}
		})
	}
}

func TestEarnedBrakeThief(t *testing.T) {
	root := os.Getenv("KITHLANDS_CHOIR_PRESSURE_DIR")
	if root == "" {
		t.Skip("requires earned 1-ready and 3-ready saves at the start of Oil for water")
	}
	dir := trialBandDir(t)
	for team, size := range []string{"1", "3"} {
		t.Run(size, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, size+"-ready.json"), "brake"+size)
			c := p.campaign
			jobs := c.f.secondToll.coal.Choir.Jobs
			for _, i := range []int{1, 2} {
				q := jobs[i].Quest
				if i == 2 {
					c.acceptQuest(q.ID)
				}
				for n := range jobs[i].Steps {
					s := c.f.choirStep(i, n)
					pierChoice(c, s.Site, fmt.Sprintf(":%d:%d", n, s.Correct))
					if c.f.progress(q) != n+1 {
						c.fail("unable to earn the ringing key")
					}
				}
				c.visit(q.NPC)
				c.claim(q.ID)
			}
			j := jobs[4]
			c.acceptQuest(j.Quest.ID)
			pierChoice(c, j.Steps[0].Site, fmt.Sprintf(":0:%d", team))
			c.visit(cartStart)
			save("choice")
			stock := c.f.count(c.f.secondToll.coal.Choir.Trolley.Shoe)
			kills := c.kills
			c.pressure = &partyPressure{}
			pierChoice(c, cartStart, ":divert:1")
			e := c.f.foe(cartThief)
			if e == nil || !e.Chasing {
				c.fail("missing brake thief")
			}
			for range 30 {
				if e.Cast != "" {
					break
				}
				c.tick("")
			}
			if e.Cast == "" {
				c.fail("unannounced attack")
			}
			save("sweep")
			trialCheckpoint(p, dir)
			if e = c.f.foe(cartThief); e == nil || !e.Chasing || e.Cast == "" {
				c.fail("lost thief on reload")
			}
			for range 350 {
				if c.kills > kills || c.wipes > 0 {
					break
				}
				c.haulTurn()
			}
			if c.kills != kills+1 || c.downs != 0 || c.f.Marks[cartShoe] != cartRecovered || c.f.Marks[cartSignal] != 0 {
				c.fail("failed to recover the shoe")
			}
			trialCheckpoint(p, dir)
			c.tick("reply:toll:" + cartStart + ":divert:1")
			if c.f.foe(cartThief) != nil || !c.f.wideShoe() {
				c.fail("repeated challenge")
			}
			pilotSlate(p, dir, j.Quest, false)
			pierChoice(c, j.Steps[1].Site, ":1:0")
			c.visit(j.Quest.NPC)
			c.claim(j.Quest.ID)
			trialCheckpoint(p, dir)
			if c.f.Marks[cartShoe] != 0 || c.f.Marks[choirRoof] != team+1 || c.f.count(c.f.secondToll.coal.Choir.Trolley.Shoe) != stock || c.f.done(jobs[3].Quest.ID) || c.f.PaidQuests[j.Quest.ID].XP != j.Quest.XP {
				c.fail("lost destination, ore, or Orr")
			}
		})
	}
}

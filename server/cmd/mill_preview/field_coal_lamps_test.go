package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func pilotLamps(p *pilgrimage, dir string, defend bool, save func(string)) {
	c := p.campaign
	gauge := c.f.secondToll.coal.Choir.Jobs[0].Steps[1].Site
	c.visit(gauge)
	if save == nil {
		save = func(stage string) {
			if dest := os.Getenv("KITHLANDS_LAMP_PROOF"); dest != "" && p.continuous {
				file := filepath.Join(dest, filepath.Base(c.t.Name())+"-"+stage+".json")
				if _, err := os.Lstat(file); !os.IsNotExist(err) {
					c.t.Fatal(file)
				}
				if err := c.f.save(file); err != nil {
					c.t.Fatal(err)
				}
			}
		}
	}
	save("choice")
	start, kills := c.f.Elapsed, c.kills
	if defend {
		verb := ":air:1"
		if p.continuous && os.Getenv("KITHLANDS_MATCHED_SURGE") == "prime" {
			verb = ":air:prime"
		}
		replyPier(c, gauge, verb)
		if c.f.Marks[lampPhase] != lampDefend {
			c.fail("missing inlet defense")
		}
		save("raker")
		for k := 0; k < 600 && c.f.Marks[lampPhase] == lampDefend; k++ {
			c.haulTurn()
		}
		if c.kills != kills+1 || c.f.Marks[lampCrew] != crewBelow {
			c.fail("whistle lost the crew")
		}
	} else {
		replyPier(c, gauge, ":air:0")
		for _, phase := range []int{lampFirst, lampSecond, lampReturn} {
			v := c.v.Lamps
			if v == nil || v.Phase != phase || v.Cue == "" || phase != lampFirst && (v.Seconds <= 0 || v.Duration <= 0) {
				c.fail(fmt.Sprintf("bad lamp prompt %+v", v))
			}
			save(fmt.Sprintf("plate-%d", phase))
			dest := c.f.place(gauge).point
			if phase != lampReturn {
				dest = [2]point{v.Blue, v.Red}[v.Plate-1]
			}
			c.input(fieldCommand{Go: true, point: dest})
			for k := 0; k < 100 && c.f.Marks[lampPhase] == phase; k++ {
				c.tick("")
			}
		}
		if c.kills != kills || c.f.Marks[lampCrew] != crewAbove {
			c.fail("bellows failed to open the grille")
		}
	}
	if c.f.Marks[lampPhase] != lampRetest || c.f.Marks[lampUntil] != 0 {
		c.fail("no retest")
	}
	c.t.Logf("Two cold lamps crew=%d %.1fs kills=%d", c.f.Marks[lampCrew], c.f.Elapsed-start, c.kills-kills)
	save("steady")
	trialCheckpoint(p, dir)
}

func TestEarnedColdLamps(t *testing.T) {
	source := os.Getenv("KITHLANDS_LAMP_REPLAY")
	if source == "" {
		t.Skip("set KITHLANDS_LAMP_REPLAY to an earned pre-Choir save")
	}
	dir := trialBandDir(t)
	for k, name := range []string{"cage", "whistle"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, source, name)
			c := p.campaign
			j := c.f.secondToll.coal.Choir.Jobs[0]
			q := j.Quest
			c.acceptQuest(q.ID)
			pierChoice(c, choirHoist, ":sink")
			pierChoice(c, j.Steps[0].Site, ":0:0")
			pilotLamps(p, dir, k == 1, save)
			pierChoice(c, j.Steps[1].Site, ":1:1")
			pierChoice(c, choirReturn, ":rise")
			c.visit(q.NPC)
			save("report")
			xp := c.f.Progress.XP
			c.claim(q.ID)
			trialCheckpoint(p, dir)
			if !c.f.done(q.ID) || c.f.Progress.XP-xp+c.f.roadCredit(q.ID) != q.XP || c.f.Marks[lampCrew] != k+1 || c.f.Marks[lampPhase] != 0 {
				c.fail("lost outcome after turn-in")
			}
		})
	}
}

func TestColdLamps(t *testing.T) {
	dir := trialBandDir(t)
	for _, mode := range []string{"legacy", "timeout", "timeout-party", "retreat", "blue-first", "red-first"} {
		t.Run(mode, func(t *testing.T) {
			p := choirPilot(t, dir, mode == "timeout-party")
			c := p.campaign
			d := c.f.secondToll.coal.Choir
			j := d.Jobs[0]
			q := j.Quest
			gauge := j.Steps[1].Site
			c.f.questItem("accepted:"+q.ID, 1)
			c.f.warpInFormation(c.f.place(j.Steps[0].Site).point)
			if mode == "timeout-party" {
				c.f.Marks[coalWater] = 1
			}
			if mode == "red-first" {
				c.f.Marks[coalWater] = 2
			}
			c.tick("")
			pierChoice(c, j.Steps[0].Site, ":0:0")
			if c.f.Marks[lampPhase] != lampChoice {
				c.fail("missing gauge choice")
			}
			crew := crewAbove
			switch mode {
			case "legacy":
				crew = 0
				delete(c.f.Marks, lampPhase)
				trialCheckpoint(p, dir)
			case "timeout", "timeout-party":
				pierChoice(c, gauge, ":air:0")
				pierChoice(c, gauge, ":air:stop")
				pierChoice(c, gauge, ":air:0")
				c.input(fieldCommand{Go: true, point: d.Lamps.Red})
				for range 35 {
					c.tick("")
				}
				if c.f.Marks[lampPhase] != lampFirst || c.f.Marks[lampUntil] != 0 {
					c.fail("pressure started on wrong plate")
				}
				c.input(fieldCommand{Go: true, point: d.Lamps.Blue})
				for k := 0; k < 70 && c.f.Marks[lampPhase] == lampFirst; k++ {
					c.tick("")
				}
				trialCheckpoint(p, dir)
				if c.v.Lamps == nil || c.v.Lamps.Phase != lampSecond || c.v.Lamps.Plate != 2 {
					c.fail("lost pressure after reload")
				}
				for range 100 {
					c.tick("")
				}
				if c.f.Marks[lampPhase] != lampChoice || c.f.Marks[lampUntil] != 0 || c.f.Marks[lampCrew] != 0 || c.f.progress(q) != 1 || c.v.Lamps == nil || c.v.Lamps.Cue != d.Lamps.Retry {
					c.fail("pressure failed to expire")
				}
				if mode == "timeout-party" {
					crew = crewBelow
				}
				pilotLamps(p, dir, crew == crewBelow, nil)
			case "retreat":
				pierChoice(c, gauge, ":air:1")
				if c.f.foe(inletCaller) == nil {
					c.fail("missing inlet attack")
				}
				c.input(fieldCommand{Go: true, point: c.f.place(choirReturn).point})
				for k := 0; k < 170 && c.f.Marks[lampPhase] == lampDefend; k++ {
					c.tick("")
				}
				if c.f.Marks[lampPhase] != lampChoice || c.f.foe(lampLeech) != nil || c.f.foe(inletCaller) != nil || c.kills != 0 || c.f.Marks[lampCrew] != 0 || c.v.Lamps == nil || c.v.Lamps.Cue != d.Lamps.Lost {
					c.fail("leech did not retreat")
				}
				trialCheckpoint(p, dir)
				pilotLamps(p, dir, false, nil)
			case "blue-first", "red-first":
				pierChoice(c, gauge, ":air:0")
				if c.f.rider != "" {
					c.fail("expected an unmounted trip")
				}
				for _, phase := range []int{lampFirst, lampSecond, lampReturn} {
					v := c.v.Lamps
					if v == nil || v.Phase != phase {
						c.fail("expected the next plate")
					}
					dest := c.f.place(gauge).point
					if phase != lampReturn {
						dest = [2]point{v.Blue, v.Red}[v.Plate-1]
						found := false
						for _, r := range c.v.Quests {
							if r.ID == q.ID && r.Beacon != nil && r.Beacon.point == dest {
								found = true
							}
						}
						if !found {
							c.fail("missing plate beacon")
						}
					}
					start := c.f.Elapsed
					for range 8 {
						c.tick("")
					}
					for k := 0; k < 100 && c.f.Marks[lampPhase] == phase; k++ {
						delta := dest.sub(c.f.anchor())
						cmd := fieldCommand{DX: 1}
						if delta.X < 0 {
							cmd.DX = -1
						}
						if delta.Z > 0.35 {
							cmd.DZ = 1
						}
						if delta.Z < -0.35 {
							cmd.DZ = -1
						}
						c.input(cmd)
					}
					if c.f.Marks[lampPhase] == phase || c.f.Marks[lampPhase] == lampChoice {
						c.fail("missed the plate on foot")
					}
					t.Logf("on foot phase=%d took %.1fs including 0.8s turn (timer=%ds)", phase, c.f.Elapsed-start, v.Duration)
				}
			}
			pierChoice(c, gauge, ":1:1")
			trialCheckpoint(p, dir)
			if c.f.progress(q) != 2 || c.f.Marks[lampCrew] != crew || c.v.Lamps != nil || c.f.foe(lampLeech) != nil {
				c.fail("lost crew outcome")
			}
			time, band := d.Seconds, d.Trolley.Band
			if crew == crewAbove {
				time += d.Lamps.Extra
			}
			if crew == crewBelow {
				band += d.Lamps.Brake
			}
			if c.f.chordSeconds() != time || c.f.brakeBand() != band {
				c.fail("wrong later advantage")
			}
		})
	}
}

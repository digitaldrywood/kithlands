package main

import (
	"os"
	"path/filepath"
	"testing"
)

func saveTiv(c *campaign, stage string) {
	if dir := os.Getenv("KITHLANDS_TIV_PROOF"); dir != "" {
		if err := c.f.writeSave(filepath.Join(dir, filepath.Base(c.t.Name())+"-"+stage+".json"), os.Link); err != nil {
			c.t.Fatal(err)
		}
	}
}

func pilotTiv(p *pilgrimage, site string) {
	c := p.campaign
	f := c.f
	saveTiv(c, "mast")
	item := f.secondToll.shoals.Canvas.Item
	before := f.count(item)
	replyPier(c, site, ":"+f.shoalAnswer(9, 0, 2, f.shoalStep(9, 0)))
	if f.Marks[lampRoad] != lampSaved {
		before--
	}
	if f.count(item) != before || f.Marks[tidePilotKey] != pilotLaunched {
		c.fail("no rescue")
	}
	if f.Progress.Size == 1 && c.v.Party[0].HP < c.v.Party[0].MaxHP && f.spareBait() {
		c.packedBreak(f.Leader, item)
	}
	if f.Progress.Size == 1 && f.Mana[f.Leader] < 70 && f.count("water") > 0 {
		c.packedBreak(f.Leader, "water")
	}
	c.input(fieldCommand{Go: true, point: f.place(shoalCoast).point})
	for k := 0; k < 220 && !c.v.Combat && len(f.path) > 0; k++ {
		c.tick("")
	}
	if !c.v.Combat || f.Marks[canvasWatch] != 3 {
		c.fail("no pursuit")
	}
	pilotTivFight(c)
}

func pilotTivFight(c *campaign) {
	f := c.f
	saveTiv(c, "fight")
	before, xp, gold, wipes := f.Elapsed, f.Progress.XP, f.Gold, c.wipes
	for k := 0; k < 680 && c.v.Combat && c.wipes == wipes; k++ {
		if f.Progress.Size == 1 && os.Getenv("KITHLANDS_TIV_GUARD") == "" {
			if exit := c.v.Party[0].DodgeExit; exit != nil {
				if len(f.path) == 0 {
					c.input(fieldCommand{Go: true, point: *exit})
				} else {
					c.tick("")
				}
				continue
			}
		}
		if f.Marks[tidePilotKey] == pilotLaunched {
			m := f.readyManeuver()
			if f.pilotWindow(m) {
				saveTiv(c, "opening")
				c.input(fieldCommand{Action: m.ID})
				if f.Marks[tidePilotKey] != pilotCovered && f.Marks[tidePilotKey] != pilotLanded {
					c.fail("missed maneuver")
				}
				saveTiv(c, "covered")
				continue
			}
			if m.class == "flame" {
				c.tick("")
				continue
			}
			if m.class == "cleave" && m.Reason == "" && !f.guarded(f.Leader) && c.v.Skills[1].Reason == "" {
				c.input(fieldCommand{Action: "guard"})
				continue
			}
		}
		c.fight()
	}
	c.t.Logf("Tiv %.1fs hero %s outcome %d min HP %d%% downs %d", f.Elapsed-before, f.hero(f.Lineup[f.Leader]).ClassID, f.Marks[tidePilotKey], c.low, c.downs)
	if c.v.Combat || c.wipes != wipes || f.Marks[tidePilotKey] != pilotLanded || f.Marks[canvasWon] != 0 || f.Gold != gold || f.Progress.XP != xp {
		c.fail("lost Tiv or earned paid kill")
	}
	saveTiv(c, "safe")
}

func TestTivWindows(t *testing.T) {
	dir := trialBandDir(t)
	g := trialGame20(t)
	seen := map[string]bool{}
	for _, h := range fresh(t).heroes {
		for _, class := range h.Paths {
			if seen[class] {
				continue
			}
			seen[class] = true
			t.Run(class, func(t *testing.T) {
				f, err := g.newField(dir, "")
				if err != nil {
					t.Fatal(err)
				}
				pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + class})
				f.storyDefeat()
				f.awardXP(f.rules.Levels[17] - f.Progress.XP)
				f.rest(&f.Progress)
				d := f.secondToll.shoals
				for _, j := range d.Jobs[:9] {
					f.questItem("done:"+j.Quest.ID, 1)
				}
				j := d.Jobs[9]
				f.questItem("accepted:"+j.Quest.ID, 1)
				mast := f.place(j.Steps[0].Site)
				f.warpInFormation(mast.point)
				f.setCount(d.Canvas.Item, 1)
				f.shoalReply(mast.ID, "0:2:0")
				if f.Marks[tidePilotKey] != pilotLaunched || f.count(d.Canvas.Item) != 0 {
					t.Fatal("no rescue", f.heroLevel(h.ID), f.shoalStep(9, 0))
				}
				f.warpInFormation(f.place(shoalCoast).point)
				f.chaseFlag()
				e := f.foe(canvasTorch)
				if e == nil {
					t.Fatal("no firebrand")
				}
				e.point = f.anchor()
				e.HP = e.MaxHP / 3
				f.Progress.HP[0] -= 10
				switch class {
				case "ward", "barrier", "anchor":
					if f.pilotWindow(f.readyManeuver()) {
						t.Fatal("accepted before the cast")
					}
					f.markCast(e, "Flare", 2, 3, e.point)
				case "chain":
					e.X -= 7
				case "frost":
					e.Bind = 2
				case "cleave":
					f.Shield = 1
				}
				m := f.readyManeuver()
				if !f.pilotWindow(m) {
					t.Fatal("missed opening", m.Reason, f.Target, f.anchor(), e.point)
				}
				frame := f.frame(false)
				if got := frame.Skills[len(frame.Skills)-1]; got.ID != m.ID || got.Approach != d.Canvas.Trainee.Badge {
					t.Fatal("no action cue", got.ID, got.Approach)
				}
				if liveBlast(e) {
					warned := false
					for _, enemy := range frame.Enemies {
						if enemy.ID == e.ID && enemy.Remaining > 0 && enemy.DrillHint == "" {
							warned = true
						}
					}
					if !warned {
						t.Fatal("cast warning hidden")
					}
				}
				f.cast(m.ID)
				if f.Marks[tidePilotKey] != pilotCovered {
					t.Fatal("missed skill")
				}
				f.takeCanvas(1)
				f.takeCanvas(2)
				if f.Marks[tidePilotKey] != pilotLanded || f.Marks[canvasWon] != 0 {
					t.Fatal("mixed rewards")
				}
			})
		}
	}
	if len(seen) != 12 {
		t.Fatal(seen)
	}
}

func TestEarnedTiv(t *testing.T) {
	root := os.Getenv("KITHLANDS_TIV_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_TIV_REPLAY to the matched Auto crew's ferry captures")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"handoff", "default", "covered"} {
		t.Run(mode, func(t *testing.T) {
			start := "fight"
			if mode == "covered" {
				start = mode
			}
			p, _ := earnedDrillFrom(t, dir, filepath.Join(root, "auto-"+start+".json"), mode)
			c, f := p.campaign, p.f
			if !c.v.Combat || f.Marks[canvasWatch] == 0 {
				t.Fatal("lost pursuit at reload", f.Marks[tidePilotKey])
			}
			if mode == "handoff" {
				lead := 1
				c.input(fieldCommand{Leader: &lead})
				if f.Leader != lead {
					c.fail("no handoff")
				}
				pilotTivFight(c)
				return
			}
			for k := 0; k < 680 && c.v.Combat; k++ {
				c.fight()
			}
			want := pilotMissed
			if mode == "covered" {
				want = pilotLanded
			}
			if c.v.Combat || c.wipes != 0 || f.Marks[tidePilotKey] != want || f.Marks[canvasWon] != 0 {
				t.Fatal("wrong rescue", f.Marks[tidePilotKey], c.wipes)
			}
			pierChoice(c, shoalCoast, ":1:0:0")
			if f.Marks[provingRun] != provingOut {
				c.fail("ferry unavailable")
			}
		})
	}
}

func TestTivSolo(t *testing.T) {
	path := os.Getenv("KITHLANDS_TIV_MAST")
	if path == "" {
		t.Skip("earned solo before mast")
	}
	for _, mode := range []string{"evade", "guard"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "guard" {
				t.Setenv("KITHLANDS_TIV_GUARD", "1")
			}
			p, _ := earnedDrillWithGame(t, trialGame20(t), trialBandDir(t), path, mode)
			p.provisioned = true
			site := p.f.secondToll.shoals.Jobs[9].Steps[0].Site
			p.visit(site)
			pilotTiv(p, site)
		})
	}
}

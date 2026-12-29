package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEarnedPump(t *testing.T) {
	path := os.Getenv("KITHLANDS_PUMP_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_PUMP_REPLAY to the earned Lightship return")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, path, name)
			if !p.f.done(diveFinal) || p.f.done(shelfWatch) || p.v.Level != 20 {
				t.Fatal("expected a Lightship return")
			}
			p.continuous = true
			started := p.f.Elapsed
			p.route("salt_out")
			pilotShelf(p, dir, side)
			pierChoice(p.campaign, shelfSail, ":cross")
			p.visit("shelf_inn")
			if side == 0 {
				p.turn("class:rook:ward")
				p.turn("class:mira:cleave")
				p.turn("swap:alden")
			}
			if p.f.Progress.Size != 1+side*2 {
				p.fail("incorrect pump crew")
			}
			pilotPump(p, dir, side, save)
			t.Logf("Lightship to filled bottle %.1fs", p.f.Elapsed-started)
		})
	}
}

func pilotPump(p *pilgrimage, dir string, side int, save func(string)) {
	c := p.campaign
	d := c.f.secondToll.shelf.Pump
	q := d.Quest
	start, kills, wipes := c.f.Elapsed, c.kills, c.wipes
	c.acceptQuest(q.ID)
	save("start")
	for n := 0; n < q.Goal; n++ {
		s := c.f.pumpStep(n)
		mintGuide(p, q.ID, s.Site, true)
		press := func(k int) { pierChoice(c, s.Site, fmt.Sprintf(":pump:%d:%d", n, k)) }
		switch n {
		case 1:
			press(1 - s.Correct)
			if c.f.progress(q) != n || c.f.Progress.Message != s.Retry {
				c.fail("salt leak overlooked")
			}
			press(s.Correct)
		case 2:
			c.visit(s.Site)
			save("intake")
			a, b := d.Materials[0], d.Materials[1]
			x, y := c.f.count(a), c.f.count(b)
			if side == 0 {
				press(1)
				if c.f.count(a) != x-1 || c.f.count(b) != y-1 || c.f.foe(pumpGuard) != nil {
					c.fail("wrong pump cost")
				}
			} else {
				press(0)
				fight := c.f.Elapsed
				save("fight")
				wash := false
				for i := 0; i < 200 && c.f.Marks[pumpAlarm] != 0 && c.wipes == wipes; i++ {
					if e := c.f.foe(pumpGuard); e != nil && !wash && e.Cast == c.f.bracedTraps[pumpGuard].FollowUp.Name {
						wash = true
						save("wash")
					}
					if c.v.Combat {
						c.haulTurn()
					} else {
						c.tick("")
					}
				}
				c.t.Logf("shellback %.1fs wash %t", c.f.Elapsed-fight, wash)
				if c.f.count(a) != x || c.f.count(b) != y || c.f.foe(pumpGuard) != nil || c.kills-kills != 1 {
					c.fail("shellback survived or charged")
				}
			}
		case 3:
			c.visit(s.Site)
			save("choice")
			press(side)
		default:
			press(s.Correct)
		}
		if c.f.progress(q) != n+1 || c.v.ShelfPump != 0 || c.wipes != wipes {
			c.fail(fmt.Sprintf("pump step %d", n))
		}
		trialCheckpoint(p, dir)
	}
	c.visit(q.NPC)
	gold, xp := c.f.Gold, c.f.Progress.XP
	c.claim(q.ID)
	if c.v.ShelfPump != 1+side || c.f.Progress.XP != xp || c.f.Gold != gold || c.kills-kills != side {
		c.fail("extra pump reward")
	}
	site := d.Branches[side].Site
	if c.f.pierCard(c.f.place(d.Branches[1-side].Site)) != nil {
		c.fail("two pumps opened")
	}
	c.visit(site)
	save("open")
	water := c.f.count(d.Water.ID)
	cmd := "reply:" + c.v.Council.Replies[0].ID
	c.turn(cmd)
	c.visit(site)
	c.tick(cmd)
	if c.f.count(d.Water.ID) != water+1 || c.f.Gold != gold-d.Water.Price {
		c.fail("incorrect water purchase or stale quote accepted")
	}
	save("filled")
	c.t.Logf("pump party %d %.1fs kills %d wipes %d water %d to %d", c.f.Progress.Size, c.f.Elapsed-start, c.kills-kills, c.wipes-wipes, water, c.f.count(d.Water.ID))
	p.continuous = false
	trialCheckpoint(p, dir)
	if c.v.ShelfPump != side+1 || c.f.count(d.Water.ID) != water+1 || c.f.Gold != gold-d.Water.Price {
		c.fail("pump purchase lost on reload")
	}
}

func TestShelfPumpRecovery(t *testing.T) {
	dir := trialBandDir(t)
	f := fresh(t)
	f.openSchool()
	if f.place(shelfPrefix+"valve").ID != "" {
		t.Fatal("early pump")
	}
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	c := &campaign{t: t, f: f, walkQuests: true, dodgeWarnings: true, low: 100}
	p := &pilgrimage{campaign: c, path: t.TempDir() + "/pump.json", trialDir: dir}
	trialCheckpoint(p, dir)
	f = c.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	d := f.secondToll.shelf.Pump
	q := d.Quest
	f.questItem("done:"+shelfWatch, 1)
	f.questItem("accepted:"+q.ID, 1)
	f.questItem(q.Event, 2)
	f.warpInFormation(f.place(d.Intake.Site).point)
	a, b := d.Materials[0], d.Materials[1]
	f.setCount(a, 1)
	f.setCount(b, 0)
	trialCheckpoint(p, dir)
	c.visit(d.Intake.Site)
	c.tick("reply:toll:" + d.Intake.Site + ":pump:2:1")
	if c.f.count(a) != 1 || c.f.progress(q) != 2 || c.f.foe(pumpGuard) != nil {
		c.fail("bypass took partial materials")
	}
	pierChoice(c, d.Intake.Site, ":pump:2:0")
	trialCheckpoint(p, dir)
	if c.f.foe(pumpGuard) == nil || c.f.progress(q) != 2 {
		c.fail("guard missing on reload")
	}
	c.tick("retreat")
	for i := 0; i < 24 && c.f.Marks[pumpAlarm] != 0; i++ {
		c.tick("")
	}
	if c.f.foe(pumpGuard) != nil || c.f.progress(q) != 2 || c.f.Marks[pumpAlarm] != 0 {
		c.fail("guard not held on recall")
	}
	c.f.warpInFormation(c.f.place(d.Intake.Site).point)
	trialCheckpoint(p, dir)
	pierChoice(c, d.Intake.Site, ":pump:2:0")
	c.f.graveyards = true
	if !c.f.fall() || c.f.Marks[pumpAlarm] != 0 || c.f.progress(q) != 2 {
		c.fail("wipe lost valve")
	}
	pulse(c.f, fieldCommand{Action: "recovery:release"})
	pulse(c.f, fieldCommand{Action: "recovery:walk"})
	waitFor(t, c.f, c.f.canReclaim)
	c.v = pulse(c.f, fieldCommand{Action: "recovery:reclaim"})
	c.f.give(b, 1)
	trialCheckpoint(p, dir)
	pierChoice(c, d.Intake.Site, ":pump:2:1")
	if c.f.progress(q) != 3 || c.f.foe(pumpGuard) != nil || c.f.count(a) != 0 || c.f.count(b) != 0 {
		c.fail("failed to bypass after recovery")
	}
	pierChoice(c, d.Junction.Site, ":pump:3:0")
	pierChoice(c, d.Branches[0].Site, ":pump:4:0")
	c.visit(q.NPC)
	c.claim(q.ID)
	c.f.Gold = 0
	before := c.f.count(d.Water.ID)
	pierChoice(c, d.Branches[0].Site, fmt.Sprintf(":pump:buy:%s:%d:0", d.Water.ID, d.Water.Price))
	if c.f.Gold != 0 || c.f.count(d.Water.ID) != before {
		c.fail("pump let an empty wallet buy water")
	}

}

func TestShelfPumpPressure(t *testing.T) {
	input := os.Getenv("KITHLANDS_PUMP_INTAKES")
	if input == "" {
		t.Skip("set KITHLANDS_PUMP_INTAKES to earned solo and trio valve saves")
	}
	dir := trialBandDir(t)
	for _, crew := range []string{"solo", "trio"} {
		for _, plan := range []string{"counter", "step", "stay"} {
			t.Run(crew+"-"+plan, func(t *testing.T) {
				p, save := earnedDrillFrom(t, dir, filepath.Join(input, crew+"-intake.json"), crew+"-"+plan)
				c := p.campaign
				q := c.f.secondToll.shelf.Pump.Quest
				if c.f.progress(q) != 2 || c.f.Marks[pumpAlarm] != 0 {
					t.Fatal("expected the intake decision")
				}
				start := c.f.Elapsed
				pierChoice(c, c.f.pumpStep(2).Site, ":pump:2:0")
				low := c.f.Progress.HP
				triggered := false
				for i := 0; i < 300 && c.f.Marks[pumpAlarm] != 0 && c.wipes == 0; i++ {
					if e := c.f.foe(pumpGuard); e != nil && !triggered && e.Cast == c.f.bracedTraps[pumpGuard].FollowUp.Name {
						triggered = true
						save("wash")
					}
					for k, hp := range c.f.Progress.HP {
						low[k] = min(low[k], hp)
					}
					switch {
					case !c.v.Combat || plan == "stay":
						c.tick("")
					case plan == "step":
						c.fight()
					default:
						c.haulTurn()
					}
				}
				t.Logf("%s %s %.1fs wash=%t lowest=%v wipes=%d", crew, plan, c.f.Elapsed-start, triggered, low, c.wipes)
				if triggered != (crew == "trio" || plan == "stay") {
					c.fail("wrong wash trigger")
				}
				if plan != "stay" && (c.f.progress(q) != 3 || c.wipes != 0) {
					c.fail("failed counter")
				}
			})
		}
	}
}

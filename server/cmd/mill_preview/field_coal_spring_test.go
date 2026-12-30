package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestEarnedSpringWatch(t *testing.T) {
	source := os.Getenv("KITHLANDS_SPRING_ROOF")
	if source == "" {
		t.Skip("requires a paid roof and level 20 Mira")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"trio", "solo"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillWithGame(t, trialGame20(t), dir, source, mode)
			c := p.campaign
			if !c.f.done("coal_roof") || c.f.heroLevel("mira") != 20 {
				t.Fatal("requires trained crew after the slate run")
			}
			if mode == "solo" {
				recallDrillPilot(c)
				c.turn("class:rook:oath")
				c.turn("class:alden:spring")
				c.turn("swap:mira")
				if c.f.Progress.Size != 1 || c.f.Lineup[0] != "mira" {
					t.Fatal("could not assemble solo", c.f.Lineup)
				}
				p.route("roads", "brine_down", "rowan_down", "clinker_down", "sun_road", "salt_out")
				pierChoice(c, coalTram, ":out")
			}
			if !c.f.inChoir(c.f.anchor()) {
				pierChoice(c, choirHoist, ":sink")
			}
			c.visit("choir_pell")
			save("offer")
			start := c.f.Elapsed
			t.Log("crew", c.f.Lineup, c.f.hero("mira").ClassID, c.f.Leader)
			c.acceptQuest(springShift)
			if mode == "trio" {
				row := mintGuideEntry(t, c.v, springShift)
				if c.f.Leader == healer || !strings.Contains(row.Objective, "Mira") || c.v.LessonActor != nil {
					t.Fatal("missing handoff", row.Objective)
				}
				save("handoff")
				i := c.f.roleIndex(healer)
				c.input(fieldCommand{Leader: &i})
			}
			trialCheckpoint(p, dir)
			steps := 4
			if mode == "trio" {
				steps = 2
			}
			for n := 0; n < steps; n++ {
				row := mintGuideEntry(t, c.v, springShift)
				if row.Beacon == nil || row.Ready || c.v.Pinned != springShift {
					t.Fatal("lost assignment", row.Action, row.Objective, c.v.Pinned)
				}
				c.input(fieldCommand{Go: true, point: row.Beacon.point})
				for range 130 {
					if len(c.f.path) == 0 && c.f.Cooldowns["mend"] <= 0 {
						break
					}
					c.tick("")
				}
				if a := c.v.LessonActor; a == nil || !a.CanTend {
					t.Fatalf("unreachable step %d: %+v at %v, %s", n, a, c.f.anchor(), c.v.Message)
				}
				b := c.v.LessonPartner
				if (b != nil) != (mode == "trio") || (b != nil && (b.Role == c.v.LessonActor.Role || b.point == c.v.LessonActor.point || !b.CanTend)) {
					t.Fatal("partner", b)
				}
				save(fmt.Sprintf("cast%d", n))
				mana := c.f.Mana[c.f.Leader]
				c.tick("mend")
				if c.f.Mana[c.f.Leader] >= mana {
					t.Fatal("no charge", c.v.Message)
				}
				for range 25 {
					if c.f.Casting.Remaining <= 0 {
						break
					}
					c.tick("")
				}
				t.Logf("heal %d %.1fs %.1f mana at %.1f/%.1f %s", n, c.f.Elapsed-start, c.f.Mana[c.f.Leader], c.f.anchor().X, c.f.anchor().Z, c.v.Message)
				if n == 0 {
					trialCheckpoint(p, dir)
				}
			}
			q := mintGuideEntry(t, c.v, springShift)
			if !q.Ready || q.Action != "use:choir_pell" || c.v.LessonActor != nil {
				t.Fatal("no return to Pell", q.Action, q.Objective)
			}
			c.visit("choir_pell")
			save("ready")
			stock := c.f.secondToll.coal.Choir.Spring.Stock
			before := c.f.count(stock)
			c.claim(springShift)
			trialCheckpoint(p, dir)
			if !c.f.done(springShift) || c.f.count(stock) != before+2 {
				t.Fatal("no crew stock")
			}
			save("paid")
			t.Logf("Springkeepers %.1fs from offer", c.f.Elapsed-start)
		})
	}
}

func TestSpringWatch(t *testing.T) {
	f := choirPilot(t, trialBandDir(t), true).f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	if len(f.springWatchBook(nil)) != 0 {
		t.Fatal("offer before slate run")
	}
	f.questItem("done:coal_roof", 1)
	if len(f.springWatchBook(nil)) != 1 {
		t.Fatal("missing offer", f.Lineup, f.heroLevel("mira"))
	}
	f.questItem("accepted:"+springShift, 1)
	d := &f.secondToll.coal.Choir.Spring
	f.warpInFormation(f.springSpot().point)
	f.castMend(20, false)
	if f.springIndex() != 0 || f.springWorker() != nil {
		t.Fatal("handoff skipped")
	}
	f.Leader = f.roleIndex(healer)
	f.castMend(20, true)
	if f.springIndex() != 0 {
		t.Fatal("Auto completed lesson")
	}
	f.warpInFormation(d.Patients[0].point)
	f.castMend(20, false)
	if a := f.springWorker(); a == nil || a.CanTend || a.Hint != f.Progress.Message || f.springIndex() != 0 {
		t.Fatal("single coverage", a, f.Progress.Message)
	}
	f.warpInFormation(f.springSpot().point)
	f.castMend(20, false)
	if f.springIndex() != 2 {
		t.Fatal("missed pair", f.Progress.Message)
	}
	f.warpInFormation(f.springSpot().point)
	f.tickCooldowns(d.Window + 1)
	f.castMend(20, false)
	if f.springIndex() != 0 || f.springWatchBook(nil)[0].Objective != d.Again || f.Progress.Message != d.Last || f.progress(d.Quest) != 0 {
		t.Fatal("missed vent", f.Progress.Message)
	}
	for range 2 {
		f.warpInFormation(f.springSpot().point)
		f.castMend(20, false)
	}
	if f.progress(d.Quest) != 1 || f.springWorker() != nil {
		t.Fatal("retry", f.Progress.Message)
	}
}

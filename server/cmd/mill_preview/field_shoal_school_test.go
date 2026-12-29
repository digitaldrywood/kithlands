package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSchoolRush(t *testing.T) {
	dir := trialBandDir(t)
	for _, response := range []string{"one", "cover", "open", "ignore", "evade", "interrupt"} {
		t.Run(response, func(t *testing.T) {
			g := testGame(t)
			f, err := g.newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.openSchool()
			f.unlock("rook")
			f.unlock("mira")
			i, e := f.liveFoe(stingingFry)
			if e == nil {
				t.Fatal("no fry")
			}
			f.awardXP(f.rules.Levels[e.Level-1])
			f.rest(&f.Progress)
			f.warpInFormation(e.add(point{X: -2}))
			f.Target = e.ID
			f.advanceFoe(i, .05)
			f.advanceFoe(i, .2)
			trap := f.currentPatrol(i).Trap
			if e.Cast != trap.Opener.Name {
				t.Fatal("no sting", e.fieldCast)
			}
			e.HP = e.MaxHP / 2
			e.Threat = [3]float64{100, 2, 1}
			if response == "one" {
				e.Threat = [3]float64{100}
			}
			rear := e.add(point{X: -7})
			f.Members = [3]point{e.add(point{Z: 4}), e.add(point{X: 2, Z: 4}), rear}
			before := f.Progress.HP
			f.advanceFoe(i, e.Remaining+.01)
			if response == "one" {
				if e.Stun <= 0 || e.BraceSpent || f.Progress.HP != before {
					t.Fatal("clean dodge lost", e.fieldCast)
				}
				return
			}
			if e.Cast != trap.FollowUp.Name || !e.BraceSpent || e.Marked != 1<<healer || rear != (point{e.AOEX, e.AOEZ}) {
				t.Fatal("missing rear warning", e.fieldCast, e.Marked)
			}
			switch response {
			case "cover", "open":
				if response == "cover" {
					path := filepath.Join(t.TempDir(), "rush.json")
					if err := f.save(path); err != nil {
						t.Fatal(err)
					}
					f, err = g.newField(dir, path)
					if err != nil {
						t.Fatal(err)
					}
					i, e = f.liveFoe(stingingFry)
					if e == nil || e.Cast != trap.FollowUp.Name || !e.BraceSpent || e.Marked != 1<<healer {
						t.Fatal("lost warning on reload")
					}
					f.Shield = 4
				}
				f.Members[tank] = rear.add(point{X: 1})
			case "evade":
				f.Members[healer] = e.point
			case "interrupt":
				f.stopCast(e)
			}
			danger := f.impactWindow(healer, 0, 4, nil, f.Shield).total
			if (danger > 0) != (response == "open" || response == "ignore") {
				t.Fatal("incorrect projected damage", danger)
			}
			f.advanceFoe(i, e.Remaining+.01)
			if response == "open" || response == "ignore" {
				if f.Progress.HP[healer] >= before[healer] || f.afterWound(healer, 100) >= 100 || (f.Progress.HP[tank] < before[tank]) != (response == "open") {
					t.Fatal("unexpected impact", before, f.Progress.HP)
				}
			} else if f.Progress.HP != before || response == "cover" && f.Progress.Message != f.secondToll.shoals.Lightship.School.Shielded {
				t.Fatal("failed response", f.Progress.HP, f.Progress.Message)
			}
			if e.Cast == trap.FollowUp.Name || !e.BraceSpent {
				t.Fatal("rush repeated")
			}
		})
	}
}

func TestSoloSchoolPassage(t *testing.T) {
	src := os.Getenv("KITHLANDS_MATCHED_SOLO")
	if src == "" {
		t.Skip("requires an earned trial Mint solo")
	}
	dir := trialBandDir(t)
	p := soloMintRoad(t, src, dir)
	p.continuous, p.skipBunks = true, true
	p.pressure = &partyPressure{}
	pilotShoals(p, dir, 1)
	c := p.campaign
	pierChoice(c, lightFerry, ":cross")
	q := c.f.secondToll.shoals.Jobs[11].Quest
	c.acceptQuest(q.ID)
	answer := func(n, k int) { s := c.f.shoalStep(11, n); pierChoice(c, s.Site, ":"+c.f.shoalAnswer(11, n, k, s)) }
	answer(0, 1)
	answer(1, c.f.shoalStep(11, 1).Correct)
	answer(2, c.f.shoalStep(11, 2).Correct)
	answer(2, 0)
	c.visit(q.NPC)
	c.claim(q.ID)
	if _, e := c.f.liveFoe(stingingFry); e != nil || c.wipes != 0 || !c.f.done(q.ID) || c.f.Marks[unloadAid] != 2 {
		t.Fatal("missing patients or east cleat favor", c.f.Marks[unloadAid])
	}
}

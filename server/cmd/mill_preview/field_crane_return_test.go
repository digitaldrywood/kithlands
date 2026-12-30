package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEarnedCraneReturn(t *testing.T) {
	root := os.Getenv("KITHLANDS_CRANE_RETURN")
	if root == "" {
		t.Skip("needs earned solo and auto crane offers")
	}
	dir := trialBandDir(t)
	for i, mode := range []string{"solo", "auto"} {
		for side, rescued := range []string{"Delva", "Sebb"} {
			t.Run(mode+"-"+rescued, func(t *testing.T) {
				p := trialMintRoad(t, filepath.Join(root, mode+"-offer.json"), dir, 1+2*i)
				f := p.f
				if out := os.Getenv("KITHLANDS_DRILL_SAVES"); out != "" {
					name := filepath.Join(out, mode+"-"+rescued)
					if err := os.Mkdir(name, 0700); err != nil {
						t.Fatal(err)
					}
					t.Setenv("KITHLANDS_SIGHT_PROOF", name)
					t.Setenv("KITHLANDS_CRANE_SAVES", name)
				}
				p.continuous = true
				p.pressure = &partyPressure{}
				if i == 1 {
					p.fittings = roadFittings(true)
				}
				q := f.secondToll.shoals.Jobs[11].Quest
				s := f.shoalStep(11, 2)
				if !f.near(f.craneHouse()) || f.progress(q) != 2 || !strings.Contains(s.Line, rescued) {
					t.Fatal("expected crane offer", s.Line)
				}
				start := f.Elapsed
				pierChoice(p.campaign, s.Site, ":"+f.shoalAnswer(11, 2, side, s))
				for n := 0; n < 650 && p.v.Combat && p.wipes == 0; n++ {
					p.fight()
				}
				if f.Marks[craneOutcome] != side+1 || f.Marks[craneAttack] != 0 || p.wipes != 0 {
					p.fail("lost passenger")
				}
				p.visit(q.NPC)
				p.claim(q.ID)
				p.visit("shoal_bunk")
				t.Setenv("KITHLANDS_CRANE_COUNTER", "1")
				pilotLightshipEnd(p, dir, 0, func() { t.Log("Declined Captain Haul") })
				saveCrane(p.campaign, "home")
				if f != p.f || f.Marks[craneLine] != side+1 || !f.craneLanding() || p.wipes != 0 {
					p.fail("missed intervention")
				}
				t.Logf("Returned %s with %s in %.1fs, fights %d, low %d%%, downs %d", f.Founder, rescued, f.Elapsed-start, p.encounters, p.low, p.downs)
				p.continuous = false
				p.checkpoint("home")
				f = p.f
				before := f.Gold
				item := f.secondToll.shoals.Crane.Gifts[side]
				stock := f.count(item)
				card := f.pierCard(f.place(lightFerry))
				if card == nil || !strings.Contains(card.Clue, rescued) {
					t.Fatal("no homecoming")
				}
				pierChoice(p.campaign, lightFerry, ":crane")
				p.checkpoint("served")
				f = p.f
				f.shoalReply(lightFerry, "crane")
				if f.count(item) != stock+1 || f.Gold != before || f.Marks[craneServed] != 1 || f.craneGift(f.secondToll.shoals.Lightship.fishing) != 0 {
					t.Fatal("share consumed twice or missing")
				}
			})
		}
	}
}

func pilotCraneGuard(c *campaign, side int) {
	id := [...]string{westMastiff, eastSlinger}[side]
	name := [...]string{"Delva", "Sebb"}[side]
	original := c.f.Leader
	if len(c.v.Party) > 1 {
		rook := 1
		c.input(fieldCommand{Leader: &rook})
	}
	step := c.f.sightStep()
	c.input(fieldCommand{Go: true, point: c.f.place(step.Site).point})
	noticed := false
	for n := 0; n < 200 && c.f.Marks[craneLine] == 0 && c.wipes == 0; n++ {
		moved := false
		for _, e := range c.v.Enemies {
			if e.ID == id && !noticed && strings.Contains(e.CastWarning, name) {
				noticed = true
				saveCrane(c, "warning")
				c.t.Logf("catch %s at %v", e.CastWarning, e.point)
				if side == 0 && len(c.v.Party) > 1 {
					tank := c.f.roleIndex(tank)
					c.t.Logf("Passing control from %d to %d while %d has aggro", c.f.Leader, tank, c.f.threatTarget(c.f.foe(e.ID), 0))
					c.input(fieldCommand{Leader: &tank})
					c.turn("engage:" + id)
					for k := 0; k < 16 && c.f.Marks[craneLine] == 0; k++ {
						if c.f.readiness(c.f.tacticSkill("interrupt")).Reason == "" {
							c.turn("interrupt")
							break
						}
						c.tick("")
					}
					moved = true
					break
				}
				dest := e.point
				if side == 0 {
					exit := c.v.Party[c.f.Leader].DodgeExit
					if exit == nil {
						break
					}
					dest = *exit
				}
				c.input(fieldCommand{Go: true, point: dest})
				moved = true
				break
			}
		}
		if !moved {
			if noticed && !c.v.Combat {
				break
			}
			c.tick("")
		}
	}
	e := c.f.foe(id)
	if e == nil || c.f.Marks[craneLine] != side+1 || e.Stun <= 0 {
		c.fail("missed " + name)
	}
	c.t.Logf("Held %s for %.1fs with leader %d, threat %v", id, e.Stun, c.f.Leader, e.Threat)
	saveCrane(c, "held")
	if original != c.f.Leader {
		c.input(fieldCommand{Leader: &original})
	}
}

func TestCraneRelay(t *testing.T) {
	f := fresh(t)
	f.questItem(lightPending, 3)
	f.questItem(lightGuards, 3)
	f.questItem("done:shoal_hold", 1)
	for outcome, want := range []int{0, 1, 2, 3, 0} {
		f.Marks[craneOutcome] = outcome
		if mask := f.craneSide(westMastiff) | f.craneSide(eastSlinger); mask != want {
			t.Fatalf("rescue %d offered %d", outcome, mask)
		}
	}
	f.Marks[craneOutcome] = 3
	f.Marks[lightPending] = 1
	if f.craneSide(westMastiff) != 0 {
		t.Fatal("a blinded guard should not call the crew")
	}
	f.Marks[lightPending] = 3
	guard := &foeState{fieldEnemy: fieldEnemy{ID: westMastiff}, Stun: 1}
	f.catchCraneLine(guard)
	if guard.Stun != 1+f.secondToll.shoals.Crane.Relay.Seconds || f.Marks[craneLine] != 1 || f.cranePlan() != "" || f.craneLanding() {
		t.Fatal("bad relay or early homecoming")
	}
	guard.ID = eastSlinger
	guard.Stun = 0
	f.catchCraneLine(guard)
	f.questItem("done:shoal_light", 1)
	if guard.Stun != 0 || f.Marks[craneLine] != 1 || !f.craneLanding() {
		t.Fatal("second guard spent the line again")
	}
}

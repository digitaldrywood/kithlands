package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestReleasePressure(t *testing.T) {
	root := os.Getenv("KITHLANDS_RELEASE_PRESSURE_DIR")
	if root == "" {
		t.Skip("requires default and receipt islands saves from TestBandFittingRoutes")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"default", "receipt"} {
		t.Run(mode, func(t *testing.T) {
			p, save := earnedDrillFrom(t, dir, filepath.Join(root, mode, "shoal_reef.json"), mode)
			c := p.campaign
			p.continuous = true
			p.fittings = &trialFittings{proofs: t.TempDir()}
			if mode == "receipt" {
				p.fittings.wearers = map[string]string{"shoal_reef": "rook", "shoal_tiller": "rook"}
			}
			jobs := c.f.secondToll.shoals.Jobs
			if c.f.Progress.Size != 3 || c.f.done("shoal_reef") || c.f.done("shoal_post") {
				t.Fatal("expected the unclaimed reef reward for a trio")
			}
			p.turnInFitting(jobs[8].Quest, 1)
			c.turn("equip:" + c.f.PaidQuests["shoal_reef"].GearID)
			q := jobs[9].Quest
			c.acceptQuest(q.ID)
			for n := range jobs[9].Steps {
				if n == 2 {
					pilotLaunch(p, nil)
					continue
				}
				s := c.f.shoalStep(9, n)
				pick := s.Correct
				if n == 1 {
					pick = 1
				}
				pierChoice(c, s.Site, fmt.Sprintf(":%d:%d:0", n, pick))
			}
			c.visit(q.NPC)
			c.claim(q.ID)
			pierChoice(c, shoalCoast, ":cross")
			c.pressure = &partyPressure{}
			pilotLightship(p, dir, 0)
			if c.wipes != 0 || c.kills == 0 {
				c.fail("missing clean crossing")
			}
			pierChoice(c, lightFerry, ":cross")
			p.visit("shoal_bunk")
			c.acceptQuest(jobs[16].Quest.ID)
			s := c.f.shoalStep(16, 0)
			pierChoice(c, s.Site, fmt.Sprintf(":0:%d:%d", s.Correct, c.f.shoalToken()))
			trialCheckpoint(p, dir)
			save("haul")
			t.Run("captain", func(t *testing.T) {
				releaseFight(t, dir, p.path, lightCaptain, c.f.shoalStep(16, 1).Site)
			})
			t.Run("required", func(t *testing.T) {
				guard, save := earnedDrillFrom(t, dir, filepath.Join(p.fittings.proofs, "shoal_tiller.json"), mode)
				guard.fittings = &trialFittings{wearers: p.fittings.wearers}
				guard.turnInFitting(jobs[13].Quest, 0)
				guard.fitBandWeapon(jobs[13].Quest)
				guard.acceptQuest(jobs[14].Quest.ID)
				l := guard.f.rigGuard(14, 0)
				if b, _ := guard.f.activeBelay(); l == nil || b != nil {
					t.Fatal("missing mandatory deck guard")
				}
				guard.continuous = true
				trialCheckpoint(guard, dir)
				save("guard")
				releaseFight(t, dir, guard.path, l.Guard, guard.f.shoalStep(14, 0).Site)
			})
		})
	}
}

func releaseFight(t *testing.T, dir, path, id, site string) {
	for _, mode := range []string{"active", "idle", "idle-no-moves", "active-no-moves"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, dir, path, mode)
			c := p.campaign
			f := c.f
			e := f.foe(id)
			if e == nil || e.HP <= 0 || f.Lineup[2] != "mira" {
				t.Fatal("missing foe or healer")
			}
			c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"}})
			if id == lightCaptain {
				c.input(fieldCommand{Formation: "spread"})
			}
			if mode == "idle-no-moves" || mode == "active-no-moves" {
				b := f.profilePair(2)
				for _, slot := range []string{"normal", "boss"} {
					profile := b.Normal
					if slot == "boss" {
						profile = b.Boss
					}
					profile.Heal = 0
					profile.Moves = []string{}
					c.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Slot: slot, Switch: "auto", Hero: "mira", Profile: &profile}})
				}
				if b := f.profilePair(2); b.Normal.Heal != 0 || b.Boss.Heal != 0 {
					t.Fatal("healer profile refused")
				}
			}
			runReleaseFight(c, id, site, mode)
		})
	}
}

func TestEarnedCaptainResponses(t *testing.T) {
	path := os.Getenv("KITHLANDS_CAPTAIN_REPLAY")
	if path == "" {
		t.Skip("set KITHLANDS_CAPTAIN_REPLAY to the trio haul save from TestReleasePressure")
	}
	dir := trialBandDir(t)
	for _, mode := range []string{"active", "relaxed", "no-dodge", "no-counters", "ignore-warnings", "idle"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := earnedDrillFrom(t, dir, path, mode)
			c, f := p.campaign, p.f
			if e := f.foe(lightCaptain); e == nil || e.HP <= 0 || f.Progress.Size != 3 || f.Lineup[2] != "mira" {
				t.Fatal("expected living captain and a trio with Mira")
			}
			c.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[f.Leader], Switch: "auto"}})
			c.input(fieldCommand{Formation: "spread"})
			c.dodgeWarnings = mode != "no-dodge" && mode != "ignore-warnings"
			c.ignoreCounters = mode == "no-counters" || mode == "ignore-warnings"
			c.relaxedParty = mode == "relaxed"
			act := c.haulTurn
			if c.ignoreCounters {
				act = c.fight
			}
			if mode == "idle" {
				act = nil
			}
			playReleaseFight(c, lightCaptain, f.shoalStep(16, 1).Site, mode, act)
			if c.pressure.id != lightCaptain || len(c.patrolCasts) == 0 || c.relaxedParty && c.slowTurns == 0 {
				t.Fatal("missing captain response window")
			}
			if c.ignoreCounters && c.counters != 0 {
				t.Fatal("pilot used a counter despite ignoring warnings")
			}
		})
	}
}

func runReleaseFight(c *campaign, id, site, mode string) {
	var act func()
	if mode == "active" || mode == "active-no-moves" {
		act = c.haulTurn
	}
	playReleaseFight(c, id, site, mode, act)
}

func playReleaseFight(c *campaign, id, site, mode string, act func()) {
	t, f := c.t, c.f
	e := f.foe(id)
	c.pressure = &partyPressure{}
	c.patrolStops = map[string]int{}
	c.patrolCasts = map[string]int{}
	c.patrolImpacts = map[string]int{}
	c.input(fieldCommand{Go: true, point: f.place(site).point})
	for k := 0; k < 180 && e.dist(f.anchor()) > 12 && !c.v.Combat; k++ {
		c.tick("")
	}
	c.turn("engage:" + id)
	for k := 0; k < 1800 && c.wipes == 0 && (c.kills == 0 || c.v.Combat); k++ {
		if c.v.Combat && act != nil {
			act()
		} else {
			c.tick("")
		}
	}
	a := c.pressure
	t.Logf("RELEASE %s %s fight=%.1fs damage=%d heals=%d passive=%d minHP=%d%% healerMana=%.0f kills=%d downs=%d wipes=%d casts=%v interrupts=%v hits=%v", id, mode, f.Elapsed-a.start, a.damage, a.heal, a.passive, a.low, a.mana, c.kills, c.downs, c.wipes, c.patrolCasts, c.patrolStops, c.patrolImpacts)
	if a.episodes == 0 || c.wipes+c.kills == 0 || mode == "active" && (c.wipes > 0 || e.HP > 0 || c.v.Combat) {
		t.Errorf("unexpected result against %s in %s", a.id, mode)
	}
}

func TestGuardLoadouts(t *testing.T) {
	root := os.Getenv("KITHLANDS_GUARD_REPLAY")
	if root == "" {
		t.Skip("set KITHLANDS_GUARD_REPLAY to both trio guard saves from KITHLANDS_RIG_PROOF")
	}
	dir := trialBandDir(t)
	for _, guard := range []struct {
		id   string
		i, n int
	}{{"shoal_rat", 14, 0}, {"shoal_bloom", 13, 1}} {
		for _, kit := range []string{"fitted", "starter"} {
			for _, mode := range []string{"preset", "auto", "active"} {
				t.Run(guard.id+"/"+kit+"/"+mode, func(t *testing.T) {
					p, _ := earnedDrillFrom(t, dir, filepath.Join(root, "3-"+guard.id+".json"), mode)
					f := p.f
					if l := f.rigGuard(guard.i, guard.n); l == nil || l.Guard != guard.id || f.Progress.Size != 3 || f.foe(guard.id) == nil {
						t.Fatal("expected a living guard and three heroes")
					}
					upgrades := 0
					for _, g := range f.Equipment {
						if !g.Equipped || g.Level < 9 {
							continue
						}
						action := ""
						if kit == "starter" {
							action = "outfit:" + g.OwnerID + ":stow:" + g.ID
						}
						p.tick(action)
						upgrades++
					}
					if upgrades == 0 {
						t.Fatal("missing earned equipment")
					}
					if kit == "starter" {
						for _, g := range f.Equipment {
							if g.Equipped && g.Level >= 9 {
								t.Fatal("could not stow", g.Name)
							}
						}
					}
					profile := "auto"
					if mode == "preset" {
						profile = "preset"
					}
					for i, hero := range f.Lineup {
						p.input(fieldCommand{Order: &fieldOrder{Mode: "switch", Hero: hero, Switch: profile}})
						if f.profilePair(i).Switch != profile {
							t.Fatal("profile refused", hero)
						}
					}
					runReleaseFight(p.campaign, guard.id, f.shoalStep(guard.i, guard.n).Site, mode)
				})
			}
		}
	}
}

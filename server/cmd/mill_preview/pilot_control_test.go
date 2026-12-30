package main

import (
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

type trialHandoffs struct {
	waitForInjury bool
	orders        [3]profilePair
	swaps         [3]takeover
}

type takeover struct {
	skill            string
	attempted        int
	pending, resumed bool
	amount           int
}

func (h *trialHandoffs) observe(c *campaign, cmd fieldCommand, v fieldFrame) {
	f := c.f
	for _, i := range []int{striker, healer} {
		state := &h.swaps[i]
		if state.resumed || state.attempted == 0 || f.Leader == i {
			continue
		}
		for _, e := range v.Events {
			if e.Actor != strconv.Itoa(i) || e.Passive {
				continue
			}
			if state.pending {
				if e.Kind == state.skill && (i == striker && e.Amount > 0 || i == healer && e.Amount < 0) {
					state.amount = e.Amount
					c.t.Logf("Manual impact %s %s %d on %s at %.1fs", f.Lineup[i], state.skill, e.Amount, e.Target, f.Elapsed)
				}
			} else if state.amount != 0 && cmd.Action == "" && e.Amount > 0 && (e.Kind == "attack" || e.Kind == "spark") && f.decisions[i] == "Attacking" {
				state.resumed = true
				c.t.Logf("Auto resumed %s %s %d on %s at %.1fs", f.Lineup[i], e.Kind, e.Amount, e.Target, f.Elapsed)
			}
		}
		if state.pending && !f.Support[i].Manual {
			state.pending = false
		}
	}
}

func (h *trialHandoffs) act(c *campaign) bool {
	f := c.f
	if !c.v.Combat || f.Leader != tank || c.v.Remaining > 0 || f.Progress.HP[tank] <= 0 {
		return false
	}
	e := f.foe(f.Target)
	if e == nil || e.HP < 60 {
		return false
	}
	for _, slot := range []int{healer, striker} {
		state := &h.swaps[slot]
		if state.amount != 0 || state.pending || state.attempted >= 3 || f.Progress.HP[slot] <= 0 {
			continue
		}
		s := f.readiness(f.ability(f.tacticSkill(state.skill)))
		if s.Owner != slot || s.Locked || s.Reason != "" || c.v.Party[slot].DodgeExit != nil {
			continue
		}
		if slot == healer {
			patient := f.injured(f.Progress)
			if patient < 0 {
				continue
			}
			m := c.v.Party[patient]
			if h.waitForInjury && (m.HP+m.IncomingHeal)*5 > m.MaxHP*4 {
				continue
			}
		}
		previous := f.Leader
		state.attempted++
		c.input(fieldCommand{Leader: &slot})
		if f.Leader != slot || c.v.Leader != slot {
			c.fail("lost direct control of " + f.Lineup[slot])
		}
		if !c.v.Combat && e.HP <= 0 {
			c.input(fieldCommand{Leader: &previous})
			if f.Leader != previous || !f.allAutomatic() {
				c.fail("lost handback after the last hit")
			}
			c.t.Logf("Fight ended during takeover of %s, retry in next fight", f.Lineup[slot])
			return true
		}
		if _, ok := f.activeProfile(previous); !ok {
			c.fail("no Auto tank")
		}
		mana := f.Mana[slot]
		c.tick(s.ID)
		if f.manualCaster() != slot || f.CastID != s.ID || f.Mana[slot] >= mana {
			c.fail("manual cast failed " + s.ID + " " + f.Progress.Message)
		}
		state.pending = true
		c.input(fieldCommand{Leader: &previous})
		cast := f.Support[slot]
		if f.Leader != previous || c.v.Leader != previous || !c.v.Combat || !cast.Manual || cast.Owner != f.Lineup[slot] || cast.ID != s.ID || cast.Remaining <= 0 || !f.allAutomatic() {
			c.fail("lost paid cast on handback " + s.ID)
		}
		c.t.Logf("Control %s at L%d against %s, %s mana %.1f -> %.1f, handed %.1fs back to Auto", f.Lineup[slot], c.v.Level, e.ID, s.ID, mana, f.Mana[slot], cast.Remaining)
		return true
	}
	return false
}

func TestEarnedControlRoutes(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" && os.Getenv("KITHLANDS_MATCHED_TRIO") == "" {
		t.Skip("requires the post-Mint trio183.json")
	}
	dir := trialBandDir(t)
	for _, road := range []string{"islands", "orchard"} {
		t.Run(road, func(t *testing.T) {
			p, hold := trioMintRoad(t, root, dir)
			f, start := p.f, p.f.Elapsed
			if p.v.Level != 15 || f.Leader != tank || f.Progress.Size != 3 || !f.done("salt_wages") || f.done("coal_wind") || f.done(shoalPass) {
				p.fail("not an earned Mint trio")
			}
			p.continuous = true
			p.skipBunks = f.talentBand != nil
			p.pressure = &partyPressure{}
			p.input(fieldCommand{Order: &fieldOrder{Mode: "party_profiles", Hero: f.Lineup[tank], Switch: "auto"}})
			profile := f.profilePair(healer).Normal
			profile.Heal = 67
			p.input(fieldCommand{Order: &fieldOrder{Mode: "profile", Hero: f.Lineup[healer], Switch: "auto", Slot: "normal", Profile: &profile}})
			if f.profilePair(healer).Normal.Heal != 67 || !f.allAutomatic() {
				p.fail("profile not configured")
			}
			hand := &trialHandoffs{waitForInjury: f.talentBand != nil}
			for i := range hand.orders {
				hand.orders[i] = f.profilePair(i)
				hand.orders[i].Normal.Moves = slices.Clone(hand.orders[i].Normal.Moves)
				hand.orders[i].Boss.Moves = slices.Clone(hand.orders[i].Boss.Moves)
			}
			hand.swaps[striker].skill = "spark"
			hand.swaps[healer].skill = "mend"
			p.handoffs = hand
			end := "shoal_light"
			if road == "islands" {
				pilotShoals(p, dir, 1)
				pilotLightship(p, dir, 1)
			} else {
				end = "coal_roof"
				orchardPassage(p, dir, 1, hold, true)
			}
			if p.f != f || !f.done(end) || p.v.Level != 20 || p.wipes != 0 || p.pressure.episodes == 0 {
				p.fail("incomplete control route " + road)
			}
			for _, i := range []int{healer, striker} {
				if !hand.swaps[i].resumed {
					t.Fatalf("no recovery for %s %+v", f.Lineup[i], hand.swaps[i])
				}
			}
			p.continuous = false
			if f.talentBand != nil {
				p.checkpoint("manual control return")
			} else {
				trialCheckpoint(p, dir)
			}
			for _, session := range []*fieldSession{f, p.f} {
				for i, want := range hand.orders {
					if session.Leader != tank || !session.allAutomatic() || !reflect.DeepEqual(session.Profiles[f.Lineup[i]], want) {
						t.Fatalf("profile lost for %s", f.Lineup[i])
					}
				}
			}
			t.Logf("Control route %s %.1fs combat %.1fs pressure %d downs %d low %d%%", road, f.Elapsed-start, float64(p.combat)*fieldPulse.Seconds(), p.pressure.episodes, p.downs, p.low)
		})
	}
}

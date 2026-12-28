package main

import "testing"

func pilotFlue(c *campaign, route int) {
	c.t.Helper()
	if c.f.errandID() != "rook" || c.f.activeLevel() < 6 || !c.f.done("nursery_wall") || route < 1 || route > 2 {
		c.fail("expected level six return to a quiet Ash Nursery")
	}
	p := newHomelandPilot(c, "H02", "rook", "flue_", "board", false)
	p.offer("flue_mortar", 4)
	p.say("mason", 0)
	p.say("mason", 0)
	if c.v.Flue == nil || c.v.Flue.Pulse <= 0 {
		c.fail("no cold mortar window")
	}
	if route == 1 {
		p.say("north", 0)
		p.say("south", 1)
	} else {
		p.say("south", 1)
		p.say("north", 0)
	}
	p.say("arch", 0)
	if c.v.Flue.Bricks != 7 {
		c.fail("missed mortar pulse")
	}
	n := len(c.f.Equipment)
	p.finish("flue_mortar")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "hands" || c.f.PaidQuests["flue_mortar"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted gloves")
	}
	p.offer("flue_baskets", 5)
	for i := range 6 {
		p.say("rack", 0)
		if !c.v.Flue.Carrying {
			c.fail("basket missing from sling")
		}
		for k, heat := range c.v.Flue.Gauges {
			if heat >= 6 && heat <= 7 {
				p.say([]string{"ash", "sand", "coal"}[k], 0)
				break
			}
		}
		if c.v.Flue.Placed != i+1 || c.v.Flue.Carrying {
			c.fail("could not settle basket")
		}
	}
	p.say("rack", 0)
	p.finish("flue_baskets")
	if !c.v.Flue.Cradle || c.v.Flue.Counts != [3]int{2, 2, 2} {
		c.fail("missing cradle or uneven baskets")
	}
	p.offer("flue_choice", 6)
	p.say("valve", route-1)
	if c.v.Flue.Route != 0 {
		c.fail("pinned the wheel without confirmation")
	}
	p.say("valve", 0)
	branch := []string{"bath", "market"}[route-1]
	p.say(branch, 2-route)
	p.say("check", 0)
	p.finish("flue_choice")
	if !c.v.Flue.Rested || !c.v.Flue.Open || c.v.Flue.Route != route || c.v.QuestHosts["flue_board"] != "" {
		c.fail("missing flue or stale offer")
	}
	target := "use:flue_" + branch
	c.approachQuest(target)
	c.turn(target)
	if c.v.RestArea == "" {
		c.fail("missing heated rest bench")
	}
}
func TestFluePilot(t *testing.T) {
	for i, branch := range []string{"bath", "market"} {
		t.Run(branch, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "rook"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:rook"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotNursery(c)
			pilotFlue(c, i+1)
		})
	}
}

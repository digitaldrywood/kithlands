package main

import "testing"

func pilotWage(c *campaign, rule int) {
	c.t.Helper()
	if c.f.errandID() != "sol" || c.f.activeLevel() < 6 || !c.f.done("assay_tin") || rule < 1 || rule > 2 {
		c.fail("expected level six return to the reopened mint")
	}
	p := newHomelandPilot(c, "H09", "sol", "wage_", "board", false)
	p.offer("wage_hours", 4)
	p.say("cook", 0)
	p.say("veteran", 0)
	p.say("rota", 1)
	stock := c.f.count("mill_soup")
	p.finish("wage_hours")
	if c.f.count("mill_soup") != stock+2 {
		c.fail("missing soup")
	}
	p.offer("wage_token", 5)
	p.recover()
	p.say("guard", 0)
	p.say("gate", 1)
	p.battle("wage_token", "thief", func() bool { return c.v.Wage.Defeated })
	p.say("press", 0)
	p.say("arm", 1)
	p.say("arm", 1)
	if c.v.Wage.Notch != 3 || c.v.Wage.Verified {
		c.fail("unexpected beam position")
	}
	p.say("arm", 2)
	n := len(c.f.Equipment)
	p.finish("wage_token")
	if len(c.f.Equipment) != n+1 || c.f.Equipment[n].Slot != "ring_1" || c.f.PaidQuests["wage_token"].GearID != c.f.Equipment[n].ID || c.f.proficiency(c.f.hero(c.f.Lineup[c.f.Leader]), c.f.Equipment[n]) != "" {
		c.fail("missing fitted ring")
	}
	p.offer("wage_table", 6)
	p.say("court", 1)
	p.say("court", rule-1)
	p.say("court", 0)
	if rule == 1 {
		p.say("cook", 0)
	} else {
		p.say("door", 1)
	}
	p.say("counter", 2-rule)
	p.finish("wage_table")
	if !c.v.Wage.Open || c.v.Wage.Service != rule || c.v.QuestHosts["wage_board"] != "" {
		c.fail("closed courtyard or stale offer")
	}
	if _, ok := c.f.wageOption(c.f.place("wage_steward")); !ok {
		c.fail("no steward after reopening")
	}
}

func TestWagePilot(t *testing.T) {
	for i, name := range []string{"meal", "repair"} {
		t.Run(name, func(t *testing.T) {
			f := reloadOrders(t, contractParty(t, "sol"))
			c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{Action: "story:visit:sol"}), walkQuests: true, dodgeWarnings: true, collectNearby: true, low: 100}
			pilotAssay(c)
			pilotWage(c, i+1)
		})
	}
}

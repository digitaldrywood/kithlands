package main

import (
	"strconv"
	"testing"
)

type roadGap struct {
	after                        string
	start, manaLow, lowAt        float64
	mend, events, passive, other int
}

func (g *roadGap) observe(c *campaign, v fieldFrame) {
	switch {
	case v.Combat && !c.v.Combat:
		g.log(c, "pull")
		*g = roadGap{}
	case !v.Combat && c.v.Combat:
		*g = roadGap{after: c.pressure.id, start: c.f.Elapsed, manaLow: c.f.Mana[healer]}
	case !v.Combat && g.after != "":
		if m := c.f.Mana[healer]; m < g.manaLow {
			g.manaLow, g.lowAt = m, c.f.Elapsed-g.start
		}
		for _, e := range v.Events {
			if e.Kind != "mend" || e.Amount >= 0 {
				continue
			}
			i, err := strconv.Atoi(e.Target)
			if err != nil || i < 0 || i >= len(v.Party) {
				continue
			}
			switch {
			case e.Passive:
				g.passive -= e.Amount
			case e.Actor == strconv.Itoa(healer):
				g.events++
				g.mend -= e.Amount
			default:
				g.other -= e.Amount
			}
		}
	}
}

func (g *roadGap) log(c *campaign, end string) {
	if g.after != "" && len(c.v.Party) == 3 {
		c.t.Logf("GAP after=%s until=%s seconds=%.1f healer=%d events=%d passive=%d other=%d healerMana=%.1f lowMana=%.1f at=%.1fs", g.after, end, c.f.Elapsed-g.start, g.mend, g.events, g.passive, g.other, c.f.Mana[healer], g.manaLow, g.lowAt)
	}
}

func (c *campaign) partyMealBreak() {
	f := c.f
	if len(c.v.Party) != 3 || c.v.Combat || c.v.Afterlife != nil || c.v.Council != nil || f.Leader != tank || f.rider != "" || len(f.path) > 0 || f.pending != "" || f.supply.Cast != "" {
		return
	}
	patient, item := -1, ""
	if f.count("ration") > 0 {
		for i, m := range c.v.Party {
			if m.HP <= 0 || (m.HP+m.IncomingHeal)*5 >= m.MaxHP*3 || f.channeling(i) {
				continue
			}
			if patient < 0 || m.HP*c.v.Party[patient].MaxHP < c.v.Party[patient].HP*m.MaxHP {
				patient, item = i, "ration"
			}
		}
	}
	if patient < 0 && f.count("water") > 0 && c.v.Party[healer].HP > 0 && !f.channeling(healer) && float64(c.v.Party[healer].Mana) < f.rules.Rally.Mana {
		patient, item = healer, "water"
	}
	if patient < 0 {
		return
	}
	c.packedBreak(patient, item)
}

func (c *campaign) packedBreak(patient int, item string) {
	f := c.f
	leader := f.Leader
	if patient != leader {
		c.input(fieldCommand{Leader: &patient})
		if f.Leader != patient {
			return
		}
		defer func() {
			c.input(fieldCommand{Leader: &leader})
			if f.Leader != leader && !c.v.Combat {
				c.fail("lost leader after supplies")
			}
		}()
	}
	if c.v.Combat || c.v.Afterlife != nil {
		return
	}
	start, stock, hp, mp := f.Elapsed, f.count(item), f.Progress.HP[patient], f.Mana[patient]
	c.tick("consume:" + item)
	for range 120 {
		if f.supply.Cast == "" || c.v.Combat {
			break
		}
		c.tick("")
	}
	c.t.Logf("SUPPLY hero=%s item=%s used=%d seconds=%.1f hp=%d→%d mana=%.1f→%.1f", f.Lineup[patient], item, stock-f.count(item), f.Elapsed-start, hp, f.Progress.HP[patient], mp, f.Mana[patient])
}

func matchedSupplyControl(t *testing.T, name string) *campaign {
	t.Helper()
	f := marchingTrio(t)
	f.Foes = nil
	f.awardXP(5020)
	f.rest(&f.Progress)
	f.give("ration", 1)
	f.give("water", 1)
	f.Mana[healer] = 100
	f.Attack[healer] = 0
	switch name {
	case "water":
		f.Mana[healer] = 20
	case "ration":
		f.Mana[healer] = 0
		f.Attack[healer] = 3.2
		f.Progress.HP[striker] = 1
	case "overlap":
		f.Progress.HP[tank] = 1
	}
	c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, f.last), budget: &journeyBudget{}, pressure: &partyPressure{}, roadAid: &roadRecovery{packed: true}}
	j := &roadJourney{gap: roadGap{after: "control"}}
	c.roles = &roadRoles{matched: j}
	return c
}

func TestMatchedPartySupplies(t *testing.T) {
	for _, name := range []string{"ration", "water", "healthy", "overlap"} {
		t.Run(name, func(t *testing.T) {
			c := matchedSupplyControl(t, name)
			f := c.f
			j := c.roles.matched
			food, water := f.count("ration"), f.count("water")
			c.roadAid.regroup(c)
			j.gap.log(c, "end")
			if f.Leader != tank || f.supply.Cast != "" {
				t.Fatal("lost leader or unfinished use")
			}
			if name == "water" || name == "ration" {
				plain := matchedSupplyControl(t, name)
				member := striker
				if name == "water" {
					member = healer
				}
				plain.input(fieldCommand{Leader: &member})
				for plain.ticks < c.ticks-1 {
					plain.tick("")
				}
				leader := tank
				plain.input(fieldCommand{Leader: &leader})
				t.Logf("Without supplies after %.1fs: %s HP %d, mana %.1f", plain.f.Elapsed, plain.f.Lineup[member], plain.f.Progress.HP[member], plain.f.Mana[member])
				if plain.ticks != c.ticks {
					t.Fatal("mismatched recovery window")
				}
				if name == "water" && plain.f.Mana[healer] >= f.rules.Rally.Mana || name == "ration" && plain.f.Progress.HP[striker] >= f.Progress.HP[striker] {
					t.Fatal("supply did not improve recovery")
				}
			}
			switch name {
			case "water":
				if f.count("water") != water-1 || f.count("ration") != food || f.Mana[healer] < f.rules.Rally.Mana {
					t.Fatal("missing drink")
				}
			case "ration":
				if j.gap.passive == 0 || f.count("ration") != food-1 || f.count("water") != water || f.Progress.HP[striker]*2 < f.member(f.Progress, striker).MaxHP {
					t.Fatal("striker did not eat")
				}
			case "healthy":
				if f.count("ration") != food || f.count("water") != water {
					t.Fatal("supplies wasted")
				}
			case "overlap":
				if f.count("ration") != food-1 || j.gap.passive == 0 {
					t.Fatal("meal did not contribute")
				}
				t.Logf("overlap heal delay %.1f mana %.1f tank %d/%d", f.Attack[healer], f.Mana[healer], f.Progress.HP[tank], f.member(f.Progress, tank).MaxHP)
			}
		})
	}
}

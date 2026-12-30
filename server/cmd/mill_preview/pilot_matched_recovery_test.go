package main

import (
	"os"
	"strconv"
	"testing"
)

type roadGap struct {
	after                        string
	supplied                     bool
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
	c.partySupplies(false)
}

func (c *campaign) beforeRoadFight() {
	if c.roadAid == nil || !c.roadAid.packed || c.roadAid.busy || c.roles == nil || c.roles.matched == nil {
		return
	}
	c.roadAid.busy = true
	defer func() { c.roadAid.busy = false }()
	c.t.Logf("PREP after=%s mana=%.1f water=%d", c.roles.matched.gap.after, c.f.Mana, c.f.count("water"))
	c.partySupplies(true)
}

func (c *campaign) partySupplies(before bool) {
	f := c.f
	if len(c.v.Party) != 3 || c.v.Combat || c.v.Afterlife != nil || f.Leader != tank || f.rider != "" || len(f.path) > 0 || f.pending != "" || f.supply.Cast != "" {
		return
	}
	if card := c.v.Council; card != nil && (!before || card.Dismiss != "" || card.Errand == nil || card.Errand.Status != "active") {
		return
	}
	matched := c.roles != nil && c.roles.matched != nil
	if matched && c.roles.matched.gap.supplied {
		return
	}
	patient := -1
	for i, m := range c.v.Party {
		if m.HP <= 0 || (m.HP+m.IncomingHeal)*5 >= m.MaxHP*3 || f.channeling(i) {
			continue
		}
		if patient < 0 || m.HP*c.v.Party[patient].MaxHP < c.v.Party[patient].HP*m.MaxHP {
			patient = i
		}
	}
	claims := f.ingredientClaims()
	if patient >= 0 {
		meal := ""
		for _, item := range c.v.Inventory {
			rule := f.rules.Supplies[item.ID]
			if item.Use != "Eat" || item.Quantity <= claims.needed(item.ID) || rule.Buff != "" || rule.Percent <= 0 {
				continue
			}
			if item.ID == "ration" {
				meal = item.ID
				break
			}
			if meal == "" {
				meal = item.ID
			}
		}
		if meal != "" {
			c.packedBreak(patient, meal)
			return
		}
	}
	if !before && matched {
		return
	}
	water := f.count("water") - claims.needed("water")
	if !f.done("coal_interval") && (f.inCoal(f.anchor()) || f.done("coal_water")) && os.Getenv("KITHLANDS_STRIKER") == "wet" {
		water--
	}
	if water < 1 {
		return
	}
	if m := c.v.Party[healer]; m.HP > 0 && !f.channeling(healer) && float64(m.Mana) < f.rules.Rally.Mana {
		c.packedBreak(healer, "water")
		return
	}
	if !before || water == 1 {
		return
	}
	patient = -1
	for i, m := range c.v.Party {
		if m.HP > 0 && !f.channeling(i) && m.Mana <= f.rules.RoadRecovery.Reserve && (patient < 0 || m.Mana < c.v.Party[patient].Mana) {
			patient = i
		}
	}
	if patient >= 0 {
		c.packedBreak(patient, "water")
	}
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
	if f.count(item) < stock && c.roles != nil && c.roles.matched != nil {
		c.roles.matched.gap.supplied = true
	}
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
	case "skewer":
		f.setCount("ration", 0)
		f.give("brook_skewer", 1)
		f.give("midsummer_pike", 1)
		f.Mana[healer] = 0
		f.Attack[healer] = 3.2
		f.Progress.HP[striker] = 1
	case "thirst":
		f.setCount("water", 2)
		f.Mana[striker] = float64(f.rules.RoadRecovery.Reserve)
	case "priority":
		f.Mana[striker], f.Mana[healer] = 10, 45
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
	for _, name := range []string{"ration", "water", "healthy", "overlap", "skewer", "thirst", "priority"} {
		t.Run(name, func(t *testing.T) {
			c := matchedSupplyControl(t, name)
			f := c.f
			j := c.roles.matched
			food, water := f.count("ration"), f.count("water")
			c.roadAid.regroup(c)
			if f.count("water") != water {
				t.Fatal("drank before travel")
			}
			c.beforeRoadFight()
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
			case "skewer":
				if f.count("brook_skewer") != 0 || f.count("midsummer_pike") != 1 || c.meals != 1 || f.count("water") != water || c.budget.food != 1 {
					t.Fatal("expected one ordinary meal only", f.Goods, c.meals, c.budget.food)
				}
			case "priority", "thirst":
				recipient := striker
				if name == "priority" {
					recipient = healer
				}
				if f.count("water") != water-1 || f.Mana[recipient] < 90 || c.waterConsumed != 1 || f.count("ration") != food {
					t.Fatal("expected one drink", f.Mana, c.waterConsumed)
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

func TestMatchedSupplyReserves(t *testing.T) {
	t.Setenv("KITHLANDS_STRIKER", "wet")
	c := matchedSupplyControl(t, "priority")
	f := c.f
	f.setCount("water", 1)
	f.Marks["done:coal_water"] = 1
	c.roadAid.regroup(c)
	c.beforeRoadFight()
	if f.count("water") != 1 {
		t.Fatal("spent striker water")
	}
	f.Marks["done:coal_interval"] = 1
	c.beforeRoadFight()
	if f.count("water") != 0 || f.Mana[healer] < 90 {
		t.Fatal("did not release striker reserve")
	}
	c = matchedSupplyControl(t, "thirst")
	c.f.setCount("water", 1)
	c.beforeRoadFight()
	if c.f.count("water") != 1 {
		t.Fatal("spent healer reserve")
	}
	c.f.setCount("water", 2)
	c.v.Council = &councilCard{Errand: &errandDetails{Status: "active"}, Dismiss: "leave"}
	c.beforeRoadFight()
	if c.f.count("water") != 2 {
		t.Fatal("ignored pending confirmation")
	}
	c.v.Council.Dismiss = ""
	c.beforeRoadFight()
	if c.f.count("water") != 1 {
		t.Fatal("quest guidance blocked supplies")
	}
	c = matchedSupplyControl(t, "thirst")
	c.roadAid = nil
	c.beforeRoadFight()
	if c.f.count("water") != 2 {
		t.Fatal("unprovisioned control spent supplies")
	}
}

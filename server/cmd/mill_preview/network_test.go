package main

import (
	"fmt"
	"maps"
	"slices"
)

type tradeCircuit struct {
	*pilgrimage
	inputs, expenses, exports, shifts, freight, purchases, crafts int
	idle                                                          float64
	commissions                                                   int
}

func (p *pilgrimage) network() {
	c := tradeCircuit{pilgrimage: p}
	start, gold, seals := p.f.Elapsed, p.f.Gold, p.f.Marks["seals"]
	p.t.Log("Initial", p.f.Trades, p.f.Goods, p.f.Beds, seals)
	c.prepare()
	p.checkpoint("Crew supplies")
	c.shiftsRun()
	p.route("camp")
	p.t.Logf("NETWORK %.1fs (%0.1fs idle), %d buys, %d crafts, %d shifts, opening fees %d, stock %d, exports %d, net trade %d, commission costs %d, wallets %d to %d, %d freight, seals %d to %d", p.f.Elapsed-start, c.idle, c.purchases, c.crafts, c.shifts, c.expenses, c.inputs, c.exports, c.exports-c.expenses-c.inputs, c.commissions, gold, p.f.Gold, c.freight, seals, p.f.Marks["seals"])
	p.t.Log("Final", p.f.Trades, p.f.Goods)
	p.checkpoint("All cooperatives")
}
func (c *tradeCircuit) stock(needs map[string]int) {
	c.visit("market")
	for _, id := range slices.Sorted(maps.Keys(needs)) {
		n := needs[id] - c.f.count(id)
		before := c.f.Gold
		for n > 0 {
			cmd, take := "buy:"+id, 1
			for _, m := range c.v.Shop {
				if m.ID == id && m.Lot != nil && m.Lot.quantity <= n {
					cmd, take = m.Lot.Command, m.Lot.quantity
					break
				}
			}
			c.turn(cmd)
			n -= take
			c.purchases++
		}
		c.inputs += before - c.f.Gold
		if c.f.count(id) < needs[id] {
			c.fail("stock " + id)
		}
	}
}
func (c *tradeCircuit) produce(id string, qty int) {
	for qty > 0 {
		mark := "craft:" + id
		before := c.f.Marks[mark]
		cmd, n := "make:"+id, 1
		for _, r := range c.v.Recipes {
			if r.ID == id && r.Lot != nil && r.Lot.quantity <= qty {
				cmd, n = r.Lot.Command, r.Lot.quantity
				break
			}
		}
		c.turn(cmd)
		qty -= n
		if c.f.Marks[mark] != before+n {
			c.fail(fmt.Sprintf("make %s %v", id, c.f.Goods))
		}
		c.crafts++
	}
}
func (c *tradeCircuit) wait(until float64) {
	before := c.f.Elapsed
	for c.f.Elapsed < until {
		if c.v.Combat {
			c.fight()
		} else {
			c.turn("")
		}
	}
	c.idle += c.f.Elapsed - before
}
func (c *tradeCircuit) prepare() {
	// Sow the two beds before gathering so travel doubles as growth time.
	c.stock(map[string]int{"apple": 8, "flax": 29, "mint": 34, "sage": 35, "trout": 13, "iron": 21, "pumpkin_seed": 1, "sunroot_seed": 1})
	c.visit("bench")
	c.produce("field_compost", 8)
	c.plantFed("farm", "pumpkin")
	c.plantFed("orchard", "sunroot")
	c.produceCircuit()
	c.wait(c.f.Beds["orchard"].Due)
	c.visit("farm")
	c.visit("orchard")
	c.plantFed("orchard", "sunroot")
	// Combine harvest laps with mill shifts so work continues while travelling.
	y := c.f.economy.Exchange.Works.Yards[0]
	c.visit("market")
	c.work(y, "open")
	for lap := 0; lap < 12; lap++ {
		shortage := false
		for _, goal := range []struct {
			site, id string
			n        int
		}{
			{"apiary", "honey", 13}, {"jetty", "pike", 4}, {"marsh", "reed", 13}, {"moss", "moss", 8}, {"fern", "fern", 4}, {"blossom", "blossom", 4}, {"silver", "silver", 8}, {"crystal", "crystal", 8},
		} {
			if c.f.count(goal.id) < goal.n {
				shortage = true
				c.wait(c.f.Refill[goal.site])
				c.visit(goal.site)
			}
		}
		if lap < 8 {
			c.visit("market")
			if lap%2 == 0 {
				c.work(y, "process")
			} else {
				c.work(y, "export")
			}
		}
		if !shortage && lap >= 7 {
			break
		}
	}
	c.visit("orchard")
	c.visit("distillery")
	c.produce("guild_mireoil", 5)
	c.visit("smith")
	c.produce("field_wedge", 4)
	c.produce("guild_blackglass", 1)
	c.visit("hearth")
	for c.f.tradeLevel("Cooking") < 3 {
		c.produce("fish", 1)
	}
	c.t.Log("Goods", c.f.Goods, c.f.Trades)
}
func (c *tradeCircuit) produceCircuit() {
	c.visit("bench")
	c.produce("field_fly", 8)
	c.produce("guild_ironink", 14)
	c.produce("guild_flaxlinen", 17)
	c.produce("guild_riverhide", 9)
	for c.f.tradeLevel("Weaving") < 2 {
		c.produce("field_blotter", 1)
	}
}
func (c *tradeCircuit) work(y guildYard, op string) {
	c.wait(c.f.Refill[y.key()])
	_, vendor := c.f.facilities()
	b := c.f.quoteYard(y, vendor, op)
	if b.Blocked != "" {
		c.fail(fmt.Sprintf("blocked %s %s at %s (%s / %s)", y.Name, op, vendor, b.Blocked, b.Cost))
	}
	epoch := c.f.Marks[y.key()]
	before := c.f.Gold
	c.turn(b.Command)
	if c.f.Marks[y.key()] != epoch+1 {
		c.fail("missed shift " + y.Name)
	}
	if op == "open" {
		c.expenses += before - c.f.Gold
	} else {
		c.exports += c.f.Gold - before
		c.shifts++
	}
	if vendor != y.Merchant {
		c.freight++
	}
}
func (c *tradeCircuit) shiftsRun() {
	w := c.f.economy.Exchange.Works
	c.visit("distillery")
	c.produce("guild_deepamber", 5)
	c.visit("camp")
	for _, y := range w.Yards {
		for i, job := range []yardJob{y.Process, y.Export} {
			if c.f.tradeLevel(job.Profession) >= c.f.economy.Exchange.SchoolLevel && c.f.artisanPath(job.Profession) == 0 {
				c.turn("school:" + job.Profession + ":" + []string{"maker", "broker"}[i])
			}
		}
	}
	c.visit("market")
	c.commission(w.Yards[0])
	c.checkpoint("Master paper mill")
	for i := 0; i < 7; i++ {
		c.visit("roads")
		for n, z := range w.Yards[1:] {
			if n > 0 {
				c.visit(c.f.economy.Exchange.Markets[w.Yards[n].Merchant].Region + "_down")
			}
			c.visit(z.Merchant)
			if i == 0 {
				c.work(z, "open")
			}
			if i%2 == 0 {
				c.work(z, "process")
				if i == 6 {
					c.commission(z)
				}
			} else {
				c.work(z, "export")
			}
		}
		c.visit("rime_back")
		if i%2 == 1 {
			c.checkpoint(fmt.Sprintf("Guild pair %d", i/2+1))
		}
	}

	// Spend seals to dispatch the last four exports from a single town.
	c.visit("market")
	for _, y := range w.Yards[1:] {
		c.work(y, "export")
	}
	for _, y := range w.Yards {
		if c.f.yardPairs(y) != 4 {
			c.fail("missed pair " + y.Name)
		}
	}
}
func (c *tradeCircuit) commission(y guildYard) {
	for _, o := range c.v.Orders {
		if o.Lot == nil || !o.Ready || o.PatronSlot == "" {
			continue
		}
		before := len(c.f.Equipment)
		gold := c.f.Gold
		c.turn(o.Lot.Command)
		if len(c.f.Equipment) != before+1 || gold-c.f.Gold != y.Patron.Gold {
			c.fail("commission failed")
		}
		got := c.f.Equipment[before]
		if got.PackID != c.f.Lineup[c.f.Leader] || got.Slot != o.PatronSlot || got.Rarity != "artifact" {
			c.fail("wrong delivery")
		}
		c.commissions += gold - c.f.Gold
		c.t.Log("Delivered", got.Name, "to", got.PackID)
		return
	}
	c.fail("commission unavailable " + y.Name)
}

package main

import (
	"fmt"
	"maps"
	"slices"
)

type tradeCircuit struct {
	tools                     bool
	invested, adjusted, moves int
	*pilgrimage
	inputs, expenses, exports, shifts, freight, purchases, crafts int
	idle                                                          float64
	commissions                                                   int
}

func (p *pilgrimage) network(tools bool) {
	c := tradeCircuit{pilgrimage: p, tools: tools}
	start, gold, seals := p.f.Elapsed, p.f.Gold, p.f.Marks["seals"]
	p.t.Log("Initial", p.f.Trades, p.f.Goods, p.f.Beds, seals)
	// Staff the five yards with the same party the player controls. Each
	// leader takes two crafts and earns the related gathering skills.
	for i, pair := range [][2]string{{"Weaving", "Tailoring"}, {"Blacksmithing", "Enchanting"}, {"Leatherworking", "Alchemy"}} {
		c.visit("camp")
		c.lead(i)
		c.study(pair[0], pair[1])
	}
	c.lead(0)
	c.prepare()
	c.fundWorkshops()
	if tools {
		c.installTools()
	}
	p.checkpoint("Crew supplies")
	c.shiftsRun()
	c.lead(0)
	p.route("camp")
	p.t.Logf("NETWORK %.1fs (%0.1fs idle), %d buys, %d crafts, %d shifts, opening fees %d, stock %d, exports %d, net trade %d, commission costs %d, wallets %d to %d, %d freight, seals %d to %d", p.f.Elapsed-start, c.idle, c.purchases, c.crafts, c.shifts, c.expenses, c.inputs, c.exports, c.exports-c.expenses-c.inputs, c.commissions, gold, p.f.Gold, c.freight, seals, p.f.Marks["seals"])
	if tools {
		p.t.Logf("TOOLS %d gold invested, %d shifts adjusted in %d moves", c.invested, c.adjusted, c.moves)
	}
	p.t.Log("Final", p.f.Trades, p.f.Goods)
	p.checkpoint("All cooperatives")
}
func (c *tradeCircuit) lead(slot int) {
	if c.f.Leader == slot {
		return
	}
	c.v = pulse(c.f, fieldCommand{Leader: &slot})
	c.ticks++
	c.actions++
	if c.f.Leader != slot {
		c.fail("handoff to artisan")
	}
}

func (c *tradeCircuit) yardLeader(y guildYard) {
	for i := range c.f.Progress.Size {
		c.lead(i)
		if c.f.hasProfession(y.Process.Profession) && c.f.hasProfession(y.Export.Profession) {
			return
		}
	}
	c.fail("no licensed artisan for " + y.Name)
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
	c.stock(map[string]int{"apple": 8, "flax": 33, "mint": 38, "sage": 40, "trout": 16, "iron": 25, "pumpkin_seed": 1, "sunroot_seed": 1})
	c.visit("bench")
	c.produce("field_compost", 8)
	c.plantFed("farm", "pumpkin")
	c.plantFed("orchard", "sunroot")
	c.produceCircuit()
	c.wait(c.f.Beds["orchard"].Due)
	c.visit("farm")
	c.visit("orchard")
	if c.f.count("sunroot") < 8 {
		c.plantFed("orchard", "sunroot")
	}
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
			// Inherited ore covers the inputs but does not train the new
			// miner. Work both veins until the assay house accepts them.
			mining := c.f.economy.Nodes[goal.site].Profession == "Mining"
			if mining {
				c.lead(1)
			} else {
				c.lead(0)
			}
			if c.f.count(goal.id) < goal.n || (mining && c.f.tradeLevel("Mining") < 3) {
				shortage = true
				c.wait(c.f.Refill[goal.site])
				c.visit(goal.site)
			}
		}
		if lap < 8 {
			c.lead(0)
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
	if c.f.Beds["orchard"].ID != "" {
		c.lead(0)
		c.wait(c.f.Beds["orchard"].Due)
		c.visit("orchard")
	}
	c.lead(2)
	c.visit("distillery")
	c.produce("guild_mireoil", 5)
	c.lead(1)
	c.visit("smith")
	c.produce("field_wedge", 4)
	c.produce("guild_blackglass", 1)
	c.lead(2)
	c.visit("hearth")
	for c.f.tradeLevel("Cooking") < 3 {
		c.produce("fish", 1)
	}
	c.t.Log("Goods", c.f.Goods, c.f.Trades)
}
func (c *tradeCircuit) produceCircuit() {
	c.lead(1)
	c.visit("bench")
	c.produce("field_fly", 8)
	c.produce("guild_ironink", 14)
	c.lead(2)
	c.visit("bench")
	c.produce("guild_riverhide", 9)
	c.lead(0)
	c.visit("bench")
	c.produce("guild_flaxlinen", 17)
	for c.f.tradeLevel("Weaving") < 2 {
		c.produce("field_blotter", 1)
	}
}
func (c *tradeCircuit) work(y guildYard, op string) {
	if c.tools && c.f.Marks[y.toolMark()] > 0 && c.f.Refill[y.key()] > c.f.Elapsed {
		c.tendTools(y)
	} else {
		c.wait(c.f.Refill[y.key()])
	}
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
	c.lead(2)
	c.visit("distillery")
	c.produce("guild_deepamber", 5)
	c.visit("camp")
	for _, y := range w.Yards {
		c.yardLeader(y)
		c.visit("camp")
		for i, job := range []yardJob{y.Process, y.Export} {
			if c.f.tradeLevel(job.Profession) >= c.f.economy.Exchange.SchoolLevel && c.f.artisanPath(job.Profession) == 0 {
				c.turn("school:" + job.Profession + ":" + []string{"maker", "broker"}[i])
			}
		}
	}
	c.lead(0)
	c.visit("market")
	c.commission(w.Yards[0])
	c.checkpoint("Master paper mill")
	for i := 0; i < 7; i++ {
		c.visit("roads")
		for n, z := range w.Yards[1:] {
			if n > 0 {
				c.visit(c.f.economy.Exchange.Markets[w.Yards[n].Merchant].Region + "_down")
			}
			c.yardLeader(z)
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
	for _, y := range w.Yards[1:] {
		c.yardLeader(y)
		c.visit("market")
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
		wantPack := expectedDelivery(c.f, c.f.Lineup[c.f.Leader], o.PatronSlot)
		gold := c.f.Gold
		c.turn(o.Lot.Command)
		if len(c.f.Equipment) != before+1 || gold-c.f.Gold != y.Patron.Gold {
			c.fail("commission failed")
		}
		got := c.f.Equipment[before]
		if got.PackID != wantPack || got.Locked != (wantPack == "") || got.Slot != o.PatronSlot || got.Rarity != c.f.economy.Rarities[c.f.commissionQuality()] {
			c.fail("wrong delivery")
		}
		c.commissions += gold - c.f.Gold
		c.t.Log("Delivered", got.Name, "to", got.PackID)
		return
	}
	c.fail("commission unavailable " + y.Name)
}
func (c *tradeCircuit) fundWorkshops() {
	budget := 0
	for _, yard := range c.f.economy.Exchange.Works.Yards {
		if c.tools {
			budget += yard.Tool.Price
		}
		budget += yard.Patron.Gold
		if c.f.Marks[yard.key()] == 0 {
			budget += yard.Gold - 3*yard.Export.Gold
		}
	}
	if c.f.Gold >= budget {
		return
	}

	start := c.f.Gold
	c.lead(1)
	sites := []string{"silver", "crystal", "barrow"}
	reserve := maps.Clone(c.f.Goods)
	laps := 0
	for c.f.Gold < budget {
		before := c.f.Gold
		for range 4 {
			for _, site := range sites {
				c.wait(c.f.Refill[site])
				c.visit(site)
			}
			laps++
		}
		c.visit("market")
		for _, site := range sites {
			id := c.f.economy.Nodes[site].Item
			for c.f.count(id) > reserve[id] && c.f.Gold < budget {
				count := c.f.count(id)
				cmd := "sell:" + id
				for _, item := range c.v.Inventory {
					if item.ID == id && item.Lot != nil && item.Lot.quantity <= count-reserve[id] {
						cmd = item.Lot.Command
						break
					}
				}
				c.turn(cmd)
				if c.f.count(id) >= count {
					c.fail("cannot sell " + id)
				}
			}
		}
		if c.f.Gold <= before {
			c.fail("no earnings from mining circuit")
		}
	}
	c.t.Logf("Workshop funding: %d mining laps, %d gold earned, %d gold budget", laps, c.f.Gold-start, budget)
}

func (c *tradeCircuit) installTools() {
	for _, yard := range c.f.economy.Exchange.Works.Yards {
		c.yardLeader(yard)
		c.visit("market")
		tool := c.liveTool(yard.toolMark())
		current := tool
		if current.Lot == nil {
			c.fail("cannot install " + tool.Name)
		}
		before := c.f.Gold
		c.turn(current.Lot.Command)
		if c.f.Gold >= before || c.f.Marks[tool.ID] != 1 {
			c.fail("missing tool " + tool.Name)
		}
		c.invested += before - c.f.Gold
	}
	if c.invested == 0 {
		c.fail("no workshop tools")
	}
	c.checkpoint("Installed tools")
}
func (c *tradeCircuit) liveTool(id string) toolCard {
	for _, t := range c.v.Tools {
		if t.ID == id {
			return t
		}
	}
	c.fail("missing tool " + id)
	return toolCard{}
}

// Solve only from the gauges and actions presented to the player.
func dialMove(card toolCard) int {
	dx, dy := card.Target[0]-card.Current[0], card.Target[1]-card.Current[1]
	a, b := card.Moves[0], card.Moves[1]
	if (dx*b.Second-dy*b.First)/(a.First*b.Second-a.Second*b.First) > 0 {
		return 0
	}
	return 1
}
func (c *tradeCircuit) tendTools(y guildYard) {
	c.adjusted++
	for range 4 {
		if c.f.Refill[y.key()] <= c.f.Elapsed {
			return
		}
		card := c.liveTool(y.toolMark())
		if len(card.Moves) != 2 {
			c.fail("unavailable tool " + y.Name)
		}
		c.turn(card.Moves[dialMove(card)].Command)
		c.moves++
	}
	if c.f.Refill[y.key()] > c.f.Elapsed {
		c.fail("gauges unresolved " + y.Name)
	}
}

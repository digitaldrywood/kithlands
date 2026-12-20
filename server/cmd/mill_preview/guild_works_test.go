package main

import (
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// Use the same unassisted purchases, crafting and garden commands as a live
// company. Reconnect before opening and during the first shift cooldown.
func (p *pilgrimage) guildJourney() {
	p.study("Tailoring", "Enchanting")
	for _, need := range []struct {
		id string
		n  int
	}{
		{"mint", 4}, {"flax", 2}, {"iron", 1}, {"sage", 1}, {"apple", 2}, {"pumpkin_seed", 1},
	} {
		p.supply(need.id, need.n)
	}
	p.route("bench", "make:field_compost", "make:field_compost", "make:guild_flaxlinen", "make:guild_flaxlinen", "make:guild_ironink")
	p.plantSquash()
	p.supply("fern", 1)
	for p.f.Beds["farm"].Due > p.f.Elapsed {
		p.turn("")
	}
	p.route("farm", "market")
	p.checkpoint("Paper mill funding")

	act := func(i int) {
		p.t.Helper()
		if len(p.v.Works) == 0 || len(p.v.Works[0].Options) <= i || p.v.Works[0].Options[i].Blocked != "" {
			p.t.Fatalf("blocked paper mill %+v", p.v.Works)
		}
		p.turn(p.v.Works[0].Options[i].Command)
	}
	before, seals := p.f.Gold, p.f.Marks["seals"]
	dew := p.f.count("dewheart")
	act(0)
	act(0)
	if p.f.count("dewheart") <= dew {
		p.fail("press failed")
	}
	p.checkpoint("Paper mill pressing")
	y := p.f.economy.Exchange.Works.Yards[0]
	if p.f.Refill[y.key()] <= p.f.Elapsed {
		p.fail("lost production cooldown")
	}
	for p.f.Refill[y.key()] > p.f.Elapsed {
		p.turn("")
	}
	act(1)
	if p.f.Gold != before-y.Gold+y.Export.Gold || p.f.Marks["seals"] != seals+1 || p.f.yardPairs(y) != 1 || p.f.localBid(p.f.material(y.Demand), y.Merchant) != y.Bid {
		p.fail("cooperative license")
	}
	p.checkpoint("Paper mill licensed")
}

func TestGuildWorks(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.Marks = map[string]int{}
	w := f.economy.Exchange.Works
	file := filepath.Join(t.TempDir(), "works.json")
	for _, y := range w.Yards {
		other := "market"
		if y.Merchant == other {
			other = "shop_alden"
		}
		f.Marks["seals"] = 0
		f.warp(f.place(y.Merchant).point)
		for id, n := range y.Build {
			f.give(id, n)
		}
		f.Gold = y.Gold - 1
		cmd := f.yardCard(y, y.Merchant, false).Options[0].Command
		reject := func(cmd string) {
			t.Helper()
			goods, marks := maps.Clone(f.Goods), maps.Clone(f.Marks)
			count := len(f.events)
			gold := f.Gold
			f.commerce(cmd)
			if f.Gold != gold || !maps.Equal(f.Goods, goods) || !maps.Equal(f.Marks, marks) || count != len(f.events) {
				t.Fatal("unauthorized or repeated action", cmd)
			}
		}
		reject(cmd)
		f.Gold++
		f.warp(f.place(other).point)
		reject(cmd)
		reject(f.yardCard(y, other, false).Options[0].Command)
		f.warp(f.place(y.Merchant).point)
		f.events = nil
		f.commerce(cmd)
		reject(cmd)
		if f.Gold != 0 || f.Marks[y.key()] != 1 || len(f.events) != 1 || f.events[0].Kind != "trade" {
			t.Fatal("opening", y.Name)
		}
		for i, job := range []yardJob{y.Process, y.Export} {
			reject(f.yardCard(y, y.Merchant, false).Options[i].Command)
			for id, n := range job.Needs {
				f.give(id, n*(w.MasterPairs+1))
			}
			f.Trades[job.Profession] = 45
			f.Marks["path:"+job.Profession] = i + 1
		}
		for pair := 0; pair <= w.MasterPairs; pair++ {
			at := y.Merchant
			if pair == w.MasterPairs {
				at = other
				f.warp(f.place(other).point)
				f.Marks["seals"] = 0
				reject(f.yardCard(y, other, false).Options[0].Command)
				f.Marks["seals"] = w.Freight * 2
			}
			before := f.count(y.Process.Output)
			extra := f.count(y.Process.Extra)
			cmd = f.yardCard(y, at, false).Options[0].Command
			f.commerce(cmd)
			reject(cmd)
			reject(f.yardCard(y, at, false).Options[1].Command)
			want := 1
			if pair == w.MasterPairs {
				want++
			}
			if f.count(y.Process.Output) != before+2 || f.count(y.Process.Extra) != extra+want {
				t.Fatal("maker bonus", y.Name, pair)
			}
			f.Elapsed += float64(y.Interval)
			reject(cmd)
			gold, seals := f.Gold, f.Marks["seals"]
			terms := f.yardTerms(y)
			cmd = f.yardCard(y, at, false).Options[1].Command
			f.commerce(cmd)
			if at != y.Merchant {
				seals -= w.Freight
			}
			if f.Gold != gold+y.Export.Gold+y.Export.Gold/2+y.Export.Gold*terms.BonusPercent/100 || f.Marks["seals"] != seals+want || f.yardPairs(y) != pair+1 {
				t.Fatal("broker payout", y.Name, pair)
			}
			f.Elapsed += float64(y.Interval)
		}
		g := f.material(y.Demand)
		if !strings.Contains(f.priceTip(g, false), f.place(y.Merchant).Name) {
			t.Fatal("price report", g.ID)
		}
		f.warp(f.place(y.Merchant).point)
		f.give(y.Demand, 1)
		before := f.Gold
		f.commerce("sell:" + g.ID)
		if f.Gold != before+y.Bid || !strings.Contains(f.frame(false).Market, fmt.Sprintf("%s %dg", g.Name, y.Bid)) {
			t.Fatal("premium sale", y.Name)
		}
	}
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	for _, y := range w.Yards {
		if g.yardPairs(y) != w.MasterPairs+1 || g.localBid(g.material(y.Demand), y.Merchant) != y.Bid {
			t.Fatal("lost license")
		}
	}
}

func TestGuildPrices(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("market").point)
	v := fieldFrame{}
	f.economyFrame(&v)
	found := false
	for _, m := range v.Shop {
		if m.ID == "iron" && strings.Contains(m.PriceTip, "8 gold") {
			found = true
		}
	}
	if !found || len(v.Works) != 5 {
		t.Fatal("missing merchant intelligence")
	}
	y := &f.economy.Exchange.Works.Yards[0]
	y.Export.Needs = map[string]int{"flaxlinen": 1, "iron": 1}
	if f.checkWorks() == nil {
		t.Fatal("accepted retail loop")
	}
}

func TestGuildWorksQuestSupplies(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	y := f.economy.Exchange.Works.Yards[0]
	f.warp(f.place(y.Merchant).point)
	f.Trades[y.Process.Profession] = 45
	f.questItem(y.key(), 1)
	f.questItem("accepted:"+memoryID("mira", 1), 1)
	f.setCount("fern", 3)
	f.setCount("flaxlinen", 2)
	quote := func() yardOffer {
		t.Helper()
		return f.yardCard(y, y.Merchant, false).Options[0]
	}
	opt := quote()
	if opt.Blocked != "" || opt.Lot == nil || !strings.Contains(opt.Lot.Detail, "A verse for Fern") || !strings.Contains(opt.Lot.Detail, "3 to 2") {
		t.Fatalf("missing supply warning %+v", opt)
	}
	if busy := f.yardCard(y, y.Merchant, true).Options[0]; busy.Blocked == "" || busy.Lot != nil {
		t.Fatal("offered review in combat", busy)
	}
	reject := func(cmd string) {
		t.Helper()
		goods, marks := maps.Clone(f.Goods), maps.Clone(f.Marks)
		before := f.Refill[y.key()]
		f.commerce(cmd)
		if !maps.Equal(f.Goods, goods) || !maps.Equal(f.Marks, marks) || f.Refill[y.key()] != before {
			t.Fatal("processed unconfirmed shift", cmd)
		}
	}
	reject(opt.Command)
	f.setCount("fern", 4)
	if quote().Lot != nil {
		t.Fatal("surplus should not require review")
	}
	reject(opt.Lot.Command)
	f.setCount("fern", 3)
	f.setCount("flaxlinen", 3)
	reject(opt.Lot.Command)
	current := quote().Lot
	if current == nil {
		t.Fatal("missing updated review")
	}
	f.commerce(current.Command)
	if f.count("fern") != 2 || f.count("flaxlinen") != 2 || f.Marks[y.key()] != 2 {
		t.Fatal("missing confirmed shift", f.Progress.Message)
	}
	f.Elapsed += float64(y.Interval)
	reject(current.Command)
	f.setCount("fern", 4)
	f.commerce(quote().Command)
	if f.count("fern") != 3 || f.Marks[y.key()] != 3 {
		t.Fatal("surplus shift failed", f.Progress.Message)
	}
}

func TestGuildWorksRouteExport(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	y := f.economy.Exchange.Works.Yards[1]
	f.warp(f.place(y.Merchant).point)
	f.Trades[y.Export.Profession] = 45
	f.questItem(y.key(), 1)
	for id, n := range y.Export.Needs {
		f.setCount(id, n)
	}
	before := f.Gold
	raw := f.yardCard(y, y.Merchant, false).Options[1]
	if raw.Blocked != "" || raw.Lot != nil {
		t.Fatal("unexpected export warning", raw)
	}
	f.questItem("route:brine", 1)
	f.questItem("supply:brine_2", supplyCollected)
	f.commerce(raw.Command)
	if f.count("reed") != 2 || f.Gold != before {
		t.Fatal("old export consumed the route supply")
	}
	offer := f.yardCard(y, y.Merchant, false).Options[1]
	if offer.Lot == nil || !strings.Contains(offer.Lot.Detail, "Night of the Lanterns") {
		t.Fatal("missing route warning", offer)
	}
	f.commerce(offer.Lot.Command)
	if f.count("reed") != 0 || f.Gold <= before {
		t.Fatal("confirmed export failed", f.Progress.Message)
	}
}

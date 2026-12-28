package main

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestExchangeSchools(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("camp").point)
	for _, prof := range f.economy.Professions {
		cmd := "school:" + prof + ":"
		f.commerce(cmd + "maker")
		if f.artisanPath(prof) != 0 {
			t.Fatal("early school", prof)
		}
		f.Trades[prof] = 20
		f.commerce(cmd + "maker")
		card := f.tradeView(prof, true)
		if !card.Choice || card.Path != "Maker" {
			t.Fatal(card)
		}
		recipe := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool {
			return r.Level == 5 && r.Profession == prof && f.economy.Exchange.exports[r.Output].ID != ""
		})
		if recipe < 0 {
			t.Fatal("no cargo", prof)
		}
		r := f.economy.Recipes[recipe]
		if f.cargoYield(r) != 2 {
			t.Fatal("missing double yield")
		}
		f.Trades[prof] = 45
		for _, s := range f.world.Sites {
			if s.Kind == r.Station {
				f.warp(s.point)
				break
			}
		}
		for k, n := range r.Needs {
			f.give(k, n)
		}
		f.commerce("make:" + r.ID)
		if f.count(r.Output) != 3 {
			t.Fatal("missing triple yield", prof)
		}
		f.Gold = 30
		f.warp(f.place("market").point)
		f.commerce(cmd + "broker")
		if f.artisanPath(prof) != 1 || f.Gold != 30 {
			t.Fatal("remote retraining")
		}
		f.warp(f.place("camp").point)
		f.commerce(cmd + "broker")
		if f.Gold != 0 || f.artisanPath(prof) != 2 || f.cargoYield(r) != 1 {
			t.Fatal("wrong path")
		}
		f.commerce(cmd + "maker")
		if f.artisanPath(prof) != 2 {
			t.Fatal("unpaid retraining")
		}
	}
}

func TestExchangeOrders(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	var done []string
	for _, q := range f.economy.Exchange.Orders {
		if q.Level != 10 {
			continue
		}
		cmd := "order:" + q.ID
		for k, n := range q.Needs {
			f.give(k, 2*n)
		}
		f.Trades[q.Profession] = 45
		f.warp(f.place("camp").point)
		f.commerce("school:" + q.Profession + ":broker")
		f.commerce(cmd)
		if f.Refill[cmd] != 0 {
			t.Fatal("remote order", q.ID)
		}
		f.warp(f.place(q.Merchant).point)
		region := f.economy.Exchange.Markets[q.Merchant].Region
		f.Marks["route:"+region] = 0
		f.commerce(cmd)
		if f.Refill[cmd] != 0 || f.orderQuote(q).Ready {
			t.Fatal("early order", q.ID)
		}
		f.questItem("route:"+region, 6)
		before, seals := f.Gold, f.Marks["seals"]
		quote := f.orderQuote(q).Charter
		f.events = nil
		f.commerce(cmd)
		f.commerce(cmd)
		if f.Gold != before+quote.GearGold || f.Marks["seals"] != seals+q.Earn*2 || len(f.events) != 1 || f.events[0].Kind != "trade" || f.orderQuote(q).Ready {
			t.Fatal("order reward or duplicate replay", q.ID)
		}
		done = append(done, q.Profession)
	}
	if len(done) != len(f.economy.Professions) || len(f.Equipment) != len(done) {
		t.Fatal("missing gear", done)
	}
	for _, item := range f.Equipment {
		if item.Rarity != "rare" {
			t.Fatal("wrong quality")
		}
	}
	file := filepath.Join(t.TempDir(), "exchange.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range done {
		if g.artisanPath(name) != 2 {
			t.Fatal("lost path")
		}
	}
	if g.Marks["seals"] != f.Marks["seals"] {
		t.Fatal("lost seals")
	}
	for _, q := range g.economy.Exchange.Orders {
		if q.Level == 10 && !strings.Contains(g.orderQuote(q).Progress, "Returns") {
			t.Fatal("lost delivery cooldown")
		}
	}
}

func TestExchangePrices(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	for key, market := range f.economy.Exchange.Markets {
		f.warp(f.place(key).point)
		v := fieldFrame{}
		f.economyFrame(&v)
		if v.Market == "" || len(v.Orders) < 3 {
			t.Fatal("missing local market", key)
		}
		for _, good := range v.Shop {
			f.Gold = good.Value
			f.events = nil
			f.commerce("buy:" + good.ID)
			if f.Gold != 0 || len(f.events) != 1 {
				t.Fatal("purchase mismatch", key, good)
			}
			held := f.count(good.ID)
			f.commerce("sell:" + good.ID)
			if market.bid(f.material(good.ID)) == 0 {
				if f.Gold != 0 || len(f.events) != 1 || f.count(good.ID) != held {
					t.Fatal("nonreturnable item sold", key, good)
				}
				continue
			}
			if f.Gold != market.bid(f.material(good.ID)) || f.Gold >= good.Value || len(f.events) != 2 {
				t.Fatal("sale mismatch", key, good)
			}
		}
		for _, q := range f.economy.Exchange.Orders {
			if q.Merchant != key || q.Cost == 0 {
				continue
			}
			f.Marks["seals"] = 0
			before := f.count(q.Returning)
			f.commerce("order:" + q.ID)
			if before != f.count(q.Returning) {
				t.Fatal("free exchange")
			}
			f.questItem("seals", q.Cost)
			f.commerce("order:" + q.ID)
			if f.count(q.Returning) != before+q.Count || f.Marks["seals"] != 0 {
				t.Fatal("barter failed")
			}
		}
	}
	f.economy.Exchange.Markets["clinker_trade"].Bid["potion"] = 4
	if err := f.checkExchange(); err == nil {
		t.Fatal("buy, brew, resale exploit")
	}
}

func TestWildernessTradeReview(t *testing.T) {
	f := fresh(t)
	orders := f.economy.Exchange.Orders
	q := orders[slices.IndexFunc(orders, func(q commission) bool { return q.ID == "brin_sample" })]
	regions := f.wild.Regions
	r := regions[slices.IndexFunc(regions, func(r wildRegion) bool { return r.ID == "clinker" })]
	s := r.Steps[slices.IndexFunc(r.Steps, func(s wildStep) bool { return s.Item == "iron" })]
	f.warp(f.place(q.Merchant).point)
	f.setCount(s.Item, 1)
	if !f.routeReply(r, "accept") || !f.orderQuote(q).Ready || f.orderQuote(q).Lot != nil {
		t.Fatal("pre-existing stock blocked", f.orderQuote(q))
	}
	f.recordRouteSupply(s.Item, s.Source)
	direct := "order:" + q.ID
	gold, seals := f.Gold, f.Marks["seals"]
	f.commerce(direct)
	if f.Gold != gold || f.Marks["seals"] != seals || !f.hasRouteSupply(s) {
		t.Fatal("trade order spent the last route item without review")
	}
	quote := f.orderQuote(q)
	if quote.Lot == nil || !strings.Contains(quote.Lot.Detail, r.Title) || !strings.Contains(quote.Lot.Detail, quote.Reward) {
		t.Fatal("missing cost or reward", quote)
	}
	f = reloadOrders(t, f)
	f.give(s.Item, 1)
	f.commerce(quote.Lot.Command)
	if f.count(s.Item) != 2 || f.Gold != gold || f.orderQuote(q).Lot != nil {
		t.Fatal("stale trade review spent changed stock")
	}
	f.commerce(direct)
	if f.count(s.Item) != 1 || !f.hasRouteSupply(s) || f.Gold != gold+q.Gold || f.Marks["seals"] != seals+q.Earn {
		t.Fatal("spare iron did not cover trade", f.Progress.Message)
	}
	f.Elapsed = f.Refill[direct]
	next := f.orderQuote(q)
	if next.Lot == nil {
		t.Fatal("second order did not warn")
	}
	f.commerce(next.Lot.Command)
	f.commerce(next.Lot.Command)
	if f.count(s.Item) != 0 || f.hasRouteSupply(s) || f.Gold != gold+2*q.Gold || f.Marks["seals"] != seals+2*q.Earn {
		t.Fatal("reviewed trade should pay once")
	}
}

func TestWorkshopMarketBids(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			if !f.storyAction("story:" + d.ID) {
				t.Fatal(f.Progress.Message)
			}
			shop := "shop_" + d.ID
			preview := f.frame(false).Workshop
			f.warp(f.place(shop).point)
			market := f.frame(false).Market
			if preview == nil || preview.Bids == "" || !strings.HasSuffix(market, preview.Bids) {
				t.Fatal("missing local bids", preview, market)
			}
			for id, price := range f.economy.Exchange.Markets[shop].Bid {
				offer := f.material(id).Name + " " + strconv.Itoa(price) + "g"
				if !strings.Contains(preview.Bids, offer) {
					t.Fatal("missing offer", offer, preview.Bids)
				}
				f.give(id, 1)
				before := f.Gold
				f.commerce("sell:" + id)
				if f.Gold-before != price {
					t.Fatal(offer, f.Progress.Message)
				}
			}
		})
	}
}

func TestWorkshopQuotes(t *testing.T) {
	f := fresh(t)
	for _, d := range f.storyDefs {
		f.warp(f.place("bench_" + d.ID).point)
		var v fieldFrame
		f.economyFrame(&v)
		if v.StationName != d.Workshop.Bench || v.Station != d.Workshop.Station {
			t.Fatal("wrong workshop", d.ID, v.StationName)
		}
		for _, r := range v.Recipes {
			if r.Station == v.Station && r.StationName != v.StationName {
				t.Fatal("wrong local name", r.ID)
			}
		}
		f.warp(f.place("shop_" + d.ID).point)
		f.give(d.Chronicle.Resource, 1)
		prev := f.Marks["seals"]
		f.commerce("order:" + d.ID + "_sample")
		if f.Marks["seals"] != prev+1 {
			t.Fatal("missing local delivery", d.ID)
		}
	}
}

func TestWorkshopBundles(t *testing.T) {
	for _, d := range fresh(t).storyDefs {
		t.Run(d.ID, func(t *testing.T) {
			f := fresh(t)
			if !f.storyAction("story:" + d.ID) {
				t.Fatal(f.Progress.Message)
			}
			orders := f.economy.Exchange.Orders
			i := slices.IndexFunc(orders, func(q commission) bool { return q.ID == d.ID+"_bundle" })
			if i < 0 || orders[i].Merchant != "shop_"+d.ID {
				t.Fatal("missing local bundle")
			}
			q := orders[i]
			prices := map[string]int{}
			for _, m := range f.economy.Materials {
				prices[m.ID] = f.localBid(m, q.Merchant)
			}
			value := func(needs map[string]int) int {
				total := 0
				for id, n := range needs {
					total += prices[id] * n
				}
				return total
			}
			for pass := 0; pass < len(prices); pass++ {
				changed := false
				for _, r := range f.economy.Recipes {
					if r.Level > q.Level || prices[r.Output] == 0 || r.Output == "potion" {
						continue
					}
					if cost := value(r.Needs); cost > prices[r.Output] {
						prices[r.Output] = cost
						changed = true
					}
				}
				if !changed {
					break
				}
			}
			if sale := value(q.Needs); q.Gold*100 < sale*105 {
				t.Fatalf("%s pays %dg against %dg selling inputs locally", q.ID, q.Gold, sale)
			}
			f.openSchool()
			if !f.hasProfession(q.Profession) {
				f.commerce("trade:learn:" + q.Profession)
			}
			f.warp(f.place(q.Merchant).point)
			for id, n := range q.Needs {
				f.setCount(id, 2*n)
			}
			cmd := "order:" + q.ID
			gold, seals := f.Gold, f.Marks["seals"]
			check := func(paid int) {
				t.Helper()
				if f.Gold != gold+paid*q.Gold || f.Marks["seals"] != seals+paid*q.Earn {
					t.Fatalf("expected %d payments, got %dg and %d seals", paid, f.Gold-gold, f.Marks["seals"]-seals)
				}
				for id, n := range q.Needs {
					if f.count(id) != (2-paid)*n {
						t.Fatalf("wrong stock after %d payments, %s ×%d", paid, id, f.count(id))
					}
				}
			}
			f.commerce(cmd)
			check(0)
			f.gainTrade(q.Profession, 5*(q.Level-1))
			if card := f.orderQuote(q); !card.Ready || card.Lot != nil {
				t.Fatal(card)
			}
			f.commerce(cmd)
			check(1)
			f.commerce(cmd)
			check(1)
			f = reloadOrders(t, f)
			check(1)
			if f.orderQuote(q).Ready || f.Refill[cmd] <= f.Elapsed {
				t.Fatal("missing bundle cooldown")
			}
			f.commerce(cmd)
			check(1)
			f.Elapsed = f.Refill[cmd]
			f.commerce(cmd)
			check(2)
		})
	}
}

func TestExchangeMiningJourney(t *testing.T) {
	if testing.Short() {
		t.Skip("full mining journey")
	}
	c := miningJourney(t)
	f := c.f
	c.turn("order:clinker_trade_barter0")
	if f.Marks["seals"] != 1 {
		c.fail("no exchange")
	}
	c.report("delivered")
}

func miningJourney(t *testing.T) *campaign {
	// Start with a level-three company. Earn every ingredient, commission
	// and guild seal using only the actions available to the player.
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.awardXP(f.rules.Levels[2])
	f.rest(&f.Progress)
	f.openSchool()
	c := campaign{t: t, f: f, low: 100, walkQuests: true}
	c.visit("camp")
	c.turn("trade:learn:Mining")
	c.turn("trade:learn:Weaving")
	if !f.hasProfession("Mining") || !f.hasProfession("Weaving") {
		c.fail("could not enroll in both charter trades")
	}
	for turn := 0; turn < 10 && f.tradeLevel("Mining") < 5; turn++ {
		for _, s := range []string{"iron", "silver", "crystal", "barrow"} {
			c.visit(s)
		}
	}
	c.report("gathered")
	t.Log("Mining level", f.tradeLevel("Mining"), "silver", f.count("silver"), "starslate", f.count("starslate"))
	c.visit("camp")
	c.turn("school:Mining:maker")
	c.visit("smith")
	c.turn("make:press_cargo_sky_alloy")
	if f.count("cargo_sky_alloy") != 2 {
		c.fail("no craft")
	}
	c.visit("market")
	c.turn("order:local_cargo_sky_alloy")
	if f.Marks["seals"] != 1 {
		c.fail("no seal")
	}
	c.visit("roads")
	c.visit("brine_down")
	c.visit("rowan_down")
	region := f.wild.Regions[2]
	for i, step := range region.Steps {
		if step.Source != "" {
			c.visit(step.Source)
		}
		c.visit(step.Site)
		c.answerWildStory(region, i)
	}
	c.visit("clinker_trade")
	c.turn("order:export_cargo_sky_alloy")
	if f.Marks["seals"] != 4 || f.count("cargo_sky_alloy") != 0 {
		c.fail("no local delivery")
	}
	return &c
}

func TestWorkshopFundingOrder(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("market").point)
	f.Trades["Weaving"] = 10
	f.Trades["Farming"] = 5
	f.Gold = 493
	f.give("weircloth", 1)
	tool := func(combat bool) toolCard {
		var v fieldFrame
		v.Combat = combat
		f.exchangeFrame(&v, "market")
		return v.Tools[0]
	}
	c := tool(false)
	if c.Progress != "7 gold short" || !strings.Contains(c.Description, "The ferryman’s sash · 26 gold") || c.Lot != nil {
		t.Fatal(c)
	}
	if strings.Contains(tool(true).Description, "Orders") {
		t.Fatal("offered during combat")
	}
	f.commerce("order:market_brocade")
	if f.Gold != 519 || tool(false).Lot == nil || strings.Contains(tool(false).Description, "Orders") {
		t.Fatal("stale offer", f.Gold, tool(false))
	}
	f.Gold = 493
	f.give("weircloth", 1)
	if strings.Contains(tool(false).Description, "Orders") {
		t.Fatal("offered during cooldown")
	}
	f.Elapsed = f.Refill["order:market_brocade"]
	if !strings.Contains(tool(false).Description, "Orders") {
		t.Fatal("missing restocked order")
	}
	f.Trades["Mining"] = 45
	f.warp(f.place("camp").point)
	f.commerce("school:Mining:broker")
	f.warp(f.place("market").point)
	f.give("starslate", 1)
	f.give("silver", 1)
	if !strings.Contains(tool(false).Description, "Mining supplies · 60 gold") {
		t.Fatal("missing higher broker payout", tool(false))
	}
	f.commerce("order:local_cargo_sky_alloy")
	if f.Gold != 553 || f.count("weircloth") != 1 {
		t.Fatal("incorrect broker payout or unrelated materials consumed", f.Gold, f.Goods)
	}
}

func TestWorkshopCharterFunding(t *testing.T) {
	f := fresh(t)
	f.Gold = 0
	f.Marks = map[string]int{}
	x := &f.economy.Exchange
	for _, name := range f.economy.Professions {
		f.Trades[name] = 5 * (x.MasterLevel - 1)
	}
	tested := 0
	for _, q := range x.Orders {
		if q.Level != x.MasterLevel {
			continue
		}
		f.Marks["route:"+x.Markets[q.Merchant].Region] = 6
		for id, n := range q.Needs {
			f.give(id, n)
		}
		var v fieldFrame
		f.exchangeFrame(&v, q.Merchant)
		card := f.orderQuote(q)
		if !card.Ready || card.Charter == nil || !strings.Contains(v.Tools[0].Description, card.Name+" (freight) · "+strconv.Itoa(card.Charter.Gold)+" gold") {
			t.Fatal(q.ID, v.Tools[0].Description, card.Progress)
		}
		for id, n := range q.Needs {
			f.take(id, n)
		}
		tested++
	}
	if tested != len(f.economy.Professions) {
		t.Fatal("missing charter", tested)
	}
}

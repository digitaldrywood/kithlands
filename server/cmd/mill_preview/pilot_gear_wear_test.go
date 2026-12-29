package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

type gearWear struct {
	name, source, wearer, replacement string
	acquired, worn, carried, benched  float64
	firstSwapWear                     float64
	firstSource                       string
}

type gearWearLog struct {
	onEquip                        func(*campaign, string)
	upgrades                       []bandUpgrade
	at, elapsed                    float64
	startGold, gold, earned, spent int
	bought, sold                   int
	items                          map[string]*gearWear
	order                          []string
}

func (c *campaign) beginRewardInput() {
	if c.wear == nil {
		c.measureGearWear()
	}
	c.wear.at, c.wear.gold = c.f.Elapsed, c.f.Gold
}

func (log *gearWearLog) reportGold(t *testing.T, label string) {
	t.Helper()
	t.Logf("%s %.1fs gold %d → %d, received %d, spent %d, goods bought %d, goods sold %d, net restock cost %d", label, log.elapsed, log.startGold, log.gold, log.earned, log.spent, log.bought, log.sold, log.bought-log.sold)
}

func (log *gearWearLog) balance(f *fieldSession, action string) {
	delta := f.Gold - log.gold
	log.gold = f.Gold
	if delta == 0 {
		return
	}
	log.earned += max(0, delta)
	log.spent += max(0, -delta)
	trade := strings.TrimPrefix(action, "lot:")
	verb, item, _ := strings.Cut(trade, ":")
	switch {
	case delta < 0 && (verb == "buy" || strings.HasPrefix(action, "reply:roost:buy:") || strings.HasPrefix(action, "reply:toll:toll_pier_") && strings.Contains(action, ":buy:")):
		log.bought -= delta
	case delta > 0 && (verb == "sell" || verb == "reserved"):
		id, _, _ := strings.Cut(item, ":")
		if f.material(id).ID != "" {
			log.sold += delta
		}
	}
}

func (c *campaign) measureGearWear() {
	c.t.Helper()
	if c.wear != nil {
		c.t.Fatal("gear wear already enabled")
	}
	log := &gearWearLog{at: c.f.Elapsed, startGold: c.f.Gold, gold: c.f.Gold, items: make(map[string]*gearWear)}
	c.wear = log
	log.observe(c, "baseline", nil)
	c.t.Cleanup(func() {
		log.reportGold(c.t, "Final")
		for _, id := range log.order {
			g := log.items[id]
			first := ""
			if g.firstSource != "" {
				first = fmt.Sprintf(", first swap after %.1fs (%.6fh) worn to %s", g.firstSwapWear, g.firstSwapWear/3600, g.firstSource)
			}
			c.t.Logf("Wear %s %s [%s] first seen %.1fs, worn %.1fs, carried unused %.1fs, benched %.1fs%s%s", id, g.name, g.source, g.acquired, g.worn, g.carried, g.benched, first, g.replacement)
		}
	})
}

func (log *gearWearLog) observe(c *campaign, action string, events []fieldEvent) {
	log.balance(c.f, action)
	if log.onEquip != nil && strings.HasPrefix(action, "equip:") {
		log.onEquip(c, strings.TrimPrefix(action, "equip:"))
	}
	dt := max(0, c.f.Elapsed-log.at)
	log.elapsed += dt
	log.at = c.f.Elapsed
	for i := range c.f.Equipment {
		item := &c.f.Equipment[i]
		g := log.items[item.ID]
		if g == nil {
			source := "baseline"
			if strings.HasPrefix(action, "vault:withdraw:") {
				source = "vault"
			} else if action != "baseline" {
				source = c.gearSource(*item, action, events)
			}
			g = &gearWear{name: c.f.fitted(*item).Name, source: source, acquired: log.at}
			log.items[item.ID] = g
			log.order = append(log.order, item.ID)
			g.wearer = item.OwnerID
			continue
		}
		if g.wearer == "" && item.OwnerID != "" && item.Equipped && g.source != "baseline" {
			log.recordBandUpgrade(c, *item, g.source)
		}
		if g.wearer != "" && item.OwnerID == "" {
			for j := range c.f.Equipment {
				next := &c.f.Equipment[j]
				if next.OwnerID != g.wearer || next.Slot != item.Slot {
					continue
				}
				detail := ""
				for _, shown := range c.v.Inventory {
					if shown.ID == next.ID && shown.GearDetails != nil && shown.Change != nil {
						detail = " (" + rewardComparison(shown.Change) + ")"
						break
					}
				}
				source := ""
				if record := log.items[next.ID]; record != nil {
					source = record.source
				} else {
					source = c.gearSource(*next, action, events)
				}
				if g.firstSource == "" {
					g.firstSwapWear, g.firstSource = g.worn, source
				}
				g.replacement = fmt.Sprintf(", last replaced by %s %s [%s] at %.1fs%s", next.ID, c.f.fitted(*next).Name, source, log.at, detail)
				break
			}
		}
		g.wearer = item.OwnerID
		switch {
		case item.Equipped:
			g.worn += dt
		case g.wearer != "":
			g.benched += dt
		default:
			g.carried += dt
		}
	}
}

func TestPilotGearWear(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("smith").point)
	f.give("iron", 4)
	c := campaign{t: t, f: f, low: 100}
	c.measureGearWear()
	c.tick("make:oreblade")
	first := f.Equipment[0].ID
	c.tick("")
	c.tick("equip:" + first)
	c.tick("make:oreblade")
	second := f.Equipment[1].ID
	c.tick("")
	c.tick("equip:" + second)
	c.tick("")
	a, b := c.wear.items[first], c.wear.items[second]
	if len(c.wear.items) != 2 || a.source != "craft" || a.firstSource != "craft" || math.Abs(a.firstSwapWear-.3) > 1e-6 || !strings.Contains(a.replacement, second) || !strings.Contains(a.replacement, "(") || math.Abs(a.worn-.3) > 1e-6 || math.Abs(a.carried-.3) > 1e-6 || math.Abs(b.worn-.2) > 1e-6 || math.Abs(b.carried-.1) > 1e-6 {
		t.Fatalf("wrong wear totals: %+v / %+v", a, b)
	}
}

func TestPilotRestock(t *testing.T) {
	f := fresh(t)
	f.Foes = nil
	f.warp(f.place("market").point)
	f.Gold = 60
	c := campaign{t: t, f: f, low: 100}
	c.tick("buy:mint")
	price, ok := f.ask(f.economy.Exchange.Markets["market"], "mint")
	mint := f.material("mint")
	mint.Value = price
	lot := f.goodsLot(mint, "market", "buy", 0)
	if !ok || lot == nil || 60-f.Gold != price {
		t.Fatal("missing mint offer", f.Progress.Message)
	}
	c.tick(lot.Command)
	c.tick(lot.Command)
	paid := (1 + lot.quantity) * price
	bid := f.localBid(f.material("mint"), "market")
	c.tick("sell:mint")
	log := c.wear
	if bid <= 0 || log == nil || log.startGold != 60 || log.gold != 60-paid+bid || log.bought != paid || log.sold != bid || log.earned != bid || log.spent != paid {
		t.Fatalf("incorrect net restock spend %+v, %s", log, f.Progress.Message)
	}
}

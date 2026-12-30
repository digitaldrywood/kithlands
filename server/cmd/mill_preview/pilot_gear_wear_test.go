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
	onEquip                                func(*campaign, string)
	upgrades                               []bandUpgrade
	at, elapsed                            float64
	startGold, gold, earned, spent         int
	bought, sold                           int
	supplies, gear, tuition, mounts, tools int
	installed                              int
	stock                                  []int
	equipment                              int
	items                                  map[string]*gearWear
	order                                  []string
}

func (c *campaign) beginRewardInput(action string) {
	if c.wear == nil {
		c.measureGearWear()
	}
	c.wear.at, c.wear.gold = c.f.Elapsed, c.f.Gold
	c.wear.stock = c.wear.stock[:0]
	if action != "" {
		c.wear.captureStock(c.f)
	}
}

func installedTools(f *fieldSession) int {
	n := 0
	for i := range f.economy.Exchange.Works.Yards {
		if f.Marks[f.economy.Exchange.Works.Yards[i].toolMark()] > 0 {
			n++
		}
	}
	return n
}

func (log *gearWearLog) captureStock(f *fieldSession) {
	log.installed = installedTools(f)
	log.equipment = len(f.Equipment)
	log.stock = log.stock[:0]
	for i := range f.economy.Materials {
		log.stock = append(log.stock, f.count(f.economy.Materials[i].ID))
	}
}

func (log *gearWearLog) spendDetail() string {
	return fmt.Sprintf("recovery=%d materials=%d gear=%d mounts=%d training=%d tools=%d other=%d", log.supplies, log.bought-log.supplies, log.gear, log.mounts, log.tuition, log.tools, log.spent-log.bought-log.gear-log.mounts-log.tuition-log.tools)
}

func (log *gearWearLog) charge(f *fieldSession, action string, cost int) {
	switch {
	case strings.HasPrefix(action, "mount:buy:"), strings.HasPrefix(action, "reply:toll:") && strings.Contains(action, ":post:buy:"), strings.HasPrefix(action, "reply:toll:"+reinPrefix+"post:buy:"), strings.HasPrefix(action, "reply:toll:"+reinPrefix+"post:fit:"):
		log.mounts += cost
	case strings.HasPrefix(action, "reply:toll:") && strings.Contains(action, ":buy:supper:"):
		log.bought += cost
		log.supplies += cost
	case strings.HasPrefix(action, "trade:train:"):
		log.tuition += cost
	case len(log.stock) == 0:
		return
	case installedTools(f) > log.installed:
		log.tools += cost
	case strings.HasPrefix(action, "reply:toll:") && (strings.Contains(action, ":restore:") || strings.Contains(action, ":grip:")) || len(f.Equipment) > log.equipment || strings.HasPrefix(action, "reply:toll:"+f.secondToll.mint.Order.Site+":recut:"):
		log.gear += cost
	default:
		for i, n := range log.stock {
			m := &f.economy.Materials[i]
			if f.count(m.ID) <= n {
				continue
			}
			log.bought += cost
			if m.Use == "Eat" || m.Use == "Drink" || m.Use == "Bandage" || m.RestoreMana > 0 || m.ID == "potion" {
				log.supplies += cost
			}
			return
		}
	}
}

func (log *gearWearLog) reportGold(t *testing.T, label string) {
	t.Helper()
	t.Logf("%s %.1fs gold %d → %d, received %d, spent %d, goods bought %d, goods sold %d, net goods cost %d, spending %s", label, log.elapsed, log.startGold, log.gold, log.earned, log.spent, log.bought, log.sold, log.bought-log.sold, log.spendDetail())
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
	case delta < 0:
		log.charge(f, action, -delta)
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

func TestJourneySpending(t *testing.T) {
	f := fresh(t)
	f.Gold = 200
	log := gearWearLog{gold: f.Gold}
	debit := func(action, item string, n int) {
		log.captureStock(f)
		f.Gold -= n
		if item != "" {
			f.give(item, 1)
		}
		log.balance(f, action)
	}
	debit("reply:toll:"+coalStall+":buy", "sage_wrap", 3)
	debit("reply:toll:"+coalScales+":assay:buy:alden", "silver", 18)
	debit("reply:toll:"+shoalBooth+":pin:lining:alden", "fern", 12)
	debit("reply:toll:"+boltPrefix+"ward:bolt:8:finish:mira", "moss", 15)
	debit("reply:toll:"+boltPrefix+"ward:bolt:9:buy:water", "water", 2)
	debit("trade:train:Cooking:0:alden", "", 3)
	debit("mount:buy:alden", "", 100)
	debit("service", "", 4)
	log.captureStock(f)
	f.Equipment = append(f.Equipment, fieldItem{ID: "test-cloak"})
	f.Gold -= 20
	log.balance(f, "reply:toll:gear:buy:cloak")
	if log.spent != 177 || log.bought != 50 || log.spendDetail() != "recovery=5 materials=45 gear=20 mounts=100 training=3 tools=0 other=4" {
		t.Fatal(log.spendDetail(), log.spent, log.bought)
	}
}

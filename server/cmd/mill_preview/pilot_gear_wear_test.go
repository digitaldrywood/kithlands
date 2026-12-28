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
}

type gearWearLog struct {
	at    float64
	items map[string]*gearWear
	order []string
}

func (c *campaign) measureGearWear() {
	c.t.Helper()
	if c.wear != nil {
		c.t.Fatal("gear wear already enabled")
	}
	log := &gearWearLog{at: c.f.Elapsed, items: make(map[string]*gearWear)}
	c.wear = log
	log.observe(c, "baseline", nil)
	c.t.Cleanup(func() {
		for _, id := range log.order {
			g := log.items[id]
			c.t.Logf("Wear %s %s [%s] first seen %.1fs, worn %.1fs, carried unused %.1fs, benched %.1fs%s", id, g.name, g.source, g.acquired, g.worn, g.carried, g.benched, g.replacement)
		}
	})
}

func (log *gearWearLog) observe(c *campaign, action string, events []fieldEvent) {
	dt := c.f.Elapsed - log.at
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
				g.replacement = fmt.Sprintf(", last replaced by %s %s at %.1fs%s", next.ID, c.f.fitted(*next).Name, log.at, detail)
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
	if len(c.wear.items) != 2 || a.source != "craft" || !strings.Contains(a.replacement, second) || !strings.Contains(a.replacement, "(") || math.Abs(a.worn-.3) > 1e-6 || math.Abs(a.carried-.3) > 1e-6 || math.Abs(b.worn-.2) > 1e-6 || math.Abs(b.carried-.1) > 1e-6 {
		t.Fatalf("wrong wear totals: %+v / %+v", a, b)
	}
}

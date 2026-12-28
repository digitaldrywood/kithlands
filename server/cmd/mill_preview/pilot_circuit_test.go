package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type patrolCircuit struct {
	*campaign
	seen  map[string]bool
	goods map[string]int
}

func (p *patrolCircuit) pickup() bool {
	for _, pile := range p.v.Loot {
		if p.seen[pile.ID] || !strings.HasPrefix(pile.ID, "drop-") {
			continue
		}
		if !pile.Near {
			p.turn("approach-loot:" + pile.ID)
			for range 30 {
				if p.v.Combat || p.f.lootWalk == nil {
					break
				}
				p.turn("")
			}
			if p.v.Combat {
				return true
			}
		}
		if slices.ContainsFunc(p.f.Drops, func(d lootPile) bool { return d.ID == pile.ID }) {
			p.turn("loot:" + pile.ID + ":all")
		}
		if slices.ContainsFunc(p.f.Drops, func(d lootPile) bool { return d.ID == pile.ID }) {
			p.fail("unclaimed " + pile.ID)
		}
		p.pilesTaken++
		p.lootGold += pile.Gold
		for _, item := range pile.Items {
			p.goods[item.ID] += item.Quantity
		}
		return true
	}
	return false
}

func (p *patrolCircuit) leg(id string, goal point) {
	c := p.campaign
	for range 250 {
		if c.wipes != 0 {
			c.fail("wipe approaching " + id)
		}
		if c.v.Combat {
			c.fight()
			continue
		}
		if p.pickup() {
			continue
		}
		if id != "" && len(c.f.path) == 0 && c.f.anchor().dist(goal) > 2 {
			(&homelandPilot{c: c}).recover()
		}
		if c.v.Combat {
			continue
		}
		if e := c.f.foe(id); e != nil && e.point.dist(c.f.anchor()) < 10 {
			c.turn("engage:" + id)
			continue
		}
		if c.f.anchor().dist(goal) < 2 && c.f.foe(id) == nil {
			return
		}
		if len(c.f.path) == 0 {
			c.input(fieldCommand{Go: true, point: goal})
		} else {
			c.turn("")
		}
	}
	c.fail("no path or target at " + id)
}

func TestPilotCircuit(t *testing.T) {
	root := os.Getenv("KITHLANDS_CIRCUIT_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_CIRCUIT_DIR to earned Yard lift and Drydock tiller saves for solo and trio")
	}
	dir := trialBandDir(t)
	for _, route := range []struct {
		region string
		bunk   string
		camps  []string
	}{
		{"yard", "coal_dorm", []string{"yard_cowl", "yard_clinker", "yard_jaw", "yard_light"}},
		{"ship", "shoal_bunk", []string{"shoal_darter", "shoal_bloom", "shoal_gang", "shoal_rat"}},
	} {
		for _, size := range []string{"solo", "trio"} {
			name := route.region + "-" + size
			t.Run(name, func(t *testing.T) {
				b, err := os.ReadFile(filepath.Join(root, name+".json"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(t.TempDir(), "journey.json")
				if err := os.WriteFile(path, b, 0600); err != nil {
					t.Fatal(err)
				}
				g := testGame(t)
				g.chooseFounder = true
				f, err := g.newField(dir, path)
				if err != nil {
					t.Fatal(err)
				}
				c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, low: 100}
				p := patrolCircuit{c, map[string]bool{}, map[string]int{}}
				for _, d := range f.Drops {
					p.seen[d.ID] = true
				}
				start := f.place(route.bunk).point
				if (size == "solo" && len(c.v.Party) != 1) || (size == "trio" && len(c.v.Party) != 3) || (route.region == "yard" && c.v.Level != 17) || (route.region == "ship" && c.v.Level != 19) {
					t.Fatal("wrong campaign checkpoint")
				}
				goals := map[string]point{}
				for _, patrol := range f.world.Patrols {
					goals[patrol.ID] = patrol.point
				}
				begin, xp, gold, jobs := f.Elapsed, f.Progress.XP, f.Gold, len(f.PaidQuests)
				stock := map[string]int{}
				for _, id := range []string{"ration", "water", "potion", "bandage"} {
					stock[id] = f.count(id)
				}
				defer func() {
					seconds := f.Elapsed - begin
					cost := 0
					for id, n := range stock {
						stock[id] = n + p.goods[id] - f.count(id)
						cost += stock[id] * f.economy.Vendor[id]
					}
					t.Logf("%s %.1fs %.1fs combat %.0fm XP %d→%d (%.1f/min), gold +%d net restock %d (%.2f/min), %d kills %d/%d piles %d gear, consumed %v loot %v, HP min %d%% downs %d wipes %d", name, seconds, float64(c.combat)*fieldPulse.Seconds(), c.walked, xp, f.Progress.XP, 60*float64(f.Progress.XP-xp)/seconds, f.Gold-gold, f.Gold-gold-cost, 60*float64(f.Gold-gold-cost)/seconds, c.kills, c.pilesTaken, c.droppedPiles, c.gearDropped, stock, p.goods, c.low, c.downs, c.wipes)
				}()
				for lap := 1; lap <= 3; lap++ {
					now, wins, earned, coins := f.Elapsed, c.kills, f.Progress.XP, f.Gold
					for i, id := range route.camps {
						goal, ok := goals[id]
						if !ok {
							t.Fatal("unknown camp", id)
						}
						p.leg(id, goal)
						if i == 1 && len(c.v.Party) == 1 && c.v.Party[0].HP*5 < c.v.Party[0].MaxHP*4 {
							p.leg("", start)
							c.visit(route.bunk)
						}
					}
					p.leg("", start)
					c.visit(route.bunk)
					if c.wipes != 0 || c.v.Party[0].HP != c.v.Party[0].MaxHP {
						c.fail("failed rest at " + route.bunk)
					}
					t.Logf("%s lap %d %.1fs %d kills %d XP %d gold", name, lap, f.Elapsed-now, c.kills-wins, f.Progress.XP-earned, f.Gold-coins)
				}
				if c.kills == 0 || len(f.PaidQuests) != jobs || c.pilesTaken != c.droppedPiles || c.lootGold != f.Gold-gold {
					c.fail("unreconciled circuit")
				}
			})
		}
	}
}

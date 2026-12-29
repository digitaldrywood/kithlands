package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type slotAudit struct {
	before   map[string]gearLoadout
	upgrades map[string][]string
}

func (a *slotAudit) equip(c *campaign, id string) {
	i := slices.IndexFunc(c.v.Inventory, func(item fieldItem) bool { return item.ID == id })
	if i < 0 {
		c.fail("no preview " + id)
	}
	shown := c.v.Inventory[i]
	hero := c.f.wearer(shown)
	now := c.f.rewardLoadout(c.f.hero(hero))
	prior := a.before[hero]
	g := now.worn[shown.Slot]
	if g.ID != id || shown.GearDetails == nil || shown.Change == nil {
		c.fail("unusable gear advice " + id)
	}
	d := shown.Change
	b, v := c.f.loadoutBonus(prior), c.f.gearBonus(hero)
	if d.Power != v.Power-b.Power || d.Armor != v.Armor-b.Armor || d.Mana != v.Mana-b.Mana || d.Haste != now.haste-prior.haste || d.Ward != now.ward-prior.ward {
		c.fail("false stat preview " + id + " " + rewardComparison(d))
	}
	key := hero + "/" + g.Slot
	if bandImprovement(d) && c.wear.items[id].source != "baseline" {
		a.upgrades[key] = append(a.upgrades[key], id)
	}
	c.t.Logf("Fit %s L%d at %.1fs %s to %s %s", key, g.Level, c.wear.elapsed, prior.worn[g.Slot].ID, g.ID, rewardComparison(d))
	a.before[hero] = now
}

func TestEarnedLongevity(t *testing.T) {
	root := os.Getenv("KITHLANDS_RESERVE_DIR")
	if root == "" {
		t.Skip("set KITHLANDS_RESERVE_DIR to the solo183.json and trio183.json directory")
	}
	dir := trialBandDir(t)
	for side, name := range []string{"solo", "trio"} {
		t.Run(name, func(t *testing.T) {
			p, hold := reservePilot(t, filepath.Join(root, name+"183.json"), dir)
			if p.f.Progress.Size != 1+side*2 || !p.f.done("salt_wages") || p.f.done("shoal_writ") {
				t.Fatal("expected post-Mint campaign")
			}
			a := slotAudit{map[string]gearLoadout{}, map[string][]string{}}
			heroes := p.f.Lineup[:p.f.Progress.Size]
			for _, id := range heroes {
				a.before[id] = p.f.rewardLoadout(p.f.hero(id))
			}
			p.wear.onEquip = a.equip
			p.collectNearby = true
			leads := map[string]int{}
			if side == 1 {
				leads["shoal_chain"], leads["shoal_reef"] = 1, 2
			}
			pilotShoalLeads(p, dir, side, leads)
			pilotLightship(p, dir, 0)
			trialCheckpoint(p, dir)
			reserveGear(p, hold)
			if p.v.Level != 20 || p.wipes > 0 || p.f.done("shoal_master") {
				p.fail("nonelite route incomplete")
			}
			chest := p.f.PaidQuests["shoal_call"]
			if chest.GearID == "" || !slices.Contains(a.upgrades[chest.GearHeroID+"/body"], chest.GearID) || p.wear.items[chest.GearID].worn < 60 {
				p.fail("harness was not a sustained upgrade")
			}
			for _, hero := range heroes {
				kit := p.f.rewardLoadout(p.f.hero(hero))
				var empty, stale, changed []string
				for _, slot := range p.f.economy.GearSlots {
					key := hero + "/" + slot.ID
					item := kit.worn[slot.ID]
					if item.ID == "" {
						empty = append(empty, slot.ID)
						continue
					}
					if len(a.upgrades[key]) == 0 {
						stale = append(stale, slot.ID)
						continue
					}
					changed = append(changed, slot.ID)
					for _, id := range a.upgrades[key] {
						r := p.wear.items[id]
						t.Logf("Tenure %s %s %s %.1fs worn", key, id, r.source, r.worn)
						if r.firstSource != "" && r.firstSwapWear < 60 {
							t.Logf("Early replacement %s %s after %.1fs", key, id, r.firstSwapWear)
						}
					}
				}
				t.Logf("Coverage %s improved %v unchanged %v empty %v", hero, changed, stale, empty)
			}
			t.Logf("Journey %.1fs %d kills %d piles %d gear drops %d downs", p.wear.elapsed, p.kills, p.pilesTaken, p.gearDropped, p.downs)
		})
	}
}

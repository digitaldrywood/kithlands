package main

import "fmt"

// One per active role. Keep the raw totals for replacing a piece before
// applying diminishing returns and set thresholds.
type gearLoadout struct {
	raw    gearStats
	counts map[string]int
	worn   map[string]fieldItem
}

func (k *gearLoadout) add(g fieldItem) {
	k.raw.Power += g.Power
	k.raw.Armor += g.Armor
	k.raw.Mana += g.Mana
	if g.SetName != "" {
		if k.counts == nil {
			k.counts = map[string]int{}
		}
		k.counts[g.SetName]++
	}
}
func (f *fieldSession) ratedGear(raw gearStats) gearStats {
	r := f.economy.Artifice
	return gearStats{Power: gearRating(raw.Power, r.PowerKnee), Armor: gearRating(raw.Armor, r.ArmorKnee), Mana: gearRating(raw.Mana, r.ManaKnee)}
}

type gearChange struct {
	Power int    `json:"power"`
	Armor int    `json:"armor"`
	Mana  int    `json:"mana"`
	Gain  string `json:"gain,omitempty"`
	Loss  string `json:"loss,omitempty"`
}

func (f *fieldSession) comparison(g fieldItem, kit *gearLoadout) *gearChange {
	var raw gearStats
	var old fieldItem
	var counts map[string]int
	if kit != nil {
		raw = kit.raw
		old = kit.worn[g.Slot]
		counts = kit.counts
	}
	before := f.ratedGear(raw)
	raw.Power += g.Power - old.Power
	raw.Armor += g.Armor - old.Armor
	raw.Mana += g.Mana - old.Mana
	after := f.ratedGear(raw)
	d := &gearChange{Power: after.Power - before.Power, Armor: after.Armor - before.Armor, Mana: after.Mana - before.Mana}
	if g.SetName != old.SetName {
		for _, tier := range f.economy.Sets[old.SetName] {
			if counts[old.SetName] == tier.Pieces {
				d.Power -= tier.Power
				d.Armor -= tier.Armor
				d.Mana -= tier.Mana
				d.Loss = fmt.Sprintf("%s %dpc", old.SetName, tier.Pieces)
			}
		}
		for _, tier := range f.economy.Sets[g.SetName] {
			if counts[g.SetName]+1 == tier.Pieces {
				d.Power += tier.Power
				d.Armor += tier.Armor
				d.Mana += tier.Mana
				d.Gain = fmt.Sprintf("%s %dpc", g.SetName, tier.Pieces)
			}
		}
	}
	return d
}

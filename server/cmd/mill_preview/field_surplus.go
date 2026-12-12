package main

import (
	"fmt"
	"slices"
	"strings"
)

// A retained loadout or player investment always requires an individual sale.
func (g fieldItem) protected() bool {
	return g.Locked || g.PackID != "" || g.OwnerID != "" || g.Upgrade > 0 || g.Gem != "" || g.Enchant != "" || g.Equipped
}

// A higher sum must not erase a different build. An alternative has to
// match or beat every stat and preserve the same set, material and slot.
func (g fieldItem) covers(other fieldItem) bool {
	return g.Power >= other.Power && g.Armor >= other.Armor && g.Mana >= other.Mana &&
		(g.Power > other.Power || g.Armor > other.Armor || g.Mana > other.Mana || g.Value >= other.Value)
}

func (f *fieldSession) surplus() []string {
	type group struct{ Role, Slot, Material, Set string }
	best := map[group][]fieldItem{}
	keep := map[string]bool{}
	for _, g := range f.Equipment {
		if g.protected() {
			continue
		}
		k := group{g.Role, g.Slot, g.ArmorType, g.SetName}
		options := best[k]
		if slices.ContainsFunc(options, func(other fieldItem) bool { return other.covers(g) }) {
			continue
		}
		options = slices.DeleteFunc(options, func(other fieldItem) bool {
			if !g.covers(other) {
				return false
			}
			delete(keep, other.ID)
			return true
		})
		best[k] = append(options, g)
		keep[g.ID] = true
	}
	ids := []string{}
	for _, g := range f.Equipment {
		if g.protected() || keep[g.ID] {
			continue
		}
		switch g.Rarity {
		case "common", "uncommon", "rare", "epic":
			ids = append(ids, g.ID)
		}
		if len(ids) >= 10 {
			break
		}
	}
	return ids
}

func (f *fieldSession) sellPreview(list string) {
	ids := f.surplus()
	if len(ids) == 0 || list != strings.Join(ids, ",") {
		f.Progress.Message = "Inventory changed. Review the new offer."
		return
	}
	total := 0
	f.Equipment = slices.DeleteFunc(f.Equipment, func(g fieldItem) bool {
		if !slices.Contains(ids, g.ID) {
			return false
		}
		total += g.Value
		return true
	})
	f.tradeEvent("trade")
	f.Gold += total
	f.questItem("sell", len(ids))
	f.Progress.Message = fmt.Sprintf("Sold %d pieces • +%d gold", len(ids), total)
}

// If all ingredients can be bought in town, the merchant bids less for the
// finished piece than the price of the bundle. Gathered ore keeps its value.
func (f *fieldSession) craftPrice(r fieldRecipe, g *fieldItem) {
	if cost := f.recipeCost(r); cost > 0 {
		g.Value = min(g.Value, max(1, cost-1))
	}
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

// A retained loadout or player investment always requires an individual sale.
func (g fieldItem) protected() bool {
	return g.PackID != "" || g.OwnerID != "" || g.Upgrade > 0 || g.Gem != "" || g.Enchant != "" || g.Equipped
}

// Never offer equipped gear, legendary or artifact finds, or the strongest
// unequipped backup in each role and slot. Include the actual instance ids,
// not item names, so matching affixes cannot sell the wrong piece.
func (f *fieldSession) surplus() []string {
	type group struct{ Role, Slot, Material string }
	best := map[group]fieldItem{}
	for _, g := range f.Equipment {
		if g.protected() {
			continue
		}
		k := group{g.Role, g.Slot, g.ArmorType}
		prev := best[k]
		score := g.Power + g.Armor + g.Mana
		before := prev.Power + prev.Armor + prev.Mana
		if prev.ID == "" || score > before || score == before && g.Value > prev.Value {
			best[k] = g
		}
	}
	ids := []string{}
	for _, g := range f.Equipment {
		if g.protected() || best[group{g.Role, g.Slot, g.ArmorType}].ID == g.ID {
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
	f.Gold += total
	f.questItem("sell", len(ids))
	f.Progress.Message = fmt.Sprintf("Sold %d pieces • +%d gold", len(ids), total)
}

// If all ingredients can be bought in town, the merchant bids less for the
// finished piece than the price of the bundle. Gathered ore keeps its value.
func (f *fieldSession) craftPrice(r fieldRecipe, g *fieldItem) {
	cost := 0
	for id, n := range r.Needs {
		price, ok := f.economy.Vendor[id]
		if !ok {
			return
		}
		cost += price * n
	}
	g.Value = min(g.Value, max(1, cost-1))
}

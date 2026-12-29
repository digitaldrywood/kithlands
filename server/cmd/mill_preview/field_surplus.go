package main

import (
	"fmt"
	"slices"
	"strings"
)

// A retained loadout or player investment always requires an individual sale.
func (g fieldItem) protected() bool {
	return g.Reworks > 0 || g.Relic != "" || g.Locked || g.PackID != "" || g.OwnerID != "" || g.Upgrade > 0 || g.Gem != "" || g.Enchant != "" || g.Equipped
}

// A higher sum must not erase a different build. An alternative has to
// match or beat every stat and preserve the same set, material and slot.
func (g fieldItem) covers(other fieldItem) bool {
	if max(1, g.Minimum) > max(1, other.Minimum) || g.Haste < other.Haste || g.Ward < other.Ward {
		return false
	}
	p, a := g.powerRating()-other.powerRating(), g.armorRating()-other.armorRating()
	return p >= 0 && a >= 0 && g.Mana >= other.Mana && (p > 0 || a > 0 || g.Mana > other.Mana || g.Haste > other.Haste || g.Ward > other.Ward || g.Value >= other.Value)
}

func (f *fieldSession) oneTimeReward(g fieldItem) string {
	if g.ID == mintWeaponID {
		return "The Mint takes only one weapon order. Selling it ends all refits."
	}
	if g.Heirloom != "" {
		return "This is a one-time homecoming heirloom."
	}
	if strings.HasPrefix(g.ID, errandGearID("")) {
		return "This is a one-time starter quest reward."
	}
	if f.companionKeepsake(g) != nil {
		return "This is a one-time companion reward."
	}
	for _, paid := range f.PaidQuests {
		if g.ID != "" && paid.GearID == g.ID {
			return "This is a one-time reward from " + paid.Name + "."
		}
	}
	return ""
}

func (f *fieldSession) surplus() []string {
	type group struct{ Role, Slot, Material, Set string }
	best := map[group][]fieldItem{}
	keep := map[string]bool{}
	for _, g := range f.Equipment {
		if g.protected() || f.oneTimeReward(g) != "" {
			keep[g.ID] = true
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
		if keep[g.ID] {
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

func (f *fieldSession) scrapCount(ids []string) int {
	if len(ids) == 0 {
		return 0
	}
	total := 0
	for _, item := range f.Equipment {
		if slices.Contains(ids, item.ID) {
			n, blocked := f.salvage(item, false)
			if blocked != "" {
				return 0
			}
			total += n
		}
	}
	return total
}

// Both operations accept only the complete, ordered preview. Changing a
// pack, locking an item, or using an old offer invalidates the whole batch.
func (f *fieldSession) disposeBatch(list string, reclaim bool) {
	ids := f.surplus()
	if len(ids) == 0 || list != strings.Join(ids, ",") {
		f.Progress.Message = "Inventory changed. Review the new offer."
		return
	}
	n := 0
	if reclaim {
		n = f.scrapCount(ids)
		if n == 0 {
			return
		}
	}
	total := 0
	f.Equipment = slices.DeleteFunc(f.Equipment, func(g fieldItem) bool {
		if !slices.Contains(ids, g.ID) {
			return false
		}
		total += g.Value
		return true
	})
	f.dirty = true
	if reclaim {
		mat := f.economy.Artifice.Salvage
		f.give(mat, n)
		f.tradeEvent("craft")
		f.Progress.Message = fmt.Sprintf("Salvaged %d pieces • +%d %s", len(ids), n, f.material(mat).Name)
		return
	}
	f.tradeEvent("trade")
	f.Gold += total
	f.questItem("sell", len(ids))
	f.Progress.Message = fmt.Sprintf("Sold %d pieces • +%d gold", len(ids), total)
}

// If all ingredients can be bought in town, the merchant bids less for the
// finished piece than the price of the bundle. Gathered ore keeps its value.
func (f *fieldSession) craftPrice(r fieldRecipe, g *fieldItem) {
	cost := f.recipeCost(r)
	if b := &f.studiesB.braid; cost == 0 && r.Needs[b.Cloth] > 0 {
		for id, n := range r.Needs {
			price := f.economy.Exchange.floors[id]
			if id == b.Cloth {
				price = b.Price
			}
			if price <= 0 {
				return
			}
			cost += n * price
		}
	}
	if cost > 0 {
		g.Value = min(g.Value, max(1, cost-1))
	}
}

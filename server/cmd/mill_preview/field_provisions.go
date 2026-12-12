package main

import "fmt"

// Packed food is a single company slot. Its satchel row is a projection, so
// it cannot be counted twice, sold as a commodity or consumed by a recipe.
func (f *fieldSession) packedMealCard(v *fieldFrame) {
	r, ok := f.economy.Provisions[f.PackedMeal]
	if !ok {
		return
	}
	effect := f.economy.Effects[r.Output]
	stats := gearStats{effect.Power, effect.Armor, effect.Mana}
	desc := fmt.Sprintf("Travel meal · Serve once between fights. Party gains %s for %.0f seconds. Frees the meal slot.", stats.label(), f.boonDuration(r.Profession, effect))
	for _, old := range f.economy.Provisions {
		if due := f.Buffs[old.Output]; due > f.Elapsed {
			desc += fmt.Sprintf(" Replaces %s (%.0fs left).", old.Name, due-f.Elapsed)
		}
	}
	v.Inventory = append(v.Inventory, fieldItem{ID: r.ID, Serve: "serve:" + r.ID, Name: r.Name, Description: desc, Icon: f.economy.Icons[r.Profession], Rarity: "rare", Quantity: 1})
}

func (f *fieldSession) serveMeal(id string) {
	r, ok := f.economy.Provisions[id]
	if !ok || id != f.PackedMeal {
		f.Progress.Message = "Check your packed meal."
		return
	}
	for _, other := range f.economy.Provisions {
		delete(f.Buffs, other.Output)
	}
	duration := f.boonDuration(r.Profession, f.economy.Effects[r.Output])
	f.Buffs[r.Output] = f.Elapsed + duration
	f.PackedMeal = ""
	f.Progress.Message = fmt.Sprintf("Served %s · Party fed for %.0fs", r.Name, duration)
	f.dirty = true
	f.tradeEvent("craft")
}

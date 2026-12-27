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

type supplyUse struct {
	fieldCast
	id, hero string
	origin   point
	ticks    int
}

func (f *fieldSession) stopSupply() {
	f.Progress.Message = f.supply.Cast + " interrupted."
	f.supply = supplyUse{}
}

func (f *fieldSession) startSupply(id string) {
	rule, ok := f.rules.Supplies[id]
	m := f.material(id)
	i := f.Leader
	key := "bandage:" + f.Lineup[i]
	switch {
	case !ok || rule.Seconds <= 0 || m.Use == "" || f.count(id) < 1:
		f.Progress.Message = "Check your bags."
	case f.rider != "" || f.channeling(i) || f.direction != (point{}) || len(f.path) > 0 || f.Progress.HP[i] <= 0 || f.gathering != "" || f.helping != "":
		f.Progress.Message = "Stand still and dismount first."
	case rule.Cooldown == 0 && f.inBattle():
		f.Progress.Message = "Finish the fight first."
	case rule.Cooldown > 0 && f.Cooldowns[key] > 0:
		f.Progress.Message = fmt.Sprintf("Recently bandaged · %.0fs left", f.Cooldowns[key]+.49)
	case id == "water" && f.Mana[i] >= fieldMaxMana:
		f.Progress.Message = "Mana is full."
	case id != "water" && f.Progress.HP[i] >= f.member(f.Progress, i).MaxHP:
		f.Progress.Message = "Health is full."
	default:
		if !f.take(id, 1) {
			return
		}
		if rule.Cooldown > 0 {
			f.Cooldowns[key] = float64(rule.Cooldown)
		}
		duration := float64(rule.Seconds)
		f.supply = supplyUse{fieldCast: fieldCast{m.Name, duration, duration}, hero: f.Lineup[i], id: id, origin: f.anchor()}
		f.Progress.Message = m.Name + " · Stay still"
		f.dirty = true
	}
}

func (f *fieldSession) advanceSupply(dt float64) {
	a := &f.supply
	i := f.Leader
	rule := f.rules.Supplies[a.id]
	if f.departed() || a.hero != f.Lineup[i] || f.Progress.HP[i] <= 0 || f.anchor().dist(a.origin) > .01 || f.rider != "" || rule.Cooldown == 0 && f.inBattle() {
		f.stopSupply()
		return
	}
	a.Remaining = max(0, a.Remaining-dt)
	ticks := min(rule.Seconds, int(a.Duration-a.Remaining+1e-7))
	if ticks <= a.ticks {
		return
	}
	if a.id == "water" {
		f.Mana[i] = min(fieldMaxMana, f.Mana[i]+float64(ticks-a.ticks)*fieldMaxMana*float64(rule.Percent)/(100*a.Duration))
	} else {
		total := (f.member(f.Progress, i).MaxHP*rule.Percent + 50) / 100
		f.restoreHealth(i, i, total*ticks/rule.Seconds-total*a.ticks/rule.Seconds, true, "")
	}
	a.ticks = ticks
	f.dirty = true
	if ticks == rule.Seconds {
		f.Progress.Message = a.Cast + " finished."
		f.supply = supplyUse{}
	}
}

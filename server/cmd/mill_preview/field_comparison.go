package main

import "fmt"

// One per active role. Keep the raw totals for replacing a piece before
// applying diminishing returns and set thresholds.
type gearLoadout struct {
	wearerArmor *int
	haste, ward int
	raw         gearStats
	counts      map[string]int
	worn        map[string]fieldItem
}

func (k *gearLoadout) add(g fieldItem) {
	k.raw.Power += g.powerRating()
	k.raw.Armor += g.armorRating()
	k.haste += g.Haste
	k.ward += g.Ward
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
	Protection string `json:"protection,omitempty"`
	Haste      int    `json:"haste,omitempty"`
	Ward       int    `json:"ward,omitempty"`
	Power      int    `json:"power"`
	Armor      int    `json:"armor"`
	Mana       int    `json:"mana"`
	Gain       string `json:"gain,omitempty"`
	Loss       string `json:"loss,omitempty"`
}

func (d *gearChange) noGain() bool {
	return d.Gain == "" && max(d.Power, d.Armor, d.Mana, d.Haste, d.Ward) <= 0
}

func (d *gearChange) hasLoss() bool {
	return d.Loss != "" || min(d.Power, d.Armor, d.Mana, d.Haste, d.Ward) < 0
}

// Compare an unowned piece against its active role, before ratedView adds
// primary attributes to the displayed values. Only call on fresh view copies.
func (f *fieldSession) compareGear(g *fieldItem, kit *gearLoadout) {
	if g.OwnerID != "" {
		return
	}
	g.Requirement = f.requirement(*g)
	if g.Requirement == "" && !g.Equipped {
		g.Change = f.comparison(*g, kit)
	}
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
	raw.Power += g.powerRating() - old.powerRating()
	raw.Armor += g.armorRating() - old.armorRating()
	raw.Mana += g.Mana - old.Mana
	after := f.ratedGear(raw)
	d := &gearChange{Haste: g.Haste - old.Haste, Ward: g.Ward - old.Ward, Power: after.Power - before.Power, Armor: after.Armor - before.Armor, Mana: after.Mana - before.Mana}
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
	if g.Slot == "charm" {
		from, to := f.charmEffect(old), f.charmEffect(g)
		if from != to {
			d.Loss = combineBenefits(d.Loss, from)
			d.Gain = combineBenefits(d.Gain, to)
		}
	}
	if g.ID != old.ID && (g.ID == mintWeaponID || old.ID == mintWeaponID) && f.Marks[mintGrip] != 0 {
		effect := f.secondToll.mint.Order.Grip.effect(f.Marks[mintGrip])
		if old.ID == mintWeaponID {
			d.Loss = combineBenefits(d.Loss, effect)
		} else {
			d.Gain = combineBenefits(d.Gain, effect)
		}
	}
	if kit != nil && kit.wearerArmor != nil && d.Armor != 0 {
		d.Protection = protectionPreview(*kit.wearerArmor, d.Armor)
	}
	return d
}

func combineBenefits(set, effect string) string {
	if effect == "" {
		return set
	}
	if set == "" {
		return effect
	}
	return set + " · " + effect
}

func protectionPreview(armor, change int) string {
	before, after := normalAbsorb(armor), normalAbsorb(armor+change)
	if before != after {
		return fmt.Sprintf("Normal hit · %d → %d absorbed", before, after)
	}
	return fmt.Sprintf("Absorb %d · %d armor to next point", after, (after+1)*armorPerAbsorb-armor-change)
}

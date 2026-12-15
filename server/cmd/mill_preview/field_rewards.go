package main

// Preserve a reward's slot and prefer the class's own armor material. Some
// sets omit one slot, so allow a wearable lighter piece as a fallback.
func (f *fieldSession) classPiece(h fieldHero, slot string) fieldItem {
	var fallback fieldItem
	for i := range f.economy.Equipment {
		g := &f.economy.Equipment[i]
		if g.Slot != slot || g.Role != h.Role {
			continue
		}
		if g.ArmorType == "" || g.ArmorType == h.StarterArmor {
			return *g
		}
		if fallback.ID == "" && f.proficiency(h, *g) == "" {
			fallback = *g
		}
	}
	return fallback
}

// Authored rewards keep their original identity for the default career.
// A change of career can require an equivalent relic for the same slot.
func (f *fieldSession) heroPrize(id, base string) fieldItem {
	h := f.hero(id)
	for i := range f.economy.Equipment {
		g := &f.economy.Equipment[i]
		if g.ID != base {
			continue
		}
		chosen := *g
		if f.proficiency(h, chosen) != "" {
			chosen = f.classPiece(h, g.Slot)
		}
		chosen.OwnerID = id
		return f.fitted(chosen)
	}
	return fieldItem{}
}

func (f *fieldSession) awardHeroPrize(id, base string, quality int) string {
	return f.heroRewardAt(id, base, quality, f.activeLevel())
}
func (f *fieldSession) heroRewardAt(id, base string, quality, level int) string {
	prize := f.heroPrize(id, base)
	f.rewardGear(prize.ID, quality, level)
	piece := f.Equipment[len(f.Equipment)-1]
	piece.OwnerID = id
	return f.fitted(piece).Name
}

type dropRules struct {
	Opening     []string
	PartyChance int `json:"party_chance"`
}

// Keep named rewards and a minority of group drops outside this path.
// For a random party drop, prefer the original slot and a member who
// lacks a wearable piece there. A reserve's loadout stays with its owner.
func (f *fieldSession) partyDrop(draw fieldItem, pick int) fieldItem {
	party := f.Lineup[:f.Progress.Size]
	if len(party) == 0 {
		return draw
	}
	rules := f.economy.Drops
	if f.Serial > 0 && f.Serial <= len(rules.Opening) {
		return f.classPiece(f.hero(party[f.Leader]), rules.Opening[f.Serial-1])
	}
	if len(party) > 1 && pick%100 >= rules.PartyChance {
		return draw
	}
	first := pick / 100 % len(party)
	for i, id := range party {
		if f.hero(id).Role == draw.Role {
			first = i
			break
		}
	}
	for offset := range len(party) {
		id := party[(first+offset)%len(party)]
		hero := f.hero(id)
		if !f.hasPiece(hero, draw.Slot) {
			if f.proficiency(hero, draw) == "" {
				return draw
			}
			return f.classPiece(hero, draw.Slot)
		}
	}
	h := f.hero(party[first])
	if f.proficiency(h, draw) == "" {
		return draw
	}
	return f.classPiece(h, draw.Slot)
}

func (f *fieldSession) hasPiece(h fieldHero, slot string) bool {
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.Slot != slot || g.Role != h.Role || g.OwnerID != "" && g.OwnerID != h.ID || g.PackID != "" && g.PackID != h.ID {
			continue
		}
		if f.proficiency(h, *g) == "" {
			return true
		}
	}
	return false
}

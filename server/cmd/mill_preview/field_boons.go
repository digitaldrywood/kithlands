package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

type boonCard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Source      string `json:"source"`
	Description string `json:"description"`
	Seconds     int    `json:"seconds"`
}

// Keep the old compact Boons list for deployed clients. The Party panel gets
// authoritative durations and descriptions, never client-side simulation.
func (f *fieldSession) boonCards() []boonCard {
	var cards []boonCard
	if p := f.Tide; p != nil {
		skill := f.rules.Ancestry[p.Hero]
		cards = append(cards, boonCard{skill.ID, skill.Name, skill.Icon, f.hero(p.Hero).Name, fmt.Sprintf("Restores %d HP each second to living allies.", skill.Pulse), p.Ticks})
	}
	if i := f.roleIndex(healer); f.classEffect(i).Prevent > 0 {
		for _, id := range f.Lineup {
			if left := f.Cooldowns["intercede:"+id]; left > 0 {
				name := f.hero(f.Lineup[i]).Signature
				description := fmt.Sprintf("Reduces the next hit by up to %d damage.", f.classEffect(i).Prevent)
				if !f.signatures() {
					a := f.rules.Apprentice["oath"]
					name = a.Name
					description = fmt.Sprintf("Reduces the next hit by %d%%.", a.Percent)
				}
				cards = append(cards, boonCard{"intercede", name, "ward", f.hero(id).Name, description, int(math.Ceil(left))})
			}
		}
	}
	if f.Haste > 0 {
		cards = append(cards, boonCard{"haste", "Rallied", "rally", "Party", "Everyone recovers basic attacks 60% faster than the base rate.", int(math.Ceil(f.Haste))})
	}
	if f.Shield > 0 {
		scope := "Front hero"
		if f.signatures() {
			scope = "Party"
		}
		cards = append(cards, boonCard{"shield", "Guarded", "ward", scope, "Incoming hits deal a quarter of their usual damage after armor, with a minimum of 1.", int(math.Ceil(f.Shield))})
	}
	for key, due := range f.Buffs {
		if due <= f.Elapsed {
			continue
		}
		effect, ok := f.economy.Effects[key]
		if !ok {
			continue
		}
		for _, r := range f.economy.Recipes {
			if r.Output != key {
				continue
			}
			source := r.Profession + " · " + f.economy.Stations[r.Station]
			if r.Provision {
				source = "Travel meal · Bags"
			}
			desc := "Party gains " + (gearStats{effect.Power, effect.Armor, effect.Mana}).label() + "."
			if effect.Mana > 0 {
				desc += " Mana returns each second."
			}
			if r.Provision {
				desc += " Serving another travel meal replaces this one."
			}
			cards = append(cards, boonCard{r.ID, key, r.Icon, source, desc, int(math.Ceil(due - f.Elapsed))})
			break
		}
	}
	slices.SortFunc(cards, func(a, b boonCard) int { return cmp.Compare(a.Name, b.Name) })
	if g := f.rescue.Reward; f.count(g.ID) > 0 {
		cards = append(cards, boonCard{g.ID, g.Name, g.Icon, "Confluence", fmt.Sprintf("The party recovers %d extra mana each second while carrying %s.", 1, g.Name), 0})
	}
	return cards
}

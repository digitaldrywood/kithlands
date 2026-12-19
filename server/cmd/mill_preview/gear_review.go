package main

import (
	"fmt"
	"strings"
)

func (f *fieldSession) lockGear(args string) {
	id, lock, _ := strings.Cut(args, ":")
	if lock != "1" && lock != "0" {
		return
	}
	for i, g := range f.Equipment {
		if g.ID != id {
			continue
		}
		f.Equipment[i].Locked = lock == "1"
		f.dirty = true
		f.Progress.Message = "Unlocked · " + f.fitted(g).Name
		if lock == "1" {
			f.Progress.Message = "Protected from sale and salvage · " + f.fitted(g).Name
		}
		return
	}
}

func (g fieldItem) disposalKey() string {
	key := fmt.Sprintf("%d:%s:%s", g.Upgrade, g.Gem, g.Enchant)
	if g.Reworks > 0 {
		key += fmt.Sprintf(":%d", g.Reworks)
	}
	return key
}

func (f *fieldSession) gearOffer(g fieldItem, vendor string) *guildLot {
	if g.Locked || g.OwnerID != "" || g.Equipped || g.PackID != "" || vendor == "" {
		return nil
	}
	price := f.localBid(g, vendor)
	warning := "You cannot buy this piece back."
	if g.protected() {
		warning = "All improvements will be lost. You cannot buy this piece back."
	}
	if f.companionKeepsake(g) != nil {
		warning = "This is a one-time companion reward. Selling it is permanent."
	}
	if g.SetName != "" {
		warning += "\nPart of the " + g.SetName + " set."
	}
	if g.GearDetails != nil && g.Change != nil {
		d := g.Change
		if d.Power >= 0 && d.Armor >= 0 && d.Mana >= 0 && d.Power+d.Armor+d.Mana > 0 {
			warning += "\nThis piece improves your current gear."
		}
	}
	return &guildLot{Label: fmt.Sprintf("Sell for %dg", price), Command: fmt.Sprintf("sell:%s:%s:%d:%s", g.ID, vendor, price, g.disposalKey()), Detail: fmt.Sprintf("%s · Level %d · %s\n%s", f.fitted(g).Name, g.Level, g.Rarity, warning)}
}

// Reverse the triangular rating steps in gearRating to show what's still
// needed after spending materials on a partial point.
func nextRating(raw, knee, bonus int) int {
	if bonus <= 0 || raw < knee {
		return 0
	}
	n := max(0, gearRating(raw, knee)-knee)
	return max(0, knee+(n+1)*(n+4)/2-raw-bonus)
}

// Treatment forecasts use the hero's rating after putting the piece on.
// No set thresholds change when improving the same item.
func (f *fieldSession) forecastGear(g *fieldItem, kit *gearLoadout, station string) {
	if !g.Equipped && g.Change == nil {
		return
	}
	rules := &f.economy.Artifice
	socket, ok := rules.Socket[station]
	if !ok {
		return
	}
	if kit == nil {
		kit = &gearLoadout{}
	}
	raw := kit.raw
	old := kit.worn[g.Slot]
	raw.Power += g.powerRating() - old.powerRating()
	raw.Armor += g.armorRating() - old.armorRating()
	raw.Mana += g.Mana - old.Mana
	base := f.ratedGear(raw)
	add := func(hint *string, t treatment) {
		after := f.ratedGear(gearStats{raw.Power + t.Power, raw.Armor + t.Armor, raw.Mana + t.Mana})
		gain := gearStats{after.Power - base.Power, after.Armor - base.Armor, after.Mana - base.Mana}
		if gain == (gearStats{}) {
			remaining := gearStats{nextRating(raw.Power, rules.PowerKnee, t.Power), nextRating(raw.Armor, rules.ArmorKnee, t.Armor), nextRating(raw.Mana, rules.ManaKnee, t.Mana)}
			*hint += "\nNo immediate gain. Still needed for next point · " + remaining.label()
			return
		}
		*hint += "\nNet gain if worn · " + gain.label()
		if gain.Armor > 0 && kit.wearerArmor != nil {
			armor := *kit.wearerArmor
			if g.Change != nil {
				armor += g.Change.Armor
			}
			*hint += "\n" + protectionPreview(armor, gain.Armor)
		}
	}
	if g.Upgrade < len(rules.Upgrades) {
		add(&g.UpgradeHint, rules.Upgrades[g.Upgrade])
	}
	if g.Gem == "" {
		add(&g.SocketHint, socket)
	}
	if g.Enchant == "" {
		add(&g.EnchantHint, rules.Enchant[station])
	}
}

func (f *fieldSession) modifiers(g fieldItem) string {
	var parts []string
	if p, ok := f.economy.Projects[g.Design]; ok {
		parts = append(parts, p.Recipe.Name+" · "+p.Boost.label())
	}
	for _, a := range f.economy.Affixes {
		if a.Name == g.Affix {
			parts = append(parts, a.Name+" · "+gearStats{a.Power, a.Armor, a.Mana}.label())
			break
		}
	}
	r := &f.economy.Artifice
	if g.Upgrade > 0 {
		var s gearStats
		for _, a := range r.Upgrades[:min(g.Upgrade, len(r.Upgrades))] {
			s.Power += a.Power
			s.Armor += a.Armor
			s.Mana += a.Mana
		}
		parts = append(parts, fmt.Sprintf("Rank %d · %s", g.Upgrade, s.label()))
	}
	for _, station := range r.Stations {
		if g.Gem != "" && g.Gem == r.Socket[station].Name {
			parts = append(parts, g.Gem+" · "+r.Socket[station].label())
		}
		if g.Enchant != "" && g.Enchant == r.Enchant[station].Name {
			parts = append(parts, g.Enchant+" · "+r.Enchant[station].label())
		}
	}
	return strings.Join(parts, "\n")
}

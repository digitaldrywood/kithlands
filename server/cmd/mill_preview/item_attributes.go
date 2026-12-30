package main

import (
	"fmt"
	"slices"
)

// The rolled level determines the tier. The wearer can be below that
// item level, but must meet the tier's minimum personal level.
type wearTier struct {
	Level, Minimum, Primary int
	Secondary               bool
	Enhanced                []string
}

// Older pieces already include level scaling in Power or Armor. Keep their
// zero record intact through every load, upgrade, rework and party change.
type itemAttributes struct {
	Minimum   int `json:"minimum_level,omitempty"`
	Might     int `json:"might,omitempty"`
	Fortitude int `json:"fortitude,omitempty"`
	Haste     int `json:"haste,omitempty"`
	Ward      int `json:"ward,omitempty"`
}

func (f *fieldSession) checkWearTiers() error {
	if len(f.economy.WearTiers) == 0 || f.economy.WearTiers[0].Level != 1 {
		return fmt.Errorf("missing first equipment tier")
	}
	var last wearTier
	for _, r := range f.economy.WearTiers {
		if r.Level <= last.Level || r.Level > len(f.rules.Levels) || r.Minimum < 1 || r.Minimum < last.Minimum || r.Minimum > r.Level || r.Primary < last.Primary || r.Primary > r.Level || last.Secondary && !r.Secondary {
			return fmt.Errorf("invalid equipment tier at level %d", r.Level)
		}
		for i, id := range r.Enhanced {
			if !r.Secondary || slices.Contains(r.Enhanced[:i], id) || !slices.ContainsFunc(f.economy.GearSlots, func(slot gearSlot) bool { return slot.ID == id }) {
				return fmt.Errorf("invalid enhanced slot %q at level %d", id, r.Level)
			}
		}
		for _, id := range last.Enhanced {
			if !slices.Contains(r.Enhanced, id) {
				return fmt.Errorf("lost enhanced slot %q at level %d", id, r.Level)
			}
		}
		last = r
	}
	return nil
}

func (f *fieldSession) wearTier(level int) wearTier {
	var selected wearTier
	for _, r := range f.economy.WearTiers {
		if r.Level > level {
			break
		}
		selected = r
	}
	return selected
}

func (f *fieldSession) assignAttributes(g *fieldItem, offensive, haste bool) {
	r := f.wearTier(g.Level)
	g.itemAttributes = itemAttributes{Minimum: r.Minimum}
	if offensive {
		g.Might = r.Primary
	} else {
		g.Fortitude = r.Primary
	}
	if r.Secondary {
		amount := 1
		if slices.Contains(r.Enhanced, g.Slot) {
			amount++
		}
		if haste {
			g.Haste = amount
		} else {
			g.Ward = amount
		}
	}
}

func (f *fieldSession) validAttributes(g fieldItem, base fieldItem) bool {
	if g.WatchWard != 0 {
		r := f.secondToll.mint.Order.Recut
		if g.WatchWard < 0 || g.WatchWard > g.Upgrade || g.WatchWard > len(r.Watch) || g.ID == mintWeaponID || g.Level < f.secondToll.mint.Order.Level || g.Ward < g.WatchWard {
			return false
		}
		g.Ward -= g.WatchWard
	}
	if g.itemAttributes == (itemAttributes{}) {
		return true
	}
	if g.Level < 1 || g.Level > len(f.rules.Levels) {
		return false
	}
	base.Level = g.Level
	if f.twinWeapon(g) {
		base.Affix = g.Affix
		f.assignAttributes(&base, base.Power > 0, g.Affix == f.secondToll.mint.Order.Haste)
		f.twinFinish(&base)
		return g.itemAttributes == base.itemAttributes
	}
	f.assignAttributes(&base, base.Power > 0, g.Haste > 0)
	if g.itemAttributes == base.itemAttributes {
		return true
	}
	if base.Slot != "main_hand" || g.Level < 18 || g.Level >= 24 || base.Haste+base.Ward != 2 {
		return false
	}
	base.Haste, base.Ward = base.Haste/2, base.Ward/2
	return g.itemAttributes == base.itemAttributes
}

func (g fieldItem) powerRating() int { return g.Power + g.Might }
func (g fieldItem) armorRating() int { return g.Armor + g.Fortitude }

// A whole kit is checked before the first piece moves. This rule belongs
// to the named wearer, including when the hero is waiting in reserve.
func (f *fieldSession) wearLevel(h fieldHero, g fieldItem) string {
	if g.Minimum > 1 && f.heroLevel(h.ID) < g.Minimum {
		return fmt.Sprintf("%s is level %d. Requires level %d.", h.Name, f.heroLevel(h.ID), g.Minimum)
	}
	return ""
}

// Only project a copy at the end of frame construction. All comparisons
// and forecasts still operate on the unmodified item from the save.
func (g fieldItem) ratedView() fieldItem {
	g.Power, g.Armor = g.powerRating(), g.armorRating()
	return g
}

func (g fieldItem) attributeInfo() (string, string) {
	if g.Minimum == 0 {
		return "", ""
	}
	line := fmt.Sprintf("Wear Lv %d", g.Minimum)
	hint := ""
	if g.Might > 0 {
		line += fmt.Sprintf(" · Might +%d", g.Might)
		hint = "Power includes Might."
	}
	if g.Fortitude > 0 {
		line += fmt.Sprintf(" · Fortitude +%d", g.Fortitude)
		hint = "Armor includes Fortitude."
	}
	if g.Haste > 0 {
		line += fmt.Sprintf(" · Haste %d%%", g.Haste)
		hint += " Haste speeds basic attacks and heals."
	}
	if g.Ward > 0 {
		line += fmt.Sprintf(" · Ward %d%%", g.Ward)
		hint += " Ward reduces heavy hits."
	}
	return line, hint
}

package main

import (
	"fmt"
	"slices"
)

func (f *fieldSession) checkArmor() error {
	types := f.economy.ArmorTypes
	for i, material := range types {
		if material == "" || slices.Contains(types[:i], material) {
			return fmt.Errorf("invalid armor type %q", material)
		}
	}
	for _, h := range f.heroes {
		if !slices.Contains(types, h.StarterArmor) || slices.Index(types, h.StarterArmor) > slices.Index(types, h.ArmorType) {
			return fmt.Errorf("unknown armor proficiency for %s", h.ID)
		}
	}
	for _, g := range f.economy.Equipment {
		if isArmorSlot(g.Slot) && !slices.Contains(types, g.ArmorType) {
			return fmt.Errorf("missing armor type for %s", g.ID)
		}
	}
	return nil
}

func (f *fieldSession) requirement(g fieldItem) string {
	for _, id := range f.Lineup[:f.Progress.Size] {
		h := f.hero(id)
		if h.Role != g.Role {
			continue
		}
		if isArmorSlot(g.Slot) {
			types := f.economy.ArmorTypes
			rank := slices.Index(types, g.ArmorType)
			if rank < 0 || rank > slices.Index(types, h.ArmorType) {
				return fmt.Sprintf("%s wears up to %s. Requires %s.", h.Title, h.ArmorType, g.ArmorType)
			}
		}
		return ""
	}
	return "Recruit a " + g.Role + " first."
}

func (f *fieldSession) stowArmor() {
	for i, g := range f.Equipment {
		if g.Equipped && isArmorSlot(g.Slot) && f.requirement(g) != "" {
			f.Equipment[i].Equipped = false
			f.dirty = true
		}
	}
}

// Early rolled items have instance ids and affixed names, but no material.
// Match their original template without rolling a new quality or modifier.
func (f *fieldSession) restoreArmor() error {
	for i, g := range f.Equipment {
		if !isArmorSlot(g.Slot) {
			continue
		}
		if g.ArmorType == "" {
			for _, base := range f.economy.Equipment {
				if base.Slot == g.Slot && base.Role == g.Role && (g.Name == base.Name || g.Name == base.Name+" of the "+g.Affix) {
					g.ArmorType = base.ArmorType
					f.Equipment[i] = g
					f.dirty = true
					break
				}
			}
		}
		if !slices.Contains(f.economy.ArmorTypes, g.ArmorType) {
			return fmt.Errorf("unknown armor material for %s", g.ID)
		}
	}
	if f.Home == nil {
		f.stowArmor()
	}
	return nil
}

func isArmorSlot(slot string) bool { return slot == "body" || slot == "wrists" }

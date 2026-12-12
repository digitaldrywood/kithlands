package main

import (
	"fmt"
	"slices"
	"strings"
)

func (f *fieldSession) checkArmor() error {
	drops := f.economy.Drops
	if len(drops.Opening) == 0 || drops.PartyChance < 0 || drops.PartyChance > 100 {
		return fmt.Errorf("invalid equipment drop rules")
	}

	types := f.economy.ArmorTypes
	for i, material := range types {
		if material == "" || slices.Contains(types[:i], material) {
			return fmt.Errorf("invalid armor type %q", material)
		}
	}
	for _, h := range f.heroes {
		if form := f.economy.Regalia[h.StarterProp]; form.Main == "" || form.Off == "" {
			return fmt.Errorf("missing regalia for %s", h.Title)
		}
		if !slices.Contains(types, h.StarterArmor) || slices.Index(types, h.StarterArmor) > slices.Index(types, h.ArmorType) {
			return fmt.Errorf("unknown armor proficiency for %s", h.ID)
		}
	}
	slots := map[string]gearSlot{}
	for _, s := range f.economy.GearSlots {
		if s.ID == "" || s.Name == "" || slots[s.ID].ID != "" {
			return fmt.Errorf("invalid equipment slot %q", s.ID)
		}
		slots[s.ID] = s
	}
	for slot := range slots {
		for _, h := range f.heroes {
			if f.classPiece(h, slot).ID == "" {
				return fmt.Errorf("missing %s gear for %s", slot, h.Title)
			}
		}
	}
	for _, slot := range drops.Opening {
		if slots[slot].ID == "" {
			return fmt.Errorf("unknown opening slot %q", slot)
		}
	}
	seen := map[string]bool{}
	for _, g := range f.economy.Equipment {
		slot, ok := slots[g.Slot]
		if !ok || g.ID == "" || seen[g.ID] || g.Name == "" || f.roleOrder(g.Role) < 0 || g.Mana < 0 || g.Power < 0 || g.Armor < 0 {
			return fmt.Errorf("invalid equipment %q", g.ID)
		}
		seen[g.ID] = true
		if slot.Armor && !slices.Contains(types, g.ArmorType) || !slot.Armor && g.ArmorType != "" {
			return fmt.Errorf("invalid armor type for %s", g.ID)
		}
		if g.SetName != "" && len(f.economy.Sets[g.SetName]) == 0 {
			return fmt.Errorf("unknown set for %s", g.ID)
		}
	}
	return nil
}

func (f *fieldSession) wearer(g fieldItem) string {
	for _, id := range f.Lineup[:f.Progress.Size] {
		if f.hero(id).Role == g.Role {
			return id
		}
	}
	return ""
}

func (f *fieldSession) requirement(g fieldItem) string {
	id := f.wearer(g)
	if g.PackID != "" && g.PackID != id {
		return "Packed for " + f.hero(g.PackID).Name + ". Return it to the company first."
	}
	if id == "" {
		return "Recruit a " + g.Role + " first."
	}
	return f.proficiency(f.hero(id), g)
}

func (f *fieldSession) proficiency(h fieldHero, g fieldItem) string {
	if h.Role != g.Role {
		return "Requires " + g.Role + "."
	}
	if g.ArmorType != "" {
		types := f.economy.ArmorTypes
		rank := slices.Index(types, g.ArmorType)
		if rank < 0 || rank > slices.Index(types, h.ArmorType) {
			return fmt.Sprintf("%s wears up to %s. Requires %s.", h.Title, h.ArmorType, g.ArmorType)
		}
	}
	return f.wearLevel(h, g)
}

// A benched hero keeps their loadout but grants no bonuses to a substitute.
// Changing career releases only pieces the new career cannot wear.
func (f *fieldSession) stowArmor() {
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.OwnerID == "" {
			continue
		}
		if f.proficiency(f.hero(g.OwnerID), *g) != "" {
			g.OwnerID = ""
			f.dirty = true
		}
		g.Equipped = g.OwnerID != "" && slices.Contains(f.Lineup[:f.Progress.Size], g.OwnerID)
	}
}

// Older save files used instance IDs and affixed names alone. Infer templates
// without re-rolling any modifiers. Prefer the home party for legacy solo saves.
func (f *fieldSession) restoreArmor() error {
	if err := f.checkStorage(); err != nil {
		return err
	}
	if err := f.restoreItems(f.Vault); err != nil {
		return err
	}
	if err := f.restoreItems(f.Equipment); err != nil {
		return err
	}
	f.stowArmor()
	return nil
}

func (f *fieldSession) restoreItems(items []fieldItem) error {
	worn := map[[2]string]bool{}
	rules := f.economy.Artifice
	for i := range items {
		g := &items[i]
		if g.PackID != "" && (g.Equipped || g.OwnerID != "" || f.hero(g.PackID).ID == "") {
			return fmt.Errorf("invalid pack for %s", g.ID)
		}
		if g.Upgrade < 0 || g.Upgrade > len(rules.Upgrades) || g.Mana < 0 || !knownTreatment(rules.Socket, g.Gem) || !knownTreatment(rules.Enchant, g.Enchant) {
			return fmt.Errorf("invalid enhancement for %s", g.ID)
		}
		base, ok := f.equipmentTemplate(*g)
		if !ok {
			return fmt.Errorf("unknown equipment %q", g.Name)
		}
		if !f.validAttributes(*g, base) {
			return fmt.Errorf("invalid ratings for %s", g.ID)
		}
		if g.TemplateID == "" || g.ArmorType == "" && base.ArmorType != "" {
			g.TemplateID = base.ID
			g.ArmorType = base.ArmorType
			g.SetName = base.SetName
			f.dirty = true
		}
		if g.ArmorType != base.ArmorType || g.SetName != base.SetName {
			return fmt.Errorf("invalid armor or set for %s", g.ID)
		}
		if g.Equipped && g.OwnerID == "" {
			if f.Home != nil {
				for _, id := range f.Home.Lineup {
					if id != "" && f.proficiency(f.hero(id), *g) == "" {
						g.OwnerID = id
						break
					}
				}
			}
			if g.OwnerID == "" {
				g.OwnerID = f.wearer(*g)
			}
			g.Equipped = g.OwnerID != ""
			f.dirty = true
		}
		if g.OwnerID != "" {
			key := [2]string{g.OwnerID, g.Slot}
			if worn[key] || f.hero(g.OwnerID).ID == "" {
				return fmt.Errorf("invalid wearer for %s", g.ID)
			}
			worn[key] = true
		}
	}
	return nil
}

func (f *fieldSession) equipmentTemplate(g fieldItem) (fieldItem, bool) {
	for _, base := range f.economy.Equipment {
		if g.Role != base.Role || g.Slot != base.Slot {
			continue
		}
		if g.TemplateID != "" {
			if g.TemplateID == base.ID {
				return base, true
			}
			continue
		}
		name := g.Name
		if g.Affix != "" {
			name = strings.TrimSuffix(name, " of the "+g.Affix)
		}
		if name == base.Name || name != "" && name == f.economy.LegacyNames[base.ID] {
			return base, true
		}
	}
	return fieldItem{}, false
}

// A set piece is shared within a role. Its displayed form follows its wearer.
// Keep the template and affixes in the save so changing careers never rerolls it.
func (f *fieldSession) fitted(item fieldItem) fieldItem {
	if item.Slot != "main_hand" && item.Slot != "off_hand" {
		return item
	}
	id := item.OwnerID
	if id == "" && item.PackID != "" && f.hero(item.PackID).Role == item.Role {
		id = item.PackID
	}
	if id == "" {
		id = f.wearer(item)
	}
	if id == "" {
		return item
	}
	return f.fittedFor(item, f.hero(id))
}

func (f *fieldSession) fittedFor(item fieldItem, h fieldHero) fieldItem {
	if item.Slot != "main_hand" && item.Slot != "off_hand" {
		return item
	}
	item.Form = h.StarterProp
	form := f.economy.Regalia[item.Form]
	item.Name = form.Main
	if item.Slot == "off_hand" {
		item.Name = form.Off
	}
	if item.Affix != "" {
		item.Name += " of the " + item.Affix
	}
	return item
}

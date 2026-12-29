package main

import (
	"fmt"
	"slices"
	"strings"
)

func (f *fieldSession) checkArmor() error {
	drops := f.economy.Drops
	if drops.CacheRarePercent < 1 || drops.CacheRarePercent > 100 {
		return fmt.Errorf("invalid cache rarity chance")
	}
	if drops.LessonGearPercent < 1 || drops.LessonGearPercent > 100 {
		return fmt.Errorf("invalid lesson gear chance")
	}
	if drops.VaultEpicPercent < 1 || drops.VaultEpicPercent > 100 {
		return fmt.Errorf("invalid vault epic chance")
	}
	if repeat := drops.RepeatBoss; !repeat.valid() || repeat.GoldPercent <= 0 || repeat.GoldPercent >= 100 {
		return fmt.Errorf("invalid repeat boss rewards")
	}
	if !drops.Starter.valid() || !drops.Ordinary.valid() || !drops.Elite.valid() || len(drops.Opening) == 0 || drops.PartyChance < 0 || drops.PartyChance > 100 {
		return fmt.Errorf("invalid equipment drop rules")
	}

	types := f.economy.ArmorTypes
	for i, material := range types {
		if material == "" || slices.Contains(types[:i], material) {
			return fmt.Errorf("invalid armor type %q", material)
		}
	}
	slots := map[string]gearSlot{}
	for _, s := range f.economy.GearSlots {
		if s.ID == "" || s.Name == "" || slots[s.ID].ID != "" {
			return fmt.Errorf("invalid equipment slot %q", s.ID)
		}
		slots[s.ID] = s
	}
	// Validate every offered build, including careers with no default founder.
	for _, origin := range f.heroes {
		for _, path := range origin.Paths {
			h := f.specialize(origin, path)
			if _, ok := f.economy.Regalia[h.StarterProp]; !ok {
				return fmt.Errorf("unknown starter prop %q for %s", h.StarterProp, h.Title)
			}
			if form := f.regalia(h); form.Main == "" || form.Off == "" {
				return fmt.Errorf("missing regalia for %s", h.Title)
			}
			if !slices.Contains(types, h.StarterArmor) || slices.Index(types, h.StarterArmor) > slices.Index(types, h.ArmorType) {
				return fmt.Errorf("unknown armor proficiency for %s", h.Title)
			}
			for slot := range slots {
				g := f.classPiece(h, slot)
				if g.ID == "" || f.proficiency(h, g) != "" {
					return fmt.Errorf("missing wearable %s gear for %s", slot, h.Title)
				}
				if slot == "body" && g.ArmorType != h.StarterArmor {
					return fmt.Errorf("missing %s chest for %s", h.StarterArmor, h.Title)
				}
			}
		}
	}
	for i, slot := range drops.Opening {
		if slots[slot].ID == "" || slices.Contains(drops.Opening[:i], slot) {
			return fmt.Errorf("invalid opening slot %q", slot)
		}
		alternative := drops.OpeningAlternatives[slot]
		if slots[alternative].ID == "" || slices.Contains(drops.Opening, alternative) {
			return fmt.Errorf("invalid alternative %q for opening slot %q", alternative, slot)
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

func (f *fieldSession) companionKeepsake(g fieldItem) *memoryKeepsake {
	if g.Slot == "charm" && g.Affix != "" {
		for i := range f.memories {
			if k := f.memories[i].Keepsake; k != nil && g.Name == k.Name+" of the "+g.Affix {
				return k
			}
		}
	}
	return nil
}

func (f *fieldSession) restoreItems(items []fieldItem) error {
	worn := map[[2]string]bool{}
	rules := f.economy.Artifice
	for i := range items {
		g := &items[i]
		if g.Heirloom == "" && g.ID != "" {
			for _, receipt := range f.Recent {
				if receipt.GearID == g.ID && receipt.GearHeroID != "" && f.story(receipt.GearHeroID).Name == receipt.Name && receipt.Name != "" {
					g.Heirloom = receipt.GearHeroID
					f.dirty = true
					break
				}
			}
		}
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
		if k := f.companionKeepsake(*g); k != nil && g.Icon == base.Icon {
			g.Icon = k.Icon
			f.dirty = true
		}
		if f.twinWeapon(*g) && (g.Haste == 0 || g.Ward == 0) {
			f.twinFinish(g)
			f.dirty = true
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
	if item.Slot == "ring_2" {
		for _, prize := range f.rescue.Return.Rewards {
			if item.TemplateID == prize.Base && item.Name == prize.Name+" of the "+item.Affix {
				item.Icon = prize.Icon
				break
			}
		}
	}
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

type fieldRegalia struct {
	Main, Off string
	ClassID   string `json:"-"`
}

func (f *fieldSession) regalia(h fieldHero) fieldRegalia {
	if form, ok := f.economy.Regalia["class:"+h.ClassID]; ok {
		form.ClassID = h.ClassID
		return form
	}
	return f.economy.Regalia[h.StarterProp]
}

func (f *fieldSession) fittedFor(item fieldItem, h fieldHero) fieldItem {
	if item.Slot != "main_hand" && item.Slot != "off_hand" {
		return item
	}
	item.Form = h.StarterProp
	form := f.regalia(h)
	item.Regalia = form.ClassID
	if item.Source != "" && item.Source == f.miningLesson.Trail.Quest.ID {
		return item
	}
	item.Name = form.Main
	if item.ID == mintWeaponID && item.Level == f.secondToll.mint.Order.Recut.Level {
		item.Name = f.mintStampName() + " " + item.Name
	}
	if item.Slot == "off_hand" {
		item.Name = form.Off
		if item.Source != "" && item.Source == f.kiln.Measure.Quest.ID {
			item.Name = f.kiln.Measure.Mark + " " + item.Name
		}
	}
	if item.Affix != "" {
		item.Name += " of the " + item.Affix
	}
	return item
}

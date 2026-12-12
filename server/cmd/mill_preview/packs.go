package main

import "strings"

// Packs are personal reserves. Stowing never grants a bonus. A packed item
// returns to the shared satchel only on explicit release or unequip.
func (f *fieldSession) packGear(action, args string) {
	hero, instance, ok := strings.Cut(args, ":")
	if !ok || hero == "" {
		return
	}
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.ID != instance {
			continue
		}
		if action == "unpack" {
			if g.PackID != hero || !f.roomFor(companyBag) {
				return
			}
			g.PackID = ""
			f.Progress.Message = "Returned " + f.fitted(*g).Name + " to the company."
		} else {
			if g.PackID != "" || g.OwnerID != "" || g.Equipped || f.wearer(*g) != hero {
				return
			}
			if why := f.requirement(*g); why != "" {
				f.Progress.Message = why
				return
			}
			if !f.roomFor(hero) {
				return
			}
			g.PackID = hero
			f.Progress.Message = "Packed for " + f.hero(hero).Name + " · Protected from sale and salvage."
		}
		f.dirty = true
		return
	}
}

// Swap only the slots represented in a hero's pack. Validate the complete
// selection before moving anything, including the IDs from the review panel.
func (f *fieldSession) changeKit(args string) {
	hero, ids, ok := strings.Cut(args, ":")
	if !ok || hero == "" || ids == "" {
		return
	}
	f.swapPacked(hero, ids, true)
}

func (f *fieldSession) swapPacked(hero, ids string, active bool) {
	slots := map[string]bool{}
	var packed []string
	for _, g := range f.Equipment {
		if g.PackID != hero {
			continue
		}
		if g.Equipped || g.OwnerID != "" || active && f.wearer(g) != hero {
			return
		}
		if why := f.proficiency(f.hero(hero), g); why != "" {
			f.Progress.Message = why
			return
		}
		if slots[g.Slot] {
			f.Progress.Message = "Keep just one spare per slot in this pack before swapping."
			return
		}
		slots[g.Slot] = true
		packed = append(packed, g.ID)
	}
	if len(packed) == 0 || ids != strings.Join(packed, ",") {
		return
	}
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if !slots[g.Slot] {
			continue
		}
		switch {
		case g.PackID == hero:
			g.PackID, g.OwnerID, g.Equipped = "", hero, active
		case g.OwnerID == hero:
			g.PackID, g.OwnerID, g.Equipped = hero, "", false
		}
	}
	f.tradeEvent("equip")
	f.Progress.Message = f.hero(hero).Name + " changed gear. Replaced pieces are in the personal pack."
	f.dirty = true
}

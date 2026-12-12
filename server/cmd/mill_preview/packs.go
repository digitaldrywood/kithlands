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
			if g.PackID != hero {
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
			g.PackID = hero
			f.Progress.Message = "Packed for " + f.hero(hero).Name + " · Protected from sale and salvage."
		}
		f.dirty = true
		return
	}
}

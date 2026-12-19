package main

import (
	"slices"
	"strings"
)

// The company satchel is always canonical. A reserve fitting is an optional
// projection for the equipment screen. No combat owner, party member or
// stored item is changed by inspecting a different hero.
type personalLocker struct {
	Hero  fieldMember `json:"hero"`
	Items []fieldItem `json:"items"`
	Mana  int         `json:"mana"`
}

func (f *fieldSession) fittingFrame(v *fieldFrame, id string) {
	f.storageFitting(v, id)
	if id == "" || !v.CanSwap || v.Combat {
		return
	}
	for i, h := range v.Roster {
		if h.ID != id || !h.Available || h.Active {
			continue
		}
		style := f.styleFor(id)
		loadout := gearLoadout{worn: map[string]fieldItem{}}
		if h.Swap != nil {
			loadout.wearerArmor = &h.Swap.Armor
		}
		for _, g := range f.Equipment {
			if g.OwnerID == id {
				loadout.add(g)
				loadout.worn[g.Slot] = g
			}
		}
		bonus := f.loadoutBonus(loadout)
		view := &personalLocker{Mana: bonus.Mana, Items: []fieldItem{}, Hero: fieldMember{
			HeroID: id, Level: f.heroLevel(id), Appearance: style.Look, Headwear: style.Hat,
			ClassName: h.Title, StarterProp: h.StarterProp, StarterArmor: h.StarterArmor, ArmorType: h.ArmorType,
			Power: bonus.Power, Armor: bonus.Armor, unit: unit{Name: h.Name, Role: h.Role},
		}}
		bills := gearBills{}
		for _, g := range f.Equipment {
			own := g.OwnerID == id || g.PackID == id
			if !own && (g.OwnerID != "" || g.PackID != "" || g.Role != h.Role) {
				continue
			}
			g.Equipped = g.OwnerID == id
			g.Requirement = f.proficiency(h, g)
			g.GearDetails = f.describeGear(g, v, loadout.counts, bills)
			if !g.Equipped && g.Requirement == "" {
				g.Change = f.comparison(g, &loadout)
			}
			f.forecastGear(&g, &loadout, v.Station)
			if g.Role == h.Role {
				g = f.fittedFor(g, h)
			}
			view.Items = append(view.Items, g.ratedView())
		}
		v.Roster[i].Locker = view
		return
	}
}

// Explicit verbs prevent retries or stale selections from toggling a piece
// back off or taking gear from a different owner. Supplies stay shared.
func (f *fieldSession) dressHero(args string) {
	id, rest, ok := strings.Cut(args, ":")
	verb, item, hasItem := strings.Cut(rest, ":")
	if !ok || !hasItem || item == "" || id == "" {
		return
	}
	if verb == "mail" {
		f.mailGear(id, item)
		return
	}
	active := slices.Contains(f.Lineup[:f.Progress.Size], id)
	if !active && (!f.unlocked(id) || !f.canSwap()) {
		f.Progress.Message = "Visit camp to manage reserve equipment."
		return
	}
	if verb == "kit" {
		f.swapPacked(id, item, active)
		return
	}
	h := f.hero(id)
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.ID != item {
			continue
		}
		name := f.fittedFor(*g, h).Name
		switch verb {
		case "stow", "remove":
			if g.OwnerID != id || g.PackID != "" {
				return
			}
			if verb == "stow" && !f.roomFor(id) || verb == "remove" && !f.roomFor(companyBag) {
				return
			}
			g.OwnerID, g.Equipped = "", false
			if verb == "stow" {
				g.PackID = id
				f.Progress.Message = name + " stored in " + h.Name + "’s pack."
			} else {
				f.Progress.Message = name + " returned to the company."
			}
		case "pack", "wear":
			if g.OwnerID != "" || g.Equipped || g.PackID != "" && g.PackID != id {
				return
			}
			if why := f.proficiency(h, *g); why != "" {
				f.Progress.Message = why
				return
			}
			if verb == "pack" {
				if g.PackID != "" || !f.roomFor(id) {
					return
				}
				g.PackID = id
				f.Progress.Message = name + " stored in " + h.Name + "’s pack."
				f.dirty = true
				return
			}
			for j := range f.Equipment {
				old := &f.Equipment[j]
				if old.OwnerID == id && old.Slot == g.Slot {
					old.Equipped, old.OwnerID, old.PackID = false, "", g.PackID
				}
			}
			g.OwnerID, g.Equipped, g.PackID = id, active, ""
			f.Progress.Message = h.Name + " equipped " + name
		default:
			return
		}
		f.tradeEvent("equip")
		f.dirty = true
		return
	}
}

func (f *fieldSession) canReceive(id string, piece fieldItem) bool {
	return id != companyBag && id != f.Lineup[f.Leader] && f.canManageBag(id) && f.proficiency(f.hero(id), piece) == ""
}

func (f *fieldSession) mailGear(id, item string) {
	_, vendor := f.facilities()
	if !f.mailboxOpen(vendor != "") {
		f.Progress.Message = "Visit a merchant mailbox to send gear."
		return
	}
	for i, g := range f.Equipment {
		if g.ID != item {
			continue
		}
		if bagOwner(g) != companyBag || !f.canReceive(id, g) || !f.roomFor(id) {
			return
		}
		f.Equipment[i].PackID = id
		f.dirty = true
		f.Progress.Message = "Delivered " + f.fittedFor(g, f.hero(id)).Name + " to " + f.hero(id).Name + "’s pack."
		return
	}
}

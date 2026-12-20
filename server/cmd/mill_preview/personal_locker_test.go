package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func lockerFor(v fieldFrame, id string) *personalLocker {
	for _, h := range v.Roster {
		if h.ID == id {
			return h.Locker
		}
	}
	return nil
}

func TestActiveOutfitRepeatedCommands(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	for range 3 {
		f.rollGear("weirguard_head", 1)
	}
	old, replacement, packed := f.Equipment[0].ID, f.Equipment[1].ID, f.Equipment[2].ID
	f.commerce("outfit:brin:pack:" + packed)
	f.commerce("outfit:alden:wear:" + old)
	if f.Equipment[2].PackID != "brin" || !f.Equipment[0].Equipped || f.Equipment[0].OwnerID != "alden" {
		t.Fatal("missing initial pack or worn piece", f.Equipment)
	}
	checkOnce := func(command string, stale ...string) {
		t.Helper()
		before := len(f.events)
		f.commerce(command)
		if len(f.events) != before+1 || f.events[before].Kind != "equip" {
			t.Fatalf("%s should emit one equip event: %v", command, f.events)
		}
		gear := slices.Clone(f.Equipment)
		bonus := f.gearBonus("alden")
		for _, repeat := range append([]string{command}, stale...) {
			f.commerce(repeat)
			if !slices.Equal(gear, f.Equipment) || f.gearBonus("alden") != bonus || len(f.events) != before+1 {
				t.Fatalf("%s changed equipment, bonuses or events: %v %v", repeat, f.Equipment, f.events)
			}
		}
	}
	checkOnce("outfit:alden:wear:"+replacement, "outfit:brin:remove:"+replacement, "outfit:alden:remove:"+old, "outfit:alden:wear:"+packed)
	if f.Equipment[0].Equipped || f.Equipment[0].OwnerID != "" || f.Equipment[0].PackID != "" {
		t.Fatal("old piece did not return to company bag", f.Equipment[0])
	}
	if g := f.Equipment[1]; !g.Equipped || g.OwnerID != "alden" || g.PackID != "" || f.gearBonus("alden").Armor == 0 {
		t.Fatal("replacement did not provide armor to Alden", g)
	}
	checkOnce("outfit:alden:remove:" + replacement)
	if g := f.Equipment[1]; g.Equipped || g.OwnerID != "" || g.PackID != "" || f.gearBonus("alden") != (gearStats{}) {
		t.Fatal("removed piece did not return to company bag or still provides bonuses", g)
	}
}

func TestReserveFitting(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	f.Gold = 73
	f.give("iron", 6)
	f.Styles = map[string]heroStyle{"brin": {Look: "010000"}}
	for _, slot := range []string{"head", "body", "main_hand", "head", "head"} {
		f.rollGear(f.classPiece(f.hero("brin"), slot).ID, 2)
	}
	f.rollGear("weirguard_head", 2)
	piece := func(n int) string { return f.Equipment[n].ID }
	f.commerce("equip:" + piece(5))
	lineup := f.Lineup
	active := f.gearBonus("alden")
	request := func(action string) *personalLocker {
		t.Helper()
		v := pulse(f, fieldCommand{Action: action, Fitting: "brin"})
		view := lockerFor(v, "brin")
		if view == nil || view.Hero.Appearance != "010000" || view.Hero.HeroID != "brin" {
			t.Fatalf("invalid reserve view %+v", view)
		}
		if f.Lineup != lineup || f.gearBonus("alden") != active || f.gearBonus("brin") != (gearStats{}) || f.count("iron") != 6 || f.Gold != 73 {
			t.Fatal("reserve fitting changed party or supplies")
		}
		return view
	}
	if lockerFor(pulse(f, fieldCommand{}), "brin") != nil {
		t.Fatal("unrequested fitting transmitted")
	}
	view := request("")
	if len(view.Items) != 5 || view.Items[2].Form != f.hero("brin").StarterProp || view.Items[0].Change == nil {
		t.Fatal("wrong role, owner or comparison", view.Items)
	}
	if c := view.Items[1].Change; c == nil || c.Armor == 0 || c.Protection != protectionPreview(f.previewSwap(f.hero("brin")).Armor, c.Armor) {
		t.Fatalf("missing reserve armor forecast: %+v", c)
	}
	view = request("outfit:brin:wear:" + piece(0))
	if !view.Items[0].Equipped || f.Equipment[0].Equipped || f.Equipment[0].OwnerID != "brin" {
		t.Fatal("reserve equip")
	}
	delta := view.Items[1].Change
	after := request("outfit:brin:wear:" + piece(1))
	if delta == nil || delta.Gain == "" || after.Hero.Power-view.Hero.Power != delta.Power || after.Hero.Armor-view.Hero.Armor != delta.Armor || after.Mana-view.Mana != delta.Mana {
		t.Fatal("bad net set comparison", delta)
	}
	request("outfit:brin:pack:" + piece(2))
	request("outfit:brin:pack:" + piece(3))
	before := slices.Clone(f.Equipment)
	request("outfit:brin:kit:" + piece(2))
	if !slices.Equal(before, f.Equipment) {
		t.Fatal("stale kit applied")
	}
	view = request("outfit:brin:kit:" + piece(2) + "," + piece(3))
	if f.Equipment[0].PackID != "brin" || f.Equipment[2].OwnerID != "brin" || f.Equipment[3].OwnerID != "brin" || f.Equipment[2].Equipped {
		t.Fatal("reserve kit exchange")
	}
	request("outfit:brin:stow:" + piece(3))
	request("outfit:brin:wear:" + piece(3))
	request("outfit:brin:wear:" + piece(3))
	if f.Equipment[3].OwnerID != "brin" {
		t.Fatal("repeated equip toggled the item")
	}
	for _, cmd := range []string{"outfit:alden:remove:" + piece(3), "outfit:alden:wear:" + piece(3), "outfit:alden:pack:" + piece(0), "salvage:" + piece(0), "salvage:" + piece(3)} {
		request(cmd)
	}
	if len(f.Equipment) != 6 || f.Equipment[3].OwnerID != "brin" || f.Equipment[0].PackID != "brin" {
		t.Fatal("lost a protected piece")
	}
	path := filepath.Join(t.TempDir(), "locker.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	resumed, err := testGame(t).newField(fieldShared, path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(resumed.Equipment, f.Equipment) {
		t.Fatal("lost pack on reload")
	}
	resumed.swap("brin")
	got := resumed.gearBonus("brin")
	if got.Armor != view.Hero.Armor || got.Power != view.Hero.Power || got.Mana != view.Mana || resumed.gearBonus("alden") != (gearStats{}) {
		t.Fatal("review disagrees with actual bonuses", got)
	}
}

func TestReserveAccess(t *testing.T) {
	f := marchingTrio(t)
	f.rollGear("weirguard_head", 1)
	id := f.Equipment[0].ID
	try := func(hero string) {
		t.Helper()
		initial := f.Equipment[0]
		for _, operation := range []string{"wear", "pack", "stow", "remove", "kit"} {
			v := pulse(f, fieldCommand{Fitting: hero, Action: "outfit:" + hero + ":" + operation + ":" + id})
			if f.Equipment[0] != initial || lockerFor(v, hero) != nil {
				t.Fatal("unauthorized reserve operation", operation, hero)
			}
		}
	}
	try("brin")
	try("unknown")
	f.unlock("brin")
	f.warp(f.place("farm").point)
	try("brin")
	f.warp(f.rules.Spawn)
	f.Foes[0].point = f.anchor()
	f.Foes[0].HP = 999
	f.Foes[0].Chasing = true
	try("brin")
}

func TestReserveProficiency(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("brin")
	f.swap("brin")
	f.rollGear(f.classPiece(f.hero("brin"), "head").ID, 1)
	if f.Equipment[0].ArmorType != "Plate" {
		t.Fatal("fixture needs plate", f.Equipment[0].ArmorType)
	}
	v := pulse(f, fieldCommand{Fitting: "alden"})
	locker := lockerFor(v, "alden")
	if locker == nil || locker.Items[0].Requirement == "" || locker.Items[0].Change != nil {
		t.Fatal("unwearable plate offered to warden")
	}
	for _, action := range []string{"pack", "wear"} {
		f.commerce("outfit:alden:" + action + ":" + f.Equipment[0].ID)
	}
	if f.Equipment[0].OwnerID != "" || f.Equipment[0].PackID != "" {
		t.Fatal("ignored armor restriction")
	}
}

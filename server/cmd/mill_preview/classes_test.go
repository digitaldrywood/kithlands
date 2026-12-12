package main

import (
	"path/filepath"
	"testing"
)

func TestFieldClassChoices(t *testing.T) {
	for _, h := range fresh(t).heroes {
		for _, option := range h.Classes {
			t.Run(h.ID+"-"+option.ID, func(t *testing.T) {
				f := fresh(t)
				pulse(f, fieldCommand{Action: "class:" + h.ID + ":" + option.ID})
				selected := f.hero(h.ID)
				if selected.ClassID != option.ID || selected.Role != option.Role || selected.Passive != h.Passive || selected.Signature != option.Signature {
					t.Fatal("wrong specialization", selected)
				}
				if !f.beginSolo(h.ID) {
					t.Fatal("could not start")
				}
				v := f.frame(false)
				if v.Level != 1 || v.Party[0].StarterArmor != option.StarterArmor || option.StarterProp == "" || v.Party[0].StarterProp != option.StarterProp || v.Party[0].ArmorType != option.ArmorType {
					t.Fatal("level or starter appearance differs from class card", v.Level, option, v.Party[0])
				}
				if v.Party[0].Role != option.Role || v.Party[0].ClassName != option.Title || v.Party[0].HeroID != h.ID {
					t.Fatal(v.Party)
				}
				path := filepath.Join(t.TempDir(), "save.json")
				if err := f.save(path); err != nil {
					t.Fatal(err)
				}
				restored, err := testGame(t).newField(fieldShared, path)
				if err != nil {
					t.Fatal(err)
				}
				if restored.hero(h.ID).ClassID != option.ID || restored.Company[0].Role != option.Role {
					t.Fatal("lost class")
				}
				restored.endSolo()
				if err = restored.save(path); err != nil {
					t.Fatal(err)
				}
				if _, err = testGame(t).newField(fieldShared, path); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestFieldClassReassignment(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	f.unlock("brin")
	f.Leader = 2
	f.changeClass("alden:flame")
	if f.hero("alden").ClassID == "flame" {
		t.Fatal("illegal class")
	}
	f.changeClass("alden:chain")
	if f.Lineup != [3]string{"brin", "alden", "mira"} || f.Leader != 2 || !f.unlocked("rook") {
		t.Fatal("unexpected lineup", f.Lineup)
	}
	f.warp(f.place("farm").point)
	f.changeClass("alden:spring")
	if f.hero("alden").ClassID != "chain" {
		t.Fatal("changed away from camp")
	}
	if f.practice("Farming", 2) != 3 || f.practice("Fishing", 2) != 2 {
		t.Fatal("ancestry changed with class")
	}
	f.Lineup[0] = "sol"
	_, armor, _ := f.bonus(0)
	if armor != 1 {
		t.Fatal("missing armor")
	}
	f.Lineup[1] = "rook"
	power, _, _ := f.bonus(1)
	if power != 1 {
		t.Fatal("missing power")
	}
	f.Progress.HP[0] = 1
	f.heal(2, 0, 3)
	if f.Progress.HP[0] != 5 {
		t.Fatal("missing healing", f.Progress.HP)
	}
}

package main

import (
	"slices"
	"testing"
)

func TestEveryCareerPassive(t *testing.T) {
	for idx, h := range fresh(t).heroes {
		for _, option := range h.Classes {
			t.Run(h.ID+"-"+option.ID, func(t *testing.T) {
				f := fresh(t)
				f.heroes = slices.Clone(f.heroes)
				f.changeClass(h.ID + ":" + option.ID)
				if !f.beginSolo(h.ID) || f.hero(h.ID).ClassID != option.ID {
					t.Fatal("career inaccessible")
				}
				p := h.Passive
				if p.Description == "" || f.hero(h.ID).Passive != p {
					t.Fatal("passive missing")
				}
				for i, armor := range f.economy.ArmorTypes {
					g := fieldItem{Role: option.Role, ArmorType: armor}
					if (f.requirement(g) == "") != (i <= slices.Index(f.economy.ArmorTypes, option.ArmorType)) {
						t.Fatal("proficiency", armor)
					}
				}
				if p.Profession != "" && f.practice(p.Profession, 1) != 2+f.guildRank(p.Profession) {
					t.Fatal("trade bonus missing")
				}
				effect := func() [4]int {
					power, armor, mana := f.bonus(0)
					f.Progress.HP[0] = 1
					f.heal(0, 0, 5)
					return [4]int{power, armor, mana, f.Progress.HP[0]}
				}
				with := effect()
				f.heroes[idx].Passive = fieldPassive{}
				without := effect()
				if with[0]-without[0] != p.Power || with[1]-without[1] != p.Armor || with[2]-without[2] != p.Mana || p.Healing != 0 && with[3]-without[3] != p.Healing {
					t.Fatal("passive effect", p, with, without)
				}
			})
		}
	}
}

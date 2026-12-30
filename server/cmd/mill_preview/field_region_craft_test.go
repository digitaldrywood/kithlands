package main

import (
	"slices"
	"testing"
)

type bandPattern struct{ id, input string }

type bandBlows struct {
	basic, normal, heavy, guarded int
	hp, enemyHP                   int
}

func compareBandBlows(f *fieldSession, e foeState) bandBlows {
	spec := f.combatSpec(e.fieldEnemy)
	power, _, _ := f.bonus(0)
	hit := f.strikeAmount(&e, 0, f.power()+power, "attack", false)
	incoming := spec.Power + e.Level
	return bandBlows{
		basic:   hit,
		normal:  f.incomingDamage(&e, 0, incoming, false, false),
		heavy:   f.incomingDamage(&e, 0, incoming, true, false),
		guarded: f.incomingDamage(&e, 0, incoming, true, true),
		hp:      f.member(f.Progress, 0).MaxHP, enemyHP: e.MaxHP,
	}
}

func fitBandPattern(t *testing.T, f *fieldSession, p bandPattern) (int, int) {
	t.Helper()
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == p.id })
	if i < 0 {
		t.Fatal("missing pattern", p.id)
	}
	r := f.economy.Recipes[i]
	if r.Needs[p.input] < 1 || r.fittedOutput == nil {
		t.Fatal("missing pattern input", p)
	}
	learnPatternForTest(f, r)
	need := 0
	for _, amount := range r.Needs {
		need += amount
	}
	for id, n := range r.Needs {
		f.setCount(id, n)
	}
	f.take(p.input, 1)
	if f.canMake(r, r.Station) {
		t.Fatal("crafted without full materials", r.ID)
	}
	f.give(p.input, 1)
	if !f.canMake(r, r.Station) {
		t.Fatal("cannot craft", r.ID, r.Needs, f.tradeLevel(r.Profession))
	}
	before := len(f.Equipment)
	f.makeRecipe(r)
	if len(f.Equipment) != before+1 {
		t.Fatal("no crafted piece", r.ID)
	}
	for id := range r.Needs {
		if f.count(id) != 0 {
			t.Fatal("unspent materials", r.ID, id)
		}
	}
	item := f.Equipment[before]
	if item.TemplateID != r.Output || item.Level != f.level() || item.Minimum != f.level() || !f.validAttributes(item, *r.fittedOutput) {
		t.Fatal("wrong tier", r.ID, item)
	}
	if cost := f.recipeCost(r); cost > 0 && item.Value >= cost {
		t.Fatal("profitable resale", r.ID, item.Value, cost)
	}
	f.commerce("equip:" + item.ID)
	if f.Equipment[before].OwnerID != "alden" {
		t.Fatal("equip", r.ID, f.Progress.Message)
	}
	return need, item.Value
}

func TestFrontierCraft(t *testing.T) {
	dir := frontierBandDir(t)
	for _, kit := range []struct {
		class    string
		trades   []string
		patterns []bandPattern
	}{
		{"cleave", []string{"Blacksmithing", "Weaving"}, []bandPattern{{"oreblade", "iron"}, {"reedplate", "iron"}, {"pattern_towrope", "flax"}}},
		{"chain", []string{"Blacksmithing", "Leatherworking"}, []bandPattern{{"silverstaff", "iron"}, {"forgepine", "iron"}, {"pattern_kite", "reed"}}},
		{"spring", []string{"Weaving"}, []bandPattern{{"bind_linden", "flax"}, {"mossrobe", "flax"}, {"pattern_diver", "reed"}}},
	} {
		t.Run(kit.class, func(t *testing.T) {
			f, err := testGame(t).newField(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			f.Seed = 2048
			f.changeClass("alden:" + kit.class)
			if f.hero("alden").ClassID != kit.class {
				t.Fatal("class", f.Progress.Message)
			}
			f.openSchool()
			f.Studies["alden"] = heroStudy{Primaries: kit.trades, Practice: map[string]int{}}
			for _, trade := range kit.trades {
				f.gainTrade(trade, 20)
			}
			if err = f.checkSchool(&f.expedition); err != nil {
				t.Fatal(err)
			}
			wolf := f.foe(yardWolf)
			if wolf == nil || wolf.Level != 21 {
				t.Fatal("missing Old Caskjaw")
			}
			var prior int
			for rank, level := range []int{20, 22, 24, 27, 30} {
				f.awardXP(f.rules.Levels[level-1] - f.Progress.XP)
				f.rest(&f.Progress)
				costs, sale := 0, 0
				for _, pattern := range kit.patterns {
					amount, value := fitBandPattern(t, f, pattern)
					costs += amount
					sale += value
				}
				if rank > 0 && costs != prior {
					t.Fatal("changed crafting cost", costs, prior)
				}
				prior = costs
				fitted := f.Equipment
				if len(f.rewardLoadout(f.hero("alden")).worn) != len(kit.patterns) {
					t.Fatal("unexpected equipped slots")
				}
				upgraded := compareBandBlows(f, *wolf)
				_, _, _, haste, ward := f.memberBonuses(0)
				f.Equipment = slices.Clone(fitted)
				for i, item := range fitted {
					if item.OwnerID != "alden" {
						continue
					}
					item.Level = 20
					for _, base := range f.economy.Equipment {
						if item.TemplateID == base.ID {
							f.assignAttributes(&item, base.Power > 0, item.Haste > 0)
							break
						}
					}
					f.Equipment[i] = item
				}
				old := compareBandBlows(f, *wolf)
				_, _, _, oldHaste, oldWard := f.memberBonuses(0)
				if rank > 0 && haste+ward <= oldHaste+oldWard {
					t.Fatal("missing secondary increase", level)
				}
				f.Equipment = fitted
				if upgraded.basic < old.basic || upgraded.normal > old.normal || upgraded.heavy > old.heavy || upgraded.guarded > upgraded.heavy || upgraded.normal < 2 || upgraded.heavy >= upgraded.hp {
					t.Fatal("damage budget", old, upgraded)
				}
				t.Logf("%s L%d inputs %d sale %d HP %d vs Caskjaw L%d HP %d basic %d→%d incoming %d/%d→%d/%d guarded %d haste/ward %d/%d→%d/%d", kit.class, level, costs, sale, upgraded.hp, wolf.Level, upgraded.enemyHP, old.basic, upgraded.basic, old.normal, old.heavy, upgraded.normal, upgraded.heavy, upgraded.guarded, oldHaste, oldWard, haste, ward)
			}
		})
	}
}

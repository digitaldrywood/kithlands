package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestTravelProvisions(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hearth").point)
	f.Trades["Cooking"] = 50
	if len(f.economy.Provisions) != 3 {
		t.Fatal("missing courses")
	}
	for _, r := range f.economy.Provisions {
		for id, n := range r.Needs {
			f.give(id, 2*n)
		}
	}
	f.Buffs["Well fed"] = f.Elapsed + 999
	p, a, m := f.bonus(0)
	for _, id := range []string{"road_loaf", "road_pike", "road_cordial"} {
		r := f.economy.Provisions[id]
		f.commerce("make:" + id)
		v := f.frame(false)
		if f.PackedMeal != id || v.Inventory[0].Serve != "serve:"+id || f.Buffs[r.Output] > 0 {
			t.Fatal("meal not packed", id, f.Progress.Message)
		}
		for _, entry := range v.Recipes {
			if entry.Provision && (entry.CanMake || !entry.Full || entry.Lot != nil) {
				t.Fatal("overwriting packed meal", entry.ID)
			}
		}
		for _, other := range f.economy.Provisions {
			for key := range other.Needs {
				qty := f.count(key)
				f.commerce("make:" + other.ID)
				if f.PackedMeal != id || f.count(key) != qty {
					t.Fatal("overwrite took ingredients")
				}
			}
		}
		f.warp(f.place("market").point)
		f.commerce("sell:" + id)
		f.commerce("serve:unknown")
		f.Foes[0].Chasing = true
		f.commerce("serve:" + id)
		f.Foes[0].Chasing = false
		if f.PackedMeal != id {
			t.Fatal("lost meal")
		}
		path := filepath.Join(t.TempDir(), "provisions.json")
		if err := f.save(path); err != nil {
			t.Fatal(err)
		}
		g, err := testGame(t).newField(fieldShared, path)
		if err != nil {
			t.Fatal(err)
		}
		f = g
		if f.PackedMeal != id {
			t.Fatal("lost packed food on reload")
		}
		f.commerce("serve:" + id)
		pow, arm, mana := f.bonus(0)
		effect := f.economy.Effects[r.Output]
		if f.PackedMeal != "" || slices.ContainsFunc(f.frame(false).Inventory, func(g fieldItem) bool { return g.Serve != "" }) || pow != p+effect.Power || arm != a+effect.Armor || mana != m+effect.Mana {
			t.Fatal("serving or replacement", id, pow, arm, mana, p, a, m)
		}
		due := f.Buffs[r.Output]
		if due != f.Elapsed+f.boonDuration(r.Profession, effect) {
			t.Fatal("wrong meal duration")
		}
		f.Elapsed++
		f.commerce("serve:" + id)
		if f.Buffs[r.Output] != due {
			t.Fatal("replayed serving")
		}
		f.warp(f.place("hearth").point)
	}
}

func TestProvisionSkillGate(t *testing.T) {
	f := fresh(t)
	f.warp(f.place("hearth").point)
	for _, r := range f.economy.Provisions {
		for key, n := range r.Needs {
			f.give(key, n)
		}
		f.Trades[r.Profession] = (r.Level-1)*5 - 1
		f.commerce("make:" + r.ID)
		if f.PackedMeal != "" || !f.stocked(r) {
			t.Fatal("skill bypass")
		}
		f.Trades[r.Profession]++
		if !f.canMake(r, "cook") || f.canMake(r, "craft") {
			t.Fatal("station or skill boundary")
		}
	}
}

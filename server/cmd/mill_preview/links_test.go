package main

import "testing"

func TestFollowUpLimit(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(600)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.MaxHP, e.HP = 1500, 1500
	p := f.profilePair(striker).Normal
	p.Damage, p.Avoid, p.Threat = true, true, 80
	e.Threat[tank] = 100 - tankThreat
	e.Threat[striker] = 69
	f.decisions[striker] = "Casting"
	f.Cooldowns["link:interrupt"] = 3
	f.resolveLinks("spark", e, 1501, &p)
	if e.HP != 1500 || f.Cooldowns["link:interrupt"] != 3 || f.decisions[striker] != "Casting" {
		t.Fatal("unsafe follow-up consumed the window", e.HP, f.decisions)
	}
	e.Threat[striker] = 68
	f.resolveLinks("spark", e, 1501, &p)
	if e.HP != 1488 || e.Threat[striker] != 80 || f.Cooldowns["link:interrupt"] != 0 {
		t.Fatal("safe follow-up lost or amplified", e.HP, e.Threat)
	}
}

func TestPartyLinks(t *testing.T) {
	f := fresh(t)
	f.unlock("rook")
	f.unlock("mira")
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	e.MaxHP, e.HP = 1500, 1500
	f.resolveCast("guard", e)
	if f.Cooldowns["link:guard"] != 0 {
		t.Fatal("early combo")
	}
	f.awardXP(600)
	f.resolveCast("guard", e)
	for i := range f.Mana {
		f.Mana[i] = 50
	}
	f.resolveCast("mend", e)
	if f.Mana != [3]float64{57, 57, 57} {
		t.Fatal("shared mana", f.Mana)
	}
	f.resolveCast("mend", e)
	if f.Mana[0] != 57 {
		t.Fatal("double activation")
	}
	f.resolveCast("interrupt", e)
	v := f.frame(false)
	if v.Skills[2].LinkTime <= 0 || v.Skills[2].LinkName == "" {
		t.Fatal("no prompt")
	}
	f.resolveCast("spark", e)
	last := f.events[len(f.events)-1]
	if last.Kind != "link" || last.Amount != 12 {
		t.Fatal("no follow-up", last)
	}
	f.Shield = 0
	f.resolveCast("slash", e)
	if f.Shield != 1 {
		t.Fatal("no shield", f.Shield)
	}
	f.resolveCast("interrupt", e)
	f.fight(4.1)
	if f.Cooldowns["link:interrupt"] != 0 {
		t.Fatal("expired link retained")
	}
	f.resolveCast("guard", e)
	f.recall()
	if f.Cooldowns["link:guard"] != 0 {
		t.Fatal("carried link to camp")
	}
}

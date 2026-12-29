package main

import (
	"slices"
	"testing"
)

func TestSalveOrder(t *testing.T) {
	f := fresh(t)
	l := &f.herbLesson.Salve
	q := orderTrial(t, f, "herb_lesson", l, &l.tradeOrder)
	f.Refill["moss"] = f.Elapsed + 25
	f.salveSample("fern")
	f.salveSample("fern")
	if rows := f.appendSalve(nil); len(rows) != 1 || rows[0].To != "moss_east" || f.progress(q) != 0 {
		t.Fatal("duplicate sample or missing reserve patch")
	}
	f.salveSample("moss_east")
	f.salveSample("moss")
	if f.progress(q) != 1 || len(f.salveRecipes(f.place("camp"))) != 0 || f.questAction("quest:"+q.ID) {
		t.Fatal("early handoff")
	}
	f = reloadOrders(t, f)
	l = &f.herbLesson.Salve
	f.warp(f.place(q.To).point)
	rows := f.salveRecipes(f.place(q.To))
	if len(rows) != 2 {
		t.Fatal("missing stain test after reload")
	}
	f.commerce("make:" + rows[0].ID)
	if f.progress(q) != 1 || f.Progress.Message != l.Retry {
		t.Fatal("accepted wrong sample", f.Progress.Message)
	}
	f.commerce("make:" + rows[1].ID)
	xp := f.tradeXP(l.pattern.Profession)
	f.commerce("make:" + rows[1].ID)
	if f.progress(q) != q.Goal || f.tradeXP(l.pattern.Profession) != xp || f.knowsPattern(l.pattern) {
		t.Fatal("duplicate practice or early pattern")
	}
	f.warp(f.place(q.NPC).point)
	if !f.questAction("quest:"+q.ID) || !f.knowsPattern(l.pattern) || f.questAction("quest:"+q.ID) {
		t.Fatal("failed handoff", f.Progress.Message)
	}
}

func TestSalveParty(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.XP = f.rules.Levels[9]
	f.rest(&f.Progress)
	f.Leader = tank
	l := &f.herbLesson.Salve
	item := l.pattern.Output
	hero := f.Lineup[tank]
	key := salveKey + hero
	f.give(item, 3)
	f.Cooldowns["curse:"+hero] = 2
	f.startSupply(item)
	if f.count(item) != 3 {
		t.Fatal("salve removed an active curse")
	}
	f.tickCooldowns(2)
	f.startSupply(item)
	f.startSupply(item)
	if f.count(item) != 2 || f.Cooldowns[key] != float64(l.Seconds) {
		t.Fatal("coating expired or stacked", f.Progress.Message)
	}
	f.applyBlessing(tank, tank)
	p := f.profilePair(healer).Normal
	p.Dispel, p.Cooldowns, p.Mana = true, "ready", 20
	setProfile(t, f, healer, "normal", p)
	f.Mana[healer] = 100
	f.Leader = healer
	f = reloadOrders(t, f)
	f.tickCooldowns(2)
	v := f.frame(false)
	for i, m := range v.Party {
		has := slices.ContainsFunc(m.Effects, func(e memberEffect) bool {
			return e.Name == f.material(item).Name && !e.Harmful && e.Seconds == l.Seconds-2
		})
		if has != (i == tank) {
			t.Fatal("misdirected coating", m.Effects)
		}
	}
	e := foeState{}
	e.Kind, e.Level, e.ID = "goblin", 10, "test"
	f.applyHit(&e, tank, 6, true, "Sweep", 0)
	f.autoDispel()
	if f.Cooldowns[key] != 0 || f.Cooldowns["curse:"+hero] > 0 || f.Mana[healer] != 100 || !f.hasBlessing(hero, "Guard") || f.Progress.Message != l.Spent {
		t.Fatal("failed to intercept curse", f.Cooldowns, f.Progress.Message)
	}
	f.applyHit(&e, tank, 6, true, "Sweep", 0)
	if f.Cooldowns["curse:"+hero] <= 0 {
		t.Fatal("second hit blocked")
	}
	f.tickCooldowns(1)
	f.autoDispel()
	if f.Cooldowns["curse:"+hero] > 0 || f.Mana[healer] != 92 {
		t.Fatal("second curse not dispelled", f.Cooldowns, f.Mana)
	}
	f.Leader = tank
	f.startSupply(item)
	f.tickCooldowns(float64(l.Seconds))
	f.applyHit(&e, tank, 6, true, "Sweep", 0)
	if f.Cooldowns["curse:"+hero] <= 0 || f.count(item) != 1 {
		t.Fatal("expired salve blocked curse")
	}
}

func TestSalveForecast(t *testing.T) {
	f := fresh(t)
	f.awardXP(f.rules.Levels[9])
	f.rest(&f.Progress)
	f.Attack[tank] = 10
	f.Foes = f.Foes[:2]
	hero := f.Lineup[tank]
	key := salveKey + hero
	f.Cooldowns[key] = 5
	for i := range f.Foes {
		e := &f.Foes[i]
		e.point, e.Chasing, e.Level, e.Kind = f.anchor(), true, 4, "goblin"
		f.world.Patrols[i].point = e.point
		f.markCast(e, "Sweep", float64(i+1)*combatStep, 1, f.anchor())
	}
	hp := f.Progress.HP[tank]
	warning := f.frame(false).Party[tank]
	if f.Cooldowns[key] != 5 || warning.ImpactTotal <= warning.ImpactDamage {
		t.Fatal("forecast spent coating")
	}
	item := f.herbLesson.Salve.pattern.Output
	f.give(item, 1)
	f.fight(combatStep)
	if f.Cooldowns[key] != 0 || f.Cooldowns["curse:"+hero] > 0 || hp-f.Progress.HP[tank] != warning.ImpactDamage {
		t.Fatal("first hit mismatch")
	}
	f.startSupply(item)
	if f.count(item) != 1 {
		t.Fatal("combat coating")
	}
	f.fight(combatStep)
	if hp-f.Progress.HP[tank] != warning.ImpactTotal || f.Cooldowns["curse:"+hero] <= 0 {
		t.Fatal("second hit mismatch", hp-f.Progress.HP[tank], warning.ImpactTotal)
	}
}

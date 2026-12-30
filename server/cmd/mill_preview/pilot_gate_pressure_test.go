package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type recoveryWindow struct {
	pulses, hp, mana int
}

type journeyRecovery struct {
	started                                                      time.Time
	waiting                                                      bool
	moving, stationary, wait, combat, supplies, camp, transition recoveryWindow
}

func (r *journeyRecovery) observe(prev, next fieldFrame, using, resting bool) {
	if r.started.IsZero() {
		r.started = time.Now()
	}
	w := &r.stationary
	switch {
	case resting:
		w = &r.camp
	case prev.Level != next.Level || prev.Afterlife != nil || next.Afterlife != nil || prev.Leader != next.Leader || len(prev.Party) != len(next.Party):
		w = &r.transition
	case using:
		w = &r.supplies
	case prev.Combat || next.Combat:
		w = &r.combat
	case r.waiting:
		w = &r.wait
	case next.Leader >= 0 && next.Leader < len(next.Party) && next.Party[next.Leader].point != prev.Party[prev.Leader].point:
		w = &r.moving
	}
	w.pulses++
	for i, m := range next.Party {
		if i >= len(prev.Party) || m.HeroID != prev.Party[i].HeroID || m.ClassName != prev.Party[i].ClassName {
			continue
		}
		w.hp += max(0, m.HP-prev.Party[i].HP)
		w.mana += max(0, m.Mana-prev.Party[i].Mana)
	}
}

func (r *journeyRecovery) log(t *testing.T) {
	if r.started.IsZero() {
		return
	}
	var total recoveryWindow
	windows := []struct {
		name   string
		window recoveryWindow
	}{
		{"combat", r.combat}, {"travel", r.moving}, {"stationary", r.stationary}, {"idle recovery", r.wait}, {"supplies", r.supplies}, {"camp", r.camp}, {"transitions", r.transition},
	}
	for _, entry := range windows {
		total.pulses += entry.window.pulses
		total.hp += entry.window.hp
		total.mana += entry.window.mana
	}
	t.Logf("Recovery by activity, %.1fs sampled simulation over %.1fs wall time, observed gains %d HP and %d mana", float64(total.pulses)*fieldPulse.Seconds(), time.Since(r.started).Seconds(), total.hp, total.mana)
	for _, entry := range windows {
		w := entry.window
		if w.pulses == 0 {
			continue
		}
		t.Logf("%s %.1fs simulated (%.1f%%), +%d HP (%.1f%%), +%d mana (%.1f%%)", entry.name, float64(w.pulses)*fieldPulse.Seconds(), 100*float64(w.pulses)/float64(total.pulses), w.hp, 100*float64(w.hp)/float64(max(1, total.hp)), w.mana, 100*float64(w.mana)/float64(max(1, total.mana)))
	}
}

type journeyBudget struct {
	audit *capAudit
	journeyRecovery
	level, rests, hp, mana int
	food, water, aid       int
	mealsSpent             int
	cast                   string
}

func (b *journeyBudget) observe(c *campaign, v fieldFrame, action string) {
	if b.audit != nil {
		b.audit.observe(c, action)
	}
	f := c.f
	if id, ok := strings.CutPrefix(action, "reply:accept:"); ok && c.v.Council != nil && c.v.Council.Errand != nil && f.Marks["accepted:"+id] == 1 {
		level := c.v.Council.Errand.Level
		if level > 0 && level <= len(f.rules.Levels) {
			c.t.Logf("Gate %s L%d at %d XP margin=%+d", id, level, f.Progress.XP, f.Progress.XP+f.XPCredit-f.rules.Levels[level-1])
		}
	}
	resting := v.Message == "Party restored." && c.v.Message != v.Message
	serve := action
	if _, ticket, ok := strings.Cut(action, ":serve:"); ok && strings.HasPrefix(action, "reply:toll:"+yardPrefix) {
		serve = "serve:" + ticket
	}
	served := strings.HasPrefix(serve, "serve:"+roadSupper+":") && f.Marks[roadSupper] == 0 && slices.ContainsFunc(c.v.Inventory, func(item fieldItem) bool { return item.Serve == serve })
	b.journeyRecovery.observe(c.v, v, served || b.cast != "" || f.supply.id != "", resting)
	if f.supply.id != b.cast {
		b.cast = f.supply.id
		switch f.supply.use {
		case "Eat":
			b.food++
		case "Drink":
			b.water++
		case "Bandage":
			b.aid++
		}
	}

	if resting {
		b.rests++
		b.hp, b.mana = b.camp.hp, b.camp.mana
	}
	if f.Initiate == "" && v.Level > b.level {
		b.level = v.Level
		b.log(c)
	}
}

func (b *journeyBudget) log(c *campaign) {
	f := c.f
	food, water := f.recoveryStock()
	c.t.Logf("Journey L%d %.1fs XP=%d gold=%d earned=%d spent=%d purchased=%d sold=%d rests=%d restored=%dHP/%dMana used(food/water/aid)=%d/%d/%d stock(food/water/aid/potions)=%d/%d/%d/%d downs=%d wipes=%d spending %s", b.level, f.Elapsed, f.Progress.XP, f.Gold, c.wear.earned, c.wear.spent, c.wear.bought, c.wear.sold, b.rests, b.hp, b.mana, b.food, b.water, b.aid, food, water, f.count("bandage"), f.count("potion"), c.downs, c.wipes, c.wear.spendDetail())
	b.journeyRecovery.log(c.t)
}

func TestAlternateJourney(t *testing.T) {
	if os.Getenv("KITHLANDS_GATE_PRESSURE") != "1" {
		t.Skip("set KITHLANDS_GATE_PRESSURE=1 for a fresh trio through Vell on an isolated XP curve")
	}
	levels := stageJourneyLevels(t, fresh(t).rules.Levels, 7, 110)
	for _, flag := range []string{"HANDLINE", "REED", "FREIGHT", "SALT", "DIVE", "NIGHT", "MINT"} {
		t.Setenv("KITHLANDS_"+flag, "1")
	}
	for _, flag := range []string{"HOUSE", "COAL", "MEADOW", "HOIST", "TRIAL_BAND"} {
		t.Setenv("KITHLANDS_"+flag, "")
	}
	b := &journeyBudget{}
	c := pilotFounderBudget(t, "cleave", b)
	p := pilotWinterLoads(c, "1")
	b.log(c)
	if !slices.Equal(c.f.rules.Levels, levels) || c.v.Level < 15 || p.wipes != 0 {
		c.fail("alternate journey did not reach 15 cleanly")
	}
	for _, id := range []string{"winter_handrail", "salt_cradle", "salt_coiner"} {
		if !c.f.done(id) || c.f.PaidQuests[id].XP <= 0 {
			c.fail("missing journey reward " + id)
		}
	}
}

func TestJourneyRecovery(t *testing.T) {
	var r journeyRecovery
	frame := func(x float64, hp, mana int) fieldFrame {
		return fieldFrame{Party: []fieldMember{{HeroID: "alden", point: point{X: x}, unit: unit{HP: hp}, Mana: mana}}}
	}
	a, b := frame(0, 20, 3), frame(1, 21, 4)
	r.observe(a, b, false, false)
	r.waiting = true
	r.observe(b, frame(1, 24, 9), false, false)
	r.waiting = false
	r.observe(a, b, true, false)
	r.observe(b, frame(1, 30, 20), false, true)
	r.observe(b, frame(1, 20, 6), false, false)
	a.Combat = true
	r.observe(a, b, false, false)
	a.Party[0].HeroID = "rook"
	r.observe(a, b, false, false)
	b.Level = 2
	r.observe(a, b, false, false)
	if r.moving != (recoveryWindow{1, 1, 1}) || r.wait != (recoveryWindow{1, 3, 5}) || r.stationary != (recoveryWindow{1, 0, 2}) || r.supplies != (recoveryWindow{1, 1, 1}) || r.combat != (recoveryWindow{2, 1, 1}) || r.camp != (recoveryWindow{1, 9, 16}) || r.transition != (recoveryWindow{1, 0, 0}) {
		t.Fatalf("misattributed gains %+v", r)
	}
}

func TestPackedMealFallback(t *testing.T) {
	f := fresh(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	f.setCount("ration", 0)
	f.give("brook_skewer", 1)
	f.give("midsummer_pike", 1)
	f.Progress.HP[0] = 20
	c := &campaign{t: t, f: f, v: f.frame(false), budget: &journeyBudget{level: 15}, provisioned: true, low: 100}
	c.catchBreath()
	if f.count("brook_skewer") != 0 || f.count("midsummer_pike") != 1 || c.budget.food != 1 || c.budget.mealsSpent != 1 || f.Progress.HP[0] <= 20 {
		t.Fatal("expected one ordinary meal and the festival fish saved", f.Goods, f.Progress.HP, c.v.Message)
	}
}

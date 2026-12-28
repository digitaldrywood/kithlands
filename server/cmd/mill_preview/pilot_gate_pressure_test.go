package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

type journeyBudget struct {
	level, rests, hp, mana int
	food, water, aid       int
	cast                   string
}

func (b *journeyBudget) observe(c *campaign, v fieldFrame, action string) {
	f := c.f
	if id, ok := strings.CutPrefix(action, "reply:accept:"); ok && c.v.Council != nil && c.v.Council.Errand != nil && f.Marks["accepted:"+id] == 1 {
		level := c.v.Council.Errand.Level
		if level > 0 && level <= len(f.rules.Levels) {
			c.t.Logf("Gate %s L%d at %d XP margin=%+d", id, level, f.Progress.XP, f.Progress.XP+f.XPCredit-f.rules.Levels[level-1])
		}
	}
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

	if v.Message == "Party restored." && c.v.Message != v.Message {
		b.rests++
		for i, m := range v.Party {
			if i < len(c.v.Party) && m.HeroID == c.v.Party[i].HeroID {
				b.hp += max(0, m.HP-c.v.Party[i].HP)
				b.mana += int(max(0, m.Mana-c.v.Party[i].Mana))
			}
		}
	}
	if f.Initiate == "" && v.Level > b.level {
		b.level = v.Level
		b.log(c)
	}
}

func (b *journeyBudget) log(c *campaign) {
	f := c.f
	c.t.Logf("Journey L%d %.1fs XP=%d gold=%d earned=%d spent=%d purchased=%d sold=%d rests=%d restored=%dHP/%dMana used(food/water/aid)=%d/%d/%d stock(food/water/aid/potions)=%d/%d/%d/%d downs=%d wipes=%d", b.level, f.Elapsed, f.Progress.XP, f.Gold, c.wear.earned, c.wear.spent, c.wear.bought, c.wear.sold, b.rests, b.hp, b.mana, b.food, b.water, b.aid, f.count("ration"), f.count("water"), f.count("bandage"), f.count("potion"), c.downs, c.wipes)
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

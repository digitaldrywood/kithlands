package main

import (
	"slices"
	"testing"
)

func TestProfileDispel(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	f.Mana[healer] = 100
	f.Leader = healer
	kinds := f.blessings[f.hero("mira").ClassID].Dispels
	if len(kinds) == 0 {
		t.Fatal("Mira needs a remedy")
	}
	other := "wound:mira"
	for _, kind := range []string{"poison", "curse", "disease"} {
		if !slices.Contains(kinds, kind) {
			other = kind + ":mira"
			break
		}
	}
	self, ally := kinds[0]+":mira", kinds[0]+":alden"
	f.Cooldowns[self] = 11
	f.autoDispel()
	if f.Mana[healer] != 100 {
		t.Fatal("dispel should be opt-in")
	}
	p := f.profilePair(healer).Normal
	p.Dispel, p.Cooldowns, p.Mana = true, "ready", 20
	setProfile(t, f, healer, "normal", p)
	f = reloadOrders(t, f)
	f.Cooldowns[self] = 12
	f.Cooldowns[other] = 11
	f.autoDispel()
	if f.Mana[healer] != 100 {
		t.Fatal("ignored reaction time or dispelled unsupported effect")
	}
	f.tickCooldowns(1)
	f.Cooldowns[ally] = 8
	f.autoDispel()
	if f.Mana[healer] != 92 || f.Cooldowns[self] != 0 || f.Cooldowns[other] != 10 || f.Cooldowns[ally] != 8 || f.Cooldowns["recovery:mira"] != 1.5 {
		t.Fatal("expected one supported self dispel after reload", f.Cooldowns, f.Mana)
	}
	f.tickCooldowns(5)
	f.autoDispel()
	if f.Mana[healer] != 92 {
		t.Fatal("ignored dispel cooldown")
	}
	f.tickCooldowns(1)
	f.autoDispel()
	if f.Mana[healer] != 84 || f.Cooldowns[ally] != 0 || f.Cooldowns[other] != 4 {
		t.Fatal("failed to dispel ally", f.Cooldowns, f.Mana)
	}
}

func TestProfileDispelGuards(t *testing.T) {
	f, e := profileParty(t)
	f.Progress.XP = f.rules.Levels[3]
	f.rest(&f.Progress)
	p := f.profilePair(healer).Normal
	p.Dispel, p.Cooldowns, p.Mana = true, "hold", 20
	setProfile(t, f, healer, "normal", p)
	kinds := f.blessings[f.hero("mira").ClassID].Dispels
	if len(kinds) == 0 {
		t.Fatal("Mira needs a remedy")
	}
	key := kinds[0] + ":alden"
	f.Cooldowns[key] = 10
	check := func(reason string) {
		t.Helper()
		before := f.Mana[healer]
		f.autoDispel()
		if f.Mana[healer] != before || f.Cooldowns[key] != 10 {
			t.Fatal("ignored", reason)
		}
	}
	check("hold")
	p.Cooldowns = "ready"
	setProfile(t, f, healer, "normal", p)
	f.Mana[healer] = 27
	check("mana reserve")
	f.Mana[healer] = 28
	e.Remaining = 1
	check("counter")
	e.Remaining = 0
	f.Support[healer].Remaining = 1
	check("paid cast")
	f.Support[healer] = supportCast{}
	full := f.Progress.HP[tank]
	f.Progress.HP[tank] = 1
	check("urgent heal")
	f.Progress.HP[tank] = 0
	check("fallen ally")
	f.Progress.HP[tank] = full
	f.Members[tank].X += 20
	check("distance")
	f.Members[tank] = f.Members[healer]
	f.Mana[healer] = 28
	f.autoDispel()
	if f.Mana[healer] != 20 || f.Cooldowns[key] != 0 {
		t.Fatal("did not resume at exact reserve", f.Cooldowns, f.Mana)
	}
}

func TestAfflictionHits(t *testing.T) {
	for kind, status := range map[string]string{"bat": "disease", "slime": "poison", "goblin": "curse", "archivist": "curse"} {
		t.Run(kind, func(t *testing.T) {
			f, e := profileParty(t)
			e.Kind = kind
			e.Level = 4
			id := f.Lineup[0]
			key := status + ":" + id
			f.Shield = 2
			f.hurt(e, 0, 4, true)
			if f.Cooldowns[key] != 0 {
				t.Fatal("guarded hit afflicted")
			}
			f.Shield = 0
			base := f.incomingDamage(e, 0, 16, false, false)
			f.hurt(e, 0, 4, true)
			v := f.frame(false)
			if f.Cooldowns[key] != 12 || !slices.ContainsFunc(v.Party[0].Effects, func(x memberEffect) bool { return x.Harmful && x.Seconds == 12 }) || len(v.Party[1].Effects) != 0 {
				t.Fatal("incorrect recipients", v.Party[0].Effects, v.Party[1].Effects)
			}
			switch status {
			case "poison":
				hp := f.Progress.HP[0]
				f.tickCooldowns(3)
				if f.Progress.HP[0] >= hp {
					t.Fatal("missing poison tick")
				}
			case "curse":
				if f.incomingDamage(e, 0, 16, false, false) <= base {
					t.Fatal("curse did not increase damage")
				}
			case "disease":
				if f.afterWound(0, 20) != 14 {
					t.Fatal("disease did not reduce healing")
				}
			}
			f.tickCooldowns(12)
			if len(f.frame(false).Party[0].Effects) > 0 {
				t.Fatal("effect did not expire")
			}
		})
	}
}

func TestHealerDispelPairs(t *testing.T) {
	roster := fresh(t)
	for _, h := range roster.heroes {
		for _, option := range h.Classes {
			if roster.roleOrder(option.Role) != healer {
				continue
			}
			t.Run(h.ID+"-"+option.ID, func(t *testing.T) {
				f := fresh(t)
				pulse(f, fieldCommand{Action: "class:" + h.ID + ":" + option.ID})
				if h.ID == "alden" {
					f.unlock("rook")
				} else {
					f.unlock(h.ID)
				}
				i := f.roleIndex(healer)
				if f.Progress.Size != 2 || i < 0 || f.Lineup[i] != h.ID || f.hero(h.ID).ClassID != option.ID {
					t.Fatal("missing healer", f.Lineup)
				}
				f.awardXP(f.rules.Levels[3])
				f.rest(&f.Progress)
				f.warp(f.rules.Spawn)
				f.Mana[i] = 100
				j := 1 - i
				kinds := f.blessings[option.ID].Dispels
				if len(kinds) != 2 {
					t.Fatal("missing dispel pair", kinds)
				}
				p := f.profilePair(i).Normal
				p.Dispel, p.Cooldowns, p.Mana = true, "ready", 20
				setProfile(t, f, i, "normal", p)
				f = reloadOrders(t, f)
				f.Progress.HP[j]--
				first, second := kinds[0]+":"+h.ID, kinds[1]+":"+f.Lineup[j]
				f.Cooldowns[first], f.Cooldowns[second] = 11, 8
				f.autoDispel()
				if f.Cooldowns[second] != 0 || f.Cooldowns[first] != 11 || f.Mana[i] != 92 {
					t.Fatal("did not help the more injured companion", f.Cooldowns, f.Mana)
				}
				f.tickCooldowns(6)
				f.autoDispel()
				if f.Cooldowns[first] != 0 || f.Mana[i] != 84 {
					t.Fatal("missed self cleanse", f.Cooldowns, f.Mana)
				}
			})
		}
	}
}

func TestDispelStatus(t *testing.T) {
	for _, solo := range []bool{false, true} {
		var f *fieldSession
		if solo {
			f = soloManaFight(t)
		} else {
			f, _ = profileParty(t)
		}
		f.awardXP(f.rules.Levels[3])
		f.rest(&f.Progress)
		i := f.roleIndex(healer)
		p := f.profilePair(i).Normal
		p.Dispel, p.Mana, p.Cooldowns = true, 20, "ready"
		setProfile(t, f, i, "normal", p)
		f.Mana[i] = 27
		key := "disease:alden"
		f.Cooldowns[key] = 10
		check := func(want string) {
			t.Helper()
			before, events, message := f.Mana[i], len(f.events), f.Progress.Message
			if got := f.tacticCard(i).Reason; got != want {
				t.Errorf("solo %t got %q, want %q", solo, got, want)
			}
			f.autoDispel()
			if f.Mana[i] != before || len(f.events) != events || f.Cooldowns[key] != 10 || f.Progress.Message != message {
				t.Fatal("blocked remedy changed play")
			}
		}
		check("Dispel needs 28 MP")
		p.Mana = 95
		setProfile(t, f, i, "normal", p)
		check("Lower MP reserve")
		p.Mana = 20
		setProfile(t, f, i, "normal", p)
		f.Cooldowns["dispel:"+f.Lineup[i]] = 2
		check("Dispel cooling down")
		delete(f.Cooldowns, "dispel:"+f.Lineup[i])
		p.Cooldowns = "hold"
		setProfile(t, f, i, "normal", p)
		check("Dispel on hold")
		p.Cooldowns = "boss"
		setProfile(t, f, i, "normal", p)
		check("Boss dispels only")
		p.Cooldowns = "ready"
		setProfile(t, f, i, "normal", p)
		f.Mana[i] = 28
		f.Progress.HP[0] = 1
		check("Heal before dispel")
		f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP
		e := &f.Foes[0]
		e.Remaining = 1
		check("Dispel after hit")
		e.Remaining = 0
		f.Mana[i] = 27
		f.CastID = "mend"
		f.Casting.Remaining = 1
		if solo {
			check("Direct control")
		} else {
			check("Ready")
		}
		f.Casting = fieldCast{}
		f.CastID = ""
		f.Mana[i] = 28
		f.autoDispel()
		if f.Cooldowns[key] != 0 || f.Mana[i] != 20 {
			t.Fatal("did not resume dispelling")
		}
		if got := f.tacticCard(i).Reason; got != "Direct control" && got != "Ready" {
			t.Fatal("stale dispel status", got)
		}
	}
}

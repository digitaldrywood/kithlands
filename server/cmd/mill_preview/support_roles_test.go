package main

import (
	"os"
	"path/filepath"
	"testing"
)

func supportParty(t *testing.T, id string) (*fieldSession, *foeState) {
	t.Helper()
	f, e := profileParty(t)
	e.Chasing = false
	f.warp(f.rules.Spawn)
	f.unlock(id)
	f.swap(id)
	if f.Lineup[healer] != id {
		t.Fatal(f.Progress.Message)
	}
	f.awardXP(300)
	f.rest(&f.Progress)
	f.warp(e.point)
	e.Chasing = true
	f.Target = e.ID
	e.Threat[tank] = 200
	p := f.profilePair(healer).Normal
	setProfile(t, f, healer, "normal", p)
	return f, e
}

func TestSupportShield(t *testing.T) {
	f, e := supportParty(t, "fenn")
	r := f.rules.Traits["barrier"].Aid
	f.markCast(e, "blast", 2, 2, f.anchor())
	f.Shield = 3
	f.assist(.1, e)
	if f.Support[healer].ID != "" {
		t.Fatal("duplicated tank guard")
	}
	f.Shield = 0
	e.Remaining = f.readiness(f.ability(f.tacticSkill("mend"))).Duration + combatStep/2
	f.assist(.1, e)
	if f.Support[healer].ID != "" {
		t.Fatal("too late to cast")
	}
	e.Remaining = 2
	f.Shield = e.Remaining + .01 // Can expire on the impact tick.
	f.assist(.1, e)
	if f.Support[healer].Cast != r.Reason {
		t.Fatal("missed incoming blast", f.Support, f.Mana)
	}
	file := filepath.Join(t.TempDir(), "veil.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	g.handoff(healer)
	g.assist(2, g.foe(e.ID))
	if g.Shield != r.Window || g.Mana[healer] != f.Mana[healer] || g.Support[healer].ID != "" {
		t.Fatal("lost or repeated support cast")
	}
}

func TestWardThroughImpact(t *testing.T) {
	f, e := supportParty(t, "fenn")
	s := f.readiness(f.ability(f.tacticSkill("mend")))
	end := s.Duration + f.veilDuration(healer)
	f.markCast(e, "blast", end-combatStep/2, 2, f.anchor())
	mana := f.Mana[healer]
	f.assist(combatStep, e)
	if f.Support[healer].ID != "" || f.Mana[healer] != mana {
		t.Fatal("ward expires in the impact tick")
	}
	e.Remaining -= combatStep
	f.assist(combatStep, e)
	if f.Support[healer].ID != "mend" {
		t.Fatal("did not cast when ward could last through impact")
	}
}

func TestBloomBeforeBossCast(t *testing.T) {
	for _, tc := range []struct {
		name          string
		timer, stun   float64
		hits          int
		injured, cast bool
	}{
		{"opening", 1.25, 0, 0, false, false},
		{"second hit", 2.3, 0, 1, false, false},
		{"long opening", 4, 0, 2, false, true},
		{"disabled enemy", 2.3, 4, 1, false, true},
		{"urgent heal", 1.25, 0, 0, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, e := supportParty(t, "oren")
			e.Kind, e.Phase, e.Level = "warden_hound", 1, 7
			e.Timer, e.Stun, e.Hits = tc.timer, tc.stun, tc.hits
			p := f.profilePair(healer).Boss
			p.Heal, p.Damage = 80, true
			setProfile(t, f, healer, "boss", p)
			if tc.injured {
				f.Progress.HP[tank] = 2
			}
			mana := f.Mana[healer]
			f.assist(.1, e)
			if (f.Support[healer].ID == "mend") != tc.cast || (f.Mana[healer] < mana) != tc.cast || (f.Cooldowns["mend"] > 0) != tc.cast {
				t.Fatalf("unexpected heal decision %+v %v", f.Support[healer], f.decisions)
			}
		})
	}
}

func TestBloomDistantBoss(t *testing.T) {
	for _, state := range []string{"engaged", "returning", "idle", "dead", "delayed", "injury"} {
		t.Run(state, func(t *testing.T) {
			f, e := supportParty(t, "oren")
			add, boss := &f.Foes[1], &f.Foes[2]
			add.point, add.Chasing, add.Threat = e.point, true, e.Threat
			add.HP, add.MaxHP = e.HP, e.MaxHP
			boss.point = f.Members[healer].add(point{X: f.rules.Traits["bloom"].Aid.Radius + 1})
			boss.Kind, boss.Phase, boss.Hits, boss.Timer = "warden_hound", 1, 1, .1
			boss.Chasing, boss.Returning, boss.HP = state != "idle", state == "returning", 100
			boss.Threat = e.Threat
			switch state {
			case "dead":
				boss.HP = 0
			case "delayed":
				boss.Timer = 20
			case "injury":
				f.Progress.HP[tank] = 1
			}
			if f.bloomTarget(healer, boss) {
				t.Fatal("boss inside offensive range")
			}
			mana := f.Mana[healer]
			f.assist(.1, e)
			if state == "engaged" {
				if f.Support[healer].ID != "" || f.Cooldowns["mend"] > 0 || f.Mana[healer] != mana {
					t.Fatal("spent healing cooldown before distant boss attack")
				}
				return
			}
			if f.Support[healer].ID != "mend" {
				t.Fatal("suppressed available cast", f.decisions)
			}
			if state == "injury" {
				f.assist(2, e)
				if f.Progress.HP[tank] <= 1 {
					t.Fatal("reserved heal instead of treating injury")
				}
			}
		})
	}
}

func TestHybridBloom(t *testing.T) {
	f, e := supportParty(t, "oren")
	add := &f.Foes[1]
	add.point, add.Chasing, add.Threat = e.point, true, e.Threat
	add.HP, add.MaxHP = e.HP, e.MaxHP
	f.assist(.1, e)
	if f.Support[healer].Cast != f.rules.Traits["bloom"].Aid.Reason {
		t.Fatal("did not use spare mana", f.Support, f.decisions)
	}
	f.assist(2, e)
	if e.HP >= e.MaxHP || e.HP != add.HP {
		t.Fatal("did not hit both engaged targets", e.HP, add.HP)
	}
	if f.Cooldowns["mend"] <= 0 || f.Mana[healer] >= 100 {
		t.Fatal("free attack")
	}
}

func TestHybridLimits(t *testing.T) {
	for _, why := range []string{"reserve", "threshold", "hold", "single", "blast", "manual", "damage", "off", "trigger", "level", "unsafe", "fading", "impact", "heal"} {
		t.Run(why, func(t *testing.T) {
			f, e := supportParty(t, "oren")
			add := &f.Foes[1]
			add.point, add.Chasing, add.Threat = e.point, true, e.Threat
			add.HP, add.MaxHP = e.HP, e.MaxHP
			p := f.profilePair(healer).Normal
			switch why {
			case "reserve":
				p.Mana = 90
			case "threshold":
				p.Threat = 1
			case "hold":
				p.Cooldowns = "hold"
			case "single":
				add.Chasing = false
			case "blast":
				f.markCast(add, "blast", 2, 3, f.anchor())
			case "manual":
				f.handoff(healer)
			case "damage":
				p.Damage = false
			case "off":
				p.Moves = []string{}
			case "trigger":
				p.Cooldowns = "boss"
			case "level":
				f.Progress.XP = 0
			case "unsafe":
				add.Threat[tank] = 0
			case "fading":
				p.Avoid, p.Threat = true, 70
				_, threat := f.projectAttack(healer, add, bloomPower(f.heroLevel("oren")), "bloom")
				add.Threat[tank] = threat*100/float64(p.Threat) + .5 - tankThreat
				if !f.safeBloom(healer, p) {
					t.Fatal("expected a safe instant bloom")
				}
			case "heal":
				p.Damage = false
				f.Progress.HP[tank] = 2
			}
			setProfile(t, f, healer, "normal", p)
			mana := f.Mana[healer]
			f.assist(.1, e)
			if why != "impact" && why != "heal" {
				if f.Support[healer].ID != "" || f.Mana[healer] != mana {
					t.Fatal("spent automatic mana", f.Support)
				}
				return
			}
			if f.Support[healer].ID != "mend" {
				t.Fatal("missing heal")
			}
			add.Threat[tank] = 0
			f.assist(2, e)
			if e.HP != e.MaxHP || add.HP != add.MaxHP {
				t.Fatal("ignored safety on impact")
			}
			if why == "heal" {
				if f.Progress.HP[tank] <= 2 {
					t.Fatal("withheld emergency healing")
				}
				f.releaseRhythm(healer, nil, tank)
				if e.HP != e.MaxHP || add.HP != add.MaxHP {
					t.Fatal("disabled Graft still hit")
				}
				f.resolveCast("mend", e)
				if e.HP == e.MaxHP {
					t.Fatal("suppressed direct order")
				}
			}
		})
	}
}

// Replay the same nine veteran boards from a copy of a completed campaign.
// Use live commands for the party, plans, gear, skills and contract travel.
func TestCompanionCareers(t *testing.T) {
	src := os.Getenv("KITHLANDS_CAREER_SAVE")
	if src == "" {
		t.Skip("set KITHLANDS_CAREER_SAVE to a completed campaign")
	}
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"fenn", "oren"} {
		t.Run(id, func(t *testing.T) {
			total := 0
			for _, d := range fresh(t).contractBook {
				file := filepath.Join(t.TempDir(), "party.json")
				if err := os.WriteFile(file, data, 0600); err != nil {
					t.Fatal(err)
				}
				f, err := testGame(t).newField(fieldShared, file)
				if err != nil {
					t.Fatal(err)
				}
				p := &pilgrimage{campaign: &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100}, prepared: true}
				p.visit("camp")
				p.turn("swap:" + id)
				p.turn("difficulty:tempest")
				p.refit()
				p.orders()
				p.v = pulse(f, fieldCommand{Order: &fieldOrder{Hero: id, Mode: "switch", Switch: "auto"}})
				if f.Lineup[healer] != id || p.v.Party[healer].Tactic.Switch != "auto" || !f.tempestActive() || f.Marks["contract:"+d.ID] < 2 {
					t.Fatal("ineligible save", f.Lineup, p.v.Message)
				}
				p.mission("contract", d.ID)
				total += p.aidCasts
				t.Logf("CARE hero=%s board=%s aid=%d combat=%d encounters=%d downs=%d low=%d", id, d.ID, p.aidCasts, p.combat, p.encounters, p.downs, p.low)
			}
			if total == 0 {
				t.Fatal("no proactive casts in nine veteran contracts")
			}
		})
	}
}

func TestSupportMirrorWard(t *testing.T) {
	f := marchingTrio(t)
	f.unlock("fenn")
	f.swap("fenn")
	f.awardXP(3000)
	trainCore(t, f, "fenn")
	pulse(f, fieldCommand{Action: f.talentFrame("fenn").Techniques[0].Action})
	if k, r := f.activeTechnique(healer); r == 0 || k.Effect != "prism" {
		t.Fatal("mirror ward missing")
	}
	p := f.profilePair(healer).Normal
	p.Damage = false
	setProfile(t, f, healer, "normal", p)
	e := &f.Foes[0]
	f.warp(e.point)
	e.Chasing = true
	hp := e.HP
	f.Progress.HP[tank] = 2
	f.assist(.1, e)
	f.assist(2, e)
	if f.Progress.HP[tank] <= 2 || f.Shield <= 0 || e.HP != hp {
		t.Fatal("support-only mirror ward failed", f.Progress.HP, f.Shield, e.HP)
	}
	f.resolveCast("mend", e)
	if e.HP >= hp {
		t.Fatal("profile suppressed directly commanded reflection")
	}
}

func TestHybridBloomWaitsForBlockedPatient(t *testing.T) {
	f, e := supportParty(t, "oren")
	f.mesh = makeMesh([]fieldRect{{W: 16, D: 20}}, []fieldRect{{W: 1, D: 4}})
	f.Members[striker] = point{X: -2}
	f.Members[healer] = point{X: 2}
	f.Members[tank] = point{X: 2, Z: 1}
	e.point = point{X: 3}
	add := &f.Foes[1]
	add.point, add.Chasing, add.Threat = e.point, true, e.Threat
	add.HP, add.MaxHP = e.HP, e.MaxHP
	p := f.profilePair(healer).Normal
	p.Heal = 60
	setProfile(t, f, healer, "normal", p)
	f.Progress.HP[striker] = 1
	if f.aidVisible(healer, striker) {
		t.Fatal("expected blocked patient")
	}
	mana := f.Mana[healer]
	f.assist(.1, e)
	if f.Support[healer].ID != "" || f.Mana[healer] != mana || f.Cooldowns["mend"] > 0 {
		t.Fatal("spent emergency heal while patient was blocked", f.Support[healer], f.Mana[healer], f.Cooldowns["mend"])
	}
	f.Members[striker] = point{X: 1}
	f.assist(.1, e)
	if f.Support[healer].ID != "mend" || f.Support[healer].Cast == f.rules.Traits["bloom"].Aid.Reason {
		t.Fatal("did not prioritize visible patient", f.Support[healer], f.decisions)
	}
	f.assist(2, e)
	if f.Progress.HP[striker] <= 1 {
		t.Fatal("patient received no healing")
	}
}

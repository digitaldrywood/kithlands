package main

import (
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Controlled battle fixture for every authorized combination. Exercise
// resource costs, casting, hit checks, ticking enemies and auto-actions.
func TestCareerFollowThrough(t *testing.T) {
	for _, h := range fresh(t).heroes {
		for _, path := range h.Paths {
			t.Run(h.ID+"/"+path, func(t *testing.T) {
				f := marchingTrio(t)
				for _, other := range f.heroes {
					f.unlock(other.ID)
				}
				f.changeClass(h.ID + ":" + path)
				f.swap(h.ID)
				chosen := f.hero(h.ID)
				i := f.roleOrder(chosen.Role)
				if f.Lineup[i] != h.ID || chosen.ClassID != path || f.Progress.Size != 3 {
					t.Fatal(f.Lineup, f.Progress.Message)
				}
				f.awardXP(350)
				f.warp(point{})
				f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
				f.Foes = f.Foes[:2]
				for j := range f.Foes {
					e := &f.Foes[j]
					e.HP, e.MaxHP = 900, 2400
					e.Chasing, e.Returning, e.Timer = true, false, 4
					e.point = point{X: 1, Z: float64(j)}
					if chosen.Trait == "chain" {
						e.X = 6.7
					}
					f.world.Patrols[j].point = e.point
				}
				target := &f.Foes[0]
				f.Target = target.ID
				f.Attack = [3]float64{10, 10, 10}
				f.Mana = [3]float64{70, 70, 70}
				key := []string{"slash", "spark", "mend"}[i]
				s := f.readiness(f.ability(f.tacticSkill(key)))
				if !s.Upgraded || s.Reason != "" {
					t.Fatal(s)
				}
				f.cast(key)
				if f.Casting.Remaining > 0 {
					f.finishCast()
				}
				if f.Mana[i] != 70-float64(s.Cost) {
					t.Fatal("cast was not paid")
				}
				expected := f.rules.Rhythms.Paths[chosen.ClassID]
				f.linkHint(&s)
				if !strings.Contains(s.FollowThrough, expected.Name) || s.LinkName != expected.Name || s.LinkTime <= 0 {
					t.Fatalf("missing charge %v %v", s, f.events)
				}
				if i == healer || chosen.Trait == "leech" {
					f.Progress.HP[0] = 1
					f.Progress.HP[1] = 1
				}
				f.Cooldowns["guard"] = 7
				f.Attack[i] = 0
				f.events = nil
				if chosen.Trait == "spring" {
					f.Progress.HP[0] = 30
					f.hurt(target, 0, 10, false)
				}
				f.fight(.1)
				if !slices.ContainsFunc(f.events, func(ev fieldEvent) bool {
					return ev.Kind == "technique" && ev.Label == expected.Name && ev.Actor == strconv.Itoa(i)
				}) || f.Cooldowns[f.rhythmKey(i)] != 0 {
					t.Fatal("unspent charge", f.events, f.Target)
				}
				assert := func(got, want float64) {
					if math.Abs(got-want) > .001 {
						t.Errorf("%s got %.3f expected %.3f", expected.Name, got, want)
					}
				}
				v := expected.Value
				switch chosen.Trait {
				case "cleave", "bloom", "flame":
					if !slices.ContainsFunc(f.events, func(ev fieldEvent) bool { return ev.Kind == "link" && ev.Amount == int(v) }) {
						t.Error("no secondary hit", f.events)
					}
				case "ward":
					assert(target.Timer, 3.9+v)
				case "chain":
					assert(f.Cooldowns["spark"], s.Cooldown-.1-v)
				case "leech":
					assert(f.Cooldowns["guard"], 6.9-v)
				case "spring":
					if !slices.ContainsFunc(f.events, func(ev fieldEvent) bool { return ev.Kind == "mend" && ev.Actor == "2" && ev.Amount == -int(v) }) {
						t.Error("missing second heal", f.events)
					}
				case "frost":
					assert(target.Bind, target.Stun+v)
				case "barrier":
					if max(f.Mana[0], f.Mana[1]) < 70+v {
						t.Fatal("no companion mana")
					}
				}
				f.events = nil
				f.Attack[i] = 0
				f.fight(.1)
				for _, ev := range f.events {
					if ev.Kind == "technique" {
						t.Error("double effect")
					}
				}
			})
		}
	}
}
func TestCareerRecovery(t *testing.T) {
	f := marchingTrio(t)
	f.awardXP(349)
	f.Foes[0].Chasing = true
	f.resolveCast("mend", nil)
	k := f.rhythmKey(healer)
	if f.Cooldowns[k] > 0 {
		t.Fatal("early follow-up")
	}
	f.awardXP(1)
	f.resolveCast("mend", nil)
	if f.Cooldowns[k] == 0 {
		t.Fatal("missing follow-up")
	}
	path := filepath.Join(t.TempDir(), "party.json")
	if err := f.save(path); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, path)
	if err != nil || g.Cooldowns[k] != f.Cooldowns[k] {
		t.Fatal("lost window", err)
	}
	g.recall()
	if g.Cooldowns[k] > 0 {
		t.Fatal("carried to camp")
	}
	f.Foes = nil
	f.fight(f.rules.Rhythms.Window + .1)
	if f.Cooldowns[k] > 0 {
		t.Fatal("stale window")
	}
	f.resolveCast("mend", nil)
	if f.Cooldowns[k] > 0 {
		t.Fatal("precharged out of combat")
	}
}

func TestCareerSoloMend(t *testing.T) {
	f := fresh(t)
	f.changeClass("alden:spring")
	f.Progress.HP[0] = f.member(f.Progress, 0).MaxHP / 2
	enemy := &foeState{}
	enemy.HP = 1
	if f.prioritizeHeal(0, enemy, true) || !f.prioritizeHeal(0, enemy, false) {
		t.Fatal("wrong finisher")
	}
	enemy.HP = 100
	if !f.prioritizeHeal(0, enemy, true) {
		t.Fatal("no recovery")
	}
	f.Cooldowns["solo-mend"] = 1
	if f.prioritizeHeal(0, enemy, true) {
		t.Fatal("back to back healing")
	}
	f.Progress.HP[0] = 1
	if !f.prioritizeHeal(0, enemy, true) {
		t.Fatal("critical HP ignored")
	}
}

func TestCareerSoloMendDamageThreshold(t *testing.T) {
	f := fresh(t)
	f.changeClass("alden:spring")
	f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
	f.Progress.HP[0] = 1
	enemy := &foeState{}
	enemy.Chasing = true
	base := f.healerStrike(0)
	check := func(name string, hp int, heal bool) {
		t.Helper()
		enemy.HP, enemy.MaxHP = hp, hp
		before := partyFractions(f)
		for range 2 {
			if got := f.automaticPatient(0, enemy, 100); (got == 0) != heal {
				t.Errorf("%s at %d HP: chose patient %d, expected heal %t", name, hp, got, heal)
			}
		}
		if before != partyFractions(f) {
			t.Fatal("choosing a patient consumed the bonus")
		}
	}
	check("ordinary", base, false)
	check("ordinary", base+1, true)
	f.Afterlife = &fieldRecovery{Stage: "weak", Remaining: 30}
	check("weak", base, true)
	f.Afterlife = nil
	for range 5 {
		trainNode(t, f, "alden", talentIndex(2, 12))
	}
	check("River bend", base+1, false)
	check("River bend", base+2, true)
	f.Equipment = append(f.Equipment, fieldItem{OwnerID: "alden", Slot: "main_hand", Equipped: true, Power: 5})
	check("River bend with weapon", base+6, false)
	foe := positionParty(f, point{X: 2})
	foe.HP, foe.MaxHP = base+6, base+6
	f.Mana[0] = 100
	f.Attack[0] = 0
	f.fight(.01)
	if foe.HP != 0 || f.Mana[0] != 100 {
		t.Fatalf("expected a killing strike without spending mana, enemy HP %d, mana %v", foe.HP, f.Mana[0])
	}
}

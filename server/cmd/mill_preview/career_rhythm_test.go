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
				switch path {
				case "cleave", "bloom", "flame", "spring":
					v = math.Round(float64(f.signatureBase(i)) * v)
				case "oath", "barrier":
					v *= fieldMaxMana
				}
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

func TestCareerSoloMendCadence(t *testing.T) {
	for _, haste := range []float64{0, 3, 5} {
		f := fresh(t)
		f.changeClass("alden:spring")
		f.awardXP(f.rules.Levels[len(f.rules.Levels)-1])
		trainNode(t, f, "alden", 5)
		if f.talent(0, "tempo") <= 0 {
			t.Fatal("missing tempo rank")
		}
		_, e := startProfileFight(t, f)
		f.Attack[0], f.Haste = 0, haste
		half := f.member(f.Progress, 0).MaxHP / 2
		var turns string
		for tick := 0; tick < 200 && len(turns) < 3; tick++ {
			f.Progress.HP[0] = half
			before := e.HP
			f.fight(combatStep)
			if f.Progress.HP[0] > half {
				turns += "H"
			}
			if e.HP < before {
				turns += "A"
			}
		}
		if turns != "HAH" {
			t.Errorf("haste %gs at half health, expected heal, attack, heal, got %s", haste, turns)
		}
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

func TestCareerRhythmScaling(t *testing.T) {
	for _, tc := range []struct {
		hero, path string
		percent    int
	}{
		{"alden", "cleave", 33},
		{"rook", "flame", 16},
		{"oren", "bloom", 45},
		{"mira", "spring", 20},
		{"brin", "oath", 6},
		{"fenn", "barrier", 6},
	} {
		t.Run(tc.path, func(t *testing.T) {
			last := 0
			for _, level := range []int{6, 50} {
				f := marchingTrio(t)
				if !slices.Contains(f.Lineup[:], tc.hero) {
					f.unlock(tc.hero)
					f.changeClass(tc.hero + ":" + tc.path)
					f.swap(tc.hero)
				}
				trainToVeteranLevel(f, level)
				i := slices.Index(f.Lineup[:], tc.hero)
				if i < 0 || f.hero(tc.hero).ClassID != tc.path || f.heroLevel(tc.hero) != level {
					t.Fatalf("wrong party at level %d: %v", level, f.Lineup)
				}
				r := f.rules.Rhythms.Paths[tc.path]
				if !strings.Contains(roadmapEntry(t, f.abilityRoadmap(tc.hero), "rhythm").Detail, strconv.Itoa(tc.percent)+"%") {
					t.Fatalf("missing %d%% in %s", tc.percent, r.Name)
				}
				f.warp(point{})
				f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
				f.Foes = f.Foes[:2]
				for j := range f.Foes {
					e := &f.Foes[j]
					e.point, e.Chasing = point{X: 1, Z: float64(j)}, true
					e.HP, e.MaxHP = 40000, 100000
				}
				f.Leader = i
				f.Shield = 1
				key := f.rhythmKey(i)
				mana := tc.path == "oath" || tc.path == "barrier"
				for _, equipped := range []bool{false, true} {
					if equipped {
						if mana {
							break
						}
						item := f.rewardItem([]string{"stonecut", "starfall", "linden"}[i], 2, 6)
						item.Equipped, item.OwnerID = true, tc.hero
						f.Equipment = append(f.Equipment, item)
					}
					base := f.signatureBase(i)
					if mana {
						base = fieldMaxMana
					}
					total := 0
					for range 100 {
						f.Cooldowns[key] = f.rules.Rhythms.Window
						f.Progress.HP[tank] = 1
						f.Mana = [3]float64{0, 80, 80}
						hp := f.Foes[0].HP + f.Foes[1].HP
						if tc.path == "spring" {
							f.ripple(tank)
							total += f.Progress.HP[tank] - 1
						} else {
							f.releaseRhythm(i, &f.Foes[0], tank)
							if mana {
								total += int(f.Mana[tank])
							} else {
								total += hp - f.Foes[0].HP - f.Foes[1].HP
							}
						}
						if f.Cooldowns[key] != 0 {
							t.Fatalf("unspent %s", r.Name)
						}
					}
					t.Logf("level %d, weapon %t: 100 %s releases gave %d", level, equipped, r.Name, total)
					if total != base*tc.percent || (!mana && total <= last) {
						t.Fatalf("level %d, weapon %t: 100 releases of %s gave %d, want %d, previous %d", level, equipped, r.Name, total, base*tc.percent, last)
					}
					last = total
				}
			}
		})
	}
}

func TestCareerRhythmThreat(t *testing.T) {
	for _, hero := range []string{"rook", "oren"} {
		t.Run(hero, func(t *testing.T) {
			f := marchingTrio(t)
			if hero == "oren" {
				f.unlock(hero)
				f.swap(hero)
			}
			trainToVeteranLevel(f, 50)
			i := slices.Index(f.Lineup[:], hero)
			p := f.profilePair(i).Normal
			p.Damage, p.Avoid, p.Threat = true, true, 80
			setProfile(t, f, i, "normal", p)
			e := positionParty(f, point{X: 1})
			e.HP, e.MaxHP = 4000, 10000
			e.Threat[tank] = 100 - tankThreat
			key := f.rhythmKey(i)
			rule := f.rules.Rhythms.Paths[f.hero(hero).ClassID]
			base := float64(f.signatureBase(i)) * rule.Value
			for n := 1; n <= 10; n++ {
				f.Cooldowns[key] = f.rules.Rhythms.Window
				damage := int(math.Round(base*float64(n)) - math.Round(base*float64(n-1)))
				e.Threat[i] = 81 - float64(damage)
				hp, before := e.HP, partyFractions(f)
				f.releaseRhythm(i, e, tank)
				if e.HP != hp || partyFractions(f) != before || f.Cooldowns[key] == 0 {
					t.Fatalf("%s spent an unsafe charge at 81%% threat", rule.Name)
				}
				e.Threat[i]--
				f.releaseRhythm(i, e, tank)
				if hp-e.HP != damage || e.Threat[i] != 80 || f.Cooldowns[key] != 0 {
					t.Fatalf("%s at 80%% threat expected %d, dealt %d with %.1f threat", rule.Name, damage, hp-e.HP, e.Threat[i])
				}
			}
		})
	}
}

func TestRippleFerryFollowUp(t *testing.T) {
	f := marchingTrio(t)
	trainToVeteranLevel(f, 6)
	ferry, bat := f.liveFoe("ferry")
	ravens, wolf := f.liveFoe("ravens")
	f.warp(bat.point)
	f.Members[healer], f.Members[striker] = bat.add(point{Z: 4}), bat.add(point{Z: 5})
	f.Cooldowns[f.rhythmKey(healer)] = f.rules.Rhythms.Window
	bat.Chasing, wolf.Chasing = true, true
	echo, rush := f.currentPatrol(ferry).FollowUp, f.currentPatrol(ravens).Opener
	f.markCast(bat, echo.Name, combatStep, echo.Radius, f.anchor())
	f.markCast(wolf, rush.Name, 2*combatStep, rush.Radius, f.anchor())
	f.Progress.HP[tank] = 36
	hp := f.Progress.HP[tank]
	m := f.frame(false).Party[tank]
	survives := f.survivesWarnings(tank, nil)
	f.advanceFoe(ferry, combatStep)
	afterEcho := f.Progress.HP[tank]
	f.advanceFoe(ravens, 2*combatStep)
	if afterEcho == 0 || f.Progress.HP[tank] != 0 || f.Cooldowns[f.rhythmKey(healer)] > 0 {
		t.Fatal("expected Ripple to trigger before the second hit downs the tank")
	}
	t.Logf("HP %d -> %d -> %d, forecast %d, lethal %t, survives %t", hp, afterEcho, f.Progress.HP[tank], m.ImpactTotal, m.ChainLethal, survives)
	if m.ImpactDamage != hp-afterEcho || !m.ChainLethal || survives {
		t.Fatal("wounding echo and rush disagree with forecast")
	}
}

func TestCareerRippleWarnings(t *testing.T) {
	for _, tc := range []struct {
		name      string
		recipient int
	}{
		{"simultaneous", tank},
		{"successive", tank},
		{"shared", tank},
		{"surviving ally", striker},
		{"full refund", tank},
		{"lethal", -1},
		{"blocked", -1},
		{"expired", -1},
		{"wounded", tank},
		{"lost healer", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := marchingTrio(t)
			trainToVeteranLevel(f, 6)
			f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, nil)
			f.warp(point{X: -2})
			f.Members[tank], f.Members[striker], f.Members[healer] = point{X: -2}, point{X: 2, Z: 3}, point{X: 2}
			key := f.rhythmKey(healer)
			f.Cooldowns[key] = f.rules.Rhythms.Window
			switch tc.name {
			case "shared", "surviving ally":
				f.Members[striker] = f.Members[tank]
			case "full refund":
				f.Shield = 1
			case "blocked":
				f.mesh = makeMesh([]fieldRect{{W: 32, D: 32}}, []fieldRect{{W: 1, D: 4}})
			case "expired":
				f.Cooldowns[key] = combatStep
			case "wounded":
				f.Cooldowns["wound:"+f.Lineup[tank]] = 1
			case "lost healer":
				f.Progress.HP[healer] = 0
			}
			f.Foes = f.Foes[:2]
			end := combatStep
			for j := range f.Foes {
				e := &f.Foes[j]
				e.point, e.Chasing, e.Level = point{X: -2, Z: 1}, true, 4
				f.world.Patrols[j].point = e.point
				if j == 1 && tc.name == "successive" {
					end = 2 * combatStep
				}
				f.markCast(e, "Sweep", end, 1, f.Members[tank])
			}
			last := tank
			if tc.name == "shared" || tc.name == "surviving ally" {
				last = striker
			}
			for i := tank; i <= last; i++ {
				hp := 0
				for j := range f.Foes {
					e := &f.Foes[j]
					hp += f.incomingDamage(e, i, f.announcedPower(e), true, f.guarded(i))
					if i == tank && (tc.name == "lethal" || tc.name == "surviving ally") {
						break
					}
				}
				if tc.name == "full refund" {
					hp = f.member(f.Progress, i).MaxHP
				}
				f.Progress.HP[i] = hp
			}
			f.Attack = [3]float64{10, 10, 10}
			f.Mana = [3]float64{}
			hp, balance, remaining, events := f.Progress.HP, partyFractions(f), f.Cooldowns[key], len(f.events)
			preview := f.frame(false).Party
			window := rescueWindow{warnings: f.orderedBlasts(), at: end}
			for i := tank; i <= last; i++ {
				want := i == tc.recipient
				hud := !preview[i].ImpactLethal && !preview[i].ChainLethal
				tactics := f.survivesWarnings(i, nil)
				rescue := window.survives(f, i, hp[i], 0)
				if hud != want || tactics != want || rescue != want {
					t.Errorf("slot %d survival: HUD %t, tactics %t, rescue %t, expected %t", i, hud, tactics, rescue, want)
				}
			}
			if f.Progress.HP != hp || partyFractions(f) != balance || f.Cooldowns[key] != remaining || len(f.events) != events {
				t.Fatal("preview changed live state")
			}
			for elapsed := 0.; elapsed < end; elapsed += combatStep {
				f.fight(combatStep)
			}
			released := 0
			for _, ev := range f.events[events:] {
				if ev.Kind == "technique" && ev.Label == "Ripple" {
					released++
				}
			}
			if released > 1 || (released == 1) != (tc.recipient >= 0) {
				t.Fatalf("unexpected Ripple release count %d", released)
			}
			for i := tank; i <= last; i++ {
				damage := max(preview[i].ImpactDamage, preview[i].ImpactTotal)
				if loss := hp[i] - f.Progress.HP[i]; loss != damage {
					t.Errorf("slot %d: preview %d damage, landed %d", i, damage, loss)
				}
				if (f.Progress.HP[i] > 0) != (i == tc.recipient) {
					t.Fatalf("slot %d started with %d and ended with %d, events %v", i, hp[i], f.Progress.HP[i], f.events)
				}
			}
		})
	}
}

func TestCareerLastHealer(t *testing.T) {
	f := marchingTrio(t)
	f.Progress.HP[tank], f.Progress.HP[striker] = 0, 0
	f.Progress.HP[healer] = f.member(f.Progress, healer).MaxHP / 2
	enemy := &foeState{}
	enemy.HP = 1
	if f.prioritizeHeal(healer, enemy, true) {
		t.Fatal("last survivor missed a finishing strike")
	}
	enemy.HP = 200
	f.Cooldowns["solo-mend"] = 1
	if f.prioritizeHeal(healer, enemy, true) || !f.prioritizeHeal(healer, enemy, false) {
		t.Fatal("last healer lost attack cadence")
	}
	f.Progress.HP[healer] = 1
	if !f.prioritizeHeal(healer, enemy, true) {
		t.Fatal("last healer ignored lethal pressure")
	}
	f.Progress.HP[healer] = f.member(f.Progress, healer).MaxHP
	f.Progress.HP[striker] = 1
	if !f.prioritizeHeal(healer, enemy, true) {
		t.Fatal("ignored a revived ally")
	}
}

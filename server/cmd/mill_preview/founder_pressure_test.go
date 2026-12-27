package main

import (
	"fmt"
	"os"
	"slices"
	"testing"
)

func founderBasic(v fieldFrame) string {
	for _, s := range v.Skills {
		if s.Basic && !s.Locked && s.Remaining == 0 {
			return s.ID
		}
	}
	return ""
}

func founderPull(t *testing.T, g *game, hero, path string, count int, active bool) (string, int, int) {
	t.Helper()
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	v := pulse(f, fieldCommand{Action: "create:" + hero + ":" + path})
	if v.Creating || v.Level != 1 || v.Story.ID != hero {
		t.Fatal("failed to create", hero, path)
	}
	story := f.story(hero)
	playChapter(t, f, story, 0)
	id := story.stepID(1)
	index := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == id })
	if index < 0 {
		t.Fatal("no opening opponent", id)
	}
	opponents := []int{index}
	for i := 1; i < count; i++ {
		e, p := f.Foes[index], f.world.Patrols[index]
		e.ID = fmt.Sprintf("%s_extra%d", id, i)
		p.ID = e.ID
		if native := f.natives[id]; native != nil {
			f.natives[e.ID] = native
		}
		opponents = append(opponents, len(f.Foes))
		f.Foes = append(f.Foes, e)
		f.world.Patrols = append(f.world.Patrols, p)
	}
	low, elapsed := 100, 0
	v = pulse(f, fieldCommand{Action: "use:" + id})
	for range 500 {
		cmd := fieldCommand{}
		if v.Combat {
			elapsed++
			if active && elapsed%8 == 0 && f.Casting.Remaining <= 0 {
				cmd.Action = founderBasic(v)
			}
		}
		v = pulse(f, cmd)
		if f.Home == nil {
			return "wipe", 0, elapsed
		}
		low = min(low, 100*f.Progress.HP[0]/f.member(f.Progress, 0).MaxHP)
		if !slices.ContainsFunc(opponents, func(i int) bool { return f.Foes[i].HP > 0 }) {
			return "win", low, elapsed
		}
	}
	return "timeout", low, elapsed
}

func TestFounderPressure(t *testing.T) {
	if os.Getenv("KITHLANDS_FOUNDER_PRESSURE") == "" {
		t.Skip("set KITHLANDS_FOUNDER_PRESSURE=1 to compare ordinary attacks and basic skills")
	}
	g := testGame(t)
	g.chooseFounder = true
	heroes := fresh(t).heroes
	for count := 1; count <= 3; count++ {
		for _, active := range []bool{false, true} {
			outcomes := map[string]int{}
			tries, lowHP, sumHP, ticks := 0, 100, 0, 0
			for _, h := range heroes {
				for _, path := range h.Paths {
					outcome, low, elapsed := founderPull(t, g, h.ID, path, count, active)
					if elapsed == 0 {
						t.Fatal("no encounter", h.ID, path)
					}
					outcomes[outcome]++
					tries++
					ticks += elapsed
					sumHP += low
					lowHP = min(lowHP, low)
				}
			}
			t.Logf("pack=%d active=%t wins=%d/%d wipes=%d timeouts=%d mean low HP=%.1f%% min=%d%% mean combat time=%.1fs", count, active, outcomes["win"], tries, outcomes["wipe"], outcomes["timeout"], float64(sumHP)/float64(tries), lowHP, float64(ticks)*.1/float64(tries))
		}
	}
}

func TestThirdLevelPressure(t *testing.T) {
	if os.Getenv("KITHLANDS_FOUNDER_PRESSURE") == "" {
		t.Skip("set KITHLANDS_FOUNDER_PRESSURE=1 to compare third level patrols")
	}
	g := testGame(t)
	g.chooseFounder = true
	heroes := fresh(t).heroes
	for _, id := range []string{"ravens", "ruin"} {
		for _, active := range []bool{false, true} {
			wins, tries, lowSum, armored, armoredWins, maxArmor := 0, 0, 0, 0, 0, 0
			for _, h := range heroes {
				for _, path := range h.Paths {
					f, err := g.newField(fieldShared, "")
					if err != nil {
						t.Fatal(err)
					}
					pulse(f, fieldCommand{Action: "create:" + h.ID + ":" + path})
					f.endSolo()
					f.Progress.XP = f.rules.Levels[2]
					f.rest(&f.Progress)
					e := f.foe(id)
					if e == nil || e.Level != 3 || f.heroLevel(h.ID) != 3 {
						t.Fatal("invalid fixture", id, h.ID)
					}
					start := e.add(point{-1.5, 0})
					if id == "ravens" {
						index, _ := f.liveFoe(id)
						route := f.currentPatrol(index)
						e.point = point{route.ToX, route.ToZ}
						start = e.add(point{3.1, 0})
					}
					f.warp(start)
					bat := f.foe("ferry")
					_, armor, _, _, _ := f.memberBonuses(0)
					absorb := (f.member(f.Progress, 0).ArmorAbsorb + armor) / 3
					maxArmor = max(maxArmor, absorb)
					if absorb > 0 {
						armored++
					}
					v := pulse(f, fieldCommand{})
					if !v.Combat {
						t.Fatal("patrol failed to engage", id)
					}
					low := 100
					for i := 1; i <= 500; i++ {
						cmd := fieldCommand{}
						if active && i%8 == 0 && f.Casting.Remaining <= 0 {
							cmd.Action = founderBasic(v)
							for _, skill := range v.Skills {
								if skill.Counter {
									cmd.Action = skill.ID
									break
								}
							}
						}
						v = pulse(f, cmd)
						if bat.Chasing {
							t.Fatal("the ferry bat joined the solo trial")
						}
						low = min(low, 100*f.Progress.HP[0]/f.member(f.Progress, 0).MaxHP)
						if e.HP == 0 {
							wins++
							if absorb > 0 {
								armoredWins++
							}
							break
						}
						if !v.Combat {
							low = 0
							break
						}
					}
					if active && e.HP > 0 {
						t.Errorf("%s/%s could not clear %s", h.ID, path, id)
					}
					lowSum += low
					tries++
				}
			}
			t.Logf("id=%s active=%t wins=%d/%d mean low HP=%.1f%% armored=%d/%d maxAbsorb=%d", id, active, wins, tries, float64(lowSum)/float64(tries), armoredWins, armored, maxArmor)
		}
	}
}

func TestSoloPatrolArmor(t *testing.T) {
	g := testGame(t)
	g.chooseFounder = true
	f, err := g.newField(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	pulse(f, fieldCommand{Action: "create:alden:cleave"})
	f.endSolo()
	e := f.foe("ravens")
	_, armor, _, _, ward := f.memberBonuses(0)
	absorb := (f.member(f.Progress, 0).ArmorAbsorb + armor) / 3
	if e == nil || ward != 0 || absorb < 1 || f.Progress.Size != 1 {
		t.Fatal("invalid armored solo fixture", absorb, ward)
	}
	damage := func(e *foeState, level, enemyLevel int, heavy bool) int {
		f.Progress.XP = f.rules.Levels[level-1]
		e.Level = enemyLevel
		f.Progress.HP[0] = 100
		f.hurt(e, 0, 10, heavy)
		return 100 - f.Progress.HP[0]
	}
	for _, pair := range [][2]int{{1, 1}, {2, 2}, {1, 3}, {2, 3}, {3, 1}, {3, 2}, {3, 3}, {10, 3}} {
		level, enemyLevel := pair[0], pair[1]
		basic := damage(e, level, enemyLevel, false)
		want := basic * 2
		if enemyLevel >= 3 {
			want += absorb
		}
		if got := damage(e, level, enemyLevel, true); got != want {
			t.Errorf("levels %v heavy damage %d, want %d", pair, got, want)
		}
	}
	guardian := f.foe("rowan_boss")
	if guardian == nil || !f.elite(guardian) || f.elite(e) {
		t.Fatal("expected one patrol and one guardian")
	}
	for _, pair := range []struct {
		size int
		ally string
	}{{1, ""}, {2, "rook"}, {3, "mira"}} {
		if pair.ally != "" {
			f.unlock(pair.ally)
		}
		if f.Progress.Size != pair.size || f.Lineup[0] != "alden" {
			t.Fatal("unexpected group", f.Lineup)
		}
		f.Shield = 0
		basic := damage(e, 3, 3, false)
		if got := damage(e, 3, 3, true); got != basic*2+absorb {
			t.Errorf("size %d patrol heavy hit %d, want %d", pair.size, got, basic*2+absorb)
		}
		if damage(e, 3, 2, true) != basic*2 {
			t.Error("starter patrol lost armor protection", pair.size)
		}
		f.Shield = 1
		if damage(e, 3, 3, true) != damage(e, 3, 2, true) {
			t.Error("guard lost armor protection", pair.size)
		}
		for _, shield := range []float64{0, 1} {
			f.Shield = shield
			for _, level := range []int{2, 3, 4, 10} {
				for _, heavy := range []bool{false, true} {
					got := damage(guardian, 3, level, heavy)
					if want := damage(e, 3, level, heavy); got != want {
						t.Errorf("size %d shield %g level %d heavy %t: guardian damage %d, patrol %d", pair.size, shield, level, heavy, got, want)
					}
				}
			}
		}
	}
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The two hits must remain individually readable and avoidable even on
// reloading a save between the initial mark and the first impact.
func TestTempestOpening(t *testing.T) {
	pair := func(tier int, tempest bool) *fieldSession {
		t.Helper()
		f := contractParty(t, "alden")
		if tempest {
			f.setDifficulty("tempest")
		}
		if tier > 1 {
			f.questItem("contract:alden", tier-1)
		}
		f.contractAction("alden")
		f.Contract.Index = 1
		center := f.contractGoal().point
		f.Members = [3]point{center, center.add(point{1, 0}), center.add(point{-3, 0})}
		f.spawnWave()
		return f
	}
	normal := pair(3, false)
	for _, f := range []*fieldSession{normal, pair(1, true), pair(2, true)} {
		for _, e := range f.contractEnemies() {
			if e.Cast != "" {
				t.Fatal("opening leaked into standard or early contracts")
			}
		}
	}
	f := pair(3, true)
	r := f.rules.Tempest.Opening
	duo := f.contractEnemies()
	for i, e := range duo {
		if !liveBlast(e) || e.Cast != r.Name || e.Remaining != r.Windup+float64(i)*r.Stagger || e.MaxHP != normal.contractEnemies()[i].MaxHP {
			t.Fatalf("bad opening %d: %+v", i, e)
		}
	}
	if duo[0].Marked != 4 || duo[1].Marked != 3 {
		t.Fatal("expected separated back and front rank", duo[0].Marked, duo[1].Marked)
	}
	frame := fieldFrame{Party: make([]fieldMember, 3)}
	f.forecast(&frame)
	f.contractFrame(&frame)
	if frame.Party[2].Impact != r.Windup || frame.Party[0].Impact != r.Windup+r.Stagger || !strings.Contains(frame.Story.Description, r.Warning) || !strings.Contains(f.difficultyCard().Risk, r.Name) {
		t.Fatal("missing danger or contract warnings")
	}
	file := filepath.Join(t.TempDir(), "opening.json")
	if err := f.save(file); err != nil {
		t.Fatal(err)
	}
	g, err := testGame(t).newField(fieldShared, file)
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range g.contractEnemies() {
		if *e != *duo[i] {
			t.Fatal("changed warning after reload")
		}
	}
	// Step off the first mark. Its original center must not follow the
	// healer, and the second circle must still resolve independently.
	first := slices.IndexFunc(g.Foes, func(e foeState) bool { return duo[0].ID == e.ID })
	second := slices.IndexFunc(g.Foes, func(e foeState) bool { return duo[1].ID == e.ID })
	g.Members[2] = g.Members[0]
	before := g.Progress.HP
	g.advanceFoe(first, r.Windup)
	if g.Progress.HP != before || !liveBlast(&g.Foes[second]) {
		t.Fatal("first strike followed the party or cancelled the second")
	}
	g.advanceFoe(second, r.Windup+r.Stagger)
	for i, hp := range g.Progress.HP {
		if hp >= before[i] {
			t.Fatalf("unanswered second strike missed party member %d", i)
		}
	}
	// Repeat from the initial state with a targeted interrupt and guard.
	f.resolveCast("interrupt", duo[0])
	if liveBlast(duo[0]) || !liveBlast(duo[1]) {
		t.Fatal("interrupt did not isolate one caster")
	}
	f.Members[2] = f.Members[0]
	f.resolveCast("guard", duo[1])
	f.advanceFoe(second, r.Windup+r.Stagger)
	if guarded, direct := before[tank]-f.Progress.HP[tank], before[tank]-g.Progress.HP[tank]; guarded <= 0 || guarded >= direct {
		t.Fatal("guard failed to reduce impact", guarded, direct)
	}
	g.Contract.Index = len(g.contract("alden").Stages) - 1
	for _, e := range g.contractEnemies() {
		e.HP = 0
	}
	g.spawnWave()
	if g.contractEnemies()[0].Cast != "" {
		t.Fatal("guardian lost its own opening")
	}
	g.rules.Tempest.Opening.Windup = .5
	if g.checkTempest() == nil {
		t.Fatal("accepted unreadable warning")
	}
}

func TestVeteranWipeMetrics(t *testing.T) {
	f, i := veteranGuardian(t)
	f.Progress.HP = [3]int{1, 1, 1}
	f.markCast(&f.Foes[i], "danger", .15, 4, f.anchor())
	c := &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100}
	c.tick("")
	if c.downs != 3 || c.wipes != 1 || c.low != 0 || !f.canSwap() || f.Contract != nil {
		t.Fatal("failed to count a simultaneous wipe", c.downs, c.low, c.v.Message)
	}
}

// Compare the same nine veteran boards and seeded gear under standard
// rules, column tactics, and a spread formation with evasive orders.
func TestVeteranPressureMatrix(t *testing.T) {
	if os.Getenv("KITHLANDS_VETERAN_PRESSURE") == "" {
		t.Skip("set KITHLANDS_VETERAN_PRESSURE=1 for the veteran contract matrix")
	}
	for _, seed := range []int64{2048, 7331, 9107} {
		for _, style := range []string{"normal", "previous", "column", "mobile"} {
			t.Run(fmt.Sprintf("%d/%s", seed, style), func(t *testing.T) {
				for _, d := range fresh(t).contractBook {
					f := contractParty(t, "alden")
					f.Seed = seed
					f.Equipment[0].Equipped = false // Apply all gear through the normal equip action below.
					f.unlock(d.ID)
					f.Chapters[d.ID] = len(f.story(d.ID).Steps)
					f.questItem("contract:"+d.ID, 2)
					f.Progress.XP = f.rules.Levels[9]
					f.Progress.Weave = 4
					f.rest(&f.Progress)
					for _, id := range []string{"bracken", "starfall", "linden"} {
						f.rollGear(id, 2)
					}
					if style == "previous" {
						// Reproduce pre-opening Tempest in this copy only.
						f.rules.Tempest.Opening.Tier = 4
					}
					if style != "normal" {
						f.setDifficulty("tempest")
						if !f.tempestActive() {
							t.Fatal("tempest not active")
						}
					}
					p := &pilgrimage{campaign: &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100}, mobile: style == "mobile"}
					if p.mobile {
						p.specialize = 1
					}
					p.prepared = true
					p.refit()
					p.prepared = false
					p.orders()
					if (p.v.Formation == "spread") != p.mobile {
						t.Fatal("unexpected formation", p.v.Formation)
					}
					clear := p.attemptMission("contract", d.ID)
					if !clear {
						if !strings.Contains(f.Progress.Message, "Defeated") || !f.canSwap() {
							p.fail("lost contract outside recovery")
						}
						if p.low != 0 || p.downs < 3 {
							t.Fatal("incomplete wipe count")
						}
					}
					t.Logf("VETERAN seed=%d style=%s board=%s clear=%t combat=%d encounters=%d low=%d", seed, style, d.ID, clear, p.combat, p.encounters, p.low)
					if !clear && (p.mobile || style == "normal") {
						t.Errorf("party wiped in %s", d.ID)
					}
				}
			})
		}
	}
}

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLoftWatch(t *testing.T) {
	dir := trialBandDir(t)
	f := marchingTrio(t)
	f.openSchool()
	f.awardXP(f.rules.Levels[14] - f.Progress.XP)
	p := &pilgrimage{campaign: &campaign{t: t, f: f, low: 100}, path: filepath.Join(t.TempDir(), "loft.json")}
	trialCheckpoint(p, dir)
	f = p.f
	f.awardXP(f.rules.Levels[19] - f.Progress.XP)
	f.rest(&f.Progress)
	f.warpInFormation(f.place(lightReturn).point)
	if f.foe(loftCollector) != nil || f.loftAvailable() {
		t.Fatal("premature challenge")
	}
	f.questItem("done:shoal_light", 1)
	f.shoalReply(lightReturn, "loft:call")
	if f.foe(loftCollector) != nil {
		t.Fatal("skipped warning")
	}
	call := func() { f.shoalReply(lightReturn, "loft:ask"); f.shoalReply(lightReturn, "loft:call") }
	call()
	i, e := f.liveFoe(loftCollector)
	if e == nil || !e.Chasing || !f.elite(e) {
		t.Fatal("collector did not answer")
	}
	patrol := f.currentPatrol(i)
	f.Members[0] = e.point.add(point{X: 3})
	f.Members[1] = e.point.add(point{X: 4})
	f.Members[2] = e.point.add(point{X: 9})
	if !f.collectorAim(e, patrol) || e.Marked != 4 {
		t.Fatal("did not aim at rear")
	}
	trialCheckpoint(p, dir)
	f = p.f
	e = f.foe(loftCollector)
	if e == nil || e.Marked != 4 || e.CrewBeat != 1 {
		t.Fatal("lost rear shot")
	}
	f.stopCast(e)
	if e.Remaining > 0 || f.collectorAim(e, patrol) {
		t.Fatal("repeated interrupted bolt")
	}
	e.disengage()
	p.tick("")
	if f.Marks[loftRun] != 0 || f.foe(loftCollector) != nil {
		t.Fatal("could not abandon")
	}
	f.warpInFormation(f.place(lightReturn).point)
	call()
	e = f.foe(loftCollector)
	if e == nil || e.CrewBeat != 0 || e.HP != e.MaxHP {
		t.Fatal("dirty retry")
	}
	f.resolveHit(e, 0, e.MaxHP, "attack", "", false)
	if f.Marks[loftRun] != loftSafe || f.loftAvailable() {
		t.Fatal("unpaid victory")
	}
	piles := len(f.Drops)
	call()
	if len(f.Drops) != piles || f.foe(loftCollector) != nil {
		t.Fatal("repeat defender")
	}
}

func TestEarnedCutter(t *testing.T) {
	root := os.Getenv("KITHLANDS_CUTTER_REPLAY")
	if root == "" {
		t.Skip("requires Lightship return boat saves")
	}
	dir := trialBandDir(t)
	game := trialGame20(t)
	soakHP := map[string]int{}
	for _, mode := range []string{"solo", "free", "short", "late", "solo-idle", "free-idle", "late-idle", "mantle-on", "mantle-off"} {
		t.Run(mode, func(t *testing.T) {
			key, idle := strings.CutSuffix(mode, "-idle")
			file := "auto-boat.json"
			soak := strings.HasPrefix(mode, "mantle-")
			if soak {
				key = "late"
				idle = true
			}
			if key == "solo" {
				file = "solo-boat.json"
				key = "free"
			}
			path := restSaveCopy(t, filepath.Join(root, key, file))
			f, err := game.newField(dir, path)
			if err != nil {
				t.Fatal(err)
			}
			c := &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), walkQuests: true, dodgeWarnings: true, pressure: &partyPressure{}, low: 100}
			if soak {
				i := f.clothWearer()
				if i != healer {
					t.Fatal("Mira is missing her mantle")
				}
				if mode == "mantle-off" {
					g := f.rewardLoadout(f.hero(f.Lineup[i])).worn["shoulders"]
					c.turn("equip:" + g.ID)
					if f.clothWearer() != -1 {
						t.Fatal("unequip failed")
					}
				}
			}
			if soak {
				slot, manual := healer, 0
				c.input(fieldCommand{Leader: &slot})
				if f.Leader != healer {
					t.Fatal("healer switch failed")
				}
				for _, id := range f.Lineup[:healer] {
					c.input(fieldCommand{Order: &fieldOrder{Hero: id, Mode: "plan", Plan: &manual}})
				}
			}
			if !idle && f.Progress.Size > 1 {
				c.input(fieldCommand{Formation: "spread"})
			}
			c.visit(lightReturn)
			replyPier(c, lightReturn, ":loft:ask")
			t.Log(c.v.Council.Clue)
			if mode == "solo" {
				if !strings.Contains(c.v.Council.Clue, "HP") {
					t.Fatal("no prep advice")
				}
				replyPier(c, lightReturn, ":loft:back")
				c.visit("shoal_bunk")
				c.visit(lightReturn)
				replyPier(c, lightReturn, ":loft:ask")
				if f.Progress.HP[0] < f.member(f.Progress, 0).MaxHP {
					t.Fatal("failed bunk rest", f.Progress.HP)
				}
			}
			replyPier(c, lightReturn, ":loft:call")
			if !c.v.Combat {
				t.Fatal("missing fight")
			}
			start := f.Elapsed
			saved := false
			for n := 0; n < 1000 && c.v.Combat && c.wipes == 0; n++ {
				e := f.foe(loftCollector)
				if e != nil && e.Remaining > 0 && !saved {
					j := slices.IndexFunc(c.v.Enemies, func(v fieldEnemy) bool { return v.ID == loftCollector })
					if j < 0 || !c.v.Enemies[j].PriorityWarning {
						t.Fatal("missing warning")
					}
					t.Log(c.v.Enemies[j].CastWarning)
					yardProof(t, f, mode+"-bolt.json")
					saved = true
					if soak {
						first := e.Cast
						for step := 0; step < 50 && e.Cast == first && e.Remaining > 0; step++ {
							c.tick("")
						}
						soakHP[mode] = f.Progress.HP[healer]
						t.Logf("Mira first shot %s health %v, damage %d", mode, f.Progress.HP, c.pressure.damage)
						return
					}
				}
				if idle {
					c.tick("")
				} else {
					c.fight()
				}
			}
			t.Logf("loft %s %.1fs min %d%% damage %d heals %d mana %.1f downs %d wipes %d state %d", mode, f.Elapsed-start, c.pressure.low, c.pressure.damage, c.pressure.heal, c.pressure.mana, c.downs, c.wipes, f.Marks[loftRun])
			if c.v.Combat || !saved {
				t.Fatal("incomplete fight")
			}
			if c.wipes > 0 {
				if !idle || f.Marks[loftRun] != 0 || f.foe(loftCollector) != nil {
					t.Fatal("failed to recover")
				}
				return
			}
			if f.Marks[loftRun] < loftSafe || !idle && f.Marks[loftRun] != loftSafe+f.Marks[secondCut] {
				t.Fatal("lost collector outcome")
			}
			drop := slices.IndexFunc(f.Drops, func(p lootPile) bool { return p.Name == "Orven the Shears" })
			if drop < 0 {
				t.Fatal("missing salvage")
			}
			d := f.secondToll.shoals.Lightship.Cutter
			checkDrop := func(id string) bool {
				return slices.ContainsFunc(f.Drops[drop].Items, func(g fieldItem) bool { return g.ID == id })
			}
			if !checkDrop(d.Prize) || f.Marks[loftRun] > loftSafe && !checkDrop(d.Bonus[f.Marks[loftRun]-loftSafe-1]) {
				t.Fatal("missing cloth payout")
			}
			c.visit(lightReturn)
			replyPier(c, lightReturn, ":cross")
			if !f.near(f.place(lightFerry)) {
				t.Fatal("lost return crossing")
			}
		})
	}
	if len(soakHP) == 2 && soakHP["mantle-on"] <= soakHP["mantle-off"] {
		t.Fatal("no protection", soakHP)
	}
}

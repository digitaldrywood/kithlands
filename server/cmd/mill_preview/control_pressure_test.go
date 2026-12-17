package main

import (
	"os"
	"testing"
)

// Optional campaign pressure sample. Keep the company, progression and
// equipment fixed across policies. Passive players still navigate the trail.
// KITHLANDS_CONTROL_PRESSURE=1 go test -run '^TestControlPressure$' -count=1 -v
func TestControlPressure(t *testing.T) {
	if os.Getenv("KITHLANDS_CONTROL_PRESSURE") == "" {
		t.Skip("set KITHLANDS_CONTROL_PRESSURE=1 to compare party controls")
	}
	for _, task := range []string{"hunt", "hunt-storm", "veteran", "veteran-storm"} {
		for _, policy := range []string{"passive", "auto", "manual", "assisted"} {
			t.Run(task+"/"+policy, func(t *testing.T) {
				for _, d := range fresh(t).storyDefs {
					f := contractParty(t, "alden")
					f.unlock(d.ID)
					f.Chapters[d.ID] = len(d.Steps)
					veteran := task == "veteran" || task == "veteran-storm"
					if veteran {
						f.Seed = 9107
						f.Equipment[0].Equipped = false
						f.Progress.XP = f.rules.Levels[9]
						f.Progress.Weave = 4
						f.questItem("contract:"+d.ID, 2)
						f.rest(&f.Progress)
						for _, id := range []string{"bracken", "starfall", "linden"} {
							f.rollGear(id, 2)
						}
					}
					if task == "hunt-storm" || task == "veteran-storm" {
						f.setDifficulty("tempest")
						if !f.tempestActive() {
							t.Fatal("Tempest unavailable")
						}
					}
					p := &pilgrimage{campaign: &campaign{t: t, f: f, v: pulse(f, fieldCommand{}), low: 100}, profiles: policy == "auto" || policy == "assisted", manual: policy == "manual" || policy == "passive"}
					if veteran {
						p.prepared = true
						p.refit()
						p.prepared = false
					}
					p.orders()
					p.v = pulse(f, fieldCommand{Formation: "column"})
					if p.v.Formation != "column" {
						t.Fatal("formation")
					}
					if veteran {
						p.turn("contract:" + d.ID)
						p.turn("contract:depart:" + d.ID)
					} else {
						h := f.economy.Hunts.Homelands[d.ID]
						f.give(f.economy.Hunts.Ash.ID, 1)
						f.give(d.Technique.Output, 1)
						p.turn("story:visit:" + d.ID)
						p.visit("bench_" + d.ID)
						p.turn("make:call_" + h.ID)
						if f.Hunting[h.ID] == 0 {
							p.fail("no call")
						}
					}
					p.companionsOnly = policy == "passive" || policy == "auto"
					for range 600 {
						if p.wipes > 0 || p.v.Story.ID == "" || !veteran && f.Hunting[rarePrefix+d.ID] == 0 {
							break
						}
						if p.v.Combat {
							p.fight()
						} else if f.pending != "" || p.v.Remaining > 0 || f.Contract != nil && f.Contract.Delay > 0 {
							p.turn("")
						} else if f.Contract != nil && f.Contract.Ready {
							p.input(contractTurnIn(t, f, p.v))
						} else {
							p.turn(p.v.Story.Action)
						}
					}
					ok := f.Marks["contract:"+d.ID] == 3
					if !veteran {
						h := f.economy.Hunts.Homelands[d.ID]
						if p.wipes == 0 && f.Hunting[h.ID] == 0 {
							p.collectTrophy(h.Claim)
						}
						ok = f.count(h.Claim) == 1
					}
					t.Logf("PRESSURE %s %s %s clear=%t downs=%d low=%d combat=%d encounters=%d wipes=%d", task, policy, d.ID, ok, p.downs, p.low, p.combat, p.encounters, p.wipes)
					if !ok && p.wipes == 0 {
						p.fail("stalled run")
					}
				}
			})
		}
	}
}

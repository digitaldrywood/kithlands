package main

import (
	"os"
	"testing"
	"time"
)

func TestBelfryComparison(t *testing.T) {
	if os.Getenv("KITHLANDS_BELFRY") != "1" {
		t.Skip("set KITHLANDS_BELFRY=1 for paired Queen runs")
	}
	f, path := pilgrimWorld(t, 2048, "alden")
	p := &pilgrimage{campaign: &campaign{t: t, f: f, v: f.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true}, path: path, bonds: 1}
	p.turn("guide:seen")
	p.turn("loot-auto:on")
	p.origins([3]string{"alden", "rook", "mira"})
	p.vale()
	p.route("gateway", "dawn", "strongbox", "dusk", "reliquary", "vault_exit", "shaft", "quest:bells")
	p.acceptQuest("queen")
	p.visit("gateway")
	p.checkpoint("Both bells")
	for _, setup := range []string{"baseline", "spread", "healer", "gear", "combined", "fitting"} {
		t.Run(setup, func(t *testing.T) {
			g := testGame(t)
			g.chooseFounder = true
			run, err := g.newField(fieldShared, path)
			if err != nil {
				t.Fatal(err)
			}
			trial := &pilgrimage{campaign: &campaign{t: t, f: run, v: run.step(fieldCommand{Init: true}, time.Unix(1, 0)), low: 100, walkQuests: true, collectNearby: true}, prepared: true}
			if run.Progress.HP != p.f.Progress.HP || run.Mana != p.f.Mana || run.Elapsed != p.f.Elapsed {
				t.Fatal("unequal starting resources")
			}
			if setup == "fitting" {
				trial.visit("vault_exit")
				pilotFitting(trial.campaign)
				trial.visit("gateway")
				if !run.done(run.campLead.Quest.ID) || run.Marks["bells"] != p.f.Marks["bells"] || run.Marks["accepted:queen"] == 0 || run.anchor() != p.f.anchor() {
					t.Fatal("failed to return to the vault with both bells after the fitting")
				}
			}
			if setup == "gear" || setup == "combined" {
				trial.refit()
			}
			if setup == "healer" || setup == "combined" {
				trial.input(fieldCommand{Order: &fieldOrder{Hero: run.Lineup[healer], Mode: "tactics"}})
			}
			if setup == "spread" || setup == "combined" {
				trial.input(fieldCommand{Formation: "spread"})
			}
			var upgrades []string
			for _, item := range run.Equipment {
				if !item.Equipped {
					continue
				}
				worn := false
				for _, old := range p.f.Equipment {
					if old.ID == item.ID && old.Equipped && old.OwnerID == item.OwnerID {
						worn = true
						break
					}
				}
				if !worn {
					upgrades = append(upgrades, item.OwnerID+"/"+item.Name)
				}
			}
			if setup == "fitting" && len(upgrades) == 0 {
				t.Fatal("no recommended upgrades equipped")
			}
			ready := run.Elapsed
			t.Logf("BELFRY %s preparation=%.1fs formation=%s healer=%d upgrades=%v start=%v", setup, ready-p.f.Elapsed, trial.v.Formation, run.Doctrine[run.Lineup[healer]], upgrades, run.Progress.HP)
			trial.queenFight()
			t.Logf("BELFRY %s victory=%t elapsed=%.1f assault=%.1fs downs=%d wipes=%d hp=%v mana=%v", setup, run.Progress.BossWins > 0, run.Elapsed-p.f.Elapsed, run.Elapsed-ready, trial.downs, trial.wipes, run.Progress.HP, run.Mana)
			if setup == "fitting" && (run.Progress.BossWins != p.f.Progress.BossWins+1 || trial.wipes != 0) {
				t.Error("fitted party must win the first attempt")
			}
			if setup == "combined" && run.Progress.BossWins == 0 {
				t.Error("prepared party failed the Belfry")
			}
			if run.Progress.BossWins == 0 && trial.wipes == 0 {
				t.Fatal("unresolved fight")
			}
		})
	}
}

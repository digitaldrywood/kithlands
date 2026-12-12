package main

import (
	"slices"
	"testing"
)

func TestContractGuardianPhases(t *testing.T) {
	for _, d := range fresh(t).contractBook {
		t.Run(d.ID, func(t *testing.T) {
			f := contractParty(t, d.ID)
			f.contractAction(d.ID)
			f.Contract.Index = slices.IndexFunc(d.Stages, func(s contractStage) bool { return s.Elite != "" })
			f.warp(f.contractGoal().point)
			f.spawnWave()
			v := f.frame(false)
			goal := f.contractGoal().ID
			if !slices.Contains(v.Available, goal) || slices.ContainsFunc(v.Nearby, func(o fieldOption) bool { return o.ID == goal }) {
				t.Fatal("contract marker missing or duplicated")
			}
			idx := slices.IndexFunc(f.Foes, func(e foeState) bool { return e.ID == f.Target })
			e := &f.Foes[idx]
			f.Members[0] = e.point
			f.Members[1] = e.point
			f.Members[2] = f.contractGoal().point
			for i, p := range d.Guardian.Phases {
				e.HP = int(float64(e.MaxHP) * p.Threshold / 100)
				e.endWindup()
				e.Hits = 1
				e.Timer = 0
				f.advanceFoe(idx, .01)
				if e.Cast != p.Name || e.Phase != i+1 || e.Radius != p.Radius {
					t.Fatalf("phase %d: %s / %s", i+1, p.Name, e.Cast)
				}
				effect := d.Guardian.Effect
				if (point{e.AOEX, e.AOEZ} != e.point) != effect.Farthest {
					t.Fatal("wrong mark", p.Name)
				}
				e.HP -= 20
				health := e.HP
				f.Mana[0] = 100
				f.Attack[0] = 0
				f.Shield = 1
				f.tideImpact(e, p.Name, 0, 5)
				if f.Mana[0] != 100 || f.Attack[0] != 0 || e.HP != health {
					t.Fatal("pierced guard")
				}
				f.Shield = 0
				f.tideImpact(e, p.Name, 0, 5)
				if f.Mana[0] != 100-effect.Mana || f.Attack[0] != effect.Delay || e.HP != health+effect.Leech*5 {
					t.Fatal("incorrect effect")
				}
			}
			if f.impactEffect(e, "Final toll") != (tideEffect{}) {
				t.Fatal("retroactive penalty")
			}
		})
	}
}

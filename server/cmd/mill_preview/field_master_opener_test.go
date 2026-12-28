package main

import (
	"fmt"
	"testing"
)

func TestMasterOpeningTradeoffs(t *testing.T) {
	for _, job := range []struct {
		home, class string
		role        int
	}{{"alden", "cleave", tank}, {"kest", "chain", striker}} {
		t.Run(job.class, func(t *testing.T) {
			f, d, q := trialMaster(t, job.home, job.class, job.role)
			armMaster(t, f, q)
			for _, chosen := range []bool{false, true} {
				for _, distance := range []float64{1.5, 8, 9, 9.1, 11.5, 12, 12.1} {
					if job.role == tank && distance > 2 {
						continue
					}
					t.Run(fmt.Sprintf("%.1fm/alt%t", distance, chosen), func(t *testing.T) {
						g := copyCareer(t, f)
						if !chosen {
							delete(g.Marks, q.Event+":stance")
						}
						g.Members = [3]point{}
						for i := range g.Foes {
							e := &g.Foes[i]
							e.point = point{X: distance, Z: float64(i)}
							e.Chasing = distance <= 9
							e.Threat = [3]float64{}
						}
						a, b := &g.Foes[0], &g.Foes[1]
						if job.role == tank {
							_, normal := g.projectAttack(tank, a, g.crescentPower(), "slash")
							if chosen {
								normal /= 2
							}
							a.Threat[healer] = tankThreat + 1.5*normal
							if g.pursuitVictim(a) != healer {
								t.Fatal("missing initial aggro")
							}
						}
						g.Target = a.ID
						action := g.readiness(g.ability(g.tacticSkill(d.Skill)))
						blocked := job.role == striker && (distance > 12 || !chosen && distance > 9)
						if (action.Reason != "") != blocked {
							t.Fatal("preview", action.Reason, action.Range)
						}
						before := g.Mana[job.role]
						g.cast(d.Skill)
						if g.Casting.Remaining > 0 {
							g.finishCast()
						}
						t.Logf("primary=%d secondary=%d threat=%.1f victim=%d mana=%.1f", 500-a.HP, 500-b.HP, a.Threat[job.role], g.pursuitVictim(a), before-g.Mana[job.role])
						if blocked {
							if a.HP != 500 || b.HP != 500 || before != g.Mana[job.role] || g.Cooldowns[d.Skill] > 0 {
								t.Fatal("rejected shot charged")
							}
							return
						}
						if !a.Chasing || a.HP >= 500 || (b.HP == 500) != chosen || g.Cooldowns[d.Skill] <= 0 {
							t.Fatal("unexpected strike", a.HP, b.HP, g.Progress.Message)
						}
						if job.role == tank && (g.pursuitVictim(a) == tank) != chosen {
							t.Fatal("wrong aggro after handoff", a.Threat)
						}
					})
				}
			}
		})
	}
}

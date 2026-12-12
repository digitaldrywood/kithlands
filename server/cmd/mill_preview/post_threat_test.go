package main

import (
	"strconv"
	"testing"
)

// A legal ranged guard post should not confer immunity just because another
// hero is leading. Exercise the normal post, shot, focus and taunt paths.
func TestGuardPostThreat(t *testing.T) {
	f, e := profileParty(t)
	start := e.point
	for _, distance := range []float64{3, 4, 4.1, 5, 6, 7, 7.9} {
		t.Run(strconv.FormatFloat(distance, 'f', 1, 64), func(t *testing.T) {
			f.warp(start)
			e.point = start
			e.Chasing = true
			f.Target = e.ID
			e.Threat = [3]float64{}
			var goal point
			for _, v := range []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if p := start.add(v.mul(distance)); f.mesh.clear(start, p) {
					goal = p
					break
				}
			}
			if goal == (point{}) {
				t.Fatal("no clear line for fixture")
			}
			f.command(fieldOrder{Mode: "guard", Hero: f.Lineup[striker], point: goal})
			for range 16 {
				f.move(.1)
			}
			if f.Members[striker].dist(goal) > .05 || f.attackReach(striker) <= distance {
				t.Fatal("post not reached", goal, f.Members[striker])
			}
			f.hit(e, striker, 60, "spark")
			if e.Threat[striker] <= tankThreat {
				t.Fatal("no threat from shot")
			}
			if f.threatTarget(e, 0) != striker || f.focusReadout().Pursued != "1" {
				t.Errorf("lost ranged attacker at %.1f m, threat %v", distance, e.Threat)
			}
			if f.threatPercent(tank, e, 10) >= 100 {
				t.Error("forecast ignored posted rival")
			}
			f.challenge()
			if f.threatTarget(e, 0) != tank {
				t.Error("taunt did not recover aggro")
			}
			f.Progress.HP[striker] = 0
			e.Threat[striker] = 300
			if f.threatTarget(e, 0) == striker {
				t.Error("targeted a downed hero")
			}
			f.rest(&f.Progress)
		})
	}
}

package main

import (
	"slices"
	"testing"
)

type cinderResult struct {
	paired, warned    bool
	elapsed           float64
	low, kills, downs int
}

func simulateCinderApproach(t *testing.T, trio, baseline bool, target string, at point) cinderResult {
	t.Helper()
	f := fresh(t)
	if trio {
		f.unlock("rook")
		f.unlock("mira")
	}
	a, b := f.foe("scoria"), f.foe("saddle_thief")
	f.awardXP(f.rules.Levels[a.Level-1])
	f.rest(&f.Progress)
	if baseline {
		f.world.Patrols = slices.Clone(f.world.Patrols)
		for i, p := range f.world.Patrols {
			if p.ID == a.ID {
				f.world.Patrols[i].AssistRange = 0
			}
		}
	}
	f.warpInFormation(at)
	var result cinderResult
	for i := range f.Foes {
		if f.Foes[i].ID == target {
			ids, _ := f.patrolAssistIDs(i)
			result.warned = len(ids) > 0
		}
	}
	c := &campaign{t: t, f: f, v: f.frame(true), low: 100, dodgeWarnings: true}
	opponent := f.foe(target)
	c.tick("engage:" + target)
	for c.ticks < 400 && c.wipes == 0 && (c.v.Combat || opponent.HP > 0) {
		result.paired = result.paired || (a.Chasing && b.Chasing)
		if c.v.Combat {
			c.fight()
		} else {
			c.tick("")
		}
	}
	if c.v.Combat || c.wipes > 0 || opponent.HP > 0 {
		t.Fatalf("unresolved %s approach at %v", target, at)
	}
	result.low, result.kills, result.downs = c.low, c.kills, c.downs
	result.elapsed = float64(c.combat) * fieldPulse.Seconds()
	t.Logf("trio=%t baseline=%t target=%s %+v", trio, baseline, target, result)
	return result
}

func TestCinderRoadFlank(t *testing.T) {
	for _, trio := range []bool{false, true} {
		left := simulateCinderApproach(t, trio, true, "scoria", point{35, -5})
		right := simulateCinderApproach(t, trio, false, "scoria", point{35, -5})
		if left != right || right.kills != 1 || right.paired || right.warned || right.downs != 0 {
			t.Errorf("southern wolf pull changed %+v %+v", left, right)
		}
		left = simulateCinderApproach(t, trio, true, "saddle_thief", point{38, -18.5})
		right = simulateCinderApproach(t, trio, false, "saddle_thief", point{38, -18.5})
		if !right.warned || !right.paired || right.kills != 2 || right.downs != 0 || (trio && (right.elapsed <= left.elapsed || right.low >= left.low)) {
			t.Errorf("exposed approach lost its crossfire or warning %+v %+v", left, right)
		}
	}
}

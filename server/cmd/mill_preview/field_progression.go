package main

import (
	"errors"

	"github.com/digitaldrywood/kithlands/internal/combat"
)

// Keep lifetime XP in Progress.XP. A legacy expedition retains its achieved
// level and its fraction toward the following level without rewriting earned
// XP or resetting the party's health, gear or currency.
type fieldGrowth struct {
	CurveVersion int
	XPCredit     int
}

func (f *fieldSession) checkLevels() error {
	levels := f.rules.Levels
	if len(levels) != 10 || levels[0] != 0 {
		return errors.New("invalid level curve")
	}
	for i := 1; i < len(levels); i++ {
		if levels[i] <= levels[i-1] {
			return errors.New("invalid level threshold")
		}
	}
	return nil
}
func (f *fieldSession) migrateLevels(e *expedition) error {
	if e.CurveVersion == 0 {
		xp := e.Progress.XP
		if xp < 0 {
			return errors.New("invalid legacy XP")
		}
		levels := f.rules.Levels
		old := e.Progress.level()
		credited := levels[old-1]
		if old < len(levels) {
			credited += (levels[old] - levels[old-1]) * (xp % 24) / 24
		}
		e.XPCredit = max(0, credited-xp)
		e.CurveVersion = 1
	}
	if e.CurveVersion != 1 || e.XPCredit < 0 || e.XPCredit > f.rules.Levels[len(f.rules.Levels)-1] {
		return errors.New("invalid expedition progression")
	}
	return nil
}
func (f *fieldSession) level() int {
	for i, n := range f.rules.Levels {
		if f.Progress.XP < n-f.XPCredit {
			return max(1, i)
		}
	}
	return len(f.rules.Levels)
}
func (f *fieldSession) nextLevelXP() int {
	if level := f.level(); level < len(f.rules.Levels) {
		return f.rules.Levels[level] - f.XPCredit
	}
	return 0
}

// Reuse the existing Old Mill class, equipment and healing calculations.
// Project a copy to the corresponding Old Mill level for stat lookups only.
func (f *fieldSession) stats(s state) state {
	s.XP = 24 * (f.level() - 1)
	return s
}
func (f *fieldSession) member(s state, i int) *combat.Combatant { return f.game.member(f.stats(s), i) }
func (f *fieldSession) injured(s state) int                     { return f.game.injured(f.stats(s)) }
func (f *fieldSession) aid(s *state, source, target, amount int) event {
	copyState := f.stats(*s)
	e := f.game.aid(&copyState, source, target, amount)
	s.HP = copyState.HP
	return e
}
func (f *fieldSession) rest(s *state) {
	copyState := f.stats(*s)
	f.game.rest(&copyState)
	s.HP, s.Picked = copyState.HP, copyState.Picked
}

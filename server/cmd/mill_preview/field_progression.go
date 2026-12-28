package main

import (
	"errors"
	"strconv"
	"strings"

	"github.com/digitaldrywood/kithlands/internal/combat"
)

// Keep lifetime XP in Progress.XP. A legacy expedition retains its achieved
// level and its fraction toward the following level without rewriting earned
// XP or resetting the party's health, gear or currency.
type fieldGrowth struct {
	// Older saves in the middle of recruitment finish on their original curve.
	Initiate     string `json:"initiate,omitempty"`
	CurveVersion int
	XPCredit     int
}

func (a apprenticeSkill) bonus(amount int) int {
	return (amount*a.Percent + 50) / 100
}

func (f *fieldSession) checkLevels() error {
	if r := f.rules.ValePatrolXP; r.Trio < 1 || r.Duo < r.Trio || r.Duo > 100 {
		return errors.New("invalid Vale patrol XP shares")
	}
	if r := f.rules.Rested; r.PerDay < 1 || r.PerDay > 100 || r.MinAway < 1 || r.MinAway > 86400 || r.Radius <= 0 || r.Radius > 4 {
		return errors.New("invalid rested XP rules")
	}
	for _, s := range f.rules.Ancestry {
		if s.ID == "tide" && (s.Pulse <= 0 || s.Seconds != float64(int(s.Seconds)) || s.Pulse*int(s.Seconds) >= s.Strength) {
			return errors.New("invalid tide pulses")
		}
	}
	frost := f.rules.Traits["frost"]
	if frost.Seconds <= 0 || frost.EliteScale <= 0 || frost.EliteScale >= 1 || f.rules.Traits["ward"].Seconds <= 0 {
		return errors.New("invalid freeze or guard duration")
	}
	if f.rules.ApprenticeLevel < 2 || f.rules.ApprenticeLevel >= f.rules.SignatureLevel {
		return errors.New("invalid apprentice level")
	}
	for id := range careerCards(f.heroes) {
		a := f.rules.Apprentice[id]
		if a.Name == "" || a.Description == "" || a.Percent < 0 || a.Percent > 100 || a.Seconds < 0 || a.Range < 0 || a.Percent == 0 && a.Seconds == 0 {
			return errors.New("invalid apprentice skill for " + id)
		}
		if (a.Percent > 0) != strings.Contains(a.Description, "#%") || id == "oath" && (a.Percent == 0 || a.Seconds == 0) || id == "chain" && a.Range == 0 {
			return errors.New("invalid apprentice bonus for " + id)
		}
		a.Description = strings.ReplaceAll(a.Description, "#%", strconv.Itoa(a.Percent)+"%")
		f.rules.Apprentice[id] = a
	}
	levels := f.rules.Levels
	if len(levels) < 10 || levels[0] != 0 {
		return errors.New("invalid level curve")
	}
	for i := 1; i < len(levels); i++ {
		if levels[i] <= levels[i-1] {
			return errors.New("invalid level threshold")
		}
	}
	return f.checkRhythms()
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
		if old < 10 {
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

// The original ten levels belong to the company. Beyond them, only
// personal adventure XP earns veteran ranks. Changing class keeps that XP.
func (f *fieldSession) personalLevel(training int) int {
	cap := f.level()
	for level := 10; level < cap; level++ {
		if training < f.rules.Levels[level] {
			return level
		}
	}
	return cap
}

// New recruits earn their first techniques in their own homeland. On joining
// they sync to the company for group content, retaining personal training.
func (f *fieldSession) trainedLevel(id string, xp int) int {
	if id != "" && id == f.Initiate {
		return f.recruitLevel(xp)
	}
	return f.personalLevel(xp)
}

func (f *fieldSession) recruitLevel(xp int) int {
	for i, threshold := range f.rules.Levels {
		if xp < threshold {
			return max(1, i)
		}
	}
	return len(f.rules.Levels)
}

func (f *fieldSession) activeLevel() int {
	if f.Initiate != "" {
		return f.heroLevel(f.Initiate)
	}
	return f.level()
}

func (f *fieldSession) heroLevel(id string) int {
	return f.trainedLevel(id, f.Masteries[id].Training)
}
func (f *fieldSession) heroLevels(team [3]string, tracks map[string]masteryTrack) [3]int {
	var levels [3]int
	for i, id := range team {
		if id != "" {
			levels[i] = f.trainedLevel(id, tracks[id].Training)
		}
	}
	return levels
}

func (f *fieldSession) companyGear(s state, first string) state {
	if f.Initiate != "" && first == f.Initiate && s.Weave >= 0 && s.Weave <= maxWeave {
		s.Weave = 0
	}
	return s
}

// Use the original combat formulas with a temporary projection. The
// expedition stores lifetime XP and individual XP in their original fields.
func (f *fieldSession) statsFor(s state, team [3]string, tracks map[string]masteryTrack) state {
	s.XP = 24 * (f.level() - 1)
	s.levels = f.heroLevels(team, tracks)
	return f.companyGear(s, team[tank])
}
func (f *fieldSession) stats(s state) state {
	return f.statsFor(s, f.Lineup, f.Masteries)
}
func (f *fieldSession) member(s state, i int) *combat.Combatant {
	return f.memberWithArmor(f.stats(s), i, f.rules.StarterDefense[f.hero(f.Lineup[i]).StarterArmor])
}
func (f *fieldSession) injured(s state) int { return f.game.injured(f.stats(s)) }
func woundHealing(amount, percent int) int {
	if amount <= 0 {
		return amount
	}
	return max(1, amount-(amount*percent+50)/100)
}

func (f *fieldSession) afterWound(target, amount int) int {
	id := f.Lineup[target]
	if f.Cooldowns["disease:"+id] > 0 {
		amount = woundHealing(amount, 30)
	}
	if f.Cooldowns["wound:"+id] <= 0 {
		return amount
	}
	return woundHealing(amount, f.woundPercent(id))
}

func (f *fieldSession) aid(s *state, source, target, amount int) event {
	return f.applyHealing(s, source, target, f.afterWound(target, amount))
}

func (f *fieldSession) applyHealing(s *state, source, target, amount int) event {
	copyState := f.stats(*s)
	e := f.game.aid(&copyState, source, target, amount)
	s.HP = copyState.HP
	return e
}
func (f *fieldSession) rest(s *state) {
	copyState := f.stats(*s)
	f.game.rest(&copyState)
	for _, id := range f.Lineup[:s.Size] {
		f.clearWound(id)
	}
	s.HP, s.Picked = copyState.HP, copyState.Picked
}

func (f *fieldSession) questXP(level, base int) int {
	return questRewardXP(f.activeLevel(), level, base)
}

func questRewardXP(hero, level, base int) int {
	if base <= 0 {
		return 0
	}
	percent := max(10, 100-20*max(0, hero-level-5))
	return (base*percent + 99) / 100
}

func grayThrough(hero int) int {
	return max(0, hero-5-hero/10)
}

func (f *fieldSession) sharedPatrolXP(id string) bool {
	if f.Contract.owns(id) {
		return false
	}
	if f.valePatrols[id] {
		return true
	}
	if f.Visiting != "" {
		d := f.story(f.Visiting)
		for step := 1; step < councilVisit; step++ {
			if id == d.stepID(step) && f.earlyStoryPatrol(d, step) {
				return true
			}
		}
	}
	return false
}

func (f *fieldSession) companyKillXP(e *foeState, base int) int {
	xp := killXP(f.activeLevel(), e.Level, base)
	if xp == 0 || f.Progress.Size == 1 || f.Initiate != "" || !f.sharedPatrolXP(e.ID) || f.elite(e) {
		return xp
	}
	percent := f.rules.ValePatrolXP.Duo
	if f.Progress.Size == 3 {
		percent = f.rules.ValePatrolXP.Trio
	}
	return max(1, (xp*percent+50)/100)
}

func killXP(hero, level, base int) int {
	if base <= 0 || hero > 5 && level <= grayThrough(hero) {
		return 0
	}
	if level >= hero {
		return (base*(20+min(4, level-hero)) + 10) / 20
	}
	span := 5
	switch {
	case hero >= 12:
		span = 8
	case hero >= 10:
		span = 7
	case hero >= 8:
		span = 6
	}
	return max(1, base*(span+level-hero)/span)
}

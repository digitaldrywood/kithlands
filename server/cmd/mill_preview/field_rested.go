package main

import (
	"errors"
	"time"
)

type restedRules struct {
	PerDay  int64   `json:"per_day"`
	MinAway int64   `json:"min_away_seconds"`
	Radius  float64 `json:"radius"`
}

type restedView struct {
	RestedXP  int `json:"rested_xp"`
	RestedCap int `json:"rested_cap"`
}

// Store fractions too. Two short stays must be worth the same as one long
// stay, regardless of the player's current level or the save slot in use.
const restUnit int64 = 100 * 24 * 60 * 60

func (f *fieldSession) checkRest(s *expedition) error {
	if s.RestedAt < 0 {
		return errors.New("invalid rested timestamp")
	}
	for _, t := range s.Masteries {
		if t.Rested < 0 || t.Rested > int64(f.rules.Levels[len(f.rules.Levels)-1])*restUnit {
			return errors.New("invalid rested reserve")
		}
	}
	return nil
}

func (f *fieldSession) restArea() string {
	if f.departed() || f.Contract != nil || f.Casting.Remaining > 0 || f.gathering != "" {
		return ""
	}
	if name := f.floodRest(); name != "" {
		return name
	}
	if name := f.thrushRest(); name != "" {
		return name
	}
	if name := f.stormRest(); name != "" {
		return name
	}
	if name := f.sideRest(); name != "" {
		return name
	}
	if name := f.flueRest(); name != "" {
		return name
	}
	for _, s := range f.world.Sites {
		if s.Kind == "rest" && f.anchor().dist(s.point) <= f.rules.Rested.Radius && f.mesh.clear(f.anchor(), s.point) {
			return s.Name
		}
	}
	return f.pilgrimRest()
}

func (f *fieldSession) restedView(id string) restedView {
	level := f.heroLevel(id)
	if level >= len(f.rules.Levels) {
		return restedView{}
	}
	span := f.rules.Levels[level] - f.rules.Levels[level-1]
	return restedView{RestedXP: min(span, int(f.Masteries[id].Rested/restUnit)), RestedCap: span}
}

// Settle only the gap before the next input, against the old lineup and
// position. Advancing the field calendar, polling Init or rolling the clock
// back cannot mint credit. No timestamp on a legacy save means no windfall.
func (f *fieldSession) settleRest(now time.Time) {
	previous := f.RestedAt
	stamp := now.Unix()
	if stamp <= previous {
		return
	}
	f.RestedAt = stamp
	away := stamp - previous
	r := f.rules.Rested
	if previous == 0 || away < r.MinAway {
		return
	}
	// Flush the high-water mark even if the full reserve cannot grow.
	f.dirty = true
	if f.restArea() == "" {
		return
	}
	for i := range f.Foes {
		if f.Foes[i].Chasing {
			return
		}
	}
	credit := min(restUnit, min(away, restUnit)*r.PerDay)
	for _, id := range f.Lineup[:f.Progress.Size] {
		span := int64(f.restedView(id).RestedCap)
		if span == 0 {
			continue
		}
		t := f.Masteries[id]
		t.Rested = min(span*restUnit, t.Rested+span*credit)
		f.Masteries[id] = t
	}
}

func (f *fieldSession) restAfterKill(id string, base, limit int) (int, int64) {
	t := f.Masteries[id]
	if base <= 0 || t.Rested < restUnit {
		return 0, t.Rested
	}
	// Bonus training cannot overflow into mentoring benched heroes.
	room := f.rules.Levels[len(f.rules.Levels)-1] - t.Training - base
	bonus := max(0, min(base, limit, f.restedView(id).RestedXP, room))
	return bonus, t.Rested - int64(bonus)*restUnit
}

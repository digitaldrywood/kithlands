package main

import "slices"

type mentorRules struct {
	Percent int
	Ceiling int
}

// The most experienced active hero shares only training earned past the
// personal level cap. Two mentors cannot double a lesson. Apply the rate to
// cumulative overflow so many small rewards earn the same as one big reward.
func (f *fieldSession) mentorReserves(award int) {
	if award <= 0 {
		return
	}
	curve := f.rules.Levels
	capXP := curve[len(curve)-1]
	if f.Progress.XP <= capXP {
		return
	}
	party := f.Lineup[:f.Progress.Size]
	surplus := 0
	for _, id := range party {
		surplus = max(surplus, f.Masteries[id].Training-capXP)
	}
	if surplus <= 0 {
		return
	}

	rule := f.rules.Mastery.Mentoring
	scaled := func(n int) int { return n/100*rule.Percent + n%100*rule.Percent/100 }
	share := scaled(surplus) - scaled(max(0, surplus-award))
	if share == 0 {
		return
	}
	ceiling := curve[rule.Ceiling-1]
	for id, open := range f.Unlocked {
		if !open || slices.Contains(party, id) {
			continue
		}
		if room := ceiling - f.Masteries[id].Training; room > 0 {
			f.trainHero(id, min(room, share))
		}
	}
}

type mentorView struct {
	Level   int  `json:"level"`
	XP      int  `json:"xp"`
	Next    int  `json:"next,omitempty"`
	Ceiling int  `json:"ceiling"`
	Percent int  `json:"percent"`
	Cap     int  `json:"cap"`
	Sharing bool `json:"sharing"`
}

func (f *fieldSession) mentorStatus(id string) *mentorView {
	if !f.unlocked(id) || f.level() < 10 {
		return nil
	}
	rule := f.rules.Mastery.Mentoring
	v := &mentorView{
		Level: f.heroLevel(id), XP: f.Masteries[id].Training,
		Ceiling: rule.Ceiling, Percent: rule.Percent, Cap: len(f.rules.Levels),
	}
	if v.Level < v.Cap {
		v.Next = f.rules.Levels[v.Level]
	}
	for _, member := range f.Lineup[:f.Progress.Size] {
		if f.heroLevel(member) == v.Cap {
			v.Sharing = true
			break
		}
	}
	return v
}

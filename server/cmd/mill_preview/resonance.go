package main

import "errors"

type resonanceRules struct {
	RepeatSeconds            float64
	RepeatPercent            int
	WoundSeconds             float64
	WoundPercent             int
	Level, Power             int
	Interval, Radius, Windup float64
	Name, Warning, Alert     string
}

func (f *fieldSession) checkResonance() error {
	r := f.rules.Resonance
	if r.WoundSeconds <= 0 || r.WoundSeconds > 8 || r.WoundPercent < 1 || r.WoundPercent >= 100 {
		return errors.New("invalid guardian wound")
	}
	if r.RepeatSeconds <= 0 || r.RepeatSeconds > 8 || r.RepeatPercent <= r.WoundPercent || r.RepeatPercent >= 100 {
		return errors.New("invalid repeat wound")
	}
	if r.Level <= f.rules.SignatureLevel || r.Level > len(f.rules.Levels) || r.Power <= 0 || r.Interval <= 0 || r.Radius <= 0 || r.Windup <= 0 || r.Name == "" || r.Warning == "" || r.Alert == "" {
		return errors.New("invalid guardian resonance")
	}
	return nil
}

func (f *fieldSession) woundPercent(id string) int {
	if f.Cooldowns["deep:"+id] > 0 {
		return f.rules.Resonance.RepeatPercent
	}
	return f.rules.Resonance.WoundPercent
}

func (f *fieldSession) clearWound(id string) {
	for _, kind := range ailments {
		delete(f.Cooldowns, kind+":"+id)
	}
	delete(f.Cooldowns, "wound:"+id)
	delete(f.Cooldowns, "deep:"+id)
}

func (f *fieldSession) resonant(e *foeState, spec foeSpec) bool {
	return len(spec.Phases) > 1 && e.Level >= f.rules.Resonance.Level
}

func (f *fieldSession) aftershockTarget(e *foeState, origin point) int {
	target := f.Leader
	farthest := -1.
	for i := range f.Progress.Size {
		p := f.Members[i]
		if distance := origin.dist(p); f.Progress.HP[i] > 0 && distance > farthest && f.mesh.clear(e.point, p) {
			target, farthest = i, distance
		}
	}
	return target
}

// A shared hit resonates toward the furthest living ally. Freeze the mark
// immediately, so moving away, assigning a post or interrupting the new cast
// all work. Reuse the standard windup so save, party AI and HUD agree.
func (f *fieldSession) aftershock(e *foeState, origin point) {
	r := f.rules.Resonance
	mark := f.Members[f.aftershockTarget(e, origin)]
	e.Aftershock = true
	f.markCast(e, r.Name, r.Windup, r.Radius, mark)
	f.Progress.Message = r.Alert
}

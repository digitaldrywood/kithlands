package main

import (
	"fmt"
	"slices"
	"strings"
)

const haulCrew = 2

type wheelBrace struct {
	Radius                                                       float64
	Task, Wave, Warning, Hold, Success, Saved, Lost, Interrupted string
}

type captainWinch struct {
	Brace                                                                      wheelBrace
	Offer, Task, Lead, Aligned, Wide, Strike, Warning, Success, Credit, Broken string
	Threat, Tow, Clear                                                         string
	Stagger                                                                    float64
}

func (w captainWinch) check(d *lightshipDef) error {
	b := w.Brace
	if b.Radius <= 0 || len(d.Phases) < 2 || d.Phases[1].Levy.Mana <= 0 || slices.Contains([]string{b.Hold, b.Wave, b.Success, b.Saved, b.Interrupted}, "") || !strings.Contains(b.Task, "%d") || strings.Count(b.Task, "%") != 1 {
		return fmt.Errorf("invalid wheel brace")
	}
	for _, line := range []string{b.Warning, b.Lost} {
		if strings.Count(line, "%") != 2 || !strings.Contains(line, "%s") || !strings.Contains(line, "%d") {
			return fmt.Errorf("invalid tow cost")
		}
	}
	for _, warning := range []string{w.Wide, w.Threat, w.Tow, b.Wave} {
		if strings.Count(warning, "%") != 1 || !strings.Contains(warning, "%s") {
			return fmt.Errorf("missing captain target")
		}
	}
	if w.Clear == "" || w.Stagger <= 0 || slices.Contains([]string{w.Offer, w.Task, w.Lead, w.Aligned, w.Wide, w.Strike, w.Warning, w.Success, w.Credit, w.Broken}, "") || slices.ContainsFunc(d.Phases, func(p fieldPhase) bool { return p.Name == w.Strike }) {
		return fmt.Errorf("invalid helm crew")
	}
	return nil
}

func (f *fieldSession) hooksWheel(center point, radius float64) bool {
	return center.dist(f.place(f.secondToll.shoals.Jobs[16].Steps[1].Site).point) <= radius
}

func (f *fieldSession) winchWarning(e *foeState) {
	d := &f.secondToll.shoals.Lightship
	if e.HelmCut || f.Marks[lightActive] != haulCrew {
		return
	}
	switch e.Cast {
	case d.Winch.Strike:
		e.PriorityWarning = true
		var names []string
		for i := range f.Progress.Size {
			if e.ImpactSlots&(1<<i) != 0 {
				names = append(names, f.impactName(i))
			}
		}
		if target := f.towTarget(e.TowHero); target >= 0 {
			e.CastWarning = fmt.Sprintf(d.Winch.Brace.Warning, f.impactName(target), d.Phases[1].Levy.Mana)
			if f.wheelBraced() {
				e.CastWarning = d.Winch.Brace.Hold
			}
			if len(names) > 0 {
				e.CastWarning = fmt.Sprintf(d.Winch.Brace.Wave, strings.Join(names, ", ")) + " " + e.CastWarning
			}
			return
		}
		e.CastWarning = d.Winch.Clear
		if len(names) > 0 {
			e.CastWarning = fmt.Sprintf(d.Winch.Tow, strings.Join(names, ", "))
		}
	case d.Phases[0].Name:
		e.PriorityWarning = true
		center := point{e.AOEX, e.AOEZ}
		if f.hooksWheel(center, e.Radius) {
			e.CastWarning = d.Winch.Aligned
			if e.ReboundTarget != "" {
				e.CastWarning = fmt.Sprintf(d.Winch.Threat, e.ReboundTarget)
			}
		} else {
			e.ReboundTarget = f.impactName(f.aftershockTarget(e, center))
			e.CastWarning = fmt.Sprintf(d.Winch.Wide, e.ReboundTarget)
		}
	}
}

func (f *fieldSession) winchPull(e *foeState, cast string, center point, radius float64, exposed int, interrupted bool) bool {
	d := &f.secondToll.shoals.Lightship
	if interrupted && cast == d.Winch.Strike && e.TowHero != "" {
		f.Progress.Message = d.Winch.Brace.Interrupted
		return true
	}
	if e.HelmCut || f.Marks[lightActive] != haulCrew || cast != d.Phases[0].Name {
		return false
	}
	if exposed == 0 && f.hooksWheel(center, radius) {
		e.HelmCut = true
		e.Stun = max(e.Stun, d.Winch.Stagger)
		f.Progress.Message = d.Winch.Success
		if v := f.secondToll.shoals.vane; v != nil && f.done(v.Quest.ID) && f.Marks[vaneRoute] == 1 {
			e.Stun = max(e.Stun, d.Winch.Stagger+v.Seconds)
			f.Progress.Message += " " + v.Hook
		}
		f.events = append(f.events, fieldEvent{Actor: e.ID, Target: e.ID, Kind: "technique", Label: d.Winch.Credit, StoppedCast: d.Winch.Strike})
	} else if !interrupted {
		if f.Progress.Size > 1 {
			e.TowHero = f.Lineup[f.aftershockTarget(e, center)]
		}
		f.aftershock(e, center)
		e.Cast = d.Winch.Strike
		f.Progress.Message = d.Winch.Warning
	}
	return true
}

func (f *fieldSession) towTarget(hero string) int {
	if hero != "" && f.Progress.Size > 1 && f.Marks[lightActive] == haulCrew {
		for j := range f.Progress.Size {
			if f.Lineup[j] == hero && f.Progress.HP[j] > 0 {
				return j
			}
		}
	}
	return -1
}

func (f *fieldSession) wheelBraced() bool {
	d := &f.secondToll.shoals
	return f.impactCount(f.place(d.Jobs[16].Steps[1].Site).point, d.Lightship.Winch.Brace.Radius) > 0
}

func (f *fieldSession) finishWheelBrace(e *foeState, hero string, exposed int) {
	j := f.towTarget(hero)
	if j < 0 {
		return
	}
	d := &f.secondToll.shoals.Lightship
	b := d.Winch.Brace
	msg := b.Saved
	if !f.wheelBraced() {
		loss := min(float64(d.Phases[1].Levy.Mana), f.Mana[j])
		f.Mana[j] -= loss
		msg = fmt.Sprintf(b.Lost, f.impactName(j), int(loss+.5))
	} else if exposed == 0 {
		e.Stun = max(e.Stun, d.Winch.Stagger)
		msg = b.Success
	}
	f.Progress.Message = msg
	f.events = append(f.events, fieldEvent{Actor: e.ID, Target: e.ID, Kind: "technique", Label: msg})
}

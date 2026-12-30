package main

import (
	"fmt"
	"slices"
	"strings"
)

const haulCrew = 2

type captainWinch struct {
	Offer, Task, Lead, Aligned, Wide, Strike, Warning, Success, Credit, Broken string
	Threat, Tow, Clear                                                         string
	Stagger                                                                    float64
}

func (w captainWinch) check(d *lightshipDef) error {
	for _, warning := range []string{w.Wide, w.Threat, w.Tow} {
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
		f.aftershock(e, center)
		e.Cast = d.Winch.Strike
		f.Progress.Message = d.Winch.Warning
	}
	return true
}

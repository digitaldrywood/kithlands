package main

import (
	"fmt"
	"strings"
)

type mintBrake struct {
	Window, Stun                                 float64
	Trial, Counter, Cast, Stopped, First, Credit string
	Land                                         []string
	Vents                                        []patrolStrike
}

func (b mintBrake) valid() bool {
	if b.Window <= 0 || b.Stun <= 0 || len(b.Vents) != 2 || len(b.Land) != 3 || b.Credit == "" || strings.Count(b.Cast, "%s") != 1 || strings.Count(b.Cast, "%.1f") != 1 || b.First == "" || b.Stopped == "" || strings.Count(b.Trial, "%s") != 2 || strings.Count(b.Counter, "%s") != 1 || strings.Count(b.Counter, "%.1f") != 1 {
		return false
	}
	for _, line := range b.Land {
		if strings.Count(line, "%s") != 1 {
			return false
		}
	}
	for _, s := range b.Vents {
		if s.Name == "" || s.Warning == "" || s.Windup <= 0 || s.Radius <= 0 {
			return false
		}
	}
	return b.Vents[0].Name != b.Vents[1].Name
}

func (f *fieldSession) mintVent() *patrolStrike {
	i := f.Marks[mintValve] - 1
	vents := f.secondToll.mint.Brake.Vents
	if i < 0 || i >= len(vents) {
		return nil
	}
	return &vents[i]
}

func (f *fieldSession) brakeSkill() string {
	return [3]string{"guard", "spark", "mend"}[f.roleOrder(f.Company[f.Leader].Role)]
}

func (f *fieldSession) brakeHint() string {
	b := &f.secondToll.mint.Brake
	role := f.roleOrder(f.Company[f.Leader].Role)
	skill := f.ability(f.tacticSkill(f.brakeSkill()))
	if skill.Duration > 0 {
		return fmt.Sprintf(b.Cast, skill.Name, skill.Duration+b.Window/2)
	}
	return fmt.Sprintf(b.Counter, fmt.Sprintf(b.Land[role], skill.Name), b.Window)
}

func (f *fieldSession) brakeWarning(e *foeState, trap *patrolTrap) {
	vent := f.mintVent()
	if vent == nil {
		return
	}
	switch e.Cast {
	case trap.Opener.Name:
		e.CastWarning = f.secondToll.mint.Brake.First
	case trap.FollowUp.Name:
		e.WarningSkill = f.brakeSkill()
		e.CastWarning = f.brakeHint()
	case vent.Name:
		e.CastWarning = vent.Warning
	default:
		return
	}
	e.PriorityWarning = true
}

func (f *fieldSession) pressureReturn(e *foeState, trap *patrolTrap) bool {
	return trap != nil && trap.CounterOnBrace && e.Hits > 0 && !e.BraceSpent && trap.belowBrace(e) && f.mintVent() != nil
}

func (f *fieldSession) ventMint(e *foeState) bool {
	vent := f.mintVent()
	if vent == nil {
		return false
	}
	center := e.point
	if f.Marks[mintValve] == 1 {
		center = f.Members[f.aftershockTarget(e, center)]
	}
	f.markCast(e, vent.Name, vent.Windup, vent.Radius, center)
	f.Progress.Message = vent.Warning
	return true
}

func (f *fieldSession) catchRake(id string, target *foeState, before int, events []fieldEvent) {
	e := target
	if id == "guard" || id == "mend" {
		e = f.foe(mintSeizer)
	}
	if e == nil || e.ID != mintSeizer || e.HP <= 0 || !liveBlast(e) || e.Remaining > f.secondToll.mint.Brake.Window || f.mintVent() == nil {
		return
	}
	trap := f.bracedTraps[e.ID]
	if trap == nil || e.Cast != trap.FollowUp.Name {
		return
	}
	switch id {
	case "guard":
		if !f.insideImpact(tank, point{e.AOEX, e.AOEZ}, e.Radius) {
			return
		}
	case "slash", "spark", "rush":
		if before <= e.HP {
			return
		}
	case "mend":
		restored := false
		for _, ev := range events {
			if ev.Kind == "mend" && !ev.Passive && ev.Amount < 0 {
				restored = true
				break
			}
		}
		if !restored {
			return
		}
	default:
		return
	}
	stopped := f.stopCast(e)
	f.events = append(f.events, fieldEvent{Kind: "technique", Actor: e.ID, Target: e.ID, Label: f.secondToll.mint.Brake.Credit, StoppedCast: stopped})
}

func (f *fieldSession) rakeStopped(e *foeState) {
	if trap := f.bracedTraps[e.ID]; trap != nil && e.Cast == trap.FollowUp.Name && f.mintVent() != nil {
		b := &f.secondToll.mint.Brake
		e.Stun = max(e.Stun, b.Stun)
		e.Status = "Stunned"
		f.Progress.Message = b.Stopped
	}
}

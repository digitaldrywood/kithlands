package main

import "math"

type thornCycle struct {
	Burst, Lull float64
}

func (t thornCycle) phase(elapsed float64) (cycle int, thorns bool, seconds float64) {
	period := t.Burst + t.Lull
	cycle = int(elapsed/period) + 1
	phase := math.Mod(elapsed, period)
	if phase < t.Burst {
		return cycle, true, t.Burst - phase
	}
	return cycle, false, period - phase
}

func (f *fieldSession) cutterInReach(actor int) bool {
	l := f.practicingLesson(actor)
	return l != nil && l.Mode == "thorns" && f.anchor().dist(l.Actor.point) <= l.Distance && f.mesh.clear(f.anchor(), l.Actor.point)
}

func (f *fieldSession) cutterView(l *classLesson, a *lessonActor) {
	q := l.Quest
	a.HP += (a.MaxHP - a.HP) * f.Marks[q.Event] / q.Goal
	cycle, burst, seconds := l.Thorns.phase(f.Elapsed)
	a.Thorns, a.Seconds = burst, seconds
	switch {
	case !f.cutterInReach(f.Leader):
		a.Hint = "Move closer"
	case burst:
		a.Hint = "Thorns · Wait"
	case f.Marks["lull:"+q.ID] == cycle:
		a.Hint = "One hand healed · Wait"
	default:
		a.CanTend = true
		a.Hint = "Cast " + f.ability(f.tacticSkill("mend")).Name
	}
}

func (f *fieldSession) mendCutter(actor int) {
	if !f.cutterInReach(actor) {
		return
	}
	l := f.currentClassLesson()
	a := f.lessonActor()
	if !a.CanTend {
		f.Progress.Message = a.Hint
		return
	}
	cycle, _, _ := l.Thorns.phase(f.Elapsed)
	f.Marks["lull:"+l.Quest.ID] = cycle
	f.questItem(l.Quest.Event, 1)
	if f.progress(l.Quest) == l.Quest.Goal {
		f.Progress.Message = l.Quest.ReturnNote
	} else {
		f.Progress.Message = f.lessonActor().Hint
	}
}

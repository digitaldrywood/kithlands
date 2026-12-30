package main

import "math"

type lessonHazard struct {
	Burst, Lull, Seal, Cover float64
	Warning, Retry, Position string
}

func (h *lessonHazard) valid(duration float64, goal int) bool {
	if h == nil || h.Burst <= 0 || h.Lull <= duration || h.Warning == "" || h.Retry == "" {
		return false
	}
	if goal == 1 {
		return h.Seal > duration && h.Seal < h.Lull
	}
	return h.Seal == 0
}

func (t lessonHazard) phase(elapsed float64) (cycle int, burst bool, seconds float64) {
	period := t.Burst + t.Lull
	cycle = int(elapsed/period) + 1
	phase := math.Mod(elapsed, period)
	if phase < t.Burst {
		return cycle, true, t.Burst - phase
	}
	return cycle, false, period - phase
}

func (f *fieldSession) lessonPatientInReach(actor int) bool {
	if actor == f.Leader {
		if a := f.springWorker(); a != nil && a.CanTend {
			return true
		}
		if a := f.wardPatient(); a != nil && a.CanTend {
			return true
		}
		if a, near := f.rescuePatientView(); a != nil && near {
			return true
		}
	}
	return f.initialPatientInReach(actor)
}
func (f *fieldSession) initialPatientInReach(actor int) bool {
	l := f.practicingLesson(actor)
	return l != nil && l.Hazard != nil && l.Actor != nil && f.patientVisible(l)
}

func (f *fieldSession) patientVisible(l *classLesson) bool {
	return f.anchor().dist(l.Actor.point) <= l.Distance && f.mesh.clear(f.anchor(), l.Actor.point)
}

func (f *fieldSession) treatmentView(l *classLesson, a *lessonActor) {
	q := l.Quest
	a.HP += (a.MaxHP - a.HP) * f.Marks[q.Event] / q.Goal
	cycle, burst, seconds := l.Hazard.phase(f.Elapsed)
	a.Thorns, a.Seconds = burst, seconds
	switch {
	case f.Progress.HP[f.Leader] <= 0 || !f.patientVisible(l):
		a.Hint = "Move closer"
	case l.Hazard.Cover > 0 && f.anchor().dist(f.place(q.To).point) > l.Hazard.Cover:
		a.Hint = l.Hazard.Position
	case burst:
		a.Hint = l.Hazard.Warning
	case f.Marks["lull:"+q.ID] == cycle || l.Hazard.Seal > 0 && seconds > l.Hazard.Seal:
		a.Hint = l.Hazard.Retry
	default:
		a.CanTend = true
		a.Hint = "Cast " + f.ability(f.tacticSkill("mend")).Name
	}
}

func (f *fieldSession) mendLessonPatient(actor int) {
	if f.tendSpring(actor) || f.tendWard(actor) || f.masterMend(actor) {
		return
	}
	if !f.lessonPatientInReach(actor) {
		return
	}
	l := f.currentClassLesson()
	a := f.lessonActor()
	if !a.CanTend {
		f.Progress.Message = a.Hint
		return
	}
	cycle, _, _ := l.Hazard.phase(f.Elapsed)
	f.Marks["lull:"+l.Quest.ID] = cycle
	f.questItem(l.Quest.Event, 1)
	if f.progress(l.Quest) == l.Quest.Goal {
		f.Progress.Message = l.Quest.ReturnNote
	} else {
		f.Progress.Message = f.lessonActor().Hint
	}
}

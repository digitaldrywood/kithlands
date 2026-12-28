package main

import "fmt"

func (f *fieldSession) runAlarm(e *foeState, dt float64) bool {
	l := f.practicingLesson(tank)
	if l == nil || l.Mode != "runner" || l.Target != e.ID {
		return false
	}
	if e.Bind > 0 {
		e.Status = "Rooted"
		return true
	}
	e.Status = "Running"
	e.point = f.mesh.approach(e.point, l.Refuge, l.Speed*dt)
	if e.dist(l.Refuge) <= l.Distance {
		e.Hits = 2
		f.markCast(e, l.Alarm.Name, l.Alarm.Windup, l.Alarm.Radius, e.point)
		f.Progress.Message = l.Alarm.Warning
	}
	return true
}

func (f *fieldSession) pinRunner(e *foeState) {
	l := f.practicingLesson(tank)
	if l == nil || l.Mode != "runner" || l.Target != e.ID || e.Hits != 0 || e.Bind <= 0 || e.dist(l.Refuge) <= l.Distance {
		return
	}
	f.questItem(l.Quest.Event, 1)
	f.Progress.Message = l.Quest.ReturnNote
}

func (f *fieldSession) runnerHint(l *classLesson, e *foeState, v *focusReadout) string {
	if e.Hits != 0 {
		return "Alarm sounded · Retreat south"
	}
	s := f.ability(f.tacticSkill("slash"))
	if !e.Chasing {
		return "Chase north · " + s.Name
	}
	if v.Distance <= s.Range {
		return "Pin now · " + s.Name
	}
	return fmt.Sprintf("Chase · %.1f m to alarm", max(0, e.dist(l.Refuge)-l.Distance))
}

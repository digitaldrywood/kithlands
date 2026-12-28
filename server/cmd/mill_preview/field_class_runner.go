package main

import "fmt"

func (f *fieldSession) runAlarm(e *foeState, dt float64) bool {
	l := f.practicingLesson(f.Leader)
	if l == nil || l.Alarm == nil || l.Target != e.ID {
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

func (f *fieldSession) lessonSkillHit(e *foeState, actor int) {
	l := f.practicingLesson(actor)
	if l == nil || l.Target != e.ID {
		return
	}
	switch l.Mode {
	case "beat":
		if !f.betweenVolleys(l, e) {
			f.Progress.Message = f.beatHint(l, e)
			return
		}
	case "runner", "pursuit":
		if e.Hits != 0 || e.Bind <= 0 && e.Stun <= 0 || e.dist(l.Refuge) <= l.Distance {
			return
		}
	default:
		return
	}
	if l.Mode == "pursuit" && e.HP > 0 {
		e.LessonGuard = l.Quest.ID
		f.Progress.Message = "Clasp in sight · Stay close and finish the thief!"
		return
	}
	f.questItem(l.Quest.Event, 1)
	f.Progress.Message = l.Quest.ReturnNote
}

func (f *fieldSession) runnerHint(l *classLesson, e *foeState, v *focusReadout) string {
	if l.Mode == "pursuit" {
		s := f.ability(f.tacticSkill("spark"))
		switch {
		case e.Hits != 0:
			return "Thief reached cover · Retreat west"
		case !e.Chasing:
			return "Save mana · " + s.Name
		case e.LessonGuard == l.Quest.ID:
			return "Stay close · Finish the thief"
		case f.Mana[f.Leader] < float64(s.Cost):
			return "Low mana · Retreat west"
		case f.Cooldowns["spark"] > 0:
			return fmt.Sprintf("Keep pace · %s in %.1f s", s.Name, f.Cooldowns["spark"])
		case v.Distance <= f.attackReach(f.Leader):
			return "Freeze now · " + s.Name
		default:
			return fmt.Sprintf("Chase east · %.1f m to cover", max(0, e.dist(l.Refuge)-l.Distance))
		}
	}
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

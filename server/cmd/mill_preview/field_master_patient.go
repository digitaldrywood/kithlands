package main

import "fmt"

const cutGlass = "cut_glass"

func (f *fieldSession) mendLane(i, j int) bool {
	if f.aidVisible(i, j) {
		return true
	}
	d := f.stance(i, "mend")
	return d != nil && d.Class == "spring" && f.Members[i].dist(f.Members[j]) <= d.Reach
}

func (f *fieldSession) rescueImpact(e *foeState, dodged uint8) {
	d := f.drillTargets[e.ID]
	if d == nil || d.Skill != "mend" {
		return
	}
	q, i := f.drillQuest(d)
	if i < 0 || i != f.Leader {
		return
	}
	if d.Class == "oath" && e.Drill == "cover:"+q.ID {
		s := d.Steps[f.Marks[q.Event]]
		if f.coversWitness(e, s) {
			e.Drill = q.ID
			f.Progress.Message = s.Success
		} else {
			e.Drill = ""
			f.Progress.Message = s.Retry
		}
		return
	}
	if dodged&(1<<i) == 0 {
		return
	}
	s := d.Steps[f.Marks[q.Event]]
	if s.After > 0 && e.ID == s.ID && e.Drill != q.ID {
		e.Drill = "spray:" + q.ID
		f.Cooldowns[q.Event+":spray"] = s.After
	}
}

func (f *fieldSession) patientDrill() (*foeState, questDef, drillStep) {
	if f.drills != nil && f.Leader >= 0 && f.Leader < f.Progress.Size {
		d, q := f.masterDrill(f.Lineup[f.Leader])
		if d != nil && d.Skill == "mend" && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) {
			n := f.Marks[q.Event]
			if n >= 0 && n < len(d.Steps) {
				s := d.Steps[n]
				return f.foe(s.ID), q, s
			}
		}
	}
	return nil, questDef{}, drillStep{}
}

func (f *fieldSession) rescuePatientView() (*lessonActor, bool) {
	e, q, s := f.patientDrill()
	if e == nil {
		return nil, false
	}
	a := *s.Actor
	a.point = f.place(s.Site).point
	if s.Speed > 0 {
		if e.Drill == q.ID {
			a.point = s.Actor.point
		} else if liveBlast(e) {
			a.point = a.toward(s.Actor.point, max(0, e.Duration-e.Remaining)*s.Speed)
		}
	}
	near := f.anchor().dist(a.point) <= s.Window && f.mesh.clear(f.anchor(), a.point)
	if e.Drill == q.ID {
		a.HP = a.MaxHP
		a.Hint = "Safe"
		return &a, false
	}
	a.Thorns = liveBlast(e)
	a.Seconds = e.Remaining
	if s.After > 0 {
		a.Seconds = f.Cooldowns[q.Event+":spray"]
		a.CanTend = near && e.Drill == "spray:"+q.ID && a.Seconds > 0
	} else {
		a.CanTend = near && liveBlast(e) && (s.Seal <= 0 || e.Remaining <= s.Seal)
	}
	if f.drillTargets[e.ID].Class == "oath" {
		if !f.coversWitness(e, s) {
			a.CanTend = false
			a.Hint = "Stand in front"
			return &a, near
		}
		if e.Drill == "cover:"+q.ID {
			a.CanTend = false
			a.Hint = "Hold the line"
			return &a, near
		}
	}
	switch {
	case a.CanTend:
		a.Hint = "Cast " + f.ability(f.tacticSkill("mend")).Name
	case !near:
		a.Hint = "Move closer"
	default:
		switch {
		case s.Seal > 0:
			a.Hint = fmt.Sprintf("Heal in last %g s", s.Seal)
		case s.After > 0:
			a.Hint = "Dodge first"
		default:
			a.Hint = "Wait for the tide"
		}
	}
	return &a, near
}

func (f *fieldSession) masterMend(i int) bool {
	if i != f.Leader {
		return false
	}
	a, near := f.rescuePatientView()
	if a == nil || !near {
		return false
	}
	if !a.CanTend {
		f.Progress.Message = a.Hint
		return true
	}
	e, q, s := f.patientDrill()
	if f.drillTargets[e.ID].Class == "oath" {
		e.Drill = "cover:" + q.ID
		f.Progress.Message = "Hold the line until impact."
		return true
	}
	e.Drill = q.ID
	f.Progress.Message = s.Success
	return true
}

func (f *fieldSession) coversWitness(e *foeState, s drillStep) bool {
	at := f.place(s.Site).point
	gap := f.anchor().dist(at)
	return gap >= .75 && gap <= s.Window && e.dist(f.anchor())+gap <= e.dist(at)+.38 && f.mesh.clear(at, f.anchor())
}

func (f *fieldSession) patientCounter(target *fieldEnemy, skills []fieldSkill) bool {
	patient, near := f.rescuePatientView()
	if patient == nil || patient.dist(f.anchor()) >= 18 {
		return false
	}
	target.DrillHint = patient.Name + " · " + patient.Hint
	if !near || !patient.CanTend {
		return true
	}
	for j := range skills {
		s := &skills[j]
		if s.ID != "mend" || s.Owner != f.Leader {
			continue
		}
		switch {
		case f.Casting.Remaining > 0:
			target.DrillHint = patient.Name + " · Hold"
		case s.Remaining > 0:
			target.DrillHint = fmt.Sprintf("%s · %s %.1fs", patient.Name, s.Name, s.Remaining)
		case s.Reason != "":
			target.DrillHint = s.Reason
		case s.Duration+combatStep > patient.Seconds+impactTolerance:
			target.DrillHint = patient.Name + " · Too late"
		default:
			s.Counter = s.Learned && !s.Locked
		}
		break
	}
	return true
}

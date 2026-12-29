package main

import "fmt"

const (
	choirRescue    = 4
	choirBrief     = "choir:brief"
	choirRetry     = "choir:retry"
	choirRescueWon = "choir:rescue-won"
)

type choirRescueDef struct {
	Offer, Question, Plan, Launch, Cancel string
	Task, Retry, Failed, Help, Clear, Won string
	Warning                               []string
}

func (f *fieldSession) ringOrr(site, verb string, q questDef) {
	switch verb {
	case "rescue":
		f.questItem(choirBrief, 1)
		f.detourHost = site
		return
	case "decline":
		delete(f.Marks, choirBrief)
		f.detourHost = site
		return
	case "launch":
		if f.Marks[choirBrief] == 0 {
			return
		}
		f.Marks[choirCall] = choirRescue
	case "0:0":
		f.Marks[choirCall] = hammerDamped
	case "0:1":
		f.Marks[choirCall] = pipeDamped
	default:
		return
	}
	delete(f.Marks, choirBrief)
	delete(f.Marks, choirRetry)
	f.revivePatrol(choirKeeper)
	if f.progress(q) == 0 {
		f.questItem(q.Event, 1)
	}
	f.dirty = true
	f.Progress.Message = f.choirStep(3, 1).Line
}

func (f *fieldSession) rescuing(e *foeState) bool {
	return e.ID == choirKeeper && f.Marks[choirCall] == choirRescue && e.CrewBeat >= 0 && e.CrewBeat < 3
}

func (f *fieldSession) rescueWarning(e *foeState) string {
	r := &f.secondToll.coal.Choir.Rescue
	if e.CrewPatient > 0 && e.CrewPatient <= f.Progress.Size {
		return fmt.Sprintf(r.Help, f.impactName(e.CrewPatient-1))
	}
	return r.Warning[e.CrewBeat]
}

func (f *fieldSession) rescueNote(e *foeState, cast string, center point, radius float64, caught int) bool {
	if !f.rescuing(e) {
		return false
	}
	d := &f.secondToll.coal.Choir
	if cast != d.Phases[e.CrewBeat].Name {
		return false
	}
	if e.CrewBeat == 1 && caught == 1 {
		for j := range f.Progress.Size {
			if f.insideImpact(j, center, radius) {
				e.CrewPatient = j + 1
				e.CrewBeat++
				f.Progress.Message = f.rescueWarning(e)
				return false
			}
		}
	}
	if caught == 0 && e.CrewPatient == 0 {
		e.CrewBeat++
		if e.CrewBeat == 3 {
			f.Progress.Message = d.Rescue.Clear
		}
		return false
	}
	delete(f.Marks, choirCall)
	delete(f.Marks, d.Jobs[3].Quest.Event)
	f.questItem(choirRetry, 1)
	f.revivePatrol(choirKeeper)
	if f.Target == e.ID {
		f.Target = ""
	}
	f.Progress.Message = d.Rescue.Failed
	return true
}

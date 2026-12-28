package main

import "fmt"

func (f *fieldSession) isolatedLessonFoe(e *foeState) bool {
	for i := range f.Foes {
		other := &f.Foes[i]
		if other.ID != e.ID && other.HP > 0 && other.Chasing && !other.Returning {
			return false
		}
	}
	return true
}

func (f *fieldSession) recoveredInDuel(l *classLesson, e *foeState) bool {
	if len(f.events) == 0 || e.dist(f.anchor()) > l.Distance || !f.isolatedLessonFoe(e) {
		return false
	}
	heal := f.events[len(f.events)-1]
	if heal.Kind != "mend" || heal.DrainedFrom != e.ID || heal.Amount >= 0 || !heal.Passive {
		f.Progress.Message = "No health drained · Save your strike until hurt"
		return false
	}
	if e.HP == 0 {
		return true
	}
	e.LessonDuel = l.Quest.ID
	f.Progress.Message = fmt.Sprintf("Recovered %d HP · Finish the duel in melee", -heal.Amount)
	return false
}

func (f *fieldSession) duelHint(l *classLesson, e *foeState) string {
	s := f.ability(f.tacticSkill("slash"))
	switch {
	case !f.isolatedLessonFoe(e):
		return "Retreat · Draw only the wolf"
	case e.LessonDuel == l.Quest.ID:
		return "Recovered · Finish the duel in melee"
	case f.Progress.HP[tank] >= f.member(f.Progress, tank).MaxHP:
		return "At full health · Hold " + s.Name
	case e.dist(f.anchor()) > l.Distance:
		return "Close to melee · " + s.Name
	case f.Cooldowns["slash"] > 0:
		return fmt.Sprintf("%s in %.1f s", s.Name, f.Cooldowns["slash"])
	case f.Mana[tank] < float64(s.Cost):
		return "Low mana · Retreat to recover"
	default:
		return "Drain now · " + s.Name
	}
}

package main

type guardLessonNotes struct {
	Cast, Ready, Hold, Retry string
}

func (f *fieldSession) stoneLesson(e *foeState, cast string) *classLesson {
	l := f.practicingLesson(tank)
	if l == nil || l.Mode != "guard" || l.Target != e.ID || l.Guard.Cast != cast {
		return nil
	}
	return l
}

func (f *fieldSession) guardLesson() {
	l := f.practicingLesson(tank)
	if l == nil || l.Mode != "guard" {
		return
	}
	e := f.foe(l.Target)
	if e != nil && liveBlast(e) && e.Cast == l.Guard.Cast && f.insideImpact(tank, point{e.AOEX, e.AOEZ}, e.Radius) {
		e.LessonGuard = l.Quest.ID
	}
}

func (f *fieldSession) guardLessonHint(e *foeState) string {
	if e.Cast == "" {
		return ""
	}
	l := f.practicingLesson(f.Leader)
	if l == nil || l.Target != e.ID || l.Guard == nil || e.Cast != l.Guard.Cast {
		return ""
	}
	if l.Mode == "beat" {
		return f.beatHint(l, e)
	}
	if l.Mode != "guard" {
		return ""
	}
	if e.LessonGuard == l.Quest.ID {
		return l.Guard.Hold
	}
	if f.Cooldowns["guard"] >= e.Remaining {
		return l.Guard.Retry
	}
	return l.Guard.Ready
}

func (f *fieldSession) guardLessonCounter(e *foeState, skills []fieldSkill) bool {
	l := f.stoneLesson(e, e.Cast)
	if l == nil || !f.insideImpact(tank, point{e.AOEX, e.AOEZ}, e.Radius) {
		return false
	}
	if e.LessonGuard == l.Quest.ID && f.shieldCoversImpact(e) {
		return true
	}
	for i, s := range skills {
		if s.ID == "guard" && s.Learned && !s.Locked && s.Reason == "" && s.Remaining <= 0 && f.guardCoversCast(s, e) && f.forecastGuard(e, f.guardDuration(s.Owner), 0).casualties == 0 {
			skills[i].Counter = true
			return true
		}
	}
	return false
}

func (f *fieldSession) lessonImpact(e *foeState, cast, guard string, blocked, dodged uint8) {
	l := f.practicingLesson(f.Leader)
	if l == nil || l.Target != e.ID || l.Guard == nil || l.Guard.Cast != cast {
		return
	}
	if l.Mode == "beat" {
		if dodged&(1<<f.Leader) != 0 {
			e.Hits = 0
			f.Cooldowns[l.Quest.Event] = l.recovery
		} else {
			f.Progress.Message = l.Guard.Retry
		}
		return
	}
	if l.Mode != "guard" {
		return
	}
	if guard != l.Quest.ID || blocked&(1<<tank) == 0 {
		f.Progress.Message = l.Guard.Retry
		return
	}
	f.questItem(l.Quest.Event, 1)
	f.Progress.Message = l.Quest.ReturnNote
}

func (f *fieldSession) betweenVolleys(l *classLesson, e *foeState) bool {
	return e.Hits == 0 && e.Stun > 0 && f.Cooldowns[l.Quest.Event] > 0
}

func (f *fieldSession) beatHint(l *classLesson, e *foeState) string {
	if liveBlast(e) && e.Cast == l.Guard.Cast {
		if f.insideImpact(f.Leader, point{e.AOEX, e.AOEZ}, e.Radius) {
			return l.Guard.Ready
		}
		return l.Guard.Hold
	}
	if f.betweenVolleys(l, e) {
		s := f.ability(f.tacticSkill("spark"))
		if f.Cooldowns["spark"] > 0 || f.Mana[f.Leader] < float64(s.Cost) {
			return "Save your shot for the next gap"
		}
		if e.dist(f.anchor()) > s.Range {
			return "Move closer · " + s.Name
		}
		return "Fire now · " + s.Name
	}
	if e.Hits != 0 {
		return l.Guard.Retry
	}
	return "Draw the lookout · Watch for the ring"
}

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
	l := f.stoneLesson(e, e.Cast)
	if l == nil {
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

func (f *fieldSession) lessonImpact(e *foeState, cast, guard string, blocked uint8) {
	l := f.stoneLesson(e, cast)
	if l == nil {
		return
	}
	if guard != l.Quest.ID || blocked&(1<<tank) == 0 {
		f.Progress.Message = l.Guard.Retry
		return
	}
	f.questItem(l.Quest.Event, 1)
	f.Progress.Message = l.Quest.ReturnNote
}

package main

import (
	"fmt"
	"slices"
)

type workSignal struct {
	Foes                              [2]string
	Offer, Risk, Alarm, Warning, Help string
	site, anchor                      string
	report, order                     *questDef
}

func (s *workSignal) link(f *fieldSession, previous, next *riverJob) error {
	report, order := &previous.Quest, &next.Quest
	if len(previous.Steps) == 0 || len(previous.Steps) != report.Goal || len(next.Steps) < 2 || len(next.Steps) != order.Goal {
		return fmt.Errorf("missing signal steps for %s", report.ID)
	}
	site, anchor := previous.Steps[len(previous.Steps)-1].Site, next.Steps[1].Site
	if order.Level > len(f.rules.Levels) {
		return nil
	}
	if f.place(site).Kind != "toll" || f.place(anchor).Kind != "toll" || report.NPC != order.NPC || report.ID != order.After || report.Keepsake != nil || report.Item != "" || report.Quality != 0 ||
		s.Foes[0] == s.Foes[1] || slices.Contains([]string{s.Offer, s.Risk, s.Alarm, s.Warning}, "") {
		return fmt.Errorf("invalid watch signal at %s", site)
	}
	for _, id := range s.Foes {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level <= order.Level && p.dist(f.place(anchor).point) < 32
		}) {
			return fmt.Errorf("missing watch patrol %s", id)
		}
	}
	s.report, s.order, s.site, s.anchor = report, order, site, anchor
	return nil
}

func (f *fieldSession) workSignalAt(site string) *workSignal {
	for _, s := range []*workSignal{&f.secondToll.coal.Yard.Signal, &f.secondToll.shoals.WorkSignal} {
		if site != "" && site == s.site {
			return s
		}
	}
	return nil
}

func (s *workSignal) offered(f *fieldSession) *questDef {
	if s.report == nil || s.order == nil {
		return nil
	}
	if s == &f.secondToll.shoals.WorkSignal && f.belayMark(belayFirst) != 1 {
		return nil
	}
	if !f.done(s.report.ID) {
		if f.activeLevel() >= s.report.Level && f.hostStatus(*s.report) == "ready" && f.questUnlocked(*s.report) {
			return s.report
		}
	} else if f.Marks["reported:"+s.report.ID] > 0 && f.activeLevel() >= s.order.Level && f.hostStatus(*s.order) == "offer" && f.questUnlocked(*s.order) {
		return s.order
	}
	return nil
}

func (s *workSignal) risk(f *fieldSession) string {
	if s == &f.secondToll.shoals.WorkSignal && f.Marks[dockRigPlan] == dockRigRun {
		return f.secondToll.shoals.Lightship.Cradle.Dispatch
	}
	return s.Risk
}

func (f *fieldSession) signalCard(s *workSignal, c *councilCard, add func(string, string)) bool {
	q := s.offered(f)
	if q == nil {
		return false
	}
	c.Name, c.Quest = f.place(q.NPC).Name, q.Name
	if q == s.report {
		c.Question, c.Clue = s.Offer, q.ReadyLine
		preview := []questDef{*q}
		f.previewRoadXP(preview)
		add("report", fmt.Sprintf("Turn in · %d XP · %dg", f.remainingQuestXP(preview[0]), f.offerGold(q)))
	} else {
		c.Question, c.Clue = q.Description, s.risk(f)
		add("dispatch", "Accept · Sound the signal")
	}
	add("walk", "Go back to "+c.Name)
	return true
}

func (f *fieldSession) signalDispatch(s *workSignal, verb string) {
	f.detourHost = ""
	q := s.offered(f)
	if q == nil || !f.near(f.place(s.site)) || f.inBattle() {
		return
	}
	if verb == "report" && q == s.report && f.questChoiceAt("quest:"+q.ID, "", s) {
		f.questItem("reported:"+q.ID, 1)
		if s.offered(f) != nil {
			f.detourHost = s.site
		}
	} else if verb == "dispatch" && q == s.order && f.questChoiceAt("quest:accept:"+q.ID, "", s) {
		f.questItem("alarm:"+q.ID, 1)
		f.Progress.Message = s.risk(f)
	}
}

func (s *workSignal) armed(f *fieldSession) bool {
	return s.order != nil && f.Marks["alarm:"+s.order.ID] > 0 && f.Marks["accepted:"+s.order.ID] > 0 && !f.done(s.order.ID) && f.progress(*s.order) <= 1
}

func (f *fieldSession) signalAlarm(e *foeState) {
	for _, s := range []*workSignal{&f.secondToll.coal.Yard.Signal, &f.secondToll.shoals.WorkSignal} {
		if e.ID != s.Foes[0] || !s.armed(f) || f.anchor().dist(f.place(s.anchor).point) > 10 {
			continue
		}
		delete(f.Marks, "alarm:"+s.order.ID)
		f.dirty = true
		other := f.foe(s.Foes[1])
		if other == nil || other.Chasing || other.Respawn > 0 || f.encounterDormant(other.ID) || f.wardedPatrol(other) || other.Muster != "" || f.Contract.owns(other.ID) {
			return
		}
		other.Chasing, other.Muster, other.Timer = true, s.anchor, 1.25
		f.Progress.Message = s.Alarm
		return
	}
}

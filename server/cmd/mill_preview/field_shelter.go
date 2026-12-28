package main

import (
	"fmt"
	"slices"
)

type shelterLesson struct {
	fieldRoute
	Levee                      leveeShelter
	Tones, Refuges             []string
	Crossed, Returned, Welcome string
	Open, Stay                 utilityStop
}

func loadShelter(f *fieldSession, dir string) (classUtility, error) {
	var l shelterLesson
	if err := f.loadUtilityMap(dir, "shelter", &l); err != nil {
		return classUtility{}, err
	}
	if err := l.check(f, 5); err != nil {
		return classUtility{}, err
	}
	if !slices.Equal(l.Tones, []string{"high", "low"}) || len(l.Refuges) != 3 || len(l.Open.Choices) != 1 || len(l.Stay.Choices) != 1 || len(l.Steps[0].Choices) != 2 {
		return classUtility{}, fmt.Errorf("invalid shelter lesson")
	}
	if err := l.Levee.check(f); err != nil {
		return classUtility{}, err
	}
	for i, id := range l.Refuges {
		if f.place(id).Kind != "utility" || slices.Contains(l.Refuges[:i], id) {
			return classUtility{}, fmt.Errorf("invalid shelter %q", id)
		}
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *shelterLesson) stepIndex(f *fieldSession, q questDef) int {
	n := f.progress(q)
	if (n == 1 || n == 2) && f.Marks[q.Event+":pier"] != 0 {
		return 3 - n
	}
	return n
}

func (l *shelterLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		if !slices.Contains(l.Refuges, site) {
			return l.leveeStop(f, q, site)
		}
		s := l.Open
		s.Value = 10
		if f.Marks[q.Event+":"+site] > 0 {
			s = l.Stay
			s.Value = 11
		}
		s.Site = site
		s.Revision = s.Value
		return s
	}
	n := l.stepIndex(f, q)
	if n < 0 || n >= len(l.Steps) {
		return utilityStop{}
	}
	s := l.Steps[n]
	if site != "" && site != s.Site {
		return utilityStop{}
	}
	s.Value = n + 1
	s.Revision = f.Marks[q.Event+":turn"]
	if f.Marks[q.Event+":fault"] > 0 {
		s.Question = l.Faults[n] + "\n" + s.Question
	}
	return s
}

func (l *shelterLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	if f.done(q.ID) {
		if s.Site == l.Levee.House || slices.Contains(l.Levee.Bells, s.Site) {
			l.leveeReply(f, q, s, choice)
			return
		}
		if s.Value == 10 {
			f.questItem(q.Event+":"+s.Site, 1)
			f.questItem("pilgrim_refuges", 1)
			f.Progress.Message = l.Welcome
		} else {
			f.Progress.Message = s.Clue
		}
		f.detourHost = ""
		return
	}
	f.questItem(q.Event+":turn", 1)
	n := l.stepIndex(f, q)
	if n == 0 {
		if choice == 1 {
			f.Marks[q.Event+":pier"] = 1
		}
	} else if choice != l.Answers[n] {
		f.Marks[q.Event+":fault"] = 1
		f.Progress.Message = l.Faults[n]
		return
	}
	if n == 1 || n == 2 {
		bell := f.place(s.Site)
		f.events = append(f.events, fieldEvent{Kind: "conch_note", Target: s.Site, Label: l.Tones[n-1], X: bell.X, Z: bell.Z})
	}
	delete(f.Marks, q.Event+":fault")
	f.questItem(q.Event, 1)
	f.detourHost = ""
	switch n {
	case 3:
		f.Progress.Message = l.Crossed
	case 4:
		f.Progress.Message = l.Returned
	default:
		f.Progress.Message = l.stop(f, q, "").Objective
	}
}

func (f *fieldSession) pilgrimRest() string {
	if f.Marks["pilgrim_refuges"] == 0 {
		return ""
	}
	u, q, ok := f.currentUtility()
	if !ok || !f.done(q.ID) {
		return ""
	}
	for _, site := range f.world.Sites {
		if site.Kind == "utility" && site.dist(f.anchor()) <= f.rules.Rested.Radius && f.Marks[q.Event+":"+site.ID] > 0 && u.stop(f, q, site.ID).Value == 11 && f.mesh.clear(f.anchor(), site.point) {
			return site.Name
		}
	}
	return ""
}

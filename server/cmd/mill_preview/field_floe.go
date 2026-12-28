package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type floeLesson struct {
	fieldRoute
	Pass                                   icePass
	Sounds, Banks, Patches                 []string
	Rule, Slip, Save, Safe, Crack, Arrived string
	Read, Cross                            utilityStop
}

func loadFloe(f *fieldSession, dir string) (classUtility, error) {
	var l floeLesson
	if err := f.loadUtilityMap(dir, "floe", &l); err != nil {
		return classUtility{}, err
	}
	if err := l.check(f, 6); err != nil {
		return classUtility{}, err
	}
	if len(l.Sounds) != 2 || len(l.Banks) != 2 || l.Banks[0] == l.Banks[1] || len(l.Patches) != 3 || len(l.Read.Choices) != 1 || len(l.Cross.Choices) != 3 {
		return classUtility{}, fmt.Errorf("invalid ice crossing")
	}
	for _, site := range l.Banks {
		if f.place(site).Kind != "utility" {
			return classUtility{}, fmt.Errorf("unknown bank %q", site)
		}
	}
	if err := l.Pass.check(f); err != nil {
		return classUtility{}, err
	}
	cracks := 0
	for i := 1; i <= 4; i++ {
		if len(l.Steps[i].Choices) != 2 {
			return classUtility{}, fmt.Errorf("missing ice test %d", i)
		}
		cracks += l.Answers[i]
	}
	if cracks != 2 {
		return classUtility{}, fmt.Errorf("expected two ice splits")
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *floeLesson) split(f *fieldSession, n int) int {
	return l.Answers[1+(n-1+int(uint64(f.Seed)%4))%4]
}

func (l *floeLesson) bank(f *fieldSession, q questDef, site string) utilityStop {
	side := slices.Index(l.Banks, site)
	if side < 0 {
		return utilityStop{}
	}
	s := l.Read
	s.Value = 10
	if f.Marks[q.Event+":bank"] == side+1 {
		s = l.Cross
		patch := (int(uint64(f.Seed)%3) + f.Marks[q.Event+":turn"] + side) % 3
		s.Value = patch + 11
		s.Question = strings.ReplaceAll(s.Question, "{safe}", l.Patches[patch])
	}
	s.Site = site
	s.Revision = f.Marks[q.Event+":turn"]
	s.Clue = strings.ReplaceAll(s.Clue, "{bank}", f.place(l.Banks[1-side]).Name)
	return s
}

func (l *floeLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		if side := slices.Index(l.Pass.Posts, site); side >= 0 {
			return l.Pass.stop(f, q, side)
		}
		return l.bank(f, q, site)
	}
	s := l.step(f, q)
	if site != "" && site != s.Site {
		return utilityStop{}
	}
	if n := s.Value - 1; n >= 1 && n <= 4 {
		stones := 2
		for i := 1; i < n; i++ {
			stones -= l.split(f, i)
		}
		split := l.split(f, n)
		s.Question = strings.ReplaceAll(s.Question, "{sound}", l.Sounds[split])
		s.Clue = strings.ReplaceAll(l.Rule, "{stones}", strconv.Itoa(stones))
		s.Value = 2 + split
	}
	return s
}

func (l *floeLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	f.questItem(q.Event+":turn", 1)
	if f.done(q.ID) {
		if side := slices.Index(l.Pass.Posts, s.Site); side >= 0 {
			l.Pass.resolve(f, q, side, s, choice)
			return
		}
		side := slices.Index(l.Banks, s.Site)
		if s.Value == 10 {
			f.Marks[q.Event+":bank"] = side + 1
			f.Progress.Message = l.bank(f, q, s.Site).Question
			return
		}
		delete(f.Marks, q.Event+":bank")
		if choice != s.Value-11 {
			f.Progress.Message = l.Crack
			return
		}
		dest := f.place(l.Banks[1-side])
		f.warpInFormation(dest.point)
		f.Progress.Message = strings.ReplaceAll(l.Arrived, "{bank}", dest.Name)
		return
	}
	n := f.progress(q)
	delete(f.Marks, q.Event+":fault")
	if n >= 1 && n <= 4 {
		if choice != l.split(f, n) {
			f.Marks[q.Event+":fault"] = n + 1
			f.Progress.Message = l.Save
			if choice == 0 {
				f.Marks[q.Event] = max(1, n-1)
				f.Progress.Message = l.Slip
				f.detourHost = ""
			}
			return
		}
	} else if choice != l.Answers[n] {
		f.Marks[q.Event+":fault"] = n + 1
		f.Progress.Message = l.Faults[n]
		return
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	f.Progress.Message = l.Safe
	if n < 5 {
		f.Progress.Message = l.stop(f, q, "").Objective
	}
}

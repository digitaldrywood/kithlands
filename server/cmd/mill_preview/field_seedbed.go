package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type rootTrail struct {
	seamStore
	Via string
}
type seedbedLesson struct {
	fieldRoute
	Tide               tideRoot
	Marks, Beds        []string
	Patterns           [][]int
	Saved              string
	Fork, Follow, Take utilityStop
	Trails             []rootTrail
}

func loadSeedbed(f *fieldSession, dir string) (classUtility, error) {
	var l seedbedLesson
	if err := f.loadUtilityMap(dir, "seedbed", &l); err != nil {
		return classUtility{}, err
	}
	if err := l.check(f, 5); err != nil {
		return classUtility{}, err
	}
	if len(l.Marks) != 3 || len(l.Patterns) != 3 || len(l.Beds) != 3 || len(l.Steps[3].Choices) != 3 || len(l.Trails) != 2 || f.place(l.Fork.Site).Kind != "utility" || len(l.Fork.Choices) != 2 || len(l.Follow.Choices) != 1 || len(l.Take.Choices) != 1 {
		return classUtility{}, fmt.Errorf("invalid seedbed")
	}
	if err := l.Tide.check(f); err != nil {
		return classUtility{}, err
	}
	for i, p := range l.Patterns {
		if len(p) != 3 || !slices.Contains(p, 0) || !slices.Contains(p, 1) || !slices.Contains(p, 2) {
			return classUtility{}, fmt.Errorf("invalid root pattern %d", i)
		}
	}
	for _, t := range l.Trails {
		if f.place(t.Site).Kind != "utility" || f.place(t.Via).Kind != "utility" || t.Item == "" || t.Quantity <= 0 {
			return classUtility{}, fmt.Errorf("invalid seed jar %q", t.Site)
		}
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *seedbedLesson) direction(f *fieldSession, from, to string) string {
	a, b := f.place(from), f.place(to)
	return strings.NewReplacer("{name}", b.Name, "{direction}", compassDirection(a.point, b.point), "{distance}", strconv.Itoa(int(math.Round(a.dist(b.point))))).Replace(l.Follow.Question + " " + l.Follow.Clue)
}

func (l *seedbedLesson) root(f *fieldSession, q questDef, site string) utilityStop {
	for i, t := range l.Trails {
		if f.Marks["taken:"+t.Site] > 0 {
			continue
		}
		var s utilityStop
		switch site {
		case l.Fork.Site:
			s = l.Fork
			s.Value = 10
			if f.Marks["taken:"+l.Trails[1-i].Site] > 0 {
				s.Choices = l.Fork.Choices[i : i+1]
			}
		case t.Via:
			if f.Marks["trace:"+t.Via] == 0 {
				continue
			}
			s = l.Follow
			s.Question = l.direction(f, site, t.Site)
			s.Clue = ""
			s.Value = 11 + i
		case t.Site:
			if f.Marks["trace:"+t.Site] == 0 {
				continue
			}
			s = l.Take
			s.Clue = strings.ReplaceAll(s.Clue, "{item}", t.label(f))
			s.Value = 13
		default:
			continue
		}
		s.Site = site
		s.Revision = f.Marks[q.Event+":turn"]
		return s
	}
	return utilityStop{}
}

func (l *seedbedLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		if s := l.Tide.stop(f, q, site); s.Site != "" {
			return s
		}
		return l.root(f, q, site)
	}
	s := l.step(f, q)
	if site != "" && s.Site != site {
		return utilityStop{}
	}
	if s.Value == 3 || s.Value == 4 {
		mark := l.Marks[uint64(f.Seed)%3]
		k := min(2, max(0, f.Marks[q.Event+":growth"]))
		s.Question = strings.NewReplacer("{bed}", l.Beds[k], "{mark}", mark).Replace(s.Question)
		s.Clue = strings.ReplaceAll(s.Clue, "{mark}", mark)
		if s.Value == 4 {
			s.Value = 6 + k
		}
	}
	return s
}

func (l *seedbedLesson) forage(f *fieldSession, s utilityStop, choice int) {
	f.detourHost = ""
	if s.Site == l.Fork.Site {
		t := l.Trails[choice]
		if f.Marks["taken:"+t.Site] != 0 {
			t = l.Trails[1-choice]
		}
		f.Marks["trace:"+t.Via] = 1
		f.Progress.Message = l.direction(f, s.Site, t.Via)
		return
	}
	for _, t := range l.Trails {
		if s.Site == t.Via {
			f.Marks["trace:"+t.Site] = 1
			f.Progress.Message = s.Question
			return
		}
		if s.Site == t.Site && f.material(t.Item).Name != "" {
			f.questItem("taken:"+t.Site, 1)
			f.give(t.Item, t.Quantity)
			f.Progress.Message = t.label(f)
			f.chestReceipt(f.place(t.Site), f.Progress.Message)
			return
		}
	}
}

func (l *seedbedLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	f.questItem(q.Event+":turn", 1)
	if f.done(q.ID) {
		if s.Value < 10 {
			l.Tide.resolve(f, q, s, choice)
			return
		}
		l.forage(f, s, choice)
		return
	}
	n := f.progress(q)
	expected := l.Answers[n]
	if n == 3 {
		expected = l.Patterns[uint64(f.Seed)%3][s.Value-6]
	}
	if choice != expected {
		delete(f.Marks, q.Event+":growth")
		f.Marks[q.Event+":fault"] = n + 1
		f.Progress.Message = l.Faults[n]
		return
	}
	delete(f.Marks, q.Event+":fault")
	if n == 3 && s.Value < 8 {
		f.questItem(q.Event+":growth", 1)
		f.Progress.Message = l.Beds[s.Value-5]
		return
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	f.Progress.Message = l.Saved
	if n+1 < len(l.Steps) {
		f.Progress.Message = l.Steps[n+1].Objective
	}
}

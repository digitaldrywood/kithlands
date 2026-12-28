package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type springheadLesson struct {
	fieldRoute
	District              districtWell
	Samples, Wells        []string
	Water, Cleared, Fixed string
	Draw, Clean, Empty    utilityStop
	Refill                int
}

func loadSpringhead(f *fieldSession, dir string) (classUtility, error) {
	var l springheadLesson
	if err := f.loadUtilityMap(dir, "springhead", &l); err != nil {
		return classUtility{}, err
	}
	if err := l.check(f, 5); err != nil {
		return classUtility{}, err
	}
	if len(l.Samples) != 2 || len(l.Steps[3].Choices) != 2 || l.Refill < 1 || l.Water == "" || len(l.Wells) != 3 || len(l.Clean.Choices) != 1 || len(l.Draw.Choices) != 1 || len(l.Empty.Choices) != 1 {
		return classUtility{}, fmt.Errorf("invalid well lesson")
	}
	if err := l.District.prepare(f, l.Refill); err != nil {
		return classUtility{}, err
	}
	for i, id := range l.Wells {
		if f.place(id).Kind != "utility" || slices.Contains(l.Wells[:i], id) {
			return classUtility{}, fmt.Errorf("invalid well %q", id)
		}
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *springheadLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		i := slices.Index(l.Wells, site)
		if i < 0 {
			return l.District.stop(f, q, site)
		}
		s := l.Draw
		s.Value = 10
		if seconds := f.Refill[site] - f.Elapsed; seconds > 0 {
			s = l.Empty
			s.Value = 12
			s.Clue = strings.ReplaceAll(s.Clue, "{seconds}", strconv.Itoa(int(math.Ceil(seconds))))
		} else if (int(uint64(f.Seed)%3)+i+f.Marks["draw:"+site])%3 == 0 && f.Marks["clean:"+site] == 0 {
			s = l.Clean
			s.Value = 11
		}
		s.Site = site
		s.Revision = f.Marks[q.Event+":turn"]
		return s
	}
	s := l.step(f, q)
	if site != "" && s.Site != site {
		return utilityStop{}
	}
	if s.Value == 4 {
		s.Question = strings.ReplaceAll(s.Question, "{sample}", l.Samples[uint64(f.Seed)%2])
	}
	return s
}

func (l *springheadLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	f.questItem(q.Event+":turn", 1)
	if f.done(q.ID) {
		if s.Site == l.District.Well || slices.Contains(l.District.Pipes, s.Site) {
			l.District.resolve(f, q, s, choice, l.Refill)
			return
		}
		switch s.Value {
		case 10:
			if f.material(l.Water).Use != "Drink" {
				return
			}
			delete(f.Marks, "clean:"+s.Site)
			f.questItem("draw:"+s.Site, 1)
			f.give(l.Water, 1)
			f.Refill[s.Site] = f.Elapsed + float64(l.Refill)
			f.Progress.Message = f.material(l.Water).Name
			f.chestReceipt(f.place(s.Site), f.Progress.Message)
		case 11:
			f.Marks["clean:"+s.Site] = 1
			f.Progress.Message = l.Cleared
			return
		case 12:
			f.Progress.Message = s.Clue
		}
		f.detourHost = ""
		return
	}
	n := f.progress(q)
	expected := l.Answers[n]
	if n == 3 {
		expected = int(uint64(f.Seed) % 2)
	}
	if choice != expected {
		f.Marks[q.Event+":fault"] = n + 1
		f.Progress.Message = l.Faults[n]
		return
	}
	delete(f.Marks, q.Event+":fault")
	f.questItem(q.Event, 1)
	f.detourHost = ""
	f.Progress.Message = l.Fixed
	if n+1 < len(l.Steps) {
		f.Progress.Message = l.Steps[n+1].Objective
	}
}

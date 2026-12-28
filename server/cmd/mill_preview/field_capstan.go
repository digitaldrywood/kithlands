package main

import (
	"fmt"
	"strconv"
	"strings"
)

type capstanLesson struct {
	Class                               string
	Quest                               questDef
	Steps                               []utilityStop
	Faults                              []string
	Ladders                             [][]string
	Deploy, Climb                       utilityStop
	Secured, Delivered, Opened, Arrived string
}

func loadCapstan(f *fieldSession, dir string) (classUtility, error) {
	var l capstanLesson
	if err := f.loadUtilityMap(dir, "capstan", &l); err != nil {
		return classUtility{}, err
	}
	if len(l.Steps) != 5 || len(l.Faults) != 5 || l.Quest.Goal != 5 || l.Steps[0].Site != l.Quest.To || len(l.Ladders) == 0 || len(l.Climb.Choices) != 1 || len(l.Deploy.Choices) != 1 {
		return classUtility{}, fmt.Errorf("invalid capstan lesson")
	}
	for i, s := range l.Steps {
		if f.place(s.Site).Kind != "utility" || s.Question == "" || s.Objective == "" || len(s.Choices) != []int{2, 2, 2, 3, 2}[i] {
			return classUtility{}, fmt.Errorf("invalid drum station %q", s.Site)
		}
	}
	seen := map[string]bool{}
	for _, pair := range l.Ladders {
		if len(pair) != 2 {
			return classUtility{}, fmt.Errorf("incomplete ladder")
		}
		for _, site := range pair {
			if seen[site] || f.place(site).Kind != "utility" {
				return classUtility{}, fmt.Errorf("invalid ladder %q", site)
			}
			seen[site] = true
		}
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *capstanLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		for _, pair := range l.Ladders {
			if site != pair[0] && site != pair[1] {
				continue
			}
			s := l.Climb
			s.Value = 11
			dest := pair[1]
			if site == pair[1] {
				dest = pair[0]
			}
			if f.Marks[q.Event+":"+pair[0]] == 0 {
				if site != pair[0] {
					return utilityStop{}
				}
				s = l.Deploy
				s.Value = 10
			}
			s.Site = site
			s.Revision = s.Value
			s.Clue = strings.ReplaceAll(s.Clue, "{dest}", f.place(dest).Name)
			return s
		}
		return utilityStop{}
	}
	n := f.progress(q)
	if n < 0 || n >= len(l.Steps) {
		return utilityStop{}
	}
	s := l.Steps[n]
	if site != "" && site != s.Site {
		return utilityStop{}
	}
	s.Revision = f.Marks[q.Event+":turn"]
	s.Value = n + 1
	if n == 3 {
		red, blue := f.Marks[q.Event+":red"], f.Marks[q.Event+":blue"]
		s.Question = strings.NewReplacer("{red}", strconv.Itoa(3-red), "{blue}", strconv.Itoa(3-blue)).Replace(s.Question)
		s.Value = 20 + red*4 + blue
	}
	if f.Marks[q.Event+":fault"] != 0 {
		s.Question = l.Faults[n] + "\n" + s.Question
	}
	return s
}

func (l *capstanLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	if f.done(q.ID) {
		f.detourHost = ""
		for _, pair := range l.Ladders {
			if s.Site != pair[0] && s.Site != pair[1] {
				continue
			}
			if s.Value == 10 {
				f.Marks[q.Event+":"+pair[0]] = 1
				f.Progress.Message = l.Opened
				return
			}
			dest := f.place(pair[1])
			if s.Site == pair[1] {
				dest = f.place(pair[0])
			}
			f.warp(dest.point)
			f.Progress.Message = strings.ReplaceAll(l.Arrived, "{dest}", dest.Name)
			return
		}
		return
	}
	n := f.progress(q)
	f.questItem(q.Event+":turn", 1)
	delete(f.Marks, q.Event+":fault")
	if n == 3 {
		red, blue := q.Event+":red", q.Event+":blue"
		if choice < 2 {
			key := []string{red, blue}[choice]
			f.questItem(key, 1)
			if r, b := f.Marks[red], f.Marks[blue]; r <= 3 && b <= 3 && r-b <= 1 && b-r <= 1 {
				f.Progress.Message = l.stop(f, q, s.Site).Question
				return
			}
		}
		if choice != 2 || f.Marks[red] != 3 || f.Marks[blue] != 3 {
			delete(f.Marks, red)
			delete(f.Marks, blue)
			choice = -1
		}
	}
	if choice != []int{1, 0, 1, 2, 0}[n] {
		f.Marks[q.Event+":fault"] = 1
		f.Progress.Message = l.Faults[n]
		return
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	switch n {
	case 3:
		f.Progress.Message = l.Secured
	case 4:
		f.Progress.Message = l.Delivered
	default:
		f.Progress.Message = l.stop(f, q, "").Objective
	}
}

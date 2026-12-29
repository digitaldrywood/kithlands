package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type footprintLesson struct {
	Whistle                  watchWhistle
	Class                    string
	Quest                    questDef
	Day, Trail               utilityStop
	Steps                    []utilityStop
	Tracks, Hoards           []string
	Lost, Wrong, Saved, Home string
}

func loadPrints(f *fieldSession, dir string) (classUtility, error) {
	var l footprintLesson
	if err := f.loadUtilityMap(dir, "print", &l); err != nil {
		return classUtility{}, err
	}
	if len(l.Steps) != 6 || l.Quest.Goal != 6 || l.Quest.To != l.Steps[0].Site || l.Day.Site != l.Quest.To || len(l.Day.Choices) != 1 || len(l.Trail.Choices) != 1 || len(l.Hoards) == 0 || len(l.Tracks) == 0 {
		return classUtility{}, fmt.Errorf("invalid night watch")
	}
	for i, step := range l.Steps {
		if f.place(step.Site).Kind != "utility" || step.Question == "" || step.Objective == "" || len(step.Choices) != []int{1, 2, 2, 1, 1, 3}[i] {
			return classUtility{}, fmt.Errorf("invalid night trail %q", step.Site)
		}
	}
	for _, id := range l.Tracks {
		if f.place(id).Kind != "utility" {
			return classUtility{}, fmt.Errorf("missing footprint %q", id)
		}
	}
	for _, id := range l.Hoards {
		if f.place(id).Kind != "chest" {
			return classUtility{}, fmt.Errorf("missing night cache %q", id)
		}
	}
	if err := l.Whistle.check(f); err != nil {
		return classUtility{}, err
	}
	return classUtility{whistle: &l.Whistle, Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *footprintLesson) trail(f *fieldSession, site string) utilityStop {
	if !slices.Contains(l.Tracks, site) {
		return utilityStop{}
	}
	from := f.place(site).point
	to := f.place("camp")
	best := math.Inf(1)
	s := l.Trail
	s.Site = site
	for i, id := range l.Hoards {
		if f.Refill[id] != 0 {
			continue
		}
		dest := f.place(id)
		if d := dest.dist(from); d < best {
			best = d
			to = dest
			s.Revision = i + 1
		}
	}
	if s.Revision == 0 {
		s.Question = l.Home
	}
	s.Clue = strings.NewReplacer("{name}", to.Name, "{direction}", compassDirection(from, to.point), "{distance}", strconv.Itoa(int(math.Round(to.dist(from))))).Replace(s.Clue)
	angle := math.Atan2(to.X-from.X, from.Z-to.Z)
	s.Value = 10 + (int(math.Round(angle*4/math.Pi))+8)%8
	return s
}

func (l *footprintLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		s := l.trail(f, site)
		return l.Whistle.stop(f, q, site, s)
	}
	n := f.progress(q)
	if n < 0 || n >= len(l.Steps) {
		return utilityStop{}
	}
	if (n == 3 || n == 4) && f.Marks[q.Event+":east"] != 0 {
		n = 7 - n
	}
	s := l.Steps[n]
	if site != "" && site != s.Site {
		return utilityStop{}
	}
	if n == 0 && f.skyReport().Watch < 2 {
		s = l.Day
		s.Revision = 1
		return s
	}
	s.Value = n + 1
	s.Revision = f.Marks[q.Event+":tries"]
	if f.Marks[q.Event+":retry"] != 0 {
		if n == 1 {
			s.Question = l.Lost + "\n" + s.Question
		}
		if n == 5 {
			s.Question = l.Wrong + "\n" + s.Question
		}
	}
	return s
}

func (l *footprintLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	if f.done(q.ID) {
		if s.Site == l.Whistle.Quest.To || s.Site == l.Whistle.Steps[1].Site || s.Site == l.Whistle.Steps[2].Site || choice > 0 {
			l.Whistle.resolve(f, q, s, choice)
			return
		}
		f.Progress.Message = s.Clue
		f.detourHost = ""
		return
	}
	n := f.progress(q)
	if n == 0 && s.Value == 0 {
		f.skyAction("dusk")
		return
	}
	f.questItem(q.Event+":tries", 1)
	if n == 1 && choice != 1 || n == 5 && choice != 2 {
		f.Marks[q.Event+":retry"] = 1
		f.Progress.Message = l.Lost
		if n == 5 {
			f.Progress.Message = l.Wrong
		}
		return
	}
	delete(f.Marks, q.Event+":retry")
	if n == 2 && choice == 1 {
		f.questItem(q.Event+":east", 1)
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	if n == 5 {
		f.Progress.Message = l.Saved
	} else {
		f.Progress.Message = l.stop(f, q, "").Objective
	}
}

package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type fieldRoute struct {
	Class   string
	Quest   questDef
	Steps   []utilityStop
	Answers []int
	Faults  []string
}

func (r *fieldRoute) check(f *fieldSession, count int) error {
	if len(r.Steps) != count || r.Quest.Goal != count || len(r.Faults) != count || len(r.Answers) != count || r.Steps[0].Site != r.Quest.To {
		return fmt.Errorf("invalid %s route", r.Quest.ID)
	}
	for i, s := range r.Steps {
		if f.place(s.Site).Kind != "utility" || s.Action == "" || s.Question == "" || s.Objective == "" || r.Answers[i] < 0 || r.Answers[i] >= len(s.Choices) || len(s.Choices) > 1 && r.Faults[i] == "" {
			return fmt.Errorf("invalid %s route step %d", r.Quest.ID, i)
		}
	}
	return nil
}

func (r *fieldRoute) step(f *fieldSession, q questDef) utilityStop {
	n := f.progress(q)
	if n < 0 || n >= len(r.Steps) {
		return utilityStop{}
	}
	s := r.Steps[n]
	s.Value = n + 1
	s.Revision = f.Marks[q.Event+":turn"]
	if i := f.Marks[q.Event+":fault"]; i > 0 && i <= len(r.Faults) {
		s.Question = r.Faults[i-1] + "\n" + s.Question
	}
	return s
}

type stagLesson struct {
	Hunt trailRules
	fieldRoute
	Winds, Sides, Blinds []string
	Posts                []struct {
		Site   string
		Quarry []string
	}
	Track              utilityStop
	Freed, Clear, Sign string
}

func loadStag(f *fieldSession, dir string) (classUtility, error) {
	var l stagLesson
	if err := f.loadUtilityMap(dir, "stag", &l); err != nil {
		return classUtility{}, err
	}
	if err := l.check(f, 5); err != nil {
		return classUtility{}, err
	}
	if len(l.Winds) != 2 || len(l.Sides) != 2 || len(l.Blinds) != 2 || l.Blinds[0] == l.Blinds[1] || l.Steps[2].Site != l.Blinds[0] || f.place(l.Blinds[1]).Kind != "utility" || len(l.Posts) == 0 || len(l.Track.Choices) != 1 {
		return classUtility{}, fmt.Errorf("invalid stag blinds")
	}
	for _, p := range l.Posts {
		if f.place(p.Site).Kind != "utility" || len(p.Quarry) == 0 {
			return classUtility{}, fmt.Errorf("invalid stake %q", p.Site)
		}
		for _, id := range p.Quarry {
			e := f.foe(id)
			if e == nil || !slices.Contains(f.rules.Tracking.Animals, e.Kind) {
				return classUtility{}, fmt.Errorf("unknown animal %q", id)
			}
		}
	}
	return classUtility{trail: &l, Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *stagLesson) tracks(f *fieldSession, q questDef, site string) utilityStop {
	for _, post := range l.Posts {
		if post.Site != site {
			continue
		}
		from := f.place(site)
		s := l.Track
		s.Site = site
		s.Value = 10
		lines := []string{}
		for _, id := range post.Quarry {
			if e := f.foe(id); e != nil {
				s.Value++
				lines = append(lines, strings.NewReplacer("{name}", e.Name, "{level}", strconv.Itoa(e.Level), "{direction}", compassDirection(from.point, e.point), "{distance}", strconv.Itoa(int(math.Round(from.dist(e.point))))).Replace(l.Sign))
			}
		}
		if len(lines) == 0 {
			s.Question = l.Clear
		}
		s.Clue = strings.ReplaceAll(s.Clue, "{pack}", strings.Join(lines, "\n"))
		return l.trailOffer(f, q, s, post.Quarry)
	}
	return utilityStop{}
}

func (l *stagLesson) blind(f *fieldSession, q questDef) int {
	return (int(uint64(f.Seed)%2) + f.Marks[q.Event+":flights"]) % 2
}

func (l *stagLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		return l.tracks(f, q, site)
	}
	s := l.step(f, q)
	if s.Value == 3 {
		if site != "" && !slices.Contains(l.Blinds, site) {
			return utilityStop{}
		}
		i := l.blind(f, q)
		s.Site = l.Blinds[i]
		if site != "" {
			s.Site = site
		}
		s.Objective = strings.ReplaceAll(s.Objective, "{side}", l.Sides[i])
	}
	if site != "" && s.Site != site {
		return utilityStop{}
	}
	if s.Value == 2 || s.Value == 3 {
		s.Clue = strings.ReplaceAll(s.Clue, "{wind}", l.Winds[l.blind(f, q)])
	}
	return s
}

func (l *stagLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	if f.done(q.ID) {
		if choice > 0 {
			l.chooseTrail(f, q, s, choice)
			return
		}
		f.Progress.Message = s.Clue
		if s.Value == 10 {
			f.Progress.Message = s.Question
		}
		f.detourHost = ""
		return
	}
	n := f.progress(q)
	f.questItem(q.Event+":turn", 1)
	if choice != l.Answers[n] || n == 2 && s.Site != l.Blinds[l.blind(f, q)] {
		f.Marks[q.Event+":fault"] = n + 1
		if n == 2 {
			f.Marks[q.Event] = 1
			f.questItem(q.Event+":flights", 1)
			f.detourHost = ""
		}
		f.Progress.Message = l.Faults[n]
		return
	}
	delete(f.Marks, q.Event+":fault")
	f.questItem(q.Event, 1)
	f.detourHost = ""
	if n == 4 {
		f.Progress.Message = l.Freed
	} else {
		next := l.stop(f, q, "")
		f.Progress.Message = next.Objective
	}
}

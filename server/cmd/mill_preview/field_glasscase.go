package main

import (
	"fmt"
	"strings"
)

type glasscaseLesson struct {
	fieldRoute
	Ward                   glassWard
	Freight                freightKit
	Readings, Tests, Loads []string
	Handle, Recover        utilityStop
	Miss, Flag             string
	Stores                 []seamStore
}

func loadGlasscase(f *fieldSession, dir string) (classUtility, error) {
	var l glasscaseLesson
	if err := f.loadUtilityMap(dir, "glasscase", &l); err != nil {
		return classUtility{}, err
	}
	if err := l.check(f, 5); err != nil {
		return classUtility{}, err
	}
	if len(l.Readings) != 3 || len(l.Tests) != 3 || len(l.Loads) != 3 || len(l.Handle.Choices) != 3 || len(l.Recover.Choices) != 3 || len(l.Stores) != 3 || len(l.Steps[4].Choices) != 3 {
		return classUtility{}, fmt.Errorf("invalid glasscase lesson")
	}
	if err := l.Ward.check(f); err != nil {
		return classUtility{}, err
	}
	if err := l.Freight.prepare(f); err != nil {
		return classUtility{}, err
	}
	for _, s := range l.Stores {
		if f.place(s.Site).Kind != "utility" || s.Quantity < 1 || s.Item == "" {
			return classUtility{}, fmt.Errorf("invalid freight %q", s.Site)
		}
	}
	return classUtility{ward: &l.Ward, Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *glasscaseLesson) reading(f *fieldSession, i int) int { return (int(uint64(f.Seed)%3) + i) % 3 }

func (l *glasscaseLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		if site == l.Ward.Quest.To {
			return l.Ward.stop(f, q)
		}
		if l.Freight.includes(site) {
			return l.freightStop(f, q, site)
		}
		for i, store := range l.Stores {
			if site != store.Site || f.Marks["taken:"+site] > 0 {
				continue
			}
			s := l.Recover
			s.Site = site
			s.Value = 10 + l.reading(f, i+1)
			s.Question = l.Readings[s.Value-10]
			if f.Marks[q.Event+":miss"] == i+1 {
				s.Question = l.Miss + "\n" + s.Question
			}
			s.Clue = strings.ReplaceAll(s.Clue, "{item}", store.label(f))
			s.Revision = f.Marks[q.Event+":turn"]
			return s
		}
		return utilityStop{}
	}
	s := l.step(f, q)
	if site != "" && site != s.Site {
		return utilityStop{}
	}
	n := f.progress(q)
	if n >= 1 && n <= 3 {
		if f.Marks[q.Event+":test"] > 0 {
			s.Action = l.Handle.Action
			s.Value = 6 + l.reading(f, n-1)
			s.Question = l.Readings[s.Value-6]
			s.Clue = l.Handle.Clue
			s.Choices = l.Handle.Choices
		} else if f.Marks[q.Event+":miss"] > 0 {
			s.Question = l.Miss + "\n" + s.Question
		}
	}
	if n == 4 {
		log := []string{}
		for i, name := range l.Loads {
			log = append(log, name+" • "+l.Tests[l.reading(f, i)])
		}
		s.Clue = strings.ReplaceAll(s.Clue, "{log}", strings.Join(log, " · "))
	}
	return s
}

func (l *glasscaseLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	f.questItem(q.Event+":turn", 1)
	delete(f.Marks, q.Event+":miss")
	if f.done(q.ID) {
		if s.Site == l.Ward.Quest.To {
			l.Ward.resolve(f, q, choice)
			return
		}
		if l.Freight.includes(s.Site) {
			l.freightReply(f, q, s, choice)
			return
		}
		for i, store := range l.Stores {
			if s.Site != store.Site || f.material(store.Item).Name == "" {
				continue
			}
			if choice != s.Value-10 {
				f.Marks[q.Event+":miss"] = i + 1
				f.Progress.Message = l.Miss
				return
			}
			f.give(store.Item, store.Quantity)
			f.questItem("taken:"+s.Site, 1)
			f.Progress.Message = store.label(f)
			f.chestReceipt(f.place(s.Site), f.Progress.Message)
			f.detourHost = ""
			return
		}
		return
	}
	n := f.progress(q)
	switch n {
	case 1, 2, 3:
		if s.Value < 6 {
			f.Marks[q.Event+":test"] = 1
			f.Progress.Message = l.Readings[l.reading(f, n-1)]
			return
		}
		delete(f.Marks, q.Event+":test")
		if choice != s.Value-6 {
			f.Marks[q.Event+":miss"] = 1
			f.Progress.Message = l.Miss
			return
		}
	case 4:
		if l.reading(f, choice) != 0 {
			f.Marks[q.Event+":fault"] = n + 1
			f.Progress.Message = l.Faults[n]
			return
		}
		delete(f.Marks, q.Event+":fault")
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
	f.Progress.Message = l.Flag
	if n+1 < len(l.Steps) {
		f.Progress.Message = l.Steps[n+1].Objective
	}
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

type seamStore struct {
	Site, Item string
	Quantity   int
}

func (s seamStore) label(f *fieldSession) string {
	return fmt.Sprintf("%s ×%d", f.material(s.Item).Name, s.Quantity)
}

type seamLesson struct {
	Class                                    string
	Quest                                    questDef
	Brace, Sound, Bore, Cache                utilityStop
	Faces, Tones                             []string
	Stores                                   []seamStore
	BraceFail, Braced, Unsafe, Wrong, Opened string
}

func loadSeam(f *fieldSession, dir string) (classUtility, error) {
	var l seamLesson
	if err := f.loadUtilityMap(dir, "seam", &l); err != nil {
		return classUtility{}, err
	}
	if len(l.Faces) != 3 || len(l.Tones) != 3 || l.Quest.Goal != 5 || l.Quest.To != l.Brace.Site || len(l.Stores) == 0 || len(l.Brace.Choices) != 2 || len(l.Sound.Choices) != 1 || len(l.Bore.Choices) != 3 || len(l.Cache.Choices) != 1 {
		return classUtility{}, fmt.Errorf("invalid tunnel lesson")
	}
	sites := append([]string{l.Brace.Site}, l.Faces...)
	for _, goods := range l.Stores {
		if goods.Item == "" || goods.Quantity < 1 {
			return classUtility{}, fmt.Errorf("invalid cache %q", goods.Site)
		}
		sites = append(sites, goods.Site)
	}
	for i, id := range sites {
		if f.place(id).Kind != "utility" || slices.Contains(sites[:i], id) {
			return classUtility{}, fmt.Errorf("invalid tunnel station %q", id)
		}
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *seamLesson) tone(f *fieldSession, index int) int {
	return (int(uint64(f.Seed)%3) + index) % 3
}

func (l *seamLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		for _, store := range l.Stores {
			if site == store.Site && f.Marks["taken:"+site] == 0 {
				s := l.Cache
				s.Site = site
				s.Value = 4
				s.Choices = []string{strings.ReplaceAll(s.Choices[0], "{goods}", store.label(f))}
				return s
			}
		}
		return utilityStop{}
	}
	n := f.progress(q)
	var s utilityStop
	switch {
	case n == 0:
		s = l.Brace
	case n > 0 && n < 4:
		s = l.Sound
		for _, id := range l.Faces {
			if f.Marks[q.Event+":"+id] == 0 && (site == "" || site == id) {
				s.Site = id
				break
			}
		}
	case n == 4:
		s = l.Bore
		for i, id := range l.Faces {
			if site == id || site == "" && l.tone(f, i) == 1 {
				s.Site = id
				s.Value = 1 + l.tone(f, i)
				break
			}
		}
	}
	if s.Site == "" || site != "" && s.Site != site {
		return utilityStop{}
	}
	if n > 0 {
		s.Objective = strings.ReplaceAll(s.Objective, "{place}", f.place(s.Site).Name)
		for i, id := range l.Faces {
			if f.Marks[q.Event+":"+id] > 0 {
				s.Clue += "\n" + f.place(id).Name + " · " + l.Tones[l.tone(f, i)]
			}
		}
	}
	s.Revision = f.Marks[q.Event+":turn"]
	if fail := f.Marks[q.Event+":retry"]; fail >= 1 && fail <= 3 {
		s.Question = []string{l.BraceFail, l.Wrong, l.Unsafe}[fail-1] + "\n" + s.Question
	}
	return s
}

func (l *seamLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	if f.done(q.ID) {
		for _, store := range l.Stores {
			if store.Site != s.Site || f.Marks["taken:"+s.Site] != 0 || f.material(store.Item).Name == "" {
				continue
			}
			f.give(store.Item, store.Quantity)
			f.questItem("taken:"+s.Site, 1)
			f.chestReceipt(f.place(s.Site), store.label(f))
			f.Progress.Message = store.label(f)
			f.detourHost = ""
			return
		}
		return
	}
	f.questItem(q.Event+":turn", 1)
	retry := q.Event + ":retry"
	delete(f.Marks, retry)
	switch f.progress(q) {
	case 0:
		if choice != 1 {
			f.Marks[retry] = 1
			f.Progress.Message = l.BraceFail
			return
		}
		f.Progress.Message = l.Braced
	case 1, 2, 3:
		f.questItem(q.Event+":"+s.Site, 1)
		f.Progress.Message = l.Tones[l.tone(f, slices.Index(l.Faces, s.Site))]
	case 4:
		if choice == 2 {
			f.Progress.Message = l.Tones[s.Value-1]
			f.detourHost = ""
			return
		}
		if s.Value != 2 {
			f.Marks[retry] = 2
			f.Progress.Message = l.Wrong
			f.detourHost = ""
			return
		}
		if choice != 0 {
			f.Marks[retry] = 3
			f.Progress.Message = l.Unsafe
			return
		}
		f.Progress.Message = l.Opened
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
}

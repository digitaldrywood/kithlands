package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type sluiceLesson struct {
	Class                                                                               string
	Quest                                                                               questDef
	Steps, Crossings                                                                    []utilityStop
	Start                                                                               int
	Marks                                                                               []int
	Read, Unsafe, Safe, Stop, Recoil, Latched, Snag, Freed, Crossed, Abandon, Abandoned string
}

func loadSluice(f *fieldSession, dir string) (classUtility, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "field_sluice.json"))
	if err != nil {
		return classUtility{}, err
	}
	var l sluiceLesson
	if err := json.Unmarshal(raw, &l); err != nil {
		return classUtility{}, err
	}
	if err := f.mergeRealms(realmLayer{"sluice", raw}); err != nil {
		return classUtility{}, err
	}
	if len(l.Steps) != 4 || len(l.Crossings) != 2 || l.Quest.Goal != len(l.Steps) || l.Quest.To != l.Steps[0].Site || l.Start < 6 || len(l.Marks) == 0 || l.Abandon == "" {
		return classUtility{}, fmt.Errorf("invalid sluice lesson")
	}
	for _, n := range l.Marks {
		if n < 1 || n >= l.Start {
			return classUtility{}, fmt.Errorf("invalid flour line %d", n)
		}
	}
	seen := map[string]bool{}
	for i, s := range slices.Concat(l.Steps, l.Crossings) {
		site := f.place(s.Site)
		p, _ := f.mesh.project(site.point)
		if !strings.HasPrefix(s.Site, "utility_") || site.Kind != "utility" || p.dist(site.point) > .01 || s.Action == "" || s.Question == "" || len(s.Choices) != []int{1, 2, 3, 2, 1, 1}[i] || i < 4 && (s.Objective == "" || seen[s.Site]) || i >= 4 && s.Site != l.Steps[i-2].Site {
			return classUtility{}, fmt.Errorf("invalid sluice site %q", s.Site)
		}
		seen[s.Site] = true
	}
	return classUtility{Class: l.Class, Quest: l.Quest, stop: l.stop, resolve: l.resolve}, nil
}

func (l *sluiceLesson) mark(f *fieldSession) int {
	return l.Marks[uint64(f.Seed)%uint64(len(l.Marks))]
}

func (l *sluiceLesson) stop(f *fieldSession, q questDef, site string) utilityStop {
	if f.done(q.ID) {
		for _, crossing := range l.Crossings {
			if site == crossing.Site {
				crossing.Value = l.Start + 1
				return crossing
			}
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
	if n == 0 {
		s.Value = l.mark(f)
	}
	if n == 2 {
		s.Value = l.Start - f.Marks[q.Event+":drop"]
	}
	s.Revision = f.Marks[q.Event+":turn"]
	s.Choices = append(slices.Clone(s.Choices), l.Abandon)
	r := strings.NewReplacer("{mark}", strconv.Itoa(l.mark(f)), "{head}", strconv.Itoa(l.Start-f.Marks[q.Event+":drop"]))
	s.Question = r.Replace(s.Question)
	s.Clue = r.Replace(s.Clue)
	if m := f.Marks[q.Event+":mistake"]; m >= 1 && m <= 4 {
		s.Clue = []string{l.Unsafe, l.Stop, l.Recoil, l.Snag}[m-1] + "\n" + s.Clue
	}
	return s
}

func (l *sluiceLesson) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	if f.done(q.ID) {
		dest := l.Crossings[0].Site
		if s.Site == dest {
			dest = l.Crossings[1].Site
		}
		bank := f.place(dest)
		f.warp(bank.point)
		f.Progress.Message = strings.ReplaceAll(l.Crossed, "{bank}", bank.Name)
		return
	}
	turn, drop, mistake := q.Event+":turn", q.Event+":drop", q.Event+":mistake"
	f.questItem(turn, 1)
	delete(f.Marks, mistake)
	if choice == len(s.Choices)-1 {
		delete(f.Marks, drop)
		delete(f.Marks, "accepted:"+q.ID)
		delete(f.Marks, q.Event)
		if f.Pinned == q.ID {
			f.Pinned = ""
		}
		f.detourHost = ""
		f.Progress.Message = l.Abandoned
		return
	}
	switch f.progress(q) {
	case 0:
		f.Progress.Message = strings.ReplaceAll(l.Read, "{mark}", strconv.Itoa(l.mark(f)))
	case 1:
		if choice != 0 {
			f.Marks[mistake] = 1
			f.Progress.Message = l.Unsafe
			return
		}
		f.Progress.Message = l.Safe
	case 2:
		if choice < 2 {
			change := []int{3, -2}[choice]
			next := f.Marks[drop] + change
			if next < 0 || next > l.Start {
				f.Marks[mistake] = 2
				f.Progress.Message = l.Stop
			} else {
				f.Marks[drop] = next
				f.Progress.Message = l.stop(f, q, s.Site).Question
			}
			return
		}
		if l.Start-f.Marks[drop] != l.mark(f) {
			delete(f.Marks, drop)
			f.Marks[mistake] = 3
			f.Progress.Message = l.Recoil
			return
		}
		f.Progress.Message = l.Latched
	case 3:
		if choice != 1 {
			f.Marks[mistake] = 4
			f.Progress.Message = l.Snag
			return
		}
		f.Progress.Message = l.Freed
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
}

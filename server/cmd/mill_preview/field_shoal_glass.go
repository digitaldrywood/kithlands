package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	caskTest     = "shoal:tested"
	caskIsolated = "shoal:isolated"
	caskSaved    = "shoal:salvage"
)

type shoalGlass struct {
	Class, Lesson, Lead, Test, Saved, Prize string
	Seals, Notes, Tasks, Lines, Retry       []string
}

func (g *shoalGlass) check(f *fieldSession) error {
	if g.Lesson == "" || f.classUtilities[g.Class].Quest.ID != g.Lesson || g.Lead == "" || g.Test == "" || g.Saved == "" || f.material(g.Prize).ID == "" || len(g.Seals) != 3 || len(g.Notes) != 3 || len(g.Tasks) != 2 || len(g.Lines) != 2 || len(g.Retry) != 2 {
		return fmt.Errorf("invalid Shale Bank glass test")
	}
	for _, row := range [][]string{g.Seals, g.Notes, g.Tasks, g.Lines, g.Retry} {
		for i, text := range row {
			if text == "" || slices.Contains(row[:i], text) {
				return fmt.Errorf("ambiguous Shale Bank glass test %q", text)
			}
		}
	}
	return nil
}

func (g *shoalGlass) step(f *fieldSession, s riverStep, n int) riverStep {
	if f.Marks[caskSaved] > 0 || n == 1 && f.Marks[caskTest] == 0 || n == 2 && f.Marks[caskIsolated] == 0 {
		return s
	}
	u, q, ok := f.currentUtility()
	if !ok || u.Class != g.Class || !f.done(q.ID) {
		return s
	}
	if n == 0 {
		s.Choices = append(slices.Clip(s.Choices), g.Test)
		return s
	}
	s.Task, s.Retry = g.Tasks[n-1], g.Retry[n-1]
	s.Choices = g.Seals
	var readings []string
	for i, seal := range g.Seals {
		reading := (int(uint64(f.Seed)%3) + i) % 3
		if reading == (n-1)*2 {
			s.Correct = i
		}
		readings = append(readings, seal+" "+g.Notes[reading])
	}
	s.Line = strings.Join(readings, ". ") + ". " + g.Lines[n-1]
	return s
}

func (f *fieldSession) shoalAnswer(i, n, k int, s riverStep) string {
	if i == 12 && n == 1 && f.reelingPawl() {
		return fmt.Sprintf("pawl:%d:%d", f.Marks[rolyMark], k)
	}
	if i == 5 && n == 0 && k == 1 && f.bellStop() != nil {
		return fmt.Sprintf("earth:%d", f.Marks[falseBell])
	}
	if i == 7 && n == 3 && f.chairActive() {
		return fmt.Sprintf("chair:%d:%d:%d", f.Marks[chairSpan], f.chairDistance(), k)
	}
	if i == 3 && len(s.Choices) == 3 {
		return fmt.Sprintf("seal:%d:%d", n, k)
	}
	return fmt.Sprintf("%d:%d:%d", n, k, f.inquiryToken(i))
}

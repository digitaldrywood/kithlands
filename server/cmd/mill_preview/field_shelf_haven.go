package main

import (
	"fmt"
	"slices"
)

const (
	havenList  = 21
	havenSound = 22
	havenTrim  = 23
	havenRun   = 24
	havenFinal = 25
	shelfHaven = "shelf_haven"
	havenLoad  = "shelf:load"
	havenPort  = "shelf:haven"
	havenScale = "shelf:trim"
	havenBerth = shelfPrefix + "berth"
)

type shelfHavenDef struct {
	Watch                                      shelfChain
	Night, Load, Leads, Reach, Result, Benefit []string
	Ferry, Gauge                               string
}

func (f *fieldSession) checkHaven() error {
	d := &f.secondToll.shelf
	a := d.Haven
	for _, pair := range [][]string{a.Night, a.Load, a.Leads, a.Reach, a.Result, a.Benefit} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing launch terms")
		}
	}
	if a.Ferry == "" || a.Gauge == "" || len(d.Jobs[havenList].Reverse) != 1 || len(d.Jobs[havenFinal].Reverse) != 1 || len(d.Jobs[havenRun].Reverse) != 2 {
		return fmt.Errorf("missing launch routes")
	}
	for _, idx := range [][2]int{{havenList, 1}, {havenSound, 2}, {havenTrim, 0}, {havenRun, 2}, {havenFinal, 0}} {
		if len(d.Jobs[idx[0]].Steps[idx[1]].Choices) != 2 {
			return fmt.Errorf("missing launch decision")
		}
	}
	return a.Watch.check(f)
}

func (f *fieldSession) havenFerry(site string) string {
	if !f.done(shelfHaven) || f.Marks[havenPort] < 1 || f.Marks[havenPort] > 2 {
		return ""
	}
	end := f.havenStep(havenFinal, 1).Site
	switch site {
	case havenBerth:
		return end
	case end:
		return havenBerth
	}
	return ""
}

func (f *fieldSession) havenDetails(i int, q *questDef) {
	a := &f.secondToll.shelf.Haven
	switch i {
	case havenList:
		q.Description += " " + a.Night[f.shoalIndex(shelfNight)]
	case havenTrim:
		q.Description += " " + a.Load[f.shoalIndex(havenLoad)]
	case havenFinal:
		if f.progress(*q) >= q.Goal {
			k := f.shoalIndex(havenPort)
			q.ReadyLine, q.Coda, q.Benefit = a.Result[k], a.Result[k], a.Benefit[k]
		}
	}
}

func (f *fieldSession) havenStep(i, n int) riverStep {
	d := &f.secondToll.shelf
	j := d.Jobs[i]
	s := j.Steps[n]
	key := f.shoalIndex(shelfKey)
	switch {
	case i == havenList && n == 0 && f.Marks[shelfNight] == 2:
		return j.Reverse[0]
	case i == havenSound:
		if n == 2 {
			s.Line = fmt.Sprintf(s.Line, d.Haven.Leads[key], d.Haven.Leads[1-key])
			s.Correct = key
		} else {
			s.Line += " " + d.Haven.Leads[n^key]
			if n == 0 {
				s.Line += " " + d.Haven.Watch.Warning
			}
		}
	case i == havenTrim && n == 0:
		s.Line = fmt.Sprintf(d.Haven.Gauge, f.launchTrim()) + " " + s.Line
	case i == havenRun:
		if n == 2 {
			s.Correct = key ^ f.shoalIndex(havenLoad)
			s.Line += " " + d.Haven.Reach[s.Correct]
		} else if key == 1 {
			s = j.Reverse[n]
		}
		if n == 0 {
			w := &d.Haven.Watch
			s.Line = w.Choice
			s.Choices = []string{w.Slow, w.Fast, w.Feed}
		}
	case i == havenFinal && n == 1 && f.Marks[havenPort] == 2:
		return j.Reverse[0]
	}
	if hint := f.chainHint(i, n); hint != "" {
		s.Task = hint
	}
	return s
}

func (f *fieldSession) launchTrim() int {
	if mark := f.Marks[havenScale]; mark != 0 {
		return mark - 1
	}
	return 1 + 4*f.shoalIndex(havenLoad)
}

func (f *fieldSession) trimLaunch(k int) bool {
	next := min(6, max(0, f.launchTrim()+[2]int{2, -1}[k]))
	if next == 3 {
		delete(f.Marks, havenScale)
		return true
	}
	f.Marks[havenScale] = next + 1
	f.dirty = true
	f.Progress.Message = f.havenStep(havenTrim, 0).Line
	f.detourHost = havenBerth
	return false
}

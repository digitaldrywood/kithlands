package main

import (
	"fmt"
	"math/bits"
)

type orchardGlass struct {
	sideBrief
	Honey      string
	Trees      []string
	Lens, Sort jobPrompt
	Samples    []struct {
		Line  string
		Glass bool
	}
}
type orchardNewts struct {
	sideAttire
	Tracks      []jobPrompt
	Warmer, Den jobPrompt
}
type glassView struct {
	Sorted int `json:"sorted"`
	Lens   int `json:"lens"`
	Glass  int `json:"glass"`
}
type newtView struct {
	Tracks   int  `json:"tracks"`
	Carrying bool `json:"carrying"`
	Warm     bool `json:"warm"`
}

func (f *fieldSession) initOrchardSide(dir string) error {
	var d struct {
		Home  string `json:"orchard_side"`
		Glass orchardGlass
		Newts orchardNewts
	}
	if err := f.loadLocalJobs(dir, "orchard_side", "orchard_side", &d); err != nil {
		return err
	}
	a, n := &d.Glass, &d.Newts
	if d.Home != f.nursery.Home || a.Previous != f.nursery.Quests[1].ID || n.Previous != f.flue.Quests[0].ID || a.Level != 3 || n.Level != 5 || len(a.Trees) != 3 || len(a.Samples) != 6 || a.Honey == "" || len(a.Sort.Choices) != 2 || a.Sort.Hint == "" || a.Sort.Task == "" || len(n.Tracks) != 3 || n.Slot != "feet" || n.Display == "" || n.Form == "" {
		return fmt.Errorf("invalid orchard errands")
	}
	glass := 0
	for _, s := range a.Samples {
		if s.Line == "" {
			return fmt.Errorf("missing apple clue")
		}
		if s.Glass {
			glass++
		}
	}
	if glass != 2 {
		return fmt.Errorf("expected two glass splinters")
	}
	var stops []jobPrompt
	for _, site := range a.Trees {
		p := a.Lens
		p.Site = site
		stops = append(stops, p)
	}
	if err := f.addSide(&localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, pay: a.pay}, stops...); err != nil {
		return err
	}
	return f.addSide(&localSide{home: d.Home, host: n.Host, previous: n.Previous, quest: n.homelandJob, task: n.task, advance: n.advance, state: n.state, pay: n.pay}, append(n.Tracks, n.Warmer, n.Den)...)
}

func (a *orchardGlass) view(f *fieldSession) glassView {
	return glassView{Sorted: f.Marks[a.ID], Lens: f.Marks["lens:"+a.ID], Glass: f.Marks["glass:"+a.ID]}
}
func (a *orchardGlass) state(f *fieldSession) any { return a.view(f) }
func (a *orchardGlass) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	if v.Lens > 0 && v.Lens <= 6 {
		i := v.Lens - 1
		p := a.Sort
		sample := a.Samples[(i+int(uint64(f.Seed)%6))%6]
		p.Site, p.Line = a.Trees[i/2], sample.Line
		if sample.Glass {
			p.Correct = 1
		}
		return jobStep{jobPrompt: p, mode: "sort", index: i}
	}
	next := -1
	for i := range 6 {
		if v.Sorted&(1<<i) == 0 {
			if next < 0 {
				next = i
			}
			if requested == a.Trees[i/2] {
				next = i
				break
			}
		}
	}
	if next < 0 {
		return f.jobFinish(&a.homelandJob, a.Host)
	}
	p := a.Lens
	p.Site = a.Trees[next/2]
	p.Task = fmt.Sprintf("%s · %s · %d/6", p.Task, f.place(p.Site).Name, bits.OnesCount(uint(v.Sorted)))
	return jobStep{jobPrompt: p, mode: "inspect", index: next}
}
func (a *orchardGlass) advance(f *fieldSession, m jobStep, choice int) string {
	if m.mode == "inspect" {
		f.questItem("lens:"+a.ID, m.index+1)
	} else {
		delete(f.Marks, "lens:"+a.ID)
		f.questItem(a.ID, 1<<m.index)
		if choice == 1 {
			f.questItem("glass:"+a.ID, 1)
		}
	}
	return ""
}
func (a *orchardGlass) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	if !f.roomFor(companyBag) {
		return "", "", false
	}
	f.give(q.Item, q.Quantity)
	f.give(a.Honey, 1)
	return fmt.Sprintf("%s ×%d · %s ×1", f.material(q.Item).Name, q.Quantity, f.material(a.Honey).Name), "", true
}
func (n *orchardNewts) state(f *fieldSession) any {
	progress := f.Marks[n.ID]
	return newtView{Tracks: min(progress, 3), Carrying: progress == 4, Warm: progress >= 5}
}
func (n *orchardNewts) task(f *fieldSession, _ string) jobStep {
	i := f.Marks[n.ID]
	switch i {
	case 0, 1, 2:
		return jobStep{jobPrompt: n.Tracks[i], mode: "track", index: i}
	case 3:
		return jobStep{jobPrompt: n.Warmer, mode: "warm"}
	case 4:
		return jobStep{jobPrompt: n.Den, mode: "roll"}
	default:
		return f.jobFinish(&n.homelandJob, n.Host)
	}
}
func (n *orchardNewts) advance(f *fieldSession, _ jobStep, _ int) string {
	f.questItem(n.ID, 1)
	return ""
}

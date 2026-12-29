package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	reliefPrefix    = coalPrefix + "relief_"
	namesQuest      = "coal_names"
	coalCradleQuest = "coal_cradle"
	coalCradle      = "coal:cradle"
	reliefTurn      = "coal:reel"
)

type reliefCrew struct {
	Read, Find, Hear, Stamp riverStep
	After, Voice            string
}

type cradleRun struct{ From, To, After string }

type coalRelief struct {
	Names, Cradle                   questDef
	Crews                           []reliefCrew
	Ends                            []cradleRun
	Brief, Choose, Cast, Haul, Test riverStep
	Wind, Teeth                     []string
	Lock, Cross, Across             string
}

func (f *fieldSession) initCoalRelief(dir string) error {
	if len(f.rules.Levels) < 16 {
		return nil
	}
	d := new(coalRelief)
	if err := f.loadLocalJobs(dir, "coal_relief", "relief", d); err != nil {
		return err
	}
	if len(d.Crews) != 2 || len(d.Ends) != 2 || len(d.Wind) != 2 || len(d.Teeth) != 2 || d.Lock == "" || d.Cross == "" || d.Across == "" {
		return fmt.Errorf("missing Leat rigging")
	}
	for i, q := range []*questDef{&d.Names, &d.Cradle} {
		if q.ID != [2]string{namesQuest, coalCradleQuest}[i] || q.Level != 16+i || q.XP <= 0 || q.Gold <= 0 || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit}, "") {
			return fmt.Errorf("invalid relief shift %q", q.ID)
		}
		q.After, q.Goal, q.Event = [2]string{"coal_catch", namesQuest}[i], 4+i, "relief:"+q.ID
	}
	f.secondToll.coal.relief = d
	return nil
}

func (f *fieldSession) checkCoalRelief() error {
	d := f.secondToll.coal.relief
	if d == nil {
		return nil
	}
	if f.place(d.Names.NPC).Kind != "npc" || f.place(d.Cradle.NPC).Kind != "npc" {
		return fmt.Errorf("missing Leat foreman")
	}
	valid := func(site string) bool {
		s := f.place(site)
		return strings.HasPrefix(site, reliefPrefix) && s.Kind == "toll" && f.inCoal(s.point)
	}
	for i, r := range d.Ends {
		c := d.Crews[i]
		if !valid(r.From) || !valid(r.To) || r.After == "" || c.Voice == "" || c.After == "" || d.Wind[i] == "" || d.Teeth[i] == "" {
			return fmt.Errorf("invalid crossing %q", r.From)
		}
		for j, s := range []riverStep{c.Read, c.Find, c.Hear, c.Stamp, d.Brief, d.Choose, d.Cast, d.Haul, d.Test} {
			if j < 6 && !valid(s.Site) || s.Line == "" || s.Task == "" || len(s.Choices) != [9]int{1, 2, 1, 2, 1, 2, 2, 2, 2}[j] || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) == 2 && j != 5 && s.Retry == "" {
				return fmt.Errorf("invalid crossing task %d for %q", j, r.From)
			}
		}
	}
	return nil
}

func (f *fieldSession) reliefStep(q questDef, n int) riverStep {
	d := f.secondToll.coal.relief
	crew := d.Crews[f.shoalIndex(coalWater)]
	if q.ID == namesQuest {
		return [4]riverStep{crew.Read, crew.Find, crew.Hear, crew.Stamp}[n]
	}
	r := d.Ends[f.shoalIndex(coalCradle)]
	s := [5]riverStep{d.Brief, d.Choose, d.Cast, d.Haul, d.Test}[n]
	switch n {
	case 0, 1:
		s.Line += " " + crew.Voice
	case 2:
		s.Site = r.From
		s.Correct = int((uint64(f.Seed)>>5)&1) ^ f.shoalIndex(coalCradle)
		s.Line += " " + d.Wind[s.Correct]
	case 3:
		s.Site = r.To
	case 4:
		s.Site = r.To
		s.Correct = int((uint64(f.Seed)>>6)&1) ^ f.shoalIndex(coalCradle)
		s.Line = fmt.Sprintf(s.Line, d.Teeth[s.Correct])
	}
	if n >= 2 {
		s.Task = fmt.Sprintf(s.Task, f.place(s.Site).Name)
	}
	return s
}

func (f *fieldSession) reliefBook(book []questDef) []questDef {
	d := f.secondToll.coal.relief
	if d == nil {
		return book
	}
	for _, q := range []questDef{d.Names, d.Cradle} {
		if q.Level > len(f.rules.Levels) || !f.done(q.After) || q.ID == coalCradleQuest && !f.done("coal_lift") || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
			q.Coda = d.Crews[f.shoalIndex(coalWater)].After
			if q.ID == coalCradleQuest {
				q.Coda = d.Ends[f.shoalIndex(coalCradle)].After
			}
			q.ReadyLine += " " + q.Coda
		} else {
			s := f.reliefStep(q, n)
			q.To, q.Objective = s.Site, s.Task
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) reliefWork(site string) (questDef, int, riverStep) {
	d := f.secondToll.coal.relief
	for _, q := range []questDef{d.Names, d.Cradle} {
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
			continue
		}
		n := f.progress(q)
		if n >= q.Goal {
			continue
		}
		s := f.reliefStep(q, n)
		if q.ID == coalCradleQuest && n == 2 && site == d.Choose.Site {
			s = d.Choose
		}
		if s.Site == site {
			return q, n, s
		}
	}
	return questDef{}, 0, riverStep{}
}

func (f *fieldSession) reliefDestination(site string) string {
	d := f.secondToll.coal.relief
	if d == nil || !f.done(coalCradleQuest) || f.Marks[coalCradle] < 1 || f.Marks[coalCradle] > 2 {
		return ""
	}
	r := d.Ends[f.shoalIndex(coalCradle)]
	switch site {
	case r.From:
		return r.To
	case r.To:
		return r.From
	}
	return ""
}

func (f *fieldSession) coalReliefCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := f.secondToll.coal.relief
	if d == nil {
		return nil
	}
	if to := f.reliefDestination(site); to != "" {
		c.Quest, c.Clue = d.Cradle.Name, d.Ends[f.shoalIndex(coalCradle)].After
		add("ride", fmt.Sprintf(d.Cross, f.place(to).Name))
		return c
	}
	q, n, s := f.reliefWork(site)
	if q.ID == "" {
		return nil
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if f.Marks["retry:"+site] > 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("rope:%d:%d:%d", f.Marks[reliefTurn], n, i), label)
	}
	return c
}

func (f *fieldSession) reliefReply(site, verb string) {
	d := f.secondToll.coal.relief
	if d == nil || f.inBattle() || !f.near(f.place(site)) {
		return
	}
	if to := f.reliefDestination(site); to != "" && verb == "ride" {
		end := f.place(to)
		f.warpInFormation(end.point)
		f.Progress.Message = fmt.Sprintf(d.Across, end.Name)
		return
	}
	q, n, s := f.reliefWork(site)
	if q.ID == "" {
		return
	}
	k := -1
	for i := range s.Choices {
		if verb == fmt.Sprintf("rope:%d:%d:%d", f.Marks[reliefTurn], n, i) {
			k = i
		}
	}
	if k < 0 {
		return
	}
	f.questItem(reliefTurn, 1)
	if site == d.Choose.Site {
		delete(f.Marks, "retry:"+d.Ends[f.shoalIndex(coalCradle)].From)
		f.Marks[coalCradle] = k + 1
		if n == 2 {
			f.Progress.Message = f.reliefStep(q, n).Task
			return
		}
	} else if k != s.Correct {
		f.questItem("retry:"+site, 1)
		f.Progress.Message = s.Retry
		return
	}
	delete(f.Marks, "retry:"+site)
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.reliefStep(q, n+1).Task
		if q.ID == coalCradleQuest && n == 2 {
			f.Progress.Message = d.Lock + " " + f.Progress.Message
		}
	}
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	palePip   = "pale:pip"
	paleFruit = "pale:fruit"
	paleMate  = "basin_flicker"
	paleGlass = "basin_glasswing"
	paleRush  = "basin_blindside"
	paleCase  = "basin_pale"
	paleCare  = "pale:care"
)

type paleOrder struct {
	Jobs                            []coalJob
	Rings, Bait, Bonus              string
	Lead, Whistle, Trim, Extra      string
	Wood, Screen, Risk, Safe, Guard string
	Care, Proof, Fire, Kept         string
	Sample, Compare, Diagnosis      string
}

func (f *fieldSession) initPale(dir string) error {
	if len(f.rules.Levels) <= 20 {
		return nil
	}
	d := &f.secondToll.basin
	var layer struct{ Pale paleOrder }
	if err := f.loadLocalJobs(dir, "basin_pale", "paleLoad", &layer); err != nil {
		return err
	}
	d.Pale = layer.Pale
	a := &d.Pale
	if d.Frontier.Patrols == nil || len(a.Jobs) != 3 || slices.Contains([]string{a.Rings, a.Bait, a.Bonus, a.Lead, a.Whistle, a.Trim, a.Extra, a.Wood, a.Screen, a.Risk, a.Safe, a.Guard, a.Care, a.Proof, a.Fire, a.Kept, a.Sample, a.Compare, a.Diagnosis}, "") {
		return fmt.Errorf("incomplete pale shipment")
	}
	prev := combQuest
	for i, id := range []string{"shelf_pale", "wood_pale", paleCase} {
		j := &a.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != 28 || q.XP <= 0 || len(j.Steps) != 4 || q.Description == "" || q.Benefit == "" || q.ReadyLine == "" || q.ReturnNote == "" {
			return fmt.Errorf("invalid shipment job %s", id)
		}
		q.After, q.Event, q.Goal = prev, "water:"+id, len(j.Steps)
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
		for n, s := range j.Steps {
			if s.Site == "" || s.Line == "" || s.Task == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || (i < 2 && n == 2 && len(s.Choices) != 2) {
				return fmt.Errorf("invalid shipment step %s %d", id, n)
			}
		}
	}
	for _, id := range []string{paleGlass, paleRush, paleMate} {
		d.Frontier.Patrols[id] = a.Jobs[2].Quest.Level
	}
	return nil
}

func (f *fieldSession) paleRisk() bool { return f.Marks[palePip] == 2 || f.Marks[paleFruit] == 2 }

func (f *fieldSession) paleBook(book []questDef) []questDef {
	a := &f.secondToll.basin.Pale
	for i, j := range a.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if i == 2 {
			if f.paleRisk() {
				q.Benefit += " " + a.Risk
			} else {
				q.Benefit += " " + a.Safe
			}
		}
		if n := f.progress(q); n < q.Goal && !f.done(q.ID) {
			q.To, q.Objective = j.Steps[n].Site, j.Steps[n].Task
			if i == 2 && n == 1 && f.paleWaiting(n) {
				q.Objective = a.Risk
			}
		} else {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if i == 0 {
				if f.Marks[palePip] != 2 {
					q.Coda = a.Care
				}
				if f.Marks[palePip] != 1 {
					q.Coda = strings.TrimSpace(q.Coda + " " + a.Proof)
				}
			}
			if i == 1 {
				q.Coda = a.Kept
				if f.Marks[paleFruit] == 1 {
					q.Coda = a.Fire
				}
			}
			q.ReadyLine = strings.TrimSpace(q.ReadyLine + " " + q.Coda)
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) paleDormant(id string) bool {
	return (id == paleGlass || id == paleRush || id == paleMate) && f.Marks["pale:"+id] != 1
}

func (f *fieldSession) paleWaiting(n int) bool {
	return n == 1 && !f.paleDormant(paleRush) || n == 2 && (!f.paleDormant(paleGlass) || !f.paleDormant(paleMate))
}

func (f *fieldSession) paleStep(site string) (int, int, riverStep) {
	a := &f.secondToll.basin.Pale
	for i, j := range a.Jobs {
		q := j.Quest
		if f.Marks["accepted:"+q.ID] <= 0 || f.done(q.ID) || !f.done(q.After) {
			continue
		}
		n := f.progress(q)
		if n >= q.Goal || j.Steps[n].Site != site {
			continue
		}
		s := j.Steps[n]
		var label, clue string
		switch {
		case i == 0 && n == 2:
			if f.done("shelf_whistle") {
				label, clue = a.Extra, a.Whistle
			} else if f.done("shelf_trim") {
				label, clue = a.Extra, a.Trim
			}
		case i == 1 && n == 2 && (f.done("wood_basket") || f.done("wood_dew") || f.done("wood_lamp")):
			label, clue = a.Screen, a.Wood
		case i == 2 && n == 1 && f.count(a.Rings) > f.ingredientClaims().needed(a.Rings):
			label = a.Bait
		case i == 2 && n == 0:
			if f.paleRisk() {
				s.Line += " " + a.Risk
			} else {
				s.Line += " " + a.Safe
			}
		}
		if label != "" {
			s.Choices = append(slices.Clone(s.Choices), label)
			if clue != "" {
				s.Line += " " + clue
			}
		}
		return i, n, s
	}
	return -1, 0, riverStep{}
}

func (f *fieldSession) paleCard(site string, c *councilCard, add func(string, string)) bool {
	i, n, s := f.paleStep(site)
	if i < 0 {
		return false
	}
	a := &f.secondToll.basin.Pale
	c.Quest, c.Question, c.Clue = a.Jobs[i].Quest.Name, s.Task, s.Line
	if i == 2 && f.paleWaiting(n) {
		c.Clue = a.Guard
		add("pale:leave", f.secondToll.basin.Leave)
		return true
	}
	if f.Marks["pale:retry:"+site] != 0 {
		c.Question = s.Retry
	}
	for k, l := range s.Choices {
		add(fmt.Sprintf("pale:%d:%d:%d", i, n, k), l)
	}
	return true
}

func (f *fieldSession) paleReply(site, verb string) {
	f.detourHost = ""
	i, n, s := f.paleStep(site)
	if i < 0 || i == 2 && f.paleWaiting(n) {
		return
	}
	k := slices.IndexFunc([]int{0, 1, 2}, func(k int) bool { return verb == fmt.Sprintf("pale:%d:%d:%d", i, n, k) })
	if k < 0 || k >= len(s.Choices) {
		return
	}
	j := f.secondToll.basin.Pale.Jobs[i]
	switch {
	case i == 0 && n == 2:
		f.Marks[palePip] = k + 1
	case i == 1 && n == 2:
		f.Marks[paleFruit] = k + 1
	case i == 2 && n == 1:
		if k == 1 {
			if !f.take(f.secondToll.basin.Pale.Rings, 1) {
				return
			}
		} else {
			f.Marks["pale:"+paleMate] = 1
			f.revivePatrol(paleMate)
		}
		f.Marks["pale:"+paleGlass] = 1
		f.revivePatrol(paleGlass)
	case k != s.Correct:
		f.Marks["pale:retry:"+site] = 1
		f.Progress.Message = s.Retry
		f.detourHost = site
		f.dirty = true
		return
	case i == 2 && n == 0 && f.paleRisk():
		f.Marks["pale:"+paleRush] = 1
		f.revivePatrol(paleRush)
	}
	delete(f.Marks, "pale:retry:"+site)
	f.questItem(j.Quest.Event, 1)
	f.Progress.Message = j.Quest.ReturnNote
	if n+1 < j.Quest.Goal {
		f.Progress.Message = j.Steps[n+1].Task
	}
}

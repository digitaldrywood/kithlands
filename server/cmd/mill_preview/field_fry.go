package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	fryWindow = "fry:window"
	fryRetry  = "fry:retry"
)

type fryRun struct {
	Quest                                                 questDef
	Lead, Wait, InLine, Refill, Leave, Safe, Used, Caught string
	Banks                                                 []struct {
		Site, Task, Ready, Coda, News string
		Observation                   []string
		Sign                          riverStep
	}
	Compare, Choice riverStep
	Tests           []riverStep
}

func (f *fieldSession) initFry(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_fry.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.fry
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 6, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"fry_glass", b})
}

func (f *fieldSession) checkFry() error {
	d := &f.secondToll.pier.fry
	q := d.Quest
	if q.ID != "fry_glass" || q.Level != 3 || q.XP <= 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Tests) != 3 || len(d.Banks) != 2 || d.Banks[0].Site == d.Banks[1].Site || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Lead, d.Wait, d.InLine, d.Refill, d.Leave, d.Safe, d.Used, d.Caught}, "") {
		return fmt.Errorf("incomplete glass nursery")
	}
	good := func(s riverStep, n int) bool {
		return len(s.Choices) == n && s.Correct >= 0 && s.Correct < n && !slices.Contains(s.Choices, "")
	}
	if !strings.HasPrefix(d.Choice.Site, "toll_pier_") || f.place(d.Choice.Site).Kind != "toll" || d.Choice.Line == "" || d.Choice.Task == "" || !good(d.Choice, 2) || d.Compare.Site != d.Choice.Site || d.Compare.Task == "" || d.Compare.Retry == "" || !good(d.Compare, 3) {
		return fmt.Errorf("invalid net keeper")
	}
	for _, b := range d.Banks {
		if f.place(b.Site).Kind != "fish" || f.economy.Husbandry.Waters[b.Site].Name == "" || len(b.Observation) != 2 || slices.Contains(b.Observation, "") || b.Sign.Site != d.Choice.Site || !good(b.Sign, 2) || slices.Contains([]string{b.Task, b.Ready, b.Coda, b.News, b.Sign.Task, b.Sign.Line}, "") {
			return fmt.Errorf("invalid fry bank %s", b.Site)
		}
	}
	for _, s := range d.Tests {
		if s.Line == "" || s.Retry == "" || !good(s, 2) {
			return fmt.Errorf("invalid nursery glass test")
		}
	}
	return nil
}

func (f *fieldSession) fryPlan() int { return min(1, max(0, f.Marks[fryWindow]-1)) }

func (f *fieldSession) fryBank() string {
	d := &f.secondToll.pier.fry
	if f.Marks[fryWindow] == 0 || !f.done(d.Quest.ID) {
		return ""
	}
	return d.Banks[f.fryPlan()].Site
}

func (f *fieldSession) fryGuide(id string, r lineRun, c *farmPlay) {
	if f.fryBank() != id {
		return
	}
	d := &f.secondToll.pier.fry
	if r.GlassUsed {
		c.Detail = d.Used + " " + c.Detail
		return
	}
	c.Detail = d.Safe + " " + c.Detail
	warn := func(label string, after int) string {
		if after > 0 && after < 8 {
			return label
		}
		action, _, _ := strings.Cut(label, "(")
		return action + "(" + fmt.Sprintf(d.Caught, min(7, max(1, after))) + ")"
	}
	c.First = warn(c.First, r.Tension+c.Pull+2)
	c.Second = warn(c.Second, r.Tension+c.Pull-2)
}

func (f *fieldSession) frySurvey(site string) bool {
	d := &f.secondToll.pier.fry
	q := d.Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return false
	}
	n := f.progress(q)
	return n >= 0 && n < len(d.Banks) && d.Banks[n].Site == site
}

func (f *fieldSession) recordFry(id, op string) {
	d := &f.secondToll.pier.fry
	n := f.progress(d.Quest)
	observed := 0
	if op == "b" {
		observed = 1
	}
	f.Marks["fry:"+id] = observed + 1
	f.questItem(d.Quest.Event, 1)
	f.Progress.Message += " · " + d.Banks[n].Observation[observed]
}

func (f *fieldSession) fryMemory() int {
	marks := f.Marks
	if prior, ok := f.PriorStories["fenn"]; ok && f.Chapters["fenn"] < len(f.story("fenn").Steps) {
		marks = prior
	}
	return min(2, max(0, marks["vow:fenn"]))
}

func (f *fieldSession) fryStep(n int) riverStep {
	d := &f.secondToll.pier.fry
	switch n {
	case 0, 1:
		b := d.Banks[n]
		s := riverStep{Site: b.Site, Task: b.Task}
		if f.Lines[b.Site].Survey {
			s.Task = d.InLine
		} else if left := f.Refill[b.Site] - f.Elapsed; left > 0 {
			s.Task = fmt.Sprintf(d.Refill, int(math.Ceil(left)))
		}
		return s
	case 2:
		s := d.Compare
		for _, b := range d.Banks {
			s.Line += b.Observation[min(1, max(0, f.Marks["fry:"+b.Site]-1))] + " "
		}
		s.Line = strings.TrimSpace(s.Line)
		return s
	case 3:
		s := d.Tests[f.fryMemory()]
		s.Site, s.Task = d.Choice.Site, d.Choice.Task
		return s
	case 4:
		return d.Choice
	default:
		return d.Banks[f.fryPlan()].Sign
	}
}

func (f *fieldSession) appendFry(book []questDef) []questDef {
	d := &f.secondToll.pier.fry
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("conch_crabs") || !f.completedOrigin("fenn") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		b := d.Banks[f.fryPlan()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, b.Ready, b.Coda
	} else {
		s := f.fryStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) fryVerb(n, i int) string {
	return fmt.Sprintf("window:%d:%d:%d:%d", n, f.fryMemory(), f.Marks[fryWindow], i)
}

func (f *fieldSession) fryCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.fry
	q := d.Quest
	c.Quest = q.Name
	n := f.progress(q)
	switch {
	case f.done(q.ID):
		c.Clue = d.Banks[f.fryPlan()].Coda
	case f.Marks["accepted:"+q.ID] == 0:
		c.Clue = d.Wait
		if f.done("conch_crabs") {
			c.Clue = d.Lead
		}
	case n >= q.Goal:
		c.Clue = q.ReturnNote
	default:
		s := f.fryStep(n)
		c.Question, c.Clue = s.Task, s.Line
		if f.Marks[fryRetry] != 0 && s.Retry != "" {
			c.Question = s.Retry
		}
		for i, label := range s.Choices {
			add(f.fryVerb(n, i), label)
		}
	}
	if len(c.Replies) == 0 {
		add("leave", d.Leave)
	}
	return c
}

func (f *fieldSession) fryReply(verb string) {
	d := &f.secondToll.pier.fry
	q := d.Quest
	if verb == "leave" {
		f.detourHost = ""
		return
	}
	n := f.progress(q)
	s := f.fryStep(n)
	for i := range s.Choices {
		if verb != f.fryVerb(n, i) {
			continue
		}
		f.dirty = true
		switch {
		case n == 4:
			f.Marks[fryWindow] = i + 1
		case n == 5 && i == 1:
			delete(f.Marks, fryWindow)
			f.Marks[q.Event]--
			return
		case i != s.Correct:
			f.Marks[fryRetry] = 1
			return
		}
		delete(f.Marks, fryRetry)
		f.questItem(q.Event, 1)
		if n+1 == q.Goal {
			f.Progress.Message = q.ReturnNote
			f.detourHost = ""
		}
		return
	}
}

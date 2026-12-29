package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	objectionPrefix   = "toll_pier_hearing_"
	objectionEvidence = "objection:evidence"
	objectionRecess   = "objection:recess"
	objectionFiled    = "objection:filed"
)

type objectionCase struct {
	Quest                                                            questDef
	Opening, Witnesses, Hear                                         []riverStep
	Recall                                                           riverStep
	Record, Result, News, OpeningLine                                []string
	Bench, Lead, First, Recess, Warning, Wait, Before, Leave, Target string
	Stun                                                             float64
	cast                                                             string
}

func (f *fieldSession) initObjection(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_objection.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.objection
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 6, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"objection", b})
}

func (f *fieldSession) checkObjection() error {
	d := &f.secondToll.pier.objection
	q := d.Quest
	if q.ID != "winter_objection" || q.Level != 9 || q.XP <= 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Opening) != 2 || len(d.Witnesses) != 2 || len(d.Hear) != 3 || len(d.Recall.Choices) != 1 || d.Stun <= 0 || slices.Contains([]string{q.Name, q.Description, q.ReturnNote, q.ReadyLine, q.Benefit, q.Coda, d.Lead, d.First, d.Recess, d.Warning, d.Wait, d.Before, d.Leave, d.Target, d.Recall.Line, d.Recall.Task}, "") {
		return fmt.Errorf("invalid hospice hearing")
	}
	for _, lines := range [][]string{d.Record, d.Result, d.News, d.OpeningLine} {
		if len(lines) != 2 || slices.Contains(lines, "") {
			return fmt.Errorf("missing hospice outcome")
		}
	}
	seen := map[string]bool{}
	for _, site := range []string{d.Bench, d.Witnesses[0].Site, d.Witnesses[1].Site} {
		if seen[site] || !strings.HasPrefix(site, objectionPrefix) || f.place(site).Kind != "toll" {
			return fmt.Errorf("invalid hearing site %s", site)
		}
		seen[site] = true
	}
	for _, group := range [][]riverStep{d.Opening, d.Witnesses, d.Hear} {
		for _, s := range group {
			if len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || s.Line == "" || s.Task == "" || slices.Contains(s.Choices, "") {
				return fmt.Errorf("incomplete examination")
			}
		}
	}
	for _, p := range f.world.Patrols {
		if p.ID == d.Target && p.Level == 12 && p.Trap != nil {
			d.cast = p.Trap.Opener.Name
			return nil
		}
	}
	return fmt.Errorf("missing deputy of seals")
}

func (f *fieldSession) objectionVoice() int { return min(1, max(0, f.Marks[objectionFiled]-1)) }
func (f *fieldSession) objectionStep(n int, requested string) riverStep {
	d := &f.secondToll.pier.objection
	var s riverStep
	switch n {
	case 0:
		s = d.Opening[min(1, max(0, f.Marks["side_appeal:seal"]-1))]
	case 1, 2:
		i := 0
		if f.Marks[objectionEvidence] == 1 || n == 1 && requested == d.Witnesses[1].Site {
			i = 1
		}
		s = d.Witnesses[i]
		if n == 1 {
			s.Task = d.First
		}
	default:
		if f.Marks[objectionRecess] != 0 {
			s = d.Recall
			s.Site = d.Witnesses[1].Site
		} else {
			s = d.Hear[n-3]
		}
	}
	if s.Site == "" {
		s.Site = d.Bench
	}
	return s
}

func (f *fieldSession) appendObjection(book []questDef) []questDef {
	d := &f.secondToll.pier.objection
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("side_appeal") || !f.completedOrigin("vara") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.ReadyLine = d.Result[f.objectionVoice()] + " " + q.ReadyLine
	} else {
		s := f.objectionStep(n, "")
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) objectionCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.objection
	q := d.Quest
	n := f.progress(q)
	c.Quest = q.Name
	switch {
	case f.done(q.ID):
		c.Question, c.Clue = d.News[f.objectionVoice()], q.Benefit
	case f.Marks["accepted:"+q.ID] == 0:
		c.Question = d.Wait
	case n >= q.Goal:
		c.Question, c.Clue = q.ReturnNote, d.Result[f.objectionVoice()]
	default:
		s := f.objectionStep(n, site)
		c.Question = s.Task
		if site == s.Site {
			c.Clue = s.Line
			if f.Marks["objection:retry:"+site] == n+1 {
				c.Question = s.Retry
			}
			for i, label := range s.Choices {
				add(fmt.Sprintf("stand:%d:%d:%d", n, f.Marks[objectionRecess], i), label)
			}
			return c
		}
		if f.Marks[objectionRecess] != 0 {
			c.Question = d.Recess
		}
		for i, w := range d.Witnesses {
			if w.Site == site && f.Marks[objectionEvidence]&(1<<i) != 0 {
				c.Clue = d.Record[i]
			}
		}
	}
	add("leave", d.Leave)
	return c
}

func (f *fieldSession) objectionReply(site, verb string) {
	if verb == "leave" {
		f.detourHost = ""
		return
	}
	d := &f.secondToll.pier.objection
	q := d.Quest
	n := f.progress(q)
	s := f.objectionStep(n, site)
	retry := "objection:retry:" + site
	f.dirty = true
	delete(f.Marks, retry)
	if f.Marks[objectionRecess] != 0 {
		delete(f.Marks, objectionRecess)
		delete(f.Marks, "objection:retry:"+d.Bench)
		f.detourHost = ""
		f.Progress.Message = d.Hear[1].Task
		return
	}
	if n == 5 {
		if strings.HasSuffix(verb, ":1") {
			f.Marks[objectionFiled] = 2
		} else {
			f.Marks[objectionFiled] = 1
		}
	} else if verb != fmt.Sprintf("stand:%d:0:%d", n, s.Correct) {
		f.Marks[retry] = n + 1
		if n == 4 {
			f.Marks[objectionRecess] = 1
			f.Progress.Message = d.Recess
		}
		return
	}
	f.questItem(q.Event, 1)
	if n == 1 || n == 2 {
		i := 0
		if site == d.Witnesses[1].Site {
			i = 1
		}
		f.Marks[objectionEvidence] |= 1 << i
		f.Progress.Message = d.Record[i]
	} else if n == 5 {
		f.Progress.Message = d.Result[f.objectionVoice()]
	} else if n == 0 {
		f.Progress.Message = d.First
	}
}

func (f *fieldSession) canObject(e *foeState, cast string) bool {
	d := &f.secondToll.pier.objection
	return e.ID == d.Target && cast == d.cast && e.Drill == "" && f.done(d.Quest.ID)
}

func (f *fieldSession) courtObjection(e *foeState, cast string) {
	if !f.canObject(e, cast) {
		return
	}
	d := &f.secondToll.pier.objection
	e.Drill = d.Quest.ID
	e.Stun += d.Stun
	e.Status = "Stunned"
	f.Progress.Message = d.OpeningLine[f.objectionVoice()]
}

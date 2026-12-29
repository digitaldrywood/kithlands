package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const cuttingPrefix = "toll_pier_cutting_"
const cuttingMark = "cutting:bed"

type walkingCutting struct {
	Quest questDef
	Lead  string
	Steps []riverStep
	Beds  []struct {
		Node, Ready, Coda string
		Sign              riverStep
	}
}

func (f *fieldSession) initCutting(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_cutting.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.cutting
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = len(d.Steps)+1, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"walking_cutting", b})
}

func (f *fieldSession) checkCutting() error {
	d := &f.secondToll.pier.cutting
	q := d.Quest
	valid := func(s riverStep) bool {
		return strings.HasPrefix(s.Site, cuttingPrefix) && f.place(s.Site).Kind == "toll" && s.Line != "" && s.Task != "" && s.Correct >= 0 && s.Correct < len(s.Choices) && !slices.Contains(s.Choices, "")
	}
	if q.ID != "walking_cutting" || q.Level != 3 || q.XP <= 0 || f.place(q.NPC).Kind != "npc" || d.Lead == "" || len(d.Steps) != 4 || len(d.Beds) != 2 || d.Beds[0].Node == d.Beds[1].Node || d.Beds[0].Sign.Site == d.Beds[1].Sign.Site {
		return fmt.Errorf("invalid walking willow")
	}
	for i, s := range d.Steps {
		if !valid(s) || i == len(d.Steps)-1 && len(s.Choices) != len(d.Beds) || i < len(d.Steps)-1 && len(s.Choices) > 1 && s.Retry == "" {
			return fmt.Errorf("invalid willow clue %d", i)
		}
	}
	for _, b := range d.Beds {
		if !valid(b.Sign) || len(b.Sign.Choices) != 2 || b.Ready == "" || b.Coda == "" || f.economy.Nodes[b.Node].Delay <= 0 {
			return fmt.Errorf("invalid willow bed %s", b.Node)
		}
	}
	return nil
}

func (f *fieldSession) cuttingBed() int { return max(0, min(1, f.Marks[cuttingMark]-1)) }

func (f *fieldSession) cuttingSite() string {
	d := &f.secondToll.pier.cutting
	if f.Marks[cuttingMark] == 0 || !f.done(d.Quest.ID) && f.Marks[d.Quest.Event] < d.Quest.Goal {
		return ""
	}
	return d.Beds[f.cuttingBed()].Sign.Site
}

func (f *fieldSession) cuttingDelay(id string, delay float64) float64 {
	d := &f.secondToll.pier.cutting
	if f.Marks[cuttingMark] > 0 && f.done(d.Quest.ID) && id == d.Beds[f.cuttingBed()].Node {
		return delay * .75
	}
	return delay
}

func (f *fieldSession) cuttingStep(n int) riverStep {
	d := &f.secondToll.pier.cutting
	if n >= len(d.Steps) {
		return d.Beds[f.cuttingBed()].Sign
	}
	return d.Steps[n]
}

func (f *fieldSession) appendCutting(book []questDef) []questDef {
	d := &f.secondToll.pier.cutting
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("reedway_pool") || !f.completedOrigin("oren") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		b := d.Beds[f.cuttingBed()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, b.Ready, b.Coda
	} else {
		s := f.cuttingStep(n)
		q.To, q.Objective = s.Site, s.Task
		if n == 2 {
			q.Description += "\n" + d.Steps[1].Line
		}
	}
	return append(book, q)
}

func (f *fieldSession) cuttingCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.cutting
	q := d.Quest
	n := f.progress(q)
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || n >= q.Goal {
		return nil
	}
	s := f.cuttingStep(n)
	if s.Site != site {
		return nil
	}
	c.Quest, c.Clue, c.Question = q.Name, s.Line, s.Task
	if f.Marks["cutting:retry"] != 0 {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("willow:%d:%d:%d", n, f.Marks[cuttingMark], i), label)
	}
	return c
}

func (f *fieldSession) cuttingReply(verb string) {
	d := &f.secondToll.pier.cutting
	q := d.Quest
	n := f.progress(q)
	s := f.cuttingStep(n)
	for i := range s.Choices {
		if verb != fmt.Sprintf("willow:%d:%d:%d", n, f.Marks[cuttingMark], i) {
			continue
		}
		f.dirty = true
		switch {
		case n == len(d.Steps)-1:
			f.Marks[cuttingMark] = i + 1
		case n == len(d.Steps) && i == 1:
			delete(f.Marks, cuttingMark)
			f.Marks[q.Event]--
			f.detourHost = ""
			f.Progress.Message = d.Steps[n-1].Task
			return
		case i != s.Correct:
			f.Marks["cutting:retry"] = 1
			f.Progress.Message = s.Retry
			return
		}
		delete(f.Marks, "cutting:retry")
		f.questItem(q.Event, 1)
		f.detourHost = ""
		f.Progress.Message = q.ReturnNote
		if n+1 < q.Goal {
			next := f.cuttingStep(n + 1)
			f.Progress.Message = next.Task
			if s.Site == next.Site {
				f.detourHost = s.Site
			}
		}
		return
	}
}

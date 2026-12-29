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
	slipPrefix = "toll_pier_slip_"
	slipOrder  = "counterfoil:order"
)

type freightSlip struct {
	Quest                               questDef
	Book, Box, Choose, Sign             riverStep
	Plans                               []struct{ Item, Line, Ready, Coda string }
	Lead, Wait, Leave, Buy, Short, Sold string
	Price, Quantity                     int
}

func (f *fieldSession) initCounterfoil(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_counterfoil.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.counterfoil
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 4, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"counterfoil", b})
}

func (f *fieldSession) checkCounterfoil() error {
	d := &f.secondToll.pier.counterfoil
	q := d.Quest
	if q.ID != "counterfoil" || q.Level != 3 || q.Gold != 0 || q.XP <= 0 || f.place(q.NPC).Kind != "npc" {
		return fmt.Errorf("invalid freight job")
	}
	if len(d.Plans) != 2 || d.Plans[0].Item == d.Plans[1].Item || d.Sign.Site != d.Choose.Site || len(d.Choose.Choices) != 2 || len(d.Sign.Choices) != 2 || len(d.Box.Choices) != 3 || d.Box.Correct < 0 || d.Box.Correct >= len(d.Box.Choices) || d.Price <= 0 || d.Quantity <= 0 {
		return fmt.Errorf("invalid freight terms")
	}
	if slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Book.Retry, d.Box.Retry, d.Book.Line, d.Box.Line, d.Choose.Line, d.Lead, d.Wait, d.Leave, d.Buy, d.Short, d.Sold}, "") {
		return fmt.Errorf("incomplete freight waybill")
	}
	for _, s := range []riverStep{d.Book, d.Box, d.Choose, d.Sign} {
		if !strings.HasPrefix(s.Site, slipPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || slices.Contains(s.Choices, "") {
			return fmt.Errorf("invalid freight stop %s", s.Site)
		}
	}
	for _, p := range d.Plans {
		if f.material(p.Item).ID == "" || f.material(p.Item).Value != 0 || f.economy.Vendor[p.Item]*d.Quantity <= d.Price || slices.Contains([]string{p.Line, p.Ready, p.Coda}, "") {
			return fmt.Errorf("invalid standing order %s", p.Item)
		}
	}
	return nil
}

func (f *fieldSession) slipPlan() int { return min(1, max(0, f.Marks[slipOrder]-1)) }

func (f *fieldSession) slipStep(n int) riverStep {
	d := &f.secondToll.pier.counterfoil
	switch n {
	case 0:
		s := d.Book
		s.Correct = f.roostIndex()
		s.Choices = make([]string, 0, len(f.roost.Baskets))
		for i := range f.roost.Baskets {
			s.Choices = append(s.Choices, f.roostReading(i))
		}
		return s
	case 1:
		s := d.Box
		s.Line = fmt.Sprintf(s.Line, f.roostReading(f.roostIndex()))
		return s
	case 2:
		return d.Choose
	default:
		s := d.Sign
		s.Line = d.Plans[f.slipPlan()].Line
		return s
	}
}

func (f *fieldSession) appendCounterfoil(book []questDef) []questDef {
	d := &f.secondToll.pier.counterfoil
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("roost_martens") || !f.completedOrigin("kest") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		p := d.Plans[f.slipPlan()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, p.Ready, p.Coda
	} else {
		s := f.slipStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) slipVerb(n, i int) string {
	return fmt.Sprintf("waybill:%d:%d:%d", n, f.Marks[slipOrder], i)
}

func (f *fieldSession) slipBuy() string {
	p := f.secondToll.pier.counterfoil.Plans[f.slipPlan()]
	return fmt.Sprintf("order:%s:%d:%d", p.Item, f.Gold, f.count(p.Item))
}

func (f *fieldSession) slipCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.counterfoil
	q := d.Quest
	c.Quest = q.Name
	n := f.progress(q)
	switch {
	case f.done(q.ID):
		p := d.Plans[f.slipPlan()]
		c.Clue = p.Ready
		if site == d.Choose.Site {
			c.Clue = p.Coda
			add(f.slipBuy(), fmt.Sprintf(d.Buy, f.material(p.Item).Name, d.Quantity, d.Price))
		}
	case f.Marks["accepted:"+q.ID] == 0:
		c.Clue = d.Wait
		if f.done("roost_martens") {
			c.Clue = d.Lead
		}
	case n >= q.Goal:
		c.Clue = q.ReturnNote
	default:
		s := f.slipStep(n)
		c.Question = s.Task
		if site == s.Site {
			c.Clue = s.Line
			if f.Marks["retry:"+site] > 0 {
				c.Question = s.Retry
			}
			for i, label := range s.Choices {
				add(f.slipVerb(n, i), label)
			}
			return c
		}
	}
	add("leave", d.Leave)
	return c
}

func (f *fieldSession) slipReply(verb string) {
	d := &f.secondToll.pier.counterfoil
	q := d.Quest
	if verb == "leave" {
		f.detourHost = ""
		return
	}
	if f.done(q.ID) {
		if f.detourHost != d.Choose.Site || verb != f.slipBuy() {
			return
		}
		f.detourHost = ""
		if f.Gold < d.Price {
			f.Progress.Message = fmt.Sprintf(d.Short, d.Price)
			return
		}
		p := d.Plans[f.slipPlan()]
		f.Gold -= d.Price
		f.give(p.Item, d.Quantity)
		f.Progress.Message = fmt.Sprintf(d.Sold, f.material(p.Item).Name, d.Quantity, d.Price)
		f.dirty = true
		return
	}
	n := f.progress(q)
	if n >= q.Goal || f.Marks["accepted:"+q.ID] == 0 {
		return
	}
	s := f.slipStep(n)
	if f.detourHost != s.Site {
		return
	}
	for i := range s.Choices {
		if verb != f.slipVerb(n, i) {
			continue
		}
		f.dirty = true
		if n < 2 && i != s.Correct {
			f.Marks["retry:"+s.Site] = 1
			f.Progress.Message = s.Retry
			return
		}
		delete(f.Marks, "retry:"+s.Site)
		if n == 2 {
			f.Marks[slipOrder] = i + 1
		}
		if n == 3 && i == 1 {
			delete(f.Marks, slipOrder)
			f.Marks[q.Event]--
			f.Progress.Message = d.Choose.Task
			return
		}
		f.questItem(q.Event, 1)
		f.detourHost = ""
		f.Progress.Message = q.ReturnNote
		if n+1 < q.Goal {
			f.Progress.Message = f.slipStep(n + 1).Task
		}
		if n == 2 {
			f.detourHost = s.Site
		}
		return
	}
}

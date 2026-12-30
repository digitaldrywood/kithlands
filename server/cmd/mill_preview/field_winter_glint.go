package main

import (
	"fmt"
	"slices"
	"strings"
)

type rescueCloak struct {
	Quest                                                        questDef
	Slot, Slab, Mix, Train, Need, Own, Grind, Hire, Shine, Found string
	Fee                                                          int
	Steps                                                        []riverStep
}

func (f *fieldSession) checkRescueCloak() error {
	d := &f.secondToll.cargo.Glint
	q := &d.Quest
	if len(d.Steps) != 2 || d.Fee <= 0 || q.ID != "winter_glint" || q.NPC != f.secondToll.cargo.Jobs[2].Quest.NPC || q.Level != 8 || q.XP <= 0 || strings.Count(d.Mix, "%d") != 1 || strings.Count(d.Hire, "%d") != 1 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReturnNote, q.ReadyLine, q.Benefit, d.Train, d.Need, d.Own, d.Grind, d.Shine, d.Found}, "") {
		return fmt.Errorf("invalid hospice rescue")
	}
	for _, s := range d.Steps {
		if s.Site == d.Slab || s.Line == "" || s.Task == "" || s.Retry == "" || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 {
			return fmt.Errorf("invalid cloak signal %s", s.Site)
		}
	}
	ids := []string{d.Slab, d.Steps[0].Site, d.Steps[1].Site}
	for i, id := range ids {
		if !strings.HasPrefix(id, cargoPrefix) || f.place(id).Kind != "toll" || slices.Contains(ids[:i], id) {
			return fmt.Errorf("invalid cloak stop %s", id)
		}
	}
	q.To, q.After, q.Goal, q.Event = d.Slab, f.secondToll.cargo.Jobs[2].Quest.ID, len(d.Steps)+1, "glint:"+q.ID
	return f.registerSaltFitting(*q, d.Slot, "cloak")
}

func (f *fieldSession) cloakBook(book []questDef) []questDef {
	d := &f.secondToll.cargo.Glint
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	n := f.progress(q)
	if n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if n > 0 {
		s := d.Steps[n-1]
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) cloakStage(site string) int {
	d := &f.secondToll.cargo.Glint
	q := d.Quest
	if !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 {
		return -1
	}
	n := f.progress(q)
	if n == 0 && site == d.Slab || n > 0 && n < q.Goal && site == d.Steps[n-1].Site {
		return n
	}
	return -1
}

func (f *fieldSession) cloakInk() (bool, bool) {
	r := f.inkLesson.ink
	claims := f.ingredientClaims()
	grind := f.tradeLevel(r.Profession) >= r.Level && f.knowsPattern(r)
	for id, n := range r.Needs {
		if f.count(id)-claims.needed(id) < n {
			grind = false
		}
	}
	return f.count(r.Output) > claims.needed(r.Output), grind
}

func (f *fieldSession) cloakCard(site string, c *councilCard, add func(string, string)) bool {
	n := f.cloakStage(site)
	if n < 0 {
		return false
	}
	d := &f.secondToll.cargo.Glint
	c.Quest = d.Quest.Name
	if n == 0 {
		c.Clue = fmt.Sprintf(d.Mix, d.Fee)
		ink, grind := f.cloakInk()
		if ink {
			add("glint:ink", d.Own)
		}
		if grind {
			add("glint:grind", d.Grind)
		} else if !ink {
			c.Question = d.Need
			if !f.hasProfession(f.inkLesson.ink.Profession) {
				c.Question = d.Train
			}
		}
		if f.Gold >= d.Fee {
			add("glint:hire", fmt.Sprintf(d.Hire, d.Fee))
		}
		return true
	}
	s := d.Steps[n-1]
	c.Clue, c.Question = s.Line, s.Task
	if f.Marks["retry:"+site] > 0 {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("glint:%d:%d", n, i), label)
	}
	return true
}

func (f *fieldSession) cloakReply(site, verb string) {
	n := f.cloakStage(site)
	if n < 0 || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	d := &f.secondToll.cargo.Glint
	f.detourHost = ""
	if n == 0 {
		ink, grind := f.cloakInk()
		r := f.inkLesson.ink
		switch {
		case verb == "glint:ink" && ink:
			f.take(r.Output, 1)
		case verb == "glint:grind" && grind:
			for id, amount := range r.Needs {
				f.take(id, amount)
			}
			f.practice(r.Profession, 2)
			f.craftEvent(r.Profession)
		case verb == "glint:hire" && f.Gold >= d.Fee:
			f.Gold -= d.Fee
		default:
			return
		}
		f.Progress.Message = d.Shine
	} else {
		s := d.Steps[n-1]
		if verb != fmt.Sprintf("glint:%d:%d", n, s.Correct) {
			if verb == fmt.Sprintf("glint:%d:%d", n, 1-s.Correct) {
				f.questItem("retry:"+site, 1)
				f.Progress.Message = s.Retry
			}
			return
		}
		delete(f.Marks, "retry:"+site)
		f.Progress.Message = d.Found
		if n == len(d.Steps) {
			f.Progress.Message = d.Quest.ReturnNote
		}
	}
	f.questItem(d.Quest.Event, 1)
}

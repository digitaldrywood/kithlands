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
	seatPrefix = "toll_pier_seat_"
	seatPlan   = "cart:route"
	seatFirst  = "cart:first"
	seatLast   = "cart:last"
	seatRetry  = "cart:retry"
)

type workersCart struct {
	Quest                                       questDef
	Lead, Yard, Back, Leave, Blocked, LevelGate string
	Landing                                     point
	Listen, Task, Record, Retry                 string
	Controls                                    []string
	Choice                                      riverStep
	Stops                                       []struct {
		Sign, Confirm                 riverStep
		Pieces                        []string
		Correct                       int
		Ready, Coda, News, Other, Out string
		Landing                       point
	}
}

func (f *fieldSession) initSeat(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_cart_seat.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.seat
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 5, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"cart_seat", b})
}

func (f *fieldSession) checkSeat() error {
	d := &f.secondToll.pier.seat
	q := d.Quest
	seen := map[string]bool{}
	landing := func(id string, target point) bool {
		s := f.place(id)
		if seen[id] {
			return false
		}
		seen[id] = true
		return strings.HasPrefix(id, seatPrefix) && s.Kind == "toll" && s.dist(target) <= interactionReach && f.mesh.clear(s.point, target)
	}
	valid := func(s riverStep, n int) bool {
		return s.Line != "" && s.Task != "" && len(s.Choices) == n && !slices.Contains(s.Choices, "")
	}
	if q.ID != "cart_seat" || q.Level != 3 || q.XP <= 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || !landing(d.Yard, d.Landing) || len(d.Stops) != 2 || len(d.Controls) != 3 || slices.Contains(d.Controls, "") || !valid(d.Choice, 2) || strings.Count(d.Record, "%s") != 2 || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Lead, d.Back, d.Leave, d.Blocked, d.LevelGate, d.Listen, d.Task, d.Retry}, "") {
		return fmt.Errorf("incomplete workers’ cart")
	}
	for _, s := range d.Stops {
		if !landing(s.Sign.Site, s.Landing) || !valid(s.Sign, 1) || !valid(s.Confirm, 2) || len(s.Pieces) != 3 || slices.Contains(s.Pieces, "") || s.Correct < 0 || s.Correct >= len(s.Pieces) || slices.Contains([]string{s.Ready, s.Coda, s.News, s.Other, s.Out}, "") {
			return fmt.Errorf("invalid cart stop %s", s.Sign.Site)
		}
	}
	return nil
}

func (f *fieldSession) seatIndex() int { return min(1, max(0, f.Marks[seatPlan]-1)) }

func (f *fieldSession) seatStep(n int) riverStep {
	d := &f.secondToll.pier.seat
	switch n {
	case 0, 1:
		return d.Stops[n].Sign
	case 2:
		return riverStep{Site: d.Yard, Task: d.Task, Line: d.Listen, Choices: d.Controls}
	case 3:
		s := d.Choice
		s.Site = d.Yard
		return s
	default:
		s := d.Stops[f.seatIndex()].Confirm
		s.Site = d.Yard
		return s
	}
}

func (f *fieldSession) appendSeat(book []questDef) []questDef {
	d := &f.secondToll.pier.seat
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("testimony_mouth") || !f.completedOrigin("vara") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		s := d.Stops[f.seatIndex()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, s.Ready, s.Coda
	} else {
		s := f.seatStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) seatVerb(n, i int) string {
	return fmt.Sprintf("strip:%d:%d:%d:%d:%d", n, f.Marks[seatFirst], f.Marks[seatLast], f.Marks[seatPlan], i)
}

func (f *fieldSession) seatCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.seat
	q := d.Quest
	c.Quest = q.Name
	n := f.progress(q)
	switch {
	case f.done(q.ID):
		s := d.Stops[f.seatIndex()]
		c.Clue = s.Coda
		_, escorting := f.patientEscort()
		switch {
		case site != d.Yard && site != s.Sign.Site:
			c.Clue = s.Other
		case f.activeLevel() < q.Level:
			c.Question = d.LevelGate
		case escorting || f.Marks[cargoDefense] > 0 || f.Rescue.Active:
			c.Question = d.Blocked
		case site == d.Yard:
			add("out", s.Out)
		default:
			add("back", d.Back)
		}
	case f.Marks["accepted:"+q.ID] == 0:
		if !f.done("testimony_mouth") {
			return nil
		}
		c.Clue = d.Lead
	case n >= q.Goal:
		c.Clue = q.ReturnNote
	default:
		s := f.seatStep(n)
		c.Question = s.Task
		if site == s.Site {
			c.Clue = s.Line
			if n == 2 {
				c.Question = fmt.Sprintf(d.Record, d.Stops[0].Pieces[f.Marks[seatFirst]%3], d.Stops[1].Pieces[f.Marks[seatLast]%3])
				if f.Marks[seatRetry] > 0 {
					c.Clue = d.Retry
				}
			}
			for i, label := range s.Choices {
				add(f.seatVerb(n, i), label)
			}
		}
	}
	if len(c.Replies) == 0 || f.done(q.ID) {
		add("leave", d.Leave)
	}
	return c
}

func (f *fieldSession) seatReply(verb string) {
	d := &f.secondToll.pier.seat
	q := d.Quest
	if verb == "leave" {
		f.detourHost = ""
		return
	}
	if !f.near(f.place(f.detourHost)) || f.inBattle() || f.departed() {
		return
	}
	if verb == "out" || verb == "back" {
		s := d.Stops[f.seatIndex()]
		to := d.Landing
		if verb == "out" {
			to = s.Landing
		}
		f.resetActions()
		f.warpInFormation(to)
		f.Progress.Message = s.Coda
		return
	}
	n := f.progress(q)
	f.dirty = true
	switch n {
	case 2:
		delete(f.Marks, seatRetry)
		for i, key := range []string{seatFirst, seatLast} {
			if verb == f.seatVerb(n, i) {
				f.Marks[key] = (f.Marks[key] + 1) % 3
				return
			}
		}
		if f.Marks[seatFirst] != d.Stops[0].Correct || f.Marks[seatLast] != d.Stops[1].Correct {
			f.Marks[seatRetry] = 1
			return
		}
	case 3:
		if verb == f.seatVerb(n, 0) {
			f.Marks[seatPlan] = 1
		} else {
			f.Marks[seatPlan] = 2
		}
	case 4:
		if verb == f.seatVerb(n, 1) {
			delete(f.Marks, seatPlan)
			f.Marks[q.Event]--
			return
		}
	}
	f.questItem(q.Event, 1)
	if n+1 == q.Goal {
		f.Progress.Message = q.ReturnNote
	}
	if n < 2 || n+1 == q.Goal {
		f.detourHost = ""
	}
}

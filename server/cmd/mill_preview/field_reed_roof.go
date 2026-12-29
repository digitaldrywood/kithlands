package main

import (
	"fmt"
	"strings"
)

const (
	roofQuest = "winter_rush_roof"
	roofSide  = "rush:roof"
)

type reedRoof struct {
	Quest                           questDef
	Inspect, Cord, West, East, Hang riverStep
	Cuts                            [2]riverStep
	First, Wrong                    [2]string
	Weave                           string
	Outcomes                        [2]struct{ Item, Ready, Benefit string }
}

func (r *reedRoof) check(f *fieldSession) error {
	q := r.Quest
	if q.ID != roofQuest || q.Name == "" || q.Description == "" || q.Level != 9 || q.XP != 0 || q.Gold != 0 || q.Benefit == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || r.Weave == "" || r.Inspect.Site != r.Hang.Site {
		return fmt.Errorf("invalid hospice roof")
	}
	for i, s := range []riverStep{r.Inspect, r.Cuts[0], r.Cuts[1], r.Cord, r.West, r.East, r.Hang} {
		if !strings.HasPrefix(s.Site, rushPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != min(i+1, 2) || s.Correct < 0 || s.Correct >= len(s.Choices) || i > 0 && i < 6 && s.Retry == "" {
			return fmt.Errorf("invalid roof station %s", s.Site)
		}
	}
	for i, s := range []riverStep{r.West, r.East} {
		a := f.place(s.Site)
		o := r.Outcomes[i]
		if a.BenchAfter != q.ID || a.workshopKind() != [2]string{"craft", "cook"}[i] || f.material(o.Item).ID == "" || o.Ready == "" || o.Benefit == "" || r.First[i] == "" || r.Wrong[i] == "" {
			return fmt.Errorf("invalid shelter %s", s.Site)
		}
	}
	return nil
}

func (f *fieldSession) shelteredBench(id string) bool {
	r := &f.secondToll.reeds.Roof
	return f.Marks[roofSide] == 1 && id == r.West.Site || f.Marks[roofSide] == 2 && id == r.East.Site
}

func (r *reedRoof) step(n, net int) riverStep {
	switch n {
	case 0:
		return r.Inspect
	case 1:
		return r.Cuts[net]
	case 2:
		return r.Cord
	case 3, 4:
		s := r.East
		if n == 3 && net == 1 || n == 4 && net == 0 {
			s = r.West
		}
		if n == 3 {
			s.Task = r.First[net]
		}
		return s
	default:
		return r.Hang
	}
}

func (f *fieldSession) roofBook(book []questDef) []questDef {
	r := &f.secondToll.reeds.Roof
	q := r.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
		o := r.Outcomes[f.shoalIndex(roofSide)]
		q.To, q.Objective, q.ReadyLine, q.Benefit = q.NPC, q.ReturnNote, o.Ready, o.Benefit
	} else {
		s := r.step(n, f.shoalIndex(rushNet))
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) roofCard(site string, c *councilCard, add func(string, string)) bool {
	if f.Marks["accepted:"+roofQuest] == 0 || f.done(roofQuest) {
		return false
	}
	r := &f.secondToll.reeds.Roof
	n := f.progress(r.Quest)
	net := f.shoalIndex(rushNet)
	s := r.step(n, net)
	if n == 3 && site != s.Site && (site == r.West.Site || site == r.East.Site) {
		c.Quest, c.Question, c.Clue = r.Quest.Name, s.Task, r.Wrong[net]
		return true
	}
	if n >= r.Quest.Goal || site != s.Site {
		return false
	}
	c.Quest, c.Question, c.Clue = r.Quest.Name, s.Task, s.Line
	if f.Marks["retry:"+roofQuest] == n+1 {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		add(fmt.Sprintf("roof:%d:%d", n, k), label)
	}
	if n == 1 && f.hasProfession("Weaving") {
		c.Clue += " " + r.Weave
	}
	return true
}

func (f *fieldSession) roofReply(site, verb string) {
	r := &f.secondToll.reeds.Roof
	q := r.Quest
	n := f.progress(q)
	net := f.shoalIndex(rushNet)
	s := r.step(n, net)
	if site != s.Site || n >= q.Goal {
		return
	}
	advance := 1
	switch {
	case n == q.Goal-1:
		side := 1
		if strings.HasSuffix(verb, ":1") {
			side = 2
		}
		f.Marks[roofSide] = side
	case verb != fmt.Sprintf("roof:%d:%d", n, s.Correct):
		f.Marks["retry:"+roofQuest] = n + 1
		f.Progress.Message = s.Retry
		f.dirty = true
		return
	case n == 1 && f.hasProfession("Weaving"):
		advance = 2
	}
	delete(f.Marks, "retry:"+roofQuest)
	f.questItem(q.Event, advance)
	f.Progress.Message = q.ReturnNote
	if n+advance < q.Goal {
		f.Progress.Message = r.step(n+advance, net).Task
	}
}

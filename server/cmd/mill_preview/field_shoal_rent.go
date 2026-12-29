package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	rentCase    = "shoal_rent"
	rentHearing = "shoal_redress"
	rentRoute   = "rent:route"
	rentEnding  = "rent:ending"
	rentVersion = "rent:revision"
)

type shaleRent struct {
	Cases                                       []questDef
	Guard, Lead                                 string
	Witness, Proof, Pledges, Forgery            []jobPrompt
	Roll, Appeal, Change, Counter, Bind, Decide jobPrompt
	Theory, Endings, Rides                      []string
	Blocked, Leave, Iron, Filings, Work, Need   string
	Yield                                       int
}

func (f *fieldSession) initShaleRent(dir string) error {
	var data struct{ Rent shaleRent }
	if err := f.loadLocalJobs(dir, "shoal_rent", "shalerent", &data); err != nil {
		return err
	}
	d := &data.Rent
	if len(d.Cases) != 2 || d.Cases[0].ID != rentCase || d.Cases[1].ID != rentHearing || d.Yield != 2 || slices.Contains([]string{d.Guard, d.Lead, d.Blocked, d.Leave, d.Work, d.Need}, "") {
		return fmt.Errorf("incomplete Shale Bank case")
	}
	for _, text := range [][]string{d.Theory, d.Endings, d.Rides, d.Appeal.Choices, d.Change.Choices, d.Decide.Choices} {
		if len(text) != 2 || slices.Contains(text, "") {
			return fmt.Errorf("missing Shale Bank alternatives")
		}
	}
	for i := range d.Cases {
		q := &d.Cases[i]
		if q.Level != 16 || q.XP <= 0 || q.Gold <= 0 || slices.Contains([]string{q.NPC, q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit}, "") {
			return fmt.Errorf("incomplete case %s", q.ID)
		}
		q.After, q.Event, q.Goal = []string{"shoal_shelter", rentCase}[i], "tidal:"+q.ID, 3+i
	}
	f.secondToll.shoals.rent = d
	return nil
}

func (f *fieldSession) checkShaleRent() error {
	d := f.secondToll.shoals.rent
	host := f.place(d.Cases[0].NPC)
	if host.Kind != "npc" || host.ID != d.Cases[1].NPC || f.shoalIsland(host.point) != 2 || f.material(d.Iron).ID == "" || f.material(d.Filings).ID == "" || d.Iron == d.Filings {
		return fmt.Errorf("missing Shale Bank clerk or supplies")
	}
	steps := []jobPrompt{d.Roll, d.Appeal, d.Change, d.Counter, d.Bind, d.Decide}
	for _, pair := range [][]jobPrompt{d.Witness, d.Proof, d.Pledges, d.Forgery} {
		if len(pair) != 2 {
			return fmt.Errorf("missing rent evidence")
		}
		steps = append(steps, pair...)
	}
	for _, s := range steps {
		site := f.place(s.Site)
		if !s.valid() || s.Task == "" || len(s.Choices) > 2 || slices.Contains(s.Choices, "") || !strings.HasPrefix(s.Site, shoalPrefix) || site.Kind != "toll" || f.shoalIsland(site.point) != 2 {
			return fmt.Errorf("bad rent station %s", s.Site)
		}
	}
	for _, p := range f.world.Patrols {
		if p.ID == d.Guard && p.Level == d.Cases[1].Level && p.dist(f.place(d.Counter.Site).point) < 5 {
			return nil
		}
	}
	return fmt.Errorf("missing collector on tally punt")
}

func (f *fieldSession) rentStep(q questDef, n int) jobPrompt {
	d := f.secondToll.shoals.rent
	proof := f.shoalIndex(shoalEvidence)
	if q.ID == rentCase {
		switch n {
		case 0:
			return d.Witness[f.shoalIndex(shoalFreight)]
		case 1:
			return d.Roll
		default:
			return d.Proof[proof]
		}
	}
	switch n {
	case 0:
		return d.Appeal
	case 3:
		return d.Decide
	}
	if f.Marks[rentRoute] == 2 {
		if n == 1 {
			return d.Counter
		}
		return d.Bind
	}
	if proof == 1 {
		return d.Forgery[n-1]
	}
	return d.Pledges[n-1]
}

func (f *fieldSession) rentBook(book []questDef) []questDef {
	d := f.secondToll.shoals.rent
	if d == nil {
		return book
	}
	for _, q := range d.Cases {
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if q.ID == rentHearing {
			q.Description += " " + d.Theory[f.shoalIndex(shoalEvidence)] + " " + d.Appeal.Hint
		}
		if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == rentHearing {
				q.Coda = d.Endings[f.shoalIndex(rentEnding)]
				q.ReadyLine += " " + q.Coda
			}
		} else {
			s := f.rentStep(q, n)
			q.To, q.Objective = s.Site, s.Task
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) rentKill(id string) {
	d := f.secondToll.shoals.rent
	if d != nil && id == d.Guard && f.Marks["accepted:"+rentHearing] > 0 && !f.done(rentHearing) && f.Marks["cleared:"+id] == 0 {
		f.questItem("cleared:"+id, 1)
	}
}

func (f *fieldSession) rentStation(site string) (questDef, jobPrompt, int) {
	d := f.secondToll.shoals.rent
	for _, q := range d.Cases {
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
			continue
		}
		n := f.progress(q)
		if n >= q.Goal {
			continue
		}
		if q.ID == rentHearing && n > 0 && n < 3 && site == d.Change.Site {
			return q, d.Change, n
		}
		if s := f.rentStep(q, n); s.Site == site {
			return q, s, n
		}
	}
	return questDef{}, jobPrompt{}, 0
}

func (f *fieldSession) rentCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.secondToll.shoals.rent
	if d == nil {
		return false
	}
	offer := func(verb, label string) { add(fmt.Sprintf("rent:%d:%s", f.Marks[rentVersion], verb), label) }
	if f.done(rentHearing) {
		switch f.Marks[rentEnding] {
		case 1:
			for i, w := range d.Witness {
				if w.Site == site {
					c.Clue = d.Endings[0]
					offer("ride", d.Rides[i])
					return true
				}
			}
		case 2:
			if site == d.Bind.Site {
				c.Clue = d.Endings[1]
				if f.count(d.Iron) > f.ingredientClaims().needed(d.Iron) {
					offer("file", d.Work)
				} else {
					c.Clue = d.Need
				}
				offer("leave", d.Leave)
				return true
			}
		}
		return false
	}
	q, s, n := f.rentStation(site)
	if q.ID == "" {
		return false
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if site == d.Counter.Site && f.Marks["cleared:"+d.Guard] == 0 {
		c.Clue = d.Blocked
		offer("leave", d.Leave)
		return true
	}
	if q.ID == rentHearing && n == 0 {
		c.Clue += " " + d.Theory[f.shoalIndex(shoalEvidence)]
	}
	for i, label := range s.Choices {
		if q.ID == rentHearing && n == 3 && f.Marks[rentRoute] != 2 && i != f.shoalIndex(shoalEvidence) {
			continue
		}
		offer(fmt.Sprint(i), label)
	}
	return true
}

func (f *fieldSession) rentReply(site, verb string) {
	d := f.secondToll.shoals.rent
	action, ok := strings.CutPrefix(verb, fmt.Sprintf("rent:%d:", f.Marks[rentVersion]))
	if !ok || action == "leave" || d == nil {
		return
	}
	f.questItem(rentVersion, 1)
	if f.done(rentHearing) {
		switch {
		case action == "ride" && f.Marks[rentEnding] == 1:
			for i, w := range d.Witness {
				if site == w.Site {
					target := f.place(d.Witness[1-i].Site)
					f.warpInFormation(target.point)
					f.Progress.Message = target.Name
				}
			}
		case action == "file" && f.Marks[rentEnding] == 2 && site == d.Bind.Site:
			if f.count(d.Iron) > f.ingredientClaims().needed(d.Iron) && f.take(d.Iron, 1) {
				f.give(d.Filings, d.Yield)
				f.Progress.Message = d.Work
			}
		}
		return
	}
	q, s, n := f.rentStation(site)
	if q.ID == "" {
		return
	}
	k := 0
	if action == "1" {
		k = 1
	}
	switch {
	case q.ID == rentHearing && n == 0:
		f.Marks[rentRoute] = k + 1
	case q.ID == rentHearing && n == 3:
		f.Marks[rentEnding] = k + 1
	case q.ID == rentHearing && site == d.Change.Site:
		if k == 1 {
			route := f.Marks[rentRoute]
			f.Marks[fmt.Sprintf("rent:step:%d", route)] = n
			f.Marks[rentRoute] = 3 - route
			n = max(1, f.Marks[fmt.Sprintf("rent:step:%d", 3-route)])
			f.Marks[q.Event] = n
		}
		f.Progress.Message = f.rentStep(q, n).Task
		return
	case k != s.Correct:
		f.Progress.Message = s.Hint
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.rentStep(q, n+1).Task
	}
}

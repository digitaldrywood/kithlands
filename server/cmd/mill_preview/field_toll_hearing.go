package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type tollHearing struct {
	Noon                                                          noonBoat
	Petitions                                                     []riverJob
	Residents                                                     []string
	Appeal                                                        string
	routes                                                        [2][]riverJob
	Jobs                                                          []riverJob
	After, Slot                                                   string
	Bonus, Discount                                               int
	Home, Away                                                    point
	Sealed, Opened, Waiting, Regroup, Out, Back, Farewell, Follow string
	Statement, Posted                                             []string
}

type riverJob struct {
	Quest questDef
	Steps []riverStep
}

type riverStep struct {
	ReadOnly                bool `json:"readOnly,omitempty"`
	Site, Task, Line, Retry string
	Choices                 []string
	Correct                 int
}

func (s riverStep) offer(c *councilCard, add func(string, string), id, label string) {
	before := len(c.Replies)
	add(id, label)
	if s.ReadOnly && len(c.Replies) > before {
		c.Replies[before].readOnly = true
	}
}

func (f *fieldSession) initTollHearing(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_toll_hearing.json"))
	if err != nil {
		return err
	}
	h := &f.secondToll.hearing
	if err = json.Unmarshal(b, h); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"toll_hearing", b}); err != nil {
		return err
	}
	if len(h.Jobs) != 5 || h.After != f.secondToll.Quests[tollClaim].ID || h.Slot == "" || h.Bonus < 1 || h.Discount < 1 || len(h.Statement) != 2 || len(h.Posted) != 2 || h.Follow == "" || h.Waiting == "" || h.Regroup == "" || h.Out == "" || h.Back == "" || h.Opened == "" || h.Sealed == "" {
		return fmt.Errorf("incomplete river court")
	}
	prev := h.After
	seen := map[string]bool{}
	for i, n := range []int{2, 2, 2, 3, 1} {
		j := &h.Jobs[i]
		q := &j.Quest
		if len(j.Steps) != n || q.ID == "" || seen[q.ID] || q.Name == "" || q.NPC == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Gold < 1 || q.XP < 1 || q.Level < 4 || q.Level > 6 || (q.Quality > 0) != (i == 4) {
			return fmt.Errorf("invalid river court job %q", q.ID)
		}
		seen[q.ID] = true
		q.Goal, q.Event, q.After = n, "hearing:"+q.ID, prev
		prev = q.ID
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, "toll_case_") || seen[s.Site] || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || ((i == 1 || i == 4) && len(s.Choices) != 2) {
				return fmt.Errorf("invalid river court step %q", s.Site)
			}
			seen[s.Site] = true
		}
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
	}
	if len(h.Petitions) != 2 || len(h.Residents) != 2 || h.Appeal == "" {
		return fmt.Errorf("missing river petitions")
	}
	for i := range h.Petitions {
		job := &h.Petitions[i]
		q := &job.Quest
		if q.ID != "river_vote" || q.Name == "" || q.NPC == "" || q.Description == "" || q.Level != 7 || q.Gold < 1 || q.XP < 1 || q.Coda == "" || q.ReadyLine == "" || q.ReturnNote == "" || len(job.Steps) != 3 || h.Residents[i] == "" {
			return fmt.Errorf("invalid petition for ruling %d", i+1)
		}
		for _, s := range job.Steps {
			if s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 1 && s.Retry == "" {
				return fmt.Errorf("incomplete vote at %q", s.Site)
			}
		}
		q.After, q.Goal, q.Event = prev, len(job.Steps), "hearing:"+q.ID
		q.To, q.Objective = job.Steps[0].Site, job.Steps[0].Task
		h.routes[i] = append(slices.Clip(h.Jobs), *job)
	}
	return f.initNoon(dir)
}

func (f *fieldSession) checkHearing() error {
	if err := f.checkSurveyLift(); err != nil {
		return err
	}
	h := &f.secondToll.hearing
	for _, j := range append(slices.Clip(h.Jobs), h.Petitions...) {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing reeve %q", j.Quest.ID)
		}
		for _, s := range j.Steps {
			if f.place(s.Site).Kind != "toll" {
				return fmt.Errorf("missing case site %q", s.Site)
			}
		}
	}
	if !f.mesh.clear(f.place("toll_case_rope").point, f.place("toll_case_oath").point) || !f.mesh.clear(h.Home, f.place("toll_case_hearing").point) || !f.mesh.clear(h.Away, f.place("toll_case_landing").point) {
		return fmt.Errorf("blocked court crossing")
	}
	return f.checkNoon()
}

func (f *fieldSession) paidRuling() int {
	if n := f.Marks["toll:ruling"]; n >= 1 && n <= 2 && f.done("toll_verdict") {
		return n
	}
	return 0
}

func (f *fieldSession) riverCases() []riverJob {
	h := &f.secondToll.hearing
	if r := f.paidRuling(); r > 0 {
		return h.routes[r-1]
	}
	return h.Jobs
}

func (f *fieldSession) appendHearing(book []questDef) []questDef {
	h := &f.secondToll.hearing
	if !f.tollAvailable() || !f.done(h.After) {
		return book
	}
	for _, j := range f.riverCases() {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		n := f.progress(q)
		if n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			q.To, q.Objective = j.Steps[n].Site, j.Steps[n].Task
		}
		switch q.ID {
		case "toll_purses":
			if f.Marks["toll:cut"] > 0 {
				q.Benefit = h.Opened
			} else if n >= q.Goal {
				q.Gold += h.Bonus
				q.Benefit = h.Sealed
			}
		case "toll_testimony":
			who := h.Sealed
			if f.Marks["toll:cut"] > 0 {
				who = h.Opened
			}
			q.Description = who + " " + q.Description
			if n == 1 && f.anchor().dist(f.witnessPosition()) > 4 && f.witnessPosition().dist(f.place(j.Steps[1].Site).point) > .5 {
				q.Objective = h.Regroup
				if p := f.witnessPosition(); p.dist(f.place(j.Steps[0].Site).point) < p.dist(f.place(j.Steps[1].Site).point) {
					q.To = j.Steps[0].Site
				}
			}
		case "toll_accounts":
			q.Coda += " " + h.Noon.Lead
		case "toll_verdict":
			if r := f.Marks["toll:ruling"]; r >= 1 && r <= 2 {
				q.Benefit = h.Posted[r-1]
				q.Coda = q.Benefit + " " + h.Appeal
			}
		}
		book = append(book, q)
	}
	return f.appendNoon(book)
}

func (f *fieldSession) hearingStepAt(id string) (questDef, riverStep) {
	for _, j := range f.riverCases() {
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n >= 0 && n < q.Goal && j.Steps[n].Site == id {
			return q, j.Steps[n]
		}
		break
	}
	return questDef{}, riverStep{}
}

func (f *fieldSession) tollHearingCard(site fieldSite) *councilCard {
	h := &f.secondToll.hearing
	c := &councilCard{Name: site.Name, HeroID: f.Lineup[f.Leader], Replies: []answer{}}
	add := func(id, label string) {
		c.Replies = append(c.Replies, answer{ID: "toll:" + site.ID + ":" + id, Label: label})
	}
	if r := f.paidRuling(); r > 0 && (site.ID == "toll_case_hearing" || site.ID == "toll_case_landing") {
		c.Clue, c.Question = h.Posted[r-1], h.Farewell
		if r == 2 {
			if site.ID == "toll_case_hearing" {
				add("out", h.Out)
			} else {
				add("back", h.Back)
			}
		}
		return c
	}
	q, s := f.hearingStepAt(site.ID)
	if (q.ID == "" || strings.HasPrefix(f.Pinned, "noon_")) && f.noonCard(site.ID, c, add) {
		return c
	}
	if r := f.paidRuling(); r > 0 && site.ID == "toll_case_elka" && f.done("river_vote") {
		c.Quest = h.Petitions[r-1].Quest.Name
		c.Clue, c.Question = h.Residents[r-1], h.Petitions[r-1].Quest.Coda
		return c
	}
	if q.ID == "" {
		return nil
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if f.Marks["retry:"+q.ID+":"+site.ID] > 0 || q.ID != "river_vote" && f.Marks["retry:"+site.ID] > 0 {
		c.Question = s.Retry
	}
	if site.ID == "toll_case_oath" {
		if f.witnessPosition().dist(site.point) > .5 {
			c.Question = h.Waiting
			c.Clue = s.Task
			return c
		}
		c.Clue = h.Statement[min(1, max(0, f.Marks["toll:cut"]))]
	}
	for i, label := range s.Choices {
		if q.ID == "river_vote" {
			add(fmt.Sprintf("%s:%d:%d", q.ID, f.progress(q), i), label)
		} else {
			add(fmt.Sprint(i), label)
		}
	}
	return c
}

func (f *fieldSession) tollHearingReply(action string) {
	c := f.tollCard()
	if c == nil {
		return
	}
	idx := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if idx < 0 || f.noonReply(action, idx) {
		return
	}
	h := &f.secondToll.hearing
	site := f.detourHost
	if f.paidRuling() == 2 && (site == "toll_case_hearing" || site == "toll_case_landing") {
		f.detourHost = ""
		if site == "toll_case_hearing" {
			f.warpInFormation(h.Away)
		} else {
			f.warpInFormation(h.Home)
		}
		f.Progress.Message = c.Replies[idx].Label
		return
	}
	q, s := f.hearingStepAt(site)
	if q.ID == "" {
		return
	}
	if s.Retry != "" && idx != s.Correct {
		if f.Marks["retry:"+q.ID+":"+site] == 0 {
			f.questItem("retry:"+q.ID+":"+site, 1)
		}
		f.Progress.Message = s.Retry
		return
	}
	f.detourHost = ""
	switch site {
	case "toll_case_reeds", "toll_case_yard":
		if idx == 1 {
			f.questItem("toll:cut", 1)
		}
	case "toll_case_rope":
		f.questItem("toll:walking", 1)
	case "toll_case_oath":
		delete(f.Marks, "toll:walking")
	case "toll_case_hearing":
		f.questItem("toll:ruling", idx+1)
	}
	f.questItem(q.Event, 1)
	for _, next := range f.appendHearing(nil) {
		if next.ID == q.ID {
			f.Progress.Message = next.Objective
			break
		}
	}
}

func (f *fieldSession) witnessPosition() point {
	a, b := f.place("toll_case_rope").point, f.place("toll_case_oath").point
	return a.toward(b, float64(f.Marks["toll:stride"])/1000)
}

func (f *fieldSession) walkWitness(dt float64) {
	if !f.tollAvailable() || f.inBattle() || f.departed() || f.Progress.HP[f.Leader] <= 0 {
		return
	}
	a, b := f.witnessPosition(), f.place("toll_case_oath").point
	if a.dist(b) < .01 || a.dist(f.anchor()) > 4 || b.dist(f.anchor()) > a.dist(b)+1.9 {
		return
	}
	f.Marks["toll:stride"] += int(dt*2400 + .5)
	f.dirty = true
}

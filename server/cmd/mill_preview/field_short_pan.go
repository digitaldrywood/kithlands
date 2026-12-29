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
	panPrefix = "toll_pier_pan_"
	panTests  = "pan:tests"
	panRetry  = "pan:retry"
	panBias   = "pan:bias"
	panWeight = "pan:weight"
	panPlan   = "pan:plan"
)

type shortPan struct {
	Quest                                                questDef
	Lead, Leave, Log, Untested, Left, Right, Level, Tilt string
	Worker, Compare, Finding, Repair, Choice             riverStep
	SitesForWork                                         []string
	Plans                                                []struct {
		Action, Ready, Coda, News string
		Discount                  int
		Confirm                   riverStep
	}
}

func (f *fieldSession) initPan(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_short_pan.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.pan
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 6, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"short_pan", b})
}

func (f *fieldSession) checkPan() error {
	d := &f.secondToll.pier.pan
	q := d.Quest
	valid := func(s riverStep, n int) bool {
		return s.Line != "" && s.Task != "" && len(s.Choices) == n && !slices.Contains(s.Choices, "") && s.Correct >= 0 && s.Correct < n
	}
	if q.ID != "short_pan" || q.Level != 3 || q.XP <= 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || len(d.Plans) != 2 || len(d.SitesForWork) != 2 || d.Worker.Site == d.Compare.Site || !valid(d.Worker, 1) || !valid(d.Compare, 3) || !valid(d.Finding, 3) || !valid(d.Repair, 3) || !valid(d.Choice, 2) || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Lead, d.Leave, d.Untested, d.Left, d.Right, d.Level, d.Compare.Retry, d.Finding.Retry, d.Repair.Retry}, "") || strings.Count(d.Log, "%s") != 3 || strings.Count(d.Tilt, "%s") != 1 || strings.Count(d.Tilt, "%d") != 1 {
		return fmt.Errorf("incomplete short pan")
	}
	for _, s := range []string{d.Worker.Site, d.Compare.Site} {
		if !strings.HasPrefix(s, panPrefix) || f.place(s).Kind != "toll" {
			return fmt.Errorf("invalid freight scales %s", s)
		}
	}
	for i, p := range d.Plans {
		if !valid(p.Confirm, 2) || p.Action != []string{"upgrade", "socket"}[i] || p.Discount < 1 || slices.Contains([]string{p.Ready, p.Coda, p.News}, "") {
			return fmt.Errorf("invalid scale correction %d", i)
		}
	}
	for _, id := range d.SitesForWork {
		if !slices.Contains(f.economy.Artifice.Stations, f.place(id).Kind) {
			return fmt.Errorf("invalid scale workshop %s", id)
		}
	}
	return nil
}

func (f *fieldSession) panIndex() int { return min(1, max(0, f.Marks[panPlan]-1)) }

func (f *fieldSession) panCost(t treatment, action, station string) treatment {
	d := &f.secondToll.pier.pan
	if t.Gold <= 0 || station == "" || f.Marks[panPlan] == 0 || !f.done(d.Quest.ID) {
		return t
	}
	p := d.Plans[f.panIndex()]
	if action == p.Action {
		for _, id := range d.SitesForWork {
			s := f.place(id)
			if s.Kind == station && f.anchor().dist(s.point) <= 2.3 && f.mesh.clear(f.anchor(), s.point) {
				t.Gold = max(1, t.Gold-p.Discount)
				break
			}
		}
	}
	return t
}

func (f *fieldSession) panStep(n int) riverStep {
	d := &f.secondToll.pier.pan
	var s riverStep
	switch n {
	case 0:
		return d.Worker
	case 1:
		return d.Compare
	case 2:
		s = d.Finding
		s.Site = d.Compare.Site
	case 3:
		s = d.Repair
		s.Site = d.Compare.Site
	case 4:
		s = d.Choice
		s.Site = d.Worker.Site
	default:
		s = d.Plans[f.panIndex()].Confirm
		s.Site = d.Worker.Site
	}
	return s
}

func (f *fieldSession) appendPan(book []questDef) []questDef {
	d := &f.secondToll.pier.pan
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("assay_tin") || !f.completedOrigin("sol") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		p := d.Plans[f.panIndex()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, p.Ready, p.Coda
	} else {
		s := f.panStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) panOffset() int {
	if f.Marks[panBias] == 1 {
		return -2
	}
	return 2
}

func (f *fieldSession) panSide(delta int) string {
	if delta < 0 {
		return f.secondToll.pier.pan.Left
	}
	return f.secondToll.pier.pan.Right
}

func (f *fieldSession) panRead(n int) string {
	d := &f.secondToll.pier.pan
	bias := f.panOffset()
	if n == 3 {
		delta := bias + f.Marks[panWeight] - 3
		if delta == 0 {
			return d.Level
		}
		return fmt.Sprintf(d.Tilt, f.panSide(delta), max(delta, -delta))
	}
	loads, pans := d.Untested, d.Untested
	if f.Marks[panTests]&1 != 0 {
		loads = f.panSide(bias)
	}
	if f.Marks[panTests]&2 != 0 {
		pans = f.panSide(-bias)
	}
	return fmt.Sprintf(d.Log, f.panSide(bias), loads, pans)
}

func (f *fieldSession) panVerb(n, i int) string {
	return fmt.Sprintf("weigh:%d:%d:%d:%d:%d", n, f.Marks[panTests], f.Marks[panWeight], f.Marks[panPlan], i)
}

func (f *fieldSession) panCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.pan
	q := d.Quest
	c.Quest = q.Name
	n := f.progress(q)
	switch {
	case f.done(q.ID):
		c.Clue = d.Plans[f.panIndex()].Coda
	case f.Marks["accepted:"+q.ID] == 0:
		if !f.done("assay_tin") {
			return nil
		}
		c.Clue = d.Lead
	case n >= q.Goal:
		c.Clue = q.ReturnNote
	default:
		s := f.panStep(n)
		c.Question = s.Task
		if site == s.Site {
			c.Clue = s.Line
			if n >= 1 && n <= 3 {
				c.Question = f.panRead(n)
			}
			if f.Marks[panRetry] != 0 {
				c.Clue = s.Retry
			}
			for i, label := range s.Choices {
				if n == 3 && (i == 0 && f.Marks[panWeight] == 0 || i == 1 && f.Marks[panWeight] == 6) {
					continue
				}
				add(f.panVerb(n, i), label)
			}
		}
	}
	if len(c.Replies) == 0 {
		add("leave", d.Leave)
	}
	return c
}

func (f *fieldSession) panReply(verb string) {
	d := &f.secondToll.pier.pan
	q := d.Quest
	if verb == "leave" {
		f.detourHost = ""
		return
	}
	n := f.progress(q)
	s := f.panStep(n)
	if !f.near(f.place(s.Site)) || f.inBattle() || f.departed() {
		return
	}
	chosen := -1
	for i := range s.Choices {
		if verb == f.panVerb(n, i) {
			chosen = i
			break
		}
	}
	if chosen < 0 {
		return
	}
	f.dirty = true
	delete(f.Marks, panRetry)
	switch n {
	case 0:
		f.Marks[panBias] = 2
		if f.tavPlan() == standWatch {
			f.Marks[panBias] = 1
		}
		f.Marks[panWeight] = 3
	case 1:
		if chosen < 2 {
			f.Marks[panTests] |= 1 << chosen
			return
		}
		if f.Marks[panTests] != 3 {
			f.Marks[panRetry] = 1
			return
		}
	case 2:
		if chosen != s.Correct {
			f.Marks[panRetry] = 1
			return
		}
	case 3:
		if chosen < 2 {
			f.Marks[panWeight] += 2*chosen - 1
			return
		}
		if f.Marks[panWeight]+f.panOffset() != 3 {
			f.Marks[panRetry] = 1
			return
		}
	case 4:
		f.Marks[panPlan] = chosen + 1
	case 5:
		if chosen == 1 {
			delete(f.Marks, panPlan)
			f.Marks[q.Event]--
			return
		}
	}
	f.questItem(q.Event, 1)
	if n+1 == q.Goal {
		f.Progress.Message = q.ReturnNote
	}
	if n == 0 || n == 3 || n+1 == q.Goal {
		f.detourHost = ""
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	emberPrefix  = "toll_pier_ember_"
	emberPlanKey = "culvert:plan"
	emberLoad    = "culvert:load"
	emberVents   = "culvert:vents"
	emberRetry   = "culvert:cold"
)

type emberCulvert struct {
	Quest  questDef
	Source []struct {
		Offer  string
		Start  riverStep
		Target int
	}
	Draught, Decision riverStep
	Plans             []struct {
		Sign                       riverStep
		Ready, Coda, News, Service string
	}
	Menu                                                               []struct{ ID, Label string }
	Links                                                              []int
	Vents                                                              []string
	Lead, Waiting, Leave, Closed, Readout, Missing, Ring, Dry, Watered string
}

func (f *fieldSession) initCulvert(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_ember_culvert.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.culvert
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Event, d.Quest.Goal = "pier:"+d.Quest.ID, 4
	return f.mergeRealms(realmLayer{"ember_culvert", b})
}

func (f *fieldSession) checkCulvert() error {
	d := &f.secondToll.pier.culvert
	q := d.Quest
	if q.ID != "ember_culvert" || q.Level != 3 || q.XP <= 0 || q.Gold < 0 || f.place(q.NPC).Kind != "npc" || len(d.Source) != 3 || len(d.Plans) != 2 || len(d.Links) != 3 || len(d.Vents) != 3 || len(d.Draught.Choices) != 3 || len(d.Menu) != 2 || slices.Contains([]string{q.Name, q.Benefit, q.ReturnNote, d.Lead, d.Waiting, d.Leave, d.Closed, d.Readout, d.Missing, d.Ring, d.Dry, d.Watered}, "") {
		return fmt.Errorf("incomplete Blackpine stove")
	}
	steps := []riverStep{d.Draught, d.Decision}
	masks := []int{0}
	for i, n := range d.Links {
		if n < 1 || n > 7 || d.Vents[i] == "" || slices.Contains(masks, n) {
			return fmt.Errorf("bad Blackpine vent %d", i)
		}
		for _, v := range masks {
			masks = append(masks, v^n)
		}
	}
	for _, r := range d.Source {
		if r.Offer == "" || r.Start.Retry == "" || r.Start.Correct < 0 || r.Start.Correct >= len(r.Start.Choices) || r.Target < 1 || !slices.Contains(masks, r.Target) || slices.Contains(d.Links, r.Target) {
			return fmt.Errorf("bad ember load %d", r.Target)
		}
		steps = append(steps, r.Start)
	}
	for _, p := range d.Plans {
		if p.Sign.Site != d.Decision.Site || slices.Contains([]string{p.Coda, p.Service, p.News, p.Ready}, "") {
			return fmt.Errorf("incomplete stove plan")
		}
		steps = append(steps, p.Sign)
	}
	for _, s := range steps {
		if !strings.HasPrefix(s.Site, emberPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != 2 && s.Site != d.Draught.Site || slices.Contains(s.Choices, "") {
			return fmt.Errorf("incomplete stove prompt %s", s.Site)
		}
	}
	for _, item := range d.Menu {
		if item.Label == "" || !slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
			return item.ID == r.ID && r.Station == "cook" && r.Profession == "Cooking" && r.Level == 1
		}) {
			return fmt.Errorf("invalid Blackpine recipe %q", item.ID)
		}
	}
	return nil
}

func (f *fieldSession) emberSource() int {
	if n := f.Marks[emberLoad]; n > 0 && n <= 3 {
		return n - 1
	}
	marks := f.Marks
	if prior, ok := f.PriorStories["rook"]; ok && f.Chapters["rook"] < len(f.story("rook").Steps) {
		marks = prior
	}
	return min(2, max(0, marks["vow:rook"]))
}

func (f *fieldSession) emberPlan() int { return min(1, max(0, f.Marks[emberPlanKey]-1)) }

func (d *emberCulvert) openVents(mask int) string {
	open := []string{}
	for i, v := range d.Vents {
		if mask&(1<<i) != 0 {
			open = append(open, v)
		}
	}
	if len(open) == 0 {
		return d.Closed
	}
	return strings.Join(open, ", ")
}

func (f *fieldSession) emberStep(n int) riverStep {
	d := &f.secondToll.pier.culvert
	switch n {
	case 0:
		return d.Source[f.emberSource()].Start
	case 1:
		s := d.Draught
		s.Line = fmt.Sprintf(s.Line, d.openVents(d.Source[f.emberSource()].Target))
		return s
	case 2:
		return d.Decision
	default:
		return d.Plans[f.emberPlan()].Sign
	}
}

func (f *fieldSession) appendCulvert(book []questDef) []questDef {
	d := &f.secondToll.pier.culvert
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("nursery_wall") || !f.completedOrigin("rook") || f.activeLevel() < q.Level) {
		return book
	}
	q.Description = d.Source[f.emberSource()].Offer
	if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
		p := d.Plans[f.emberPlan()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, p.Ready, p.Coda
	} else {
		s := f.emberStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) emberVerb(n, i int) string {
	return fmt.Sprintf("ember:%d:%d:%d:%d:%d", n, f.emberSource(), f.Marks[emberVents], f.Marks[emberPlanKey], i)
}

func (f *fieldSession) culvertCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.culvert
	q := d.Quest
	n := f.progress(q)
	c.Quest = q.Name
	switch {
	case f.done(q.ID):
		plan := d.Plans[f.emberPlan()]
		c.Clue = plan.Coda
		if site == d.Decision.Site {
			c.Question = plan.Service
			if f.emberPlan() == 0 {
				for _, item := range d.Menu {
					add("cook:"+item.ID, item.Label)
				}
			} else {
				add("water", d.Ring)
			}
			return c
		}
	case f.Marks["accepted:"+q.ID] == 0:
		c.Clue = d.Waiting
		if f.done("nursery_wall") {
			c.Clue = d.Lead
		}
	case n >= q.Goal:
		c.Clue = q.ReturnNote
	default:
		s := f.emberStep(n)
		c.Question = s.Task
		if site == s.Site {
			c.Clue = s.Line
			if n == 1 {
				c.Question = fmt.Sprintf(d.Readout, d.openVents(f.Marks[emberVents]))
			}
			if n == 0 && f.Marks[emberRetry] > 0 {
				c.Question = s.Retry
			}
			for i, v := range s.Choices {
				add(f.emberVerb(n, i), v)
			}
			return c
		}
	}
	add("leave", d.Leave)
	return c
}

func (f *fieldSession) emberService(verb string) {
	d := &f.secondToll.pier.culvert
	if verb == "water" {
		count := 0
		for _, plot := range slices.Sorted(maps.Keys(f.economy.Plots)) {
			b := f.Beds[plot]
			if b.ID != "" && b.Due > f.Elapsed && !b.Watered && !b.Fed {
				f.tend(plot)
				count++
			}
		}
		f.Progress.Message = d.Dry
		if count > 0 {
			f.Progress.Message = fmt.Sprintf(d.Watered, count)
		}
	} else {
		for _, r := range f.economy.Recipes {
			if verb == "cook:"+r.ID {
				if f.canMake(r, "cook") {
					f.craftRecipe(r, false)
				} else {
					f.Progress.Message = d.Missing
				}
				return
			}
		}
	}
}

func (f *fieldSession) culvertReply(verb string) {
	d := &f.secondToll.pier.culvert
	q := d.Quest
	if verb == "leave" {
		f.detourHost = ""
		return
	}
	if f.done(q.ID) {
		f.detourHost = ""
		f.emberService(verb)
		return
	}
	n := f.progress(q)
	s := f.emberStep(n)
	for i := range s.Choices {
		if verb != f.emberVerb(n, i) {
			continue
		}
		f.dirty = true
		switch n {
		case 0:
			f.Marks[emberLoad] = f.emberSource() + 1
			if i != s.Correct {
				f.Marks[emberRetry] = 1
				f.Progress.Message = s.Retry
				return
			}
			delete(f.Marks, emberRetry)
		case 1:
			f.Marks[emberVents] ^= d.Links[i]
			if f.Marks[emberVents] != d.Source[f.emberSource()].Target {
				f.Progress.Message = fmt.Sprintf(d.Readout, d.openVents(f.Marks[emberVents]))
				return
			}
		case 2:
			f.Marks[emberPlanKey] = i + 1
		case 3:
			if i == 1 {
				delete(f.Marks, emberPlanKey)
				f.Marks[q.Event]--
				f.Progress.Message = d.Decision.Task
				return
			}
		}
		f.questItem(q.Event, 1)
		if n+1 == q.Goal {
			f.Progress.Message = q.ReturnNote
		} else {
			next := f.emberStep(n + 1)
			f.Progress.Message = next.Task
			if next.Site == s.Site {
				return
			}
		}
		f.detourHost = ""
		return
	}
}

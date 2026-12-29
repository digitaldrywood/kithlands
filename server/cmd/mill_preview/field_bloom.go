package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	bloomPrefix = "toll_pier_bloom_"
	sleevePlan  = "bloom:sleeve"
)

type bloomWalk struct {
	Quest                                                                             questDef
	Lead, Tide, First, Lesson, Wrong, Move, Empty, Wait, Leave, Honey, Orchard, Fruit string
	Earlier                                                                           int
	Threads                                                                           []struct{ Line, Label, News string }
	Strokes                                                                           []struct {
		Site, Task, Line, Label string
		Side                    int
	}
	Choose riverStep
	Plans  []struct {
		Sign                               riverStep
		Ready, Coda, News, Service, Action string
	}
}

func (f *fieldSession) initBloom(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_bloom.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.bloom
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = len(d.Strokes)+3, "pier:"+d.Quest.ID
	return f.mergeRealms(realmLayer{"bloom_walk", b})
}

func (f *fieldSession) checkBloom() error {
	d := &f.secondToll.pier.bloom
	q := d.Quest
	if q.ID != "bloom_walk" || q.Level != 3 || q.Gold != 0 || q.XP <= 0 || f.place(q.NPC).Kind != "npc" || len(d.Threads) != 4 || len(d.Strokes) != 4 || len(d.Plans) != 2 || f.place(d.Tide).Kind != "utility" || f.economy.Nodes[d.Honey].Item != "honey" || d.Fruit == "" || f.economy.Plots[d.Orchard] != d.Fruit || d.Earlier <= 0 || d.Earlier > 20 || slices.Contains([]string{q.Name, q.Benefit, q.Description, q.ReturnNote, d.Lead, d.First, d.Lesson, d.Wrong, d.Move, d.Empty, d.Wait, d.Leave}, "") {
		return fmt.Errorf("incomplete Honeyhill return")
	}
	for i, t := range d.Threads {
		if t.Line == "" || t.Label == "" || (i > 0 && t.News == "") {
			return fmt.Errorf("missing sleeve thread")
		}
	}
	for _, s := range d.Strokes {
		if !strings.HasPrefix(s.Site, bloomPrefix) || f.place(s.Site).Kind != "toll" || s.Side != 1 && s.Side != -1 || s.Task == "" || s.Line == "" || s.Label == "" {
			return fmt.Errorf("invalid brush stroke %s", s.Site)
		}
	}
	valid := func(s riverStep) bool {
		return s.Site == d.Choose.Site && s.Line != "" && s.Task != "" && len(s.Choices) == 2 && !slices.Contains(s.Choices, "")
	}
	if !strings.HasPrefix(d.Choose.Site, bloomPrefix) || f.place(d.Choose.Site).Kind != "toll" || !valid(d.Choose) {
		return fmt.Errorf("invalid veil maker")
	}
	for _, p := range d.Plans {
		if !valid(p.Sign) || slices.Contains([]string{p.Ready, p.Coda, p.News, p.Service, p.Action}, "") {
			return fmt.Errorf("incomplete Honeyhill placement")
		}
	}
	return nil
}

func (f *fieldSession) bloomThread() int {
	id := f.secondToll.pier.bloom.Tide
	if f.Marks[id+":shore"] < 3 {
		return 0
	}
	return 1 + min(2, max(0, f.Marks[id+":share"]))
}

func (f *fieldSession) bloomPlan() int { return min(1, max(0, f.Marks[sleevePlan]-1)) }

func (f *fieldSession) bloomDisplay() string {
	q := f.secondToll.pier.bloom.Quest
	if f.Marks[sleevePlan] == 0 || f.Marks[q.Event] < q.Goal && !f.done(q.ID) {
		return ""
	}
	if f.bloomPlan() == 0 {
		return "hive"
	}
	return "orchard"
}

func (f *fieldSession) bloomSeason(plot string, s seedKind) float64 {
	d := &f.secondToll.pier.bloom
	if plot == d.Orchard && s.ID == d.Fruit && f.done(d.Quest.ID) && f.bloomPlan() == 1 {
		return s.Duration * (1 - float64(d.Earlier)/100)
	}
	return s.Duration
}

func (f *fieldSession) bloomStep(n int) riverStep {
	d := &f.secondToll.pier.bloom
	switch n {
	case 0:
		t := d.Threads[f.bloomThread()]
		return riverStep{Site: d.Choose.Site, Task: d.First, Line: t.Line + " " + d.Lesson, Choices: []string{t.Label}}
	case d.Quest.Goal - 2:
		return d.Choose
	case d.Quest.Goal - 1:
		return d.Plans[f.bloomPlan()].Sign
	default:
		s := d.Strokes[n-1]
		return riverStep{Site: s.Site, Task: s.Task, Line: s.Line, Choices: []string{s.Label}}
	}
}

func (f *fieldSession) appendBloom(book []questDef) []questDef {
	d := &f.secondToll.pier.bloom
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("apiary_quiet") || !f.completedOrigin("mira") || f.activeLevel() < q.Level) {
		return book
	}
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		p := d.Plans[f.bloomPlan()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, p.Ready, p.Coda
	} else {
		s := f.bloomStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) bloomVerb(n, i int) string {
	return fmt.Sprintf("brush:%d:%d:%d", n, f.Marks[sleevePlan], i)
}

func (f *fieldSession) bloomCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.bloom
	q := d.Quest
	c.Quest = q.Name
	n := f.progress(q)
	switch {
	case f.done(q.ID):
		plan := d.Plans[f.bloomPlan()]
		c.Clue = plan.Coda
		if site == d.Choose.Site {
			if news := d.Threads[f.bloomThread()].News; news != "" {
				c.Clue = news
			}
			c.Question = plan.Service
			if f.bloomPlan() == 0 {
				if left := f.Refill[d.Honey] - f.Elapsed; left > 0 {
					c.Question = fmt.Sprintf(d.Empty, int(math.Ceil(left)))
				} else {
					add("comb", plan.Action)
					return c
				}
			} else {
				add("row", plan.Action)
				return c
			}
		}
	case f.Marks["accepted:"+q.ID] == 0:
		c.Clue = d.Wait
		if f.done("apiary_quiet") {
			c.Clue = d.Lead
		}
	case n >= q.Goal:
		c.Clue = q.ReturnNote
	default:
		s := f.bloomStep(n)
		c.Question = s.Task
		if site == s.Site {
			if n > 0 && n <= len(d.Strokes) && float64(d.Strokes[n-1].Side)*(f.anchor().X-f.place(site).X) < .4 {
				c.Clue = d.Wrong
				add("move", d.Move)
				return c
			}
			c.Clue = s.Line
			for i, label := range s.Choices {
				add(f.bloomVerb(n, i), label)
			}
			return c
		}
	}
	add("leave", d.Leave)
	return c
}

func (f *fieldSession) bloomReply(verb string) {
	d := &f.secondToll.pier.bloom
	q := d.Quest
	n := f.progress(q)
	switch verb {
	case "comb":
		f.detourHost = ""
		site := f.place(d.Honey)
		if option, ok := f.siteAction(site); ok && f.missingGatherTrade(site.ID) == "" {
			f.useFacility(site, option.ID)
		}
		return
	case "row":
		f.detourHost = ""
		f.Progress.Message = d.Plans[1].Coda
		return
	case "leave", "move":
		f.detourHost = ""
		return
	}
	s := f.bloomStep(n)
	for i := range s.Choices {
		if verb != f.bloomVerb(n, i) {
			continue
		}
		f.dirty = true
		if n == q.Goal-2 {
			f.Marks[sleevePlan] = i + 1
		}
		if n == q.Goal-1 && i == 1 {
			delete(f.Marks, sleevePlan)
			f.Marks[q.Event]--
			f.Progress.Message = d.Choose.Task
			return
		}
		f.questItem(q.Event, 1)
		f.detourHost = ""
		f.Progress.Message = q.ReturnNote
		if n+1 < q.Goal {
			f.Progress.Message = f.bloomStep(n + 1).Task
			if n == q.Goal-2 {
				f.detourHost = s.Site
			}
		}
		return
	}
}

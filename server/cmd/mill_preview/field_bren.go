package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	brenLease = "bren:lease"
	brenSling = "bren:sling"
	brenRetry = "bren:retry"
)

type brenDef struct {
	Quest  questDef
	Routes []struct {
		Offer string
		Steps []riverStep
		Load  int
	}
	Offer riverStep
	Plans []struct {
		Sign                                riverStep
		Ready, Coda, News, Service, Reunion string
	}
	Invite, Open, Barge, Lift, Balance, Hang, Remove, Leave string
	Hearth, Rest, Missing, Label, ExchangeNote              string
	Weights                                                 []int
	Exchange                                                []string
	Cost                                                    int
	openSite                                                string
}

func (d *brenDef) weight(mask int) int {
	n := 0
	for i, v := range d.Weights {
		if mask&(1<<i) != 0 {
			n += v
		}
	}
	return n
}

func (f *fieldSession) checkBren() error {
	yard := &f.secondToll.pier.barge
	d := &yard.Bren
	q := &d.Quest
	if q.ID != "bren_share" || q.Level != 3 || q.Name == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 0 || len(d.Routes) != 2 || len(d.Plans) != 2 || len(d.Weights) != 3 || len(d.Exchange) != 2 || d.Cost < 2 || slices.Contains([]string{d.Invite, d.Open, d.Barge, d.Leave, d.Lift, d.Balance, d.Hang, d.Remove, d.Hearth, d.Rest, d.Missing, d.Label, d.ExchangeNote}, "") {
		return fmt.Errorf("incomplete weir salvage")
	}
	q.NPC, q.Event, q.Goal = yard.Owner, "barge:"+q.ID, 6
	steps := []riverStep{d.Offer}
	for i, r := range d.Routes {
		a, b := f.material(d.Exchange[i]), f.material(d.Exchange[1-i])
		if a.ID == "" || a.ID == b.ID || a.Value*d.Cost <= b.Value {
			return fmt.Errorf("bad workshop exchange %s", a.ID)
		}
		solved := false
		for mask := 1; mask < 1<<len(d.Weights); mask++ {
			solved = solved || d.weight(mask) == r.Load
		}
		if r.Offer == "" || len(r.Steps) != q.Goal-2 || !solved || r.Steps[3].Site != d.Offer.Site {
			return fmt.Errorf("bad salvage route %d", i)
		}
		plan := d.Plans[i]
		if slices.Contains([]string{plan.Coda, plan.Reunion, plan.Ready, plan.News}, "") || f.place(plan.Service).Kind != "toll" {
			return fmt.Errorf("missing lease terms %d", i)
		}
		for _, s := range r.Steps {
			if s.Retry == "" {
				return fmt.Errorf("missing salvage hint %s", s.Site)
			}
		}
		steps = append(steps, r.Steps...)
		steps = append(steps, plan.Sign)
	}
	for _, s := range steps {
		if !strings.HasPrefix(s.Site, "toll_pier_hull_") || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct > 1 || len(s.Choices) != 2 || slices.Contains(s.Choices, "") {
			return fmt.Errorf("bad salvage prompt %s", s.Site)
		}
	}
	return nil
}

func (f *fieldSession) brenPlan() int { return max(0, min(1, f.Marks[brenLease]-1)) }

func (f *fieldSession) brenStep(n int) riverStep {
	d := &f.secondToll.pier.barge.Bren
	route := d.Routes[f.Fellows["alden"].Path]
	if n == len(route.Steps) {
		return d.Offer
	}
	if n > len(route.Steps) {
		return d.Plans[f.brenPlan()].Sign
	}
	s := route.Steps[n]
	if mask := f.Marks[brenSling] - 1; n == 0 && mask >= 0 {
		s.Task = fmt.Sprintf(d.Lift, route.Load)
		s.Line = fmt.Sprintf(d.Balance, d.weight(mask))
		s.Choices = nil
		for i, v := range d.Weights {
			verb := d.Hang
			if mask&(1<<i) != 0 {
				verb = d.Remove
			}
			s.Choices = append(s.Choices, fmt.Sprintf(verb, v))
		}
	}
	return s
}

func (f *fieldSession) appendBren(book []questDef) []questDef {
	d := &f.secondToll.pier.barge.Bren
	q := d.Quest
	if f.Fellows["alden"] == nil || f.fellowGift("alden") == "" || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	q.Description = d.Routes[f.Fellows["alden"].Path].Offer
	if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
		plan := d.Plans[f.brenPlan()]
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, plan.Ready, plan.Coda
	} else {
		s := f.brenStep(n)
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) brenCard(site string, c *councilCard, add func(string, string), busy bool) bool {
	d := &f.secondToll.pier.barge.Bren
	q := d.Quest
	if f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return false
	}
	var s riverStep
	plan := d.Plans[f.brenPlan()]
	if f.done(q.ID) {
		if site != d.Offer.Site && site != plan.Service {
			return false
		}
	} else {
		if f.Fellows["alden"] == nil || f.progress(q) >= q.Goal {
			return false
		}
		s = f.brenStep(f.progress(q))
		if site != s.Site {
			return false
		}
	}
	if busy && d.openSite != site {
		add("bren:open", d.Open)
		return false
	}
	c.Quest = q.Name
	switch {
	case !f.done(q.ID):
		c.Question, c.Clue = s.Task, s.Line
		if f.Marks[brenRetry] > 0 {
			c.Question = s.Retry
		}
		for i, v := range s.Choices {
			add(fmt.Sprintf("bren:%d:%d:%d:%d", f.progress(q), f.Marks[brenSling], f.Marks[brenLease], i), v)
		}
	case site == d.Offer.Site:
		c.Question, c.Clue = plan.Coda, plan.News
		if site == plan.Service {
			for i, id := range d.Exchange {
				add(fmt.Sprintf("bren:swap:%d:%d", i, f.count(id)), fmt.Sprintf(d.Label, d.Cost, f.material(id).Name, f.material(d.Exchange[1-i]).Name))
			}
		} else {
			add("bren:leave", d.Leave)
		}
	default:
		c.Question, c.Clue = plan.Coda, d.Hearth
		add("bren:rest", d.Rest)
	}
	if busy {
		add("bren:back", d.Barge)
	}
	return true
}

func (f *fieldSession) brenReply(site, verb string) {
	d := &f.secondToll.pier.barge.Bren
	switch verb {
	case "bren:open":
		d.openSite = site
		return
	case "bren:back":
		d.openSite = ""
		return
	}
	if f.done(d.Quest.ID) {
		d.openSite = ""
		f.detourHost = ""
		if verb == "bren:rest" {
			f.restAtBench()
			f.dirty = true
			f.Progress.Message = d.Hearth
		}
		for i, id := range d.Exchange {
			if verb == fmt.Sprintf("bren:swap:%d:%d", i, f.count(id)) {
				if !f.take(id, d.Cost) {
					f.Progress.Message = d.Missing
					return
				}
				item := d.Exchange[1-i]
				f.give(item, 1)
				f.Progress.Message = fmt.Sprintf(d.ExchangeNote, f.material(item).Name)
			}
		}
		return
	}
	q := d.Quest
	n := f.progress(q)
	s := f.brenStep(n)
	k := slices.IndexFunc([]int{0, 1, 2}, func(i int) bool {
		return verb == fmt.Sprintf("bren:%d:%d:%d:%d", n, f.Marks[brenSling], f.Marks[brenLease], i)
	})
	if k < 0 || k >= len(s.Choices) {
		return
	}
	f.dirty = true
	delete(f.Marks, brenRetry)
	switch {
	case n == q.Goal-2:
		f.Marks[brenLease] = k + 1
	case n == q.Goal-1:
		if k == 1 {
			f.Marks[brenLease] = 2 - f.brenPlan()
			d.openSite = ""
			f.detourHost = ""
			f.Progress.Message = f.brenStep(n).Task
			return
		}
	case n == 0 && f.Marks[brenSling] > 0:
		mask := (f.Marks[brenSling] - 1) ^ (1 << k)
		if d.weight(mask) != d.Routes[f.Fellows["alden"].Path].Load {
			f.Marks[brenSling] = mask + 1
			f.Progress.Message = f.brenStep(n).Line
			return
		}
		delete(f.Marks, brenSling)
	case k != s.Correct:
		f.Marks[brenRetry] = 1
		f.Progress.Message = s.Retry
		return
	case n == 0:
		f.Marks[brenSling] = 1
		f.Progress.Message = f.brenStep(n).Task
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		next := f.brenStep(n + 1)
		f.Progress.Message = next.Task
		if site == next.Site {
			return
		}
	}
	d.openSite = ""
	f.detourHost = ""
}

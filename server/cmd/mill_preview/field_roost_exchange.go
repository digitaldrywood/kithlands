package main

import (
	"fmt"
	"strings"
)

const exchangeQuest = "side_exchange"

type exchangeDef struct {
	sideBrief
	Permits                                        []jobPrompt
	Choose, Fare, Stall                            jobPrompt
	Plans                                          []exchangePlan
	Crates                                         int
	Rates                                          []string
	FirstSale, Closed, Reject, Ledger, Bid, Pounds string
	signal                                         string
}

type exchangePlan struct {
	First, Second, Finish, Item, Gift, Trade, Short, Swapped string
	NeedFirst, NeedSecond, Price                             int
	Markets                                                  []eggMarket
}

type eggMarket struct {
	jobPrompt
	Offers []eggBid
}

type eggBid struct{ Cost, First, Second int }

type exchangeView struct {
	Rule   int  `json:"rule"`
	Signal int  `json:"signal"`
	Plan   int  `json:"plan"`
	Step   int  `json:"step"`
	Crates int  `json:"crates"`
	First  int  `json:"first"`
	Second int  `json:"second"`
	Done   bool `json:"done"`
	Ready  bool `json:"ready"`
}

func (v exchangeView) bid(o eggBid) exchangeView {
	v.Crates -= o.Cost
	v.First += o.First
	v.Second += o.Second
	return v
}

func (p exchangePlan) viable(v exchangeView, i int) bool {
	if v.Crates < 0 {
		return false
	}
	if i == len(p.Markets) {
		return v.First >= p.NeedFirst && v.Second >= p.NeedSecond
	}
	for _, o := range p.Markets[i].Offers {
		if p.viable(v.bid(o), i+1) {
			return true
		}
	}
	return false
}

func (f *fieldSession) initRoostExchange(dir, previous, signal string) error {
	var d struct {
		Home    string `json:"roost_exchange"`
		Project exchangeDef
	}
	if err := f.loadLocalJobs(dir, "roost_exchange", "roost_exchange", &d); err != nil {
		return err
	}
	a := &d.Project
	a.signal = signal
	if d.Home != f.lift.Home || a.ID != exchangeQuest || a.Previous != previous || a.Level != 9 || len(a.Permits) != 2 || len(a.Plans) != 2 || len(a.Rates) != 2 || len(a.Choose.Choices) != 2 || len(a.Fare.Choices) != 3 || a.Crates < 1 || a.FirstSale == "" || a.Closed == "" || a.Reject == "" || strings.Count(a.Ledger, "%d") != 5 || strings.Count(a.Bid, "%d") != 3 || strings.Count(a.Pounds, "%d") != 1 {
		return fmt.Errorf("invalid exchange charter")
	}
	s := &localSide{home: d.Home, host: a.Host, quest: a.homelandJob, previous: a.Previous, state: a.state, task: a.task, advance: a.advance, service: a.swap}
	stops := append([]jobPrompt{a.Choose, a.Fare, a.Stall}, a.Permits...)
	for i := range a.Plans {
		p := &a.Plans[i]
		if len(p.Markets) != 3 || p.First == "" || p.Second == "" || p.Finish == "" || p.Item == "" || p.Gift == "" || p.Trade == "" || p.Short == "" || p.Swapped == "" || min(p.Price, p.NeedFirst, p.NeedSecond) < 1 {
			return fmt.Errorf("invalid exchange route %d", i+1)
		}
		for j := range p.Markets {
			m := &p.Markets[j]
			if len(m.Offers) != 3 {
				return fmt.Errorf("invalid bids at %s", m.Site)
			}
			for _, o := range m.Offers {
				if o.Cost < 1 || min(o.First, o.Second) < 0 || o.First+o.Second == 0 {
					return fmt.Errorf("invalid trade at %s", m.Site)
				}
				m.Choices = append(m.Choices, fmt.Sprintf(a.Bid, o.Cost, o.First, p.First, o.Second, p.Second))
			}
			s.road = append(s.road, m.Site)
			stops = append(stops, m.jobPrompt)
		}
		if !p.viable(exchangeView{Crates: a.Crates}, 0) {
			return fmt.Errorf("impossible exchange for %s", p.First)
		}
	}
	return f.addSide(s, stops...)
}

func (a *exchangeDef) view(f *fieldSession) exchangeView {
	v := exchangeView{Rule: min(2, max(1, f.Marks["lift_tariff"])), Signal: min(2, max(1, f.Marks[a.signal])), Step: f.Marks[a.ID], Plan: f.Marks[a.ID+":plan"], Crates: a.Crates, Done: f.done(a.ID)}
	if v.Plan < 1 || v.Plan > len(a.Plans) {
		v.Plan = 0
		return v
	}
	for _, m := range a.Plans[v.Plan-1].Markets {
		if i := f.Marks[m.Site]; i > 0 && i <= len(m.Offers) {
			v = v.bid(m.Offers[i-1])
		}
	}
	v.Ready = v.Done && f.Marks["picked:"+a.ID] < f.provisionDay()
	return v
}
func (a *exchangeDef) state(f *fieldSession) any { return a.view(f) }

func (a *exchangeDef) task(f *fieldSession, _ string) jobStep {
	v := a.view(f)
	s := jobStep{mode: "exchange", index: v.Step}
	switch {
	case v.Step == 0:
		s.jobPrompt = a.Permits[v.Signal-1]
		if f.done("side_spool") {
			s.Line = a.FirstSale + " " + s.Line
		}
	case v.Plan == 0:
		s.jobPrompt = a.Choose
		s.anyChoice = true
	default:
		p := a.Plans[v.Plan-1]
		switch v.Step {
		case 2, 3, 4:
			m := p.Markets[v.Step-2]
			s.jobPrompt = m.jobPrompt
			s.Line += " " + fmt.Sprintf(a.Ledger, v.Crates, p.First, v.First, p.NeedFirst, p.Second, v.Second, p.NeedSecond)
			if f.Marks[a.ID+":reject"] > 0 {
				s.Line += " " + a.Reject
			}
			s.anyChoice = true
		case 5:
			s.jobPrompt = a.Fare
			weight := v.First + 2*v.Second
			s.Line = fmt.Sprintf(a.Pounds, weight) + " " + a.Rates[v.Rule-1]
			s.Correct = 2
			if v.Rule == 1 {
				s.Correct = (weight+1)/2 - 4
			}
		case 6:
			s.jobPrompt = a.Stall
			s.Line = p.Finish
		default:
			s = f.jobFinish(&a.homelandJob, a.Host)
			s.Line += " " + p.Trade
		}
	}
	return s
}

func (a *exchangeDef) advance(f *fieldSession, s jobStep, k int) string {
	switch s.index {
	case 1:
		f.Marks[a.ID+":plan"] = k + 1
	case 2, 3, 4:
		v := a.view(f)
		p := a.Plans[v.Plan-1]
		if !p.viable(v.bid(p.Markets[s.index-2].Offers[k]), s.index-1) {
			f.Marks[a.ID+":reject"] = 1
			f.dirty = true
			f.detourHost = s.Site
			return a.Reject + " "
		}
		delete(f.Marks, a.ID+":reject")
		f.Marks[s.Site] = k + 1
	}
	f.questItem(a.ID, 1)
	if a.task(f, "").Site == s.Site {
		f.detourHost = s.Site
	}
	return ""
}

func (a *exchangeDef) swap(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Stall.Site {
		return ""
	}
	v := a.view(f)
	if !v.Done || v.Plan == 0 {
		return ""
	}
	if !v.Ready {
		return a.Closed
	}
	p := a.Plans[v.Plan-1]
	if use {
		if f.count(p.Item)-f.ingredientClaims().needed(p.Item) < p.Price {
			f.Progress.Message = p.Short
		} else if f.take(p.Item, p.Price) {
			f.give(p.Gift, 1)
			f.Marks["picked:"+a.ID] = f.provisionDay()
			f.Progress.Message = p.Swapped
		}
	}
	return p.Trade
}

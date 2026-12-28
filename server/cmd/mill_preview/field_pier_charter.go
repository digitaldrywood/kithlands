package main

import (
	"fmt"
	"strings"
)

type pierCharter struct {
	Quest                                                                       questDef
	Road, Receiver, Region, Ferry                                               string
	Landing                                                                     point
	RoadHint, QuayHint                                                          string
	Driver, Ride, Back, Arrival, Find, Ask, Retry, Signed, Leads, Paid, Collect string
	Amount                                                                      int
}

func (f *fieldSession) charterRegion() wildRegion {
	for _, r := range f.wild.Regions {
		if r.ID == f.secondToll.pier.Charter.Region {
			return r
		}
	}
	return wildRegion{}
}

func (f *fieldSession) checkCharter() error {
	h := &f.secondToll.pier.Charter
	r := f.charterRegion()
	road := f.place(h.Road)
	if len(r.Steps) < 2 || r.Hunt.Host == "" || f.wild.Routes[h.Ferry] != r.Steps[0].Site || !f.inHuntDistrict(r, f.place(h.Receiver).point) || !f.mesh.clear(h.Landing, road.point) || road.dist(h.Landing) > 3.5 || h.Amount < 1 {
		return fmt.Errorf("unreachable freight route %q", h.Region)
	}
	if h.RoadHint == "" || h.QuayHint == "" || h.Driver == "" || h.Ride == "" || h.Back == "" || h.Arrival == "" || h.Find == "" || h.Ask == "" || h.Retry == "" || h.Signed == "" || h.Leads == "" || h.Paid == "" || strings.Count(h.Collect, "%s") != 2 || !strings.Contains(h.Collect, "%d") {
		return fmt.Errorf("missing freight dialogue %q", h.Region)
	}
	return nil
}

func (f *fieldSession) charterSupplier() *pierJob {
	p := &f.secondToll.pier
	for i := range p.Jobs {
		if f.Marks["manifest:"+p.Jobs[i].Quest.ID] > 0 {
			return &p.Jobs[i]
		}
	}
	if f.done(p.Run.ID) {
		return f.pierContract()
	}
	if r := f.paidRuling(); r > 0 {
		return &p.Jobs[r-1]
	}
	return nil
}

func (f *fieldSession) appendCharter(book []questDef) []questDef {
	p := &f.secondToll.pier
	h := &p.Charter
	q := h.Quest
	j := f.charterSupplier()
	if j == nil || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	q.Description += " " + j.Contract
	if f.done(q.ID) || f.progress(q) >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if f.wild.Wilderness.inside(f.anchor()) {
		q.To, q.Objective = h.Receiver, h.Find
	}
	return append(book, q)
}

type freightLead struct {
	id, name string
	done     bool
}

func (f *fieldSession) freightLeads() [2]freightLead {
	r := f.charterRegion()
	return [2]freightLead{{r.ID, r.Title, f.routeStatus(r) == "done"}, {r.Hunt.Host, r.Hunt.Title, f.done(r.Hunt.Host)}}
}

func (f *fieldSession) charterCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	p := &f.secondToll.pier
	h := &p.Charter
	q := h.Quest
	j := f.charterSupplier()
	if j == nil || !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		c.Clue = h.QuayHint
		if site.ID == h.Road {
			c.Clue = h.RoadHint
		}
		return c
	}
	c.Quest = q.Name
	switch {
	case site.ID == h.Road:
		c.Clue, c.Question = h.Driver, j.Contract
		add("ride", h.Ride)
	case f.done(q.ID):
		c.Clue = h.Leads
		for i, lead := range f.freightLeads() {
			key := "parcel:" + lead.id
			switch {
			case f.Marks[key] > 0:
				c.Question += lead.name + " · " + h.Paid + "\n"
			case lead.done:
				add(key, fmt.Sprintf(h.Collect, lead.name, f.material(j.Goods[i].ID).Name, h.Amount))
			default:
				c.Question += lead.name + "\n"
			}
		}
		add("back", h.Back)
	case f.progress(q) >= q.Goal:
		c.Clue = h.Signed
		add("back", h.Back)
	default:
		c.Clue = h.Ask
		if f.Marks["retry:"+q.ID] > 0 {
			c.Question = h.Retry + " · " + j.Contract
		}
		for _, worker := range p.Jobs {
			add("declare:"+worker.Quest.ID, worker.Contract)
		}
	}
	return c
}

func (f *fieldSession) charterReply(verb string) {
	p := &f.secondToll.pier
	h := &p.Charter
	q := h.Quest
	j := f.charterSupplier()
	if j == nil {
		return
	}
	switch verb {
	case "ride":
		f.warpInFormation(f.charterRegion().Arrival)
		f.Progress.Message = h.Arrival
	case "back":
		f.warpInFormation(h.Landing)
		f.Progress.Message = f.place(h.Road).Name
	case "declare:" + j.Quest.ID:
		f.questItem(q.Event, 1)
		f.Progress.Message = h.Signed
	default:
		if strings.HasPrefix(verb, "declare:") {
			if f.Marks["retry:"+q.ID] == 0 {
				f.questItem("retry:"+q.ID, 1)
			}
			f.Progress.Message = h.Retry + " · " + j.Contract
			return
		}
		for i, lead := range f.freightLeads() {
			if verb == "parcel:"+lead.id {
				f.questItem(verb, 1)
				id := j.Goods[i].ID
				f.give(id, h.Amount)
				f.Progress.Message = fmt.Sprintf("%s ×%d", f.material(id).Name, h.Amount)
				return
			}
		}
	}
}

package main

import "fmt"

const (
	suretyTrail   = "shoal:collector"
	collectorEast = "shoal_quill_east"
	collectorWest = "shoal_quill_west"
	bondHound     = "shoal_brute"
)

const (
	suretyRumour = iota + 1
	suretyEast
	suretyWest
	suretyBook
	suretyLost
	suretyWithdrawn
)

type warrantEnding struct {
	Aster, Tamsin string
}

type quaySurety struct {
	Home struct {
		Route, Ask, Leave            string
		Ledger, Sealed, Ink, Hearing warrantEnding
	}
	Bonus                                         int
	East, West, Threat, Flight, Taken, Paid, Lost string
	Withdraw, Return, Shelter                     string
}

func (d quaySurety) check(f *fieldSession) error {
	if d.Bonus <= 0 || d.East == "" || d.West == "" || d.Threat == "" || d.Flight == "" || d.Taken == "" || d.Paid == "" || d.Lost == "" || d.Withdraw == "" || d.Return == "" || d.Shelter == "" {
		return fmt.Errorf("incomplete collection book")
	}
	h := d.Home
	if h.Route == "" || h.Ask == "" || h.Leave == "" {
		return fmt.Errorf("missing warrant return")
	}
	for _, reply := range []warrantEnding{h.Ledger, h.Sealed, h.Ink, h.Hearing} {
		if reply.Aster == "" || reply.Tamsin == "" {
			return fmt.Errorf("missing warrant outcome")
		}
	}
	for i, id := range []string{collectorEast, collectorWest} {
		found := false
		site := f.place(f.secondToll.shoals.Jobs[1].Steps[2*i].Site)
		for _, p := range f.world.Patrols {
			if p.ID != id {
				continue
			}
			if p.Level != 15 || !p.OwnPace || p.Group == "" || p.Opener == nil || p.FollowUp == nil || p.AssistRange < site.dist(p.point) || !f.mesh.clear(site.point, p.point) {
				return fmt.Errorf("invalid collector perch %s", id)
			}
			found = true
		}
		if !found {
			return fmt.Errorf("missing collector %s", id)
		}
	}
	return nil
}

func (f *fieldSession) moveCollector(stage int) {
	if f.Marks[suretyTrail] == stage {
		return
	}
	if old := f.Marks[suretyTrail]; old == suretyEast || old == suretyWest {
		id := collectorEast
		if old == suretyWest {
			id = collectorWest
		}
		if f.Target == id {
			f.Target = ""
		}
		for i := range f.Foes {
			if e := &f.Foes[i]; e.ID == id {
				e.disengage()
				e.HP, e.Returning = 0, false
				break
			}
		}
	}
	f.Marks[suretyTrail] = stage
	f.dirty = true
	switch stage {
	case suretyEast:
		f.revivePatrol(collectorEast)
	case suretyWest:
		f.revivePatrol(collectorWest)
	}
}

func (f *fieldSession) collectorDown(id string) bool {
	d := &f.secondToll.shoals.Surety
	switch id {
	case bondHound:
		if f.Marks[suretyTrail] == suretyEast {
			f.moveCollector(suretyWest)
			f.Progress.Message = d.Flight
		}
	case collectorEast, collectorWest:
		if !f.lightshipDormant(id) {
			f.moveCollector(suretyBook)
			f.Progress.Message = d.Taken
		}
		return true
	}
	return false
}

func (f *fieldSession) suretyStep(i, n int) {
	switch {
	case i == 0 && n == 2 && f.Marks[suretyTrail] == suretyRumour:
		if f.foe(bondHound) != nil {
			f.moveCollector(suretyEast)
		} else {
			f.moveCollector(suretyWest)
		}
	case i == 1 && n == 0 && f.Marks[suretyTrail] == suretyEast:
		f.moveCollector(suretyWest)
	case i == 1 && n == 2 && f.Marks[suretyTrail] == suretyWest:
		f.moveCollector(suretyLost)
	}
}

func (f *fieldSession) canWithdrawWrit(site string) bool {
	if site != shoalPrefix+"case" || (f.Marks[suretyTrail] != suretyEast && f.Marks[suretyTrail] != suretyWest) {
		return false
	}
	q := f.secondToll.shoals.Jobs[1].Quest
	return f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.progress(q) < q.Goal
}

func (f *fieldSession) withdrawWrit(site string) {
	if !f.canWithdrawWrit(site) || !f.near(f.place(site)) || f.inBattle() || f.Afterlife != nil && f.Afterlife.Stage != "weak" {
		return
	}
	f.moveCollector(suretyWithdrawn)
	f.Progress.Message = f.secondToll.shoals.Surety.Shelter
}

func (f *fieldSession) warrantEnding() *warrantEnding {
	h := &f.secondToll.shoals.Surety.Home
	switch f.Marks[suretyTrail] {
	case suretyBook:
		return &h.Ledger
	case suretyWithdrawn:
		return &h.Sealed
	case suretyLost:
		return &h.Hearing
	case 0:
		if f.Marks[warrantRoute] == 2 {
			return &h.Ink
		}
	}
	return nil
}

const warrantNews = "warrant:news"

func (f *fieldSession) warrantCard(c *councilCard) *councilCard {
	d := &f.secondToll.shoals
	m := f.meeting
	if len(d.Jobs) == 0 || m.host != d.Jobs[0].Quest.NPC || m.paid != nil || !f.done("shoal_light") || !f.done(shoalPass) {
		return c
	}
	ending := f.warrantEnding()
	if ending == nil {
		return c
	}
	h := &d.Surety.Home
	if c != nil && m.selected != warrantNews {
		c.Batch = append(c.Batch, answer{ID: warrantNews, Label: h.Ask})
		return c
	}
	site := f.place(m.host)
	if !f.near(site) || f.inBattle() {
		return nil
	}
	return &councilCard{Name: site.Name, Quest: d.Jobs[0].Quest.Name, Question: h.Ask, Clue: ending.Tamsin, Dismiss: "warrant:leave", Replies: []answer{{ID: "warrant:leave", Label: h.Leave}}}
}

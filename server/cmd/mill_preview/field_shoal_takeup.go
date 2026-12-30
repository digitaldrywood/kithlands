package main

import (
	"fmt"
	"slices"
)

const (
	takePlan  = "tidal:load"
	takeClear = "tidal:iron"
	takeRivet = "shoal_rivet"
	takeHook  = "shoal_grapple"
	takeOffer = 1
	takeLive  = 2
	takeWon   = 3
)

type loadedTow struct {
	Lead, Offer, Question, Risk, Back, Cut, Quit, Lost, Finish, Win string
	Posts                                                           [2]struct {
		Choice, Fight, Target, Sign, Last, Counter string
		Brake                                      int
	}
}

func takeBit(id string) int {
	switch id {
	case takeRivet:
		return 1
	case takeHook:
		return 2
	}
	return 0
}

func (d *loadedTow) check(f *fieldSession) error {
	j := &f.secondToll.shoals.Jobs[2]
	if len(j.Steps) != 3 || len(j.Steps[1].Choices) != 2 {
		return fmt.Errorf("missing tow controls")
	}
	if slices.Contains([]string{d.Lead, d.Offer, d.Question, d.Risk, d.Back, d.Cut, d.Quit, d.Lost, d.Finish, d.Win}, "") || j.Quest.Keepsake == nil || slices.Contains(j.Quest.Keepsake.Affixes, d.Finish) || !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == d.Finish && a.Power > 0 && a.Armor > 0 }) || d.Posts[0].Brake == d.Posts[1].Brake {
		return fmt.Errorf("invalid loaded tow")
	}
	for i, post := range d.Posts {
		site := f.place(j.Steps[i+1].Site)
		if post.Brake < 0 || post.Brake >= len(j.Steps[1].Choices) || slices.Contains([]string{post.Choice, post.Fight, post.Target, post.Sign, post.Last, post.Counter}, "") || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return takeBit(p.ID) == i+1 && p.Level == j.Quest.Level && p.OwnPace && p.Opener != nil && p.FollowUp != nil && p.dist(site.point) < musterRadius && f.mesh.clear(p.point, site.point)
		}) {
			return fmt.Errorf("invalid loaded tow at %s", site.ID)
		}
	}
	return nil
}

func (f *fieldSession) takeIndex() int {
	switch f.Marks[takeClear] {
	case 1:
		return 1
	case 2:
		return 0
	}
	return f.shoalIndex(shoalEvidence)
}

func (f *fieldSession) loadedStep(s riverStep) riverStep {
	d := &f.secondToll.shoals
	i := f.takeIndex()
	p := &d.Takeup.Posts[i]
	s.Site = d.Jobs[2].Steps[i+1].Site
	s.Task, s.Line = p.Target, p.Sign
	if f.Marks[takeClear] != 0 {
		s.Line = p.Last
	}
	return s
}

func (f *fieldSession) loadedOffer(q *questDef) {
	d := &f.secondToll.shoals.Takeup
	switch {
	case f.Marks[takeClear] == takeWon:
		k := *q.Keepsake
		k.Affixes = append(slices.Clip(k.Affixes), d.Finish)
		q.Keepsake = &k
		q.Benefit = d.Win + " " + q.Benefit
	case f.Marks[takePlan] == takeLive:
		q.Description += " " + d.Posts[f.takeIndex()].Counter + " " + d.Risk
	case f.progress(*q) == 0:
		q.Description += " " + d.Lead
	}
}

func (f *fieldSession) loadedCard(c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shoals.Takeup
	switch f.Marks[takePlan] {
	case takeOffer:
		c.Question, c.Clue = d.Question, d.Risk
		add("tow:papers", d.Posts[0].Choice)
		add("tow:seal", d.Posts[1].Choice)
		add("tow:back", d.Back)
	case takeLive:
		p := d.Posts[f.takeIndex()]
		c.Clue += " " + p.Counter
		if f.Marks[takeClear] == 0 {
			a := f.secondToll.shoals.Jobs[2].Steps[1].Choices
			add("tow:short", a[0])
			add("tow:long", a[1])
		} else {
			add("tow:last", p.Fight)
		}
		add("tow:cut", d.Cut)
	default:
		return false
	}
	return true
}

func (f *fieldSession) loadedReply(site, verb string, n int) {
	if !f.near(f.place(site)) || f.inBattle() {
		return
	}
	d := &f.secondToll.shoals
	q := &d.Jobs[2].Quest
	switch f.Marks[takePlan] {
	case 0:
		if n == 0 && verb == "tow:offer" {
			f.Marks[takePlan] = takeOffer
			f.dirty = true
			f.detourHost = site
		}
	case takeOffer:
		if n != 0 {
			return
		}
		switch verb {
		case "tow:back":
			delete(f.Marks, takePlan)
			f.dirty = true
			f.detourHost = site
			return
		case "tow:papers", "tow:seal":
			f.Marks[shoalEvidence] = 1
			if verb == "tow:seal" {
				f.Marks[shoalEvidence] = 2
			}
			f.Marks[takePlan] = takeLive
			f.questItem(q.Event, 1)
			f.Progress.Message = d.Takeup.Posts[f.takeIndex()].Target
		}
	case takeLive:
		if n != 1 {
			return
		}
		if verb == "tow:cut" {
			delete(f.Marks, takePlan)
			f.Progress.Message = d.Takeup.Quit
			f.dirty = true
			return
		}
		first := f.takeIndex()
		pair := false
		if f.Marks[takeClear] == 0 {
			if verb != "tow:short" && verb != "tow:long" {
				return
			}
			pair = (verb == "tow:short") != (d.Takeup.Posts[first].Brake == 0)
		} else if verb != "tow:last" {
			return
		}
		f.path = nil
		f.rider, f.Scouting, f.pending, f.engaging = "", "", "", ""
		f.Progress.Message = d.Takeup.Posts[first].Counter
		ids := [2]string{takeRivet, takeHook}
		post := f.place(site).point
		for _, i := range [2]int{first, 1 - first} {
			id := ids[i]
			if i != first && !pair {
				continue
			}
			f.revivePatrol(id)
			e := f.foe(id)
			if i != first {
				e.point = post
				e.X += post.X - f.foe(ids[first]).X
				f.Progress.Message = d.Takeup.Lost
			} else {
				f.Target = id
			}
			e.Chasing, e.Muster, e.Timer = true, site, 1.25
		}
		f.dirty = true
	}
}

func (f *fieldSession) loadedDown(e *foeState, bit int) {
	e.Muster = ""
	if f.Marks[takePlan] != takeLive || f.Marks[takeClear]&bit != 0 {
		return
	}
	f.Marks[takeClear] |= bit
	f.dirty = true
	d := &f.secondToll.shoals
	if f.Marks[takeClear] == takeWon {
		delete(f.Marks, takePlan)
		f.questItem(d.Jobs[2].Quest.Event, 1)
		f.Progress.Message = d.Takeup.Win + " " + d.Jobs[2].Steps[2].Task
	} else if !f.inBattle() {
		f.Progress.Message = d.Takeup.Posts[f.takeIndex()].Target
	}
}

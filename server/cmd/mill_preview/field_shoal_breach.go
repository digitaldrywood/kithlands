package main

import (
	"fmt"
	"slices"
)

const (
	breachQuest = "shoal_breach"
	breachFirst = "tidal:first-twin"
	breachWatch = "tidal:quay-watch"
	breachFate  = "tidal:twin-receipt"
)

type breachOrder struct {
	Quest                                                                                       questDef
	Aboard, Together                                                                            [2]string
	Run, PutIn                                                                                  string
	Slot, Dock, Lead, Plan, Home, Land, Back, Resume, Snare, Fight, Escape, Reset, Judge, Terms string
	Rulings, First, Out, Across, Load, Take, Shelter, Wing, Winch, Threat, Offer, End           [2]string
	Spaces                                                                                      int
	Delay                                                                                       float64
}

var breachCrew = [4]string{"shoal_gavel", "shoal_biter", "shoal_notary", "shoal_blade"}

func breachBit(id string) int {
	for i, crew := range breachCrew {
		if id == crew {
			return 1 << i
		}
	}
	return 0
}

func (f *fieldSession) initBreach(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	var data struct{ Order breachOrder }
	if err := f.loadLocalJobs(dir, "shoal_breach", "breach", &data); err != nil {
		return err
	}
	d := &data.Order
	d.Quest.Goal, d.Quest.Event = 7, "tidal:"+breachQuest
	f.secondToll.shoals.breach = d
	return nil
}

func (f *fieldSession) checkBreach() error {
	d := f.secondToll.shoals.breach
	if d == nil {
		return nil
	}
	q := d.Quest
	if q.ID != breachQuest || q.After != "shoal_post" || q.NPC != "shoal_keeper" || q.Level != 18 || q.XP != 0 || q.Gold != 0 || d.Spaces != 3 || d.Delay != 12 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReturnNote, q.ReadyLine, q.Benefit, d.Run, d.PutIn, d.Lead, d.Plan, d.Home, d.Land, d.Back, d.Resume, d.Snare, d.Fight, d.Escape, d.Reset, d.Judge, d.Terms}, "") {
		return fmt.Errorf("invalid twin ferry rescue")
	}
	for _, pair := range [][2]string{d.Aboard, d.Together, d.Rulings, d.First, d.Out, d.Across, d.Load, d.Take, d.Shelter, d.Wing, d.Winch, d.Threat, d.Offer, d.End} {
		if pair[0] == pair[1] || slices.Contains(pair[:], "") {
			return fmt.Errorf("invalid twin ferry choices")
		}
	}
	for _, id := range []string{d.Dock, d.Winch[0], d.Winch[1]} {
		s := f.place(id)
		if s.Kind != "toll" || s.Prop == "" || f.shoalIsland(s.point) != 3 || len(f.mesh.route(f.place(shoalCoast).point, s.point)) == 0 {
			return fmt.Errorf("unreachable rescue site %q", id)
		}
	}
	for i, id := range breachCrew {
		idx := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id })
		if idx < 0 {
			return fmt.Errorf("lost quay guard %s", id)
		}
		p := f.world.Patrols[idx]
		site := f.place(d.Winch[i/2])
		if p.Level < 19 || p.Level > 20 || p.Opener == nil || !p.OwnPace || p.dist(site.point) > musterRadius-interactionReach || !f.mesh.clear(p.point, site.point) {
			return fmt.Errorf("invalid quay guard %s", id)
		}
	}
	return f.registerSaltFitting(q, d.Slot, "waist")
}

func (f *fieldSession) offerReturnRescue() bool {
	d := &f.secondToll.shoals
	if d.breach == nil || f.Progress.Size != 3 || f.Marks[provingRun] != provingOut || f.Marks[breachFirst] != 0 || f.Marks["accepted:"+breachQuest] != 0 || f.done(breachQuest) || f.activeLevel() < d.breach.Quest.Level {
		return false
	}
	post := d.Jobs[9].Quest
	return !f.done(post.ID) && f.done(post.After) && f.progress(post) == 2
}

func (f *fieldSession) returningWithTwins() bool {
	return f.Marks[breachFirst] != 0 && f.Marks[provingRun] == provingBack
}

func (f *fieldSession) rescueUnderway() bool {
	d := &f.secondToll.shoals
	return d.breach != nil && (f.done(d.breach.Quest.After) || f.Marks[breachFirst] != 0 && f.progress(d.Jobs[9].Quest) >= 2)
}

func (f *fieldSession) breachCargo() int {
	first := f.shoalIndex(breachFirst)
	if f.Marks["tidal:"+breachQuest] == 3 {
		return 1 - first
	}
	return first
}

func (f *fieldSession) breachWing() int {
	wing := f.shoalIndex(diveRuling)
	if f.Marks["tidal:"+breachQuest] == 5 {
		return 1 - wing
	}
	return wing
}

func (f *fieldSession) breachTarget() (string, string) {
	d := f.secondToll.shoals.breach
	n := f.progress(d.Quest)
	switch n {
	case 0:
		return d.Dock, d.Quest.Objective
	case 1, 2, 3:
		if !f.onLaunch(f.anchor()) {
			return d.Dock, d.Resume
		}
		l := &f.secondToll.shoals.Launch
		if i := f.breachCargo(); f.Marks[provingRisk] >= 10000 {
			return l.Cargo[i].Shelter.Site, d.Shelter[i]
		}
		if n == 3 {
			return l.Return.Site, d.Home
		}
		i := f.shoalIndex(breachFirst)
		if n == 2 {
			return l.Cargo[1-i].Deliver.Site, d.Across[i]
		}
		return l.Cargo[i].Deliver.Site, d.Out[i]
	case 4, 5:
		i := f.breachWing()
		return d.Winch[i], d.Wing[i]
	case 6:
		return d.Dock, d.Judge
	default:
		return d.Quest.NPC, d.Quest.ReturnNote
	}
}

func (f *fieldSession) breachBook(book []questDef) []questDef {
	d := f.secondToll.shoals.breach
	if !f.rescueUnderway() {
		return book
	}
	q := d.Quest
	if !f.done(q.After) {
		q.After = f.secondToll.shoals.Jobs[9].Quest.After
	}
	q.To, q.Objective = f.breachTarget()
	q.Description += " " + d.Rulings[f.shoalIndex(diveRuling)]
	if f.Marks[breachFate] != 2 {
		q.Keepsake, q.Quality = nil, 0
	}
	if f.progress(q) >= q.Goal {
		q.Coda = d.End[f.shoalIndex(breachFate)]
		q.ReadyLine += " " + q.Coda
	}
	return append(book, q)
}

func (f *fieldSession) breachView() *provingView {
	d := f.secondToll.shoals.breach
	if d == nil {
		return nil
	}
	id, cue := f.breachTarget()
	v := &provingView{Cargo: f.breachCargo() + 1, Boating: true, Cue: cue, Risk: min(100, f.Marks[provingRisk]/100)}
	if v.Risk >= 100 {
		pos := f.place(id).point
		v.Shelter = &pos
	} else if v.Cargo == 1 && f.Marks[provingCover] == 0 {
		v.Spray = f.secondToll.shoals.Launch.Spray
	}
	return v
}

func (f *fieldSession) breachCard(site string, c *councilCard, add func(string, string)) bool {
	d := f.secondToll.shoals.breach
	if !f.rescueUnderway() || f.Marks["accepted:"+breachQuest] == 0 || f.Marks[breachWatch] != 0 {
		return false
	}
	n := f.progress(d.Quest)
	if n >= d.Quest.Goal || f.done(breachQuest) {
		return false
	}
	target, task := f.breachTarget()
	dock := f.secondToll.shoals.Launch.Return.Site
	if site != target && (site != dock || !f.onLaunch(f.anchor()) || n < 1 || n > 3) {
		return false
	}
	c.Quest, c.Question, c.Clue = d.Quest.Name, task, ""
	switch {
	case n == 0:
		c.Question, c.Clue = d.Rulings[f.shoalIndex(diveRuling)], d.Plan
		add("breach:west", d.First[0])
		add("breach:east", d.First[1])
	case site == dock:
		if target == site {
			add("breach:land", d.Land)
		} else {
			if f.returningWithTwins() {
				add("breach:back", d.PutIn)
			} else {
				add("breach:back", d.Back)
			}
		}
	case n <= 3:
		if site == d.Dock {
			add("breach:resume", d.Resume)
		} else if f.Marks[provingRisk] >= 10000 {
			add("breach:brace", task)
		} else {
			i := f.shoalIndex(breachFirst)
			if n == 2 {
				i = 1 - i
			}
			c.Clue = d.Load[i]
			if i == 0 {
				add("breach:iska", d.Take[i])
			} else {
				add("breach:nerin", d.Take[i])
			}
		}
	case n <= 5:
		i := f.breachWing()
		c.Question, c.Clue = d.Threat[i], d.Escape
		if f.shoalIndex(breachFirst) == i {
			c.Clue = d.Snare + " " + d.Escape
		}
		add("breach:fight", d.Fight)
	case n == 6:
		c.Question = d.Terms
		add("breach:locker", d.Offer[0])
		add("breach:belt", d.Offer[1])
	}
	add("leave", f.secondToll.shoals.Leave)
	return true
}

func (f *fieldSession) breachReply(site, verb string) {
	if f.inBattle() || !f.near(f.place(site)) {
		return
	}
	valid := false
	f.breachCard(site, &councilCard{}, func(id, _ string) { valid = valid || id == verb })
	if !valid {
		return
	}
	d := f.secondToll.shoals.breach
	switch verb {
	case "breach:west", "breach:east", "breach:resume":
		if verb != "breach:resume" {
			f.Marks[breachFirst] = 1
			if verb == "breach:east" {
				f.Marks[breachFirst] = 2
			}
			f.questItem(d.Quest.Event, 1)
		}
		f.warp(f.place(f.secondToll.shoals.Launch.Return.Site).point)
		f.Facing = point{Z: 1}
		f.seatReedboat()
	case "breach:land", "breach:back":
		if f.returningWithTwins() {
			delete(f.Marks, provingRun)
			f.questItem(f.secondToll.shoals.Jobs[9].Quest.Event, 1)
		}
		f.warpInFormation(f.place(d.Dock).point)
		if verb == "breach:land" {
			delete(f.Marks, provingCover)
			delete(f.Marks, provingRisk)
			f.questItem(d.Quest.Event, 1)
		}
	case "breach:brace":
		f.Marks[provingCover] = 1
		delete(f.Marks, provingRisk)
	case "breach:iska", "breach:nerin":
		f.questItem(d.Quest.Event, 1)
		if f.progress(d.Quest) == 3 {
			delete(f.Marks, provingCover)
			delete(f.Marks, provingRisk)
		}
	case "breach:fight":
		wing := f.breachWing()
		f.Marks[breachWatch] = 3 << (2 * wing)
		for _, id := range breachCrew[2*wing : 2*wing+2] {
			f.revivePatrol(id)
			e := f.foe(id)
			if e == nil {
				f.resetBreach()
				return
			}
			e.Chasing, e.Muster = true, site
			if id == breachCrew[2*wing] && f.shoalIndex(breachFirst) == wing {
				e.Stun = d.Delay
			}
		}
		f.Target = breachCrew[2*wing+1]
		f.dirty = true
		f.Progress.Message = d.Escape
		return
	case "breach:locker", "breach:belt":
		f.Marks[breachFate] = 1
		if verb == "breach:belt" {
			f.Marks[breachFate] = 2
		}
		f.questItem(d.Quest.Event, 1)
	}
	delete(f.Marks, provingHeading)
	_, f.Progress.Message = f.breachTarget()
	f.dirty = true
}

func (f *fieldSession) resetBreach() {
	if f.Marks[breachWatch] == 0 {
		return
	}
	delete(f.Marks, breachWatch)
	f.prepareLightship()
	f.Progress.Message = f.secondToll.shoals.breach.Reset
	f.dirty = true
}
func (f *fieldSession) checkBreachWatch() {
	for i, id := range breachCrew {
		if f.Marks[breachWatch]&(1<<i) != 0 {
			if e := f.foe(id); e == nil || !e.Chasing {
				f.resetBreach()
				return
			}
		}
	}
}
func (f *fieldSession) breachDown(e *foeState, bit int) {
	if f.Marks[breachWatch]&bit == 0 {
		return
	}
	e.Muster = ""
	f.Marks[breachWatch] &^= bit
	f.dirty = true
	if f.Marks[breachWatch] == 0 {
		delete(f.Marks, breachWatch)
		f.questItem(f.secondToll.shoals.breach.Quest.Event, 1)
		_, f.Progress.Message = f.breachTarget()
	}
}

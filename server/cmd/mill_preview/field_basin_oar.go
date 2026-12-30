package main

import (
	"fmt"
	"slices"
)

const (
	oarCut     = "basin_oar"
	oarHook    = "basin_hook"
	oarBalance = "basin_balance"
	oarHauler  = "basin_hauler"
	oarWatch   = "basin:hauling"
	oarBaskets = "basin:baskets"
	oarFate    = "basin:settlement"
	oarMiss    = "basin:sag"
)

type oarOrder struct {
	Jobs                                                                                                                             [3]questDef
	Slot, Lead, Fork, Trace, Which, Retry, Terms, Pull, Escape, Caught, Lost, Rig, Hang, Weigh, Reverse, Ready, TermsEnd, Kept, Home string
	Pool, Chain, Arm, Lit, Start, Other, Score, Worn, Deduce, Duel, Report, Where, Peg, Shift, Pass, Ring, Paid, Ride                [2]string
	FullQuality                                                                                                                      int
}

func (f *fieldSession) initOar(dir string) error {
	var layer struct{ Oar oarOrder }
	if err := f.loadLocalJobs(dir, "basin_oar", "shortOar", &layer); err != nil {
		return err
	}
	d := &layer.Oar
	for i, id := range []string{oarCut, oarHook, oarBalance} {
		q := &d.Jobs[i]
		if q.ID != id || q.After != [3]string{"basin_lights", oarCut, oarHook}[i] || q.NPC != [3]string{"basin_lute", "basin_doss", "basin_lute"}[i] || q.Level != 20 || q.XP != 0 || q.Gold != 0 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReturnNote, q.ReadyLine, q.Benefit}, "") {
			return fmt.Errorf("invalid night freight job %s", id)
		}
		q.Event, q.Goal = "water:"+id, [3]int{2, 1, 3}[i]
	}
	f.secondToll.basin.Oar = *d
	return nil
}

func (f *fieldSession) checkOar() error {
	d := &f.secondToll.basin.Oar
	if d.FullQuality != 3 || d.Jobs[2].Quality != 2 || d.FullQuality >= len(f.economy.Rarities) || slices.Contains([]string{d.Lead, d.Fork, d.Trace, d.Which, d.Retry, d.Terms, d.Pull, d.Escape, d.Caught, d.Lost, d.Rig, d.Hang, d.Weigh, d.Reverse, d.Ready, d.TermsEnd, d.Kept, d.Home}, "") {
		return fmt.Errorf("incomplete freight rules")
	}
	for _, pair := range [][2]string{d.Pool, d.Chain, d.Arm, d.Lit, d.Start, d.Other, d.Score, d.Worn, d.Deduce, d.Duel, d.Report, d.Where, d.Peg, d.Shift, d.Pass, d.Ring, d.Paid, d.Ride} {
		if pair[0] == pair[1] || slices.Contains(pair[:], "") {
			return fmt.Errorf("missing freight option")
		}
	}
	for _, id := range []string{d.Pool[0], d.Pool[1], d.Chain[0], d.Chain[1], d.Arm[0], d.Arm[1], d.Fork} {
		s := f.place(id)
		if s.Kind != "toll" || s.Prop == "" || !f.inBasin(s.point) || len(f.mesh.route(f.place(basinBack).point, s.point)) == 0 {
			return fmt.Errorf("invalid freight site %s", id)
		}
	}
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == oarHauler && p.Opener != nil && p.OwnPace && p.Level == 20 && p.Opener.Radius > interactionReach
	}) {
		return fmt.Errorf("invalid freight thief")
	}
	return f.registerSaltFitting(d.Jobs[2], d.Slot, "ring_2")
}

func (f *fieldSession) oarFull() int {
	if f.Marks[oarBaskets] == 3 {
		return 1
	}
	return 0
}

func (f *fieldSession) oarJob(i int) questDef {
	d := &f.secondToll.basin.Oar
	q := d.Jobs[i]
	side := f.shoalIndex(basinNight)
	full := f.oarFull()
	n := f.progress(q)
	switch i {
	case 0:
		q.Description += " " + d.Lit[side]
		q.To, q.Objective = d.Pool[side], d.Start[side]
		if n == 1 {
			q.To, q.Objective = d.Pool[1-side], d.Other[1-side]
		}
	case 1:
		q.To, q.Objective = d.Chain[1-side], d.Duel[1-side]
		if n >= q.Goal {
			q.Coda = d.Report[full]
		}
	case 2:
		q.To = d.Fork
		if n == 1 {
			q.To = d.Arm[1-side]
			q.Objective = fmt.Sprintf(d.Weigh, 2+full, d.Where[side])
		} else if n == 2 {
			q.Objective = d.Ready
		}
		if f.Marks[oarFate] != 2 {
			q.Keepsake, q.Quality = nil, 0
			q.Coda = d.Paid[full]
		} else {
			if full == 1 {
				q.Quality = d.FullQuality
			}
			q.Coda = d.Kept
		}
		if n < q.Goal {
			q.Coda = ""
		}
	}
	if n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
		if q.Coda != "" {
			q.ReadyLine += " " + q.Coda
		}
	}
	return q
}

func (f *fieldSession) oarBook(book []questDef) []questDef {
	for i, q := range f.secondToll.basin.Oar.Jobs {
		if !f.done(q.After) || f.activeLevel() < q.Level && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
			break
		}
		book = append(book, f.oarJob(i))
	}
	return book
}

func (f *fieldSession) oarPassage(site, verb string) string {
	if !f.done(oarBalance) || f.Marks[oarFate] != 1 || f.Marks[towLoad] != 0 || f.onReedboat(f.anchor()) {
		return ""
	}
	d := &f.secondToll.basin.Oar
	for i, dest := range d.Pool {
		if i != f.shoalIndex(basinNight) && f.oarFull() == 0 {
			continue
		}
		if site == basinBack && verb == [2]string{"oar:mill", "oar:marsh"}[i] {
			return dest
		}
		if site == dest && verb == "oar:home" {
			return basinBack
		}
	}
	return ""
}

func (f *fieldSession) oarCard(site string, c *councilCard, add func(string, string)) bool {
	if !f.done("basin_lights") {
		return false
	}
	d := &f.secondToll.basin.Oar
	side := f.shoalIndex(basinNight)
	full := f.oarFull()
	if f.done(oarBalance) {
		offered := false
		for k, v := range []string{"oar:mill", "oar:marsh", "oar:home"} {
			if f.oarPassage(site, v) != "" {
				c.Clue = d.Lit[side]
				add(v, [3]string{d.Ride[0], d.Ride[1], d.Home}[k])
				offered = true
			}
		}
		return offered
	}
	for i, base := range d.Jobs {
		if !f.done(base.After) || f.done(base.ID) || f.Marks["accepted:"+base.ID] == 0 || f.progress(base) >= base.Goal {
			continue
		}
		q := f.oarJob(i)
		n := f.progress(q)
		if site != q.To {
			if i == 2 && n == 1 && site == d.Arm[side] {
				c.Question, c.Clue = q.Objective, d.Reverse
				add("leave", f.secondToll.basin.Leave)
				return true
			}
			continue
		}
		c.Quest, c.Question = q.Name, q.Objective
		switch {
		case i == 0 && n == 0:
			c.Question, c.Clue = d.Lit[side], d.Score[side]
			add("oar:trace", d.Trace)
		case i == 0:
			c.Question, c.Clue = d.Which, d.Worn[1-side]
			if f.Marks[oarMiss] != 0 {
				c.Clue += " " + d.Retry
			}
			add("oar:west", d.Deduce[0])
			add("oar:east", d.Deduce[1])
		case i == 1:
			c.Clue = d.Terms
			add("oar:pull", d.Pull)
		case n == 0:
			c.Clue = fmt.Sprintf(d.Rig, 2+full, d.Where[side])
			add("oar:hang", d.Hang)
		case n == 1:
			c.Clue = fmt.Sprintf(d.Rig, 2+full, d.Where[side])
			if f.Marks[oarMiss] != 0 {
				c.Clue = d.Shift[1-full]
			}
			add("oar:four", d.Peg[0])
			add("oar:six", d.Peg[1])
		default:
			c.Clue = d.TermsEnd
			add("oar:barge", d.Pass[full])
			add("oar:ring", d.Ring[full])
		}
		add("leave", f.secondToll.basin.Leave)
		return true
	}
	return false
}

func (f *fieldSession) oarReply(site, verb string) {
	if f.inBattle() || !f.near(f.place(site)) {
		return
	}
	valid := false
	f.oarCard(site, &councilCard{}, func(v, _ string) { valid = valid || v == verb })
	if !valid {
		return
	}
	if dest := f.oarPassage(site, verb); dest != "" {
		landing := f.place(dest)
		f.warpInFormation(landing.point)
		f.Progress.Message = landing.Name
		return
	}
	d := &f.secondToll.basin.Oar
	job := 0
	switch verb {
	case "oar:west", "oar:east":
		if verb == [2]string{"oar:west", "oar:east"}[f.shoalIndex(basinNight)] {
			f.oarRetry(site, d.Retry)
			return
		}
	case "oar:pull":
		f.revivePatrol(oarHauler)
		e := f.foe(oarHauler)
		if e == nil {
			return
		}
		e.point = f.place(site).point
		e.point.Z -= 2
		e.Muster, e.Chasing = site, true
		f.Target = oarHauler
		f.Marks[oarWatch] = 1
		f.Progress.Message = d.Terms
		f.dirty = true
		return
	case "oar:hang":
		job = 2
	case "oar:four", "oar:six":
		job = 2
		if verb != [2]string{"oar:four", "oar:six"}[f.oarFull()] {
			f.oarRetry(site, d.Shift[1-f.oarFull()])
			return
		}
	case "oar:barge", "oar:ring":
		job = 2
		f.Marks[oarFate] = 1
		if verb == "oar:ring" {
			f.Marks[oarFate] = 2
		}
	}
	delete(f.Marks, oarMiss)
	f.questItem(d.Jobs[job].Event, 1)
	f.Progress.Message = f.oarJob(job).Objective
}

func (f *fieldSession) oarRetry(site, hint string) {
	f.Marks[oarMiss] = 1
	f.detourHost = site
	f.Progress.Message = hint
	f.dirty = true
}

func (f *fieldSession) oarImpact(e *foeState, clean bool) {
	if f.Marks[oarWatch] != 1 {
		return
	}
	d := &f.secondToll.basin.Oar
	if clean {
		f.Marks[oarWatch] = 3
		e.Stun = max(e.Stun, 4)
		f.Progress.Message = d.Caught
	} else {
		f.Marks[oarWatch] = 2
		f.Progress.Message = d.Lost
	}
	f.dirty = true
}
func (f *fieldSession) oarDown(e *foeState) {
	n := f.Marks[oarWatch]
	if n == 0 {
		return
	}
	e.Muster = ""
	if n == 1 {
		n = 3
	}
	f.Marks[oarBaskets] = n
	delete(f.Marks, oarWatch)
	f.questItem(f.secondToll.basin.Oar.Jobs[1].Event, 1)
	f.Progress.Message = f.secondToll.basin.Oar.Report[f.oarFull()]
}
func (f *fieldSession) oarReset() {
	if f.Marks[oarWatch] == 0 {
		return
	}
	delete(f.Marks, oarWatch)
	f.prepareSaltCeasefire()
	f.Progress.Message = f.secondToll.basin.Oar.Escape
	f.dirty = true
}

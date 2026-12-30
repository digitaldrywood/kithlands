package main

import (
	"fmt"
	"math"
	"slices"
)

const (
	basinTow   = 9
	towLoad    = "basin:load"
	towWet     = "basin:wet"
	towGate    = "basin:gate"
	towBuckets = "basin:scoops"
	towLost    = "basin:lost"
	towDock    = 5
)

type towFamily struct{ Cargo, Name, Line, Ready string }

type basinTowRule struct {
	Lighter                                                                                  basinLighter
	Households                                                                               []towFamily
	Target                                                                                   int
	Leak                                                                                     []float64
	Scrape, Lining, Fender, Clearance, Drag                                                  float64
	Spill, Fresh, Dry, Empty, Returning, Rest, Unload, Count, Home, Bail, Moor, Danger, Lost string
}

type basinTowView struct {
	Load      int    `json:"load"`
	Wet       int    `json:"wet"`
	Delivered int    `json:"delivered"`
	Target    int    `json:"target"`
	Remaining int    `json:"remaining"`
	Family    int    `json:"family"`
	Cargo     string `json:"cargo"`
	Hint      string `json:"hint"`
}

func (f *fieldSession) checkBasinTow() error {
	d := &f.secondToll.basin
	r := &d.Tow
	if r.Target != 4 || len(r.Households) != 2 || len(r.Leak) != 2 || r.Leak[0] <= 0 || r.Leak[0] >= r.Leak[1] || r.Scrape <= 0 || r.Clearance <= 0 || r.Drag <= 0 || r.Drag >= 1 || r.Lining <= 0 || r.Lining >= 1 || r.Fender <= 0 || r.Fender >= 1 {
		return fmt.Errorf("invalid marsh tow")
	}
	if slices.Contains([]string{r.Spill, r.Fresh, r.Dry, r.Empty, r.Returning, r.Rest, r.Unload, r.Count, r.Home, r.Bail, r.Moor, r.Danger, r.Lost}, "") {
		return fmt.Errorf("missing tow instructions")
	}
	for _, h := range r.Households {
		if h.Cargo == "" || h.Name == "" || h.Line == "" || h.Ready == "" {
			return fmt.Errorf("missing tow family")
		}
	}
	arm := d.Basin.Ferry[2]
	steps := d.Jobs[basinTow].Steps
	at := f.place(steps[0].Site).point
	if !arm.inside(at) || steps[towDock].Site != basinLaunch {
		return fmt.Errorf("misplaced tow endpoint")
	}
	for i, r := range d.Basin.Snags[2:] {
		next := f.place(steps[i+1].Site).point
		if !arm.inside(r.point) || !slices.Contains(f.world.Blocks, r) || !f.onReedboat(next) || r.Z <= at.Z || next.Z <= r.Z || len(f.mesh.route(at, next)) == 0 {
			return fmt.Errorf("blocked tow at %s", steps[i+1].Site)
		}
		at = next
	}
	return f.checkLighter()
}

func (f *fieldSession) towStepIndex() int {
	if f.Marks[towLoad] == 0 {
		return 0
	}
	steps := f.secondToll.basin.Jobs[basinTow].Steps
	for n := 1; n < towDock; n++ {
		if f.Marks[towBuckets]&(1<<n) != 0 {
			continue
		}
		stop := f.place(steps[n].Site)
		passed := f.anchor().Z > stop.Z+3
		if n == towDock-1 {
			passed = f.anchor().X > stop.X+3
		}
		if n <= f.Marks[towGate] && passed {
			continue
		}
		return n
	}
	return towDock
}

func (f *fieldSession) towState() *basinTowView {
	d := &f.secondToll.basin
	q := d.Jobs[basinTow].Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return nil
	}
	r := &d.Tow
	n := f.progress(q)
	v := &basinTowView{Family: f.shoalIndex(basinFirst) + 1, Delivered: n, Target: q.Goal, Remaining: q.Goal - n, Load: f.Marks[towLoad], Wet: f.Marks[towWet] / 1000}
	v.Cargo = r.Households[v.Family-1].Cargo
	switch {
	case v.Remaining == 0:
		v.Hint = r.Home
	case f.Marks[towLost] > 0:
		v.Hint = r.Lost
	case f.Marks[lighterMark]&lighterBoth != 0:
		v.Hint = r.Lighter.Fight
	case v.Load == 0 && f.Marks[lighterMark] == lighterHold && v.Delivered == 0:
		v.Hint = r.Lighter.Rest
	case v.Load == 0 && f.Marks[lighterMark] == lighterWon && v.Delivered == 0:
		v.Hint = r.Lighter.Ready
	case v.Load == 0:
		v.Hint = r.Fresh
	case v.Wet >= 80:
		v.Hint = r.Danger
	case f.towStepIndex() == towDock:
		v.Hint = r.Returning
	default:
		v.Hint = d.Jobs[basinTow].Steps[f.towStepIndex()].Task
	}
	return v
}

func (f *fieldSession) towScoop(site string) int {
	return slices.IndexFunc(f.secondToll.basin.Jobs[basinTow].Steps, func(s riverStep) bool { return s.Site == site })
}

func (f *fieldSession) towCard(c *councilCard, site string, add func(string, string)) *councilCard {
	d := &f.secondToll.basin
	r := &d.Tow
	v := f.towState()
	if v == nil || v.Remaining == 0 {
		return nil
	}
	c.Quest = r.Households[v.Family-1].Name
	k := f.towScoop(site)
	s := d.Jobs[basinTow].Steps[k]
	switch k {
	case 0:
		if v.Load > 0 {
			add("moor", r.Moor)
			return c
		}
		if f.Marks[lighterMark]&lighterBoth != 0 {
			return nil
		}
		c.Clue = fmt.Sprintf(r.Count, v.Delivered, v.Target) + " " + r.Empty
		if v.Delivered == 0 {
			switch f.Marks[lighterMark] {
			case lighterPlan:
				f.lighterCard(c, add)
				return c
			case lighterHold:
				c.Clue = r.Lighter.Rest
				add("sling", r.Lighter.Second)
			case lighterWon:
				add("lash", r.Lighter.Load)
				c.Clue = r.Lighter.Ready
			default:
				c.Clue = r.Lighter.Warn + " " + r.Empty
			}
		}
		add("one", s.Choices[0])
		if v.Remaining > 1 {
			add("two", s.Choices[1])
		}
		if v.Delivered == 0 && f.Marks[lighterMark] == 0 {
			add("flatboat", r.Lighter.Check)
		}
	case towDock:
		if v.Load == 0 || f.Marks[towGate] < towDock-1 {
			return nil
		}
		c.Clue = fmt.Sprintf(r.Count, v.Delivered, v.Target)
		add("land", fmt.Sprintf(r.Unload, v.Load))
	default:
		if v.Load == 0 || f.Marks[towGate] < k {
			return nil
		}
		if f.Marks[towBuckets]&(1<<k) != 0 {
			c.Clue = r.Rest
			add("leave", d.Leave)
			return c
		}
		c.Clue = fmt.Sprintf(r.Dry, v.Wet)
		add("bail", r.Bail)
	}
	return c
}

func (f *fieldSession) clearTow() {
	for _, id := range []string{towLoad, towWet, towGate, towBuckets, towLost} {
		delete(f.Marks, id)
	}
}

func (f *fieldSession) towReply(site, verb string) {
	d := &f.secondToll.basin
	q := d.Jobs[basinTow].Quest
	k := f.towScoop(site)
	switch verb {
	case "flatboat", "skiff":
		if verb == "flatboat" {
			f.Marks[lighterMark] = lighterPlan
		} else {
			delete(f.Marks, lighterMark)
		}
		f.detourHost = site
		f.dirty = true
		return
	case "lash":
		if f.Marks[lighterMark] != lighterWon || f.progress(q) > 0 {
			return
		}
		f.clearTow()
		f.Marks[towLoad] = d.Tow.Target
	case "one", "two":
		f.clearTow()
		f.Marks[towLoad] = 1
		if verb == "two" {
			f.Marks[towLoad] = 2
		}
	case "bail":
		f.Marks[towBuckets] |= 1 << k
		delete(f.Marks, towWet)
		delete(f.Marks, towLost)
	case "moor":
		f.clearTow()
	case "land":
		f.questItem(q.Event, f.Marks[towLoad])
		f.clearTow()
		f.warpInFormation(f.place(basinLaunch).point)
	default:
		if !f.boardLighter(verb) {
			return
		}
	}
	f.dirty = true
	f.Progress.Message = f.towState().Hint
}

func (f *fieldSession) takeTowWater(a, next point) {
	d := &f.secondToll.basin
	r := &d.Tow
	load := f.Marks[towLoad]
	if load < 1 || (load > len(r.Leak) && load != r.Target) || len(d.Basin.Ferry) < 3 {
		return
	}
	rate := r.Lighter.Leak
	if load != r.Target {
		rate = r.Leak[load-1]
	}
	scrape := r.Scrape
	if f.Marks[basinFirst] == 1 {
		rate *= r.Lining
	} else {
		scrape *= r.Fender
	}
	gates := d.Basin.Snags[2:]
	if n := f.Marks[towGate]; n >= 0 && n < len(gates) && a.Z < gates[n].Z && next.Z >= gates[n].Z && d.Basin.Ferry[2].inside(next) {
		f.Marks[towGate] = n + 1
	}
	for _, snag := range d.Basin.Snags {
		if math.Abs(next.X-snag.X) <= snag.W/2+r.Clearance && math.Abs(next.Z-snag.Z) <= snag.D/2+r.Clearance {
			rate += scrape
			break
		}
	}
	f.Marks[towWet] += int(math.Round(1000 * a.dist(next) * rate))
	if f.Marks[towWet] < 100000 {
		return
	}
	if load == 1 {
		f.clearTow()
	} else {
		f.Marks[towLoad] = load / 2
		delete(f.Marks, towWet)
	}
	f.dirty = true
	f.Marks[towLost] = 1
	f.Progress.Message = r.Spill
	if load == r.Target {
		f.Progress.Message = r.Lighter.Split
	}
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	beeHunt    = "rowan_watch"
	beeCleared = "bee:clear"
	beeCarry   = "bee:carry"
	beeStep    = "bee:step"
	beeHome    = "bee:home"
	beeMarker  = "rowan_bee"
)

type beeLine struct {
	Lead, Finish, Tip, First, Start, Step, Last, Settled, Ready, Label, Progress, Stand, Seal, Pressed string
	Radius                                                                                             float64
	Runs                                                                                               []struct {
		Foe  string
		Path []point
	}
}

func (d *beeLine) check(f *fieldSession, r wildRegion) error {
	if d.Radius < 1 || d.Radius > 2 || len(d.Runs) != 2 || d.Runs[0].Foe == d.Runs[1].Foe || strings.Count(d.Stand, "%s") != 1 || strings.Count(d.Progress, "%d") != 1 || slices.Contains([]string{d.Lead, d.Finish, d.Tip, d.First, d.Start, d.Step, d.Last, d.Settled, d.Ready, d.Label, d.Seal, d.Pressed}, "") {
		return fmt.Errorf("invalid hive rescue")
	}
	for _, run := range d.Runs {
		if !slices.Contains(r.Hunt.Patrols, run.Foe) || len(run.Path) < 2 || run.Path[len(run.Path)-1] != f.place(r.Steps[0].Site).point {
			return fmt.Errorf("missing hive trail for %s", run.Foe)
		}
		before := f.place(run.Foe + "_ground").point
		for _, p := range run.Path {
			if before.dist(p) <= 2*d.Radius || before.dist(p) > 10 || !f.inHuntDistrict(r, p) || !f.mesh.clear(before, p) {
				return fmt.Errorf("unreachable petals for %s at %v", run.Foe, p)
			}
			before = p
		}
	}
	return nil
}

func (f *fieldSession) freeComb(id string) {
	for i, run := range f.wild.BeeLine.Runs {
		if run.Foe == id && !f.done(beeHunt) {
			if f.Marks == nil {
				f.Marks = make(map[string]int)
			}
			f.Marks[beeCleared] |= 1 << i
			f.dirty = true
		}
	}
}

func (f *fieldSession) recoverCombs() {
	for _, r := range f.wild.BeeLine.Runs {
		if f.Marks["sweep:"+r.Foe] > 0 || slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == r.Foe && e.HP == 0 && e.Respawn > 0 }) {
			f.freeComb(r.Foe)
		}
	}
}

func (f *fieldSession) beeTerms(r wildRegion) (wildHunt, int) {
	h := r.Hunt
	d := &f.wild.BeeLine
	if f.Marks[beeHome] == 3 {
		h.Goal = 2
		h.Finish = d.Finish
		h.Objective = d.Ready
		return h, 2
	}
	h.Story += " " + d.Lead
	return h, f.Marks["hunt:"+h.Host]
}

func (f *fieldSession) combAt(site string) int {
	if f.Marks[beeHunt] == 0 || f.Marks[beeCarry] != 0 || f.done(beeHunt) {
		return 0
	}
	for i, r := range f.wild.BeeLine.Runs {
		if r.Foe+"_ground" == site && (f.Marks[beeCleared]&^f.Marks[beeHome])&(1<<i) != 0 {
			for _, region := range f.wild.Regions {
				if region.Hunt.Host == beeHunt && f.huntStatus(region.Hunt) == "active" {
					return i + 1
				}
			}
		}
	}
	return 0
}

func (f *fieldSession) tipComb(side int) {
	if f.inBattle() {
		return
	}
	f.Marks[beeCarry] = side
	delete(f.Marks, beeStep)
	f.dirty = true
	f.Progress.Message = f.wild.BeeLine.Start
}

func (f *fieldSession) beeSpot() (point, string) {
	d := &f.wild.BeeLine
	side := f.Marks[beeCarry] - 1
	n := f.Marks[beeStep]
	if side < 0 || side >= len(d.Runs) || n < 0 || n >= len(d.Runs[side].Path) {
		return point{}, ""
	}
	path := d.Runs[side].Path
	if n == len(path)-1 {
		return path[n], d.Last
	}
	return path[n], d.Step
}

func (f *fieldSession) walkBees() {
	if f.rider != "" || f.Progress.HP[f.Leader] <= 0 || f.done(beeHunt) || f.inBattle() {
		return
	}
	p, task := f.beeSpot()
	d := &f.wild.BeeLine
	if task == "" || f.anchor().dist(p) > d.Radius {
		return
	}
	f.dirty = true
	f.Marks[beeStep]++
	if _, next := f.beeSpot(); next != "" {
		f.Progress.Message = next
		return
	}
	f.Marks[beeHome] |= 1 << (f.Marks[beeCarry] - 1)
	delete(f.Marks, beeCarry)
	delete(f.Marks, beeStep)
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: "rowan_home"})
	f.Progress.Message = d.Settled
	if f.Marks[beeHome] == 3 {
		f.Progress.Message = d.Ready
	}
}

func (f *fieldSession) beeJournal(row *journalEntry, r wildRegion) {
	d := &f.wild.BeeLine
	if row.Offer || row.Done {
		return
	}
	if row.Ready {
		if f.Marks[beeHome] == 3 {
			row.Progress = fmt.Sprintf(d.Progress, 2)
			row.Description = d.Ready
		}
		return
	}
	if p, task := f.beeSpot(); task != "" {
		row.Objective, row.Label = task, d.Label
		row.Progress = fmt.Sprintf(d.Progress, min(1, f.Marks[beeHome]))
		row.Action = "use:" + r.Steps[0].Site
		if f.inHuntDistrict(r, f.anchor()) {
			row.Beacon = &fieldSite{ID: beeMarker, Name: d.Label, Kind: "search", Prop: "quest", point: p}
		}
		return
	}
	if f.Marks[beeHome] != 0 {
		row.Progress = fmt.Sprintf(d.Progress, 1)
		for i, run := range d.Runs {
			if f.Marks[beeHome]&(1<<i) == 0 {
				stand := f.place(run.Foe + "_ground")
				row.Action, row.Label = "use:"+stand.ID, stand.Name
				if f.Marks[beeCleared]&(1<<i) != 0 {
					row.Objective = fmt.Sprintf(d.Stand, stand.Name)
				}
				return
			}
		}
	}
	if f.Marks[beeCleared] != 0 {
		row.Description = d.First + " " + row.Description
	}
}

func (f *fieldSession) beeSeal(s deltaCrew) bool {
	return s.Site == "sun_garden" && f.done(beeHunt) && f.Marks[beeHome] == 3 && f.Marks[s.Source] == 0
}

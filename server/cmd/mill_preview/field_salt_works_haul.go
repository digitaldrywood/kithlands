package main

import (
	"fmt"
	"slices"
)

const (
	worksCistern = worksPrefix + "mat"
	wetLine      = "works:dragnet"
	hauling      = 1
	haulWon      = 2
)

type wetHaul struct {
	Watch                                                                                             [2]point
	Question, Warning, Quiet, Walk, Pull, Hold, Lost, Won, Take, Bundle, Mirror, Report, Hint, Thanks string
}

func (d wetHaul) check(f *fieldSession) error {
	if slices.Contains([]string{d.Question, d.Warning, d.Quiet, d.Walk, d.Pull, d.Hold, d.Lost, d.Won, d.Take, d.Bundle, d.Mirror, d.Report, d.Hint, d.Thanks}, "") {
		return fmt.Errorf("missing dragnet instructions")
	}
	at := f.place(worksCistern).point
	for i, id := range f.haulFoes() {
		spot := d.Watch[i]
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == id && p.Level == 12 && p.Opener != nil }) || spot.dist(at) > musterRadius || !f.mesh.clear(at, spot) {
			return fmt.Errorf("unreachable dragnet guard %s", id)
		}
	}
	return nil
}

func (f *fieldSession) haulFoes() [2]string {
	return [2]string{f.secondToll.works.thrush.Wing, worksCrawler}
}

func (f *fieldSession) canHaul() bool {
	q := &f.secondToll.works.Jobs[1].Quest
	if f.Marks[wetLine] != 0 || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.progress(*q) != 1 || slices.Contains(f.Progress.HP[:f.Progress.Size], 0) {
		return false
	}
	for i, id := range f.haulFoes() {
		if i == 0 && f.Marks[thrushQuiet] > 0 {
			continue
		}
		e := f.foe(id)
		if e == nil || e.Chasing || e.HP != e.MaxHP || f.Hunting[id] > 0 || f.Contract.owns(id) || f.saltCeasefire(id) {
			return false
		}
	}
	return true
}

func (f *fieldSession) castNet() {
	d := &f.secondToll.works.Haul
	f.rider, f.Scouting, f.pending, f.engaging, f.Target = "", "", "", "", ""
	f.path = nil
	for i, id := range f.haulFoes() {
		if i == 0 && f.Marks[thrushQuiet] > 0 {
			continue
		}
		e := f.foe(id)
		e.point, e.Chasing, e.Muster, e.Timer = d.Watch[i], true, worksCistern, 1.25
		if f.Target == "" {
			f.Target = id
		}
	}
	f.questItem(wetLine, hauling)
	f.Progress.Message = d.Hold
}

func (f *fieldSession) haulStep(ordinary riverStep) riverStep {
	d := &f.secondToll.works.Haul
	switch f.Marks[wetLine] {
	case haulWon:
		return riverStep{Site: worksCistern, Task: d.Won, Line: d.Bundle, Choices: []string{d.Take}}
	case hauling:
		for _, id := range f.haulFoes() {
			if e := f.foe(id); e != nil && e.Muster == worksCistern && e.Chasing {
				return riverStep{Site: worksCistern, Task: d.Hold, Line: d.Hold}
			}
		}
		ordinary.Task = d.Lost
	}
	return ordinary
}

func (f *fieldSession) haulDrop(e *foeState) {
	ids := f.haulFoes()
	if f.Marks[wetLine] != hauling || !slices.Contains(ids[:], e.ID) {
		return
	}
	for i, id := range ids {
		if e.ID == id || i == 0 && f.Marks[thrushQuiet] > 0 {
			continue
		}
		other := slices.IndexFunc(f.Foes, func(o foeState) bool { return o.ID == id && o.Muster == worksCistern && o.HP == 0 })
		if other < 0 {
			return
		}
		f.Foes[other].Muster = ""
	}
	e.Muster = ""
	f.Marks[wetLine] = haulWon
	f.Progress.Message = f.secondToll.works.Haul.Won
}

package main

import (
	"fmt"
	"slices"
)

const rolyMark = "shoal:roly"

const (
	rolyBoots = iota + 1
	rolySound
	rolyLift
	rolyLost
	rolySaved
)

type rolyPawl struct {
	Boots, Found, News, Lead, Plan, Offer, Lost, Retrieved, Record, Ending, Dive string
	Sounding, Lift                                                               [2]riverStep
}

func (d rolyPawl) check(f *fieldSession) error {
	if slices.Contains([]string{d.Boots, d.Found, d.News, d.Lead, d.Dive, d.Plan, d.Offer, d.Lost, d.Retrieved, d.Record, d.Ending}, "") {
		return fmt.Errorf("missing rigger dialogue")
	}
	for i := range d.Sounding {
		for _, s := range []riverStep{d.Sounding[i], d.Lift[i]} {
			if s.Site == "" || f.place(s.Site).ID == "" || s.Line == "" || s.Task == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || s.Correct < 0 || s.Correct >= len(s.Choices) {
				return fmt.Errorf("invalid rigger step at %s", s.Site)
			}
		}
	}
	return nil
}

func (f *fieldSession) rolyOffer(i, n int) string {
	if n != 0 || f.Marks[shoalLitter] != 2 {
		return ""
	}
	d := &f.secondToll.shoals.Litter.Pawl
	if i == 6 && f.Marks[rolyMark] == 0 {
		return d.Boots
	}
	if i == 12 && f.Marks[rolyMark] == rolyBoots {
		return d.Offer
	}
	return ""
}

func (f *fieldSession) reelingPawl() bool {
	return f.Marks[rolyMark] == rolySound || f.Marks[rolyMark] == rolyLift
}

func (f *fieldSession) rolyStep(i, n int, s riverStep) riverStep {
	d := &f.secondToll.shoals.Litter.Pawl
	switch {
	case i == 6 && n == 0 && f.Marks[rolyMark] == rolyBoots:
		s.Line = d.Found
	case i == 12 && n == 0 && f.rolyOffer(i, n) != "":
		s.Line = d.Plan
	case i == 12 && n == 1:
		side := f.shoalIndex(shoalFreight)
		switch f.Marks[rolyMark] {
		case rolySound:
			return d.Sounding[side]
		case rolyLift:
			return d.Lift[side]
		case rolyLost:
			s.Task = d.Lost
		}
	}
	return s
}

func (f *fieldSession) takePawl(i, n int, s riverStep, q questDef) {
	if f.rolyOffer(i, n) == "" || !f.near(f.place(s.Site)) || f.inBattle() {
		return
	}
	if i == 6 {
		f.Marks[rolyMark] = rolyBoots
		f.detourHost = s.Site
		f.Progress.Message = f.secondToll.shoals.Litter.Pawl.Found
	} else {
		f.Marks[rolyMark] = rolySound
		f.questItem(q.Event, 1)
		f.Progress.Message = f.shoalStep(i, 1).Task
	}
	f.dirty = true
}

func (f *fieldSession) haulPawl(q questDef, correct bool) bool {
	if f.inBattle() || !f.near(f.place(f.shoalStep(12, 1).Site)) {
		return false
	}
	switch {
	case !correct:
		f.Marks[rolyMark] = rolyLost
	case f.Marks[rolyMark] == rolySound:
		f.Marks[rolyMark] = rolyLift
	default:
		f.Marks[rolyMark] = rolySaved
		return true
	}
	f.dirty = true
	f.Progress.Message = f.shoalStep(12, f.progress(q)).Task
	return false
}

func (f *fieldSession) rolyStory(q *questDef) {
	if f.Marks[rolyMark] == 0 {
		return
	}
	d := &f.secondToll.shoals.Litter.Pawl
	switch q.ID {
	case "shoal_pitch":
		q.ReadyLine += " " + d.News
	case "shoal_rig":
		if f.Marks[rolyMark] == rolyBoots && f.progress(*q) == 0 {
			q.Description = d.Lead + " " + q.Description
		}
		if f.Marks[rolyMark] == rolySaved {
			q.ReadyLine = d.Retrieved + " " + d.Record + " " + q.ReadyLine
		}
	case "shoal_light":
		if f.Marks[rolyMark] == rolySaved {
			q.ReadyLine += " " + d.Ending
		} else if f.Marks[rolyMark] == rolyLost {
			q.ReadyLine += " " + d.Dive
		}
	}
}

package main

import (
	"fmt"
	"slices"
)

const tidePilotKey = "shoal:tiv"

const (
	pilotLaunched = iota + 1
	pilotCovered
	pilotLanded
	pilotMissed
)

type tidePilot struct {
	Offer, Lead, Waiting, Clear, Miss, Won, Dock, Now, Badge string
	Helpers                                                  [2]string
	Cues                                                     map[string]string
}

func (d tidePilot) check(f *fieldSession) error {
	if slices.Contains([]string{d.Offer, d.Lead, d.Waiting, d.Clear, d.Miss, d.Won, d.Dock, d.Now, d.Badge, d.Helpers[0], d.Helpers[1]}, "") {
		return fmt.Errorf("incomplete trainee rescue")
	}
	for id := range careerCards(f.heroes) {
		if d.Cues[id] == "" {
			return fmt.Errorf("no pilot lesson for %s", id)
		}
	}
	return nil
}

func (f *fieldSession) tidePilotCue() string {
	return f.secondToll.shoals.Canvas.Trainee.Cues[f.hero(f.Lineup[f.Leader]).ClassID]
}

func (f *fieldSession) pilotWindow(m classManeuver) bool {
	watch := f.Marks[canvasWatch]
	e := f.foe(f.Target)
	if m.Reason != "" || !m.Upgraded || watch == 0 || e == nil || !e.Chasing || watch&canvasBit(e.ID) == 0 || f.anchor().dist(f.place(shoalCoast).point) > musterRadius {
		return false
	}
	switch m.class {
	case "cleave":
		return f.guarded(m.Owner)
	case "ward", "anchor", "barrier":
		return liveBlast(e)
	case "leech":
		return f.Progress.HP[m.Owner] < f.member(f.Progress, m.Owner).MaxHP
	case "flame":
		return e.HP*2 < e.MaxHP
	case "chain":
		return e.dist(f.anchor()) >= 6
	case "frost":
		return e.Bind > 0 || e.Stun > 0
	case "song":
		return watch == 3
	case "spring", "oath", "bloom":
		return m.patient >= 0
	}
	return false
}

func (f *fieldSession) tidePilotHint(frame *fieldFrame) {
	state := f.Marks[tidePilotKey]
	if state != pilotLaunched && state != pilotCovered || canvasBit(frame.Target) == 0 {
		return
	}
	for i := range frame.Enemies {
		e := &frame.Enemies[i]
		if e.ID != frame.Target {
			continue
		}
		d := &f.secondToll.shoals.Canvas.Trainee
		if state == pilotCovered {
			if e.Remaining <= 0 && e.DrillHint == "" {
				e.DrillHint = d.Clear
			}
			return
		}
		m := f.readyManeuver()
		ready := f.pilotWindow(m)
		if ready {
			for j := range frame.Skills {
				if s := &frame.Skills[j]; s.ID == m.ID && s.Approach == "" {
					s.Approach = d.Badge
				}
			}
		}
		if e.DrillHint != "" || e.Remaining > 0 {
			return
		}
		if ready {
			e.DrillHint = m.Name + " " + d.Now
		} else {
			e.DrillHint = f.tidePilotCue()
		}
		return
	}
}

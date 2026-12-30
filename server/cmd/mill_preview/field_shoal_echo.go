package main

import (
	"fmt"
	"slices"
)

const (
	openCell  = "tidal:cistern"
	falseBell = "tidal:echo"
	bellHand  = "tidal:watchman"
)

type bellStop struct {
	Site, Task, Line, Action, Warning string
	Enemies                           []string
}

type rainCell struct {
	Guards                                                                 []string
	Knock, Open, Alarm, Clear, Line, Action, Warning, Scales, Home, Record string
	Impact                                                                 int
}

type bellWalk struct {
	Cell                              rainCell
	Wire                              bellWire
	Stops                             []bellStop
	Price                             int
	Hire, Short, Covered, Alone, Rest string
}

func (f *fieldSession) checkBellWalk() error {
	d := &f.secondToll.shoals.Echo
	if err := d.Wire.check(); err != nil {
		return err
	}
	if len(d.Stops) != 3 || d.Price <= 0 || slices.Contains([]string{d.Hire, d.Short, d.Covered, d.Alone, d.Rest}, "") {
		return fmt.Errorf("incomplete bell crossing")
	}
	r := d.Cell
	if len(r.Guards) != 2 || r.Impact <= 0 || slices.Contains([]string{r.Knock, r.Open, r.Alarm, r.Clear, r.Line, r.Action, r.Warning, r.Scales, r.Home, r.Record}, "") {
		return fmt.Errorf("invalid rain well rescue")
	}
	seen := map[string]bool{}
	for i, s := range d.Stops {
		site := f.place(s.Site)
		if site.Kind != "toll" || f.shoalIsland(site.point) != 2 || slices.Contains([]string{s.Line, s.Task, s.Action, s.Warning}, "") || len(s.Enemies) != 1+i/2 {
			return fmt.Errorf("bad signal post %s", s.Site)
		}
		guards := s.Enemies
		if i == 1 {
			guards = slices.Concat(guards, r.Guards)
		}
		for _, id := range guards {
			if seen[id] || id == "" || len(f.rules.Levels) >= 16 && !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
				return p.ID == id && p.Level == 16 && p.dist(site.point) < 22 && f.mesh.clear(p.point, site.point)
			}) {
				return fmt.Errorf("bad signal guard %s", id)
			}
			seen[id] = true
		}
	}
	return nil
}

func (f *fieldSession) bellStop() *bellStop {
	d := &f.secondToll.shoals.Echo
	n := f.Marks[falseBell]
	if n < 1 || n > len(d.Stops) {
		return nil
	}
	return &d.Stops[n-1]
}

func (f *fieldSession) echoDormant(id string) bool {
	s := f.bellStop()
	if s == nil || f.Marks["down:"+id] > 0 || f.Marks["accepted:shoal_call"] == 0 || f.done("shoal_call") {
		return true
	}
	return !slices.Contains(f.signalGuards(s), id)
}

func (f *fieldSession) signalGuards(s *bellStop) []string {
	if f.Marks[openCell] > 0 && s.Site == f.secondToll.shoals.Echo.Stops[1].Site {
		return f.secondToll.shoals.Echo.Cell.Guards
	}
	if f.Marks[bellHand] > 0 && len(s.Enemies) > 1 {
		return s.Enemies[:1]
	}
	return s.Enemies
}

func (f *fieldSession) bellInstruction(s *bellStop) riverStep {
	r := f.secondToll.shoals.Echo.Cell
	if f.Marks[openCell] > 0 && f.Marks[falseBell] == 2 {
		for _, id := range r.Guards {
			if f.Marks["down:"+id] == 0 {
				return riverStep{Site: s.Site, Task: r.Alarm, Line: r.Alarm}
			}
		}
		return riverStep{Site: s.Site, Task: r.Clear, Line: r.Line, Choices: []string{r.Action}}
	}
	step := riverStep{Site: s.Site, Task: s.Task, Line: s.Line, Choices: []string{s.Action}}
	for _, id := range f.signalGuards(s) {
		if f.Marks["down:"+id] == 0 {
			step.Task = s.Warning
			if f.Marks[wellChoice] == wellWire {
				switch id {
				case wirePuller:
					step.Task = f.secondToll.shoals.Crossing.Well.West
				case hookWatch:
					step.Task = f.secondToll.shoals.Crossing.Well.East
				}
			}
			if f.wireLive(id) {
				step.Task += " " + f.secondToll.shoals.Echo.Wire.Next
			}
			step.Line = step.Task
			step.Choices = nil
			return step
		}
	}
	if f.Marks[falseBell] == 2 {
		step.Line += " " + r.Knock
	}
	if f.Marks[falseBell] >= len(f.secondToll.shoals.Echo.Stops) {
		if f.Marks[openCell] > 0 {
			step.Line = r.Scales + " " + step.Line
		}
		return step
	}
	if f.Progress.HP[f.Leader]*5 < f.member(f.Progress, f.Leader).MaxHP*3 && !f.inBattle() && f.near(f.place(s.Site)) {
		bunk := f.shoalGrave(f.anchor())
		pos := f.anchor()
		step.Line += " " + fmt.Sprintf(f.secondToll.shoals.Echo.Rest, bunk.Name, pos.dist(bunk.point), compassDirection(pos, bunk.point))
	}
	if f.Marks[bellCharge] > 0 {
		w := &f.secondToll.shoals.Echo.Wire
		step.Line += " " + w.Left
		step.Choices[0] = w.Risk
		step.Choices = append(step.Choices, fmt.Sprintf(w.Cut, w.Cost))
	}
	return step
}

func (f *fieldSession) canOpenCell() bool {
	return f.Marks[falseBell] == 2 && f.Marks[openCell] == 0 && f.Marks["down:"+hookWatch] > 0
}

func (f *fieldSession) openRainCell() {
	f.questItem(openCell, 1)
	r := f.secondToll.shoals.Echo.Cell
	for _, id := range r.Guards {
		f.revivePatrol(id)
	}
	f.groundWire()
	f.Progress.Message = r.Alarm
}

func (f *fieldSession) advanceBellWalk(k int) {
	d := &f.secondToll.shoals.Echo
	if f.Marks[falseBell] == 0 && k == 1 {
		if f.Gold < d.Price {
			f.Progress.Message = d.Short
			return
		}
		f.Gold -= d.Price
		f.questItem(bellHand, 1)
	}
	if f.Marks[falseBell] > 0 && k == 1 {
		if f.Marks[bellCharge] == 0 || f.Marks[falseBell] >= len(d.Stops) {
			return
		}
		if f.Gold < d.Wire.Cost {
			f.Progress.Message = d.Wire.Short
			return
		}
		f.Gold -= d.Wire.Cost
		f.groundWire()
	}
	f.questItem(falseBell, 1)
	if s := f.bellStop(); s != nil {
		for _, id := range f.signalGuards(s) {
			f.revivePatrol(id)
		}
	} else {
		delete(f.Marks, bellCharge)
		f.questItem(f.secondToll.shoals.Jobs[5].Quest.Event, 1)
	}
	f.Progress.Message = f.shoalStep(5, min(1, f.progress(f.secondToll.shoals.Jobs[5].Quest))).Task
}

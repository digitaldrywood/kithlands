package main

import (
	"fmt"
	"slices"
)

const (
	drawroot    = "drawroot"
	wellGnawer  = "well_gnawer"
	wellBat     = "well_bat"
	wellCleared = "wood:thorns"
	wellState   = "wood:drawroot"
)

type wellCombat struct {
	Phases      []fieldPhase
	Press       []string
	Delay, Stun float64
	Fracture    int
	Strike      string
	drained     []fieldPhase
}

func (f *fieldSession) checkWellCombat() error {
	w := &f.secondToll.wood.WellCombat
	if len(w.Phases) != 3 || len(w.Press) != 3 || w.Delay <= 0 || w.Stun <= 0 || w.Fracture < 1 || w.Fracture >= 100 || w.Strike == "" {
		return fmt.Errorf("invalid Drawroot shaft settings")
	}
	w.drained = slices.Clone(w.Phases)
	last := 101.0
	for i, aim := range []string{"threat", "leader", "self"} {
		p := w.Phases[i]
		if p.Name == "" || p.Release == "" || p.Levy.Aim != aim || p.Levy.Warning == "" || w.Press[i] == "" || p.Threshold <= 0 || p.Threshold >= last || i == 0 && p.Threshold != 100 || p.Frequency < 2 || p.Windup <= 0 || p.Interval <= 0 || p.Radius <= 0 || i == 2 && !p.ResonateOnHit {
			return fmt.Errorf("invalid Drawroot phase %d", i+1)
		}
		last = p.Threshold
		w.drained[i].Windup += w.Delay
		w.drained[i].Levy.Warning = w.Press[i]
		w.drained[i].ResonateOnHit = false
	}
	for _, id := range []string{wellGnawer, wellBat, drawroot} {
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.Level == 20 && f.inWood(p.point) && (id == drawroot && p.Group == "" || id != drawroot && p.Group == "well_thorns" && p.AssistRange > 0)
		}) {
			return fmt.Errorf("missing well patrol %s", id)
		}
	}
	return nil
}

func wellGuardBit(id string) int {
	switch id {
	case wellGnawer:
		return 1
	case wellBat:
		return 2
	}
	return 0
}

func (f *fieldSession) wellGuardsClear() bool {
	return f.Marks["wood:quiet"] > 0 || f.Marks[wellCleared] == 3
}

func (f *fieldSession) wellActive() bool   { return f.Marks[wellState] == 1 }
func (f *fieldSession) wellDefeated() bool { return f.Marks[wellState] == 2 }

func (f *fieldSession) wellDormant(id string) bool {
	if id == drawroot {
		return !f.wellActive()
	}
	bit := wellGuardBit(id)
	return bit != 0 && (f.Marks["wood:quiet"] > 0 || f.Marks[wellCleared]&bit != 0)
}

func (f *fieldSession) prepareWellCombat() {
	if len(f.secondToll.wood.Jobs) == 0 {
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		if f.wellDormant(e.ID) {
			e.HP, e.Chasing, e.Returning = 0, false, false
			e.endWindup()
			if f.Target == e.ID {
				f.Target = ""
			}
		}
	}
}

func (f *fieldSession) wakeWell() bool {
	if !f.done("wood_line") || !f.wellGuardsClear() || f.Marks[wellState] != 0 || f.Marks[woodShaft] < 1 || f.Marks[woodShaft] > 2 || len(f.secondToll.wood.Jobs) == 0 {
		return false
	}
	f.revivePatrol(drawroot)
	if f.foe(drawroot) == nil {
		return false
	}
	f.Marks[wellState] = 1
	return true
}

func (f *fieldSession) wellSpec(id string, s *foeSpec) {
	if id != drawroot {
		return
	}
	w := &f.secondToll.wood.WellCombat
	s.Phases = w.Phases
	if f.Marks[woodShaft] == 1 {
		s.Phases = w.drained
	}
}

func (f *fieldSession) wellImpact(e *foeState, cast string, caught int) {
	if e.ID != drawroot || !f.wellActive() || caught != 0 || e.HP < 2 || f.Marks[woodShaft] != 2 {
		return
	}
	w := &f.secondToll.wood.WellCombat
	if cast != w.Phases[1].Name {
		return
	}
	amount := min(e.HP-1, max(1, e.MaxHP*w.Fracture/100))
	e.HP -= amount
	e.Stun = w.Stun
	f.Progress.Message = fmt.Sprintf(w.Strike, amount)
}

func (f *fieldSession) wellDrop(id string) {
	if id == drawroot && f.wellActive() {
		f.Marks[wellState] = 2
	} else if bit := wellGuardBit(id); bit != 0 {
		f.Marks[wellCleared] |= bit
	}
}

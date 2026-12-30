package main

import (
	"fmt"
	"strings"
)

const (
	bellCharge = "tidal:livewire"
	bankOoze   = "shoal_sour"
	wirePuller = "echoquay_pull"
	hookWatch  = "echoquay_hook"
	ferryman   = "echoquay_voss"
)

type bellWire struct {
	Strike                                                      patrolStrike
	Reach, Pin                                                  float64
	Cost                                                        int
	Spill, Live, Quiet, Cut, Short, Left, Next, Safe, Hit, Risk string
}

func (w *bellWire) check() error {
	if w.Pin != 2 || w.Reach <= w.Pin || w.Cost <= 0 || w.Strike.Name == "" || w.Strike.Radius <= 0 || w.Strike.Windup < 2 || w.Strike.Impact <= 0 || w.Strike.CrowdPower < 0 || !strings.Contains(w.Strike.Warning, "%s") || strings.Count(w.Strike.Warning, "%") != 1 || !strings.Contains(w.Cut, "%d") || strings.Count(w.Cut, "%") != 1 {
		return fmt.Errorf("invalid bell wire")
	}
	for _, text := range []string{w.Spill, w.Live, w.Quiet, w.Short, w.Left, w.Next, w.Safe, w.Hit, w.Risk} {
		if text == "" {
			return fmt.Errorf("missing bell wire clue")
		}
	}
	return nil
}

func wireStop(id string) int {
	switch id {
	case shaleSlug:
		return 1
	case bankOoze:
		return 2
	case wirePuller:
		return 3
	case hookWatch:
		return 4
	case ferryman:
		return 5
	}
	return 0
}

func (f *fieldSession) onBellWire(id string) bool {
	return f.Marks[wellChoice] != wellWire && wireStop(id) > 0 && f.Marks["accepted:shoal_salt"] > 0 && !f.done("shoal_call") && f.Marks[falseBell] < 4
}

func (f *fieldSession) wireLive(id string) bool {
	from := f.Marks[bellCharge]
	return from > 0 && from < wireStop(id) && f.onBellWire(id)
}

func (f *fieldSession) groundWire() {
	delete(f.Marks, bellCharge)
	f.dirty = true
	f.Progress.Message = f.secondToll.shoals.Echo.Wire.Quiet
}

func (f *fieldSession) startWire(e *foeState) bool {
	if !f.wireLive(e.ID) {
		return false
	}
	w := &f.secondToll.shoals.Echo.Wire
	target, far := -1, -1.0
	for i := range f.Progress.Size {
		if f.insideImpact(i, e.point, w.Reach) && e.dist(f.Members[i]) > far {
			target, far = i, e.dist(f.Members[i])
		}
	}
	if target < 0 {
		return false
	}
	s := &w.Strike
	f.markCast(e, s.Name, s.Windup, s.Radius, f.Members[target])
	return true
}

func (f *fieldSession) wireNotice(e *foeState, p patrol) string {
	w := &f.secondToll.shoals.Echo.Wire
	if e.Cast == w.Strike.Name {
		var names []string
		for i := range f.Progress.Size {
			if e.ImpactSlots&(1<<i) != 0 {
				names = append(names, f.impactName(i))
			}
		}
		if len(names) == 0 {
			return w.Safe
		}
		return fmt.Sprintf(w.Strike.Warning, strings.Join(names, ", "))
	}
	if e.Cast == p.Opener.Name && (e.ID == shaleSlug || e.ID == bankOoze) && f.onBellWire(e.ID) {
		return w.Spill
	}
	return ""
}

func (f *fieldSession) wireImpact(e *foeState, p patrol, cast string, caught int) bool {
	w := &f.secondToll.shoals.Echo.Wire
	if cast == w.Strike.Name {
		if caught == 0 {
			f.groundWire()
			e.Status = "Stunned"
			e.Stun = p.Opener.Recovery
		} else {
			f.Progress.Message = w.Hit
			s := p.Opener
			f.markOpeningCast(e, s.Name, s.Windup, s.Radius, f.Members[f.threatTarget(e, 0)])
		}
		return true
	}
	if e.ID == ferryman || p.Opener == nil || cast != p.Opener.Name || !f.onBellWire(e.ID) {
		return false
	}
	spill := e.ID == shaleSlug || e.ID == bankOoze
	if spill && f.impactCount(e.point, w.Pin) > 0 || !spill && caught == 0 {
		return false
	}
	f.Marks[bellCharge] = wireStop(e.ID)
	f.dirty = true
	f.Progress.Message = w.Live
	return false
}

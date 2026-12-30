package main

import "fmt"

const (
	ternTrail  = "tern:trail"
	ternScreen = "tern:screen"
	cableRat   = "tern_rat"
	cableKnife = "tern_cutter"
)

type ternWatch struct {
	Clear, Run, Risk, Earned, Covered, Quiet, East, West string
	Ride, Stay, Offer, Benefit                           string
}

func (f *fieldSession) checkTernWatch() error {
	d := f.secondToll.tern.Watch
	if d.Ride == "" || d.Stay == "" || d.Offer == "" || d.Benefit == "" || d.Clear == "" || d.Run == "" || d.Risk == "" || d.Earned == "" || d.Covered == "" || d.Quiet == "" || d.East == "" || d.West == "" {
		return fmt.Errorf("missing Tern cable instructions")
	}
	for _, id := range []string{d.East, d.West, cableRat, cableKnife} {
		i, e := f.liveFoe(id)
		if e == nil || ((id == cableRat || id == cableKnife) && (e.Level != f.secondToll.tern.Jobs[1].Quest.Level || f.world.Patrols[i].Opener == nil)) {
			return fmt.Errorf("invalid Tern patrol %q", id)
		}
	}
	return nil
}

func ternGuard(id string) bool { return id == cableRat || id == cableKnife }

func (f *fieldSession) cableClear() bool {
	return f.Marks["cleared:"+cableRat] > 0 && f.Marks["cleared:"+cableKnife] > 0
}

func (f *fieldSession) prepareTernWatch() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if !ternGuard(e.ID) {
			continue
		}
		if f.Marks[ternTrail] == 0 || f.Marks["cleared:"+e.ID] > 0 || f.Marks["tern:winter_brake"] >= 2 || f.done("winter_brake") {
			if e.HP > 0 {
				e.disengage()
				e.HP, e.Returning, e.Status = 0, false, ""
			}
			if f.Target == e.ID {
				f.Target, f.Scouting = "", ""
			}
		} else if e.HP <= 0 {
			f.revivePatrol(e.ID)
		}
	}
}

func (f *fieldSession) screenWolf(id string) bool {
	d := &f.secondToll.tern.Watch
	if id != d.West && id != d.East {
		return false
	}
	return f.Marks[ternScreen] > 0 && f.Marks["tern:winter_light"] == 1 && (id == d.West && f.ternLanding() == ternWest || id == d.East && f.ternLanding() == ternEast)
}

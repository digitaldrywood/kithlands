package main

import "fmt"

const (
	ternTrail  = "tern:trail"
	ternPack   = "tern:pack"
	ternFed    = "tern:fed"
	ternScreen = "tern:screen"
	cableRat   = "tern_rat"
	cableKnife = "tern_cutter"
)

type ternWatch struct {
	Sweep struct {
		Name, Warning  string
		Windup, Radius float64
	}
	Edge                                                        [2]string
	Clear, Run, Risk, Earned, Covered, Quiet, East, West        string
	Trail, Warning, Challenge, Bait, Short, Return, QuietReturn string
	Ride, Stay, Offer, Benefit                                  string
}

func (f *fieldSession) checkTernWatch() error {
	d := f.secondToll.tern.Watch
	if d.Edge[0] == "" || d.Edge[1] == "" || d.Trail == "" || d.Warning == "" || d.Challenge == "" || d.Bait == "" || d.Short == "" || d.Return == "" || d.QuietReturn == "" {
		return fmt.Errorf("missing Tern pack directions")
	}
	for _, id := range []string{"wick_west0", "wick_west1", "wick_east0", "wick_east1"} {
		i, e := f.liveFoe(id)
		if e == nil || e.Level != f.secondToll.tern.Jobs[2].Quest.Level || f.world.Patrols[i].Opener == nil {
			return fmt.Errorf("invalid Tern pack %q", id)
		}
	}
	if d.Ride == "" || d.Stay == "" || d.Offer == "" || d.Benefit == "" || d.Clear == "" || d.Run == "" || d.Risk == "" || d.Earned == "" || d.Covered == "" || d.Quiet == "" || d.East == "" || d.West == "" {
		return fmt.Errorf("missing Tern cable instructions")
	}
	for _, id := range []string{d.East, d.West, cableRat, cableKnife} {
		i, e := f.liveFoe(id)
		if e == nil || ((id == cableRat || id == cableKnife) && (e.Level != f.secondToll.tern.Jobs[1].Quest.Level || f.world.Patrols[i].Opener == nil)) {
			return fmt.Errorf("invalid Tern patrol %q", id)
		}
		if id == cableKnife {
			p := f.world.Patrols[i]
			net := d.Sweep
			if net.Name == "" || net.Warning == "" || net.Name == p.Opener.Name || net.Windup <= p.Opener.Windup || net.Radius <= p.Opener.Radius || p.FollowUp == nil || net.Radius >= p.FollowUp.Radius || net.Name == p.FollowUp.Name {
				return fmt.Errorf("invalid Tern net sweep")
			}
		}
	}
	return nil
}

func (f *fieldSession) cableSweep(e *foeState, hook *storyStrike) *storyStrike {
	net := f.secondToll.tern.Watch.Sweep
	if e.Cast == "" {
		if e.HP == 0 || e.Hits != 0 {
			return hook
		}
		if wolf := f.foe(cableRat); wolf == nil || !wolf.Chasing {
			return hook
		}
	} else if e.Cast != net.Name {
		return hook
	}
	s := *hook
	s.Name, s.Warning, s.Windup, s.Radius = net.Name, net.Warning, net.Windup, net.Radius
	return &s
}

func wickBank(id string) int {
	switch id {
	case "wick_west0", "wick_west1":
		return 1
	case "wick_east0", "wick_east1":
		return 2
	}
	return 0
}

func (f *fieldSession) wickQuiet(id string) bool {
	bank := wickBank(id)
	return bank != 0 && (f.Marks[ternPack] != bank || f.done("winter_light") || f.Marks["cleared:"+id] > 0)
}

func (f *fieldSession) wickRoute(line string) string {
	side := 0
	if f.ternLanding() == ternEast {
		side = 1
	}
	return fmt.Sprintf(line, f.secondToll.tern.Watch.Edge[side])
}

func (f *fieldSession) wickRisk() bool {
	return f.Marks[ternTrail] > 0 && f.Marks[ternScreen] == 0
}

func (f *fieldSession) wickSpare() bool {
	meal := f.secondToll.tern.Crossing.Meal
	return f.count(meal) > 0 && f.count(meal) > f.ingredientClaims().needed(meal)
}

func ternGuard(id string) bool { return id == cableRat || id == cableKnife }

func (f *fieldSession) cableClear() bool {
	return f.Marks["cleared:"+cableRat] > 0 && f.Marks["cleared:"+cableKnife] > 0
}

func (f *fieldSession) prepareTernWatch() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if wickBank(e.ID) != 0 {
			if f.wickQuiet(e.ID) {
				e.HP, e.Chasing, e.Returning = 0, false, false
			} else if e.HP == 0 {
				f.revivePatrol(e.ID)
			}
			continue
		}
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

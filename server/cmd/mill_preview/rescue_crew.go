package main

import "strings"

type crewDuty struct {
	point
	Title     string  `json:"title"`
	Supply    string  `json:"supply"`
	Hauling   bool    `json:"hauling"`
	Committed bool    `json:"committed"`
	Range     float64 `json:"range"`
	Relief    int     `json:"relief"`
}

type crewPlace struct {
	point
	Stage string
}

// Pick a clear spot beside the party when a prisoner first joins or
// re-enters from a checkpoint, including saves from before crew movement.
func (f *fieldSession) crewStart() point {
	a := f.anchor()
	for _, off := range []point{{1.4, 0}, {-1.4, 0}, {0, 1.4}, {0, -1.4}} {
		p := a.add(off)
		clear := f.mesh.clear(a, p)
		for i := range f.Progress.Size {
			clear = clear && p.dist(f.Members[i]) >= .85
		}
		if clear {
			return p
		}
	}
	return a
}

func (f *fieldSession) crewDuty(s frontierStep) *crewDuty {
	if !f.Rescue.Active || !s.Escort {
		return nil
	}
	p := f.Rescue.Follower
	if p.Stage != s.ID {
		p = crewPlace{f.crewStart(), s.ID}
	}
	return &crewDuty{point: p.point, Title: s.Assist,
		Supply: f.material(s.Cargo).Name, Hauling: f.Marks["haul:"+s.ID] > 0,
		Committed: f.crewCommitted(s), Range: p.dist(f.anchor()), Relief: s.Relief}
}

func (f *fieldSession) crewCommitted(s frontierStep) bool {
	return f.Marks["posted:"+s.ID] > 0 || f.Rescue.Secured[s.Patrol] || f.inBattle()
}

// Each link names its own leg. An old journal click cannot change a later rescue.
func (f *fieldSession) directCrew(action string) {
	s := f.frontierStage()
	if !f.Rescue.Active || !s.Escort || f.crewCommitted(s) {
		return
	}
	key := "haul:" + s.ID
	switch action {
	case "frontier:crew:haul:" + s.ID:
		if f.Marks[key] == 0 {
			f.questItem(key, 1)
		}
		f.Progress.Message = "Carry " + f.material(s.Cargo).Name + " to the next stop."
	case "frontier:crew:aid:" + s.ID:
		delete(f.Marks, key)
		f.Progress.Message = s.Assist
	default:
		return
	}
	f.dirty = true
}

func (f *fieldSession) pilotLanding(s frontierStep) point {
	at, _ := f.mesh.project(f.place(s.ID).add(point{X: 1.75, Z: .28}))
	return at
}

func (f *fieldSession) walkCrew(dt float64) {
	s := f.frontierStage()
	if !f.Rescue.Active || !s.Escort && !s.Bell {
		return
	}
	a := f.anchor()
	p := &f.Rescue.Follower
	if p.Stage != s.ID {
		*p = crewPlace{f.crewStart(), s.ID}
	}
	// Let the party steer past corners. Seek the leader through the same
	// walkable corridors, stopping short instead of cutting across water.
	if !f.mesh.clear(p.point, a) {
		p.point = f.mesh.approach(p.point, a, dt*5.2)
	} else if d := p.dist(a); d > 2.3 {
		p.point = p.toward(a, min(dt*5.2, d-2.3))
	}
	if e := f.foe(s.Patrol); e != nil && e.Chasing && f.Marks["posted:"+s.ID] == 0 {
		f.questItem("posted:"+s.ID, 1)
		f.dirty = true
	}
}

func (f *fieldSession) crewCover(e *foeState, victim int) int {
	if !f.Rescue.Active || !strings.HasPrefix(e.ID, "cf_") {
		return 0
	}
	s := f.frontierStage()
	p := f.Rescue.Follower
	if !s.Escort || e.ID != s.Patrol || p.Stage != s.ID || f.Marks["haul:"+s.ID] > 0 || p.dist(f.Members[victim]) > 6 || !f.mesh.clear(p.point, f.Members[victim]) {
		return 0
	}
	return s.Relief
}

package main

import (
	"fmt"
	"slices"
)

const (
	yokeWolf  = "yoke_tracker"
	yokeBat   = "yoke_wing"
	yokeGuard = "wood:yoke"
	yokeOffer = 4
)

type woodYoke struct {
	Food, Task, Warning, Empty, Hold, Resume, After string
	Choices                                         [2]string
}

func yokeBit(id string) int {
	switch id {
	case yokeWolf:
		return 1
	case yokeBat:
		return 2
	}
	return 0
}

func (f *fieldSession) checkWoodYoke() error {
	d := &f.secondToll.wood
	y := d.Yoke
	site := f.place(d.Jobs[1].Steps[0].Site)
	if f.material(y.Food).Use != "Eat" || slices.Contains([]string{y.Task, y.Warning, y.Empty, y.Hold, y.Resume, y.After, y.Choices[0], y.Choices[1]}, "") {
		return fmt.Errorf("missing yoke defense")
	}
	seen := 0
	for _, p := range f.world.Patrols {
		if bit := yokeBit(p.ID); bit != 0 {
			if p.Level != 20 || !p.OwnPace || p.Opener == nil || p.FollowUp == nil || p.dist(site.point) > musterRadius || !f.mesh.clear(site.point, p.point) {
				return fmt.Errorf("invalid yoke defender %s", p.ID)
			}
			seen |= bit
		}
	}
	if seen != 3 {
		return fmt.Errorf("missing yoke defenders")
	}
	return nil
}

func (f *fieldSession) spareYokeFood() bool {
	item := f.secondToll.wood.Yoke.Food
	return f.count(item) > 0 && f.count(item) > f.ingredientClaims().needed(item)
}

func (f *fieldSession) yokeStep() riverStep {
	d := &f.secondToll.wood
	y := &d.Yoke
	s := riverStep{Site: d.Jobs[1].Steps[0].Site, Task: y.Task, Line: y.Warning, Choices: y.Choices[:]}
	if f.Marks[yokeGuard] != yokeOffer {
		s.Task, s.Line, s.Choices = y.Hold, y.Resume, []string{d.Leave}
	} else if !f.spareYokeFood() {
		s.Line += " " + y.Empty
		s.Choices = s.Choices[:1]
	}
	return s
}

func (f *fieldSession) defendYoke(site string, k int) {
	d := &f.secondToll.wood
	if f.Marks[yokeGuard] != yokeOffer || f.inBattle() || f.departed() || site != d.Jobs[1].Steps[0].Site || !f.near(f.place(site)) || k < 0 || k >= len(d.Yoke.Choices) {
		return
	}
	if k == 1 && (!f.spareYokeFood() || !f.take(d.Yoke.Food, 1)) {
		return
	}
	f.Marks[yokeGuard] = 3
	if k == 1 {
		f.Marks[yokeGuard] = 2
	}
	f.rider = ""
	for _, id := range []string{yokeWolf, yokeBat} {
		if f.Marks[yokeGuard]&yokeBit(id) == 0 {
			continue
		}
		f.revivePatrol(id)
		if e := f.foe(id); e != nil {
			e.Muster, e.Chasing = site, true
			f.Target = id
		}
	}
	f.Progress.Message = d.Yoke.Hold
	f.dirty = true
}

func (f *fieldSession) yokeDrop(bit int) {
	if f.Marks[yokeGuard]&bit == 0 {
		return
	}
	f.Marks[yokeGuard] &^= bit
	if f.Marks[yokeGuard] == 0 {
		delete(f.Marks, yokeGuard)
		f.Progress.Message = f.secondToll.wood.Yoke.After
	}
}

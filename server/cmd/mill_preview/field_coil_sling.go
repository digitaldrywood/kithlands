package main

import (
	"fmt"
	"slices"
)

const coilCopperMark = "sow:wire"

const (
	copperSaved = iota + 1
	copperBurnt
	copperGround
	copperScreen
)

type coilCopper struct {
	Reach, Windup                                                        float64
	Lead, Crew, Rush, Shot, Saved, Burnt, Pinned, Choice, Ground, Screen string
}

func (d *coilCopper) check(s storyStrike) error {
	if d.Reach <= s.Reach || d.Reach > pursuitRange || d.Windup < s.Windup || slices.Contains([]string{d.Lead, d.Crew, d.Rush, d.Shot, d.Saved, d.Burnt, d.Pinned, d.Choice, d.Ground, d.Screen}, "") {
		return fmt.Errorf("incomplete copper relay")
	}
	return nil
}

func (f *fieldSession) savingCopper() bool {
	if f.Marks[coilCopperMark] != 0 || f.relayRoute() == nil {
		return false
	}
	j, n := f.sowCurrent()
	return j != nil && j.Quest.ID == coilQuest && n == 1
}

func (f *fieldSession) noteCopper(outcome int) {
	if f.savingCopper() {
		f.Marks[coilCopperMark] = outcome
		f.dirty = true
	}
}

func (f *fieldSession) coilAttacker(e *foeState) int {
	target, count := -1, 0
	reach := f.secondToll.coal.Sounding.Copper.Reach
	for i := range f.Progress.Size {
		if e.Threat[i] <= 0 || !f.insideImpact(i, e.point, reach) {
			continue
		}
		count++
		if target < 0 || e.dist(f.Members[i]) > e.dist(f.Members[target]) {
			target = i
		}
	}
	if count < 2 {
		return -1
	}
	return target
}

func (f *fieldSession) crossfireShot(e *foeState) bool {
	d := &f.secondToll.coal.Sounding
	if e.Hits != 2 || e.HP*100 > e.MaxHP*d.SlingBelow || !f.savingCopper() {
		return false
	}
	i := f.coilAttacker(e)
	if i < 0 {
		return false
	}
	if e.Bind > 0 || f.tauntLeft(e) > 0 {
		e.Hits++
		f.Progress.Message = d.Copper.Pinned
		return false
	}
	e.Hits++
	f.markCast(e, d.Sling.Name, d.Copper.Windup, d.Sling.Radius, f.Members[i])
	return true
}

func (f *fieldSession) screenedRelay(id string) bool {
	return relayEnemy(id) >= 3 && f.Marks[coilCopperMark] == copperScreen && f.Marks[relayProgress] == relayEast
}

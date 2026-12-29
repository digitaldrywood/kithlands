package main

import (
	"fmt"
	"slices"
)

const (
	draftQuest    = "coal_draft"
	pressureRoute = "sow:pressure"
	pressureCaps  = "sow:caps"
	pressureKills = "sow:brood"
	cinderback    = "sow_cinder"
	pitchLarva    = "sow_slug"
)
const (
	pressureWalk = iota + 1
	pressureBurst
	pressureBled
	pressureClear
)

type pressureDef struct {
	Caps                                      [3]point
	Radius                                    float64
	Meal, Step, Slip, Hunt, Switch, Cap, Nest string
	Side, End                                 [2]string
}
type pressureView struct {
	Safe   [3]point `json:"safe"`
	Hot    [3]point `json:"hot"`
	Next   int      `json:"next"`
	Radius float64  `json:"radius"`
}

func broodBit(id string) int {
	switch id {
	case cinderback:
		return 1
	case pitchLarva:
		return 2
	}
	return 0
}
func (d *pressureDef) check(f *fieldSession) error {
	if d.Radius < 1 || d.Radius > 2 || f.material(d.Meal).ID == "" || slices.Contains([]string{d.Step, d.Slip, d.Hunt, d.Switch, d.Cap, d.Nest, d.Side[0], d.Side[1], d.End[0], d.End[1]}, "") {
		return fmt.Errorf("invalid boiler pressure")
	}
	for i, at := range d.Caps {
		flip := at
		flip.Z = d.Caps[1-i%2].Z
		if i > 0 && d.Caps[i-1].X-at.X < 2*d.Radius || at.dist(flip) < 2*d.Radius || !f.inCoal(at) || !f.mesh.clear(at, flip) {
			return fmt.Errorf("invalid bleed cap %d", i)
		}
	}
	var group string
	found := 0
	for _, p := range f.world.Patrols {
		bit := broodBit(p.ID)
		if bit == 0 {
			continue
		}
		if p.Level != 18 || p.Group == "" || group != "" && group != p.Group || !f.inCoal(p.point) || p.Opener == nil {
			return fmt.Errorf("invalid brood %s", p.ID)
		}
		group = p.Group
		found |= bit
	}
	if found != 3 {
		return fmt.Errorf("missing brood")
	}
	return nil
}

func (f *fieldSession) pressureView() *pressureView {
	if f.Marks[pressureRoute] != pressureWalk || !f.inCoal(f.anchor()) {
		return nil
	}
	d := &f.secondToll.coal.Sounding.Pressure
	v := &pressureView{Radius: d.Radius, Safe: d.Caps, Hot: d.Caps, Next: min(2, max(0, f.Marks[pressureCaps]))}
	for i := range v.Hot {
		v.Hot[i].Z = d.Caps[1-i%2].Z
	}
	if (f.Seed>>4)&1 != 0 {
		v.Safe, v.Hot = v.Hot, v.Safe
	}
	return v
}

func (f *fieldSession) pressureBeacon(v *pressureView) *fieldSite {
	d := &f.secondToll.coal.Sounding.Pressure
	if v != nil {
		return &fieldSite{ID: sowPrefix + "cap", Name: d.Cap, Kind: "search", Prop: "quest", point: v.Safe[v.Next]}
	}
	if f.Marks[pressureRoute] == pressureBurst {
		for _, id := range []string{cinderback, pitchLarva} {
			if e := f.foe(id); e != nil {
				return &fieldSite{ID: sowPrefix + "brood", Name: d.Nest, Kind: "search", Prop: "quest", point: e.point}
			}
		}
	}
	return nil
}

func (f *fieldSession) pressureStep(s riverStep) riverStep {
	d := &f.secondToll.coal.Sounding.Pressure
	switch f.Marks[pressureRoute] {
	case pressureWalk:
		next := min(2, max(0, f.Marks[pressureCaps]))
		side := (next + int((f.Seed>>4)&1)) % 2
		s.Task = fmt.Sprintf(d.Step, next+1, d.Side[side]) + " " + d.Switch
	case pressureBurst:
		kills := 0
		if f.Marks[pressureKills] != 0 {
			kills = 1
		}
		s.Task = fmt.Sprintf(d.Hunt, kills) + " " + d.Switch
	}
	return s
}

func (f *fieldSession) openPressure(mode int) {
	if f.inBattle() || f.Marks[pressureRoute] == mode {
		return
	}
	f.Marks[pressureRoute] = mode
	if mode == pressureWalk {
		f.prepareSow()
	} else {
		for _, id := range []string{cinderback, pitchLarva} {
			if f.Marks[pressureKills]&broodBit(id) == 0 {
				f.revivePatrol(id)
			}
		}
	}
	f.dirty = true
	f.Progress.Message = f.pressureStep(riverStep{}).Task
}

func (f *fieldSession) clearPressure(mode int) {
	j := &f.secondToll.coal.Sounding.Jobs[2]
	f.Marks[pressureRoute] = mode
	f.questItem(j.Quest.Event, 1)
	f.Progress.Message = j.Steps[2].Task
}

func (f *fieldSession) stepCaps(before point) {
	pos := f.anchor()
	if f.departed() || pos.dist(before) > 1 {
		return
	}
	v := f.pressureView()
	if v == nil {
		return
	}
	for _, at := range v.Hot {
		if pos.dist(at) <= v.Radius && before.dist(at) > v.Radius && v.Next > 0 {
			f.Marks[pressureCaps] = v.Next - 1
			f.dirty = true
			f.Progress.Message = f.secondToll.coal.Sounding.Pressure.Slip + " " + f.pressureStep(riverStep{}).Task
			return
		}
	}
	if pos.dist(v.Safe[v.Next]) > v.Radius {
		return
	}
	if v.Next+1 == len(v.Safe) {
		f.clearPressure(pressureBled)
		return
	}
	f.Marks[pressureCaps] = v.Next + 1
	f.dirty = true
	f.Progress.Message = f.pressureStep(riverStep{}).Task
}

func (f *fieldSession) broodDrop(id string, p *lootPile) {
	mask := broodBit(id)
	if mask == 0 || f.Marks[pressureRoute] != pressureBurst || f.Marks[pressureKills]&mask != 0 {
		return
	}
	f.Marks[pressureKills] |= mask
	f.dirty = true
	if f.Marks[pressureKills] == 3 {
		f.clearPressure(pressureClear)
		p.Items = append(p.Items, f.lootMaterial(f.secondToll.coal.Sounding.Pressure.Meal, 1))
	}
}

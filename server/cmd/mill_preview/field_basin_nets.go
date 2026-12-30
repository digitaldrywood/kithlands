package main

import (
	"fmt"
	"slices"
)

const (
	netWatch  = "basin:net"
	netBypass = "basin_bypass_hook"
	netArcher = "basin_reed_bow"
	netCutter = "basin_reed_hook"
)

const (
	netWest = 1 << iota
	netBow
	netEast
	netScreen
	netRush
)

type basinNets struct {
	Prize, Line, Rush, Front, Release, Behind string
	Guard, Tells                              [4]string
}

func (f *fieldSession) checkBasinNets() error {
	d := &f.secondToll.basin
	a := &d.Nets
	if f.material(a.Line).ID == "" || f.material(a.Prize).ID == "" || slices.Contains([]string{a.Rush, a.Front, a.Release, a.Behind}, "") || slices.Contains(a.Guard[:], "") || slices.Contains(a.Tells[:], "") {
		return fmt.Errorf("missing net watch choices")
	}
	j := d.Jobs[2]
	for _, id := range []string{netBypass, netArcher, netCutter} {
		pin := j.Steps[1].Site
		if id != netBypass {
			pin = j.Reverse[0].Site
		}
		if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.OwnPace && p.Level == j.Quest.Level && p.Opener != nil && p.Opener.Warning != "" && p.dist(f.place(pin).point) < 3 && f.mesh.clear(p.point, f.place(pin).point) && (id == netBypass || p.Group == "basin_reed" && p.AssistRange >= 10)
		}) {
			return fmt.Errorf("unsafe net watch %s", id)
		}
	}
	return nil
}

func netBit(id string) int {
	switch id {
	case netBypass:
		return netWest
	case netArcher:
		return netBow
	case netCutter:
		return netEast
	}
	return 0
}

func (f *fieldSession) netDormant(id string) bool {
	bit := netBit(id)
	return bit != 0 && f.Marks[netWatch]&bit == 0
}

func (f *fieldSession) postNet(watch int) {
	f.Marks[netWatch] = watch
	for _, id := range []string{netBypass, netArcher, netCutter} {
		if watch&netBit(id) != 0 {
			f.revivePatrol(id)
		}
	}
	f.dirty = true
}

func (f *fieldSession) netWarning() (string, string) {
	d := &f.secondToll.basin.Nets
	watch := f.Marks[netWatch]
	i := 0
	switch {
	case watch == netScreen:
		return d.Front, d.Behind
	case watch&(netEast|netBow) == netEast|netBow:
		i = 3
	case watch&netEast != 0:
		i = 2
	case watch&netBow != 0:
		i = 1
	}
	return d.Guard[i], d.Tells[i]
}

func (f *fieldSession) netDrop(e *foeState, p *lootPile) bool {
	bit := netBit(e.ID)
	if bit == 0 || f.Marks[netWatch]&bit == 0 {
		return false
	}
	d := &f.secondToll.basin.Nets
	remaining := f.Marks[netWatch] &^ bit
	if bit != netBow {
		p.Items = append(p.Items, f.lootMaterial(d.Line, 1))
	}
	if remaining == netRush {
		p.Items = append(p.Items, f.lootMaterial(d.Prize, 1))
		remaining = 0
	}
	if remaining == 0 {
		delete(f.Marks, netWatch)
	} else {
		f.Marks[netWatch] = remaining
	}
	f.dirty = true
	return true
}

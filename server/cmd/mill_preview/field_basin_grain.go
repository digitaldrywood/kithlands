package main

import (
	"fmt"
	"slices"
)

const (
	grainWatch  = "basin:grain"
	grainFull   = "basin:full"
	grainHook   = "basin_flail"
	grainArcher = "basin_chaff"
	grainChief  = "basin_shear"
	grainLeft   = 1
	grainRight  = 2
	grainLast   = 4
	grainCrew   = grainLeft | grainRight
)

type basinGrain struct {
	Prize, Warn, Lighten, Kept, Lost string
	Bank, Gate                       riverStep
}

func (f *fieldSession) checkGrain() error {
	b := &f.secondToll.basin
	a := &b.Grain
	j := b.Jobs[basinGrist]
	if len(j.Steps[0].Choices) != 2 || f.material(a.Prize).ID == "" || slices.Contains([]string{a.Warn, a.Lighten, a.Kept, a.Lost, a.Bank.Task, a.Bank.Line, a.Gate.Task, a.Gate.Line}, "") {
		return fmt.Errorf("incomplete grain convoy")
	}
	for _, id := range []string{grainHook, grainArcher, grainChief} {
		site := f.place(a.Bank.Site)
		if id == grainChief {
			site = f.place(a.Gate.Site)
		}
		if site.Kind != "toll" || site.Prop != "Planks" || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && p.OwnPace && p.Level == j.Quest.Level && p.dist(site.point) < 4 && f.mesh.clear(p.point, site.point) && (id == grainChief || p.Group == "basin_grain" && p.AssistRange >= 10)
		}) {
			return fmt.Errorf("unsafe grain guard %s at %s", id, site.ID)
		}
	}
	return nil
}

func grainBit(id string) int {
	switch id {
	case grainHook:
		return grainLeft
	case grainArcher:
		return grainRight
	case grainChief:
		return grainLast
	}
	return 0
}

func (f *fieldSession) grainDormant(id string) bool {
	bit := grainBit(id)
	return bit != 0 && f.Marks[grainWatch]&bit == 0
}

func (f *fieldSession) millGate() {
	f.Marks[grainWatch] = grainLast
	f.revivePatrol(grainChief)
	f.dirty = true
}

func (f *fieldSession) haulGrain(keep bool) {
	if keep {
		f.Marks[grainFull] = 1
		f.Marks[grainWatch] = grainCrew
		f.revivePatrol(grainHook)
		f.revivePatrol(grainArcher)
		return
	}
	delete(f.Marks, grainFull)
	f.millGate()
	f.prepareSaltCeasefire()
}

func (f *fieldSession) grainDrop(e *foeState, p *lootPile) bool {
	bit := grainBit(e.ID)
	if bit == 0 || f.Marks[grainWatch]&bit == 0 {
		return false
	}
	f.Marks[grainWatch] &^= bit
	if bit == grainLast {
		delete(f.Marks, grainWatch)
		if f.Marks[grainFull] == 1 {
			p.Items = append(p.Items, f.lootMaterial(f.secondToll.basin.Grain.Prize, 2))
		}
	} else if f.Marks[grainWatch] == 0 {
		f.millGate()
	}
	f.dirty = true
	return true
}

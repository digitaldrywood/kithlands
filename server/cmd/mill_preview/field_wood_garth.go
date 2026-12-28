package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

const (
	woodBatch = "wood:batch"
	woodSmoke = "wood:smoke"
)

type orchardGarth struct {
	Seconds       int
	Clock         string
	Loss, Batches []string
	Stores        map[string]int
	recipes       [2]fieldRecipe
}

type woodGarthView struct {
	Smoke int  `json:"smoke"`
	Batch int  `json:"batch"`
	Stall bool `json:"stall"`
}

func (f *fieldSession) checkGarth() error {
	g := &f.secondToll.wood.Garth
	if g.Seconds <= 0 || g.Clock == "" || len(g.Loss) != 2 || slices.Contains(g.Loss, "") || len(g.Batches) != 2 || g.Batches[0] == g.Batches[1] {
		return fmt.Errorf("invalid garth")
	}
	stores := map[string]int{}
	for i, id := range g.Batches {
		n := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == id })
		if n < 0 {
			return fmt.Errorf("unknown orchard recipe %s", id)
		}
		r := f.economy.Recipes[n]
		if len(r.Needs) < 2 || f.material(r.Output).ID == "" {
			return fmt.Errorf("invalid orchard recipe %s", id)
		}
		g.recipes[i] = r
		for ingredient, count := range r.Needs {
			stores[ingredient] += count
		}
	}
	if !maps.Equal(stores, g.Stores) {
		return fmt.Errorf("orchard stores do not cover both recipes")
	}
	return nil
}

func (f *fieldSession) garthState() woodGarthView {
	return woodGarthView{Smoke: max(0, int(math.Ceil(float64(f.Marks[woodSmoke])/1000-f.Elapsed))), Batch: f.Marks[woodBatch], Stall: f.done("wood_basket")}
}

func (f *fieldSession) garthStep(i, n int) riverStep {
	d := &f.secondToll.wood
	j := d.Jobs[i]
	s := j.Steps[n]
	switch i {
	case 13:
		if n == 2 {
			left := f.garthState().Smoke
			if left == 0 {
				return j.Reverse[0]
			}
			s.Task += " " + fmt.Sprintf(d.Garth.Clock, left)
		}
	case 14:
		if f.Marks[woodRoute] == 2 {
			return j.Reverse[n]
		}
	case 15:
		if n > 0 && f.Marks[woodBatch] == 2 {
			return j.Reverse[n-1]
		}
	case 16:
		if f.Marks[woodBatch] == 2 {
			return j.Reverse[n]
		}
	}
	return s
}

func (f *fieldSession) garthText(i int, q *questDef) {
	if i == 14 {
		q.Description += " " + f.secondToll.wood.Garth.Loss[woodBank(0, f.Marks[woodRoute])]
	}
}

func (f *fieldSession) garthWork(i, n int) bool {
	g := &f.secondToll.wood.Garth
	switch {
	case i == 13 && (n == 1 || n == 2):
		if n == 2 && f.garthState().Smoke > 0 {
			delete(f.Marks, woodSmoke)
			return true
		}
		f.Marks[woodSmoke] = int(math.Ceil(f.Elapsed*1000)) + 1000*g.Seconds
		if n == 2 {
			f.Progress.Message = f.garthStep(i, n).Task
			return false
		}
	case i >= 15 && n == 2:
		k := f.Marks[woodBatch] - 1
		if k < 0 || k >= len(g.recipes) {
			return false
		}
		r := g.recipes[k]
		if i == 15 {
			f.give(r.Output, 1)
		} else {
			for id, amount := range r.Needs {
				f.give(id, amount)
			}
		}
	}
	return true
}

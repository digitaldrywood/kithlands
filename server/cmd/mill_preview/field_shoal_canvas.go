package main

import (
	"fmt"
	"slices"
)

const (
	canvasBait  = "shoal:bait"
	canvasWatch = "shoal:pursuit"
	canvasWon   = "shoal:canvas"
	canvasSpent = "shoal:frayed"
	canvasTorch = "shoal_torch"
	canvasDog   = "shoal_towdog"
)

type canvasPursuit struct {
	Item, Offer, Need, Task, Warning, Joined, Won, Lost, Board, Frayed string
	Shift                                                              [2]string
}

func canvasBit(id string) int {
	switch id {
	case canvasTorch:
		return 1
	case canvasDog:
		return 2
	}
	return 0
}

func (f *fieldSession) checkCanvas() error {
	d := f.secondToll.shoals.Canvas
	if f.material(d.Item).Use != "Eat" || slices.Contains([]string{d.Offer, d.Need, d.Task, d.Warning, d.Joined, d.Won, d.Lost, d.Board, d.Frayed, d.Shift[0], d.Shift[1]}, "") {
		return fmt.Errorf("invalid coast pursuit")
	}
	pier := f.place(shoalCoast)
	seen := 0
	for _, p := range f.world.Patrols {
		if bit := canvasBit(p.ID); bit != 0 {
			if p.Level != 18 || p.Opener == nil || !f.mesh.clear(pier.point, p.point) || pier.dist(p.point) > 8 {
				return fmt.Errorf("invalid coast ambush %s", p.ID)
			}
			seen |= bit
		}
	}
	if seen != 3 {
		return fmt.Errorf("missing coast ambush")
	}
	return nil
}

func (f *fieldSession) spareBait() bool {
	item := f.secondToll.shoals.Canvas.Item
	return f.count(item) > 0 && f.count(item) > f.ingredientClaims().needed(item)
}

func (f *fieldSession) canvasStep(n int, s riverStep) riverStep {
	d := &f.secondToll.shoals.Canvas
	switch n {
	case 0:
		s.Choices = append(slices.Clip(s.Choices), d.Offer)
	case 1:
		switch {
		case f.Marks[canvasWatch] != 0:
			s.Task = d.Joined
		case f.Marks[canvasBait] != 0:
			s.Task = d.Task
			s.Line = d.Warning
		case f.Marks[canvasWon] != 0:
			s.Line = d.Won + " " + s.Line
		}
	}
	return s
}

func (f *fieldSession) chaseFlag() {
	d := &f.secondToll.shoals.Canvas
	if f.Marks[canvasBait] > 0 {
		pier := f.place(shoalCoast)
		if f.anchor().dist(pier.point) > 8 || f.inBattle() || f.departed() {
			return
		}
		delete(f.Marks, canvasBait)
		f.Marks[canvasWatch] = 3
		f.rider = ""
		for _, id := range []string{canvasDog, canvasTorch} {
			f.revivePatrol(id)
			if e := f.foe(id); e != nil {
				e.Chasing = true
				e.Muster = shoalCoast
				e.Timer = 1
			}
		}
		f.Target = canvasTorch
		f.Progress.Message = d.Joined
		f.dirty = true
	}
	watch := f.Marks[canvasWatch]
	if watch == 0 {
		return
	}
	for _, id := range []string{canvasTorch, canvasDog} {
		if watch&canvasBit(id) == 0 {
			continue
		}
		if e := f.foe(id); e == nil || !e.Chasing || f.departed() {
			f.abandonCanvas()
			f.Progress.Message = d.Lost
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) abandonCanvas() {
	if f.Marks[canvasWatch] == 0 {
		return
	}
	delete(f.Marks, canvasWatch)
	f.prepareLightship()
	f.dirty = true
}

func (f *fieldSession) takeCanvas(bit int) {
	watch := f.Marks[canvasWatch]
	if watch&bit == 0 {
		return
	}
	f.dirty = true
	if watch &^= bit; watch != 0 {
		f.Marks[canvasWatch] = watch
		return
	}
	delete(f.Marks, canvasWatch)
	f.Marks[canvasWon] = 1
	f.Progress.Message = f.secondToll.shoals.Canvas.Won
}

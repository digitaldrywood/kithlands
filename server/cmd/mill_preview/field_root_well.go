package main

import (
	"fmt"
	"slices"
)

const (
	wellDepthMark = "wood:well_depth"
	upperCage     = woodPrefix + "winchlift"
	lowerCage     = woodPrefix + "basketlift"
)

type rootWell struct {
	Descend, Ascend, Sealed, Dial, Tipped, Blocked, Slot string
	Swings, Slates, Gifts, Ends, Advantages              []string
	Heights                                              []int
}

func (f *fieldSession) belowWell(p point) bool { return f.secondToll.wood.Wood.Bounds.inside(p) }

func (f *fieldSession) checkRootWell() error {
	d := &f.secondToll.wood
	w := d.Well
	for _, pair := range [][]string{w.Swings, w.Slates, w.Gifts, w.Ends, w.Advantages} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing well alternative")
		}
	}
	if !f.belowWell(f.place(lowerCage).point) || f.belowWell(f.place(upperCage).point) || len(w.Heights) != 2 || slices.Contains([]string{w.Descend, w.Ascend, w.Sealed, w.Dial, w.Tipped, w.Blocked, w.Slot}, "") || f.place(upperCage).Kind != "toll" || f.place(lowerCage).Kind != "toll" {
		return fmt.Errorf("incomplete well")
	}
	for i, h := range w.Heights {
		if h < 1 || h > 7 || f.material(w.Gifts[i]).ID == "" {
			return fmt.Errorf("invalid well setting")
		}
	}
	q := d.Jobs[25].Quest
	if q.Keepsake == nil || len(q.Keepsake.Affixes) != 2 {
		return fmt.Errorf("missing Drawroot reward")
	}
	f.economy.Drops.QuestSlots[q.ID] = w.Slot
	return nil
}

func (f *fieldSession) graftSide() int { return clampWellSide(f.Marks["wood:graft"]) }
func clampWellSide(mark int) int       { return min(1, max(0, mark-1)) }

func (f *fieldSession) wellDepth() int {
	if depth, ok := f.Marks[wellDepthMark]; ok {
		return depth
	}
	if f.Marks["wood:strokes"] > 0 {
		return f.Marks[legacyWoodWater]
	}
	return 0
}

func (f *fieldSession) rootStep(i, n int, s riverStep) riverStep {
	w := f.secondToll.wood.Well
	machine := clampWellSide(f.Marks[woodShaft])
	switch i {
	case 21:
		if n < 2 {
			s.Line += " " + w.Swings[f.woodIndex()]
		}
		if n == 1 {
			s.Correct = f.woodIndex()
		}
	case 22:
		if n > 0 {
			s.Line += " " + w.Slates[machine]
		}
		if n == 2 {
			s.Correct = machine
		}
	case 23:
		if n < 2 {
			s.Line += " " + fmt.Sprintf(w.Dial, f.wellDepth(), w.Heights[machine])
		}
	case 25:
		if n == 0 {
			s.Line += " " + w.Advantages[machine]
		}
	}
	return s
}

func (f *fieldSession) rootWork(i, n, k int, s riverStep) bool {
	w := f.secondToll.wood.Well
	retry := func(message string) bool {
		f.detourHost = s.Site
		f.Progress.Message = message
		if message != "" {
			f.Marks["retry:"+s.Site] = 1
		}
		return false
	}
	switch {
	case i == 22 && n == 0:
		if k == 0 {
			f.Marks["wood:quiet"] = 1
			f.prepareWellCombat()
		}
	case i == 22 && n == 1:
		if !f.wellGuardsClear() {
			return retry(w.Blocked)
		}
	case i == 23 && n == 1:
		water := f.wellDepth()
		if k == 1 {
			water = max(0, water-2)
		} else {
			water += 3
		}
		f.Marks["wood:strokes"]++
		if water > 7 {
			f.Marks[wellDepthMark] = 0
			return retry(w.Tipped)
		}
		f.Marks[wellDepthMark] = water
		if water != w.Heights[clampWellSide(f.Marks[woodShaft])] {
			return retry("")
		}
	case i == 24 && n == 2:
		f.Marks["wood:graft"] = k + 1
		f.give(w.Gifts[k], 2)
	case i == 25 && n == 0:
		if !f.wellActive() && !f.wakeWell() {
			return retry(s.Retry)
		}
	case i == 25 && n == 1:
		if !f.wellDefeated() {
			return retry(s.Retry)
		}
	case k != s.Correct:
		return retry(s.Retry)
	}
	return true
}

package main

import (
	"fmt"
	"slices"
)

const (
	quietStride = "shoal:boards"
	saltWatch   = "shoal:watch"
	saltAlarm   = "shoal:alarm"
)

type chalkBoard struct {
	point
	Name, Task string
}

type shoalBoards struct {
	Boards                                                 []chalkBoard
	Radius                                                 float64
	Choice, Alarm, Noise, Fight, Back, Missed, Safe, Clear string
}

func (r shoalBoards) check(f *fieldSession) error {
	if len(r.Boards) != 3 || r.Radius <= 0 || r.Radius > 2 || slices.Contains([]string{r.Choice, r.Alarm, r.Noise, r.Fight, r.Back, r.Missed, r.Safe, r.Clear}, "") {
		return fmt.Errorf("invalid Shale Bank crossing")
	}
	for i, b := range r.Boards {
		if b.Name == "" || b.Task == "" || f.shoalIsland(b.point) != 2 || i > 0 && b.X <= r.Boards[i-1].X {
			return fmt.Errorf("invalid quiet board %d", i)
		}
	}
	if len(f.rules.Levels) >= 16 {
		mask := 0
		for _, p := range f.world.Patrols {
			if bit := saltWatchBit(p.ID); bit != 0 && p.Level == 16 && p.Group == "shale_watch" && p.AssistRange >= 8 && p.dist(r.Boards[2].point) < 7 {
				mask |= bit
			}
		}
		if mask != 3 {
			return fmt.Errorf("unlinked Shale Bank sentries")
		}
	}
	return nil
}

func saltWatchBit(id string) int {
	switch id {
	case "shoal_decoy":
		return 1
	case "shoal_barker":
		return 2
	}
	return 0
}

func (f *fieldSession) nextBoard() *chalkBoard {
	i := f.Marks[quietStride] - 1
	boards := f.secondToll.shoals.Crossing.Boards
	if i < 0 || i >= len(boards) {
		return nil
	}
	return &boards[i]
}

func (f *fieldSession) quietStep(a, b point) {
	board := f.nextBoard()
	if board == nil || f.departed() {
		return
	}
	r := &f.secondToll.shoals.Crossing
	if closestOnSegment(a, b, board.point).dist(board.point) <= r.Radius {
		f.questItem(quietStride, 1)
		f.Progress.Message = f.shoalStep(3, 1).Task
	} else if a.X <= board.X+r.Radius && b.X > board.X+r.Radius && f.shoalIsland(b) == 2 {
		f.Progress.Message = r.Missed + " " + board.Name
	}
}

func (f *fieldSession) sampleHeld() bool {
	return f.Marks[saltWatch] > 0 || f.nextBoard() != nil
}

func (f *fieldSession) saltCrossingCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shoals
	if len(d.Jobs) < 4 || f.Marks[saltWatch] == 0 || site != d.Jobs[3].Steps[0].Site {
		return false
	}
	c.Quest, c.Clue = d.Jobs[3].Quest.Name, d.Crossing.Noise
	add("muffle", d.Crossing.Back)
	add("leave", d.Leave)
	return true
}

func (f *fieldSession) saltCrossingReply(site, verb string) {
	d := &f.secondToll.shoals
	if len(d.Jobs) < 4 || site != d.Jobs[3].Steps[0].Site || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	switch verb {
	case "alarm":
		if i, n := f.shoalCurrent(site); i != 3 || n != 0 || f.Marks[saltAlarm] != 0 {
			return
		}
		f.questItem(d.Jobs[3].Quest.Event, 1)
		f.questItem(saltWatch, 3)
		f.questItem(saltAlarm, 1)
		for _, p := range f.world.Patrols {
			if saltWatchBit(p.ID) != 0 {
				f.revivePatrol(p.ID)
			}
		}
	case "muffle":
		if f.Marks[saltWatch] == 0 {
			return
		}
		delete(f.Marks, saltWatch)
		f.questItem(quietStride, 1)
		f.prepareLightship()
	}
	f.Progress.Message = f.shoalStep(3, 1).Task
}

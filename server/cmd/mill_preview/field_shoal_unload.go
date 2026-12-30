package main

import (
	"fmt"
	"slices"
)

const (
	unloadStage = "shoal:unload"
	unloadAid   = "shoal:deckhand"
)

type unloadShift struct {
	Lead, Offer, Help, Back, End, Winch, Warning, Credit, Stopped string
	Stations                                                      [2]riverStep
}

func (f *fieldSession) checkUnload() error {
	d := &f.secondToll.shoals
	for i, h := range d.Unload {
		if slices.Contains([]string{h.Lead, h.Offer, h.Help, h.Back, h.End, h.Winch, h.Warning, h.Credit, h.Stopped}, "") {
			return fmt.Errorf("incomplete dock shift %d", i)
		}
		for n, s := range h.Stations {
			if s.Site != d.Lightship.Belay.Lines[i].Stages[n+1].Site || s.Line == "" || s.Task == "" || s.Retry == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || s.Correct < 0 || s.Correct >= len(s.Choices) {
				return fmt.Errorf("invalid unload station %s", s.Site)
			}
		}
	}
	return nil
}

func (f *fieldSession) dockShift() *unloadShift {
	return &f.secondToll.shoals.Unload[f.shoalIndex(shoalFirst)]
}

func (f *fieldSession) deckhand() *unloadShift {
	i := f.Marks[unloadAid] - 1
	if i < 0 || i >= len(f.secondToll.shoals.Unload) {
		return nil
	}
	return &f.secondToll.shoals.Unload[i]
}

func (f *fieldSession) unloadStep(n int, s riverStep) riverStep {
	h := f.dockShift()
	switch n {
	case 0:
		if f.Marks[tidePilotKey] == pilotLanded {
			d := f.secondToll.shoals.Canvas.Trainee
			s.Line = d.Dock
			s.Choices = d.Helpers[:]
			return s
		}
		if f.Marks[canvasWon] > 0 {
			s.Line += " " + f.secondToll.shoals.Canvas.Shift[f.shoalIndex(shoalFirst)]
			return s
		}
		s.Line += " " + h.Offer
		s.Choices = append(slices.Clip(s.Choices), h.Help)
	case 2:
		if stage := f.belayMark(unloadStage); stage > 0 {
			s = h.Stations[stage-1]
			s.Choices = append(slices.Clip(s.Choices), h.Back)
		}
	}
	return s
}

func (f *fieldSession) unloadTurn(s riverStep, k int) {
	stage := f.belayMark(unloadStage)
	delete(f.Marks, "retry:"+s.Site)
	switch {
	case k == 2:
		delete(f.Marks, unloadStage)
	case stage == 1:
		f.Marks[unloadStage] = 2
	case stage == 2:
		delete(f.Marks, unloadStage)
		f.Marks[unloadAid] = 1 + f.shoalIndex(shoalFirst)
	}
	f.dirty = true
	f.Progress.Message = f.shoalStep(11, 2).Task
}

func (f *fieldSession) guardHelper(id string) *unloadShift {
	if h := f.deckhand(); h != nil && f.done("shoal_hold") && f.secondToll.shoals.Lightship.Belay.Lines[f.Marks[unloadAid]-1].Guard == id {
		return h
	}
	return nil
}

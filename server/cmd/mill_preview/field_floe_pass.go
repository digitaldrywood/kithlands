package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	iceFixed = 8 + iota
	iceOpen
	iceSound
	iceRead
)

type icePass struct {
	Posts, Ways        []string
	Sound, Fixed, Open utilityStop
	Tests              []utilityStop
	Faults             [][]string
	Land               string
	stops              [2][6]utilityStop
}

func (p *icePass) check(f *fieldSession) error {
	if len(p.Posts) != 2 || p.Posts[0] == p.Posts[1] || len(p.Ways) != 2 || len(p.Tests) != 2 || len(p.Faults) != 2 || len(p.Sound.Choices) != 1 || len(p.Fixed.Choices) != 1 || len(p.Open.Choices) != 2 || p.Land == "" {
		return fmt.Errorf("incomplete glacier crossing")
	}
	for i, id := range p.Posts {
		if f.place(id).Kind != "utility" || p.Ways[i] == "" || len(p.Tests[i].Choices) != 3 || len(p.Faults[i]) != 3 || slices.Contains(p.Faults[i][1:], "") {
			return fmt.Errorf("invalid glacier post %q", id)
		}
		text := strings.NewReplacer("{far}", f.place(p.Posts[1-i]).Name, "{way}", p.Ways[i])
		for n, step := range []utilityStop{p.Fixed, p.Open, p.Sound, p.Tests[i], p.Tests[i], p.Tests[i]} {
			step.Value = iceFixed + n
			step.Site = id
			step.Question = text.Replace(step.Question)
			step.Clue = text.Replace(step.Clue)
			answers := step.Choices
			step.Choices = make([]string, len(answers))
			offset := max(0, step.Value-iceRead)
			for j := range answers {
				step.Choices[j] = text.Replace(answers[(j+offset)%len(answers)])
			}
			p.stops[i][n] = step
		}
	}
	return nil
}

func (p *icePass) stop(f *fieldSession, q questDef, side int) utilityStop {
	state := iceSound
	turn := f.Marks[q.Event+":turn"]
	fixed := f.Marks[q.Event+":screws"]
	switch {
	case fixed == 3:
		state = iceOpen
	case fixed&(1<<side) != 0:
		state = iceFixed
	case f.Marks[q.Event+":sound"] == side+1:
		state = iceRead + int((uint64(f.Seed)%3+uint64(turn)+uint64(side))%3)
	}
	s := p.stops[side][state-iceFixed]
	s.Revision = turn
	return s
}

func (p *icePass) resolve(f *fieldSession, q questDef, side int, s utilityStop, choice int) {
	switch s.Value {
	case iceFixed:
		f.detourHost = ""
		f.Progress.Message = s.Clue
		return
	case iceOpen:
		f.detourHost = ""
		if choice == 0 {
			dest := f.place(p.Posts[1-side])
			f.warpInFormation(dest.point)
			f.Progress.Message = strings.ReplaceAll(p.Land, "{far}", dest.Name)
		}
		return
	case iceSound:
		f.Marks[q.Event+":sound"] = side + 1
	default:
		delete(f.Marks, q.Event+":sound")
		answer := (choice + s.Value - iceRead) % 3
		if answer != 0 {
			f.Progress.Message = p.Faults[side][answer]
			f.detourHost = ""
			return
		}
		f.Marks[q.Event+":screws"] |= 1 << side
	}
	f.Progress.Message = p.stop(f, q, side).Question
}

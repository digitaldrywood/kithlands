package main

import (
	"fmt"
	"slices"
)

const (
	chairSpan = "shoal:span"
	chairHaul = "shoal:haul"
	chairStop = "shoal:stop"
)

type towWitness struct {
	Bag, Check, Proof string
	Keep, Sign        []string
	Right, Correct    int
}

type rescueBrake struct {
	Lead, Unchecked, Saved, File                                string
	Witnesses                                                   []towWitness
	Pull                                                        [2]int
	Controls                                                    [2]string
	Stops, Calls                                                [2]string
	Task, Distance, Calm, Solo, Crew, Jam, Caught, Landed, Walk string
}

func (d *rescueBrake) check(j coalJob) error {
	if len(d.Witnesses) != 2 || slices.Contains([]string{d.Lead, d.Unchecked, d.Saved, d.File}, "") {
		return fmt.Errorf("missing tow witnesses")
	}
	for _, w := range d.Witnesses {
		if w.Bag == "" || w.Check == "" || w.Proof == "" || len(w.Keep) != 2 || len(w.Sign) != 2 || w.Right < 0 || w.Right >= 2 || w.Correct < 0 || w.Correct >= 2 || slices.Contains(w.Keep, "") || slices.Contains(w.Sign, "") {
			return fmt.Errorf("invalid tow testimony")
		}
	}
	if len(j.Steps) != 5 || j.Steps[2].Site != j.Steps[4].Site || len(j.Steps[2].Choices) != 2 || d.Pull[0] != 2 || d.Pull[1] != 3 || slices.Contains(d.Controls[:], "") || slices.Contains(d.Stops[:], "") || slices.Contains(d.Calls[:], "") || slices.Contains([]string{d.Task, d.Distance, d.Calm, d.Solo, d.Crew, d.Jam, d.Caught, d.Landed, d.Walk}, "") {
		return fmt.Errorf("invalid rescue brake")
	}
	return nil
}

func (f *fieldSession) chairCrew() string {
	cradle := f.place(f.secondToll.shoals.Jobs[7].Steps[2].Site)
	for i, p := range f.Members[:f.Progress.Size] {
		if i != f.Leader && f.Progress.HP[i] > 0 && cradle.dist(p) <= interactionReach*2 {
			return f.hero(f.Lineup[i]).Name
		}
	}
	return ""
}

func (f *fieldSession) chairActive() bool {
	return f.Marks[chairSpan] == 1 || f.Marks[chairSpan] == 2
}

func (f *fieldSession) chairDistance() int {
	span := 2 * f.secondToll.shoals.Brake.Pull[1]
	if hauled := f.Marks[chairHaul]; hauled > 0 && hauled < span {
		return span - hauled
	}
	return span
}

func (f *fieldSession) chairStep(s riverStep) riverStep {
	d := &f.secondToll.shoals
	b := &d.Brake
	s.Site = d.Jobs[7].Steps[2].Site
	s.Task = b.Task
	stage := f.Marks[chairSpan] - 1
	call := b.Calm
	if f.chairDistance() == 2*b.Pull[1] {
		call = b.Calls[stage]
	}
	s.Line = fmt.Sprintf(b.Distance, b.Stops[stage], f.chairDistance()) + " " + call + " "
	if crew := f.chairCrew(); crew != "" {
		s.Line += fmt.Sprintf(b.Crew, crew)
	} else {
		s.Line += b.Solo
	}
	switch f.Marks[chairStop] {
	case 1:
		s.Task = b.Jam
	case 2:
		s.Task = b.Caught
	}
	s.Choices = []string{b.Controls[0], b.Controls[1], b.Walk}
	return s
}

func (f *fieldSession) pullChair(site string, k int) bool {
	b := &f.secondToll.shoals.Brake
	f.dirty = true
	delete(f.Marks, chairStop)
	if k == 2 {
		delete(f.Marks, chairSpan)
		delete(f.Marks, chairHaul)
		f.Progress.Message = f.shoalStep(7, 3).Task
		return false
	}
	pull := b.Pull[k]
	if f.chairDistance() == 2*b.Pull[1] {
		if f.Marks[chairSpan] == 1 {
			pull++
		} else {
			pull--
		}
	}
	left := f.chairDistance() - pull
	if left == -1 && f.chairCrew() != "" {
		left = 0
		f.Marks[chairStop] = 2
	}
	switch {
	case left < 0:
		delete(f.Marks, chairHaul)
		f.Marks[chairStop] = 1
	case left > 0:
		f.Marks[chairHaul] = 2*b.Pull[1] - left
	default:
		delete(f.Marks, chairHaul)
		if f.Marks[chairSpan] == 2 {
			delete(f.Marks, chairStop)
			return true
		}
		f.Marks[chairSpan] = 2
	}
	f.detourHost = site
	f.Progress.Message = f.shoalStep(7, 3).Task
	return false
}

const (
	towTaken  = "shoal:tow-bag"
	towSigned = "shoal:tow-signed"
)

func (f *fieldSession) towWitness() *towWitness {
	i := f.Marks[shoalEvidence] - 1
	list := f.secondToll.shoals.Brake.Witnesses
	if i < 0 || i >= len(list) {
		return nil
	}
	return &list[i]
}

func (f *fieldSession) towFiled() bool {
	w := f.towWitness()
	return w != nil && f.Marks[towTaken] == w.Right+1 && f.Marks[towSigned] == f.Marks[shoalEvidence]
}

func (f *fieldSession) towStep(n int, s riverStep) riverStep {
	w := f.towWitness()
	if w == nil {
		return s
	}
	b := f.secondToll.shoals.Brake
	switch n {
	case 2:
		s.Line += " " + b.Lead
	case 3:
		s.Line = w.Bag
		s.Choices = append(slices.Clip(s.Choices), w.Keep...)
	case 4:
		switch f.Marks[towTaken] {
		case 0:
		case w.Right + 1:
			s.Line = w.Check
			s.Choices = w.Sign
			s.Correct = w.Correct
		default:
			s.Line += " " + b.Unchecked
		}
	}
	return s
}

package main

import (
	"fmt"
	"math"
)

type gardenBowls struct {
	sideBrief
	Card          jobPrompt
	Scents, Bowls []jobPrompt
	Trained       string
}
type gardenWasps struct {
	sideAttire
	Forks   []jobPrompt
	Satchel jobPrompt
	Seconds float64
}
type bowlView struct {
	Dressed int `json:"dressed"`
	Leaf    int `json:"leaf"`
}
type waspView struct {
	Feeding   [2]float64 `json:"feeding"`
	Recovered bool       `json:"recovered"`
}

func (f *fieldSession) initGardenSide(dir string) error {
	var d struct {
		Home  string `json:"garden_side"`
		Bowls gardenBowls
		Wasps gardenWasps
	}
	if err := f.loadLocalJobs(dir, "garden_side", "garden_side", &d); err != nil {
		return err
	}
	b, w := &d.Bowls, &d.Wasps
	if d.Home != f.apiary.Home || b.Previous != f.apiary.Quests[1].ID || w.Previous != f.swarm.Quests[0].ID || b.Level != 3 || w.Level != 5 || len(b.Card.Choices) != 3 || len(b.Scents) != 3 || len(b.Bowls) != 3 || b.Trained == "" || w.Slot != "head" || w.Display == "" || w.Form == "" || len(w.Forks) != 2 || w.Seconds < 5 {
		return fmt.Errorf("invalid garden jobs")
	}
	stops := b.Bowls
	for i := range b.Scents {
		stops = append(stops, b.scent(i))
	}
	if err := f.addSide(&localSide{home: d.Home, host: b.Host, previous: b.Previous, quest: b.homelandJob, task: b.task, advance: b.advance, state: b.state, pay: b.pay}, stops...); err != nil {
		return err
	}
	return f.addSide(&localSide{home: d.Home, host: w.Host, previous: w.Previous, quest: w.homelandJob, task: w.task, advance: w.advance, state: w.state, pay: w.pay}, append(w.Forks, w.Satchel)...)
}
func (b *gardenBowls) scent(i int) jobPrompt {
	p := b.Card
	p.Correct, p.Line, p.Hint = i, b.Scents[i].Line, b.Scents[i].Hint
	return p
}
func (b *gardenBowls) state(f *fieldSession) any {
	return bowlView{Dressed: f.Marks[b.ID], Leaf: f.Marks[b.Card.Site]}
}
func (b *gardenBowls) task(f *fieldSession, _ string) jobStep {
	if i := f.Marks[b.Card.Site] - 1; i >= 0 && i < len(b.Bowls) {
		return jobStep{jobPrompt: b.Bowls[i], mode: "dress", index: i}
	}
	for j := range 3 {
		i := (j + int(uint64(f.Seed)%3)) % 3
		if f.Marks[b.ID]&(1<<i) == 0 {
			return jobStep{jobPrompt: b.scent(i), mode: "smell", index: i}
		}
	}
	return f.jobFinish(&b.homelandJob, b.Host)
}
func (b *gardenBowls) advance(f *fieldSession, m jobStep, _ int) string {
	if m.mode == "smell" {
		f.questItem(b.Card.Site, m.index+1)
	} else {
		delete(f.Marks, b.Card.Site)
		f.questItem(b.ID, 1<<m.index)
	}
	return ""
}
func (b *gardenBowls) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	return sideRecipe(f, q, b.Trained)
}

func (w *gardenWasps) view(f *fieldSession) waspView {
	v := waspView{Recovered: f.Marks[w.Satchel.Site] > 0}
	for i, p := range w.Forks {
		v.Feeding[i] = max(0, f.Refill[p.Site]-f.Elapsed)
	}
	return v
}
func (w *gardenWasps) state(f *fieldSession) any { return w.view(f) }
func (w *gardenWasps) task(f *fieldSession, requested string) jobStep {
	v := w.view(f)
	if v.Recovered {
		return f.jobFinish(&w.homelandJob, w.Host)
	}
	left := max(v.Feeding[0], v.Feeding[1])
	next := -1
	for i, p := range w.Forks {
		if v.Feeding[i] <= 0 && (next < 0 || p.Site == requested) {
			next = i
		}
	}
	p := w.Satchel
	mode := "lift"
	if next >= 0 {
		p = w.Forks[next]
		mode = "bait"
	} else {
		left = min(v.Feeding[0], v.Feeding[1])
	}
	if left > 0 {
		p.Task = fmt.Sprintf("%s · %ds", p.Task, int(math.Ceil(left)))
	}
	return jobStep{jobPrompt: p, mode: mode, index: f.Marks[w.ID]}
}
func (w *gardenWasps) advance(f *fieldSession, m jobStep, _ int) string {
	if m.mode == "bait" {
		f.Refill[m.Site] = f.Elapsed + w.Seconds
		f.questItem(w.ID, 1)
	} else {
		for _, p := range w.Forks {
			delete(f.Refill, p.Site)
		}
		f.questItem(m.Site, 1)
	}
	return ""
}

package main

import "fmt"

type galleryWhisper struct {
	sideBrief
	Plates                              []jobPrompt
	Bench, Drape                        jobPrompt
	Echo, Quiet, Retry, Public, Private string
	Choose                              []string
}
type galleryMasks struct {
	sideAttire
	Table, Ledger    jobPrompt
	Hooks            []jobPrompt
	Directions, Swap string
	Outcomes         []string
}
type whisperView struct {
	Front int  `json:"front"`
	Rear  int  `json:"rear"`
	Route int  `json:"route"`
	Hung  bool `json:"hung"`
}
type maskView struct {
	Holding int `json:"holding"`
	Hung    int `json:"hung"`
	Rule    int `json:"rule"`
}

func (f *fieldSession) initGallerySide(dir string) error {
	var d struct {
		Home    string `json:"gallery_side"`
		Whisper galleryWhisper
		Masks   galleryMasks
	}
	if err := f.loadLocalJobs(dir, "gallery_side", "gallery_side", &d); err != nil {
		return err
	}
	w, m := &d.Whisper, &d.Masks
	if d.Home != f.testimony.Home || w.Previous != f.testimony.Quests[1].ID || m.Previous != f.hearing.Quests[0].ID || w.Level != 3 || m.Level != 5 || len(w.Plates) != 2 || len(w.Choose) != 2 || w.Echo == "" || w.Quiet == "" || w.Retry == "" || w.Public == "" || w.Private == "" || len(m.Hooks) != 3 || len(m.Outcomes) != 2 || len(m.Table.Choices) != 3 || len(m.Ledger.Choices) != 2 || m.Form == "" || m.Display == "" || m.Slot != "head" || m.Swap == "" || m.Directions == "" {
		return fmt.Errorf("invalid gallery jobs")
	}
	for i := range w.Plates {
		w.Plates[i].Hint = w.Plates[i].Line
	}
	m.Table.Hint = m.Directions
	m.Ledger.Hint = m.Ledger.Line
	if err := f.addSide(&localSide{home: d.Home, previous: w.Previous, host: w.Host, quest: w.homelandJob, task: w.task, advance: w.advance, state: w.state}, append(w.Plates, w.Bench, w.Drape)...); err != nil {
		return err
	}
	return f.addSide(&localSide{home: d.Home, previous: m.Previous, host: m.Host, quest: m.homelandJob, task: m.task, advance: m.advance, state: m.state, pay: m.pay}, append(m.Hooks, m.Table, m.Ledger)...)
}
func (w *galleryWhisper) view(f *fieldSession) whisperView {
	return whisperView{Front: f.Marks[w.Plates[0].Site], Rear: f.Marks[w.Plates[1].Site], Route: f.Marks[w.ID], Hung: f.Marks[w.Bench.Site] > 0}
}
func (w *galleryWhisper) state(f *fieldSession) any { return w.view(f) }
func (w *galleryWhisper) task(f *fieldSession, requested string) jobStep {
	v := w.view(f)
	rev := f.Marks["adjust:"+w.ID]
	if v.Route == 1 || v.Hung {
		return f.jobFinish(&w.homelandJob, w.Host)
	}
	if v.Route == 2 {
		if f.Marks[w.Drape.Site] == 0 {
			return jobStep{jobPrompt: w.Drape, mode: "drape"}
		}
		p := w.Bench
		p.Task = w.Choose[1]
		return jobStep{jobPrompt: p, mode: "hang"}
	}
	next := -1
	for i, p := range w.Plates {
		if requested == p.Site {
			next = i
			break
		}
		if f.Marks[p.Site] == 0 && next < 0 {
			next = i
		}
	}
	if next >= 0 {
		return jobStep{jobPrompt: w.Plates[next], mode: "set", index: rev, anyChoice: true}
	}
	p := w.Bench
	if v.Front == v.Rear {
		p.Line = w.Echo
		if v.Front == 2 {
			p.Line = w.Quiet
		}
		p.Choices = []string{w.Retry}
		return jobStep{jobPrompt: p, mode: "reset", index: rev}
	}
	p.Line += " " + w.Public + " " + w.Private
	p.Choices = w.Choose
	return jobStep{jobPrompt: p, mode: "decide", index: rev, anyChoice: true}
}
func (w *galleryWhisper) advance(f *fieldSession, m jobStep, i int) string {
	switch m.mode {
	case "set":
		f.Marks[m.Site] = i + 1
	case "reset":
		for _, p := range w.Plates {
			delete(f.Marks, p.Site)
		}
	case "decide":
		f.questItem(w.ID, i+1)
	case "drape", "hang":
		f.questItem(m.Site, 1)
	}
	f.questItem("adjust:"+w.ID, 1)
	return ""
}
func (m *galleryMasks) view(f *fieldSession) maskView {
	return maskView{Holding: f.Marks["hold:"+m.ID], Hung: f.Marks[m.ID], Rule: f.Marks[m.Ledger.Site]}
}
func (m *galleryMasks) state(f *fieldSession) any { return m.view(f) }
func (m *galleryMasks) task(f *fieldSession, requested string) jobStep {
	v := m.view(f)
	rev := f.Marks["turn:"+m.ID]
	if v.Rule > 0 {
		return f.jobFinish(&m.homelandJob, m.Host)
	}
	if v.Hung == 7 {
		return jobStep{jobPrompt: m.Ledger, mode: "sign", anyChoice: true}
	}
	destination := f.Marks["toward:"+m.ID]
	if v.Holding == 0 || destination == 0 || requested == m.Table.Site {
		p := m.Table
		p.Choices = nil
		var choices []int
		if v.Holding > 0 {
			p.Choices = append(p.Choices, m.Swap)
			choices = append(choices, 0)
			p.Task = m.Hooks[0].Task
			p.Line = m.Table.Choices[v.Holding-1] + "\n" + m.Directions
			for j, h := range m.Hooks {
				if v.Hung&(1<<j) == 0 {
					p.Choices = append(p.Choices, f.place(h.Site).Name)
					choices = append(choices, j+1)
				}
			}
			return jobStep{jobPrompt: p, mode: "route", index: rev, anyChoice: true, choices: choices}
		}
		for i, s := range m.Table.Choices {
			if v.Hung&(1<<i) == 0 && v.Holding != i+1 {
				p.Choices = append(p.Choices, s)
				choices = append(choices, i+1)
			}
		}
		p.Line += " " + m.Directions
		return jobStep{jobPrompt: p, mode: "take", index: rev, anyChoice: true, choices: choices}
	}
	i := destination - 1
	p := m.Hooks[i]
	p.Task += " · " + f.place(p.Site).Name
	p.Line += "\n" + m.Table.Choices[v.Holding-1]
	if i+1 != v.Holding {
		p.Correct = 1
	}
	return jobStep{jobPrompt: p, mode: "hook", index: rev}
}
func (m *galleryMasks) advance(f *fieldSession, step jobStep, i int) string {
	key := "hold:" + m.ID
	switch step.mode {
	case "take":
		f.Marks[key] = step.choices[i]
	case "route":
		f.Marks["toward:"+m.ID] = step.choices[i]
		if step.choices[i] == 0 {
			delete(f.Marks, key)
		}
	case "hook":
		delete(f.Marks, "toward:"+m.ID)
		if i == 0 {
			f.questItem(m.ID, 1<<(f.Marks[key]-1))
			delete(f.Marks, key)
		}
	case "sign":
		f.questItem(m.Ledger.Site, i+1)
	}
	f.questItem("turn:"+m.ID, 1)
	return ""
}
func (m *galleryMasks) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	name, id, ok := m.sideAttire.pay(f, q)
	if !ok {
		return "", "", false
	}
	return name + " · " + m.Outcomes[f.Marks[m.Ledger.Site]-1], id, true
}

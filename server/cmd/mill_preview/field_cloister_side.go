package main

import "fmt"

type cloisterSalt struct {
	sideBrief
	Font, Shelf, Decision jobPrompt
	Moulds                []jobPrompt
	Sound, Split, Extra   string
}

type cloisterLadle struct {
	sideBrief
	Measure, Trials []jobPrompt
	Shop, Frame     jobPrompt
	Notes, Failures []string
	Trained, Peg    string
}

type saltView struct {
	Rinsed  int `json:"rinsed"`
	Cups    int `json:"cups"`
	Leak    int `json:"leak"`
	Display int `json:"display"`
}

type ladleView struct {
	Cord    int `json:"cord"`
	Fitting int `json:"fitting"`
	Peg     int `json:"peg"`
	Tested  int `json:"tested"`
}

func (f *fieldSession) initCloisterSide(dir string) error {
	var d struct {
		Home  string `json:"cloister_side"`
		Salt  cloisterSalt
		Ladle cloisterLadle
	}
	if err := f.loadLocalJobs(dir, "cloister_side", "cloister_side", &d); err != nil {
		return err
	}
	s, l := &d.Salt, &d.Ladle
	if d.Home != f.assay.Home || s.Previous != f.assay.Quests[1].ID || l.Previous != f.wage.Quests[0].ID || s.Level != 3 || l.Level != 5 || len(s.Moulds) != 3 || len(s.Shelf.Choices) != 3 || len(s.Decision.Choices) != 2 || s.Sound == "" || s.Split == "" || s.Extra == "" || len(l.Measure) != 2 || len(l.Trials) != 2 || len(l.Shop.Choices) != 2 || len(l.Frame.Choices) != 4 || len(l.Notes) != 2 || len(l.Failures) != 2 || l.Trained == "" || l.Peg == "" {
		return fmt.Errorf("invalid cloister jobs")
	}
	if err := f.addSide(&localSide{home: d.Home, previous: s.Previous, host: s.Host, quest: s.homelandJob, task: s.task, advance: s.advance, state: s.state, pay: s.pay}, append(s.Moulds, s.Font, s.Shelf, s.Decision)...); err != nil {
		return err
	}
	prompts := append([]jobPrompt{l.Frame, l.Shop}, l.Measure...)
	return f.addSide(&localSide{home: d.Home, previous: l.Previous, host: l.Host, quest: l.homelandJob, task: l.task, advance: l.advance, state: l.state, pay: l.pay}, append(prompts, l.Trials...)...)
}

func (s *cloisterSalt) view(f *fieldSession) saltView {
	v := saltView{Rinsed: f.Marks[s.ID], Cups: f.Marks[s.Font.Site], Display: f.Marks["display:"+s.ID]}
	i := int(uint64(f.Seed) % 3)
	if v.Rinsed&(1<<i) != 0 {
		v.Leak = i + 1
	}
	return v
}
func (s *cloisterSalt) state(f *fieldSession) any { return s.view(f) }
func (s *cloisterSalt) task(f *fieldSession, requested string) jobStep {
	v := s.view(f)
	if v.Display > 0 {
		return f.jobFinish(&s.homelandJob, s.Host)
	}
	if f.Marks[s.Shelf.Site] > 0 {
		return jobStep{jobPrompt: s.Decision, mode: "decide", anyChoice: true}
	}
	if v.Rinsed == 7 {
		p := s.Shelf
		p.Correct = v.Leak - 1
		for i, b := range s.Moulds {
			line := s.Sound
			if i == p.Correct {
				line = s.Split
			}
			p.Line += "\n" + f.place(b.Site).Name + " · " + line
		}
		return jobStep{jobPrompt: p, mode: "tag"}
	}
	if v.Cups == 0 {
		return jobStep{jobPrompt: s.Font, mode: "fill", index: v.Rinsed}
	}
	return cloisterNext(s.Moulds, v.Rinsed, requested, "rinse")
}

func cloisterNext(stops []jobPrompt, done int, requested, mode string) jobStep {
	var m jobStep
	for i, p := range stops {
		if done&(1<<i) == 0 && (m.Site == "" || p.Site == requested) {
			m = jobStep{jobPrompt: p, index: i, mode: mode}
		}
	}
	return m
}
func (s *cloisterSalt) advance(f *fieldSession, m jobStep, i int) string {
	switch m.mode {
	case "fill":
		f.questItem(s.Font.Site, 2)
	case "rinse":
		f.questItem(s.Font.Site, -1)
		f.questItem(s.ID, 1<<m.index)
		if s.view(f).Leak == m.index+1 {
			return s.Split + " "
		}
		return s.Sound + " "
	case "tag":
		f.questItem(s.Shelf.Site, 1)
	case "decide":
		f.questItem("display:"+s.ID, i+1)
	}
	return ""
}
func (s *cloisterSalt) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	return sideExtra(f, q, s.Extra)
}
func (l *cloisterLadle) view(f *fieldSession) ladleView {
	return ladleView{Cord: f.Marks[l.ID], Fitting: f.Marks[l.Shop.Site], Peg: f.Marks[l.Frame.Site], Tested: f.Marks["tested:"+l.ID]}
}
func (l *cloisterLadle) state(f *fieldSession) any { return l.view(f) }
func (l *cloisterLadle) task(f *fieldSession, requested string) jobStep {
	v := l.view(f)
	if v.Tested == 3 {
		return f.jobFinish(&l.homelandJob, l.Host)
	}
	if v.Cord != 3 {
		return cloisterNext(l.Measure, v.Cord, requested, "measure")
	}
	if v.Fitting == 0 {
		return jobStep{jobPrompt: l.Shop, mode: "fit", anyChoice: true}
	}
	if v.Peg == 0 {
		p := l.Frame
		p.Line += "\n" + l.Notes[v.Fitting-1]
		return jobStep{jobPrompt: p, mode: "pin", index: v.Fitting, anyChoice: true}
	}
	m := cloisterNext(l.Trials, v.Tested, requested, "test")
	m.Line += fmt.Sprintf("\n%s %s · %d", l.Notes[v.Fitting-1], l.Peg, v.Peg)
	return m
}
func (l *cloisterLadle) advance(f *fieldSession, m jobStep, i int) string {
	switch m.mode {
	case "measure":
		f.questItem(l.ID, 1<<m.index)
	case "fit":
		f.questItem(l.Shop.Site, i+1)
	case "pin":
		if i == 3 {
			delete(f.Marks, l.Shop.Site)
			f.dirty = true
		} else {
			f.questItem(l.Frame.Site, i+1)
		}
	case "test":
		v := l.view(f)
		if m.index == 0 && v.Fitting == 2 && v.Peg > 1 || m.index == 1 && v.Fitting == 1 && v.Peg < 3 {
			delete(f.Marks, "tested:"+l.ID)
			delete(f.Marks, l.Frame.Site)
			f.dirty = true
			return l.Failures[m.index] + " "
		}
		f.questItem("tested:"+l.ID, 1<<m.index)
	}
	return ""
}
func (l *cloisterLadle) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	return sideRecipe(f, q, l.Trained)
}

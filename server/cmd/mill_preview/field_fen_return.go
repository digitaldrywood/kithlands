package main

import "fmt"

type winterDef struct {
	sideBrief
	Map, Fork, Old, Bird, Refuge, Sign jobPrompt
	Banks, Path, Bed                   []jobPrompt
	Listen                             string
	Lines                              []string
}
type winterView struct {
	Step     int  `json:"step"`
	Prints   int  `json:"prints"`
	Design   int  `json:"design"`
	Nest     int  `json:"nest"`
	Returned bool `json:"returned"`
}
type grazerDef struct {
	homelandElite
	Steps []string
}

func (f *fieldSession) initFenReturn(dir string) error {
	var d struct {
		Home   string `json:"fen_return"`
		Winter winterDef
		Grazer grazerDef
	}
	if err := f.loadLocalJobs(dir, "fen_return", "fen_return", &d); err != nil {
		return err
	}
	a, h := &d.Winter, &d.Grazer
	if d.Home != f.grovewalk.Home || a.Level != 8 || a.Previous != f.grovewalk.Quests[2].ID || len(a.Banks) != 2 || len(a.Path) != 2 || len(a.Bed) != 2 || len(a.Lines) != 2 || a.Listen == "" || a.Map.Site != a.Fork.Site || a.Bird.Site != a.Refuge.Site || len(a.Refuge.Choices) != 2 || len(h.Marks) != 3 || len(h.Steps) != 3 || h.Travel <= 0 {
		return fmt.Errorf("invalid winter trail")
	}
	s := &localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.listen, road: []string{a.Map.Site, a.Banks[0].Site, a.Banks[1].Site, a.Old.Site, a.Bird.Site}}
	prompts := []jobPrompt{a.Map, a.Fork, a.Old, a.Bird, a.Refuge, a.Sign}
	for i, p := range a.Path {
		if len(p.Choices) != 2 || p.Site != a.Bed[i].Site {
			return fmt.Errorf("invalid winter shelter")
		}
		prompts = append(prompts, p, a.Banks[i], a.Bed[i])
	}
	if err := f.addSide(s, prompts...); err != nil {
		return err
	}
	h.guide = h.flag
	h.resolve = h.rush
	if err := f.addHomelandElite(d.Home, a.Previous, &h.homelandElite); err != nil {
		return err
	}
	return f.initFenShoal(dir, a.ID)
}
func (a *winterDef) view(f *fieldSession) winterView {
	return winterView{Step: f.Marks[a.ID], Prints: f.Marks[a.ID+":prints"], Design: min(2, max(1, f.Marks["grovewalk_design"])), Nest: f.Marks[a.ID+":nest"], Returned: f.done(a.ID)}
}
func (a *winterDef) state(f *fieldSession) any { return a.view(f) }
func (a *winterDef) listen(f *fieldSession, s fieldSite, use bool) string {
	v := a.view(f)
	if v.Nest < 1 || v.Nest > 2 || s.ID != a.Bed[v.Nest-1].Site {
		return ""
	}
	if use {
		f.Progress.Message = a.Lines[v.Nest-1]
		d := &f.secondToll.works.thrush
		if f.done(d.Quest.ID) {
			f.Progress.Message = d.News[v.Nest-1]
		} else {
			f.Progress.Message += " " + d.Lead
		}
	}
	return a.Listen
}
func (a *winterDef) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	m := jobStep{mode: "winter", index: v.Step}
	bed := min(1, max(0, v.Nest-1))
	switch v.Step {
	case 0:
		m.jobPrompt = a.Map
	case 1:
		for i, p := range a.Banks {
			if v.Prints&(1<<i) == 0 && (m.Site == "" || requested == p.Site) {
				m.jobPrompt = p
				m.mode = "track"
				m.index = i
			}
		}
	case 2:
		m.jobPrompt = a.Fork
	case 3:
		m.jobPrompt = a.Old
	case 4:
		m.jobPrompt = a.Bird
	case 5:
		m.jobPrompt = a.Refuge
		m.anyChoice = true
	case 6:
		m.jobPrompt = a.Path[1-bed]
		m.Correct = v.Design - 1
	case 7:
		m.jobPrompt = a.Bed[bed]
	case 8:
		m.jobPrompt = a.Sign
		m.Site = a.Bed[bed].Site
	default:
		m = f.jobFinish(&a.homelandJob, a.Host)
		m.Line += " " + f.secondToll.works.thrush.Lead
	}
	return m
}
func (a *winterDef) advance(f *fieldSession, m jobStep, i int) string {
	if m.mode == "track" {
		f.questItem(a.ID+":prints", 1<<m.index)
		if f.Marks[a.ID+":prints"] != 3 {
			return ""
		}
	} else if m.index == 5 {
		f.questItem(a.ID+":nest", i+1)
	}
	f.questItem(a.ID, 1)
	return ""
}
func (h *grazerDef) flag(e *foeState, p *jobPrompt) {
	i := min(2, max(0, e.Trial.Last))
	p.Site, p.Task = h.Marks[i], h.Steps[i]
}
func (h *grazerDef) rush(f *fieldSession, e *foeState, center point) bool {
	v := e.Trial
	i := min(2, max(0, v.Last))
	target := f.place(h.Marks[i]).point
	v.Last = 0
	if center.dist(target) > h.Near || e.dist(target) > h.Near || f.insideImpact(f.Leader, center, h.Radius) {
		return false
	}
	if i == 0 {
		v.Last = 1 + v.Hits%2
		return false
	}
	v.Hits++
	return true
}

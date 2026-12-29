package main

import "fmt"

type alarmDef struct {
	sideBrief
	Road, Crew []jobPrompt
	Jig, Test  jobPrompt
}
type alarmView struct {
	Stage  int  `json:"stage"`
	Crew   int  `json:"crew"`
	Raised bool `json:"raised"`
}

func (f *fieldSession) initWeirReturn(dir string) error {
	var d struct {
		Home  string `json:"weir_return"`
		Alarm alarmDef
		Hook  homelandElite
	}
	if err := f.loadLocalJobs(dir, "weir_return", "weir_return", &d); err != nil {
		return err
	}
	a, h := &d.Alarm, &d.Hook
	if d.Home != f.watchShift.Home || a.Previous != f.watchShift.Crossing.Quest || a.Level != 8 || len(a.Road) != 2 || len(a.Crew) != 2 || len(a.Test.Choices) != 2 {
		return fmt.Errorf("invalid alarm")
	}
	prompts := append([]jobPrompt{a.Jig, a.Test}, a.Road...)
	s := &localSide{service: a.mast, home: d.Home, previous: a.Previous, host: a.Host, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, road: []string{a.Road[0].Site, a.Road[1].Site}}
	if err := f.addSide(s, append(prompts, a.Crew...)...); err != nil {
		return err
	}
	h.resolve = h.snag
	if err := f.addHomelandElite(d.Home, a.Previous, h); err != nil {
		return err
	}
	return f.initWake(dir, a.ID)
}
func (a *alarmDef) mast(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Test.Site {
		return ""
	}
	if use {
		crew := min(2, max(1, f.Marks["shift_crew"]))
		f.Progress.Message = a.Crew[crew-1].Line
	}
	return site.Name
}
func (a *alarmDef) state(f *fieldSession) any {
	return alarmView{Stage: f.Marks[a.ID], Crew: f.Marks["shift_crew"], Raised: f.done(a.ID)}
}
func (a *alarmDef) task(f *fieldSession, _ string) jobStep {
	i := f.Marks[a.ID]
	if i >= 5 {
		return f.jobFinish(&a.homelandJob, a.Host)
	}
	crew := min(2, max(1, f.Marks["shift_crew"]))
	p := []jobPrompt{a.Road[0], a.Road[1], a.Jig, a.Crew[crew-1], a.Test}[i]
	if i == 4 {
		p.Correct = 2 - crew
	}
	return jobStep{jobPrompt: p, mode: "repair", index: i}
}
func (a *alarmDef) advance(f *fieldSession, _ jobStep, _ int) string { f.questItem(a.ID, 1); return "" }
func (d *homelandElite) snag(f *fieldSession, e *foeState, center point) bool {
	for i, id := range d.Marks {
		if e.Trial.Last != i+1 && center.dist(f.place(id).point) <= d.Near {
			e.Trial.Last = i + 1
			e.Trial.Hits++
			return true
		}
	}
	return false
}

package main

import "fmt"

type cupDef struct {
	sideBrief
	Chart, Test, Kiln              jobPrompt
	Seams, Adjust, Deliver         []jobPrompt
	Bands, Broken, Replay, Reunion string
}
type cupView struct {
	Samples int  `json:"samples"`
	Bands   int  `json:"bands"`
	Route   int  `json:"route"`
	Poured  bool `json:"poured"`
	Visitor bool `json:"visitor"`
}

func (f *fieldSession) initOrchardReturn(dir string) error {
	var d struct {
		Home  string `json:"orchard_return"`
		Cup   cupDef
		Shell homelandElite
	}
	if err := f.loadLocalJobs(dir, "orchard_return", "orchard_return", &d); err != nil {
		return err
	}
	a, h := &d.Cup, &d.Shell
	if d.Home != f.flue.Home || a.Level != 8 || a.Previous != f.flue.Quests[2].ID || len(a.Seams) != 2 || len(a.Adjust) != 2 || len(a.Deliver) != 2 || a.Bands == "" || a.Broken == "" || a.Replay == "" || a.Reunion == "" || h.Travel <= 0 || h.Travel >= h.Windup {
		return fmt.Errorf("invalid cup or cooling pans")
	}
	prompts := append([]jobPrompt{a.Chart, a.Test, a.Kiln}, a.Seams...)
	prompts = append(prompts, a.Adjust...)
	s := &localSide{home: d.Home, previous: a.Previous, host: a.Host, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.call, road: []string{a.Chart.Site, a.Seams[0].Site, a.Seams[1].Site, a.Test.Site}}
	if err := f.addSide(s, append(prompts, a.Deliver...)...); err != nil {
		return err
	}
	h.resolve = h.crack
	if err := f.addHomelandElite(d.Home, a.Previous, h); err != nil {
		return err
	}
	if err := f.initCinder(dir); err != nil {
		return err
	}
	if len(f.rules.Levels) < 20 {
		return nil
	}
	var plan struct {
		Home  string `json:"rook_eaves"`
		Eaves eaveJob
	}
	if err := f.loadLocalJobs(dir, "rook_eaves", "rook_eaves", &plan); err != nil {
		return err
	}
	if plan.Home != d.Home {
		return fmt.Errorf("invalid tile yard")
	}
	f.flue.eaves = &plan.Eaves
	return nil
}

func (a *cupDef) view(f *fieldSession) cupView {
	return cupView{Samples: f.Marks[a.ID], Bands: f.Marks[a.Kiln.Site], Route: max(1, min(2, f.Marks["flue_route"])), Poured: f.Marks["poured:"+a.ID] > 0, Visitor: f.done(a.ID) && (f.Refill[a.Host] > f.Elapsed || f.skyReport().Watch == 3)}
}
func (a *cupDef) state(f *fieldSession) any { return a.view(f) }
func (a *cupDef) call(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Deliver[max(1, min(2, f.Marks["flue_route"]))-1].Site {
		return ""
	}
	if use {
		f.Refill[a.Host] = f.Elapsed + 60
		f.dirty = true
		f.Progress.Message = a.Reunion
	}
	return a.Replay
}
func (a *cupDef) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	switch {
	case v.Poured:
		return f.jobFinish(&a.homelandJob, a.Host)
	case f.Marks[a.Chart.Site] == 0:
		return jobStep{jobPrompt: a.Chart, mode: "chart"}
	case v.Samples != 3:
		return localChoice(a.Seams, v.Samples, requested, "sample")
	case f.Marks[a.Test.Site] == 0:
		return jobStep{jobPrompt: a.Test, mode: "test"}
	case v.Bands == 0:
		return jobStep{jobPrompt: a.Kiln, mode: "cast"}
	case v.Bands == 5:
		return jobStep{jobPrompt: a.Deliver[v.Route-1], mode: "deliver"}
	}
	i := 0
	if v.Bands < 3 {
		i = 1
	}
	if requested == a.Adjust[0].Site {
		i = 0
	} else if requested == a.Adjust[1].Site {
		i = 1
	}
	p := a.Adjust[i]
	p.Line = fmt.Sprintf("%s · %d / 5\n%s", a.Bands, v.Bands, p.Line)
	p.Task = fmt.Sprintf("%d / 5 · %s", v.Bands, p.Task)
	return jobStep{jobPrompt: p, mode: "temper", index: v.Bands}
}
func (a *cupDef) advance(f *fieldSession, m jobStep, _ int) string {
	switch m.mode {
	case "sample":
		f.questItem(a.ID, 1<<m.index)
	case "cast":
		f.questItem(a.Kiln.Site, 6+int(uint64(f.Seed)%3))
	case "temper":
		amount := -2
		if m.Site == a.Adjust[1].Site {
			amount = 3
		}
		f.questItem(a.Kiln.Site, amount)
		if m.index+amount <= 0 || m.index+amount > 8 {
			delete(f.Marks, a.Kiln.Site)
			return a.Broken + " "
		}
	case "deliver":
		f.questItem("poured:"+a.ID, 1)
	default:
		f.questItem(m.Site, 1)
	}
	return ""
}
func (d *homelandElite) crack(f *fieldSession, e *foeState, _ point) bool {
	return d.snag(f, e, e.point) && e.Trial.Hits%2 == 0
}

package main

import "fmt"

type appealDef struct {
	sideBrief
	Post, Witness, Cause, Publish jobPrompt
	Evidence, Hearings            []jobPrompt
	Lines                         []string
	Read                          string
}
type appealView struct {
	Step   int  `json:"step"`
	Record int  `json:"record"`
	Route  int  `json:"route"`
	Seal   int  `json:"seal"`
	Filed  bool `json:"filed"`
}
type advocateDef struct {
	homelandElite
	Steps  []string
	Escape string
}

func (f *fieldSession) initGalleryReturn(dir string) error {
	var d struct {
		Home    string `json:"gallery_return"`
		Appeal  appealDef
		Counsel advocateDef
	}
	if err := f.loadLocalJobs(dir, "gallery_return", "gallery_return", &d); err != nil {
		return err
	}
	a, h := &d.Appeal, &d.Counsel
	if d.Home != f.hearing.Home || a.Level != 8 || a.Previous != f.hearing.Quests[2].ID || len(a.Evidence) != 3 || len(a.Hearings) != 2 || len(a.Lines) != 2 || len(a.Publish.Choices) != 2 || a.Read == "" || a.Cause.Site != a.Publish.Site || len(h.Marks) != 4 || len(h.Steps) != 4 || h.Escape == "" {
		return fmt.Errorf("invalid interpreter docket")
	}
	s := &localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.ruling, road: []string{a.Post.Site, a.Witness.Site}}
	for _, p := range a.Evidence {
		s.road = append(s.road, p.Site)
	}
	prompts := append([]jobPrompt{a.Post, a.Witness, a.Cause, a.Publish}, a.Evidence...)
	if err := f.addSide(s, append(prompts, a.Hearings...)...); err != nil {
		return err
	}
	h.guide = h.guideShadow
	h.tick = h.gavel
	h.resolve = h.shatter
	if err := f.addHomelandElite(d.Home, a.Previous, &h.homelandElite); err != nil {
		return err
	}
	return f.initSeatInquiry(dir, a.ID)
}
func (a *appealDef) view(f *fieldSession) appealView {
	return appealView{Step: f.Marks[a.ID], Record: f.Marks[a.ID+":record"], Route: min(2, max(1, f.Marks["hearing_route"])), Seal: f.Marks[a.ID+":seal"], Filed: f.done(a.ID)}
}
func (a *appealDef) state(f *fieldSession) any { return a.view(f) }
func (a *appealDef) ruling(f *fieldSession, s fieldSite, use bool) string {
	if s.ID != a.Publish.Site {
		return ""
	}
	v := a.view(f)
	if use && v.Seal > 0 && v.Seal <= len(a.Lines) {
		f.Progress.Message = a.Lines[v.Seal-1]
		o := &f.secondToll.pier.objection
		if f.done(o.Quest.ID) {
			f.Progress.Message = o.News[f.objectionVoice()]
		} else {
			f.Progress.Message += " " + o.Lead
		}
	}
	return a.Read
}
func (a *appealDef) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	m := jobStep{mode: "appeal", index: v.Step}
	switch v.Step {
	case 0:
		m.jobPrompt = a.Post
	case 1:
		for i, p := range a.Evidence {
			if v.Record&(1<<i) == 0 && (m.Site == "" || requested == p.Site) {
				m.jobPrompt = p
				m.mode = "evidence"
				m.index = i
			}
		}
	case 2:
		m.jobPrompt = a.Witness
	case 3:
		m.jobPrompt = a.Hearings[v.Route-1]
	case 4:
		m.jobPrompt = a.Cause
	case 5:
		m.jobPrompt = a.Publish
		m.anyChoice = true
	default:
		m = f.jobFinish(&a.homelandJob, a.Host)
		if v.Seal > 0 && v.Seal <= len(a.Lines) {
			m.Line += " " + a.Lines[v.Seal-1] + " " + f.secondToll.pier.objection.Lead
		}
	}
	return m
}
func (a *appealDef) advance(f *fieldSession, m jobStep, i int) string {
	if m.mode == "evidence" {
		f.questItem(a.ID+":record", 1<<m.index)
		if f.Marks[a.ID+":record"] != 7 {
			return ""
		}
	} else if m.index == 5 {
		f.questItem(a.ID+":seal", i+1)
	}
	f.questItem(a.ID, 1)
	return ""
}
func (h *advocateDef) guideShadow(e *foeState, p *jobPrompt) {
	if e.Remaining > 0 {
		p.Site, p.Task = h.Claim.Site, h.Escape
		return
	}
	if e.Trial.Last > 0 && e.Trial.Last <= 4 {
		p.Site = h.Marks[e.Trial.Last-1]
		p.Task = h.Steps[e.Trial.Last-1]
	}
}
func (h *advocateDef) gavel(f *fieldSession, e *foeState, dt float64) bool {
	v := e.Trial
	if e.Remaining > 0 || v.Open > 0 {
		return false
	}
	if v.Last < 1 || v.Last > 4 {
		v.Last = 1 + int(f.Seed&3)
	}
	if v.Clock <= 0 {
		v.Clock = h.Interval
	}
	v.Clock -= dt
	p := f.place(h.Marks[v.Last-1]).point
	e.Status = h.Steps[v.Last-1]
	if v.Clock <= 0 || f.anchor().dist(p) <= h.Near {
		f.markCast(e, h.Cast, h.Windup, h.Radius, f.anchor())
		f.Progress.Message = h.Escape
	}
	return true
}
func (h *advocateDef) shatter(f *fieldSession, e *foeState, center point) bool {
	v := e.Trial
	hit := v.Last > 0 && v.Last <= 4 && center.dist(f.place(h.Marks[v.Last-1]).point) <= h.Near && center.dist(f.anchor()) > h.Radius
	if hit {
		v.Hits++
	}
	v.Clock = 0
	v.Last = 1 + (v.Last+v.Hits%3)%4
	return hit
}

package main

import "fmt"

const (
	wakeQuest   = "side_wake"
	wakeSeen    = "wake:eye"
	wakeNamed   = "wake:named"
	wakePressed = "wake:pressed"
	wakeCause   = "wake:cause"
	wakeCall    = "wake:call"
	wakeSigned  = "wake:signed"
	wakeRule    = "wake:rule"
)

type wakeCase struct {
	Witnesses                []jobPrompt
	Eye, Press, Cause, Pilot jobPrompt
	Admission, Notice        string
	Tests                    []string
}
type wakeJob struct {
	sideBrief
	Extra, Review, Close, Listen, Generic string
	Compare, Summon, Rule                 jobPrompt
	Rules                                 []string
	Cases                                 []wakeCase
}
type wakeView struct {
	Crew      int  `json:"crew"`
	Heard     int  `json:"heard"`
	Checked   bool `json:"checked"`
	Confirmed bool `json:"confirmed"`
	Cleared   bool `json:"cleared"`
	Rule      int  `json:"rule"`
	Done      bool `json:"done"`
}

func (f *fieldSession) initWake(dir, alarm string) error {
	var d struct {
		Wake    string
		Inquiry wakeJob
	}
	if err := f.loadLocalJobs(dir, "wake", "wake", &d); err != nil {
		return err
	}
	a := &d.Inquiry
	board := a.Rule.Site
	if d.Wake != f.watchShift.Home || a.ID != wakeQuest || a.Previous != alarm || a.Level != 9 || len(a.Cases) != 2 || len(a.Rules) != 2 || a.Extra == "" || a.Item == "" || a.Review == "" || a.Close == "" || a.Generic == "" || a.Listen == "" || a.Compare.Site != board || a.Summon.Site != board {
		return fmt.Errorf("invalid bell inquiry")
	}
	prompts := []jobPrompt{a.Compare, a.Summon, a.Rule}
	for i, r := range a.Cases {
		if len(r.Witnesses) != 2 || r.Witnesses[1-i].Site != r.Press.Site || r.Witnesses[0].Site == r.Witnesses[1].Site || r.Cause.Site != board || r.Admission == "" || r.Notice == "" || len(r.Tests) != 2 {
			return fmt.Errorf("incomplete bell inquiry for crew %d", i+1)
		}
		prompts = append(prompts, r.Press, r.Pilot, r.Cause)
	}
	for _, p := range prompts {
		if len(p.Choices) != 2 {
			return fmt.Errorf("missing bell inquiry reply at %s", p.Site)
		}
	}
	for _, r := range a.Cases {
		prompts = append(prompts, r.Witnesses...)
		prompts = append(prompts, r.Eye)
	}
	return f.addSide(&localSide{home: d.Wake, host: a.Host, previous: a.Previous, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, pay: a.pay, service: a.revisit}, prompts...)
}

func (a *wakeJob) view(f *fieldSession) wakeView {
	return wakeView{Crew: min(2, max(1, f.Marks["shift_crew"])), Heard: f.Marks[a.ID], Checked: f.Marks[wakeSeen] > 0, Confirmed: f.Marks[wakePressed] > 0, Cleared: f.Marks[wakeSigned] > 0, Rule: f.Marks[wakeRule], Done: f.done(a.ID)}
}
func (a *wakeJob) state(f *fieldSession) any { return a.view(f) }

func (a *wakeJob) record(v wakeView) string {
	notice := a.Generic
	if v.Cleared {
		notice = a.Cases[v.Crew-1].Notice
	}
	return notice + " " + a.Rules[v.Rule-1]
}

func (a *wakeJob) review(p jobPrompt) jobStep {
	p.Task, p.Choices, p.Correct = a.Review, []string{a.Close}, 0
	return jobStep{jobPrompt: p, mode: "review"}
}

func (a *wakeJob) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	r := &a.Cases[v.Crew-1]
	if requested != "" {
		if v.Checked && requested == r.Eye.Site {
			return a.review(r.Eye)
		}
		for i, p := range r.Witnesses {
			if p.Site == requested && v.Heard&(1<<i) != 0 {
				if p.Site == r.Press.Site && f.Marks[wakeNamed] > 0 && !v.Confirmed {
					break
				}
				if p.Site == r.Press.Site && v.Confirmed {
					p.Line += " " + r.Admission
				}
				return a.review(p)
			}
		}
		if v.Cleared && requested == r.Pilot.Site {
			return a.review(r.Pilot)
		}
	}
	switch {
	case v.Heard != 3:
		return localChoice(r.Witnesses, v.Heard, requested, "hear")
	case !v.Checked:
		return jobStep{jobPrompt: r.Eye, mode: "inspect"}
	case f.Marks[wakeNamed] == 0:
		s := a.Compare
		s.Correct = 2 - v.Crew
		return jobStep{jobPrompt: s, mode: "compare"}
	case !v.Confirmed:
		s := r.Press
		s.Line = r.Witnesses[2-v.Crew].Line + " " + s.Line
		return jobStep{jobPrompt: s, mode: "press"}
	case f.Marks[wakeCause] == 0:
		s := r.Cause
		s.Line = r.Admission + " " + s.Line
		return jobStep{jobPrompt: s, mode: "explain"}
	case f.Marks[wakeCall] == 0:
		return jobStep{jobPrompt: a.Summon, mode: "summon", anyChoice: true}
	case f.Marks[wakeCall] == 1 && !v.Cleared:
		if requested == a.Summon.Site {
			return jobStep{jobPrompt: a.Summon, mode: "reconsider", anyChoice: true}
		}
		return jobStep{jobPrompt: r.Pilot, mode: "sign"}
	case v.Rule == 0:
		s := a.Rule
		if v.Cleared {
			s.Line = r.Notice + " " + s.Line
		}
		return jobStep{jobPrompt: s, mode: "post", anyChoice: true}
	case requested == a.Rule.Site:
		return a.review(jobPrompt{Site: requested, Line: a.record(v)})
	}
	s := f.jobFinish(&a.homelandJob, a.Host)
	s.Line += " " + a.record(v)
	return s
}

func (a *wakeJob) advance(f *fieldSession, s jobStep, k int) string {
	switch s.mode {
	case "hear":
		f.questItem(a.ID, 1<<s.index)
	case "inspect":
		f.questItem(wakeSeen, 1)
	case "compare":
		f.questItem(wakeNamed, 1)
	case "press":
		f.questItem(wakePressed, 1)
	case "explain":
		f.questItem(wakeCause, 1)
		f.detourHost = s.Site
	case "summon", "reconsider":
		f.Marks[wakeCall] = k + 1
		f.dirty = true
		if k == 1 {
			f.detourHost = s.Site
		}
	case "sign":
		f.questItem(wakeSigned, 1)
	case "post":
		f.questItem(wakeRule, k+1)
	}
	return ""
}

func (a *wakeJob) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	v := a.view(f)
	if v.Done || v.Rule == 0 {
		return "", "", false
	}
	f.give(q.Item, q.Quantity)
	receipt := fmt.Sprintf("%s ×%d", f.material(q.Item).Name, q.Quantity)
	if v.Cleared {
		f.give(a.Extra, 1)
		receipt += " · " + f.material(a.Extra).Name
	}
	return receipt, "", true
}

func (a *wakeJob) revisit(f *fieldSession, site fieldSite, use bool) string {
	v := a.view(f)
	if !v.Done || v.Rule < 1 || v.Rule > 2 {
		return ""
	}
	r := &a.Cases[v.Crew-1]
	var text string
	label := a.Review
	switch site.ID {
	case a.Rule.Site:
		text = a.record(v)
	case r.Eye.Site:
		label, text = a.Listen, r.Tests[v.Rule-1]
	case r.Pilot.Site:
		if v.Cleared {
			text = r.Notice
		}
	default:
		for _, p := range r.Witnesses {
			if p.Site == site.ID {
				text = p.Line
				if p.Site == r.Press.Site {
					text = r.Admission
				}
			}
		}
	}
	if text == "" {
		return ""
	}
	if use {
		f.Progress.Message = text
	}
	return label
}

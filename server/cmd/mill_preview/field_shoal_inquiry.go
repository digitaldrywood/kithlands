package main

import (
	"fmt"
	"slices"
)

const (
	shoalInquiryStage = "shoal:inquiry"
	shoalWatch        = "shoal:watch"
	shoreSafe         = "shoal:rescued"
)

type shoalInquiry struct {
	WatchEnd   point
	Open, Lead string
	Evidence   []riverStep
	Hire       riverStep
	Watches    []struct {
		Guide                          []riverStep
		Letter, Berth, Passage, Report string
	}
	Rescue []riverStep
}

func (f *fieldSession) checkInquiry() error {
	d := &f.secondToll.shoals.Inquiry
	if len(d.Evidence) != 2 || len(d.Watches) != 2 || len(d.Rescue) != 2 || d.Open == "" || d.Lead == "" || d.Hire.Site != shoalCoast {
		return fmt.Errorf("incomplete coast watch")
	}
	found := 0
	var group string
	for _, p := range f.world.Patrols {
		if p.ID != "shoal_crab" && p.ID != "shoal_raider" {
			continue
		}
		if p.Level != 17 || p.Group == "" || group != "" && p.Group != group || !f.mesh.clear(p.point, d.WatchEnd) || p.ID == "shoal_raider" && d.WatchEnd.dist(p.point) > p.AssistRange {
			return fmt.Errorf("invalid reef patrol %s", p.ID)
		}
		found++
		group = p.Group
	}
	if len(f.rules.Levels) >= 17 && found != 2 {
		return fmt.Errorf("missing reef patrol")
	}
	steps := append([]riverStep{d.Hire}, d.Evidence...)
	for _, w := range d.Watches {
		if len(w.Guide) != 3 || w.Letter == "" || w.Report == "" || w.Passage == "" || !slices.Contains([]string{shoalPrefix + "kite", shoalPrefix + "bank"}, w.Berth) {
			return fmt.Errorf("bad lookout charter %s", w.Berth)
		}
		steps = append(steps, w.Guide...)
	}
	for _, s := range steps {
		if site := f.place(s.Site); site.Kind != "toll" || f.shoalIsland(site.point) != 3 {
			return fmt.Errorf("missing coast watch site %s", s.Site)
		}
	}
	for _, s := range d.Rescue {
		if s.Site != lightFerry {
			return fmt.Errorf("missing rescue at pilot boat")
		}
	}
	for _, s := range append(steps, d.Rescue...) {
		if s.Task == "" || s.Line == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || s.Correct < 0 || s.Correct >= len(s.Choices) || (s.Site != shoalCoast && s.Retry == "") {
			return fmt.Errorf("bad coast watch instruction %s", s.Site)
		}
	}
	return nil
}

func (f *fieldSession) inquiryToken(i int) int {
	if i == 8 {
		return f.Marks[shoalInquiryStage]
	}
	return f.shoalToken()
}

func (f *fieldSession) inquiryStep(base riverStep) riverStep {
	d := &f.secondToll.shoals.Inquiry
	switch stage := f.Marks[shoalInquiryStage]; stage {
	case 0:
		if f.towFiled() {
			base.Choices = append(slices.Clip(base.Choices), f.secondToll.shoals.Brake.File)
			base.Line += " " + f.towWitness().Proof
		} else if f.Marks[shoalEvidence] != 0 {
			base.Choices = append(slices.Clip(base.Choices), d.Open)
			base.Line += " " + d.Evidence[f.shoalIndex(shoalEvidence)].Task
		}
	case 1:
		return d.Evidence[f.shoalIndex(shoalEvidence)]
	case 2:
		return d.Hire
	case 3, 4, 5:
		return d.Watches[f.shoalIndex(shoalWatch)].Guide[stage-3]
	}
	return base
}

func (f *fieldSession) inquiryTurn(k int) bool {
	stage := f.Marks[shoalInquiryStage]
	if stage == 0 && k == 0 || stage >= 6 {
		return false
	}
	s := f.shoalStep(8, 2)
	f.dirty = true
	switch {
	case stage == 0 && k == 1 && f.towFiled():
		stage++
	case stage == 2:
		f.Marks[shoalWatch] = k + 1
	case stage != 0 && k != s.Correct:
		f.Marks["retry:"+s.Site] = 1
		f.Progress.Message = s.Retry
		f.detourHost = s.Site
		return true
	}
	delete(f.Marks, "retry:"+s.Site)
	f.Marks[shoalInquiryStage] = stage + 1
	next := f.shoalStep(8, 2)
	f.Progress.Message = next.Task
	if next.Site == s.Site {
		f.detourHost = s.Site
	}
	return true
}

func (f *fieldSession) quayCard(c *councilCard, add func(string, string)) {
	d := &f.secondToll.shoals.Inquiry
	w := d.Watches[f.shoalIndex(shoalWatch)]
	if f.Marks[shoreSafe] != 0 {
		c.Clue = w.Report
		add("watch:sail", w.Passage)
		return
	}
	r := d.Rescue[f.shoalIndex(shoalFirst)]
	c.Question, c.Clue = r.Task, r.Line
	if f.Marks["retry:"+lightFerry] != 0 {
		c.Question = r.Retry
	}
	for i, label := range r.Choices {
		add(fmt.Sprintf("watch:%d", i), label)
	}
}

func (f *fieldSession) quayReply(verb string) {
	if !f.done("shoal_post") || f.activeLevel() < 18 || f.Marks[shoalWatch] == 0 {
		return
	}
	d := &f.secondToll.shoals.Inquiry
	w := d.Watches[f.shoalIndex(shoalWatch)]
	if f.Marks[shoreSafe] != 0 {
		if verb == "watch:sail" {
			f.warpInFormation(f.place(w.Berth).point)
			f.Progress.Message = f.place(w.Berth).Name
		}
		return
	}
	r := d.Rescue[f.shoalIndex(shoalFirst)]
	f.detourHost = lightFerry
	f.dirty = true
	if verb != fmt.Sprintf("watch:%d", r.Correct) {
		f.Marks["retry:"+lightFerry] = 1
		f.Progress.Message = r.Retry
		return
	}
	delete(f.Marks, "retry:"+lightFerry)
	f.Marks[shoreSafe] = 1
	f.Progress.Message = w.Report
}

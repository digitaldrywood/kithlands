package main

import (
	"fmt"
	"slices"
)

const stubsQuest = "side_stubs"

type seatInquiry struct {
	sideBrief
	Cases                                                                                []seatCase
	Controls                                                                             []seatControl
	Chain, Charge, Proof, Policy                                                         jobPrompt
	File                                                                                 []string
	Prior, Review, Back, Failure, Repeated, Sample, Read, Collect, Spent, Supply, Thanks string
	Decisions                                                                            []string
	edition                                                                              string
}

type seatCase struct {
	Opening                  jobPrompt
	Sources                  []jobPrompt
	Owner, Reason            int
	Item, Admission, Outcome string
}

type seatControl struct {
	jobPrompt
	Results []string
}

type seatView struct {
	Route      int  `json:"route"`
	Seal       int  `json:"seal"`
	Step       int  `json:"step"`
	Evidence   int  `json:"evidence"`
	Controls   int  `json:"controls"`
	Review     int  `json:"review"`
	Allegation int  `json:"allegation"`
	Rejected   bool `json:"rejected"`
	Policy     int  `json:"policy"`
	Filed      bool `json:"filed"`
	Ready      bool `json:"ready"`
}

func (f *fieldSession) initSeatInquiry(dir, previous string) error {
	var d struct {
		Home    string `json:"gallery_stubs"`
		Inquiry seatInquiry
	}
	if err := f.loadLocalJobs(dir, "gallery_stubs", "gallery_stubs", &d); err != nil {
		return err
	}
	a := &d.Inquiry
	a.edition = previous + ":seal"
	if d.Home != f.hearing.Home || a.Level != 9 || a.Previous != previous || a.ID != stubsQuest || len(a.Cases) != 2 || len(a.Controls) != 2 || len(a.Decisions) != 2 || len(a.Policy.Choices) != 2 || len(a.File) != 4 || len(a.Charge.Choices) != 3 || len(a.Proof.Choices) != 3 || a.Proof.Site != a.Charge.Site {
		return fmt.Errorf("invalid gallery inquiry")
	}
	if slices.Contains([]string{a.Prior, a.Review, a.Back, a.Failure, a.Repeated, a.Sample, a.Read, a.Collect, a.Spent, a.Supply, a.Thanks}, "") {
		return fmt.Errorf("missing exhibit directions")
	}
	s := &localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, state: a.state, task: a.task, advance: a.advance, service: a.service, bench: a.bench, road: []string{a.Chain.Site}}
	stops := []jobPrompt{a.Chain, a.Charge, a.Proof, a.Policy}
	for i, c := range a.Cases {
		t := a.Controls[i]
		if len(c.Sources) != 4 || c.Owner < 0 || c.Owner >= len(a.Charge.Choices) || c.Reason < 0 || c.Reason >= len(a.Proof.Choices) || len(t.Results) != 2 || len(t.Choices) != 2 || c.Item == "" || c.Admission == "" || c.Outcome == "" || a.Decisions[i] == "" {
			return fmt.Errorf("invalid seat evidence %d", i+1)
		}
		stops = append(stops, c.Opening, t.jobPrompt)
		for j, p := range c.Sources {
			if i == 0 {
				s.road = append(s.road, p.Site)
			} else if p.Site != a.Cases[0].Sources[j].Site {
				return fmt.Errorf("unknown court witness %q", p.Site)
			}
			stops = append(stops, p)
		}
	}
	return f.addSide(s, stops...)
}

func (a *seatInquiry) view(f *fieldSession) seatView {
	v := seatView{Route: min(2, max(1, f.Marks["hearing_route"])), Seal: min(2, max(1, f.Marks[a.edition])), Step: f.Marks[a.ID], Evidence: f.Marks[a.ID+":read"], Controls: f.Marks[a.ID+":tested"], Review: f.Marks[a.ID+":review"], Allegation: f.Marks[a.ID+":charge"], Rejected: f.Marks[a.ID+":denied"] > 0, Filed: f.done(a.ID)}
	if v.Filed {
		v.Policy = f.Marks[a.ID+":policy"]
		v.Ready = v.Policy == 1 && f.Marks["picked:"+a.ID] < f.provisionDay()
	}
	return v
}

func (a *seatInquiry) state(f *fieldSession) any { return a.view(f) }

func (a *seatInquiry) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	c := a.Cases[v.Seal-1]
	t := a.Controls[v.Route-1]
	s := jobStep{mode: "seats", index: f.Marks[a.ID+":version"], anyChoice: true}
	switch v.Step {
	case 0:
		s.jobPrompt = c.Opening
		if f.done("side_whisper") {
			s.Line = a.Prior + " " + s.Line
		}
	case 1, 2:
		s.jobPrompt = a.Chain
		s.anyChoice = false
		for i, p := range c.Sources {
			if requested == p.Site || (s.mode != "source" && v.Evidence&(1<<i) == 0) {
				s.jobPrompt = p
				s.mode = "source"
				s.anyChoice = true
				if v.Evidence&(1<<i) != 0 {
					s.Choices = []string{a.Repeated}
				}
				if requested == p.Site {
					break
				}
			}
		}
	case 3:
		s.jobPrompt = t.jobPrompt
		if i := f.Marks[a.ID+":last"]; i == 1 || i == 2 {
			s.Line = t.Results[i-1] + " " + s.Line
		}
	case 4:
		s.jobPrompt = t.jobPrompt
		s.Line = t.Results[min(1, max(0, f.Marks[a.ID+":last"]-1))] + " " + c.Item
		s.Choices = []string{a.Sample}
	case 5:
		s.jobPrompt = a.Charge
		if v.Review > 0 && v.Review <= len(a.File) {
			s.mode = "review"
			s.Task = a.File[v.Review-1]
			switch v.Review {
			case 1:
				s.Line = c.Sources[0].Line + " " + c.Sources[1].Line
			case 2:
				s.Line = c.Sources[2].Line + " " + c.Sources[3].Line
			case 3:
				s.Line = t.Results[0] + " " + t.Results[1]
			case 4:
				s.Line = c.Item
			}
			s.Choices = []string{a.Review, a.Back}
		} else {
			if v.Rejected {
				s.Line = a.Failure + " " + s.Line
			}
			s.Choices = append(slices.Clone(s.Choices), a.Review)
		}
	case 6:
		s.jobPrompt = a.Proof
		s.Line = a.Charge.Choices[min(2, max(0, v.Allegation-1))] + ". " + s.Line
		s.Choices = append(slices.Clone(s.Choices), a.Back)
	case 7:
		s.jobPrompt = a.Policy
		s.Line = c.Admission + " " + s.Line
	default:
		s = f.jobFinish(&a.homelandJob, a.Host)
		if i := f.Marks[a.ID+":policy"]; i == 1 || i == 2 {
			s.Line += " " + a.Decisions[i-1]
		}
	}
	return s
}

func (a *seatInquiry) advance(f *fieldSession, s jobStep, k int) string {
	v := a.view(f)
	c := a.Cases[v.Seal-1]
	next := v.Step + 1
	switch s.mode {
	case "source":
		for i, p := range c.Sources {
			if s.Site == p.Site {
				f.Marks[a.ID+":read"] |= 1 << i
			}
		}
		next = 1
		if f.Marks[a.ID+":read"] == 15 {
			next = 2
		}
	case "review":
		if k == 0 {
			f.Marks[a.ID+":review"] = v.Review%len(a.File) + 1
		} else {
			delete(f.Marks, a.ID+":review")
		}
		next = 5
	default:
		switch v.Step {
		case 3:
			f.Marks[a.ID+":last"] = k + 1
			f.Marks[a.ID+":tested"] |= 1 << k
			if f.Marks[a.ID+":tested"] != 3 {
				next = 3
			}
		case 5:
			if k == len(a.Charge.Choices) {
				f.Marks[a.ID+":review"] = 1
				next = 5
			} else {
				f.Marks[a.ID+":charge"] = k + 1
			}
		case 6:
			delete(f.Marks, a.ID+":charge")
			if k == len(a.Proof.Choices) {
				next = 5
			} else if v.Allegation-1 != c.Owner || k != c.Reason {
				f.Marks[a.ID+":denied"] = 1
				next = 5
			} else {
				delete(f.Marks, a.ID+":denied")
			}
		case 7:
			f.Marks[a.ID+":policy"] = k + 1
		}
	}
	f.Marks[a.ID] = next
	f.questItem(a.ID+":version", 1)
	if a.task(f, "").Site == s.Site {
		f.detourHost = s.Site
	}
	return ""
}

func (a *seatInquiry) bench(f *fieldSession) string {
	if f.Marks[a.ID+":policy"] == 2 {
		return a.Policy.Site
	}
	return ""
}

func (a *seatInquiry) service(f *fieldSession, site fieldSite, use bool) string {
	v := a.view(f)
	if !v.Filed {
		return ""
	}
	if site.ID == a.Charge.Site {
		if use {
			f.Progress.Message = a.Cases[v.Seal-1].Outcome
		}
		return a.Read
	}
	if site.ID != a.Policy.Site || v.Policy != 1 {
		return ""
	}
	if !v.Ready {
		return a.Spent
	}
	if use {
		f.give(a.Supply, 1)
		f.Marks["picked:"+a.ID] = f.provisionDay()
		f.Progress.Message = a.Thanks
	}
	return a.Collect
}

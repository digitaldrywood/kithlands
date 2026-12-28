package main

import "fmt"

type spoolDeal struct {
	sideAttire
	Broker, Refusal, Swap, Dyer, Box jobPrompt
}
type pinePins struct {
	sideBrief
	Scraps             []jobPrompt
	Jaw, Test, Replace jobPrompt
	Outcomes           []string
	Correct            int
}
type pinView struct {
	Collected int  `json:"collected"`
	Shape     int  `json:"shape"`
	Tested    bool `json:"tested"`
	Fixed     bool `json:"fixed"`
}

func (f *fieldSession) initPinesSide(dir string) error {
	var d struct {
		Home  string `json:"pines_side"`
		Spool spoolDeal
		Pins  pinePins
	}
	if err := f.loadLocalJobs(dir, "pines_side", "pines_side", &d); err != nil {
		return err
	}
	s, p := &d.Spool, &d.Pins
	if d.Home != f.roost.Home || s.Previous != f.roost.Quests[1].ID || p.Previous != f.lift.Quests[0].ID || s.Level != 3 || p.Level != 5 || s.Slot != "head" || s.Form == "" || s.Display == "" || len(s.Broker.Choices) != 2 || len(p.Scraps) != 3 || len(p.Jaw.Choices) != 4 || len(p.Outcomes) != 4 || p.Correct < 0 || p.Correct >= 4 {
		return fmt.Errorf("invalid High Pines errands")
	}
	s.Broker.Hint = s.Broker.Line
	p.Jaw.Hint = p.Jaw.Line
	if err := f.addSide(&localSide{home: d.Home, host: s.Host, previous: s.Previous, quest: s.homelandJob, task: s.task, advance: s.advance, state: s.state, pay: s.pay}, s.Broker, s.Refusal, s.Swap, s.Dyer, s.Box); err != nil {
		return err
	}
	return f.addSide(&localSide{home: d.Home, host: p.Host, previous: p.Previous, quest: p.homelandJob, task: p.task, advance: p.advance, state: p.state}, append(p.Scraps, p.Jaw, p.Test, p.Replace)...)
}
func (s *spoolDeal) state(f *fieldSession) any { return f.Marks[s.ID] }
func (s *spoolDeal) task(f *fieldSession, _ string) jobStep {
	switch f.Marks[s.ID] {
	case 0:
		return jobStep{jobPrompt: s.Broker, mode: "barter", anyChoice: true}
	case 1:
		return jobStep{jobPrompt: s.Refusal, mode: "refuse"}
	case 2:
		return jobStep{jobPrompt: s.Swap, mode: "swap"}
	case 3:
		return jobStep{jobPrompt: s.Dyer, mode: "dye"}
	case 4:
		return jobStep{jobPrompt: s.Box, mode: "deliver"}
	default:
		return f.jobFinish(&s.homelandJob, s.Host)
	}
}
func (s *spoolDeal) advance(f *fieldSession, m jobStep, choice int) string {
	if m.mode == "barter" && choice == 1 {
		f.questItem(s.ID, 3)
	} else {
		f.questItem(s.ID, 1)
	}
	return ""
}
func (p *pinePins) view(f *fieldSession) pinView {
	return pinView{Collected: f.Marks[p.ID], Shape: f.Marks[p.Jaw.Site], Tested: f.Marks["tested:"+p.ID] > 0, Fixed: f.Marks[p.Replace.Site] > 0}
}
func (p *pinePins) state(f *fieldSession) any { return p.view(f) }
func (p *pinePins) task(f *fieldSession, requested string) jobStep {
	v := p.view(f)
	if v.Collected != 7 {
		step := localChoice(p.Scraps, v.Collected, requested, "collect")
		if step.Site == "" {
			return localChoice(p.Scraps, v.Collected, "", "collect")
		}
		return step
	}
	if v.Fixed {
		return f.jobFinish(&p.homelandJob, p.Host)
	}
	if v.Tested {
		return jobStep{jobPrompt: p.Replace, mode: "install"}
	}
	i := f.Marks["attempt:"+p.ID]
	if v.Shape > 0 {
		return jobStep{jobPrompt: p.Test, mode: "release", index: i}
	}
	return jobStep{jobPrompt: p.Jaw, mode: "fit", index: i, anyChoice: true}
}
func (p *pinePins) advance(f *fieldSession, m jobStep, choice int) string {
	switch m.mode {
	case "collect":
		f.questItem(p.ID, 1<<m.index)
	case "fit":
		f.questItem(p.Jaw.Site, choice+1)
	case "release":
		i := f.Marks[p.Jaw.Site] - 1
		if i < 0 || i >= len(p.Outcomes) {
			return ""
		}
		if i == p.Correct {
			f.questItem("tested:"+p.ID, 1)
		} else {
			delete(f.Marks, p.Jaw.Site)
		}
		f.questItem("attempt:"+p.ID, 1)
		return p.Outcomes[i] + " "
	case "install":
		f.questItem(p.Replace.Site, 1)
	}
	return ""
}

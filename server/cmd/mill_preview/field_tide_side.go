package main

import (
	"fmt"
	"strings"
)

type tideBeat struct {
	sideAttire
	Drum, Shutters, Conduct jobPrompt
	Pattern                 []int
}
type tidePearl struct {
	sideBrief
	Amber, Reverse string
	Gates          []jobPrompt
	Directions     []string
	Cage           jobPrompt
}
type beatView struct {
	Count int  `json:"count"`
	Long  int  `json:"long"`
	Led   bool `json:"led"`
}
type pearlView struct {
	Gates     int  `json:"gates"`
	Flow      int  `json:"flow"`
	Collected bool `json:"collected"`
}

func (f *fieldSession) initTideSide(dir string) error {
	var d struct {
		Home  string `json:"tide_side"`
		Beat  tideBeat
		Pearl tidePearl
	}
	if err := f.loadLocalJobs(dir, "tide_side", "tide_side", &d); err != nil {
		return err
	}
	b, p := &d.Beat, &d.Pearl
	if d.Home != f.conch.Home || b.Previous != f.conch.Quests[1].ID || p.Previous != f.choir.Quests[0].ID || b.Level != 3 || p.Level != 5 || b.Form == "" || b.Display == "" || b.Slot != "wrists" || len(b.Pattern) != 4 || len(b.Shutters.Choices) != 2 || b.Conduct.Site != b.Host || len(p.Gates) != 3 || len(p.Directions) != 2 || p.Reverse == "" || p.Amber == "" {
		return fmt.Errorf("invalid tide errands")
	}
	for _, n := range b.Pattern {
		if n < 0 || n > 1 {
			return fmt.Errorf("unknown shutter mark")
		}
	}
	if err := f.addSide(&localSide{home: d.Home, host: b.Host, previous: b.Previous, quest: b.homelandJob, task: b.task, advance: b.advance, state: b.state, pay: b.pay}, b.Drum, b.Shutters, b.Conduct); err != nil {
		return err
	}
	for i := range p.Gates {
		p.Gates[i].Choices = []string{p.Reverse}
	}
	return f.addSide(&localSide{home: d.Home, host: p.Host, previous: p.Previous, quest: p.homelandJob, task: p.task, advance: p.advance, state: p.state, pay: p.pay}, append(p.Gates, p.Cage)...)
}
func (b *tideBeat) state(f *fieldSession) any {
	return beatView{Count: f.Marks[b.ID], Long: f.Marks[b.Shutters.Site], Led: f.Marks[b.Conduct.Site] > 0}
}
func (b *tideBeat) task(f *fieldSession, requested string) jobStep {
	if f.Marks[b.Conduct.Site] > 0 {
		return f.jobFinish(&b.homelandJob, b.Host)
	}
	n := f.Marks[b.ID]
	if n >= len(b.Pattern) {
		return jobStep{jobPrompt: b.Conduct, mode: "conduct"}
	}
	if f.Marks[b.Drum.Site] == 0 || requested == b.Drum.Site {
		p := b.Drum
		labels := []string{}
		for _, i := range b.Pattern {
			labels = append(labels, b.Shutters.Choices[i])
		}
		p.Line += "\n" + strings.Join(labels, " / ")
		return jobStep{jobPrompt: p, mode: "drum", index: n}
	}
	p := b.Shutters
	p.Correct = b.Pattern[n]
	p.Task += fmt.Sprintf(" · %d/4", n+1)
	p.Hint += " " + p.Choices[p.Correct]
	return jobStep{jobPrompt: p, mode: "beat", index: n}
}
func (b *tideBeat) advance(f *fieldSession, m jobStep, choice int) string {
	switch m.mode {
	case "drum", "conduct":
		f.questItem(m.Site, 1)
	case "beat":
		if choice == 1 {
			f.questItem(m.Site, 1<<m.index)
		}
		f.questItem(b.ID, 1)
	}
	return ""
}
func (p *tidePearl) view(f *fieldSession) pearlView {
	v := pearlView{Collected: f.Marks[p.Cage.Site] > 0}
	for i, s := range p.Gates {
		pos := (f.Marks[s.Site] + i) % 2
		v.Gates |= pos << i
		if v.Flow == i && pos == 1-i%2 {
			v.Flow++
		}
	}
	return v
}
func (p *tidePearl) state(f *fieldSession) any { return p.view(f) }
func (p *tidePearl) task(f *fieldSession, requested string) jobStep {
	v := p.view(f)
	if v.Collected {
		return f.jobFinish(&p.homelandJob, p.Host)
	}
	index := v.Flow
	for i, g := range p.Gates {
		if requested == g.Site {
			index = i
			break
		}
	}
	if index >= 3 {
		return jobStep{jobPrompt: p.Cage, mode: "collect", index: f.Marks[p.ID]}
	}
	g := p.Gates[index]
	g.Line += "\n" + p.Directions[(v.Gates>>index)&1]
	g.Task += fmt.Sprintf(" · %d/3", v.Flow)
	return jobStep{jobPrompt: g, mode: "reverse", index: f.Marks[p.ID]}
}
func (p *tidePearl) advance(f *fieldSession, m jobStep, _ int) string {
	f.questItem(m.Site, 1)
	f.questItem(p.ID, 1)
	return ""
}
func (p *tidePearl) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	if !f.roomFor(companyBag) {
		return "", "", false
	}
	f.give(q.Item, q.Quantity)
	f.give(p.Amber, 1)
	return fmt.Sprintf("%s ×%d · %s ×1", f.material(q.Item).Name, q.Quantity, f.material(p.Amber).Name), "", true
}

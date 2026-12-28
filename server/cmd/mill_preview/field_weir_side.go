package main

import (
	"fmt"
	"math"
)

type netWork struct {
	sideBrief
	Nets  []jobPrompt
	Road  jobPrompt
	Retie string
}
type millWork struct {
	sideBrief
	Grate, Wheel    jobPrompt
	Bins            []jobPrompt
	Seconds         float64
	Missed, Trained string
}
type netView struct {
	Heights [3]int `json:"heights"`
	Seen    bool   `json:"seen"`
}
type millView struct {
	Left   float64 `json:"left"`
	Travel float64 `json:"travel"`
	Caught bool    `json:"caught"`
	Sorted int     `json:"sorted"`
}

func (f *fieldSession) initWeirSide(dir string) error {
	var d struct {
		Home   string `json:"weir_side"`
		Shirts netWork
		Sieve  millWork
	}
	if err := f.loadLocalJobs(dir, "weir_side", "weir_side", &d); err != nil {
		return err
	}
	n, w := &d.Shirts, &d.Sieve
	if d.Home != f.watchShift.Home || len(f.watchShift.Quests) < 4 || n.Previous != f.watchShift.Quests[1].ID || w.Previous != f.watchShift.Quests[3].ID || n.Level != 3 || w.Level != 5 || len(n.Nets) != 3 || len(n.Road.Choices) != 1 || n.Retie == "" || w.Seconds < 5 || len(w.Bins) != 3 || w.Missed == "" || w.Trained == "" {
		return fmt.Errorf("invalid weir jobs in %s", d.Home)
	}
	var mask int
	for _, p := range n.Nets {
		if len(p.Choices) != 3 || !p.valid() {
			return fmt.Errorf("invalid net %s", p.Site)
		}
		mask |= 1 << p.Correct
	}
	if mask != 7 {
		return fmt.Errorf("weir nets need three distinct heights")
	}
	if err := f.addSide(&localSide{home: d.Home, previous: n.Previous, host: n.Host, quest: n.homelandJob, task: n.task, advance: n.advance, state: n.state}, append(n.Nets, n.Road)...); err != nil {
		return err
	}
	return f.addSide(&localSide{home: d.Home, previous: w.Previous, host: w.Host, quest: w.homelandJob, task: w.task, advance: w.advance, state: w.state, pay: w.pay}, append(w.Bins, w.Grate, w.Wheel)...)
}

func (n *netWork) state(f *fieldSession) any {
	v := netView{Seen: f.Marks[n.Road.Site] > 0}
	for i, p := range n.Nets {
		v.Heights[i] = f.Marks[p.Site]
	}
	return v
}

func (n *netWork) task(f *fieldSession, requested string) jobStep {
	if f.Marks[n.Road.Site] > 0 {
		return f.jobFinish(&n.homelandJob, n.Host)
	}
	var next jobStep
	for i, p := range n.Nets {
		if f.Marks[p.Site] == 0 && (next.Site == "" || requested == p.Site) {
			if f.Marks["adjust:"+p.Site] > 0 {
				p.Line = p.Hint
			}
			next = jobStep{jobPrompt: p, mode: "tie", index: i, anyChoice: true}
		}
	}
	if next.Site != "" {
		return next
	}
	p := n.Road
	for i, net := range n.Nets {
		if f.Marks[net.Site] != net.Correct+1 {
			p.Line, p.Choices = net.Hint, []string{n.Retie}
			return jobStep{jobPrompt: p, mode: "adjust", index: i}
		}
	}
	return jobStep{jobPrompt: p, mode: "look"}
}

func (n *netWork) advance(f *fieldSession, m jobStep, choice int) string {
	switch m.mode {
	case "tie":
		f.Marks[m.Site] = choice + 1
	case "adjust":
		site := n.Nets[m.index].Site
		delete(f.Marks, site)
		f.Marks["adjust:"+site] = 1
	case "look":
		f.Marks[m.Site] = 1
	}
	f.dirty = true
	return ""
}

func (w *millWork) view(f *fieldSession) millView {
	left := max(0, f.Refill[w.Grate.Site]-f.Elapsed)
	return millView{Left: left, Travel: 1 - left/w.Seconds, Caught: f.Marks[w.Wheel.Site] > 0, Sorted: max(0, f.Marks[w.ID])}
}
func (w *millWork) state(f *fieldSession) any { return w.view(f) }
func (w *millWork) task(f *fieldSession, _ string) jobStep {
	v := w.view(f)
	if v.Caught {
		if v.Sorted >= len(w.Bins) {
			return f.jobFinish(&w.homelandJob, w.Host)
		}
		return jobStep{jobPrompt: w.Bins[v.Sorted], mode: "sift", index: v.Sorted}
	}
	tries := f.Marks[w.Grate.Site]
	if v.Left > 0 {
		p := w.Wheel
		p.Task = fmt.Sprintf("%s · %ds", p.Task, int(math.Ceil(v.Left)))
		return jobStep{jobPrompt: p, mode: "catch", index: tries}
	}
	p := w.Grate
	if tries > 0 {
		p.Line = w.Missed
	}
	return jobStep{jobPrompt: p, mode: "release", index: tries}
}
func (w *millWork) advance(f *fieldSession, m jobStep, _ int) string {
	switch m.mode {
	case "release":
		f.Refill[m.Site] = f.Elapsed + w.Seconds
		f.questItem(m.Site, 1)
	case "catch":
		delete(f.Refill, w.Grate.Site)
		f.questItem(m.Site, 1)
	case "sift":
		f.questItem(w.ID, 1)
	}
	return ""
}
func (w *millWork) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	if !f.roomFor(companyBag) {
		return "", "", false
	}
	count, notes := q.Quantity, q.Reward
	for _, r := range f.economy.Recipes {
		if r.ID == q.Item && f.tradeLevel(r.Profession) >= r.Level && f.knowsPattern(r) {
			count++
			notes = w.Trained
			break
		}
	}
	f.give(q.Item, count)
	return fmt.Sprintf("%s ×%d · %s", f.material(q.Item).Name, count, notes), "", true
}

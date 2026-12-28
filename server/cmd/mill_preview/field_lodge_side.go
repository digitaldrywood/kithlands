package main

import (
	"fmt"
	"slices"
)

type pressTin struct {
	sideBrief
	Lever, Drawer jobPrompt
	Strokes       []string
	Open          int
	Retry         string
}
type pressView struct {
	Stroke  int  `json:"stroke"`
	Braked  bool `json:"braked"`
	Removed bool `json:"removed"`
}
type lodgeRamp struct {
	sideBrief
	Cut, Cart jobPrompt
	Beds      []struct {
		Site  string
		Depth int
	}
	Check, Again, Depth string
}
type rampView struct {
	Wedges [3]int `json:"wedges"`
	Paved  bool   `json:"paved"`
}

func (f *fieldSession) initLodgeSide(dir string) error {
	var d struct {
		Home string `json:"lodge_side"`
		Tin  pressTin
		Ramp lodgeRamp
	}
	if err := f.loadLocalJobs(dir, "lodge_side", "lodge_side", &d); err != nil {
		return err
	}
	t, r := &d.Tin, &d.Ramp
	if d.Home != f.plumb.Home || t.Previous != f.plumb.Quests[1].ID || r.Previous != f.quorum.Quests[0].ID || t.Level != 3 || r.Level != 5 || len(t.Strokes) != 4 || t.Open < 0 || t.Open >= 4 || t.Retry == "" || len(t.Lever.Choices) != 2 || len(r.Beds) != 3 || len(r.Cut.Choices) != 3 || r.Depth == "" || r.Check == "" || r.Again == "" {
		return fmt.Errorf("invalid lodge jobs")
	}
	t.Lever.Line, t.Lever.Hint = t.Strokes[0], t.Retry
	if err := f.addSide(&localSide{home: d.Home, host: t.Host, previous: t.Previous, quest: t.homelandJob, task: t.task, advance: t.advance, state: t.state}, t.Lever, t.Drawer); err != nil {
		return err
	}
	mask := 0
	stops := []jobPrompt{r.Cart}
	for _, b := range r.Beds {
		if b.Depth < 3 || b.Depth > 5 {
			return fmt.Errorf("invalid ramp depth")
		}
		mask |= 1 << (b.Depth - 3)
		p := r.Cut
		p.Site, p.Line = b.Site, r.Depth
		stops = append(stops, p)
	}
	if mask != 7 {
		return fmt.Errorf("ramp needs three different wedges")
	}
	return f.addSide(&localSide{home: d.Home, host: r.Host, previous: r.Previous, quest: r.homelandJob, task: r.task, advance: r.advance, state: r.state}, stops...)
}
func (t *pressTin) view(f *fieldSession) pressView {
	return pressView{Stroke: f.Marks[t.Lever.Site] % 4, Braked: f.Marks[t.ID] > 0, Removed: f.Marks[t.Drawer.Site] > 0}
}
func (t *pressTin) state(f *fieldSession) any { return t.view(f) }
func (t *pressTin) task(f *fieldSession, _ string) jobStep {
	v := t.view(f)
	if v.Removed {
		return f.jobFinish(&t.homelandJob, t.Host)
	}
	if v.Braked {
		return jobStep{jobPrompt: t.Drawer, mode: "drawer"}
	}
	p := t.Lever
	p.Line = t.Strokes[v.Stroke]
	return jobStep{jobPrompt: p, mode: "wheel", index: f.Marks[p.Site], anyChoice: true}
}
func (t *pressTin) advance(f *fieldSession, m jobStep, choice int) string {
	switch {
	case m.mode == "drawer":
		f.questItem(m.Site, 1)
	case choice == 0:
		f.questItem(m.Site, 1)
	case t.view(f).Stroke == t.Open:
		f.questItem(t.ID, 1)
	default:
		return t.Retry
	}
	return ""
}
func (r *lodgeRamp) view(f *fieldSession) rampView {
	v := rampView{Paved: f.Marks[r.Cart.Site] > 0}
	for i, b := range r.Beds {
		v.Wedges[i] = f.Marks[b.Site]
	}
	return v
}
func (r *lodgeRamp) state(f *fieldSession) any { return r.view(f) }
func (r *lodgeRamp) task(f *fieldSession, requested string) jobStep {
	v := r.view(f)
	if v.Paved {
		return f.jobFinish(&r.homelandJob, r.Host)
	}
	next, match := -1, true
	var labels []string
	var cuts []int
	for i, b := range r.Beds {
		if v.Wedges[i] == 0 && (next < 0 || b.Site == requested) {
			next = i
		}
		if v.Wedges[i]+b.Depth != 6 {
			match = false
		}
		if !slices.Contains(v.Wedges[:], i+1) {
			labels = append(labels, r.Cut.Choices[i])
			cuts = append(cuts, i+1)
		}
	}
	if next >= 0 {
		b := r.Beds[next]
		p := r.Cut
		p.Site, p.Line, p.Choices = b.Site, fmt.Sprintf(r.Depth, f.place(b.Site).Name, b.Depth), labels
		p.Task += " · " + f.place(b.Site).Name
		return jobStep{jobPrompt: p, mode: "wedge", index: f.Marks[r.ID], choices: cuts, anyChoice: true}
	}
	p := r.Cart
	if !match {
		p.Line, p.Choices = r.Check, []string{r.Again}
		return jobStep{jobPrompt: p, mode: "reset", index: f.Marks[r.ID]}
	}
	return jobStep{jobPrompt: p, mode: "pave", index: f.Marks[r.ID]}
}
func (r *lodgeRamp) advance(f *fieldSession, m jobStep, choice int) string {
	switch m.mode {
	case "wedge":
		size := m.choices[choice]
		f.questItem(m.Site, size)
	case "reset":
		for _, b := range r.Beds {
			delete(f.Marks, b.Site)
		}
	case "pave":
		f.questItem(m.Site, 1)
	}
	f.questItem(r.ID, 1)
	return ""
}

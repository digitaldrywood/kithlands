package main

import "fmt"

const (
	eaveID     = "side_eaves"
	eaveCarry  = "eaves:carry"
	eaveRest   = "eaves:rest"
	eaveChoice = "eaves:choice"
)

type eaveTurn struct {
	point
	Task string
}

type eaveDeal struct {
	Stock, Take, End, Visit string
	Units, Cost             int
}

type eaveJob struct {
	sideBrief
	West, Rack, East, Shed                                      jobPrompt
	Radius                                                      float64
	Turns                                                       [][]eaveTurn
	Company, Tilt                                               []string
	Outcomes                                                    []eaveDeal
	Missed, Resume, Retry, Braced, Greet, Trade, Short, Receipt string
}

type eaveView struct {
	Turn   *point  `json:"turn,omitempty"`
	Radius float64 `json:"radius,omitempty"`
	Leg    int     `json:"leg,omitempty"`
	Roof   int     `json:"roof,omitempty"`
}

func (a *eaveJob) register(f *fieldSession, home string) error {
	if a.ID != eaveID || a.Level != 20 || a.Previous != "coal_roof" || a.XP != 0 || f.material(a.Item).ID == "" || len(a.Company) != 2 || len(a.Turns) != 2 || len(a.Outcomes) != 2 || len(a.Tilt) != 2 || a.Radius <= 0 || len(a.Rack.Choices) != 2 || len(a.Shed.Choices) != 2 || a.Missed == "" || a.Retry == "" || a.Braced == "" || a.Resume == "" || a.Trade == "" || a.Short == "" || a.Receipt == "" || a.Greet == "" {
		return fmt.Errorf("invalid tile yard")
	}
	for i, d := range a.Outcomes {
		if a.Company[i] == "" || a.Tilt[i] == "" || len(a.Turns[i]) != 2 || f.material(d.Stock).ID == "" || f.material(d.Take).ID == "" || d.Units < 1 || d.Cost <= d.Units*f.material(d.Stock).Value || d.End == "" || d.Visit == "" {
			return fmt.Errorf("invalid tile crew %d", i)
		}
		for _, t := range a.Turns[i] {
			if t.Task == "" || len(f.mesh.route(f.place(a.Host).point, t.point)) == 0 {
				return fmt.Errorf("unreachable tile turn %v", t.point)
			}
		}
	}
	return f.addSide(&localSide{home: home, previous: a.Previous, host: a.Host, quest: a.homelandJob, revise: a.revise, detail: a.detail, task: a.task, advance: a.advance, pay: a.pay, service: a.service, state: a.state}, a.West, a.Rack, a.East, a.Shed)
}

func (a *eaveJob) detail(f *fieldSession, row *journalEntry, m jobStep) {
	if m.mode == "hold" {
		t := a.turn(f, m.index)
		row.Beacon = &fieldSite{ID: a.ID + "_turn", Name: t.Task, Kind: "search", Prop: "quest", point: t.point}
	}
}

func (a *eaveJob) revise(f *fieldSession, q *homelandJob) {
	q.Hook = a.Company[f.shoalIndex(choirRoof)] + " " + q.Hook
	if choice := f.Marks[eaveChoice]; choice >= 1 && choice <= 2 {
		q.Finish = a.Outcomes[choice-1].End + " " + q.Finish
	}
}

func (a *eaveJob) turn(f *fieldSession, leg int) eaveTurn {
	return a.Turns[f.shoalIndex(choirRoof)^(leg-1)][leg-1]
}

func (a *eaveJob) state(f *fieldSession) any {
	if f.done(a.ID) {
		return eaveView{Roof: f.Marks[eaveChoice]}
	}
	if leg := f.Marks[eaveCarry]; leg == 1 || leg == 2 {
		t := a.turn(f, leg)
		return eaveView{Turn: &t.point, Leg: leg, Radius: a.Radius}
	}
	return eaveView{}
}

func (f *fieldSession) turnEaves(from, to point) {
	if f.errandID() != "rook" || f.done(eaveID) {
		return
	}
	a := f.flue.eaves
	if a == nil || f.Marks["accepted:"+a.ID] == 0 {
		return
	}
	v := a.state(f).(eaveView)
	if v.Turn == nil {
		return
	}
	if closestOnSegment(from, to, *v.Turn).dist(*v.Turn) <= v.Radius {
		delete(f.Marks, eaveCarry)
		f.questItem(aheadEaves(v.Leg), 1)
		f.Progress.Message = a.task(f, "").Task
		return
	}
	m := a.task(f, "")
	if f.near(f.place(m.Site)) {
		delete(f.Marks, eaveCarry)
		f.questItem(eaveRest, 1)
		f.Progress.Message = a.task(f, "").Task
	}
}

func aheadEaves(leg int) string { return fmt.Sprintf("eaves:passed:%d", leg) }

func (a *eaveJob) task(f *fieldSession, _ string) jobStep {
	if f.Marks[eaveChoice] != 0 {
		q := a.homelandJob
		a.revise(f, &q)
		return f.jobFinish(&q, a.Host)
	}
	if f.Marks[a.East.Site] > 0 {
		return jobStep{jobPrompt: a.Shed, mode: "build", anyChoice: true}
	}
	leg := 1
	if f.Marks[a.Rack.Site] > 0 {
		leg = 2
	}
	start, next := a.West, a.Rack
	if leg == 2 {
		start, next = a.Rack, a.East
	}
	if f.Marks[start.Site] == 0 {
		return jobStep{jobPrompt: start, mode: "lift"}
	}
	if f.Marks[eaveCarry] == leg {
		next.Task = a.turn(f, leg).Task
		return jobStep{jobPrompt: next, mode: "hold", index: leg}
	}
	if f.Marks[aheadEaves(leg)] == 0 {
		start.Line, start.Task, start.Choices, start.Correct = a.Missed, a.Retry, []string{a.Resume}, 0
		return jobStep{jobPrompt: start, mode: "again", index: f.Marks[eaveRest]}
	}
	if leg == 1 {
		next.Correct = f.shoalIndex(choirRoof)
		next.Line = a.Tilt[next.Correct] + " " + next.Line
	}
	return jobStep{jobPrompt: next, mode: "brace", index: leg}
}

func (a *eaveJob) advance(f *fieldSession, m jobStep, k int) string {
	switch m.mode {
	case "build":
		f.questItem(eaveChoice, k+1)
		return a.Outcomes[k].End + " "
	case "lift", "brace":
		f.questItem(m.Site, 1)
		if m.Site == a.East.Site {
			return ""
		}
	}
	leg := 1
	if m.Site == a.Rack.Site {
		leg = 2
	}
	f.Marks[eaveCarry] = leg
	f.dirty = true
	return a.Braced + " "
}

func (a *eaveJob) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	i := f.Marks[eaveChoice]
	if i < 1 || i > 2 || f.done(a.ID) || !f.roomFor(companyBag) {
		return "", "", false
	}
	d := a.Outcomes[i-1]
	f.give(q.Item, q.Quantity)
	f.give(d.Stock, d.Units)
	return fmt.Sprintf("%d × %s · %d × %s", q.Quantity, f.material(q.Item).Name, d.Units, f.material(d.Stock).Name), "", true
}

func (a *eaveJob) service(f *fieldSession, site fieldSite, use bool) string {
	i := f.Marks[eaveChoice]
	if i < 1 || i > 2 || !f.done(a.ID) {
		return ""
	}
	d := a.Outcomes[i-1]
	switch site.ID {
	case a.Host:
		if use {
			f.Progress.Message = d.Visit
		}
		return a.Greet
	case a.Shed.Site:
		take, stock := f.material(d.Take).Name, f.material(d.Stock).Name
		if use {
			if f.Gold < d.Cost || !f.nightSpare(d.Take) {
				f.Progress.Message = fmt.Sprintf(a.Short, take, d.Cost)
			} else if f.roomFor(companyBag) && f.take(d.Take, 1) {
				f.Gold -= d.Cost
				f.give(d.Stock, d.Units)
				f.Progress.Message = fmt.Sprintf(a.Receipt, d.Units, stock, d.Cost)
			}
		}
		return fmt.Sprintf(a.Trade, take, d.Cost, d.Units, stock)
	}
	return ""
}

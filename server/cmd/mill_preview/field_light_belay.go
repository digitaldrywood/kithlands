package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	belayFirst = "tidal:spare"
	belayPhase = "tidal:belay"
	belayRetry = "tidal:slipped"
)

type rigFeed struct {
	Name, Warning  string
	Windup, Radius float64
	Below, Heal    int
}

type spareLine struct {
	Feed                           rigFeed
	Guard, Warning, Manual, Result string
	Stages                         [3]riverStep
}

type lightBelay struct {
	FryWatch           point
	Shift              struct{ Tracker, Hint, Question, Cost, Move string }
	Lead, Reset, Retie string
	Set                [2]string
	Lines              [2]spareLine
}

type belayView struct {
	Side  int `json:"side"`
	Phase int `json:"phase"`
}

func (d *lightBelay) check(f *fieldSession) error {
	if slices.Contains([]string{d.Shift.Tracker, d.Shift.Hint, d.Shift.Question, d.Shift.Cost, d.Shift.Move}, "") || d.Lead == "" || d.Reset == "" || d.Retie == "" || d.Lines[0].Guard == d.Lines[1].Guard {
		return fmt.Errorf("invalid winch")
	}
	if len(f.rules.Levels) >= 19 {
		bloom := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == d.Lines[1].Guard })
		fry := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == "shoal_darter" })
		if bloom < 0 || fry < 0 {
			return fmt.Errorf("missing rudder patrol")
		}
		a, b := f.world.Patrols[bloom], f.world.Patrols[fry]
		if a.Group == "" || a.Group != b.Group || !f.mesh.clear(b.point, d.FryWatch) || !f.mesh.clear(d.FryWatch, a.point) || d.FryWatch.Z >= a.Z || d.FryWatch.dist(a.point) > pursuitRange {
			return fmt.Errorf("invalid rudder approach")
		}
	}
	seen := map[string]bool{}
	for i, l := range d.Lines {
		at := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == l.Guard && f.shoalIsland(p.point) == 4 })
		if slices.Contains([]string{d.Set[i], l.Warning, l.Manual, l.Result}, "") || at < 0 {
			return fmt.Errorf("missing rig guard %s", l.Guard)
		}
		p := f.world.Patrols[at]
		b := l.Feed
		if p.Opener == nil || p.FollowUp == nil || slices.Contains([]string{p.Opener.Name, p.FollowUp.Name, f.rules.Foes[p.Kind].Cast, ""}, b.Name) || b.Warning == "" || b.Windup < 1.5 || b.Radius <= 0 || b.Below <= 0 || b.Below >= 100 || b.Heal <= 0 || b.Heal+b.Below > 100 {
			return fmt.Errorf("invalid rig feed for %s", l.Guard)
		}
		for _, s := range l.Stages {
			a := f.place(s.Site)
			if seen[s.Site] || a.Kind != "toll" || !strings.HasPrefix(s.Site, shoalPrefix) || f.shoalIsland(a.point) != 4 || s.Line == "" || s.Task == "" || s.Retry == "" || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || slices.Contains(s.Choices, "") {
				return fmt.Errorf("invalid belay post %s", s.Site)
			}
			seen[s.Site] = true
		}
	}
	return nil
}

func (f *fieldSession) belayMark(key string) int {
	limit := 2
	if key == belayRetry {
		limit = 3
	}
	if n := f.Marks[key]; n >= 0 && n <= limit {
		return n
	}
	return 0
}

func (f *fieldSession) slackRig() {
	if f.Marks[dockRigPlan] == 0 {
		f.Marks[dockRigPlan] = dockRigSlow
	}
	delete(f.Marks, lightPort)
	delete(f.Marks, lightStarboard)
	delete(f.Marks, belayFirst)
	f.Progress.Message = f.secondToll.shoals.Lightship.Belay.Retie
	f.dirty = true
}

func rigIndex(i, n int) int {
	if i == 13 && n == 1 {
		return 1
	}
	if i == 14 && n == 0 {
		return 0
	}
	return -1
}

func (f *fieldSession) clearRigGuard(id string) {
	for i, l := range f.secondToll.shoals.Lightship.Belay.Lines {
		if l.Guard == id {
			if f.Marks[dockRigPlan] == dockRigRun && f.Marks["rig:clear:"+id] == 0 {
				f.Marks[dockRigSaved] |= 1 << i
				if f.dockRigAssist() {
					f.Progress.Message += " · " + f.secondToll.shoals.Lightship.Cradle.Reward
				}
			}
			f.Marks["rig:clear:"+id] = 1
		}
	}
}

func (f *fieldSession) rigGuard(i, n int) *spareLine {
	k := rigIndex(i, n)
	if k < 0 || f.belayMark(belayFirst) == 0 {
		return nil
	}
	l := &f.secondToll.shoals.Lightship.Belay.Lines[k]
	if f.Marks["rig:clear:"+l.Guard] != 0 {
		return nil
	}
	for j := range f.Foes {
		if f.Foes[j].ID == l.Guard && f.Foes[j].HP <= 0 {
			return nil
		}
	}
	if f.Marks[dockRigPlan] == dockRigRun {
		a := *l
		d := &f.secondToll.shoals.Lightship.Cradle
		a.Warning = d.Watch[k]
		if f.guardHelper(l.Guard) != nil {
			a.Warning = d.Relief[k]
		}
		if f.belayMark(belayFirst) != k+1 && f.foe(d.Helpers[k]) != nil {
			a.Warning += " " + d.Alert[k]
		}
		return &a
	}
	if s := &f.secondToll.shoals.WorkSignal; s.Foes[0] == l.Guard && s.armed(f) {
		advised := *l
		advised.Warning = s.Warning
		if f.guardHelper(l.Guard) != nil {
			advised.Warning = s.Help
		}
		return &advised
	}
	if h := f.guardHelper(l.Guard); h != nil {
		advised := *l
		advised.Warning = h.Warning
		return &advised
	}
	return l
}

func (f *fieldSession) rigObjective(i, n int, q *questDef) {
	k := rigIndex(i, n)
	if k < 0 || f.belayMark(belayFirst) == 0 {
		return
	}
	d := &f.secondToll.shoals
	t := &d.Lightship.Cradle.Tracker[k]
	if f.belayMark(belayFirst) == k+1 && f.Marks[dockRigPlan] != dockRigRun {
		l := &f.secondToll.shoals.Lightship.Belay.Lines[k]
		s := l.Stages[f.belayMark(belayPhase)]
		q.To, q.Objective = s.Site, t.Posts[f.belayMark(belayPhase)]
		q.Description += " " + s.Task + " " + l.Manual
	} else if l := f.rigGuard(i, n); l != nil {
		q.Description += " " + l.Warning
		q.Objective = t.Approach
		if k == 1 && f.canShiftLine() {
			q.Objective = d.Lightship.Belay.Shift.Tracker
			q.Description += " " + d.Lightship.Belay.Shift.Hint
		}
		running := f.Marks[dockRigPlan] == dockRigRun
		if running {
			q.Objective = t.Single
		}
		if (running && f.belayMark(belayFirst) != k+1 || k == 1 && d.WorkSignal.armed(f)) && f.foe(d.Lightship.Cradle.Helpers[k]) != nil {
			q.Objective = t.Pair
		}
	}
}

func (f *fieldSession) activeBelay() (*spareLine, *questDef) {
	side := f.belayMark(belayFirst)
	if f.Marks[dockRigPlan] == dockRigRun || side < 1 || side > 2 || !f.done("shoal_rig") || len(f.secondToll.shoals.Jobs) < 15 {
		return nil, nil
	}
	d := &f.secondToll.shoals
	i := 15 - side
	q := &d.Jobs[i].Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || rigIndex(i, f.progress(*q)) != side-1 {
		return nil, nil
	}
	return &d.Lightship.Belay.Lines[side-1], q
}

func (f *fieldSession) belayView() *belayView {
	if f.belayMark(belayFirst) == 0 || f.shoalIsland(f.anchor()) != 4 {
		return nil
	}
	if l, _ := f.activeBelay(); l == nil {
		return nil
	}
	return &belayView{Side: f.belayMark(belayFirst), Phase: f.belayMark(belayPhase)}
}

func (f *fieldSession) canShiftLine() bool {
	d := &f.secondToll.shoals
	if len(d.Jobs) <= 14 || f.Marks[dockRigPlan] != dockRigSlow || f.belayMark(belayFirst) != 1 || f.Marks[belayPhase] != 0 || d.WorkSignal.armed(f) {
		return false
	}
	q := &d.Jobs[13].Quest
	if !f.done(q.After) || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.progress(*q) != 1 || f.done(d.Jobs[14].Quest.ID) {
		return false
	}
	for i := range d.Lightship.Belay.Lines {
		id := d.Lightship.Belay.Lines[i].Guard
		if f.Marks["rig:clear:"+id] != 0 || f.foe(id) == nil {
			return false
		}
	}
	return true
}

func (f *fieldSession) shiftWinch(id string) bool {
	d := &f.secondToll.shoals
	return len(d.Jobs) > 12 && id == d.Jobs[12].Steps[2].Site && f.canShiftLine() && !f.inBattle()
}

func (f *fieldSession) belayCard(id string, c *councilCard, add func(string, string)) bool {
	if f.shiftWinch(id) {
		d := &f.secondToll.shoals
		s := d.Lightship.Belay.Shift
		c.Quest, c.Question, c.Clue = d.Jobs[13].Quest.Name, s.Question, s.Cost
		add("belay:shift", s.Move)
		add("leave", d.Leave)
		return true
	}
	l, q := f.activeBelay()
	if l == nil {
		return false
	}
	n := f.belayMark(belayPhase)
	s := l.Stages[n]
	if s.Site != id {
		return false
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if retry := f.belayMark(belayRetry); retry != 0 {
		c.Question = l.Stages[retry-1].Retry
	}
	for k, v := range s.Choices {
		add(fmt.Sprintf("belay:%d:%d", n, k), v)
	}
	return true
}

func (f *fieldSession) belayReply(id, verb string) {
	if verb == "belay:shift" {
		if f.shiftWinch(id) && f.near(f.place(id)) {
			f.Marks[belayFirst] = 2
			f.Progress.Message = f.secondToll.shoals.Lightship.Belay.Lines[1].Result
			f.dirty = true
		}
		return
	}
	l, q := f.activeBelay()
	if l == nil {
		return
	}
	n := f.belayMark(belayPhase)
	s := l.Stages[n]
	if s.Site != id {
		return
	}
	f.dirty = true
	if verb != fmt.Sprintf("belay:%d:%d", n, s.Correct) {
		f.Marks[belayRetry] = n + 1
		f.Marks[belayPhase] = max(0, n-1)
		f.Progress.Message = s.Retry
		return
	}
	delete(f.Marks, belayRetry)
	if n+1 < len(l.Stages) {
		f.Marks[belayPhase] = n + 1
		f.Progress.Message = l.Stages[n+1].Task
		return
	}
	delete(f.Marks, belayPhase)
	f.questItem(q.Event, 1)
	f.Progress.Message = f.shoalStep(15-f.belayMark(belayFirst), f.progress(*q)).Task
}

func (f *fieldSession) rigFeed(id string) *rigFeed {
	lines := &f.secondToll.shoals.Lightship.Belay.Lines
	for i := range lines {
		if id == lines[i].Guard && (f.belayMark(belayFirst) == 2-i || f.Marks[dockRigPlan] == dockRigRun && f.belayMark(belayFirst) != 0) && f.Marks["rig:clear:"+id] == 0 {
			return &lines[i].Feed
		}
	}
	return nil
}

func (f *fieldSession) startRigFeed(e *foeState, p patrol, pos point) bool {
	b := f.rigFeed(e.ID)
	if b == nil || p.Opener == nil || p.FollowUp == nil || e.HP*100 > e.MaxHP*b.Below || e.dist(pos) > p.Opener.Reach || !f.mesh.clear(e.point, pos) {
		return false
	}
	e.BraceSpent = true
	if h := f.guardHelper(e.ID); h != nil {
		e.Stun = b.Windup
		f.events = append(f.events, fieldEvent{Kind: "technique", Actor: e.ID, Target: e.ID, Label: h.Credit, StoppedCast: b.Name})
		f.Progress.Message = h.Stopped
		return true
	}
	f.markCast(e, b.Name, b.Windup, b.Radius, pos)
	return true
}

func (f *fieldSession) finishRigFeed(e *foeState, p patrol, b *rigFeed, center point, exposed int) {
	if e.HP <= 0 {
		return
	}
	if exposed == 0 {
		f.Progress.Message = b.Name + " • Feeding stopped"
		return
	}
	gain := min(e.MaxHP-e.HP, e.MaxHP*b.Heal/100)
	e.HP += gain
	f.events = append(f.events, fieldEvent{Actor: e.ID, Target: e.ID, Kind: "mend", Amount: -gain})
	f.Progress.Message = fmt.Sprintf("%s recovered %d HP", e.Name, gain)
	if f.Marks[dockRigPlan] == dockRigRun && f.Marks[dockRigMiss] == 0 {
		f.questItem(dockRigMiss, 1)
		f.Progress.Message += " · " + f.secondToll.shoals.Lightship.Cradle.Lost
	}
	if s := p.FollowUp; s != nil {
		f.markCast(e, s.Name, s.Windup, s.Radius, center)
	}
}

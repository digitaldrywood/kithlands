package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	awningWork    = "coal:stretch"
	awningUntil   = "coal:green"
	awningFront   = "coal:tile"
	awningBridge  = "coal:awning-bridge"
	awningPledged = 1
	awningGather  = 2
	awningJoin    = 3
	awningReturn  = 4
	awningBuilt   = 5
)

type awningLine struct {
	Offer, Pledge, Lead, Plan, Start, Finish, Build, Thanks, Call, Cost, Spent, Kept string
	End                                                                              [2]string
	Gather                                                                           riverStep
}

type spareAwning struct {
	Water                      [2]string
	Lines                      [2]awningLine
	Join                       riverStep
	Width, Carry, Retry, Leave string
	Seconds                    int
}

func (d *spareAwning) check(f *fieldSession) error {
	if slices.Contains(d.Water[:], "") || d.Seconds < 1 || strings.Count(d.Carry, "%d") != 1 || strings.Count(d.Width, "%d") != 1 || d.Retry == "" || d.Leave == "" || strings.Count(d.Join.Line, "%d") != 2 {
		return fmt.Errorf("invalid spare roof work")
	}
	for i, b := range d.Lines {
		if slices.Contains([]string{b.Offer, b.Pledge, b.Lead, b.Plan, b.Start, b.Finish, b.Build, b.Thanks, b.Call, b.Cost, b.Spent, b.Kept, b.End[0], b.End[1]}, "") {
			return fmt.Errorf("missing spare roof line %d", i)
		}
	}
	for i, s := range []riverStep{d.Lines[0].Gather, d.Lines[1].Gather, d.Join} {
		if site := f.place(s.Site); site.Kind != "toll" || !strings.HasPrefix(s.Site, sowPrefix) || !f.inCoal(site.point) || s.Task == "" || s.Line == "" || len(s.Choices) != [3]int{2, 2, 3}[i] || slices.Contains(s.Choices, "") || s.Correct < 0 || s.Correct >= len(s.Choices) || s.Retry == "" {
			return fmt.Errorf("invalid spare roof station %d", i)
		}
	}
	return nil
}

func (f *fieldSession) awningLine() *awningLine {
	k := f.Marks[coalWater]
	if len(f.rules.Levels) < 20 || !f.done("coal_water") || k < 1 || k > 2 {
		return nil
	}
	return &f.secondToll.coal.Sounding.Awning.Lines[k-1]
}

func (f *fieldSession) awningTime() int {
	return int(math.Ceil(float64(f.Marks[awningUntil])/1000 - f.Elapsed))
}

func (f *fieldSession) awningWidth() int {
	return 6 + int((f.Seed>>4)&1)
}

func (f *fieldSession) awningStep(s riverStep) riverStep {
	b := f.awningLine()
	if b == nil {
		return s
	}
	d := &f.secondToll.coal.Sounding.Awning
	switch f.Marks[awningWork] {
	case awningPledged:
		s.Line = b.Plan
	case awningGather:
		s = b.Gather
		if f.Marks[coalWater] == 2 {
			s.Line += " " + fmt.Sprintf(d.Width, f.awningWidth())
		} else {
			s.Line += " " + fmt.Sprintf(d.Carry, d.Seconds)
		}
	case awningJoin:
		s = d.Join
		s.Line = fmt.Sprintf(s.Line, f.awningWidth(), f.Marks[awningFront])
	case awningReturn:
		s.Task = b.Finish
		if f.Marks[coalWater] == 1 {
			if f.awningTime() <= 0 {
				s.Task = d.Retry
			} else {
				s.Task = fmt.Sprintf(d.Carry, f.awningTime())
			}
		}
	}
	return s
}

func (f *fieldSession) awningCard(j *coalJob, site string, c *councilCard, add func(string, string)) bool {
	b := f.awningLine()
	stage := f.Marks[awningWork]
	if b == nil || stage < awningPledged || stage > awningReturn {
		return false
	}
	base := j.Steps[3]
	s := f.awningStep(base)
	c.Quest = j.Quest.Name
	d := &f.secondToll.coal.Sounding.Awning
	if site == base.Site {
		c.Question, c.Clue = s.Task, s.Line
		switch {
		case stage == awningPledged:
			add("3:0", base.Choices[0])
			add("awning:start", b.Start)
			return true
		case stage == awningReturn && (f.Marks[coalWater] != 1 || f.awningTime() > 0):
			c.Clue = b.Build
			add("awning:finish", b.Finish)
		case stage == awningReturn:
			c.Clue = d.Retry
			add("awning:start", b.Start)
		default:
			c.Clue = b.Plan
		}
		add("3:0", d.Leave)
		return true
	}
	if site != s.Site {
		return false
	}
	c.Question, c.Clue = s.Task, s.Line
	if f.Marks["retry:"+site] != 0 {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("awning:%d:%d", stage, i), label)
	}
	add("awning:leave", d.Leave)
	return true
}

func (f *fieldSession) awningReply(j *coalJob, site, verb string) {
	b := f.awningLine()
	if b == nil || !f.near(f.place(site)) || f.inBattle() {
		return
	}
	d := &f.secondToll.coal.Sounding.Awning
	stage := f.Marks[awningWork]
	base := j.Steps[3]
	s := f.awningStep(base)
	switch {
	case site == base.Site && verb == "3:0":
		delete(f.Marks, awningWork)
		f.questItem(j.Quest.Event, 1)
	case site == base.Site && verb == "awning:start" && (stage == awningPledged || stage == awningReturn && f.Marks[coalWater] == 1 && f.awningTime() <= 0):
		f.Marks[awningWork] = awningGather
	case site == base.Site && verb == "awning:finish" && stage == awningReturn:
		if f.Marks[coalWater] == 1 && f.awningTime() <= 0 {
			f.Progress.Message = d.Retry
			f.detourHost = site
			return
		}
		f.Marks[awningWork] = awningBuilt
		f.questItem(j.Quest.Event, 1)
	case site == s.Site && (stage == awningGather || stage == awningJoin):
		pick := -1
		for i := range s.Choices {
			if verb == fmt.Sprintf("awning:%d:%d", stage, i) {
				pick = i
			}
		}
		switch {
		case verb == "awning:leave":
			delete(f.Marks, awningWork)
		case pick < 0:
			return
		case stage == awningGather && f.Marks[coalWater] == 2:
			f.Marks[awningFront] = 3 + pick
			f.Marks[awningWork] = awningJoin
		case stage == awningGather && pick == s.Correct:
			f.Marks[awningUntil] = int(math.Round(f.Elapsed*1000)) + 1000*d.Seconds
			f.Marks[awningWork] = awningReturn
		case stage == awningJoin && f.Marks[awningFront]+3+pick-1 == f.awningWidth():
			f.Marks[awningWork] = awningReturn
		default:
			f.Marks["retry:"+site] = 1
			f.Progress.Message = s.Retry
			f.detourHost = site
			f.dirty = true
			return
		}
	default:
		return
	}
	delete(f.Marks, "retry:"+site)
	f.dirty = true
	if f.Marks[awningWork] != awningReturn {
		delete(f.Marks, awningUntil)
	}
	if f.Marks[awningWork] != awningJoin {
		delete(f.Marks, awningFront)
	}
	f.Progress.Message = f.awningStep(base).Task
	if f.progress(j.Quest) == j.Quest.Goal {
		f.Progress.Message = j.Quest.ReturnNote
	}
}

func (f *fieldSession) builtAwning() *awningLine {
	if f.Marks[awningWork] != awningBuilt || !f.done(draftQuest) {
		return nil
	}
	return f.awningLine()
}

func (f *fieldSession) awningEnd() string {
	b := f.builtAwning()
	roof := f.Marks[choirRoof]
	if b == nil || roof < 1 || roof > 2 {
		return ""
	}
	if f.Marks[awningBridge] != 0 {
		return b.Spent
	}
	return b.End[roof-1]
}

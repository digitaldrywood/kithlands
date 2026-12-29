package main

import (
	"fmt"
	"math"
	"strings"
)

const (
	cinderHeat  = "cinder:heat"
	cinderWards = "cinder:wards"
	cinderTrip  = "cinder:trip"
	cinderBowl  = "cinder:brazier"
	cinderFire  = "cinder:fire"
)

type cinderRoute struct {
	Home, Near, Far, South, North      jobPrompt
	Bring, Run, Portable, Live, Replay string
}
type cinderJob struct {
	sideBrief
	Limit, Bonus             int
	Extra, Out, Meter, Again string
	Deliver                  []string
	Forge                    jobPrompt
	Routes                   []cinderRoute
}
type cinderView struct {
	Cold  int  `json:"cold"`
	Heat  int  `json:"heat"`
	Limit int  `json:"limit"`
	Wards int  `json:"wards"`
	Fire  int  `json:"fire"`
	Done  bool `json:"done"`
}

func (f *fieldSession) initCinder(dir string) error {
	var d struct {
		Cinder string
		Errand cinderJob
	}
	if err := f.loadLocalJobs(dir, "cinder", "cinder", &d); err != nil {
		return err
	}
	a := &d.Errand
	if d.Cinder != f.flue.Home || a.ID != "side_cinder" || a.Level != 7 || a.Previous != f.flue.Quests[2].ID || len(a.Routes) != 2 || len(a.Deliver) != 2 || a.Limit < 1 || a.Bonus < 1 || a.Extra == "" || a.Item == "" || a.Out == "" || a.Again == "" || !strings.Contains(a.Meter, "%d") || !strings.Contains(a.Meter, "%s") || len(a.Forge.Choices) != 2 {
		return fmt.Errorf("invalid charcoal pits")
	}
	stops := []jobPrompt{a.Forge}
	for _, r := range a.Routes {
		if r.Near.Site != r.North.Site || r.Far.Site != r.South.Site || len(r.South.Choices) != 2 || len(r.North.Choices) != 2 || r.Bring == "" || r.Run == "" || r.Portable == "" || r.Live == "" || r.Replay == "" {
			return fmt.Errorf("invalid charcoal route %s", r.Home.Site)
		}
		stops = append(stops, r.Home, r.Near, r.Far, r.South, r.North)
	}
	return f.addSide(&localSide{home: d.Cinder, previous: a.Previous, host: a.Host, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, pay: a.pay, service: a.revisit}, stops...)
}

func (a *cinderJob) view(f *fieldSession) cinderView {
	return cinderView{Cold: 3 - max(1, min(2, f.Marks["flue_route"])), Heat: (f.Marks[cinderHeat] + 999) / 1000, Limit: a.Limit, Wards: f.Marks[cinderWards], Fire: f.Marks[cinderFire], Done: f.done(a.ID)}
}
func (a *cinderJob) state(f *fieldSession) any { return a.view(f) }

func (a *cinderJob) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	r := a.Routes[v.Cold-1]
	trip := f.Marks[cinderTrip]
	switch {
	case v.Fire != 0:
		return f.jobFinish(&a.homelandJob, a.Host)
	case f.Marks[r.Home.Site] == 0:
		return jobStep{jobPrompt: r.Home, mode: "visit"}
	case f.Marks[r.Near.Site] == 0:
		return jobStep{jobPrompt: r.Near, mode: "trace"}
	case f.Marks[r.Far.Site] == 0:
		return jobStep{jobPrompt: r.Far, mode: "trace"}
	case f.Marks[cinderBowl] > 0:
		return jobStep{jobPrompt: jobPrompt{Site: r.Home.Site, Task: r.Bring, Line: r.Portable, Choices: a.Deliver[:1]}, mode: "brazier", index: trip}
	case v.Heat == 0 || requested == a.Forge.Site:
		p := a.Forge
		if trip > 0 && v.Heat == 0 {
			p.Task = a.Out
		}
		return jobStep{jobPrompt: p, mode: "carry", anyChoice: true, index: trip}
	}
	s := jobStep{jobPrompt: r.South, mode: "south", anyChoice: true, index: trip}
	if v.Wards == 1 {
		s.jobPrompt, s.mode = r.North, "north"
	} else if v.Wards == 3 {
		s.jobPrompt, s.mode = jobPrompt{Site: r.Home.Site, Task: r.Run, Line: r.Live, Choices: a.Deliver[1:]}, "light"
	}
	s.Task = fmt.Sprintf(a.Meter, v.Heat, s.Task)
	s.Line += " " + a.Again
	return s
}

func (f *fieldSession) dropCinder() {
	delete(f.Marks, cinderHeat)
	delete(f.Marks, cinderWards)
	f.dirty = true
}

func (f *fieldSession) carryCinder(distance float64) {
	f.Marks[cinderHeat] -= int(math.Round(distance * 1000))
	if f.Marks[cinderHeat] <= 0 {
		f.dropCinder()
		if s := f.sideAt("side_cinder_forge"); s != nil {
			f.Progress.Message = s.task(f, "").Task
		}
	}
	f.dirty = true
}

func (a *cinderJob) advance(f *fieldSession, s jobStep, k int) string {
	switch s.mode {
	case "carry":
		f.dropCinder()
		f.questItem(cinderTrip, 1)
		if k == 0 {
			f.questItem(cinderBowl, 1)
		} else {
			f.Marks[cinderHeat] = a.Limit * 1000
		}
	case "south", "north":
		if k != s.Correct {
			f.dropCinder()
			return s.Hint + " "
		}
		f.Marks[cinderHeat] = a.Limit * 1000
		if s.mode == "south" {
			f.Marks[cinderWards] = 1
		} else {
			f.Marks[cinderWards] = 3
		}
		f.dirty = true
	case "light":
		f.dropCinder()
		f.questItem(cinderFire, 2)
	case "brazier":
		delete(f.Marks, cinderBowl)
		f.questItem(cinderFire, 1)
	default:
		f.questItem(s.Site, 1)
	}
	return ""
}

func (a *cinderJob) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	v := a.view(f)
	if v.Done || v.Fire == 0 {
		return "", "", false
	}
	f.give(q.Item, q.Quantity)
	loot := fmt.Sprintf("%s ×%d", f.material(q.Item).Name, q.Quantity)
	if v.Fire == 2 {
		f.give(a.Extra, a.Bonus)
		loot += fmt.Sprintf(" · %s ×%d", f.material(a.Extra).Name, a.Bonus)
	}
	return loot, "", true
}

func (a *cinderJob) revisit(f *fieldSession, site fieldSite, use bool) string {
	v := a.view(f)
	r := a.Routes[v.Cold-1]
	if site.ID != r.Home.Site || !v.Done {
		return ""
	}
	if use {
		f.Progress.Message = r.Portable
		if v.Fire == 2 {
			f.Progress.Message = r.Live
		}
	}
	return r.Replay
}

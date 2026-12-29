package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const beaconQuest = "side_beacon"

type reefGuide struct {
	sideBrief
	Witnesses, Launch, Turns                                              []jobPrompt
	Stations                                                              [][]string
	Names, Lanes, Commands, Currents, Results                             []string
	Trips                                                                 [][]reefLeg
	Channel                                                               []float64
	Speed                                                                 float64
	Choose                                                                jobPrompt
	Far, Landing, Heading, Flash, Lost, Retry, Clear, Wait, Sail, Arrival string
	credit                                                                string
}

type reefLeg struct{ Goal, Drift int }

type reefView struct {
	point
	Active   bool `json:"active"`
	Grounded bool `json:"grounded"`
	Venue    int  `json:"venue"`
	Credit   int  `json:"credit"`
	Step     int  `json:"step"`
	Lane     int  `json:"lane"`
	Goal     int  `json:"goal"`
	Drift    int  `json:"drift"`
	Leg      int  `json:"leg"`
	Watch    int  `json:"watch"`
}

func (f *fieldSession) initTideBeacon(dir, previous string) error {
	var d struct {
		Home  string `json:"tide_beacon"`
		Guide reefGuide
	}
	if err := f.loadLocalJobs(dir, "tide_beacon", "tide_beacon", &d); err != nil {
		return err
	}
	a := &d.Guide
	a.credit = previous + ":credit"
	if d.Home != f.choir.Home || a.ID != beaconQuest || a.Previous != previous || a.Level != 9 || len(a.Witnesses) != 2 || len(a.Launch) != 2 || len(a.Turns) != 2 || len(a.Trips) != 2 || len(a.Results) != 2 || len(a.Choose.Choices) != 2 || len(a.Stations) != 4 || len(a.Names) != 4 || len(a.Lanes) != 3 || len(a.Commands) != 3 || len(a.Currents) != 3 || len(a.Channel) != 3 || a.Speed <= 0 {
		return fmt.Errorf("invalid reef patrol")
	}
	if a.Landing == "" || f.place(a.Landing).Kind != "side" || a.Far == "" || a.Lost == "" || a.Retry == "" || a.Clear == "" || a.Wait == "" || a.Sail == "" || a.Arrival == "" || strings.Count(a.Heading, "%s") != 4 || strings.Count(a.Flash, "%s") != 1 {
		return fmt.Errorf("invalid sea wall directions")
	}
	s := &localSide{home: d.Home, host: a.Host, quest: a.homelandJob, previous: a.Previous, state: a.state, task: a.task, advance: a.advance, service: a.ferry, bench: a.bench}
	stops := []jobPrompt{a.Choose}
	for i, tr := range a.Trips {
		if len(tr) != 8 || a.Launch[i].Site != a.Choose.Site || a.Turns[i].Site != a.Far || a.Results[i] == "" {
			return fmt.Errorf("invalid reef crossing %d", i+1)
		}
		lane := 2
		for j, g := range tr {
			if j == 4 {
				lane = 2
			}
			if g.Goal < 1 || g.Goal > 3 || g.Drift < -1 || g.Drift > 1 || g.Goal-lane-g.Drift < -1 || g.Goal-lane-g.Drift > 1 {
				return fmt.Errorf("unreachable reef gate %d", j+1)
			}
			lane = g.Goal
		}
		s.road = append(s.road, a.Witnesses[i].Site)
		stops = append(stops, a.Witnesses[i], a.Launch[i], a.Turns[i])
	}
	for i, row := range a.Stations {
		if len(row) != 3 || a.Names[i] == "" {
			return fmt.Errorf("invalid signal station %d", i+1)
		}
		for j, id := range row {
			stops = append(stops, jobPrompt{Site: id, Task: a.Names[i], Line: a.Flash, Choices: []string{a.Commands[j]}})
		}
	}
	return f.addSide(s, stops...)
}

func (a *reefGuide) view(f *fieldSession) reefView {
	v := reefView{Step: f.Marks[a.ID], Venue: min(2, max(1, f.Marks["choir_venue"])), Credit: min(2, max(1, f.Marks[a.credit]))}
	if f.done(a.ID) {
		v.Watch = f.Marks[a.ID+":watch"]
		return v
	}
	var start, end float64
	var from int
	switch v.Step {
	case 2, 3, 4, 5:
		v.Leg = v.Step - 1
		start = f.place(a.Choose.Site).Z
		end = f.place(a.Stations[v.Leg-1][1]).Z
		from = 1
	case 7, 8, 9, 10:
		v.Leg = v.Step - 2
		start = f.place(a.Far).Z
		end = f.place(a.Stations[8-v.Leg][1]).Z
		from = 5
	default:
		return v
	}
	v.Active = true
	v.Grounded = f.Marks[a.ID+":miss"] > 0
	trip := a.Trips[v.Credit-1]
	v.Lane = 2
	if v.Leg > from {
		v.Lane = trip[v.Leg-2].Goal
		prev := v.Leg - 2
		if v.Leg > 4 {
			prev = 9 - v.Leg
		}
		start = f.place(a.Stations[prev][1]).Z
	}
	g := trip[v.Leg-1]
	v.Goal = g.Goal
	v.Drift = g.Drift
	v.X = a.Channel[v.Lane-1]
	distance := max(0., f.Elapsed-float64(f.Marks[a.ID+":cast"])/10) * a.Speed
	v.Z = start + math.Copysign(min(distance, math.Abs(end-start)), end-start)
	return v
}
func (a *reefGuide) state(f *fieldSession) any { return a.view(f) }
func (a *reefGuide) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	s := jobStep{mode: "guide", index: v.Step}
	switch {
	case v.Step == 0:
		s.jobPrompt = a.Witnesses[v.Credit-1]
	case v.Step == 1:
		s.jobPrompt = a.Launch[v.Venue-1]
	case v.Active:
		row := v.Leg - 1
		if v.Leg > 4 {
			row = 8 - v.Leg
		}
		signal := slices.Index(a.Stations[row], requested)
		if signal < 0 {
			signal = 1
		}
		text := fmt.Sprintf(a.Heading, a.Names[row], a.Lanes[v.Lane-1], a.Currents[v.Drift+1], a.Lanes[v.Goal-1])
		s.Site = a.Stations[row][signal]
		s.Task = text
		s.Line = fmt.Sprintf(a.Flash, a.Commands[signal])
		if v.Grounded {
			s.Line = a.Retry + " " + s.Line
		}
		s.Choices = []string{a.Commands[signal]}
	case v.Step == 6:
		s.jobPrompt = a.Turns[v.Credit-1]
	case v.Step == 11:
		s.jobPrompt = a.Choose
		s.anyChoice = true
	default:
		s = f.jobFinish(&a.homelandJob, a.Host)
		if watch := f.Marks[a.ID+":watch"]; watch == 1 || watch == 2 {
			s.Line += " " + a.Results[watch-1]
		}
	}
	return s
}

func (a *reefGuide) advance(f *fieldSession, s jobStep, k int) string {
	v := a.view(f)
	if v.Active {
		row := v.Leg - 1
		if v.Leg > 4 {
			row = 8 - v.Leg
		}
		shift := slices.Index(a.Stations[row], s.Site) - 1
		if v.Lane+shift+v.Drift != v.Goal {
			f.Marks[a.ID+":miss"] = 1
			f.dirty = true
			return a.Lost + " "
		}
		delete(f.Marks, a.ID+":miss")
	}
	if v.Step == 11 {
		f.Marks[a.ID+":watch"] = k + 1
	}
	f.Marks[a.ID+":cast"] = int(math.Round(f.Elapsed * 10))
	f.questItem(a.ID, 1)
	if v.Active {
		return a.Clear + " "
	}
	return ""
}

func (a *reefGuide) bench(f *fieldSession) string {
	if f.Marks[a.ID+":watch"] == 2 {
		return a.Choose.Site
	}
	return ""
}

func (a *reefGuide) ferry(f *fieldSession, site fieldSite, use bool) string {
	if !f.done(a.ID) || f.Marks[a.ID+":watch"] != 1 {
		return ""
	}
	dest := a.Landing
	if site.ID == a.Landing {
		dest = a.Choose.Site
	} else if site.ID != a.Choose.Site {
		return ""
	}
	landing := f.place(dest)
	if use {
		if run, _ := f.activeFellow(); run != nil || f.Casting.Remaining > 0 || f.companionCasting() {
			f.Progress.Message = a.Wait
		} else {
			f.resetActions()
			f.warpInFormation(landing.point)
			f.Progress.Message = a.Arrival + " " + landing.Name
		}
	}
	return a.Sail + " " + landing.Name
}

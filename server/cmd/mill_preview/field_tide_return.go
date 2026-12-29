package main

import (
	"fmt"
	"math"
)

type refrainDef struct {
	sideBrief
	Tower, Set, Credit    jobPrompt
	Clues, Lessons, Bells []jobPrompt
	Lines                 []string
	Notes                 [][]int
	Tempo, Duration       float64
	Retry, Play           string
}
type portSong struct {
	Step    int     `json:"step"`
	Clues   int     `json:"clues"`
	Credit  int     `json:"credit"`
	Venue   int     `json:"venue"`
	Note    int     `json:"note"`
	Left    float64 `json:"left"`
	Open    bool    `json:"open"`
	Playing int     `json:"playing"`
	Voice   int     `json:"voice"`
	Cue     int     `json:"cue"`
	Source  string  `json:"source"`
}
type brokerDef struct {
	homelandElite
	Pull   float64
	Steps  []string
	Escape string
}

func (f *fieldSession) initTideReturn(dir string) error {
	var d struct {
		Home    string `json:"tide_return"`
		Refrain refrainDef
		Siphon  brokerDef
	}
	if err := f.loadLocalJobs(dir, "tide_return", "tide_return", &d); err != nil {
		return err
	}
	a, h := &d.Refrain, &d.Siphon
	if d.Home != f.choir.Home || a.Level != 8 || a.Previous != f.choir.Quests[2].ID || len(a.Clues) != 4 || len(a.Lessons) != 2 || len(a.Bells) != 3 || len(a.Lines) != 2 || len(a.Notes) != 2 || a.Tempo <= 0 || a.Duration <= 0 || a.Retry == "" || a.Play == "" || a.Tower.Site != a.Set.Site || a.Set.Site != a.Credit.Site || len(a.Credit.Choices) != 2 {
		return fmt.Errorf("invalid harbor score")
	}
	for _, notes := range a.Notes {
		if len(notes) != 5 {
			return fmt.Errorf("invalid refrain")
		}
		for _, n := range notes {
			if n < 0 || n >= len(a.Bells) {
				return fmt.Errorf("unknown voice")
			}
		}
	}
	if len(h.Steps) != 4 || len(h.Marks) != 4 || h.Pull <= 0 || h.Escape == "" {
		return fmt.Errorf("invalid airlocks")
	}
	s := &localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, task: a.task, advance: a.advance, state: a.state, service: a.signal, outpost: a.Tower.Site, road: []string{a.Tower.Site}}
	for _, p := range a.Clues {
		s.road = append(s.road, p.Site)
	}
	prompts := append([]jobPrompt{a.Tower, a.Set, a.Credit}, a.Clues...)
	prompts = append(prompts, a.Bells...)
	if err := f.addSide(s, append(prompts, a.Lessons...)...); err != nil {
		return err
	}
	h.guide = h.marker
	h.tick = h.current
	h.resolve = h.wave
	if err := f.addHomelandElite(d.Home, a.Previous, &h.homelandElite); err != nil {
		return err
	}
	return f.initTideBeacon(dir, a.ID)
}
func (a *refrainDef) view(f *fieldSession) portSong {
	v := portSong{Step: f.Marks[a.ID], Clues: f.Marks[a.ID+":clues"], Credit: f.Marks[a.ID+":credit"], Venue: min(2, max(1, f.Marks["choir_venue"])), Note: f.Marks[a.ID+":note"], Open: f.done(a.ID)}
	if v.Step == 5 {
		v.Left = max(0., f.Refill[a.ID]-f.Elapsed)
		if v.Left > 0 {
			v.Cue = 1 + a.Notes[v.Venue-1][v.Note]
		}
	}
	if v.Open {
		progress := a.Duration - (f.Refill[a.Host] - f.Elapsed)
		if progress >= a.Duration && f.errandID() == f.choir.Home {
			progress = math.Mod(f.Elapsed, f.choir.Interval) - 4*f.choir.Beat
		}
		if progress >= 0 && progress < a.Duration {
			v.Playing = 1 + min(4, int(progress*5/a.Duration))
			v.Voice = 1 + a.Notes[v.Venue-1][v.Playing-1]
			v.Source = a.Tower.Site
			if f.errandID() == f.choir.Home {
				v.Source = a.Lessons[v.Venue-1].Site
			}
		}
	}
	return v
}
func (a *refrainDef) state(f *fieldSession) any { return a.view(f) }
func (a *refrainDef) signal(f *fieldSession, site fieldSite, use bool) string {
	v := a.view(f)
	if site.ID != a.Tower.Site && site.ID != a.Lessons[v.Venue-1].Site {
		return ""
	}
	if use && v.Credit > 0 && v.Credit <= len(a.Lines) {
		if v.Playing == 0 {
			f.Refill[a.Host] = f.Elapsed + a.Duration
		}
		f.Progress.Message = a.Lines[v.Credit-1]
	}
	return a.Play
}
func (a *refrainDef) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	m := jobStep{mode: "score", index: v.Step}
	switch v.Step {
	case 0:
		m.jobPrompt = a.Tower
	case 1:
		for i, p := range a.Clues {
			if v.Clues&(1<<i) != 0 || i%2 == 1 && v.Clues&(1<<(i-1)) == 0 {
				continue
			}
			if m.Site == "" || requested == p.Site {
				m.jobPrompt = p
				m.mode = "clue"
				m.index = i
			}
		}
	case 2:
		m.jobPrompt = a.Set
	case 3:
		m.jobPrompt = a.Credit
		m.anyChoice = true
	case 4:
		m.jobPrompt = a.Lessons[v.Venue-1]
	case 5:
		if v.Left <= 0 {
			m.mode = "restart"
			m.jobPrompt = a.Lessons[v.Venue-1]
			m.Line = a.Retry + " " + m.Line
			break
		}
		m.mode = "play"
		m.index = v.Note
		m.jobPrompt = a.Bells[a.Notes[v.Venue-1][v.Note]]
		for _, p := range a.Bells {
			if requested == p.Site {
				m.jobPrompt = p
			}
		}
		m.Task += fmt.Sprintf(" · %d/5 · %ds", v.Note, int(math.Ceil(v.Left)))
	default:
		m = f.jobFinish(&a.homelandJob, a.Host)
		if v.Credit > 0 && v.Credit <= 2 {
			m.Line += " " + a.Lines[v.Credit-1]
		}
	}
	return m
}
func (a *refrainDef) advance(f *fieldSession, m jobStep, i int) string {
	v := a.view(f)
	switch m.mode {
	case "clue":
		f.questItem(a.ID+":clues", 1<<m.index)
		if f.Marks[a.ID+":clues"] != 15 {
			return ""
		}
	case "play":
		if m.Site != a.Bells[a.Notes[v.Venue-1][v.Note]].Site {
			delete(f.Marks, a.ID+":note")
			f.Refill[a.ID] = f.Elapsed + a.Tempo
			f.dirty = true
			return a.Retry + " "
		}
		f.questItem(a.ID+":note", 1)
		if v.Note < 4 {
			return ""
		}
	case "restart":
		delete(f.Marks, a.ID+":note")
		f.Refill[a.ID] = f.Elapsed + a.Tempo
		f.dirty = true
		return ""
	default:
		if v.Step == 3 {
			f.questItem(a.ID+":credit", i+1)
		}
		if v.Step == 4 {
			f.Refill[a.ID] = f.Elapsed + a.Tempo
		}
	}
	f.questItem(a.ID, 1)
	return ""
}
func (h *brokerDef) target(v *eliteAttempt) int { return (v.Hits + 2*v.Last) % 4 }
func (h *brokerDef) marker(e *foeState, p *jobPrompt) {
	if e.Remaining > 0 {
		p.Site, p.Task = h.Claim.Site, h.Escape
		return
	}
	i := h.target(e.Trial)
	p.Site, p.Task = h.Marks[i], fmt.Sprintf("%s · %d/2", h.Steps[i], e.Trial.Last)
	if e.Trial.Clock > 0 {
		p.Task += fmt.Sprintf(" · %ds", int(math.Ceil(e.Trial.Clock)))
	}
}
func (h *brokerDef) current(f *fieldSession, e *foeState, dt float64) bool {
	v := e.Trial
	if e.Remaining > 0 || v.Open > 0 {
		return false
	}
	if v.Clock <= 0 {
		v.Clock = h.Interval
	}
	v.Clock -= dt
	if v.Clock <= 0 {
		v.Clock, v.Last = 0, 0
		f.markCast(e, h.Cast, h.Windup, h.Radius, e.point)
		f.Progress.Message = h.Escape
		return true
	}
	i := h.target(v)
	e.Status = h.Steps[i]
	leader := f.anchor()
	if leader.dist(f.place(h.Marks[i]).point) <= h.Near {
		v.Last++
		f.dirty = true
		if v.Last == 2 {
			v.Clock, v.Last, v.Open = 0, 0, h.Window
			v.Hits++
			f.Progress.Message = h.Hit
		} else {
			f.Progress.Message = h.Steps[h.target(v)]
		}
		return true
	}
	if leader.dist(e.point) > .84 && f.mesh.clear(leader, e.point) {
		f.Members[f.Leader] = leader.toward(e.point, min(h.Pull*dt, leader.dist(e.point)-.84))
	}
	return true
}
func (h *brokerDef) wave(_ *fieldSession, e *foeState, _ point) bool {
	e.Trial.Clock, e.Trial.Last = 0, 0
	return false
}

package main

import (
	"fmt"
	"math"
)

const (
	lifelineQuest = "side_lifeline"
	watchWalking  = lifelineQuest + ":walking"
	watchX        = lifelineQuest + ":x"
	watchZ        = lifelineQuest + ":z"
	watchVersion  = lifelineQuest + ":version"
	watchCleared  = lifelineQuest + ":cleared"
	watchSaved    = lifelineQuest + ":saved"
	watchDuty     = lifelineQuest + ":duty"
	watchScout    = lifelineQuest + ":scout"
)

type lifelineDef struct {
	sideBrief
	Speed, Leash, Gap                                                         float64
	Vents                                                                     []fieldRect
	Find, Pause, Resume, Anchor, Extra, Choice, Post                          jobPrompt
	Wind, Route                                                               []jobPrompt
	Orders, Lots                                                              []string
	Provisions                                                                []struct{ Item, Offer, Taken string }
	Regroup, Blocked, Bonus, Alone, Other, Helper, Lead, Secure, Scout, Spent string
	start                                                                     point
	premium                                                                   string
}

type lifelineView struct {
	point
	Project   int         `json:"project"`
	Premium   int         `json:"premium"`
	Stage     int         `json:"stage"`
	Lane      int         `json:"lane"`
	Active    bool        `json:"active"`
	Following bool        `json:"following"`
	Held      bool        `json:"held"`
	Cleared   int         `json:"cleared"`
	Rescued   bool        `json:"rescued"`
	Duty      int         `json:"duty"`
	Ready     bool        `json:"ready"`
	Vents     []fieldRect `json:"vents"`
}

func (f *fieldSession) initLifeline(dir, previous string) error {
	var d struct {
		Home  string `json:"cloister_lifeline"`
		Watch lifelineDef
	}
	if err := f.loadLocalJobs(dir, "cloister_lifeline", "cloister_lifeline", &d); err != nil {
		return err
	}
	a := &d.Watch
	if d.Home != f.wage.Home || a.ID != lifelineQuest || a.Level != 9 || a.Previous != previous || len(a.Wind) != 2 || len(a.Route) != 2 || len(a.Orders) != 2 || len(a.Lots) != 3 || len(a.Provisions) != 2 || len(a.Vents) != 2 || a.Leash <= a.Gap || a.Gap <= 0 || a.Speed <= 0 || len(a.Post.Choices) != 2 || len(a.Choice.Choices) != 2 || a.Find.Site != a.Pause.Site || a.Find.Site != a.Resume.Site || a.Find.Site != a.Choice.Site || a.Secure == "" || a.Lead == "" || a.Helper == "" || a.Other == "" || a.Regroup == "" || a.Blocked == "" || a.Bonus == "" || a.Alone == "" || a.Spent == "" || a.Scout == "" {
		return fmt.Errorf("invalid cloister lifeline")
	}
	for i, r := range a.Route {
		v, p := a.Vents[i], a.Provisions[i]
		if r.Site != a.Post.Site || r.Line == "" || r.Task == "" || a.Orders[i] == "" || min(v.D, v.W) <= 0 || !v.inside(point{f.place(a.Wind[i].Site).X, v.Z}) || p.Item == "" || p.Offer == "" || p.Taken == "" {
			return fmt.Errorf("invalid cloister gallery %d", i)
		}
	}
	a.premium = previous + ":premium"
	a.start = f.place(a.Find.Site).point
	f.wage.watch = a
	return f.addSide(&localSide{home: d.Home, host: a.Host, previous: a.Previous, quest: a.homelandJob, state: a.state, task: a.task, advance: a.advance, service: a.serve}, a.Find, a.Pause, a.Resume, a.Anchor, a.Wind[0], a.Wind[1], a.Extra, a.Choice, a.Post)
}
func (f *fieldSession) lifelinePosition() point {
	return point{float64(f.Marks[watchX]) / 1000, float64(f.Marks[watchZ]) / 1000}
}
func (f *fieldSession) placeWatch(at point) {
	f.Marks[watchX] = int(math.Round(at.X * 1000))
	f.Marks[watchZ] = int(math.Round(at.Z * 1000))
	f.dirty = true
}
func (f *fieldSession) holdLifeline() {
	if f.Marks[watchWalking] > 0 {
		delete(f.Marks, watchWalking)
		f.questItem(watchVersion, 1)
	}
}
func (a *lifelineDef) view(f *fieldSession) lifelineView {
	v := lifelineView{Project: min(2, max(1, f.Marks["wage_service"])), Premium: min(3, max(1, f.Marks[a.premium])), Stage: f.Marks[a.ID], Cleared: f.Marks[watchCleared], Rescued: f.Marks[watchSaved] > 0, Vents: a.Vents, point: a.start}
	v.Lane = v.Project
	if v.Stage != 0 {
		v.point = f.lifelinePosition()
	}
	v.Active = v.Stage >= 1 && v.Stage <= 3
	v.Following = v.Active && f.Marks[watchWalking] > 0
	v.Held = v.Active && !v.Following
	if f.done(a.ID) {
		v.Duty = f.Marks[watchDuty]
		v.Ready = v.Duty != 0 && f.Marks["picked:"+a.ID] < f.provisionDay()
	}
	return v
}
func (a *lifelineDef) state(f *fieldSession) any { return a.view(f) }
func (f *fieldSession) walkLifeline(dt float64) {
	a := f.wage.watch
	if a == nil || f.errandID() != f.wage.Home || f.departed() || f.inBattle() || f.Progress.HP[f.Leader] <= 0 {
		f.holdLifeline()
		return
	}
	at, to := f.lifelinePosition(), f.anchor()
	gap := at.dist(to)
	if gap > a.Leash {
		f.holdLifeline()
		f.Progress.Message = a.Regroup
		return
	}
	if gap <= a.Gap || f.detourHost != "" {
		return
	}
	next := f.mesh.approach(at, to, min(gap-a.Gap, a.Speed*dt))
	for i, v := range a.Vents {
		if v.inside(next) && f.Marks[watchCleared]&(1<<i) == 0 {
			f.holdLifeline()
			f.Progress.Message = a.Blocked
			return
		}
	}
	f.placeWatch(next)
}

func (a *lifelineDef) task(f *fieldSession, requested string) jobStep {
	v := a.view(f)
	step := func(p jobPrompt, mode string) jobStep {
		return jobStep{jobPrompt: p, mode: mode, index: f.Marks[watchVersion], anyChoice: true}
	}
	switch v.Stage {
	case 0:
		return step(a.Find, "take")
	case 1, 3:
		if v.Held {
			return step(a.Resume, "resume")
		}
		target := a.Anchor
		mode := "tie"
		if v.Stage == 3 {
			target = a.Post
			target.Line = a.Route[v.Lane-1].Line + " " + target.Line
			mode = "post"
		}
		if v.dist(f.place(target.Site).point) > 3.4 {
			if requested == a.Pause.Site {
				return step(a.Pause, "pause")
			}
			if v.Stage == 3 {
				target.Task = a.Route[v.Lane-1].Task
			}
			return step(target, "hold")
		}
		if mode == "tie" {
			target.Line += " " + a.Orders[v.Lane-1] + " " + a.Lots[v.Premium-1]
		}
		return step(target, mode)
	case 2:
		if v.Cleared == 0 {
			return step(a.Wind[v.Lane-1], "wind")
		}
		if v.Rescued {
			p := a.Resume
			p.Choices = []string{a.Lead}
			return step(p, "depart")
		}
		if requested == a.Find.Site || f.Marks[watchScout] == 0 {
			p := a.Choice
			if v.Premium == 3 {
				p.Choices = []string{a.Lead, a.Helper}
				p.Line += " " + a.Lots[2]
			}
			return step(p, "choice")
		}
		if v.Cleared != 3 {
			p := a.Wind[2-v.Lane]
			p.Task = a.Other
			return step(p, "wind")
		}
		return step(a.Extra, "lift")
	default:
		p := f.jobFinish(&a.homelandJob, a.Host)
		if v.Rescued {
			p.Line += " " + a.Bonus
		} else {
			p.Line += " " + a.Alone
		}
		return p
	}
}
func (a *lifelineDef) advance(f *fieldSession, s jobStep, k int) string {
	v := a.view(f)
	f.questItem(watchVersion, 1)
	switch s.mode {
	case "take":
		f.placeWatch(a.start)
		f.Marks[a.ID] = 1
		f.Marks[watchWalking] = 1
	case "pause":
		f.holdLifeline()
		return a.Regroup + " "
	case "resume":
		f.Marks[watchWalking] = 1
	case "tie", "post":
		target := f.place(s.Site).point
		if v.dist(target) > 3.4 {
			return a.Secure + " "
		}
		f.holdLifeline()
		f.Marks[a.ID]++
		if s.mode == "post" {
			f.Marks[watchDuty] = k + 1
		}
	case "wind":
		if v.Cleared != 0 || v.Premium == 2 {
			f.Marks[watchCleared] = 3
		} else {
			f.Marks[watchCleared] = 1 << (v.Lane - 1)
		}
	case "choice", "depart":
		if k == 1 {
			if v.Premium == 3 {
				f.Marks[watchSaved] = 1
				return a.Bonus + " "
			}
			f.Marks[watchScout] = 1
			return a.Scout + " "
		}
		f.Marks[watchCleared] = 1 << (v.Lane - 1)
		f.Marks[a.ID] = 3
		f.Marks[watchWalking] = 1
	case "lift":
		f.Marks[watchSaved] = 1
		return a.Bonus + " "
	}
	return ""
}
func (a *lifelineDef) serve(f *fieldSession, site fieldSite, use bool) string {
	if site.ID != a.Post.Site {
		return ""
	}
	v := a.view(f)
	if v.Duty < 1 || v.Duty > len(a.Provisions) {
		return ""
	}
	if !v.Ready {
		return a.Spent
	}
	p := a.Provisions[v.Duty-1]
	if use {
		qty := 1
		if v.Rescued {
			qty++
		}
		f.give(p.Item, qty)
		f.Marks["picked:"+a.ID] = f.provisionDay()
		f.Progress.Message = fmt.Sprintf("%s ×%d", p.Taken, qty)
	}
	return p.Offer
}

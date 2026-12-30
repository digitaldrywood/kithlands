package main

import (
	"fmt"
	"slices"
)

const (
	lineQuest   = "vale_line"
	lineEvent   = "line:crew"
	lineHelp    = "line:supper"
	captainMinn = "vale_minn"
	lineStation = "toll_chart_line"
	lineNet     = "toll_chart_net"
)

type lineRescue struct {
	Quest                                     questDef
	Slot, Food, Enter, Exit                   string
	Nest, Snare, Brother, Cut                 string
	Guard, Net, Supper, Hungry, Feed, Walk    string
	Lever, Signal, Assist, Risk, Pull, Battle string
	Book, Recovered, Take, Waiver, Receipt    string
	Swings                                    []fieldPhase
	Help                                      fieldPhase
	helped                                    []fieldPhase
}

func (f *fieldSession) checkLineRescue() error {
	d := &f.secondToll.survey.Rescue
	q := &d.Quest
	if q.ID != lineQuest || q.After != "winter_light" || q.Level != 5 || q.NPC != "winter_pilot" || len(d.Swings) != 2 || d.Swings[0].Threshold != 100 || d.Help.Threshold != d.Swings[1].Threshold || d.Help.Windup <= d.Swings[1].Windup || d.Help.Radius >= d.Swings[1].Radius {
		return fmt.Errorf("invalid crew or captain")
	}
	if slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, q.ReadyLine, d.Food, d.Enter, d.Exit, d.Nest, d.Snare, d.Brother, d.Cut, d.Guard, d.Net, d.Supper, d.Hungry, d.Feed, d.Walk, d.Lever, d.Signal, d.Assist, d.Risk, d.Pull, d.Battle, d.Book, d.Recovered, d.Take, d.Waiver, d.Receipt}, "") {
		return fmt.Errorf("incomplete Vale rescue")
	}
	if f.place(lineStation).Kind != "toll" || f.place(lineNet).Kind != "toll" || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == captainMinn && p.Level == q.Level && p.Opener != nil && f.mesh.clear(p.point, f.place(lineStation).point)
	}) {
		return fmt.Errorf("missing line crew")
	}
	for _, phase := range []fieldPhase{d.Swings[0], d.Swings[1], d.Help} {
		if phase.Name == "" || phase.Radius <= 0 || phase.Windup <= 0 || phase.Frequency < 2 || phase.Interval <= 0 || phase.Threshold <= 0 || phase.Threshold > 100 {
			return fmt.Errorf("invalid rescue phase %q", phase.Name)
		}
	}
	q.Goal, q.Event = 5, lineEvent
	d.helped = []fieldPhase{d.Swings[0], d.Help}
	return f.registerSaltFitting(*q, d.Slot, "shoulders")
}

func (f *fieldSession) lineSwings() []fieldPhase {
	d := &f.secondToll.survey.Rescue
	if f.Marks[lineHelp] > 0 {
		return d.helped
	}
	return d.Swings
}

func (f *fieldSession) minnActive() bool {
	return f.Marks["accepted:"+lineQuest] > 0 && f.Marks[lineEvent] == 3 && !f.done(lineQuest)
}

func (f *fieldSession) prepareMinn() {
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID != captainMinn {
			continue
		}
		if !f.minnActive() {
			e.HP = 0
			e.Chasing = false
		} else if e.HP == 0 {
			f.revivePatrol(captainMinn)
		}
		return
	}
}

func (f *fieldSession) appendLineRescue(book []questDef, inside bool) []questDef {
	d := &f.secondToll.survey.Rescue
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[lineEvent] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if inside {
			q.To, q.Objective = "vault_exit", d.Exit
		}
	case !inside:
		q.To, q.Objective = "gateway", d.Enter
	default:
		q.To = lineStation
		switch f.Marks[lineEvent] {
		case 0:
			q.Objective = d.Snare
			if f.saltGuardAlive("vault_nave") {
				q.Objective = d.Nest
			}
		case 1:
			q.To, q.Objective = lineNet, d.Net
			if f.saltGuardAlive("vault_flood") || f.saltGuardAlive("vault_flood_sentry") {
				q.Objective = d.Guard
			}
		case 2:
			q.Objective = d.Lever
		case 3:
			q.Objective = d.Battle
		case 4:
			q.Objective = d.Book
		}
	}
	return append(book, q)
}

func (f *fieldSession) lineFood() bool {
	item := f.secondToll.survey.Rescue.Food
	return f.count(item) > 0 && f.count(item) > f.ingredientClaims().needed(item)
}

func (f *fieldSession) valeLineCard(site string, c *councilCard, add func(string, string)) bool {
	if (site != lineStation && site != lineNet) || !f.inSurveyVault() || f.Marks["accepted:"+lineQuest] == 0 || f.done(lineQuest) {
		return false
	}
	d := &f.secondToll.survey.Rescue
	n := f.Marks[lineEvent]
	if (site == lineNet) != (n == 1) {
		return false
	}
	c.Quest = d.Quest.Name
	switch n {
	case 0:
		if f.saltGuardAlive("vault_nave") {
			c.Question = d.Nest
			return true
		}
		c.Question, c.Clue = d.Snare, d.Brother
		add("cut", d.Cut)
	case 1:
		if f.saltGuardAlive("vault_flood") || f.saltGuardAlive("vault_flood_sentry") {
			c.Question = d.Guard
			return true
		}
		c.Question, c.Clue = d.Net, d.Supper
		if f.lineFood() {
			add("feed", d.Feed)
		} else {
			c.Clue += " " + d.Hungry
		}
		add("walk", d.Walk)
	case 2:
		c.Question, c.Clue = d.Signal, d.Risk
		if f.Marks[lineHelp] > 0 {
			c.Clue = d.Assist
		}
		add("pull", d.Pull)
	case 4:
		c.Question, c.Clue = d.Book, d.Recovered
		add("take", d.Take)
	default:
		return false
	}
	return true
}

func (f *fieldSession) valeLineReply(verb string) bool {
	d := &f.secondToll.survey.Rescue
	switch verb {
	case "cut":
		f.Progress.Message = d.Guard
	case "feed", "walk":
		if verb == "feed" {
			if !f.lineFood() || !f.take(d.Food, 1) {
				return true
			}
			f.Marks[lineHelp] = 1
		}
		f.Progress.Message = d.Lever
	case "pull":
		f.revivePatrol(captainMinn)
		f.Progress.Message = d.Battle
	case "take":
		f.Progress.Message = d.Exit
	default:
		return false
	}
	f.questItem(lineEvent, 1)
	return true
}

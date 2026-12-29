package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	passageQuest = "shoal_passage"
	passageHelp  = "passage:help"
	passageBrake = "passage:brake"
)

type dockCrew struct {
	Site, Task, Note, Line, Trade, Item, Work, Hire, Instructions, Wrong string
	Outcome                                                              []string
	Count                                                                int
	Settings                                                             []int
}
type dockPassage struct {
	Quest                  questDef
	Fee                    int
	Lead, Watch            string
	Rides, Benefit, Ending []string
	Steps, Lift, Release   jobPrompt
	Crews                  []dockCrew
}

func (f *fieldSession) checkDockPassage() error {
	d := &f.secondToll.shoals.Passage
	q := &d.Quest
	if q.ID != passageQuest || q.Level != 20 || q.After != "shoal_master" || q.XP != 0 || q.Gold != 0 || q.NPC != f.secondToll.shoals.Jobs[16].Quest.NPC || d.Fee <= 0 || len(d.Crews) != 2 || slices.Contains([]string{q.Name, q.Description, q.ReturnNote, d.Watch, d.Lead}, "") {
		return fmt.Errorf("invalid drydock pay boat")
	}
	for _, pair := range [][]string{d.Rides, d.Benefit, d.Ending, d.Lift.Choices, d.Release.Choices} {
		if len(pair) != 2 || pair[0] == pair[1] || slices.Contains(pair, "") {
			return fmt.Errorf("missing pay boat choices")
		}
	}
	if len(d.Steps.Choices) != 1 || d.Steps.Choices[0] == "" {
		return fmt.Errorf("missing pilot's stub")
	}
	sites := []string{}
	for _, s := range []jobPrompt{d.Steps, d.Lift, d.Release} {
		if s.Task == "" || s.Line == "" {
			return fmt.Errorf("incomplete pay boat stop")
		}
		sites = append(sites, s.Site)
	}
	for _, c := range d.Crews {
		if len(c.Outcome) != 2 || slices.Contains(c.Outcome, "") || c.Count < 1 || f.material(c.Item).ID == "" || !f.knownTrade(c.Trade) || len(c.Settings) != 2 || min(c.Settings[0], c.Settings[1]) < 0 || max(c.Settings[0], c.Settings[1]) > 1 || slices.Contains([]string{c.Task, c.Note, c.Line, c.Work, c.Hire, c.Instructions, c.Wrong}, "") {
			return fmt.Errorf("invalid stranded crew at %s", c.Site)
		}
		sites = append(sites, c.Site)
	}
	for i, id := range sites {
		s := f.place(id)
		if !strings.HasPrefix(id, shoalPrefix) || s.Kind != "toll" || f.shoalIsland(s.point) != 4 || slices.Contains(sites[:i], id) {
			return fmt.Errorf("invalid pay boat station %q", id)
		}
	}
	q.Goal, q.Event = 4, "tidal:"+q.ID
	return nil
}

func (f *fieldSession) dockPassageAvailable() bool {
	d := &f.secondToll.shoals.Passage
	return d.Quest.ID == passageQuest && len(f.rules.Levels) >= d.Quest.Level && f.activeLevel() >= d.Quest.Level && f.done("shoal_post")
}

func (f *fieldSession) dockWatches() int {
	if f.Marks[f.secondToll.shoals.Passage.Watch] > 0 {
		return 1
	}
	return 0
}

func (f *fieldSession) dockPassagePrompt(n int) jobPrompt {
	d := &f.secondToll.shoals.Passage
	crew := d.Crews[f.shoalIndex(shoalFirst)]
	switch n {
	case 0:
		s := d.Steps
		s.Line += " " + crew.Note
		return s
	case 1:
		return jobPrompt{Site: crew.Site, Task: crew.Task, Line: crew.Line}
	case 2, 3:
		s := [2]jobPrompt{d.Lift, d.Release}[n-2]
		s.Correct = crew.Settings[n-2]
		s.Line = crew.Instructions + " " + s.Line
		return s
	}
	return jobPrompt{}
}

func (f *fieldSession) dockPassageQuest() questDef {
	d := &f.secondToll.shoals.Passage
	q := d.Quest
	q.Benefit = d.Benefit[f.dockWatches()]
	if n := f.progress(q); n < q.Goal && !f.done(q.ID) {
		s := f.dockPassagePrompt(n)
		q.To, q.Objective = s.Site, s.Task
	} else {
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = d.Ending[f.dockWatches()]
		q.ReadyLine = d.Crews[f.shoalIndex(shoalFirst)].Outcome[f.shoalIndex(passageHelp)] + " " + q.Coda
	}
	return q
}

func (f *fieldSession) dockPassageStage(site string) (int, jobPrompt) {
	d := &f.secondToll.shoals.Passage
	if f.Marks["accepted:"+passageQuest] == 0 || f.done(passageQuest) || !f.dockPassageAvailable() || !f.done(d.Quest.After) {
		return -1, jobPrompt{}
	}
	n := f.progress(d.Quest)
	s := f.dockPassagePrompt(n)
	if s.Site != site || site == "" {
		return -1, jobPrompt{}
	}
	return n, s
}

func (f *fieldSession) dockPassageCard(site string, c *councilCard, add func(string, string)) bool {
	n, s := f.dockPassageStage(site)
	if n < 0 {
		return false
	}
	d := &f.secondToll.shoals.Passage
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Task, s.Line
	if n == 1 {
		crew := d.Crews[f.shoalIndex(shoalFirst)]
		qty := max(0, f.count(crew.Item)-f.ingredientClaims().needed(crew.Item))
		cost := fmt.Sprintf("%s · %s ×%d", crew.Trade, f.material(crew.Item).Name, crew.Count)
		if f.hasProfession(crew.Trade) && qty >= crew.Count {
			add("passage:work:"+f.Lineup[f.Leader], crew.Work+" · "+cost)
		} else {
			c.Clue += fmt.Sprintf(" Need %s (%d spare).", cost, qty)
		}
		if f.Gold >= d.Fee {
			add("passage:hire", fmt.Sprintf("%s · %dg", crew.Hire, d.Fee))
		} else {
			c.Clue += fmt.Sprintf(" Dock hire %d/%dg.", f.Gold, d.Fee)
		}
	} else {
		if f.Marks[passageBrake] > 0 && n >= 2 {
			c.Clue = d.Crews[f.shoalIndex(shoalFirst)].Wrong + " " + [2]jobPrompt{d.Lift, d.Release}[n-2].Line
		}
		for i, text := range s.Choices {
			add(fmt.Sprintf("passage:%d:%d", n, i), text)
		}
	}
	add("leave", f.secondToll.shoals.Leave)
	return true
}

func (f *fieldSession) dockPassageRides(add func(string, string)) {
	if !f.dockPassageAvailable() || !f.done(passageQuest) {
		return
	}
	d := &f.secondToll.shoals.Passage
	if f.mintAccess() {
		add("passage:mint", d.Rides[0])
	}
	if f.dockWatches() > 0 && f.coalPass() >= 0 {
		add("passage:wagon", d.Rides[1])
	}
}

func (f *fieldSession) dockPassageStop(id string) fieldSite {
	stop := f.place(lightReturn)
	f.dockPassageRides(func(verb, label string) {
		if verb == "passage:mint" && (strings.HasPrefix(id, mintPrefix) || strings.HasPrefix(id, "mint_")) || verb == "passage:wagon" && (strings.HasPrefix(id, coalPrefix) || strings.HasPrefix(id, "coal_") || f.inCoal(f.place(id).point)) {
			stop.Name = label
		}
	})
	return stop
}

func (f *fieldSession) dockPassageReply(site, verb string) {
	d := &f.secondToll.shoals.Passage
	if site == lightReturn {
		f.dockPassageRides(func(key, label string) {
			if key != verb {
				return
			}
			dest := mintLift
			if key == "passage:wagon" {
				dest = coalTram
			}
			f.warpInFormation(f.place(dest).point)
			f.Progress.Message = f.place(dest).Name
		})
		return
	}
	n, s := f.dockPassageStage(site)
	if n < 0 {
		return
	}
	crew := d.Crews[f.shoalIndex(shoalFirst)]
	if n == 1 {
		switch verb {
		case "passage:work:" + f.Lineup[f.Leader]:
			if !f.hasProfession(crew.Trade) || f.count(crew.Item)-f.ingredientClaims().needed(crew.Item) < crew.Count || !f.take(crew.Item, crew.Count) {
				return
			}
			f.questItem(passageHelp, 1)
		case "passage:hire":
			if f.Gold < d.Fee {
				return
			}
			f.Gold -= d.Fee
			f.questItem(passageHelp, 2)
		default:
			return
		}
		f.Progress.Message = crew.Instructions
	} else if verb != fmt.Sprintf("passage:%d:%d", n, s.Correct) {
		if n >= 2 {
			f.Marks[passageBrake] = 1
			f.Progress.Message = crew.Wrong
			f.detourHost = site
			f.dirty = true
		}
		return
	} else {
		delete(f.Marks, passageBrake)
		f.Progress.Message = []string{crew.Task, "", d.Release.Task, d.Quest.ReturnNote}[n]
	}
	f.questItem(d.Quest.Event, 1)
}

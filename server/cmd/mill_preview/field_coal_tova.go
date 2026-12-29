package main

import (
	"fmt"
	"slices"
)

const (
	hoodStandby = "choir:standby"
	choirTova   = choirPrefix + "tova"
	hoodWest    = choirPrefix + "grille_west"
	hoodEast    = choirPrefix + "grille_east"
	hoodTest    = "choir:hood"
	hoodHelp    = "choir:tova"
)

type choirHood struct {
	Lead, Offer, Meet, Ask, Rule, Start, West, East, Compare, Test, Retry, Leave, Resume, Balanced string
	Feed, Send, Standby, Cancel, Opened, Relay, Wrong, Waiting                                     string
	Readings, Trim, Signal, After                                                                  [2]string
}

func (d *choirHood) check(f *fieldSession) error {
	for _, id := range []string{choirTova, hoodWest, hoodEast} {
		if f.place(id).Kind != "toll" || !f.inChoir(f.place(id).point) {
			return fmt.Errorf("invalid hood station %s", id)
		}
	}
	if slices.Contains([]string{d.Lead, d.Offer, d.Meet, d.Ask, d.Rule, d.Start, d.West, d.East, d.Compare, d.Test, d.Retry, d.Leave, d.Resume, d.Balanced, d.Feed, d.Send, d.Standby, d.Cancel, d.Opened, d.Relay, d.Wrong, d.Waiting}, "") {
		return fmt.Errorf("incomplete air hood")
	}
	for _, pair := range [][2]string{d.Readings, d.Trim, d.Signal, d.After} {
		if pair[0] == "" || pair[1] == "" || pair[0] == pair[1] {
			return fmt.Errorf("invalid air hood choices")
		}
	}
	return nil
}

func (f *fieldSession) hoodSupply() string {
	return f.secondToll.coal.Spill.Wares[f.choirSupply()].Item
}

func (f *fieldSession) hoodOffer(text string) string {
	return fmt.Sprintf(text, f.material(f.hoodSupply()).Name)
}

func (f *fieldSession) hoodWicks() [2]int {
	return [4][2]int{{1, 3}, {3, 4}, {2, 1}, {4, 2}}[f.Seed>>2&3]
}

func (f *fieldSession) hoodGuide(q *questDef) {
	d := &f.secondToll.coal.Choir.Hood
	switch f.Marks[hoodTest] {
	case 1:
		q.To, q.Objective = choirTova, d.Meet
	case 2, 6:
		q.To, q.Objective = hoodWest, d.West
	case 3:
		q.To, q.Objective = hoodEast, d.East
	case 7:
		q.To, q.Objective = choirTova, d.Compare
	default:
		if f.Marks[hoodHelp] == 0 {
			q.Objective += " " + d.Lead
		}
	}
}

func (f *fieldSession) hoodCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.coal.Choir
	q := d.Jobs[0].Quest
	if f.Marks[hoodHelp] != 0 || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.progress(q) != 1 {
		return false
	}
	h := &d.Hood
	n := f.Marks[hoodTest]
	reading := f.hoodWicks()
	c.Quest = q.Name
	switch site {
	case choirTova:
		c.Question, c.Clue = h.Ask, h.Rule
		if n == 7 {
			c.Clue += " " + fmt.Sprintf(h.Readings[0], reading[0]) + " " + fmt.Sprintf(h.Readings[1], reading[1])
			add("hood:trim:0", h.Trim[0])
			add("hood:trim:1", h.Trim[1])
		} else {
			add("hood:start", h.Start)
		}
		add("hood:leave", h.Leave)
	case hoodWest, hoodEast:
		if n < 2 {
			return false
		}
		k := 0
		if site == hoodEast {
			k = 1
		}
		c.Question, c.Clue = fmt.Sprintf(h.Readings[k], reading[k]), h.Rule
		add("hood:read", h.Test)
		add("hood:leave", h.Leave)
	default:
		return false
	}
	return true
}

func (f *fieldSession) hoodReply(site, verb string) {
	d := &f.secondToll.coal.Choir.Hood
	f.dirty = true
	switch verb {
	case "hood:begin":
		f.Marks[hoodTest] = 1
	case "hood:start":
		if f.Marks[hoodTest] < 2 {
			f.Marks[hoodTest] = 2
		}
	case "hood:leave":
		delete(f.Marks, hoodTest)
		f.Progress.Message = d.Resume
		return
	case "hood:read":
		if site == hoodWest {
			f.Marks[hoodTest] |= 1
		} else {
			f.Marks[hoodTest] |= 4
		}
	case "hood:trim:0", "hood:trim:1":
		w := f.hoodWicks()
		if (verb == "hood:trim:0") != (w[0] > w[1]) {
			f.Progress.Message = d.Retry
			return
		}
		delete(f.Marks, hoodTest)
		f.questItem(hoodHelp, 1)
		f.Progress.Message = d.Balanced
		return
	}
	var q questDef
	f.hoodGuide(&q)
	f.Progress.Message = q.Objective
}

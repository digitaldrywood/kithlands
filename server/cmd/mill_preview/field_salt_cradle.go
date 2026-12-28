package main

import (
	"fmt"
	"slices"
)

const (
	cradleQuest   = "salt_cradle"
	cradleSetting = "cradle:setting"
	cradleTeeth   = "cradle:teeth"
	cradleHandle  = "cradle:handle"
	cradleSlip    = "cradle:slip"
	cradleGrate   = divePrefix + "grate"
	cradleCoffer  = divePrefix + "chest"
	cradlePump    = divePrefix + "gauge"
)

type saltCradle struct {
	Quest                                         questDef
	Inspect, Offer, Haul, Dial, Hint, Slip, Cross string
	Settings, Handles, Outcomes, Benefits         []string
	Targets                                       []int
	Bonus                                         int
}

func (f *fieldSession) checkCradle() error {
	d := &f.secondToll.dive.Cradle
	q := &d.Quest
	if q.ID != cradleQuest || q.Level != 11 || q.XP < 1 || q.Gold < 1 || d.Bonus < 1 || f.place(q.NPC).Kind != "npc" || !slices.Equal(d.Targets, []int{8, 7}) || slices.Contains([]string{q.Name, q.Description, q.ReturnNote, q.Benefit, d.Inspect, d.Offer, d.Haul, d.Dial, d.Hint, d.Slip, d.Cross}, "") {
		return fmt.Errorf("invalid Saltglass basket contract")
	}
	for _, pair := range [][]string{d.Settings, d.Handles, d.Outcomes, d.Benefits} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("incomplete basket choices")
		}
	}
	for _, site := range []string{cradleGrate, cradleCoffer, cradlePump} {
		if f.place(site).Kind != "toll" {
			return fmt.Errorf("missing basket station %s", site)
		}
	}
	q.After, q.Goal, q.Event = "salt_wash", 2, "dive:"+q.ID
	return nil
}

func (f *fieldSession) cradleBook(book []questDef) []questDef {
	d := &f.secondToll.dive.Cradle
	q := d.Quest
	if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	q.To, q.Objective = cradleGrate, d.Inspect
	if k := f.Marks[cradleSetting] - 1; k >= 0 && k < len(d.Targets) {
		q.Benefit = d.Benefits[k]
		if k == 1 {
			q.Gold += d.Bonus
		}
		q.To, q.Objective = cradleCoffer, fmt.Sprintf(d.Haul, d.Targets[k])
		if f.done(q.ID) || f.progress(q) >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			q.ReadyLine, q.Coda = d.Outcomes[k], d.Outcomes[k]
		}
	}
	return append(book, q)
}

func cradleDestination(site string) string {
	if site == cradlePump {
		return cradleCoffer
	}
	return cradlePump
}

func (f *fieldSession) cradleCard(site string, c *councilCard, add func(string, string)) bool {
	if site != cradleCoffer && site != cradleGrate && site != cradlePump {
		return false
	}
	d := &f.secondToll.dive.Cradle
	q := d.Quest
	k := f.Marks[cradleSetting] - 1
	if f.done(q.ID) {
		if k != 0 || site == cradleGrate {
			return false
		}
		c.Quest, c.Question, c.Clue = q.Name, f.place(site).Name, d.Benefits[0]
		if site == cradlePump {
			if j, _, _ := f.currentDive(); j != nil {
				c.Clue = f.diveAirText()
				add("air", f.secondToll.dive.Fill)
			}
		}
		add("cradle:ride", fmt.Sprintf(d.Cross, f.place(cradleDestination(site)).Name))
		return true
	}
	if !f.done(q.After) || f.Marks["accepted:"+q.ID] == 0 || f.progress(q) >= q.Goal {
		return false
	}
	switch {
	case site == cradleGrate:
		c.Quest, c.Question, c.Clue = q.Name, d.Inspect, d.Offer
		for i, label := range d.Settings {
			add(fmt.Sprintf("cradle:set:%d", i+1), label)
		}
	case site == cradleCoffer && k >= 0 && k < len(d.Targets):
		c.Quest = q.Name
		c.Question = fmt.Sprintf(d.Dial, f.Marks[cradleTeeth], d.Targets[k], f.Marks[cradleHandle])
		c.Clue = d.Hint
		if f.Marks[cradleSlip] > 0 {
			c.Clue = d.Slip + " " + c.Clue
		}
		for i, label := range d.Handles {
			add(fmt.Sprintf("cradle:pull:%d:%d", f.Marks[cradleTeeth], i+2), label)
		}
	default:
		return false
	}
	return true
}

func (f *fieldSession) cradleReply(site, verb string) {
	d := &f.secondToll.dive.Cradle
	q := d.Quest
	switch verb {
	case "cradle:ride":
		dest := f.place(cradleDestination(site))
		f.warpInFormation(dest.point)
		f.Progress.Message = dest.Name
		return
	case "cradle:set:1", "cradle:set:2":
		k := 1
		if verb == "cradle:set:2" {
			k = 2
		}
		f.Marks[cradleSetting] = k
		f.Marks[q.Event] = 1
		f.Progress.Message = fmt.Sprintf(d.Haul, d.Targets[k-1])
	default:
		pull := 2
		if verb[len(verb)-1] == '3' {
			pull = 3
		}
		target := d.Targets[f.Marks[cradleSetting]-1]
		next := f.Marks[cradleTeeth] + pull
		if next > target || pull == f.Marks[cradleHandle] {
			f.detourHost = site
			f.Marks[cradleSlip] = 1
			f.Progress.Message = d.Slip
		} else if next == target {
			f.questItem(q.Event, 1)
			f.Progress.Message = q.ReturnNote
		} else {
			f.detourHost = site
			f.Marks[cradleTeeth], f.Marks[cradleHandle] = next, pull
			delete(f.Marks, cradleSlip)
			f.Progress.Message = fmt.Sprintf(d.Dial, next, target, pull)
			f.dirty = true
			return
		}
	}
	if site == cradleGrate {
		delete(f.Marks, cradleSlip)
	}
	delete(f.Marks, cradleTeeth)
	delete(f.Marks, cradleHandle)
	f.dirty = true
}

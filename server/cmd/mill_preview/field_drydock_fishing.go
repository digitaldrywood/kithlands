package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	drydockPrefix = shoalPrefix + "flow_"
	drydockBank   = "drydock:bank"
	drydockPull   = "drydock:pull"
	drydockSnag   = "drydock:snag"
)

type drydockBankDef struct {
	riverStep
	Pick, Land, Drop, Delivery, Item, Share, Ending string
}

type drydockFishery struct {
	Smokehouse, Provisions                                                           string
	Quest                                                                            questDef
	Trade, Line, Choose, Offer, Training, Read, Meter, Miss, Reset, Retry, Delivered string
	Rank, Practice                                                                   int
	Pull, Cue                                                                        []string
	Banks                                                                            []drydockBankDef
}

func (f *fieldSession) initDrydockFishing(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_drydock_fishing.json"))
	if err != nil {
		return err
	}
	d := new(drydockFishery)
	if err = json.Unmarshal(raw, d); err != nil {
		return err
	}
	d.Quest.Goal, d.Quest.Event = 5, "drydock:"+d.Quest.ID
	f.secondToll.shoals.Lightship.fishing = d
	return f.mergeRealms(realmLayer{"drydock_fishing", raw})
}

func (f *fieldSession) checkDrydockFishing() error {
	d := f.secondToll.shoals.Lightship.fishing
	if d == nil {
		return nil
	}
	q := d.Quest
	if q.ID != "shoal_basket" || q.Level != 18 || q.After != "shoal_hold" || q.XP < 1 || q.Gold < 1 || f.place(q.NPC).Kind != "npc" || !f.knownTrade(d.Trade) || d.Practice <= 0 || d.Rank != practiceRank(2*d.Practice) {
		return fmt.Errorf("invalid drydock fishing order")
	}
	if len(d.Banks) != 2 || len(d.Pull) != 2 || len(d.Cue) != 2 || slices.Contains(d.Pull, "") || slices.Contains(d.Cue, "") || slices.Contains([]string{d.Provisions, q.Name, q.Description, q.ReturnNote, q.Benefit, d.Choose, d.Offer, d.Training, d.Read, d.Meter, d.Miss, d.Reset, d.Retry, d.Delivered}, "") {
		return fmt.Errorf("invalid drydock fishing lesson")
	}
	if !slices.ContainsFunc(d.Banks, func(b drydockBankDef) bool { return b.Drop == d.Smokehouse }) {
		return fmt.Errorf("missing drydock smokehouse")
	}
	sites := []string{d.Line}
	for _, b := range d.Banks {
		if len(b.Choices) != 2 || b.Correct < 0 || b.Correct >= len(b.Choices) || slices.Contains(b.Choices, "") || slices.Contains([]string{b.Task, b.Line, b.Retry, b.Pick, b.Land, b.Delivery, b.Share, b.Ending}, "") || f.material(b.Item).ID == "" {
			return fmt.Errorf("invalid drydock bank %q", b.Site)
		}
		sites = append(sites, b.Site, b.Drop)
	}
	for i, id := range sites {
		p := f.place(id)
		if !strings.HasPrefix(id, drydockPrefix) || slices.Contains(sites[:i], id) || p.Kind != "toll" || f.shoalIsland(p.point) != 4 {
			return fmt.Errorf("invalid fishing site %q", id)
		}
	}
	return nil
}

func (f *fieldSession) drydockQuest() questDef {
	d := f.secondToll.shoals.Lightship.fishing
	q := d.Quest
	b := d.Banks[f.shoalIndex(drydockBank)]
	switch n := f.progress(q); n {
	case 0, 1:
		q.To, q.Objective = d.Banks[n].Site, d.Banks[n].Task
	case 2:
		q.To, q.Objective = d.Line, d.Choose
	case 3:
		q.To, q.Objective = b.Site, b.Land
		if f.Marks[drydockSnag] > 0 {
			q.To, q.Objective = d.Line, d.Miss
		}
	case 4:
		q.To, q.Objective = b.Drop, b.Delivery
	default:
		q.To, q.Objective, q.ReadyLine, q.Coda = q.NPC, q.ReturnNote, b.Ending, b.Ending
	}
	return q
}

func (f *fieldSession) drydockTension() int {
	n := f.Marks[drydockPull]
	return int(f.Seed>>uint(2+n/2)&1) ^ f.shoalIndex(drydockBank) ^ (n % 2)
}

func (d *drydockFishery) requiredRank(n int) int {
	switch n {
	case 1:
		return practiceRank(d.Practice)
	case 2, 3:
		return d.Rank
	}
	return 0
}

func (f *fieldSession) drydockCard(site string, c *councilCard, add func(string, string)) *councilCard {
	d := f.secondToll.shoals.Lightship.fishing
	if d == nil {
		return nil
	}
	q := f.drydockQuest()
	if site != q.To || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		if site == d.Smokehouse && f.done(q.After) {
			return f.provisionCard(f.place(site), d.Provisions, c, add)
		}
		return nil
	}
	c.Quest, c.Question = q.Name, q.Objective
	n := f.progress(q)
	rank := f.tradeLevel(d.Trade)
	if needed := d.requiredRank(n); rank < needed {
		c.Clue = fmt.Sprintf(d.Training, rank, needed)
		add("leave", f.secondToll.shoals.Leave)
		return c
	}
	switch n {
	case 0, 1:
		b := d.Banks[n]
		c.Clue = b.Line
		if f.Marks["retry:"+site] > 0 {
			c.Clue = b.Retry
		}
		for i, label := range b.Choices {
			add(fmt.Sprintf("read:%d", i), label)
		}
	case 2:
		c.Clue = d.Offer
		for i, b := range d.Banks {
			add(fmt.Sprintf("cast:%d", i), b.Pick)
		}
	case 3:
		if f.Marks[drydockSnag] > 0 {
			c.Clue = d.Reset
			add("retie", d.Retry)
			break
		}
		pull := f.Marks[drydockPull]
		c.Clue = fmt.Sprintf(d.Meter, pull+1, 3, d.Cue[f.drydockTension()])
		for i, label := range d.Pull {
			add(fmt.Sprintf("pull:%d:%d", pull, i), label)
		}
	case 4:
		add("deliver", d.Banks[f.shoalIndex(drydockBank)].Share)
	}
	return c
}

func (f *fieldSession) drydockReply(site, verb string) {
	d := f.secondToll.shoals.Lightship.fishing
	if d == nil || verb == "leave" {
		return
	}
	q := f.drydockQuest()
	if site != q.To || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		if site == d.Smokehouse && f.done(q.After) {
			f.buyProvisions(site, verb)
		}
		return
	}
	n := f.progress(q)
	if f.tradeLevel(d.Trade) < d.requiredRank(n) {
		return
	}
	switch n {
	case 0, 1:
		b := d.Banks[n]
		if verb != fmt.Sprintf("read:%d", b.Correct) {
			f.Marks["retry:"+site] = 1
			f.dirty = true
			f.Progress.Message = b.Retry
			return
		}
		delete(f.Marks, "retry:"+site)
		f.gainTrade(d.Trade, d.Practice)
	case 2:
		if verb != "cast:0" && verb != "cast:1" {
			return
		}
		f.Marks[drydockBank] = 1
		if verb == "cast:1" {
			f.Marks[drydockBank] = 2
		}
	case 3:
		if f.Marks[drydockSnag] > 0 {
			if verb != "retie" {
				return
			}
			delete(f.Marks, drydockSnag)
			f.dirty = true
			f.Progress.Message = f.drydockQuest().Objective
			return
		}
		pull := f.Marks[drydockPull]
		if verb != fmt.Sprintf("pull:%d:%d", pull, f.drydockTension()) {
			delete(f.Marks, drydockPull)
			f.questItem(drydockSnag, 1)
			f.Progress.Message = d.Miss
			return
		}
		if pull < 2 {
			f.questItem(drydockPull, 1)
			f.detourHost = site
			f.Progress.Message = fmt.Sprintf(d.Meter, pull+2, 3, d.Cue[f.drydockTension()])
			return
		}
		delete(f.Marks, drydockPull)
	case 4:
		if verb != "deliver" {
			return
		}
		b := d.Banks[f.shoalIndex(drydockBank)]
		f.give(b.Item, 1)
		f.Progress.Message = fmt.Sprintf(d.Delivered, f.material(b.Item).Name)
		f.questItem(q.Event, 1)
		return
	default:
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = f.drydockQuest().Objective
	if n < 2 {
		f.Progress.Message = fmt.Sprintf(d.Read, f.tradeLevel(d.Trade), d.Practice, f.Progress.Message)
	}
}

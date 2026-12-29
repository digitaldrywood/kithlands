package main

import (
	"fmt"
	"slices"
	"strconv"
)

const (
	steamCloth  = "choir:cloth"
	filterReady = 1
	filterSpent = 2
)

type steamFilter struct {
	Item, Enemy, Lead, Ask, Clue, Buy, Wrap, Need, Ready, Spent string
	Price                                                       int
	opener                                                      string
}

func (d *steamFilter) check(f *fieldSession) error {
	i := slices.IndexFunc(f.world.Patrols, func(p patrol) bool { return p.ID == d.Enemy && p.Opener != nil && f.inChoir(p.point) })
	if i < 0 || d.Price < 1 || f.material(d.Item).Use != "Bandage" || slices.Contains([]string{d.Lead, d.Ask, d.Clue, d.Buy, d.Wrap, d.Need, d.Ready, d.Spent}, "") {
		return fmt.Errorf("invalid Choir steam filter")
	}
	d.opener = f.world.Patrols[i].Opener.Name
	return nil
}

func (f *fieldSession) westFeedDry() bool {
	d := &f.secondToll.coal.Choir
	if len(d.Jobs) < 2 || f.choirSupply() != 1 {
		return false
	}
	q := d.Jobs[1].Quest
	return f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.progress(q) == 0
}

func (f *fieldSession) canFitCloth(site string) bool {
	d := &f.secondToll.coal.Choir
	return len(d.Jobs) >= 2 && site == d.Jobs[0].Steps[0].Site && f.Marks[steamCloth] == 0 && f.westFeedDry() && f.foe(d.Filter.Enemy) != nil
}

func (f *fieldSession) filterCard(site string, c *councilCard, add func(string, string)) bool {
	if !f.canFitCloth(site) {
		return false
	}
	choir := &f.secondToll.coal.Choir
	d := &choir.Filter
	item := f.material(d.Item).Name
	c.Quest, c.Question, c.Clue = choir.Jobs[1].Quest.Name, d.Ask, d.Clue
	if f.count(d.Item) > 0 {
		add("filter:wrap", fmt.Sprintf(d.Wrap, item))
	}
	if f.Gold >= d.Price {
		add("filter:buy", fmt.Sprintf(d.Buy, d.Price))
	}
	if len(c.Replies) == 0 {
		c.Clue += " " + fmt.Sprintf(d.Need, item, d.Price)
	}
	add("leave", choir.Leave)
	return true
}

func (f *fieldSession) fitSteamCloth(site, verb string) {
	if !f.canFitCloth(site) {
		return
	}
	d := &f.secondToll.coal.Choir.Filter
	switch verb {
	case "filter:buy":
		if f.Gold < d.Price {
			return
		}
		f.Gold -= d.Price
	case "filter:wrap":
		if !f.take(d.Item, 1) {
			return
		}
	default:
		return
	}
	f.questItem(steamCloth, filterReady)
	f.Progress.Message = d.Ready
}

func (f *fieldSession) stopCondense(enemy, cast string, victim int) bool {
	d := &f.secondToll.coal.Choir.Filter
	if enemy != d.Enemy || cast != d.opener || f.Marks[steamCloth] != filterReady || !f.westFeedDry() {
		return false
	}
	f.Marks[steamCloth] = filterSpent
	f.Progress.Message = d.Spent
	target := strconv.Itoa(victim)
	f.events = append(f.events, fieldEvent{Kind: "ward", Actor: target, Target: target, Label: d.Spent})
	f.dirty = true
	return true
}

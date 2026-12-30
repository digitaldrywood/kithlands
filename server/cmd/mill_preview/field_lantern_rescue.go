package main

import (
	"fmt"
	"slices"
)

const (
	skiffQuest    = "salt_skiff"
	skiffCare     = "skiff:care"
	skiffRoster   = "skiff:roster"
	skiffDressing = "picked:salt_skiff"
	skiffWinch    = housePrefix + "winch"
)

type lanternRescue struct {
	Quest                                                                     questDef
	Tasks, Trail, Routes, Ending                                              []string
	Follow, Wreck, Training, Short, Carry, Decision, Medicine, Later, Trained string
	Care                                                                      []struct {
		Item, Trade, Label, Ashore string
		Cost                       int
	}
}

func (r *lanternRescue) init(after questDef) error {
	q := &r.Quest
	if q.ID != skiffQuest || q.Level != after.Level || q.NPC != after.NPC || q.XP <= 0 || q.Gold <= 0 || len(r.Tasks) != 4 || len(r.Trail) != 2 || len(r.Routes) != 2 || len(r.Ending) != 2 || len(r.Care) != 2 || slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, r.Follow, r.Wreck, r.Training, r.Short, r.Carry, r.Decision, r.Medicine, r.Later, r.Trained}, "") {
		return fmt.Errorf("incomplete Lanternhook rescue")
	}
	for i, c := range r.Care {
		if c.Item != [2]string{"bandage", "ration"}[i] || c.Cost != i+1 || slices.Contains([]string{c.Label, c.Ashore, r.Trail[i], r.Routes[i], r.Ending[i], r.Tasks[i], r.Tasks[i+2]}, "") {
			return fmt.Errorf("invalid rescue choice %d", i)
		}
	}
	q.After, q.Goal, q.Event = after.ID, len(r.Tasks), "lanternhook:"+q.ID
	return nil
}

func (d *saltStores) skiffBook(f *fieldSession) questDef {
	r := &d.Rescue
	q := r.Quest
	landing := d.order(f).Site
	n := f.progress(q)
	if n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
		if k := f.Marks[skiffRoster]; k > 0 && k <= len(r.Ending) {
			q.ReadyLine, q.Coda = r.Ending[k-1], r.Ending[k-1]
		}
		return q
	}
	q.To = [4]string{landing, d.Cart, landing, skiffWinch}[n]
	q.Objective = r.Tasks[n]
	if n == 0 || n == 2 {
		q.Objective = fmt.Sprintf(q.Objective, f.place(landing).Name)
	}
	return q
}

func (f *fieldSession) skiffCard(site fieldSite, c *councilCard, add func(string, string)) bool {
	if !f.done(storeQuest) {
		return false
	}
	h := &f.secondToll.house
	d := &h.stores
	r := &d.Rescue
	landing := d.order(f).Site
	branch := min(2, max(1, f.Marks[houseShift])) - 1
	if f.done(skiffQuest) {
		switch f.Marks[skiffRoster] {
		case 1:
			if site.ID != landing && site.ID != skiffWinch {
				return false
			}
			c.Quest, c.Question, c.Clue = r.Quest.Name, site.Name, r.Ending[0]
			if site.ID == skiffWinch {
				add("ride", h.Passages[branch])
				add("skiff:out", h.Passages[1-branch])
			} else {
				add("skiff:back", h.Back)
			}
			return true
		case 2:
			if site.ID == d.Locker && f.Marks[skiffDressing] < f.provisionDay() && f.storeCard(site, c, add) {
				add("skiff:dressing", r.Medicine)
				return true
			}
		}
		return false
	}
	if f.Marks["accepted:"+skiffQuest] == 0 {
		return false
	}
	q := d.skiffBook(f)
	if site.ID != q.To {
		return false
	}
	c.Quest, c.Question = q.Name, site.Name
	switch f.progress(q) {
	case 0:
		c.Clue = r.Trail[branch]
		add("skiff:trail", r.Follow)
	case 1:
		c.Clue = r.Wreck
		if f.saltGuardAlive(d.Guard) {
			c.Clue = d.Danger
			break
		}
		available := false
		for i, care := range r.Care {
			label := care.Label
			if i == 1 && f.hasProfession(care.Trade) {
				label = r.Trained
			}
			if f.count(care.Item) >= f.skiffCost(i) {
				add(fmt.Sprintf("skiff:care%d", i), label)
				available = true
			}
		}
		if !available {
			c.Clue = r.Short
		} else if !f.hasProfession(r.Care[1].Trade) {
			c.Clue += " " + r.Training
		}
	case 2:
		c.Clue = r.Care[min(2, max(1, f.Marks[skiffCare]))-1].Ashore
		add("skiff:carry", r.Carry)
	case 3:
		c.Clue = r.Decision
		add("skiff:passengers", fmt.Sprintf(r.Routes[0], f.place(landing).Name))
		add("skiff:medicine", r.Routes[1])
		add("ride", h.Passages[branch])
	default:
		return false
	}
	add("skiff:later", r.Later)
	return true
}

func (f *fieldSession) skiffCost(i int) int {
	care := f.secondToll.house.stores.Rescue.Care[i]
	if care.Trade != "" && f.hasProfession(care.Trade) {
		return care.Cost - 1
	}
	return care.Cost
}

func (f *fieldSession) skiffReply(verb string) {
	d := &f.secondToll.house.stores
	r := &d.Rescue
	f.detourHost = ""
	switch verb {
	case "skiff:out":
		f.warpInFormation(f.place(d.order(f).Site).point)
		f.Progress.Message = f.place(d.order(f).Site).Name
		return
	case "skiff:back":
		f.warpInFormation(f.place(skiffWinch).point)
		f.Progress.Message = f.place(skiffWinch).Name
		return
	case "skiff:dressing":
		f.give(r.Care[0].Item, 1)
		f.Marks[skiffDressing] = f.provisionDay()
		f.Progress.Message = r.Medicine
		return
	case "skiff:care0", "skiff:care1":
		i := 0
		if verb == "skiff:care1" {
			i = 1
		}
		if !f.take(r.Care[i].Item, f.skiffCost(i)) {
			return
		}
		f.Marks[skiffCare] = i + 1
	case "skiff:passengers":
		f.Marks[skiffRoster] = 1
	case "skiff:medicine":
		f.Marks[skiffRoster] = 2
	case "skiff:trail", "skiff:carry":
	default:
		return
	}
	f.questItem(r.Quest.Event, 1)
	f.Progress.Message = d.skiffBook(f).Objective
}

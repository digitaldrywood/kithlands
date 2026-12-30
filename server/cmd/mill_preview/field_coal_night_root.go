package main

import (
	"fmt"
	"slices"
)

const nightSprig = "night:sprig"

type nightRoot struct {
	Trade, Patch, Leaf, Water, Yield                                                                             string
	Lead, Offer, Ask, Lesson, Retry, Short, Back, Question, Terms, Save, Burn, Saved, Packed, Light, Smoke, Gate string
	Options, Return                                                                                              [2]string
	Practice, Correct                                                                                            int
	step                                                                                                         int
}

func (f *fieldSession) checkNightRoot(r nightRoot) error {
	node := f.economy.Nodes[f.wild.Resources[r.Patch]]
	if node.Profession == "" || node.Profession != r.Trade || node.Item != r.Leaf || r.Leaf == r.Water || f.place(r.Patch).Kind != "herbs" || f.material(r.Water).ID == "" || f.material(r.Yield).ID == "" || r.Correct < 0 || r.Correct >= len(r.Options) || r.Practice < 1 || r.Options[0] == r.Options[1] || slices.Contains([]string{r.Lead, r.Offer, r.Ask, r.Lesson, r.Retry, r.Short, r.Back, r.Question, r.Terms, r.Save, r.Burn, r.Saved, r.Packed, r.Light, r.Smoke, r.Gate, r.Options[0], r.Options[1], r.Return[0], r.Return[1]}, "") {
		return fmt.Errorf("invalid night car cutting")
	}
	return nil
}

func (f *fieldSession) canSmokeBowl() bool {
	return f.Marks[nightSprig] == 2 && f.Marks[nightEvent] == 2
}

func (f *fieldSession) nightRootCard(c *councilCard, add func(string, string)) bool {
	r := &f.secondToll.coal.Night.Root
	switch {
	case f.Marks[nightSprig] == 1:
		c.Clue += " " + r.Saved
	case f.Marks[nightSprig] == 2:
		c.Clue += " " + r.Packed
	case !f.hasProfession(r.Trade):
		return false
	case !f.nightSpare(r.Leaf) || !f.nightSpare(r.Water):
		c.Clue += " " + r.Short
	case r.step == 0:
		add("night:root", r.Offer)
	default:
		if r.step == 3 {
			c.Question, c.Clue = r.Question, r.Terms
			add("night:cut", r.Save)
			add("night:burn", r.Burn)
		} else {
			c.Question, c.Clue = r.Ask, r.Lesson
			if r.step == 2 {
				c.Clue = r.Retry
			}
			for i, option := range r.Options {
				add(fmt.Sprintf("night:eye%d", i), option)
			}
		}
		add("night:back", r.Back)
		return true
	}
	return false
}

func (f *fieldSession) nightRootReply(verb string) bool {
	d := f.secondToll.coal.Night
	r := &d.Root
	if verb == "back" {
		r.step = 0
	} else if f.Marks[nightSprig] != 0 || !f.hasProfession(r.Trade) || !f.nightSpare(r.Leaf) || !f.nightSpare(r.Water) {
		return r.step != 0
	} else {
		switch r.step {
		case 0:
			if verb != "root" {
				return false
			}
			r.step = 1
		case 1, 2:
			if verb != "eye0" && verb != "eye1" {
				return true
			}
			r.step = 2
			if verb == fmt.Sprintf("eye%d", r.Correct) {
				r.step = 3
			}
		case 3:
			if verb != "burn" && verb != "cut" {
				return true
			}
			f.take(r.Leaf, 1)
			f.take(r.Water, 1)
			f.practice(r.Trade, r.Practice)
			if verb == "cut" {
				f.questItem(nightSprig, 1)
				f.give(r.Yield, 1)
				f.Progress.Message = r.Saved
			} else {
				f.questItem(nightSprig, 2)
				f.Progress.Message = r.Packed
			}
			r.step = 0
		}
	}
	d.open = true
	f.detourHost = f.nightSite()
	return true
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

const nurseryCalled = "nursery:isk"

type nurseryBrother struct {
	Name, Site, Title, Lead, Call, Answer, Tell, Visit, First, Later, Waiting, Leave, Buy, Poor, Pulse, Chalk string
	Extra                                                                                                     int
	Shifts                                                                                                    []struct{ Item, Offer, Stock string }
}

func (b nurseryBrother) valid() bool {
	if b.Extra <= 0 || len(b.Shifts) != 2 || slices.Contains([]string{b.Name, b.Title, b.Lead, b.Call, b.Answer, b.Tell, b.Visit, b.First, b.Later, b.Waiting, b.Leave, b.Buy, b.Poor, b.Pulse, b.Chalk}, "") {
		return false
	}
	for _, s := range b.Shifts {
		if s.Item == "" || s.Offer == "" || s.Stock == "" {
			return false
		}
	}
	return true
}

func (f *fieldSession) cradleShift() int {
	if f.Marks[nurseryCalled] == 0 || !f.done("nursery_wall") {
		return 0
	}
	shift := f.Marks["settled:"+f.nursery.Home]
	if shift < 1 || shift > len(f.nursery.Brother.Shifts) {
		return 0
	}
	return shift
}

func (f *fieldSession) nurseryBrotherCard(c *councilCard) *councilCard {
	b := f.nursery.Brother
	c.Name, c.Quest = b.Name, b.Title
	if f.Marks[nurseryCalled] == 0 {
		c.Clue = b.Answer
		c.Replies = append(c.Replies, answer{ID: "nursery:call", Label: b.Tell})
		return c
	}
	c.Clue = b.First
	if f.Marks[nurseryCalled] > 1 {
		c.Clue = b.Later
	}
	if e := f.coalEnding(); e != nil {
		c.Clue += " " + e.Echo
	}
	shift := f.cradleShift()
	if shift == 0 {
		c.Question = b.Waiting
	} else {
		s := b.Shifts[shift-1]
		c.Question = s.Offer
		if f.done(f.flue.Quests[shift-1].ID) {
			c.Question = s.Stock
		}
		for _, good := range f.secondToll.pier.barge.Goods {
			if good.ID != s.Item {
				continue
			}
			item := f.material(good.ID)
			if f.Gold >= good.Price {
				c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("nursery:buy:%s:%d:%d", good.ID, good.Price, f.Gold), Label: fmt.Sprintf(b.Buy, item.Name, good.Price)})
			} else {
				c.Question += " " + fmt.Sprintf(b.Poor, item.Name, good.Price)
			}
		}
	}
	c.Replies = append(c.Replies, answer{ID: "nursery:bye", Label: b.Leave})
	return c
}

func (f *fieldSession) nurseryBrotherReply(action string) {
	if action == "reply:nursery:call" {
		f.questItem(nurseryCalled, 1)
		return
	}
	if f.Marks[nurseryCalled] == 1 {
		f.questItem(nurseryCalled, 1)
	}
	f.detourHost = ""
	if verb, ok := strings.CutPrefix(action, "reply:nursery:"); ok && strings.HasPrefix(verb, "buy:") {
		f.buyPierGood(f.secondToll.pier.barge.Goods, verb)
	}
}

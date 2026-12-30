package main

import (
	"fmt"
	"slices"
	"strings"
)

const backPayQuest = "salt_wages"

type wageKit struct {
	Slots                                        [2]string
	Cash, Summary, Save, Offer, Cost, Full, Hint string
}

func (d wageKit) validate() error {
	if d.Slots != [2]string{"main_hand", "body"} || strings.Count(d.Cash, "%d") != 1 || strings.Count(d.Cost, "%d") != 1 || strings.Count(d.Cost, "%s") != 2 || slices.Contains([]string{d.Summary, d.Save, d.Offer, d.Full, d.Hint}, "") {
		return fmt.Errorf("invalid Back pay choices")
	}
	return nil
}

func (f *fieldSession) wagePiece(q questDef, slot string) (string, fieldItem) {
	h := f.hero(f.Lineup[f.Leader])
	id := fmt.Sprintf("kit:%s:%s:%s", h.ID, h.ClassID, slot)
	base := f.classPiece(h, slot)
	if base.ID == "" {
		return "", fieldItem{}
	}
	g := f.buildGear(base, fmt.Sprintf("gear-%d", f.Serial+1), 0, q.Level, itemAffix{}, false)
	if f.wearer(g) != h.ID || f.requirement(g) != "" || f.bagFull(companyBag) && f.sparePack(g) == "" {
		return "", fieldItem{}
	}
	return id, g
}

func (f *fieldSession) takeWageKit(q questDef, choice string) fieldItem {
	for _, slot := range f.secondToll.mint.Pay.Slots {
		if id, g := f.wagePiece(q, slot); id == choice && id != "" {
			return g
		}
	}
	return fieldItem{}
}

func (f *fieldSession) backPayCard(q questDef, c *councilCard, token string) {
	d := &f.secondToll.mint.Pay
	h := f.hero(f.Lineup[f.Leader])
	kit := f.rewardLoadout(h)
	prefix := "complete:" + q.ID
	cash := errandChoice{Cash: q.Gold, Icon: q.Icon, Name: fmt.Sprintf(d.Cash, q.Gold), Summary: d.Summary, Comparison: d.Save}
	c.Replies = append(c.Replies, answer{ID: prefix + token, Label: cash.Name})
	c.Errand.Gold = 0
	c.Errand.Choices = []errandChoice{cash}
	c.Question = d.Offer
	for _, slot := range d.Slots {
		id, g := f.wagePiece(q, slot)
		if id == "" {
			continue
		}
		choice := f.gearChoice(id, f.fittedFor(g, h), h, &kit)
		choice.Summary = fmt.Sprintf(d.Cost, h.Name, f.slotLabel(slot), q.Gold)
		c.Errand.Choices = append(c.Errand.Choices, choice)
		c.Replies = append(c.Replies, answer{ID: prefix + ":" + id + token, Label: choice.Name})
	}
	if len(c.Errand.Choices) == 1 {
		c.Errand.Work = d.Full
	}
}

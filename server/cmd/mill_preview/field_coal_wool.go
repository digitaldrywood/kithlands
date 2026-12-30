package main

import (
	"fmt"
	"slices"
	"strings"
)

const woolQuest = "coal_ragtooth"

type flockWool struct {
	Slot, Lead, Offer, Cash, Save, Cost, Full string
	Quality, Value                            int
	Kit                                       memoryKeepsake
}

func (b *flockWool) check(f *fieldSession, q questDef) error {
	if !f.woolOffer(q) {
		return nil
	}
	if b.Slot != "legs" || b.Quality != 1 || b.Value <= 0 || b.Value >= q.Gold || b.Kit.Alternate != nil || len(b.Kit.Affixes) != 2 || b.Kit.Affixes[0] == b.Kit.Affixes[1] || slices.Contains([]string{b.Kit.Name, b.Kit.Icon, b.Lead, b.Save, b.Full}, "") {
		return fmt.Errorf("invalid meadow wages")
	}
	for _, line := range []string{b.Offer, b.Cash, b.Cost} {
		if strings.Count(line, "%d") != 1 {
			return fmt.Errorf("missing meadow wage amount")
		}
	}
	for _, name := range b.Kit.Affixes {
		if !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == name }) {
			return fmt.Errorf("unknown meadow finish %s", name)
		}
	}
	if slot := f.economy.Drops.QuestSlots[q.ID]; slot != "" && slot != b.Slot {
		return fmt.Errorf("conflicting meadow wages")
	}
	f.economy.Drops.QuestSlots[q.ID] = b.Slot
	return nil
}

func (f *fieldSession) woolOffer(q questDef) bool {
	return q.ID == woolQuest && len(f.rules.Levels) >= 20
}

func (f *fieldSession) woolFitting(q questDef) questDef {
	b := &f.secondToll.coal.Meadow.Wool
	q.Keepsake, q.Quality = &b.Kit, b.Quality
	return q
}

func (f *fieldSession) woolToken(id string) string {
	return "wool:" + id + ":" + f.hero(id).ClassID + ":"
}

func (f *fieldSession) takeWool(q questDef, choice string) (fieldItem, string) {
	q = f.woolFitting(q)
	selected, _ := f.keepsakeFit(q, f.meeting)
	id := selected.Companion
	if id == "" {
		id = f.Lineup[f.Leader]
	}
	key, ok := strings.CutPrefix(choice, f.woolToken(id))
	if !ok {
		return fieldItem{}, ""
	}
	g, _ := f.fitKeepsake(q, key)
	if g.ID == "" || f.wearer(g) != id || f.requirement(g) != "" || f.bagFull(companyBag) && f.sparePack(g) == "" {
		return fieldItem{}, ""
	}
	g.Value = f.secondToll.coal.Meadow.Wool.Value
	return g, id
}

func (f *fieldSession) woolCard(q questDef, m questMeeting, c *councilCard, token string) {
	b := &f.secondToll.coal.Meadow.Wool
	q = f.woolFitting(q)
	c.Errand.Choices = f.keepsakeChoices(q)
	f.previewFits(q, m, c)
	selected, _ := f.keepsakeFit(q, m)
	id := selected.Companion
	if id == "" {
		id = f.Lineup[f.Leader]
	}
	prefix := "complete:" + q.ID
	cash := errandChoice{Cash: q.Gold, Name: fmt.Sprintf(b.Cash, q.Gold), Icon: q.Icon, Summary: b.Save}
	c.Question = fmt.Sprintf(b.Offer, q.Gold)
	c.Errand.Gold = 0
	c.Replies = append(c.Replies, answer{ID: prefix + token, Label: cash.Name})
	options := c.Errand.Choices
	c.Errand.Choices = []errandChoice{cash}
	for _, a := range options {
		a.ID = f.woolToken(id) + a.ID
		if g, _ := f.takeWool(q, a.ID); g.ID == "" {
			continue
		}
		a.Summary += fmt.Sprintf(b.Cost, q.Gold)
		c.Errand.Choices = append(c.Errand.Choices, a)
		c.Replies = append(c.Replies, answer{ID: prefix + ":" + a.ID + token, Label: a.Name})
	}
	if len(c.Errand.Choices) == 1 {
		c.Errand.Work = b.Full
	}
}

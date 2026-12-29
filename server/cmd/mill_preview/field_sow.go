package main

import (
	"fmt"
	"slices"
)

type sowOrder struct {
	Rotation rotationOrder
	tradeOrder
	Crop, Fruit, Rescue, Swap, Grow, Clear, Share, Short, Offer string
	Choices                                                     []struct{ Label, Benefit, Bonus string }
	seed                                                        string
}

func (f *fieldSession) checkSow() error {
	l := &f.studiesB.sow
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	s := f.seed(l.Crop)
	l.seed = s.Stock
	if l.Rank != 3 || r.ID != f.economy.Projects[r.Profession].Recipe.ID || s.Yield < 3 || s.Stock == "" || f.economy.Vendor[s.Stock] <= 0 || f.seed(l.Fruit).Stock != "" || f.seed(l.Fruit).Yield < 2 || l.Rescue == "" || l.Swap == "" || l.Grow == "" || l.Clear == "" || l.Share == "" || l.Short == "" || l.Offer == "" || len(l.Choices) != 2 || l.Choices[1].Bonus != l.seed {
		return fmt.Errorf("invalid kitchen share")
	}
	for _, v := range l.Choices {
		if v.Label == "" || v.Benefit == "" || f.material(v.Bonus).ID == "" {
			return fmt.Errorf("invalid kitchen crop")
		}
	}
	return f.checkRotation()
}

func (f *fieldSession) sowPlot(crop string) (string, string) {
	planted, free, occupied := "", "", ""
	for _, s := range f.world.Sites {
		if s.Kind != "plant" {
			continue
		}
		b := f.Beds[s.ID]
		switch {
		case b.ID == crop:
			if planted == "" || b.Due < f.Beds[planted].Due {
				planted = s.ID
			}
		case b.ID == "":
			if free == "" {
				free = s.ID
			}
		case occupied == "" || b.Due < f.Beds[occupied].Due:
			occupied = s.ID
		}
	}
	if free == "" {
		return planted, occupied
	}
	return planted, free
}
func (f *fieldSession) appendSow(book []questDef) []questDef {
	book = f.appendRotation(book)
	l := &f.studiesB.sow
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if n := f.Marks["soup:"+q.ID]; n > 0 && n <= len(l.Choices) {
			q.Benefit = l.Choices[n-1].Benefit
		}
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.Marks[q.Event] == 1 && f.count(l.Crop) >= 3:
		q.To, q.Objective = l.Post, l.Share
	default:
		growing, plot := f.sowPlot(l.Crop)
		q.Description += " " + l.Grow
		switch {
		case growing != "":
			q.To, q.Objective = growing, l.Grow
		case f.count(l.seed) == 0:
			q.To, q.Objective = l.Post, l.Rescue
			if f.count(l.Fruit) < 2 {
				apple, other := f.sowPlot(l.Fruit)
				q.To = other
				if apple != "" {
					q.To = apple
				}
			}
		case f.Beds[plot].ID != "":
			q.To, q.Objective = plot, l.Clear
		default:
			q.To = plot
		}
	}
	return append(book, q)
}
func (f *fieldSession) sowHarvest(crop string) {
	l := &f.studiesB.sow
	if crop != l.Crop || len(f.rules.Levels) < l.Quest.Level {
		return
	}
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok {
		return
	}
	if f.done(q.ID) {
		n, key := f.Marks["soup:"+q.ID], "soupday:"+q.ID
		if n > 0 && n <= len(l.Choices) && f.Marks[key] < f.provisionDay() {
			id := l.Choices[n-1].Bonus
			f.give(id, 1)
			f.Marks[key] = f.provisionDay()
			f.Progress.Message += " · +1 " + f.material(id).Name
		}
	} else if f.Marks["accepted:"+q.ID] > 0 && f.Marks[q.Event] == 0 {
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + l.Share
	}
}
func (f *fieldSession) sowClaims(add func(string, questDef, string, int)) {
	l := &f.studiesB.sow
	if len(f.rules.Levels) < l.Quest.Level {
		return
	}
	for _, h := range f.heroes {
		q := l.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 1 {
			add(l.Crop, q, "", 3)
		}
	}
}
func (f *fieldSession) sowOption(site fieldSite) (option, bool) {
	l := &f.studiesB.sow
	q, ok := f.tradeOrderAt(&l.tradeOrder)
	return option{ID: site.ID, Label: q.Name}, ok
}
func (f *fieldSession) sowCard() *councilCard {
	l := &f.studiesB.sow
	s := f.place(f.detourHost)
	if _, ok := f.sowOption(s); !ok || !f.near(s) {
		return nil
	}
	h := f.Lineup[f.Leader]
	q := l.forHero(h)
	c := &councilCard{Name: s.Name, Quest: q.Name, HeroID: h}
	switch {
	case f.Marks[q.Event] == 1 && f.count(l.Crop) >= 3:
		c.Clue = l.Offer
		token, w := f.supplyRisk(q.ID, map[string]int{l.Crop: 3})
		c.Question = w
		for i, v := range l.Choices {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s:pot:%d:%d%s", q.Event, i, f.count(l.Crop), token), Label: v.Label + " · " + v.Benefit})
		}
	case f.count(l.seed) == 0:
		c.Clue = l.Rescue
		if f.count(l.Fruit) >= 2 {
			token, w := f.supplyRisk(q.ID, map[string]int{l.Fruit: 2})
			c.Question = w
			c.Replies = []answer{{ID: fmt.Sprintf("%s:swap:%d:%d%s", q.Event, f.count(l.Fruit), f.Marks["swaps:"+q.ID], token), Label: l.Swap}}
		}
	default:
		c.Clue = l.Short
	}
	return c
}
func (f *fieldSession) sowReply(action string) {
	c := f.sowCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if i < 0 {
		return
	}
	l := &f.studiesB.sow
	q := l.forHero(c.HeroID)
	if len(c.Replies) == 1 {
		if !f.take(l.Fruit, 2) {
			return
		}
		f.questItem("swaps:"+q.ID, 1)
		f.Progress.Message = q.Objective
	} else {
		if !f.take(l.Crop, 3) {
			return
		}
		f.questItem("soup:"+q.ID, i+1)
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
	}
	f.give(l.seed, 1)
	f.detourHost = ""
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

type dewOrder struct {
	tradeOrder
	Node, Seed, Stock, Wild, Right, Wrong, Retry, Empty, Order, Buy, Plant, Bed, Collect, Grown string
	Price                                                                                       int
	Beds                                                                                        []struct{ Label, Item string }
}

func (f *fieldSession) checkDew() error {
	l := &f.studiesB.dew
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	spec := f.economy.Specialties[r.Profession]
	if len(l.Extra) != 1 || l.Rank != 3 || r.ID != f.economy.Projects[r.Profession].Recipe.ID || r.Needs[spec.Rare] != 1 || r.Needs[f.economy.Nodes[l.Node].Item] != 1 || f.economy.Nodes[l.Node].Profession != r.Profession || f.economy.Nursery.bySource[l.Stock] != l.Seed || f.economy.Vendor[l.Stock] <= 0 || f.economy.Vendor[l.Seed] <= 0 || l.Price <= 0 || len(l.Beds) != 2 || l.Beds[0].Item != f.economy.Nodes[l.Node].Item || l.Beds[1].Item != spec.Preparation {
		return fmt.Errorf("invalid nursery bed")
	}
	if l.Beds[0].Label == "" || l.Beds[1].Label == "" || l.Wild == "" || l.Right == "" || l.Wrong == "" || l.Retry == "" || l.Empty == "" || l.Order == "" || !strings.Contains(l.Buy, "%d") || l.Plant == "" || l.Bed == "" || !strings.Contains(l.Collect, "%s") || l.Grown == "" {
		return fmt.Errorf("missing nursery instructions")
	}
	return nil
}

func (f *fieldSession) appendDew(book []questDef) []questDef {
	l := &f.studiesB.dew
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if n := f.Marks["bed:"+q.ID]; n > 0 && n <= len(l.Beds) {
			q.Benefit = l.Beds[n-1].Label
		}
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.Marks[q.Event] == 1:
		q.To, q.Objective = l.Extra[0], l.Plant
	default:
		q.To = l.Post
		if f.Refill[l.Node] > f.Elapsed {
			q.To, q.Objective = l.Extra[0], l.Empty
		}
		q.Description += " " + fmt.Sprintf(l.Buy, l.Price)
	}
	return append(book, q)
}

func (f *fieldSession) dewCrop(q questDef) string {
	l := &f.studiesB.dew
	n := f.Marks["bed:"+q.ID]
	if n < 1 || n > len(l.Beds) || !f.done(q.ID) || f.Marks["cropday:"+q.ID] >= f.provisionDay() {
		return ""
	}
	return l.Beds[n-1].Item
}

func (f *fieldSession) dewOption(s fieldSite) (option, bool) {
	l := &f.studiesB.dew
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok || f.inBattle() {
		return option{}, false
	}
	if crop := f.dewCrop(q); crop != "" && s.ID == l.Extra[0] {
		return option{ID: s.ID, Label: fmt.Sprintf(l.Collect, f.material(crop).Name)}, true
	}
	if _, active := f.tradeOrderAt(&l.tradeOrder); !active {
		return option{}, false
	}
	return option{ID: s.ID, Label: q.Name}, f.Marks[q.Event] == 0 || s.ID == l.Extra[0]
}

func (f *fieldSession) dewCard() *councilCard {
	l := &f.studiesB.dew
	s := f.place(f.detourHost)
	if _, ok := f.dewOption(s); !ok || !f.near(s) {
		return nil
	}
	h := f.Lineup[f.Leader]
	q := l.forHero(h)
	c := &councilCard{Name: s.Name, Quest: q.Name, HeroID: h}
	add := func(id, label string) { c.Replies = append(c.Replies, answer{ID: q.Event + ":" + id, Label: label}) }
	switch {
	case f.done(q.ID):
		crop := f.dewCrop(q)
		c.Clue = l.Grown
		add(fmt.Sprintf("pick:%d", f.provisionDay()), fmt.Sprintf(l.Collect, f.material(crop).Name))
	case f.Marks[q.Event] == 1:
		c.Clue = l.Bed
		for _, b := range l.Beds {
			add("plant:"+b.Item, b.Label)
		}
	case s.ID == l.Post:
		if f.Refill[l.Node] > f.Elapsed {
			c.Clue = l.Empty
			break
		}
		c.Clue = l.Wild
		if f.Marks["stain:"+q.ID] != 0 {
			c.Question = l.Retry
		}
		add("clear", l.Wrong)
		add("white", l.Right)
	default:
		c.Clue = l.Order
		price := fmt.Sprintf(l.Buy, l.Price)
		a, b := f.count(l.Stock), f.count(l.Seed)
		if a < 1 || b < 1 || f.Gold < l.Price {
			c.Question = price
			break
		}
		token, w := f.supplyRisk(q.ID, map[string]int{l.Stock: 1, l.Seed: 1})
		c.Question = w
		add(fmt.Sprintf("grow:%d:%d:%d:%d%s", l.Price, f.Gold, a, b, token), price)
	}
	return c
}
func (f *fieldSession) dewReply(action string) {
	c := f.dewCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if i < 0 {
		return
	}
	l := &f.studiesB.dew
	q := l.forHero(c.HeroID)
	switch {
	case f.done(q.ID):
		f.give(f.dewCrop(q), 1)
		f.Marks["cropday:"+q.ID] = f.provisionDay()
		f.Progress.Message = l.Grown
		f.detourHost = ""
		return
	case f.Marks[q.Event] == 1:
		f.questItem("bed:"+q.ID, i+1)
		f.Progress.Message = q.ReturnNote
	case f.detourHost == l.Post:
		if i == 0 {
			f.questItem("stain:"+q.ID, 1)
			return
		}
		f.Progress.Message = l.Plant
	default:
		f.take(l.Stock, 1)
		f.take(l.Seed, 1)
		f.Gold -= l.Price
		f.Progress.Message = l.Plant
	}
	f.questItem(q.Event, 1)
	f.detourHost = ""
}

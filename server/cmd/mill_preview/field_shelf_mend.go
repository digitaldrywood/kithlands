package main

import (
	"fmt"
	"slices"
	"strings"
)

const shelfMended = "shelf:mended"

type shelfMending struct {
	Trade, Learn, Start, Need string
	Practice                  int
	Patterns                  [2]struct {
		Name, Fit, Offer, Lead, Test, Retry, Ready, Paid string
		Price, Correct                                   int
		Options                                          [2]string
	}
}

func (d *shelfTowDef) checkMending() error {
	m := d.Mend
	if m.Trade == "" || m.Practice < 1 || m.Start == "" || m.Learn == "" || m.Need == "" {
		return fmt.Errorf("missing Net Row patterns")
	}
	for i, p := range m.Patterns {
		if p.Price <= d.Trades[1-i].Price || p.Correct < 0 || p.Correct >= len(p.Options) || slices.Contains([]string{p.Name, p.Fit, p.Offer, p.Lead, p.Test, p.Retry, p.Ready, p.Paid, p.Options[0], p.Options[1]}, "") {
			return fmt.Errorf("invalid Net Row pattern %d", i)
		}
	}
	return nil
}

func (d *shelfTowDef) mendingGoods(i, stage int) []pierGood {
	goods := []pierGood{d.Trades[i].pierGood}
	if stage == 3 {
		item := d.Trades[1-i].pierGood
		item.Price = d.Mend.Patterns[i].Price
		goods = append(goods, item)
	}
	return goods
}

func (f *fieldSession) mendingCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shelf.Tow
	if f.Marks[towShop] == 0 {
		return false
	}
	i, stage := f.shoalIndex(towShop), f.Marks[shelfMended]
	m := d.Mend
	p := m.Patterns[i]
	trained := f.hasProfession(m.Trade)
	if site == d.Posts[i] && stage == 1 && trained {
		c.Quest, c.Clue = p.Name, p.Test
		for k, label := range p.Options {
			add(fmt.Sprintf("tow:test:%d", k), label)
		}
		return true
	}
	if site != d.Rack {
		return false
	}
	t := d.Trades[i]
	for _, g := range d.mendingGoods(i, stage) {
		add(fmt.Sprintf("tow:buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf(d.Shop, f.material(g.ID).Name, g.Price))
	}
	c.Clue = fmt.Sprintf(t.Line, t.Price)
	switch {
	case stage == 3:
		c.Clue += " " + p.Paid
	case !trained:
		c.Clue += " " + m.Learn
	case stage == 0:
		c.Clue += " " + p.Offer
		add("tow:pattern", m.Start)
	case stage == 1:
		c.Clue = p.Lead
	case stage == 2:
		c.Clue = p.Offer
		if f.count(t.ID) > f.ingredientClaims().needed(t.ID) {
			add("tow:fit", p.Fit)
		} else {
			c.Clue += " " + fmt.Sprintf(m.Need, f.material(t.ID).Name)
		}
	}
	return true
}

func (f *fieldSession) mendingReply(site, verb string) {
	d := &f.secondToll.shelf.Tow
	if f.Marks[towShop] == 0 {
		return
	}
	i, stage := f.shoalIndex(towShop), f.Marks[shelfMended]
	m := d.Mend
	p := m.Patterns[i]
	if site == d.Rack && strings.HasPrefix(verb, "tow:buy:") {
		for _, g := range d.mendingGoods(i, stage) {
			if verb == fmt.Sprintf("tow:buy:%s:%d:%d", g.ID, g.Price, f.Gold) {
				f.buyPierGood([]pierGood{g}, strings.TrimPrefix(verb, "tow:"))
				return
			}
		}
		return
	}
	if !f.hasProfession(m.Trade) {
		return
	}
	switch {
	case stage == 0 && site == d.Rack && verb == "tow:pattern":
		f.Progress.Message = p.Lead
	case stage == 1 && site == d.Posts[i] && (verb == "tow:test:0" || verb == "tow:test:1"):
		if verb != fmt.Sprintf("tow:test:%d", p.Correct) {
			f.Progress.Message = p.Retry
			return
		}
		f.Progress.Message = p.Ready
	case stage == 2 && site == d.Rack && verb == "tow:fit":
		id := d.Trades[i].ID
		if f.count(id) <= f.ingredientClaims().needed(id) || !f.take(id, 1) {
			f.Progress.Message = fmt.Sprintf(m.Need, f.material(id).Name)
			return
		}
		f.practice(m.Trade, m.Practice)
		f.Progress.Message = p.Paid
	default:
		return
	}
	f.questItem(shelfMended, 1)
}

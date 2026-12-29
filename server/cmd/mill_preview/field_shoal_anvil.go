package main

import (
	"fmt"
	"slices"
)

const (
	shoalBooth  = shoalPrefix + "booth"
	shoalForge  = shoalPrefix + "crank"
	amberTaken  = "shoal:amber"
	amberRetry  = "shoal:pin"
	liningTaken = "shoal:lining"
)

type shoalAnvil struct {
	Lining struct {
		Item, Ore, Alternative, Ask, Compare, Buy, Receipt string
		Price                                              int
	}

	Trade, Material, Lead, Learn, Task, Retry, Receipt, Source string
	Practice                                                   int
	Lines, Choices                                             []string
}

func (d shoalAnvil) check(f *fieldSession) error {
	forge := f.place(shoalForge)
	if forge.BenchAfter != "shoal_chain" || forge.BenchKind != "forge" || f.place(shoalBooth).Kind != "toll" || d.Practice <= 0 || !f.knownTrade(d.Trade) || f.material(d.Material).ID == "" || slices.Contains([]string{d.Lead, d.Learn, d.Task, d.Retry, d.Receipt, d.Source}, "") {
		return fmt.Errorf("incomplete Kite Island forge")
	}
	l := d.Lining
	item := f.material(l.Item)
	if item.ID == "" || f.material(l.Ore).ID == "" || f.material(l.Alternative).ID == "" || l.Price <= item.Value || slices.Contains([]string{l.Ask, l.Compare, l.Buy, l.Receipt}, "") {
		return fmt.Errorf("invalid bond booth lining")
	}
	for merchant := range f.economy.Exchange.Markets {
		if l.Price <= f.localBid(item, merchant) {
			return fmt.Errorf("bond booth resale at %s", merchant)
		}
	}
	for _, row := range [][]string{d.Lines, d.Choices} {
		if len(row) != 2 || row[0] == row[1] || slices.Contains(row, "") {
			return fmt.Errorf("invalid bond booth instruction")
		}
	}
	return nil
}

func (f *fieldSession) liningChoices() (string, string) {
	d := &f.secondToll.shoals.Anvil
	if f.Marks[amberTaken] == 0 || f.Marks[liningTaken] != 0 {
		return "", ""
	}
	h := f.hero(f.Lineup[f.Leader])
	head, cloak := f.classPiece(h, "head"), f.classPiece(h, "cloak")
	rank := f.tradeLevel(d.Trade)
	var helm, wrap string
	for _, r := range f.economy.Recipes {
		if r.Profession != d.Trade || r.Station != "forge" || r.Needs[d.Lining.Ore] != 2 || r.Level > rank {
			continue
		}
		switch {
		case r.Output == head.ID && r.Needs[d.Lining.Item] == 1:
			helm = head.Name
		case r.Output == cloak.ID && r.Needs[d.Lining.Alternative] == 1:
			wrap = cloak.Name
		}
	}
	if helm == "" || wrap == "" {
		return "", ""
	}
	return "pin:lining:" + h.ID, fmt.Sprintf(d.Lining.Compare, helm, wrap, f.count(d.Lining.Ore), f.count(d.Lining.Alternative), f.count(d.Lining.Item))
}

func (f *fieldSession) shoalSalvageCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.shoals.Anvil
	switch {
	case f.Marks[amberTaken] != 0:
		c.Clue = d.Source
		if action, clue := f.liningChoices(); action != "" {
			l := d.Lining
			c.Question, c.Clue = l.Ask, clue
			add(action, fmt.Sprintf(l.Buy, f.material(l.Item).Name, l.Price))
		}
	case !f.hasProfession(d.Trade):
		c.Clue = d.Learn
	default:
		c.Question = d.Task
		c.Clue = d.Lines[f.shoalIndex(shoalEvidence)]
		if f.Marks[amberRetry] != 0 {
			c.Question = d.Retry
		}
		for k, label := range d.Choices {
			add(fmt.Sprintf("pin:%d", k), label)
		}
		return c
	}
	add("leave", f.secondToll.shoals.Leave)
	return c
}

func (f *fieldSession) liftAmber(verb string) {
	d := &f.secondToll.shoals.Anvil
	if !f.done("shoal_chain") || !f.hasProfession(d.Trade) || !f.near(f.place(shoalBooth)) {
		return
	}
	if f.Marks[amberTaken] != 0 {
		if action, _ := f.liningChoices(); action == "" || verb != action {
			return
		}
		l := d.Lining
		if f.Gold < l.Price {
			f.Progress.Message = f.secondToll.pier.Empty
			return
		}
		f.Gold -= l.Price
		f.questItem(liningTaken, 1)
		f.give(l.Item, 1)
		f.Progress.Message = fmt.Sprintf(l.Receipt, f.material(l.Item).Name, l.Price)
		f.chestReceipt(f.place(shoalBooth), f.Progress.Message)
		return
	}
	if verb != "pin:0" && verb != "pin:1" {
		return
	}
	if verb != fmt.Sprintf("pin:%d", f.shoalIndex(shoalEvidence)) {
		f.Marks[amberRetry] = 1
		f.dirty = true
		f.Progress.Message = d.Retry
		return
	}
	delete(f.Marks, amberRetry)
	f.questItem(amberTaken, 1)
	f.give(d.Material, 1)
	xp := f.practice(d.Trade, d.Practice)
	f.Progress.Message = fmt.Sprintf(d.Receipt, xp)
	if action, _ := f.liningChoices(); action != "" {
		f.detourHost = shoalBooth
	}
	f.chestReceipt(f.place(shoalBooth), f.Progress.Message)
}

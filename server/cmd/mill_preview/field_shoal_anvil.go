package main

import (
	"fmt"
	"slices"
)

const (
	shoalBooth = shoalPrefix + "booth"
	shoalForge = shoalPrefix + "crank"
	amberTaken = "shoal:amber"
	amberRetry = "shoal:pin"
)

type shoalAnvil struct {
	Trade, Material, Lead, Learn, Task, Retry, Receipt, Source string
	Practice                                                   int
	Lines, Choices                                             []string
}

func (d shoalAnvil) check(f *fieldSession) error {
	forge := f.place(shoalForge)
	if forge.BenchAfter != "shoal_chain" || forge.BenchKind != "forge" || f.place(shoalBooth).Kind != "toll" || d.Practice <= 0 || !f.knownTrade(d.Trade) || f.material(d.Material).ID == "" || slices.Contains([]string{d.Lead, d.Learn, d.Task, d.Retry, d.Receipt, d.Source}, "") {
		return fmt.Errorf("incomplete Kite Island forge")
	}
	for _, row := range [][]string{d.Lines, d.Choices} {
		if len(row) != 2 || row[0] == row[1] || slices.Contains(row, "") {
			return fmt.Errorf("invalid bond booth instruction")
		}
	}
	return nil
}

func (f *fieldSession) shoalSalvageCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.shoals.Anvil
	switch {
	case f.Marks[amberTaken] != 0:
		c.Clue = d.Source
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
	if !f.done("shoal_chain") || f.Marks[amberTaken] != 0 || !f.hasProfession(d.Trade) || !f.near(f.place(shoalBooth)) || verb != "pin:0" && verb != "pin:1" {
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
	f.chestReceipt(f.place(shoalBooth), f.Progress.Message)
}

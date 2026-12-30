package main

import (
	"fmt"
	"slices"
)

const (
	patternStep  = "shoal:pattern"
	patternSet   = 1
	patternStuck = 2
	patternTaken = 3
)

type pressPattern struct {
	Promise, Lead, Offer, Note, Retry, Reset, Result, Item string
	Work, Moves                                            [2]string
	Count                                                  int
}

func (p *pressPattern) check(l forgeStock, i int) error {
	if p.Item != [2]string{l.Ore, l.Alternative}[i] || p.Count != 2-i || p.Work[0] == p.Work[1] || p.Moves[0] == p.Moves[1] || slices.Contains([]string{p.Promise, p.Lead, p.Offer, p.Note, p.Retry, p.Reset, p.Result, p.Work[0], p.Work[1], p.Moves[0], p.Moves[1]}, "") {
		return fmt.Errorf("invalid press pattern %d", i)
	}
	return nil
}

func (f *fieldSession) pressPattern() *pressPattern {
	if len(f.rules.Levels) < 16 || !f.done("salt_wages") || f.Marks[patternStep] >= patternTaken || f.disputeOutcome() == nil {
		return nil
	}
	return &f.secondToll.shoals.Anvil.Patterns[f.Marks[disputeStage]-settleClaim]
}

func (p *pressPattern) card(f *fieldSession, c *councilCard, add func(string, string)) bool {
	switch f.Marks[patternStep] {
	case patternSet:
		c.Clue = p.Note
		c.Question = p.Work[f.shoalIndex(shoalEvidence)]
		for i, move := range p.Moves {
			add(fmt.Sprintf("pin:cut:%d", i), move)
		}
	case patternStuck:
		c.Clue = p.Retry
		add("pin:reset", p.Reset)
		add("leave", f.secondToll.shoals.Leave)
		return true
	default:
		add("pin:pattern", p.Offer)
		return false
	}
	add("pin:back", f.secondToll.shoals.Leave)
	return true
}

func (p *pressPattern) play(f *fieldSession, verb string) bool {
	n := f.Marks[patternStep]
	switch {
	case n == 0 && verb == "pin:pattern", n == patternStuck && verb == "pin:reset":
		f.Marks[patternStep] = patternSet
	case n == patternSet && (verb == "pin:cut:0" || verb == "pin:cut:1"):
		if verb == fmt.Sprintf("pin:cut:%d", f.shoalIndex(shoalEvidence)) {
			f.Marks[patternStep] = patternTaken
			f.give(p.Item, p.Count)
			f.Progress.Message = p.Result
			f.chestReceipt(f.place(shoalBooth), p.Result)
		} else {
			f.Marks[patternStep] = patternStuck
			f.Progress.Message = p.Retry
		}
	case n == patternSet && verb == "pin:back":
		delete(f.Marks, patternStep)
	default:
		return false
	}
	f.detourHost = shoalBooth
	f.dirty = true
	return true
}

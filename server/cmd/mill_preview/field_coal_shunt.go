package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	shuntRing   = "sow:ring"
	shuntFit    = "choir:shunt"
	returnCatch = 1
	splitFlank  = 2
)

type shuntRule struct {
	Extra                                                         int
	Salvage, Bench, Keep, Need, Catch, Split, Return, Pen, Runner string
}

func (d shuntRule) check() error {
	if d.Extra <= 0 || strings.Count(d.Catch, "%d") != 1 || strings.Count(d.Return, "%d") != 1 || slices.Contains([]string{d.Salvage, d.Bench, d.Keep, d.Need, d.Split, d.Pen, d.Runner}, "") {
		return fmt.Errorf("incomplete brass shunt")
	}
	return nil
}

func (f *fieldSession) spareAmber() bool {
	item := f.secondToll.coal.Sounding.Bonus
	if f.count(item) < 1 {
		return false
	}
	_, risk := f.supplyRisk("", map[string]int{item: 1})
	return risk == ""
}

func (f *fieldSession) shuntCard(c *councilCard, add func(string, string)) {
	d := f.secondToll.coal.Choir.Shunt
	c.Clue = d.Bench
	add("0:0", d.Keep)
	if !f.spareAmber() {
		c.Clue += " " + d.Need
		return
	}
	add("shunt:catch", fmt.Sprintf(d.Catch, d.Extra))
	add("shunt:split", d.Split)
}

func (f *fieldSession) fitShunt(verb string) bool {
	if f.Marks[shuntRing] != 1 || f.Marks[shuntFit] != 0 {
		return false
	}
	var fitting int
	switch verb {
	case "shunt:catch":
		fitting = returnCatch
	case "shunt:split":
		fitting = splitFlank
	default:
		return false
	}
	if !f.spareAmber() || !f.take(f.secondToll.coal.Sounding.Bonus, 1) {
		f.Progress.Message = f.secondToll.coal.Choir.Shunt.Need
		return false
	}
	f.questItem(shuntFit, fitting)
	return true
}

func (f *fieldSession) returnSeconds() int {
	d := &f.secondToll.coal.Choir
	if f.Marks[shuntFit] == returnCatch {
		return d.Lamps.Back + d.Shunt.Extra
	}
	return d.Lamps.Back
}

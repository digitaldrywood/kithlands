package main

import (
	"fmt"
	"slices"
)

const (
	passRecord  = "winter:record"
	passWitness = "winter:witness"
	passCredit  = "winter:credit"
)

type freightWitness struct {
	Site, Search, Question, Book, Retry, Decision, Plea, Open, Quiet, Record, Protected, Coupon, Parcel string
	Credit                                                                                              int
	Clues, Rows                                                                                         []string
}

func (d freightWitness) valid(f *fieldSession) bool {
	return d.Site == "toll_pier_pass_register" && f.place(d.Site).Kind == "toll" && d.Credit > 0 &&
		len(d.Clues) == 2 && !slices.Contains(d.Clues, "") && len(d.Rows) == 2 && !slices.Contains(d.Rows, "") &&
		!slices.Contains([]string{d.Search, d.Question, d.Book, d.Retry, d.Decision, d.Plea, d.Open, d.Quiet, d.Record, d.Protected, d.Coupon, d.Parcel}, "")
}

func (f *fieldSession) loadingRecord() int { return int(uint64(f.Seed) >> 5 & 1) }

func (f *fieldSession) tallyStep(s riverStep) riverStep {
	d := f.secondToll.freight.Witness
	clue := d.Clues[f.loadingRecord()]
	switch f.Marks[passRecord] {
	case 1:
		return riverStep{Site: d.Site, Task: d.Search + " " + clue}
	case 2:
		return riverStep{Site: d.Site, Task: d.Decision}
	}
	s.Line += " " + clue
	return s
}

func (f *fieldSession) witnessCard(c *councilCard, add func(string, string)) {
	d := f.secondToll.freight.Witness
	if f.Marks[passRecord] == 1 {
		c.Question = d.Question
		c.Clue = d.Clues[f.loadingRecord()] + " " + d.Book
		if f.Marks["retry:"+d.Site] != 0 {
			c.Clue = d.Clues[f.loadingRecord()] + " " + d.Retry
		}
		for i, row := range d.Rows {
			add(fmt.Sprintf("row:%d", i), row)
		}
		return
	}
	c.Question, c.Clue = d.Decision, d.Plea
	add("sign", fmt.Sprintf(d.Open, d.Credit))
	add("protect", d.Quiet)
}

func (f *fieldSession) witnessReply(q questDef, site, verb string) {
	d := f.secondToll.freight.Witness
	switch f.Marks[passRecord] {
	case 1:
		f.detourHost = site
		if verb != fmt.Sprintf("row:%d", f.loadingRecord()) {
			f.Marks["retry:"+site] = 1
			f.Progress.Message = d.Retry
			return
		}
		f.questItem(passRecord, 1)
		f.Progress.Message = d.Decision
	case 2:
		if verb == "sign" {
			f.questItem(passWitness, 1)
		} else if verb == "protect" {
			f.questItem(passWitness, 2)
		} else {
			return
		}
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
	}
}

func (f *fieldSession) witnessNote() string {
	d := f.secondToll.freight.Witness
	switch f.Marks[passWitness] {
	case 1:
		return fmt.Sprintf(d.Record, d.Credit)
	case 2:
		return d.Protected
	}
	return ""
}

func (f *fieldSession) witnessCredit() int {
	if f.Marks[passWitness] == 1 && f.Marks[passCredit] == 0 {
		return f.secondToll.freight.Witness.Credit
	}
	return 0
}

func (f *fieldSession) witnessSample(cargo int) string {
	if f.Marks[passWitness] != 2 || cargo < 1 || cargo > 2 {
		return ""
	}
	return f.secondToll.freight.Stock[2-cargo].Goods[1].ID
}

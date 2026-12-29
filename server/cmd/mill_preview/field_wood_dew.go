package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	woodDewQuest = "wood_dew"
	woodDewJob   = 30
	dewWild      = "wood:fieldwork"
)

type woodDew struct {
	Trade, Host, Offer, Ready, Back, Pick, Lesson, Ribbon string
	Herbs, Ends                                           []string
	Field                                                 []riverStep
}

func (f *fieldSession) checkWoodDew() error {
	w := &f.secondToll.wood
	d := w.Dew
	j := w.Jobs[woodDewJob]
	trade := f.economy.Specialties[d.Trade]
	if j.Quest.ID != woodDewQuest || len(d.Field) != 2 || len(d.Ends) != 2 || len(d.Herbs) != 2 || trade.Rare == "" || trade.Expert < 2 || f.place(d.Host).Kind != "npc" || !f.inWood(f.place(d.Host).point) || slices.Contains([]string{d.Offer, d.Ready, d.Back, d.Pick, d.Lesson, d.Ribbon}, "") {
		return fmt.Errorf("invalid dewheart order")
	}
	for k, batch := range [][]riverStep{j.Steps, j.Reverse} {
		if d.Ends[k] == "" || !slices.Contains(trade.Sources, d.Herbs[k]) || d.Herbs[0] == d.Herbs[1] || batch[0].Site != batch[3].Site || batch[1].Site != batch[2].Site || batch[0].Site == batch[1].Site {
			return fmt.Errorf("invalid nursery order %d", k)
		}
		for n, s := range append(slices.Clip(batch), d.Field[k]) {
			site := f.place(s.Site)
			if !strings.HasPrefix(s.Site, woodPrefix) || site.Kind != "toll" || !f.inWood(site.point) || s.Task == "" || s.Line == "" || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || n > 0 && s.Retry == "" {
				return fmt.Errorf("invalid nursery step %s", s.Site)
			}
		}
	}
	return nil
}

func (f *fieldSession) dewDetails(q *questDef) {
	d := f.secondToll.wood.Dew
	k := f.graftSide()
	if k == 1 {
		q.NPC, q.Description, q.ReadyLine, q.ReturnNote = d.Host, d.Offer, d.Ready, d.Back
	}
	if f.progress(*q) >= q.Goal {
		q.Coda = d.Ends[k]
		q.ReadyLine += " " + q.Coda
	}
}

func (f *fieldSession) dewStep(n int) riverStep {
	d := &f.secondToll.wood
	if (n == 1 || n == 2) && f.Marks[dewWild] > 0 {
		return d.Dew.Field[n-1]
	}
	j := &d.Jobs[woodDewJob]
	s := j.Steps[n]
	if f.graftSide() == 1 {
		s = j.Reverse[n]
	}
	if n == 0 {
		if f.expertise(d.Dew.Trade).Rare == "" {
			s.Choices = s.Choices[:1]
		}
		if f.done(f.studiesB.dew.Quest.ID) {
			s.Line += " " + d.Dew.Ribbon
		}
	}
	return s
}

func (f *fieldSession) dewWork(n, k int, s riverStep) bool {
	trade := f.secondToll.wood.Dew.Trade
	switch {
	case n == 0:
		if k == 1 {
			if f.expertise(trade).Rare == "" {
				return false
			}
			f.Marks[dewWild] = 1
		}
	case k != s.Correct:
		f.detourHost = s.Site
		f.Marks["retry:"+s.Site] = 1
		f.Progress.Message = s.Retry
		return false
	case n == 3:
		f.give(f.economy.Specialties[trade].Rare, 1)
	}
	return true
}

func (f *fieldSession) dewLeaf(site string) string {
	if !f.done(woodDewQuest) || f.dewStep(3).Site != site {
		return ""
	}
	d := f.secondToll.wood.Dew
	samples := f.Samples[d.Trade]
	if f.expertise(d.Trade).Rare == "" || len(samples) == 0 || len(samples)+1 != f.discoveryGoal(d.Trade) {
		return ""
	}
	for _, id := range d.Herbs {
		if !slices.Contains(samples, id) {
			return id
		}
	}
	return ""
}

func (f *fieldSession) woodDewCard(site string, c *councilCard, add func(string, string)) bool {
	if !f.done(woodDewQuest) || f.dewStep(3).Site != site {
		return false
	}
	w := &f.secondToll.wood
	c.Quest = w.Jobs[woodDewJob].Quest.Name
	c.Clue = w.Dew.Ends[f.graftSide()] + " " + w.Dew.Lesson
	if leaf := f.dewLeaf(site); leaf != "" {
		add("dew:"+leaf, fmt.Sprintf(w.Dew.Pick, f.material(leaf).Name))
	} else {
		add("leave", w.Leave)
	}
	return true
}

func (f *fieldSession) dewHarvest(site, verb string) {
	if f.inBattle() || !f.near(f.place(site)) {
		return
	}
	if id := f.dewLeaf(site); id != "" && verb == "dew:"+id {
		f.Progress.Message = f.place(site).Name
		f.discover(f.secondToll.wood.Dew.Trade, id)
	}
}

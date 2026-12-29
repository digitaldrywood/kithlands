package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	basinComb  = 10
	combQuest  = "basin_comb"
	combBench  = basinPrefix + "comb"
	combBell   = "basin:bell"
	combDead   = "basin:cleared"
	combTeeth  = "basin:teeth"
	combCut    = "basin:refuge"
	combPair   = "basin:pair"
	combSample = "basin:sample"
)

type combFamily struct {
	Intro, Line, Lure string
	Skip              int
}
type basinCombRule struct {
	Families                      []combFamily
	Guards, Results               []string
	Guard, Spare, Sample, Partner string
	Offers                        []tallowOffer
	Rates                         []int
}

func (f *fieldSession) checkBasinComb() error {
	d := &f.secondToll.basin
	a := &d.Comb
	j := d.Jobs[basinComb]
	if len(a.Families) != 2 || len(a.Guards) != 3 || len(a.Offers) != 2 || len(a.Rates) != 2 || len(a.Results) != 2 || a.Guard == "" || a.Spare == "" || a.Sample == "" || j.Steps[0].Site != combBench || j.Quest.ID != combQuest || len(j.Steps[4].Choices) != 2 || !strings.Contains(j.Quest.Description, "%s") {
		return fmt.Errorf("incomplete head comb")
	}
	for i, h := range a.Families {
		offer := a.Offers[i]
		src, dst := f.material(offer.Item), f.material(offer.Gift)
		if h.Intro == "" || h.Line == "" || h.Lure == "" || h.Skip < 1 || h.Skip > 3 || a.Results[i] == "" || a.Rates[i] < 1 || offer.Line == "" || src.ID == "" || dst.ID == "" || a.Rates[i]*src.Value <= dst.Value {
			return fmt.Errorf("invalid fish ladder reward")
		}
	}
	if a.Families[0].Skip == a.Families[1].Skip || a.Offers[0].Gift == a.Offers[1].Gift {
		return fmt.Errorf("duplicate head comb outcome")
	}
	mesh := f.place(j.Steps[2].Site).point
	pair := slices.IndexFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == a.Partner && p.Level == j.Quest.Level && p.dist(mesh) < 5 && p.Group != ""
	})
	if pair < 0 || !strings.HasPrefix(a.Partner, "basin_") || slices.Contains(a.Guards, a.Partner) {
		return fmt.Errorf("invalid mesh partner")
	}
	for i, id := range a.Guards {
		if !strings.HasPrefix(id, "basin_") || slices.Index(a.Guards, id) != i || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
			return p.ID == id && (i != 1 || p.Group == f.world.Patrols[pair].Group) && p.Level == j.Quest.Level && p.dist(f.place(j.Steps[i+1].Site).point) < 3 && p.dist(f.place(combBench).point) > 12
		}) {
			return fmt.Errorf("invalid fish ladder patrol %s", id)
		}
	}
	return nil
}
func (f *fieldSession) combHouse() combFamily {
	return f.secondToll.basin.Comb.Families[f.shoalIndex(basinFirst)]
}
func (f *fieldSession) combCleared(index int) bool {
	if index == 2 && f.Marks[combPair] == 1 {
		return false
	}
	return f.combGuardGone(index)
}

func (f *fieldSession) combGuardGone(index int) bool {
	return f.Marks[combBell] == index || f.Marks[combDead]&(1<<index) != 0
}

func (f *fieldSession) combDormant(id string) bool {
	if !strings.HasPrefix(id, "basin_") {
		return false
	}
	if id == f.secondToll.basin.Comb.Partner {
		return f.Marks[combPair] != 1
	}
	i := slices.Index(f.secondToll.basin.Comb.Guards, id)
	return i >= 0 && (f.Marks[combBell] == 0 || f.combGuardGone(i+1))
}
func (f *fieldSession) combKill(id string) {
	if !strings.HasPrefix(id, "basin_") {
		return
	}
	if id == f.secondToll.basin.Comb.Partner && f.Marks[combPair] == 1 {
		delete(f.Marks, combPair)
		f.dirty = true
		return
	}
	if i := slices.Index(f.secondToll.basin.Comb.Guards, id); i >= 0 && f.Marks[combBell] > 0 {
		f.Marks[combDead] |= 1 << (i + 1)
		f.dirty = true
	}
}
func (f *fieldSession) combGate(site string) int {
	return slices.IndexFunc(f.secondToll.basin.Jobs[basinComb].Steps, func(s riverStep) bool { return s.Site == site })
}

func (f *fieldSession) combGuide() riverStep {
	j := f.secondToll.basin.Jobs[basinComb]
	for i := 1; i <= 3; i++ {
		k := i
		if f.Marks[basinFirst] == 2 {
			k = 4 - i
		}
		if f.Marks[combTeeth]&(1<<k) == 0 {
			return j.Steps[k]
		}
	}
	return j.Steps[4]
}

func (f *fieldSession) combCard(n int, s riverStep, c *councilCard, add func(string, string)) {
	r := &f.secondToll.basin.Comb
	switch n {
	case 0:
		h := f.combHouse()
		c.Clue += " " + h.Line
		add("lure", h.Lure)
		add("ring", s.Choices[0])
	case 4:
		add("fish", s.Choices[0])
		add("reed", s.Choices[1])
	default:
		i := f.combGate(s.Site)
		if !f.combCleared(i) {
			c.Clue = r.Guard
			add("leave", f.secondToll.basin.Leave)
			return
		}
		if f.Marks[combBell] == i {
			c.Clue = r.Spare + " " + c.Clue
		}
		add(fmt.Sprintf("lift:%d", i), s.Choices[0])
	}
}

func (f *fieldSession) combReply(site, verb string, n int) {
	d := &f.secondToll.basin
	q := d.Jobs[basinComb].Quest
	switch n {
	case 0:
		if verb != "ring" && verb != "lure" {
			return
		}
		f.Marks[combBell] = 4
		if verb == "lure" {
			f.Marks[combBell] = f.combHouse().Skip
		} else {
			f.Marks[combPair] = 1
			f.revivePatrol(d.Comb.Partner)
		}
		for i, id := range d.Comb.Guards {
			if !f.combCleared(i + 1) {
				f.revivePatrol(id)
			}
		}
	case 4:
		if verb != "fish" && verb != "reed" {
			return
		}
		f.Marks[combCut] = 1
		if verb == "reed" {
			f.Marks[combCut] = 2
		}
	default:
		i := f.combGate(site)
		if i < 1 || i > 3 || verb != fmt.Sprintf("lift:%d", i) || !f.combCleared(i) || f.Marks[combTeeth]&(1<<i) != 0 {
			return
		}
		f.Marks[combTeeth] |= 1 << i
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if n+1 < q.Goal {
		f.Progress.Message = f.basinStep(basinComb, n+1).Task
	}
}

func (f *fieldSession) combStore(c *councilCard, add func(string, string)) {
	a := &f.secondToll.basin.Comb
	if f.Marks[combSample] == 0 {
		offer := a.Offers[f.shoalIndex(combCut)]
		add("sample", fmt.Sprintf(a.Sample, f.material(offer.Gift).Name))
	}
	f.shelfStore(combBench, c, add)
}

func (f *fieldSession) combPurchase(verb string) {
	a := &f.secondToll.basin.Comb
	offer := a.Offers[f.shoalIndex(combCut)]
	if verb == "sample" && f.Marks[combSample] == 0 {
		f.give(offer.Gift, 1)
		f.Marks[combSample] = 1
		f.Progress.Message = f.material(offer.Gift).Name
	} else if strings.HasPrefix(verb, "barter:") {
		f.shelfBarter(combBench)
	}
}

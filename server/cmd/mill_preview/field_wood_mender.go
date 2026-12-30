package main

import (
	"fmt"
	"slices"
)

const (
	woodRegister   = 26
	woodThimble    = 27
	woodLodgingJob = 28
	menderLease    = "wood:lodging"
	spoolThief     = "wood_snarler"
)

type woodMender struct {
	Orders             []woodOrder
	Salvage            woodSalvage
	Loss, Ends, Stores []string
	Stock              [][]pierGood
	Wait               string
}

func (f *fieldSession) checkMender() error {
	d := &f.secondToll.wood
	m := &d.Mender
	if err := f.checkWoodOrders(); err != nil {
		return err
	}
	for _, pair := range [][]string{m.Loss, m.Ends, m.Stores} {
		if len(pair) != 2 || slices.Contains(pair, "") {
			return fmt.Errorf("missing mender terms")
		}
	}
	if len(m.Stock) != 2 || m.Wait == "" || len(d.Jobs[woodRegister].Steps[1].Choices) != 2 || len(d.Jobs[woodLodgingJob].Steps[0].Choices) != 2 {
		return fmt.Errorf("missing mender choices")
	}
	for _, goods := range m.Stock {
		if len(goods) == 0 {
			return fmt.Errorf("empty mender counter")
		}
		for _, g := range goods {
			if item := f.material(g.ID); item.ID == "" || g.Price <= item.Value {
				return fmt.Errorf("invalid mender price for %s", g.ID)
			}
		}
	}
	den := f.place(d.Jobs[woodThimble].Steps[1].Site)
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == spoolThief && p.Level == 20 && p.dist(den.point) < 3 }) {
		return fmt.Errorf("missing spool thief")
	}
	return nil
}

func (f *fieldSession) woodLodging() int {
	if k := f.Marks[menderLease]; f.done("wood_lodging") && k > 0 && k <= 2 {
		return k
	}
	return 0
}

func (f *fieldSession) menderStep(i, n int) riverStep {
	j := f.secondToll.wood.Jobs[i]
	s := j.Steps[n]
	switch {
	case i == woodRegister && f.Marks[woodRoute] == 2:
		if n == 0 {
			return j.Reverse[0]
		}
		s.Correct = 1
	case i == woodLodgingJob && n == 1 && f.Marks[menderLease] == 2:
		return j.Reverse[0]
	}
	return s
}

func (f *fieldSession) menderText(i int, q *questDef) {
	m := &f.secondToll.wood.Mender
	if i == woodThimble {
		f.woodOrderLead(q, 0)
	}
	if i == woodRegister {
		q.Description += " " + m.Loss[f.shoalIndex(woodRoute)]
	}
	if i == woodLodgingJob && f.progress(*q) >= q.Goal {
		k := f.shoalIndex(menderLease)
		q.Coda, q.Benefit = m.Ends[k], m.Stores[k]
		q.ReadyLine += " " + q.Coda
	}
}

func (f *fieldSession) briarDenClear() bool {
	return slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == spoolThief && e.HP == 0 })
}

func (f *fieldSession) menderWork(i, n, k int, s riverStep) bool {
	switch {
	case i == woodLodgingJob && n == 0:
		f.Marks[menderLease] = k + 1
	case i == woodThimble && n == 1:
		if !f.briarDenClear() {
			f.Progress.Message = f.secondToll.wood.Mender.Wait
			return false
		}
	case s.Correct != k:
		f.Marks["retry:"+s.Site] = 1
		f.detourHost = s.Site
		f.Progress.Message = s.Retry
		return false
	}
	return true
}

func (f *fieldSession) menderGoods(site string) []pierGood {
	k := f.woodLodging()
	if k == 0 || f.menderStep(woodLodgingJob, 1).Site != site {
		return nil
	}
	return f.secondToll.wood.Mender.Stock[k-1]
}

func (f *fieldSession) menderCard(site string, c *councilCard, add func(string, string)) bool {
	if f.woodSalvageCard(site, c, add) {
		return true
	}
	if order := f.woodOrderAt(site); order != nil {
		f.woodOrderCard(order, c, add)
		return true
	}
	goods := f.menderGoods(site)
	if len(goods) == 0 {
		return false
	}
	c.Clue = f.secondToll.wood.Mender.Stores[f.woodLodging()-1]
	for _, g := range goods {
		add(fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf("%s · %d gold", f.material(g.ID).Name, g.Price))
	}
	return true
}

func (f *fieldSession) menderBuy(site, verb string) {
	if f.takeWoodShare(site, verb) {
		return
	}
	if order := f.woodOrderAt(site); order != nil {
		f.buyWoodOrder(order, verb)
		return
	}
	for _, g := range f.menderGoods(site) {
		if verb == fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold) {
			f.buyPierGood([]pierGood{g}, verb)
			return
		}
	}
}

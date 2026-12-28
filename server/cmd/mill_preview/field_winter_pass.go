package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	passPrefix  = "toll_pier_pass_"
	passCounter = "winter:supplier"
	passKit     = "winter_roll"
	passCart    = "winter_cart"
	passBill    = "winter_invoice"
)

type freightRoute struct {
	Guardian, Danger, Retreat, Saved, Rebate string
	Jobs                                     []riverJob
	Stock                                    []freightStock
}

type freightStock struct {
	Name, Clue string
	Goods      []pierGood
}

func (f *fieldSession) initFreight(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_winter_pass.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.freight
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 3 || len(d.Stock) != 2 || d.Danger == "" || d.Retreat == "" || d.Saved == "" || d.Rebate == "" {
		return fmt.Errorf("missing winter freight")
	}
	for i, id := range []string{passKit, passCart, passBill} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != 8+i || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.Benefit == "" || q.ReturnNote == "" || q.XP <= 0 || q.Gold < 0 || len(j.Steps) != [3]int{1, 1, 2}[i] {
			return fmt.Errorf("invalid freight order %s", id)
		}
		q.Goal, q.Event = len(j.Steps), "freight:"+q.ID
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		if q.ID == passBill {
			q.After = passCart
		}
	}
	return f.mergeRealms(realmLayer{"winterpass", b})
}

func (f *fieldSession) checkFreight() error {
	d := &f.secondToll.freight
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == d.Guardian && p.Level == d.Jobs[0].Quest.Level && p.dist(f.place(d.Jobs[0].Quest.To).point) < 7
	}) {
		return fmt.Errorf("missing freight guardian")
	}
	for _, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing clerk %q", j.Quest.NPC)
		}
		for n, s := range j.Steps {
			if !strings.HasPrefix(s.Site, passPrefix) || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || n == 0 && s.Retry == "" {
				return fmt.Errorf("invalid freight stop %s", s.Site)
			}
		}
	}
	for _, stall := range d.Stock {
		if stall.Name == "" || stall.Clue == "" || len(stall.Goods) != 2 {
			return fmt.Errorf("missing freight stock")
		}
		for _, g := range stall.Goods {
			if m := f.material(g.ID); m.ID == "" || g.Price-1 <= m.Value {
				return fmt.Errorf("invalid freight price %s", g.ID)
			}
		}
	}
	return nil
}

func (f *fieldSession) freightBook(book []questDef) []questDef {
	d := &f.secondToll.freight
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			if q.ID == passCart {
				q.NPC = d.Jobs[2].Quest.NPC
			}
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			q.To, q.Objective = j.Steps[n].Site, j.Steps[n].Task
			if q.ID == passKit && f.done("winter_bell") {
				q.Description += " " + d.Saved
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) freightJob(site string) (questDef, riverStep) {
	for _, j := range f.secondToll.freight.Jobs {
		q := j.Quest
		if n := f.progress(q); f.Marks["accepted:"+q.ID] != 0 && !f.done(q.ID) && f.done(q.After) && n < q.Goal && site == j.Steps[n].Site {
			return q, j.Steps[n]
		}
	}
	return questDef{}, riverStep{}
}

func (f *fieldSession) freightShop() freightStock {
	d := &f.secondToll.freight
	choice := f.Marks[passCounter]
	if !f.done(passBill) || choice < 1 || choice > len(d.Stock) {
		return freightStock{}
	}
	shop := d.Stock[choice-1]
	if f.done(passKit) {
		shop.Goods = slices.Clone(shop.Goods)
		for i := range shop.Goods {
			shop.Goods[i].Price--
		}
		shop.Clue += " " + d.Rebate
	}
	return shop
}

func (f *fieldSession) freightCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.freight
	if f.done(passBill) && site.ID == d.Jobs[2].Steps[1].Site {
		shop := f.freightShop()
		if len(shop.Goods) == 0 {
			return nil
		}
		c.Quest, c.Question, c.Clue = d.Jobs[2].Quest.Name, shop.Name, shop.Clue
		for _, g := range shop.Goods {
			add(fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf("%s · %d gold", f.material(g.ID).Name, g.Price))
		}
		return c
	}
	q, s := f.freightJob(site.ID)
	if q.ID == "" {
		return nil
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	if q.ID == passKit && slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == d.Guardian && e.HP > 0 }) {
		c.Clue = d.Danger
		add("wait", d.Retreat)
		return c
	}
	if f.Marks["retry:"+q.ID] != 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("%d", i), label)
	}
	return c
}

func (f *fieldSession) freightReply(site, verb string) {
	if strings.HasPrefix(verb, "buy:") {
		f.buyPierGood(f.freightShop().Goods, verb)
		return
	}
	f.detourHost = ""
	if verb == "wait" {
		f.Progress.Message = f.secondToll.freight.Danger
		return
	}
	q, s := f.freightJob(site)
	if q.ID == "" {
		return
	}
	choice := 0
	if verb == "1" {
		choice = 1
	}
	if q.ID == passBill && f.progress(q) == 1 {
		f.questItem(passCounter, 1+choice)
	} else if choice != s.Correct {
		f.questItem("retry:"+q.ID, 1)
		f.Progress.Message = s.Retry
		return
	}
	f.questItem(q.Event, 1)
	f.Progress.Message = q.ReturnNote
	if f.progress(q) < q.Goal {
		f.Progress.Message = f.secondToll.freight.Jobs[2].Steps[1].Task
	}
}

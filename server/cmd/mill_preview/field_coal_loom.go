package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const (
	loomPrefix  = coalPrefix + "loom_"
	loomJob     = "coal_loom"
	loomQuality = "loom:lining"
	loomGift    = "loom:gift"
	loomPattern = 1
	loomShelter = 2
	loomNarrow  = 1
	loomWide    = 2
)

type emberPanel struct {
	point
	Post, Fold, Wear string
	Foes             []string
}
type emberCloth struct {
	point
	Radius    float64 `json:"radius"`
	Wide      bool    `json:"wide"`
	Remaining int     `json:"remaining"`
	Limit     int     `json:"limit"`
	Spent     bool    `json:"spent"`
}
type loomWork struct {
	Sites                                               []json.RawMessage
	Quest                                               questDef
	Trade, Fibre, Lead, End, Kit, Sell, Short, Hired    string
	Learned, Offer, Guarded, Empty, Replace, Hold, Cost string
	Price, Quantity, Practice, Repair                   int
	Limit                                               [3]int
	Radius                                              [2]float64
	Cover                                               [2]int
	Stops                                               []riverStep
	Wait, Receipt                                       [2]string
	Panels                                              [3]emberPanel
}

func (d *loomWork) check(f *fieldSession) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	q := &d.Quest
	if q.ID != loomJob || q.Level != 16 || q.NPC != "coal_myra" || q.After != "coal_catch" || f.place(d.End).Kind != "npc" || q.XP != 0 || q.Gold != 0 || len(d.Stops) != 5 || !f.knownTrade(d.Trade) || f.material(d.Fibre).ID == "" || len(d.Sites) != len(d.Stops) {
		return fmt.Errorf("invalid ember cloth order")
	}
	if d.Price <= 0 || d.Quantity <= 0 || d.Practice <= 0 || d.Repair <= 0 || d.Limit[0] < 1 || d.Limit[1] <= d.Limit[0] || d.Limit[2] <= d.Limit[1] || d.Radius[0] <= 0 || d.Radius[1] <= d.Radius[0] || d.Cover[0] <= d.Cover[1] || d.Cover[1] < 1 {
		return fmt.Errorf("invalid loom pricing or strength")
	}
	if slices.Contains([]string{q.Name, q.Description, q.Benefit, q.ReturnNote, d.Lead, d.Kit, d.Sell, d.Short, d.Hired, d.Learned, d.Offer, d.Guarded, d.Empty, d.Replace, d.Hold, d.Cost}, "") || slices.Contains(d.Wait[:], "") || slices.Contains(d.Receipt[:], "") {
		return fmt.Errorf("missing loom instructions")
	}
	q.Goal, q.Event = len(d.Stops), "loom:tests"
	for i, s := range d.Stops {
		at := f.place(s.Site)
		if at.Kind != "toll" || at.Prop == "" || !f.inCoal(at.point) || !strings.HasPrefix(s.Site, loomPrefix) || s.Line == "" || s.Task == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || i == 0 && (s.Retry == "" || s.Correct < 0 || s.Correct >= len(s.Choices)) {
			return fmt.Errorf("invalid loom stop %s", s.Site)
		}
	}
	for i, p := range d.Panels {
		if !f.inCoal(p.point) || p.Fold == "" || p.Wear == "" || len(p.Foes) == 0 || i < 2 && d.Stops[2+i].Site != p.Post {
			return fmt.Errorf("invalid ember panel %d", i)
		}
		for _, id := range p.Foes {
			if !slices.ContainsFunc(f.world.Patrols, func(a patrol) bool { return a.ID == id }) {
				return fmt.Errorf("unknown cloth threat %s", id)
			}
		}
	}
	return nil
}

func (f *fieldSession) loomStage() int {
	q := f.secondToll.coal.Yard.Loom.Quest
	if q.Goal == 0 || q.Level > len(f.rules.Levels) || !f.done(q.After) || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 {
		return -1
	}
	return f.progress(q)
}

func (f *fieldSession) loomGate(n int) string {
	switch {
	case n == 3 && !f.done("coal_coil"):
		return "coal_coil"
	case n == 4 && !f.done("coal_draft"):
		return "coal_draft"
	}
	return ""
}

func (f *fieldSession) loomBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Yard.Loom
	q := d.Quest
	if q.Goal == 0 || q.Level > len(f.rules.Levels) || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	n := f.progress(q)
	if f.done(q.ID) || n >= q.Goal {
		q.NPC, q.To, q.Objective = d.End, d.End, q.ReturnNote
		if k := f.Marks[loomGift]; k == loomPattern || k == loomShelter {
			q.ReadyLine = d.Receipt[k-1]
			q.Coda = q.ReadyLine
		}
	} else if f.loomGate(n) != "" {
		q.To, q.Objective = d.End, d.Wait[n-3]
		if !f.done("coal_lift") {
			q.To = q.NPC
			q.Objective = d.Hold
		}
	} else {
		s := d.Stops[n]
		q.To, q.Objective = s.Site, s.Task
	}
	return append(book, q)
}

func (f *fieldSession) clothStrength() int {
	d := &f.secondToll.coal.Yard.Loom
	return d.Limit[max(0, min(2, f.Marks[loomQuality]-1))]
}

func (f *fieldSession) loomCard(site string, c *councilCard, add func(string, string)) bool {
	if !strings.HasPrefix(site, loomPrefix) {
		return false
	}
	d := &f.secondToll.coal.Yard.Loom
	n := f.loomStage()
	if f.done(loomJob) && f.Marks[loomGift] == loomPattern {
		for _, p := range d.Panels[:2] {
			if p.Post == site && f.Marks[p.Wear] > 0 {
				c.Quest, c.Question, c.Clue = d.Quest.Name, d.Replace, d.Cost
				add("loom:mend", d.Learned)
				add("loom:pay", fmt.Sprintf(d.Sell, d.Repair))
				return true
			}
		}
	}
	if n < 0 || n >= len(d.Stops) || d.Stops[n].Site != site || f.loomGate(n) != "" {
		return false
	}
	s := d.Stops[n]
	c.Quest, c.Question, c.Clue = d.Quest.Name, s.Task, s.Line
	for i, line := range s.Choices {
		if n == 1 {
			if i == 0 {
				line = fmt.Sprintf(line, d.Quantity, f.tradeLevel(d.Trade))
			} else {
				line = fmt.Sprintf(line, d.Price)
			}
		}
		if n == 2 || n == 3 {
			line = fmt.Sprintf(line, d.Radius[i], d.Cover[i], f.clothStrength())
		}
		add(fmt.Sprintf("loom:%d:%d", n, i), line)
	}
	return true
}

func (f *fieldSession) workLoom(cost, quantity int, hire bool) bool {
	d := &f.secondToll.coal.Yard.Loom
	if hire {
		if f.Gold < cost {
			f.Progress.Message = d.Short
			return false
		}
		f.Gold -= cost
		return true
	}
	if f.tradeLevel(d.Trade) == 0 || f.count(d.Fibre)-f.ingredientClaims().needed(d.Fibre) < quantity || !f.take(d.Fibre, quantity) {
		f.Progress.Message = d.Short
		return false
	}
	return true
}

func (f *fieldSession) loomReply(site, verb string) {
	d := &f.secondToll.coal.Yard.Loom
	if d.Quest.Goal == 0 || d.Quest.Level > len(f.rules.Levels) || f.inBattle() || f.departed() || !f.near(f.place(site)) {
		return
	}
	if f.done(loomJob) && f.Marks[loomGift] == loomPattern && (verb == "loom:mend" || verb == "loom:pay") {
		for _, p := range d.Panels[:2] {
			if p.Post == site && f.Marks[p.Wear] > 0 && f.workLoom(d.Repair, 1, verb == "loom:pay") {
				delete(f.Marks, p.Wear)
				f.Progress.Message = d.Kit
				f.dirty = true
				return
			}
		}
		return
	}
	n := f.loomStage()
	if n < 0 || n >= len(d.Stops) || d.Stops[n].Site != site || f.loomGate(n) != "" {
		return
	}
	s := d.Stops[n]
	k := 0
	if verb == fmt.Sprintf("loom:%d:1", n) {
		k = 1
	} else if verb != fmt.Sprintf("loom:%d:0", n) {
		return
	}
	msg := ""
	switch n {
	case 0:
		if k != s.Correct {
			f.Progress.Message = s.Retry
			f.detourHost = site
			return
		}
		if !f.roomFor(d.Fibre) {
			f.Progress.Message = d.Empty
			return
		}
		f.give(d.Fibre, d.Quantity)
	case 1:
		if !f.workLoom(d.Price, d.Quantity, k == 1) {
			return
		}
		quality := 1
		if k == 0 {
			quality = 1 + min(2, f.tradeLevel(d.Trade))
			f.practice(d.Trade, d.Practice)
			msg = fmt.Sprintf(d.Offer, f.tradeLevel(d.Trade))
		} else {
			msg = d.Hired
		}
		f.Marks[loomQuality] = quality
	case 2, 3:
		f.Marks[d.Panels[n-2].Fold] = k + 1
		msg = d.Kit
	case 4:
		f.Marks[loomGift] = k + 1
		if k+1 == loomShelter {
			f.Marks[d.Panels[2].Fold] = loomWide
		}
		msg = d.Receipt[k]
	}
	f.questItem(d.Quest.Event, 1)
	if next := f.loomBook(nil); len(next) > 0 {
		msg = strings.TrimSpace(msg + " " + next[0].Objective)
	}
	f.Progress.Message = msg
}

func (f *fieldSession) emberView() *emberCloth {
	if f.Marks[loomQuality] == 0 || len(f.rules.Levels) < 20 {
		return nil
	}
	d := &f.secondToll.coal.Yard.Loom
	for _, p := range d.Panels {
		if k := f.Marks[p.Fold]; (k == loomNarrow || k == loomWide) && p.dist(f.anchor()) <= 30 {
			limit := f.clothStrength()
			return &emberCloth{point: p.point, Radius: d.Radius[k-1], Wide: k == loomWide, Remaining: max(0, limit-f.Marks[p.Wear]), Limit: limit, Spent: f.Marks[p.Wear] >= limit}
		}
	}
	return nil
}

func (f *fieldSession) clothHit(e *foeState, victim, amount int) int {
	d := &f.secondToll.coal.Yard.Loom
	for _, p := range d.Panels {
		k := f.Marks[p.Fold]
		if (k != loomWide && k != loomNarrow) || !slices.Contains(p.Foes, e.ID) || p.dist(f.Members[victim]) > d.Radius[k-1] {
			continue
		}
		left := f.clothStrength() - f.Marks[p.Wear]
		absorb := min(left, d.Cover[k-1], amount)
		if absorb <= 0 {
			return amount
		}
		f.questItem(p.Wear, absorb)
		f.Progress.Message = fmt.Sprintf(d.Guarded, absorb, left-absorb)
		return amount - absorb
	}
	return amount
}

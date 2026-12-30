package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	towSplice = "shelf:splice"
	towBow    = "shelf:bow"
	towStern  = "shelf:stern"
	towShop   = "shelf:dryer"
)

type shelfTowDef struct {
	Quest                                                                                                 questDef
	Capstan, Rack, Line, Plain, Splice, Need, Reading, Task, Pull, Switch, Slip, Clear, Dry, Choice, Shop string
	Posts, First                                                                                          [2]string
	Limit                                                                                                 int
	Lead                                                                                                  [2]int
	Trades                                                                                                [2]struct {
		pierGood
		Label, Line, Paid string
	}
}

func (f *fieldSession) checkShelfTow() error {
	d := &f.secondToll.shelf.Tow
	q := d.Quest
	if q.ID != "shelf_keel" || q.Level != 20 || q.XP != 0 || q.Gold != 0 || q.NPC != f.secondToll.shelf.Jobs[netShares].Quest.NPC || d.Lead[0] < 1 || d.Lead[1] <= d.Lead[0] || d.Lead[1] > 3 || d.Limit <= d.Lead[1] || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReturnNote, q.Benefit, d.First[0], d.First[1], d.Line, d.Plain, d.Splice, d.Need, d.Reading, d.Task, d.Pull, d.Switch, d.Slip, d.Clear, d.Dry, d.Choice, d.Shop}, "") {
		return fmt.Errorf("invalid tow on Net Row")
	}
	ids := []string{d.Capstan, d.Posts[0], d.Posts[1], d.Rack}
	for i, id := range ids {
		site := f.place(id)
		if !strings.HasPrefix(id, shelfPrefix) || !f.inShelf(site.point) || site.Kind != "toll" || slices.Contains(ids[:i], id) {
			return fmt.Errorf("invalid tow fixture %s", id)
		}
	}
	for _, offer := range d.Trades {
		if m := f.material(offer.ID); m.ID == "" || offer.Price <= m.Value || offer.Line == "" || offer.Label == "" || offer.Paid == "" || d.Trades[0].ID == d.Trades[1].ID {
			return fmt.Errorf("invalid drying rack order %q", offer.ID)
		}
	}
	return nil
}

func (f *fieldSession) keelReading() string {
	d := &f.secondToll.shelf.Tow
	return fmt.Sprintf(d.Reading, f.Marks[towBow], f.Marks[towStern], d.Limit, d.Lead[f.shoalIndex(towSplice)])
}

func (f *fieldSession) keelBook(book []questDef) []questDef {
	d := &f.secondToll.shelf.Tow
	q := d.Quest
	if q.ID == "" || !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	switch f.progress(q) {
	case 0:
	case 1:
		q.To = d.Posts[0]
		if f.Marks[towBow] > f.Marks[towStern] {
			q.To = d.Posts[1]
		}
		q.Objective = fmt.Sprintf(d.Task, f.place(q.To).Name, f.keelReading())
	case 2:
		q.To, q.Objective = d.Rack, d.Dry
	default:
		t := d.Trades[f.shoalIndex(towShop)]
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.ReadyLine, q.Coda, q.Benefit = t.Paid, t.Paid, fmt.Sprintf(t.Line, t.Price)
	}
	return append(book, q)
}

func (f *fieldSession) keelSpare() bool {
	cord := f.secondToll.shelf.Nets.Cord
	return f.count(cord) > f.ingredientClaims().needed(cord)
}

func (f *fieldSession) keelCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.shelf.Tow
	q := d.Quest
	if f.done(q.ID) {
		if site != d.Rack || f.Marks[towShop] == 0 {
			return false
		}
		t := d.Trades[f.shoalIndex(towShop)]
		c.Clue = fmt.Sprintf(t.Line, t.Price)
		add(fmt.Sprintf("tow:buy:%s:%d:%d", t.ID, t.Price, f.Gold), fmt.Sprintf(d.Shop, f.material(t.ID).Name, t.Price))
		return true
	}
	if f.Marks["accepted:"+q.ID] == 0 || !f.done(q.After) {
		return false
	}
	n := f.progress(q)
	switch {
	case n == 0 && site == d.Capstan:
		c.Clue = d.First[f.shoalIndex(netTrade)] + " " + fmt.Sprintf(d.Line, d.Limit, d.Lead[0], d.Lead[1])
		add("tow:plain", d.Plain)
		if f.keelSpare() {
			add("tow:splice", d.Splice)
		} else {
			c.Question = d.Need
		}
	case n == 1 && (site == d.Posts[0] || site == d.Posts[1]):
		c.Clue = f.keelReading()
		a, b := f.Marks[towBow], f.Marks[towStern]
		if site == d.Posts[1] {
			a, b = b, a
		}
		for k := 1; k <= min(d.Lead[1], d.Limit-a); k++ {
			add(fmt.Sprintf("tow:haul:%d:%d:%d", a, b, k), fmt.Sprintf(d.Pull, k))
		}
		add("leave", d.Switch)
	case n == 2 && site == d.Rack:
		c.Clue = d.Choice
		for i, t := range d.Trades {
			add(fmt.Sprintf("tow:dry:%d", i), fmt.Sprintf(t.Label, t.Price))
		}
	default:
		return false
	}
	c.Quest = q.Name
	return true
}

func (f *fieldSession) keelReply(site, verb string) {
	d := &f.secondToll.shelf.Tow
	q := d.Quest
	if !f.near(f.place(site)) || f.inBattle() {
		return
	}
	if f.done(q.ID) {
		t := d.Trades[f.shoalIndex(towShop)]
		if site == d.Rack && f.Marks[towShop] > 0 && verb == fmt.Sprintf("tow:buy:%s:%d:%d", t.ID, t.Price, f.Gold) {
			f.buyPierGood([]pierGood{t.pierGood}, strings.TrimPrefix(verb, "tow:"))
		}
		return
	}
	if f.Marks["accepted:"+q.ID] == 0 || !f.done(q.After) {
		return
	}
	n := f.progress(q)
	switch {
	case n == 0 && site == d.Capstan:
		switch verb {
		case "tow:plain":
			f.Marks[towSplice] = 1
		case "tow:splice":
			if !f.keelSpare() || !f.take(f.secondToll.shelf.Nets.Cord, 1) {
				return
			}
			f.Marks[towSplice] = 2
		default:
			return
		}
		f.Marks[[2]string{towBow, towStern}[f.shoalIndex(netTrade)]] = 1
		f.Progress.Message = f.keelReading()
	case n == 1 && (site == d.Posts[0] || site == d.Posts[1]):
		a, b := towBow, towStern
		if site == d.Posts[1] {
			a, b = b, a
		}
		for k := 1; k <= min(d.Lead[1], d.Limit-f.Marks[a]); k++ {
			if verb != fmt.Sprintf("tow:haul:%d:%d:%d", f.Marks[a], f.Marks[b], k) {
				continue
			}
			f.dirty = true
			if f.Marks[a]+k > f.Marks[b]+d.Lead[f.shoalIndex(towSplice)] {
				f.Marks[a] = max(0, f.Marks[a]-1)
				f.Marks[b] = max(0, f.Marks[b]-1)
				f.Progress.Message = d.Slip
				return
			}
			f.Marks[a] += k
			if f.Marks[a] == d.Limit && f.Marks[b] == d.Limit {
				f.questItem(q.Event, 1)
				f.Progress.Message = d.Clear
			} else {
				f.Progress.Message = f.keelReading()
			}
			return
		}
		return
	case n == 2 && site == d.Rack:
		if verb != "tow:dry:0" && verb != "tow:dry:1" {
			return
		}
		f.Marks[towShop] = 1
		if verb == "tow:dry:1" {
			f.Marks[towShop] = 2
		}
		f.Progress.Message = q.ReturnNote
	default:
		return
	}
	f.questItem(q.Event, 1)
}

type shelfTowView struct {
	Bow   int `json:"bow"`
	Stern int `json:"stern"`
	Limit int `json:"limit"`
}

func (f *fieldSession) shelfTowState() *shelfTowView {
	d := &f.secondToll.shelf.Tow
	if d.Quest.ID == "" || f.Marks["accepted:"+d.Quest.ID] == 0 && !f.done(d.Quest.ID) {
		return nil
	}
	return &shelfTowView{Bow: f.Marks[towBow], Stern: f.Marks[towStern], Limit: d.Limit}
}

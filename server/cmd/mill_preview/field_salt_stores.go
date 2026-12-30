package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	storeQuest    = "salt_stores"
	storePick     = "stores:share"
	storeLast     = "stores:last"
	storeRevision = "stores:revision"
	storeTaken    = "picked:" + storeQuest
)

type shoreLoad struct {
	Site   string
	Water  bool
	Weight int
}
type shoreOrder struct {
	Site, Task, Need, Return, Deliver string
	Flour, Water                      int
}
type saltStores struct {
	Relay                                                                               lanternRelay
	Rescue                                                                              lanternRescue
	Quest                                                                               questDef
	Guard, Cart, Locker                                                                 string
	Runs                                                                                []shoreOrder
	Lots                                                                                []shoreLoad
	Hands, Unload                                                                       []string
	Shares                                                                              []struct{ Item, Choose, Take, Finish string }
	Inspect, Instructions, Request, Status, Track, Loading, Rule, Undo, Wrong, Mismatch string
	Danger, Safe, Loaded, Fetch, Give, Choose, Line, Bulk, Empty, Leave                 string
}
type slingLoad struct {
	Weight       [2]int
	Both         [2][2]bool
	Flour, Water int
}

func (f *fieldSession) initSaltStores(dir string) error {
	var data struct{ Stores saltStores }
	if err := f.loadLocalJobs(dir, "salt_stores", "saltstores", &data); err != nil {
		return err
	}
	d := &data.Stores
	q := &d.Quest
	if q.ID != storeQuest || q.Level != 13 || q.Gold <= 0 || q.XP <= 0 || q.NPC != f.secondToll.house.Jobs[0].Quest.NPC || !strings.HasPrefix(d.Guard, "hook_") || len(d.Runs) != 2 || len(d.Lots) != 6 || len(d.Hands) != 2 || len(d.Unload) != 2 || len(d.Shares) != 2 || slices.Contains([]string{q.Name, q.Description, q.ReturnNote, q.Benefit, d.Inspect, d.Instructions, d.Request, d.Status, d.Track, d.Loading, d.Rule, d.Undo, d.Wrong, d.Mismatch, d.Danger, d.Safe, d.Loaded, d.Fetch, d.Give, d.Choose, d.Line, d.Bulk, d.Empty, d.Leave}, "") {
		return fmt.Errorf("incomplete ferry stores")
	}
	q.After, q.Event, q.Goal = houseRoute, "lanternhook:"+storeQuest, 4
	q.To, q.Objective = d.Runs[0].Site, d.Runs[0].Task
	if err := d.Rescue.init(*q); err != nil {
		return err
	}
	if err := d.Relay.init(d.Rescue.Quest); err != nil {
		return err
	}
	f.secondToll.house.stores = *d
	return nil
}
func (f *fieldSession) checkSaltStores() error {
	h := &f.secondToll.house
	d := &h.stores
	for i, r := range d.Runs {
		s := d.Shares[i]
		if r.Site != housePrefix+h.Lanes[1-i] || r.Flour != 5+2*i || r.Water != 12-r.Flour || s.Item != [2]string{"ration", "water"}[i] || slices.Contains([]string{r.Task, r.Need, r.Return, r.Deliver, s.Choose, s.Take, s.Finish, d.Hands[i], d.Unload[i]}, "") {
			return fmt.Errorf("invalid landing order %d", i)
		}
	}
	sites := []string{d.Cart, d.Locker}
	for i, lot := range d.Lots {
		if lot.Weight != 2+i%3 || lot.Water != (i >= 3) {
			return fmt.Errorf("invalid lot %s", lot.Site)
		}
		sites = append(sites, lot.Site)
	}
	for i, id := range sites {
		if !strings.HasPrefix(id, housePrefix) || slices.Contains(sites[:i], id) || f.place(id).Kind != "toll" {
			return fmt.Errorf("invalid salvage site %q", id)
		}
	}
	for _, p := range f.world.Patrols {
		if p.ID == d.Guard && p.Level == d.Quest.Level && p.dist(f.place(d.Cart).point) < 5 {
			return nil
		}
	}
	return fmt.Errorf("unprotected ferry stores")
}
func (d *saltStores) order(f *fieldSession) shoreOrder {
	return d.Runs[min(2, max(1, f.Marks[houseShift]))-1]
}
func (l shoreLoad) category() int {
	if l.Water {
		return 1
	}
	return 0
}
func (l shoreLoad) key() string { return "stores:" + l.Site }
func (d *saltStores) load(f *fieldSession) slingLoad {
	var b slingLoad
	for _, l := range d.Lots {
		side := f.Marks[l.key()] - 1
		if side < 0 || side > 1 {
			continue
		}
		b.Both[side][l.category()] = true
		b.Weight[side] += l.Weight
		if l.Water {
			b.Water += l.Weight
		} else {
			b.Flour += l.Weight
		}
	}
	return b
}
func (b slingLoad) fits(side int, lot shoreLoad) bool {
	return (b.Weight[side] == 0 || b.Weight[side]+lot.Weight == 6) && !b.Both[side][lot.category()]
}
func (d *saltStores) guide(f *fieldSession, b slingLoad) string {
	for _, lot := range d.Lots {
		if f.Marks[lot.key()] == 0 && (b.fits(0, lot) || b.fits(1, lot)) {
			return lot.Site
		}
	}
	for _, lot := range d.Lots {
		if f.Marks[lot.key()] > 0 {
			return lot.Site
		}
	}
	return d.Cart
}

func (b slingLoad) summary(pattern string, r shoreOrder) string {
	return fmt.Sprintf(pattern, b.Weight[0], b.Weight[1], b.Flour, r.Flour, b.Water, r.Water)
}
func (b slingLoad) balanced() bool { return b.Weight == [2]int{6, 6} }
func (d *saltStores) book(f *fieldSession) questDef {
	q := d.Quest
	r := d.order(f)
	switch f.progress(q) {
	case 0:
		q.To, q.Objective = r.Site, r.Task
	case 1:
		b := d.load(f)
		q.To = d.guide(f, b)
		q.Objective = b.summary(d.Track, r) + " · " + d.Loading
		if b.balanced() {
			q.Objective = b.summary(d.Track, r) + " · " + d.Undo
		}
	case 2:
		q.To, q.Objective = r.Site, r.Deliver
	case 3:
		q.To, q.Objective = d.Locker, d.Choose
	default:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if k := f.Marks[storePick]; k > 0 && k <= len(d.Shares) {
			s := d.Shares[k-1]
			q.ReadyLine, q.Coda, q.Benefit = s.Finish, s.Finish, s.Choose
		}
	}
	return q
}
func (f *fieldSession) storeBook(book []questDef) []questDef {
	d := &f.secondToll.house.stores
	if !f.done(houseRoute) || f.activeLevel() < d.Quest.Level && !f.done(storeQuest) && f.Marks["accepted:"+storeQuest] == 0 {
		return book
	}
	book = append(book, d.book(f))
	if f.done(storeQuest) {
		book = append(book, d.skiffBook(f))
		if f.done(skiffQuest) {
			book = append(book, f.relayBook())
		}
	}
	return book
}
func (f *fieldSession) storeCard(site fieldSite, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.house.stores
	if !f.done(houseRoute) {
		return false
	}
	offer := func(verb, label string) { add(fmt.Sprintf("stores:%d:%s", f.Marks[storeRevision], verb), label) }
	if f.done(storeQuest) {
		k := f.Marks[storePick]
		if site.ID != d.Locker || k < 1 || k > len(d.Shares) {
			return false
		}
		s := d.Shares[k-1]
		c.Quest, c.Question, c.Clue = site.Name, s.Choose, f.packetProvisions(site, d.Bulk)
		if f.Marks[storeTaken] < f.provisionDay() {
			offer("take", s.Take)
		} else {
			c.Question = d.Empty
		}
		offer("leave", d.Leave)
		return true
	}
	if f.Marks["accepted:"+storeQuest] == 0 {
		return false
	}
	r := d.order(f)
	n := f.progress(d.Quest)
	c.Quest = d.Quest.Name
	switch {
	case n == 0 && site.ID == r.Site:
		c.Question, c.Clue = fmt.Sprintf(d.Request, r.Flour, r.Water), r.Need+" "+d.Instructions
		offer("order", d.Inspect)
	case n == 1 && site.ID == d.Cart:
		c.Question = site.Name
		if f.Marks["cleared:"+d.Guard] == 0 {
			c.Clue = d.Danger
			offer("leave", d.Safe)
		} else {
			c.Clue = d.Loaded
			offer("cart", d.Fetch)
		}
	case n == 1:
		i := slices.IndexFunc(d.Lots, func(l shoreLoad) bool { return l.Site == site.ID })
		if i < 0 {
			return false
		}
		lot := d.Lots[i]
		b := d.load(f)
		c.Question, c.Clue = b.summary(d.Status, r), d.Rule
		if b.balanced() {
			c.Clue = d.Mismatch + " " + c.Clue
		}
		if hand := f.Marks[lot.key()]; hand == 1 || hand == 2 {
			offer("remove", d.Unload[hand-1])
		} else {
			for side, text := range d.Hands {
				offer(fmt.Sprint(side), text)
			}
		}
		if f.Marks[storeLast] > 0 {
			offer("undo", d.Undo)
		}
	case n == 2 && site.ID == r.Site:
		c.Question, c.Clue = r.Deliver, r.Return
		offer("deliver", d.Give)
	case n == 3 && site.ID == d.Locker:
		c.Question, c.Clue = d.Choose, d.Line+" "+d.Bulk
		for i, s := range d.Shares {
			offer(fmt.Sprint(i), s.Choose)
		}
	default:
		return false
	}
	return true
}

func (f *fieldSession) storeReply(site, verb string) {
	d := &f.secondToll.house.stores
	f.detourHost = ""
	f.questItem(storeRevision, 1)
	action := verb[strings.LastIndexByte(verb, ':')+1:]
	switch action {
	case "leave":
		return
	case "take":
		s := d.Shares[f.Marks[storePick]-1]
		f.give(s.Item, 1)
		f.Marks[storeTaken] = f.provisionDay()
		f.Progress.Message = s.Take
		return
	}
	n := f.progress(d.Quest)
	if n == 1 && site != d.Cart {
		i := slices.IndexFunc(d.Lots, func(l shoreLoad) bool { return l.Site == site })
		if action == "undo" {
			i = f.Marks[storeLast] - 1
		}
		if i < 0 || i >= len(d.Lots) {
			return
		}
		lot := d.Lots[i]
		if action == "remove" || action == "undo" {
			delete(f.Marks, lot.key())
			if f.Marks[storeLast] == i+1 {
				delete(f.Marks, storeLast)
			}
		} else {
			hand := 0
			if action == "1" {
				hand = 1
			}
			b := d.load(f)
			if !b.fits(hand, lot) {
				f.Progress.Message = d.Wrong
				return
			}
			f.Marks[lot.key()] = hand + 1
			f.Marks[storeLast] = i + 1
		}
		b, r := d.load(f), d.order(f)
		if !b.balanced() || b.Water != r.Water || b.Flour != r.Flour {
			f.Progress.Message = b.summary(d.Status, r)
			if b.balanced() {
				f.Progress.Message = d.Mismatch
			}
			return
		}
	} else if n == 3 {
		f.Marks[storePick] = 1
		if action == "1" {
			f.Marks[storePick] = 2
		}
	}
	f.questItem(d.Quest.Event, 1)
	f.Progress.Message = d.book(f).Objective
}

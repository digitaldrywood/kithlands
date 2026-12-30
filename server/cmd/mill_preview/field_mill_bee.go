package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	beeTide = "bee_tide"
	beeDock = "toll_crates"
	beeRun  = "bee:run"
	beeDeck = "bee:deck"
	beePaid = "bee:sailed"
)

type beeFreight struct {
	Name, Load, Return, Terms, Change, Need                  string
	Balance, Ropes, Iron, Ballast, Send, Brace               string
	Restart, Ready, Rules, Unsafe, Buy, Receipt, Poor, Purse string
	Islands, Orchard                                         []beeConsignment
	Runs                                                     []beeManifest
	Stock                                                    []struct {
		Item  string
		Price int
	}
	open bool
}

type beeConsignment struct {
	Cargo, Ask, Result string
	ShortFill          bool
}
type beeManifest struct {
	Order, Benefit string
	Weights        []int
	Port, Limit    int
}

func (f *fieldSession) checkBeeFreight() error {
	d := &f.secondToll.mint.Bee
	if len(d.Stock) != 2 || len(d.Runs) != 3 || len(d.Islands) != 2 || len(d.Orchard) != 2 || f.material(d.Iron).ID == "" || slices.Contains([]string{d.Balance, d.Ropes, d.Name, d.Load, d.Return, d.Terms, d.Change, d.Need, d.Ballast, d.Send, d.Brace, d.Restart, d.Ready, d.Rules, d.Unsafe, d.Buy, d.Receipt, d.Poor, d.Purse}, "") {
		return fmt.Errorf("missing Bee cargo")
	}
	for _, side := range [][]beeConsignment{d.Islands, d.Orchard} {
		for _, order := range side {
			if order.Cargo == "" || order.Ask == "" || order.Result == "" {
				return fmt.Errorf("missing Bee destination")
			}
		}
	}
	for _, offer := range d.Stock {
		item := f.material(offer.Item)
		highest := item.Value
		for merchant := range f.economy.Exchange.Markets {
			highest = max(highest, f.localBid(item, merchant))
		}
		if item.Use != "Eat" || offer.Price <= highest {
			return fmt.Errorf("bad Bee supply %s", offer.Item)
		}
	}
	for _, r := range d.Runs {
		if len(r.Weights) != 3 || r.Order == "" || r.Benefit == "" || r.Port < 1 || r.Limit < r.Port || slices.Min(r.Weights) < 1 {
			return fmt.Errorf("bad Bee manifest")
		}
		solved := false
		for _, order := range []int{123, 132, 213, 231, 312, 321} {
			if _, _, ok := r.trim(order); ok {
				solved = true
			}
		}
		if !solved {
			return fmt.Errorf("impossible Bee manifest %s", r.Order)
		}
	}
	return nil
}

func (r beeManifest) trim(deck int) (int, int, bool) {
	port, starboard := r.Port, 0
	if deck == 0 {
		return port, starboard, true
	}
	var used [3]bool
	for _, step := range fmt.Sprint(deck) {
		i := int(step - '1')
		if i < 0 || i >= len(r.Weights) || used[i] {
			return 0, 0, false
		}
		used[i] = true
		if port > starboard {
			starboard += r.Weights[i]
		} else {
			port += r.Weights[i]
		}
		if port-starboard > r.Limit || starboard-port > r.Limit {
			return port, starboard, false
		}
	}
	return port, starboard, deck < 100 || port == starboard
}

func (f *fieldSession) beeAvailable() bool {
	return len(f.rules.Levels) >= 19 && f.activeLevel() >= 20 && f.done("coal_roof") && f.done("shoal_light") && ferryChoice(f.Marks[shoalFirst]) != 0 && ferryChoice(f.Marks[choirRoof]) != 0
}

func (f *fieldSession) beeActive() bool {
	return f.Marks[beeRun] >= 1 && f.Marks[beeRun] <= 3 && f.Marks[beePaid] == 0 && f.beeAvailable()
}

func (f *fieldSession) beeReady() bool {
	deck, run := f.Marks[beeDeck], f.Marks[beeRun]
	if deck < 100 || run < 1 || run > 3 {
		return false
	}
	_, _, ok := f.beeManifest().trim(deck)
	return ok
}

func (f *fieldSession) beeSharedDock() bool {
	q, i := f.tollCurrent()
	if q == nil {
		return false
	}
	target, _, _ := f.tollStep(q, i)
	return target == beeDock
}

func (f *fieldSession) beeTideJournal(v *fieldFrame) {
	if !f.beeActive() {
		return
	}
	d := &f.secondToll.mint.Bee
	q := journalEntry{ID: beeTide, Level: 20, Name: d.Name, Region: f.almanac.Places["vale"].Name, Icon: "quest", Description: d.Terms, Reward: d.Runs[f.Marks[beeRun]-1].Benefit, Ready: f.beeReady(), Action: "use:" + beeDock, Objective: d.Load}
	if q.Ready {
		q.Action, q.Objective, q.TurnIn = "use:toll_crew", d.Return, f.place("toll_crew").Name
	}
	q.Label = q.Objective
	v.Quests = append(v.Quests, q)
}

func (f *fieldSession) beeOrders() [2]beeConsignment {
	d := &f.secondToll.mint.Bee
	return [2]beeConsignment{d.Islands[f.shoalIndex(shoalFirst)], d.Orchard[f.shoalIndex(choirRoof)]}
}

func (f *fieldSession) beeManifest() beeManifest {
	run := f.Marks[beeRun]
	r := f.secondToll.mint.Bee.Runs[run-1]
	r.Weights = slices.Clone(r.Weights)
	for i, load := range f.beeOrders() {
		if run&(1<<i) != 0 && load.ShortFill {
			r.Weights[2], r.Weights[i] = r.Weights[i], r.Weights[2]
		}
	}
	return r
}

func (f *fieldSession) beeIron() bool {
	id := f.secondToll.mint.Bee.Iron
	return f.count(id) > f.ingredientClaims().needed(id)
}

func (f *fieldSession) beeNewsCard(c *councilCard) *councilCard {
	d := &f.secondToll.mint.Bee
	add := func(id, text string) {
		c.Replies = append(c.Replies, answer{ID: "toll:toll_crew:bee:" + id, Label: text})
	}
	if !d.open {
		add("open", d.Name)
		return c
	}
	back := c.Replies[0]
	c.Replies = nil
	c.Quest, c.Clue = d.Name, ""
	loads := f.beeOrders()
	switch {
	case f.Marks[beePaid] > 0:
		c.Question = fmt.Sprintf(d.Purse, f.Gold)
		for i, s := range d.Stock {
			if f.Marks[beePaid]&(1<<i) == 0 {
				continue
			}
			c.Clue += loads[i].Result + " "
			add(fmt.Sprintf("buy:%d:%d", i, f.Gold), fmt.Sprintf(d.Buy, f.material(s.Item).Name, s.Price, f.count(s.Item)))
		}
	case f.beeActive():
		k := f.Marks[beeRun]
		c.Clue = d.Load
		if f.beeReady() {
			c.Clue = d.Ready
			if k < 3 {
				add("send", d.Send)
			} else if f.beeIron() {
				add("send", d.Brace)
			} else {
				c.Clue += " " + d.Need
			}
		}
		c.Question = d.Runs[k-1].Benefit
		add("change", d.Change)
	default:
		c.Clue = loads[0].Ask + " " + loads[1].Ask + " " + d.Terms
		for i, r := range d.Runs {
			if i == 2 && !f.beeIron() {
				c.Clue += " " + d.Need
				break
			}
			add(fmt.Sprintf("run:%d", i+1), r.Order)
		}
	}
	c.Replies = append(c.Replies, back)
	return c
}

func (f *fieldSession) beeDockCard(c *councilCard) *councilCard {
	d := &f.secondToll.mint.Bee
	add := func(id, text string) {
		c.Replies = append(c.Replies, answer{ID: "toll:" + beeDock + ":bee:" + id, Label: text})
	}
	if !d.open && f.beeSharedDock() {
		add("open", d.Name)
		return c
	}
	c = &councilCard{Name: c.Name, HeroID: c.HeroID, Quest: d.Name}
	r := f.beeManifest()
	loads := f.beeOrders()
	cargo := [3]string{loads[0].Cargo, loads[1].Cargo, d.Ballast}
	if f.Marks[beeRun] != 3 {
		cargo[2-f.Marks[beeRun]] = d.Ropes
	}
	deck := f.Marks[beeDeck]
	a, b, _ := r.trim(deck)
	c.Clue = fmt.Sprintf(d.Rules, r.Limit)
	c.Question = fmt.Sprintf(d.Balance, a, b)
	for i, item := range cargo {
		if !strings.Contains(fmt.Sprint(deck), fmt.Sprint(i+1)) {
			add(fmt.Sprintf("load:%d:%d", deck, i+1), fmt.Sprintf("%s · %d", item, r.Weights[i]))
		}
	}
	if deck != 0 {
		add("reset", d.Restart)
	}
	return c
}

func (f *fieldSession) beeReply(verb string) {
	d := &f.secondToll.mint.Bee
	switch verb {
	case "bee:open":
		d.open = true
	case "bee:run:1", "bee:run:2", "bee:run:3":
		f.Marks[beeRun] = int(verb[len(verb)-1] - '0')
		delete(f.Marks, beeDeck)
		f.dirty = true
		f.Progress.Message = d.Load
	case "bee:change":
		if f.Pinned == beeTide {
			f.Pinned = ""
		}
		delete(f.Marks, beeRun)
		delete(f.Marks, beeDeck)
		f.dirty = true
	case "bee:reset":
		delete(f.Marks, beeDeck)
		f.dirty = true
	case "bee:send":
		run := f.Marks[beeRun]
		if run == 3 && (!f.beeIron() || !f.take(d.Iron, 1)) {
			return
		}
		f.questItem(beePaid, run)
		if f.Pinned == beeTide {
			f.Pinned = ""
		}
	default:
		if strings.HasPrefix(verb, "bee:load:") {
			r := f.beeManifest()
			next := 10*f.Marks[beeDeck] + int(verb[len(verb)-1]-'0')
			if _, _, ok := r.trim(next); !ok {
				delete(f.Marks, beeDeck)
				f.Progress.Message = d.Unsafe
			} else {
				f.Marks[beeDeck] = next
				if f.beeReady() {
					f.detourHost = ""
					f.Progress.Message = d.Return
				}
			}
			f.dirty = true
			return
		}
		for i, s := range d.Stock {
			if verb != fmt.Sprintf("bee:buy:%d:%d", i, f.Gold) {
				continue
			}
			if f.Gold < s.Price {
				f.Progress.Message = d.Poor
				return
			}
			f.Gold -= s.Price
			f.give(s.Item, 1)
			f.Progress.Message = fmt.Sprintf(d.Receipt, f.material(s.Item).Name)
		}
	}
}

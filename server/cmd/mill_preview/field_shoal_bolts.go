package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	boltPrefix   = shoalPrefix + "bolt_"
	boltChoice   = "bolts:order"
	boltRevision = "bolts:revision"
	boltRetry    = "bolts:short"
	boltTie      = "bolts:tie"
	boltPicking  = "bolts:picking"
	boltFinish   = "bolts:finish"
)

type sailOrder struct {
	Site, Item, Provision, Task, Scene, Ending string
	Tie, Strips, Width, Price, Cost            int
}

type shoalBolts struct {
	Finish struct {
		Item, Alternative, Offer, Save, Receipt string
		Price                                   int
	}

	Quest                        questDef
	Board, Practice, Lead, Terms string
	Choose, Clue, Plan, Layout   string
	Cut, Retry, Undo, Bind, Help string
	Pack, Received, Sale, Sold   string
	Runs                         []int
	Orders                       []sailOrder
	wrap                         fieldRecipe
	Salvage                      struct {
		Trade, Item, Offer, Ask, Hint, Retry, Pull, Back, Receipt string
		Count                                                     int
	}
}

func (f *fieldSession) initShoalBolts(dir string) error {
	if len(f.rules.Levels) < 17 {
		return nil
	}
	var data struct{ Bolts shoalBolts }
	if err := f.loadLocalJobs(dir, "shoal_bolts", "shoalbolts", &data); err != nil {
		return err
	}
	d := &data.Bolts
	d.Quest.Goal, d.Quest.Event = 3, "tidal:"+d.Quest.ID
	f.secondToll.shoals.bolts = d
	return nil
}

func (d *shoalBolts) cut(b sailOrder, tie int) (strips, spare int) {
	spans := 0
	for i, run := range d.Runs {
		if tie == i {
			run -= b.Tie
		}
		strips += run / b.Width
		if left := run % b.Width; left != 0 {
			spans += left
			spare = i
		}
	}
	if spans != 1 {
		spare = -1
	}
	return strips, spare
}

func (f *fieldSession) checkShoalBolts() error {
	d := f.secondToll.shoals.bolts
	if d == nil {
		return nil
	}
	q := d.Quest
	if q.ID != "shoal_bolts" || f.place(d.Board).BenchAfter != q.ID || q.After != "shoal_tow" || q.Level != 17 || q.XP != 0 || q.Gold != 0 || f.place(q.NPC).Kind != "npc" || f.shoalIsland(f.place(q.NPC).point) != 3 || len(d.Runs) != 3 || slices.Min(d.Runs) < 1 || len(d.Orders) != 2 {
		return fmt.Errorf("invalid linen order")
	}
	off := d.Salvage
	if !f.knownTrade(off.Trade) || off.Item == "" || off.Count <= 0 || f.material(off.Item).ID == "" {
		return fmt.Errorf("invalid loft salvage")
	}
	lot := d.Finish
	nettle := f.material(lot.Item)
	if nettle.ID == "" || lot.Price <= nettle.Value || !slices.ContainsFunc(f.economy.Recipes, func(r fieldRecipe) bool {
		return r.ID == lot.Alternative && r.Needs[off.Item] == 2 && r.Profession == off.Trade
	}) {
		return fmt.Errorf("invalid sail loft finishing lot")
	}
	for merchant := range f.economy.Exchange.Markets {
		if lot.Price <= f.localBid(nettle, merchant) {
			return fmt.Errorf("loft resale at %s", merchant)
		}
	}
	text := []string{
		lot.Offer, lot.Save, lot.Receipt,
		off.Offer, off.Ask, off.Hint, off.Retry, off.Pull, off.Back, off.Receipt,
		q.Name, q.Description, q.Objective, q.ReadyLine, q.ReturnNote, q.Benefit,
		d.Lead, d.Terms, d.Choose, d.Clue, d.Plan, d.Layout, d.Cut, d.Retry, d.Undo,
		d.Bind, d.Help, d.Pack, d.Received, d.Sale, d.Sold,
	}
	if slices.Contains(text, "") {
		return fmt.Errorf("missing linen instructions")
	}
	for _, r := range f.economy.Recipes {
		if r.ID == d.Practice && r.Profession == "First Aid" {
			d.wrap = r
			break
		}
	}
	if d.wrap.ID == "" {
		return fmt.Errorf("missing First Aid practice")
	}
	sites := []string{d.Board}
	for _, b := range d.Orders {
		if b.Width <= 0 || b.Tie <= 0 || b.Strips <= 0 || b.Tie > slices.Min(d.Runs) || slices.Contains([]string{b.Task, b.Scene, b.Ending}, "") || f.bandageRequirement(b.Item) == 0 || !slices.Contains([]string{"Eat", "Drink"}, f.material(b.Provision).Use) {
			return fmt.Errorf("invalid linen pattern at %s", b.Site)
		}
		for item, price := range map[string]int{b.Item: b.Price, b.Provision: b.Cost} {
			g := f.material(item)
			if g.ID == "" || price <= g.Value {
				return fmt.Errorf("invalid linen price for %s", item)
			}
			for merchant := range f.economy.Exchange.Markets {
				if price <= f.localBid(g, merchant) {
					return fmt.Errorf("linen resale at %s", merchant)
				}
			}
		}
		solutions := 0
		for i := range d.Runs {
			if strips, spare := d.cut(b, i); strips >= b.Strips {
				if spare < 0 {
					return fmt.Errorf("expected one spare span at %s", b.Site)
				}
				solutions++
			}
		}
		if solutions == 0 || solutions == len(d.Runs) {
			return fmt.Errorf("unbalanced cut at %s", b.Site)
		}
		sites = append(sites, b.Site)
	}
	for i, id := range sites {
		s := f.place(id)
		if !strings.HasPrefix(id, boltPrefix) || slices.Contains(sites[:i], id) || s.Kind != "toll" || f.shoalIsland(s.point) != 3 {
			return fmt.Errorf("invalid bolt site %s", id)
		}
	}
	return nil
}

func (f *fieldSession) canUnpick(d *shoalBolts) bool {
	tie := f.Marks[boltTie]
	return f.Studies != nil && tie > 0 && tie <= len(d.Runs) && f.hasProfession(d.Salvage.Trade)
}

func (f *fieldSession) atSailOutfitter() bool {
	d := f.secondToll.shoals.bolts
	return d != nil && f.done(d.Quest.ID) && f.near(f.place(d.Orders[f.shoalIndex(boltChoice)].Site))
}

func (f *fieldSession) boltBook(book []questDef) []questDef {
	d := f.secondToll.shoals.bolts
	if d == nil || !f.done(d.Quest.After) {
		return book
	}
	q := d.Quest
	if f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	b := d.Orders[f.shoalIndex(boltChoice)]
	switch n := f.progress(q); {
	case f.done(q.ID) || n >= q.Goal:
		q.Coda = b.Ending
		q.ReadyLine += " " + b.Ending
		q.To, q.Objective = q.NPC, q.ReturnNote
	case n == 2:
		q.To, q.Objective = b.Site, b.Task
	default:
		q.To = d.Board
		if n == 1 {
			q.Objective = fmt.Sprintf(d.Layout, b.Tie, b.Strips, b.Width)
		}
	}
	return append(book, q)
}

func (f *fieldSession) loftPatterns(d *shoalBolts) string {
	lot, off := d.Finish, d.Salvage
	if f.Marks[boltFinish] != 0 || f.Studies == nil || f.count(off.Item) < 1 || !f.hasProfession(off.Trade) {
		return ""
	}
	rank := f.tradeLevel(off.Trade)
	var cloaks []string
	var keep string
	for _, r := range f.economy.Recipes {
		g := r.fittedOutput
		if g == nil || r.Profession != off.Trade || r.Station != "craft" || r.Level > rank || !f.knowsPattern(r) {
			continue
		}
		id := f.wearer(*g)
		if id == "" {
			continue
		}
		h := f.hero(id)
		if r.ID == lot.Alternative && f.proficiency(h, *g) == "" && f.stocked(r) {
			keep = fmt.Sprintf(lot.Save, g.Name)
		}
		if g.Slot == "cloak" && r.Needs[lot.Item] == 1 && r.Needs[off.Item] == 1 && len(r.Needs) == 2 && f.classPiece(h, g.Slot).ID == g.ID {
			cloaks = append(cloaks, g.Name+" ("+h.Name+")")
		}
	}
	if len(cloaks) == 0 {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf(lot.Offer, strings.Join(cloaks, " / "), f.count(off.Item)) + " " + keep)
}

func (f *fieldSession) boltCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := f.secondToll.shoals.bolts
	if d == nil {
		return nil
	}
	q := d.Quest
	n := f.progress(q)
	b := d.Orders[f.shoalIndex(boltChoice)]
	c.Quest = q.Name
	terms := fmt.Sprintf(d.Terms, f.material(b.Item).Name, f.bandageRequirement(b.Item), f.material(b.Provision).Name)
	offer := func(action, label string) { add(fmt.Sprintf("bolt:%d:%s", f.Marks[boltRevision], action), label) }
	switch {
	case f.done(q.ID) && site.ID == b.Site:
		c.Question, c.Clue = b.Ending, terms
		sell := func(id string, price int) {
			offer("buy:"+id, fmt.Sprintf(d.Sale, f.material(id).Name, price, f.count(id)))
		}
		sell(b.Item, b.Price)
		sell(b.Provision, b.Cost)
		if note := f.loftPatterns(d); note != "" {
			c.Question = note
			offer("finish:"+f.Lineup[f.Leader], fmt.Sprintf(d.Sale, f.material(d.Finish.Item).Name, d.Finish.Price, f.count(d.Finish.Item)))
		}
	case f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0:
		return nil
	case n == 0 && site.ID == d.Board:
		c.Question, c.Clue = d.Choose, fmt.Sprintf(d.Clue, f.secondarySkill(d.wrap.Profession))
		for i, o := range d.Orders {
			offer(fmt.Sprintf("plan:%d", i), fmt.Sprintf(d.Plan, f.material(o.Item).Name, f.bandageRequirement(o.Item), f.material(o.Provision).Name))
		}
	case n == 1 && site.ID == d.Board:
		c.Question, c.Clue = fmt.Sprintf(d.Layout, b.Tie, b.Strips, b.Width), terms
		if short := f.Marks[boltRetry]; short > 0 {
			c.Clue = fmt.Sprintf(d.Retry, short-1)
		}
		for i, run := range d.Runs {
			offer(fmt.Sprintf("cut:%d", i), fmt.Sprintf(d.Cut, i+1, run))
		}
		offer("undo", d.Undo)
	case n == 2 && site.ID == b.Site:
		off := d.Salvage
		if f.canUnpick(d) && f.Marks[boltPicking] > 0 {
			c.Question = fmt.Sprintf(off.Ask, b.Tie, f.Marks[boltTie], b.Width)
			c.Clue = off.Hint
			if f.Marks[boltPicking] > 1 {
				c.Clue = off.Retry
			}
			for i, run := range d.Runs {
				offer(fmt.Sprintf("pull:%s:%d", f.Lineup[f.Leader], i), fmt.Sprintf(off.Pull, i+1, run))
			}
			offer("keep", off.Back)
			break
		}
		c.Question = fmt.Sprintf(d.Pack, site.Name, f.material(b.Item).Name, f.material(b.Provision).Name)
		c.Clue = b.Scene + " " + terms
		if f.Studies != nil && f.secondarySkill(d.wrap.Profession) > 0 {
			r := d.wrap
			f.describeDifficulty(&r)
			offer("bind:"+f.Lineup[f.Leader], fmt.Sprintf(d.Bind, r.SkillHint))
		}
		offer("help", d.Help)
		if f.canUnpick(d) {
			offer("unpick:"+f.Lineup[f.Leader], fmt.Sprintf(off.Offer, off.Trade, off.Count, f.material(off.Item).Name))
		}
	default:
		return nil
	}
	return c
}

func (f *fieldSession) boltReply(site, verb string) {
	d := f.secondToll.shoals.bolts
	action, ok := strings.CutPrefix(verb, fmt.Sprintf("bolt:%d:", f.Marks[boltRevision]))
	if !ok || d == nil {
		return
	}
	q := d.Quest
	b := d.Orders[f.shoalIndex(boltChoice)]
	f.questItem(boltRevision, 1)
	if f.done(q.ID) {
		if site != b.Site {
			return
		}
		if action == "finish:"+f.Lineup[f.Leader] && f.loftPatterns(d) != "" {
			lot := d.Finish
			if f.Gold < lot.Price {
				f.Progress.Message = f.secondToll.pier.Empty
				return
			}
			f.Gold -= lot.Price
			f.questItem(boltFinish, 1)
			f.give(lot.Item, 1)
			f.Progress.Message = fmt.Sprintf(lot.Receipt, f.material(lot.Item).Name, lot.Price)
			f.chestReceipt(f.place(site), f.Progress.Message)
			return
		}
		id, price := b.Item, b.Price
		if action == "buy:"+b.Provision {
			id, price = b.Provision, b.Cost
		}
		if action != "buy:"+id {
			return
		}
		if f.Gold < price {
			f.Progress.Message = f.secondToll.pier.Empty
			return
		}
		f.Gold -= price
		f.give(id, 1)
		f.Progress.Message = fmt.Sprintf(d.Sold, f.material(id).Name, price)
		return
	}
	if f.Marks["accepted:"+q.ID] == 0 {
		return
	}
	switch n := f.progress(q); {
	case n == 0 && site == d.Board:
		if action != "plan:0" && action != "plan:1" {
			return
		}
		f.Marks[boltChoice] = 1
		if action == "plan:1" {
			f.Marks[boltChoice] = 2
		}
		f.detourHost = site
	case n == 1 && site == d.Board:
		delete(f.Marks, boltRetry)
		if action == "undo" {
			delete(f.Marks, boltChoice)
			f.questItem(q.Event, -1)
			f.detourHost = site
			return
		}
		index := slices.Index([]string{"cut:0", "cut:1", "cut:2"}, action)
		if index < 0 {
			return
		}
		if count, _ := d.cut(b, index); count < b.Strips {
			f.Marks[boltRetry] = count + 1
			f.detourHost = site
			f.Progress.Message = fmt.Sprintf(d.Retry, count)
			return
		}
		f.Marks[boltTie] = index + 1
		f.Progress.Message = b.Task
	case n == 2 && site == b.Site:
		if f.canUnpick(d) && (f.Marks[boltPicking] > 0 || action == "unpick:"+f.Lineup[f.Leader]) {
			_, spare := d.cut(b, f.Marks[boltTie]-1)
			switch {
			case action == "keep":
				delete(f.Marks, boltPicking)
				f.detourHost = site
				return
			case f.Marks[boltPicking] == 0:
				f.Marks[boltPicking] = 1
				f.detourHost = site
				return
			case action != fmt.Sprintf("pull:%s:%d", f.Lineup[f.Leader], spare):
				f.Marks[boltPicking] = 2
				f.detourHost = site
				return
			}
			off := d.Salvage
			f.give(off.Item, off.Count)
			f.give(b.Provision, 1)
			f.Progress.Message = fmt.Sprintf(off.Receipt, f.material(off.Item).Name, off.Count, f.material(b.Provision).Name)
			break
		}
		self := action == "bind:"+f.Lineup[f.Leader] && f.Studies != nil && f.secondarySkill(d.wrap.Profession) > 0
		if !self && action != "help" {
			return
		}
		f.give(b.Item, 1)
		f.give(b.Provision, 1)
		f.Progress.Message = fmt.Sprintf(d.Received, f.material(b.Item).Name, f.material(b.Provision).Name)
		if self {
			f.practiceSecondary(d.wrap)
		}
	default:
		return
	}
	if f.progress(q) == 2 {
		delete(f.Marks, boltTie)
		delete(f.Marks, boltPicking)
	}
	f.questItem(q.Event, 1)
}

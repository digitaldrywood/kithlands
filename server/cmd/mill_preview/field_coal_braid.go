package main

import (
	"fmt"
	"slices"
)

const braidMade = "coal:braid"

type braidPattern struct {
	Name, Slot, Affix, Trade                                      string
	Quality, Price, Rank                                          int
	Hint, Story, Offer, Make, Order, Decline, Full, Novice, Ready string
}

func (f *fieldSession) checkBraid() error {
	b := f.secondToll.coal.Meadow.Braid
	if b.Name == "" || b.Hint == "" || b.Story == "" || b.Make == "" || b.Order == "" || b.Decline == "" || b.Offer == "" || b.Ready == "" || b.Full == "" || b.Novice == "" {
		return fmt.Errorf("missing meadow cuff instructions")
	}
	if b.Rank < 1 || b.Quality != 1 || b.Price <= gearPrice(b.Quality, f.secondToll.coal.Meadow.Jobs[4].Quest.Level) || !f.knownTrade(b.Trade) {
		return fmt.Errorf("invalid meadow trade")
	}
	if !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == b.Affix }) || !slices.ContainsFunc(f.economy.Equipment, func(g fieldItem) bool { return g.Slot == b.Slot }) {
		return fmt.Errorf("invalid meadow wrist pattern")
	}
	return nil
}

func (f *fieldSession) canBraid(site string) bool {
	return site == f.secondToll.coal.Meadow.Jobs[4].Steps[0].Site && f.done("coal_stray") && f.done("coal_ragtooth") && f.Marks[braidMade] == 0
}

func (f *fieldSession) braidPiece(id string) fieldItem {
	d := &f.secondToll.coal.Meadow
	b := d.Braid
	base := f.classPiece(f.hero(id), b.Slot)
	if base.ID == "" || f.wearer(base) != id {
		return fieldItem{}
	}
	base.Name = b.Name
	for _, a := range f.economy.Affixes {
		if a.Name == b.Affix {
			return f.buildGear(base, fmt.Sprintf("gear-%d", f.Serial+1), b.Quality, d.Jobs[4].Quest.Level, a, false)
		}
	}
	return fieldItem{}
}

func (f *fieldSession) braidCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.coal.Meadow
	b := d.Braid
	c.Quest, c.Clue = b.Name, b.Story
	c.Question = fmt.Sprintf(b.Offer, b.Trade, b.Rank, b.Price, f.Gold)
	skilled := f.tradeLevel(b.Trade) >= b.Rank
	eligible := false
	if skilled || f.Gold >= b.Price {
		for _, id := range f.Lineup[:f.Progress.Size] {
			g := f.braidPiece(id)
			if g.ID == "" || f.requirement(g) != "" {
				continue
			}
			eligible = true
			if f.bagFull(companyBag) && f.sparePack(g) == "" {
				continue
			}
			h := f.hero(id)
			if skilled {
				add("stitch:"+id, fmt.Sprintf(b.Make, h.Name))
			} else {
				add(fmt.Sprintf("order:%d:%s", b.Price, id), fmt.Sprintf(b.Order, b.Price, h.Name))
			}
			kit := f.rewardLoadout(h)
			c.Replies[len(c.Replies)-1].Preview = rewardComparison(f.comparison(g, &kit))
		}
		if !eligible {
			c.Question = fmt.Sprintf(b.Novice, f.wearTier(d.Jobs[4].Quest.Level).Minimum)
		} else if len(c.Replies) == 0 {
			c.Question = b.Full
		}
	}
	if len(c.Replies) < 2 {
		add("leave", b.Decline)
	}
	return c
}

func (f *fieldSession) finishBraid(verb string) {
	if f.Marks[braidMade] != 0 {
		return
	}
	b := f.secondToll.coal.Meadow.Braid
	skilled := f.tradeLevel(b.Trade) >= b.Rank
	for _, id := range f.Lineup[:f.Progress.Size] {
		if skilled && verb != "stitch:"+id || !skilled && (verb != fmt.Sprintf("order:%d:%s", b.Price, id) || f.Gold < b.Price) {
			continue
		}
		g := f.braidPiece(id)
		if g.ID == "" || f.requirement(g) != "" || f.bagFull(companyBag) && f.sparePack(g) == "" {
			return
		}
		if skilled {
			f.practice(b.Trade, 1)
		} else {
			f.Gold -= b.Price
		}
		f.Serial++
		f.storeGear(g)
		f.questItem(braidMade, 1)
		f.craftEvent(b.Trade).GearID = g.ID
		f.Progress.Message = fmt.Sprintf(b.Ready, g.Name, f.hero(id).Name)
		return
	}
}

package main

import (
	"fmt"
	"slices"
)

const yewSpent = "shoal:yew"

type rescueYew struct {
	Site, Trade, Ore, Cord, Affix                                          string
	Quality                                                                int
	Name, Story, Need, Choose, Solo, Novice, Full, Missing, Leave, Receipt string
}

func (f *fieldSession) checkRescueYew() error {
	d := &f.secondToll.shoals
	y := d.Yew
	if y.Site != d.Jobs[7].Steps[0].Site || y.Quality != 1 || !f.knownTrade(y.Trade) || y.Ore == y.Cord || f.material(y.Ore).ID == "" || f.material(y.Cord).ID == "" || !slices.ContainsFunc(f.economy.Affixes, func(a itemAffix) bool { return a.Name == y.Affix }) {
		return fmt.Errorf("invalid rescue stock")
	}
	if slices.Contains([]string{y.Name, y.Story, y.Need, y.Choose, y.Solo, y.Novice, y.Full, y.Missing, y.Leave, y.Receipt}, "") {
		return fmt.Errorf("missing rescue stock directions")
	}
	return nil
}

func (f *fieldSession) yewAvailable(site string) bool {
	d := &f.secondToll.shoals
	return site != "" && site == d.Yew.Site && len(f.rules.Levels) >= d.Jobs[7].Quest.Level && f.done("shoal_tow") && f.Marks[yewSpent] == 0
}

func (f *fieldSession) yewStock() bool {
	y := f.secondToll.shoals.Yew
	claims := f.ingredientClaims()
	return f.count(y.Ore) > claims.needed(y.Ore) && f.count(y.Cord) > claims.needed(y.Cord)
}

func (f *fieldSession) yewPiece(id string) fieldItem {
	founder := f.Founder
	if founder == "" {
		founder = f.Lineup[0]
	}
	if id == "" || id == founder || !slices.Contains(f.Lineup[:f.Progress.Size], id) {
		return fieldItem{}
	}
	h := f.hero(id)
	base := f.classPiece(h, "main_hand")
	if base.ID == "" || f.wearer(base) != id {
		return fieldItem{}
	}
	d := &f.secondToll.shoals
	for _, a := range f.economy.Affixes {
		if a.Name == d.Yew.Affix {
			item := f.buildGear(base, fmt.Sprintf("gear-%d", f.Serial+1), d.Yew.Quality, d.Jobs[7].Quest.Level, a, false)
			return f.fittedFor(item, h)
		}
	}
	return fieldItem{}
}

func (f *fieldSession) yewCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.shoals
	y := d.Yew
	c.Quest, c.Clue, c.Question = y.Name, y.Story, y.Need
	switch {
	case f.Progress.Size < 2:
		c.Question = y.Solo
	case !f.yewStock():
		c.Question = y.Missing
	default:
		eligible := false
		for _, id := range f.Lineup[:f.Progress.Size] {
			g := f.yewPiece(id)
			if g.ID == "" || f.requirement(g) != "" {
				continue
			}
			eligible = true
			if f.bagFull(companyBag) && f.sparePack(g) == "" {
				continue
			}
			h := f.hero(id)
			add("bind:"+id+":"+h.ClassID, fmt.Sprintf(y.Choose, h.Name, f.regalia(h).Main))
			kit := f.rewardLoadout(h)
			c.Replies[len(c.Replies)-1].Preview = rewardComparison(f.comparison(g, &kit))
		}
		if !eligible {
			c.Question = fmt.Sprintf(y.Novice, f.wearTier(d.Jobs[7].Quest.Level).Minimum)
		} else if len(c.Replies) == 0 {
			c.Question = y.Full
		}
	}
	add("leave", y.Leave)
	return c
}

func (f *fieldSession) bindYew(site, verb string) {
	if !f.yewAvailable(site) || !f.yewStock() {
		return
	}
	y := f.secondToll.shoals.Yew
	for _, id := range f.Lineup[:f.Progress.Size] {
		h := f.hero(id)
		if verb != "bind:"+id+":"+h.ClassID {
			continue
		}
		g := f.yewPiece(id)
		if g.ID == "" || f.requirement(g) != "" || f.bagFull(companyBag) && f.sparePack(g) == "" {
			return
		}
		f.take(y.Ore, 1)
		f.take(y.Cord, 1)
		f.Serial++
		f.storeGear(g)
		if f.hasProfession(y.Trade) {
			f.practice(y.Trade, 1)
		}
		f.questItem(yewSpent, 1)
		f.craftEvent(y.Name).GearID = g.ID
		f.Progress.Message = fmt.Sprintf(y.Receipt, h.Name, g.Name)
		return
	}
}

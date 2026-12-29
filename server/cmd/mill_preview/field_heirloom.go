package main

import (
	"fmt"
	"slices"
)

type heirloomCut struct {
	Level, Price, Discount int
	Item, Plural, Line     string
}

type heirloomWorkshop struct {
	Name, Keep string
	Trades     []string
	Quay, Mint heirloomCut
}

func (f *fieldSession) validWorkshop() bool {
	d := f.secondToll.freight.Restoration
	if d.Name == "" || d.Keep == "" || len(d.Trades) == 0 || d.Quay.Level != f.secondToll.freight.Jobs[2].Quest.Level || d.Mint.Level != f.secondToll.mint.Order.Level || d.Mint.Price-d.Mint.Discount <= d.Quay.Price {
		return false
	}
	for _, name := range d.Trades {
		if !f.knownTrade(name) {
			return false
		}
	}
	for _, cut := range []heirloomCut{d.Quay, d.Mint} {
		if f.material(cut.Item).Name == "" || !f.wearTier(cut.Level).Secondary || cut.Line == "" || cut.Plural == "" || cut.Discount < 0 || cut.Price <= cut.Discount {
			return false
		}
	}
	return true
}

type heirloomOffer struct {
	piece  *fieldItem
	cut    heirloomCut
	price  int
	reason string
}

func (f *fieldSession) heirloomQuote(mint bool) heirloomOffer {
	d := &f.secondToll.freight.Restoration
	a := heirloomOffer{cut: d.Quay}
	if mint {
		a.cut = d.Mint
	}
	artisan := slices.ContainsFunc(d.Trades, f.hasProfession)
	a.price = a.cut.Price
	if artisan {
		a.price -= a.cut.Discount
	}
	id := f.Lineup[f.Leader]
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.Heirloom != id {
			continue
		}
		a.piece = g
		if mint && g.Level == d.Quay.Level {
			a.price -= d.Quay.Price
			if artisan {
				a.price += d.Quay.Discount
			}
		}
		switch {
		case g.Level >= a.cut.Level:
			a.reason = "Already restored."
		case g.Locked:
			a.reason = "Unlock the heirloom in Bags first."
		case g.OwnerID != "" && g.OwnerID != id || f.wearer(*g) != id || f.requirement(*g) != "":
			a.reason = "Return it to its original owner first."
		case f.heroLevel(id) < a.cut.Level:
			a.reason = fmt.Sprintf("Requires personal level %d.", a.cut.Level)
		case f.count(a.cut.Item) <= f.ingredientClaims().needed(a.cut.Item):
			a.reason = "Bring one spare. Quest supplies stay reserved."
		case f.Gold < a.price:
			a.reason = fmt.Sprintf("Short %dg.", a.price-f.Gold)
		}
		return a
	}
	a.reason = "Bring your homeland heirloom in Bags or wear it."
	return a
}

func (a heirloomOffer) ticket(quick bool) string {
	return fmt.Sprintf("restore:%s:%s:%d:%d:%d:%t", a.piece.Heirloom, a.piece.ID, a.piece.Level, a.cut.Level, a.price, quick)
}

func (f *fieldSession) restoredHeirloom(a heirloomOffer, quick bool) fieldItem {
	g := *a.piece
	base, _ := f.equipmentTemplate(g)
	g.Level = a.cut.Level
	f.assignAttributes(&g, base.Power > 0, quick)
	return g
}

func (f *fieldSession) heirloomCard(site string, c *councilCard, add func(string, string), mint bool) *councilCard {
	d := &f.secondToll.freight.Restoration
	c.Quest = d.Name
	if f.detourHost != site {
		return c
	}
	a := f.heirloomQuote(mint)
	item := f.material(a.cut.Item).Name
	cost := fmt.Sprintf("%dg + 1 %s", a.price, item)
	h := f.hero(f.Lineup[f.Leader])
	c.Question = h.Name + " · Homeland heirloom"
	c.Clue = "Switch leaders for another heirloom."
	if g := a.piece; g != nil {
		c.Question = fmt.Sprintf("%s · %s · Lv %d", h.Name, f.fitted(*g).Name, g.Level)
		if g.Level < a.cut.Level {
			n := f.count(a.cut.Item)
			units := item
			if n != 1 {
				units = a.cut.Plural
			}
			c.Clue = fmt.Sprintf("%s You have %dg and %d %s.", a.cut.Line, f.Gold, n, units)
			if a.reason != "" {
				c.Clue += " Cost · " + cost + "."
			}
		}
	}
	if a.reason != "" {
		c.Clue += " " + a.reason
	} else {
		kit := f.rewardLoadout(h)
		if a.price < a.cut.Price {
			c.Clue += " Credit included."
		}
		if !a.piece.Equipped {
			c.Clue += " Stays in Bags. Compare to worn gear."
		}
		for i, label := range []string{"Haste", "Ward"} {
			quick := i == 0
			restored := f.restoredHeirloom(a, quick)
			change := f.comparison(restored, &kit)
			if i == 0 && change.Armor != 0 {
				_, armor, _, _, _ := f.heroBonuses(h.ID, kit)
				c.Clue += "\n" + protectionPreview(armor+f.member(f.Progress, f.Leader).ArmorAbsorb, change.Armor)
			}
			if max(change.Power, change.Armor, change.Mana, change.Haste, change.Ward) <= 0 && change.Gain == "" {
				label += " · No upgrade"
			}
			add(a.ticket(quick), fmt.Sprintf("%s · Lv %d · %s", label, a.cut.Level, cost))
			c.Replies[len(c.Replies)-1].Preview = rewardComparison(change)
		}
	}
	add("leave", d.Keep)
	return c
}

func (f *fieldSession) heirloomReply(verb string, mint bool) {
	f.detourHost = ""
	a := f.heirloomQuote(mint)
	if a.reason != "" {
		return
	}
	quick := verb == a.ticket(true)
	if !quick && verb != a.ticket(false) {
		return
	}
	g := f.restoredHeirloom(a, quick)
	if !f.take(a.cut.Item, 1) {
		return
	}
	f.Gold -= a.price
	*a.piece = g
	f.dirty = true
	f.Progress.Message = fmt.Sprintf("%s · Lv %d · −%dg · −1 %s", g.Name, g.Level, a.price, f.material(a.cut.Item).Name)
}

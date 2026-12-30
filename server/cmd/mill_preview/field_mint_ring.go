package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	rescueBillet = "mint:rescue"
	rescueSeal   = "mint:seal"
	rescueRingID = "gear-rescue_ring"
)

type rescueGuild struct {
	Name, Ask, Offer, Terms, Receipt, Join, Stored, Closed string
	Crane, Wedge, CraneHint, WedgeHint, Stamped            string
	Slot, Coast, Kiln                                      string
	Quality                                                int
}

func (r rescueGuild) valid() bool {
	return r.Slot == "ring_1" && r.Quality == 2 && strings.Count(r.Offer, "%d") == 1 && strings.Count(r.Join, "%d") == 1 && strings.Count(r.Join, "%s") == 2 && !slices.Contains([]string{r.Name, r.Ask, r.Terms, r.Receipt, r.Stored, r.Closed, r.Crane, r.Wedge, r.CraneHint, r.WedgeHint, r.Stamped, r.Coast, r.Kiln}, "")
}

func (f *fieldSession) mintBoardLabel() string {
	b := &f.secondToll.mint.Board
	if f.mintOrderOpen() {
		return b.Guild.Ask
	}
	return b.Ask
}

func (f *fieldSession) guildRing(a itemAffix) fieldItem {
	d := &f.secondToll.mint
	r := &d.Board.Guild
	h := f.hero(f.Lineup[f.Leader])
	base := f.classPiece(h, r.Slot)
	base.Name = r.Name
	g := f.buildGear(base, rescueRingID, r.Quality, d.Order.Level, a, a.Name == d.Order.Haste)
	g.Description = r.Receipt
	return g
}

func (f *fieldSession) ringTicket(a itemAffix) string {
	return "guild:" + f.mintTicket(a)
}

func (f *fieldSession) ringBlock(g fieldItem) string {
	d := &f.secondToll.mint
	h := f.hero(f.Lineup[f.Leader])
	switch {
	case !f.mintOrderOpen():
		return d.Board.Guild.Closed
	case f.wearer(g) != h.ID || f.heroLevel(h.ID) < d.Order.Level:
		return fmt.Sprintf("Switch to a level %d wearer.", d.Order.Level)
	case f.requirement(g) != "":
		return f.requirement(g)
	case f.bagFull(companyBag) && f.sparePack(g) == "":
		return "Make room in Bags."
	case f.count(d.Order.Item) <= f.ingredientClaims().needed(d.Order.Item):
		return d.Order.Short
	case f.Gold < d.Order.Price:
		return fmt.Sprintf("Short %dg.", d.Order.Price-f.Gold)
	}
	return ""
}

func (f *fieldSession) guildCard(c *councilCard, add func(string, string)) {
	d := &f.secondToll.mint
	r := &d.Board.Guild
	h := f.hero(f.Lineup[f.Leader])
	kit := f.rewardLoadout(h)
	c.Quest = r.Name
	c.Question = fmt.Sprintf("%s · Lv %d · %dg", h.Name, d.Order.Level, f.Gold)
	c.Clue = r.Terms
	if block := f.ringBlock(f.guildRing(d.Order.affixes[0])); block != "" {
		c.Clue += " " + block
	} else {
		for _, a := range d.Order.affixes {
			add(f.ringTicket(a), fmt.Sprintf(r.Join, a.Name, d.Order.Price, f.material(d.Order.Item).Name))
			c.Replies[len(c.Replies)-1].Preview = rewardComparison(f.comparison(f.guildRing(a), &kit))
		}
	}
	add("compare", d.Board.Ask)
}

func (f *fieldSession) signGuild(site, verb string) {
	d := &f.secondToll.mint
	if d.Board.page != "compare:guild" || !f.near(f.place(site)) || f.inBattle() || f.departed() {
		return
	}
	for _, a := range d.Order.affixes {
		if verb != f.ringTicket(a) {
			continue
		}
		g := f.guildRing(a)
		if f.ringBlock(g) != "" || !f.take(d.Order.Item, 1) {
			return
		}
		f.Gold -= d.Order.Price
		g.Locked = true
		f.storeGear(g)
		f.questItem(rescueBillet, 1)
		if f.Pinned == temperRoute {
			f.Pinned = ""
		}
		f.Progress.Message = fmt.Sprintf("%s · −%dg · −1 %s · %s", g.Name, d.Order.Price, f.material(d.Order.Item).Name, d.Board.Guild.Stored)
		return
	}
}

func (f *fieldSession) stampGuildRing(route int) {
	if f.Marks[rescueBillet] == 0 || f.Marks[rescueSeal] != 0 {
		return
	}
	r := &f.secondToll.mint.Board.Guild
	for _, pack := range [][]fieldItem{f.Equipment, f.Vault} {
		i := slices.IndexFunc(pack, func(g fieldItem) bool { return g.ID == rescueRingID && g.Rarity == f.economy.Rarities[r.Quality] })
		if i < 0 {
			continue
		}
		g := &pack[i]
		base, ok := f.equipmentTemplate(*g)
		if !ok {
			return
		}
		g.Rarity = f.economy.Rarities[r.Quality+1]
		g.Value = gearPrice(r.Quality+1, g.Level)
		if base.Power > 0 {
			g.Power++
		} else {
			g.Armor++
		}
		g.Description = r.Stamped
		if rank := f.stampUpgrade(g); rank != "" {
			g.Description += " · " + rank
		}
		f.questItem(rescueSeal, route)
		f.Progress.Message += " " + g.Description
		return
	}
}

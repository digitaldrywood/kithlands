package main

import (
	"fmt"
	"slices"
)

const (
	mintWeaponID = "gear-mint_order"
	mintRecut    = "mint:recut"
)

type mintWatch struct{ Mark, Name string }

func (w mintWatch) receipt() string { return "mint:stamp:" + w.Mark }

type mintRecutDef struct {
	Name, Terms, Missing, Both, Plain          string
	Level, Quality, Personal, Commission, Rank int
	TwinBonus                                  int
	TwinClue, CrewClue                         string
	Trades, Stones                             []string
	Watch                                      []mintWatch
}

func (f *fieldSession) checkRecut() error {
	d := &f.secondToll.mint.Order
	r := d.Recut
	if r.TwinBonus != 1 || r.TwinClue == "" || r.CrewClue == "" || r.Name == "" || r.Terms == "" || r.Missing == "" || r.Both == "" || r.Plain == "" || r.Level != 20 || r.Quality <= d.Quality || r.Quality >= len(f.economy.Rarities) || r.Rank < 1 || r.Personal <= gearPrice(r.Quality, r.Level) || r.Personal >= r.Commission || len(r.Trades) != 2 || len(r.Stones) != 2 || len(r.Watch) != 2 || r.Trades[0] == r.Trades[1] || r.Stones[0] == r.Stones[1] || r.Watch[0].Mark == r.Watch[1].Mark {
		return fmt.Errorf("invalid Mint second striking")
	}
	for i, w := range r.Watch {
		if w.Mark == "" || w.Name == "" || !f.knownTrade(r.Trades[i]) || f.material(r.Stones[i]).ID == "" {
			return fmt.Errorf("invalid Mint striking option %d", i)
		}
	}
	return nil
}

func (f *fieldSession) mintRecutReady() bool {
	return f.done("salt_wages") && (f.done("shoal_light") || f.done("coal_interval")) && f.activeLevel() >= f.secondToll.mint.Order.Recut.Level
}

func (f *fieldSession) mintOriginal() *fieldItem {
	if f.Marks[mintOrdered] == 0 || !f.mintRecutReady() {
		return nil
	}
	for i := range f.Equipment {
		if f.Equipment[i].ID == mintWeaponID {
			return &f.Equipment[i]
		}
	}
	return nil
}

func (f *fieldSession) mintRecutOpen() bool {
	return f.Marks[mintRecut] == 0 && f.mintOriginal() != nil
}
func (f *fieldSession) mintStampOpen() bool {
	if f.Marks[mintRecut] == 0 || f.mintOriginal() == nil {
		return false
	}
	return slices.ContainsFunc(f.secondToll.mint.Order.Recut.Watch, func(w mintWatch) bool { return f.Marks[w.Mark] > 0 && f.Marks[w.receipt()] == 0 })
}

func (f *fieldSession) mintStampName() string {
	r := &f.secondToll.mint.Order.Recut
	name := r.Plain
	for _, w := range r.Watch {
		if f.Marks[w.receipt()] > 0 {
			if name != r.Plain {
				return r.Both
			}
			name = w.Name
		}
	}
	return name
}

func (f *fieldSession) twinFinish(g *fieldItem) {
	order := &f.secondToll.mint.Order
	if g.Affix == order.Haste {
		g.Ward = order.Recut.TwinBonus
	} else {
		g.Haste = order.Recut.TwinBonus
	}
}

func (f *fieldSession) twinWeapon(g fieldItem) bool {
	r := &f.secondToll.mint.Order.Recut
	return g.ID == mintWeaponID && g.Level == r.Level && f.Marks[mintRecut] > 0 && f.mintStampName() == r.Both
}

type mintRefit struct {
	ally                               *fieldItem
	item                               fieldItem
	charge                             int
	stone, trade, mark, label, preview string
}

func (q mintRefit) ticket(h fieldHero, g fieldItem) string {
	ticket := fmt.Sprintf("recut:%s:%s:%s:%d:%s:%s:%s:%s", h.ID, h.ClassID, g.disposalKey(), q.charge, q.stone, q.trade, q.mark, g.Affix)
	if q.ally != nil {
		ticket += ":" + q.ally.OwnerID + ":" + q.ally.ID + ":" + q.ally.disposalKey() + ":" + q.ally.Affix
	}
	return ticket
}

func (f *fieldSession) stampUpgrade(g *fieldItem) string {
	steps := f.economy.Artifice.Upgrades
	if g.Upgrade >= len(steps) {
		return ""
	}
	step := steps[g.Upgrade]
	g.Upgrade++
	g.Power += step.Power
	g.Armor += step.Armor
	g.Mana += step.Mana
	return step.Name
}

func (f *fieldSession) crewStamp(hero string, w mintWatch) (mintRefit, bool) {
	h := f.hero(hero)
	kit := f.rewardLoadout(h)
	var pick mintRefit
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if g.OwnerID != hero || !g.Equipped || g.Level < f.secondToll.mint.Order.Level || g.Level <= pick.item.Level || g.Locked || f.requirement(*g) != "" {
			continue
		}
		if !f.earnedFit(*g) {
			continue
		}
		next := *g
		if f.stampUpgrade(&next) == "" {
			continue
		}
		delta := f.comparison(next, &kit)
		benefit := rewardComparison(delta)
		if max(delta.Power, delta.Armor, delta.Mana) <= 0 {
			next = *g
			next.Upgrade++
			next.WatchWard++
			next.Ward++
			benefit = fmt.Sprintf("+%d%% Ward", next.Ward-g.Ward)
		}
		pick = mintRefit{item: next, mark: w.receipt(), ally: g, preview: f.fitted(next).Name + " · " + benefit, label: w.Name + " · " + h.Name + " · " + f.slotLabel(g.Slot)}
	}
	return pick, pick.ally != nil
}

func (f *fieldSession) earnedFit(g fieldItem) bool {
	for _, receipt := range f.PaidQuests {
		if receipt.GearID == g.ID && receipt.GearHeroID == g.OwnerID {
			return true
		}
	}
	return false
}

func (f *fieldSession) recutWeapon(g, base fieldItem) fieldItem {
	d := &f.secondToll.mint.Order
	r := &d.Recut
	g.Level, g.Rarity, g.Value = r.Level, f.economy.Rarities[r.Quality], gearPrice(r.Quality, r.Level)
	if base.Power > 0 {
		g.Power += r.Quality - d.Quality
	} else {
		g.Armor += r.Quality - d.Quality
	}
	f.assignAttributes(&g, base.Power > 0, g.Haste > 0)
	return g
}

func (f *fieldSession) recutPrice() (int, string) {
	r := &f.secondToll.mint.Order.Recut
	for _, name := range r.Trades {
		if f.tradeLevel(name) >= r.Rank {
			return r.Personal, name
		}
	}
	return r.Commission, ""
}

func (f *fieldSession) mintRefits(g fieldItem) ([]mintRefit, string) {
	d := &f.secondToll.mint.Order
	r := &d.Recut
	base, ok := f.equipmentTemplate(g)
	if !ok || g.Slot != d.Slot {
		return nil, "Only the original weapon can take this mark."
	}
	h := f.hero(f.Lineup[f.Leader])
	if f.wearer(g) != h.ID || g.OwnerID != "" && g.OwnerID != h.ID {
		return nil, "Switch to the wearer first."
	}
	if need := f.requirement(g); need != "" {
		return nil, need
	}
	var offers []mintRefit
	if f.Marks[mintRecut] > 0 {
		if g.Level != r.Level {
			return nil, "Bring the twice-struck weapon."
		}
		var first mintWatch
		for _, w := range r.Watch {
			if f.Marks[w.Mark] == 0 || f.Marks[w.receipt()] > 0 {
				continue
			}
			if len(offers) == 0 {
				first = w
			}
			q := mintRefit{item: g, mark: w.receipt(), label: w.Name + " · Free"}
			if rank := f.stampUpgrade(&q.item); rank != "" {
				q.label += " · " + rank
			} else {
				q.label += " · Fully upgraded"
			}
			if f.mintStampName() != r.Plain {
				f.twinFinish(&q.item)
				q.label = r.Both + " · " + q.label
			}
			offers = append(offers, q)
		}
		if len(offers) > 0 && f.Progress.Size > 1 {
			for _, id := range f.Lineup[:f.Progress.Size] {
				if id == h.ID {
					continue
				}
				if gift, ok := f.crewStamp(id, first); ok {
					offers = append(offers, gift)
				}
			}
			return offers, r.CrewClue
		}
		return offers, r.TwinClue
	}
	if g.Level != d.Level || g.Rarity != f.economy.Rarities[d.Quality] {
		return nil, "Bring the original billet."
	}
	g = f.recutWeapon(g, base)
	if need := f.requirement(g); need != "" {
		return nil, need
	}
	price, trade := f.recutPrice()
	service := trade
	if service == "" {
		service = "Commission"
	}
	clue := r.Terms
	claims := f.ingredientClaims()
	for _, stone := range r.Stones {
		if f.count(stone) <= claims.needed(stone) {
			continue
		}
		label := fmt.Sprintf("%s · %dg + 1 %s", service, price, f.material(stone).Name)
		offers = append(offers, mintRefit{item: g, charge: price, trade: trade, stone: stone, mark: mintRecut, label: label})
	}
	if len(offers) == 0 {
		clue += " " + r.Missing
	}
	if len(offers) == 0 || f.Gold < price {
		return nil, fmt.Sprintf("%s %s · %d/%dg", clue, service, f.Gold, price)
	}
	return offers, clue
}

func (f *fieldSession) mintRecutCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.mint.Order
	c.Quest = d.Recut.Name
	if f.detourHost != d.Site {
		return c
	}
	g := f.mintOriginal()
	h := f.hero(f.Lineup[f.Leader])
	kit := f.rewardLoadout(h)
	c.Question = fmt.Sprintf("%s · %s · Lv %d", h.Name, f.fitted(*g).Name, d.Recut.Level)
	if current := kit.worn[d.Slot]; current.ID != "" {
		c.Question += fmt.Sprintf(" · Wearing Lv %d", current.Level)
	}
	offers, clue := f.mintRefits(*g)
	c.Clue = clue
	for _, q := range offers {
		if q.ally != nil {
			add(q.ticket(h, *g), q.label)
			c.Replies[len(c.Replies)-1].Preview = q.preview
			continue
		}
		delta := f.comparison(q.item, &kit)
		if delta.Gain == "" && max(delta.Power, delta.Armor, delta.Mana, delta.Haste, delta.Ward) <= 0 && q.mark == mintRecut {
			q.label += " · No upgrade"
		}
		add(q.ticket(h, *g), q.label)
		c.Replies[len(c.Replies)-1].Preview = rewardComparison(delta)
	}
	add("leave", d.Keep)
	return c
}

func (f *fieldSession) mintRecutReply(verb string) {
	g := f.mintOriginal()
	if g == nil {
		return
	}
	offers, _ := f.mintRefits(*g)
	for _, q := range offers {
		if verb != q.ticket(f.hero(f.Lineup[f.Leader]), *g) {
			continue
		}
		if q.charge > 0 && !f.take(q.stone, 1) {
			return
		}
		f.Gold -= q.charge
		if q.ally != nil {
			*q.ally = q.item
			if f.mintStampName() != f.secondToll.mint.Order.Recut.Plain {
				f.twinFinish(g)
			}
		} else {
			*g = q.item
		}
		f.questItem(q.mark, 1)
		if f.Pinned == "salt_temper" {
			f.Pinned = ""
		}
		if q.trade != "" {
			f.practice(q.trade, 2)
			f.craftEvent(q.trade)
		} else {
			f.tradeEvent("craft")
		}
		if q.ally != nil {
			f.Progress.Message = f.hero(q.item.OwnerID).Name + " · " + q.preview
			return
		}
		f.Progress.Message = f.fitted(*g).Name + " · " + q.label
		if f.mintStampOpen() {
			f.Progress.Message += " · Use the pan for a free stamp"
		} else if !g.Equipped {
			f.Progress.Message += " · Equip in Bags"
		}
		return
	}
}

package main

import "fmt"

type woodOrder struct {
	freightFitting
	Site, Lead string
	Level      int
}

func (f *fieldSession) checkWoodOrders() error {
	d := &f.secondToll.wood
	if len(d.Mender.Orders) != 2 {
		return fmt.Errorf("missing Wood work orders")
	}
	for i, slot := range []string{"body", "main_hand"} {
		o := &d.Mender.Orders[i]
		if o.Site != woodPrefix+[]string{"docket", "barrel"}[i] || f.place(o.Site).Kind != "toll" || o.Level != 22+2*i || o.Lead == "" {
			return fmt.Errorf("invalid Wood order %s", slot)
		}
		if err := f.checkFitting(&o.freightFitting, slot, o.Level, 0); err != nil {
			return err
		}
	}
	return nil
}

func (f *fieldSession) woodOrderLead(q *questDef, i int) {
	o := f.secondToll.wood.Mender.Orders[i]
	if len(f.rules.Levels) >= o.Level {
		q.ReadyLine += " " + o.Lead
	}
}

func (f *fieldSession) woodOrderAt(site string) *woodOrder {
	for i := range f.secondToll.wood.Mender.Orders {
		o := &f.secondToll.wood.Mender.Orders[i]
		if site == o.Site && len(f.rules.Levels) >= o.Level && f.done([]string{"wood_thimble", "wood_pawl"}[i]) {
			return o
		}
	}
	return nil
}

func (o *woodOrder) mark(hero string) string { return "wood:order:" + o.Slot + ":" + hero }

func (f *fieldSession) woodOffer(o *woodOrder, h fieldHero, a itemAffix) (fieldItem, string, string) {
	g := f.buildGear(f.classPiece(h, o.Slot), fmt.Sprintf("gear-%d", f.Serial+1), o.Quality, o.Level, a, a.Name == o.Haste)
	ticket := fmt.Sprintf("buy:wood:%s:%s:%s:%s:%d:%d:%d", h.ID, h.ClassID, o.Slot, a.Name, f.Serial, o.Price, f.Gold)
	switch {
	case f.inBattle() || f.departed() || !f.near(f.place(o.Site)):
		return g, "", "Return when safe."
	case f.Marks[o.mark(h.ID)] != 0:
		return g, "", "Already fitted."
	case f.heroLevel(h.ID) < o.Level:
		return g, "", fmt.Sprintf("Requires level %d.", o.Level)
	case g.TemplateID == "" || f.wearer(g) != h.ID || f.requirement(g) != "":
		return g, "", "Switch to the wearer."
	case f.bagFull(companyBag) && f.sparePack(g) == "":
		return g, "", "Make room in Bags."
	case f.Gold < o.Price:
		return g, "", fmt.Sprintf("Short %dg.", o.Price-f.Gold)
	}
	return g, ticket, ""
}

func (f *fieldSession) woodOrderCard(o *woodOrder, c *councilCard, add func(string, string)) {
	c.Quest = o.Name
	if f.detourHost != o.Site {
		return
	}
	h := f.hero(f.Lineup[f.Leader])
	kit := f.rewardLoadout(h)
	base := f.classPiece(h, o.Slot)
	c.Question = fmt.Sprintf("%s · Lv %d %s", h.Name, o.Level, f.fitted(base).Name)
	c.Clue = fmt.Sprintf("%s %dg on hand.", o.Terms, f.Gold)
	for _, a := range o.affixes {
		g, verb, reason := f.woodOffer(o, h, a)
		if reason != "" {
			c.Clue += fmt.Sprintf(" %dg · %s", o.Price, reason)
			break
		}
		add(verb, fmt.Sprintf("%s · %dg", a.Name, o.Price))
		c.Replies[len(c.Replies)-1].Preview = rewardComparison(f.comparison(g, &kit))
	}
	add("leave", f.secondToll.wood.Leave)
}

func (f *fieldSession) buyWoodOrder(o *woodOrder, verb string) {
	h := f.hero(f.Lineup[f.Leader])
	for _, a := range o.affixes {
		g, ticket, _ := f.woodOffer(o, h, a)
		if ticket == "" || verb != ticket {
			continue
		}
		f.Serial++
		f.Gold -= o.Price
		f.storeGear(g)
		f.questItem(o.mark(h.ID), 1)
		f.Progress.Message = fmt.Sprintf("%s · −%dg · B to equip", f.fitted(g).Name, o.Price)
		return
	}
}

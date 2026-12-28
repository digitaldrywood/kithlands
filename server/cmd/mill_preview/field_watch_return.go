package main

import "fmt"

type watchPayout struct {
	Label, Slot, Item, Crew, Name, Line string
	Quantity                            int
}

type watchCrossing struct {
	Quest, Directions string
	Banks             []string
}

func (f *fieldSession) validateWatchReturn() error {
	route := f.watchShift.Crossing
	if route.Directions == "" || len(route.Banks) != 2 || route.Banks[0] == route.Banks[1] {
		return fmt.Errorf("watch crossing requires two distinct landings")
	}
	for _, bank := range route.Banks {
		if f.place(bank).Kind != "shift" {
			return fmt.Errorf("invalid watch landing %q", bank)
		}
	}
	found := false
	for _, q := range f.watchShift.Quests {
		if q.ID == route.Quest {
			if len(q.Payouts) != 2 || q.Payouts[0].Crew != "families" || q.Payouts[1].Crew != "ferrymen" {
				return fmt.Errorf("invalid watch crews for %q", q.ID)
			}
			found = true
		}
		for _, p := range q.Payouts {
			gear := p.Slot != "" && p.Item == "" && p.Quantity == 0
			goods := p.Item != "" && p.Slot == "" && p.Quantity > 0
			crew := p.Crew != "" && p.Name != "" && p.Line != ""
			if p.Label == "" || (q.ID == route.Quest && (!crew || gear || goods)) || (q.ID != route.Quest && (crew || !gear && !goods)) {
				return fmt.Errorf("invalid watch reward for %q", q.ID)
			}
		}
	}
	if !found {
		return fmt.Errorf("missing watch decision %q", route.Quest)
	}
	return nil
}

func (f *fieldSession) watchCrew() *watchPayout {
	vote := f.Marks["shift_crew"]
	if vote == 0 || !f.done(f.watchShift.Crossing.Quest) {
		return nil
	}
	for i := range f.watchShift.Quests {
		q := &f.watchShift.Quests[i]
		if q.ID == f.watchShift.Crossing.Quest && vote > 0 && vote <= len(q.Payouts) {
			return &q.Payouts[vote-1]
		}
	}
	return nil
}

func (f *fieldSession) watchReturnView(v *watchScreen) {
	for i := range f.watchShift.Quests {
		q := &f.watchShift.Quests[i]
		if q.Shutter && f.done(q.ID) {
			v.Shuttered = true
		}
	}
	if q, n := f.watchCurrent(); q != nil && f.Marks["accepted:"+q.ID] > 0 && n < len(q.Steps) {
		v.Signal = q.Steps[n].Signal
		v.Runner = q.Steps[n].Runner
	}
	if crew := f.watchCrew(); crew != nil {
		v.Crew = crew.Crew
	}
}

func (f *fieldSession) watchLanding(id string) (fieldSite, *watchPayout) {
	if f.errandID() != f.watchShift.Home {
		return fieldSite{}, nil
	}
	banks := f.watchShift.Crossing.Banks
	for i, bank := range banks {
		if bank == id {
			return f.place(banks[1-i]), f.watchCrew()
		}
	}
	return fieldSite{}, nil
}

func (f *fieldSession) ferryWatchCard(site, dest fieldSite, crew *watchPayout) *councilCard {
	c := &councilCard{Name: crew.Name, HeroID: f.watchShift.Home, Quest: site.Name, Clue: crew.Line, Question: "Cross with your party to " + dest.Name + "?", Replies: []answer{}}
	if run, _ := f.activeFellow(); run != nil {
		c.Question = "Finish or pause the escort before boarding."
	} else if f.Casting.Remaining > 0 || f.companionCasting() {
		c.Question = "Wait until everyone has finished casting."
	} else {
		c.Replies = append(c.Replies, answer{ID: "shift:cross:" + site.ID, Label: "Cross to " + dest.Name})
	}
	return c
}

func (f *fieldSession) watchPayout(q *shiftQuest, selected int) (string, string, bool) {
	if len(q.Payouts) == 0 {
		if q.Item != "" {
			f.give(q.Item, q.Quantity)
		}
		return f.watchLoot(q), "", true
	}
	prize := q.Payouts[selected]
	switch {
	case prize.Crew != "":
		f.questItem("shift_crew", selected+1)
		banks := f.watchShift.Crossing.Banks
		return prize.Name + " · " + f.place(banks[0]).Name + " ↔ " + f.place(banks[1]).Name, "", true
	case prize.Slot != "":
		base := f.classPiece(f.hero(f.Lineup[f.Leader]), prize.Slot)
		if base.ID == "" || !f.roomFor(companyBag) {
			return "", "", false
		}
		piece := f.rollLimitedItem(base.ID, 1, 1, q.Level)
		f.storeGear(piece)
		return f.fitted(piece).Name, piece.ID, true
	default:
		f.give(prize.Item, prize.Quantity)
		return fmt.Sprintf("%s ×%d", f.material(prize.Item).Name, prize.Quantity), "", true
	}
}

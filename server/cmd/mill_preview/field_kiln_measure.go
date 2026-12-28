package main

import (
	"fmt"
	"slices"
)

type kilnMeasure struct {
	Quest                                           questDef
	Slot, Stone, Lead, Training, Assay, Retry, Mark string
	StoneHint, Smelt, Work, Offer, Confirm, Blocked string
	Rank, Quantity                                  int
	Stamps, Answers, Installed                      []string
}

func (f *fieldSession) checkMeasure() error {
	m := &f.kiln.Measure
	q := &m.Quest
	if q.ID == "" || q.Level != 20 || q.Goal != 2 || q.NPC != f.kiln.Quest.NPC || q.Event != "work_order:"+q.ID || q.Quality != 3 || q.Keepsake == nil || len(q.Keepsake.Affixes) != 2 || q.Keepsake.Affixes[0] == q.Keepsake.Affixes[1] || m.Slot != "off_hand" {
		return fmt.Errorf("invalid scale fitting")
	}
	for _, a := range q.Keepsake.Affixes {
		if !slices.ContainsFunc(f.economy.Affixes, func(item itemAffix) bool { return item.Name == a }) {
			return fmt.Errorf("unknown scale finish %s", a)
		}
	}
	if m.Quantity != 2 || m.Rank != 3 || m.Stone == f.kiln.pattern.Output || f.material(m.Stone).ID == "" || len(f.economy.valeSources[m.Stone]) == 0 || len(m.Stamps) != 2 || len(m.Answers) != 2 || len(m.Installed) != 2 {
		return fmt.Errorf("missing scale materials or decisions")
	}
	for _, line := range []string{q.Name, q.Objective, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, q.Keepsake.Name, m.Mark, m.Lead, m.Training, m.Assay, m.Stamps[0], m.Stamps[1], m.Answers[0], m.Answers[1], m.Installed[0], m.Installed[1], m.Retry, m.StoneHint, m.Smelt, m.Work, m.Offer, m.Confirm, m.Blocked} {
		if line == "" {
			return fmt.Errorf("missing wage scale instruction")
		}
	}
	q.To = f.kiln.Post
	if len(f.rules.Levels) >= q.Level {
		f.economy.Drops.QuestSlots[q.ID] = m.Slot
	}
	return nil
}

func (f *fieldSession) measureGate() bool {
	return len(f.rules.Levels) >= f.kiln.Measure.Quest.Level && f.ExplicitOffers && f.Studies != nil && f.Initiate == "" && f.homelandID() == "" && f.done("salt_coiner") && f.done("salt_wages") && f.done("coal_orr") && f.done("coal_roof")
}

func (f *fieldSession) measureSmith() bool {
	if f.Leader < 0 || f.Leader >= f.Progress.Size || f.departed() || f.Progress.HP[f.Leader] <= 0 {
		return false
	}
	id := f.Lineup[f.Leader]
	return f.heroLevel(id) >= f.kiln.Measure.Quest.Level && f.done(f.kiln.forHero(id).ID) && f.tradeLevel(f.kiln.pattern.Profession) >= f.kiln.Measure.Rank
}

func (f *fieldSession) measureActive() bool {
	m := &f.kiln.Measure
	return f.Marks["accepted:"+m.Quest.ID] > 0 && !f.done(m.Quest.ID) && f.Marks[m.Quest.Event] < m.Quest.Goal && f.measureGate() && f.measureSmith()
}

func (f *fieldSession) appendMeasure(book []questDef) []questDef {
	if !f.measureGate() {
		return book
	}
	m := &f.kiln.Measure
	q := m.Quest
	r := f.kiln.pattern
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		q.Coda = m.Installed[min(2, max(1, f.Marks[choirRoof]))-1]
		if !f.done(q.ID) && f.bagFull(companyBag) {
			q.ReadyLine += " " + m.Blocked
		}
	case !f.measureSmith():
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", m.Training
	case f.Marks[q.Event] == 1:
		q.Objective = m.Work
		switch {
		case f.count(m.Stone) < m.Quantity:
			q.To = f.ingredientSite(m.Stone).ID
			q.Objective = fmt.Sprintf(m.StoneHint, f.count(m.Stone), m.Quantity)
		case f.count(r.Output) == 0:
			q.To, q.Objective = f.kiln.Quest.To, m.Smelt
			if f.count(f.economy.Specialties[f.kiln.Mining].Rare) == 0 {
				f.tradeOrderLead(&q, f.kiln.Mining, f.kiln.Sample)
			} else if f.count(f.kiln.Iron) < r.Needs[f.kiln.Iron] {
				q.To, q.Objective, q.lessonIngredient = f.kiln.Vendor, f.kiln.Purchase, f.kiln.Iron
			} else {
				q.lessonRecipe = r.ID
			}
		}
	}
	return append(book, q)
}

func (f *fieldSession) measureClaims(add func(string, questDef, string, int)) {
	m := &f.kiln.Measure
	if f.Marks["accepted:"+m.Quest.ID] > 0 && !f.done(m.Quest.ID) && f.Marks[m.Quest.Event] < m.Quest.Goal {
		add(m.Stone, m.Quest, "", m.Quantity)
		r := f.kiln.pattern
		if f.count(r.Output) > 0 {
			add(r.Output, m.Quest, "", 1)
			return
		}
		recipe := ""
		if f.measureActive() && f.near(f.place(f.kiln.Quest.To)) {
			recipe = r.ID
			if len(f.craftOrders("craft:"+r.ID)) > 0 {
				recipe = "keep:" + r.ID
			}
		}
		for item, n := range r.Needs {
			add(item, m.Quest, recipe, n)
		}
	}
}

func (f *fieldSession) measureCard() *councilCard {
	site := f.place(f.kiln.Post)
	if !f.near(site) || f.inBattle() {
		return nil
	}
	m := &f.kiln.Measure
	q := m.Quest
	id := f.Lineup[f.Leader]
	c := &councilCard{Name: site.Name, HeroID: id, Quest: q.Name}
	token := q.Event + ":" + id + ":"
	if f.Marks[q.Event] == 0 {
		c.Clue = m.Assay
		c.Question = m.Stamps[min(2, max(1, f.Marks[mintWages]))-1]
		if f.Marks["retry:"+q.ID] != 0 {
			c.Clue = m.Retry
		}
		for i, label := range m.Answers {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%spurse:%d", token, i+1), Label: label})
		}
		return c
	}
	bar := f.kiln.pattern.Output
	c.Clue = m.Offer
	if f.count(m.Stone) < m.Quantity || f.count(bar) == 0 {
		c.Question = m.Smelt + " " + fmt.Sprintf(m.StoneHint, f.count(m.Stone), m.Quantity)
		return c
	}
	review, warn := f.supplyRisk(q.ID, map[string]int{m.Stone: m.Quantity, bar: 1})
	c.Question = warn
	c.Replies = []answer{{ID: fmt.Sprintf("%spivot:%d:%d%s", token, f.count(bar), f.count(m.Stone), review), Label: m.Confirm}}
	return c
}

func (f *fieldSession) measureReply(action string) {
	c := f.measureCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID })
	if i < 0 {
		return
	}
	m := &f.kiln.Measure
	q := m.Quest
	if f.Marks[q.Event] == 0 {
		if i+1 != min(2, max(1, f.Marks[mintWages])) {
			f.Marks["retry:"+q.ID] = 1
			f.Progress.Message = m.Retry
			f.dirty = true
			return
		}
		f.questItem(q.Event, 1)
		f.Progress.Message = m.Work
		return
	}
	f.take(f.kiln.pattern.Output, 1)
	f.take(m.Stone, m.Quantity)
	f.questItem(q.Event, 1)
	f.practice(f.kiln.pattern.Profession, 1)
	f.craftEvent(f.kiln.pattern.Profession)
	f.detourHost = ""
	f.Progress.Message = q.ReturnNote
}

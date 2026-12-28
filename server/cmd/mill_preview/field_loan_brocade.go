package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type loanBrocadeOrder struct {
	tradeOrder
	Arrow, Cloth, Shop, Buy, PriceHint, Paid, Ink, Source, Visit, Offer, Swap, Mismatch, Cancel, Seal string
	Price                                                                                             int
	Choices                                                                                           []struct{ Name, Clue, Pattern, Preview, Effect string }
}

func (f *fieldSession) checkLoanBrocade() error {
	l := &f.studiesB.braid
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	r := l.pattern
	i := slices.IndexFunc(f.economy.Recipes, func(other fieldRecipe) bool { return other.ID == l.Arrow })
	if i < 0 || r.fittedOutput.Slot != "ring_1" || len(r.Needs) != 2 || r.Needs[l.Cloth] != 1 || r.Needs[f.inkLesson.ink.Output] != 1 || f.material(l.Cloth).ID == "" || l.Price <= f.material(l.Cloth).Value {
		return fmt.Errorf("invalid loaned ring")
	}
	arrow := f.economy.Recipes[i]
	if arrow.fittedOutput == nil || arrow.fittedOutput.Role == r.fittedOutput.Role || arrow.fittedOutput.Slot != r.fittedOutput.Slot || arrow.Station != r.Station || arrow.Level != r.Level || arrow.Profession != r.Profession || !maps.Equal(arrow.Needs, r.Needs) {
		return fmt.Errorf("invalid brocade pairing")
	}
	if len(l.Choices) != 2 || l.Shop == "" || l.Paid == "" || l.Ink == "" || l.Visit == "" || l.Offer == "" || l.Swap == "" || l.Mismatch == "" || l.Cancel == "" || l.Seal == "" || !strings.Contains(l.Buy, "%d") || !strings.Contains(l.PriceHint, "%d") || !strings.Contains(l.Source, "%d") {
		return fmt.Errorf("missing brocade directions")
	}
	for _, choice := range l.Choices {
		if choice.Name == "" || choice.Clue == "" || choice.Pattern == "" || choice.Preview == "" || f.economy.Effects[choice.Effect].Duration <= 0 {
			return fmt.Errorf("invalid ferry blessing")
		}
	}
	return nil
}

func (f *fieldSession) brocadeSupplier(q questDef) bool {
	l := &f.studiesB.braid
	return q.ID != "" && f.done(q.ID) && f.count(l.Cloth) == 0 && f.tradeLevel(l.pattern.Profession) >= l.pattern.Level
}

func (f *fieldSession) brocadeQuote(q questDef) string {
	return fmt.Sprintf("cloth:%d:%d:%d", f.studiesB.braid.Price, f.Gold, f.Marks["broker:"+q.ID])
}

func (f *fieldSession) crossingBraid(activate bool) string {
	l := &f.studiesB.braid
	if len(f.rules.Levels) < l.Quest.Level || f.Marks["ferry_dawn"] >= f.provisionDay() {
		return ""
	}
	q := l.forHero(f.Lineup[f.Leader])
	n := f.Marks["loan:"+q.ID]
	if !f.done(q.ID) || n < 1 || n > len(l.Choices) {
		return ""
	}
	name := l.Choices[n-1].Effect
	effect := f.economy.Effects[name]
	if activate {
		if f.Buffs == nil {
			f.Buffs = map[string]float64{}
		}
		f.Buffs[name] = max(f.Buffs[name], f.Elapsed+effect.Duration)
		f.Marks["ferry_dawn"] = f.provisionDay()
		f.dirty = true
	}
	return fmt.Sprintf(" · %s · %s · %.0fs", name, (gearStats{effect.Power, effect.Armor, effect.Mana}).label(), effect.Duration)
}

func (f *fieldSession) appendLoanBrocade(book []questDef) []questDef {
	l := &f.studiesB.braid
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if n := f.Marks["loan:"+q.ID]; n >= 1 && n <= 2 {
			q.Benefit = l.Choices[n-1].Preview
		}
	case !ok:
		if f.Marks["accepted:"+q.ID] == 0 {
			return book
		}
		q.To, q.Objective = "camp", l.Training
	case f.Marks[q.Event] == 0:
		q.To = l.Post
	case f.count(f.inkLesson.ink.Output) < 1:
		q.lessonRecipe = f.inkLesson.Recipe
		q.Objective = l.Ink
	case f.count(l.Cloth) < 1:
		q.To, q.Objective = f.inkLesson.End, fmt.Sprintf(l.Source, l.Price)
	default:
		q.To, q.Objective = l.Post, l.Visit
	}
	return append(book, q)
}
func (f *fieldSession) brocadeOption(site fieldSite) (option, bool) {
	l := &f.studiesB.braid
	if _, ok := f.tradeOrderAt(&l.tradeOrder); !ok {
		return option{}, false
	}
	return option{ID: site.ID, Label: l.Visit}, true
}
func (f *fieldSession) brocadeCard() *councilCard {
	l := &f.studiesB.braid
	post := f.place(l.Post)
	if _, ok := f.brocadeOption(post); !ok || f.detourHost != l.Post || !f.near(post) {
		return nil
	}
	hero := f.Lineup[f.Leader]
	q := l.forHero(hero)
	c := &councilCard{Name: post.Name, Quest: q.Name, HeroID: hero}
	n := f.Marks["loan:"+q.ID]
	id := fmt.Sprintf("%s:%d:%d:", q.Event, n, f.Marks["trace:"+q.ID])
	add := func(key, label string) { c.Replies = append(c.Replies, answer{ID: id + key, Label: label}) }
	if n < 0 || n > len(l.Choices) {
		return nil
	}
	if n == 0 {
		c.Clue = l.Offer
		for i, choice := range l.Choices {
			add(fmt.Sprint(i), choice.Name)
		}
		return c
	}
	choice := l.Choices[n-1]
	c.Clue = choice.Clue
	if f.Marks["preview:"+q.ID] != 0 {
		c.Clue = choice.Preview
		add("cancel", l.Cancel)
		if f.stocked(l.pattern) {
			token, warning := f.supplyRisk(q.ID, l.pattern.Needs)
			c.Question = warning
			add("seal"+token, l.Seal)
		} else if f.count(l.Cloth) == 0 {
			c.Question = fmt.Sprintf(l.Source, l.Price)
		} else {
			c.Question = l.Ink
		}
		return c
	}
	for i, braid := range l.Choices {
		add(fmt.Sprint(i), braid.Pattern)
	}
	add("swap", l.Swap)
	return c
}
func (f *fieldSession) brocadeReply(action string) {
	c := f.brocadeCard()
	if c == nil {
		return
	}
	i := slices.IndexFunc(c.Replies, func(a answer) bool { return "reply:"+a.ID == action })
	if i < 0 {
		return
	}
	l := &f.studiesB.braid
	q := l.forHero(c.HeroID)
	key, preview := "loan:"+q.ID, "preview:"+q.ID
	n := f.Marks[key]
	f.questItem("trace:"+q.ID, 1)
	switch {
	case n == 0:
		f.questItem(key, i+1)
		f.questItem(q.Event, 1)
		f.detourHost = ""
		f.Progress.Message = l.Choices[i].Clue
	case f.Marks[preview] > 0:
		delete(f.Marks, preview)
		if i == 0 {
			return
		}
		for item, count := range l.pattern.Needs {
			f.take(item, count)
		}
		f.practice(l.pattern.Profession, 1)
		f.questItem(q.Event, 1)
		f.detourHost = ""
		f.Progress.Message = q.ReturnNote
	case i == 2:
		f.Marks[key] = 3 - n
		f.Progress.Message = l.Choices[2-n].Clue
	case i+1 != n:
		f.Progress.Message = l.Mismatch
	default:
		f.questItem(preview, 1)
	}
}

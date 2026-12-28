package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type inkLesson struct {
	Quest                                                                                                       questDef
	Vendor, Recipe, Start, End, Training, Shop, Replace, Trace, Prompt, Confirm, Opened, Cross, Crack, Question string
	Materials                                                                                                   []string
	Choices                                                                                                     []struct{ Effect, Label, Result string }
	ink                                                                                                         fieldRecipe
}

func (f *fieldSession) initInkLesson(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_ink_lesson.json"))
	if err != nil {
		return err
	}
	l := &f.inkLesson
	if err = json.Unmarshal(data, l); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"ink_lesson", data}); err != nil {
		return err
	}
	q := l.Quest
	if q.ID == "" || q.Name == "" || q.Goal != 3 || q.Level < 1 || q.Gold < 0 || q.XP <= 0 || q.Campaign || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || f.place(l.Vendor).Kind != "merchant" || l.Training == "" || l.Shop == "" || l.Replace == "" || l.Trace == "" || l.Prompt == "" || l.Confirm == "" || l.Opened == "" || l.Cross == "" || l.Crack == "" || l.Question == "" {
		return fmt.Errorf("invalid ink lesson %q", q.ID)
	}
	if l.Start == l.End || len(l.Choices) != 2 || l.Choices[0].Effect == l.Choices[1].Effect {
		return fmt.Errorf("invalid ferry ward %q", q.ID)
	}
	for _, id := range []string{l.Start, l.End} {
		if !strings.HasPrefix(id, "ward_marker_") || f.place(id).Kind != "ward_marker" {
			return fmt.Errorf("invalid mooring %q", id)
		}
	}
	return nil
}

func (f *fieldSession) checkInkLesson() error {
	l := &f.inkLesson
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	if i < 0 {
		return fmt.Errorf("missing ink recipe %q", l.Recipe)
	}
	l.ink = f.economy.Recipes[i]
	r := l.ink
	if r.Level != 1 || r.Profession != f.economy.Artificer || f.place(l.Quest.To).Kind != r.Station || len(l.Materials) != 2 || l.Materials[0] == l.Materials[1] || len(r.Needs) != 2 || f.material(r.Output).ID == "" {
		return fmt.Errorf("invalid ink recipe %q", l.Recipe)
	}
	for _, id := range l.Materials {
		if _, ok := f.ask(f.economy.Exchange.Markets[l.Vendor], id); !ok || r.Needs[id] != 1 || len(f.economy.valeSources[id]) == 0 {
			return fmt.Errorf("missing ink ingredient %q", id)
		}
	}
	for _, choice := range l.Choices {
		if choice.Label == "" || choice.Result == "" || f.economy.Effects[choice.Effect].Duration <= 0 {
			return fmt.Errorf("invalid ferry rune %q", choice.Effect)
		}
	}
	return nil
}

func (l *inkLesson) forHero(hero string) questDef {
	q := l.Quest
	q.ID += "_" + hero
	q.Event = "ink:" + q.ID
	return q
}

func (f *fieldSession) inkQuest() (questDef, bool) {
	if !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return questDef{}, false
	}
	l := &f.inkLesson
	q := l.forHero(f.Lineup[f.Leader])
	return q, f.activeLevel() >= q.Level && f.tradeLevel(l.ink.Profession) >= l.ink.Level
}

func (f *fieldSession) appendInkLesson(book []questDef) []questDef {
	q, ok := f.inkQuest()
	if q.Event == "" || !ok && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	l := &f.inkLesson
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		q.To, q.Objective = l.Vendor, l.Training
	case f.Marks[q.Event] == 2:
		q.To, q.Objective = l.End, l.Cross
		if f.anchor().dist(f.place(l.Start).point) < f.anchor().dist(f.place(l.End).point) {
			q.To = l.Start
		}
	case f.Marks[q.Event] == 1 && f.count(l.ink.Output) > 0:
		q.To, q.Objective = l.Start, l.Trace
	default:
		q.lessonRecipe = l.Recipe
		for _, id := range l.Materials {
			if f.count(id) > 0 {
				continue
			}
			q.lessonRecipe = ""
			site := f.ingredientSite(id)
			if f.hasProfession(f.economy.Nodes[site.ID].Profession) && f.Refill[site.ID] <= f.Elapsed {
				q.To, q.Objective = site.ID, f.harvestHint(site, id, 1)+" · "+site.Name
			} else {
				q.To, q.Objective, q.lessonIngredient = l.Vendor, f.material(id).Name, id
			}
			q.Objective += " · " + l.Shop
			break
		}
		if f.Marks[q.Event] == 1 {
			q.Description = l.Replace + " " + q.Description
		}
	}
	return append(book, q)
}

func (f *fieldSession) inkClaims(add func(string, questDef, string, int)) {
	l := &f.inkLesson
	owner, ok := f.inkQuest()
	for _, h := range f.heroes {
		q := l.forHero(h.ID)
		if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] >= 2 {
			continue
		}
		if f.Marks[q.Event] == 1 && f.count(l.ink.Output) > 0 {
			add(l.ink.Output, q, "", 1)
			continue
		}
		recipe := ""
		if ok && owner.ID == q.ID {
			recipe = l.Recipe
			if len(f.craftOrders("craft:"+recipe)) > 0 {
				recipe = "keep:" + recipe
			}
		}
		for item, n := range l.ink.Needs {
			add(item, q, recipe, n)
		}
	}
}

func (f *fieldSession) inkCraft(r fieldRecipe) {
	if r.ID != f.inkLesson.Recipe {
		return
	}
	q, ok := f.inkQuest()
	if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 0 {
		f.questItem(q.Event, 1)
	}
}

func (f *fieldSession) inkOption(site fieldSite) (option, bool) {
	l := &f.inkLesson
	q, ok := f.inkQuest()
	if q.Event == "" || site.ID != l.Start && site.ID != l.End {
		return option{}, false
	}
	active := ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID)
	if active && site.ID == l.Start && f.Marks[q.Event] == 1 && f.count(l.ink.Output) > 0 {
		return option{ID: site.ID, Label: l.Trace}, true
	}
	if active && site.ID == l.End && f.Marks[q.Event] == 2 {
		return option{ID: site.ID, Label: l.Question}, true
	}
	return option{ID: site.ID, Label: site.Name}, f.Marks["mooring:"+l.Quest.ID] > 0
}

func (f *fieldSession) visitInk(site fieldSite) {
	if _, ok := f.inkOption(site); !ok || !f.near(site) || f.inBattle() {
		return
	}
	f.detourHost = site.ID
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (f *fieldSession) inkCard() *councilCard {
	site := f.place(f.detourHost)
	if _, ok := f.inkOption(site); !ok || !f.near(site) || f.inBattle() {
		return nil
	}
	l := &f.inkLesson
	q, ok := f.inkQuest()
	c := &councilCard{Quest: q.Name, Name: site.Name, HeroID: f.Lineup[f.Leader]}
	add := func(id, label string) {
		c.Replies = append(c.Replies, answer{ID: q.Event + ":" + site.ID + ":" + id, Label: label})
	}
	if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) {
		switch {
		case site.ID == l.Start && f.Marks[q.Event] == 1 && f.count(l.ink.Output) > 0:
			c.Clue = l.Prompt
			token, warning := f.supplyRisk(q.ID, map[string]int{l.ink.Output: 1})
			c.Question = warning
			add("restore"+token, l.Confirm)
		case site.ID == l.End && f.Marks[q.Event] == 2:
			c.Clue, c.Question = l.Crack, l.Question
			for _, choice := range l.Choices {
				e := f.economy.Effects[choice.Effect]
				add(choice.Effect, fmt.Sprintf("%s · %s · %.0fs", choice.Label, (gearStats{e.Power, e.Armor, e.Mana}).label(), e.Duration))
			}
		}
	}
	if f.Marks["mooring:"+l.Quest.ID] > 0 {
		dest := l.End
		if site.ID == l.End {
			dest = l.Start
		}
		if c.Clue == "" {
			c.Clue = l.Opened
		}
		add("sail", "Sail to "+f.place(dest).Name+" · Free"+f.crossingBraid(false))
		if site.ID == l.End && f.brocadeSupplier(q) {
			b := &f.studiesB.braid
			c.Clue += " " + b.Shop
			if f.Gold >= b.Price {
				add(f.brocadeQuote(q), fmt.Sprintf(b.Buy, b.Price))
			} else {
				c.Question = fmt.Sprintf(b.PriceHint, b.Price)
			}
		}
	}
	return c
}

func (f *fieldSession) inkReply(c *councilCard, action string) {
	if c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	l := &f.inkLesson
	q, ok := f.inkQuest()
	site := f.detourHost
	verb, valid := strings.CutPrefix(action, "reply:"+q.Event+":"+site+":")
	if !valid {
		return
	}
	f.detourHost = ""
	if site == l.End && f.brocadeSupplier(q) && verb == f.brocadeQuote(q) {
		b := &f.studiesB.braid
		if f.Gold >= b.Price && f.near(f.place(site)) && !f.inBattle() {
			f.Gold -= b.Price
			f.give(b.Cloth, 1)
			f.questItem("broker:"+q.ID, 1)
			f.Progress.Message = b.Paid
		}
		return
	}
	if verb == "sail" {
		dest := l.End
		if site == l.End {
			dest = l.Start
		}
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = "Arrived at " + f.place(dest).Name + f.crossingBraid(true)
		return
	}
	if !ok {
		return
	}
	if site == l.Start && f.take(l.ink.Output, 1) {
		f.Marks["mooring:"+l.Quest.ID] = 1
		f.questItem(q.Event, 1)
		f.practice(l.ink.Profession, 1)
		f.Progress.Message = l.Opened + " " + l.Cross
		return
	}
	for i, choice := range l.Choices {
		if verb != choice.Effect {
			continue
		}
		f.Marks["ward:"+q.ID] = i + 1
		f.questItem(q.Event, 1)
		f.practice(l.ink.Profession, 1)
		if f.Buffs == nil {
			f.Buffs = map[string]float64{}
		}
		f.Buffs[verb] = max(f.Buffs[verb], f.Elapsed+f.economy.Effects[verb].Duration)
		f.Progress.Message = choice.Result + " " + q.ReturnNote
		return
	}
}

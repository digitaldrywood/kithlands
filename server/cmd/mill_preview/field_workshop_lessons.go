package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type workshopLessons struct{ Orders []workshopLesson }

type workshopLesson struct {
	Vendor, Shop, Source, Lead                                                string
	Quest                                                                     questDef
	Recipe, Training, Replace, Post, Direction, Clue, Confirm, Result, Reward string
	Materials                                                                 []struct {
		Item  string
		Sites []string
	}
	pattern fieldRecipe
}

func (f *fieldSession) initWorkshopLessons(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_workshop_lessons.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &f.workshopLessons); err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{"workshop_lessons", data})
}

func (f *fieldSession) checkWorkshopLessons() error {
	seen := map[string]bool{}
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		q := l.Quest
		steps := 2
		if l.Source != "" {
			steps++
			if l.Lead == "" || f.economy.Nodes[l.Source].Item == "" || f.place(l.Source).ID == "" {
				return fmt.Errorf("missing workshop field lead %q", l.Source)
			}
		}
		if q.ID == "" || seen[q.ID] || seen[l.Post] || seen[l.Recipe] || q.Name == "" || q.Goal != steps || q.Level < 1 || q.Level > len(f.rules.Levels) || q.Gold < 0 || q.XP <= 0 || q.Campaign || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || !strings.HasPrefix(l.Post, "order_post_") || f.place(l.Post).Kind != "work_order" || l.Training == "" || l.Replace == "" || l.Direction == "" || l.Clue == "" || l.Confirm == "" || l.Result == "" || l.Reward != "" && f.material(l.Reward).ID == "" {
			return fmt.Errorf("invalid workshop order %q", q.ID)
		}
		seen[q.ID], seen[l.Post], seen[l.Recipe] = true, true, true
		j := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
		if j < 0 {
			return fmt.Errorf("missing workshop recipe %q", l.Recipe)
		}
		l.pattern = f.economy.Recipes[j]
		r := l.pattern
		if r.Level != 1 || f.place(q.To).Kind != r.Station || len(l.Materials) != len(r.Needs) || f.material(r.Output).ID == "" {
			return fmt.Errorf("invalid workshop recipe %q", r.ID)
		}
		used := map[string]bool{}
		for _, m := range l.Materials {
			if r.Needs[m.Item] < 1 || used[m.Item] || len(m.Sites) == 0 {
				return fmt.Errorf("invalid workshop material %q", m.Item)
			}
			used[m.Item] = true
			if l.Vendor != "" {
				if _, ok := f.ask(f.economy.Exchange.Markets[l.Vendor], m.Item); !ok || f.place(l.Vendor).Kind != "merchant" || l.Shop == "" {
					return fmt.Errorf("missing workshop supplier %q", l.Vendor)
				}
			}
			for _, id := range m.Sites {
				n := f.economy.Nodes[id]
				if f.place(id).ID == "" || n.Item != m.Item && !(m.Item == f.economy.Woodlot.Yield && f.woodSource(n.Item)) {
					return fmt.Errorf("invalid workshop source %q", id)
				}
			}
		}
	}
	return nil
}

func (l *workshopLesson) forHero(hero string) questDef {
	q := l.Quest
	q.ID += "_" + hero
	q.Event = "work_order:" + q.ID
	return q
}

func (f *fieldSession) workshopQuest(l *workshopLesson) (questDef, bool) {
	if !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return questDef{}, false
	}
	q := l.forHero(f.Lineup[f.Leader])
	return q, f.activeLevel() >= q.Level && f.tradeLevel(l.pattern.Profession) >= l.pattern.Level
}

func (f *fieldSession) appendWorkshopLessons(book []questDef) []questDef {
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		q, ok := f.workshopQuest(l)
		if q.Event == "" || !ok && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
			continue
		}
		r := l.pattern
		switch {
		case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
			q.To, q.Objective = q.NPC, q.ReturnNote
		case !ok:
			q.To, q.Objective = q.NPC, l.Training
		case f.Marks[q.Event] == 2:
			q.To, q.Objective, q.Description = l.Source, l.Lead, l.Result
			if f.Refill[l.Source] > f.Elapsed {
				q.Objective += " · " + f.harvestHint(f.place(l.Source), f.economy.Nodes[l.Source].Item, 1)
			}
		case f.Marks[q.Event] == 1 && f.count(r.Output) > 0:
			q.To, q.Objective = l.Post, l.Direction
		default:
			q.lessonRecipe = l.Recipe
			for _, m := range l.Materials {
				missing := r.Needs[m.Item] - f.count(m.Item)
				if missing <= 0 {
					continue
				}
				site := f.place(m.Sites[0])
				for _, id := range m.Sites[1:] {
					if f.Refill[site.ID] > f.Elapsed && f.Refill[id] < f.Refill[site.ID] {
						site = f.place(id)
					}
				}
				q.To, q.Objective, q.lessonRecipe = site.ID, f.harvestHint(site, m.Item, missing)+" · "+site.Name, ""
				if l.Vendor != "" && (f.Refill[site.ID] > f.Elapsed || site.ID == "mint" && f.Progress.Picked) {
					q.To, q.Objective, q.lessonIngredient = l.Vendor, l.Shop, m.Item
				}
				break
			}
			if f.Marks[q.Event] == 1 {
				q.Description = l.Replace + " " + q.Description
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) workshopClaims(add func(string, questDef, string, int)) {
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		owner, ok := f.workshopQuest(l)
		for _, h := range f.heroes {
			q := l.forHero(h.ID)
			if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] >= 2 {
				continue
			}
			if f.Marks[q.Event] == 1 && f.count(l.pattern.Output) > 0 {
				add(l.pattern.Output, q, "", 1)
				continue
			}
			recipe := ""
			if ok && owner.ID == q.ID {
				recipe = l.Recipe
				if len(f.craftOrders("craft:"+recipe)) > 0 {
					recipe = "keep:" + recipe
				}
			}
			for item, n := range l.pattern.Needs {
				add(item, q, recipe, n)
			}
		}
	}
}

func (f *fieldSession) workshopCraft(r fieldRecipe) {
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if r.ID != l.Recipe {
			continue
		}
		q, ok := f.workshopQuest(l)
		if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 0 {
			f.questItem(q.Event, 1)
		}
	}
}

func (f *fieldSession) workshopAt(id string) (*workshopLesson, questDef) {
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if l.Post != id {
			continue
		}
		q, ok := f.workshopQuest(l)
		if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 1 && f.count(l.pattern.Output) > 0 {
			return l, q
		}
	}
	return nil, questDef{}
}

func (f *fieldSession) workshopOption(site fieldSite) (option, bool) {
	l, _ := f.workshopAt(site.ID)
	if l == nil {
		return option{}, false
	}
	return option{ID: site.ID, Label: l.Direction}, true
}

func (f *fieldSession) visitWorkshop(site fieldSite) {
	if _, ok := f.workshopOption(site); !ok || !f.near(site) || f.inBattle() {
		return
	}
	f.detourHost = site.ID
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (f *fieldSession) workshopCard() *councilCard {
	l, q := f.workshopAt(f.detourHost)
	if l == nil || f.inBattle() || !f.near(f.place(l.Post)) {
		return nil
	}
	token, warning := f.supplyRisk(q.ID, map[string]int{l.pattern.Output: 1})
	return &councilCard{Quest: q.Name, Name: f.place(l.Post).Name, HeroID: f.Lineup[f.Leader], Clue: l.Clue, Question: warning, Replies: []answer{{ID: q.Event + token, Label: l.Confirm}}}
}

func (f *fieldSession) workshopReply(c *councilCard, action string) {
	if c == nil || len(c.Replies) != 1 || action != "reply:"+c.Replies[0].ID {
		return
	}
	l, q := f.workshopAt(f.detourHost)
	if l == nil || !f.take(l.pattern.Output, 1) {
		return
	}
	f.detourHost = ""
	f.questItem(q.Event, 1)
	f.practice(l.pattern.Profession, 1)
	f.events = append(f.events, fieldEvent{Kind: "inspect", Target: l.Post})
	if l.Reward != "" {
		f.give(l.Reward, 1)
	}
	f.Progress.Message = l.Result
	if l.Source != "" {
		f.Progress.Message += " " + l.Lead
	} else {
		f.Progress.Message += " " + q.ReturnNote
	}
}

func (f *fieldSession) workshopFind(site string) {
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if l.Source != site || site == "" {
			continue
		}
		q, ok := f.workshopQuest(l)
		if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == 2 {
			f.questItem(q.Event, 1)
			f.Progress.Message += " · " + q.ReturnNote
		}
	}
}

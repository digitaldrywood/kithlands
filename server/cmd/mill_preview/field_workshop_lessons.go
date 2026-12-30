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
	Discovery *struct {
		Prior, Recipe, Wrong, Retry, OtherWard string
		Practice                               bool
	}
	unlock                                                                    fieldRecipe
	Farm                                                                      *farmOrder
	Recovery                                                                  *struct{ Site, Lead, Clue, Confirm, Item, Wrong, Retry string }
	Vendor, Shop, Source, Lead, Spare                                         string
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
		steps := l.craftStage() + 2
		if l.Farm != nil {
			steps += 2
			if err := f.checkFarmOrder(l); err != nil {
				return err
			}
		}
		if r := l.Recovery; r != nil {
			if !strings.HasPrefix(r.Site, "order_post_") || r.Site == l.Post || seen[r.Site] || f.place(r.Site).Kind != "work_order" || r.Lead == "" || r.Clue == "" || r.Confirm == "" || r.Wrong == "" || r.Retry == "" || f.material(r.Item).ID == "" || l.Source != "" {
				return fmt.Errorf("invalid pattern recovery %q", q.ID)
			}
			seen[r.Site] = true
		}
		if l.Source != "" {
			steps++
			if l.Lead == "" || f.economy.Nodes[l.Source].Item == "" || f.place(l.Source).ID == "" {
				return fmt.Errorf("missing workshop field lead %q", l.Source)
			}
		}
		if seen[l.Recipe] {
			if l.Discovery == nil || l.Spare == "" || !slices.ContainsFunc(f.workshopLessons.Orders[:i], func(prior workshopLesson) bool {
				return prior.Quest.ID == l.Discovery.Prior && prior.Recipe == l.Recipe && prior.Spare != ""
			}) {
				return fmt.Errorf("unrelated repeat workshop recipe %q", l.Recipe)
			}
		}
		if q.ID == "" || seen[q.ID] || seen[l.Post] || q.Name == "" || q.Goal != steps || q.Level < 1 || q.Level > len(f.rules.Levels) || q.Gold < 0 || q.XP <= 0 || q.Campaign || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || !strings.HasPrefix(l.Post, "order_post_") || f.place(l.Post).Kind != "work_order" || l.Training == "" || l.Recovery == nil && l.Replace == "" || l.Direction == "" || l.Clue == "" || l.Confirm == "" || l.Result == "" || l.Reward != "" && f.material(l.Reward).ID == "" {
			return fmt.Errorf("invalid workshop order %q", q.ID)
		}
		seen[q.ID], seen[l.Post], seen[l.Recipe] = true, true, true
		j := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
		if j < 0 {
			return fmt.Errorf("missing workshop recipe %q", l.Recipe)
		}
		l.pattern = f.economy.Recipes[j]
		if l.Discovery != nil {
			if err := f.bindWorkshopDiscovery(l); err != nil {
				return err
			}
		}
		r := l.pattern
		validOutput := f.material(r.Output).ID != ""
		if recovery := l.Recovery; recovery != nil {
			validOutput = r.pattern != nil && r.fittedOutput != nil && r.Needs[recovery.Item] > 0
		}
		if r.Level != 1 || f.place(q.To).Kind != r.Station || len(l.Materials) != len(r.Needs) || !validOutput {
			return fmt.Errorf("invalid workshop recipe %q", r.ID)
		}
		used := map[string]bool{}
		for _, m := range l.Materials {
			if r.Needs[m.Item] < 1 || used[m.Item] || len(m.Sites) == 0 && l.Vendor == "" {
				return fmt.Errorf("invalid workshop material %q", m.Item)
			}
			used[m.Item] = true
			if l.Vendor != "" && m.Item != f.economy.Woodlot.Yield && (l.Recovery == nil || l.Recovery.Item != m.Item) {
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

func (l *workshopLesson) craftStage() int {
	if l.Recovery != nil {
		return 1
	}
	return 0
}

func (f *fieldSession) workshopReady(l *workshopLesson) bool {
	if l.Recovery != nil {
		return true
	}
	held := f.count(l.delivery())
	return held >= 1 && (l.Spare == "" || held >= 2)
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
	hero := f.Lineup[f.Leader]
	q := l.forHero(hero)
	if d := l.Discovery; d != nil {
		rank := l.unlock.Level
		if d.Practice {
			rank = l.pattern.Level
		}
		return q, f.done(d.Prior+"_"+hero) && f.heroLevel(hero) >= q.Level && f.tradeLevel(l.pattern.Profession) >= rank
	}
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
		if l.Farm != nil && ok && !f.done(q.ID) && f.farmOrderDirections(l, &q) {
			book = append(book, q)
			continue
		}
		switch {
		case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
			q.To, q.Objective = q.NPC, q.ReturnNote
		case !ok:
			q.To, q.Objective = q.NPC, l.Training
		case l.Recovery != nil && f.Marks[q.Event] == 0:
			q.To, q.Objective = l.Recovery.Site, l.Recovery.Lead
		case l.Source != "" && f.Marks[q.Event] == 2:
			q.To, q.Objective, q.Description = l.Source, l.Lead, l.Result
			if f.Refill[l.Source] > f.Elapsed {
				item := f.economy.Nodes[l.Source].Item
				if l.pattern.Profession == f.economy.Woodlot.Trade {
					item = f.economy.Woodlot.Yield
				}
				q.Objective += " · " + f.harvestHint(f.place(l.Source), item, 1)
			}
		case f.Marks[q.Event] == l.handoffStage() && f.workshopReady(l):
			q.To, q.Objective = l.Post, l.Direction
		default:
			q.lessonRecipe = l.Recipe
			if l.Spare != "" && f.Marks[q.Event] == 1 && f.count(r.Output) == 1 {
				q.Objective = l.Spare
			}
			for _, m := range l.Materials {
				missing := r.Needs[m.Item] - f.count(m.Item)
				if missing <= 0 {
					continue
				}
				if len(m.Sites) == 0 {
					q.To, q.Objective, q.lessonIngredient, q.lessonRecipe = l.Vendor, l.Shop, m.Item, ""
					break
				}
				site := f.place(m.Sites[0])
				for _, id := range m.Sites[1:] {
					if f.Refill[site.ID] > f.Elapsed && f.Refill[id] < f.Refill[site.ID] {
						site = f.place(id)
					}
				}
				q.To, q.Objective, q.lessonRecipe = site.ID, f.harvestHint(site, m.Item, missing)+" · "+site.Name, ""
				if l.Vendor != "" && m.Item != f.economy.Woodlot.Yield && (l.Recovery == nil || l.Recovery.Item != m.Item) && (!f.hasProfession(f.economy.Nodes[site.ID].Profession) || f.Refill[site.ID] > f.Elapsed || site.ID == "mint" && f.Progress.Picked) {
					q.To, q.Objective, q.lessonIngredient = l.Vendor, l.Shop, m.Item
				}
				break
			}
			if l.Recovery == nil && f.Marks[q.Event] == 1 {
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
			if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] < l.craftStage() || f.Marks[q.Event] >= q.Goal {
				continue
			}
			if l.Farm != nil && f.farmOrderClaims(l, q, owner.ID, add) {
				continue
			}
			if f.Marks[q.Event] >= 2 {
				continue
			}
			if l.Recovery == nil {
				heldForOrder := f.Marks[q.Event]
				if l.Spare != "" {
					heldForOrder++
				}
				if n := min(heldForOrder, f.count(l.pattern.Output)); n > 0 {
					add(l.pattern.Output, q, "", n)
				}
				if f.Marks[q.Event] == 1 && f.workshopReady(l) {
					continue
				}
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
		stage := l.craftStage()
		if l.Farm != nil && r.ID == l.Farm.Recipe {
			stage = 2
		} else if r.ID != l.Recipe {
			continue
		}
		q, ok := f.workshopQuest(l)
		if ok && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] == stage {
			f.questItem(q.Event, 1)
		}
	}
}

func (f *fieldSession) workshopAt(id string) (*workshopLesson, questDef) {
	for i := range f.workshopLessons.Orders {
		l := &f.workshopLessons.Orders[i]
		if l.Post != id && (l.Recovery == nil || l.Recovery.Site != id) {
			continue
		}
		q, ok := f.workshopQuest(l)
		if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
			continue
		}
		if l.Recovery != nil && l.Recovery.Site == id && f.Marks[q.Event] == 0 {
			return l, q
		}
		if l.Post == id && f.Marks[q.Event] == l.handoffStage() && f.workshopReady(l) {
			return l, q
		}
	}
	return nil, questDef{}
}

func (f *fieldSession) workshopOption(site fieldSite) (option, bool) {
	if f.journeymanPost(site.ID) {
		return f.kilnOption(site)
	}
	l, _ := f.workshopAt(site.ID)
	if l == nil {
		if q, ok := f.slingAt(site.ID); ok {
			lead := q.Objective
			if site.ID == f.leatherLesson.Sling.Miller {
				lead = f.leatherLesson.Sling.Repair
			}
			return option{ID: site.ID, Label: lead}, true
		}
		return option{}, false
	}
	if site.ID != l.Post {
		return option{ID: site.ID, Label: l.Recovery.Lead}, true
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
	if f.journeymanPost(f.detourHost) {
		return f.kilnCard()
	}
	l, q := f.workshopAt(f.detourHost)
	if l == nil {
		return f.slingCard()
	}
	if f.inBattle() || !f.near(f.place(f.detourHost)) {
		return nil
	}
	if r := l.Recovery; r != nil {
		c := &councilCard{Quest: q.Name, Name: f.place(f.detourHost).Name, HeroID: f.Lineup[f.Leader]}
		if f.detourHost == r.Site {
			c.Clue = r.Clue
			c.Replies = []answer{{ID: q.Event + ":copy", Label: r.Confirm}}
		} else {
			c.Clue = l.Clue
			c.Replies = []answer{{ID: q.Event + ":blue", Label: r.Wrong}, {ID: q.Event + ":red", Label: l.Confirm}}
			if f.Marks["retry:"+q.ID] > 0 {
				c.Question = r.Retry
			}
		}
		return c
	}
	token, warning := f.supplyRisk(q.ID, map[string]int{l.delivery(): 1})
	card := &councilCard{Quest: q.Name, Name: f.place(l.Post).Name, HeroID: f.Lineup[f.Leader], Clue: l.Clue, Question: warning, Replies: []answer{{ID: q.Event + token, Label: l.Confirm}}}
	if d := l.Discovery; d != nil {
		card.Replies = append(card.Replies, answer{ID: q.Event + ":inspect", Label: d.Wrong})
		if d.OtherWard != "" && f.Marks["ward:"+d.Prior+"_"+card.HeroID] == 2 {
			card.Clue = d.OtherWard
			card.Replies[0].Label, card.Replies[1].Label = card.Replies[1].Label, card.Replies[0].Label
			slices.Reverse(card.Replies)
		}
		if f.Marks["retry:"+q.ID] > 0 {
			card.Question = strings.TrimSpace(d.Retry + " " + warning)
		}
	}
	return card
}

func (f *fieldSession) workshopReply(c *councilCard, action string) {
	if f.journeymanPost(f.detourHost) {
		f.kilnReply(action)
		return
	}
	if c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	if f.slingReply(c, action) {
		return
	}
	l, q := f.workshopAt(f.detourHost)
	if l == nil {
		return
	}
	if r := l.Recovery; r != nil {
		if f.detourHost == r.Site {
			f.detourHost = ""
			f.Marks["recovered:"+l.Recipe] = 1
			f.questItem(q.Event, 1)
			f.give(r.Item, 1)
			f.Progress.Message = r.Confirm + " · " + q.Objective
			return
		}
		if action != "reply:"+q.Event+":red" {
			f.Marks["retry:"+q.ID] = 1
			f.dirty = true
			f.Progress.Message = r.Retry
			return
		}
	} else if d := l.Discovery; d != nil && action == "reply:"+q.Event+":inspect" {
		f.Marks["retry:"+q.ID] = 1
		f.dirty = true
		f.Progress.Message = d.Retry
		return
	} else if !f.take(l.delivery(), 1) {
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
	f.vaneCut(site)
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

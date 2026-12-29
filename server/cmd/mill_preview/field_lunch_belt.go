package main

import (
	"fmt"
	"slices"
	"strings"
)

type millSling struct {
	Quest                                              questDef
	Recipe, Post, Miller, Cure, Stock, Choice, Missing string
	Repair, Question, Retry, Settled                   string
	Answers                                            []string
	Routes                                             []slingRoute
	Correct, Seconds                                   int
	benefit                                            string
}

type slingRoute struct {
	Supply, Send, Source, Search, Found, Report string
}

func (s *millSling) forHero(id string) questDef {
	q := s.Quest
	q.ID += "_" + id
	q.Event = "work_order:" + q.ID
	return q
}

func (s *millSling) discoverySteps(f *fieldSession) []string {
	return []string{f.place(s.Quest.NPC).Name + " · " + s.Quest.PartyGuide, "First, " + f.leatherLesson.Quest.Name, fmt.Sprintf("Level %d · %s", s.Quest.Level, s.Quest.Name)}
}

func (f *fieldSession) checkSling() error {
	l := &f.leatherLesson
	s := &l.Sling
	q := s.Quest
	if q.ID != "mill_sling" || q.Goal != 3 || q.NPC != l.Quest.NPC || q.Level != 7 || q.XP < 1 || q.Gold < 0 || s.Seconds < 1 || len(s.Answers) != 2 || s.Correct < 0 || s.Correct >= len(s.Answers) || slices.Contains(s.Answers, "") || len(s.Routes) != 2 || s.Post == s.Miller || f.place(s.Post).Kind != "work_order" || f.place(s.Miller).Kind != "work_order" || slices.Contains([]string{q.Name, q.Description, q.Objective, q.Benefit, q.Coda, q.ReadyLine, q.ReturnNote, s.Cure, s.Stock, s.Choice, s.Missing, s.Repair, s.Question, s.Retry, s.Settled}, "") {
		return fmt.Errorf("invalid mill supply run %q", q.ID)
	}
	for i, r := range s.Routes {
		n := f.economy.Nodes[f.wild.Resources[r.Source]]
		if r.Supply != [2]string{"ration", "water"}[i] || f.rules.Supplies[r.Supply].Seconds <= s.Seconds || f.place(r.Source).Kind != "herbs" || n.Profession != "Herbalism" || r.Source == s.Routes[1-i].Source || slices.Contains([]string{r.Send, r.Search, r.Found, r.Report}, "") {
			return fmt.Errorf("invalid mill supply delivery %q", r.Supply)
		}
	}
	for i := range f.economy.Recipes {
		r := &f.economy.Recipes[i]
		if r.ID != s.Recipe {
			continue
		}
		if r.teacher != nil || r.pattern != nil || r.Level != 2 || r.Quality != 2 || r.Station != l.cure.Station || r.Profession != l.cure.Profession || r.fittedOutput == nil || r.fittedOutput.Slot != "waist" || r.Needs[l.cure.Output] != 2 || r.Description == "" {
			return fmt.Errorf("invalid mill belt %q", r.ID)
		}
		if err := f.checkSmithFits(*r); err != nil {
			return err
		}
		r.teacher = s
		s.benefit = r.Description
		r.Source = strings.Join(s.discoverySteps(f), " · ")
		return nil
	}
	return fmt.Errorf("missing mill belt %q", s.Recipe)
}

func (f *fieldSession) slingQuest() (questDef, bool) {
	q, ok := f.leatherQuest()
	if q.ID == "" || !f.done(q.ID) {
		return questDef{}, false
	}
	q = f.leatherLesson.Sling.forHero(f.Lineup[f.Leader])
	return q, ok && f.activeLevel() >= q.Level
}

func (s *millSling) route(f *fieldSession, q questDef) *slingRoute {
	n := f.Marks[q.Event+":sent"] - 1
	if n < 0 || n >= len(s.Routes) {
		return nil
	}
	return &s.Routes[n]
}

func (f *fieldSession) appendSling(book []questDef) []questDef {
	q, ok := f.slingQuest()
	if q.ID == "" || !ok && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	l := &f.leatherLesson
	s := &l.Sling
	n, r := f.progress(q), s.route(f, q)
	switch {
	case n >= q.Goal || f.done(q.ID):
		q.To, q.Objective = q.NPC, q.ReturnNote
		if r != nil {
			q.ReadyLine = r.Report + " " + q.ReadyLine
		}
	case !ok:
		q.To, q.Objective = l.Vendor, l.Training
	case n == 2:
		q.To, q.Objective = s.Miller, s.Repair
	case n == 1 && r != nil:
		q.To, q.Objective = r.Source, r.Search
	case f.count(l.cure.Output) == 0:
		q.To, q.Objective, q.lessonRecipe = l.Quest.To, s.Cure, l.Recipe
		for _, item := range l.Ingredients {
			if f.count(item) < l.cure.Needs[item] {
				q.To, q.lessonIngredient, q.lessonRecipe = l.Vendor, item, ""
				break
			}
		}
	case f.count(s.Routes[0].Supply) == 0 && f.count(s.Routes[1].Supply) == 0:
		q.To, q.Objective = l.Vendor, s.Stock
	default:
		q.To = s.Post
	}
	return append(book, q)
}

func (f *fieldSession) slingAt(id string) (questDef, bool) {
	l := &f.leatherLesson
	s := &l.Sling
	if id != s.Post && id != s.Miller {
		return questDef{}, false
	}
	q, ok := f.slingQuest()
	if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return questDef{}, false
	}
	n := f.progress(q)
	return q, id == s.Miller && n == 2 || id == s.Post && n == 0 && f.count(l.cure.Output) > 0 && (f.count(s.Routes[0].Supply) > 0 || f.count(s.Routes[1].Supply) > 0)
}

func (f *fieldSession) slingCard() *councilCard {
	q, ok := f.slingAt(f.detourHost)
	if !ok || f.inBattle() || !f.near(f.place(f.detourHost)) {
		return nil
	}
	s := &f.leatherLesson.Sling
	c := &councilCard{Name: f.place(f.detourHost).Name, Quest: q.Name, HeroID: f.Lineup[f.Leader]}
	if f.detourHost == s.Post {
		c.Clue = s.Choice
		for _, r := range s.Routes {
			if f.count(r.Supply) < 1 {
				c.Question = s.Missing
				continue
			}
			token, warning := f.supplyRisk(q.ID, map[string]int{r.Supply: 1, f.leatherLesson.cure.Output: 1})
			if warning != "" {
				c.Clue += " " + warning
			}
			c.Replies = append(c.Replies, answer{ID: q.Event + ":" + r.Supply + token, Label: r.Send})
		}
	} else {
		c.Clue = s.Question
		if f.Marks[q.Event+":retry"] != 0 {
			c.Question = s.Retry
		}
		for i, label := range s.Answers {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s:buckle:%d", q.Event, i), Label: label})
		}
	}
	return c
}

func (f *fieldSession) slingReply(c *councilCard, action string) bool {
	q, ok := f.slingAt(f.detourHost)
	if !ok || !strings.HasPrefix(action, "reply:"+q.Event+":") {
		return false
	}
	s := &f.leatherLesson.Sling
	index := slices.IndexFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID })
	if index < 0 {
		return true
	}
	if f.detourHost == s.Post {
		for i, r := range s.Routes {
			id, _, _ := strings.Cut(c.Replies[index].ID, ":review:")
			if id != q.Event+":"+r.Supply {
				continue
			}
			if f.count(r.Supply) < 1 || !f.take(f.leatherLesson.cure.Output, 1) {
				return true
			}
			f.take(r.Supply, 1)
			f.Marks[q.Event+":sent"] = i + 1
			f.Progress.Message = r.Search
			break
		}
	} else {
		if index != s.Correct {
			f.Marks[q.Event+":retry"] = 1
			f.Progress.Message = s.Retry
			f.dirty = true
			return true
		}
		delete(f.Marks, q.Event+":retry")
		f.Progress.Message = s.Settled + " " + q.ReturnNote
	}
	post := f.detourHost
	f.detourHost = ""
	f.practice(f.leatherLesson.cure.Profession, 1)
	f.questItem(q.Event, 1)
	f.events = append(f.events, fieldEvent{Kind: "inspect", Target: post})
	return true
}

func (f *fieldSession) slingFind(site string) {
	s := &f.leatherLesson.Sling
	if site != s.Routes[0].Source && site != s.Routes[1].Source {
		return
	}
	q, ok := f.slingQuest()
	if !ok || f.done(q.ID) || f.Marks["accepted:"+q.ID] == 0 || f.progress(q) != 1 {
		return
	}
	if r := s.route(f, q); r != nil && site == r.Source {
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + r.Found + " " + s.Repair
	}
}

func (s *millSling) timing(id string) float64 {
	for _, r := range s.Routes {
		if id == r.Supply {
			return float64(s.Seconds)
		}
	}
	return 0
}

func (f *fieldSession) wearingSling() bool {
	if f.Leader < 0 || f.Leader >= f.Progress.Size {
		return false
	}
	s := &f.leatherLesson.Sling
	for _, g := range f.Equipment {
		if g.Equipped && g.Source != "" && g.Source == s.Quest.ID && g.OwnerID == f.Lineup[f.Leader] && g.Slot == "waist" {
			return true
		}
	}
	return false
}

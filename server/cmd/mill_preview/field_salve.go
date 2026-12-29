package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const salveKey = "salve:"

type salveOrder struct {
	tradeOrder
	Leaves                                   []struct{ Node, Spare, Lead, Print, Choice string }
	Blue, Press, Retry, Result, Guard, Spent string
	Seconds                                  int
}

func (l *salveOrder) discoverySteps(f *fieldSession) []string {
	return []string{f.place(l.Quest.NPC).Name + " · " + l.Quest.PartyGuide, "First, " + f.herbLesson.Quest.Name, fmt.Sprintf("Level %d · %s", l.Quest.Level, l.Quest.Name)}
}

func (f *fieldSession) checkSalve() error {
	l := &f.herbLesson.Salve
	if err := f.checkTradeOrder(&l.tradeOrder); err != nil {
		return err
	}
	if l.Quest.NPC != f.herbLesson.Quest.NPC || l.Quest.Level <= f.herbLesson.Quest.Level || l.Quest.To != f.herbLesson.Quest.To || l.Rank != l.pattern.Level || l.Seconds <= 0 || l.Guard == "" || l.Spent == "" || l.Press == "" || l.Retry == "" || l.Result == "" || len(l.Leaves) != 2 || l.Leaves[0].Node == l.Leaves[1].Node || l.Blue != l.Leaves[0].Node && l.Blue != l.Leaves[1].Node {
		return fmt.Errorf("invalid salve order %q", l.Quest.ID)
	}
	i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == l.Recipe })
	r := &f.economy.Recipes[i]
	cost := 0
	for _, leaf := range l.Leaves {
		n := f.economy.Nodes[leaf.Node]
		if leaf.Spare != "" && f.wild.Resources[leaf.Spare] != leaf.Node || n.Profession != r.Profession || r.Needs[n.Item] != 1 || leaf.Lead == "" || leaf.Print == "" || leaf.Choice == "" {
			return fmt.Errorf("invalid leaf %q", leaf.Node)
		}
		cost += f.material(n.Item).Value
	}
	m := f.material(r.Output)
	if r.teacher != nil || r.pattern != nil || len(r.Needs) != len(l.Leaves) || m.Use == "" || m.RestoreMana > 0 || m.Dispel != "" || m.Value <= 0 || m.Value >= cost || f.economy.Vendor[m.ID] != 0 {
		return fmt.Errorf("invalid salve %q", r.ID)
	}
	r.Icon = m.Icon
	r.Source = strings.Join(l.discoverySteps(f), " · ")
	r.teacher = l
	l.pattern = *r
	return nil
}

func (f *fieldSession) appendSalve(book []questDef) []questDef {
	l := &f.herbLesson.Salve
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if q.ID == "" || !ok && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !ok:
		q.To, q.Objective = q.NPC, l.Training
	case f.Marks[q.Event] == 1:
		q.Objective = l.Press
		q.lessonRecipe = "quest_" + q.ID
	default:
		for _, leaf := range l.Leaves {
			if f.Marks[q.Event+":"+leaf.Node] != 0 {
				continue
			}
			node := leaf.Node
			if leaf.Spare != "" && f.Refill[node] > f.Elapsed && f.Refill[leaf.Spare] < f.Refill[node] {
				node = leaf.Spare
			}
			if q.To == l.Quest.To || f.Refill[q.To] > f.Elapsed && f.Refill[node] < f.Refill[q.To] {
				q.To, q.Objective = node, leaf.Lead
			}
		}
	}
	return append(book, q)
}

func (f *fieldSession) salveSample(id string) {
	l := &f.herbLesson.Salve
	for _, leaf := range l.Leaves {
		if leaf.Node != id && leaf.Spare != id {
			continue
		}
		q, ok := f.tradeOrderQuest(&l.tradeOrder)
		if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] != 0 || f.Marks[q.Event+":"+leaf.Node] != 0 {
			return
		}
		f.questItem(q.Event+":"+leaf.Node, 1)
		f.Progress.Message += " · " + leaf.Print
		for _, other := range l.Leaves {
			if f.Marks[q.Event+":"+other.Node] == 0 {
				return
			}
		}
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + l.Press
		return
	}
}

func (f *fieldSession) salveRecipes(site fieldSite) []fieldRecipe {
	l := &f.herbLesson.Salve
	if site.ID != l.Quest.To {
		return nil
	}
	q, ok := f.tradeOrderQuest(&l.tradeOrder)
	if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks[q.Event] != 1 {
		return nil
	}
	var rows []fieldRecipe
	for i, leaf := range l.Leaves {
		id := "quest_" + q.ID
		if i > 0 {
			id += "_other"
		}
		rows = append(rows, fieldRecipe{ID: id, Name: leaf.Choice, Level: l.Rank, Profession: l.pattern.Profession, Station: site.Kind, StationName: site.Name, Icon: q.Icon, Description: leaf.Print + " " + l.Press, Needs: map[string]int{}, Stocked: true, CanMake: !f.inBattle()})
	}
	return rows
}

func (f *fieldSession) testSalve(id string, site fieldSite) bool {
	l := &f.herbLesson.Salve
	for i, r := range f.salveRecipes(site) {
		if r.ID != id || !r.CanMake {
			continue
		}
		if l.Leaves[i].Node != l.Blue {
			f.Progress.Message = l.Retry
			return true
		}
		q, _ := f.tradeOrderQuest(&l.tradeOrder)
		f.questItem(q.Event, 1)
		f.practice(r.Profession, 1)
		f.craftEvent(r.Profession)
		f.Progress.Message = l.Result + " " + q.ReturnNote
		return true
	}
	return false
}

func (f *fieldSession) salveBlock(m fieldItem) string {
	if reason := f.instantSupplyBlock(m); reason != "" {
		return reason
	}
	id := f.Lineup[f.Leader]
	switch {
	case f.inBattle():
		return "Apply before combat"
	case f.Cooldowns["curse:"+id] > 0:
		return "Lift the curse first"
	case f.Cooldowns[salveKey+id] > 0:
		return fmt.Sprintf("Already coated · %ds left", int(math.Ceil(f.Cooldowns[salveKey+id])))
	}
	return ""
}

func (f *fieldSession) rubSalve(m fieldItem) {
	if reason := f.salveBlock(m); reason != "" {
		f.Progress.Message = reason
		return
	}
	if !f.take(m.ID, 1) {
		return
	}
	id := f.Lineup[f.Leader]
	l := &f.herbLesson.Salve
	f.Cooldowns[salveKey+id] = float64(l.Seconds)
	f.Progress.Message = fmt.Sprintf("%s · %s · %ds", f.hero(id).Name, l.Guard, l.Seconds)
	f.dirty = true
}

func (f *fieldSession) stopCurse(victim int) bool {
	key := salveKey + f.Lineup[victim]
	if f.Cooldowns[key] <= 0 {
		return false
	}
	delete(f.Cooldowns, key)
	label := f.herbLesson.Salve.Spent
	f.Progress.Message = label
	f.events = append(f.events, fieldEvent{Kind: "ward", Actor: strconv.Itoa(victim), Target: strconv.Itoa(victim), Label: label})
	f.dirty = true
	return true
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

type rivetTrail struct {
	Quest                questDef
	Stops                []rivetStop
	Cuts                 []rivetCut
	After, Busy, Learned string
}
type rivetStop struct {
	Site, Task, Line, Question, Retry, Found string
	Choices                                  []string
	Correct                                  int
}
type rivetCut struct {
	Site, Task, Recipe, Slot, Report, Source, Finish string
}

func (r *rivetCut) forHero(id string) questDef {
	return questDef{ID: r.Recipe + "_" + id}
}

func (r *rivetCut) discoverySteps(f *fieldSession) []string {
	m := &f.miningLesson
	q := m.Trail.Quest
	return []string{f.place(q.NPC).Name + " · " + q.PartyGuide, "First, " + m.Quest.Name, fmt.Sprintf("Level %d · %s · %s", q.Level, q.Name, r.Source)}
}

func (f *fieldSession) checkRivetTrail() error {
	d := &f.miningLesson.Trail
	q := d.Quest
	if q.ID != "rivet_trail" || q.NPC != f.miningLesson.Quest.NPC || q.Level != 6 || q.Goal != 4 || q.XP <= 0 || q.Gold < 0 || len(d.Stops) != 3 || len(d.Cuts) != 2 || slices.Contains([]string{q.Name, q.Description, q.Objective, q.ReturnNote, q.Benefit, q.ReadyLine, d.After, d.Busy, d.Learned}, "") {
		return fmt.Errorf("incomplete apprentice trail")
	}
	for i, s := range d.Stops {
		if !strings.HasSuffix(s.Site, "_hint") || f.place(s.Site).Kind != "wild" || s.Task == "" || s.Line == "" || s.Question == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || i < 2 && (s.Correct < 0 || s.Correct >= 2 || s.Found == "" || s.Retry == "") {
			return fmt.Errorf("invalid apprentice inscription %s", s.Site)
		}
	}
	for i := range d.Cuts {
		cut := &d.Cuts[i]
		k := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == cut.Recipe })
		node := f.economy.Nodes[f.wild.Resources[cut.Site]]
		if k < 0 || node.Profession != f.miningLesson.Trade || f.place(cut.Site).Kind != "mine" || cut.Site == d.Cuts[1-i].Site || slices.Contains([]string{cut.Task, cut.Report, cut.Source, cut.Finish}, "") {
			return fmt.Errorf("invalid apprentice seam %s", cut.Site)
		}
		r := &f.economy.Recipes[k]
		if r.teacher != nil || r.pattern != nil || r.Level != 2 || r.Profession != node.Profession || r.fittedOutput == nil || r.fittedOutput.Slot != cut.Slot || cut.Slot != [2]string{"off_hand", "main_hand"}[i] || r.Needs[node.Item] < 1 || r.Needs[f.economy.Husbandry.Prospecting.Gem] != 1 {
			return fmt.Errorf("invalid apprentice plan %q", r.ID)
		}
		if err := f.checkSmithFits(*r); err != nil {
			return err
		}
		r.teacher = cut
		r.Source = strings.Join(cut.discoverySteps(f), " · ")
	}
	return nil
}

func (f *fieldSession) rivetQuest() (questDef, bool) {
	prior, ok := f.miningQuest()
	if prior.ID == "" || !f.done(prior.ID) {
		return questDef{}, false
	}
	q := f.miningLesson.Trail.Quest
	q.ID += "_" + f.Lineup[f.Leader]
	q.Event = "rivet:" + q.ID
	return q, ok && f.activeLevel() >= q.Level
}

func (f *fieldSession) appendRivetTrail(book []questDef) []questDef {
	q, ok := f.rivetQuest()
	if q.ID == "" || !ok && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
		return book
	}
	d := &f.miningLesson.Trail
	n, choice := f.progress(q), f.Marks[q.Event+":choice"]
	switch {
	case f.done(q.ID) || n >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
		if choice >= 1 && choice <= len(d.Cuts) {
			cut := d.Cuts[choice-1]
			q.ReadyLine += " " + cut.Report
			q.Benefit = cut.Finish
			q.Coda = cut.Finish + " " + d.After
		}
	case !ok:
		q.To, q.Objective = q.NPC, f.miningLesson.Training
	case n >= len(d.Stops) && choice >= 1 && choice <= len(d.Cuts):
		cut := d.Cuts[choice-1]
		q.To, q.Objective = cut.Site, cut.Task
		if f.Refill[cut.Site] > f.Elapsed {
			q.Objective += " " + d.Busy
		}
	default:
		stop := d.Stops[min(n, len(d.Stops)-1)]
		q.To, q.Objective = stop.Site, stop.Task
		if n > 0 {
			q.Description += " " + d.Stops[n-1].Found
		}
	}
	return append(book, q)
}

func (f *fieldSession) rivetStop(site string) (questDef, int, bool) {
	q, ok := f.rivetQuest()
	if !ok || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return questDef{}, 0, false
	}
	d := &f.miningLesson.Trail
	n := f.progress(q)
	i := min(n, len(d.Stops)-1)
	return q, i, n < q.Goal && site == d.Stops[i].Site && f.near(f.place(site)) && !f.inBattle()
}

func (f *fieldSession) rivetCard() *councilCard {
	site := f.detourHost
	q, i, ok := f.rivetStop(site)
	if !ok {
		return nil
	}
	s := f.miningLesson.Trail.Stops[i]
	c := &councilCard{Quest: q.Name, Name: f.place(site).Name, HeroID: f.Lineup[f.Leader], Question: s.Question, Clue: s.Line}
	if f.Marks[q.Event+":retry"] > 0 {
		c.Question = s.Retry
	}
	for n, label := range s.Choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("%s:%d:%d", q.Event, i, n), Label: label})
	}
	return c
}

func (f *fieldSession) rivetReply(c *councilCard, action string) {
	q, i, ok := f.rivetStop(f.detourHost)
	if !ok {
		return
	}
	choice := slices.IndexFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID })
	if choice < 0 {
		return
	}
	d := &f.miningLesson.Trail
	s := d.Stops[i]
	if i == len(d.Stops)-1 {
		f.Marks[q.Event+":choice"] = choice + 1
		f.Progress.Message = d.Cuts[choice].Task
	} else if choice != s.Correct {
		f.Marks[q.Event+":retry"] = 1
		f.Progress.Message = s.Retry
		f.dirty = true
		return
	} else {
		f.Progress.Message = s.Found + " " + d.Stops[i+1].Task
	}
	delete(f.Marks, q.Event+":retry")
	f.detourHost = ""
	if f.progress(q) == i {
		f.questItem(q.Event, 1)
	}
	f.dirty = true
}

func (f *fieldSession) rivetHarvest(site string) {
	d := &f.miningLesson.Trail
	i := slices.IndexFunc(d.Cuts, func(r rivetCut) bool { return r.Site == site })
	if i < 0 {
		return
	}
	q, ok := f.rivetQuest()
	if !ok {
		return
	}
	cut := &d.Cuts[i]
	if f.done(q.ID) {
		key := cut.forHero(f.Lineup[f.Leader]).ID
		if !f.done(key) {
			f.questItem("done:"+key, 1)
			f.Progress.Message += " · " + fmt.Sprintf(d.Learned, cut.Finish)
		}
		return
	}
	if f.Marks["accepted:"+q.ID] > 0 && f.progress(q) == len(d.Stops) && f.Marks[q.Event+":choice"] == i+1 {
		f.questItem(q.Event, 1)
		f.Progress.Message += " · " + cut.Report + " " + q.ReturnNote
	}
}

func (f *fieldSession) finishRivet(q questDef) {
	cur, ok := f.rivetQuest()
	d := &f.miningLesson.Trail
	choice := f.Marks[q.Event+":choice"]
	if !ok || cur.ID != q.ID || !f.done(q.ID) || choice < 1 || choice > len(d.Cuts) {
		return
	}
	f.questItem("done:"+d.Cuts[choice-1].forHero(f.Lineup[f.Leader]).ID, 1)
}

package main

import (
	"fmt"
	"slices"
)

const coalTrail = "nursery:lost"

type lostCoals struct {
	Title, Intro, Offer, Resume, Cancel, Report, Decision string
	Steps                                                 []nurseryStep
	Ends                                                  []coalEnding
}

type coalEnding struct{ Station, Choice, Finish, Echo string }

func (f *fieldSession) checkLostCoals() error {
	d := &f.nursery.LostCoals
	if f.story(f.nursery.Home).Chronicle.Reward != "charm" || len(d.Steps) != 3 || len(d.Ends) != 2 || d.Ends[0].Station == d.Ends[1].Station || slices.Contains([]string{d.Title, d.Intro, d.Offer, d.Resume, d.Cancel, d.Report, d.Decision}, "") {
		return fmt.Errorf("invalid lost coal trail")
	}
	for i, s := range d.Steps {
		if f.place(s.Site).Kind != "nursery" || s.Task == "" || s.Line == "" || i < 2 && (len(s.Choices) != 2 || s.Correct < 0 || s.Correct >= len(s.Choices) || s.Hint == "") {
			return fmt.Errorf("invalid lost coal stop %d", i)
		}
	}
	for _, e := range d.Ends {
		t := f.economy.Artifice.Socket[e.Station]
		if t.Name == "" || t.trinketText() == "" || e.Choice == "" || e.Finish == "" || e.Echo == "" {
			return fmt.Errorf("invalid lost coal setting %s", e.Station)
		}
	}
	return nil
}

func (f *fieldSession) coalEnding() *coalEnding {
	d := &f.nursery.LostCoals
	i := f.Marks[coalTrail] - len(d.Steps) - 1
	if i < 0 || i >= len(d.Ends) {
		return nil
	}
	return &d.Ends[i]
}

func (f *fieldSession) lostCoalStep() *nurseryStep {
	n := f.Marks[coalTrail]
	d := &f.nursery
	if n <= 0 || n > len(d.LostCoals.Steps) || f.Chapters[d.Home] != homecoming || f.soloID() != d.Home {
		return nil
	}
	return &d.LostCoals.Steps[n-1]
}

func (f *fieldSession) lostCoalStory(d storyDef, c *storyCard) {
	if d.ID != f.nursery.Home || f.Chapters[d.ID] != homecoming || f.completedOrigin(d.ID) {
		return
	}
	if s := f.lostCoalStep(); s != nil {
		site := f.place(s.Site)
		c.Name = f.nursery.LostCoals.Title
		c.Objective = s.Task
		c.Description = f.nursery.LostCoals.Intro
		c.Action = "use:" + s.Site
		c.Beacon = &site
	} else if e := f.coalEnding(); e != nil {
		c.Objective = f.nursery.LostCoals.Report
		c.Description = e.Finish
	}
}

func (f *fieldSession) lostCoalHome(d storyDef, c *councilCard) {
	if d.ID != f.nursery.Home || f.Chapters[d.ID] != homecoming || c.Errand.Item == "" || f.completedOrigin(d.ID) {
		return
	}
	r := &f.nursery.LostCoals
	if e := f.coalEnding(); e != nil {
		c.Clue = e.Finish + "\n\n" + c.Clue
		return
	}
	if s := f.lostCoalStep(); s != nil {
		c.Quest, c.Clue, c.Question, c.Errand = r.Title, r.Intro, s.Task, nil
		c.Replies = []answer{{ID: "lostcoals:resume", Label: r.Resume}, {ID: "lostcoals:cancel", Label: r.Cancel}}
		return
	}
	c.Clue = r.Intro + "\n\n" + c.Clue
	c.Replies = append(c.Replies, answer{ID: "lostcoals:begin", Label: r.Offer})
}

func (f *fieldSession) lostCoalReply(c *councilCard, action string) {
	if !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	switch action {
	case "reply:lostcoals:begin":
		f.questItem(coalTrail, 1)
	case "reply:lostcoals:resume":
	case "reply:lostcoals:cancel":
		delete(f.Marks, coalTrail)
		delete(f.Marks, coalTrail+":retry")
		f.dirty = true
		return
	default:
		return
	}
	f.meeting = questMeeting{}
	f.Progress.Message = f.lostCoalStep().Task
}

func (f *fieldSession) lostCoalCard(c *councilCard, s *nurseryStep) *councilCard {
	d := &f.nursery.LostCoals
	c.Quest, c.Clue = d.Title, s.Line
	if f.Marks[coalTrail] == len(d.Steps) {
		c.Question = d.Decision
		for i, e := range d.Ends {
			t := f.economy.Artifice.Socket[e.Station]
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("nursery:stone:%d", i), Label: e.Choice, Preview: t.Name + " · " + t.label() + "\n" + t.trinketText()})
		}
	} else {
		if f.Marks[coalTrail+":retry"] != 0 {
			c.Question = s.Hint
		}
		for i, label := range s.Choices {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("nursery:coal:%s:%d", s.Site, i), Label: label})
		}
	}
	return c
}

func (f *fieldSession) lostCoalAnswer(s *nurseryStep, i int) {
	step := f.Marks[coalTrail]
	if step < len(f.nursery.LostCoals.Steps) && i != s.Correct {
		f.questItem(coalTrail+":retry", 1)
		f.Progress.Message = s.Hint
		return
	}
	f.detourHost = ""
	delete(f.Marks, coalTrail+":retry")
	if step == len(f.nursery.LostCoals.Steps) {
		f.questItem(coalTrail, i+1)
		f.Progress.Message = f.nursery.LostCoals.Report
	} else {
		f.questItem(coalTrail, 1)
		f.Progress.Message = f.lostCoalStep().Task
	}
}

func (f *fieldSession) setCoalStone(id string, g *fieldItem) {
	if id != f.nursery.Home || g.Slot != "charm" || g.Gem != "" {
		return
	}
	if e := f.coalEnding(); e != nil {
		t := f.economy.Artifice.Socket[e.Station]
		g.Gem = t.Name
		g.Power += t.Power
		g.Armor += t.Armor
		g.Mana += t.Mana
	}
}

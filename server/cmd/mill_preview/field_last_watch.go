package main

import (
	"fmt"
	"slices"
)

const (
	lastWatch  = "lamp:watch"
	lampPledge = "lamp:pledge"
	lampPaid   = "lamp:delivered"
)

type lampWatch struct {
	Call, Stay, Handover, Sight, Turn, Answer, Return, Landed, Question string
	Cuts                                                                [2]struct{ Signal, Reply, Hint string }
	Aid                                                                 [2]struct{ Offer, Receipt, Objective string }
	Basket                                                              [2]string
}

func (w *lampWatch) check(f *fieldSession) error {
	if w == nil || slices.Contains([]string{w.Call, w.Stay, w.Handover, w.Sight, w.Turn, w.Answer, w.Return, w.Landed, w.Question, w.Aid[0].Objective}, "") || w.Cuts[0].Reply == w.Cuts[1].Reply || w.Basket[0] == w.Basket[1] {
		return fmt.Errorf("invalid last watch")
	}
	for i, cut := range w.Cuts {
		if f.material(w.Basket[i]).ID == "" || slices.Contains([]string{cut.Signal, cut.Reply, cut.Hint, w.Aid[i].Offer, w.Aid[i].Receipt}, "") {
			return fmt.Errorf("incomplete last watch route %d", i)
		}
	}
	return nil
}

func (f *fieldSession) canPledge(i int) bool {
	id := memoryID("sol", i+2)
	return !f.done(id) && !f.memoryStarted(id)
}

func (w *lampWatch) home(f *fieldSession, c *councilCard) {
	if f.Marks[lampPledge] != 0 || !f.canPledge(0) && !f.canPledge(1) {
		return
	}
	switch f.Marks[lastWatch] {
	case 0:
		c.Clue = w.Call + "\n" + c.Clue
		c.Replies = append(c.Replies, answer{ID: "lastwatch:stay", Label: w.Stay, Preview: w.Sight})
	case 4:
		c.Errand = nil
		c.Clue, c.Question = w.Landed, w.Question
		c.Replies = nil
		for i, a := range w.Aid {
			if f.canPledge(i) {
				c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("lastwatch:send:%d", i), Label: a.Offer})
			}
		}
	default:
		c.Clue = w.Sight
		if f.Marks[lastWatch] > 1 {
			c.Clue = w.Turn + " · " + w.Cuts[f.memoryBranch(c.HeroID)].Signal
		}
		c.Replies[0].Label = w.Handover
	}
}

func (w *lampWatch) story(f *fieldSession, d storyDef, s *storyCard) {
	switch f.Marks[lastWatch] {
	case 1:
		s.Objective, s.Description, s.Action, s.Progress = w.Sight, w.Call, "use:"+d.stepID(fieldwork), "0 / 2"
	case 2, 3:
		s.Objective, s.Description, s.Action, s.Progress = w.Turn, w.Cuts[f.memoryBranch(d.ID)].Signal, "use:"+d.stepID(restoration), "1 / 2"
	case 4:
		s.Objective, s.Description, s.Progress = w.Return, w.Landed, "2 / 2"
	}
}

func (f *fieldSession) watchAction(d storyDef, id string) string {
	if w := d.Chronicle.Watch; w != nil && f.Chapters[d.ID] == homecoming {
		switch f.Marks[lastWatch] {
		case 1:
			if id == d.stepID(fieldwork) {
				return w.Sight
			}
		case 2, 3:
			if id == d.stepID(restoration) {
				return w.Turn
			}
		}
	}
	return ""
}

func (w *lampWatch) visit(f *fieldSession, d storyDef, id string) {
	if id == d.stepID(fieldwork) {
		f.Marks[lastWatch] = 2
		f.Progress.Message = w.Cuts[f.memoryBranch(d.ID)].Signal
		f.dirty = true
		return
	}
	f.openStoryChoice(id)
}

func (w *lampWatch) signalCard(f *fieldSession, d storyDef) *councilCard {
	cut := w.Cuts[f.memoryBranch(d.ID)]
	c := &councilCard{HeroID: d.ID, Name: d.Chronicle.Speaker, Quest: d.Name, Clue: cut.Signal, Question: w.Answer}
	if f.Marks[lastWatch] == 3 {
		c.Question = cut.Hint
	}
	for i, v := range w.Cuts {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("lastwatch:light:%d", i), Label: v.Reply})
	}
	return f.storyChoice(d.stepID(restoration), c)
}

func (f *fieldSession) lastWatchReply(c *councilCard, action string) {
	d := f.story(c.HeroID)
	w := d.Chronicle.Watch
	if w == nil || f.soloID() != d.ID || f.Chapters[d.ID] != homecoming || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	switch action {
	case "reply:lastwatch:stay":
		f.Marks[lastWatch] = 1
		f.Progress.Message = w.Sight
	case "reply:lastwatch:send:0", "reply:lastwatch:send:1":
		route := 1
		if action == "reply:lastwatch:send:1" {
			route = 2
		}
		f.questItem(lampPledge, route)
		delete(f.Marks, lastWatch)
		f.finishChapter(d, homecoming, false)
		return
	case fmt.Sprintf("reply:lastwatch:light:%d", f.memoryBranch(d.ID)):
		f.Marks[lastWatch] = 4
		f.Progress.Message = w.Return
	default:
		f.Marks[lastWatch] = 3
		f.dirty = true
		return
	}
	f.meeting = questMeeting{}
	f.dirty = true
}

func (f *fieldSession) lampAid(q questDef) (*lampWatch, int) {
	i := f.Marks[lampPledge] - 1
	if i < 0 || i > 1 || q.Companion != "sol" || q.ID != memoryID(q.Companion, i+2) {
		return nil, 0
	}
	return f.story(q.Companion).Chronicle.Watch, i
}

func (f *fieldSession) deliverLampAid(q questDef) {
	w, i := f.lampAid(q)
	if w == nil || f.Marks[lampPaid] != 0 {
		return
	}
	if i == 0 {
		f.questItem("delivery:"+q.ID, 1)
	} else {
		for _, item := range w.Basket {
			f.give(item, 1)
		}
	}
	f.questItem(lampPaid, 1)
}

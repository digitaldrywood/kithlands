package main

import (
	"fmt"
	"slices"
)

const (
	whaleIndex     = 29
	woodWhale      = "wood_whale"
	shelfWhale     = "shelf_whale"
	woodCarver     = "wood_berna"
	shelfCarver    = "shelf_tomas"
	woodWhaleMark  = "wood:whale"
	shelfWhaleMark = "shelf:whale"
	whaleAddress   = "whale:home"
)

type WhaleView struct {
	WhaleHome int  `json:"whale_home"`
	WhaleHead bool `json:"whale_head"`
	WhaleTail bool `json:"whale_tail"`
}

type whaleTale struct {
	Before, Letter, Join, Leave string
	Homes, After                []string
}

func (f *fieldSession) checkWhale(j coalJob, w whaleTale, host string, inside func(point) bool) error {
	site := f.place(host)
	if site.Kind != "npc" || !inside(site.point) || len(j.Reverse) != 1 || len(j.Steps) != 3 || len(j.Steps[0].Choices) != 2 || slices.Contains([]string{w.Before, w.Letter, w.Join, w.Leave}, "") {
		return fmt.Errorf("missing whale story at %s", host)
	}
	for _, lines := range [][]string{w.Homes, w.After} {
		if len(lines) != 2 || slices.Contains(lines, "") {
			return fmt.Errorf("missing whale reunion at %s", host)
		}
	}
	for _, s := range slices.Concat(j.Steps, j.Reverse) {
		if s.Site != host || s.Task == "" || s.Line == "" || len(s.Choices) == 0 || len(s.Choices) > 2 || slices.Contains(s.Choices, "") {
			return fmt.Errorf("missing interview at %s", host)
		}
	}
	return nil
}

func (f *fieldSession) whaleStep(j coalJob, n int) riverStep {
	if n == 1 && f.Marks["asked:"+j.Quest.ID] == 2 {
		return j.Reverse[0]
	}
	return j.Steps[n]
}
func (f *fieldSession) whaleDetails(q *questDef, w whaleTale) {
	if f.progress(*q) < q.Goal && !f.done(q.ID) {
		return
	}
	q.Coda = w.Letter
	if home := f.Marks[whaleAddress]; home > 0 && home <= 2 {
		q.Coda = w.After[home-1]
	}
	q.ReadyLine += " " + q.Coda
}
func (f *fieldSession) whaleJob() (coalJob, whaleTale, string) {
	if f.meeting.host == woodCarver {
		d := &f.secondToll.wood
		return d.Jobs[whaleIndex], d.Whale, woodWhaleMark
	}
	d := &f.secondToll.shelf
	return d.Jobs[whaleIndex], d.Whale, shelfWhaleMark
}

func (f *fieldSession) whaleCard() *councilCard {
	site := f.place(f.meeting.host)
	if site.Kind != "npc" || !f.near(site) || f.inBattle() {
		return nil
	}
	j, w, _ := f.whaleJob()
	q := j.Quest
	c := &councilCard{Name: site.Name, HeroID: f.Lineup[f.Leader], Quest: q.Name, Dismiss: "whale:" + site.ID + ":leave", Clue: w.Before}
	offer := func(step int, labels []string) {
		for k, label := range labels {
			c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("whale:%s:%d:%d", site.ID, step, k), Label: label})
		}
	}
	switch {
	case f.done(woodWhale) && f.done(shelfWhale) && f.Marks[woodWhaleMark] == 1 && f.Marks[shelfWhaleMark] == 1:
		if home := f.Marks[whaleAddress]; home > 0 && home <= 2 {
			c.Clue = w.After[home-1]
		} else {
			c.Clue = w.Join
			offer(q.Goal, w.Homes)
		}
	case f.done(q.ID) || f.progress(q) >= q.Goal:
		c.Clue = w.Letter
	case f.Marks["accepted:"+q.ID] > 0 && f.done(q.After):
		n := f.progress(q)
		s := f.whaleStep(j, n)
		c.Clue = s.Line
		offer(n, s.Choices)
	}
	if len(c.Replies) == 0 {
		c.Replies = []answer{{ID: c.Dismiss, Label: w.Leave}}
	}
	return c
}

func (f *fieldSession) whaleReply(c *councilCard, action string) {
	k := slices.IndexFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID })
	if k < 0 {
		return
	}
	j, w, mark := f.whaleJob()
	q := j.Quest
	n := f.progress(q)
	if f.done(q.ID) {
		if f.Marks[whaleAddress] == 0 {
			f.questItem(whaleAddress, k+1)
			f.Progress.Message = w.After[k]
		}
		return
	}
	if n >= q.Goal || f.Marks["accepted:"+q.ID] == 0 {
		return
	}
	if n == 0 {
		f.Marks["asked:"+q.ID] = k + 1
	}
	f.questItem(q.Event, 1)
	if n+1 == q.Goal {
		f.questItem(mark, 1)
		f.Progress.Message = q.ReturnNote
		f.events = append(f.events, fieldEvent{Kind: "chime", Target: f.meeting.host})
		f.meeting = questMeeting{}
	}
}

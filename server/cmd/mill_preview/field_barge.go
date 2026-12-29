package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	hullRaft = "toll_pier_hull_raft"
	hullDeck = "toll_pier_hull_deck"
)

type bargeDef struct {
	Bren                                                brenDef
	Jobs                                                []riverJob
	After, Owner, Trade, Invite, Bypass, Look, Identify string
	West, East                                          point
	Out, Back, Guide, Stock                             string
	Goods                                               []pierGood
	Cache                                               struct {
		ID       string
		Quantity int
	}
}

func (f *fieldSession) initBarge(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_barge.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.pier.barge
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"barge", b}); err != nil {
		return err
	}
	if len(d.Jobs) != 6 || d.After != f.secondToll.Quests[tollReceipts].ID || d.Invite == "" || d.Bypass == "" || d.Look == "" || d.Identify == "" || d.Out == "" || d.Back == "" || d.Guide == "" || d.Stock == "" || len(d.Goods) == 0 || d.Cache.Quantity <= 0 {
		return fmt.Errorf("incomplete barge jobs")
	}
	prev := d.After
	for i, id := range []string{"hull_posts", "hull_load", "hull_lines", "hull_wreck", "hull_launch", "hull_crew"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || len(j.Steps) != []int{2, 4, 3, 2, 2, 3}[i] || q.Name == "" || q.Description == "" || q.Level != []int{4, 4, 5, 5, 6, 7}[i] || q.XP <= 0 || q.Gold < 1 || q.ReturnNote == "" || q.ReadyLine == "" || q.Benefit == "" {
			return fmt.Errorf("invalid barge job %s", id)
		}
		q.NPC, q.After, q.Goal, q.Event = d.Owner, prev, len(j.Steps), "barge:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return nil
}

func (f *fieldSession) checkBarge() error {
	d := &f.secondToll.pier.barge
	if f.place(d.Owner).Kind != "npc" || !f.knownTrade(d.Trade) || f.material(d.Cache.ID).ID == "" || !f.mesh.clear(d.West, f.place(hullRaft).point) || !f.mesh.clear(d.East, f.place(hullDeck).point) {
		return fmt.Errorf("invalid barge yard")
	}
	for _, g := range d.Goods {
		if item := f.material(g.ID); item.ID == "" || g.Price <= item.Value {
			return fmt.Errorf("invalid barge price for %q", g.ID)
		}
	}
	for _, j := range d.Jobs {
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, "toll_pier_hull_") || f.place(s.Site).Kind != "toll" || s.Task == "" || s.Line == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || len(s.Choices) > 1 && s.Retry == "" {
				return fmt.Errorf("invalid barge activity %q", s.Site)
			}
		}
	}
	return f.checkBren()
}

func (f *fieldSession) bargeStage() int {
	if f.done("hull_crew") {
		return 3
	}
	if f.done("hull_launch") {
		return 2
	}
	if f.done("hull_wreck") {
		return 1
	}
	return 0
}

func (f *fieldSession) appendBarge(book []questDef) []questDef {
	d := &f.secondToll.pier.barge
	book = f.appendBren(book)
	if !f.done(d.After) {
		return book
	}
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			q.To, q.Objective = j.Steps[n].Site, j.Steps[n].Task
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) bargeActivity(id string) (*riverJob, int) {
	for i := range f.secondToll.pier.barge.Jobs {
		j := &f.secondToll.pier.barge.Jobs[i]
		q := &j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(*q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n >= 0 && n < q.Goal && j.Steps[n].Site == id {
			return j, n
		}
		break
	}
	return nil, 0
}

func (f *fieldSession) bargeCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.pier.barge
	j, n := f.bargeActivity(site.ID)
	if f.brenCard(site.ID, c, add, j != nil) {
		return c
	}
	if j != nil {
		s := j.Steps[n]
		c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
		key := fmt.Sprintf("%s:%d", j.Quest.ID, n)
		if f.Marks["retry:"+key] > 0 {
			c.Question = s.Retry
		}
		if j.Quest.ID == "hull_load" && f.Marks["barge:grain"] > 0 {
			c.Clue = d.Look
			add(fmt.Sprintf("%s:%d", key, s.Correct), d.Identify)
			return c
		}
		for i, label := range s.Choices {
			add(fmt.Sprintf("%s:%d", key, i), label)
		}
		if j.Quest.ID == "hull_load" && n == 0 && f.hasProfession(d.Trade) {
			add("grain", d.Bypass)
		}
	}
	if stage := f.bargeStage(); stage > 0 {
		switch site.ID {
		case hullRaft:
			c.Clue = d.Guide
			add("out", d.Out)
		case hullDeck:
			if c.Clue == "" {
				c.Clue = d.Guide
			}
			if stage == 3 {
				c.Clue = d.Stock
				for _, g := range d.Goods {
					add(fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf("%s · %d gold", f.material(g.ID).Name, g.Price))
				}
			}
			add("back", d.Back)
		}
	}
	if len(c.Replies) == 0 {
		return nil
	}
	return c
}

func (f *fieldSession) bargeReply(site, verb string) {
	d := &f.secondToll.pier.barge
	if strings.HasPrefix(verb, "bren:") {
		f.brenReply(site, verb)
		return
	}
	switch verb {
	case "out", "back":
		f.detourHost = ""
		if verb == "out" {
			f.warpInFormation(d.East)
		} else {
			f.warpInFormation(d.West)
		}
		f.Progress.Message = d.Guide
		return
	}
	if strings.HasPrefix(verb, "buy:") {
		f.buyPierGood(d.Goods, verb)
		return
	}
	j, n := f.bargeActivity(site)
	if j == nil {
		return
	}
	s, q := j.Steps[n], j.Quest
	key := fmt.Sprintf("%s:%d", q.ID, n)
	switch {
	case verb == "grain":
		f.questItem("barge:grain", 1)
		f.questItem(q.Event, q.Goal-1)
		f.Progress.Message = d.Look
		return
	case verb != fmt.Sprintf("%s:%d", key, s.Correct):
		if f.Marks["retry:"+key] == 0 {
			f.questItem("retry:"+key, 1)
		}
		f.Progress.Message = s.Retry
		return
	}
	f.questItem(q.Event, 1)
	if n+1 < q.Goal {
		next := j.Steps[n+1]
		f.Progress.Message = next.Task
		if site == next.Site {
			return
		}
	} else {
		f.Progress.Message = q.ReturnNote
	}
	f.detourHost = ""
}

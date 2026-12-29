package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type miningLesson struct {
	Trail                                                        rivetTrail
	Filings                                                      filingsOrder
	Quest                                                        questDef
	Trade, Training, Ore, Target, Mark, Question, Retry, Success string
	Rank, Quantity                                               int
	Cuts                                                         []surveyCut
}

type surveyCut struct {
	Site, Action, Direction, Clue, Label string
	Nodes                                []string
}

func (f *fieldSession) initMiningLesson(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_mining_lesson.json"))
	if err != nil {
		return err
	}
	l := &f.miningLesson
	if err = json.Unmarshal(data, l); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"mining_lesson", data}); err != nil {
		return err
	}
	q := l.Quest
	if q.ID == "" || q.Name == "" || q.Goal != 3 || q.Level < 1 || q.XP <= 0 || q.Gold < 0 || q.Campaign || q.Description == "" || q.ReturnNote == "" || q.Benefit == "" || f.place(q.NPC).Kind != "npc" || l.Rank < 1 || l.Quantity < 1 || l.Trade == "" || l.Training == "" || l.Ore == "" || l.Mark == "" || l.Question == "" || l.Retry == "" || l.Success == "" {
		return fmt.Errorf("invalid mining lesson %q", q.ID)
	}
	if len(l.Cuts) != 2 || l.Cuts[0].Site == l.Cuts[1].Site || (l.Target != l.Cuts[0].Site && l.Target != l.Cuts[1].Site) {
		return fmt.Errorf("invalid survey pair %q", q.ID)
	}
	for _, cut := range l.Cuts {
		if !strings.HasPrefix(cut.Site, "sample_cut_") || f.place(cut.Site).Kind != "mine" || cut.Action == "" || cut.Direction == "" || cut.Clue == "" || cut.Label == "" || len(cut.Nodes) == 0 {
			return fmt.Errorf("invalid survey cut %q", cut.Site)
		}
	}
	return nil
}

func (f *fieldSession) checkMiningLesson() error {
	l := &f.miningLesson
	if f.material(f.economy.Specialties[l.Trade].Preparation).ID == "" || f.material(l.Ore).ID == "" {
		return fmt.Errorf("missing mining shipment %q", l.Quest.ID)
	}
	seen := map[string]bool{}
	for _, cut := range l.Cuts {
		for _, id := range cut.Nodes {
			n := f.economy.Nodes[id]
			if seen[id] || n.Item != l.Ore || n.Profession != l.Trade || f.place(id).Kind != "mine" {
				return fmt.Errorf("invalid survey deposit %q", id)
			}
			seen[id] = true
		}
	}
	if err := f.checkRivetTrail(); err != nil {
		return err
	}
	return f.checkFilings()
}

func (f *fieldSession) miningQuest() (questDef, bool) {
	if !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return questDef{}, false
	}
	l := &f.miningLesson
	q := l.Quest
	q.ID += "_" + f.Lineup[f.Leader]
	q.Event = "survey_cut:" + q.ID
	return q, f.activeLevel() >= q.Level && f.tradeLevel(l.Trade) >= l.Rank
}

func (f *fieldSession) currentSurvey() (questDef, bool) {
	q, eligible := f.miningQuest()
	return q, eligible && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] < q.Goal
}

func (f *fieldSession) appendMiningLesson(book []questDef) []questDef {
	q, eligible := f.miningQuest()
	if q.Event == "" || !eligible && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	l := &f.miningLesson
	switch {
	case f.done(q.ID) || f.Marks[q.Event] >= q.Goal:
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !eligible:
		q.To, q.Objective = q.NPC, l.Training
	default:
		q.To, q.Objective = l.Target, l.Mark
		seeking := true
		for _, cut := range l.Cuts {
			if f.Marks[q.Event+":"+cut.Site] > 0 {
				q.Description += "\n" + cut.Clue
			} else if seeking {
				seeking = false
				q.To, q.Objective = cut.Site, cut.Direction
			}
		}
	}
	return f.appendFilings(f.appendRivetTrail(append(book, q)))
}

func (f *fieldSession) miningOption(site fieldSite) (option, bool) {
	q, ok := f.currentSurvey()
	if !ok {
		return option{}, false
	}
	l := &f.miningLesson
	if f.Marks[q.Event] == 2 {
		return option{ID: site.ID, Label: l.Mark}, site.ID == l.Target
	}
	for _, cut := range l.Cuts {
		if cut.Site == site.ID {
			return option{ID: site.ID, Label: cut.Action}, f.Marks[q.Event+":"+cut.Site] == 0
		}
	}
	return option{}, false
}

func (f *fieldSession) recordSurveyCut(id string) {
	f.geodeBonus(id)
	f.rivetHarvest(id)
	for _, cut := range f.miningLesson.Cuts {
		if cut.Site != id && !slices.Contains(cut.Nodes, id) {
			continue
		}
		q, ok := f.currentSurvey()
		key := q.Event + ":" + cut.Site
		if !ok || f.Marks[key] != 0 {
			return
		}
		f.questItem(key, 1)
		f.questItem(q.Event, 1)
		if id == cut.Site {
			f.practice(f.miningLesson.Trade, 1)
			f.Progress.Message = cut.Clue
			f.events = append(f.events, fieldEvent{Kind: "inspect", Target: id, Actor: strconv.Itoa(f.Leader)})
		} else {
			f.Progress.Message += " · " + cut.Clue
		}
		return
	}
}

func (f *fieldSession) visitMining(site fieldSite) {
	if _, ok := f.miningOption(site); !ok || f.inBattle() || !f.near(site) {
		return
	}
	f.recordSurveyCut(site.ID)
	if f.miningLesson.Target == site.ID {
		f.detourHost = site.ID
		if f.miningCard() == nil {
			f.detourHost = ""
			return
		}
		f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
	}
}

func (f *fieldSession) miningCard() *councilCard {
	q, ok := f.currentSurvey()
	l := &f.miningLesson
	if !ok || f.Marks[q.Event] != 2 || f.detourHost != l.Target || f.inBattle() || !f.near(f.place(l.Target)) {
		return nil
	}
	c := &councilCard{Quest: q.Name, Name: f.place(l.Target).Name, HeroID: f.Lineup[f.Leader], Clue: l.Cuts[0].Clue + "\n" + l.Cuts[1].Clue, Question: l.Question}
	if f.Marks["retry:"+q.ID] != 0 {
		c.Question = l.Retry
	}
	for _, cut := range l.Cuts {
		c.Replies = append(c.Replies, answer{ID: q.Event + ":" + cut.Site, Label: cut.Label})
	}
	return c
}

func (f *fieldSession) miningReply(c *councilCard, action string) {
	q, ok := f.currentSurvey()
	if !ok || c == nil || !slices.ContainsFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID }) {
		return
	}
	l := &f.miningLesson
	if action != "reply:"+q.Event+":"+l.Target {
		f.Marks["retry:"+q.ID] = 1
		f.Progress.Message = l.Retry
		f.dirty = true
		return
	}
	f.detourHost = ""
	f.questItem(q.Event, 1)
	f.Progress.Message = l.Success
}

func (f *fieldSession) payMiningLesson(q questDef) {
	if strings.HasPrefix(q.Event, "rivet:") {
		f.finishRivet(q)
		return
	}
	if !strings.HasPrefix(q.Event, "survey_cut:") || !f.done(q.ID) || f.Marks[q.Event] != q.Goal || f.Marks["shipment:"+q.ID] > 0 {
		return
	}
	l := &f.miningLesson
	f.questItem("shipment:"+q.ID, 1)
	f.give(l.Ore, l.Quantity)
	f.give(f.economy.Specialties[l.Trade].Preparation, 1)
}

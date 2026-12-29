package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type herbLesson struct {
	Salve                                                                      salveOrder
	Quest                                                                      questDef
	Trade, Training, Press, Instructions, Result, Safe, Mark, Direction, Retry string
	Rank                                                                       int
	Samples                                                                    []struct{ Node, Patch, Cut, Direction string }
}

func (f *fieldSession) initHerbLesson(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_herb_lesson.json"))
	if err != nil {
		return err
	}
	l := &f.herbLesson
	if err = json.Unmarshal(data, l); err != nil {
		return err
	}
	if err = f.mergeRealms(realmLayer{"herb_lesson", data}); err != nil {
		return err
	}
	q := l.Quest
	if q.ID == "" || q.Goal != 4 || q.Level < 1 || q.XP <= 0 || q.Gold < 0 || q.Campaign || q.Name == "" || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || f.place(q.NPC).Kind != "npc" || f.place(q.To).Kind != "craft" || l.Trade == "" || l.Rank < 1 || l.Training == "" || l.Press == "" || l.Instructions == "" || l.Result == "" || l.Mark == "" || l.Direction == "" || l.Retry == "" {
		return fmt.Errorf("invalid herb lesson %q", q.ID)
	}
	if len(l.Samples) != 2 || l.Samples[0].Patch == l.Samples[1].Patch || l.Samples[0].Node == l.Samples[1].Node || (l.Safe != l.Samples[0].Patch && l.Safe != l.Samples[1].Patch) {
		return fmt.Errorf("invalid blotter pair %q", q.ID)
	}
	for _, s := range l.Samples {
		if !strings.HasPrefix(s.Patch, "herb_sample_") || f.place(s.Patch).Kind != "herbs" || f.place(s.Node).ID == "" || s.Cut == "" || s.Direction == "" {
			return fmt.Errorf("invalid blotter source %q", s.Patch)
		}
	}
	return nil
}

func (f *fieldSession) herbQuest() (questDef, bool) {
	if !f.ExplicitOffers || f.Studies == nil || f.Initiate != "" || f.homelandID() != "" || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return questDef{}, false
	}
	l := &f.herbLesson
	q := l.Quest
	q.ID += "_" + f.Lineup[f.Leader]
	q.Event = "blotter:" + q.ID
	return q, f.activeLevel() >= q.Level && f.tradeLevel(l.Trade) >= l.Rank
}

func (f *fieldSession) activeBlotter() (questDef, bool) {
	q, eligible := f.herbQuest()
	return q, eligible && f.Marks["accepted:"+q.ID] > 0 && !f.done(q.ID) && f.Marks[q.Event] < q.Goal
}

func (f *fieldSession) appendHerbLesson(book []questDef) []questDef {
	q, eligible := f.herbQuest()
	if q.Event == "" || !eligible && f.Marks["accepted:"+q.ID] == 0 && !f.done(q.ID) {
		return book
	}
	l := &f.herbLesson
	switch {
	case f.Marks[q.Event] >= q.Goal || f.done(q.ID):
		q.To, q.Objective = q.NPC, q.ReturnNote
	case !eligible:
		q.To, q.Objective = q.NPC, l.Training
	case f.Marks[q.Event] == 3:
		q.To, q.Objective = l.Safe, l.Direction
		q.Description = l.Result + " " + l.Direction
	case f.Marks[q.Event] == 2:
		q.Objective = l.Press + " · " + f.place(q.To).Name
		q.lessonRecipe = "quest_" + q.ID
	default:
		for i, s := range l.Samples {
			if f.Marks[q.Event+":"+s.Node] != 0 {
				continue
			}
			if i == 0 && !f.Progress.Picked && f.Refill[s.Node] <= f.Elapsed {
				q.To = s.Node
			} else {
				q.To, q.Objective = s.Patch, s.Direction
			}
			break
		}
	}
	return f.appendSalve(append(book, q))
}

func (f *fieldSession) herbOption(site fieldSite) (option, bool) {
	q, ok := f.activeBlotter()
	if !ok {
		return option{}, false
	}
	l := &f.herbLesson
	for _, s := range l.Samples {
		if s.Patch != site.ID {
			continue
		}
		if f.Marks[q.Event] == 3 {
			return option{ID: site.ID, Label: l.Mark}, true
		}
		return option{ID: site.ID, Label: s.Cut}, f.Marks[q.Event+":"+s.Node] == 0
	}
	return option{}, false
}

func (f *fieldSession) recordHerbSample(id string) {
	f.salveSample(id)
	l := &f.herbLesson
	for _, s := range l.Samples {
		if id != s.Node && id != s.Patch {
			continue
		}
		q, ok := f.activeBlotter()
		key := q.Event + ":" + s.Node
		if !ok || f.Marks[key] != 0 || f.Marks[q.Event] >= 2 {
			return
		}
		f.questItem(key, 1)
		f.questItem(q.Event, 1)
		if id == s.Patch {
			f.practice(l.Trade, 1)
			f.Progress.Message = s.Cut
			f.events = append(f.events, fieldEvent{Kind: "gather", Target: id, Actor: strconv.Itoa(f.Leader)})
		}
		f.Progress.Message += fmt.Sprintf(" · %s %d/2", q.Name, f.Marks[q.Event])
		return
	}
}

func (f *fieldSession) visitHerb(site fieldSite) {
	if _, ok := f.herbOption(site); !ok || f.inBattle() || !f.near(site) {
		return
	}
	q, _ := f.activeBlotter()
	if f.Marks[q.Event] < 2 {
		f.recordHerbSample(site.ID)
		return
	}
	if site.ID != f.herbLesson.Safe {
		f.Progress.Message = f.herbLesson.Retry
		return
	}
	f.questItem(q.Event, 1)
	f.events = append(f.events, fieldEvent{Kind: "inspect", Target: site.ID, Actor: strconv.Itoa(f.Leader)})
	f.Progress.Message = q.ReturnNote
}

func (f *fieldSession) blotterRecipe(site fieldSite) (fieldRecipe, bool) {
	if site.ID != f.herbLesson.Quest.To {
		return fieldRecipe{}, false
	}
	q, ok := f.activeBlotter()
	if !ok || f.Marks[q.Event] != 2 {
		return fieldRecipe{}, false
	}
	l := &f.herbLesson
	return fieldRecipe{ID: "quest_" + q.ID, Name: l.Press, Level: l.Rank, Profession: l.Trade, Station: site.Kind, StationName: site.Name, Icon: q.Icon, Description: l.Instructions, Needs: map[string]int{}, Stocked: true, CanMake: !f.inBattle()}, true
}

func (f *fieldSession) pressHerbs() {
	q, _ := f.activeBlotter()
	f.questItem(q.Event, 1)
	f.practice(f.herbLesson.Trade, 2)
	f.craftEvent(f.herbLesson.Trade)
	f.Progress.Message = f.herbLesson.Result + " " + f.herbLesson.Direction
}

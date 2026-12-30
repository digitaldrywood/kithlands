package main

import (
	"fmt"
	"strings"
)

type roadHunt struct {
	Quest                            questDef
	Scouts, Partners, Leads, Results []string
	Captain, Muster, Finish          string
}

type roadHunts struct {
	Hunts []roadHunt
	byFoe map[string]*roadHunt
}

func (f *fieldSession) initRoadHunts(dir string) error {
	if len(f.rules.Levels) < 20 {
		return nil
	}
	d := &f.secondToll.hunts
	if err := f.loadLocalJobs(dir, "road_hunts", "roadhunts", d); err != nil {
		return err
	}
	d.byFoe = map[string]*roadHunt{}
	for i := range d.Hunts {
		h := &d.Hunts[i]
		q := &h.Quest
		if q.ID == "" || q.After == "" || q.Level < 15 || q.Level > 19 || q.XP <= 0 || q.Description == "" || q.Objective == "" || q.ReturnNote == "" || h.Finish == "" || len(h.Scouts) != 2 || len(h.Partners) != 2 || len(h.Results) != 2 || len(h.Leads) != 2 || f.place(q.NPC).Kind != "npc" || f.place(h.Muster).Kind != "toll" {
			return fmt.Errorf("invalid patrol hunt %q", q.ID)
		}
		q.Goal, q.Event, q.To = 3, "road-hunt:"+q.ID, h.Muster
		for _, id := range []string{h.Scouts[0], h.Scouts[1], h.Partners[0], h.Partners[1], h.Captain} {
			found := false
			for _, p := range f.world.Patrols {
				if p.ID == id && p.Level == q.Level && p.OwnPace && p.Opener != nil && (id == h.Scouts[0] || id == h.Scouts[1] || p.Group == q.ID && p.dist(f.place(h.Muster).point) < 6) {
					found = true
					break
				}
			}
			if !found || d.byFoe[id] != nil || !strings.HasPrefix(id, "warrant_") {
				return fmt.Errorf("invalid hunt patrol %q", id)
			}
			d.byFoe[id] = h
		}
	}
	return nil
}

func (h *roadHunt) active(f *fieldSession, id string) bool {
	q := &h.Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.Marks["cleared:"+id] > 0 {
		return false
	}
	choice := f.Marks[q.Event+":first"]
	if choice == 0 {
		return id == h.Scouts[0] || id == h.Scouts[1]
	}
	return (choice == 1 || choice == 2) && (id == h.Captain || id == h.Partners[2-choice])
}

func (f *fieldSession) prepareRoadHunts() {
	if len(f.secondToll.hunts.byFoe) == 0 {
		return
	}
	for i := range f.Foes {
		e := &f.Foes[i]
		h := f.secondToll.hunts.byFoe[e.ID]
		if h == nil {
			continue
		}
		if h.active(f, e.ID) {
			if e.HP <= 0 {
				f.revivePatrol(e.ID)
			}
		} else if e.HP > 0 {
			e.disengage()
			e.HP, e.Returning, e.Status = 0, false, ""
			if f.Target == e.ID {
				f.Target, f.Scouting = "", ""
			}
		}
	}
}

func (f *fieldSession) roadHuntDrop(h *roadHunt, id string) string {
	if !h.active(f, id) {
		return ""
	}
	q := h.Quest
	f.questItem("cleared:"+id, 1)
	f.questItem(q.Event, 1)
	switch f.Marks[q.Event] {
	case 1:
		first := 0
		if id == h.Scouts[1] {
			first = 1
		}
		f.questItem(q.Event+":first", first+1)
		f.prepareRoadHunts()
		return h.Leads[first]
	case 2:
		return h.Finish
	default:
		return q.ReturnNote
	}
}

func (f *fieldSession) roadHuntBook(book []questDef) []questDef {
	for i := range f.secondToll.hunts.Hunts {
		h := &f.secondToll.hunts.Hunts[i]
		q := h.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		choice := f.Marks[q.Event+":first"]
		if choice == 1 || choice == 2 {
			q.Objective = h.Leads[choice-1]
			if f.Marks[q.Event] == 2 {
				q.Objective = h.Finish
			}
			q.Coda = h.Results[choice-1]
		} else if f.Marks["accepted:"+q.ID] > 0 {
			best := 1e9
			for _, id := range h.Scouts {
				if e := f.foe(id); e != nil && e.dist(f.anchor()) < best {
					best = e.dist(f.anchor())
					q.huntingGround = &fieldSite{ID: id, Name: e.Name, Kind: "search", Prop: "quest", point: e.point}
				}
			}
		}
		book = append(book, q)
	}
	return book
}

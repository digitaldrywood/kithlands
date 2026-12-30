package main

import (
	"fmt"
	"slices"
	"strings"
)

type courtEscort struct {
	Quest                                      questDef
	Packet, Finish, Retry, Next, Lesson, First string
	Routes                                     map[string]escortRoute
}

type escortRoute struct {
	Skill, Line string
	Legs        []escortLeg
}

type escortLeg struct {
	Enemy, Site, Counter, Task string
	Distance                   float64
}

func (f *fieldSession) checkCourtEscort() error {
	d := &f.secondToll.dive.Escort
	q := d.Quest
	if q.Level != 12 || q.ID != "court_escort" || q.NPC != f.secondToll.dive.Jobs[1].Quest.NPC || q.XP != 0 || q.Gold != 0 || len(d.Routes) != len(f.classUtilities) || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.ReturnNote, q.Benefit, d.Packet, d.Finish, d.Retry, d.Next, d.Lesson, d.First}, "") {
		return fmt.Errorf("incomplete court escort")
	}
	for id := range f.classUtilities {
		r := d.Routes[id]
		if len(r.Legs) != 2 || r.Legs[0].Enemy == r.Legs[1].Enemy || r.Line == "" || !slices.Contains([]string{"slash", "spark", "mend"}, r.Skill) {
			return fmt.Errorf("invalid escort route %s", id)
		}
		for _, s := range r.Legs {
			site := f.place(s.Site)
			if site.Kind != "toll" || !strings.HasPrefix(s.Enemy, "dive_") || !strings.Contains(s.Task, "%s") || !slices.Contains([]string{"shield", "windup", "draw", "bind", "finish", "range", "frost", "echo", "heal", "close", "pledge"}, s.Counter) || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == s.Enemy && p.Opener != nil && p.dist(site.point) < 5 }) {
				return fmt.Errorf("invalid escort leg %s at %s", id, s.Site)
			}
			if (s.Counter == "range" || s.Counter == "close") && s.Distance <= 0 {
				return fmt.Errorf("missing escort distance %s", id)
			}
		}
	}
	return nil
}

func (f *fieldSession) escortQuest() (questDef, escortRoute) {
	d := &f.secondToll.dive
	if len(d.Jobs) == 0 || !f.done(d.Jobs[0].Quest.ID) {
		return questDef{}, escortRoute{}
	}
	u, lesson, ok := f.currentUtility()
	if !ok || f.heroLevel(f.Lineup[f.Leader]) < d.Escort.Quest.Level || !f.done(lesson.ID) {
		return questDef{}, escortRoute{}
	}
	q := d.Escort.Quest
	q.After = lesson.ID
	q.ID += "_" + q.After
	q.Event = "escort:" + q.After
	q.Goal = 4
	return q, d.Escort.Routes[u.Class]
}

func (f *fieldSession) escortLicensed() bool {
	q, _ := f.escortQuest()
	return q.ID != "" && f.done(q.ID)
}

func (f *fieldSession) escortBook(book []questDef) []questDef {
	q, r := f.escortQuest()
	if q.ID == "" {
		return book
	}
	d := &f.secondToll.dive.Escort
	q.Description = fmt.Sprintf(q.Description, f.hero(f.Lineup[f.Leader]).Name, r.Line)
	n := f.progress(q)
	if f.done(q.ID) || n >= q.Goal {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else {
		skill := f.ability(f.tacticSkill(r.Skill))
		s := r.Legs[n/2]
		q.To = s.Site
		q.Objective = fmt.Sprintf(s.Task, skill.Name)
		if n%2 != 0 {
			q.Objective = fmt.Sprintf(d.Finish, f.place(s.Site).Name)
		} else if f.Marks["accepted:"+q.ID] > 0 && !f.saltGuardAlive(s.Enemy) {
			q.Objective = fmt.Sprintf(d.Retry, q.Objective)
		}
	}
	return append(book, q)
}

func (f *fieldSession) escortCast(id string, target *foeState, before int, events []fieldEvent) {
	if id != "spark" && id != "slash" && id != "mend" {
		return
	}
	q, r := f.escortQuest()
	if q.ID == "" || r.Skill != id || f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) {
		return
	}
	n := f.progress(q)
	if n >= q.Goal || n%2 != 0 {
		return
	}
	s := r.Legs[n/2]
	e := target
	if id == "mend" {
		e = f.foe(s.Enemy)
		if e == nil || !e.Chasing || e.Returning || !slices.ContainsFunc(events, func(ev fieldEvent) bool { return ev.Kind == "mend" && !ev.Passive && ev.Amount != 0 }) {
			return
		}
	} else if e == nil || e.ID != s.Enemy || before <= e.HP {
		return
	}
	if !f.escortCounter(s, e, before, events) {
		return
	}
	f.questItem(q.Event, 1)
	if e.HP <= 0 {
		f.escortDefeat(e.ID)
		return
	}
	f.Progress.Message = fmt.Sprintf(f.secondToll.dive.Escort.Finish, f.place(s.Site).Name)
}

func (f *fieldSession) escortCounter(s escortLeg, e *foeState, before int, events []fieldEvent) bool {
	switch s.Counter {
	case "shield":
		return f.guarded(f.Leader)
	case "windup":
		return liveBlast(e)
	case "draw":
		return slices.ContainsFunc(events, func(ev fieldEvent) bool { return ev.DrainedFrom == e.ID && ev.Amount != 0 })
	case "bind":
		return e.Bind > 0 || e.Stun > 0
	case "finish":
		return before*2 < e.MaxHP
	case "range":
		return e.dist(f.anchor()) >= s.Distance
	case "frost":
		return e.Bind > 0 || e.Stun > 0 || slices.ContainsFunc(events, func(ev fieldEvent) bool { return ev.StoppedCast != "" })
	case "echo":
		return e.Hits > 0 && !liveBlast(e)
	case "heal":
		return true
	case "close":
		return e.dist(f.anchor()) <= s.Distance
	case "pledge":
		return e.HP*2 > e.MaxHP
	}
	return false
}

func (f *fieldSession) escortDefeat(enemy string) {
	d := &f.secondToll.dive.Escort
	for i, hero := range f.Lineup[:f.Progress.Size] {
		u := f.classUtilities[f.hero(hero).ClassID]
		key := "escort:" + u.Quest.ID + "_" + hero
		n := f.Marks[key]
		if n != 1 && n != 3 {
			continue
		}
		legs := d.Routes[u.Class].Legs
		if n/2 >= len(legs) || legs[n/2].Enemy != enemy {
			continue
		}
		f.questItem(key, 1)
		if i == f.Leader {
			f.Progress.Message = d.Next
			if n == 3 {
				f.Progress.Message = d.Quest.ReturnNote
			}
		}
	}
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

type localSide struct {
	detail                        func(*fieldSession, *journalEntry, jobStep)
	revise                        func(*fieldSession, *homelandJob)
	service                       func(*fieldSession, fieldSite, bool) string
	road                          []string
	bench                         func(*fieldSession) string
	home, previous, host, outpost string
	quest                         homelandJob
	task                          func(*fieldSession, string) jobStep
	advance                       func(*fieldSession, jobStep, int) string
	state                         func(*fieldSession) any
	pay                           func(*fieldSession, *homelandJob) (string, string, bool)
}

func (f *fieldSession) addSide(s *localSide, prompts ...jobPrompt) error {
	q := s.quest
	if !q.valid("side") || f.story(s.home).ID == "" || s.previous == "" || f.place(s.host).Kind != "side" || !strings.HasPrefix(s.host, q.ID+"_") || s.task == nil || s.advance == nil || s.state == nil || len(prompts) == 0 {
		return fmt.Errorf("invalid side job %q", q.ID)
	}
	for _, p := range prompts {
		if !strings.HasPrefix(p.Site, q.ID+"_") || f.place(p.Site).Kind != "side" || !p.valid() || p.Task == "" {
			return fmt.Errorf("invalid %s stop %q", q.ID, p.Site)
		}
	}
	for _, other := range f.sides {
		if strings.HasPrefix(q.ID+"_", other.quest.ID+"_") || strings.HasPrefix(other.quest.ID+"_", q.ID+"_") {
			return fmt.Errorf("ambiguous side job %q", q.ID)
		}
	}
	f.sides = append(f.sides, s)
	return nil
}

func (s *localSide) jobs(f *fieldSession) homelandJobs {
	j := homelandJobs{f: f, home: s.home, previous: s.previous, host: s.host, kind: "side", quests: []homelandJob{s.quest}, speaker: f.place(s.host).Name}
	if s.revise != nil {
		s.revise(f, &j.quests[0])
	}
	if s.detail != nil {
		j.detail = func(row *journalEntry, m jobStep) { s.detail(f, row, m) }
	}
	j.road = s.isRoad(f)
	if len(s.road) > 0 && f.errandID() == s.home {
		j.detail = func(row *journalEntry, m jobStep) {
			if slices.Contains(s.road, m.Site) {
				row.Action = "story:leave"
				row.Objective = "Leave homeland · " + m.Task
				row.Label = row.Objective
			}
		}
	}
	j.task = func(q *homelandJob, requested string) jobStep { return s.task(f, requested) }
	j.payout = func(q *homelandJob) (string, string, bool) {
		if s.pay != nil {
			return s.pay(f, q)
		}
		if q.Item != "" {
			if !f.roomFor(companyBag) {
				return "", "", false
			}
			f.give(q.Item, q.Quantity)
		}
		return j.loot(q), "", true
	}
	return j
}

func (f *fieldSession) sideAt(id string) *localSide {
	for _, s := range f.sides {
		suffix, ok := strings.CutPrefix(id, s.quest.ID)
		if ok && strings.HasPrefix(suffix, "_") && f.done(s.previous) && s.allows(f, f.errandID(), id) {
			return s
		}
	}
	return nil
}

func (f *fieldSession) sideFrame(home string, frame *fieldFrame) {
	for _, s := range f.sides {
		if s.home != home || !f.done(s.previous) {
			continue
		}
		if frame.Side == nil {
			frame.Side = map[string]any{}
		}
		frame.Side[s.quest.ID] = s.state(f)
		s.jobs(f).appendRows(frame)
	}
}

func (f *fieldSession) sideInvitations(home string) []journalEntry {
	var rows []journalEntry
	for _, s := range f.sides {
		if home == s.home && f.done(s.previous) && !f.done(s.quest.ID) {
			if row := s.jobs(f).invitation(home); row != nil {
				rows = append(rows, *row)
			}
		}
	}
	return rows
}

func (f *fieldSession) localInvitation(home, target string) *journalEntry {
	if strings.HasPrefix(target, "side_") {
		for _, row := range f.sideInvitations(home) {
			if row.ID == target {
				return &row
			}
		}
		return nil
	}
	return f.pendingWatch(home)
}

type sideBrief struct {
	homelandJob
	Host, Previous string
}

type sideAttire struct {
	sideBrief
	Slot, Form, Display string
}

func (s *sideAttire) pay(f *fieldSession, q *homelandJob) (string, string, bool) {
	name, id, ok := f.localGear(q, s.Slot, s.Display)
	if !ok {
		return "", "", false
	}
	f.Equipment[len(f.Equipment)-1].Form = s.Form
	if q.Item != "" {
		f.give(q.Item, q.Quantity)
		name += fmt.Sprintf(" · %s ×%d", f.material(q.Item).Name, q.Quantity)
	}
	return name, id, true
}

func sideRecipe(f *fieldSession, q *homelandJob, trained string) (string, string, bool) {
	if !f.roomFor(companyBag) {
		return "", "", false
	}
	count, notes := q.Quantity, q.Reward
	for _, r := range f.economy.Recipes {
		if r.ID == q.Item && f.tradeLevel(r.Profession) >= r.Level && f.knowsPattern(r) {
			count++
			notes = trained
			break
		}
	}
	f.give(q.Item, count)
	return fmt.Sprintf("%s ×%d · %s", f.material(q.Item).Name, count, notes), "", true
}

func (s *localSide) offersRest(f *fieldSession, site fieldSite) bool {
	return s.bench != nil && f.done(s.quest.ID) && site.ID != "" && s.bench(f) == site.ID
}

func (f *fieldSession) sideRest() string {
	home := f.errandID()
	if home == "" {
		return ""
	}
	for _, s := range f.sides {
		if s.bench != nil && s.home == home && f.done(s.quest.ID) {
			id := s.bench(f)
			if id == "" {
				continue
			}
			site := f.place(id)
			if f.anchor().dist(site.point) <= f.rules.Rested.Radius && f.mesh.clear(f.anchor(), site.point) {
				return site.Name
			}
		}
	}
	return ""
}

func sideExtra(f *fieldSession, q *homelandJob, extra string) (string, string, bool) {
	if !f.roomFor(companyBag) {
		return "", "", false
	}
	f.give(q.Item, q.Quantity)
	f.give(extra, 1)
	return fmt.Sprintf("%s ×%d · %s ×1", f.material(q.Item).Name, q.Quantity, f.material(extra).Name), "", true
}

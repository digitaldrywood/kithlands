package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	ivaPrefix  = "toll_pier_iva_"
	ivaMesh    = "iva_mesh"
	ivaSting   = "iva_sting"
	ivaWrapped = "iva:wrapped"
	ivaLift    = "iva:lift"
	nettleBell = "iva_jelly"
)

type ferryNets struct {
	Jobs                                                              []riverJob
	Aid, Braced, Seal, Boat, Held, Helper, Coda, Assembly, Wrap, Slot string
	Rope                                                              [3]string
	Extra                                                             int
}

func (f *fieldSession) initFerryNets(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_ferry_nets.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.nets
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 2 || d.Extra <= 0 || strings.Count(d.Helper, "%d") != 1 || slices.Contains(d.Rope[:], "") || slices.Contains([]string{d.Aid, d.Braced, d.Seal, d.Boat, d.Held, d.Helper, d.Coda, d.Assembly, d.Wrap, d.Slot}, "") {
		return fmt.Errorf("invalid net rescue")
	}
	for i, id := range []string{ivaMesh, ivaSting} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Level != 4 || len(j.Steps) != 3 || q.XP <= 0 || q.Name == "" || q.Description == "" || q.ReturnNote == "" || q.ReadyLine == "" {
			return fmt.Errorf("invalid ferry rescue %s", id)
		}
		q.Goal, q.Event, q.To, q.Objective = len(j.Steps), "nets:"+q.ID, j.Steps[0].Site, j.Steps[0].Task
		if i == 1 {
			q.After = ivaMesh
		}
	}
	return f.mergeRealms(realmLayer{"iva_nets", b})
}

func (f *fieldSession) checkFerryNets() error {
	d := &f.secondToll.nets
	for i, j := range d.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing net diver")
		}
		for n, s := range j.Steps {
			if !strings.HasPrefix(s.Site, ivaPrefix) || f.place(s.Site).Kind != "toll" || s.Line == "" || s.Task == "" || len(s.Choices) != [2][3]int{{2, 3, 1}, {2, 1, 1}}[i][n] || s.Correct < 0 || s.Correct >= len(s.Choices) {
				return fmt.Errorf("invalid net rescue site %q", s.Site)
			}
		}
	}
	if d.Jobs[1].Quest.Quality != 1 || d.Jobs[0].Quest.Quality != 0 || f.material(d.Wrap).Use != "Bandage" {
		return fmt.Errorf("invalid mesh supplies")
	}
	f.economy.Drops.QuestSlots[ivaSting] = d.Slot
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool {
		return p.ID == nettleBell && p.Level == 4 && p.Kind == "slime" && p.dist(f.place(d.Jobs[1].Steps[1].Site).point) < 8
	}) {
		return fmt.Errorf("missing nettle bell")
	}
	return nil
}

func (f *fieldSession) ferryNetBook(book []questDef) []questDef {
	d := &f.secondToll.nets
	for _, j := range d.Jobs {
		q := j.Quest
		if !f.done(q.After) {
			break
		}
		if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.completedOrigin(f.conch.Home) || !slices.Contains(f.Lineup[:f.Progress.Size], f.conch.Home) || f.activeLevel() < q.Level) {
			break
		}
		if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == ivaSting {
				q.Coda = d.Coda
			}
		} else {
			s := j.Steps[n]
			q.To, q.Objective = s.Site, s.Task
		}
		if q.ID == ivaSting && f.Marks[ferryService] == ferryAssaySeal && slices.Contains(f.Lineup[:f.Progress.Size], f.conch.Home) {
			q.Description += " " + d.Seal
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) nettleLoose() bool {
	return f.Marks["accepted:"+ivaSting] > 0 && f.Marks["nets:"+ivaSting] == 2 && !f.done(ivaSting)
}

func (f *fieldSession) prepareNettleBell() {
	if f.nettleLoose() {
		return
	}
	if e := f.foe(nettleBell); e != nil {
		e.disengage()
		e.HP, e.Returning = 0, false
		if f.Target == nettleBell {
			f.Target = ""
		}
	}
}

func (f *fieldSession) ferryNetAction(site string) (questDef, int, riverStep) {
	for _, j := range f.secondToll.nets.Jobs {
		q := j.Quest
		if f.done(q.ID) || !f.done(q.After) || f.Marks["accepted:"+q.ID] == 0 {
			continue
		}
		if n := f.progress(q); n >= 0 && n < q.Goal && site == j.Steps[n].Site {
			return q, n, j.Steps[n]
		}
	}
	return questDef{}, 0, riverStep{}
}

func (f *fieldSession) ferryNetBandage() bool {
	item := f.secondToll.nets.Wrap
	return f.hasProfession("First Aid") && f.count(item) > 0 && f.count(item) > f.ingredientClaims().needed(item)
}

func (f *fieldSession) ferryNetCard(site string, c *councilCard, add func(string, string)) *councilCard {
	q, n, s := f.ferryNetAction(site)
	if q.ID == "" {
		return nil
	}
	d := &f.secondToll.nets
	c.Quest, c.Question, c.Clue = q.Name, s.Task, s.Line
	lift := 0
	switch {
	case q.ID == ivaMesh && n == 0:
		c.Question = d.Aid
	case q.ID == ivaMesh && n == 1:
		lift = min(2, max(0, f.Marks[ivaLift]))
		c.Question = d.Rope[lift]
	case q.ID == ivaSting && n == 1 && f.Marks[ferryService] == ferryAssaySeal && slices.Contains(f.Lineup[:f.Progress.Size], f.conch.Home):
		c.Question = d.Seal
	}
	if f.Marks["retry:"+site] > 0 {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		if q.ID == ivaMesh && n == 0 && i == 1 && !f.ferryNetBandage() {
			continue
		}
		add(fmt.Sprintf("%s:%d:%d:%d", q.ID, n, lift, i), label)
	}
	return c
}

func (f *fieldSession) ferryNetReply(site, verb string) {
	q, n, s := f.ferryNetAction(site)
	if q.ID == "" {
		return
	}
	d := &f.secondToll.nets
	lift := f.Marks[ivaLift]
	for i := range s.Choices {
		if verb != fmt.Sprintf("%s:%d:%d:%d", q.ID, n, lift, i) {
			continue
		}
		delete(f.Marks, "retry:"+site)
		f.dirty = true
		switch {
		case q.ID == ivaMesh && n == 0 && i == 1:
			if !f.ferryNetBandage() || !f.take(d.Wrap, 1) {
				return
			}
			f.Marks[ivaWrapped] = 1
			f.questItem(q.Event, 1)
		case q.ID == ivaMesh && n == 1:
			if lift != i {
				delete(f.Marks, ivaLift)
				f.Marks["retry:"+site] = 1
				return
			}
			if lift < 2 {
				f.Marks[ivaLift]++
				return
			}
			delete(f.Marks, ivaLift)
		case q.ID == ivaSting && n == 2:
			f.detourHost = ""
			f.Progress.Message = s.Task
			return
		case i != s.Correct:
			f.Marks["retry:"+site] = 1
			return
		}
		f.questItem(q.Event, 1)
		f.detourHost = ""
		f.Progress.Message = q.ReturnNote
		if q.ID == ivaSting && n == 1 {
			f.revivePatrol(nettleBell)
		}
		for _, j := range d.Jobs {
			if next := f.progress(q); j.Quest.ID == q.ID && next < q.Goal {
				f.Progress.Message = j.Steps[next].Task
			}
		}
		if q.ID == ivaMesh && n == 0 && i == 1 {
			f.Progress.Message = d.Braced + " " + f.Progress.Message
		}
		return
	}
}

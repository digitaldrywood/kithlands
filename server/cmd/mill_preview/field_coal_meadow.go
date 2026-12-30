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
	flockPrefix = coalPrefix + "flock_"
	flockHunt   = "coal:ragtooth"
	flockKid    = "coal:kid"
	flockCall   = "coal:notes"
	flockWolf   = "flock_fang"
)

type coalMeadow struct {
	Wool                                                       flockWool
	Braid                                                      braidPattern
	Jobs                                                       []coalJob
	Tracker, Inspect, Bad, Again, Hunt, Danger, Retreat, Prize string
	Calls                                                      [][]int
	Signals, Endings                                           []string
}

func (f *fieldSession) initCoalMeadow(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_coal_meadow.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.coal.Meadow
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 5 || len(d.Signals) != 2 || len(d.Calls) != 2 || len(d.Endings) != 2 || d.Tracker == "" || d.Inspect == "" || d.Bad == "" || d.Again == "" || d.Hunt == "" || d.Danger == "" || d.Retreat == "" {
		return fmt.Errorf("incomplete meadow instructions")
	}
	for _, call := range d.Calls {
		if len(call) < 2 || slices.Min(call) < 0 || slices.Max(call) > 1 {
			return fmt.Errorf("invalid milking call")
		}
	}
	prev := "coal_flue"
	for i, id := range []string{"coal_foldcount", "coal_hoof", "coal_call", "coal_stray", "coal_ragtooth"} {
		j := &d.Jobs[i]
		q := &j.Quest
		goal, level := 3, 14
		if i == 4 {
			goal, level = 2, 15
		}
		if q.ID != id || q.Level != level || q.Name == "" || q.Description == "" || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || q.XP <= 0 || q.Gold < 1 || len(j.Steps) != goal || (i == 4 && (j.Alternate.Site == "" || len(j.Steps[0].Choices) != 2)) || i == 2 && len(j.Steps[1].Choices) != 2 {
			return fmt.Errorf("invalid meadow task %s", id)
		}
		q.After, q.Goal, q.Event, q.NPC = prev, goal, "meadow:"+id, "coal_gwen"
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	return f.mergeRealms(realmLayer{"coal_meadow", b})
}

func (f *fieldSession) checkCoalMeadow() error {
	if err := f.checkBraid(); err != nil {
		return err
	}
	d := &f.secondToll.coal.Meadow
	if f.material(d.Prize).ID == "" || !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == flockWolf && p.Level == 15 && f.inCoal(p.point) }) {
		return fmt.Errorf("missing meadow hunt")
	}
	return d.Wool.check(f, d.Jobs[4].Quest)
}

func (f *fieldSession) flockStep(j *coalJob, n int, site string) riverStep {
	d := &f.secondToll.coal.Meadow
	s := j.Steps[n]
	switch j.Quest.ID {
	case "coal_foldcount":
		for _, w := range j.Steps {
			if f.Marks["wool:"+w.Site] == 0 && (site == "" || site == w.Site) {
				return w
			}
		}
		return riverStep{}
	case "coal_call":
		if n == 1 {
			index := int(f.Seed & 1)
			call := d.Calls[index]
			k := f.Marks[flockCall]
			if k < 0 || k >= len(call) {
				k = 0
			}
			s.Correct = call[k]
			s.Task = fmt.Sprintf(d.Again, k+1, len(call)) + " · " + s.Task
			s.Line = d.Signals[index] + " " + s.Line
			if f.Marks["retry:"+s.Site] > 0 {
				s.Line = d.Bad + " " + s.Line
			}
		}
	case "coal_ragtooth":
		if n == 1 && f.Marks[flockHunt] == 2 {
			if site == j.Steps[0].Site {
				s = j.Steps[0]
				s.Choices = s.Choices[:1]
			} else {
				s = j.Alternate
				s.Task, s.Line = d.Hunt, d.Danger
				s.Choices = []string{d.Retreat}
			}
		}
	}
	return s
}

func (f *fieldSession) flockBook(book []questDef) []questDef {
	d := &f.secondToll.coal.Meadow
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := j.Quest
		if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done(q.After) || f.activeLevel() < q.Level || f.coalPass() < 0) {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == "coal_foldcount" && !f.done(q.ID) {
				q.ReadyLine += " " + d.Braid.Lead
			}
			if k := f.Marks[flockHunt]; q.ID == "coal_ragtooth" && k >= 1 && k <= 2 {
				q.Coda = d.Endings[k-1]
				q.ReadyLine += " " + q.Coda
				if f.Marks[braidMade] == 0 {
					q.ReadyLine += " " + d.Braid.Hint
				}
			}
		} else {
			s := f.flockStep(j, n, "")
			q.To, q.Objective = s.Site, s.Task
			if q.ID == "coal_hoof" && n == 0 && f.Marks[braidMade] == 0 {
				q.Description += " " + d.Braid.Lead
			}
		}
		if f.woolOffer(q) && !f.done(q.ID) {
			if f.progress(q) >= q.Goal {
				q.Benefit = ""
			} else {
				q.Benefit += " " + d.Wool.Lead
			}
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) currentFlock() (*coalJob, int) {
	d := &f.secondToll.coal.Meadow
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); f.Marks["accepted:"+q.ID] > 0 && n < q.Goal {
			return j, n
		}
		break
	}
	return nil, 0
}

func (f *fieldSession) flockCard(site string, c *councilCard, add func(string, string)) *councilCard {
	if f.canBraid(site) {
		return f.braidCard(c, add)
	}
	j, n := f.currentFlock()
	if j == nil {
		return nil
	}
	s := f.flockStep(j, n, site)
	if site != s.Site {
		return nil
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if f.Marks["retry:"+site] > 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for k, label := range s.Choices {
		s.offer(c, add, fmt.Sprintf("%d:%d", n, k), label)
	}
	if j.Quest.ID == "coal_hoof" && n == 0 && f.rules.Tracking.Hunter != "" && f.hero(f.Lineup[f.Leader]).ClassID == f.rules.Tracking.Hunter {
		s.offer(c, add, "track", f.secondToll.coal.Meadow.Tracker)
	}
	return c
}

func (f *fieldSession) flockReply(site, verb string) {
	if f.canBraid(site) {
		f.finishBraid(verb)
		return
	}
	j, n := f.currentFlock()
	if j == nil {
		return
	}
	q := j.Quest
	s := f.flockStep(j, n, site)
	if site != s.Site {
		return
	}
	d := &f.secondToll.coal.Meadow
	k, advance := 0, 1
	if strings.HasSuffix(verb, ":1") {
		k = 1
	}
	switch {
	case q.ID == "coal_foldcount":
		f.questItem("wool:"+site, 1)
	case q.ID == "coal_hoof" && verb == "track":
		advance = 2
	case q.ID == "coal_call" && n == 1:
		call := d.Calls[int(f.Seed&1)]
		next := f.Marks[flockCall] + 1
		delete(f.Marks, "retry:"+site)
		if k != s.Correct || next > len(call) || next < 1 {
			next = 0
			f.Marks["retry:"+site] = 1
		}
		f.Marks[flockCall] = next
		f.dirty = true
		if next < len(call) {
			f.detourHost = site
			f.Progress.Message = f.flockStep(j, n, site).Line
			return
		}
		f.Marks[flockKid] = 1
	case q.ID == "coal_call" && n == 2:
		f.Marks[flockKid] = 2
	case q.ID == "coal_ragtooth" && n == 0:
		f.Marks[flockHunt] = k + 1
	case q.ID == "coal_ragtooth" && f.Marks[flockHunt] == 2:
		if site == j.Steps[0].Site {
			f.Marks[flockHunt] = 1
			f.dirty = true
			f.Progress.Message = j.Steps[1].Task
		} else {
			f.Progress.Message = d.Retreat
		}
		return
	case k != s.Correct:
		f.Marks["retry:"+site] = 1
		f.Progress.Message = s.Retry
		f.dirty = true
		return
	}
	f.questItem(q.Event, advance)
	f.Progress.Message = q.ReturnNote
	if n+advance < q.Goal {
		f.Progress.Message = f.flockStep(j, n+advance, "").Task
		if q.ID == "coal_foldcount" {
			f.Progress.Message = d.Inspect
		}
	}
}

func (f *fieldSession) flockDrop(p *lootPile) {
	if j, n := f.currentFlock(); j != nil && j.Quest.ID == "coal_ragtooth" && n == 1 && f.Marks[flockHunt] == 2 {
		f.questItem(j.Quest.Event, 1)
		p.Items = append(p.Items, f.lootMaterial(f.secondToll.coal.Meadow.Prize, 1))
	}
}

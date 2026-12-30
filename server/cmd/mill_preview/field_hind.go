package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	hindPrefix = "toll_pier_hind_"
	hindSalt   = hindPrefix + "salt"
	hindRail   = hindPrefix + "rail"
	hindHut    = hindPrefix + "hut"
	hindChoice = "hind:planks"
	hindLimit  = "hind:until"
)

type hindCensus struct {
	Driver                                lostDriver
	Jobs                                  []riverJob
	Goods                                 []pierGood
	Hunter, Late, Passage, Pantry, Guided string
	Seconds                               int
}

func (f *fieldSession) initHind(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_hind.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.hind
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 5 || len(d.Goods) != 2 || d.Hunter == "" || d.Late == "" || d.Passage == "" || d.Pantry == "" || d.Guided == "" || d.Seconds < 15 {
		return fmt.Errorf("invalid hind census")
	}
	prev := "winter_oar"
	for i, id := range []string{"hind_tracks", "hind_count", "hind_net", "hind_fog", "hind_pact"} {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != id || q.Name == "" || q.Level != []int{4, 4, 4, 5, 5}[i] || q.Description == "" || q.ReturnNote == "" || q.ReadyLine == "" || q.XP <= 0 || q.Gold < 0 || len(j.Steps) != []int{2, 2, 2, 2, 1}[i] {
			return fmt.Errorf("invalid census job %q", id)
		}
		q.NPC, q.Goal, q.After, q.Event = "hind_counter", len(j.Steps), prev, "hind:"+id
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = id
	}
	if err := d.Driver.init(); err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{"hind", b})
}

func (f *fieldSession) checkHind() error {
	d := &f.secondToll.hind
	if f.place("hind_counter").Kind != "npc" || len(d.Jobs[4].Steps[0].Choices) != 2 {
		return fmt.Errorf("missing herd keeper or pact")
	}
	for _, j := range d.Jobs {
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, hindPrefix) || f.place(s.Site).Kind != "toll" || s.Line == "" || s.Task == "" || s.Correct < 0 || s.Correct >= len(s.Choices) || j.Quest.ID != "hind_pact" && len(s.Choices) > 1 && s.Retry == "" {
				return fmt.Errorf("invalid hind station %s", s.Site)
			}
		}
	}
	for _, g := range d.Goods {
		if item := f.material(g.ID); item.ID == "" || item.Value >= g.Price {
			return fmt.Errorf("invalid pantry price %q", g.ID)
		}
	}
	return f.checkDriver()
}

func (f *fieldSession) hindStep(j riverJob, n int) riverStep {
	s := j.Steps[n]
	if j.Quest.ID == "hind_fog" && n == 1 {
		if left := f.Marks[hindLimit] - int(math.Floor(f.Elapsed)); left > 0 {
			s.Task = fmt.Sprintf("%d s · %s", left, s.Task)
		} else {
			s = j.Steps[0]
			s.Task = f.secondToll.hind.Late
		}
	}
	return s
}

func (f *fieldSession) hindBook(book []questDef) []questDef {
	for _, j := range f.secondToll.hind.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
			if q.ID == "hind_pact" && f.Marks[hindChoice] > 0 && f.Marks[hindChoice] <= len(j.Steps[0].Choices) {
				q.Coda = j.Steps[0].Choices[f.Marks[hindChoice]-1]
			}
		} else {
			s := f.hindStep(j, n)
			q.To, q.Objective = s.Site, s.Task
		}
		book = append(book, q)
	}
	return f.driverBook(book)
}

func (f *fieldSession) hindActivity(id string) (questDef, int, riverStep) {
	for _, j := range f.secondToll.hind.Jobs {
		q := j.Quest
		if f.done(q.ID) {
			continue
		}
		if n := f.progress(q); f.done(q.After) && f.Marks["accepted:"+q.ID] > 0 && n >= 0 && n < q.Goal {
			s := f.hindStep(j, n)
			if s.Site == id {
				return q, n, s
			}
		}
		break
	}
	return questDef{}, 0, riverStep{}
}

func (f *fieldSession) hindDestination(id string) string {
	if f.Marks[hindChoice] == 1 && f.done("hind_pact") {
		if id == hindRail {
			return hindSalt
		}
		if id == hindSalt {
			return hindRail
		}
	}
	return ""
}

func (f *fieldSession) hindCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.hind
	if f.driverCard(site, c, add) {
		return c
	}
	if dest := f.hindDestination(site.ID); dest != "" {
		c.Question = d.Passage + f.place(dest).Name
		add("guide", c.Question)
		return c
	}
	if site.ID == hindHut && f.done("hind_pact") && f.Marks[hindChoice] == 2 {
		c.Question = d.Pantry
		for _, g := range d.Goods {
			add(fmt.Sprintf("buy:%s:%d:%d", g.ID, g.Price, f.Gold), fmt.Sprintf("%s · %d gold", f.material(g.ID).Name, g.Price))
		}
		return c
	}
	q, n, s := f.hindActivity(site.ID)
	if q.ID == "" {
		return nil
	}
	c.Quest, c.Question, c.Clue = q.Name, s.Task, strings.ReplaceAll(s.Line, "{seconds}", fmt.Sprint(d.Seconds))
	if f.Marks["retry:"+site.ID] > 0 && s.Retry != "" {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("%s:%d:%d", q.ID, n, i), label)
	}
	if q.ID == "hind_tracks" && n == 0 && f.rules.Tracking.Hunter != "" && f.hero(f.Lineup[f.Leader]).ClassID == f.rules.Tracking.Hunter {
		add("track", d.Hunter)
	}
	return c
}

func (f *fieldSession) hindReply(site, verb string) {
	if strings.HasPrefix(verb, "driver:") {
		f.driverReply(site, verb)
		return
	}
	f.detourHost = ""
	d := &f.secondToll.hind
	if dest := f.hindDestination(site); dest != "" && verb == "guide" {
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = d.Guided
		f.dirty = true
		return
	}
	if site == hindHut && f.done("hind_pact") && f.Marks[hindChoice] == 2 {
		f.buyPierGood(d.Goods, verb)
		return
	}
	q, n, s := f.hindActivity(site)
	if q.ID == "" {
		return
	}
	if verb == "track" && q.ID == "hind_tracks" && n == 0 {
		f.questItem(q.Event, q.Goal)
		f.Progress.Message = q.ReturnNote
		return
	}
	for i := range s.Choices {
		if verb != fmt.Sprintf("%s:%d:%d", q.ID, n, i) {
			continue
		}
		switch {
		case q.ID == "hind_pact":
			f.Marks[hindChoice] = i + 1
		case q.ID == "hind_fog" && site != hindSalt:
			f.Marks[hindLimit] = int(math.Ceil(f.Elapsed)) + d.Seconds
			f.dirty = true
			if n == 1 {
				f.Progress.Message = f.hindStep(d.Jobs[3], 1).Task
				return
			}
		case i != s.Correct:
			f.Marks["retry:"+site] = 1
			f.Progress.Message = s.Retry
			f.dirty = true
			return
		}
		f.questItem(q.Event, 1)
		f.Progress.Message = q.ReturnNote
		if n+1 < q.Goal {
			for _, j := range d.Jobs {
				if j.Quest.ID == q.ID {
					f.Progress.Message = f.hindStep(j, n+1).Task
					break
				}
			}
		}
		return
	}
}

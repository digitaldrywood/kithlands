package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const housePrefix = "toll_pier_house_"

type saltHouse struct {
	Jobs          []riverJob
	Marks, Trails []string
}

func (f *fieldSession) initSaltHouse(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_salt_house.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.house
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	if len(d.Jobs) != 1 || len(d.Marks) != 2 || len(d.Trails) != 2 {
		return fmt.Errorf("incomplete Lanternhook accounts")
	}
	prev := "salt_type"
	for i := range d.Jobs {
		j := &d.Jobs[i]
		q := &j.Quest
		if q.ID != "salt_berth" || q.Name == "" || q.Description == "" || q.Level != 11 || q.XP <= 0 || q.Gold < 0 || q.ReadyLine == "" || q.ReturnNote == "" || q.Benefit == "" || len(j.Steps) != 3 {
			return fmt.Errorf("invalid Lanternhook job %q", q.ID)
		}
		q.After, q.Goal, q.Event = prev, len(j.Steps), "lanternhook:"+q.ID
		q.To, q.Objective = j.Steps[0].Site, j.Steps[0].Task
		prev = q.ID
	}
	return f.mergeRealms(realmLayer{"salthouse", b})
}

func (f *fieldSession) checkSaltHouse() error {
	for _, j := range f.secondToll.house.Jobs {
		if f.place(j.Quest.NPC).Kind != "npc" {
			return fmt.Errorf("missing Lanternhook contact %s", j.Quest.NPC)
		}
		for _, s := range j.Steps {
			if !strings.HasPrefix(s.Site, housePrefix) || f.place(s.Site).Kind != "toll" || s.Line == "" || s.Task == "" || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || s.Retry == "" {
				return fmt.Errorf("invalid Lanternhook stop %q", s.Site)
			}
		}
	}
	return nil
}

func (f *fieldSession) houseStep(j riverJob, n int) riverStep {
	s := j.Steps[n]
	d := &f.secondToll.house
	if j.Quest.ID == "salt_berth" && n > 0 {
		s.Correct = int(uint64(f.Seed) >> 3 & 1)
		clue := d.Marks[s.Correct]
		if n == 2 {
			clue = d.Trails[s.Correct]
		}
		s.Task += " " + clue
		s.Line = clue + " " + s.Line
	}
	return s
}

func (f *fieldSession) houseBook(book []questDef) []questDef {
	for _, j := range f.secondToll.house.Jobs {
		q := j.Quest
		if !f.done(q.After) || f.activeLevel() < q.Level && !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 {
			break
		}
		if n := f.progress(q); f.done(q.ID) || n >= q.Goal {
			q.To, q.Objective = q.NPC, q.ReturnNote
		} else {
			s := f.houseStep(j, n)
			q.To, q.Objective = s.Site, s.Task
		}
		book = append(book, q)
	}
	return book
}

func (f *fieldSession) houseJob(site string) (*riverJob, int, riverStep) {
	for i := range f.secondToll.house.Jobs {
		j := &f.secondToll.house.Jobs[i]
		q := j.Quest
		n := f.progress(q)
		if f.done(q.After) && !f.done(q.ID) && f.Marks["accepted:"+q.ID] > 0 && n < q.Goal && j.Steps[n].Site == site {
			return j, n, f.houseStep(*j, n)
		}
	}
	return nil, 0, riverStep{}
}

func (f *fieldSession) houseCard(site fieldSite, c *councilCard, add func(string, string)) *councilCard {
	j, n, s := f.houseJob(site.ID)
	if j == nil {
		return nil
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	if f.Marks["retry:"+site.ID] > 0 {
		c.Question = s.Retry
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("%d:%d", n, i), label)
	}
	return c
}

func (f *fieldSession) houseReply(site, verb string) {
	j, n, s := f.houseJob(site)
	if j == nil {
		return
	}
	f.detourHost = ""
	if verb != fmt.Sprintf("%d:%d", n, s.Correct) {
		f.questItem("retry:"+site, 1)
		f.Progress.Message = s.Retry
		return
	}
	f.questItem(j.Quest.Event, 1)
	f.Progress.Message = j.Quest.ReturnNote
	if n+1 < j.Quest.Goal {
		f.Progress.Message = f.houseStep(*j, n+1).Task
	}
}

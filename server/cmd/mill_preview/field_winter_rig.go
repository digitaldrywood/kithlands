package main

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	rigDown  = "rig:down"
	rigSpent = "rig:spent"
	rigFirst = "rig:first"
	rigBack  = "rig:back"
	rigRetry = "rig:retry"
	rigWave  = "rig:wave"
)

type winterRig struct {
	Quest                                                                                                              questDef
	Fare                                                                                                               riverStep
	Lead, News, Task, Rules, Board, Rider, Quick, First, Second, Back, Erase, Stuck, Launch, Ready, Split, SecondGuard string
	Riders                                                                                                             []struct {
		Name  string
		Turns int
	}
	Turns int
}

func (f *fieldSession) initRig(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_winter_rig.json"))
	if err != nil {
		return err
	}
	d := &f.secondToll.cargo.rig
	if err = json.Unmarshal(b, d); err != nil {
		return err
	}
	q := &d.Quest
	if q.ID != "winter_rig" || q.Level != 6 || q.XP <= 0 || q.Gold != 0 || len(d.Riders) != 4 || len(d.Fare.Choices) != 3 || !strings.HasPrefix(d.Fare.Site, cargoPrefix) || slices.Contains([]string{q.Name, q.Description, q.ReadyLine, q.Benefit, q.ReturnNote, q.Coda, d.Lead, d.News, d.Fare.Line, d.Fare.Task, d.Fare.Retry, d.Task, d.Rules, d.Board, d.Rider, d.Quick, d.First, d.Second, d.Back, d.Erase, d.Stuck, d.Launch, d.Ready, d.Split, d.SecondGuard}, "") {
		return fmt.Errorf("incomplete winter rig")
	}
	var times []int
	for _, r := range d.Riders {
		if r.Name == "" || r.Turns <= 0 {
			return fmt.Errorf("missing winter rider")
		}
		times = append(times, r.Turns)
	}
	slices.Sort(times)
	if d.Turns < times[0]+3*times[1]+times[3] {
		return fmt.Errorf("too little brake line")
	}
	q.Goal, q.Event = 2, "pier:"+q.ID
	return f.mergeRealms(realmLayer{"winterrig", b})
}

func (f *fieldSession) appendRig(book []questDef) []questDef {
	d := &f.secondToll.cargo.rig
	q := d.Quest
	if !f.done(q.ID) && f.Marks["accepted:"+q.ID] == 0 && (!f.done("lift_tariff") || !f.completedOrigin("kest") || f.activeLevel() < q.Level) {
		return book
	}
	q.To, q.Objective = d.Fare.Site, d.Fare.Task
	if n := f.progress(q); n >= q.Goal || f.done(q.ID) {
		q.To, q.Objective = q.NPC, q.ReturnNote
	} else if n == 1 {
		q.Objective = d.Task
	}
	return append(book, q)
}

func (d *winterRig) riderLabel(i int) string {
	r := d.Riders[i]
	if r.Turns == 1 {
		return fmt.Sprintf(d.Quick, r.Name)
	}
	return fmt.Sprintf(d.Rider, r.Name, r.Turns)
}

func (f *fieldSession) rigPick(i int) string {
	return fmt.Sprintf("pick:%d:%d:%d:%d:%d", f.Marks[rigDown], f.Marks[rigFirst], f.Marks[rigBack], f.Marks[rigSpent], i)
}

func (f *fieldSession) rigCard(c *councilCard, add func(string, string)) *councilCard {
	d := &f.secondToll.cargo.rig
	q := d.Quest
	if f.Marks["accepted:"+q.ID] == 0 || f.done(q.ID) || f.progress(q) >= q.Goal || f.Marks["lift_tariff"] < 1 || f.Marks["lift_tariff"] > len(f.lift.Rates) {
		return nil
	}
	c.Quest = q.Name
	if f.progress(q) == 0 {
		c.Question = d.Fare.Task
		c.Clue = f.lift.Rates[f.Marks["lift_tariff"]-1] + ". " + d.Fare.Line
		if f.Marks[rigRetry] > 0 {
			c.Question = d.Fare.Retry
		}
		for i, label := range d.Fare.Choices {
			add(fmt.Sprintf("fare:%d", i+1), label)
		}
		return c
	}
	down, first, back := f.Marks[rigDown], f.Marks[rigFirst], f.Marks[rigBack] > 0
	left := d.Turns - f.Marks[rigSpent]
	c.Question = fmt.Sprintf(d.Board, left, bits.OnesCount(uint(down)))
	c.Clue = d.Rules
	if down == 15 {
		c.Clue = d.Ready
		add("launch", d.Launch)
		return c
	}
	if first < 0 || first > len(d.Riders) {
		c.Clue = d.Stuck
		add("erase", d.Erase)
		return c
	}
	prompt := d.First
	if back {
		prompt = d.Back
	} else if first != 0 {
		prompt = fmt.Sprintf(d.Second, d.riderLabel(first-1))
	}
	c.Question += " · " + prompt
	for i, r := range d.Riders {
		if (down&(1<<i) != 0) != back || first == i+1 || r.Turns > left {
			continue
		}
		add(f.rigPick(i+1), d.riderLabel(i))
	}
	if len(c.Replies) == 0 {
		c.Clue = d.Stuck
	}
	if down != 0 || first != 0 {
		add("erase", d.Erase)
	}
	return c
}

func (f *fieldSession) rigReply(verb string) {
	d := &f.secondToll.cargo.rig
	q := d.Quest
	f.dirty = true
	if f.progress(q) == 0 {
		if verb != fmt.Sprintf("fare:%d", f.Marks["lift_tariff"]) {
			f.Marks[rigRetry] = 1
			return
		}
		delete(f.Marks, rigRetry)
		f.questItem(q.Event, 1)
		return
	}
	if verb == "erase" || verb == "launch" {
		for _, id := range []string{rigDown, rigFirst, rigSpent, rigBack} {
			delete(f.Marks, id)
		}
		if verb == "launch" {
			f.questItem(q.Event, 1)
			f.detourHost = ""
			f.Progress.Message = q.ReturnNote
		}
		return
	}
	down, first := f.Marks[rigDown], f.Marks[rigFirst]
	i := 1
	for i <= len(d.Riders) && verb != f.rigPick(i) {
		i++
	}
	if i > len(d.Riders) {
		return
	}
	switch {
	case f.Marks[rigBack] != 0:
		delete(f.Marks, rigBack)
		f.Marks[rigDown] = down &^ (1 << (i - 1))
		f.Marks[rigSpent] += d.Riders[i-1].Turns
	case first == 0:
		f.Marks[rigFirst] = i
	default:
		delete(f.Marks, rigFirst)
		f.Marks[rigDown] = down | (1 << (first - 1)) | (1 << (i - 1))
		f.Marks[rigSpent] += max(d.Riders[i-1].Turns, d.Riders[first-1].Turns)
		if f.Marks[rigDown] != 15 {
			f.Marks[rigBack] = 1
		}
	}
}

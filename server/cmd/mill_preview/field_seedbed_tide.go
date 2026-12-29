package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type tideRoot struct {
	Quay, Crop, Miss                                 string
	Forks, Ends, Readings, Signs, Next               []string
	Branch, Trace, Save, Supply, Wait, Collect, Lead utilityStop
	Answers                                          [][3]int
	Rewards                                          []seamStore
	Threshold                                        int
}

func (d *tideRoot) check(f *fieldSession) error {
	if len(d.Answers) != 2 || len(d.Forks) != 2 || len(d.Ends) != 2 || len(d.Readings) != 2 || len(d.Signs) != 2 || len(d.Next) != 2 || len(d.Rewards) != 3 || d.Crop == "" || d.Threshold < 1 || d.Miss == "" {
		return fmt.Errorf("invalid tide root path")
	}
	for _, answers := range d.Answers {
		for _, n := range answers {
			if n < 0 || n > 1 {
				return fmt.Errorf("invalid tide answer")
			}
		}
	}
	sites := []string{d.Quay, d.Forks[0], d.Forks[1], d.Ends[0], d.Ends[1]}
	for i, site := range sites {
		if f.place(site).Kind != "utility" || slices.Index(sites, site) != i {
			return fmt.Errorf("invalid tide post %q", site)
		}
	}
	for i, s := range []utilityStop{d.Branch, d.Trace, d.Save, d.Supply, d.Wait, d.Collect, d.Lead} {
		if s.Action == "" || len(s.Choices) != []int{2, 2, 2, 3, 1, 1, 1}[i] {
			return fmt.Errorf("invalid tide step %d", i)
		}
	}
	for _, r := range d.Rewards {
		if r.Quantity < 1 || r.Item == "" {
			return fmt.Errorf("invalid root parcel")
		}
	}
	return nil
}

func (d *tideRoot) cropCount(f *fieldSession) int {
	return f.Marks["harvest:"+d.Crop]
}

func (d *tideRoot) stop(f *fieldSession, q questDef, site string) utilityStop {
	side := int(uint64(f.Seed) % 2)
	trail := f.Marks[d.Quay+":shore"]
	if site == d.Quay && (trail == 1 || trail == 2) {
		s := d.Lead
		s.Question = d.Next[side]
		s.Site = site
		s.Value = 7
		s.Revision = f.Marks[q.Event+":turn"]*8 + s.Value
		return s
	}
	switch trail {
	case 1:
		if site != d.Forks[side] {
			return utilityStop{}
		}
	case 2:
		if site != d.Ends[side] {
			return utilityStop{}
		}
	default:
		if site != d.Quay {
			return utilityStop{}
		}
	}
	var s utilityStop
	switch trail {
	case 0:
		s = d.Branch
		s.Question = d.Readings[side]
		s.Value = 1
	case 1:
		s = d.Trace
		s.Question = d.Signs[side]
		s.Value = 2
	case 2:
		s = d.Save
		s.Value = 3
	case 3:
		s = d.Supply
		s.Choices = slices.Clone(s.Choices)
		for i := range 2 {
			s.Choices[i] = strings.ReplaceAll(s.Choices[i], "{item}", d.Rewards[i].label(f))
		}
		s.Value = 4
	case 4:
		left := f.Marks[d.Quay+":due"] - d.cropCount(f)
		if left > 0 {
			s = d.Wait
			s.Clue = strings.ReplaceAll(s.Clue, "{left}", strconv.Itoa(left))
			s.Value = 5
		} else {
			s = d.Collect
			s.Clue = strings.ReplaceAll(s.Clue, "{item}", d.Rewards[2].label(f))
			s.Value = 6
		}
	default:
		return utilityStop{}
	}
	if f.Marks[q.Event+":salt"] != 0 && trail < 3 {
		s.Question = d.Miss + " " + s.Question
	}
	s.Site = site
	s.Revision = f.Marks[q.Event+":turn"]*8 + s.Value
	return s
}

func (d *tideRoot) resolve(f *fieldSession, q questDef, s utilityStop, choice int) {
	f.detourHost = ""
	key := d.Quay + ":shore"
	side := int(uint64(f.Seed) % 2)
	switch s.Value {
	case 1, 2, 3:
		if choice != d.Answers[side][s.Value-1] {
			f.Marks[q.Event+":salt"] = 1
			f.Progress.Message = d.Miss
			f.detourHost = s.Site
			return
		}
		delete(f.Marks, q.Event+":salt")
		f.questItem(key, 1)
		f.Progress.Message = d.Next[side]
		if s.Value == 3 {
			f.Progress.Message = d.Supply.Question
		}
	case 7:
		f.Progress.Message = s.Question
	case 5:
		f.Progress.Message = s.Clue
	case 4, 6:
		if s.Value == 4 && choice == 2 {
			return
		}
		if s.Value == 6 {
			choice = 2
		}
		r := d.Rewards[choice]
		if f.material(r.Item).Name == "" {
			return
		}
		if s.Value == 4 {
			f.Marks[d.Quay+":share"] = choice + 1
			f.questItem(key, 1)
		}
		f.Marks[d.Quay+":due"] = d.cropCount(f) + d.Threshold
		f.give(r.Item, r.Quantity)
		f.Progress.Message = r.label(f)
		f.chestReceipt(f.place(s.Site), f.Progress.Message)
	}
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

type leveeShelter struct {
	House                                   string
	Bells, Stories, Counts, Leads, Mistakes []string
	Offer, Post, Wait, Assign               utilityStop
	Split                                   string
}

func (d *leveeShelter) check(f *fieldSession) error {
	if len(d.Bells) != 2 || d.Bells[0] == d.Bells[1] || d.House == "" || slices.Contains(d.Bells, d.House) || len(d.Stories) != 2 || len(d.Counts) != 2 || len(d.Leads) != 3 || len(d.Mistakes) != 2 || d.Split == "" || len(d.Offer.Choices) != 2 || len(d.Post.Choices) != 3 || len(d.Wait.Choices) != 1 || len(d.Assign.Choices) != 3 {
		return fmt.Errorf("incomplete levee shelter")
	}
	for _, id := range []string{d.House, d.Bells[0], d.Bells[1]} {
		if f.place(id).Kind != "utility" {
			return fmt.Errorf("missing shelter post %q", id)
		}
	}
	return nil
}

func leveeCalls(seed int64, side int) (int, int) {
	return (int(uint64(seed)%2) + side) % 2, (int(uint64(seed)/2%2) + side) % 2
}

func (l *shelterLesson) leveeStop(f *fieldSession, q questDef, site string) utilityStop {
	d := &l.Levee
	calls := f.Marks[q.Event+":calls"] & 3
	started := f.Marks[q.Event+":aid"] > 0
	var s utilityStop
	if site == d.House {
		switch {
		case f.Marks[q.Event+":"+site] > 0:
			s = l.Stay
			s.Value = 11
		case !started:
			s = d.Offer
			s.Value = 1
		case calls != 3:
			s = d.Wait
			s.Clue = d.Leads[calls]
			s.Value = 2
		default:
			s = d.Assign
			_, west := leveeCalls(f.Seed, 0)
			s.Question = strings.ReplaceAll(s.Question, "{west}", d.Counts[west])
			s.Question = strings.ReplaceAll(s.Question, "{east}", d.Counts[1-west])
			if f.Marks[q.Event+":split"] > 0 {
				s.Clue = d.Split
			}
			s.Value = 3
		}
	} else {
		side := slices.Index(d.Bells, site)
		if side < 0 || !started || calls&(1<<side) != 0 {
			return utilityStop{}
		}
		crew, group := leveeCalls(f.Seed, side)
		s = d.Post
		s.Question = d.Stories[crew] + " " + d.Counts[group]
		if f.Marks[q.Event+":wrong"] == side+1 {
			s.Clue = d.Mistakes[crew]
		}
		s.Value = 4 + side
	}
	s.Site = site
	s.Revision = f.Marks[q.Event+":turn"]
	return s
}

func (l *shelterLesson) leveeReply(f *fieldSession, q questDef, s utilityStop, choice int) {
	d := &l.Levee
	k := q.Event
	f.questItem(k+":turn", 1)
	f.detourHost = ""
	switch s.Value {
	case 1:
		if choice == 0 {
			f.Marks[k+":aid"] = 1
			f.Progress.Message = d.Leads[0]
		}
	case 2, 11:
		f.Progress.Message = s.Clue
	case 3:
		if choice == 2 {
			return
		}
		_, west := leveeCalls(f.Seed, 0)
		if choice != west {
			f.Marks[k+":split"] = 1
			f.Progress.Message = d.Split
			f.detourHost = s.Site
			return
		}
		delete(f.Marks, k+":split")
		f.questItem(k+":"+s.Site, 1)
		f.questItem("pilgrim_refuges", 1)
		f.Progress.Message = l.Welcome
	case 4, 5:
		if choice == 2 {
			return
		}
		side := s.Value - 4
		crew, _ := leveeCalls(f.Seed, side)
		bell := f.place(s.Site)
		f.events = append(f.events, fieldEvent{Kind: "conch_note", Target: s.Site, Label: l.Tones[choice], X: bell.X, Z: bell.Z})
		if choice != crew {
			f.Marks[k+":wrong"] = side + 1
			f.Progress.Message = d.Mistakes[crew]
			f.detourHost = s.Site
			return
		}
		delete(f.Marks, k+":wrong")
		f.Marks[k+":calls"] |= 1 << side
		f.Progress.Message = l.leveeStop(f, q, d.House).Clue
		if f.Marks[k+":calls"] == 3 {
			f.Progress.Message = d.Assign.Objective
		}
	}
}

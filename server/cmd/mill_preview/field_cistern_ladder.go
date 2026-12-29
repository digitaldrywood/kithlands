package main

import (
	"fmt"
	"slices"
)

const (
	choirLadder = "cistern:ladder"
	choirSlip   = "cistern:slip"
)

type cisternLadder struct {
	Landing, Class, Lesson, Lead, Rig, Retry, Open, Climb string
	Stops                                                 []string
}

func (l *cisternLadder) check(f *fieldSession, d *ashCistern) error {
	s := f.place(l.Landing)
	if !f.inChoir(s.point) || s.Kind != "toll" || l.Lesson == "" || f.classUtilities[l.Class].Quest.ID != l.Lesson || len(l.Stops) != len(d.Loads) || l.Stops[0] == l.Stops[1] || slices.Contains(l.Stops, "") || slices.Contains([]string{l.Lead, l.Rig, l.Retry, l.Open, l.Climb}, "") {
		return fmt.Errorf("invalid cistern ladder")
	}
	for _, step := range d.Steps {
		if step.Site == l.Landing {
			return fmt.Errorf("overlapping cistern ladder")
		}
	}
	return nil
}

func (f *fieldSession) canRigCistern(d *ashCistern) bool {
	u, q, ok := f.currentUtility()
	return ok && u.Class == d.Ladder.Class && f.done(q.ID)
}

func (f *fieldSession) cisternLadderAccess(d *ashCistern, site string) string {
	sled := d.Steps[3].Site
	if site != sled && site != d.Ladder.Landing {
		return ""
	}
	if !f.done(d.Quest.ID) && (f.Marks["accepted:"+d.Quest.ID] == 0 || f.progress(d.Quest) < d.Quest.Goal) {
		return ""
	}
	if f.Marks[choirLadder] == 0 {
		if site == sled && f.canRigCistern(d) {
			return "rig"
		}
		return ""
	}
	if site == sled {
		return d.Ladder.Landing
	}
	return sled
}

func (f *fieldSession) cisternLadderCard(d *ashCistern, site string, c *councilCard, add func(string, string)) bool {
	dest := f.cisternLadderAccess(d, site)
	if dest == "" {
		return false
	}
	l := d.Ladder
	c.Quest = d.Quest.Name
	if dest == "rig" {
		c.Question = l.Rig
		c.Clue = d.Loads[f.shoalIndex(choirRoof)].Order
		if f.Marks[choirSlip] != 0 {
			c.Question = l.Retry
		}
		for i, label := range l.Stops {
			add(fmt.Sprintf("cistern:ladder:%d", i), label)
		}
	} else {
		c.Clue = l.Open
		add("cistern:ladder:climb", fmt.Sprintf(l.Climb, f.place(dest).Name))
	}
	add("cistern:leave", f.secondToll.coal.Choir.Leave)
	return true
}

func (f *fieldSession) cisternLadderReply(d *ashCistern, site, verb string) {
	dest := f.cisternLadderAccess(d, site)
	if dest == "" || f.inBattle() || !f.near(f.place(site)) || f.Progress.HP[f.Leader] <= 0 || f.Afterlife != nil && f.Afterlife.Stage != "weak" {
		return
	}
	if dest == "rig" {
		side := f.shoalIndex(choirRoof)
		if verb != fmt.Sprintf("cistern:ladder:%d", side) {
			if verb != fmt.Sprintf("cistern:ladder:%d", 1-side) {
				return
			}
			f.Marks[choirSlip] = 1
			f.dirty = true
			f.Progress.Message = d.Ladder.Retry
			return
		}
		delete(f.Marks, choirSlip)
		f.questItem(choirLadder, 1)
		f.Progress.Message = d.Ladder.Open
		return
	}
	if verb == "cistern:ladder:climb" {
		f.warpInFormation(f.place(dest).point)
		f.Progress.Message = f.place(dest).Name
	}
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	pupilTeacher = iota + 1
	pupilFind
	pupilSignal
	pupilCross
	pupilReturn
	pupilReport
	pupilRescued
)

type openingPupil struct {
	Crossing                               float64
	Leads                                  [2]string
	Name, Call, Site, Crisis, Exit, Finish string
	Signals                                []string
	First                                  int
}

func (p openingPupil) valid() bool {
	return p.Crossing > 0 && p.Crossing <= 6 && !slices.Contains([]string{p.Leads[0], p.Leads[1], p.Name, p.Call, p.Site, p.Crisis, p.Exit, p.Finish}, "") && len(p.Signals) == 2 && p.Signals[0] != p.Signals[1] && !slices.Contains(p.Signals, "") && (p.First == 0 || p.First == 1)
}

func pupilKey(id string) string { return "pupil:" + id }

func (f *fieldSession) pupilStep(id string) int {
	if id == "" || f.soloID() != id || f.Chapters[id] != homecoming || f.Visiting != "" || f.Contract != nil || f.pupilTool(id) < 0 || f.pupilTool(id) > 1 {
		return 0
	}
	n := f.Marks[pupilKey(id)]
	if n < pupilTeacher || n > pupilReport {
		return 0
	}
	return n
}

func (f *fieldSession) pupilTool(id string) int {
	return f.Marks[kitKey(id)] - openingReadySlow
}

func (f *fieldSession) pupilHome(d storyDef, c *councilCard) {
	if c.Errand == nil || len(c.Replies) == 0 || c.Replies[0].ID != "homecoming:"+d.ID || f.soloID() != d.ID || f.Chapters[d.ID] != homecoming || f.pupilTool(d.ID) < 0 || f.pupilTool(d.ID) > 1 {
		return
	}
	k := d.Opening.Kit
	p := k.Pupil
	result := f.Marks[pupilKey(d.ID)]
	switch {
	case result >= pupilRescued:
		c.Clue = p.Finish + "\n" + c.Clue
	case f.pupilStep(d.ID) != 0:
		c.Errand = nil
		c.Clue = f.currentStoryCard().Objective
		c.Replies = []answer{{ID: "pupil:" + d.ID + ":resume", Label: "Continue rescue"}, {ID: "pupil:" + d.ID + ":leave", Label: "Send the watch instead"}}
	case d.Chronicle.Watch == nil || f.Marks[lastWatch] == 0:
		c.Replies = append(c.Replies, answer{ID: "pupil:" + d.ID + ":begin", Label: "Help " + p.Name + " at " + p.Site, Preview: "Teach " + k.Tools[f.pupilTool(d.ID)].Name + " · Keep its effect for the Tern cable and bell fights."})
	}
}

func pupilSite(n int) int {
	switch n {
	case pupilTeacher, pupilReport:
		return -2
	case pupilReturn:
		return 0
	default:
		return 2
	}
}

func (f *fieldSession) pupilPoint(d storyDef, n int) point {
	x := 4.0
	if (n == pupilSignal) == (f.pupilTool(d.ID) == 0) {
		x = -4
	}
	return f.place(d.stepID(2)).point.add(point{X: x, Z: d.Opening.Kit.Pupil.Crossing})
}

func (f *fieldSession) pupilStory(d storyDef, s *storyCard) {
	n := f.pupilStep(d.ID)
	if n == 0 {
		return
	}
	k := d.Opening.Kit
	p := k.Pupil
	name := k.Tools[f.pupilTool(d.ID)].Name
	site := f.place(d.stepID(pupilSite(n)))
	s.Name = "Bring " + p.Name + " home"
	s.ChoiceSite, s.ChoiceName = "", ""
	s.Action = "use:" + site.ID
	s.Progress = fmt.Sprintf("%d / %d", n-1, pupilReport)
	s.Description = p.Call
	switch n {
	case pupilTeacher:
		s.Objective = "Ask " + d.Resident + " about " + p.Name
	case pupilFind:
		s.Objective = "Find " + p.Name + " at " + p.Site
	case pupilSignal, pupilCross:
		site.point = f.pupilPoint(d, n)
		site.ID = d.stepID(2) + "_guide"
		site.Name = p.Leads[n-pupilSignal]
		edge := "east"
		if site.X < f.place(d.stepID(2)).X {
			edge = "west"
		}
		s.Objective = p.Leads[n-pupilSignal] + " · " + edge + " mark"
		s.Description = name + " · " + p.Crisis
	case pupilReturn:
		s.Objective = "Secure " + name + " at " + d.Opening.Landmark
		s.Description = p.Exit
	case pupilReport:
		s.Objective = "Bring " + p.Name + " to " + d.Resident
		s.Description = p.Exit
	}
	s.Beacon = &site
}

func (f *fieldSession) advancePupil() {
	id := f.soloID()
	n := f.pupilStep(id)
	if n != pupilSignal && n != pupilCross || f.rider != "" || f.Progress.HP[0] <= 0 || f.inBattle() {
		return
	}
	d := f.story(id)
	if f.anchor().dist(f.pupilPoint(d, n)) > 1.45 {
		return
	}
	f.Marks[pupilKey(id)]++
	f.dirty = true
	f.Progress.Message = f.currentStoryCard().Objective
}

func (f *fieldSession) pupilCard(d storyDef) *councilCard {
	n := f.pupilStep(d.ID)
	if n == 0 || f.inBattle() || f.meeting.storySite != d.stepID(pupilSite(n)) || !f.near(f.place(f.meeting.storySite)) {
		return nil
	}
	k := d.Opening.Kit
	p := k.Pupil
	t := f.pupilTool(d.ID)
	c := &councilCard{HeroID: d.ID, Quest: "Bring " + p.Name + " home", Name: d.Resident, Clue: p.Call, Question: p.Site, Dismiss: "pupil:" + d.ID + ":decline"}
	choices := []string{"Go to " + p.Site}
	switch n {
	case pupilFind:
		c.Name, c.Clue, c.Question = p.Name, p.Crisis, "Teach "+k.Tools[t].Name
		if f.Marks["pupil_retry:"+d.ID] > 0 {
			c.Question = "I’m under cover. Try the other signal."
		}
		choices = p.Signals
	case pupilSignal, pupilCross:
		c.Name, c.Clue, c.Question = p.Name, p.Crisis, f.currentStoryCard().Objective
		choices = []string{"Show the route"}
	case pupilReturn:
		c.Name, c.Clue, c.Question = p.Name, p.Exit, "Help me secure the "+k.Tools[t].Name+"."
		choices = k.Tools[t].Actions
		if f.Marks["pupil_retry:"+d.ID] > 0 {
			c.Question = k.Tools[t].Clue
		}
	case pupilReport:
		c.Clue, c.Question = p.Finish, kitEffect(k, t)+" at the Tern cable and bell when you lead."
		choices = []string{"Take the copy"}
	}
	for i, label := range choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("pupil:%s:%d:%d", d.ID, n, i), Label: label})
	}
	return c
}

func (f *fieldSession) pupilReply(c *councilCard, action string) {
	id := c.HeroID
	idx := slices.IndexFunc(c.Replies, func(a answer) bool { return action == "reply:"+a.ID })
	if idx < 0 || id == "" || f.soloID() != id || f.inBattle() {
		return
	}
	d := f.story(id)
	k := d.Opening.Kit
	t := f.pupilTool(id)
	n := f.pupilStep(id)
	switch {
	case strings.HasSuffix(action, ":begin"):
		f.Marks[pupilKey(id)] = pupilTeacher
		f.focusOpening(id)
	case strings.HasSuffix(action, ":leave"):
		delete(f.Marks, pupilKey(id))
		delete(f.Marks, "pupil_retry:"+id)
		f.dirty = true
		return
	case strings.HasSuffix(action, ":resume"), n == pupilSignal, n == pupilCross:
	case n == pupilFind && idx != (k.Pupil.First+t)%2 || n == pupilReturn && idx != k.Tools[t].Correct:
		f.Marks["pupil_retry:"+id] = 1
		f.dirty = true
		return
	case n == pupilReport:
		f.Marks[pupilKey(id)] = pupilRescued + t
	default:
		f.Marks[pupilKey(id)]++
	}
	delete(f.Marks, "pupil_retry:"+id)
	f.meeting = questMeeting{}
	f.dirty = true
	f.Progress.Message = f.currentStoryCard().Objective
	if n == pupilReport {
		f.Progress.Message = kitEffect(k, t) + " at the Tern cable and bell · " + f.Progress.Message
	}
}

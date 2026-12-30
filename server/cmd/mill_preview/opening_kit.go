package main

import (
	"fmt"
	"strings"
)

const (
	openingSeek = iota + 1
	openingSlow
	openingNarrow
	openingReadySlow
	openingReadyNarrow
)

type openingTool struct {
	Name, Clue string
	Actions    []string
	Correct    int
}

type openingKit struct {
	Pupil       openingPupil
	Name, Offer string
	Tools       []openingTool
}

func (k *openingKit) valid() bool {
	if k == nil || k.Name == "" || k.Offer == "" || len(k.Tools) != 2 || !k.Pupil.valid() {
		return false
	}
	for _, t := range k.Tools {
		if t.Name == "" || t.Clue == "" || len(t.Actions) != 2 || t.Actions[0] == "" || t.Actions[1] == "" || t.Actions[0] == t.Actions[1] || t.Correct < 0 || t.Correct > 1 {
			return false
		}
	}
	return true
}

func kitKey(id string) string { return "opening_kit:" + id }

func (f *fieldSession) openingKitOffer(c *councilCard, d storyDef) *councilCard {
	k := d.Opening.Kit
	if k == nil || len(c.Replies) != 1 || f.Chapters[d.ID] > 1 || f.Marks[kitKey(d.ID)] != 0 {
		return c
	}
	if run, _ := f.activeFellow(); run != nil {
		return c
	}
	label := "Accept + prepare"
	if f.Chapters[d.ID] > 0 {
		label = "Prepare before the fight"
	}
	c.Replies = append(c.Replies, answer{ID: "kit:" + d.ID, Label: label + " · " + k.Name, Preview: "Pick more time to dodge or a smaller danger zone for both fights."})
	return c
}

func (f *fieldSession) kitStage(d storyDef) int {
	if d.ID != "" && f.Chapters[d.ID] == 1 && d.Opening.Kit != nil {
		return f.Marks[kitKey(d.ID)]
	}
	return 0
}

func (f *fieldSession) kitStory(d storyDef, step int, c *storyCard) {
	if step != 1 && step != 3 || d.Opening.Kit == nil {
		return
	}
	k := d.Opening.Kit
	stage := f.Marks[kitKey(d.ID)]
	switch {
	case step == 1 && stage == openingSeek:
		c.Action = "use:" + d.stepID(-2)
		c.Objective = "Meet " + d.Resident + " in " + d.Hall.Name
		c.Description = k.Offer
	case step == 1 && (stage == openingSlow || stage == openingNarrow):
		t := k.Tools[stage-openingSlow]
		c.Action = "use:" + d.stepID(0)
		c.Objective = "Fit " + t.Name + " at " + d.Opening.Landmark
		c.Description = t.Clue
	case stage == openingReadySlow || stage == openingReadyNarrow:
		c.Description = kitEffect(k, stage-openingReadySlow) + " · " + c.Description
	}
}

func kitEffect(k *openingKit, index int) string {
	if index == 0 {
		return k.Tools[index].Name + " · +0.65 s to dodge"
	}
	return k.Tools[index].Name + " · 25% smaller radius"
}

func (f *fieldSession) kitCard(d storyDef) *councilCard {
	stage := f.kitStage(d)
	if stage < openingSeek || stage > openingNarrow || f.inBattle() || f.Visiting != "" || f.Contract != nil {
		return nil
	}
	site := d.stepID(-2)
	if stage > openingSeek {
		site = d.stepID(0)
	}
	if f.meeting.storySite != site || !f.near(f.place(site)) {
		return nil
	}
	k := d.Opening.Kit
	c := &councilCard{HeroID: d.ID, Name: d.Resident, Quest: k.Name, Clue: k.Offer, Question: "Which tool will you take for the first two fights?", Dismiss: "fitkit:" + d.ID + ":decline"}
	actions := []string{kitEffect(k, 0), kitEffect(k, 1)}
	if stage != openingSeek {
		t := k.Tools[stage-openingSlow]
		c.Name, c.Clue, c.Question = d.Opening.Speaker, t.Clue, "Fit "+t.Name
		if f.Marks["kit_retry:"+d.ID] == stage {
			c.Question = "It slips loose. Try the other fitting."
		}
		actions = t.Actions
	}
	for i, label := range actions {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("fitkit:%s:%d:%d", d.ID, stage, i), Label: label})
	}
	c.Replies = append(c.Replies, answer{ID: "fitkit:" + d.ID + ":skip", Label: "Leave the tools · go fight"})
	return c
}

func (f *fieldSession) fitKit(c *councilCard, action string) {
	d := f.story(c.HeroID)
	stage := f.kitStage(d)
	if stage < openingSeek || stage > openingNarrow {
		return
	}
	for i, a := range c.Replies {
		if action != "reply:"+a.ID {
			continue
		}
		switch {
		case i == 2:
			delete(f.Marks, kitKey(d.ID))
		case stage == openingSeek:
			f.Marks[kitKey(d.ID)] = openingSlow + i
		case i != d.Opening.Kit.Tools[stage-openingSlow].Correct:
			f.Marks["kit_retry:"+d.ID] = stage
			f.dirty = true
			return
		default:
			f.Marks[kitKey(d.ID)] = stage + 2
		}
		delete(f.Marks, "kit_retry:"+d.ID)
		f.meeting = questMeeting{}
		f.dirty = true
		f.Progress.Message = f.currentStoryCard().Objective
		if stage > openingSeek && i != 2 {
			f.Progress.Message = kitEffect(d.Opening.Kit, stage-openingSlow) + " · " + f.Progress.Message
		}
		return
	}
}

func (f *fieldSession) preparedTool(id string) int {
	if ternGuard(id) || id == bellWest || id == bellEast {
		if f.Home == nil && f.Contract == nil && f.Visiting == "" && f.Leader >= 0 && f.Leader < f.Progress.Size {
			hero := f.Lineup[f.Leader]
			n := f.Marks[pupilKey(hero)]
			if n >= pupilRescued && n <= pupilRescued+1 && f.completedOrigin(hero) {
				return openingReadySlow + n - pupilRescued
			}
		}
		return 0
	}
	if !strings.HasPrefix(id, "origin_") || f.Contract != nil || f.Visiting != "" {
		return 0
	}
	home := f.soloID()
	if home == "" {
		return 0
	}
	step := f.Chapters[home]
	if (step != 1 && step != 3) || id != fmt.Sprintf("origin_%s_%d", home, step) {
		return 0
	}
	return f.Marks[kitKey(home)]
}

func (f *fieldSession) fittingTool(d storyDef) bool {
	stage := f.kitStage(d)
	return stage == openingSlow || stage == openingNarrow
}

func (f *fieldSession) markOpeningCast(e *foeState, name string, duration, radius float64, center point) {
	if f.doorHelp(e.ID) != "" {
		duration += f.secondToll.survey.Door.Bonus
	}
	switch f.preparedTool(e.ID) {
	case openingReadySlow:
		duration += .65
	case openingReadyNarrow:
		radius *= .75
	}
	f.markCast(e, name, duration, radius, center)
}

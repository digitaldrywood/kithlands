package main

import (
	"fmt"
	"slices"
	"strconv"
)

const (
	ferryAssaySeal   = 3
	ferryAssayTrail  = "manifest:assay"
	ferryAssayVolume = "manifest:grooves"
	ferryAssayRetry  = "manifest:retry"
)

type ferryAssay struct {
	Title, Offer, Intro, Benefit, Report, Result, Cure, Resume, Cancel string
	Scale                                                              [3]string
	Sample, Vent, Patient                                              jobPrompt
}

func (a *ferryAssay) check(f *fieldSession) error {
	if slices.Contains([]string{a.Title, a.Offer, a.Intro, a.Benefit, a.Report, a.Result, a.Cure, a.Resume, a.Cancel}, "") || slices.Contains(a.Scale[:], "") {
		return fmt.Errorf("missing ferry assay instructions")
	}
	seen := map[string]bool{}
	for _, s := range []jobPrompt{a.Sample, a.Vent, a.Patient} {
		if !s.valid() || s.Task == "" || len(s.Choices) != 2 || slices.Contains(s.Choices, "") || seen[s.Site] || f.place(s.Site).Kind != "conch" {
			return fmt.Errorf("invalid ferry assay at %q", s.Site)
		}
		seen[s.Site] = true
	}
	return nil
}

func (f *fieldSession) ferryAssayStep() *jobPrompt {
	n := f.Marks[ferryAssayTrail]
	id := f.conch.Home
	if n < 1 || n > 3 || f.Marks[ferryService] != 0 || f.Chapters[id] != homecoming || f.soloID() != id {
		return nil
	}
	a := &f.story(id).Chronicle.Manifest.Assay
	return []*jobPrompt{&a.Sample, &a.Vent, &a.Patient}[n-1]
}

func (f *fieldSession) ferryAssayStory(d storyDef, c *storyCard) {
	if d.Chronicle.Manifest == nil || f.Chapters[d.ID] != homecoming {
		return
	}
	a := &d.Chronicle.Manifest.Assay
	if s := f.ferryAssayStep(); s != nil {
		site := f.place(s.Site)
		c.Name, c.Description, c.Objective, c.Action, c.Beacon = a.Title, a.Intro, s.Task, "use:"+s.Site, &site
	} else if f.Marks[ferryService] == ferryAssaySeal {
		c.Description, c.Objective = a.Result+" "+a.Benefit, a.Report
	}
}

func (f *fieldSession) ferryAssayCard(s *jobPrompt) *councilCard {
	site := f.place(s.Site)
	if f.inBattle() || !f.near(site) {
		return nil
	}
	a := &f.story(f.conch.Home).Chronicle.Manifest.Assay
	c := &councilCard{HeroID: f.conch.Home, Name: site.Name, Quest: a.Title, Clue: s.Line, Question: s.Task}
	if f.Marks[ferryAssayRetry] != 0 {
		c.Question = s.Hint
	}
	volume := max(0, min(f.Marks[ferryAssayVolume], len(a.Scale)-1))
	if s == &a.Vent {
		c.Question = a.Scale[volume]
		if f.Marks[ferryAssayRetry] != 0 {
			c.Question += " · " + s.Hint
		}
	}
	for i, label := range s.Choices {
		c.Replies = append(c.Replies, answer{ID: fmt.Sprintf("conch:assay:%s:%d:%d", s.Site, volume, i), Label: label})
	}
	return c
}

func (f *fieldSession) clearAssay() {
	delete(f.Marks, ferryAssayTrail)
	delete(f.Marks, ferryAssayVolume)
	delete(f.Marks, ferryAssayRetry)
}

func (f *fieldSession) ferryAssayReply(c *councilCard, action string, s *jobPrompt) {
	choice := slices.IndexFunc(c.Replies, func(v answer) bool { return action == "reply:"+v.ID })
	if choice < 0 {
		return
	}
	a := &f.story(f.conch.Home).Chronicle.Manifest.Assay
	delete(f.Marks, ferryAssayRetry)
	f.dirty = true
	if s == &a.Vent {
		n := f.Marks[ferryAssayVolume] + choice + 1
		if n < len(a.Scale) {
			f.Marks[ferryAssayVolume] = n
			return
		}
		delete(f.Marks, ferryAssayVolume)
		if n > len(a.Scale) {
			f.Marks[ferryAssayRetry] = 1
			return
		}
	} else if choice != s.Correct {
		f.Marks[ferryAssayRetry] = 1
		return
	}
	f.detourHost = ""
	if s == &a.Patient {
		f.clearAssay()
		f.questItem(ferryService, ferryAssaySeal)
		f.Progress.Message = a.Report
		return
	}
	f.questItem(ferryAssayTrail, 1)
	f.Progress.Message = f.ferryAssayStep().Task
}

func (f *fieldSession) ferryAssayCure(patient int) string {
	if f.Marks[ferryService] != ferryAssaySeal || !f.completedOrigin(f.conch.Home) {
		return ""
	}
	i := slices.Index(f.Lineup[:f.Progress.Size], f.conch.Home)
	key := "poison:" + f.Lineup[patient]
	if i < 0 || f.Progress.HP[i] <= 0 || f.Cooldowns[key] <= 0 {
		return ""
	}
	delete(f.Cooldowns, key)
	f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(i), Target: strconv.Itoa(patient), Kind: "ward"})
	return f.story(f.conch.Home).Chronicle.Manifest.Assay.Cure
}

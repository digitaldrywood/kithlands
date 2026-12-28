package main

import (
	"fmt"
	"slices"
	"strings"
)

type talentCampView struct {
	Mode    string      `json:"mode"`
	Open    string      `json:"open,omitempty"`
	Confirm string      `json:"confirm,omitempty"`
	Cancel  string      `json:"cancel,omitempty"`
	Before  *talentView `json:"before,omitempty"`
	After   *talentView `json:"after,omitempty"`
}

func (f *fieldSession) talentBandReady() error {
	levels := f.rules.Levels
	if len(levels) < 15 || len(levels)-9 > len(f.talentBand.Steps) || !slices.Equal(levels[9:], f.talentBand.Steps[:len(levels)-9]) {
		return fmt.Errorf("talent schedule does not cover the active levels")
	}
	return nil
}

func (f *fieldSession) checkTraining(s *expedition) error {
	if f.talentBand == nil {
		if s.TalentPlan != nil {
			return fmt.Errorf("this save requires the talent expansion")
		}
		return f.checkTrainingRecords(s, nil, talentBook{})
	}
	if err := f.talentBandReady(); err != nil {
		return err
	}
	old := f.rules.Mastery.Trees
	if s.TalentPlan == nil {
		if err := f.checkTrainingRecords(s, nil, talentBook{}); err != nil {
			return err
		}
		legacy := *f
		legacy.expedition = *s
		plan, err := beginTalentConversion(&legacy, old)
		if err != nil {
			return err
		}
		s.TalentPlan = &plan
	}
	local := *f
	local.expedition = *s
	levels := f.rules.Levels
	if before := s.TalentPlan.OpenThrough; before >= 15 && before < len(levels) {
		local.rules.Levels = levels[:before]
		if err := s.TalentPlan.validateConversion(&local, old, *f.talentBand); err != nil {
			return err
		}
		local.rules.Levels = levels
		s.TalentPlan.OpenThrough = len(levels)
		s.TalentPlan.Sequence++
	}
	return s.TalentPlan.validateConversion(&local, old, *f.talentBand)
}

func (f *fieldSession) careerBook(id string) talentBook {
	old := f.rules.Mastery.Trees
	if f.TalentPlan == nil || f.talentBand == nil {
		return old
	}
	return f.TalentPlan.bookFor(old, *f.talentBand, id, old.Classes[f.hero(id).ClassID].Slot)
}

func (save *talentPlan) commandPrefix(id, class string) string {
	return fmt.Sprintf("mastery:%s:book:%d:%s:", id, save.Sequence, class)
}

func (save *talentPlan) decorate(f *fieldSession, id string, v *talentView) {
	class := f.hero(id).ClassID
	prefix := save.commandPrefix(id, class)
	wrap := func(action string) string {
		if action == "" {
			return ""
		}
		return prefix + strings.TrimPrefix(action, "mastery:"+id+":")
	}
	v.Reset = wrap(v.Reset)
	for _, list := range [][]talentChoice{v.Choices, v.Techniques} {
		for i := range list {
			list[i].Action = wrap(list[i].Action)
		}
	}
	current, ok := save.conversion(f, f.rules.Mastery.Trees, *f.talentBand, id)
	if !ok {
		return
	}
	v.Conversion = &talentCampView{Mode: current.mode, Open: prefix + "preview"}
	if save.pending != nil && current == *save.pending && save.panel != nil {
		v.Conversion = save.panel
	}
}

func (save *talentPlan) command(f *fieldSession, id, raw string) {
	if !f.unlocked(id) || f.talentBand == nil {
		return
	}
	prefix := save.commandPrefix(id, f.hero(id).ClassID)
	action, ok := strings.CutPrefix("mastery:"+id+":book:"+raw, prefix)
	if !ok {
		return
	}
	old, next := f.rules.Mastery.Trees, *f.talentBand
	switch {
	case action == "preview":
		if p := save.preview(f, old, next, id); p != nil {
			prefix = save.commandPrefix(id, p.Class)
			save.panel = &talentCampView{Mode: p.Mode, Before: p.Before, After: p.After, Confirm: prefix + p.Confirm, Cancel: prefix + p.Cancel}
		}
	case strings.HasPrefix(action, "talent:"):
		save.talentAction(f, old, next, id, save.Sequence, "mastery:"+id+":"+action)
	case save.pending != nil && id == save.pending.hero:
		save.reply(f, old, next, action)
	}
}

func (f *fieldSession) expireTalentChoice() {
	save := f.TalentPlan
	if save == nil || save.pending == nil {
		return
	}
	current, ok := save.conversion(f, f.rules.Mastery.Trees, *f.talentBand, save.pending.hero)
	if !ok || current != *save.pending {
		save.pending = nil
		save.panel = nil
	}
}

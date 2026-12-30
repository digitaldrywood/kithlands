package main

import (
	"fmt"
	"slices"
)

const (
	woodTokens = 32 + iota
	woodSkids
	woodLamp
)

const (
	woodWatchPath = "wood:logger"
	woodWatchPost = "wood:shelter"
	woodLurcher   = "wood_lurcher"
)

type woodWatch struct {
	Trade, Slot, Rest, Clear, Wait, Greeting string
	Ends                                     []string
}

func (f *fieldSession) checkWoodWatch() error {
	d := &f.secondToll.wood
	w, q := d.Watch, d.Jobs[woodLamp].Quest
	if w.Trade == "" || w.Rest == "" || w.Clear == "" || w.Wait == "" || w.Greeting == "" || len(w.Ends) != 2 || slices.Contains(w.Ends, "") || len(d.Jobs[woodSkids].Steps[0].Choices) != 2 || len(d.Jobs[woodLamp].Steps[1].Choices) != 2 {
		return fmt.Errorf("invalid night watch")
	}
	den := f.place(d.Jobs[woodSkids].Steps[1].Site)
	if !slices.ContainsFunc(f.world.Patrols, func(p patrol) bool { return p.ID == woodLurcher && p.Level == 20 && p.dist(den.point) < 3 }) {
		return fmt.Errorf("missing sled guard")
	}
	if w.Slot == "" || q.Quality <= 0 || q.Keepsake == nil || q.Keepsake.Name == "" || len(q.Keepsake.Affixes) != 2 {
		return fmt.Errorf("invalid lamp chain")
	}
	f.economy.Drops.QuestSlots[q.ID] = w.Slot
	return nil
}

func (f *fieldSession) watchGuarded(i, n int) bool {
	if i != woodSkids || n != 1 || f.Marks[woodWatchPath] == 1 {
		return false
	}
	return !slices.ContainsFunc(f.Foes, func(e foeState) bool { return e.ID == woodLurcher && e.HP == 0 })
}

func (f *fieldSession) woodWatchStep(i, n int) riverStep {
	d := &f.secondToll.wood
	j := d.Jobs[i]
	s := j.Steps[n]
	switch {
	case i == woodSkids && n == 0 && !f.hasProfession(d.Watch.Trade):
		s.Choices = s.Choices[:1]
	case i == woodSkids && n == 1:
		if f.Marks[woodWatchPath] == 1 {
			return j.Reverse[0]
		}
		if !f.watchGuarded(i, n) {
			s.Task = d.Watch.Clear
		}
	case i == woodLamp && n == 2 && f.Marks[woodWatchPost] == 2:
		return j.Reverse[0]
	}
	return s
}

func (f *fieldSession) woodWatchWork(i, n, k int, s riverStep) bool {
	switch {
	case i == woodSkids && n == 0:
		if k == 1 {
			if !f.hasProfession(f.secondToll.wood.Watch.Trade) {
				return false
			}
			f.Marks[woodWatchPath] = 1
		}
	case f.watchGuarded(i, n):
		f.Progress.Message = f.secondToll.wood.Watch.Wait
		return false
	case i == woodLamp && n == 1:
		f.Marks[woodWatchPost] = k + 1
	case k != s.Correct:
		f.Marks["retry:"+s.Site] = 1
		f.detourHost = s.Site
		f.Progress.Message = s.Retry
		return false
	}
	return true
}

func (f *fieldSession) woodWatchStand() string {
	if !f.done("wood_lamp") || f.Marks[woodWatchPost] < 1 || f.Marks[woodWatchPost] > 2 || len(f.secondToll.wood.Jobs) <= woodLamp {
		return ""
	}
	return f.woodWatchStep(woodLamp, 2).Site
}

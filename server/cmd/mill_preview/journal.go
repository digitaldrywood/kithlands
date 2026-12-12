package main

import "strings"

// Keep a short company history. The item name is the actual roll, even after
// the player sells, equips or upgrades the original item.
type questPayout struct {
	Name string `json:"name"`
	Loot string `json:"loot,omitempty"`
	XP   int    `json:"xp,omitempty"`
	Gold int    `json:"gold,omitempty"`
}

func (f *fieldSession) receipt(name string, xp, gold int, loot string) {
	f.Recent = append([]questPayout{{name, loot, xp, gold}}, f.Recent[:min(7, len(f.Recent))]...)
	f.dirty = true
}

// Journal preferences live with each company, including when it changes leaders.
// A blank pin follows the current campaign or the closest available turn-in.
type fieldJournal struct {
	Recent []questPayout `json:"recent,omitempty"`
	surveyPrefs
	HideObjective bool   `json:"hide_objective,omitempty"`
	Pinned        string `json:"pinned,omitempty"`
	RecruitSeen   bool   `json:"recruit_seen,omitempty"`
	FirstSteps    bool   `json:"first_steps,omitempty"`
}

// A pinned homeland errand overlays the Vale pin only while here. A return
// to camp (including a defeat or a completed story) restores the original.
func (f *fieldSession) journalView() fieldJournal {
	view := f.fieldJournal
	if f.inBellRun() {
		view.Pinned = bellQuest
	}
	if name := f.errandID(); name != "" {
		key := detourID(name)
		if f.Marks["track:"+key] > 0 && !f.done(key) {
			view.Pinned = key
		}
	}
	return view
}

func (f *fieldSession) journalAction(action string) bool {
	if cmd, ok := strings.CutPrefix(action, "trail:"); ok {
		f.readTrail(cmd)
		return true
	}
	if command, ok := strings.CutPrefix(action, "survey:"); ok {
		f.surveyCommand(command)
		return true
	}
	if action == "guide:companions" {
		if !f.RecruitSeen && f.Founder != "" && f.completedOrigin(f.Founder) {
			f.RecruitSeen = true
			f.FirstSteps = false
			f.dirty = true
		}
		return true
	}
	if action == "guide:seen" {
		if f.FirstSteps {
			f.FirstSteps = false
			f.dirty = true
		}
		return true
	}
	if action == "tracking:on" || action == "tracking:off" {
		hidden := action == "tracking:off"
		if hidden != f.HideObjective {
			f.HideObjective = hidden
			f.dirty = true
		}
		return true
	}
	id, ok := strings.CutPrefix(action, "pin:")
	if !ok {
		return false
	}
	switch id {
	case "auto":
		id = ""
	case bellQuest:
		if !f.bellReady() {
			return true
		}
	case lockQuest:
		if !f.lockReady() || f.done(id) {
			return true
		}
	case "confluence":
		var frame fieldFrame
		f.frontierFrame(&frame)
		if frame.Frontier.Done && frame.Frontier.Action == "" || !frame.Frontier.Available && !frame.Frontier.Active {
			return true
		}
	default:
		valid := f.canPinWild(id) || f.canPinDetour(id)
		for _, q := range f.openBook() {
			if q.ID == id && f.done(q.After) && !f.done(id) {
				valid = true
				break
			}
		}
		if !valid {
			return true
		}
	}
	if name := f.errandID(); name != "" {
		key := detourID(name)
		if id == key {
			if f.Marks == nil {
				f.Marks = map[string]int{}
			}
			f.Marks["track:"+key] = 1
			f.dirty = true
			f.HideObjective = false
			return true
		}
		if f.Marks["track:"+key] > 0 {
			delete(f.Marks, "track:"+key)
			f.dirty = true
			f.HideObjective = false
			if id == "" {
				return true
			}
		}
	}
	if id != f.Pinned || f.HideObjective {
		f.HideObjective = false
		f.Pinned = id
		f.dirty = true
	}
	return true
}

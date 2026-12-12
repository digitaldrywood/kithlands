package main

import "strings"

// Journal preferences live with each company, including when it changes leaders.
// A blank pin follows the current campaign or the closest available turn-in.
type fieldJournal struct {
	surveyPrefs
	HideObjective bool   `json:"hide_objective,omitempty"`
	Pinned        string `json:"pinned,omitempty"`
	FirstSteps    bool   `json:"first_steps,omitempty"`
}

func (f *fieldSession) journalAction(action string) bool {
	if command, ok := strings.CutPrefix(action, "survey:"); ok {
		f.surveyCommand(command)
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
		valid := f.canPinWild(id)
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
	if id != f.Pinned || f.HideObjective {
		f.HideObjective = false
		f.Pinned = id
		f.dirty = true
	}
	return true
}

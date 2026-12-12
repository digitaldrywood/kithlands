package main

import (
	"slices"
	"strings"
)

// An absent preference mirrors older companies. The overlay starts off and
// qualified trades are included until the player explicitly hides one.
type surveyPrefs struct {
	Survey      bool     `json:"survey,omitempty"`
	MutedTrades []string `json:"muted_trades,omitempty"`
}
type surveyFilter struct {
	Name    string `json:"name"`
	Icon    string `json:"icon"`
	Learned bool   `json:"learned"`
}
type surveyView struct {
	AnimalTracks  []string          `json:"animal_tracks,omitempty"`
	SurveyFilters []surveyFilter    `json:"survey_filters,omitempty"`
	SurveyIcons   map[string]string `json:"survey_icons,omitempty"`
}

func (f *fieldSession) knowsTrade(trade string) bool {
	if f.economy.Specialties[trade].Rare == "" {
		return false
	}
	if f.hero(f.Lineup[f.Leader]).Passive.Profession == trade {
		return true
	}
	if !f.hasProfession(trade) {
		return false
	}
	// Supporting gathering skills arrive with their primary. Common skills
	// reveal their map filters after the leader has practiced them.
	if f.Studies != nil {
		return !slices.Contains(f.school.Common, trade) || f.tradeXP(trade) > 0
	}
	return f.Trades[trade] > 0 || f.guildRank(trade) > 0
}

func (f *fieldSession) surveyCommand(command string) {
	name, mode, ok := strings.Cut(command, ":")
	if !ok || mode != "on" && mode != "off" {
		return
	}
	enable := mode == "on"
	if name == "all" {
		if f.Survey != enable {
			f.Survey = enable
			f.dirty = true
		}
		return
	}
	if !f.knowsTrade(name) {
		return
	}
	// Avoid mutating arrays already referenced by a prior HTTP snapshot.
	next := slices.Clone(f.MutedTrades)
	i := slices.Index(next, name)
	switch {
	case enable && i >= 0:
		next = slices.Delete(next, i, i+1)
	case !enable && i < 0:
		next = append(next, name)
	default:
		return
	}
	f.MutedTrades = next
	f.dirty = true
}

func (f *fieldSession) surveyFilters(frame *fieldFrame) {
	if frame.CanTrackEnemies {
		for _, foe := range frame.Enemies {
			model := foe.Model
			if model == "" {
				model = foe.Kind
			}
			if foe.HP > 0 && slices.Contains(f.rules.Tracking.Animals, model) {
				frame.AnimalTracks = append(frame.AnimalTracks, foe.ID)
			}
		}
	}
	for _, name := range f.economy.Professions {
		if f.economy.Specialties[name].Rare != "" {
			frame.SurveyFilters = append(frame.SurveyFilters, surveyFilter{Name: name, Icon: f.economy.Icons[name], Learned: f.knowsTrade(name)})
		}
	}
}

func (f *fieldSession) surveySite(frame *fieldFrame, site fieldSite) {
	if f.Home != nil || f.Contract != nil || f.Rescue.Active {
		return
	}
	node := f.economy.Nodes[site.ID]
	trade := node.Profession
	if site.Kind == "plant" {
		bed, ok := f.Beds[site.ID]
		if !ok || bed.Due > f.Elapsed {
			return
		}
		trade = "Farming"
	}
	// One find may qualify for both trades. Prefer the familiar marker,
	// falling back to timber when the primary trade is unlearned or hidden.
	if f.woodSource(node.Item) && (!f.knowsTrade(trade) || slices.Contains(f.MutedTrades, trade)) {
		trade = f.economy.Woodlot.Trade
	}
	if trade == "" || !f.knowsTrade(trade) || slices.Contains(f.MutedTrades, trade) {
		return
	}
	frame.Trackable = append(frame.Trackable, site.ID)
	if !f.Survey {
		return
	}
	if frame.SurveyIcons == nil {
		frame.SurveyIcons = make(map[string]string)
	}
	frame.SurveyIcons[site.ID] = f.economy.Icons[trade]
}

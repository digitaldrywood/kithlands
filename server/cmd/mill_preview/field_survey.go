package main

import (
	"math"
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
	Hint    string `json:"hint,omitempty"`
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
	track := mode == "track" && name != "all"
	if !ok || mode != "on" && mode != "off" && !track {
		return
	}
	enable := mode == "on" || track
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
	if track && !f.Survey {
		f.Survey = true
		f.dirty = true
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
	home := f.story(f.errandID())
	for _, name := range f.economy.Professions {
		if f.economy.Specialties[name].Rare != "" {
			filter := surveyFilter{Name: name, Icon: f.economy.Icons[name], Learned: f.knowsTrade(name)}
			if home.ID != "" && filter.Learned && f.Survey && !slices.Contains(f.MutedTrades, name) {
				filter.Hint = f.homelandSurvey(home, name)
			}
			frame.SurveyFilters = append(frame.SurveyFilters, filter)
		}
	}
}

func (f *fieldSession) springOpen(site string) bool {
	id := f.errandID()
	return id != "" && strings.HasPrefix(site, "rootbed_"+id+"_") && f.done(detourID(id))
}

func (f *fieldSession) homelandSurvey(home storyDef, trade string) string {
	hollow := home.Detour.Hollow
	hint := "No local sites · Try the Vale"
	best := math.Inf(1)
	type location struct{ id, name string }
	lanes := []location{
		{hollowNode(home.ID), hollow.Name},
		{branchNode(home.ID), hollow.Branch.Name},
	}
	if home.Detour.Spring != nil && f.done(detourID(home.ID)) {
		for n, stop := range home.Detour.Stops {
			if stop.Herb != "" {
				lanes = append(lanes, location{springNode(home.ID, n), stop.Name})
			}
		}
	}
	for _, lane := range lanes {
		node := f.economy.Nodes[lane.id]
		if node.Profession != trade && (trade != f.economy.Woodlot.Trade || !f.woodSource(node.Item)) {
			continue
		}
		if f.Refill[lane.id] > f.Elapsed {
			if math.IsInf(best, 1) {
				hint = "Regrowing · " + lane.name
			}
			continue
		}
		at := f.place(lane.id).point
		distance := f.anchor().dist(at)
		if distance >= best {
			continue
		}
		best = distance
		direction := math.Atan2(at.X-f.anchor().X, f.anchor().Z-at.Z)
		bearing := [...]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}[(int(math.Round(direction*4/math.Pi))+8)%8]
		if distance < 9 {
			bearing = "Nearby"
		}
		hint = bearing + " · " + lane.name
	}
	return hint
}

func (f *fieldSession) surveySite(frame *fieldFrame, site fieldSite) {
	if f.Contract != nil || f.Rescue.Active {
		return
	}
	if home := f.errandID(); home != "" && site.ID != hollowNode(home) && site.ID != branchNode(home) && !f.springOpen(site.ID) {
		return
	}
	node := f.economy.Nodes[site.ID]
	trade := node.Profession
	if strings.HasPrefix(site.ID, "herb_sample_") {
		trade = f.herbLesson.Trade
	} else if strings.HasPrefix(site.ID, "sample_cut_") {
		trade = f.miningLesson.Trade
	}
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

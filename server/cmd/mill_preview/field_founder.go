package main

import (
	"regexp"
	"slices"
	"strings"
)

// Only an absent save enters creation. The legacy preview and all loaded
// expeditions keep their established company and inventories.
func (f *fieldSession) startField() (*fieldSession, error) {
	if f.chooseFounder {
		f.creating = true
		f.Mana = [3]float64{}
	} else {
		f.Progress = state{Version: 1, Size: 1, Potions: 2}
		if err := f.loadRoster(&f.fieldRoster, 1); err != nil {
			return nil, err
		}
		f.rest(&f.Progress)
	}
	f.migrateMastery()
	return f, nil
}

type headwearOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (f *fieldSession) validHeadwear(id string) bool {
	return id == "" || slices.ContainsFunc(f.headwear, func(o headwearOption) bool { return o.ID == id })
}

var founderNamePattern = regexp.MustCompile("^[A-Za-z]+(-[A-Za-z]+)*$")

func validFounderName(name string) bool {
	return name == "" || len(name) >= 2 && len(name) <= 14 && founderNamePattern.MatchString(name)
}

func (f *fieldSession) creationStep(c fieldCommand) fieldFrame {
	if c.Action == "" {
		return f.creationFrame(c.Init, "")
	}
	choice, ok := strings.CutPrefix(c.Action, "create:")
	id, rest, _ := strings.Cut(choice, ":")
	class, details, _ := strings.Cut(rest, ":")
	name, adornments, _ := strings.Cut(details, ":")
	headwear, look, _ := strings.Cut(adornments, ":")
	if !f.validLook(look) {
		return f.creationFrame(c.Init, "Choose a valid appearance.")
	}
	if !f.validHeadwear(headwear) {
		return f.creationFrame(c.Init, "Choose an available headpiece.")
	}
	if !ok || !slices.Contains(f.hero(id).Paths, class) || f.story(id).ID == "" || !f.canSwap() {
		return f.creationFrame(c.Init, "Choose a founder and one of their classes.")
	}
	if !validFounderName(name) {
		return f.creationFrame(c.Init, "Use 2–14 letters with optional internal hyphens.")
	}
	roster := fieldRoster{
		FounderLook: look, Founder: id, FounderName: name, FounderHeadwear: headwear, Lineup: [3]string{id},
		Unlocked: map[string]bool{id: true}, ClassChoices: map[string]string{id: class},
	}
	if err := f.loadRoster(&roster, 1); err != nil {
		return f.creationFrame(c.Init, "Unable to form the company.")
	}
	f.fieldRoster = roster
	f.Progress = state{Version: 1, Size: 1}
	f.rest(&f.Progress)
	f.Mana[0] = 100
	f.events = []fieldEvent{}
	f.creating = false
	f.FirstSteps = true
	f.storyAction("story:" + id)
	return f.frame(true)
}

func (f *fieldSession) creationFrame(init bool, msg string) fieldFrame {
	v := fieldFrame{
		Customization: f.appearanceOptions, Headwear: f.headwear, Creating: true, Level: f.level(), Message: msg, Party: []fieldMember{}, Enemies: []fieldEnemy{}, Skills: []fieldSkill{},
		Events: []fieldEvent{}, Boons: []string{}, Path: []point{}, Available: []string{}, Nearby: []fieldOption{}, Trackable: []string{},
		marketView:   marketView{Surplus: []string{}, Inventory: []fieldItem{}, Shop: []fieldItem{}, Recipes: []fieldRecipe{}, Professions: []profession{}},
		gardenView:   gardenView{Crops: []cropView{}, Seeds: []seedKind{}},
		questView:    questView{Quests: []journalEntry{}},
		contractView: contractView{Contracts: []contractCard{}},
		Frontier:     rescueView{Rescued: []string{}, Repaired: []string{}},
	}
	if init {
		v.World = f.raw
	}
	f.rosterFrame(&v)
	for i, h := range v.Roster {
		v.Roster[i].Classes = f.lessons(h.Classes)
	}
	v.CanSwap = false
	return v
}

// The first manual harvest teaches the party to spot similar resources.
// Specialists can also reveal them while active, before the first harvest.
func (f *fieldSession) tracks(site fieldSite) bool {
	if f.Home != nil || f.Contract != nil || f.Rescue.Active {
		return false
	}
	trade := f.economy.Nodes[site.ID].Profession
	if site.Kind == "plant" {
		bed, ok := f.Beds[site.ID]
		if !ok || bed.Due > f.Elapsed {
			return false
		}
		trade = "Farming"
	}
	if trade == "" {
		return false
	}
	if f.Trades[trade] > 0 || f.guildRank(trade) > 0 {
		return true
	}
	for _, id := range f.Lineup[:f.Progress.Size] {
		if f.hero(id).Passive.Profession == trade {
			return true
		}
	}
	return false
}

type appearanceOption struct {
	Lineage map[string][]string `json:"lineage,omitempty"`
	Label   string              `json:"label"`
	Choices []string            `json:"choices"`
}

// An empty code preserves original models on older saves. Option order is stable.
func (f *fieldSession) validLook(code string) bool {
	if code == "" {
		return true
	}
	if len(code) != len(f.appearanceOptions) {
		return false
	}
	for i, option := range f.appearanceOptions {
		if code[i] < '0' || int(code[i]-'0') >= len(option.Choices) {
			return false
		}
	}
	return true
}

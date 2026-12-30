package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type tradeSpecialty struct {
	Preparation, Find string
	ExtraYield        int
	Title             string
	Level             int
	Rare              string
	Sources           []string
	Require, Expert   int
	Quality, Discount int
	Duration          float64
}
type recipeEffect struct {
	RecoveryPercent, Pulses int
	Power, Armor, Mana      int
	Duration                float64
}
type professionBook struct {
	FirstWork   firstWorkGuide
	School      tradeSchool
	Woodlot     woodlotRules
	Licenses    []struct{ Name, Icon string }
	Artificer   string
	Recipes     []fieldRecipe
	Materials   []fieldItem
	Specialties map[string]tradeSpecialty
	Effects     map[string]recipeEffect
}

// The book shares the existing inventory, stations and craft command. Loading
// both catalogues first lets the usual validation see all new ingredients.
func (f *fieldSession) initProfessions(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_professions.json"))
	if err != nil {
		return err
	}
	var b professionBook
	if err = json.Unmarshal(raw, &b); err != nil {
		return err
	}
	if err = f.readProjects(dir, &b); err != nil {
		return err
	}
	if err = f.readExchange(dir, &b); err != nil {
		return err
	}
	e := &f.economy
	for _, l := range b.Licenses {
		if l.Name == "" || l.Icon == "" || slices.Contains(e.Professions, l.Name) {
			return fmt.Errorf("invalid trade %q", l.Name)
		}
		e.Professions = append(e.Professions, l.Name)
		e.Icons[l.Name] = l.Icon
	}
	for _, m := range b.Materials {
		if m.ID == "" || f.material(m.ID).ID != "" || m.Value < 1 || m.Slot != "" || !slices.Contains(e.Rarities, m.Rarity) {
			return fmt.Errorf("invalid artisan material %q", m.ID)
		}
		e.Materials = append(e.Materials, m)
	}
	for name, effect := range b.Effects {
		if _, exists := e.Effects[name]; exists || effect.Duration <= 0 {
			return fmt.Errorf("invalid artisan boon %q", name)
		}
		e.Effects[name] = effect
	}
	if len(e.Professions) != len(b.Specialties) || b.Specialties[b.Artificer].Discount <= 0 {
		return fmt.Errorf("invalid specialties")
	}
	for _, name := range e.Professions {
		s := b.Specialties[name]
		if s.Level < 2 || s.Title == "" {
			return fmt.Errorf("missing specialty for %s", name)
		}
		if s.Rare == "" {
			if s.Quality < 1 && s.Discount < 1 && s.Duration <= 0 {
				return fmt.Errorf("missing benefit for %s", name)
			}
			continue
		}
		if f.material(s.Preparation).ID == "" || f.material(s.Find).ID == "" || (s.ExtraYield > 0) != (name == "Farming") || !slices.ContainsFunc(b.Recipes, func(r fieldRecipe) bool { return r.Output == s.Preparation }) {
			return fmt.Errorf("invalid fieldwork for %s", name)
		}
		if f.material(s.Rare).ID == "" || s.Require > len(s.Sources) || s.Expert >= s.Require || s.Expert < 1 {
			return fmt.Errorf("invalid discovery for %s", name)
		}
		for j, source := range s.Sources {
			if f.material(source).ID == "" || slices.Contains(s.Sources[:j], source) {
				return fmt.Errorf("invalid source %s", source)
			}
		}
	}
	e.Provisions = map[string]fieldRecipe{}
	for _, r := range b.Recipes {
		if r.ID == "" || r.Level < 1 || r.Quality < 0 || r.Quality >= len(e.Rarities) || slices.ContainsFunc(e.Recipes, func(earlier fieldRecipe) bool { return earlier.ID == r.ID }) {
			return fmt.Errorf("invalid artisan recipe %s", r.ID)
		}
		_, boon := b.Effects[r.Output]
		if r.Provision {
			if !boon || slices.ContainsFunc(b.Recipes, func(other fieldRecipe) bool { return other.ID != r.ID && other.Output == r.Output }) {
				return fmt.Errorf("invalid travel provision %s", r.ID)
			}
			e.Provisions[r.ID] = r
		}
		gear := slices.ContainsFunc(e.Equipment, func(g fieldItem) bool { return g.ID == r.Output })
		if !boon && !gear && f.material(r.Output).ID == "" {
			return fmt.Errorf("unknown output %s", r.Output)
		}
		e.Recipes = append(e.Recipes, r)
	}
	e.Specialties = b.Specialties
	e.firstWork = b.FirstWork
	if err := b.School.validate(e); err != nil {
		return err
	}
	f.school = b.School
	e.Artificer = b.Artificer
	e.Woodlot = b.Woodlot
	return f.checkWoodlot()
}

func (f *fieldSession) expertise(name string) tradeSpecialty {
	s := f.economy.Specialties[name]
	if f.tradeLevel(name) < s.Level {
		return tradeSpecialty{}
	}
	return s
}
func (f *fieldSession) discoveryGoal(name string) int {
	return f.economy.Specialties[name].sampleTarget(f.tradeLevel(name))
}

func (s tradeSpecialty) sampleTarget(rank int) int {
	if rank >= s.Level && s.Expert > 0 {
		return s.Expert
	}
	return s.Require
}

// Progress is earned only by harvesting in the world. Buying, receiving or
// crafting the same resources never grants a discovery, even after reloading.
func (f *fieldSession) discover(name, source string) {
	s := f.economy.Specialties[name]
	if !slices.Contains(s.Sources, source) {
		return
	}
	if name == f.economy.Nursery.Trade {
		f.keepCutting(source)
	}
	if f.Prepared[name] {
		delete(f.Prepared, name)
		f.findSpecimen(name, source)
	}
	if slices.Contains(f.Samples[name], source) {
		return
	}
	if f.Samples == nil {
		f.Samples = make(map[string][]string)
	}
	f.Samples[name] = append(f.Samples[name], source)
	f.dirty = true
	if len(f.Samples[name]) < f.discoveryGoal(name) {
		return
	}
	delete(f.Samples, name)
	f.give(s.Rare, 1)
	f.Progress.Message += " • Found " + f.material(s.Rare).Name
	f.projectGrant(name, "")
}

func (f *fieldSession) tradeSummary(name string) string {
	s := f.economy.Specialties[name]
	label := fmt.Sprintf("Lv %d · %s", s.Level, s.Title)
	if f.tradeLevel(name) >= s.Level {
		label = s.Title + " · Active"
	}
	if name == f.economy.Woodlot.Trade {
		label += fmt.Sprintf("\n%s ×%d with each woodland harvest. Look for the sites pictured below.", f.material(f.economy.Woodlot.Yield).Name, f.timberYield())
	}
	switch {
	case s.Rare != "":
		var options []string
		for _, id := range s.Sources {
			if !slices.Contains(f.Samples[name], id) {
				options = append(options, f.material(id).Name)
			}
		}
		return fmt.Sprintf("%s\nCollect %d different harvests for %s. Specialists need only %d.\n%d / %d sampled · Try %s.\nGarden › Fieldwork offers prepared harvests.", label, s.Require, f.material(s.Rare).Name, s.Expert, len(f.Samples[name]), f.discoveryGoal(name), strings.Join(options, ", "))
	case s.Duration > 0:
		return fmt.Sprintf("%s\nBoons last %.0f seconds longer.", label, s.Duration)
	case s.Discount > 0:
		return fmt.Sprintf("%s\nSave %d gold per socket or enchantment.", label, s.Discount)
	default:
		return fmt.Sprintf("%s\nCrafted gear gains %d rarity tier up to the recipe limit.", label, s.Quality)
	}
}
func (f *fieldSession) artisanCost(t treatment) treatment {
	if t.Name != "" {
		t.Gold = max(0, t.Gold-f.expertise(f.economy.Artificer).Discount-f.kitBonus("infusion"))
	}
	return t
}

func (f *fieldSession) tradeEvent(kind string) {
	leader := strconv.Itoa(f.Leader)
	f.events = append(f.events, fieldEvent{Actor: leader, Target: leader, Kind: kind})
}

func (f *fieldSession) boonDuration(profession string, effect recipeEffect) float64 {
	duration := effect.Duration + f.expertise(profession).Duration + float64(f.kitBonus("duration"))
	if rank := f.guildRank(profession); rank >= 2 {
		duration += 30 * float64(rank)
	}
	return duration
}

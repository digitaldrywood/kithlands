package main

import (
	"fmt"
	"slices"
	"strings"
)

type benchSplice struct {
	Sites, Options  []string
	Original, Fiber string
	Recipe          fieldRecipe
}

func (f *fieldSession) readSplice(seen map[string]bool) error {
	if len(f.rules.Levels) < 16 {
		return nil
	}
	s := &f.secondToll.coal.Yard.Splice
	r := s.Recipe
	e := &f.economy
	i := slices.IndexFunc(e.Recipes, func(base fieldRecipe) bool { return base.ID == s.Original })
	if i < 0 || r.ID == "" || r.Name == "" || r.Source == "" || seen[r.ID] || len(s.Sites) != 2 || !slices.Contains(s.Options, r.ID) || r.Needs[s.Fiber] < 1 {
		return fmt.Errorf("invalid bench splice %q", r.ID)
	}
	base := e.Recipes[i]
	r.Output, r.Station, r.Profession, r.Level, r.Quality = base.Output, base.Station, base.Profession, base.Level, base.Quality
	for _, id := range s.Sites {
		site := f.place(id)
		if site.BenchAfter == "" || slices.Contains(r.benchLessons, site.BenchAfter) {
			return fmt.Errorf("invalid splice bench %q", id)
		}
		r.benchLessons = append(r.benchLessons, site.BenchAfter)
	}
	e.Recipes = append(e.Recipes, r)
	for _, id := range s.Options {
		if !slices.ContainsFunc(e.Recipes, func(o fieldRecipe) bool { return o.ID == id && o.Needs[s.Fiber] > 0 && o.Station == r.Station }) {
			return fmt.Errorf("invalid splice alternative %q", id)
		}
	}
	return nil
}

func (f *fieldSession) guideSplice(v *fieldFrame, station fieldSite) {
	if station.BenchAfter == "" || station.Kind != "craft" {
		return
	}
	s := &f.secondToll.coal.Yard.Splice
	if !slices.Contains(s.Sites, station.ID) {
		return
	}
	var choices []string
	var options []*fieldRecipe
	var suggested *fieldRecipe
	for _, id := range s.Options {
		i := slices.IndexFunc(v.Recipes, func(r fieldRecipe) bool { return r.ID == id })
		if i < 0 {
			continue
		}
		r := &v.Recipes[i]
		if !r.CanMake || r.Reserved || r.BatchReview != nil || r.NoUpgrade || r.Full {
			continue
		}
		name := r.Name
		if r.fittedOutput != nil {
			name = v.CraftWearers[r.fittedOutput.craftFitKey()]
			if name == "" {
				continue
			}
			if suggested == nil || r.Replacement == "" && (suggested.Replacement != "" || r.ID == s.Recipe.ID) {
				suggested = r
			}
		}
		options = append(options, r)
		choices = append(choices, fmt.Sprintf("%s %d", name, r.Needs[s.Fiber]))
	}
	if suggested == nil {
		return
	}
	if len(choices) > 1 {
		line := fmt.Sprintf("%s ×%d · Costs  %s", f.material(s.Fiber).Name, f.count(s.Fiber), strings.Join(choices, " / "))
		for _, r := range options {
			r.Description = strings.TrimSpace(line + "\n" + r.Description)
		}
	}
	for i := range v.Professions {
		trade := &v.Professions[i]
		if trade.Name == suggested.Profession {
			trade.Suggested = suggested.ID
		}
	}
}

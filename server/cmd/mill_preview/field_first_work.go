package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

type firstTrade struct {
	Recipe, Part, Focus, Alternate string
}

type workSource struct {
	Site, Where string
}

type firstWorkGuide struct {
	Trades  map[string]firstTrade
	Sources map[string][]workSource
	recipes map[string]fieldRecipe
}

type workStep struct {
	Recipe string `json:"recipe,omitempty"`
	Trade  string `json:"trade,omitempty"`
	Label  string `json:"label,omitempty"`
	Hint   string `json:"hint"`
}

func (f *fieldSession) indexFirstWork() error {
	g := &f.economy.firstWork
	g.recipes = make(map[string]fieldRecipe)
	for _, trade := range slices.Concat(f.economy.Professions, f.school.Common) {
		plan := g.Trades[trade]
		if plan.Recipe == "" {
			return fmt.Errorf("missing starter for %s", trade)
		}
		for _, id := range []string{plan.Recipe, plan.Part, plan.Alternate} {
			if id == "" {
				continue
			}
			i := slices.IndexFunc(f.economy.Recipes, func(r fieldRecipe) bool { return r.ID == id })
			if i < 0 || f.economy.Recipes[i].Level != 1 {
				return fmt.Errorf("invalid starter recipe %s", id)
			}
			g.recipes[id] = f.economy.Recipes[i]
		}
		r := g.recipes[plan.Recipe]
		if plan.Part != "" && r.Needs[g.recipes[plan.Part].Output] == 0 || plan.Focus != "" && r.Needs[plan.Focus] == 0 {
			return fmt.Errorf("invalid starter inputs for %s", trade)
		}
	}
	for item, rows := range g.Sources {
		for _, s := range rows {
			input := f.economy.Nodes[s.Site].Item
			if s.Where == "" || f.place(s.Site).ID == "" || input != item && !(item == f.economy.Woodlot.Yield && f.woodSource(input)) && f.economy.Plots[s.Site] != item {
				return fmt.Errorf("invalid starter source %s for %s", s.Site, item)
			}
		}
	}
	return nil
}

func (f *fieldSession) firstHarvest(item string) string {
	var fallback string
	earliest := math.Inf(1)
	for _, source := range f.economy.firstWork.Sources[item] {
		if f.economy.Plots[source.Site] == item {
			if bed := f.Beds[source.Site]; bed.ID != "" && bed.ID != item {
				continue
			}
			return f.bedLabel(source.Site) + " " + source.Where
		}
		node := f.economy.Nodes[source.Site]
		if item == f.economy.Woodlot.Yield {
			if !f.canLog(node.Item) {
				continue
			}
		} else if !f.hasProfession(node.Profession) {
			continue
		}
		delay := f.Refill[source.Site] - f.Elapsed
		if delay <= 0 {
			return source.Where
		}
		if delay < earliest {
			earliest = delay
			fallback = fmt.Sprintf("%s · %.0fs", source.Where, math.Ceil(delay))
		}
	}
	return fallback
}

func (f *fieldSession) starterStep(v *fieldFrame, trade string, vale bool) *workStep {
	g := &f.economy.firstWork
	plan := g.Trades[trade]
	r := g.recipes[plan.Recipe]
	if alt := plan.Alternate; alt != "" {
		switch {
		case r.fittedOutput != nil && v.CraftWearers[r.fittedOutput.craftFitKey()] == "":
			r = g.recipes[alt]
		case trade == f.economy.Woodlot.Trade && !f.hasProfession("Mining") && f.count("iron") < r.Needs["iron"]:
			r = g.recipes[alt]
		}
	}
	if part := g.recipes[plan.Part]; part.ID != "" && f.count(part.Output) < r.Needs[part.Output] {
		r = part
	}
	if plan.Focus != "" && !f.hasProfession(r.Profession) {
		for _, primary := range f.primaries(f.Lineup[f.Leader]) {
			if primary == trade {
				continue
			}
			row := g.Trades[primary]
			for _, id := range []string{row.Part, row.Recipe} {
				if eligible := g.recipes[id]; eligible.Needs[plan.Focus] > 0 && (eligible.fittedOutput == nil || v.CraftWearers[eligible.fittedOutput.craftFitKey()] != "") {
					r = eligible
					break
				}
			}
			if f.hasProfession(r.Profession) {
				break
			}
		}
	}
	step := &workStep{Recipe: r.ID, Label: r.Name}
	if r.fittedOutput != nil {
		step.Label += " · " + r.fittedOutput.Role
	}
	if !f.hasProfession(r.Profession) {
		step.Recipe, step.Trade, step.Label = "", r.Profession, r.Profession+" · "+r.Name
		if f.count(plan.Focus) >= r.Needs[plan.Focus] {
			if _, primary := f.school.Primary[r.Profession]; primary && len(f.primaries(f.Lineup[f.Leader])) >= f.school.Limit {
				step.Trade, step.Label = "", ""
				step.Hint = "Sell spare " + f.material(plan.Focus).Name + " at a merchant."
			} else {
				step.Hint = "Learn " + r.Profession + " to make it."
			}
			return step
		}
	}
	if v.Workshop != nil {
		w := v.Workshop
		if w.Station == r.Station && f.hasProfession(r.Profession) {
			local := true
			for id, n := range r.Needs {
				if f.count(id) < n && w.Prices[id] == 0 {
					local = false
				}
			}
			if local {
				step.Hint = w.Merchant + " · " + f.place(w.Bench).Name
				return step
			}
		}
	}
	if !vale {
		if v.Workshop != nil {
			step.Hint = "Continue in Kingfisher Vale after homecoming."
			return step
		}
		return nil
	}
	if plan.Focus != "" && f.count(plan.Focus) < r.Needs[plan.Focus] {
		step.Hint = f.firstHarvest(plan.Focus)
		if step.Hint != "" {
			step.Hint = f.material(plan.Focus).Name + " · " + step.Hint
			return step
		}
	}
	for _, item := range slices.Sorted(maps.Keys(r.Needs)) {
		n := r.Needs[item] - f.count(item)
		if n <= 0 {
			continue
		}
		if where := f.firstHarvest(item); where != "" {
			step.Hint = f.material(item).Name + " · " + where
			if f.economy.Plots[g.Sources[item][0].Site] == item {
				step.Hint = where
			}
		} else if price := v.MerchantPrices[item]; price > 0 {
			step.Hint = fmt.Sprintf("%s · %s %dg", v.Services["merchant"].Name, f.material(item).Name, n*price)
		} else {
			continue
		}
		return step
	}
	if !f.stocked(r) {
		return nil
	}
	step.Hint = r.StationName
	if station := v.Services[r.Station]; station.ID != "" {
		step.Hint = station.Name
	}
	return step
}

func (f *fieldSession) guideFirstWork(v *fieldFrame) {
	if f.Studies == nil {
		return
	}
	origin := f.anchor()
	vale := v.Workshop == nil && slices.ContainsFunc(f.vale, func(a fieldRect) bool { return a.inside(origin) })
	if !vale && v.Workshop == nil {
		return
	}
	for i := range v.Professions {
		p := &v.Professions[i]
		if !p.Learned || p.Level > 2 {
			continue
		}
		p.First = f.starterStep(v, p.Name, vale)
	}
}

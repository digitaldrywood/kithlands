package main

import "slices"

// Routes identify existing services. They never waive proximity, combat,
// affordability or station checks when the corresponding command is sent.
type workshopGuide struct {
	Room     string         `json:"room"`
	Merchant string         `json:"merchant"`
	Bids     string         `json:"bids,omitempty"`
	Shop     string         `json:"shop"`
	Bench    string         `json:"bench"`
	Station  string         `json:"station"`
	Prices   map[string]int `json:"prices"`
}

func (f *fieldSession) guideWorkshop(v *fieldFrame, station fieldSite, claims ingredientClaims) {
	d := f.heritageStory()
	if d.ID == "" {
		return
	}
	w := d.Workshop
	g := &workshopGuide{Room: w.Name, Merchant: w.Merchant, Shop: "shop_" + d.ID, Bench: "bench_" + d.ID, Station: w.Station, Prices: map[string]int{}}
	g.Bids = f.marketBids(g.Shop)
	v.Workshop = g
	market := f.economy.Exchange.Markets[g.Shop]
	// Lead with a beginner recipe whose entire bill can be sourced here.
	// Prefer authored starter equipment and provisions over later processing
	// recipes. Buying ingredients must not reshuffle the list.
	first := -1
	for i := range v.Recipes {
		r := &v.Recipes[i]
		if r.Station != w.Station {
			continue
		}
		r.StationName = w.Bench
		local := true
		for id := range r.Needs {
			price, ok := f.ask(market, id)
			if !ok {
				local = false
				continue
			}
			g.Prices[id] = price
		}
		if local && r.Level == 1 && first < 0 {
			first = i
		}
	}
	if first > 0 {
		card := v.Recipes[first]
		copy(v.Recipes[1:first+1], v.Recipes[:first])
		v.Recipes[0] = card
	}
	// Leave the starter recipe first so a fresh company can always buy its bill.
	prepare := func(r *fieldRecipe) {
		r.CanMake = !v.Combat && station.ID == g.Bench && (r.Technique == nil || r.Technique.Learned) && f.canMake(*r, station.Kind)
		if r.CanMake {
			if claims == nil {
				claims = f.ingredientClaims()
			}
			r.BatchReview = f.batchReview(*r, station.ID, claims, false)
		}
	}
	r := f.localRecipe(d)
	prepare(&r)
	for id := range r.Needs {
		if price, ok := f.ask(market, id); ok {
			g.Prices[id] = price
		}
	}
	v.Recipes = slices.Insert(v.Recipes, min(1, len(v.Recipes)), r)
	if f.Visiting == d.ID {
		call := f.rareCall(d)
		call.Stocked = f.stocked(call)
		prepare(&call)
		v.Recipes = slices.Insert(v.Recipes, min(2, len(v.Recipes)), call)
	}
}

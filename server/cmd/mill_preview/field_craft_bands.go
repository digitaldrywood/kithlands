package main

import (
	"fmt"
	"slices"
)

type craftBand struct {
	Level, Trained int
	Base, Peak     string
	Relics         bool
	base, peak     int
}

func (f *fieldSession) checkCraftBands() error {
	e := &f.economy
	ranks := e.Rarities
	if len(e.CraftBands) == 0 || e.CraftBands[0].Level != 1 {
		return fmt.Errorf("missing starter craft band")
	}
	prev := craftBand{}
	for i := range e.CraftBands {
		b := &e.CraftBands[i]
		b.base, b.peak = slices.Index(ranks, b.Base), slices.Index(ranks, b.Peak)
		if b.Level <= prev.Level || b.Level > 60 || b.Relics != (b.Level == 60) {
			return fmt.Errorf("invalid craft level %d", b.Level)
		}
		if b.base < 1 || b.base < prev.base || b.peak < prev.peak || b.peak < b.base || b.peak > b.base+1 {
			return fmt.Errorf("invalid craft range at %d", b.Level)
		}
		if b.Trained < 0 || b.base >= len(ranks)-2 || b.peak >= len(ranks)-1 || b.Trained > 0 && b.peak == len(ranks)-2 {
			return fmt.Errorf("invalid exceptional craft odds at %d", b.Level)
		}
		prev = *b
	}
	if !prev.Relics {
		return fmt.Errorf("missing final relic band")
	}
	rare := slices.Index(ranks, "rare")
	if rare < 0 {
		return fmt.Errorf("missing rare material tier")
	}
	for i := range e.Recipes {
		r := &e.Recipes[i]
		if r.fittedOutput == nil {
			continue
		}
		for item := range r.Needs {
			if item != f.studiesB.braid.Cloth && e.Exchange.floors[item] == 0 && slices.Index(ranks, f.material(item).Rarity) >= rare {
				r.rareInput = true
			}
		}
		if e.Hunts.byRecipe[r.ID] != nil {
			trophies := 0
			for _, target := range e.Hunts.Targets {
				if r.Needs[target.Trophy.ID] > 0 {
					trophies++
				}
			}
			r.pairedRelic = trophies >= 2
		}
	}
	return nil
}

func (f *fieldSession) craftedLevel(r fieldRecipe) int {
	level := f.activeLevel()
	if r.fittedOutput == nil || f.Leader < 0 || f.Leader >= f.Progress.Size {
		return level
	}
	id := f.Lineup[f.Leader]
	personal := f.heroLevel(id)
	if personal < f.wearTier(level).Minimum && f.proficiency(f.hero(id), *r.fittedOutput) == "" {
		return personal
	}
	return level
}

func (f *fieldSession) craftRange(r fieldRecipe) (int, int) {
	level := f.activeLevel()
	if f.Leader >= 0 && f.Leader < f.Progress.Size {
		level = min(level, f.heroLevel(f.Lineup[f.Leader]))
	}
	return f.craftRangeAt(r, level)
}

func (f *fieldSession) craftRangeAt(r fieldRecipe, level int) (int, int) {
	e := &f.economy
	quality := f.craftQuality(r)
	if f.recipeCost(r) > 0 {
		limit := slices.Index(e.Rarities, e.MerchantCraftLimit)
		return min(quality, limit), min(quality+1, limit)
	}
	tier := e.craftTierAt(level)
	project := e.Projects[r.Profession].Recipe
	joint := r.ID != "" && r.ID == project.ID && r.Quality > project.Quality
	if tier.Relics && r.pairedRelic {
		return len(e.Rarities) - 2, len(e.Rarities) - 1
	}
	floor, ceiling := min(quality, tier.base), tier.peak
	if tier.Trained > 0 && (joint || r.Level >= tier.Trained || tier.Level == 1 && (f.tradeLevel(r.Profession) >= tier.Trained || r.pattern != nil)) {
		floor = min(quality, ceiling)
	}
	if ceiling == len(e.Rarities)-2 && !joint && !r.rareInput {
		ceiling = tier.base
	}
	return floor, min(floor+1, ceiling)
}

func (e *economyRules) craftTierAt(level int) craftBand {
	bands := e.CraftBands
	tier := bands[0]
	for i := 1; i < len(bands) && bands[i].Level <= level; i++ {
		tier = bands[i]
	}
	return tier
}

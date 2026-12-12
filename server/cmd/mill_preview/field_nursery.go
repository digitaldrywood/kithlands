package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type nurseryPair struct {
	Seed    string
	Level   int
	Sources []string
	Harvest fieldItem
	Recipes []fieldRecipe
}
type nurseryRules struct {
	Trade    string
	Beds     []nurseryPair
	bySeed   map[string]nurseryPair
	bySource map[string]string
}
type pairingOffer struct {
	Hint    string `json:"hint"`
	Command string `json:"command,omitempty"`
}

func (f *fieldSession) readNursery(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_nursery.json"))
	if err != nil {
		return err
	}
	e := &f.economy
	n := &e.Nursery
	if err = json.Unmarshal(raw, n); err != nil {
		return err
	}
	n.bySeed = map[string]nurseryPair{}
	n.bySource = map[string]string{}
	for _, p := range n.Beds {
		m, s := p.Harvest, f.seed(p.Seed)
		if s.Yield < 2 || n.bySeed[p.Seed].Seed != "" || p.Level < s.Level || len(p.Sources) == 0 || len(p.Recipes) < 2 || m.ID == "" || m.Name == "" || m.Value <= 0 || m.Icon == "" || m.Slot != "" || f.material(m.ID).ID != "" || e.Vendor[m.ID] != 0 {
			return fmt.Errorf("invalid companion planting %s", p.Seed)
		}
		n.bySeed[p.Seed] = p
		for _, id := range p.Sources {
			if !slices.Contains(e.Specialties[n.Trade].Sources, id) || n.bySource[id] != "" {
				return fmt.Errorf("invalid cutting %s", id)
			}
			n.bySource[id] = p.Seed
		}
		e.Materials = append(e.Materials, m)
		for _, r := range p.Recipes {
			if r.ID == "" || r.Level < 1 || r.Needs[m.ID] != 1 || f.material(r.Output).ID == "" || r.Output == m.ID || slices.ContainsFunc(e.Recipes, func(x fieldRecipe) bool { return x.ID == r.ID }) {
				return fmt.Errorf("invalid processing step %s", r.ID)
			}
			e.Recipes = append(e.Recipes, r)
		}
	}
	return nil
}

func (f *fieldSession) checkCuttings(bank fieldBank) error {
	for seed, source := range bank.Cuttings {
		if seed == "" || f.economy.Nursery.bySource[source] != seed {
			return fmt.Errorf("invalid saved cutting for %s", seed)
		}
	}
	for id, b := range bank.Beds {
		if b.Companion != "" && (b.ID == "" || f.economy.Nursery.bySource[b.Companion] != b.ID || f.place(id).Kind != "plant") {
			return fmt.Errorf("invalid companion on %s", id)
		}
	}
	return nil
}

// Only an actual wild harvest calls discover. Buying or farming a matching
// herb never creates a cutting, and another visit cannot overwrite one.
func (f *fieldSession) keepCutting(source string) {
	seed := f.economy.Nursery.bySource[source]
	if seed == "" || f.Cuttings[seed] != "" {
		return
	}
	if f.Cuttings == nil {
		f.Cuttings = map[string]string{}
	}
	f.Cuttings[seed] = source
	f.dirty = true
	f.Progress.Message += " • Cutting for " + f.seed(seed).Name + " in Garden"
}

func (f *fieldSession) companionOffer(s seedKind, plot string) *pairingOffer {
	p, ok := f.economy.Nursery.bySeed[s.ID]
	if !ok {
		return nil
	}
	a := &pairingOffer{}
	source := f.Cuttings[s.ID]
	var herbs, products []string
	for _, id := range p.Sources {
		herbs = append(herbs, f.material(id).Name)
	}
	for _, r := range p.Recipes {
		products = append(products, f.material(r.Output).Name)
	}
	a.Hint = fmt.Sprintf("Farming %d · Trade 1 crop for %s. Make %s.", p.Level, p.Harvest.Name, strings.Join(products, " or "))
	if source == "" {
		a.Hint += "\nGather wild " + strings.Join(herbs, " or ") + " for a cutting."
	} else {
		a.Hint += "\nReady · " + f.material(source).Name + " cutting"
		if s.CanPlant && f.tradeLevel("Farming") >= p.Level {
			a.Command = fmt.Sprintf("pair:%s:%s:%s:%d", s.ID, source, plot, f.FarmTurn)
		}
	}
	return a
}

func (f *fieldSession) pairSeed(order string) {
	id, _, _ := strings.Cut(order, ":")
	plot := f.freeBed()
	seed := f.seed(id)
	seed.CanPlant = plot != "" && (seed.Stock == "" || f.count(seed.Stock) > 0)
	offer := f.companionOffer(seed, plot)
	if offer == nil || offer.Command != "pair:"+order {
		f.Progress.Message = "Check the plot, cutting, seeds and Farming level."
		return
	}
	f.sow(plot, id)
	b := f.Beds[plot]
	if b.ID != id {
		return
	}
	b.Companion = f.Cuttings[id]
	delete(f.Cuttings, id)
	f.Beds[plot] = b
	f.Progress.Message = seed.Name + " planted with " + f.material(b.Companion).Name + " · " + f.economy.Nursery.bySeed[id].Harvest.Name + " at harvest"
}

func (f *fieldSession) cropYield(s seedKind, b farmBed) int {
	n := s.Yield + min(2, f.tradeLevel("Farming")/4) + f.harvestBonus("Farming") + f.toolYield(s.ID) + f.kitBonus("crop")
	if b.Fed {
		n += f.economy.Specialties["Farming"].ExtraYield
	}
	if b.Flow.Rotated && b.Flow.Wet == allWatered {
		n += f.economy.Husbandry.Rotation
	}
	if b.Companion != "" {
		n--
	}
	return n
}

func (f *fieldSession) harvestForecast(s seedKind, b farmBed) string {
	line := fmt.Sprintf("Harvest · %d %s", f.cropYield(s, b), s.Name)
	if b.Companion != "" {
		line += " + 1 " + f.economy.Nursery.bySeed[s.ID].Harvest.Name
	}
	// Harvest XP posts before sample collection. The crop that earns
	// specialization can complete a smaller set immediately.
	const trade = "Farming"
	spec := f.economy.Specialties[trade]
	goal := spec.Require
	if 1+(f.Trades[trade]+f.practiceXP(trade, 2))/5 >= spec.Level {
		goal = spec.Expert
	}
	finish := f.finishesSamples(trade, s.ID, goal)
	sap := 0
	if b.Fed {
		sap = f.specimenYield(finish)
		if s.Stock != "" {
			line += " + seed"
		}
	}
	if b.Flow.Prize {
		sap++
	}
	if finish {
		line += " + " + f.material(spec.Rare).Name
		project := f.economy.Projects[trade]
		if project.Trigger == "" && f.completedProject(project) && project.Grant == spec.Find {
			sap++
		}
	}
	if sap > 0 {
		line += fmt.Sprintf(" + %d %s", sap, f.material(spec.Find).Name)
	}
	return line
}

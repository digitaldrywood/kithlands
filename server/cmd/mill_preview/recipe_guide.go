package main

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// A catalogue rides on the initial world response. It tells the player how to
// find an ingredient without exposing resource locations or bypassing tracking.
type materialNote struct {
	Name   string `json:"name"`
	Plate  string `json:"plate,omitempty"`
	Trade  string `json:"trade,omitempty"`
	Also   string `json:"also,omitempty"`
	Hint   string `json:"hint"`
	Recipe string `json:"recipe,omitempty"`
}

type recipeGear struct {
	Slot      string `json:"slot"`
	ArmorType string `json:"armor_type,omitempty"`
	Role      string `json:"role"`
	Base      string `json:"base"`
	Fit       string `json:"fit"`
}

func (g fieldItem) craftFitKey() string { return g.Role + "/" + g.ArmorType }

func (f *fieldSession) recipeGuide() error {
	var world map[string]json.RawMessage
	if err := json.Unmarshal(f.raw, &world); err != nil {
		return err
	}
	notes := map[string]materialNote{}
	e := &f.economy
	gear := map[string]recipeGear{}
	requirements := make([]map[string]int, 0, len(e.Recipes))
	for _, r := range e.Recipes {
		requirements = append(requirements, r.Needs)
		if piece := r.fittedOutput; piece != nil {
			stats := gearStats{Power: piece.Power, Armor: piece.Armor, Mana: piece.Mana}
			gear[r.Output] = recipeGear{Slot: piece.Slot, ArmorType: piece.ArmorType, Role: piece.Role, Base: stats.label(), Fit: piece.craftFitKey()}
		}
	}
	for _, d := range f.storyDefs {
		requirements = append(requirements, d.localBill())
	}
	for _, g := range e.Workshops {
		for _, p := range slices.Concat(g.Parts, g.Finishes) {
			requirements = append(requirements, p.Needs)
		}
	}
	for _, needs := range requirements {
		for id := range needs {
			if _, ok := notes[id]; ok {
				continue
			}
			m := f.material(id)
			note := materialNote{Name: m.Name}
			var sources []string
			for site, n := range e.Nodes {
				if n.Item == id {
					sources = append(sources, n.Profession)
					if note.Plate == "" || site < note.Plate {
						note.Plate, note.Trade = site, n.Profession
					}
				}
			}
			if id == e.Woodlot.Yield {
				note.Trade = e.Woodlot.Trade
				sources = append(sources, note.Trade+" · "+m.Description)
			}
			if note.Plate != "" && f.woodSource(id) {
				note.Also = e.Woodlot.Trade
			}
			for _, seed := range e.Seeds {
				if seed.ID == id {
					sources = append(sources, "Garden")
				}
			}
			for name, s := range e.Specialties {
				if s.Rare == id {
					sources = append(sources, "Vary your "+name+" harvests")
				}
				if s.Find == id {
					sources = append(sources, name+" with "+f.material(s.Preparation).Name)
				}
			}
			if e.Vendor[id] > 0 {
				sources = append(sources, "Merchant")
			}
			for _, recipe := range e.Recipes {
				if recipe.Output == id {
					note.Recipe = recipe.ID
					break
				}
			}
			slices.Sort(sources)
			note.Hint = strings.Join(slices.Compact(sources), " or ")
			if note.Also != "" {
				note.Hint += " · " + note.Also + " yields " + f.material(e.Woodlot.Yield).Name + " here."
			}
			if note.Hint == "" && note.Recipe == "" {
				note.Hint = m.Description
			}
			notes[id] = note
		}
	}
	for _, t := range e.Hunts.Targets {
		note := notes[t.Trophy.ID]
		note.Recipe = "call_" + t.ID
		notes[t.Trophy.ID] = note
	}
	b, err := json.Marshal(notes)
	if err != nil {
		return err
	}
	world["material_notes"] = b
	if world["recipe_gear"], err = json.Marshal(gear); err != nil {
		return err
	}
	// The same wild material keeps its silhouette across regions. Aliases
	// describe art only. Availability still comes from each field snapshot.
	plates := make(map[string]string, len(f.wild.Resources)+len(f.storyDefs))
	maps.Copy(plates, f.wild.Resources)
	for _, d := range f.storyDefs {
		for n, stop := range d.Detour.Stops {
			if stop.Herb != "" {
				plates[springNode(d.ID, n)] = stop.Herb
			}
		}
		plates[hollowNode(d.ID)] = d.Detour.Hollow.Source
		plates[branchNode(d.ID)] = d.Detour.Hollow.Branch.Source
	}
	aliases, err := json.Marshal(plates)
	if err != nil {
		return err
	}
	world["specimens"] = aliases
	f.raw, err = json.Marshal(world)
	return err
}

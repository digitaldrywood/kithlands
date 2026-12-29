package main

import (
	"fmt"
	"strconv"
)

// Only a return visit can host one of these hunts. The paid call persists
// in Hunting between visits. Never borrow a story or contract encounter.
type homelandHunt struct {
	huntTarget
	Kind, Claim string
	Level       int
	Effect      tideEffect
}

const rarePrefix = "rare_"

func (f *fieldSession) installHomelandHunts() error {
	b := &f.economy.Hunts
	if len(b.Homelands) != len(f.storyDefs) {
		return fmt.Errorf("each homeland needs a rare hunt")
	}
	for _, d := range f.storyDefs {
		h := b.Homelands[d.ID]
		if h == nil {
			return fmt.Errorf("missing rare hunt for %s", d.ID)
		}
		h.ID = rarePrefix + d.ID
		h.baseLevel, h.baseName, h.baseHealth = h.Level, h.Name, h.Health
		spec := f.rules.Foes[h.Kind]
		e := h.Effect
		if _, err := strconv.ParseUint(h.Livery, 16, 24); err != nil || len(h.Livery) != 6 || h.Level < 1 || h.Name == "" || h.Trail == "" || h.Health <= spec.HP || h.Power <= 0 || spec.HP == 0 || spec.Boss || f.foe(h.ID) != nil || len(h.Phases) < 2 || e.Mana < 0 || e.Delay < 0 || e.Leech < 0 || e == (tideEffect{}) {
			return fmt.Errorf("invalid rare hunt %s", d.ID)
		}
		for _, base := range b.Targets {
			if base.Trophy.ID == h.Claim {
				h.Trophy = base.Trophy
			}
		}
		if h.Trophy.ID == "" {
			return fmt.Errorf("unknown trophy for %s", d.ID)
		}
		if err := h.checkPhases(); err != nil {
			return err
		}
		b.bySite[h.ID] = &h.huntTarget
		// The final landmark is reachable without entering the council hall.
		// This private patrol never enters the client's static world map.
		landmark := f.place(d.stepID(councilVisit))
		pos := landmark.add(point{-3, 2})
		if landmark.ID == "" || len(f.mesh.route(d.Start, pos)) == 0 {
			return fmt.Errorf("unreachable quarry in %s", d.ID)
		}
		p := patrol{ID: h.ID, Kind: h.Kind, Level: h.Level, point: pos, ToX: pos.X + 1, ToZ: pos.Z + 1}
		enemy := fieldEnemy{ID: p.ID, Kind: p.Kind, Name: h.Name, Level: h.Level, point: pos, MaxHP: h.Health, Aggro: spec.Aggro}
		if d.Habitat != nil {
			enemy.Model = d.Habitat.Model
			enemy.Variant = "guardian"
		}
		f.world.Patrols = append(f.world.Patrols, p)
		f.Foes = append(f.Foes, foeState{fieldEnemy: enemy})
	}
	return nil
}

func (f *fieldSession) visitingHunt() string {
	h := f.economy.Hunts.Homelands[f.Visiting]
	if h != nil && (f.Hunting[h.ID] > 0 || f.trophyPile(&h.huntTarget) != nil) {
		return h.ID
	}
	return ""
}

type huntPreview struct {
	Pending   *journalEntry `json:"pending,omitempty"`
	Unclaimed bool          `json:"unclaimed,omitempty"`
	Name      string        `json:"name"`
	Level     int           `json:"level"`
	Trophy    string        `json:"trophy"`
	Lead      string        `json:"lead"`
	Active    bool          `json:"active,omitempty"`
}

func (f *fieldSession) huntPreview(id string) *huntPreview {
	h := f.economy.Hunts.Homelands[id]
	v := &huntPreview{Name: h.Name, Level: h.baseLevel, Trophy: h.Trophy.Name, Active: f.Hunting[h.ID] > 0}
	if v.Active {
		v.Lead = h.Trail
	} else if p := f.trophyPile(&h.huntTarget); p != nil {
		v.Unclaimed = true
		v.Lead = "Return to collect your trophy. Open the journal to track it."
	} else {
		r := f.rareCall(f.story(id))
		v.Lead = r.StationName + " · " + r.Ingredients
	}
	if f.Visiting != id && (v.Active || v.Unclaimed) {
		row := f.huntEntry(&h.huntTarget, f.hero(id).Homeland, "")
		row.NextSite = ""
		row.TrophySite = nil
		v.Pending = &row
	}
	return v
}

func (f *fieldSession) rareCall(d storyDef) fieldRecipe {
	b := &f.economy.Hunts
	h := b.Homelands[d.ID]
	bait := f.material(d.Technique.Output)
	return fieldRecipe{
		ID: "call_" + h.ID, Name: "Call " + h.Name, Icon: h.Trophy.Icon, Station: d.Workshop.Station, StationName: d.Workshop.Bench,
		Profession: d.Technique.Profession, Level: 1, Needs: map[string]int{b.Ash.ID: 1, bait.ID: 1}, Ingredients: "1 " + b.Ash.Name + ", 1 " + bait.Name,
		Quarry: h.ID, Output: "hunt", Trophy: h.Trophy.ID, Hunting: f.Hunting[h.ID] > 0, Description: f.quarryHint(h.ID),
	}
}

func (f *fieldSession) callHomelandHunt(id string, station fieldSite, command string) {
	d := f.story(f.Visiting)
	if d.ID == "" || station.ID != "bench_"+d.ID {
		f.Progress.Message = "Visit the homeland workshop with your party."
		return
	}
	r := f.rareCall(d)
	if id == r.ID && f.unclaimedTrophy(r.Quarry) {
		f.Progress.Message = r.Description
		return
	}
	if id != r.ID || !f.canMake(r, station.Kind) {
		f.Progress.Message = "Check your quarry and supplies."
		return
	}
	if !f.approveBatch(r, station.ID, command, false) {
		return
	}
	f.makeRecipe(r)
}

func (f *fieldSession) endVisit() {
	if f.Visiting == "" {
		return
	}
	if f.Marks[cinderHeat] > 0 {
		f.dropCinder()
	}
	f.holdLifeline()
	f.parkVisitingGuide()
	id := rarePrefix + f.Visiting
	delete(f.Marks, "track:town:"+f.Visiting+":visit")
	f.Visiting = ""
	if f.Hunting[id] == 0 {
		return
	}
	// Recall releases aggro first. A returning quarry is no longer a
	// selectable target, but must still be retired before a solo replay.
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID == id {
			e.disengage()
			e.Returning = false
			e.Status = "Dormant"
			e.HP = 0
			return
		}
	}
}

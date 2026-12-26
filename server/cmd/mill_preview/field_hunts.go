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

// A call changes a single existing patrol, preserving its route, combat
// identity and quest credit. It ends only when that quarry is slain.
type huntTarget struct {
	baseName                        string
	baseLevel                       int
	ID, Name, Livery, Trail, Ground string
	Health, Power, Gold             int
	Trophy                          fieldItem
	Phases                          []fieldPhase
}

func (t *huntTarget) checkPhases() error {
	last := 101.
	for j, p := range t.Phases {
		if p.Name == "" || p.Frequency < 2 || p.Interval <= 0 || p.Windup <= 0 || p.Radius <= 0 || p.Threshold >= last || p.Threshold <= 0 || j == 0 && p.Threshold != 100 {
			return fmt.Errorf("invalid hunt phase %s", t.ID)
		}
		last = p.Threshold
	}
	return nil
}

type huntRelic struct {
	Effect string
	Power  int
	Recipe fieldRecipe
}
type huntBook struct {
	Homelands                      map[string]*homelandHunt
	HealthPerLevel, MaxExtraLevels int
	Ash                            fieldItem
	Lure                           fieldRecipe
	Targets                        []huntTarget
	Relics                         []huntRelic
	bySite                         map[string]*huntTarget
	byRecipe                       map[string]*huntRelic
}

func (r huntRelic) perk() string {
	condition := map[string]string{"cast": "during enemy windups", "opening": "above 70% enemy health", "finish": "below 35% enemy health"}[r.Effect]
	if condition == "" {
		return ""
	}
	return fmt.Sprintf("+%d damage %s", r.Power, condition)
}

func (f *fieldSession) readHunts(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_hunts.json"))
	if err != nil {
		return err
	}
	e := &f.economy
	b := &e.Hunts
	if err = json.Unmarshal(raw, b); err != nil {
		return err
	}
	b.bySite = map[string]*huntTarget{}
	b.byRecipe = map[string]*huntRelic{}
	add := func(m fieldItem) bool {
		if m.ID == "" || m.Name == "" || m.Description == "" || m.Value <= 0 || f.material(m.ID).ID != "" || !slices.Contains(e.Rarities, m.Rarity) {
			return false
		}
		e.Materials = append(e.Materials, m)
		return true
	}
	if b.HealthPerLevel <= 0 || b.MaxExtraLevels <= 0 || !add(b.Ash) || b.Lure.Needs[b.Ash.ID] < 1 || b.Lure.Level < 1 || len(b.Targets) == 0 {
		return fmt.Errorf("invalid hunt offering")
	}
	known := map[string]bool{}
	for _, r := range e.Recipes {
		known[r.ID] = true
	}
	used := map[string]bool{}
	for i := range b.Targets {
		t := &b.Targets[i]
		enemy := f.foe(t.ID)
		r := b.Lure
		r.ID = "call_" + t.ID
		r.Output = "hunt"
		r.Quarry = t.ID
		r.Trophy = t.Trophy.ID
		r.Name = "Call " + t.Name
		if _, err := strconv.ParseUint(t.Livery, 16, 24); err != nil || len(t.Livery) != 6 || enemy == nil || f.rules.Foes[enemy.Kind].Boss || t.Power < 1 || t.Gold <= f.rules.Foes[enemy.Kind].Gold || t.Health <= enemy.MaxHP || t.Name == "" || t.Trail == "" || !add(t.Trophy) || known[r.ID] || len(t.Phases) < 2 {
			return fmt.Errorf("invalid hunt target %q", t.ID)
		}
		if err := t.checkPhases(); err != nil {
			return err
		}
		if ground := f.place(t.Ground); ground.Kind != "search" || ground.dist(enemy.point) > 8 {
			return fmt.Errorf("invalid search ground for %s", t.ID)
		}
		t.baseLevel, t.baseName = enemy.Level, enemy.Name
		b.bySite[t.ID] = t
		known[r.ID] = true
		e.Recipes = append(e.Recipes, r)
	}
	for i := range b.Relics {
		d := &b.Relics[i]
		r := d.Recipe
		piece := slices.IndexFunc(e.Equipment, func(g fieldItem) bool { return g.ID == r.Output && g.Slot == "charm" })
		paired := false
		for _, t := range b.Targets {
			if r.Needs[t.Trophy.ID] > 0 {
				used[t.ID] = true
				paired = true
			}
		}
		if r.ID == "" || known[r.ID] || r.Name == "" || piece < 0 || r.Level < 1 || r.Quality < 1 || r.Quality >= len(e.Rarities) || !paired || d.Power <= 0 || d.perk() == "" {
			return fmt.Errorf("invalid relic %q", r.ID)
		}
		known[r.ID] = true
		b.byRecipe[r.ID] = d
		tier := e.Rarities[r.Quality]
		if r.Quality < len(e.Rarities)-1 {
			tier += " or better"
		}
		r.Description = fmt.Sprintf("%s charm · %s · %s.", e.Equipment[piece].Role, tier, d.perk())
		e.Recipes = append(e.Recipes, r)
	}
	if len(used) != len(b.Targets) {
		return fmt.Errorf("unused hunt trophy")
	}
	return f.installHomelandHunts()
}

func (f *fieldSession) trophyPile(h *huntTarget) *lootPile {
	for i := range f.Drops {
		p := &f.Drops[i]
		if p.Name != h.Name {
			continue
		}
		for _, item := range p.Items {
			if item.ID == h.Trophy.ID {
				return p
			}
		}
	}
	return nil
}

func (f *fieldSession) huntEntry(h *huntTarget, region, ground string) journalEntry {
	landmark, _, _ := strings.Cut(h.Trail, ".")
	q := journalEntry{
		ID: h.ID, Local: true, Hunt: true, Name: h.Name, Region: region,
		Level: h.baseLevel, Reward: h.Trophy.Name, Icon: h.Trophy.Icon,
		Description: h.Trail, Objective: landmark,
		Progress: "Rare hunt", NextSite: ground,
	}
	if f.Hunting[h.ID] == 0 {
		if p := f.trophyPile(h); p != nil {
			q.Objective = "Loot " + h.Trophy.Name
			q.Progress = "Defeated"
			q.Description = "Follow the marker to where " + h.Name + " fell. Loot the remains for " + h.Trophy.Name + "."
			q.trackPickup(p, h.Trophy.Name)
		}
	}
	return q
}

func (f *fieldSession) canPinQuarry(id string) bool {
	key, ok := strings.CutPrefix(id, "hunt_")
	if !ok {
		return false
	}
	t := f.economy.Hunts.bySite[key]
	return t != nil && t.Ground != "" && (f.Hunting[key] > 0 || f.trophyPile(t) != nil)
}

func (f *fieldSession) quarryRows(frame *fieldFrame, home fieldSite) {
	inside := f.wild.Wilderness.inside(f.anchor())
	for i := range f.economy.Hunts.Targets {
		h := &f.economy.Hunts.Targets[i]
		if f.Hunting[h.ID] == 0 && f.trophyPile(h) == nil {
			continue
		}
		ground := f.place(h.Ground)
		q := f.huntEntry(h, ground.Name, ground.ID)
		q.ID = "hunt_" + h.ID
		if q.TrophySite == nil {
			q.Objective = "Search " + ground.Name
		}
		if f.wild.Wilderness.inside(ground.point) {
			for _, r := range f.wild.Regions {
				if f.inHuntDistrict(r, ground.point) {
					q.Region = r.Name
					break
				}
			}
			f.routeToWildSite(&q, ground)
		} else if inside {
			q.via(home)
		}
		if q.Action != "" {
			q.Local = false
			q.TrophySite = nil
			q.NextSite = ""
		}
		frame.Quests = append(frame.Quests, q)
	}
}

func (f *fieldSession) unclaimedTrophy(id string) bool {
	t := f.economy.Hunts.bySite[id]
	return t != nil && f.trophyPile(t) != nil
}

func (f *fieldSession) quarryHint(id string) string {
	t := f.economy.Hunts.bySite[id]
	if f.Hunting[id] == 0 && f.unclaimedTrophy(id) {
		return fmt.Sprintf("Collect %s from %s before calling again.", t.Trophy.Name, t.Name)
	}
	return fmt.Sprintf("Lv %d · %s Trophy · %s", t.baseLevel, t.Trail, t.Trophy.Name)
}

func (b *huntBook) apply(e *foeState) {
	t := b.bySite[e.ID]
	e.Level = t.baseLevel
	e.Name = t.Name
	e.MaxHP = t.Health
	e.Livery = t.Livery
}

func (f *fieldSession) callQuarry(id string) {
	t := f.economy.Hunts.bySite[id]
	if f.Hunting == nil {
		f.Hunting = map[string]int{}
	}
	f.Hunting[id] = t.baseLevel
	for i := range f.Foes {
		e := &f.Foes[i]
		if e.ID != id {
			continue
		}
		f.economy.Hunts.apply(e)
		e.disengage()
		e.Returning = false
		e.Respawn = 0
		e.Status = "Patrol"
		e.point = f.world.Patrols[i].point
		f.Progress.Message = t.Name + " • " + t.Trail
		return
	}
}

func (f *fieldSession) huntLoot(e *foeState, elite bool, p *lootPile) {
	if f.Hunting[e.ID] > 0 {
		t := f.economy.Hunts.bySite[e.ID]
		p.HuntLevel = e.Level
		delete(f.Hunting, e.ID)
		p.Items = append(p.Items, f.lootMaterial(t.Trophy.ID, 1))
		f.Progress.Message += " • " + t.Trophy.Name + " • Craft a hunt charm"
		e.Level = t.baseLevel
		base := f.rules.Foes[e.Kind]
		e.Name, e.Livery, e.MaxHP = t.baseName, "", base.HP+12*(e.Level-1)
		if coat, ok := f.wild.coats[e.ID]; ok {
			e.Name = coat.Creature
		}
	} else if elite {
		ash := f.economy.Hunts.Ash
		p.Items = append(p.Items, f.lootMaterial(ash.ID, 1))
		station := "the apothecary"
		if f.Visiting != "" {
			if d := f.story(f.Visiting); d.Workshop.Bench != "" {
				station = d.Workshop.Bench
			}
		}
		f.Progress.Message += " • " + ash.Name + " • Call a hunt at " + station
	}
}

// Use the wearer's one equipped charm. Repeated damage relayed by another
// party member must not trigger the wearer's effect a second time.
func (f *fieldSession) huntImpact(e *foeState, actor int) int {
	if r := f.activeHuntRelic(e, actor); r != nil {
		f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(actor), Target: e.ID, Kind: "technique", Label: r.Recipe.Name})
		return r.Power
	}
	return 0
}

// Threat previews must include the same relic bonus without playing the effect.
func (f *fieldSession) activeHuntRelic(e *foeState, actor int) *huntRelic {
	if f.Marks["relics"] == 0 {
		return nil
	}
	for i := range f.Equipment {
		g := &f.Equipment[i]
		if !g.Equipped || g.OwnerID != f.Lineup[actor] || g.Relic == "" {
			continue
		}
		r := f.economy.Hunts.byRecipe[g.Relic]
		if r == nil {
			return nil
		}
		if (r.Effect == "cast" && e.Remaining > 0) || (r.Effect == "opening" && 10*e.HP > 7*e.MaxHP) || (r.Effect == "finish" && 20*e.HP < 7*e.MaxHP) {
			return r
		}
		return nil
	}
	return nil
}

// Keep the catalogue in its normal order until there is a lead to follow.
// At a station, show the calls and charms this party has earned first.
func (f *fieldSession) prioritizeHunts(v *fieldFrame) {
	b := &f.economy.Hunts
	if v.Station == "" {
		return
	}
	first := 0
	for i := range v.Recipes {
		r := &v.Recipes[i]
		if r.Station != v.Station {
			continue
		}
		show := r.Quarry != "" && (r.Hunting || f.unclaimedTrophy(r.Quarry) || f.count(b.Ash.ID) > 0)
		if b.byRecipe[r.ID] != nil {
			for _, t := range b.Targets {
				if r.Needs[t.Trophy.ID] != 0 && f.count(t.Trophy.ID) > 0 {
					show = true
					break
				}
			}
		}
		if show {
			card := *r
			copy(v.Recipes[first+1:i+1], v.Recipes[first:i])
			v.Recipes[first] = card
			first++
		}
	}
}

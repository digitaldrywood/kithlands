package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Patterns borrow a normal equipment template, including set membership and
// armor restrictions. Keeping them out of Equipment preserves seeded drops.
type gearPattern struct {
	Home, Lesson string
	Bonus        gearStats
	watch        int
}

func (f *fieldSession) readPatterns(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_patterns.json"))
	if err != nil {
		return err
	}
	var book []struct {
		gearPattern
		Recipe fieldRecipe
	}
	if err := json.Unmarshal(data, &book); err != nil {
		return err
	}
	e := &f.economy
	seen := map[string]bool{}
	for _, r := range e.Recipes {
		seen[r.ID] = true
	}
	for _, entry := range book {
		p, r := entry.gearPattern, entry.Recipe
		d := f.story(p.Home)
		b := p.Bonus
		key := p.Home + "/" + p.Lesson
		if d.ID == "" || seen[key] || (p.Lesson != "round" && p.Lesson != "cache") ||
			!strings.HasPrefix(r.ID, "pattern_") || seen[r.ID] || r.Name == "" || r.Level < 1 || r.Quality < 1 || r.Quality >= len(e.Rarities) ||
			b.Power < 0 || b.Armor < 0 || b.Mana < 0 || b.label() == "" {
			return fmt.Errorf("invalid gear pattern %q for %s", r.ID, key)
		}
		seen[key], seen[r.ID] = true, true
		r.pattern = &p
		r.Pattern = true
		e.Recipes = append(e.Recipes, r)
	}
	return nil
}

// Bind after the workshops, hollow chests and instructor timetables load.
// Each instructor gives the lesson on either outcome of the matching round.
func (f *fieldSession) bindPatterns() error {
	e := &f.economy
	for i := range e.Recipes {
		r := &e.Recipes[i]
		p := r.pattern
		if p == nil {
			continue
		}
		g := r.fittedOutput
		if g == nil || g.Slot == "main_hand" || g.Slot == "off_hand" || r.Provision || r.Quarry != "" {
			return fmt.Errorf("invalid pattern output %s", r.ID)
		}
		d := f.story(p.Home)
		if p.Lesson == "cache" {
			h := d.Detour.Hollow
			r.Source = fmt.Sprintf("Open %s in %s · %s", h.Cache, h.Name, d.Name)
		} else {
			t := f.almanac.rounds.Towns[p.Home]
			for j, w := range t.Shifts {
				if w.Trade == r.Profession {
					p.watch = j
					t.Shifts[j].pattern = r.Name
					r.Source = fmt.Sprintf("Join %s at %s · %s. Finish the guild round.", t.Guide, f.almanac.Watches[j].Name, d.Name)
					break
				}
			}
			if r.Source == "" {
				return fmt.Errorf("missing instructor for %s", r.ID)
			}
		}
		for _, slot := range e.GearSlots {
			if slot.ID == g.Slot {
				fit := strings.TrimSpace(g.ArmorType + " " + slot.Name)
				r.Description = fmt.Sprintf("%s · %s · %s or better · bonus %s", g.Role, fit, e.Rarities[r.Quality], p.Bonus.label())
				break
			}
		}
	}
	return nil
}

// Use permanent discoveries, including those from older saves. The client
// only sees a preview. Always check the server flags again when crafting.
func (f *fieldSession) knowsPattern(r fieldRecipe) bool {
	p := r.pattern
	if p == nil {
		return true
	}
	if p.Lesson == "cache" {
		return f.Refill[hollowChest(p.Home)] == 1
	}
	return f.Rounds[p.Home].Results[p.watch] != 0
}

func (f *fieldSession) foundPattern(id string) string {
	for _, r := range f.economy.Recipes {
		if p := r.pattern; p != nil && p.Lesson == "cache" && id == hollowChest(p.Home) {
			return "Found pattern · " + r.Name + " • "
		}
	}
	return ""
}

func (f *fieldSession) finishPattern(r fieldRecipe, g *fieldItem) {
	p := r.pattern
	if p == nil {
		return
	}
	g.Power += p.Bonus.Power
	g.Mana += p.Bonus.Mana
	g.Armor += p.Bonus.Armor
	g.Name = r.Name + " of the " + g.Affix
	g.Description = f.story(p.Home).Name + " · Pattern bonus " + p.Bonus.label()
	f.Progress.Message = "Crafted " + g.Name + " • " + p.Bonus.label()
}

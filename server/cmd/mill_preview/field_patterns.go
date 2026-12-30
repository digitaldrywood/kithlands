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
	Home, Lesson, Location string
	Bonus                  gearStats
	watch                  int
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
		if d.ID == "" || seen[key] || (p.Lesson != "round" && p.Lesson != "cache" && p.Lesson != f.kiln.Quest.ID) ||
			!strings.HasPrefix(r.ID, "pattern_") || seen[r.ID] || r.Name == "" || r.Level < 1 || r.Quality < 1 || r.Quality >= len(e.Rarities) ||
			b.Power < 0 || b.Armor < 0 || b.Mana < 0 || b.label() == "" {
			return fmt.Errorf("invalid gear pattern %q for %s", r.ID, key)
		}
		seen[key], seen[r.ID] = true, true
		r.pattern = &p
		r.Pattern = true
		e.Recipes = append(e.Recipes, r)
	}
	return f.readSplice(seen)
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
		if p.Lesson == f.kiln.Quest.ID {
			metal := f.kiln.pattern
			slate := e.Specialties[f.kiln.Mining].Rare
			if p.Location == "" || r.Profession != metal.Profession || r.Level != metal.Level || r.Station != metal.Station || g.Slot != "waist" || len(r.Needs) != 2 || r.Needs[metal.Output] != 1 || r.Needs[slate] != 1 {
				return fmt.Errorf("invalid kiln fitting %s", r.ID)
			}
			if err := f.checkSmithFits(*r); err != nil {
				return err
			}
			r.Source = strings.Join(f.patternDirections(p, skyReport{}), " · ")
		} else if p.Lesson == "cache" {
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
				r.Description = fmt.Sprintf("%s · %s · bonus %s", g.Role, fit, p.Bonus.label())
				break
			}
		}
	}
	return nil
}

// Use permanent discoveries, including those from older saves. The client
// only sees a preview. Always check the server flags again when crafting.
func (f *fieldSession) knowsPattern(r fieldRecipe) bool {
	if r.bridle != 0 {
		return f.Marks[bridleChoice] == r.bridle && (f.done(bridleQuest) || f.bridleStage() >= 5)
	}
	if r.glassMould != 0 {
		return f.Marks[glassChoice] == r.glassMould && (f.done(glassQuest) || f.stillActive() && f.progress(f.secondToll.works.still.Quest) >= 5)
	}
	if r.ID == brothRecipe {
		return f.done(kettleQuest) || f.kettleStage() >= 2
	}
	if r.ID == rootRecipe {
		return f.done(rootQuest)
	}
	if r.ID == sliceRecipe {
		return f.done(sliceQuest) || f.sliceStage() >= 1
	}
	if r.sittingPan != 0 {
		return f.done(sittingQuest) && f.Marks[sittingPan] == r.sittingPan
	}
	if r.ID == linenRecipe {
		return f.Leader >= 0 && f.Leader < f.Progress.Size && (f.Marks["linen:pattern:"+f.Lineup[f.Leader]] != 0 || f.Marks[linenFound] != 0 && f.linenLesson())
	}
	if len(r.benchLessons) > 0 {
		for _, quest := range r.benchLessons {
			if f.done(quest) {
				return true
			}
		}
		return false
	}
	if r.teacher != nil {
		return f.Leader >= 0 && f.Leader < f.Progress.Size && f.done(r.teacher.forHero(f.Lineup[f.Leader]).ID)
	}
	p := r.pattern
	if p == nil {
		return true
	}
	if p.Lesson == f.kiln.Quest.ID {
		return f.Leader >= 0 && f.Leader < f.Progress.Size && f.done(f.kiln.forHero(f.Lineup[f.Leader]).ID)
	}
	if p.Lesson == "cache" {
		return f.Refill[hollowChest(p.Home)] == 1
	}
	return f.Marks["recovered:"+r.ID] != 0 || f.Rounds[p.Home].Results[p.watch] != 0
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
	p.applyBonus(g)
	g.Name = r.Name + " of the " + g.Affix
	origin := f.story(p.Home).Name
	if p.Location != "" {
		origin = p.Location
	}
	g.Description = origin + " · Pattern bonus " + p.Bonus.label()
	f.Progress.Message = "Crafted " + g.Name + " • " + p.Bonus.label()
}

func (p *gearPattern) applyBonus(g *fieldItem) {
	g.Power += p.Bonus.Power
	g.Mana += p.Bonus.Mana
	g.Armor += p.Bonus.Armor
}

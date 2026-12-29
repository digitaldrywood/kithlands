package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// One practical project per trade. Existing character saves already record
// completed craft counts. Those marks also authorize collaborations.
type craftProject struct {
	Recipe                            fieldRecipe
	Fee                               int
	Grant, Partner, Catalyst, Trigger string
	Boost                             gearStats
	perk                              string
	piece                             fieldItem
}

type projectCard struct {
	Alternative      string `json:"alternative,omitempty"`
	AlternativeLabel string `json:"alternative_label,omitempty"`
	Partner          string `json:"partner"`
	PartnerID        string `json:"partner_id"`
	Benefit          string `json:"benefit"`
	Trigger          string `json:"trigger,omitempty"`
	Catalyst         string `json:"catalyst"`
	Finish           string `json:"finish"`
	Complete         bool   `json:"complete"`
	Linked           bool   `json:"linked"`
}

func (f *fieldSession) readProjects(dir string, b *professionBook) error {
	buf, err := os.ReadFile(filepath.Join(dir, "field_projects.json"))
	if err != nil {
		return err
	}
	var data []craftProject
	if err = json.Unmarshal(buf, &data); err != nil {
		return err
	}
	e := &f.economy
	e.Projects = map[string]craftProject{}
	for _, p := range data {
		r := p.Recipe
		if _, found := e.Projects[r.Profession]; found {
			return fmt.Errorf("duplicate project for %s", r.Profession)
		}
		e.Projects[r.Profession] = p
		b.Recipes = append(b.Recipes, r)
	}
	return nil
}
func (f *fieldSession) checkProjects() error {
	e := &f.economy
	for _, name := range e.Professions {
		p := e.Projects[name]
		r := p.Recipe
		b := p.Boost
		if p.Fee <= 0 || p.Partner == name || e.Projects[p.Partner].Recipe.ID == "" || f.material(p.Grant).ID == "" || f.material(p.Catalyst).ID == "" || r.Needs[p.Catalyst] > 0 || b.Power < 0 || b.Armor < 0 || b.Mana < 0 || b.Power+b.Armor+b.Mana != 2 {
			return fmt.Errorf("invalid project for %s", name)
		}
		idx := slices.IndexFunc(e.Equipment, func(g fieldItem) bool { return g.ID == r.Output })
		if idx < 0 || r.Quality < 1 {
			return fmt.Errorf("not a gear project %s", name)
		}
		piece := e.Equipment[idx]
		for _, a := range e.Recipes {
			if a.ID == r.ID {
				p.Recipe = a
				break
			}
		}
		p.piece = piece
		s := e.Specialties[name]
		action := "Complete a sample set"
		if p.Trigger != "" {
			i := slices.IndexFunc(e.Recipes, func(a fieldRecipe) bool { return a.ID == p.Trigger && a.Profession == name && a.ID != r.ID })
			if i < 0 || s.Rare != "" {
				return fmt.Errorf("invalid project trigger %s", name)
			}
			action = e.Recipes[i].Name
		} else if s.Rare == "" {
			return fmt.Errorf("missing project trigger %s", name)
		}
		p.perk = action + " · +1 " + f.material(p.Grant).Name
		e.Projects[name] = p
	}
	return nil
}

func (f *fieldSession) completedProject(p craftProject) bool {
	return f.Marks["craft:"+p.Recipe.ID] > 0
}

func (f *fieldSession) projectGrant(profession, trigger string) {
	p := f.economy.Projects[profession]
	if p.Trigger == trigger && f.completedProject(p) {
		f.give(p.Grant, 1)
		f.Progress.Message += " • +1 " + f.material(p.Grant).Name
	}
}

func (f *fieldSession) projectView(r *fieldRecipe, site fieldSite) {
	p := f.economy.Projects[r.Profession]
	if r.ID != p.Recipe.ID {
		if p.Trigger == r.ID && f.completedProject(p) {
			r.Description += "\nProject bonus · +1 " + f.material(p.Grant).Name
		}
		return
	}
	piece := p.piece
	piece.Name = r.Name
	piece = f.fitted(piece)
	r.Description = fmt.Sprintf("%s · %s · %s", piece.Name, piece.Role, strings.ReplaceAll(piece.Slot, "_", " "))
	if piece.ArmorType != "" {
		r.Description += " · " + piece.ArmorType
	}
	if piece.SetName != "" {
		r.Description += " · " + piece.SetName + " set"
	}
	joint := *r
	joint.Quality++
	partner := f.economy.Projects[p.Partner]
	r.Project = &projectCard{
		Benefit: p.perk, Trigger: p.Trigger, Catalyst: p.Catalyst, Partner: p.Partner + " · " + partner.Recipe.Name, PartnerID: partner.Recipe.ID,
		Complete: f.completedProject(p), Linked: f.completedProject(partner),
		Finish: fmt.Sprintf("%s · %s\n%d gold + %s (%d held)", f.projectQuality(joint), p.Boost.label(), p.Fee, f.material(p.Catalyst).Name, f.count(p.Catalyst)),
	}
	if r.CanMake {
		r.Lot = f.finishQuote(p, site)
	}
}
func (f *fieldSession) projectQuality(r fieldRecipe) string {
	floor, ceiling := f.craftRange(r)
	if floor == ceiling {
		return f.economy.Rarities[floor]
	}
	return f.economy.Rarities[floor] + " or " + f.economy.Rarities[ceiling]
}

func (f *fieldSession) finishQuote(p craftProject, site fieldSite) *guildLot {
	r := p.Recipe
	if !f.completedProject(f.economy.Projects[p.Partner]) || f.Gold < p.Fee || f.count(p.Catalyst) < 1 || !f.canMake(r, site.Kind) {
		return nil
	}
	r.Quality++
	needs := maps.Clone(r.Needs)
	needs[p.Catalyst]++
	token, warning := f.supplyRisk("", needs)
	lines := []string{
		fmt.Sprintf("%d gold · %d left · 1 %s", p.Fee, f.Gold-p.Fee, f.material(p.Catalyst).Name),
		r.Ingredients,
	}
	if warning != "" {
		lines = append(lines, warning)
	}
	lines = append(lines, p.Partner+" · "+f.projectQuality(r), p.Boost.label())
	return &guildLot{
		Command: fmt.Sprintf("finish:%s:%s:%d:%d", r.Profession, site.ID, f.Marks["craft:"+r.ID], f.Gold) + token,
		Label:   "Joint craft",
		Confirm: fmt.Sprintf("Craft · %dg", p.Fee),
		Detail:  strings.Join(lines, "\n"),
	}
}

func (f *fieldSession) finishProject(command string, site fieldSite) {
	name, _, _ := strings.Cut(strings.TrimPrefix(command, "finish:"), ":")
	p, ok := f.economy.Projects[name]
	if !ok {
		return
	}
	offer := f.finishQuote(p, site)
	if offer == nil || offer.Command != command {
		f.Progress.Message = "Project changed. Check the materials and station."
		return
	}
	r := p.Recipe
	r.Quality++
	f.Gold -= p.Fee
	f.take(p.Catalyst, 1)
	f.makeRecipe(r)
	item := &f.Equipment[len(f.Equipment)-1]
	item.Design = name
	item.Power += p.Boost.Power
	item.Armor += p.Boost.Armor
	item.Mana += p.Boost.Mana
	f.practice(p.Partner, 1)
	f.Progress.Message += " • " + p.Boost.label()
}

// Fit checks are advice only. A company can still earn the perk or make
// equipment for sale while the right wearer is away.
func (f *fieldSession) craftFit(piece fieldItem) string {
	id := f.wearer(piece)
	if id != "" && f.proficiency(f.hero(id), piece) == "" {
		return ""
	}
	for _, h := range f.heroes {
		if !f.unlocked(h.ID) || slices.Contains(f.Lineup[:f.Progress.Size], h.ID) {
			continue
		}
		reserve := f.hero(h.ID)
		if f.proficiency(reserve, piece) == "" {
			return "No active wearer. Fits " + reserve.Name + " in reserve."
		}
	}
	if id != "" {
		return f.proficiency(f.hero(id), piece)
	}
	return "No " + piece.Role + " in the active party."
}

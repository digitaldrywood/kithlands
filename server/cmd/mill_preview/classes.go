package main

import (
	"fmt"
	"slices"
	"strings"
)

type firstLesson struct {
	RankName    string `json:"rank_name"`
	RankLevel   int    `json:"rank_level"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Level       int    `json:"level"`
	Party       int    `json:"party"`
}

// ClassGuide describes learning effort independently of campaign difficulty.
type ClassGuide struct {
	Difficulty string `json:"difficulty"`
	Playstyle  string `json:"playstyle"`
}

type classCard struct {
	ClassGuide
	Lesson       *firstLesson `json:"lesson,omitempty"`
	StarterArmor string       `json:"starter_armor"`
	StarterProp  string       `json:"starter_prop"`

	ArmorType   string `json:"armor_type"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Signature   string `json:"signature"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

// The nine original careers are the teaching templates. Only career fields
// transfer. Ancestry, origin, trades and earned progress stay with the hero.
func (f *fieldSession) specialize(h fieldHero, path string) fieldHero {
	if path == "" {
		return h
	}
	for _, t := range f.heroes {
		if t.Trait == path {
			h.StarterArmor = t.StarterArmor
			if h.StarterArmor == "" {
				h.StarterArmor = t.ArmorType
			}
			h.StarterProp = t.StarterProp
			h.ArmorType = t.ArmorType
			h.Description = t.Description
			h.ClassGuide = t.ClassGuide
			h.ClassID, h.Class, h.Title, h.Role, h.Trait, h.Signature = path, t.Class, t.Title, t.Role, t.Trait, t.Signature
			return h
		}
	}
	return fieldHero{}
}

func (f *fieldSession) initClasses() error {
	known := map[string]bool{}
	for i, h := range f.heroes {
		if h.StarterProp == "" || len(h.Paths) < 2 || len(h.Paths) >= len(f.heroes) || h.Paths[0] != h.Trait || known[h.Trait] {
			return fmt.Errorf("invalid classes for %s", h.ID)
		}
		if strings.TrimSpace(h.Playstyle) == "" || strings.TrimSpace(h.Difficulty) == "" {
			return fmt.Errorf("missing class introduction for %s", h.ID)
		}
		known[h.Trait] = true
		if h.StarterArmor == "" {
			h.StarterArmor = h.ArmorType
		}
		h.ClassID = h.Trait
		if err := h.Passive.describe(); err != nil {
			return err
		}
		for j, path := range h.Paths {
			t := f.specialize(h, path)
			if path == "" || t.ID == "" || slices.Contains(h.Paths[:j], path) {
				return fmt.Errorf("invalid class %q for %s", path, h.ID)
			}
			h.Classes = append(h.Classes, classCard{
				ClassGuide:   t.ClassGuide,
				StarterArmor: t.StarterArmor, StarterProp: t.StarterProp, ArmorType: t.ArmorType,
				ID: path, Title: t.Title, Signature: t.Signature, Role: t.Role, Description: t.Description,
			})
		}
		f.heroes[i] = h
	}
	return nil
}

func (f *fieldSession) validateChoices(choices map[string]string) error {
	for id, path := range choices {
		if !slices.Contains(f.hero(id).Paths, path) {
			return fmt.Errorf("invalid class choice for %s", id)
		}
	}
	return nil
}

func (f *fieldSession) changeClass(action string) {
	id, path, _ := strings.Cut(action, ":")
	h := f.hero(id)
	if !f.canSwap() {
		f.Progress.Message = "Choose a class at camp."
		return
	}
	if !slices.Contains(h.Paths, path) {
		f.Progress.Message = "That class is unavailable."
		return
	}
	if h.ClassID == path {
		return
	}
	if f.ClassChoices == nil {
		f.ClassChoices = map[string]string{}
	}
	f.switchCareerOrders(h, path)
	f.ClassChoices[id] = path
	h = f.hero(id)
	f.Progress.Message = h.Name + " • " + h.Title
	f.dirty = true
	if !slices.Contains(f.Lineup[:f.Progress.Size], id) {
		f.stowArmor()
		return
	}
	// Keep other active members whenever their roles still fit, then draw
	// from the reserve. The chosen hero has priority over the previous role holder.
	anchor, lead := f.anchor(), f.Lineup[f.Leader]
	var roles [3]string
	offer := func(candidate string) {
		if !f.unlocked(candidate) {
			return
		}
		role := f.roleOrder(f.hero(candidate).Role)
		if role >= 0 && roles[role] == "" {
			roles[role] = candidate
		}
	}
	offer(id)
	for _, member := range f.Lineup[:f.Progress.Size] {
		offer(member)
	}
	for _, candidate := range f.heroes {
		offer(candidate.ID)
	}
	f.Lineup = [3]string{}
	f.Progress.Size = 0
	f.Leader = 0
	for _, member := range roles {
		if member == "" {
			continue
		}
		i := f.Progress.Size
		f.Lineup[i] = member
		if member == lead {
			f.Leader = i
		}
		f.Progress.Size++
	}
	_ = f.loadRoster(&f.fieldRoster, f.Progress.Size)
	f.stowArmor()
	f.resetActions()
	f.Progress.HP = [3]int{}
	for i := range f.Progress.Size {
		f.Members[i] = anchor
		f.Progress.HP[i] = f.member(f.Progress, i).MaxHP
		f.Mana[i] = 100
	}
}

// Pair creation cards with the same basic move selected by the live action bar.
// Clone the class slice so lessons do not inflate every simulation response.
func (f *fieldSession) lessons(cards []classCard) []classCard {
	out := slices.Clone(cards)
	for i, c := range out {
		for _, s := range f.rules.Skills {
			if s.Owner != f.roleOrder(c.Role) {
				continue
			}
			if basic, ok := f.openingSkill(s.ID, c.ID); ok {
				out[i].Lesson = &firstLesson{Name: basic.Name, Description: basic.Description, Level: f.rules.SignatureLevel, Party: enemyID, RankName: f.rules.Apprentice[c.ID].Name, RankLevel: f.rules.ApprenticeLevel}
				break
			}
		}
	}
	return out
}

func (f *fieldSession) openingSkill(id, trait string) (fieldSkill, bool) {
	basic, ok := f.rules.BasicSkills[id]
	if !ok {
		return fieldSkill{}, false
	}
	if specific, found := f.rules.BasicSkills[trait]; found {
		basic = specific
	}
	if basic.Icon == "" {
		basic.Icon = id
	}
	return basic, true
}

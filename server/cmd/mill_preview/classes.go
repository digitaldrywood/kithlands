package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type firstLesson struct {
	SkillRange           float64 `json:"skill_range"`
	Duration             float64 `json:"duration"`
	SignatureDuration    float64 `json:"signature_duration"`
	SignatureDescription string  `json:"signature_description"`
	SignatureCost        int     `json:"signature_cost"`
	SignatureCooldown    float64 `json:"signature_cooldown"`
	Weapon               string  `json:"weapon"`
	MaxHP                int     `json:"max_hp"`
	Power                int     `json:"power"`
	Armor                int     `json:"armor"`
	Reach                float64 `json:"reach"`
	Cost                 int     `json:"cost"`
	Cooldown             float64 `json:"cooldown"`
	RankName             string  `json:"rank_name"`
	RankDescription      string  `json:"rank_description"`
	RankLevel            int     `json:"rank_level"`
	Name                 string  `json:"name"`
	Description          string  `json:"description"`
	Level                int     `json:"level"`
	Party                int     `json:"party"`
}

// ClassGuide describes learning effort independently of campaign difficulty.
type ClassGuide struct {
	Difficulty string `json:"difficulty"`
	Playstyle  string `json:"playstyle"`
}

type classCard struct {
	statClass string
	effect    classEffect
	Trait     string `json:"trait"`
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

// A career can share a combat trait and talent tree with a founding class
// while retaining its own equipment, signature, orders and save identity.
type classEffect struct {
	HealBase       int     `json:"heal_base"`
	Prevent        int     `json:"prevent"`
	PreventPercent int     `json:"prevent_percent"`
	Seconds        float64 `json:"seconds"`
	Radius         float64 `json:"radius"`
}

func (effect classEffect) protectionDescription() string {
	return fmt.Sprintf("Blocks %d%% of the next hit or %d damage, whichever is greater. At least 1 damage gets through.", effect.PreventPercent, effect.Prevent)
}

func (f *fieldSession) classEffect(i int) classEffect {
	if i >= 0 && i < f.Progress.Size {
		h := f.hero(f.Lineup[i])
		for _, c := range h.Classes {
			if c.ID == h.ClassID {
				effect := c.effect
				if h.ClassID == "oath" {
					if d := f.stance(i, "mend"); d != nil {
						effect.Seconds = max(.1, effect.Seconds-d.Seconds)
						effect.PreventPercent = d.Percent
					}
				}
				if h.ClassID == "anchor" {
					if d := f.stance(i, "slash"); d != nil {
						effect.Radius *= 1 - float64(d.Percent)/100
						effect.Seconds += d.Seconds
					}
				}
				return effect
			}
		}
	}
	return classEffect{}
}

// Only career fields transfer. Ancestry, origin, trades and earned progress
// stay with the hero. Only the options offered to this hero are eligible.
func (f *fieldSession) specialize(h fieldHero, path string) fieldHero {
	if path == "" {
		return h
	}
	for _, c := range h.Classes {
		if c.ID == path {
			h.StarterArmor, h.StarterProp, h.ArmorType = c.StarterArmor, c.StarterProp, c.ArmorType
			h.Description, h.ClassGuide = c.Description, c.ClassGuide
			h.ClassID, h.Class, h.Title, h.Role, h.Trait, h.Signature = c.ID, c.statClass, c.Title, c.Role, c.Trait, c.Signature
			return h
		}
	}
	return fieldHero{}
}

func (f *fieldSession) initClasses(dir string) error {
	catalog := map[string]classCard{}
	for i := range f.heroes {
		h := &f.heroes[i]
		if h.StarterProp == "" || len(h.Paths) < 2 || h.Paths[0] != h.Trait || h.Trait == "" || catalog[h.Trait].ID != "" {
			return fmt.Errorf("invalid classes for %s", h.ID)
		}
		if strings.TrimSpace(h.Playstyle) == "" || strings.TrimSpace(h.Difficulty) == "" {
			return fmt.Errorf("missing class introduction for %s", h.ID)
		}
		if h.StarterArmor == "" {
			h.StarterArmor = h.ArmorType
		}
		h.ClassID = h.Trait
		if err := h.Passive.describe(); err != nil {
			return err
		}
		catalog[h.Trait] = classCard{
			ClassGuide: h.ClassGuide, statClass: h.Class, Trait: h.Trait,
			StarterArmor: h.StarterArmor, StarterProp: h.StarterProp, ArmorType: h.ArmorType,
			ID: h.ClassID, Title: h.Title, Signature: h.Signature, Role: h.Role, Description: h.Description,
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "field_classes.json"))
	if err != nil {
		return err
	}
	var additions []struct {
		classCard
		Effect classEffect `json:"effect"`
	}
	if err := json.Unmarshal(data, &additions); err != nil {
		return err
	}
	for _, extra := range additions {
		c := extra.classCard
		base, ok := catalog[c.Trait]
		if !ok || base.ID != base.Trait || c.ID == "" || strings.Contains(c.ID, ":") || catalog[c.ID].ID != "" {
			return fmt.Errorf("invalid career %q with base %q", c.ID, c.Trait)
		}
		if c.Title == "" || c.Signature == "" || c.StarterProp == "" || c.ArmorType == "" || c.Playstyle == "" || c.Difficulty == "" || c.Description == "" {
			return fmt.Errorf("incomplete career %s", c.ID)
		}
		c.statClass, c.Role, c.effect = base.statClass, base.Role, extra.Effect
		if c.StarterArmor == "" {
			c.StarterArmor = c.ArmorType
		}
		if c.effect.Seconds <= 0 || c.effect.Prevent < 0 || c.effect.HealBase < 0 || c.effect.Radius < 0 {
			return fmt.Errorf("invalid signature tuning for %s", c.ID)
		}
		if c.ID == "oath" {
			if c.effect.Prevent <= 0 || c.effect.PreventPercent <= 0 || c.effect.PreventPercent > 100 {
				return fmt.Errorf("invalid protection for %s", c.ID)
			}
			c.Description += fmt.Sprintf(" Block %d%% of one hit (min %d).", c.effect.PreventPercent, c.effect.Prevent)
		} else if c.effect.Prevent != 0 || c.effect.PreventPercent != 0 {
			return fmt.Errorf("unexpected protection for %s", c.ID)
		}
		catalog[c.ID] = c
	}
	for i := range f.heroes {
		h := &f.heroes[i]
		if len(h.Paths) >= len(catalog) {
			return fmt.Errorf("unrestricted class choices for %s", h.ID)
		}
		h.Classes = make([]classCard, 0, len(h.Paths))
		for _, path := range h.Paths {
			c, ok := catalog[path]
			if !ok || slices.ContainsFunc(h.Classes, func(other classCard) bool { return other.Trait == c.Trait }) {
				return fmt.Errorf("invalid class %q for %s", path, h.ID)
			}
			h.Classes = append(h.Classes, c)
		}
	}
	return nil
}

// Every career must have training and follow-up data, including options
// which are not the first choice for any member of the roster.
func careerCards(heroes []fieldHero) map[string]classCard {
	cards := make(map[string]classCard)
	for _, h := range heroes {
		for _, c := range h.Classes {
			cards[c.ID] = c
		}
	}
	return cards
}

func (f *fieldSession) validateChoices(choices map[string]string) error {
	for id, path := range choices {
		if !slices.Contains(f.hero(id).Paths, path) {
			return fmt.Errorf("invalid class choice for %s", id)
		}
	}
	return nil
}

type classStow struct {
	Names    []string `json:"names"`
	Overflow int      `json:"overflow,omitempty"`
}

type classLineup struct {
	Stow   *classStow `json:"stow,omitempty"`
	Slots  [3]string  `json:"slots"`
	Leader string     `json:"leader"`
}

func (f *fieldSession) classLineup(id string, chosen int) classLineup {
	// Keep other active members whenever their roles still fit, then draw
	// from the reserve. The chosen hero has priority over the previous role holder.
	lead := f.Lineup[f.Leader]
	var roles [3]string
	offer := func(candidate string) {
		if !f.unlocked(candidate) {
			return
		}
		role := chosen
		if candidate != id {
			role = f.roleOrder(f.hero(candidate).Role)
		}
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
	if !slices.Contains(roles[:], lead) {
		for _, member := range roles {
			if member != "" {
				lead = member
				break
			}
		}
	}
	return classLineup{Slots: roles, Leader: lead}
}

func (next classLineup) changesParty(current [3]string) bool {
	for _, id := range current {
		if !slices.Contains(next.Slots[:], id) {
			return true
		}
	}
	for _, id := range next.Slots {
		if !slices.Contains(current[:], id) {
			return true
		}
	}
	return false
}

func (f *fieldSession) classPreviews(h fieldHero) map[string]classLineup {
	var plans map[string]classLineup
	var worn []fieldItem
	for _, g := range f.Equipment {
		if g.OwnerID == h.ID {
			worn = append(worn, g)
		}
	}
	if len(worn) == 0 && (!h.Active || len(f.Unlocked) <= 1) {
		return nil
	}
	for _, c := range h.Classes {
		if c.ID == h.ClassID {
			continue
		}
		next := classLineup{Leader: f.Lineup[f.Leader]}
		if h.Active {
			next = f.classLineup(h.ID, f.roleOrder(c.Role))
		} else {
			for _, member := range f.Lineup[:f.Progress.Size] {
				next.Slots[f.roleOrder(f.hero(member).Role)] = member
			}
		}
		target := f.specialize(h, c.ID)
		var names []string
		for _, g := range worn {
			if f.proficiency(target, g) != "" {
				names = append(names, f.fitted(g).Name)
			}
		}
		if len(names) > 0 {
			next.Stow = &classStow{Names: names, Overflow: max(0, len(names)-f.freeSpaces(companyBag))}
		}
		if next.Stow != nil || h.Active && next.changesParty(f.Lineup) {
			if plans == nil {
				plans = make(map[string]classLineup)
			}
			plans[c.ID] = next
		}
	}
	return plans
}

func (f *fieldSession) joinAsClass(args string) {
	id, path, ok := strings.Cut(args, ":")
	if !ok || path == "" || !f.canSwap() || !f.unlocked(id) || f.Progress.Size >= 3 || slices.Contains(f.Lineup[:f.Progress.Size], id) {
		return
	}
	h := f.hero(id)
	if h.ID == "" || f.roleIndex(f.roleOrder(h.Role)) < 0 || f.vacancyClass(h).ID != path {
		return
	}
	f.changeClass(args)
	if f.hero(id).ClassID != path {
		return
	}
	f.addCompanion(id)
	f.Progress.Message += " joined the party."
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
	active := slices.Contains(f.Lineup[:f.Progress.Size], id)
	if active {
		if slices.Contains(f.Progress.HP[:f.Progress.Size], 0) {
			f.Progress.Message = "Help up or rest before changing the party’s classes."
			return
		}
		for i := range f.Progress.Size {
			f.benchHero(i)
		}
	}
	if f.ClassChoices == nil {
		f.ClassChoices = map[string]string{}
	}
	automatic := f.allAutomatic()
	f.switchCareerOrders(h, path)
	f.ClassChoices[id] = path
	h = f.hero(id)
	f.Progress.Message = h.Name + " • " + h.Title
	f.dirty = true
	if !active {
		f.stowArmor()
		return
	}
	anchor := f.anchor()
	next := f.classLineup(id, f.roleOrder(h.Role))
	f.Lineup = [3]string{}
	f.Progress.Size = 0
	f.Leader = 0
	for _, member := range next.Slots {
		if member == "" {
			continue
		}
		i := f.Progress.Size
		f.Lineup[i] = member
		if member == next.Leader {
			f.Leader = i
		}
		f.Progress.Size++
	}
	_ = f.loadRoster(&f.fieldRoster, f.Progress.Size)
	f.stowArmor()
	f.resetActions()
	f.Progress.HP = [3]int{}
	for i := range f.Progress.Size {
		if automatic {
			f.defaultAuto(i)
		}
		f.Members[i] = anchor
		f.joinHero(i)
	}
}

// Pair creation cards with the same basic move selected by the live action bar.
// Clone the class slice so lessons do not inflate every simulation response.
func (f *fieldSession) lessons(cards []classCard, passive fieldPassive) []classCard {
	out := slices.Clone(cards)
	g := *f.game
	g.Company = slices.Clone(g.Company)
	for i, c := range out {
		for _, s := range f.rules.Skills {
			if s.Owner != f.roleOrder(c.Role) {
				continue
			}
			if basic, ok := f.openingSkill(s.ID, c.Trait); ok {
				g.Company[0].Class = c.statClass
				member := g.memberWithArmor(state{Size: 1}, 0, f.rules.StarterDefense[c.StarterArmor])
				power, armor, _ := f.startingBonuses(c.Trait, passive)
				rank := f.rules.Apprentice[c.ID]
				melee := f.rules.Mastery.Trees.Classes[c.Trait].Melee
				reach := basicReach(s.Owner, melee, false)
				skillRange := s.Range
				if s.ID == "spark" && melee {
					skillRange = reach
				}
				out[i].Lesson = &firstLesson{
					SignatureDescription: f.signatureDescription(c.ID, c.Trait, c.Description, s.Description, -1),
					SignatureCost:        s.Cost, SignatureCooldown: s.Cooldown,
					Weapon: f.regalia(fieldHero{ClassID: c.ID, StarterProp: c.StarterProp}).Main,
					MaxHP:  member.MaxHP, Power: member.WeaponPower + power, Armor: member.ArmorAbsorb + armor,
					Reach: reach, SkillRange: skillRange,
					Duration: basic.Duration, SignatureDuration: s.Duration,
					Name: basic.Name, Description: basic.Description, Level: f.rules.SignatureLevel, Party: enemyID,
					Cost: basic.Cost, Cooldown: basic.Cooldown,
					RankName: rank.Name, RankDescription: rank.Description, RankLevel: f.rules.ApprenticeLevel,
				}
				break
			}
		}
	}
	return out
}

func (f *fieldSession) freezeDuration(i int, elite bool) float64 {
	rule := f.rules.Traits["frost"]
	duration := rule.Seconds + f.talent(i, "freeze")
	if d := f.stance(i, "spark"); d != nil && d.Class == "frost" {
		duration += d.Seconds
	}
	if elite {
		duration *= rule.EliteScale
	}
	return duration
}

func (f *fieldSession) graniteDuration(i int) float64 {
	return f.rules.Traits["ward"].Seconds + f.talent(i, "brace")
}

func (f *fieldSession) signatureDescription(id, trait, description, fallback string, i int) string {
	if id != trait {
		return description
	}
	if mod, ok := f.rules.Traits[trait]; ok {
		switch trait {
		case "barrier":
			return strings.ReplaceAll(mod.Description, "#", fmt.Sprintf("%.3g", f.veilDuration(i)))
		case "leech":
			if rate := f.talent(i, "siphon"); rate > 0 {
				return mod.Description + " " + strings.ReplaceAll(mod.Bonus, "#", fmt.Sprintf("%.4g", rate*100))
			}
		case "frost":
			return strings.NewReplacer("#", fmt.Sprintf("%.3g", f.freezeDuration(i, false)), "@", fmt.Sprintf("%.3g", f.freezeDuration(i, true))).Replace(mod.Description)
		case "ward":
			return strings.ReplaceAll(mod.Description, "#", fmt.Sprintf("%.3g", f.graniteDuration(i)))
		}
		return mod.Description
	}
	return fallback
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

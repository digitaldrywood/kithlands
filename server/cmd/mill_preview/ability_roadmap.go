package main

import (
	"cmp"
	"fmt"
	"slices"
)

type abilityMilestone struct {
	Kind        string  `json:"kind"`
	Name        string  `json:"name"`
	Detail      string  `json:"detail"`
	Learned     bool    `json:"learned"`
	Next        bool    `json:"next,omitempty"`
	Level       int     `json:"level,omitempty"`
	Party       int     `json:"party,omitempty"`
	XP          int     `json:"xp,omitempty"`
	ID          string  `json:"id,omitempty"`
	Icon        string  `json:"icon,omitempty"`
	Cost        int     `json:"cost,omitempty"`
	Cooldown    float64 `json:"cooldown,omitempty"`
	Duration    float64 `json:"duration,omitempty"`
	Range       float64 `json:"range,omitempty"`
	Requirement string  `json:"requirement,omitempty"`
	Replaces    string  `json:"replaces,omitempty"`
}

func (f *fieldSession) skillMilestone(s fieldSkill, kind string) abilityMilestone {
	return abilityMilestone{
		Kind: kind, Name: s.Name, Detail: s.Description, Level: s.Unlock, Party: s.MinParty,
		ID: s.ID, Icon: s.Icon, Cost: s.Cost, Cooldown: s.Cooldown, Duration: s.Duration, Range: s.Range,
		Learned: f.activeLevel() >= s.Unlock && f.Progress.Size >= s.MinParty,
	}
}

func (f *fieldSession) abilityRoadmap(id string) []abilityMilestone {
	i := slices.Index(f.Lineup[:f.Progress.Size], id)
	if i < 0 || id == "" {
		return nil
	}
	h := f.hero(id)
	role := f.roleOrder(h.Role)
	rows := make([]abilityMilestone, 0, 28)
	for _, s := range f.rules.Skills {
		if s.Owner == role {
			if _, ok := f.openingSkill(s.ID, h.Trait); ok {
				rows = append(rows, f.primaryMilestones(s, h, i)...)
				continue
			}
		}
		switch s.ID {
		case "potion", "retreat":
			rows = append(rows, f.skillMilestone(f.ability(s), "utility"))
			continue
		case "guard", "interrupt":
		default:
			if s.Owner != role {
				continue
			}
		}
		s.Owner = i
		row := f.skillMilestone(f.trainedSkill(s), "ability")
		if role != tank && s.ID == "guard" {
			row.Requirement = "Solo starter story only"
			row.Learned = row.Learned && f.Home != nil
		}
		if role != tank && s.ID == "interrupt" {
			row.Requirement = "Solo only"
			row.Learned = row.Learned && f.Progress.Size == 1
		}
		rows = append(rows, row)
	}
	if role == healer {
		r := f.rules.Rally
		rows = append(rows, abilityMilestone{
			Kind: "ability", Name: "Rally", Level: r.Level, Cost: int(r.Mana), Range: r.Reach, Cooldown: r.Cooldown, Duration: r.Seconds,
			Detail:      "Stand still and revive a fallen ally in combat with a quarter of their health.",
			Requirement: "Control this healer", Learned: f.heroLevel(id) >= r.Level,
		})
	}
	move := f.maneuver(i, h, false)
	art := f.skillMilestone(move.fieldSkill, "ability")
	art.Learned, art.Requirement = f.heroLevel(id) >= maneuverLevel, "Control this hero in combat"
	master := art
	mastered := f.maneuver(i, h, true)
	master.Level, master.Name, master.Detail = maneuverMastery, mastered.Name, mastered.Description
	master.Learned, master.Replaces = f.heroLevel(id) >= maneuverMastery, move.Name
	rows = append(rows, art, master)
	lineage := f.skillMilestone(f.rules.Ancestry[id].fieldSkill, "racial")
	lineage.Requirement = "Control this hero"
	rows = append(rows, lineage, abilityMilestone{
		Kind: "passive", Name: h.Passive.Name, Detail: h.Passive.Description, Level: 1, Learned: true,
	})
	for _, link := range f.rules.Duets {
		rows = f.addLinkMilestone(rows, link, role, 2)
	}
	for _, link := range f.rules.Links {
		rows = f.addLinkMilestone(rows, link, role, enemyID)
	}
	slices.SortStableFunc(rows, func(a, b abilityMilestone) int { return cmp.Compare(a.Level, b.Level) })
	f.markNextMilestone(rows, i)
	return f.addTrainingMilestones(rows, h)
}

func (f *fieldSession) markNextMilestone(rows []abilityMilestone, owner int) {
	fallback := -1
	for i, row := range rows {
		if row.Learned {
			continue
		}
		if row.Party > f.Progress.Size {
			if fallback < 0 {
				fallback = i
			}
			continue
		}
		if row.Kind == "duet" {
			if d := f.duet(); d == nil || d.Name != row.Name {
				continue
			}
		}
		if row.ID == "guard" || row.ID == "interrupt" {
			if f.ability(f.tacticSkill(row.ID)).Owner != owner {
				continue
			}
		}
		rows[i].Next = true
		return
	}
	if fallback >= 0 {
		rows[fallback].Next = true
	}
}

func (f *fieldSession) primaryMilestones(skill fieldSkill, h fieldHero, i int) []abilityMilestone {
	skill.Owner = i
	basic := f.skillMilestone(f.trainedValues(f.rankAbility(skill, h, i, skill.Unlock, false)), "basic")
	rank := f.skillMilestone(f.trainedValues(f.rankAbility(skill, h, i, f.rules.ApprenticeLevel, false)), "apprentice")
	rank.Level, rank.Replaces = f.rules.ApprenticeLevel, basic.Name
	rank.Learned = f.activeLevel() >= rank.Level
	full := f.trainedSkill(f.rankAbility(skill, h, i, f.rules.SignatureLevel, true))
	signature := f.skillMilestone(full, "signature")
	signature.Level, signature.Party = full.UpgradeLevel, full.UpgradeParty
	signature.Learned, signature.Replaces = f.signatures(), rank.Name
	book := f.rules.Rhythms
	rhythm := book.Paths[h.ClassID]
	return []abilityMilestone{basic, rank, signature, {
		Kind: "rhythm", Name: rhythm.Name, Detail: rhythm.description(book.Window), Icon: signature.Icon,
		Level: book.Level, Party: signature.Party, Learned: signature.Learned && f.heroLevel(h.ID) >= book.Level,
		Requirement: "After " + signature.Name,
	}}
}

func (f *fieldSession) addLinkMilestone(rows []abilityMilestone, link partyLink, role, size int) []abilityMilestone {
	start, end := f.tacticSkill(link.Start), f.tacticSkill(link.Finish)
	if start.Owner != role && end.Owner != role {
		return rows
	}
	row := abilityMilestone{
		Kind: "link", Name: link.Name, Party: size, Level: link.Level, Learned: f.signatures() && f.level() >= link.Level,
		Requirement: f.heroes[start.Owner].Role + " + " + f.heroes[end.Owner].Role,
	}
	if size == 2 {
		row.Kind = "duet"
		d := f.duet()
		row.Learned = d != nil && d.Name == link.Name && f.level() >= link.Level
	}
	name := func(s fieldSkill) string {
		index := f.roleIndex(s.Owner)
		if index < 0 {
			if _, ok := f.rules.BasicSkills[s.ID]; !ok {
				return s.Name
			}
			return "the " + f.heroes[s.Owner].Role + " hero’s primary skill"
		}
		return f.rankAbility(s, f.hero(f.Lineup[index]), index, link.Level, size == enemyID).Name
	}
	row.Detail = fmt.Sprintf("Use %s then %s within %gs to %s.", name(start), name(end), link.Window, link.Detail)
	return append(rows, row)
}

func (f *fieldSession) addTrainingMilestones(rows []abilityMilestone, h fieldHero) []abilityMilestone {
	book := f.careerBook(h.ID)
	track := f.Masteries[h.ID]
	mask := track.Builds[book.Classes[h.Trait].Slot]
	start := len(rows)
	for i, xp := range book.Steps {
		rows = append(rows, abilityMilestone{
			Kind: "talent", Name: fmt.Sprintf("Talent point %d", i+1), XP: xp, Learned: track.Training >= xp,
			Detail: "Spend one point at camp. Follow the arrows to unlock talents. Learned bonuses apply automatically.",
		})
	}
	paths := book.Techniques.Paths[h.ClassID]
	for i, xp := range book.Techniques.Steps {
		row := abilityMilestone{
			Kind: "technique", Name: fmt.Sprintf("Technique rank %d", i+1), XP: xp,
			Requirement: fmt.Sprintf("Spend %d points and choose one at camp", techniquePoints),
			Detail:      fmt.Sprintf("%s · %s\n%s · %s", paths[0].Name, paths[0].detail(i+1), paths[1].Name, paths[1].detail(i+1)),
		}
		if side := int(mask & techniqueMask >> 6); side > 0 && side <= len(paths) {
			k := paths[side-1]
			row.Name = fmt.Sprintf("%s · Rank %d", k.Name, i+1)
			row.Detail = k.detail(i + 1)
			row.Learned = track.Training >= xp
			row.Requirement = "Active with a full party"
		}
		rows = append(rows, row)
	}
	slices.SortStableFunc(rows[start:], func(a, b abilityMilestone) int { return cmp.Compare(a.XP, b.XP) })
	current := f.lesson(h.ID)
	for _, lesson := range book.Lessons[h.ClassID] {
		rows = append(rows, abilityMilestone{
			Kind: "lesson", Name: lesson.Name, Detail: lesson.Detail, Learned: lesson == current,
			Requirement: "Solve the council and choose one with " + f.story(h.ID).Resident,
		})
	}
	return rows
}

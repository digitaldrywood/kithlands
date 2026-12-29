package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
)

// Every request is independent. The client can only omit a matching section
// from its own response, never change the authoritative frame.
const (
	sectionHeader      = "X-Field-Sections"
	tagLength          = 16
	lootCacheThreshold = 8
)

type fieldSections struct {
	fieldFrame
	Inventory json.RawMessage `json:"inventory,omitempty"`
	Recipes   json.RawMessage `json:"recipes,omitempty"`
	Roster    json.RawMessage `json:"roster,omitempty"`
	Tags      []string        `json:"section_tags"`
}

type fieldLootSections struct {
	fieldSections
	Loot json.RawMessage `json:"loot,omitempty"`
}

type journalSections struct {
	fieldLootSections
	Quests      json.RawMessage `json:"quests,omitempty"`
	Professions json.RawMessage `json:"professions,omitempty"`
	Contracts   json.RawMessage `json:"contracts,omitempty"`
}

type patrolSections struct {
	journalSections
	Enemies   []fieldEnemy `json:"enemies,omitempty"`
	Positions []float64    `json:"enemy_positions"`
}

type combatRoster struct {
	journalSections
	Slots []int `json:"enemy_slots"`
}

type combatSections struct {
	patrolSections
	Updates []fieldEnemy `json:"enemy_updates"`
}

func parseSectionTags(version, validators string) [8]string {
	var tags [8]string
	if validators == "" || len(validators) > len(tags)*(1+2*tagLength)-1 {
		return tags
	}
	parts := strings.Split(validators, "/")
	switch version {
	case "4", "5":
		if len(parts) != 7 && len(parts) != 8 {
			return tags
		}
	case "3":
		if len(parts) != 7 {
			return tags
		}
	default:
		if len(parts) != 3 && (version != "2" || len(parts) != 4) {
			return tags
		}
	}
	for _, tag := range parts {
		if len(tag) != 2*tagLength {
			return tags
		}
		if _, err := hex.DecodeString(tag); err != nil {
			return tags
		}
	}
	copy(tags[:], parts)
	return tags
}

func encodeSections(f fieldFrame, version, validators string) (any, error) {
	var packet journalSections
	packet.fieldFrame = f
	var previous [8]string
	if len(f.World) == 0 {
		previous = parseSectionTags(version, validators)
	}
	count := 3
	if version == "3" || version == "4" || version == "5" {
		count = 7
	} else if version == "2" && len(f.Loot) >= lootCacheThreshold {
		count++
	}
	payload := [...]any{f.Inventory, f.Recipes, f.Roster, f.Loot, f.Quests, f.Professions, f.Contracts}
	output := [...]*json.RawMessage{&packet.Inventory, &packet.Recipes, &packet.Roster, &packet.Loot, &packet.Quests, &packet.Professions, &packet.Contracts}
	packet.Tags = make([]string, count)
	for i, rows := range payload[:count] {
		data, err := json.Marshal(rows)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		packet.Tags[i] = hex.EncodeToString(sum[:tagLength])
		if packet.Tags[i] != previous[i] {
			*output[i] = data
		}
	}
	if count == 3 {
		return packet.fieldSections, nil
	}
	if count == 4 {
		return packet.fieldLootSections, nil
	}
	positions := version == "5" || version == "4" && !f.Combat
	if !positions || len(f.Enemies) == 0 {
		return packet, nil
	}
	stationary := slices.Clone(f.Enemies)
	slots := make([]int, 0)
	for i := range stationary {
		enemy := &stationary[i]
		if f.Combat && enemy.Status != "" && enemy.Status != "Patrol" {
			slots = append(slots, i)
			*enemy = fieldEnemy{ID: enemy.ID}
		} else {
			enemy.point = point{}
		}
	}
	var signature any = stationary
	if f.Combat {
		signature = struct {
			Enemies []fieldEnemy
			Slots   []int
		}{stationary, slots}
	}
	data, err := json.Marshal(signature)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	tag := hex.EncodeToString(sum[:tagLength])
	packet.Tags = append(packet.Tags, tag)
	if tag != previous[count] {
		if f.Combat {
			return combatRoster{packet, slots}, nil
		}
		return packet, nil
	}
	moving := patrolSections{journalSections: packet, Positions: make([]float64, 0, 2*len(f.Enemies))}
	for _, enemy := range f.Enemies {
		moving.Positions = append(moving.Positions, enemy.X, enemy.Z)
	}
	if f.Combat {
		updates := make([]fieldEnemy, len(slots))
		for i, slot := range slots {
			updates[i] = f.Enemies[slot]
		}
		return combatSections{moving, updates}, nil
	}
	return moving, nil
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

func parseSectionTags(version, validators string) [7]string {
	var tags [7]string
	if validators == "" || len(validators) > len(tags)*(1+2*tagLength)-1 {
		return tags
	}
	parts := strings.Split(validators, "/")
	if (version == "3" && len(parts) != len(tags)) || (version != "3" && len(parts) != 3 && (version != "2" || len(parts) != 4)) {
		return tags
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
	var previous [7]string
	if len(f.World) == 0 {
		previous = parseSectionTags(version, validators)
	}
	count := 3
	if version == "3" {
		count = len(previous)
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
	return packet, nil
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// Three large tables change infrequently during a fight. Hash their actual
// wire representation, including every dynamic cost, cooldown and unlock.
// Every request is independent. The client can only omit a matching section
// from its own response, never change the authoritative frame.
const (
	sectionHeader = "X-Field-Sections"
	tagLength     = 16
)

type fieldSections struct {
	fieldFrame
	Inventory json.RawMessage `json:"inventory,omitempty"`
	Recipes   json.RawMessage `json:"recipes,omitempty"`
	Roster    json.RawMessage `json:"roster,omitempty"`
	Tags      [3]string       `json:"section_tags"`
}

func parseSectionTags(header string) [3]string {
	var tags [3]string
	if !strings.HasPrefix(header, "1/") || len(header) != 1+len(tags)*(1+2*tagLength) {
		return tags
	}
	parts := strings.Split(header[2:], "/")
	if len(parts) != len(tags) {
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

func encodeSections(f fieldFrame, header string) (fieldSections, error) {
	packet := fieldSections{fieldFrame: f}
	var previous [3]string
	if len(f.World) == 0 {
		previous = parseSectionTags(header)
	}
	payload := [...]any{f.Inventory, f.Recipes, f.Roster}
	output := [...]*json.RawMessage{&packet.Inventory, &packet.Recipes, &packet.Roster}
	for i, rows := range payload {
		data, err := json.Marshal(rows)
		if err != nil {
			return fieldSections{}, err
		}
		sum := sha256.Sum256(data)
		packet.Tags[i] = hex.EncodeToString(sum[:tagLength])
		if packet.Tags[i] != previous[i] {
			*output[i] = data
		}
	}
	return packet, nil
}

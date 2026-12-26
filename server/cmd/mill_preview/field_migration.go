package main

import (
	"encoding/json"
	"fmt"
)

// The first quarry builds used a boolean for an active hunt. Those encounters
// ran at the authored minimum level even for a veteran party. Freeze them at
// that difficulty rather than rerolling a pending fight on load.
func (f *fieldSession) decodeExpedition(data []byte, s *expedition) error {
	record := struct {
		*expedition
		OpeningRolls *int                       `json:"opening_rolls"`
		Active       map[string]json.RawMessage `json:"hunting"`
	}{expedition: s}
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	limit := min(s.Serial, len(f.economy.Drops.Opening))
	s.OpeningRolls = limit
	if record.OpeningRolls != nil {
		s.OpeningRolls = *record.OpeningRolls
	}
	if s.OpeningRolls < 0 || s.OpeningRolls > limit {
		return fmt.Errorf("invalid opening gear count %d", s.OpeningRolls)
	}
	if len(record.Active) == 0 {
		return nil
	}
	s.Hunting = make(map[string]int, len(record.Active))
	for id, raw := range record.Active {
		spec := f.economy.Hunts.bySite[id]
		if spec == nil {
			return fmt.Errorf("unknown quarry %q", id)
		}
		switch string(raw) {
		case "false":
			continue
		case "true":
			s.Hunting[id] = spec.baseLevel
		default:
			var level int
			if err := json.Unmarshal(raw, &level); err != nil {
				return err
			}
			s.Hunting[id] = level
		}
	}
	return nil
}

func (f *fieldSession) migrateHunts(s *expedition) {
	for id, level := range s.Hunting {
		target := f.economy.Hunts.bySite[id]
		if target.baseLevel == level {
			continue
		}
		s.Hunting[id] = target.baseLevel
		for i := range s.Foes {
			e := &s.Foes[i]
			if e.ID == id && !s.Contract.owns(id) && e.HP > 0 && e.MaxHP > 0 {
				e.HP = max(1, (min(e.HP, e.MaxHP)*target.Health+e.MaxHP/2)/e.MaxHP)
			}
		}
	}
}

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
		Active map[string]json.RawMessage `json:"hunting"`
	}{expedition: s}
	if err := json.Unmarshal(data, &record); err != nil {
		return err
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

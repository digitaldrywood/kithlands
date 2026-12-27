package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The enrollment belongs to the hero, not a career, role or party position.
// Guild projects, discoveries and inventory remain company property.
type heroStudy struct {
	Primaries []string       `json:"primaries"`
	Practice  map[string]int `json:"practice"`
}

type tradeSchool struct {
	Limit       int
	Primary     map[string][]string
	Common      []string
	Independent map[string]string
}

type enrollment struct {
	Primary  bool     `json:"primary"`
	Common   bool     `json:"common"`
	Learned  bool     `json:"learned"`
	Supports []string `json:"supports"`
	Reason   string   `json:"reason"`
	Editable bool     `json:"editable"`
	Loses    []string `json:"loses,omitempty"`
	Keeps    []string `json:"keeps,omitempty"`
}

func (s tradeSchool) validate(e *economyRules) error {
	if s.Limit != 2 || len(s.Primary)+len(s.Common) != len(e.Professions)+len(s.Independent) {
		return fmt.Errorf("invalid profession school")
	}
	for name, tip := range s.Independent {
		if name == "" || tip == "" || e.Icons[name] == "" || !slices.Contains(s.Common, name) || slices.Contains(e.Professions, name) {
			return fmt.Errorf("invalid independent skill %q", name)
		}
	}
	for _, name := range e.Professions {
		supports, primary := s.Primary[name]
		if primary == slices.Contains(s.Common, name) {
			return fmt.Errorf("ambiguous or missing profession %q", name)
		}
		for i, skill := range supports {
			if _, selectable := s.Primary[skill]; !selectable || name == skill || e.Specialties[skill].Rare == "" || len(s.Primary[skill]) > 0 || slices.Contains(supports[:i], skill) {
				return fmt.Errorf("invalid gathering skill %q for %q", skill, name)
			}
		}
	}
	return nil
}

// Existing playable saves retain their rank in every trade even after
// changing professions. New companions start with their own blank records.
func (f *fieldSession) openSchool() {
	f.Studies = map[string]heroStudy{}
	for _, h := range f.heroes {
		if f.unlocked(h.ID) || slices.Contains(f.Lineup[:f.Progress.Size], h.ID) {
			f.Studies[h.ID] = heroStudy{Practice: maps.Clone(f.Trades)}
		}
	}
}

func (f *fieldSession) knownTrade(name string) bool {
	return slices.Contains(f.economy.Professions, name) || f.school.Independent[name] != ""
}

func (f *fieldSession) checkSchool(s *expedition) error {
	for id, record := range s.Studies {
		if f.hero(id).ID == "" || len(record.Primaries) > f.school.Limit {
			return fmt.Errorf("invalid profession enrollment for %s", id)
		}
		for i, name := range record.Primaries {
			if _, ok := f.school.Primary[name]; !ok || slices.Contains(record.Primaries[:i], name) {
				return fmt.Errorf("invalid primary profession %q", name)
			}
		}
		for name, xp := range record.Practice {
			if xp < 0 || !f.knownTrade(name) {
				return fmt.Errorf("invalid practice in %q", name)
			}
		}
	}
	return nil
}

func (f *fieldSession) primaries(id string) []string {
	return append([]string{}, f.Studies[id].Primaries...)
}

func (f *fieldSession) hasProfession(name string) bool {
	// The original non-creation demo keeps its shared ledger until enrollment.
	if f.Studies == nil {
		return f.knownTrade(name)
	}
	return f.school.grants(f.Studies[f.Lineup[f.Leader]].Primaries, name, "")
}

func (s tradeSchool) grants(choices []string, name, except string) bool {
	if slices.Contains(s.Common, name) {
		return true
	}
	for _, chosen := range choices {
		if chosen != except && (name == chosen || slices.Contains(s.Primary[chosen], name)) {
			return true
		}
	}
	return false
}

func (f *fieldSession) tradeXP(name string) int {
	if f.Studies == nil {
		return f.Trades[name]
	}
	return f.Studies[f.Lineup[f.Leader]].Practice[name]
}

func (f *fieldSession) gainTrade(name string, xp int) {
	// Keep legacy company totals and any earned quest instruction. A hero
	// can put those lessons to use only while that profession is selected.
	f.Trades[name] += xp
	if f.Studies != nil {
		id := f.Lineup[f.Leader]
		record := f.Studies[id]
		if record.Practice == nil {
			record.Practice = map[string]int{}
		}
		record.Practice[name] += xp
		f.Studies[id] = record
	}
}

func (f *fieldSession) enrollment(name string, combat, atRest bool) enrollment {
	supports, primary := f.school.Primary[name]
	card := enrollment{Primary: primary, Common: !primary, Learned: f.hasProfession(name), Supports: append([]string{}, supports...)}
	choices := f.Studies[f.Lineup[f.Leader]].Primaries
	switch {
	case !primary:
		card.Reason = "Common · Improve by doing. No primary slot needed."
	case combat:
		card.Reason = "Leave combat to change professions."
	case slices.Contains(choices, name):
		card.Editable = atRest
		if atRest {
			for _, skill := range append([]string{name}, supports...) {
				if f.school.grants(choices, skill, name) {
					card.Keeps = append(card.Keeps, skill)
				} else {
					card.Loses = append(card.Loses, skill)
				}
			}
		}
		card.Reason = "Release at a rest stop. Earned ranks are kept."
	case card.Learned && f.Studies != nil:
		for _, parent := range choices {
			if slices.Contains(f.school.Primary[parent], name) {
				card.Reason = "Included with " + parent + " · No extra slot."
				break
			}
		}
	case len(choices) >= f.school.Limit:
		card.Reason = "Both slots full. Release a primary at a rest stop."
	default:
		card.Editable = true
		card.Reason = "Learn as a primary."
		if len(supports) > 0 {
			card.Reason += " Includes " + strings.Join(supports, " and ") + "."
		}
	}
	return card
}

func (f *fieldSession) schoolAction(arg string) {
	op, name, found := strings.Cut(arg, ":")
	if op == "forget" {
		trade, hero, bound := strings.Cut(name, ":")
		if bound && hero != f.Lineup[f.Leader] {
			f.Progress.Message = "The party leader changed. Review the profession again."
			return
		}
		name = trade
	}
	if _, ok := f.school.Primary[name]; !ok || !found || (op != "learn" && op != "forget") {
		f.Progress.Message = "Choose a primary profession."
		return
	}
	id := f.Lineup[f.Leader]
	card := f.enrollment(name, false, f.restArea() != "")
	had := slices.Contains(f.Studies[id].Primaries, name)
	if !card.Editable || had != (op == "forget") {
		f.Progress.Message = card.Reason
		return
	}
	if f.Studies == nil {
		f.openSchool()
	}
	record := f.Studies[id]
	if had {
		i := slices.Index(record.Primaries, name)
		record.Primaries = slices.Delete(record.Primaries, i, i+1)
		f.Progress.Message = name + " released · Ranks saved."
	} else {
		record.Primaries = append(record.Primaries, name)
		f.Progress.Message = f.hero(id).Name + " learned " + name + "."
	}
	f.Studies[id] = record
	f.dirty = true
}

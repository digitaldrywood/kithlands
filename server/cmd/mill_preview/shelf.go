package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

// The original save remains slot one. Numbered siblings are independent
// companies, including their world clock, economy and story state.
const maxCompanies = 9

type shelf struct {
	game      *game
	dir, base string
	sessions  [maxCompanies]*fieldSession
}
type saveCard struct {
	Appearance  string `json:"appearance,omitempty"`
	Headwear    string `json:"headwear,omitempty"`
	Slot        int    `json:"slot"`
	Name        string `json:"name,omitempty"`
	Hero        string `json:"hero,omitempty"`
	Career      string `json:"career,omitempty"`
	Level       int    `json:"level,omitempty"`
	Unavailable bool   `json:"unavailable,omitempty"`
}

func newShelf(g *game, dir, base string, first *fieldSession) *shelf {
	s := &shelf{game: g, dir: dir, base: base}
	s.sessions[0] = first
	return s
}
func (s *shelf) slot(raw string) (int, bool) {
	if raw == "" {
		return 0, true
	}
	n, err := strconv.Atoi(raw)
	return n - 1, err == nil && n >= 1 && n <= maxCompanies && (n == 1 || s.base != "" && s.game.chooseFounder)
}
func (s *shelf) path(i int) string {
	if i == 0 {
		return s.base
	}
	return fmt.Sprintf("%s.company-%02d.json", s.base, i+1)
}
func (s *shelf) open(i int) (*fieldSession, error) {
	if s.sessions[i] == nil {
		f, err := s.game.newField(s.dir, s.path(i))
		if err != nil {
			return nil, err
		}
		s.sessions[i] = f
	}
	return s.sessions[i], nil
}
func (s *shelf) list(w http.ResponseWriter, current *fieldSession, path string) {
	w.Header().Set("Cache-Control", "no-store")
	if !current.creating && path != "" {
		if err := current.save(path); err != nil {
			http.Error(w, "Could not save the current adventure.", http.StatusInternalServerError)
			return
		}
		current.saved = time.Now()
		current.dirty = false
	}
	var cards []saveCard
	for i, f := range s.sessions {
		if i > 0 && (s.base == "" || !s.game.chooseFounder) {
			break
		}
		card := saveCard{Slot: i + 1}
		if f == nil {
			if _, err := os.Stat(s.path(i)); !os.IsNotExist(err) {
				f, err = s.open(i)
				card.Unavailable = err != nil
			}
		}
		if f != nil && !f.creating {
			id := f.Founder
			if id == "" {
				id = f.Lineup[f.Leader]
			}
			h := f.hero(id)
			card.Hero = id
			card.Appearance = f.FounderLook
			card.Headwear = f.FounderHeadwear
			card.Name = h.Name
			card.Career = h.Title
			card.Level = f.level()
		}
		cards = append(cards, card)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cards)
}

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
	Chapter   string `json:"chapter,omitempty"`
	Objective string `json:"objective,omitempty"`
	Party     int    `json:"party,omitempty"`

	Minutes int `json:"minutes"`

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
			style := f.styleFor(id)
			card.Appearance, card.Headwear = style.Look, style.Hat
			card.Name = h.Name
			card.Career = h.Title
			card.Level = f.heroLevel(id)
			card.Minutes = int(f.Elapsed / 60)
			card.Party = f.Progress.Size
			card.Chapter, card.Objective = f.resumeNote()
		}
		cards = append(cards, card)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cards)
}

// duplicate writes a new independent snapshot. Even if an occupied or
// unreadable save was not loaded in this process, it must not be replaced.
func (s *shelf) duplicate(current *fieldSession, raw string) error {
	i, ok := s.slot(raw)
	if !ok || raw == "" || s.base == "" || current.creating || !s.game.chooseFounder ||
		(s.sessions[i] != nil && !s.sessions[i].creating) {
		return fmt.Errorf("cannot copy adventure")
	}
	dest := s.path(i)
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".company-*")
	if err != nil {
		return err
	}
	defer func() {
		if e := os.Remove(tmp.Name()); e != nil && !os.IsNotExist(e) {
			log.Printf("clean adventure copy: %v", e)
		}
	}()
	if err = errors.Join(json.NewEncoder(tmp).Encode(current.expedition), tmp.Close()); err != nil {
		return err
	}
	// Publish only complete files. Link fails if the destination already exists.
	if err = os.Link(tmp.Name(), dest); err != nil {
		return err
	}
	s.sessions[i] = nil
	return nil
}

// Derive the card at list time, so a copied or migrated company always
// describes its actual progress. Reading a shelf never advances the clock.
func (f *fieldSession) resumeNote() (string, string) {
	v := f.frame(false)
	for _, q := range v.Quests {
		if !q.Done && q.ID == v.Pinned && (v.Story.ID == "" || q.ID == f.guideOffer() || strings.HasPrefix(q.ID, "detour_")) {
			return q.resumeNote()
		}
	}
	if v.Story.ID != "" {
		return v.Story.Name, v.Story.Objective
	}
	for _, q := range v.Quests {
		if !q.Done && (q.Local || q.Ready) {
			return q.resumeNote()
		}
	}
	for _, q := range v.Quests {
		if !q.Done {
			return q.resumeNote()
		}
	}
	return v.Formation, v.Objective
}

func (q journalEntry) resumeNote() (string, string) {
	if q.Ready && q.Label != "" {
		return q.Name, q.Label
	}
	return q.Name, q.Objective
}

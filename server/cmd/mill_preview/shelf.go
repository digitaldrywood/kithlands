package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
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
	Location  string `json:"location,omitempty"`
	Recap     string `json:"recap,omitempty"`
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
			v := f.frame(false)
			card.Chapter, card.Objective = v.resumeNote()
			card.Location = f.resumeLocation(&v)
			card.Recap = shortRecap(f.resumeRecap(&v))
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
	return v.resumeNote()
}

func (f *fieldSession) resumeLocation(v *fieldFrame) string {
	var world struct {
		Areas []struct {
			fieldRect
			Name string
		}
	}
	if json.Unmarshal(f.raw, &world) == nil {
		for _, area := range world.Areas {
			if area.Name != "" && area.inside(f.anchor()) {
				return area.Name
			}
		}
	}
	if v.RestArea != "" {
		return v.RestArea
	}
	return f.almanac.Places[v.Sky.Place].Name
}

func shortRecap(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	words := []rune(strings.TrimSpace(line))
	if len(words) <= 100 {
		return string(words)
	}
	prefix := string(words[:99])
	if i := strings.LastIndexByte(prefix, ' '); i > 0 {
		prefix = prefix[:i]
	}
	return prefix + "…"
}

func (v *fieldFrame) resumeBooking() *contractCard {
	if v.CampContract == "" || v.ContractID != "" || v.Frontier.Active || v.Afterlife != nil || v.Pinned != "" && v.Pinned == v.Guidance {
		return nil
	}
	for i := range v.Contracts {
		job := &v.Contracts[i]
		if job.Booked && job.ID == v.CampContract {
			return job
		}
	}
	return nil
}

func (f *fieldSession) contractRecap(v *fieldFrame) string {
	c := f.Contract
	if c.Ready {
		return "Victory · Choose a relic to claim your reward and return to camp."
	}
	if next := v.Reinforcements; next != nil {
		return fmt.Sprintf("%s arrives in %.1f s when you resume.", next.Cast, math.Ceil(10*next.Remaining)/10)
	}
	if wave := v.Story.Wave; wave != nil {
		return fmt.Sprintf("Wave %d of %d · %d remaining", wave.Number, wave.Total, wave.Left)
	}
	if c.Wave > 0 {
		for _, enemy := range f.contractEnemies() {
			if enemy.HP > 0 && enemy.Chasing {
				return fmt.Sprintf("In combat · %s · %d/%d HP", enemy.Name, enemy.HP, enemy.MaxHP)
			}
		}
	}
	if c.Channel > 0 {
		return fmt.Sprintf("Work in progress · %.1f s left. Stay in place to finish.", math.Ceil(10*c.Channel)/10)
	}
	return v.Story.Description
}

func (f *fieldSession) resumeRecap(v *fieldFrame) string {
	if f.Afterlife != nil {
		switch f.Afterlife.Stage {
		case "fallen":
			return "Your party fell. Release at the graveyard or revive there with weakness."
		case "spirit":
			if v.Afterlife != nil && v.Afterlife.CanReclaim {
				return "You reached your body. Reclaim it here to avoid graveyard weakness."
			}
			return "As a spirit, follow the arrow to your body or revive at the graveyard with weakness."
		case "weak":
			return "Your party revived at the graveyard and is recovering from weakness."
		}
	}
	if job := v.resumeBooking(); job != nil {
		return fmt.Sprintf("Level %d contract accepted · Open Roster and choose Contracts to depart.", job.Level)
	}
	if v.Guidance == "@frontier" && v.Frontier.Active {
		return v.Frontier.Progress
	}
	if v.Guidance == "@work" {
		for _, task := range v.TownWork.Tasks {
			if task.Tracked && !task.Ready && task.Status != "" {
				return task.Status + " · " + v.TownWork.Need
			}
		}
		return v.TownWork.Route.Progress + " · " + v.TownWork.Need
	}
	if v.Guidance == "@story" {
		if f.Contract != nil {
			return f.contractRecap(v)
		}
		if guide := v.Fellow; guide != nil && guide.Active && guide.Cue != "" {
			return guide.Name + " · " + guide.Cue
		}
		if n := len(v.Story.Notes); n > 0 {
			return v.Story.Notes[n-1].Text
		}
		return v.Story.Description
	}
	for _, q := range v.Quests {
		if q.ID != v.Guidance || q.Done {
			continue
		}
		if q.Offer {
			offer := "Quest available"
			if q.Region != "" {
				offer += " in " + q.Region
			}
			if q.Level > 0 {
				offer += fmt.Sprintf(" · Level %d", q.Level)
			}
			return offer
		}
		if id := f.errandID(); id != "" && q.ID == detourID(id) {
			d := f.story(id)
			if stop := f.firstBasket(d); stop != nil {
				return stop.FirstBasket.Line
			}
			if v.Detour != nil && v.Detour.Cargo == id {
				return d.Detour.Carry
			}
		}
		if q.Ready && q.TurnIn != "" && q.Description != "" {
			return q.Description
		}
		if q.Progress != q.Objective {
			return q.Progress
		}
	}
	return ""
}

func (v *fieldFrame) resumeNote() (string, string) {
	if r := v.Afterlife; r != nil {
		switch r.Stage {
		case "fallen":
			return "Company fallen", "Release spirit"
		case "spirit":
			if r.CanReclaim {
				return "Spirit walk", "Reclaim body"
			}
			if r.Distance > 0 {
				return "Spirit walk", fmt.Sprintf("Walk to body · %.0f m", math.Ceil(r.Distance))
			}
			return "Spirit walk", "Walk to body"
		}
	}
	if job := v.resumeBooking(); job != nil {
		return job.Name, job.Objective
	}
	switch v.Guidance {
	case "@frontier":
		return v.Frontier.Name, v.Frontier.Objective
	case "@work":
		return v.TownWork.Route.Name, v.TownWork.Route.Objective
	case "@story":
		return v.Story.Name, v.Story.Objective
	}
	for _, q := range v.Quests {
		if q.ID == v.Guidance {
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

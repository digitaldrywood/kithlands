package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The initial world carries the reading material once. Answer keys and
// responses never leave the server until the company examines the evidence.
type roadsideBook struct {
	Title    string   `json:"title"`
	Trade    string   `json:"trade"`
	Emblem   string   `json:"emblem"`
	Lead     string   `json:"lead"`
	Question string   `json:"question"`
	Answers  []string `json:"answers"`
}

type clueReview struct {
	Stop     string   `json:"stop"`
	Question string   `json:"question"`
	Answers  []string `json:"answers"`
}

type wayside struct {
	Review struct {
		clueReview
		Correct int
	}
	roadsideBook
	Notes        map[string]string
	Hint, Finish string
	Correct      int
	stops        []trailStop
}
type trailStop struct {
	point
	Name string `json:"name"`
	Note string `json:"note"`
}

type trailCard struct {
	roadsideBook
	ID     string      `json:"id"`
	Region string      `json:"region"`
	Stops  []trailStop `json:"stops"`
}

type trailStatus struct {
	Review *clueReview `json:"review,omitempty"`
	Seen   int         `json:"seen"`
	Reply  string      `json:"reply,omitempty"`
	Solved bool        `json:"solved,omitempty"`
}

func readWaysides(dir string) (map[string]*wayside, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "field_waysides.json"))
	if err != nil {
		return nil, err
	}
	var plans map[string]*wayside
	if err = json.Unmarshal(raw, &plans); err != nil {
		return nil, err
	}
	return plans, nil
}

// Called after crosscuts validate all coordinates and landing indices.
func (w *wayside) arrange(d storyDef, center point, cuts []crosscut) (trailCard, error) {
	if w == nil || w.Title == "" || w.Trade == "" || w.Emblem == "" || w.Lead == "" || w.Question == "" ||
		len(w.Answers) != 2 || w.Answers[0] == "" || w.Answers[1] == "" || w.Answers[0] == w.Answers[1] ||
		w.Correct < 1 || w.Correct > 2 || w.Hint == "" || w.Finish == "" || len(w.Notes) != len(cuts) {
		return trailCard{}, fmt.Errorf("invalid wayside story for %s", d.ID)
	}
	r := w.Review
	if w.Notes[r.Stop] == "" || r.Question == "" || len(r.Answers) != 2 || r.Answers[0] == "" || r.Answers[1] == "" || r.Answers[0] == r.Answers[1] || r.Correct < 1 || r.Correct > 2 {
		return trailCard{}, fmt.Errorf("invalid clue review for %s", d.ID)
	}
	for _, cut := range cuts {
		if w.Notes[cut.Name] == "" {
			return trailCard{}, fmt.Errorf("missing evidence at %s", cut.Name)
		}
		pos := cut.Via[cut.Landing]
		w.stops = append(w.stops, trailStop{center.add(point{float64(pos[0]), float64(pos[1])}), cut.Name, w.Notes[cut.Name]})
	}
	return trailCard{w.roadsideBook, d.ID, d.Name, w.stops}, nil
}

func (f *fieldSession) checkWaysides() error {
	used := map[string]bool{}
	for _, d := range f.storyDefs {
		trade := d.Wayside.Trade
		if used[trade] || !slices.Contains(f.economy.Professions, trade) {
			return fmt.Errorf("invalid wayside manual for %s", d.ID)
		}
		used[trade] = true
	}
	return nil
}

func (f *fieldSession) waysideClue() (string, int, trailStop) {
	id := f.homelandID()
	if id == "" || f.Progress.HP[f.Leader] <= 0 || f.gathering != "" {
		return "", 0, trailStop{}
	}
	w := f.story(id).Wayside
	if w == nil {
		return "", 0, trailStop{}
	}
	seen := f.Marks["trail:"+id]
	for i, stop := range w.stops {
		if seen&(1<<i) != 0 || f.anchor().dist(stop.point) > 1.9 {
			continue
		}
		for _, e := range f.Foes {
			if e.Chasing {
				return "", 0, trailStop{}
			}
		}
		return "examine:" + id + ":" + strconv.Itoa(i), 1 << i, stop
	}
	return "", 0, trailStop{}
}

func (f *fieldSession) examineWayside(command string) {
	action, bit, stop := f.waysideClue()
	if action == "" || action != command {
		return
	}
	f.questItem("trail:"+f.homelandID(), bit)
	f.Progress.Message = stop.Name + "   ·   Clue in Journal → Trails"
}

func (w *wayside) full() int { return (1 << len(w.stops)) - 1 }

func (f *fieldSession) trailFrame(frame *fieldFrame) {
	if action, _, stop := f.waysideClue(); action != "" {
		frame.Nearby = append(frame.Nearby, fieldOption{ID: action, Label: "Examine " + stop.Name, Mark: &stop.point})
	}
	for i := range f.storyDefs {
		d := &f.storyDefs[i]
		visits := f.Marks["trail:"+d.ID]
		if visits == 0 {
			continue
		}
		s := trailStatus{Seen: visits}
		if visits == d.Wayside.full() {
			if f.Marks["manual:"+d.ID] == 1 {
				s.Solved = true
				s.Reply = d.Wayside.Finish
			} else if f.Marks["reread:"+d.ID] > 0 {
				s.Reply = d.Wayside.Hint
				s.Review = &d.Wayside.Review.clueReview
			}
		}
		if frame.Trails == nil {
			frame.Trails = map[string]trailStatus{}
		}
		frame.Trails[d.ID] = s
	}
}

func (f *fieldSession) readTrail(command string) {
	id, choice, ok := strings.Cut(command, ":")
	choice, review := strings.CutPrefix(choice, "review:")
	if !ok || (choice != "1" && choice != "2") {
		return
	}
	w := f.story(id).Wayside
	if w == nil || f.Marks["trail:"+id] != w.full() || f.Marks["manual:"+id] != 0 {
		return
	}
	if review != (f.Marks["reread:"+id] > 0) {
		return
	}
	if review {
		if choice != strconv.Itoa(w.Review.Correct) {
			f.Progress.Message = "Check the note from " + w.Review.Stop + " again."
			return
		}
		delete(f.Marks, "reread:"+id)
		f.dirty = true
		f.Progress.Message = "Clue confirmed   ·   " + w.Question
		return
	}
	if choice != strconv.Itoa(w.Correct) {
		f.questItem("reread:"+id, 1)
		f.Progress.Message = w.Hint
		return
	}
	f.questItem("manual:"+id, 1)
	text := "+1 " + w.Trade + " XP per practice"
	f.receipt(w.Title, 0, 0, text, "")
	f.Progress.Message = "Learned   ·   " + text
}

func (f *fieldSession) manualBonus(trade string) int {
	for i := range f.storyDefs {
		d := &f.storyDefs[i]
		if d.Wayside != nil && d.Wayside.Trade == trade && f.Marks["manual:"+d.ID] == 1 && f.Marks["trail:"+d.ID] == d.Wayside.full() {
			return 1
		}
	}
	return 0
}

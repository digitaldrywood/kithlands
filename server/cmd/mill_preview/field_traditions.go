package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A completed local story teaches a pattern to a second village. The original
// choice is permanent, so a destination need only remember its opening.
type traditionBook struct {
	Interval int                  `json:"interval"`
	Towns    map[string]tradition `json:"towns"`
}
type tradition struct {
	Source   string       `json:"source"`
	Watch    int          `json:"watch"`
	Title    string       `json:"title"`
	Greeting string       `json:"greeting"`
	Works    []publicWork `json:"works"`
}
type publicWork struct {
	Form string `json:"form"`
	Item string `json:"item"`
	Line string `json:"line"`
}
type workVisit struct {
	Prize   string `json:"prize"`
	Wait    int    `json:"wait,omitempty"`
	Command string `json:"command,omitempty"`
}

func (f *fieldSession) readTraditions(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, "field_traditions.json"))
	if err != nil {
		return err
	}
	b := &f.almanac.Traditions
	if err = json.Unmarshal(raw, b); err != nil {
		return err
	}
	local := []string{"reach", "coal"}
	if d := &f.secondToll.basin; len(d.Jobs) > 0 {
		b.Towns["basin"] = d.Tradition
		local = append(local, "basin")
	}
	if d := &f.secondToll.wood; len(d.Jobs) > 0 {
		b.Towns["wood"] = d.Tradition
		local = append(local, "wood")
	}
	if d := &f.secondToll.shelf; len(d.Jobs) > 0 {
		b.Towns["shelf"] = d.Tradition
		local = append(local, "shelf")
	}
	if b.Interval < 1 || len(b.Towns) != len(f.almanac.Places) {
		return fmt.Errorf("invalid tradition schedule")
	}
	seen := make(map[string]bool)
	for id, d := range b.Towns {
		if seen[d.Source] || f.almanac.Places[d.Source].Name == "" || f.almanac.Places[id].Name == "" || d.Title == "" || d.Greeting == "" || d.Watch < 0 || d.Watch >= len(f.almanac.Watches) || len(d.Works) != 2 {
			return fmt.Errorf("invalid tradition at %s", id)
		}
		for _, w := range d.Works {
			if w.Item == "" || w.Line == "" || !slices.Contains([]string{"blossom", "leaf", "bridge", "wheel", "sun", "shell", "lantern", "letter", "chime", "wing", "comb"}, w.Form) {
				return fmt.Errorf("invalid public work at %s", id)
			}
		}
		seen[d.Source] = true
	}
	for _, key := range local {
		if b.Towns[key].Source != key {
			return fmt.Errorf("missing local tradition at %s", key)
		}
	}
	id := "vale"
	for i := 0; i < len(b.Towns)-len(local); i++ {
		if i > 0 && id == "vale" {
			return fmt.Errorf("short tradition chain")
		}
		id = b.Towns[id].Source
	}
	if id != "vale" {
		return fmt.Errorf("incomplete tradition chain")
	}
	return nil
}

func (f *fieldSession) checkTraditionGoods() error {
	for town, d := range f.almanac.Traditions.Towns {
		for _, w := range d.Works {
			if f.material(w.Item).ID == "" {
				return fmt.Errorf("unknown tradition gift %s at %s", w.Item, town)
			}
		}
	}
	return nil
}

func (f *fieldSession) reportTradition(r *skyReport) {
	r.Openings = f.Openings
	d := f.almanac.Traditions.Towns[r.Place]
	pick := -f.Recollections[d.Source]
	if pick < 1 || pick > len(d.Works) {
		return
	}
	visit := &workVisit{Prize: f.material(d.Works[pick-1].Item).Name}
	r.Work = visit
	key := "work:" + r.Place
	visit.Wait = max(0, int(math.Ceil(f.Refill[key]-f.Elapsed)))
	if r.Watch != d.Watch || !r.Gather || visit.Wait > 0 {
		return
	}
	mode := "open"
	if slices.Contains(f.Openings, r.Place) {
		mode = "share"
	}
	visit.Command = fmt.Sprintf("%s:%d:%s", key, pick, mode)
}

func (f *fieldSession) traditionAction(r skyReport, action string) {
	if r.Work == nil || r.Work.Command == "" || r.Work.Command != action {
		return
	}
	d := f.almanac.Traditions.Towns[r.Place]
	item := d.Works[-f.Recollections[d.Source]-1].Item
	if strings.HasSuffix(action, ":open") {
		f.Openings = append(f.Openings, r.Place)
	}
	// Elapsed advances only with active play. Advancing the sun at a camp
	// cannot stockpile goods, and replaying yesterday's opening cannot pay.
	f.Refill["work:"+r.Place] = f.Elapsed + float64(f.almanac.Traditions.Interval)
	f.give(item, 1)
	f.Progress.Message = d.Title + " • +1 " + r.Work.Prize
	f.dirty = true
}

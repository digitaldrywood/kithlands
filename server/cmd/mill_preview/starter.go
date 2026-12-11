package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type storyDef struct {
	ID, Name, Intro string
	Steps           [][3]string
	Start           point
}
type fieldStories struct {
	Chapters map[string]int `json:"chapters,omitempty"`
}
type storyView struct {
	Story storyCard `json:"story"`
}
type storyCard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Objective   string `json:"objective"`
	Progress    string `json:"progress"`
	Action      string `json:"action"`
	Label       string `json:"label"`
}

func (d storyDef) stepID(i int) string { return fmt.Sprintf("origin_%s_%d", d.ID, i) }
func (f *fieldSession) initStories(dir string) error {
	var book struct {
		Layout []struct {
			fieldRect
			ID string
		}
		Stories []storyDef
	}
	b, err := os.ReadFile(filepath.Join(dir, "field_origins.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &book); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err = json.Unmarshal(f.raw, &raw); err != nil {
		return err
	}
	var areas, sites, origins []json.RawMessage
	if err = json.Unmarshal(raw["areas"], &areas); err != nil {
		return err
	}
	if err = json.Unmarshal(raw["sites"], &sites); err != nil {
		return err
	}
	// Build the same walkable floor and dressing anchors for both clients.
	tile := func(id, story, name, prop string, p point, w, d float64) json.RawMessage {
		item := map[string]any{"id": id, "name": name, "story": story, "x": p.X, "z": p.Z, "w": w, "d": d}
		if prop != "" {
			item["kind"] = "story"
			item["prop"] = prop
		}
		buf, _ := json.Marshal(item)
		return buf
	}
	coords := []point{{-22, 3}, {0, 0}, {0, -25}, {0, 25}, {25, 0}}
	seen := map[string]bool{}
	for i, d := range book.Stories {
		if seen[d.ID] || f.hero(d.ID).ID == "" || len(d.Steps) != len(coords) {
			return fmt.Errorf("invalid origin %q", d.ID)
		}
		seen[d.ID] = true
		center := point{-300 - 100*float64(i), 0}
		origins = append(origins, tile(d.ID, d.ID, d.Name, "", center, 72, 72))
		project := func(p point) point {
			if i%3 == 2 {
				p.Z = -p.Z
			}
			for range i % 4 {
				p = point{-p.Z, p.X}
			}
			return center.add(p)
		}
		for _, a := range book.Layout {
			w, depth := a.W, a.D
			if i%2 != 0 {
				w, depth = depth, w
			}
			areas = append(areas, tile(d.ID+"_"+a.ID, d.ID, d.Name, "", project(a.point), w, depth))
		}
		d.Start = project(point{-26, 0})
		sites = append(sites, tile(d.stepID(-1), d.ID, "Return to camp", "gate", project(point{-29, 1}), 0, 0))
		for j, step := range d.Steps {
			p := project(coords[j])
			prop := step[0]
			if _, enemy := f.rules.Foes[prop]; enemy {
				f.world.Patrols = append(f.world.Patrols, patrol{point: p, ID: d.stepID(j), Kind: prop, Level: 1, ToX: p.X + 2, ToZ: p.Z + 1})
				prop = "trail"
			}
			sites = append(sites, tile(d.stepID(j), d.ID, step[1], prop, p, 0, 0))
		}
		f.storyDefs = append(f.storyDefs, d)
	}
	if len(seen) != len(f.heroes) {
		return fmt.Errorf("each hero requires an origin")
	}
	for k, v := range map[string]any{"areas": areas, "sites": sites, "origins": origins, "patrols": f.world.Patrols} {
		raw[k], err = json.Marshal(v)
		if err != nil {
			return err
		}
	}
	f.raw, err = json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(f.raw, &f.world)
}
func (f *fieldSession) story(id string) storyDef {
	for _, d := range f.storyDefs {
		if d.ID == id {
			return d
		}
	}
	return storyDef{}
}
func (f *fieldSession) storyFrame(frame *fieldFrame) {
	d := f.story(f.soloID())
	if d.ID == "" {
		return
	}
	step := f.Chapters[d.ID]
	if step < 0 || step >= len(d.Steps) {
		return
	}
	text := d.Intro
	if step > 0 {
		text = d.Steps[step-1][2]
	}
	frame.Story = storyCard{ID: d.ID, Name: d.Name, Description: text, Objective: d.Steps[step][1], Progress: fmt.Sprintf("%d / %d", step, len(d.Steps)), Action: "use:" + d.stepID(step), Label: "Track objective"}
	frame.Objective = frame.Story.Objective
}
func (f *fieldSession) storyAction(action string) bool {
	id := strings.TrimPrefix(action, "story:")
	if id == "leave" && f.soloID() != "" {
		for _, e := range f.Foes {
			if e.Chasing {
				return false
			}
		}
		f.storyDefeat()
		return true
	}
	d := f.story(id)
	if d.ID == "" || !f.canSwap() || !f.beginSolo(id) {
		f.Progress.Message = "Visit camp or the inn to start a story."
		return false
	}
	if f.Chapters == nil {
		f.Chapters = map[string]int{}
	}
	if f.Chapters[id] >= len(d.Steps) || f.Chapters[id] < 0 {
		f.Chapters[id] = 0
	}
	f.warp(d.Start)
	f.Progress.Message = d.Name + "  •  " + d.Steps[f.Chapters[id]][1]
	return true
}
func (f *fieldSession) storyDefeat() {
	if f.soloID() != "" {
		f.endSolo()
		f.warp(f.rules.Spawn)
		f.Progress.Message = "Back at camp. Your story progress is saved."
	}
}
func (f *fieldSession) advanceStory(id string, kill bool) {
	d := f.story(f.soloID())
	if d.ID == "" {
		return
	}
	if id == d.stepID(-1) {
		f.storyDefeat()
		return
	}
	i := f.Chapters[d.ID]
	if i < 0 || i >= len(d.Steps) {
		return
	}
	if id != d.stepID(i) {
		if !kill {
			f.Progress.Message = d.Steps[i][1]
		}
		return
	}
	_, combat := f.rules.Foes[d.Steps[i][0]]
	if combat != kill {
		return
	}
	f.Chapters[d.ID] = i + 1
	f.dirty = true
	f.Progress.Message = d.Steps[i][2]
	if i+1 == len(d.Steps) {
		first := !f.unlocked(d.ID)
		f.unlock(d.ID)
		f.endSolo()
		f.warp(f.rules.Spawn)
		if first {
			f.awardXP(12)
			f.Gold += 10
			f.Progress.Message = f.hero(d.ID).Name + " joined the company  •  +12 XP  •  +10 gold"
		}
	} else if kill {
		f.Progress.Message += "  •  " + d.Steps[i+1][1]
	}
}

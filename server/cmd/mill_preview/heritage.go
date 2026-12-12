package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// Heritage buildings are optional side rooms. Their floor, doorway and
// consoles are part of the normal field mesh; interacting never teleports.
type heritageHouse struct {
	point
	Anchor                           int
	Name, Mode, Hint, Finish, Reward string
	Controls                         [3]string
	Pattern                          [3]int
}

type heritageView struct {
	Name     string `json:"name"`
	Read     string `json:"read"`
	Mode     string `json:"mode"`
	Hint     string `json:"hint"`
	Values   [3]int `json:"values"`
	Complete bool   `json:"complete"`
}

func (d storyDef) heritageID(index int) string {
	return "legacy_" + d.ID + "_" + strconv.Itoa(index)
}

func (d storyDef) heritageRooms(center point) ([]json.RawMessage, []json.RawMessage, error) {
	h := d.Heritage
	invalid := fmt.Errorf("invalid heritage house for %s", d.ID)
	if h.Anchor < 0 || h.Anchor >= len(d.Points) || math.Abs(h.X)+math.Abs(h.Z) != 1 || h.X*h.Z != 0 ||
		h.Name == "" || h.Hint == "" || h.Finish == "" || h.Reward == "" || (h.Mode != "sequence" && h.Mode != "links" && h.Mode != "dials") {
		return nil, nil, invalid
	}
	seen := 0
	for i, v := range h.Pattern {
		if v < 0 || v > 2 || h.Controls[i] == "" || (h.Mode == "links" && v > 1) {
			return nil, nil, invalid
		}
		seen |= 1 << v
	}
	if h.Mode == "sequence" && seen != 7 || h.Mode == "dials" && seen == 1 || h.Mode == "links" && seen == 2 {
		return nil, nil, invalid
	}
	plaza := center.add(d.Points[h.Anchor])
	room := plaza.add(h.mul(14))
	across := point{-h.Z, h.X}
	record := func(id, kind, label string, p point, w, depth float64) json.RawMessage {
		m := map[string]any{"id": id, "name": label, "story": d.ID, "x": p.X, "z": p.Z}
		if kind == "" {
			if h.X != 0 {
				w, depth = depth, w
			}
			m["w"], m["d"] = w, depth
		} else {
			m["kind"] = kind
		}
		b, _ := json.Marshal(m)
		return b
	}
	floors := []json.RawMessage{
		record(d.ID+"_gallery", "", h.Name, room, 10, 8),
		record(d.ID+"_steps", "", h.Name, plaza.add(h.mul(8.5)), 2.6, 3),
	}
	var sites []json.RawMessage
	for i, p := range []point{{-4.85, .9}, {0, -3.85}, {4.85, .9}, {.94, 4.35}} {
		label := h.Name
		if i < 3 {
			label = h.Controls[i]
		}
		sites = append(sites, record(d.heritageID(i), "legacy", label, room.add(across.mul(p.X)).sub(h.mul(p.Z)), 0, 0))
	}
	return floors, sites, nil
}

func (f *fieldSession) heritageStory() storyDef {
	id := f.homelandID()
	return f.story(id)
}

func (f *fieldSession) heritageOption(site fieldSite) (option, bool) {
	d := f.heritageStory()
	if d.ID != "" {
		for i := range 4 {
			if d.heritageID(i) == site.ID {
				return option{ID: site.ID, Label: site.Name}, i == 3 || f.Marks[d.heritageID(3)] == 0
			}
		}
	}
	return option{}, false
}

// Encode using existing journey marks so partial work and completion
// survive a return to camp. No target values are sent to the client.
func (f *fieldSession) heritageState(d storyDef) *heritageView {
	if d.ID == "" {
		return nil
	}
	h := d.Heritage
	v := &heritageView{Name: h.Name, Read: d.heritageID(3), Mode: h.Mode, Hint: h.Hint}
	for i := range v.Values {
		v.Values[i] = f.Marks[d.heritageID(i)]
		if h.Mode == "links" {
			v.Values[i] ^= h.Pattern[i]
		}
	}
	if f.Marks[v.Read] > 0 {
		v.Complete = true
		v.Hint = h.Finish + " Learned " + d.Technique.Name + " at " + d.Workshop.Bench + "."
	}
	return v
}

func (f *fieldSession) restoreHouse(site fieldSite) {
	if _, ok := f.heritageOption(site); !ok || !f.near(site) {
		return
	}
	d := f.heritageStory()
	h := d.Heritage
	v := f.heritageState(d)
	if site.ID == v.Read {
		f.Progress.Message = v.Hint
		return
	}
	values := v.Values
	index := 0
	for i := range 3 {
		if site.ID == d.heritageID(i) {
			index = i
		}
	}
	f.Progress.Message = h.Name
	complete := false
	switch h.Mode {
	case "sequence":
		step := values[0] + values[1] + values[2]
		if step < 0 || step >= 3 || h.Pattern[step] != index {
			values = [3]int{}
			f.Progress.Message = "The mechanism resets. " + h.Hint
		} else {
			values[index] = 1
			complete = step == 2
		}
	case "links":
		values[index] ^= 1
		if index < 2 {
			values[index+1] ^= 1
		}
		complete = values == [3]int{1, 1, 1}
	case "dials":
		values[index] = (values[index] + 1) % 3
		complete = values == h.Pattern
	}
	for i, n := range values {
		if n != v.Values[i] {
			if h.Mode == "links" {
				n ^= h.Pattern[i]
			}
			key := d.heritageID(i)
			f.questItem(key, n-f.Marks[key])
		}
	}
	if complete {
		f.questItem(v.Read, 1)
		f.give(h.Reward, 2)
		f.Gold += 8
		f.Progress.Message = fmt.Sprintf("Learned %s • Crafting → Here • +2 %s • +8 gold", d.Technique.Name, f.material(h.Reward).Name)
		f.events = append(f.events, fieldEvent{Kind: "gather", Target: site.ID, Actor: strconv.Itoa(f.Leader)})
	}
}

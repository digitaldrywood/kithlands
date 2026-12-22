package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

type brushPuzzle struct {
	Clue, Question, Hint, Success string
	Choices                       []string
	Correct                       int
}

type basketGift struct {
	Item, Line, Request, Tip string
}

type detourStop struct {
	FirstBasket *basketGift
	Brush       *brushPuzzle
	point
	Name, Model, Line, Refuge, Herb, Record string
}
type bakerySite struct {
	point
	Remaining                 int `json:"-"`
	Name, Model, Action, Hint string
	Seconds                   float64
}
type bakeryPlan struct {
	Sheaves, Capacity int
	Sites             []bakerySite
}
type detourTask struct {
	Action  string
	Seconds float64
}
type errandPrize struct {
	Slot, Affix string
}

type detourPlan struct {
	Rewards                                  []errandPrize
	Puzzle, Survey, Nest, MapClue            string
	Tasks                                    []detourTask
	Bakery                                   *bakeryPlan
	Spring                                   *detourTask
	XP, Level                                int
	Hollow                                   hollowPlan
	Host, Name, District, Role, Mode, Item   string
	Hook, Help, Carry, Active, Ready, Finish string
	OpeningLead                              string
	OpeningIntro, OpeningRequest             string
	Gold, LegacyGold                         int
	Sequence, Links                          []int
	Retries                                  []string
	LitLabel, DarkLabel                      string
	Stops                                    []detourStop
	Paths                                    [][][2]float64
}

func (p *detourPlan) validLinks() bool {
	if p.Mode != "links" {
		return len(p.Links) == 0
	}
	if len(p.Links) != 3 || len(p.Tasks) != 1 || p.LitLabel == "" || p.DarkLabel == "" {
		return false
	}
	reachable := [8]bool{true}
	for i, mask := range p.Links {
		if mask < 1 || mask >= 7 || mask&(1<<i) == 0 {
			return false
		}
		for state, possible := range reachable {
			if possible {
				reachable[state^mask] = true
			}
		}
	}
	return !slices.Contains(reachable[:], false)
}

func readDetours(dir string) (map[string]*detourPlan, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "field_detours.json"))
	if err != nil {
		return nil, err
	}
	var plans map[string]*detourPlan
	if err = json.Unmarshal(raw, &plans); err != nil {
		return nil, err
	}
	return plans, nil
}

func detourID(id string) string          { return "detour_" + id }
func stopID(id string, index int) string { return detourID(id) + "_" + strconv.Itoa(index) }

// Extend each existing land beyond its first row of villages. Preserve all
// original floors, including rooms in which a previous save can resume.
// A chain of overlapping strips traces an angled path without changing the
// rectangular navigation contract used by walls, casting and party members.
func (d storyDef) expandMap(center point, areas, sites *[]json.RawMessage) (json.RawMessage, error) {
	p := d.Detour
	if p == nil || p.Host == "" || p.Name == "" || len(p.Stops) != 4 || len(p.Paths) == 0 || p.Gold < 0 || p.Hook == "" || p.Active == "" || p.Ready == "" || p.Finish == "" || p.OpeningLead == "" || p.OpeningIntro == "" || p.OpeningRequest == "" || p.Help == "" || p.Item == "" || !slices.Contains([]string{"gather", "links", "order", "survey", "ferry"}, p.Mode) {
		return nil, fmt.Errorf("invalid extension for %s", d.ID)
	}
	if p.XP < 1 || p.Level < 1 || p.LegacyGold < 0 {
		return nil, fmt.Errorf("invalid quest reward for %s", d.ID)
	}
	if (p.Puzzle != "" || p.Survey != "") != (p.MapClue != "") {
		return nil, fmt.Errorf("invalid station map clue for %s", d.ID)
	}
	if (p.Mode == "order" || p.Mode == "links") != (p.Puzzle != "") {
		return nil, fmt.Errorf("invalid puzzle objective for %s", d.ID)
	}
	if (p.Mode == "survey") != (p.Survey != "") || (p.Mode == "survey") != (p.Nest != "") {
		return nil, fmt.Errorf("invalid survey objective for %s", d.ID)
	}
	if !p.validLinks() {
		return nil, fmt.Errorf("invalid linked stations for %s", d.ID)
	}
	if p.Mode == "gather" && len(p.Tasks) != 3 {
		return nil, fmt.Errorf("expected observation, brush and collection for %s", d.ID)
	}
	for i, task := range p.Tasks {
		decision := p.Mode == "gather" && i == 1
		if task.Action == "" || task.Seconds < 0 || decision != (task.Seconds == 0) || p.Mode == "order" {
			return nil, fmt.Errorf("invalid detour task for %s", d.ID)
		}
	}
	if s := p.Spring; s != nil && (p.Mode != "ferry" || p.Bakery != nil || s.Action == "" || s.Seconds <= 0 || len(p.Tasks) != 1) {
		return nil, fmt.Errorf("invalid spring for %s", d.ID)
	}
	if b := p.Bakery; b != nil {
		if p.Mode != "ferry" || b.Sheaves < 1 || b.Capacity*2 < b.Sheaves*3 || b.Capacity >= b.Sheaves*3 || len(b.Sites) != 4 {
			return nil, fmt.Errorf("invalid bakery for %s", d.ID)
		}
		for n, site := range b.Sites {
			if site.Action == "" || site.Hint == "" || site.Model == "" || site.Name == "" || site.Seconds <= 0 || math.Abs(site.X-p.Stops[0].X) > 7 || math.Abs(site.Z-p.Stops[0].Z) > 6 {
				return nil, fmt.Errorf("invalid bakery site %d for %s", n, d.ID)
			}
			s, _ := json.Marshal(map[string]any{"id": workID(d.ID, n), "name": site.Name, "story": d.ID, "kind": "detour_work", "prop": site.Model, "model": site.Model, "index": n, "x": center.X + site.X, "z": site.Z})
			*sites = append(*sites, s)
		}
	}
	if p.Mode == "order" && (len(p.Retries) != len(p.Sequence) || slices.Contains(p.Retries, "")) {
		return nil, fmt.Errorf("missing retry clue for %s", d.ID)
	}
	if p.Mode == "order" && (len(p.Sequence) < 3 || slices.ContainsFunc(p.Sequence, func(n int) bool { return n < 1 || n > 3 })) {
		return nil, fmt.Errorf("invalid sequence for %s", d.ID)
	}
	add := func(key, name string, q point, w, h float64) {
		r, _ := json.Marshal(map[string]any{"id": d.ID + "_" + key, "name": name, "story": d.ID, "x": center.X + q.X, "z": q.Z, "w": w, "d": h})
		*areas = append(*areas, r)
	}
	for n, stop := range p.Stops {
		if math.Abs(stop.X) > 35 || math.Abs(stop.Z) > 68 || math.Abs(stop.Z) < 37 || stop.Model == "" || stop.Name == "" || stop.Line == "" {
			return nil, fmt.Errorf("invalid stop %d for %s", n, d.ID)
		}
		if (p.Mode == "order" && n > 0) != (stop.Record != "") {
			return nil, fmt.Errorf("invalid sequence record for %s", stop.Name)
		}
		if (n > 0 && p.Spring != nil) != (stop.Herb != "") {
			return nil, fmt.Errorf("invalid spring herb for %s", stop.Name)
		}
		b := stop.Brush
		if (p.Mode == "gather" && n > 0) != (b != nil) {
			return nil, fmt.Errorf("unexpected brush step at %s", stop.Name)
		}
		if b != nil {
			if len(b.Choices) != 3 || b.Correct < 0 || b.Correct >= len(b.Choices) || b.Clue == "" || b.Question == "" || b.Hint == "" || b.Success == "" {
				return nil, fmt.Errorf("invalid brush puzzle at %s", stop.Name)
			}
			for i, label := range b.Choices {
				if label == "" || slices.Contains(b.Choices[:i], label) {
					return nil, fmt.Errorf("invalid brush choice at %s", stop.Name)
				}
			}
		}
		width, depth := 12., 10.
		if n == 0 {
			width, depth = 15., 13.
		}
		add("terrace_"+strconv.Itoa(n), stop.Name, stop.point, width, depth)
		prop := "trail"
		if n == 0 {
			prop = "npc"
		}
		s, _ := json.Marshal(map[string]any{"id": stopID(d.ID, n), "name": stop.Name, "story": d.ID, "kind": "detour", "prop": prop, "fixture": stop.Model, "model": p.Role, "index": n, "x": center.X + stop.X, "z": stop.Z})
		*sites = append(*sites, s)
	}
	occupied := map[point]bool{}
	for _, path := range p.Paths {
		if len(path) < 2 {
			return nil, fmt.Errorf("empty trail for %s", d.ID)
		}
		for j, v := range path {
			if math.Abs(v[0]) > 40 || math.Abs(v[1]) > 69 {
				return nil, fmt.Errorf("trail beyond %s", d.ID)
			}
			if j == 0 {
				continue
			}
			a, b := point{path[j-1][0], path[j-1][1]}, point{v[0], v[1]}
			steps := int(math.Ceil(max(math.Abs(a.X-b.X), math.Abs(a.Z-b.Z)) / 3.5))
			for k := 0; k < steps; k++ {
				q := a.add(b.sub(a).mul(float64(k) / float64(steps)))
				q = point{math.Round(q.X), math.Round(q.Z)}
				if occupied[q] {
					continue
				}
				occupied[q] = true
				add("trail_"+strconv.Itoa(len(occupied)), p.District, q, 6, 6)
			}
		}
	}
	return json.Marshal(map[string]any{"id": d.ID, "story": d.ID, "name": d.Name, "x": center.X, "z": 0, "w": 88, "d": 152})
}

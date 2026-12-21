package main

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

type hollowLesson struct {
	Recipe, Label, Note string
	chest, source       string
}

type hollowBranch struct {
	Name, Source, Seed string
	Start, End         int
	Via                [][2]float64
}

type keepsake struct {
	Title, Item, Offer, Finish string
	Gold                       int
}

type hollowPlan struct {
	Keepsake                  keepsake
	Branch                    hollowBranch
	Lesson                    hollowLesson
	Name, Cache, Source, Seed string
	Stop                      int
	Path                      [][2]float64
}

func springNode(id string, n int) string { return fmt.Sprintf("rootbed_%s_%d", id, n) }

func branchNode(id string) string  { return "byway_" + id }
func hollowNode(id string) string  { return "upland_" + id }
func hollowChest(id string) string { return "relic_" + id }

// Keep the ordinary rectangular floors. Narrow, overlapping landings
// trace the bends on the opposite shore from each inhabited district.
func (f *fieldSession) hollowMap(d storyDef, center point, areas, sites *[]json.RawMessage) error {
	for n, stop := range d.Detour.Stops {
		if stop.Herb == "" {
			continue
		}
		source := f.place(stop.Herb)
		if source.Kind != "herbs" {
			return fmt.Errorf("unknown herb for %s", stop.Name)
		}
		spot := center.add(stop.point).add(point{X: 2.3, Z: 1.8})
		site, err := json.Marshal(map[string]any{"story": d.ID, "id": springNode(d.ID, n), "name": source.Name, "kind": source.Kind, "spring": stop.Herb, "x": spot.X, "z": spot.Z})
		if err != nil {
			return err
		}
		*sites = append(*sites, site)
	}
	h := d.Detour.Hollow
	plant := f.place(h.Source)
	if h.Name == "" || h.Cache == "" || h.Stop <= 0 || h.Stop >= len(h.Path)-1 || (plant.Kind != "gather" && plant.Kind != "herbs") {
		return fmt.Errorf("invalid hollow in %s", d.ID)
	}
	b := h.Branch
	deposit := f.place(b.Source)
	if b.Name == "" || b.Start < 0 || b.Start >= len(d.Points) || b.End < 1 || b.End >= len(h.Path) ||
		len(b.Via) < 2 || b.Source == h.Source || (deposit.Kind != "mine" && deposit.Kind != "gather" && deposit.Kind != "herbs") {
		return fmt.Errorf("invalid hollow branch in %s", d.ID)
	}
	name := h.Name
	n := 0
	floor := func(p point, w, depth float64, landmark bool) {
		area := map[string]any{
			"story": d.ID, "name": name, "id": fmt.Sprintf("%s_trail_hollow_%d", d.ID, n),
			"x": p.X, "z": p.Z, "w": w, "d": depth,
		}
		if landmark {
			area["trail_label"] = true
		}
		a, _ := json.Marshal(area)
		*areas = append(*areas, a)
		n++
	}
	connect := func(last, p point) {
		delta := p.sub(last)
		steps := int(math.Ceil(max(math.Abs(delta.X), math.Abs(delta.Z)) / 3))
		for j := range steps {
			q := last.add(delta.mul(float64(j) / float64(steps)))
			floor(point{math.Round(q.X), math.Round(q.Z)}, 5, 5, false)
		}
	}
	var last point
	for i, v := range h.Path {
		if math.Abs(v[0]) > 38 || math.Abs(v[1]) > 68 || v[1]*d.Detour.Stops[0].Z > 0 {
			return fmt.Errorf("hollow trail leaves %s", d.ID)
		}
		p := center.add(point{v[0], v[1]})
		if i > 0 {
			connect(last, p)
		}
		if i == h.Stop || i == len(h.Path)-1 {
			id, name, kind, model := hollowNode(d.ID), plant.Name, plant.Kind, h.Source
			if i == h.Stop {
				floor(p, 8, 7, true)
			} else {
				id, name, kind, model = hollowChest(d.ID), h.Cache, "chest", "Cache"
				floor(p, 9, 6, false)
			}
			site, _ := json.Marshal(map[string]any{"story": d.ID, "id": id, "name": name, "kind": kind, "hollow": model, "x": p.X, "z": p.Z})
			*sites = append(*sites, site)
		}
		last = p
	}
	// Keep the original rooms and chest in place for existing saves.
	// Append the second approach so old terrain identifiers remain stable.
	name = b.Name
	last = center.add(d.Points[b.Start])
	for i, v := range b.Via {
		if math.Abs(v[0]) > 38 || math.Abs(v[1]) > 68 || v[1]*d.Detour.Stops[0].Z >= 0 {
			return fmt.Errorf("branch leaves %s", d.ID)
		}
		p := center.add(point{v[0], v[1]})
		connect(last, p)
		if i == len(b.Via)/2 {
			floor(p, 9, 8, true)
			s, err := json.Marshal(map[string]any{"story": d.ID, "id": branchNode(d.ID), "name": deposit.Name, "kind": deposit.Kind, "hollow": b.Source, "x": p.X, "z": p.Z})
			if err != nil {
				return err
			}
			*sites = append(*sites, s)
		}
		last = p
	}
	end := h.Path[b.End]
	connect(last, center.add(point{end[0], end[1]}))
	return nil
}

// Resolve aliases only after the base profession catalogue is loaded.
// Each outcrop has its own persistent refill timer, like Far Roads nodes.
func (f *fieldSession) checkHollows() error {
	for i := range f.storyDefs {
		d := &f.storyDefs[i]
		k := d.Detour.Hollow.Keepsake
		if k.Title == "" || k.Item == "" || k.Offer == "" || k.Finish == "" || k.Gold <= 0 {
			return fmt.Errorf("invalid keepsake for %s", d.ID)
		}
		if d.Council.Waiting[0] == "" || d.Council.Waiting[1] == "" || d.Council.Waiting[0] == d.Council.Waiting[1] {
			return fmt.Errorf("missing pledge dialogue for %s", d.ID)
		}
		if d.Council.Reunion[0] == "" || d.Council.Reunion[1] == "" || d.Council.Reunion[0] == d.Council.Reunion[1] {
			return fmt.Errorf("missing reunion for %s", d.ID)
		}
		for n, stop := range d.Detour.Stops {
			if stop.Herb != "" {
				source, ok := f.economy.Nodes[stop.Herb]
				if !ok || source.Profession != "Herbalism" {
					return fmt.Errorf("invalid spring harvest for %s", stop.Name)
				}
				f.economy.Nodes[springNode(d.ID, n)] = source
			}
		}
		lesson := &d.Detour.Hollow.Lesson
		if err := f.bindLesson(d, lesson); err != nil {
			return err
		}
		node, ok := f.economy.Nodes[d.Detour.Hollow.Source]
		if !ok || (node.Profession != "Farming" && node.Profession != "Herbalism") {
			return fmt.Errorf("unknown hollow harvest for %s", d.ID)
		}
		h := d.Detour.Hollow
		switch {
		case (h.Seed == "") == (h.Branch.Seed == ""):
			return fmt.Errorf("expected one seed source in %s", d.ID)
		case h.Seed != "":
			node.Seed = h.Seed
		}
		f.economy.Nodes[hollowNode(d.ID)] = node
		branch, ok := f.economy.Nodes[d.Detour.Hollow.Branch.Source]
		if !ok {
			return fmt.Errorf("unknown branch resource in %s", d.ID)
		}
		branch.Seed = h.Branch.Seed
		_, _, seed := d.croft()
		if f.seed(seed).Stock == "" || branch.Seed != "" && branch.Profession != "Herbalism" && branch.Profession != "Farming" {
			return fmt.Errorf("invalid farm seed or harvest in %s", d.ID)
		}
		f.economy.Nodes[branchNode(d.ID)] = branch
	}
	return nil
}

// Bind once at load time so the bundle and the workshop always use the
// same bill of materials. Each lesson must be usable locally on day one.
func (f *fieldSession) bindLesson(d *storyDef, lesson *hollowLesson) error {
	for i := range f.economy.Recipes {
		r := &f.economy.Recipes[i]
		if r.ID != lesson.Recipe {
			continue
		}
		if r.lesson != nil || r.Level != 1 || r.Station != d.Workshop.Station || lesson.Label == "" || lesson.Note == "" || r.Quarry != "" || r.Project != nil {
			return fmt.Errorf("invalid hollow lesson %s in %s", r.ID, d.ID)
		}
		lesson.chest = hollowChest(d.ID)
		lesson.source = d.Detour.Hollow.Cache
		r.lesson = lesson
		return nil
	}
	return fmt.Errorf("unknown hollow recipe %s in %s", lesson.Recipe, d.ID)
}

// The permanent chest flag doubles as the lesson unlock. Old saves get
// the benefit without replaying loot, quests or harvest discoveries.
func (f *fieldSession) knowsLesson(r fieldRecipe) bool {
	return r.lesson != nil && f.Refill[r.lesson.chest] == 1
}

func (f *fieldSession) hollowSupplies(id string) (string, []string) {
	for _, r := range f.economy.Recipes {
		if r.lesson == nil || r.lesson.chest != id {
			continue
		}
		var supplies []string
		for item, n := range r.Needs {
			f.give(item, n)
			name := f.material(item).Name
			if n > 1 {
				name += fmt.Sprintf(" ×%d", n)
			}
			supplies = append(supplies, name)
		}
		slices.Sort(supplies)
		pattern := f.foundPattern(id)
		if pattern != "" {
			supplies = append(supplies, strings.TrimSuffix(pattern, " • "))
		}
		lesson := r.lesson.Label + " supplies · +1 XP per craft"
		d := f.story(strings.TrimPrefix(id, "relic_"))
		clue := d.Detour.Hollow.Keepsake.Item + " · Show " + d.Detour.Host
		if !f.done(detourID(d.ID)) {
			clue += " after “" + d.Detour.Name + "”"
		}
		return pattern + lesson + " • ", append([]string{clue}, append(supplies, lesson)...)
	}
	return "", nil
}

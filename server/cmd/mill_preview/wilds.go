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

type wildStep struct {
	Site, Objective, Text, Item, Source, Guardian string
}
type wildRegion struct {
	ID, Name, Title, Exit    string
	Arrival                  point
	Z                        float64
	Level, XP, Gold, Quality int
	Steps                    []wildStep
}
type wildSecret struct {
	Clue, Hint, Item string
	Quality          int
}
type wildRoads struct {
	Coaches           []coachRoute
	Delta             deltaWorld
	Crossing          *crossingTale
	Wilderness        fieldRect
	Regions           []wildRegion
	Foes              map[string]foeSpec
	Routes, Resources map[string]string
	Secrets           map[string]wildSecret
}

func (f *fieldSession) initWild(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_wilderness.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.wild); err != nil {
		return err
	}
	for id, monster := range f.wild.Foes {
		if _, dup := f.rules.Foes[id]; dup {
			return fmt.Errorf("duplicate guardian %s", id)
		}
		f.rules.Foes[id] = monster
	}
	crossing, err := f.initCrossing(dir)
	if err != nil {
		return err
	}
	delta, err := f.initDelta(dir)
	if err != nil {
		return err
	}
	return f.mergeRealms(realmLayer{"wilderness", b}, crossing, delta)
}

func (f *fieldSession) checkWild() error {
	if err := f.checkCoaches(); err != nil {
		return err
	}
	w := f.wild
	for id, src := range w.Resources {
		node, ok := f.economy.Nodes[src]
		if !ok || f.place(id).ID == "" {
			return fmt.Errorf("invalid wild harvest %s", id)
		}
		f.economy.Nodes[id] = node
	}
	for from, to := range w.Routes {
		if f.place(from).Kind != "wild" || f.place(to).Kind != "wild" {
			return fmt.Errorf("invalid wild crossing %s", from)
		}
	}
	for id, secret := range w.Secrets {
		if f.place(id).Kind != "secret" || f.place(secret.Clue).Kind != "wild" || f.material(secret.Item).ID == "" || secret.Quality < 1 || secret.Quality >= len(f.economy.Rarities) {
			return fmt.Errorf("invalid hidden cache %s", id)
		}
	}
	if len(w.Regions) == 0 {
		return fmt.Errorf("no wilderness regions")
	}
	for _, r := range w.Regions {
		if p, _ := f.mesh.project(r.Arrival); p != r.Arrival || !w.Wilderness.inside(p) || w.Routes[r.Exit] == "" || len(r.Steps) < 2 || r.ID == "" || r.Quality < 1 || r.Quality >= len(f.economy.Rarities) {
			return fmt.Errorf("invalid region %s", r.ID)
		}
		for _, s := range r.Steps {
			target := f.place(s.Site)
			if target.Kind != "wild" || !w.Wilderness.inside(target.point) || s.Text == "" || s.Objective == "" || s.Guardian != "" && (f.foe(s.Guardian) == nil || w.Foes[s.Guardian].Name == "") || s.Item != "" && f.economy.Nodes[s.Source].Item != s.Item {
				return fmt.Errorf("invalid wilderness stage %s", s.Site)
			}
		}
	}
	if err := f.checkCrossing(); err != nil {
		return err
	}
	return f.checkDelta()
}

func (f *fieldSession) wildOption(s fieldSite) (option, bool) {
	o := option{ID: s.ID, Label: s.Name}
	if strings.HasPrefix(s.ID, "relay_") {
		return o, f.crossingAvailable(s.ID)
	}
	if s.Kind == "secret" {
		return o, f.Marks["clue:"+s.ID] > 0 && f.Marks["cache:"+s.ID] == 0
	}
	if f.wild.Routes[s.ID] != "" {
		return o, true
	}
	for _, secret := range f.wild.Secrets {
		if s.ID == secret.Clue {
			return o, true
		}
	}
	if strings.HasPrefix(s.ID, "sun_") {
		return o, f.deltaOption(s.ID)
	}
	for _, r := range f.wild.Regions {
		i := f.wildStep(r)
		if i < len(r.Steps) && r.Steps[i].Site == s.ID {
			return option{ID: s.ID, Label: r.Steps[i].Objective}, true
		}
	}
	return o, false
}

func (f *fieldSession) wildStep(r wildRegion) int {
	return min(max(0, f.Marks["route:"+r.ID]), len(r.Steps))
}

func (f *fieldSession) wildSite(s fieldSite) bool {
	if s.Kind != "wild" && s.Kind != "secret" {
		return false
	}
	if strings.HasPrefix(s.ID, "relay_") {
		f.visitCrossing(s.ID)
		return true
	}
	if _, ok := f.wildOption(s); !ok {
		f.Progress.Message = "No further signs here."
		return true
	}
	if dest := f.wild.Routes[s.ID]; dest != "" {
		arrival := f.place(dest).point
		if dest == "sun_home" {
			arrival = f.wild.Delta.Sunwash.Landing
		}
		for _, r := range f.wild.Regions {
			if r.Steps[0].Site == dest {
				arrival = r.Arrival
				break
			}
		}
		f.warp(arrival)
		f.Progress.Message = s.Name
		return true
	}
	for id, secret := range f.wild.Secrets {
		if s.ID == secret.Clue {
			if f.Marks["clue:"+id] == 0 {
				f.questItem("clue:"+id, 1)
			}
			f.Progress.Message = secret.Hint
			return true
		}
		if s.ID == id {
			f.questItem("cache:"+id, 1)
			f.give(secret.Item, 2)
			f.Progress.Message = s.Name + "  •  " + f.rollGear("", secret.Quality) + "  •  " + f.material(secret.Item).Name + " ×2"
			return true
		}
	}
	if strings.HasPrefix(s.ID, "sun_") {
		f.Progress.Message = f.visitDelta(s.ID)
		return true
	}
	for _, r := range f.wild.Regions {
		i := f.wildStep(r)
		if i == len(r.Steps) || r.Steps[i].Site != s.ID {
			continue
		}
		step := r.Steps[i]
		if step.Guardian != "" && f.Marks["guardian:"+step.Guardian] == 0 {
			f.Progress.Message = "First defeat " + f.wild.Foes[step.Guardian].Name
			return true
		}
		if step.Item != "" && !f.take(step.Item, 1) {
			f.Progress.Message = "Gather " + f.place(step.Source).Name + " first."
			return true
		}
		f.questItem("route:"+r.ID, 1)
		f.Progress.Message = step.Text
		if i+1 == len(r.Steps) {
			f.awardXP(r.XP)
			f.Gold += r.Gold
			prize := f.rollGear("", r.Quality)
			f.receipt(r.Title, r.XP, r.Gold, prize)
			f.Progress.Message += fmt.Sprintf("  •  +%d XP  •  +%d gold  •  %s", r.XP, r.Gold, prize)
			if f.Pinned == r.ID {
				f.Pinned = ""
			}
		}
		return true
	}
	return true
}

func (f *fieldSession) canPinWild(id string) bool {
	if id == f.wild.Delta.Tale.ID {
		return f.Marks[deltaDone] == 0
	}
	if id == f.wild.Crossing.ID {
		return f.Progress.Size == 3 && f.Marks[passage] == 0
	}
	for _, r := range f.wild.Regions {
		if r.ID == id && f.wildStep(r) < len(r.Steps) {
			return true
		}
	}
	return false
}

// Keep the local tale above other unpinned contracts, and send navigation
// through the ferry whenever target and party are on different landmasses.
func (f *fieldSession) wildFrame(frame *fieldFrame) {
	pos := f.anchor()
	inside := f.wild.Wilderness.inside(pos)
	if !inside && (pos.X > 150 || pos.X < -150 || f.soloID() != "" || f.Contract != nil) {
		return
	}
	regions := slices.Clone(f.wild.Regions)
	slices.SortStableFunc(regions, func(a, b wildRegion) int { return int(math.Abs(a.Z-pos.Z) - math.Abs(b.Z-pos.Z)) })
	if inside {
		home := f.place(regions[0].Exit)
		if f.wild.Delta.Sunwash.inside(pos) {
			home = f.place("sun_back")
		}
		for i, q := range frame.Quests {
			if !q.Done {
				frame.Quests[i].Action = "use:" + home.ID
				frame.Quests[i].Label = home.Name
			}
		}
	}
	rows := make([]journalEntry, 0, len(regions))
	for _, r := range regions {
		i := f.wildStep(r)
		row := journalEntry{ID: r.ID, Name: r.Title, Description: fmt.Sprintf("%s · Level %d", r.Name, r.Level), Progress: fmt.Sprintf("%d / %d", i, len(r.Steps)), Reward: fmt.Sprintf("%d XP · %d gold · %s gear", r.XP, r.Gold, f.economy.Rarities[r.Quality]), Done: i == len(r.Steps)}
		row.Local = inside && r.ID == regions[0].ID && !f.wild.Delta.Sunwash.inside(pos)
		row.StepsDone = i
		if i > 0 {
			row.Description += "  •  " + r.Steps[i-1].Text
		}
		if row.Done {
			row.Progress = "Complete"
			frame.Quests = append(frame.Quests, row)
			continue
		}
		step := r.Steps[i]
		dest := f.place(step.Site)
		row.Objective = step.Objective
		if step.Item != "" && f.count(step.Item) < 1 {
			dest = f.place(step.Source)
			row.Objective = "Gather " + dest.Name
		}
		if !inside {
			dest = f.place("roads")
			row.Objective = "Take the Far Roads ferry at Kingfisher Camp"
		}
		row.Action = "use:" + dest.ID
		row.Label = dest.Name
		row.Ready = i == len(r.Steps)-1
		rows = append(rows, row)
	}
	if inside {
		frame.Quests = append(rows, frame.Quests...)
	} else {
		frame.Quests = append(frame.Quests, rows...)
	}
	f.crossingFrame(frame, inside)
	f.deltaFrame(frame, inside)
}

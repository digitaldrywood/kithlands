package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type treeCarving struct {
	Cast, Line, Counter string
	Opening             float64
}

type thornCollar struct {
	Name, Trigger, Warning, Clear string
	Block                         int
	Windup                        float64
}

type amberPlan struct {
	Collar               thornCollar
	Carvings             map[string]treeCarving
	Dock                 lockPlan `json:"-"`
	Gate                 fieldSite
	Entry, Heart, Throne vaultRoom
	Wings                []vaultRoom
	Links                []int
	Inscription          string
	nextTree             [8]int
	thornPhases          []fieldPhase
}

func (f *fieldSession) buildCourt(dir string, floor func(vaultRoom, point, int, int), room func(vaultRoom, point)) error {
	buf, err := os.ReadFile(filepath.Join(dir, "field_amber.json"))
	if err != nil {
		return err
	}
	a := &f.court
	if err = json.Unmarshal(buf, a); err != nil {
		return err
	}
	if len(a.Wings) != 3 || len(a.Links) != 3 || a.Gate.ID == "" {
		return fmt.Errorf("invalid amber court")
	}
	phases := f.rules.Foes[a.Throne.Enemy].Phases
	if len(a.Carvings) != len(a.Wings) || len(phases) != len(a.Wings) {
		return fmt.Errorf("missing Amber Court carvings")
	}
	if c := a.Collar; c.Trigger != phases[2].Name || c.Name == "" || c.Name == c.Trigger || c.Warning == "" || c.Clear == "" || c.Windup <= 0 || c.Block <= 0 || c.Block >= 100 {
		return fmt.Errorf("invalid thorn collar")
	}
	a.thornPhases = slices.Clone(phases)
	thorn := &a.thornPhases[2]
	thorn.Name, thorn.Windup, thorn.Release = a.Collar.Name, a.Collar.Windup, ""
	a.Collar.Warning = fmt.Sprintf("Blocks %d%% · %s", a.Collar.Block, a.Collar.Warning)
	thorn.Levy = levyRule{Warning: a.Collar.Warning}
	for i, wing := range a.Wings {
		note := a.Carvings[wing.Site.ID]
		if strings.TrimSpace(note.Line) == "" || note.Cast != phases[i].Name || (note.Counter != "dodge" && note.Counter != "interrupt") || note.Opening <= 0 || note.Opening > 2 {
			return fmt.Errorf("invalid carving at %q", wing.Site.ID)
		}
	}
	seen := map[int]bool{0: true}
	for tree, mask := range a.Links {
		if mask < 1 || mask > 7 || seen[mask] {
			return fmt.Errorf("unreachable amber puzzle")
		}
		add := []int{}
		for n := range seen {
			add = append(add, n^mask)
		}
		for _, n := range add {
			seen[n] = true
			a.nextTree[7^n] = tree
		}
	}
	f.world.Sites = append(f.world.Sites, a.Gate)
	room(a.Entry, point{350, 22})
	room(a.Heart, point{350, 0})
	room(a.Throne, point{350, -44})
	rng := rand.New(rand.NewPCG(uint64(f.Seed), 73))
	for i, k := range rng.Perm(3) {
		room(a.Wings[k], []point{{328, 0}, {372, 0}, {350, -22}}[i])
	}
	for i, p := range []point{{339, 0}, {361, 0}, {350, -11}, {350, 11}} {
		w, d := 8, 4
		if i >= 2 {
			w, d = d, w
		}
		floor(vaultRoom{ID: fmt.Sprintf("amber_lane_%d", i), Kind: "passage"}, p, w, d)
	}
	return nil
}

func (f *fieldSession) lights() int {
	return (int(f.Seed%7) ^ f.Marks["amber:turns"]) & 7
}
func (f *fieldSession) orchardText() string {
	names := []string{}
	for i, r := range f.court.Wings {
		mark := "off"
		if f.lights()&(1<<i) != 0 {
			mark = "lit"
		}
		names = append(names, r.Site.Name+" "+mark)
	}
	return strings.Join(names, "  ·  ")
}

func (f *fieldSession) readCarving(site fieldSite) string {
	note, ok := f.court.Carvings[site.ID]
	if !ok || f.Marks["carving:"+site.ID] > 0 {
		return ""
	}
	f.questItem("carving:"+site.ID, 1)
	delete(f.Marks, "lesson:track:"+site.ID)
	return site.Name + " · " + note.Line
}

func (f *fieldSession) carvingNotes() string {
	text := ""
	unread := []string{}
	for _, wing := range f.court.Wings {
		site := wing.Site
		if f.Marks["carving:"+site.ID] == 0 {
			unread = append(unread, site.Name)
			continue
		}
		note := f.court.Carvings[site.ID]
		text += "\n\n" + site.Name + " · " + note.Cast + "\n“" + note.Line + "”"
	}
	if len(unread) > 0 && f.Marks["amber:opened"] > 0 {
		text = "\n\nOptional · Read the carvings on " + strings.Join(unread, ", ") + "." + text
	}
	return text
}

func (f *fieldSession) carvingLessons() []fieldOption {
	var choices []fieldOption
	at := f.anchor()
	busy := f.inBattle()
	canTrack := !busy && f.Marks["amber:opened"] > 0 && f.homelandID() == "" && (!f.beyondGateway(at) || at.X > 310 && at.X < 400 && at.Z >= -34)
	for _, wing := range f.court.Wings {
		id := wing.Site.ID
		note := f.court.Carvings[id]
		if f.Marks["carving:"+id] == 0 {
			if canTrack {
				key := "lesson:track:" + id
				label := "Track " + wing.Site.Name + " carving · " + note.Cast
				if f.Marks[key] > 0 {
					label = "Stop tracking " + wing.Site.Name + " carving"
				}
				choices = append(choices, fieldOption{ID: key, Label: label})
			}
			continue
		}
		label := fmt.Sprintf("%s · %s %s · +%.1fs stun", wing.Site.Name, note.Counter, note.Cast, note.Opening)
		if f.Marks["lesson:"+id] > 0 {
			choices = append(choices, fieldOption{Label: "Prepared · " + label})
		} else if !busy {
			choices = append(choices, fieldOption{ID: "lesson:" + id, Label: label})
		}
	}
	return choices
}

func (f *fieldSession) trackedCarving() fieldSite {
	for _, wing := range f.court.Wings {
		id := wing.Site.ID
		if f.Marks["lesson:track:"+id] > 0 && f.Marks["carving:"+id] == 0 {
			return f.place(id)
		}
	}
	return fieldSite{}
}

func (f *fieldSession) clearCarvingRoute() {
	for _, wing := range f.court.Wings {
		delete(f.Marks, "lesson:track:"+wing.Site.ID)
	}
}

func (q questDef) carvingAction(id string) string {
	if q.Companion != "" && id != "" {
		return id + ":" + q.ID
	}
	return id
}

func (f *fieldSession) chooseCarving(action string) {
	for _, q := range f.openBook() {
		if q.Event != "kill:"+f.court.Throne.Enemy || !f.questUnlocked(q) || f.hostStatus(q) != "active" {
			continue
		}
		for _, choice := range f.carvingLessons() {
			if choice.ID == "" || q.carvingAction(choice.ID) != action {
				continue
			}
			if id, track := strings.CutPrefix(choice.ID, "lesson:track:"); track {
				f.journalAction("pin:" + q.ID)
				stop := f.Marks[choice.ID] > 0
				f.clearCarvingRoute()
				f.Progress.Message = "Tracking " + q.Name
				if !stop {
					f.Marks[choice.ID] = 1
					f.Progress.Message = "Tracking " + f.place(id).Name + " carving"
				}
			} else {
				for _, wing := range f.court.Wings {
					delete(f.Marks, "lesson:"+wing.Site.ID)
				}
				f.Marks[choice.ID] = 1
				f.Progress.Message = "Prepared · " + choice.Label
			}
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) carvingOpening(e *foeState, cast, counter string) {
	if e.ID != "vault_"+f.court.Throne.ID || e.Kind != f.court.Throne.Enemy {
		return
	}
	for _, wing := range f.court.Wings {
		id := wing.Site.ID
		note := f.court.Carvings[id]
		if note.Cast == cast && note.Counter == counter && f.Marks["lesson:"+id] > 0 && f.Marks["carving:"+id] > 0 {
			e.Stun += note.Opening
			e.Status = "Stunned"
			f.Progress.Message = fmt.Sprintf("%s · %s · +%.1fs stun", wing.Site.Name, cast, note.Opening)
			f.soundKeeper(e,id)
			return
		}
	}
}

func (f *fieldSession) courtEntrance() string {
	if f.Marks["amber:opened"] > 0 {
		return f.court.Heart.Site.Name + " is open in the Sap Kiln."
	}
	return f.court.Inscription
}

func (f *fieldSession) courtSite(s fieldSite) bool {
	switch s.ID {
	case "amber_gate":
		f.warp(point{350, 22})
		f.Progress.Message = f.courtEntrance()
	case "amber_exit", "amber_return":
		f.warp(f.court.Gate.point)
		f.Progress.Message = f.court.Gate.Name
	case "amber_arch":
		if f.Marks["amber:opened"] > 0 {
			f.clearCarvingRoute()
			f.warp(point{350, -38})
			f.Progress.Message = f.court.Throne.Name
			if wait := f.patrolReturn("vault_" + f.court.Throne.ID); wait != "" {
				f.Progress.Message = wait
			}
		} else {
			f.Progress.Message = f.court.Inscription
		}
	default:
		if s.Kind != "dial" {
			return false
		}
		line := f.readCarving(s)
		if f.Marks["amber:opened"] > 0 {
			if line != "" {
				f.events = append(f.events, fieldEvent{Kind: "inspect", Actor: fmt.Sprint(f.Leader), Target: s.ID})
				f.Progress.Message = line
			}
			return true
		}
		for i, r := range f.court.Wings {
			if r.Site.ID != s.ID {
				continue
			}
			f.questItem("amber:switch", 1)
			f.Marks["amber:turns"] ^= f.court.Links[i]
			if f.lights() == 7 {
				f.questItem("amber:opened", 1)
			}
		}
		switch {
		case line != "" && f.lights() == 7:
			f.Progress.Message = "Arch open · " + line
		case f.lights() == 7:
			f.Progress.Message = "The Threefold Arch opens in the Sap Kiln."
		case line != "":
			f.Progress.Message = line
		default:
			f.Progress.Message = f.orchardText()
		}
	}
	return true
}

func (f *fieldSession) thorns(e *foeState) bool {
	return e.Kind == f.court.Throne.Enemy && e.Cast == f.court.Collar.Name && liveBlast(e)
}

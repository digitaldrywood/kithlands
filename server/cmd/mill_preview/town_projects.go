package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// A town project is a permanent collaboration. Roles can contribute on
// separate visits. A full crew assembles the result at the local workshop.
type townProject struct {
	Title, Need, Finish string
	Tasks               []projectTask
	prize               projectPrize
}
type projectPrize struct{ Mastery, Training, Gold, Quantity int }
type projectTask struct {
	At, Role, Clue, Retry, Result string
	Options                       []string
	Correct                       int
}
type workBearing struct {
	Name      string `json:"name"`
	Progress  string `json:"progress"`
	Objective string `json:"objective"`
	NextSite  string `json:"next_site"`
}
type projectView struct {
	Route  *workBearing `json:"route,omitempty"`
	Title  string       `json:"title"`
	Need   string       `json:"need"`
	Reward string       `json:"reward"`
	Tasks  []workOrder  `json:"tasks,omitempty"`
}
type workOrder struct {
	place   fieldSite
	DX      float64  `json:"dx"`
	DZ      float64  `json:"dz"`
	ID      string   `json:"id"`
	Role    string   `json:"role"`
	Site    string   `json:"site"`
	Status  string   `json:"status,omitempty"`
	Clue    string   `json:"clue,omitempty"`
	Options []string `json:"options,omitempty"`
	Ready   bool     `json:"ready,omitempty"`
	Done    bool     `json:"done,omitempty"`
	Tracked bool     `json:"tracked,omitempty"`
}

func (f *fieldSession) readTownProjects(dir string, defs []storyDef) error {
	data, err := os.ReadFile(filepath.Join(dir, "field_town_projects.json"))
	if err != nil {
		return err
	}
	var book struct {
		projectPrize
		Towns map[string]*townProject
	}
	if err = json.Unmarshal(data, &book); err != nil {
		return err
	}
	if len(book.Towns) != len(defs) || book.Mastery < 1 || book.Training < 1 || book.Gold < 1 || book.Quantity < 1 {
		return fmt.Errorf("invalid town project book")
	}
	for i, d := range defs {
		p := book.Towns[d.ID]
		if p == nil || p.Title == "" || p.Need == "" || p.Finish == "" || len(p.Tasks) != 3 {
			return fmt.Errorf("invalid town project for %s", d.ID)
		}
		roles, locations := map[string]bool{}, map[string]bool{}
		for _, t := range p.Tasks {
			if f.roleOrder(t.Role) < 0 || roles[t.Role] || t.Clue == "" || t.Retry == "" || t.Result == "" ||
				len(t.Options) != 2 || t.Options[0] == "" || t.Options[1] == "" ||
				t.Options[0] == t.Options[1] || t.Correct < 1 || t.Correct > 2 {
				return fmt.Errorf("invalid assignment in %s", d.ID)
			}
			switch t.At {
			case "hall", "gallery", "1", "2", "3":
			default:
				return fmt.Errorf("invalid work site in %s", d.ID)
			}
			roles[t.Role] = true
			locations[t.At] = true
		}
		if len(locations) != 3 || !locations["hall"] || !locations["gallery"] {
			return fmt.Errorf("missing work site in %s", d.ID)
		}
		p.prize = book.projectPrize
		defs[i].Project = p
	}
	return nil
}

func (d storyDef) projectSite(at string) string {
	switch at {
	case "hall":
		return d.stepID(-2)
	case "gallery":
		return d.heritageID(3)
	case "bench":
		return "bench_" + d.ID
	default:
		return detourID(d.ID) + "_" + at
	}
}

func (f *fieldSession) crewStatus(role string, site fieldSite, here bool) (string, bool) {
	if role == "" {
		if f.Progress.Size != 3 {
			return "Bring all three roles", false
		}
		for i := range f.Progress.Size {
			if f.Progress.HP[i] <= 0 {
				return "Rest at the inn", false
			}
			if here && f.Members[i].dist(site.point) > 6 {
				return "Regroup at the bench", false
			}
		}
		return "", true
	}
	n := f.roleIndex(f.roleOrder(role))
	if n < 0 {
		return "Recruit a " + role, false
	}
	name := f.hero(f.Lineup[n]).Name
	if f.Progress.HP[n] <= 0 {
		return "Rest at the inn", false
	}
	if here && f.Members[n].dist(site.point) > 6 {
		return "Regroup with " + name, false
	}
	return name, true
}

func (f *fieldSession) projectOrder(d storyDef, role, at string) workOrder {
	site := f.place(d.projectSite(at))
	delta := site.sub(f.anchor())
	w := workOrder{place: site, DX: delta.X, DZ: delta.Z, ID: d.ID + ":" + at, Role: role, Site: site.Name}
	if role == "" {
		w.Role = "Team"
	}
	if f.done("town:" + w.ID) {
		w.Done = true
		return w
	}
	here := f.near(site)
	if f.inBattle() || f.Casting.Remaining > 0 {
		w.Status = "Busy"
		return w
	}
	w.Status, w.Ready = f.crewStatus(role, site, here)
	return w
}
func (f *fieldSession) projectFrame(d storyDef, frame *fieldFrame) {
	p := d.Project
	if p == nil {
		return
	}
	v := &projectView{Title: p.Title, Need: p.Need}
	frame.TownWork = v
	if f.done("town:" + d.ID + ":bench") {
		v.Need = p.Finish
		return
	}
	prize := p.prize
	v.Reward = fmt.Sprintf("Up to %d mastery each • Finish together for %s XP and either %d gold or %s ×%d.", prize.Mastery, d.Wayside.Trade, prize.Gold, f.material(d.Detour.Item).Name, prize.Quantity)
	complete := true
	for _, t := range p.Tasks {
		w := f.projectOrder(d, t.Role, t.At)
		complete = complete && w.Done
		if w.Done {
			w.Status = t.Result
		} else if w.Ready && f.near(w.place) {
			w.Clue = t.Clue
			w.Options = t.Options
		}
		v.Tasks = append(v.Tasks, w)
	}
	if complete {
		w := f.projectOrder(d, "", "bench")
		if w.Ready && f.near(w.place) {
			w.Clue = "Pool the work of your three specialists. Choose your payment."
			w.Options = []string{fmt.Sprintf("%d gold", prize.Gold), fmt.Sprintf("%s ×%d", f.material(d.Detour.Item).Name, prize.Quantity)}
		}
		v.Tasks = []workOrder{w}
	}
	// Show the actual bearing, never a "use:" order. A follow command
	// for the underlying site could start a different errand or puzzle.
	for i := range v.Tasks {
		w := &v.Tasks[i]
		if !w.Done && f.Marks["track:town:"+w.ID] > 0 {
			w.Tracked = true
			v.Route = &workBearing{Name: p.Title, Progress: w.Role, Objective: w.Site, NextSite: w.place.ID}
			break
		}
	}
	pinnedElsewhere := f.journalView().Pinned == fellowID(d.ID, 0) || f.Marks["track:town:"+d.ID+":visit"] > 0 || f.Marks["track:"+detourID(d.ID)] > 0
	for _, w := range v.Tasks {
		travel := w.place.routeEndsHere(f.path)
		arrived := len(f.path) == 0 && len(w.Options) > 0
		if v.Route == nil && !pinnedElsewhere && f.pending == "" && w.Ready && (travel || arrived) {
			v.Route = &workBearing{Name: p.Title, Progress: w.Role, Objective: w.Site, NextSite: w.place.ID}
		}
		if len(w.Options) > 0 {
			option := fieldOption{ID: "story:project:" + w.ID, Label: w.Role + " • Town project"}
			tracked := v.Route != nil && v.Route.NextSite == w.place.ID && !f.HideObjective && !strings.HasPrefix(f.journalView().Pinned, "rare_")
			defaultSite := len(frame.Nearby) > 0 && frame.Nearby[0].ID == w.place.ID
			if w.place.storyHost() && !defaultSite && (tracked || travel) {
				index := slices.IndexFunc(frame.Nearby, func(item fieldOption) bool { return item.ID == w.place.ID })
				if index > 0 {
					host := frame.Nearby[index]
					copy(frame.Nearby[1:index+1], frame.Nearby[:index])
					frame.Nearby[0] = host
					defaultSite = true
				}
			}
			if tracked && defaultSite && !w.place.storyHost() && f.investigationAt(w.place.ID) == nil {
				frame.Nearby = append([]fieldOption{option}, frame.Nearby...)
			} else if defaultSite && w.place.storyHost() {
				frame.Nearby = slices.Insert(frame.Nearby, 1, option)
			} else {
				frame.Nearby = append(frame.Nearby, option)
			}
		}
	}
}

func (f *fieldSession) clearProjectTrack(id string) bool {
	cleared := false
	for key := range f.Marks {
		if strings.HasPrefix(key, "track:town:"+id+":") {
			delete(f.Marks, key)
			cleared = true
		}
	}
	return cleared
}

func (f *fieldSession) trackProject(task string) bool {
	id := f.Visiting
	if id == "" || !strings.HasPrefix(task, id+":") {
		return false
	}
	var frame fieldFrame
	f.projectFrame(f.story(id), &frame)
	for _, w := range frame.TownWork.Tasks {
		if w.ID != task || w.Done {
			continue
		}
		f.clearProjectTrack(id)
		if f.Marks == nil {
			f.Marks = map[string]int{}
		}
		delete(f.Marks, "track:"+detourID(id))
		delete(f.Marks, "track:"+fellowID(id, 0))
		delete(f.Marks, "track:"+rarePrefix+id)
		f.Marks["track:town:"+task] = 1
		f.HideObjective = false
		f.dirty = true
		f.Progress.Message = "Tracking " + w.Site + " · " + w.Role
		return true
	}
	return false
}

func (f *fieldSession) availableProject(id string) (workOrder, bool) {
	if f.Visiting == "" || f.pending != "" || f.inBattle() || f.Rescue.Active || f.Progress.HP[f.Leader] <= 0 {
		return workOrder{}, false
	}
	var frame fieldFrame
	f.projectFrame(f.story(f.Visiting), &frame)
	if frame.TownWork != nil {
		for _, w := range frame.TownWork.Tasks {
			if w.ID == id && w.Ready && !w.Done && len(w.Options) == 2 {
				return w, true
			}
		}
	}
	return workOrder{}, false
}

func (f *fieldSession) openProject(id string) bool {
	w, ok := f.availableProject(id)
	if !ok {
		return false
	}
	f.path = nil
	f.openStoryChoice(w.place.ID)
	f.meeting.project = id
	return true
}

func (f *fieldSession) projectCard() *councilCard {
	m := f.meeting
	if f.Visiting == "" || !strings.HasPrefix(m.project, f.Visiting+":") || !f.near(f.place(m.storySite)) || f.inBattle() {
		return nil
	}
	if m.paid != nil {
		return m.paid
	}
	w, ok := f.availableProject(m.project)
	if !ok {
		return nil
	}
	d := f.story(f.Visiting)
	prefix := "project:" + w.ID + ":"
	card := &councilCard{
		HeroID: d.ID, Name: d.Project.Title, Quest: w.Site, Place: w.Role,
		Clue: d.Project.Need, Question: w.Clue, Response: m.puzzleHint, Dismiss: prefix + "close",
	}
	if w.Status != "" {
		card.Place += " · " + w.Status
	}
	for i, label := range w.Options {
		card.Replies = append(card.Replies, answer{ID: prefix + strconv.Itoa(i+1), Label: label})
	}
	return card
}

func (f *fieldSession) projectReply(card *councilCard, action string) {
	for _, option := range card.Replies {
		if action != "reply:"+option.ID || !f.projectAction(strings.TrimPrefix(option.ID, "project:")) {
			continue
		}
		card.Solved = true
		card.Replies = []answer{}
		card.Question = ""
		card.Response = f.Progress.Message
		card.Clue = ""
		var frame fieldFrame
		f.projectFrame(f.story(f.Visiting), &frame)
		if len(frame.TownWork.Tasks) == 0 {
			card.Reward = f.Recent[0].Loot
			if f.Recent[0].Gold > 0 {
				card.Reward += fmt.Sprintf(" · %d gold", f.Recent[0].Gold)
			}
		} else {
			for _, next := range frame.TownWork.Tasks {
				if !next.Done {
					card.Replies = []answer{{ID: "track:town:" + next.ID, Label: "Track " + next.Site}}
					card.FollowUp = fmt.Sprintf("Next · %s · %s · %.0f m", next.Role, next.Site, math.Ceil(next.place.dist(f.anchor())))
					if !next.Ready {
						card.FollowUp += "\n" + next.Status
					}
					break
				}
			}
		}
		f.meeting.paid = card
		return
	}
}

func (f *fieldSession) projectAction(action string) bool {
	key, verb, ok := strings.Cut(action, ":")
	if !ok || key == "" || key != f.Visiting {
		return false
	}
	d := f.story(key)
	at, choice, ok := strings.Cut(verb, ":")
	if !ok || d.Project == nil || (choice != "1" && choice != "2") {
		return false
	}
	if w, available := f.availableProject(key + ":" + at); available {
		n := int(choice[0] - '0')
		if at == "bench" {
			f.finishTownProject(d, n)
		} else {
			for _, t := range d.Project.Tasks {
				if t.At != at {
					continue
				}
				if t.Correct != n {
					f.Progress.Message = "Try again • " + t.Retry
					if f.meeting.project == w.ID {
						f.meeting.puzzleHint = t.Retry
					}
					return false
				}
				id := f.Lineup[f.roleIndex(f.roleOrder(w.Role))]
				before := f.Masteries[id].XP
				f.gainMastery(id, d.Project.prize.Mastery)
				f.Progress.Message = f.hero(id).Name + " • " + t.Result
				if earned := f.Masteries[id].XP - before; earned > 0 {
					f.Progress.Message += fmt.Sprintf(" • +%d mastery", earned)
				}
			}
		}
		delete(f.Marks, "track:town:"+w.ID)
		f.questItem("done:town:"+w.ID, 1)
		f.events = append(f.events, fieldEvent{Kind: "chime", Target: w.place.ID})
		return true
	}
	return false
}
func (f *fieldSession) finishTownProject(d storyDef, choice int) {
	prize := d.Project.prize
	trade := d.Wayside.Trade
	xp := f.practice(trade, prize.Training)
	result := fmt.Sprintf("+%d %s XP", xp, trade)
	gold := 0
	if choice == 1 {
		gold = prize.Gold
		f.Gold += gold
	} else {
		f.give(d.Detour.Item, prize.Quantity)
		result += fmt.Sprintf(" • %s ×%d", f.material(d.Detour.Item).Name, prize.Quantity)
	}
	f.receipt(d.Project.Title, 0, gold, result, "")
	f.Progress.Message = d.Project.Finish
}

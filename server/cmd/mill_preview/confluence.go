package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type frontierStep struct {
	Assist, Cargo                                       string
	Relief                                              int
	Spawn                                               []string
	ID, Objective, Text, Patrol, Enemy, Rescue, Salvage string
	Wardens                                             []string
	Seconds                                             float64
	Checkpoint, Repair, Elite, Escort, Forge, Keepsake  bool
}
type rescuePlan struct {
	WardenNames map[string]string
	Boundary    int
	Return      reckoningPlan
	Name, Intro string
	Reward      fieldItem
	Gold, XP    int
	Stages      []frontierStep
}
type rescueState struct {
	Follower  crewPlace
	Reckoning bool
	Clears    int
	Index     int
	Active    bool
	Channel   float64
	Secured   map[string]bool
}
type rescueView struct {
	Crew           *crewDuty `json:"crew,omitempty"`
	NextExpedition bool      `json:"next_expedition,omitempty"`
	Active         bool      `json:"active"`
	Available      bool      `json:"available"`
	Done           bool      `json:"done"`
	Stage          int       `json:"stage"`
	Rescued        []string  `json:"rescued"`
	Repaired       []string  `json:"repaired"`
	Escort         string    `json:"escort"`
	Checkpoint     string    `json:"checkpoint"`
	NextSite       string    `json:"next_site"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Objective      string    `json:"objective"`
	Reward         string    `json:"reward"`
	Progress       string    `json:"progress"`
	Action         string    `json:"action"`
	Label          string    `json:"label"`
}

// Only the patrols confronting the current expedition objective are live.
// Cleared patrols stay cleared across a defeat or a trip back to the Vale.
func (f *fieldSession) initConfluence(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "field_confluence.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &f.rescue); err != nil {
		return err
	}
	if len(f.rescue.Stages) == 0 || f.rescue.Reward.ID == "" || f.place("cf00").Kind != "frontier" {
		return errors.New("incomplete Confluence expedition")
	}
	if err := f.checkTidePrizes(); err != nil {
		return err
	}
	f.rescue.Boundary = len(f.rescue.Stages)
	f.rescue.Stages = append(f.rescue.Stages, f.rescue.Return.Stages...)
	for stageIndex, s := range f.rescue.Stages {
		if f.place(s.ID).Kind != "frontier" || s.Objective == "" {
			return fmt.Errorf("missing Confluence stage %q", s.ID)
		}
		if s.Escort && (f.material(s.Cargo).ID == "" || s.Assist == "" || s.Relief < 1 || s.Patrol == "") {
			return fmt.Errorf("invalid escort %s", s.ID)
		}
		if s.Patrol == "" {
			continue
		}
		e := f.foe(s.Patrol)
		if e == nil {
			return fmt.Errorf("missing Confluence enemy %q", s.Patrol)
		}
		e.Name = s.Enemy
		if s.Elite {
			e.MaxHP += 400
		}
		for _, id := range s.Wardens {
			ward := f.foe(id)
			if ward == nil {
				return fmt.Errorf("missing Confluence warden %q", id)
			}
			if name := strings.TrimSpace(f.rescue.WardenNames[id]); name != "" {
				ward.Name = name
			} else if stageIndex < f.rescue.Boundary {
				return fmt.Errorf("unnamed Confluence warden %q", id)
			}
		}
	}
	for i := range f.Foes {
		if strings.HasPrefix(f.Foes[i].ID, "cf_") {
			f.Foes[i].HP = 0
		}
	}
	return nil
}
func (f *fieldSession) frontierStage() frontierStep {
	if f.Rescue.Index < 0 || f.Rescue.Index >= len(f.rescue.Stages) || !f.Rescue.Reckoning && f.Rescue.Index >= f.rescue.Boundary {
		return frontierStep{}
	}
	return f.rescue.Stages[f.Rescue.Index]
}
func (f *fieldSession) frontierAvailable() bool {
	return f.Progress.Size == 3 && f.Progress.BossWins > 0
}
func (f *fieldSession) frontierCheckpoint() string {
	start := 0
	if f.Rescue.Index >= f.rescue.Boundary {
		start = f.rescue.Boundary
	}
	for i := f.Rescue.Index - 1; i >= start; i-- {
		if s := f.rescue.Stages[i]; s.Checkpoint {
			return s.ID
		}
	}
	return f.rescue.Stages[start].ID
}
func (f *fieldSession) deployFrontier() {
	s := f.frontierStage()
	for i := range f.Foes {
		e := &f.Foes[i]
		if !strings.HasPrefix(e.ID, "cf_") {
			continue
		}
		e.endWindup()
		e.Chasing = false
		e.HP = 0
		if !f.Rescue.Active || f.Rescue.Secured[e.ID] || e.ID != s.Patrol && !slices.Contains(s.Wardens, e.ID) {
			continue
		}
		e.MaxHP = f.tideMax(*e, f.Rescue)
		e.disengage()
		e.Returning = false
		e.Status = "Patrol"
		e.Respawn = 0
		e.point = f.world.Patrols[i].point
	}
}
func (f *fieldSession) frontierAction(action string) {
	if strings.HasPrefix(action, "frontier:crew:") {
		f.directCrew(action)
		return
	}
	if action == "frontier:leave" && f.Rescue.Active {
		for _, e := range f.Foes {
			if e.Chasing {
				f.Progress.Message = "Escape the fight or use Recall."
				return
			}
		}
		f.exitFrontier()
		return
	}
	if action == "frontier:reckoning" && f.beginReturn() {
		action = "frontier:go"
	} else if f.Rescue.Index >= f.rescue.Boundary {
		f.Progress.Message = "Choose the return voyage at camp with three heroes."
		return
	}
	if action != "frontier:go" || !f.frontierAvailable() || !f.canSwap() || f.frontierStage().ID == "" {
		f.Progress.Message = "Return to camp with three heroes after defeating the Queen."
		return
	}
	if f.Rescue.Secured == nil {
		f.Rescue.Secured = map[string]bool{}
	}
	f.Rescue.Active = true
	f.resetActions()
	f.warp(f.place(f.frontierCheckpoint()).point)
	f.deployFrontier()
	f.Progress.Message = f.archiveObjective(f.frontierStage())
}
func (f *fieldSession) exitFrontier() {
	f.Rescue.Follower = crewPlace{}
	f.Rescue.Active = false
	f.Rescue.Channel = 0
	f.deployFrontier()
	f.resetActions()
	f.warp(f.rules.Spawn)
	f.Progress.Message = "Back at camp • Rescue progress saved."
}
func (f *fieldSession) archiveObjective(s frontierStep) string {
	if !f.Rescue.Reckoning && f.Rescue.Active && len(s.Wardens) > 0 {
		var names []string
		for _, id := range s.Wardens {
			if !f.Rescue.Secured[id] {
				names = append(names, f.foe(id).Name)
			}
		}
		if len(names) > 0 {
			return "Defeat the " + strings.Join(names, " and ")
		}
	}
	return s.Objective
}
func (f *fieldSession) frontierWard() string {
	for _, id := range f.frontierStage().Wardens {
		if !f.Rescue.Secured[id] {
			return id
		}
	}
	return ""
}
func (f *fieldSession) frontierOpponent(goal frontierStep) string {
	if ward := f.frontierWard(); ward != "" {
		return ward
	}
	if !f.Rescue.Secured[goal.Patrol] {
		return goal.Patrol
	}
	return ""
}

// Keep the site on the map while its action is already in progress. A
// different target, a blocked path or a distant foe still needs Engage.
func (f *fieldSession) frontierBusy(site fieldSite, focus *focusReadout) bool {
	if site.Kind != "frontier" || !f.Rescue.Active || site.ID == "cf00" {
		return false
	}
	goal := f.frontierStage()
	if goal.ID != site.ID {
		return false
	}
	if f.Rescue.Channel > 0 {
		return true
	}
	if focus == nil || !focus.Clear || focus.Distance > focus.Reach || f.frontierOpponent(goal) != f.Target {
		return false
	}
	e := f.foe(f.Target)
	return e != nil && e.Chasing
}

func (f *fieldSession) frontierSite(s fieldSite) bool {
	if s.Kind != "frontier" {
		return false
	}
	if !f.Rescue.Active {
		return true
	}
	if s.ID == "cf00" {
		f.exitFrontier()
		return true
	}
	goal := f.frontierStage()
	if s.ID != goal.ID {
		f.Progress.Message = f.archiveObjective(goal)
		return true
	}
	if id := f.frontierOpponent(goal); id != "" {
		f.engage(id)
		return true
	}
	if goal.Escort && f.Rescue.Follower.Stage == goal.ID && (f.Rescue.Follower.dist(s.point) > 5 || !f.mesh.clear(f.Rescue.Follower.point, s.point)) {
		f.Progress.Message = "Wait for your escort to arrive."
		return true
	}
	if goal.Seconds > 0 {
		f.Rescue.Channel = goal.Seconds
		f.Progress.Message = f.archiveObjective(goal)
	} else {
		f.advanceFrontier()
	}
	return true
}
func (f *fieldSession) frontierTick(dt float64) {
	if f.Rescue.Active {
		f.walkCrew(dt)
	}
	if f.Rescue.Channel <= 0 {
		return
	}
	goal := f.frontierStage()
	if !f.near(f.place(goal.ID)) || f.direction != (point{}) || len(f.path) > 0 || f.Casting.Remaining > 0 {
		f.Rescue.Channel = 0
		f.Progress.Message = "Interrupted • Try again."
		return
	}
	f.Rescue.Channel -= dt
	if f.Rescue.Channel <= 0 {
		f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: goal.ID, Kind: "gather"})
		f.advanceFrontier()
	}
}
func (f *fieldSession) advanceFrontier() {
	s := f.frontierStage()
	f.Rescue.Index++
	f.Rescue.Channel = 0
	// Story supplies come from the preceding objectives. No vendor purchases
	// or repeat harvests are required to rebuild the bridge.
	if s.Salvage != "" {
		f.practice("Mining", 2)
	}
	if s.Forge {
		f.practice("Blacksmithing", 3)
	}
	if s.Keepsake {
		f.give(f.rescue.Reward.ID, 1)
	}
	if s.Checkpoint {
		for i := range f.Progress.Size {
			f.Progress.HP[i] = f.member(f.Progress, i).MaxHP
			f.Mana[i] = 100
			f.Members[i] = f.anchor()
		}
	}
	if f.Rescue.Index >= len(f.rescue.Stages) {
		f.finishReturn()
		return
	}
	if !f.Rescue.Reckoning && f.Rescue.Index == f.rescue.Boundary {
		f.exitFrontier()
		xp := f.questXP(10, f.rescue.XP)
		f.awardXP(xp)
		f.Gold += f.rescue.Gold
		f.receipt(f.rescue.Name, xp, f.rescue.Gold, f.rescue.Reward.Name)
		f.Progress.Message = fmt.Sprintf("%s • +%d XP • +%d gold", s.Text, xp, f.rescue.Gold)
	} else {
		f.deployFrontier()
		f.Progress.Message = s.Text
		if s.Escort && f.Marks["haul:"+s.ID] > 0 {
			f.give(s.Cargo, 1)
			prize := f.material(s.Cargo).Name
			f.receipt(s.Objective, 0, 0, prize)
			f.Progress.Message += " • " + prize
		}
	}
	f.dirty = true
}

func (f *fieldSession) frontierFrame(v *fieldFrame) {
	plan := f.rescue
	s := f.frontierStage()
	r := rescueView{
		Active: f.Rescue.Active, Available: f.frontierAvailable(), Done: s.ID == "",
		Stage: min(len(plan.Stages), f.Rescue.Index+1), Name: plan.Name,
		Description: plan.Intro, Objective: s.Objective, Reward: plan.Reward.Name + " • +1 mana/sec",
		NextSite: s.ID, Checkpoint: f.frontierCheckpoint(), Rescued: []string{}, Repaired: []string{},
		Progress: fmt.Sprintf("%d / %d", f.Rescue.Index, plan.Boundary),
	}
	escort := ""
	for _, prev := range plan.Stages[:f.Rescue.Index] {
		r.Description = prev.Text
		if prev.Rescue != "" {
			r.Rescued = append(r.Rescued, prev.ID)
			escort = prev.Rescue
		}
		if prev.Repair {
			r.Repaired = append(r.Repaired, prev.ID)
		}
	}
	if f.count(plan.Reward.ID) > 0 {
		v.Inventory = append(v.Inventory, plan.Reward)
		v.Boons = append(v.Boons, plan.Reward.Name)
	}
	if f.Rescue.Index >= plan.Boundary {
		f.returnCard(&r)
	}
	switch {
	case r.NextExpedition:
	case r.Done:
		r.Objective = "All three crews returned."
	case r.Active:
		if s.Escort {
			r.Escort = escort
			r.Crew = f.crewDuty(s)
		}
		if !f.Rescue.Reckoning {
			r.Objective = f.archiveObjective(s)
		}
		if f.Rescue.Channel > 0 {
			v.fieldCast = fieldCast{s.Objective, f.Rescue.Channel, s.Seconds}
			v.Gathering = s.ID
		}
		v.Objective = r.Objective
		r.Action = "use:" + s.ID
		r.Label = "Track objective"
		v.Story = storyCard{Level: 10, ID: "confluence", Name: r.Name, Objective: r.Objective, Description: r.Description, Progress: r.Progress, Label: r.Label, Action: r.Action}
	case !r.Available:
		r.Objective = "Defeat the Belfry Queen and assemble three heroes."
	case f.canSwap():
		r.Action = "frontier:go"
		r.Label = "Begin rescue"
		if f.Rescue.Index > 0 {
			r.Label = "Resume rescue"
		}
	default:
		r.Action = "use:camp"
		r.Label = "Return to camp"
	}
	v.Frontier = r
}

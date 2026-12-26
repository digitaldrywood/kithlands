package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type frontierStep struct {
	Pilot, Bell                                                              bool
	Assist, Cargo, Prompt                                                    string
	Relief                                                                   int
	Spawn                                                                    []string
	ID, Objective, Text, FollowUp, Aftermath, Patrol, Enemy, Rescue, Salvage string
	Wardens                                                                  []string
	Seconds                                                                  float64
	Checkpoint, Repair, Elite, Escort, Forge, Keepsake                       bool
}
type rescuePlan struct {
	elitePhases []fieldPhase
	WardenNames map[string]string
	Boundary    int
	Return      reckoningPlan
	Name, Intro string
	Reward      fieldItem
	Gold, XP    int
	Stages      []frontierStep
}
type rescueState struct {
	Booked    bool
	Ready     bool
	Follower  crewPlace
	Reckoning bool
	Clears    int
	Index     int
	Active    bool
	Channel   float64
	Secured   map[string]bool
}
type rescueView struct {
	Pilot          *point    `json:"pilot,omitempty"`
	Bell           bool      `json:"bell,omitempty"`
	Level          int       `json:"level"`
	Offer          bool      `json:"offer"`
	Accepted       bool      `json:"accepted"`
	Cancel         string    `json:"cancel,omitempty"`
	Crew           *crewDuty `json:"crew,omitempty"`
	Replay         bool      `json:"replay,omitempty"`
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
	Aftermath      bool      `json:"aftermath,omitempty"`
	Work           string    `json:"work,omitempty"`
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
	if len(f.rescue.Stages) == 0 || f.rescue.WardenNames == nil || f.rescue.Reward.ID == "" || f.place("cf00").Kind != "frontier" {
		return errors.New("incomplete Confluence expedition")
	}
	if err := f.checkTidePrizes(); err != nil {
		return err
	}
	f.rescue.elitePhases = slices.Clone(f.rules.Foes["boss"].Phases)
	for i := range f.rescue.elitePhases {
		f.rescue.elitePhases[i].Release = ""
		f.rescue.elitePhases[i].Impact = 0
		f.rescue.elitePhases[i].WoundOnHit = false
		f.rescue.elitePhases[i].Rebound = ""
	}
	f.rescue.Boundary = len(f.rescue.Stages)
	f.rescue.Stages = append(f.rescue.Stages, f.rescue.Return.Stages...)
	for stageIndex, s := range f.rescue.Stages {
		if f.place(s.ID).Kind != "frontier" || s.Objective == "" || (stageIndex < f.rescue.Boundary && strings.TrimSpace(s.Prompt) == "") {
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
			f.rescue.WardenNames[id] = ward.Name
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
	if f.Rescue.Reckoning {
		return f.voyageStep(f.Rescue.Index - f.rescue.Boundary)
	}
	return f.rescue.Stages[f.Rescue.Index]
}
func (f *fieldSession) defeatedQueen() bool {
	return f.Marks["kill:boss"] > 0 || f.done("queen") || f.Replays > 0 || f.Replay != nil
}

func (f *fieldSession) frontierAvailable() bool {
	if f.Progress.Size != 3 || f.Progress.BossWins == 0 {
		return false
	}
	return f.defeatedQueen() || f.Rescue.Booked || f.unstartedTrip() != "rescue"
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
		f.applyTide(e, f.Rescue)
		e.disengage()
		e.Returning = false
		e.Status = "Patrol"
		e.Respawn = 0
		e.point = f.world.Patrols[i].point
	}
}
func (f *fieldSession) unstartedTrip() string {
	r := f.Rescue
	if r.Active || r.Reckoning {
		return ""
	}
	if r.Index == 0 && r.Secured == nil {
		return "rescue"
	}
	if r.Index == f.rescue.Boundary {
		return "voyage"
	}
	return ""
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
	trip := f.unstartedTrip()
	if trip != "" {
		if action == "frontier:cancel:"+trip && f.Rescue.Booked {
			f.Rescue.Booked = false
			f.dirty = true
			f.Progress.Message = "Trip cancelled. You can accept it again at camp."
			return
		}
		if !f.Rescue.Booked {
			if action == "frontier:accept:"+trip && f.frontierAvailable() && f.canSwap() {
				f.Rescue.Booked = true
				f.dirty = true
				f.Progress.Message = "Quest accepted. Depart from the Rescue tab when ready."
			}
			return
		}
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
	f.Rescue.Booked = false
	f.Rescue.Active = true
	f.dirty = true
	f.resetActions()
	f.warpInFormation(f.place(f.frontierCheckpoint()).point)
	f.deployFrontier()
	f.Progress.Message = f.archiveObjective(f.frontierStage())
}
func (f *fieldSession) exitFrontier() {
	f.Rescue.Follower = crewPlace{}
	f.Rescue.Active = false
	f.Rescue.Channel = 0
	f.deployFrontier()
	f.resetActions()
	camp := f.place("camp")
	if d := camp.dist(f.rules.Spawn); d > 0 {
		f.Facing = f.rules.Spawn.sub(camp.point).mul(1 / d)
	}
	f.warpInFormation(f.rules.Spawn)
	f.Progress.Message = "Back at camp • Rescue progress saved."
}
func (f *fieldSession) archiveObjective(s frontierStep) string {
	if f.Rescue.Ready {
		return f.landingObjective()
	}
	if len(s.Wardens) > 0 {
		var names []string
		for _, id := range s.Wardens {
			if !f.Rescue.Secured[id] {
				names = append(names, f.rescue.WardenNames[id])
			}
		}
		if len(names) > 0 {
			if f.Rescue.Reckoning {
				return fmt.Sprintf("Break ward %d/%d • %s", len(s.Wardens)-len(names), len(s.Wardens), names[0])
			}
			return "Defeat the " + strings.Join(names, " and ")
		}
	}
	if s.FollowUp != "" && f.Rescue.Secured[s.Patrol] {
		return s.FollowUp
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

func (f *fieldSession) waitingForCrew(goal frontierStep) bool {
	crew := f.Rescue.Follower
	if !(goal.Escort || goal.Bell) || crew.Stage != goal.ID {
		return false
	}
	at := f.place(goal.ID).point
	return crew.dist(at) > 5 || !f.mesh.clear(crew.point, at)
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
	if f.Rescue.Ready {
		f.openLanding()
		return true
	}
	if f.waitingForCrew(goal) {
		f.Progress.Message = "Wait for your escort to arrive."
		return true
	}
	if f.Rescue.Channel > 0 {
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
func (s frontierStep) work() string {
	switch {
	case s.Forge:
		return "forge"
	case s.Keepsake:
		return "craft"
	case s.Salvage != "":
		return "mine"
	}
	return ""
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
		f.events = append(f.events, fieldEvent{Actor: strconv.Itoa(f.Leader), Target: goal.ID, Kind: "gather", Label: goal.work()})
		f.advanceFrontier()
	}
}
func (f *fieldSession) advanceFrontier() {
	s := f.frontierStage()
	if f.Rescue.Ready || s.ID == "" {
		return
	}
	if f.Rescue.Index+1 == len(f.rescue.Stages) || !f.Rescue.Reckoning && f.Rescue.Index+1 == f.rescue.Boundary {
		f.Rescue.Channel = 0
		f.Rescue.Ready = true
		f.Progress.Message = s.Text
		f.openLanding()
		f.dirty = true
		return
	}
	f.Rescue.Index++
	if s.Pilot && f.frontierStage().Bell {
		f.Rescue.Follower = crewPlace{f.pilotLanding(s), f.frontierStage().ID}
	}
	f.Rescue.Channel = 0
	// Story supplies come from the preceding objectives. No vendor purchases
	// or repeat harvests are required to rebuild the bridge.
	if s.Salvage != "" {
		f.practice("Mining", 2)
	}
	if s.Forge {
		f.practice("Blacksmithing", 3)
	}
	if s.Checkpoint {
		for i := range f.Progress.Size {
			if i != f.Leader && (f.Progress.HP[i] <= 0 || f.Members[i].dist(f.anchor()) > formationTether) {
				f.Members[i] = f.crewStart()
			}
			f.Progress.HP[i] = f.member(f.Progress, i).MaxHP
			f.Mana[i] = 100
		}
	}
	f.deployFrontier()
	f.Progress.Message = s.Text
	if s.Keepsake {
		f.give(f.rescue.Reward.ID, 1)
		f.receipt(s.Objective, 0, 0, f.rescue.Reward.Name, "")
		f.Progress.Message = f.rescue.Reward.Name + " active • +1 mana/s for every hero"
	}
	if s.Escort && f.Marks["haul:"+s.ID] > 0 {
		f.give(s.Cargo, 1)
		prize := f.material(s.Cargo).Name
		f.receipt(s.Objective, 0, 0, prize, "")
		f.Progress.Message += " • " + prize
	}
	f.dirty = true
}

func (f *fieldSession) landingObjective() string {
	return "Claim at " + f.place(f.frontierStage().ID).Name
}

func (f *fieldSession) openLanding() {
	site := f.place(f.frontierStage().ID)
	if !f.Rescue.Active || !f.Rescue.Ready || !f.near(site) || f.inBattle() {
		return
	}
	f.meeting = questMeeting{landing: true}
	f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
}

func (f *fieldSession) landingCard() *councilCard {
	s := f.frontierStage()
	if !f.meeting.landing || !f.Rescue.Active || !f.Rescue.Ready || f.inBattle() || !f.near(f.place(s.ID)) {
		return nil
	}
	plan := &f.rescue
	details := &errandDetails{Status: "ready", Level: 10, XP: f.questXP(10, plan.XP), Gold: plan.Gold, Count: plan.Boundary, Goal: plan.Boundary}
	card := &councilCard{HeroID: f.Lineup[f.Leader], Name: f.place(s.ID).Name, Quest: plan.Name, Clue: s.Text, Question: "Collect your reward and return to camp.", Errand: details}
	if !f.Rescue.Reckoning {
		card.Replies = []answer{{ID: "frontier:claim", Label: "Claim & return to camp"}}
		return card
	}
	b := &plan.Return
	card.Quest = b.TierNames[f.tideIndex(f.Rescue)]
	card.Question = "Choose one ring. Changes compare against each hero’s gear."
	details.Level = b.Tiers[f.tideIndex(f.Rescue)].Level
	details.XP, details.Gold = f.questXP(details.Level, b.XP), b.Gold
	details.Count, details.Goal = len(b.Stages), len(b.Stages)
	for i := range b.Rewards {
		prize := b.Rewards[(f.Rescue.Clears+i)%len(b.Rewards)]
		g := f.tideRing(prize)
		summary := fmt.Sprintf("%s · %s · %s · Lv %d", g.Role, g.Rarity, f.slotLabel(g.Slot), g.Minimum)
		comparison := f.requirement(g)
		if id := f.wearer(g); id != "" {
			hero := f.hero(id)
			summary = hero.Name + " · " + summary
			if comparison == "" {
				kit := f.rewardLoadout(hero)
				comparison = rewardComparison(f.comparison(g, &kit))
			}
		}
		details.Choices = append(details.Choices, errandChoice{ID: prize.Base, Name: g.Name, Icon: g.Icon, Summary: summary, Comparison: comparison})
		card.Replies = append(card.Replies, answer{ID: "frontier:claim:" + prize.Base, Label: "Claim & return to camp"})
	}
	return card
}

func (f *fieldSession) claimLanding(action string) {
	if f.landingCard() == nil {
		return
	}
	if f.Rescue.Reckoning {
		for _, prize := range f.rescue.Return.Rewards {
			if action == "reply:frontier:claim:"+prize.Base {
				f.Rescue.Ready = false
				f.finishReturn(prize)
				return
			}
		}
		return
	}
	if action != "reply:frontier:claim" {
		return
	}
	s := f.frontierStage()
	f.Rescue.Ready = false
	f.Rescue.Index++
	f.exitFrontier()
	xp, training := f.awardQuestXP(10, f.rescue.XP)
	f.Gold += f.rescue.Gold
	f.receipt(f.rescue.Name, xp, f.rescue.Gold, "", training)
	f.Progress.Message = fmt.Sprintf("%s • +%d XP • +%d gold", s.Text, xp, f.rescue.Gold)
}

func (f *fieldSession) frontierPrompt(s frontierStep) string {
	if id := f.frontierOpponent(s); id != "" {
		if enemy := f.foe(id); enemy != nil {
			return "Engage " + enemy.Name
		}
		return "Engage guard"
	}
	switch {
	case f.Rescue.Ready:
		return "Review reward"
	case f.waitingForCrew(s):
		return fmt.Sprintf("Wait for crew · %.0f m", math.Ceil(f.Rescue.Follower.dist(f.place(s.ID).point)))
	case s.Prompt != "":
		return s.Prompt
	case s.Bell:
		return "Ring bell"
	case s.Seconds > 0:
		return "Start task"
	default:
		return "Continue voyage"
	}
}

func (f *fieldSession) frontierFrame(v *fieldFrame) {
	plan := f.rescue
	s := f.frontierStage()
	r := rescueView{
		Level:  10,
		Active: f.Rescue.Active, Available: f.frontierAvailable(), Done: s.ID == "",
		Stage: min(len(plan.Stages), f.Rescue.Index+1), Name: plan.Name,
		Description: plan.Intro, Objective: s.Objective, Reward: f.journalPrize(10, plan.XP, plan.Gold, ""),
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
	} else {
		r.Reward = plan.Reward.Name + " • +1 mana/sec • " + r.Reward
	}
	if f.Rescue.Index >= plan.Boundary {
		f.returnCard(&r)
	}
	if s.Aftermath != "" && f.Rescue.Secured[s.Patrol] {
		r.Aftermath = r.Active
		r.Description = s.Aftermath
	}
	switch {
	case r.NextExpedition:
	case r.Done:
		r.Objective = "All three crews returned."
	case r.Active:
		if s.Pilot && (s.Bell || f.Rescue.Secured[s.Patrol]) {
			p := f.pilotLanding(s)
			if s.Bell {
				r.Bell = true
				p = f.Rescue.Follower.point
				if f.Rescue.Follower.Stage != s.ID {
					p = f.crewStart()
				}
			}
			r.Pilot = &p
		}
		if s.Escort {
			r.Escort = escort
			r.Crew = f.crewDuty(s)
		}
		r.Objective = f.archiveObjective(s)
		if f.Rescue.Channel > 0 {
			v.fieldCast = fieldCast{r.Objective, f.Rescue.Channel, s.Seconds}
			v.Gathering = s.ID
			r.Work = s.work()
		}
		if f.Rescue.Ready {
			r.Description = s.Text
			r.Progress = "Ready to turn in"
		}
		v.Objective = r.Objective
		r.Action = "use:" + s.ID
		r.Label = "Track objective"
		if slices.ContainsFunc(v.Nearby, func(option fieldOption) bool { return option.ID == s.ID }) {
			r.Label = f.frontierPrompt(s)
		}
		v.Story = storyCard{Level: r.Level, ID: "confluence", Name: r.Name, Objective: r.Objective, Description: r.Description, Progress: r.Progress, Label: r.Label, Action: r.Action}
	case !r.Available:
		r.Objective = "Defeat the Belfry Queen and assemble three heroes."
	case f.canSwap():
		r.Action = "frontier:go"
		r.Label = "Depart for Crownwater"
		if f.Rescue.Index > 0 {
			r.Label = "Resume rescue"
		}
	default:
		r.Action = "use:camp"
		r.Label = "Return to camp"
	}
	trip := f.unstartedTrip()
	if !r.Active && trip == "" && s.ID != "" {
		r.NextSite = ""
		next := f.archiveObjective(s)
		if f.Rescue.Ready {
			r.Progress = "Ready to turn in"
			r.Description = s.Text
		}
		if !r.Available || r.Action == "use:camp" {
			r.Description = "Next: " + next + "\n" + r.Description
			if r.Available {
				r.Objective = "Return to camp to resume."
			}
		} else {
			r.Objective = r.Label + " • " + next
		}
	}
	r.Accepted = trip == "" || f.Rescue.Booked
	if r.Available && !r.Accepted {
		r.Offer = true
		r.Objective = "Quest available • Return to camp to accept."
		if f.canSwap() {
			r.Objective = "Quest available • Open the Rescue tab to accept."
			r.Action = "frontier:accept:" + trip
			r.Label = "Accept quest"
			if r.Replay {
				r.Label = "Accept replay"
				r.Objective = "Story complete • Optional replay in the Rescue tab."
			}
		} else if r.Replay {
			r.Objective = "Story complete • Replay available at camp."
		}
	}
	if f.Rescue.Booked {
		r.Cancel = "frontier:cancel:" + trip
		if r.Available {
			r.Objective = "Accepted • Return to camp to depart."
			if f.canSwap() {
				r.Objective = "Accepted • Open the Rescue tab to depart."
			}
		}
	}
	v.Frontier = r
}

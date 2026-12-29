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

// A local expedition may be put aside and resumed without changing a
// numbered story objective. Its travelling partner has a real nav position.
type fellowshipDef struct {
	RetiredFloors                      []fieldRect `json:"retired_floors"`
	PreviousTitle                      string      `json:"previous_title"`
	home                               point
	Name, Model, Title, Clue, Question string
	Level, XP, Gold, Quantity          int
	Paths                              []fellowPath
	Rings                              map[int]point
}
type fellowPath struct {
	Label, Gift, Outcome, Dispatch, Reunion string
	Stops                                   []fellowStop
	Extra                                   int
}
type fellowStop struct {
	At                                       int
	Mode, Action, Note, Retry, Miss, Station string
	Sources                                  []guideSupply
}
type guideSupply struct {
	At                 int
	Kind, Name, Action string
}
type guideSourceView struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Name string `json:"name"`
}

const (
	guideSignalStart = 3.5
	guideSignalCycle = 6.0
)

type fellowshipRun struct {
	Guide                  point
	Path, Stage            int
	Paused, Retry, Pending bool
	Seconds                float64
	Deadline               float64 `json:",omitempty"`
	DeferDetour            bool    `json:",omitempty"`
	Gather                 bool    `json:",omitempty"`
	SecondFirst            bool    `json:",omitempty"`
	Collected              uint8   `json:",omitempty"`
}
type fellowshipView struct {
	Station   string            `json:"station,omitempty"`
	Pickup    string            `json:"pickup,omitempty"`
	Returning bool              `json:"returning,omitempty"`
	Guide     point             `json:"guide"`
	Name      string            `json:"name"`
	Title     string            `json:"title"`
	Visit     string            `json:"visit"`
	Result    string            `json:"result,omitempty"`
	Reward    string            `json:"reward,omitempty"`
	Sources   []guideSourceView `json:"sources,omitempty"`
	Active    bool              `json:"active"`
	Paused    bool              `json:"paused"`
	Mode      string            `json:"mode,omitempty"`
	TimeLeft  float64           `json:"time_left,omitempty"`
	Window    float64           `json:"window,omitempty"`
	Cue       string            `json:"cue,omitempty"`
	Ready     bool              `json:"ready,omitempty"`
}

func loadFellows(dir string) (map[string]*fellowshipDef, error) {
	b, err := os.ReadFile(filepath.Join(dir, "field_fellowships.json"))
	if err != nil {
		return nil, err
	}
	var book map[string]*fellowshipDef
	if err = json.Unmarshal(b, &book); err != nil {
		return nil, err
	}
	return book, nil
}

func fellowID(id string, index int) string { return "aid_" + id + "_" + strconv.Itoa(index) }

func (d storyDef) fellowSites(center point) ([]json.RawMessage, error) {
	v := d.Fellow
	if v == nil || v.Level != 1 || v.XP <= 0 || v.Gold <= 0 || v.Quantity <= 0 || v.Name == "" || v.Title == "" || v.Clue == "" || v.Question == "" || len(v.Paths) != 2 || !slices.Contains([]string{"Warden", "Hermit", "Courier", "Miner", "Trader", "Weaver"}, v.Model) {
		return nil, fmt.Errorf("missing fellowship in %s", d.ID)
	}
	used := map[int]bool{0: true}
	for _, path := range v.Paths {
		if path.Label == "" || path.Outcome == "" || strings.TrimSpace(path.Dispatch) == "" || strings.TrimSpace(path.Reunion) == "" || len(path.Stops) < 3 || path.Stops[len(path.Stops)-1].At != 0 {
			return nil, fmt.Errorf("incomplete fellowship in %s", d.ID)
		}
		last := 0
		jobs := 0
		for i, s := range path.Stops {
			if s.At < 0 || s.At >= len(d.Points) || last == s.At || s.Action == "" || s.Note == "" || !slices.Contains([]string{"lead", "care", "rush", "pulse"}, s.Mode) || (i == 0 && s.Mode == "rush") {
				return nil, fmt.Errorf("invalid stop %d for %s", i, d.ID)
			}
			if s.Mode == "rush" && (s.Retry == "" || s.Miss == "" || s.Station == "") {
				return nil, fmt.Errorf("missing recovery at stop %d for %s", i, d.ID)
			}
			if len(s.Sources) > 0 {
				jobs++
				if i == 0 || s.Mode != "care" || len(s.Sources) != 2 || s.Sources[0].At == s.Sources[1].At {
					return nil, fmt.Errorf("invalid supply task for %s", d.ID)
				}
				for _, source := range s.Sources {
					if source.At <= 0 || source.At >= len(d.Points) || source.At == s.At || source.At == last || source.Name == "" || source.Action == "" || !slices.Contains([]string{"fiber", "ore", "wood", "herb", "shell"}, source.Kind) {
						return nil, fmt.Errorf("invalid supply source for %s", d.ID)
					}
					used[source.At] = true
				}
			}
			last = s.At
			used[s.At] = true
		}
		if jobs > 1 || path.Extra < 0 || (jobs == 1) != (path.Extra > 0) {
			return nil, fmt.Errorf("invalid supply bonus for %s", d.ID)
		}
	}
	for i, offset := range v.Rings {
		if i == 0 || !used[i] || math.Abs(offset.X) > 6 || math.Abs(offset.Z) > 6 {
			return nil, fmt.Errorf("invalid guide ring %d in %s", i, d.ID)
		}
	}
	var sites []json.RawMessage
	for i, p := range d.Points {
		if !used[i] {
			continue
		}
		offset, ok := v.Rings[i]
		if !ok {
			offset = point{3.85, .34}
		}
		at := center.add(p).add(offset)
		name, prop := v.Title, "trail"
		if i == 0 {
			at = center.add(p).add(point{-2.75, -2.8})
			v.home = at
			name, prop = v.Name, "npc"
		}
		r, _ := json.Marshal(map[string]any{"story": d.ID, "id": fellowID(d.ID, i), "kind": "aid", "model": v.Model, "name": name, "prop": prop, "x": at.X, "z": at.Z})
		sites = append(sites, r)
	}
	return sites, nil
}

func (f *fieldSession) validateFellows(s *expedition) error {
	for id, run := range s.Fellows {
		d := f.story(id)
		if d.ID == "" || run == nil || run.Path < 0 || run.Path >= len(d.Fellow.Paths) || run.Stage < 0 || run.Stage > len(d.Fellow.Paths[run.Path].Stops) || run.Seconds < 0 || run.Seconds > 180 || run.Deadline < 0 || run.Deadline > 180 {
			return fmt.Errorf("invalid fellowship progress for %s", id)
		}
		path := d.Fellow.Paths[run.Path]
		collecting := run.Gather && run.Stage < len(path.Stops) && len(path.Stops[run.Stage].Sources) == 2 && !run.Pending && !run.Retry
		if run.Gather && path.Extra == 0 || run.Collected > 3 || run.SecondFirst && run.Collected != 0 {
			return fmt.Errorf("invalid guide supplies for %s", id)
		}
		if !collecting && (run.Collected != 0 || run.SecondFirst) {
			return fmt.Errorf("invalid guide supplies for %s", id)
		}
		if run.Pending && (run.Stage != len(d.Fellow.Paths[run.Path].Stops)-1 || run.Retry || run.Seconds != 0) {
			return fmt.Errorf("invalid fellowship turn-in for %s", id)
		}
		home := d.Fellow.home
		projected, _ := f.mesh.project(run.Guide)
		if projected.dist(run.Guide) > .01 && slices.ContainsFunc(d.Fellow.RetiredFloors, func(area fieldRect) bool {
			return area.inside(run.Guide)
		}) {
			run.Guide = projected
		}
		if projected.dist(run.Guide) > .01 || home.dist(run.Guide) > 90 {
			return fmt.Errorf("invalid companion position for %s", id)
		}
	}
	return nil
}

func (f *fieldSession) visitingGuide(d storyDef) *councilCard {
	id := d.ID
	if id == "" || f.Visiting != id || f.meeting.fellow != id || !f.near(f.place(fellowID(id, 0))) || f.inBattle() {
		return nil
	}
	gift := f.fellowGift(id)
	if gift == "" {
		return f.fellowCard(d)
	}
	v := d.Fellow
	path := v.Paths[f.Fellows[id].Path]
	card := &councilCard{HeroID: id, Name: v.Name, Quest: v.Title, Dismiss: "aid:" + id + ":decline", Replies: []answer{},
		Clue: path.Label, Question: path.Reunion, Response: "Local contract bonus · " + f.material(gift).Name + " ×1", Solved: true}
	if id == "alden" {
		b := &f.secondToll.pier.barge.Bren
		if f.done(b.Quest.ID) {
			card.Question = b.Plans[f.brenPlan()].Reunion
		} else {
			card.FollowUp = b.Invite
		}
	}
	return card
}

func (f *fieldSession) fellowCard(d storyDef) *councilCard {
	if d.ID == "" || f.meeting.fellow != d.ID || !f.near(f.place(fellowID(d.ID, 0))) {
		return nil
	}
	v := d.Fellow
	c := &councilCard{HeroID: d.ID, Name: v.Name, Clue: v.Clue, Question: v.Question, Reward: fmt.Sprintf("Level %d · %s", v.Level, f.journalPrize(v.Level, v.XP, v.Gold, "+1 supply per local contract")), Replies: []answer{}}
	if run := f.Fellows[d.ID]; run != nil {
		path := v.Paths[run.Path]
		if run.Pending && !f.inBattle() {
			item := f.material(path.Gift)
			c.Quest = v.Title
			c.Clue = path.conclusion()
			if d.ID == "alden" {
				c.Clue += " " + f.secondToll.pier.barge.Bren.Invite
			}
			c.Question = "Collect your reward. Your guide will also send supplies on local contracts."
			c.Errand = &errandDetails{Level: v.Level, Status: "ready", XP: f.questXP(v.Level, v.XP), Gold: v.Gold, Item: item.Name, Icon: item.Icon, Description: item.Description, Quantity: run.quantity(v), Count: len(path.Stops), Goal: len(path.Stops)}
			c.Errand.Training = f.questTraining(v.Level, v.XP)
			c.Replies = []answer{{ID: "aid:claim:" + d.ID, Label: "Complete quest"}}
			return c
		}
		if run.Stage < len(path.Stops) {
			if run.Paused && !f.inBattle() {
				step := run.checkpoint(v)
				c.Quest = v.Title
				c.Clue = path.Label + " · " + step.Progress
				c.Question = v.Clue
				if run.Stage > 0 {
					c.Question = path.Stops[run.Stage-1].Note
				}
				c.Response = step.Recap
				if run.Retry {
					c.Response = run.restartHint(path)
				}
				c.Reward = f.guideReward(d.ID, v, run)
				c.Replies = []answer{{ID: "aid:resume:" + d.ID, Label: "Resume with " + v.Name}}
				return c
			}
			return nil
		}
		c.Solved = true
		c.Clue = v.Title
		c.Reward = ""
		if paid, ok := f.PaidQuests[fellowID(d.ID, 0)]; ok {
			c.Reward = paid.summary()
		}
		c.Question = path.Label
		c.Response = path.conclusion() + "\nLocal contract bonus · " + f.material(path.Gift).Name + " ×1"
		return c
	}
	for i, p := range v.Paths {
		c.Replies = append(c.Replies, answer{ID: "aid:" + d.ID + ":" + strconv.Itoa(i), Label: fmt.Sprintf("%s · %s ×%d", p.Label, f.material(p.Gift).Name, v.Quantity+p.Extra), Preview: p.preview()})
	}
	return c
}

func (f *fieldSession) guideReady(id string) bool {
	run := f.Fellows[id]
	return id != "" && run != nil && run.Pending
}

func (f *fieldSession) fellowReply(action string) {
	id := f.errandID()
	if f.Visiting != "" && f.inBattle() {
		return
	}
	d := f.story(id)
	if id != "" && f.meeting.fellow == id && action == "reply:aid:"+id+":decline" {
		f.meeting = questMeeting{}
		return
	}
	c := f.fellowCard(d)
	if c == nil {
		return
	}
	if r := f.Fellows[id]; r != nil {
		if action == "reply:aid:resume:"+id && r.Paused && !r.Pending && f.switchFellow("resume") {
			f.meeting = questMeeting{}
			return
		}
		if !r.Pending || c.Errand == nil || action != "reply:"+c.Replies[0].ID {
			return
		}
		path := d.Fellow.Paths[r.Path]
		r.Paused = false
		delete(f.Marks, "track:"+fellowID(id, 0))
		r.Pending = false
		r.Stage++
		f.meeting = questMeeting{}
		f.give(path.Gift, c.Errand.Quantity)
		f.Gold += c.Errand.Gold
		xp, training := f.awardQuestXP(d.Fellow.Level, d.Fellow.XP)
		loot := fmt.Sprintf("%s ×%d", c.Errand.Item, c.Errand.Quantity)
		f.questReceipt(fellowID(id, 0), c.Quest, xp, c.Errand.Gold, loot, training, "")
		f.Progress.Message = fmt.Sprintf("%s • +%d XP • +%d gold • %s", c.Quest, xp, c.Errand.Gold, loot)
		return
	}
	for i, a := range c.Replies {
		if "reply:"+a.ID != action {
			continue
		}
		if f.Fellows == nil {
			f.Fellows = make(map[string]*fellowshipRun)
		}
		f.meeting = questMeeting{}
		delete(f.Marks, "track:"+fellowID(id, 0))
		f.FirstSteps = false
		f.Fellows[id] = &fellowshipRun{Path: i, Gather: d.Fellow.Paths[i].Extra > 0, Guide: f.place(fellowID(id, 0)).point}
		f.focusGuide(id)
		f.Progress.Message = d.Fellow.Name + " • " + d.Fellow.Paths[i].Stops[0].Action
		f.dirty = true
	}
}

func (f *fieldSession) fellowGift(id string) string {
	if r := f.Fellows[id]; r != nil {
		path := f.story(id).Fellow.Paths[r.Path]
		if r.Stage == len(path.Stops) {
			return path.Gift
		}
	}
	return ""
}

func (f *fieldSession) activeFellow() (*fellowshipRun, fellowPath) {
	id := f.errandID()
	if r := f.Fellows[id]; r != nil && !r.Paused {
		path := f.story(id).Fellow.Paths[r.Path]
		if r.Stage < len(path.Stops) {
			return r, path
		}
	}
	return nil, fellowPath{}
}

func (r *fellowshipRun) returnParcel(path fellowPath) {
	if !r.Pending && r.Stage < len(path.Stops) && path.Stops[r.Stage].Mode == "rush" {
		r.Retry = true
		r.Seconds = 0
		r.Deadline = 0
	}
}

func (f *fieldSession) focusGuide(id string) {
	f.clearProjectTrack(id)
	delete(f.Marks, "track:"+rarePrefix+id)
	f.Fellows[id].DeferDetour = f.Marks["track:"+detourID(id)] > 0
}

func (f *fieldSession) switchFellow(action string) bool {
	id := f.errandID()
	r := f.Fellows[id]
	if r == nil || f.fellowGift(id) != "" {
		return false
	}
	if f.inBattle() {
		f.Progress.Message = "Leave combat before you " + action + " this quest."
		return false
	}
	if (action == "pause") == r.Paused {
		return false
	}
	r.Paused = !r.Paused
	delete(f.Marks, "track:"+fellowID(id, 0))
	if f.meeting.fellow == id {
		f.meeting = questMeeting{}
	}
	f.pending = ""
	f.path = nil
	f.gathering = ""
	path := f.story(id).Fellow.Paths[r.Path]
	if r.Paused {
		r.returnParcel(path)
		f.Progress.Message = "Journey paused. Resume it from the journal."
	} else {
		f.focusGuide(id)
		f.Progress.Message = r.checkpoint(f.story(id).Fellow).Recap
	}
	f.dirty = true
	return true
}

func (path fellowPath) conclusion() string {
	return path.Stops[len(path.Stops)-1].Note + " " + path.Outcome
}

func (path fellowPath) preview() string {
	if path.Extra > 0 {
		return path.Stops[0].Action + " · Gather two materials later"
	}
	return path.Stops[0].Action
}

func (r *fellowshipRun) quantity(v *fellowshipDef) int {
	if r.Gather {
		return v.Quantity + v.Paths[r.Path].Extra
	}
	return v.Quantity
}

func (r *fellowshipRun) checkpoint(v *fellowshipDef) storyCheckpoint {
	path := v.Paths[r.Path]
	count, objective := r.Stage, r.target(path).Action
	if r.Pending {
		count = len(path.Stops)
		objective = "Return to " + v.Name
	}
	return storyCheckpoint{Progress: fmt.Sprintf("%d / %d", count, len(path.Stops)), Recap: objective}
}

func (r *fellowshipRun) target(path fellowPath) fellowStop {
	s := path.Stops[r.Stage]
	if r.Pending {
		s.Mode = "claim"
		s.Action = "Collect your reward"
		return s
	}
	if r.Retry && r.Stage > 0 {
		s.At = path.Stops[r.Stage-1].At
		s.Action = s.Retry
		s.Mode = "retry"
	} else if r.Gather {
		for i, source := range s.Sources {
			if r.Collected&(1<<i) == 0 && (!r.SecondFirst || i == 1) {
				s.At, s.Mode, s.Action = source.At, "collect", source.Action
				break
			}
		}
	}
	return s
}

func (f *fieldSession) trackSupply(id string) {
	r, path := f.activeFellow()
	if r == nil || r.Collected != 0 || r.target(path).Mode != "collect" {
		return
	}
	for i, source := range path.Stops[r.Stage].Sources {
		if id == fellowID(f.errandID(), source.At) {
			r.SecondFirst = i == 1
			f.focusGuide(f.errandID())
			f.HideObjective = false
			f.Progress.Message = "Tracking " + source.Name
			f.dirty = true
			return
		}
	}
}

func (f *fieldSession) guideSite(site fieldSite) fieldSite {
	if a := f.wage.watch; a != nil && site.ID == a.Find.Site && f.Marks[lifelineQuest] != 0 {
		site.point = f.lifelinePosition()
	}
	if site.ID == f.studiesB.aid.Post && f.Marks["ribbon:active"] > 0 {
		if q, ok := f.patientEscort(); ok {
			site.point = f.patientAt(q)
		}
	}
	if site.Kind == "aid" && site.Prop == "npc" {
		id := f.errandID()
		if r := f.Fellows[id]; r != nil && r.Paused && site.ID == fellowID(id, 0) {
			site.point = r.Guide
		}
	}
	return site
}

func (f *fieldSession) fellowOption(site fieldSite) (option, bool) {
	if f.Visiting != "" && f.inBattle() {
		return option{}, false
	}
	id := f.errandID()
	if id == "" || !strings.HasPrefix(site.ID, "aid_"+id+"_") {
		return option{}, false
	}
	if r, path := f.activeFellow(); r != nil {
		stop := r.target(path)
		if stop.Mode == "collect" {
			for i, source := range stop.Sources {
				if site.ID == fellowID(id, source.At) {
					return option{ID: site.ID, Label: source.Action}, r.Collected&(1<<i) == 0
				}
			}
			return option{}, false
		}
		return option{ID: site.ID, Label: stop.Action}, site.ID == fellowID(id, stop.At)
	}
	r := f.Fellows[id]
	if r != nil && r.Paused && f.fellowGift(id) == "" {
		return option{ID: site.ID, Label: "Talk to " + site.Name}, site.ID == fellowID(id, 0) && !f.inBattle()
	}
	return option{ID: site.ID, Label: site.Name}, site.ID == fellowID(id, 0) && (r == nil || f.fellowGift(id) != "")
}

// Use path distance rather than straight-line distance through walls.
// The first attempt allows for reading the prompt and ordinary route turns.
func (f *fieldSession) startLeg(r *fellowshipRun, s fellowStop) {
	r.Retry = false
	r.Seconds = 0
	r.Deadline = 0
	if s.Mode != "rush" {
		return
	}
	p := f.anchor()
	for _, q := range f.mesh.route(p, f.place(fellowID(f.errandID(), s.At)).point) {
		r.Seconds += p.dist(q) / 4.6
		p = q
	}
	r.Seconds = math.Ceil(r.Seconds*1.23) + 7
	r.Deadline = r.Seconds
}

func guideClearance(from, to, obstacle point) float64 {
	return obstacle.dist(closestOnSegment(from, to, obstacle))
}

func (f *fieldSession) guideStepAround(from, destination, obstacle point, step float64) point {
	const clearance = 1.1
	distance := from.dist(obstacle)
	if distance > 3.5+step {
		return f.mesh.approach(from, destination, step)
	}
	if guideClearance(from, destination, obstacle) >= clearance || !f.mesh.clear(from, destination) {
		next := f.mesh.approach(from, destination, step)
		if guideClearance(from, next, obstacle) >= min(distance, clearance) {
			return next
		}
	}
	if obstacle.dist(destination) < clearance && f.mesh.clear(from, destination) {
		if distance <= 1.2 {
			return from
		}
		return from.toward(destination, min(step, distance-1.2))
	}
	best := from
	cost := math.Inf(1)
	axis := math.Atan2(destination.Z-obstacle.Z, destination.X-obstacle.X)
	for _, side := range []float64{-1, 1} {
		previous, length := destination, 0.
		for i := 0; i <= 8; i++ {
			sin, cos := math.Sincos(axis + side*float64(i)*math.Pi/8)
			via := obstacle.add(point{cos, sin}.mul(1.3))
			if guideClearance(via, destination, obstacle) >= clearance && f.mesh.clear(via, destination) {
				length = via.dist(destination)
			} else if f.mesh.clear(previous, via) {
				length += previous.dist(via)
			} else {
				length = math.Inf(1)
			}
			previous = via
			d := from.dist(via)
			if d < .001 || d+length >= cost || guideClearance(from, via, obstacle) < min(clearance, distance) || !f.mesh.clear(from, via) {
				continue
			}
			best, cost = via, d+length
		}
	}
	return from.toward(best, step)
}

func (r *fellowshipRun) workstation(path fellowPath) (string, int) {
	if r.Pending || r.Stage >= len(path.Stops) {
		return "", 0
	}
	if r.Stage > 0 && path.Stops[r.Stage].Mode == "rush" {
		return path.Stops[r.Stage].Station, path.Stops[r.Stage-1].At
	}
	if r.Stage+1 < len(path.Stops) && path.Stops[r.Stage+1].Mode == "rush" {
		return path.Stops[r.Stage+1].Station, path.Stops[r.Stage].At
	}
	return "", 0
}

func (f *fieldSession) guideAtBench(r *fellowshipRun, path fellowPath, step float64) bool {
	kind, pickup := r.workstation(path)
	if kind == "" {
		return false
	}
	at := f.place(fellowID(f.errandID(), pickup)).point
	if at.dist(f.anchor()) > 2.4 {
		return false
	}
	bench := at.add(point{Z: -1.18})
	var side point
	best := math.Inf(1)
	for _, offset := range []point{{1.65, 0}, {-1.65, 0}, {0, 1.65}} {
		candidate := at.add(offset)
		if distance := candidate.dist(r.Guide); distance < best && candidate.dist(f.anchor()) > 1.1 && f.mesh.clear(at, candidate) {
			side, best = candidate, distance
		}
	}
	if math.IsInf(best, 1) {
		return false
	}
	next := f.guideStepAround(r.Guide, side, bench, step)
	if next != r.Guide {
		r.Guide = next
		f.dirty = true
	}
	return true
}

func (f *fieldSession) walkGuide(r *fellowshipRun, goal point, gap, step float64) {
	dist := r.Guide.dist(goal)
	if dist <= gap+step && f.mesh.clear(r.Guide, goal) {
		step = dist - gap
		if gap > 0 && step < .01 {
			step = 0
		}
	}
	if step > 0 {
		next := f.mesh.approach(r.Guide, goal, step)
		if next != r.Guide {
			r.Guide = next
			f.dirty = true
		}
	}
}

// The six-second cycle is local to this task. Time stops while in combat,
// between expeditions or on pause. No real-time or catch-up penalty on load.
func (f *fieldSession) escort(dt float64) {
	id := f.errandID()
	r := f.Fellows[id]
	if r == nil || r.Paused {
		return
	}
	v := f.story(id).Fellow
	path := v.Paths[r.Path]
	pace := 4.85
	if r.Pending || r.Stage == len(path.Stops) {
		if r.Guide != v.home {
			if next := f.guideStepAround(r.Guide, v.home, f.anchor(), pace*dt); next != r.Guide {
				r.Guide = next
				f.dirty = true
			}
		}
		return
	}
	s := r.target(path)
	if s.Mode == "lead" {
		pace = 3.14
	}
	goal, gap := f.anchor(), 1.24
	if s.Mode == "lead" && f.pending == fellowID(id, s.At) {
		station := f.place(f.pending)
		if f.near(station) {
			goal, gap = station.point, 0
		}
	} else if s.Mode == "collect" {
		for i, source := range s.Sources {
			if r.Collected&(1<<i) != 0 {
				continue
			}
			site := f.place(fellowID(f.errandID(), source.At))
			if site.dist(goal) > 2.4 {
				continue
			}
			for _, offset := range []point{{0, -1.65}, {-1.65, 0}, {1.65, 0}, {0, 1.65}} {
				side := site.add(offset)
				if side.dist(goal) > 1.1 && f.mesh.clear(site.point, side) {
					goal, gap = side, 0
					break
				}
			}
			break
		}
	}
	if s.Mode == "collect" || !f.guideAtBench(r, path, pace*dt) {
		f.walkGuide(r, goal, gap, pace*dt)
	}
	if f.inBattle() || f.holdGuide {
		return
	}
	switch s.Mode {
	case "pulse":
		r.Seconds = math.Mod(r.Seconds+dt, guideSignalCycle)
	case "rush":
		if r.Deadline == 0 {
			r.Deadline = r.Seconds
		}
		r.Seconds = max(0, r.Seconds-dt)
		if r.Seconds == 0 {
			r.Retry = true
			r.Deadline = 0
			if f.pending == fellowID(id, s.At) {
				f.pending = ""
				f.path = nil
			}
			f.Progress.Message = s.Miss + " " + s.Retry
			f.dirty = true
		}
	}
}

func (f *fieldSession) visitFellow(site fieldSite) {
	if _, ok := f.fellowOption(site); !ok || !f.near(site) {
		return
	}
	r, path := f.activeFellow()
	if r == nil {
		f.meeting = questMeeting{fellow: f.errandID()}
		f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
		f.Progress.Message = site.Name
		return
	}
	s := r.target(path)
	switch s.Mode {
	case "collect":
		for i, source := range s.Sources {
			if site.ID == fellowID(f.errandID(), source.At) {
				r.SecondFirst = false
				r.Collected |= 1 << i
				f.events = append(f.events, fieldEvent{Kind: "gather", Actor: "0", Target: site.ID})
				f.Progress.Message = r.target(path).Action
				f.dirty = true
				return
			}
		}
		return
	case "lead":
		if r.Guide.dist(site.point) > 3.45 || !f.mesh.clear(r.Guide, site.point) {
			f.pending = site.ID
			f.Progress.Message = "Wait for your companion."
			return
		}
	case "pulse":
		if r.Seconds < guideSignalStart {
			f.pending = site.ID
			f.Progress.Message = "Wait for the signal here. Moving cancels the wait."
			return
		}
	case "retry":
		f.startLeg(r, path.Stops[r.Stage])
		f.Progress.Message = path.Stops[r.Stage].Action
		f.dirty = true
		return
	}
	r.Collected = 0
	if !r.Pending {
		f.Progress.Message = s.Note
		f.events = append(f.events, fieldEvent{Kind: "gather", Actor: "0", Target: site.ID})
	}
	if r.Stage+1 == len(path.Stops) {
		r.Pending = true
		r.Seconds = 0
		r.Deadline = 0
		f.meeting = questMeeting{fellow: f.errandID()}
		f.events = append(f.events, fieldEvent{Kind: "council", Target: site.ID})
	} else {
		r.Stage++
		f.startLeg(r, path.Stops[r.Stage])
	}
	f.dirty = true
}

func (f *fieldSession) trackableGuide() string {
	id := f.errandID()
	if f.guideReady(id) {
		return fellowID(id, 0)
	}
	if id == "" || f.fellowGift(id) != "" {
		return ""
	}
	if run := f.Fellows[id]; run != nil && (f.Visiting == "" || !run.Paused) {
		return ""
	}
	return fellowID(id, 0)
}

func (f *fieldSession) homelandXP(id string, level, base int) int {
	if id == f.errandID() {
		return f.questXP(level, base)
	}
	if !f.unlocked(id) {
		return questRewardXP(f.recruitLevel(f.Masteries[id].Training), level, base)
	}
	return questRewardXP(f.level(), level, base)
}

func (f *fieldSession) guideReward(id string, v *fellowshipDef, r *fellowshipRun) string {
	path := v.Paths[r.Path]
	loot := fmt.Sprintf("%s ×%d", f.material(path.Gift).Name, r.quantity(v))
	if id == f.errandID() {
		return f.journalPrize(v.Level, v.XP, v.Gold, loot)
	}
	return questPayout{XP: f.homelandXP(id, v.Level, v.XP), Gold: v.Gold, Loot: loot}.summary()
}

func (r *fellowshipRun) restartHint(path fellowPath) string {
	return "The timer restarts when you interact. Next goal · " + path.Stops[r.Stage].Action
}

func (f *fieldSession) pendingGuide(id string) *journalEntry {
	r := f.Fellows[id]
	if r == nil || id == f.soloID() || f.Visiting == id && !r.Pending || f.fellowGift(id) != "" {
		return nil
	}
	d := f.story(id)
	v := d.Fellow
	path := v.Paths[r.Path]
	step := r.checkpoint(v)
	row := &journalEntry{
		ID: fellowID(id, 0), Name: v.Title, Region: f.hero(id).Homeland, Level: v.Level,
		Progress: step.Progress, Objective: step.Recap, Ready: r.Pending,
		Label: f.hero(id).Name, Action: "story:guide:" + id,
		Description: path.Label + " · " + v.Name,
		Reward:      f.guideReward(id, v, r),
	}
	if r.Retry {
		row.Description += "\n" + r.restartHint(path)
	}
	if r.Pending && f.visitReady(id) {
		row.TurnIn = v.Name
		row.Description += "\nReward · " + row.Reward
		row.Action = "story:visit:" + id + ":" + row.ID
		if f.Visiting == id {
			row.Local = true
			row.Label = "Return to " + v.Name
			row.Action = "use:" + row.ID
			row.Description = path.Label
		}
	} else if f.visitReady(id) {
		row.Action = "story:visit:" + id + ":" + row.ID
		row.Description += "\nReturn with your party and talk to " + v.Name + " to resume.\nReward · " + row.Reward
	}
	return row
}

func (f *fieldSession) fellowEntry(d storyDef, frame *fieldFrame) {
	v := d.Fellow
	id := fellowID(d.ID, 0)
	row := journalEntry{ID: id, Name: v.Title, Level: v.Level, Region: f.almanac.Places[d.ID].Name}
	if r := f.Fellows[d.ID]; r != nil {
		path := v.Paths[r.Path]
		if r.Stage < len(path.Stops) {
			if !r.Paused || r.Pending && f.Visiting == d.ID {
				return
			}
			row.Local = true
			row.Action = "story:resume"
			row.Label = "Resume quest"
			checkpoint := r.checkpoint(v)
			row.Objective = checkpoint.Recap
			row.Progress = checkpoint.Progress
			row.Description = path.Label + " · " + v.Name
			if f.Visiting == d.ID && f.Marks["track:"+id] > 0 {
				row.Action = "use:" + id
				row.Label = "Talk to " + v.Name
				row.Description += "\n" + row.Objective
				row.Objective = row.Label
			}
			if r.Retry {
				row.Description += "\n" + r.restartHint(path)
			}
			row.Reward = f.guideReward(d.ID, v, r)
			frame.Quests = append(frame.Quests, row)
			return
		}
		row.Done = true
		row.Description = fmt.Sprintf("%s · %s\n%s\n%s\n%s · %s ×1 for each contract victory", f.hero(d.ID).Homeland, v.Name, path.Label, path.conclusion(), f.contract(d.ID).Name, f.material(path.Gift).Name)
	} else {
		row.Offer = true
		row.Local = true
		row.Action = "use:" + id
		row.Label = "Talk to " + v.Name
		row.Objective = row.Label
		row.Reward = f.journalPrize(v.Level, v.XP, v.Gold, "")
		row.Description = "Escort and timed delivery. Choose one route permanently."
		for _, p := range v.Paths {
			row.Description += fmt.Sprintf("\n%s · %s ×%d", p.Label, f.material(p.Gift).Name, v.Quantity+p.Extra)
			if p.Extra > 0 {
				row.Description += " · Gather two materials"
			}
		}
		row.Description += "\n+1 chosen supply per local contract."
	}
	frame.Quests = append(frame.Quests, row)
}

func (f *fieldSession) fellowFrame(d storyDef, frame *fieldFrame) {
	v := d.Fellow
	read := fellowID(d.ID, 0)
	card := &fellowshipView{Name: v.Name, Title: v.Title, Visit: read, Guide: v.home}
	frame.Fellow = card
	f.fellowEntry(d, frame)
	r := f.Fellows[d.ID]
	if r == nil {
		return
	}
	path := v.Paths[r.Path]
	if r.Stage == len(path.Stops) {
		card.Result = path.Outcome
		if !r.Paused && r.Guide != v.home {
			card.Returning = true
			card.Guide = r.Guide
		}
		return
	}
	card.Reward = f.guideReward(d.ID, v, r)
	if r.Paused {
		card.Guide = r.Guide
		card.Paused = true
		return
	}
	card.Active = true
	card.Guide = r.Guide
	s := r.target(path)
	card.Mode = s.Mode
	if kind, pickup := r.workstation(path); kind != "" {
		card.Station = kind
		card.Pickup = fellowID(d.ID, pickup)
	}
	destination := fellowID(d.ID, s.At)
	near := f.near(f.place(destination))
	waiting := near && f.pending == destination
	switch s.Mode {
	case "lead":
		card.Cue = "Lead the way · Walk to the ring"
		if waiting {
			card.Cue = "Stay at the ring · Waiting for your guide"
		} else if near {
			card.Cue = "Click the ring to finish this step"
		}
	case "care":
		card.Cue = "Click the ring and stand still"
	case "retry":
		card.Cue = "Click the ring to restart the timer"
	}
	if s.Mode == "collect" {
		for i, source := range s.Sources {
			if r.Collected&(1<<i) == 0 {
				card.Sources = append(card.Sources, guideSourceView{ID: fellowID(d.ID, source.At), Kind: source.Kind, Name: source.Name})
			}
		}
		card.Cue = "Materials 0/2 · Either order"
		if len(card.Sources) == 1 {
			card.Cue = "Materials 1/2 · One left"
		}
	} else if r.Collected == 3 {
		card.Cue = "Materials 2/2 · Click the ring and stand still"
	}
	if !near && (s.Mode == "care" || s.Mode == "retry") {
		card.Cue = "Walk to the ring, then click it"
	}
	if s.Mode == "rush" {
		card.TimeLeft, card.Window = r.Seconds, max(r.Seconds, r.Deadline)
		card.Cue = fmt.Sprintf("Run to the ring · %.0f s left", math.Ceil(r.Seconds))
		if near {
			card.Cue = fmt.Sprintf("Click the ring · %.0f s left", math.Ceil(r.Seconds))
		}
	}
	if s.Mode == "pulse" {
		card.Ready = r.Seconds >= guideSignalStart
		switch {
		case !near:
			card.Cue = "Walk to the ring, then click it"
		case card.Ready:
			card.TimeLeft = guideSignalCycle - r.Seconds
			card.Cue = "Click the ring now"
		case waiting:
			card.TimeLeft, card.Window = guideSignalStart-r.Seconds, guideSignalStart
			card.Cue = fmt.Sprintf("Stay still %.1f s · Move to cancel", math.Ceil(card.TimeLeft*10)/10)
		default:
			card.TimeLeft = guideSignalStart - r.Seconds
			card.Cue = "Click the ring once and wait"
		}
	}
	desc := v.Clue
	if r.Stage > 0 {
		desc = path.Stops[r.Stage-1].Note
	}
	if s.Mode == "retry" {
		desc = r.restartHint(path)
	} else {
		desc += " " + card.Cue + "."
		if s.Mode != "collect" && r.Stage+1 < len(path.Stops) && path.Stops[r.Stage+1].Mode == "rush" {
			desc += "\nTimed run next · " + path.Stops[r.Stage+1].Action
			card.Cue += " · Timed run next"
		}
	}
	checkpoint := r.checkpoint(v)
	frame.Story = storyCard{
		ID: d.ID, Level: v.Level, Name: v.Title,
		Description: path.Label + " · " + desc,
		Objective:   checkpoint.Recap, Progress: checkpoint.Progress,
		Action: "use:" + destination, Label: "Track objective",
	}
	if r.Pending {
		card.Ready = true
		card.Cue = "Reward ready"
		frame.Story.Description = path.conclusion()
	}
}

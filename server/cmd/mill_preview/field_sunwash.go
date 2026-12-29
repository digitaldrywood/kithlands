package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// The work crews can be helped in any order. Each repaired intake
// recovers a dial setting. Locks are coupled in a three-way ring.
type deltaCrew struct {
	Site, Source, Item, Objective, Story           string
	Cache, Barter, ClueTask, CacheTask, BarterTask string
}
type deltaStory struct {
	ID, Title, Guardian, Intro, Request, Instructions, Release, Ending, Brief, Return string
	Level, XP, Gold, Quality                                                          int
	Sections                                                                          []deltaCrew
	Ferries                                                                           map[string]string
}
type deltaWorld struct {
	Sunwash struct {
		fieldRect
		Landing point
	}
	Tale  deltaStory
	Sites []fieldSite
}
type deltaSnapshot struct {
	Settings [3]int  `json:"settings"`
	Goal     [3]int  `json:"goal"`
	Fixed    [3]bool `json:"fixed"`
	Flowing  bool    `json:"flowing"`
	Opened   bool    `json:"opened"`
}

func (f *fieldSession) initDelta(dir string) (realmLayer, error) {
	data, err := os.ReadFile(filepath.Join(dir, "field_sunwash.json"))
	if err != nil {
		return realmLayer{}, err
	}
	var additions struct {
		deltaWorld
		Resources, Routes map[string]string
		Secrets           map[string]wildSecret
		Foes              map[string]foeSpec
	}
	if err = json.Unmarshal(data, &additions); err != nil {
		return realmLayer{}, err
	}
	f.wild.Delta = additions.deltaWorld
	maps.Copy(f.wild.Resources, additions.Resources)
	maps.Copy(f.wild.Routes, additions.Routes)
	maps.Copy(f.wild.Secrets, additions.Secrets)
	for id, foe := range additions.Foes {
		if _, duplicate := f.rules.Foes[id]; duplicate {
			return realmLayer{}, fmt.Errorf("duplicate delta foe %q", id)
		}
		f.wild.Foes[id] = foe
		f.rules.Foes[id] = foe
	}
	return realmLayer{"sunwash", data}, nil
}

var deltaLocks = [3]string{"sun_sun", "sun_moon", "sun_wave"}

const (
	deltaStart = "delta:started"
	deltaFlow  = "delta:flowing"
	deltaTurns = "delta:turns"
	deltaGrate = "delta:grate"
	deltaDone  = "delta:paid"
)

func (f *fieldSession) checkDelta() error {
	d := f.wild.Delta
	t := d.Tale
	if p, _ := f.mesh.project(d.Sunwash.Landing); p != d.Sunwash.Landing || !d.Sunwash.inside(p) {
		return fmt.Errorf("blocked Sunwash landing")
	}
	if t.ID == "" || t.Brief == "" || t.Return == "" || t.Title == "" || t.Level < 1 || t.XP < 1 || t.Gold < 1 || t.Quality < 1 || t.Quality >= len(f.economy.Rarities) || len(t.Sections) != 3 || t.Guardian == "" || f.foe(t.Guardian) == nil || len(f.wild.Foes[t.Guardian].Phases) < 2 {
		return fmt.Errorf("invalid Sunwash tale")
	}
	for _, site := range d.Sites {
		if f.place(site.ID).point != site.point || !f.wild.Wilderness.inside(site.point) {
			return fmt.Errorf("invalid Sunwash site %s", site.ID)
		}
	}
	ids := []string{"sun_gate", "sun_home", "sun_heart"}
	ids = append(ids, deltaLocks[:]...)
	for _, s := range t.Sections {
		if s.Objective == "" || s.Story == "" {
			return fmt.Errorf("invalid Sunwash intake %s", s.Site)
		}
		ids = append(ids, s.Site)
		if s.Item == "" {
			ids = append(ids, s.Source)
		} else if f.economy.Nodes[s.Source].Item != s.Item {
			return fmt.Errorf("invalid Sunwash material %s", s.Source)
		} else {
			b := f.economy.Nodes[s.Barter]
			if f.wild.Secrets[s.Cache].Item != s.Item || !slices.Contains(f.school.Common, b.Profession) || s.ClueTask == "" || s.CacheTask == "" || s.BarterTask == "" {
				return fmt.Errorf("invalid Sunwash alternative for %s", s.Site)
			}
		}
	}
	for id, target := range t.Ferries {
		if f.place(target).Kind != "wild" {
			return fmt.Errorf("missing Sunwash ferry target %s", target)
		}
		ids = append(ids, id)
	}
	for i, id := range ids {
		if s := f.place(id); s.Kind != "wild" || !d.Sunwash.inside(s.point) || slices.Contains(ids[:i], id) {
			return fmt.Errorf("invalid Sunwash switch %s", id)
		}
	}
	return nil
}
func (f *fieldSession) deltaState() deltaSnapshot {
	var d deltaSnapshot
	// Rotate the target between expeditions without making save reloads reroll it.
	d.Goal[uint64(f.Seed)%3] = 2
	for i, s := range f.wild.Delta.Tale.Sections {
		d.Fixed[i] = f.Marks[s.Site] != 0
		d.Settings[i] = (f.Marks[deltaLocks[i]] + f.Marks[deltaLocks[(i+2)%3]]) % 3
	}
	d.Flowing = f.Marks[deltaFlow] > 0
	d.Opened = f.Marks[deltaGrate] > 0 || f.Marks[deltaDone] > 0
	return d
}
func (d deltaSnapshot) ready() bool { return d.Fixed == [3]bool{true, true, true} }
func (d deltaSnapshot) report() string {
	return fmt.Sprintf("Sun %d/%d · Moon %d/%d · Wave %d/%d", d.Settings[0], d.Goal[0], d.Settings[1], d.Goal[1], d.Settings[2], d.Goal[2])
}

// Over Z/3 the inverse of 2 is 2. Invert the coupled dials to offer
// help if requested. No state search or client solution table.
func (d deltaSnapshot) hint() int {
	var b [3]int
	for i := range b {
		b[i] = d.Goal[i] - d.Settings[i]
	}
	for i := range b {
		if (b[i]+b[(i+1)%3]-b[(i+2)%3])%3 != 0 {
			return i
		}
	}
	return -1
}
func (f *fieldSession) deltaOption(id string) bool {
	t := f.wild.Delta.Tale
	if f.Marks[deltaDone] > 0 {
		return t.Ferries[id] != ""
	}
	if id == "sun_home" {
		return true
	}
	if f.Marks[deltaStart] == 0 || f.Marks[deltaGrate] > 0 {
		return false
	}
	if f.Marks[deltaFlow] > 0 {
		return id == "sun_gate"
	}
	if id == "sun_heart" || slices.Contains(deltaLocks[:], id) {
		return f.deltaState().ready()
	}
	for _, c := range t.Sections {
		if (id == c.Site || (c.Item == "" && id == c.Source)) && f.Marks[id] == 0 {
			return true
		}
	}
	return false
}
func (f *fieldSession) intakeTarget(s deltaCrew) (dest, objective, cost string) {
	if f.beeSeal(s) {
		return s.Site, f.wild.BeeLine.Seal, ""
	}
	if s.Item == "" {
		if f.Marks[s.Source] == 0 {
			return s.Source, f.place(s.Source).Name, ""
		}
		return s.Site, s.Objective, ""
	}
	if f.count(s.Item) > 0 {
		return s.Site, s.Objective, s.Item
	}
	if f.missingGatherTrade(s.Source) == "" {
		return s.Source, "Gather " + f.place(s.Source).Name, ""
	}
	if f.Marks["cache:"+s.Cache] == 0 {
		if f.Marks["clue:"+s.Cache] == 0 {
			return f.wild.Secrets[s.Cache].Clue, s.ClueTask, ""
		}
		return s.Cache, s.CacheTask, ""
	}
	item := f.economy.Nodes[s.Barter].Item
	if f.count(item) == 0 {
		return s.Barter, "Gather " + f.place(s.Barter).Name, ""
	}
	return s.Site, s.BarterTask, item
}

func (f *fieldSession) intakeSupplyCard(site string) *councilCard {
	if !f.deltaOption(site) || !f.near(f.place(site)) || f.inBattle() {
		return nil
	}
	t := f.wild.Delta.Tale
	for _, section := range t.Sections {
		if section.Site == site {
			dest, objective, cost := f.intakeTarget(section)
			if dest == site && cost != "" {
				return f.supplyCard(t.ID, t.Title, site, objective, cost)
			}
		}
	}
	return nil
}

func (f *fieldSession) visitDelta(id string) string {
	return f.visitDeltaWithReview(id, "")
}

func (f *fieldSession) visitDeltaWithReview(id, reply string) string {
	t := f.wild.Delta.Tale
	if !f.deltaOption(id) {
		return "The lock is still."
	}
	if dest := t.Ferries[id]; dest != "" {
		f.warpInFormation(f.place(dest).point)
		return f.place(id).Name
	}
	switch id {
	case "sun_home":
		f.openQuestHost(id)
		return f.place(id).Name
	case "sun_gate":
		if f.Marks["guardian:"+t.Guardian] == 0 {
			return t.Release
		}
		f.questItem(deltaGrate, 1)
		f.events = append(f.events, fieldEvent{Kind: "chime", Target: id})
		return t.Return
	case "sun_heart":
		d := f.deltaState()
		if i := d.hint(); i >= 0 {
			return d.report() + " • Turn " + f.place(deltaLocks[i]).Name + " next."
		}
		return d.report()
	}
	for i, s := range t.Sections {
		if s.Source == id {
			f.questItem(id, 1)
			return f.place(id).Name + " • " + s.Objective
		}
		if s.Site == id {
			dest, objective, cost := f.intakeTarget(s)
			if dest == id && cost != "" {
				card := f.supplyCard(t.ID, t.Title, id, objective, cost)
				if card != nil && reply != "reply:"+card.Replies[1].ID {
					f.meeting = questMeeting{intakeSupply: id}
					f.events = append(f.events, fieldEvent{Kind: "council", Target: id})
					return objective
				}
			}
			if dest != id || cost != "" && !f.take(cost, 1) {
				return "First: " + objective
			}
			f.questItem(id, 1)
			f.events = append(f.events, fieldEvent{Kind: "chime", Target: id})
			if f.beeSeal(s) {
				s.Story = f.wild.BeeLine.Pressed
			}
			return fmt.Sprintf("%s • %s %d", s.Story, f.place(deltaLocks[i]).Name, f.deltaState().Goal[i])
		}
	}
	f.questItem(id, 1)
	f.questItem(deltaTurns, 1)
	f.events = append(f.events, fieldEvent{Kind: "chime", Target: id})
	d := f.deltaState()
	if d.Goal == d.Settings {
		f.questItem(deltaFlow, 1)
		return t.Release
	}
	return d.report()
}

func (f *fieldSession) deltaStatus() string {
	switch {
	case f.Marks[deltaDone] > 0:
		return "done"
	case f.Marks[deltaGrate] > 0:
		return "ready"
	case f.Marks[deltaStart] > 0:
		return "active"
	default:
		return "offer"
	}
}

func (f *fieldSession) deltaOffer() (questDef, string, int) {
	t := f.wild.Delta.Tale
	status := f.deltaStatus()
	q := questDef{ID: t.ID, Name: t.Title, Level: t.Level, Description: t.Request, Objective: t.Brief, Goal: len(t.Sections) + 3, XP: t.XP, Gold: t.Gold, Quality: t.Quality}
	count := 0
	switch status {
	case "ready":
		q.Description = t.Ending
		count = q.Goal
	case "active":
		d := f.deltaState()
		for _, fixed := range d.Fixed {
			if fixed {
				count++
			}
		}
		if d.Flowing {
			count++
			q.Description = t.Release
			if f.Marks["guardian:"+t.Guardian] > 0 {
				count++
			}
		} else if d.ready() {
			q.Description = t.Instructions
		}
		q.Objective = f.deltaJournal(d, true, true).Objective
	}
	return q, status, count
}

func (f *fieldSession) deltaReply(verb string) bool {
	t := f.wild.Delta.Tale
	switch {
	case verb == "accept" && f.deltaStatus() == "offer":
		f.questItem(deltaStart, 1)
		f.Progress.Message = t.Request
	case verb == "complete" && f.deltaStatus() == "ready":
		f.questItem(deltaDone, 1)
		f.payWildQuest(t.ID, t.Title, t.Level, t.XP, t.Gold, t.Quality)
	default:
		return false
	}
	return true
}

func (f *fieldSession) deltaFrame(frame *fieldFrame, inside bool) {
	local := f.wild.Delta.Sunwash.inside(f.anchor())
	d := f.deltaState()
	if local {
		frame.Delta = &d
	}
	row := f.deltaJournal(d, local, inside)
	if local && !row.Done {
		frame.Quests = append([]journalEntry{row}, frame.Quests...)
	} else {
		frame.Quests = append(frame.Quests, row)
	}
}

func (f *fieldSession) deltaJournal(d deltaSnapshot, local, inside bool) journalEntry {
	t := f.wild.Delta.Tale
	row := journalEntry{Offer: f.deltaStatus() == "offer", Region: f.almanac.Places["delta"].Name, Level: t.Level, Local: local, ID: t.ID, Name: t.Title, Description: fmt.Sprintf("%s · Level %d\n%s", f.almanac.Places["delta"].Name, t.Level, t.Intro), Progress: "Find the keeper", Reward: f.journalPrize(t.Level, t.XP, t.Gold, f.travelReward(t.ID, f.questGearLabel(t.ID, t.Quality))), Done: f.Marks[deltaDone] > 0}
	f.previewQuestGear(&row, t.Quality)
	dest := "sun_home"
	switch {
	case row.Done:
		row.Description = t.Ending
		row.Progress = "Complete"
	case f.Marks[deltaGrate] > 0:
		row.Ready = true
		row.TurnIn = f.place(dest).Name
		row.Progress = "Ready"
		row.Objective = t.Return
		row.Description = t.Ending
	case d.Flowing:
		dest = "sun_gate"
		row.Description = t.Release
		row.Progress = "Final grate"
		row.Objective = f.guardianHint(t.Guardian)
		if row.Objective == "" {
			row.Objective = f.place(dest).Name
		}
	case d.ready():
		dest = "sun_heart"
		row.Progress = "Set the locks"
		row.Description = t.Instructions + "\n" + d.report() + "\nConsult the master gauge for a hint."
		row.Objective = d.report()
		if next := d.hint(); next >= 0 && f.Marks[deltaTurns] >= 5 {
			dest = deltaLocks[next]
		}
	case f.Marks[deltaStart] > 0:
		row.Description = t.Request
		n := 0
		for i, s := range t.Sections {
			if d.Fixed[i] {
				n++
				if f.beeSeal(s) {
					s.Story = f.wild.BeeLine.Pressed
				}
				row.Description += "\n" + s.Story
				continue
			}
			if dest != "sun_home" {
				continue
			}
			dest, row.Objective, _ = f.intakeTarget(s)
			switch dest {
			case s.Cache:
				row.Description += "\n" + f.wild.Secrets[s.Cache].Hint
			case s.Barter:
				row.Description += "\n" + s.BarterTask
			}
		}
		row.Progress = fmt.Sprintf("%d / 3 intakes", n)
	default:
		row.Objective = "Find Fen at Saffron Quay"
	}
	if !row.Done {
		row.Action = "use:" + dest
		row.Label = f.place(dest).Name
		if !local || !inside {
			f.wildWaypoint(&row)
		}
	}
	return row
}

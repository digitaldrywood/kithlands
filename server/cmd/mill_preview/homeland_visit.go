package main

import (
	"errors"
	"fmt"
)

// A return trip uses the standing party and never owns a chapter, a
// recruitment snapshot or a contract patrol. Voluntary side errands use the
// same persistent marks as the first journey. Main chapter logic stays solo.
func (f *fieldSession) errandID() string {
	if f.Visiting != "" {
		return f.Visiting
	}
	return f.soloID()
}

func (f *fieldSession) homelandID() string {
	if f.Contract != nil {
		return f.Contract.ID
	}
	return f.errandID()
}

func (f *fieldSession) visitReady(id string) bool {
	return f.unlocked(id) && f.completedOrigin(id)
}

func (f *fieldSession) validateVisit(s *expedition) error {
	id := s.Visiting
	if id == "" {
		return nil
	}
	d := f.story(id)
	if s.Progress.Size < 1 || s.Progress.Size > len(s.Members) || d.ID == "" || !s.Unlocked[id] || s.Home != nil || s.Contract != nil || s.Rescue.Active ||
		(s.Chapters[id] != len(d.Steps) && s.Marks["completed_origin:"+id] <= 0) {
		return errors.New("invalid homeland visit")
	}
	// All homelands are separate navigation components. A pending visit
	// must never be used to run local activities from a different region.
	for _, at := range s.Members[:s.Progress.Size] {
		if len(f.mesh.route(d.Start, at)) == 0 {
			return errors.New("visit saved outside homeland")
		}
	}
	return nil
}

func (f *fieldSession) pendingWatch(home string) *journalEntry {
	if home == f.roost.Home {
		if row := f.pendingLift(home); row != nil {
			return row
		}
		return f.pendingRoost(home)
	}
	if home == f.conch.Home {
		if row := f.pendingChoir(home); row != nil {
			return row
		}
		return f.pendingConch(home)
	}
	if home == f.testimony.Home {
		if row := f.pendingHearing(home); row != nil {
			return row
		}
		return f.pendingTestimony(home)
	}
	if home == f.reedway.Home {
		if row := f.pendingGrovewalk(home); row != nil {
			return row
		}
		return f.pendingReedway(home)
	}
	if home == f.assay.Home {
		if row := f.pendingWage(home); row != nil {
			return row
		}
		return f.pendingAssay(home)
	}
	if home == f.plumb.Home {
		if row := f.pendingQuorum(home); row != nil {
			return row
		}
		return f.pendingPlumb(home)
	}
	if home == f.apiary.Home {
		if row := f.pendingSwarm(home); row != nil {
			return row
		}
		return f.pendingApiary(home)
	}
	if home == f.nursery.Home {
		if row := f.pendingFlue(home); row != nil {
			return row
		}
		return f.pendingNursery(home)
	}
	if home != f.watchShift.Home || home == f.errandID() {
		return nil
	}
	for i := range f.watchShift.Quests {
		q := &f.watchShift.Quests[i]
		if f.done(q.ID) {
			continue
		}
		offer := f.Marks["accepted:"+q.ID] == 0
		if offer && (q.Invitation == "" || !f.visitReady(home) || f.level() < q.Level) {
			return nil
		}
		n := min(len(q.Steps), max(0, f.Marks["work:"+q.ID]))
		step := f.watchStep(q, n)
		row := &journalEntry{
			ID: q.ID, Name: q.Name, Level: q.Level, Region: f.hero(home).Homeland,
			Progress: fmt.Sprintf("%d / %d", n, len(q.Steps)), Ready: n == len(q.Steps),
			Objective: step.Task, Description: q.Goal,
			Reward: f.journalPrize(q.Level, q.XP, 0, f.watchLoot(q)),
			Action: "story:visit:" + home + ":" + q.ID, Label: f.hero(home).Homeland,
		}
		if offer {
			row.Offer = true
			row.Progress = "Available"
			row.Description = q.Invitation
		}
		if row.Ready {
			row.TurnIn = f.place(f.watchShift.Host).Name
		}
		if !f.visitReady(home) {
			row.Action = "story:errand:" + home + ":" + q.ID
			row.Label = f.hero(home).Name
		}
		return row
	}
	return nil
}

func (f *fieldSession) travelToObjective(home, target string) bool {
	h := f.economy.Hunts.Homelands[home]
	if h == nil {
		return false
	}
	var watch *journalEntry
	switch target {
	case h.ID:
		if f.Hunting[target] == 0 && f.trophyPile(&h.huntTarget) == nil {
			return false
		}
	case fellowID(home, 0):
		if f.fellowGift(home) != "" {
			return false
		}
	case detourID(home), "keepsake_" + home:
		if f.pendingErrandKey(home) != target {
			return false
		}
	default:
		watch = f.localInvitation(home, target)
		if watch == nil || watch.ID != target {
			return false
		}
	}
	if !f.travelHome(home) {
		return false
	}
	f.journalAction("pin:" + target)
	if watch != nil {
		f.Progress.Message = watch.Name + " · " + watch.Objective
	}
	return true
}

func (f *fieldSession) travelHome(id string) bool {
	d := f.story(id)
	if d.ID == "" || !f.visitReady(id) {
		f.Progress.Message = "Finish and recruit that hero before visiting their homeland."
		return false
	}
	if !f.canSwap() || f.Rescue.Active || f.Progress.HP[f.Leader] <= 0 {
		f.Progress.Message = "Gather at camp or an inn to visit a homeland."
		return false
	}
	f.Visiting = id
	f.parkVisitingGuide()
	f.resetActions()
	f.warp(d.Start)
	h := f.economy.Hunts.Homelands[id]
	if f.Hunting[h.ID] > 0 {
		f.callQuarry(h.ID)
	} else if f.resumeErrand(id) {
		f.Progress.Message = f.hero(id).Homeland + " • " + d.Detour.Name + " • Return through the gate."
	} else if f.unclaimedTrophy(h.ID) {
		f.Progress.Message = f.hero(id).Homeland + " • " + f.quarryHint(h.ID)
	} else if crew := f.watchCrew(); id == f.watchShift.Home && crew != nil {
		f.Progress.Message = crew.Name + " · " + f.watchShift.Crossing.Directions
	} else if q, n := f.watchCurrent(); q != nil && q.Invitation != "" && q.Level <= f.activeLevel() {
		f.Progress.Message = q.Name + " · " + f.watchStep(q, n).Task
	} else {
		f.Progress.Message = f.hero(id).Homeland + " • Rare hunt at " + d.Workshop.Bench + " • Return through the gate."
	}
	return true
}

func (f *fieldSession) parkVisitingGuide() {
	if run, path := f.activeFellow(); run != nil {
		run.returnParcel(path)
		run.Paused = true
		run.Guide = f.story(f.Visiting).Fellow.home
	}
}

func (f *fieldSession) returnFromVisit() bool {
	if f.Visiting == "" {
		return false
	}
	if f.inBattle() || f.Casting.Remaining > 0 {
		f.Progress.Message = "Finish casting and escape combat first, or use Recall."
		return false
	}
	f.endVisit()
	f.resetActions()
	f.warp(f.rules.Spawn)
	f.Progress.Message = "Back at camp. Your local discoveries are saved."
	return true
}

func (f *fieldSession) resumeErrand(id string) bool {
	key := detourID(id)
	return f.Marks[key] > 0 && !f.done(key) && f.journalView().Pinned == key
}

func (f *fieldSession) localErrandFrame(d storyDef, frame *fieldFrame) {
	f.detourFrame(d, frame)
	if d.ID == "alden" {
		f.watchFrame(frame)
	} else if d.ID == f.nursery.Home {
		f.nurseryFrame(frame)
		f.flueFrame(frame)
	} else if d.ID == f.apiary.Home {
		f.apiaryFrame(frame)
		f.swarmFrame(frame)
	} else if d.ID == f.plumb.Home {
		f.plumbFrame(frame)
		f.quorumFrame(frame)
	} else if d.ID == f.assay.Home {
		f.assayFrame(frame)
		f.wageFrame(frame)
	} else if d.ID == f.reedway.Home {
		f.reedwayFrame(frame)
		f.grovewalkFrame(frame)
	} else if d.ID == f.testimony.Home {
		f.testimonyFrame(frame)
		f.hearingFrame(frame)
	} else if d.ID == f.conch.Home {
		f.conchFrame(frame)
		f.choirFrame(frame)
	} else if d.ID == f.roost.Home {
		f.roostFrame(frame)
		f.liftFrame(frame)
	}
	f.sideFrame(d.ID, frame)
	if f.hasKeepsake(d.ID) && f.journalView().Pinned == "keepsake_"+d.ID {
		frame.Detour.Reminder = f.keepsakeEntry(d).Description
	} else if f.resumeErrand(d.ID) {
		frame.Detour.Reminder = d.Detour.Active
		if frame.Detour.Status == "ready" {
			frame.Detour.Reminder = d.Detour.Ready
		}
	}
}

func (f *fieldSession) visitFrame(d storyDef, frame *fieldFrame) {
	f.localErrandFrame(d, frame)
	f.projectFrame(d, frame)
	frame.Visiting = d.ID
	frame.Story = storyCard{Level: 1,
		ID: d.ID, Name: f.hero(d.ID).Homeland, Progress: "Visit",
		Description: fmt.Sprintf("%s • %s and %s. Visit %s for training or open the journal for your town project.", d.Workshop.Name, d.Workshop.Merchant, d.Workshop.Bench, d.Resident),
		Objective:   d.Workshop.Name,
		Action:      "use:shop_" + d.ID, Label: "Visit merchant", Instructor: "use:" + d.stepID(-2), Lesson: f.lesson(d.ID).Name,
	}
	if f.fellowGift(d.ID) != "" {
		frame.Story.Description = "Talk to " + d.Fellow.Name + " about " + d.Fellow.Title + ". " + frame.Story.Description
	}
	if h := f.economy.Hunts.Homelands[d.ID]; f.Hunting[h.ID] > 0 {
		frame.Story.Level = h.baseLevel
		frame.Story.Description = f.quarryHint(h.ID)
		frame.Story.Objective = "Hunt " + h.Name
		frame.Story.Label = "Search the trail"
		frame.Story.Action = "use:" + d.stepID(councilVisit)
	}
	if f.visitingHunt() != "" {
		hunt := &f.economy.Hunts.Homelands[d.ID].huntTarget
		row := f.huntEntry(hunt, frame.Story.Name, d.stepID(councilVisit))
		frame.Quests = append([]journalEntry{row}, frame.Quests...)
		if pin := f.journalView().Pinned; row.TrophySite != nil && !f.canPinDetour(pin) && pin != fellowID(d.ID, 0) {
			frame.Story.Level = row.Level
			frame.Story.Description = row.Description
			if pin != hunt.ID {
				frame.Story.Description += " Open the journal to track the drop."
			}
			frame.Story.Objective = row.Objective
			frame.Story.Action = ""
			frame.Story.Label = ""
		}
	}
	f.fellowFrame(d, frame)
	if row := f.pendingGuide(d.ID); row != nil && row.Ready {
		frame.Quests = append(frame.Quests, *row)
		if f.journalView().Pinned == row.ID {
			frame.Story.Level = row.Level
			frame.Story.Description = row.Name + " · " + row.Description + "\nReward · " + row.Reward
			frame.Story.Objective = row.Objective
			frame.Story.Action = row.Action
			frame.Story.Label = row.Label
		}
	}
	if !frame.Combat {
		frame.Objective = frame.Story.Objective
	}
}

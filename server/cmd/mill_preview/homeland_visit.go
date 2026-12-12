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
	f.resetActions()
	f.warp(d.Start)
	f.Progress.Message = f.hero(id).Homeland + "  •  Return to camp through Roster / Homelands or the gate."
	return true
}

func (f *fieldSession) returnFromVisit() bool {
	if f.Visiting == "" {
		return false
	}
	if f.inBattle() || f.Casting.Remaining > 0 {
		f.Progress.Message = "Finish casting and escape combat first, or use Recall."
		return false
	}
	f.Visiting = ""
	f.resetActions()
	f.warp(f.rules.Spawn)
	f.Progress.Message = "Back at camp. Your local discoveries are saved."
	return true
}

func (f *fieldSession) visitFrame(d storyDef, frame *fieldFrame) {
	f.detourFrame(d, frame)
	f.projectFrame(d, frame)
	frame.Visiting = d.ID
	frame.Story = storyCard{
		ID: d.ID, Name: f.hero(d.ID).Homeland, Progress: "Visit",
		Description: fmt.Sprintf("%s • %s and %s. Visit %s for training or open the journal for your town project.", d.Workshop.Name, d.Workshop.Merchant, d.Workshop.Bench, d.Resident),
		Objective:   d.Workshop.Name,
		Action:      "use:shop_" + d.ID, Label: "Visit merchant", Instructor: "use:" + d.stepID(-2), Lesson: f.lesson(d.ID).Name,
	}
	if !frame.Combat {
		frame.Objective = frame.Story.Objective
	}
}

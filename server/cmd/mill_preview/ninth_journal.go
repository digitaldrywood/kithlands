package main

import "fmt"

func (f *fieldSession) lockFrame(frame *fieldFrame) {
	if !f.lockReady() {
		return
	}
	p := &f.court.Dock
	r := f.Lock
	q := journalEntry{Offer: r == nil && !f.done(lockQuest), Region: p.Name, Level: p.Level, ID: lockQuest, Name: p.Name, Description: p.Intro, Objective: "Take the lift with three heroes", Progress: "0 / 3", Reward: fmt.Sprintf("%d XP · %d gold · %s", f.questXP(p.Level, p.XP), p.Gold, f.questGearLabel(lockQuest, p.Quality))}
	next := f.place(lift)
	inside := f.inLock() && r != nil
	if inside {
		for i, e := range frame.Quests {
			if !e.Done {
				frame.Quests[i].Action = "use:" + surface
				frame.Quests[i].Label = p.Exit
				if e.Previous == lockQuest && e.Offer {
					frame.Quests[i].Objective = "Take the " + p.Exit + " · " + e.Objective
				}
			}
		}
		next = f.place(f.lockDest())
		frame.Flotilla = &lockView{Phase: r.Phase, Barge: r.Barge, Arrived: r.Leg, Site: next.ID}
	}
	if f.done(lockQuest) {
		q.Description = p.Finish
		frame.Boats = f.paperBoats()
		frame.BoatsLit = frame.Boats == 1+2*len(p.Homecoming)
		for _, chapter := range p.Homecoming {
			if _, started := f.Marks["ceremony:"+chapter.ID]; started && !f.done(chapter.ID) && f.Marks["witness:"+chapter.ID] == len(chapter.Witnesses) {
				frame.RiverCrowd = true
			}
		}
		if r != nil {
			for i, h := range r.Captains {
				q.Description += " " + f.hero(h).Name + " • " + p.Allies[h][r.Choices[i]][1] + "."
			}
		}
		q.Done = true
		q.Progress = "Complete"
		q.Objective = ""
		frame.Quests = append(frame.Quests, q)
		return
	}
	f.previewQuestGear(&q, p.Quality)
	if inside {
		q.Progress = fmt.Sprintf("%d / 3", r.Leg)
		if r.Phase == "return" {
			q.Ready = true
			q.TurnIn = p.Captain
			q.Description = p.Finish
			q.Objective = "Return to " + p.Captain
		} else if r.Leg == 3 {
			q.Description = p.Finale
			q.Objective = "Defeat the Iron Steward"
			if defender := f.lockDefender(""); defender == nil {
				q.Objective = "Release the counterweight"
			} else if defender.ID != lockGuard+"captain" {
				q.Objective = "Defeat " + defender.Name
				q.Description = q.Objective + " before releasing the counterweight."
			}
		} else {
			w := f.wardAt(r.Leg)
			q.Description = w.Offer
			if r.Captains[r.Leg] != "" {
				ally := p.Allies[r.Captains[r.Leg]][r.Choices[r.Leg]]
				q.Description = ally[2] + " " + w.Detail
			}
			switch r.Phase {
			case "assign":
				q.Objective = "Choose a pilot at " + p.Table
				q.Description += " A matching crew removes a guard. Town projects add supplies and weaken the final escort."
			case "cross":
				q.Objective = "Clear " + w.Cross
				if !f.lockStanding(w.ID) {
					q.Objective = "Secure " + w.Cross
				}
			case "land":
				q.Objective = w.Task
			case "winch":
				q.Objective = f.winchObjective()
				frame.Flotilla.Latches = f.lockPlates()
				frame.Flotilla.Pressure = r.Plates / 3
			case "tow":
				gap := r.Barge.dist(f.anchor())
				q.Objective = f.towObjective()
				if gap > 6 && !f.towBlocked() {
					q.Beacon = &fieldSite{ID: lockPrefix + "barge", Name: w.Beacon, Kind: "search", Prop: "quest", point: r.Barge}
				}
				q.Progress = fmt.Sprintf("%.0f m", gap)
			case "report":
				q.Description = w.Reward
				q.Objective = "Report to " + p.Captain
			}
		}
	} else if f.soloID() != "" || f.Contract != nil || f.anchor().X > 150 {
		next = fieldSite{}
		q.Label = "Bring three heroes from the Vale"
	} else if f.Progress.Size < 3 {
		next = f.place("recruit")
		q.Objective = f.recruitmentHint()
		q.Progress = fmt.Sprintf("%d / 3 heroes", f.Progress.Size)
	}
	if next.ID != "" {
		q.Action = "use:" + next.ID
		q.Label = "Go to " + next.Name
	}
	if q.Beacon != nil {
		q.Label = q.Beacon.Name
	}
	if inside {
		frame.Quests = append([]journalEntry{q}, frame.Quests...)
	} else {
		frame.Quests = append(frame.Quests, q)
	}
}
